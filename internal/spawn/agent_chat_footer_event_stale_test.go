// Seam: OpenCode SSE subscriber boundary with the fake SSE event stream feeding root Agent Chat
// events, combined with the Agent Chat entry boundary against the same fake OpenCode HTTP server —
// relevant events mark the cached footer stats stale without fetching footer data by themselves.
package spawn

import (
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func eventStreamFooterRequestCount(oc *fakeOpenCodeEventStream, from int) int {
	oc.mu.Lock()
	defer oc.mu.Unlock()
	count := 0
	for _, req := range oc.requests[from:] {
		if strings.HasSuffix(req.Path, "/context/usage") ||
			(strings.HasPrefix(req.Path, "/api/session/") && strings.HasSuffix(req.Path, "/message")) {
			count++
		}
	}
	return count
}

func TestAgentChatEventMarksFooterCacheStaleForNextEntryRefresh(t *testing.T) {
	cases := []struct {
		name       string
		eventType  string
		eventData  map[string]any
		wantUnread bool
	}{
		{name: "usage", eventType: "session.usage.updated", eventData: map[string]any{"sessionID": "ses_root"}},
		{name: "step", eventType: "session.step.ended", eventData: map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1"}},
		{name: "tool", eventType: "session.tool.success", eventData: map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "id": "call_1"}},
		{name: "text ended", eventType: "session.text.ended", eventData: map[string]any{"sessionID": "ses_root", "assistantMessageID": "msg_1", "ordinal": 0, "text": "Done"}, wantUnread: true},
		{name: "execution", eventType: "session.execution.succeeded", eventData: map[string]any{"sessionID": "ses_root"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedPagingAgentChat(t, db, "ses_root", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
			checker := NewChecker()
			oc := newFakeOpenCodeEventStream(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			writeServiceFile(t, home, oc.server.URL, oc.password)
			oc.set(func(f *fakeOpenCodeEventStream) {
				f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[{"id":"msg_1","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}],"cursor":{"next":""}}`,
				}
				f.frames = [][]string{{openCodeSSEFrame(t, c.eventType, c.eventData)}}
				f.hold = []bool{true}
			})

			first, err := GetAgentChatEntry(rail, db, checker, "ses_root")
			if err != nil {
				t.Fatalf("first GetAgentChatEntry: %v", err)
			}
			if first.ContextUsage == nil || first.ContextUsage.UsedTokens != 100 {
				t.Fatalf("first contextUsage = %+v, want 100", first.ContextUsage)
			}
			oc.mu.Lock()
			requestsBeforeEvent := len(oc.requests)
			oc.mu.Unlock()

			events, unsubscribe := ticket.SubscribeAgentChatEvents()
			defer unsubscribe()
			sub := newOpenCodeEventSubscriber(rail, db)
			sub.minBackoff = 10 * time.Millisecond
			sub.maxBackoff = 50 * time.Millisecond
			stop := sub.start()
			defer stop()
			event := nextAgentChatEvent(t, events)
			if event.SessionId != "ses_root" || event.Type != ticket.AgentChatEventRefresh {
				t.Fatalf("event = %+v, want root refresh", event)
			}
			stop()
			if got := eventStreamFooterRequestCount(oc, requestsBeforeEvent); got != 0 {
				t.Fatalf("footer requests caused by event = %d, want 0", got)
			}

			oc.set(func(f *fakeOpenCodeEventStream) {
				f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[
						{"id":"msg_2","type":"assistant","time":{"created":3000,"completed":4000},"tokens":{"output":7}},
						{"id":"msg_1","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}
					],"cursor":{"next":""}}`,
				}
			})
			oc.mu.Lock()
			requestsBeforeRefresh := len(oc.requests)
			oc.mu.Unlock()
			second, err := GetAgentChatEntry(rail, db, checker, "ses_root")
			if err != nil {
				t.Fatalf("second GetAgentChatEntry: %v", err)
			}
			if second.ContextUsage == nil || second.ContextUsage.UsedTokens != 200 {
				t.Fatalf("second contextUsage = %+v, want refreshed 200", second.ContextUsage)
			}
			if second.SessionUsage == nil || second.SessionUsage.OutputTokens != 12 {
				t.Fatalf("second sessionUsage = %+v, want refreshed outputTokens 12", second.SessionUsage)
			}
			if got := eventStreamFooterRequestCount(oc, requestsBeforeRefresh); got != 2 {
				t.Fatalf("refresh footer requests = %d, want context usage and message page", got)
			}
			if c.wantUnread {
				if entry, err := GetAgentChatEntry(rail, db, checker, "ses_root"); err != nil || !entry.Unread {
					t.Fatalf("entry after text ended = %+v err=%v, want unread", entry, err)
				}
			}
		})
	}
}
