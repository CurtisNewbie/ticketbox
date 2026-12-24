// Seam: Spawn checker — opencode V2 session status polling against a fake opencode service,
// asserting checker-observed working/waiting transitions update status and notify without marking
// the Agent Chat unread or clearing an existing unread flag.
package spawn

import (
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func findAgentChatEntry(entries []ticket.AgentChatEntry, sessionId string) *ticket.AgentChatEntry {
	for i := range entries {
		if entries[i].SessionId == sessionId {
			return &entries[i]
		}
	}
	return nil
}

func TestCheckerStatusTransitionsDoNotChangeAgentChatUnread(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Status unread")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_work", tk)
	if _, err := ListAgentChats(rail, db, checker); err != nil {
		t.Fatalf("ListAgentChats initial: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_work", Directory: "/work"}}
		f.active = []string{"ses_work"}
	})

	chatChanges, unsubscribeChat := ticket.SubscribeAgentChatChanges()
	defer unsubscribeChat()
	attachmentChanges, unsubscribeAttachments := ticket.SubscribeAgentAttachmentStateChanges()
	defer unsubscribeAttachments()
	expectTransitionNotifications := func(label string) {
		t.Helper()
		select {
		case ids := <-chatChanges:
			if len(ids) != 1 || ids[0] != "ses_work" {
				t.Fatalf("%s agent-chats-changed ids = %v, want ses_work", label, ids)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: timed out waiting for ses_work agent-chats-changed", label)
		}
		select {
		case ids := <-attachmentChanges:
			if len(ids) != 1 || ids[0] != tk.RecordId {
				t.Fatalf("%s agent-attachments-changed ids = %v, want %s", label, ids, tk.RecordId)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: timed out waiting for %s attachment state change", label, tk.RecordId)
		}
	}

	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus working: %v", err)
	}
	expectTransitionNotifications("working transition")
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats working: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_work")
	if entry == nil || entry.SessionStatus != SessionStatusWorking || entry.SessionStatusLabel != "Working" {
		t.Fatalf("entry after working = %+v, want working label Working", entry)
	}
	if entry.Unread {
		t.Fatalf("entry after working = %+v, want unread false", entry)
	}

	if err := ticket.MarkAgentChatUnread(rail, db, "ses_work"); err != nil {
		t.Fatalf("MarkAgentChatUnread: %v", err)
	}
	select {
	case ids := <-chatChanges:
		if len(ids) != 1 || ids[0] != "ses_work" {
			t.Fatalf("unread mark agent-chats-changed ids = %v, want ses_work", ids)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ses_work agent-chats-changed on unread mark")
	}
	oc.set(func(f *fakeOpenCode) {
		f.formItems["/work"] = []string{"ses_work"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus waiting: %v", err)
	}
	expectTransitionNotifications("waiting transition")
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats waiting: %v", err)
	}
	entry = findAgentChatEntry(entries, "ses_work")
	if entry == nil || entry.SessionStatus != SessionStatusWaiting || entry.SessionStatusLabel != "Waiting" {
		t.Fatalf("entry after waiting = %+v, want waiting label Waiting", entry)
	}
	if !entry.Unread {
		t.Fatalf("entry after waiting = %+v, want existing unread true unchanged", entry)
	}

	if _, err := ticket.MarkAgentChatRead(rail, db, "ses_work"); err != nil {
		t.Fatalf("MarkAgentChatRead: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.formItems["/work"] = nil
		f.active = nil
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus idle: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.active = []string{"ses_work"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus working again: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats working again: %v", err)
	}
	entry = findAgentChatEntry(entries, "ses_work")
	if entry == nil || entry.SessionStatus != SessionStatusWorking || entry.Unread {
		t.Fatalf("entry after working again = %+v, want working and unread false", entry)
	}
}
