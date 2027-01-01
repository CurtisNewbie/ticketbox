// Seam: opencode V2 HTTP/SSE boundary — permission events mapped to their owning root Agent Chat
// unread and refresh notifications through the fake opencode session parent chain.
package spawn

import (
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatEventSubscriberMarksUnreadOnPermissionAskedAndRefreshesOnPermissionReplied(t *testing.T) {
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
			openCodeSSEFrame(t, "permission.asked", map[string]any{"id": "perm_child", "sessionID": "ses_child", "action": "bash"}),
			openCodeSSEFrame(t, "permission.replied", map[string]any{"sessionID": "ses_grand", "requestID": "perm_child", "reply": "once"}),
			openCodeSSEFrame(t, "permission.asked", map[string]any{"id": "perm_other", "sessionID": "ses_other_leaf", "action": "read"}),
			openCodeSSEFrame(t, "permission.asked", map[string]any{"id": "perm_unrelated", "sessionID": "ses_unrelated", "action": "read"}),
			openCodeSSEFrame(t, "permission.asked", map[string]any{"id": "perm_x", "sessionID": "ses_unknown", "action": "read"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	changes, unsubscribeChanges := ticket.SubscribeAgentChatChanges()
	defer unsubscribeChanges()
	events, unsubscribeEvents := ticket.SubscribeAgentChatEvents()
	defer unsubscribeEvents()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	first := nextAgentChatEvent(t, events)
	if first.SessionId != "ses_root" || first.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("first event = %+v, want ses_root refresh", first)
	}
	counts := map[string]int{"ses_root": 1}
	for i := 0; i < 2; i++ {
		event := nextAgentChatEvent(t, events)
		if event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("event %d = %+v, want refresh", i+1, event)
		}
		counts[event.SessionId]++
	}
	if counts["ses_root"] != 2 || counts["ses_other_root"] != 1 || len(counts) != 2 {
		t.Fatalf("refresh sessions = %v, want two immediate ses_root refreshes plus one ses_other_root", counts)
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)

	for _, want := range []string{"ses_root", "ses_other_root"} {
		select {
		case ids := <-changes:
			if len(ids) != 1 || ids[0] != want {
				t.Fatalf("agent-chats-changed = %v, want [%s]", ids, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for agent-chats-changed %s", want)
		}
	}
	select {
	case ids := <-changes:
		t.Fatalf("unexpected extra agent-chats-changed event: %v", ids)
	case <-time.After(150 * time.Millisecond):
	}

	chats, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	bySession := make(map[string]ticket.AgentChatEntry, len(chats))
	for _, chat := range chats {
		bySession[chat.SessionId] = chat
	}
	for _, sessionId := range []string{"ses_root", "ses_other_root"} {
		if !bySession[sessionId].Unread {
			t.Fatalf("%s unread = false, want true after permission.asked", sessionId)
		}
	}
	if bySession["ses_unrelated"].Unread {
		t.Fatal("ses_unrelated unread = true, want false without Agent Chat parent link")
	}
}
