// Seam: exported Agent Chat domain service — lazy observation of attached sessions, lazy unread
// creation and read ensuring against a real temporary SQLite database.
package ticket

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
)

func expectNoSessionChange(t *testing.T, events <-chan []string, label string) {
	t.Helper()
	select {
	case got := <-events:
		t.Fatalf("%s: unexpected agent-chats-changed event: %v", label, got)
	case <-time.After(80 * time.Millisecond):
	}
}

func TestObserveAgentChatSessionLazilyCreatesForAttachedSessionsAndPreservesState(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	stored := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{stored.RecordId}, "ses_lazy_stored", "@1", "window")
	remark := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, remark.RecordId, StatusFollowed, "session=ses_lazy_remark"); err != nil {
		t.Fatalf("Transition remark: %v", err)
	}
	sessionEvents, unsubscribe := SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	observed, err := ObserveAgentChatSession(rail, db, " ses_lazy_stored ")
	if err != nil || !observed {
		t.Fatalf("Observe stored = %v, %v; want true, nil", observed, err)
	}
	expectSessionChange(t, sessionEvents, "store observe", []string{"ses_lazy_stored"})

	observed, err = ObserveAgentChatSession(rail, db, "ses_lazy_stored")
	if err != nil || !observed {
		t.Fatalf("Observe stored repeat = %v, %v; want true, nil", observed, err)
	}
	expectNoSessionChange(t, sessionEvents, "stored repeat")

	observed, err = ObserveAgentChatSession(rail, db, "ses_lazy_remark")
	if err != nil || !observed {
		t.Fatalf("Observe remark = %v, %v; want true, nil", observed, err)
	}
	expectSessionChange(t, sessionEvents, "remark observe", []string{"ses_lazy_remark"})

	if err := MarkAgentChatUnread(rail, db, "ses_lazy_stored"); err != nil {
		t.Fatalf("MarkAgentChatUnread stored: %v", err)
	}
	expectSessionChange(t, sessionEvents, "stored unread", []string{"ses_lazy_stored"})

	first, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats first: %v", err)
	}
	if len(first) != 2 {
		t.Fatalf("chats = %+v, want stored and remark", first)
	}
	var storedChat *AgentChatEntry
	for i := range first {
		if first[i].SessionId == "ses_lazy_stored" {
			storedChat = &first[i]
		}
	}
	if storedChat == nil || !storedChat.Unread || !slices.Equal(storedChat.AttachedTicketIds, []string{stored.RecordId}) {
		t.Fatalf("stored chat = %+v, want unread true attached to %s", storedChat, stored.RecordId)
	}
	createdAt := storedChat.CreatedAt
	time.Sleep(5 * time.Millisecond)

	observed, err = ObserveAgentChatSession(rail, db, "ses_lazy_stored")
	if err != nil || !observed {
		t.Fatalf("Observe stored after unread = %v, %v; want true, nil", observed, err)
	}
	expectNoSessionChange(t, sessionEvents, "stored after unread")

	second, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats second: %v", err)
	}
	if len(second) != 2 {
		t.Fatalf("chats second = %+v, want two rows", second)
	}
	for i := range second {
		if second[i].SessionId == "ses_lazy_stored" {
			if !second[i].Unread || !second[i].CreatedAt.Equal(createdAt.Time) {
				t.Fatalf("stored chat second = %+v, want preserved unread true and createdAt %v", second[i], createdAt)
			}
		}
	}
}

func TestObserveAgentChatSessionConcurrentCreatesOneRowAndNotifiesOnce(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_lazy_race", "@1", "window")
	sessionEvents, unsubscribe := SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if observed, err := ObserveAgentChatSession(rail, db, "ses_lazy_race"); err != nil || !observed {
				t.Errorf("ObserveAgentChatSession = %v, %v; want true, nil", observed, err)
			}
		}()
	}
	wg.Wait()
	expectSessionChange(t, sessionEvents, "concurrent observe", []string{"ses_lazy_race"})
	expectNoSessionChange(t, sessionEvents, "concurrent observe repeat")

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if len(chats) != 1 || chats[0].SessionId != "ses_lazy_race" {
		t.Fatalf("chats = %+v, want one ses_lazy_race row", chats)
	}
}

