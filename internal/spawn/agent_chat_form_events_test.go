// Seam: opencode V2 HTTP/SSE boundary — question form events mapped to their owning root Agent
// Chat through the fake opencode session parent chain.
package spawn

import (
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatEventSubscriberMapsDescendantFormEventsToRootChatRefresh(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	seedAgentChatRow(t, db, "ses_other_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions = map[string]fakeOpenCodeEventSession{
			"ses_root":       {Directory: "/work/root"},
			"ses_child":      {ParentID: "ses_root", Directory: "/work/root"},
			"ses_grand":      {ParentID: "ses_child", Directory: "/work/root"},
			"ses_other_root": {Directory: "/work/other"},
			"ses_other_leaf": {ParentID: "ses_other_root", Directory: "/work/other"},
			"ses_unrelated":  {Directory: "/work/root"},
		}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "form.created", map[string]any{"form": map[string]any{"id": "frm_child", "sessionID": "ses_child", "title": "Child"}}),
			openCodeSSEFrame(t, "form.replied", map[string]any{"id": "frm_grand", "sessionID": "ses_grand", "answer": map[string]any{"ok": true}}),
			openCodeSSEFrame(t, "form.cancelled", map[string]any{"id": "frm_root", "sessionID": "ses_root"}),
			openCodeSSEFrame(t, "form.created", map[string]any{"form": map[string]any{"id": "frm_other", "sessionID": "ses_other_leaf", "title": "Other"}}),
			openCodeSSEFrame(t, "form.created", map[string]any{"form": map[string]any{"id": "frm_unrelated", "sessionID": "ses_unrelated", "title": "Unrelated"}}),
			openCodeSSEFrame(t, "form.created", map[string]any{"form": map[string]any{"id": "frm_x", "sessionID": "ses_x", "title": "Unknown"}}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	wantSessions := []string{"ses_root", "ses_root", "ses_root", "ses_other_root"}
	for i, want := range wantSessions {
		event := nextAgentChatEvent(t, events)
		if event.SessionId != want || event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("event %d = %+v, want %s refresh", i, event, want)
		}
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)

	oc.mu.Lock()
	requests := append([]fakeOpenCodeEventRequest(nil), oc.requests...)
	oc.mu.Unlock()
	sawChild, sawGrand, sawOtherLeaf := false, false, false
	for _, req := range requests {
		switch req.Path {
		case "/api/session/ses_child":
			sawChild = true
		case "/api/session/ses_grand":
			sawGrand = true
		case "/api/session/ses_other_leaf":
			sawOtherLeaf = true
		}
	}
	if !sawChild || !sawGrand || !sawOtherLeaf {
		t.Fatalf("session requests = %+v, want parent chain lookups for child, grandchild and other leaf", requests)
	}
}
