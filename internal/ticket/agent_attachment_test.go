// Seam: ticket domain service — Agent Attachment recording, replacement, orphan cleanup, transition
// clearing and list projection against a real temporary SQLite database.
package ticket

import (
	"slices"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func findListEntry(t *testing.T, rail miso.Rail, db *gorm.DB, id string) Entry {
	t.Helper()
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range res.Tickets {
		if entry.RecordId == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not returned by List", id)
	return Entry{}
}

func recordAttachment(t *testing.T, rail miso.Rail, db *gorm.DB, ids []string, sessionId, windowId, windowName string) {
	t.Helper()
	if err := RecordAgentAttachments(rail, db, RecordAgentAttachmentsParam{
		TicketIds:      ids,
		Agent:          "opencode",
		SessionId:      sessionId,
		TmuxSession:    "dev",
		TmuxWindowId:   windowId,
		TmuxWindowName: windowName,
	}); err != nil {
		t.Fatalf("RecordAgentAttachments: %v", err)
	}
}

func countAgentSpawns(t *testing.T, rail miso.Rail, db *gorm.DB) int {
	t.Helper()
	n, err := dbquery.NewQuery(rail, db).Table(TableAgentSpawn).Count()
	if err != nil {
		t.Fatalf("count agent spawns: %v", err)
	}
	return int(n)
}

func TestRecordAgentAttachmentsSharesOneSpawnAcrossBatch(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	first := seedTicket(t, db, StatusReady)
	second := seedTicket(t, db, StatusReady)

	recordAttachment(t, rail, db, []string{first.RecordId, second.RecordId}, "ses_shared", "@1", "ticketbox-title")

	if got := countAgentSpawns(t, rail, db); got != 1 {
		t.Fatalf("agent spawn rows = %d, want 1 shared row", got)
	}
	attached, err := ListAttachedAgents(rail, db)
	if err != nil {
		t.Fatalf("ListAttachedAgents: %v", err)
	}
	if len(attached) != 1 {
		t.Fatalf("attached agents = %+v, want one shared agent", attached)
	}
	if !slices.Equal(attached[0].TicketIds, []string{first.RecordId, second.RecordId}) {
		t.Fatalf("ticketIds = %v, want both batch tickets", attached[0].TicketIds)
	}
	if attached[0].Agent != "opencode" || attached[0].SessionId != "ses_shared" ||
		attached[0].TmuxSession != "dev" || attached[0].TmuxWindowId != "@1" || attached[0].TmuxWindowName != "ticketbox-title" {
		t.Fatalf("agent spawn = %+v, want recorded fields", attached[0].AgentSpawn)
	}

	for _, id := range []string{first.RecordId, second.RecordId} {
		entry := findListEntry(t, rail, db, id)
		if entry.AgentAttachment == nil {
			t.Fatalf("ticket %s agentAttachment = nil, want attachment", id)
		}
		if entry.AgentAttachment.Agent != "opencode" || entry.AgentAttachment.TmuxSession != "dev" || entry.AgentAttachment.TmuxWindow != "ticketbox-title" {
			t.Fatalf("ticket %s agentAttachment = %+v, want recorded fields", id, entry.AgentAttachment)
		}
		if entry.AgentAttachment.Running {
			t.Fatalf("ticket %s running = true, want cached false before checker", id)
		}
	}
}

func TestRecordAgentAttachmentsReplacesTicketLinkAndDeletesOrphans(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	first := seedTicket(t, db, StatusReady)
	second := seedTicket(t, db, StatusReady)

	recordAttachment(t, rail, db, []string{first.RecordId, second.RecordId}, "ses_1", "@1", "window-1")
	recordAttachment(t, rail, db, []string{first.RecordId}, "ses_2", "@2", "window-2")
	if got := countAgentSpawns(t, rail, db); got != 2 {
		t.Fatalf("agent spawn rows after single respawn = %d, want 2 (shared old still linked, new linked)", got)
	}
	firstEntry := findListEntry(t, rail, db, first.RecordId)
	if firstEntry.AgentAttachment == nil || firstEntry.AgentAttachment.TmuxWindow != "window-2" {
		t.Fatalf("first attachment = %+v, want latest window-2", firstEntry.AgentAttachment)
	}
	secondEntry := findListEntry(t, rail, db, second.RecordId)
	if secondEntry.AgentAttachment == nil || secondEntry.AgentAttachment.TmuxWindow != "window-1" {
		t.Fatalf("second attachment = %+v, want unchanged window-1", secondEntry.AgentAttachment)
	}

	recordAttachment(t, rail, db, []string{second.RecordId}, "ses_3", "@3", "window-3")
	if got := countAgentSpawns(t, rail, db); got != 2 {
		t.Fatalf("agent spawn rows after second respawn = %d, want 2 (old orphan deleted)", got)
	}

	recordAttachment(t, rail, db, []string{first.RecordId, second.RecordId}, "ses_4", "@4", "window-4")
	if got := countAgentSpawns(t, rail, db); got != 1 {
		t.Fatalf("agent spawn rows after batch respawn = %d, want 1 shared row and both old rows deleted", got)
	}
	attached, err := ListAttachedAgents(rail, db)
	if err != nil {
		t.Fatalf("ListAttachedAgents: %v", err)
	}
	if len(attached) != 1 || !slices.Equal(attached[0].TicketIds, []string{first.RecordId, second.RecordId}) {
		t.Fatalf("attached = %+v, want one shared spawn for both tickets", attached)
	}
}

func TestTransitionToFollowedKeepsAgentAttachmentAndClearingTargetsRemoveIt(t *testing.T) {
	cases := []struct {
		name   string
		target string
	}{
		{"done", StatusDone},
		{"ready", StatusReady},
		{"closed", StatusClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newDB(t)
			rail := miso.EmptyRail()
			seeded := seedTicket(t, db, StatusReady)
			recordAttachment(t, rail, db, []string{seeded.RecordId}, "ses_1", "@1", "window")
			before := findListEntry(t, rail, db, seeded.RecordId)

			if _, err := Transition(rail, db, seeded.RecordId, StatusFollowed, ""); err != nil {
				t.Fatalf("Transition to followed: %v", err)
			}
			followed := findListEntry(t, rail, db, seeded.RecordId)
			if followed.AgentAttachment == nil {
				t.Fatalf("attachment cleared on Ready to Followed, want kept")
			}

			if _, err := Transition(rail, db, seeded.RecordId, c.target, ""); err != nil {
				t.Fatalf("Transition to %s: %v", c.target, err)
			}
			after := findListEntry(t, rail, db, seeded.RecordId)
			if after.AgentAttachment != nil {
				t.Fatalf("attachment after moving to %s = %+v, want nil", c.target, after.AgentAttachment)
			}
			if got := countAgentSpawns(t, rail, db); got != 0 {
				t.Fatalf("orphan agent spawn rows after clearing = %d, want 0", got)
			}
			if after.Title != before.Title || after.Home != before.Home || after.Description != before.Description {
				t.Fatalf("ticket fields changed clearing attachment: before %+v, after %+v", before, after)
			}
		})
	}
}

func TestTransitionToDraftClearsAgentAttachmentAndKeepsChatLink(t *testing.T) {
	cases := []struct {
		name        string
		viaFollowed bool
	}{
		{"ready to draft", false},
		{"followed to draft", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newDB(t)
			rail := miso.EmptyRail()
			attachmentEvents, unsubscribeAttachments := SubscribeAgentAttachmentChanges()
			t.Cleanup(unsubscribeAttachments)
			chatEvents, unsubscribeChats := SubscribeAgentChatChanges()
			t.Cleanup(unsubscribeChats)
			seeded := seedTicket(t, db, StatusReady)
			recordAttachment(t, rail, db, []string{seeded.RecordId}, "ses_draft", "@1", "window")
			if c.viaFollowed {
				if _, err := Transition(rail, db, seeded.RecordId, StatusFollowed, ""); err != nil {
					t.Fatalf("Transition to followed: %v", err)
				}
			}
			before := findListEntry(t, rail, db, seeded.RecordId)

			if _, err := Transition(rail, db, seeded.RecordId, StatusDraft, ""); err != nil {
				t.Fatalf("Transition to draft: %v", err)
			}
			after := findListEntry(t, rail, db, seeded.RecordId)
			if after.AgentAttachment != nil {
				t.Fatalf("attachment after moving to draft = %+v, want nil", after.AgentAttachment)
			}
			if got := countAgentSpawns(t, rail, db); got != 0 {
				t.Fatalf("orphan agent spawn rows after moving to draft = %d, want 0", got)
			}
			if after.AgentChatSessionId != "ses_draft" {
				t.Fatalf("AgentChatSessionId after moving to draft = %q, want ses_draft", after.AgentChatSessionId)
			}
			if after.Title != before.Title || after.Home != before.Home || after.Description != before.Description {
				t.Fatalf("ticket fields changed moving to draft: before %+v, after %+v", before, after)
			}
			select {
			case ids := <-attachmentEvents:
				if !slices.Equal(ids, []string{seeded.RecordId}) {
					t.Fatalf("agent-attachments-changed ticketIds = %v, want [%s]", ids, seeded.RecordId)
				}
			case <-time.After(time.Second):
				t.Fatal("no agent-attachments-changed event on moving to draft")
			}
			select {
			case ids := <-chatEvents:
				if !slices.Equal(ids, []string{"ses_draft"}) {
					t.Fatalf("agent-chats-changed sessionIds = %v, want [ses_draft]", ids)
				}
			case <-time.After(time.Second):
				t.Fatal("no agent-chats-changed event on moving to draft")
			}
		})
	}
}