func TestMarkAgentChatUnreadLazilyCreatesForAttachedAndIgnoresUnattached(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	attached := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{attached.RecordId}, "ses_lazy_unread_attached", "@1", "window")
	remark := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, remark.RecordId, StatusFollowed, "session=ses_lazy_unread_remark"); err != nil {
		t.Fatalf("Transition remark: %v", err)
	}
	detached := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, detached.RecordId, StatusFollowed, "session=ses_lazy_unread_detached"); err != nil {
		t.Fatalf("Transition detached followed: %v", err)
	}
	if _, err := Transition(rail, db, detached.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition detached ready: %v", err)
	}
	deleted := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{deleted.RecordId}, "ses_lazy_unread_deleted", "@2", "window")
	if _, err := Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	sessionEvents, unsubscribeSessions := SubscribeAgentChatChanges()
	t.Cleanup(unsubscribeSessions)
	ticketEvents, unsubscribeTickets := SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribeTickets)

	if err := MarkAgentChatUnread(rail, db, "ses_lazy_unread_attached"); err != nil {
		t.Fatalf("MarkAgentChatUnread attached: %v", err)
	}
	expectSessionChange(t, sessionEvents, "attached unread", []string{"ses_lazy_unread_attached"})
	expectTicketChange(t, ticketEvents, "attached unread", []string{attached.RecordId})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	if err := MarkAgentChatUnread(rail, db, "ses_lazy_unread_remark"); err != nil {
		t.Fatalf("MarkAgentChatUnread remark: %v", err)
	}
	expectSessionChange(t, sessionEvents, "remark unread", []string{"ses_lazy_unread_remark"})
	expectTicketChange(t, ticketEvents, "remark unread", []string{remark.RecordId})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	for _, sessionId := range []string{"ses_lazy_unknown", "ses_lazy_unread_detached", "ses_lazy_unread_deleted"} {
		if err := MarkAgentChatUnread(rail, db, sessionId); err != nil {
			t.Fatalf("MarkAgentChatUnread %s: %v", sessionId, err)
		}
	}
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if len(chats) != 2 {
		t.Fatalf("chats = %+v, want only attached stored and remark sessions", chats)
	}
	for _, chat := range chats {
		if !chat.Unread {
			t.Fatalf("chat = %+v, want unread true", chat)
		}
	}
}

func TestMarkAgentChatReadLazilyEnsuresAttachedRowAndRejectsUnknown(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_lazy_read", "@1", "window")
	sessionEvents, unsubscribe := SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	read, err := MarkAgentChatRead(rail, db, " ses_lazy_read ")
	if err != nil {
		t.Fatalf("MarkAgentChatRead attached: %v", err)
	}
	if read.SessionId != "ses_lazy_read" || read.Unread {
		t.Fatalf("read result = %+v, want ses_lazy_read unread false", read)
	}
	expectSessionChange(t, sessionEvents, "lazy read ensure", []string{"ses_lazy_read"})

	repeat, err := MarkAgentChatRead(rail, db, "ses_lazy_read")
	if err != nil || repeat.SessionId != "ses_lazy_read" || repeat.Unread {
		t.Fatalf("repeat read = %+v, %v; want success unread false", repeat, err)
	}
	expectNoSessionChange(t, sessionEvents, "repeat read")

	if _, err := MarkAgentChatRead(rail, db, "ses_lazy_read_unknown"); errorCode(err) != ErrCodeAgentChatNotFound {
		t.Fatalf("unknown read err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatNotFound)
	}
	if _, err := MarkAgentChatRead(rail, db, "  "); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank read err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if len(chats) != 1 || chats[0].SessionId != "ses_lazy_read" || chats[0].Unread ||
		!slices.Equal(chats[0].AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("chats = %+v, want one read ses_lazy_read attached to %s", chats, tk.RecordId)
	}
	expectNoSessionChange(t, sessionEvents, "list after lazy read")
}
