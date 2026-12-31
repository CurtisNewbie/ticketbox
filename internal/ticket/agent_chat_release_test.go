// Seam: ticket domain service — attached ticket status projection and Agent Chat link clearing for
// Worker release against temporary SQLite.
package ticket

import (
	"slices"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatAttachedTicketDetailsIncludeTicketStatus(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	followed := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{followed.RecordId}, "ses_status_followed", "@1", "window-1")
	if _, err := Transition(rail, db, followed.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition followed: %v", err)
	}
	ready := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{ready.RecordId}, "ses_status_ready", "@2", "window-2")

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, c := range []struct {
		sessionId string
		status    string
	}{
		{"ses_status_followed", StatusFollowed},
		{"ses_status_ready", StatusReady},
	} {
		var chat *AgentChatEntry
		for i := range chats {
			if chats[i].SessionId == c.sessionId {
				chat = &chats[i]
				break
			}
		}
		if chat == nil || len(chat.AttachedTickets) != 1 || chat.AttachedTickets[0].Status != c.status {
			t.Fatalf("chat %s attachedTickets = %+v, want one ticket with status %q", c.sessionId, chat, c.status)
		}
	}
}

func TestClearAgentChatLinkDetachesReleasedTicketAndKeepsAgentChatRow(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_release_link", "@1", "window-1")
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition followed: %v", err)
	}
	if _, err := Transition(rail, db, tk.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition ready: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_release_link" {
		t.Fatalf("AgentChatSessionId before clear = %q, want ses_release_link", got)
	}
	if chat := findAgentChatBySession(t, rail, db, "ses_release_link"); chat == nil || !slices.Equal(chat.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("chat before clear = %+v, want attached to %s", chat, tk.RecordId)
	}

	if err := ClearAgentChatLink(rail, db, tk.RecordId); err != nil {
		t.Fatalf("ClearAgentChatLink: %v", err)
	}

	if got, err := FindAgentChatSessionId(rail, db, tk.RecordId); err != nil || got != "" {
		t.Fatalf("link after clear = %q, %v; want empty", got, err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "" {
		t.Fatalf("ticket AgentChatSessionId after clear = %q, want empty", got)
	}
	if _, found, err := FindAgentChatRow(rail, db, "ses_release_link"); err != nil || !found {
		t.Fatalf("Agent Chat row after clear found=%v err=%v; want retained", found, err)
	}
	chat := findAgentChatBySession(t, rail, db, "ses_release_link")
	if chat == nil {
		t.Fatal("Agent Chat after clear missing from list")
	}
	if len(chat.AttachedTicketIds) != 0 || len(chat.AttachedTickets) != 0 {
		t.Fatalf("Agent Chat after clear attachments = %v %+v, want empty", chat.AttachedTicketIds, chat.AttachedTickets)
	}
}
