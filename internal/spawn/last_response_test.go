// Seam: Spawn Agent Chat entry boundary — lastResponse derivation from OpenCode session messages
// against the httptest fake OpenCode service discovered through HOME's service.json.
package spawn

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func lastResponseMessageRequests(oc *fakeOpenCode) []fakeOpenCodeRequest {
	oc.mu.Lock()
	defer oc.mu.Unlock()
	requests := make([]fakeOpenCodeRequest, 0)
	for _, req := range oc.requests {
		if strings.HasPrefix(req.Path, "/api/session/") && strings.HasSuffix(req.Path, "/message") {
			requests = append(requests, req)
		}
	}
	return requests
}

func agentChatEntryJSON(t *testing.T, entry ticket.AgentChatEntry) string {
	t.Helper()
	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal entry: %v", err)
	}
	return string(raw)
}

func TestGetAgentChatEntryLastResponseFetchFailureLeavesEntryWithoutLastResponse(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_last_response_err", time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
		f.messageStatus = http.StatusInternalServerError
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_last_response_err")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.SessionId != "ses_last_response_err" {
		t.Fatalf("entry sessionId = %q, want ses_last_response_err", entry.SessionId)
	}
	if entry.ContextUsage == nil || entry.ContextUsage.UsedTokens != 172738 || entry.ContextUsage.LimitTokens != 1000000 {
		t.Fatalf("entry contextUsage = %+v, want preserved 172738/1000000", entry.ContextUsage)
	}
	if entry.ContextUsageError {
		t.Fatal("entry contextUsageError = true, want false on message fetch failure")
	}
	if raw := agentChatEntryJSON(t, entry); strings.Contains(raw, `"lastResponse"`) {
		t.Fatalf("entry JSON = %s, want lastResponse absent", raw)
	}
	requests := lastResponseMessageRequests(oc)
	if len(requests) != 1 {
		t.Fatalf("message requests = %+v, want one attempted fetch", requests)
	}
	if requests[0].Path != "/api/session/ses_last_response_err/message" || !requests[0].AuthOK ||
		requests[0].Username != "opencode" || requests[0].Password != oc.password {
		t.Fatalf("message request = %+v, want authenticated GET /api/session/ses_last_response_err/message", requests[0])
	}
}

func TestGetAgentChatEntryLastResponseMessageEndpointInvalidLeavesEntryWithoutLastResponse(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "malformed json", body: `{not json`},
		{name: "unsupported 404", status: http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_last_response_invalid", time.Date(2026, 12, 26, 9, 4, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
				f.messageStatus = c.status
				f.messageBody = c.body
			})
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_last_response_invalid")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if entry.ContextUsage == nil || entry.ContextUsageError {
				t.Fatalf("entry contextUsage = %+v error=%v, want preserved usage without error", entry.ContextUsage, entry.ContextUsageError)
			}
			if raw := agentChatEntryJSON(t, entry); strings.Contains(raw, `"lastResponse"`) {
				t.Fatalf("entry JSON = %s, want lastResponse absent", raw)
			}
			if requests := lastResponseMessageRequests(oc); len(requests) != 1 {
				t.Fatalf("message requests = %+v, want one attempted fetch", requests)
			}
		})
	}
}

func TestGetAgentChatEntryLastResponseStopsOnCursorCycleWithoutLastResponse(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_last_response_cycle", time.Date(2026, 12, 26, 9, 5, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
		f.messagePages = map[string]string{
			"":           `{"data":[{"id":"msg_u1","type":"user","time":{"created":100}}],"cursor":{"next":"loop-token"}}`,
			"loop-token": `{"data":[{"id":"msg_u2","type":"user","time":{"created":200}}],"cursor":{"next":"loop-token"}}`,
		}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_last_response_cycle")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.SessionId != "ses_last_response_cycle" {
		t.Fatalf("entry sessionId = %q, want ses_last_response_cycle", entry.SessionId)
	}
	if entry.ContextUsage == nil || entry.ContextUsageError {
		t.Fatalf("entry contextUsage = %+v error=%v, want preserved usage without error", entry.ContextUsage, entry.ContextUsageError)
	}
	if raw := agentChatEntryJSON(t, entry); strings.Contains(raw, `"lastResponse"`) {
		t.Fatalf("entry JSON = %s, want lastResponse absent", raw)
	}
	requests := lastResponseMessageRequests(oc)
	if len(requests) != 2 {
		t.Fatalf("message requests = %+v, want root and loop-token pages only", requests)
	}
	if requests[0].Query != "" || requests[1].Query != "cursor=loop-token" {
		t.Fatalf("message request queries = %q/%q, want empty then cursor=loop-token", requests[0].Query, requests[1].Query)
	}
}