func TestDeleteClearsAgentAttachmentAndRestoreLeavesNone(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{seeded.RecordId}, "ses_1", "@1", "window")

	if _, err := Delete(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := countAgentSpawns(t, rail, db); got != 0 {
		t.Fatalf("orphan agent spawn rows after Delete = %d, want 0", got)
	}
	deleted, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	if len(deleted.Tickets) != 1 || deleted.Tickets[0].AgentAttachment != nil {
		t.Fatalf("deleted entries = %+v, want no attachment", deleted.Tickets)
	}

	if _, err := Restore(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	restored := findListEntry(t, rail, db, seeded.RecordId)
	if restored.AgentAttachment != nil {
		t.Fatalf("restored attachment = %+v, want nil", restored.AgentAttachment)
	}
}

func TestRecordAgentAttachmentsDoesNotChangeTicketFieldsOrUpdatedAt(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	created, err := Create(rail, db, CreateParam{
		Title: "Title", Home: "ticketbox", Description: "desc", Status: StatusReady,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	time.Sleep(10 * time.Millisecond)

	recordAttachment(t, rail, db, []string{created.RecordId}, "ses_1", "@1", "window")

	after := findListEntry(t, rail, db, created.RecordId)
	if after.Title != created.Title || after.Home != created.Home || after.Description != created.Description || after.Status != created.Status {
		t.Fatalf("ticket fields changed by attachment: before %+v, after %+v", created, after)
	}
	if after.UpdatedAt.Compare(created.UpdatedAt) != 0 {
		t.Fatalf("updatedAt = %v, want unchanged %v", after.UpdatedAt, created.UpdatedAt)
	}
}
