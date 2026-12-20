// Seam: Spawn checker — opencode V2 session status polling against a fake opencode service,
// asserting checker-observed working/waiting transitions mark the Agent Chat unread.
package spawn

import (
	"testing"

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

func TestCheckerMarksUnreadOnTransitionToWorkingOrWaiting(t *testing.T) {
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
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus working: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats working: %v", err)
	}
	entry := findAgentChatEntry(entries, "ses_work")
	if entry == nil || entry.SessionStatus != SessionStatusWorking || !entry.Unread {
		t.Fatalf("entry after working = %+v, want working and unread true", entry)
	}

	if _, err := ticket.MarkAgentChatRead(rail, db, "ses_work"); err != nil {
		t.Fatalf("MarkAgentChatRead: %v", err)
	}
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus working repeat: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats working repeat: %v", err)
	}
	entry = findAgentChatEntry(entries, "ses_work")
	if entry == nil || entry.Unread {
		t.Fatalf("entry after repeated working = %+v, want unread false", entry)
	}

	oc.set(func(f *fakeOpenCode) {
		f.formItems["/work"] = []string{"ses_work"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus waiting: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats waiting: %v", err)
	}
	entry = findAgentChatEntry(entries, "ses_work")
	if entry == nil || entry.SessionStatus != SessionStatusWaiting || entry.SessionStatusLabel != "Waiting" || !entry.Unread {
		t.Fatalf("entry after waiting = %+v, want waiting label Waiting and unread true", entry)
	}

	if _, err := ticket.MarkAgentChatRead(rail, db, "ses_work"); err != nil {
		t.Fatalf("MarkAgentChatRead waiting: %v", err)
	}
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus waiting repeat: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats waiting repeat: %v", err)
	}
	entry = findAgentChatEntry(entries, "ses_work")
	if entry == nil || entry.Unread {
		t.Fatalf("entry after repeated waiting = %+v, want unread false", entry)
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
	if entry == nil || !entry.Unread {
		t.Fatalf("entry after working again = %+v, want unread true", entry)
	}
}
