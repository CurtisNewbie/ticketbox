// Seam: Spawn Agent Chat entry boundary with the httptest fake OpenCode HTTP server and the
// injectable footer cache clock — concurrent entry requests for one stale session wait for and
// share one in-flight footer refresh, including its failure result, while different sessions
// refresh independently.
package spawn

import (
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestGetAgentChatEntryFooterRefreshCoalescesConcurrentRequests(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_singleflight", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}],"cursor":{"next":""}}`,
		}
	})
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_singleflight"); err != nil {
		t.Fatalf("prime GetAgentChatEntry: %v", err)
	}
	oc.resetRequests()
	gate := make(chan struct{})
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageStatus = 503
		f.messageStatus = 500
		f.footerGate = gate
	})
	now = now.Add(31 * time.Second)

	results := make(chan error, 2)
	var wg sync.WaitGroup
	entries := make(chan agentChatFooterTestEntry, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_singleflight")
			if err != nil {
				results <- err
				return
			}
			entries <- agentChatFooterTestEntry{
				contextUsage: entry.ContextUsage,
				contextErr:   entry.ContextUsageError,
				lastResponse: entry.LastResponse,
				sessionUsage: entry.SessionUsage,
				sessionErr:   entry.SessionUsageError,
			}
		}()
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(footerOpenCodeRequests(oc)) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	close(gate)
	wg.Wait()
	close(results)
	close(entries)
	for err := range results {
		t.Fatalf("concurrent GetAgentChatEntry: %v", err)
	}
	got := 0
	for entry := range entries {
		got++
		if entry.contextUsage == nil || entry.contextUsage.UsedTokens != 100 || entry.contextErr {
			t.Fatalf("concurrent contextUsage = %+v error=%v, want cached 100 without error", entry.contextUsage, entry.contextErr)
		}
		if entry.lastResponse == nil || entry.lastResponse.ModelId != "old" || entry.sessionUsage == nil || entry.sessionUsage.OutputTokens != 10 || entry.sessionErr {
			t.Fatalf("concurrent message stats = %+v/%+v error=%v, want cached old/10 without error", entry.lastResponse, entry.sessionUsage, entry.sessionErr)
		}
	}
	if got != 2 {
		t.Fatalf("concurrent entries = %d, want 2", got)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 2 {
		t.Fatalf("concurrent footer requests = %+v, want one context and one message refresh", requests)
	}
}

type agentChatFooterTestEntry struct {
	contextUsage *ticket.AgentChatContextUsage
	contextErr   bool
	lastResponse *ticket.AgentChatLastResponse
	sessionUsage *ticket.AgentChatUsage
	sessionErr   bool
}

func TestGetAgentChatEntryFooterCacheKeepsSessionsIndependent(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_a", time.Date(2026, 12, 29, 9, 1, 0, 0, time.UTC))
	seedPagingAgentChat(t, db, "ses_footer_b", time.Date(2026, 12, 29, 9, 2, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_a","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"a"},"tokens":{"output":10}}],"cursor":{"next":""}}`,
		}
	})
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_a"); err != nil {
		t.Fatalf("prime A: %v", err)
	}
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_b"); err != nil {
		t.Fatalf("prime B: %v", err)
	}
	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_new","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"new"},"tokens":{"output":20}}],"cursor":{"next":""}}`,
		}
	})
	now = now.Add(31 * time.Second)
	a, err := GetAgentChatEntry(rail, db, checker, "ses_footer_a")
	if err != nil {
		t.Fatalf("refresh A: %v", err)
	}
	if a.ContextUsage == nil || a.ContextUsage.UsedTokens != 200 {
		t.Fatalf("A contextUsage = %+v, want refreshed 200", a.ContextUsage)
	}
	b, err := GetAgentChatEntry(rail, db, checker, "ses_footer_b")
	if err != nil {
		t.Fatalf("refresh B: %v", err)
	}
	if b.ContextUsage == nil || b.ContextUsage.UsedTokens != 200 {
		t.Fatalf("B contextUsage = %+v, want refreshed 200", b.ContextUsage)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 4 {
		t.Fatalf("footer requests = %+v, want two per session refresh", requests)
	}
}
