// Seam: opencode V2 HTTP/SSE boundary and checker — lazy Agent Chat observation for an attached
// session before any Agents tab list call, against fake opencode and temporary SQLite.
package spawn

import (
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatEventSubscriberLazilyObservesAttachedSessionBeforeList(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	tk := createSpawnFixtureTicket(t, rail, db, "Lazy event")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{tk.RecordId},
		Agent:          AgentOpencode,
		SessionId:      "ses_lazy_event",
		TmuxSession:    "dev",
		TmuxWindowId:   "@lazy",
		TmuxWindowName: "lazy",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_lazy_event", "assistantMessageID": "msg_1", "ordinal": 0, "delta": "Hel"}),
			openCodeSSEFrame(t, "session.text.delta", map[string]any{"sessionID": "ses_unknown_lazy", "assistantMessageID": "msg_x", "ordinal": 0, "delta": "hidden"}),
			openCodeSSEFrame(t, "session.text.ended", map[string]any{"sessionID": "ses_lazy_event", "assistantMessageID": "msg_1", "ordinal": 0, "text": "Hello"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribeEvents := ticket.SubscribeAgentChatEvents()
	t.Cleanup(unsubscribeEvents)
	changes, unsubscribeChanges := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribeChanges)
	attachments, unsubscribeAttachments := ticket.SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribeAttachments)
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	first := nextAgentChatEvent(t, events)
	if first.SessionId != "ses_lazy_event" || first.Type != ticket.AgentChatEventDelta || first.Delta != "Hel" {
		t.Fatalf("first event = %+v, want ses_lazy_event delta Hel", first)
	}
	second := nextAgentChatEvent(t, events)
	if second.SessionId != "ses_lazy_event" || second.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("second event = %+v, want ses_lazy_event refresh", second)
	}
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)

	sawChat := false
	sawAttachment := false
	deadline := time.After(time.Second)
	for !sawChat || !sawAttachment {
		select {
		case ids := <-changes:
			if slices.Contains(ids, "ses_lazy_event") {
				sawChat = true
			}
		case ids := <-attachments:
			if slices.Contains(ids, tk.RecordId) {
				sawAttachment = true
			}
		case <-deadline:
			t.Fatalf("timed out waiting for lazy session notifications; chats=%v attachments=%v", sawChat, sawAttachment)
		}
	}

	chats, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	var lazyChat *ticket.AgentChatEntry
	for i := range chats {
		if chats[i].SessionId == "ses_lazy_event" {
			lazyChat = &chats[i]
		}
		if chats[i].SessionId == "ses_unknown_lazy" {
			t.Fatalf("chats = %+v, unknown session must not be observed", chats)
		}
	}
	if lazyChat == nil || !lazyChat.Unread || !slices.Equal(lazyChat.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("lazy chat = %+v, want unread true attached to %s", lazyChat, tk.RecordId)
	}
}

func TestCheckerObservesAttachedSessionWithoutPriorList(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Lazy checker")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_lazy_checker", tk)
	changes, unsubscribeChanges := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribeChanges)
	attachments, unsubscribeAttachments := ticket.SubscribeAgentAttachmentStateChanges()
	t.Cleanup(unsubscribeAttachments)
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_lazy_checker", Directory: "/work"}}
		f.active = []string{"ses_lazy_checker"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	sawChat := false
	sawAttachment := false
	deadline := time.After(time.Second)
	for !sawChat || !sawAttachment {
		select {
		case ids := <-changes:
			if slices.Contains(ids, "ses_lazy_checker") {
				sawChat = true
			}
		case ids := <-attachments:
			if slices.Contains(ids, tk.RecordId) {
				sawAttachment = true
			}
		case <-deadline:
			t.Fatalf("timed out waiting for checker lazy notifications; chats=%v attachments=%v", sawChat, sawAttachment)
		}
	}

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_lazy_checker")
	if entry == nil || entry.Unread || !slices.Equal(entry.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry = %+v, want unread false attached to %s", entry, tk.RecordId)
	}
}
