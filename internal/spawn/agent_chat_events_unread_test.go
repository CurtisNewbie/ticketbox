// Seam: opencode V2 HTTP/SSE boundary — background event subscriber marking Agent Chat unread
// only on completed non-empty assistant text and pending Question Form creation against a fake
// opencode server.
package spawn

import (
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatEventSubscriberMarksUnreadOnlyOnCompletedAssistantTextAndFormCreated(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	sessions := []string{
		"ses_text", "ses_text_stream", "ses_text_empty", "ses_reason", "ses_tool", "ses_perm",
		"ses_exec", "ses_form_create", "ses_form_reply", "ses_form_cancel", "ses_root", "ses_inactive",
	}
	for _, sessionId := range sessions {
		seedAgentChatRow(t, db, sessionId)
	}
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions["ses_child"] = fakeOpenCodeEventSession{ParentID: "ses_root", Directory: "/work"}
		f.sessions["ses_root"] = fakeOpenCodeEventSession{Directory: "/work"}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.text.started", map[string]any{"sessionID": "ses_text_stream", "assistantMessageID": "msg_0", "ordinal": 0}),
			openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_text_stream", "assistantMessageID": "msg_0", "ordinal": 0, "delta": "Hel"}),
			openCodeSSEFrame(t, "session.text.started", map[string]any{"sessionID": "ses_text", "assistantMessageID": "msg_1", "ordinal": 0}),
			openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_text", "assistantMessageID": "msg_1", "ordinal": 0, "delta": "Hel"}),
			openCodeSSEFrame(t, "session.text.ended", map[string]any{"sessionID": "ses_text", "assistantMessageID": "msg_1", "ordinal": 0, "text": "Hello"}),
			openCodeSSEFrame(t, "session.text.ended", map[string]any{"sessionID": "ses_text_empty", "assistantMessageID": "msg_e", "ordinal": 0, "text": "   "}),
			openCodeSSEFrame(t, "session.reasoning.started", map[string]any{"sessionID": "ses_reason", "assistantMessageID": "msg_2", "ordinal": 0}),
			openCodeSSEFrame(t, "session.reasoning.delta", map[string]any{"sessionID": "ses_reason", "assistantMessageID": "msg_2", "ordinal": 0, "delta": "think"}),
			openCodeSSEFrame(t, "session.reasoning.ended", map[string]any{"sessionID": "ses_reason", "assistantMessageID": "msg_2", "ordinal": 0, "text": "think"}),
			openCodeSSEFrame(t, "session.tool.called", map[string]any{"sessionID": "ses_tool", "assistantMessageID": "msg_3", "id": "call_1", "input": map[string]any{}, "executed": false}),
			openCodeSSEFrame(t, "session.tool.success", map[string]any{"sessionID": "ses_tool", "assistantMessageID": "msg_3", "id": "call_1", "content": []any{}, "executed": true}),
			openCodeSSEFrame(t, "session.tool.input.started", map[string]any{"sessionID": "ses_tool", "assistantMessageID": "msg_3", "id": "call_2", "name": "shell"}),
			openCodeSSEFrame(t, "session.tool.input.delta", map[string]any{"sessionID": "ses_tool", "assistantMessageID": "msg_3", "id": "call_2", "delta": "{"}),
			openCodeSSEFrame(t, "session.tool.input.ended", map[string]any{"sessionID": "ses_tool", "assistantMessageID": "msg_3", "id": "call_2", "text": "{}"}),
			openCodeSSEFrame(t, "session.tool.progress", map[string]any{"sessionID": "ses_tool", "assistantMessageID": "msg_3", "id": "call_2", "metadata": map[string]any{}}),
			openCodeSSEFrame(t, "session.tool.failed", map[string]any{"sessionID": "ses_tool", "assistantMessageID": "msg_3", "id": "call_2", "error": map[string]any{}, "content": []any{}, "executed": false}),
			openCodeSSEFrame(t, "permission.asked", map[string]any{"sessionID": "ses_perm", "id": "perm_1", "action": "read", "resources": []string{"file"}}),
			openCodeSSEFrame(t, "session.execution.started", map[string]any{"sessionID": "ses_exec"}),
			openCodeSSEFrame(t, "form.created", map[string]any{"form": map[string]any{"sessionID": "ses_form_create"}}),
			openCodeSSEFrame(t, "form.replied", map[string]any{"sessionID": "ses_form_reply", "id": "frm_1", "answer": map[string]any{}}),
			openCodeSSEFrame(t, "form.cancelled", map[string]any{"sessionID": "ses_form_cancel", "id": "frm_2"}),
			openCodeSSEFrame(t, "session.execution.succeeded", map[string]any{"sessionID": "ses_inactive"}),
			openCodeSSEFrame(t, "form.created", map[string]any{"form": map[string]any{"sessionID": "ses_child"}}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	expectedUnread := []string{"ses_text", "ses_form_create", "ses_root"}
	seen := map[string]bool{}
	deadline := time.After(3 * time.Second)
	for len(seen) < len(expectedUnread) {
		select {
		case ids := <-changes:
			if len(ids) != 1 {
				t.Fatalf("agent-chats-changed sessionIds = %v, want one session", ids)
			}
			if seen[ids[0]] {
				t.Fatalf("duplicate agent-chats-changed for %s", ids[0])
			}
			if !slices.Contains(expectedUnread, ids[0]) {
				t.Fatalf("unexpected agent-chats-changed session %s", ids[0])
			}
			seen[ids[0]] = true
		case <-deadline:
			t.Fatalf("timed out waiting for unread changes; got %v", seen)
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
	for _, sessionId := range expectedUnread {
		if !bySession[sessionId].Unread {
			t.Fatalf("%s unread = false, want true", sessionId)
		}
	}
	for _, sessionId := range []string{
		"ses_text_stream", "ses_text_empty", "ses_reason", "ses_tool", "ses_perm", "ses_exec",
		"ses_form_reply", "ses_form_cancel", "ses_inactive",
	} {
		if bySession[sessionId].Unread {
			t.Fatalf("%s unread = true, want false", sessionId)
		}
	}
}

func TestAgentChatEventSubscriberDescendantTextEndedDoesNotMarkRootAgentChatUnread(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions["ses_root"] = fakeOpenCodeEventSession{Directory: "/work"}
		f.sessions["ses_child"] = fakeOpenCodeEventSession{ParentID: "ses_root", Directory: "/work"}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.text.ended", map[string]any{"sessionID": "ses_child", "assistantMessageID": "msg_child", "ordinal": 0, "text": "Child answer"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()
	events, unsubscribeEvents := ticket.SubscribeAgentChatEvents()
	defer unsubscribeEvents()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	select {
	case ids := <-changes:
		t.Fatalf("unexpected agent-chats-changed for descendant text: %v", ids)
	case <-time.After(200 * time.Millisecond):
	}
	assertNoAgentChatEvent(t, events, 50*time.Millisecond)

	chats, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, chat := range chats {
		if chat.Unread {
			t.Fatalf("chat %s unread = true after descendant text ended, want false", chat.SessionId)
		}
	}
}

func TestAgentChatEventSubscriberFormReplyAndCancelRefreshRootWithoutMarkingUnread(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions["ses_root"] = fakeOpenCodeEventSession{Directory: "/work"}
		f.sessions["ses_child"] = fakeOpenCodeEventSession{ParentID: "ses_root", Directory: "/work"}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "form.replied", map[string]any{"sessionID": "ses_child", "id": "frm_1", "answer": map[string]any{}}),
			openCodeSSEFrame(t, "form.cancelled", map[string]any{"sessionID": "ses_child", "id": "frm_2"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()
	events, unsubscribeEvents := ticket.SubscribeAgentChatEvents()
	defer unsubscribeEvents()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	for _, name := range []string{"form replied", "form cancelled"} {
		event := nextAgentChatEvent(t, events)
		if event.SessionId != "ses_root" || event.Type != ticket.AgentChatEventRefresh {
			t.Fatalf("%s event = %+v, want ses_root refresh", name, event)
		}
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
	select {
	case ids := <-changes:
		t.Fatalf("unexpected agent-chats-changed for form reply/cancel: %v", ids)
	case <-time.After(100 * time.Millisecond):
	}

	chats, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, chat := range chats {
		if chat.Unread {
			t.Fatalf("chat %s unread = true after form reply/cancel, want false", chat.SessionId)
		}
	}
}
