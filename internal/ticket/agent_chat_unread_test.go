// Seam: exported Agent Chat domain service — unread/read transitions, notification-only-on-change,
// detached rows and remove clearing unread against a real temporary SQLite database.
package ticket

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
)

func expectSessionChange(t *testing.T, events <-chan []string, label string, want []string) {
	t.Helper()
	select {
	case got := <-events:
		if !slices.Equal(got, want) {
			t.Fatalf("%s sessionIds = %v, want %v", label, got, want)
		}
	case <-time.After(time.Second):
		t.Fatalf("%s: no event", label)
	}
}

func expectTicketChange(t *testing.T, events <-chan []string, label string, want []string) {
	t.Helper()
	select {
	case got := <-events:
		if !slices.Equal(got, want) {
			t.Fatalf("%s ticketIds = %v, want %v", label, got, want)
		}
	case <-time.After(time.Second):
		t.Fatalf("%s: no event", label)
	}
}

func expectNoAgentChatEvents(t *testing.T, sessions <-chan []string, tickets <-chan []string) {
	t.Helper()
	select {
	case got := <-sessions:
		t.Fatalf("unexpected agent-chats-changed event: %v", got)
	case got := <-tickets:
		t.Fatalf("unexpected agent-attachments-changed event: %v", got)
	case <-time.After(80 * time.Millisecond):
	}
}

func TestAgentChatUnreadAndReadTransitionsNotifyOnlyOnChange(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_unread", "@1", "window")
	if _, err := ListAgentChats(rail, db); err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	sessionEvents, unsubscribeSessions := SubscribeAgentChatChanges()
	t.Cleanup(unsubscribeSessions)
	ticketEvents, unsubscribeTickets := SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribeTickets)

	if err := MarkAgentChatUnread(rail, db, " ses_unread "); err != nil {
		t.Fatalf("MarkAgentChatUnread: %v", err)
	}
	expectSessionChange(t, sessionEvents, "unread", []string{"ses_unread"})
	expectTicketChange(t, ticketEvents, "unread", []string{tk.RecordId})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats after unread: %v", err)
	}
	if len(chats) != 1 || !chats[0].Unread {
		t.Fatalf("chats after unread = %+v, want unread true", chats)
	}

	if err := MarkAgentChatUnread(rail, db, "ses_unread"); err != nil {
		t.Fatalf("repeat MarkAgentChatUnread: %v", err)
	}
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	read, err := MarkAgentChatRead(rail, db, " ses_unread ")
	if err != nil {
		t.Fatalf("MarkAgentChatRead: %v", err)
	}
	if read.SessionId != "ses_unread" || read.Unread {
		t.Fatalf("read result = %+v, want ses_unread unread false", read)
	}
	expectSessionChange(t, sessionEvents, "read", []string{"ses_unread"})
	expectTicketChange(t, ticketEvents, "read", []string{tk.RecordId})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	chats, err = ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats after read: %v", err)
	}
	if len(chats) != 1 || chats[0].Unread {
		t.Fatalf("chats after read = %+v, want unread false", chats)
	}

	repeat, err := MarkAgentChatRead(rail, db, "ses_unread")
	if err != nil {
		t.Fatalf("repeat MarkAgentChatRead: %v", err)
	}
	if repeat.SessionId != "ses_unread" || repeat.Unread {
		t.Fatalf("repeat read result = %+v, want ses_unread unread false", repeat)
	}
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	if _, err := MarkAgentChatRead(rail, db, "  "); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank read err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	if _, err := MarkAgentChatRead(rail, db, "ses_unknown"); errorCode(err) != ErrCodeAgentChatNotFound {
		t.Fatalf("unknown read err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatNotFound)
	}
	if err := MarkAgentChatUnread(rail, db, "ses_unknown"); err != nil {
		t.Fatalf("unknown unread err = %v, want nil", err)
	}
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)
}

func TestAgentChatUnreadConcurrentWithObservationSerializesAndNotifiesOnce(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_race", "@1", "window")
	if _, err := ListAgentChats(rail, db); err != nil {
		t.Fatalf("ListAgentChats initial: %v", err)
	}
	sessionEvents, unsubscribeSessions := SubscribeAgentChatChanges()
	t.Cleanup(unsubscribeSessions)
	ticketEvents, unsubscribeTickets := SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribeTickets)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := MarkAgentChatUnread(rail, db, "ses_race"); err != nil {
				t.Errorf("MarkAgentChatUnread: %v", err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := ListAgentChats(rail, db); err != nil {
				t.Errorf("ListAgentChats: %v", err)
			}
		}()
	}
	wg.Wait()
	expectSessionChange(t, sessionEvents, "concurrent unread", []string{"ses_race"})
	expectTicketChange(t, ticketEvents, "concurrent unread", []string{tk.RecordId})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats final: %v", err)
	}
	if len(chats) != 1 || chats[0].SessionId != "ses_race" || !chats[0].Unread {
		t.Fatalf("chats final = %+v, want one unread ses_race row", chats)
	}
}

func TestAgentChatDetachedUnreadKeepsRowAndRemoveClearsUnread(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "session=ses_detached"); err != nil {
		t.Fatalf("Transition followed: %v", err)
	}
	if _, err := ListAgentChats(rail, db); err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if _, err := Transition(rail, db, tk.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition ready: %v", err)
	}
	sessionEvents, unsubscribeSessions := SubscribeAgentChatChanges()
	t.Cleanup(unsubscribeSessions)
	ticketEvents, unsubscribeTickets := SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribeTickets)

	if err := MarkAgentChatUnread(rail, db, "ses_detached"); err != nil {
		t.Fatalf("MarkAgentChatUnread detached: %v", err)
	}
	expectSessionChange(t, sessionEvents, "detached unread", []string{"ses_detached"})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)
	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats detached: %v", err)
	}
	if len(chats) != 1 || !chats[0].Unread || len(chats[0].AttachedTicketIds) != 0 {
		t.Fatalf("detached chats = %+v, want unread true with no attached tickets", chats)
	}
	if _, err := MarkAgentChatRead(rail, db, "ses_detached"); err != nil {
		t.Fatalf("MarkAgentChatRead detached: %v", err)
	}
	expectSessionChange(t, sessionEvents, "detached read", []string{"ses_detached"})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)

	if err := MarkAgentChatUnread(rail, db, "ses_detached"); err != nil {
		t.Fatalf("MarkAgentChatUnread before remove: %v", err)
	}
	expectSessionChange(t, sessionEvents, "detached unread before remove", []string{"ses_detached"})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)
	if _, err := RemoveAgentChat(rail, db, "ses_detached"); err != nil {
		t.Fatalf("RemoveAgentChat detached: %v", err)
	}
	expectSessionChange(t, sessionEvents, "remove", []string{"ses_detached"})
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)
	if err := MarkAgentChatUnread(rail, db, "ses_detached"); err != nil {
		t.Fatalf("MarkAgentChatUnread after remove: %v", err)
	}
	expectNoAgentChatEvents(t, sessionEvents, ticketEvents)
	chats, err = ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats after remove: %v", err)
	}
	if len(chats) != 0 {
		t.Fatalf("chats after remove = %+v, want none", chats)
	}
}