func TestGetAgentChatEntryDerivesLastResponseFromNewestCompletedAssistantMessage(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_last_response", time.Date(2026, 12, 26, 9, 1, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_user","type":"user","time":{"created":95000}},
				{"id":"msg_stream","type":"assistant","time":{"created":90000},"model":{"id":"stream-model","providerID":"prov"},"tokens":{"output":10}},
				{"id":"msg_equal","type":"assistant","time":{"created":80000,"completed":80000},"model":{"id":"equal-model"},"tokens":{"output":10}},
				{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":92100},"model":{"id":"deepseek-v4.1-flash-1214","providerID":"deepseek","variant":"x"},"tokens":{"input":5,"output":15000,"reasoning":268,"cache":{"read":1}}},
				{"id":"msg_older","type":"assistant","time":{"created":100,"completed":200},"model":{"id":"older-model"},"tokens":{"output":1}}
			],"cursor":{"next":""}}`,
		}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_last_response")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	raw := agentChatEntryJSON(t, entry)
	want := `"lastResponse":{"modelId":"deepseek-v4.1-flash-1214","durationMs":91100,"outputTokens":15268}`
	if !strings.Contains(raw, want) {
		t.Fatalf("entry JSON = %s, want %s", raw, want)
	}
	for _, rejected := range []string{"stream-model", "equal-model", "older-model"} {
		if strings.Contains(raw, rejected) {
			t.Fatalf("entry JSON = %s, must not derive from %s", raw, rejected)
		}
	}
}

func TestGetAgentChatEntryLastResponsePagesHistoryNewestToOldestUntilCompletedAssistant(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_last_response_pages", time.Date(2026, 12, 26, 9, 2, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_u2","type":"user","time":{"created":5000}},
				{"id":"msg_stream","type":"assistant","time":{"created":4000},"model":{"id":"stream-model"},"tokens":{"output":1}}
			],"cursor":{"next":"older-token"}}`,
			"older-token": `{"data":[
				{"id":"msg_u1","type":"user","time":{"created":3000}},
				{"id":"msg_page","type":"assistant","time":{"created":2000,"completed":32000},"model":{"id":"page-model"},"tokens":{"output":30,"reasoning":5}}
			],"cursor":{"next":"oldest-token"}}`,
			"oldest-token": `{"data":[
				{"id":"msg_oldest","type":"assistant","time":{"created":100,"completed":200},"model":{"id":"oldest-model"},"tokens":{"output":1}}
			],"cursor":{"next":""}}`,
		}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_last_response_pages")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	raw := agentChatEntryJSON(t, entry)
	want := `"lastResponse":{"modelId":"page-model","durationMs":30000,"outputTokens":35}`
	if !strings.Contains(raw, want) {
		t.Fatalf("entry JSON = %s, want %s", raw, want)
	}
	if strings.Contains(raw, "oldest-model") {
		t.Fatalf("entry JSON = %s, must stop at first completed assistant message", raw)
	}
	requests := lastResponseMessageRequests(oc)
	if len(requests) != 3 {
		t.Fatalf("message requests = %+v, want root page and both older pages for session totals", requests)
	}
	if requests[0].Path != "/api/session/ses_last_response_pages/message" || requests[0].Query != "" {
		t.Fatalf("first message request = %+v, want root page without cursor", requests[0])
	}
	if requests[1].Path != "/api/session/ses_last_response_pages/message" || requests[1].Query != "cursor=older-token" {
		t.Fatalf("second message request = %+v, want cursor=older-token", requests[1])
	}
	if requests[2].Path != "/api/session/ses_last_response_pages/message" || requests[2].Query != "cursor=oldest-token" {
		t.Fatalf("third message request = %+v, want cursor=oldest-token", requests[2])
	}
}

func agentChatEntryLastResponseJSON(t *testing.T, entry ticket.AgentChatEntry) string {
	t.Helper()
	var payload struct {
		LastResponse json.RawMessage `json:"lastResponse"`
	}
	if err := json.Unmarshal([]byte(agentChatEntryJSON(t, entry)), &payload); err != nil {
		t.Fatalf("unmarshal entry JSON: %v", err)
	}
	return string(payload.LastResponse)
}

func TestGetAgentChatEntryLastResponseOmitsUnusableFieldsAndWholeObject(t *testing.T) {
	cases := []struct {
		name string
		page string
		want string
	}{
		{
			name: "blank model and zero generated tokens",
			page: `{"data":[{"type":"assistant","time":{"created":1000,"completed":4000},"model":{"id":"   "},"tokens":{"output":0,"reasoning":0}}],"cursor":{"next":""}}`,
			want: `{"durationMs":3000}`,
		},
		{
			name: "negative generated tokens with model",
			page: `{"data":[{"type":"assistant","time":{"created":1000,"completed":4000},"model":{"id":"model-x"},"tokens":{"output":-5,"reasoning":2}}],"cursor":{"next":""}}`,
			want: `{"modelId":"model-x","durationMs":3000}`,
		},
		{
			name: "positive generated tokens without model",
			page: `{"data":[{"type":"assistant","time":{"created":1000,"completed":4000},"model":{"id":""},"tokens":{"output":5,"reasoning":2}}],"cursor":{"next":""}}`,
			want: `{"durationMs":3000,"outputTokens":7}`,
		},
		{
			name: "no completed assistant message",
			page: `{"data":[{"type":"assistant","time":{"created":1000},"model":{"id":"stream-model"},"tokens":{"output":5}}],"cursor":{"next":""}}`,
			want: ``,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_last_response_omit", time.Date(2026, 12, 26, 9, 3, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) { f.messagePages = map[string]string{"": c.page} })
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_last_response_omit")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if got := agentChatEntryLastResponseJSON(t, entry); got != c.want {
				t.Fatalf("lastResponse = %s, want %s", got, c.want)
			}
		})
	}
}
