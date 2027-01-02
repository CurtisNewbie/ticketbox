// Seam: Spawn Agent Chat entry boundary with the httptest fake OpenCode HTTP server and the
// injectable footer cache clock — footer stats cache hits, incremental refresh, failure handling,
// and single-flight coalescing observed through GetAgentChatEntry and outbound OpenCode requests.
package spawn

import (
	"os"
	"strings"
	"testing"
	"time"
)

func footerOpenCodeRequests(oc *fakeOpenCode) []fakeOpenCodeRequest {
	oc.mu.Lock()
	defer oc.mu.Unlock()
	requests := make([]fakeOpenCodeRequest, 0)
	for _, req := range oc.requests {
		if strings.HasSuffix(req.Path, "/context/usage") ||
			(strings.HasPrefix(req.Path, "/api/session/") && strings.HasSuffix(req.Path, "/message")) {
			requests = append(requests, req)
		}
	}
	return requests
}

func fixAgentChatFooterClock(t *testing.T, now *time.Time) {
	t.Helper()
	previous := agentChatFooterNow
	agentChatFooterNow = func() time.Time { return *now }
	t.Cleanup(func() { agentChatFooterNow = previous })
}

func TestGetAgentChatEntryServesFreshFooterCacheWithoutOpenCodeFooterRequests(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_fresh", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":4000},"model":{"id":"model-a"},"tokens":{"input":100,"output":20,"reasoning":5,"cache":{"read":50,"write":2}}}],"cursor":{"next":""}}`,
		}
	})

	first, err := GetAgentChatEntry(rail, db, checker, "ses_footer_fresh")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if first.ContextUsage == nil || first.ContextUsage.UsedTokens != 172738 || first.ContextUsage.LimitTokens != 1000000 {
		t.Fatalf("first contextUsage = %+v, want 172738/1000000", first.ContextUsage)
	}
	wantLast := `"lastResponse":{"modelId":"model-a","durationMs":3000,"outputTokens":25}`
	if raw := agentChatEntryJSON(t, first); !strings.Contains(raw, wantLast) {
		t.Fatalf("first entry JSON = %s, want %s", raw, wantLast)
	}
	wantUsage := `"sessionUsage":{"responses":1,"outputTokens":25,"inputTokens":100,"cacheReadTokens":50,"cacheWriteTokens":2,"durationMs":3000}`
	if raw := agentChatEntryJSON(t, first); !strings.Contains(raw, wantUsage) {
		t.Fatalf("first entry JSON = %s, want %s", raw, wantUsage)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 2 {
		t.Fatalf("first footer requests = %+v, want context usage and message page", requests)
	}

	oc.resetRequests()
	second, err := GetAgentChatEntry(rail, db, checker, "ses_footer_fresh")
	if err != nil {
		t.Fatalf("second GetAgentChatEntry: %v", err)
	}
	if raw := agentChatEntryJSON(t, second); !strings.Contains(raw, wantLast) || !strings.Contains(raw, wantUsage) ||
		!strings.Contains(raw, `"contextUsage":{"usedTokens":172738,"limitTokens":1000000}`) {
		t.Fatalf("second entry JSON = %s, want cached footer stats", raw)
	}
	if second.ContextUsageError || second.SessionUsageError {
		t.Fatalf("second entry errors = context %v session %v, want false", second.ContextUsageError, second.SessionUsageError)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 0 {
		t.Fatalf("second footer requests = %+v, want no OpenCode footer calls", requests)
	}
}

func TestGetAgentChatEntryRefreshesFooterCacheAfterMaxAgeWithoutStaleEvent(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_max_age", time.Date(2026, 12, 29, 9, 1, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_1","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}],"cursor":{"next":""}}`,
		}
	})
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_max_age"); err != nil {
		t.Fatalf("first GetAgentChatEntry: %v", err)
	}

	oc.resetRequests()
	now = now.Add(30 * time.Second)
	atLimit, err := GetAgentChatEntry(rail, db, checker, "ses_footer_max_age")
	if err != nil {
		t.Fatalf("at-limit GetAgentChatEntry: %v", err)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 0 {
		t.Fatalf("at 30s footer requests = %+v, want no refresh", requests)
	}
	if atLimit.ContextUsage == nil || atLimit.ContextUsage.UsedTokens != 100 {
		t.Fatalf("at-limit contextUsage = %+v, want cached 100", atLimit.ContextUsage)
	}

	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":250,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_2","type":"assistant","time":{"created":3000,"completed":5000},"model":{"id":"model-b"},"tokens":{"output":9}},
				{"id":"msg_1","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}
			],"cursor":{"next":""}}`,
		}
	})
	now = now.Add(time.Millisecond)
	expired, err := GetAgentChatEntry(rail, db, checker, "ses_footer_max_age")
	if err != nil {
		t.Fatalf("expired GetAgentChatEntry: %v", err)
	}
	if expired.ContextUsage == nil || expired.ContextUsage.UsedTokens != 250 {
		t.Fatalf("expired contextUsage = %+v, want refreshed 250", expired.ContextUsage)
	}
	if expired.LastResponse == nil || expired.LastResponse.ModelId != "model-b" || expired.LastResponse.OutputTokens != 14 {
		t.Fatalf("expired lastResponse = %+v, want model-b/14", expired.LastResponse)
	}
	if expired.SessionUsage == nil || expired.SessionUsage.OutputTokens != 14 || expired.SessionUsage.Responses != 2 {
		t.Fatalf("expired sessionUsage = %+v, want outputTokens 14 responses 2", expired.SessionUsage)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 2 {
		t.Fatalf("expired footer requests = %+v, want context usage and message refresh", requests)
	}
}

func TestGetAgentChatEntryTreatsDifferentOpenCodeEndpointIdentityAsCacheMiss(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_endpoint", time.Date(2026, 12, 29, 9, 2, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_a","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"endpoint-a"},"tokens":{"output":10}}],"cursor":{"next":""}}`,
		}
	})
	first, err := GetAgentChatEntry(rail, db, checker, "ses_footer_endpoint")
	if err != nil {
		t.Fatalf("first GetAgentChatEntry: %v", err)
	}
	if first.LastResponse == nil || first.LastResponse.ModelId != "endpoint-a" {
		t.Fatalf("first lastResponse = %+v, want endpoint-a", first.LastResponse)
	}

	other := newFakeOpenCode(t)
	other.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":222,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_b","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"endpoint-b"},"tokens":{"output":20}}],"cursor":{"next":""}}`,
		}
	})
	writeServiceFile(t, os.Getenv("HOME"), other.server.URL, other.password)

	second, err := GetAgentChatEntry(rail, db, checker, "ses_footer_endpoint")
	if err != nil {
		t.Fatalf("second GetAgentChatEntry: %v", err)
	}
	if second.ContextUsage == nil || second.ContextUsage.UsedTokens != 222 {
		t.Fatalf("second contextUsage = %+v, want endpoint-b 222", second.ContextUsage)
	}
	if second.LastResponse == nil || second.LastResponse.ModelId != "endpoint-b" || second.SessionUsage == nil || second.SessionUsage.OutputTokens != 20 {
		t.Fatalf("second message stats = %+v/%+v, want endpoint-b/20", second.LastResponse, second.SessionUsage)
	}
	if requests := footerOpenCodeRequests(other); len(requests) != 2 {
		t.Fatalf("other endpoint footer requests = %+v, want context usage and message page", requests)
	}
}
