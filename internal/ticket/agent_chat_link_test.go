// Seam: ticket domain service — persisted Ticket↔Agent Chat link lifecycle, startup backfill and
// Agent Chat attached/removal rules against a real temporary SQLite database.
package ticket

import (
	"slices"
	"testing"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func findDeletedEntry(t *testing.T, rail miso.Rail, db *gorm.DB, id string) Entry {
	t.Helper()
	res, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	for _, entry := range res.Tickets {
		if entry.RecordId == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not returned by ListDeleted", id)
	return Entry{}
}

func findAgentChatBySession(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId string) *AgentChatEntry {
	t.Helper()
	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for i := range chats {
		if chats[i].SessionId == sessionId {
			return &chats[i]
		}
	}
	return nil
}

func TestListLinkedClearedAgentTicketsIncludesDraftWithClearedAttachment(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	draft := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{draft.RecordId}, "ses_draft_cleared", "@1", "window-1")
	if _, err := Transition(rail, db, draft.RecordId, StatusDraft, ""); err != nil {
		t.Fatalf("Transition ready to draft: %v", err)
	}
	entry := findListEntry(t, rail, db, draft.RecordId)
	if entry.AgentAttachment != nil {
		t.Fatalf("draft attachment = %+v, want nil", entry.AgentAttachment)
	}
	if entry.AgentChatSessionId != "ses_draft_cleared" {
		t.Fatalf("draft AgentChatSessionId = %q, want ses_draft_cleared", entry.AgentChatSessionId)
	}

	followed := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{followed.RecordId}, "ses_followed_attached", "@2", "window-2")
	if _, err := Transition(rail, db, followed.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition ready to followed: %v", err)
	}

	got, err := ListLinkedClearedAgentTickets(rail, db)
	if err != nil {
		t.Fatalf("ListLinkedClearedAgentTickets: %v", err)
	}
	want := []LinkedClearedAgentTicket{{TicketId: draft.RecordId, SessionId: "ses_draft_cleared"}}
	if !slices.Equal(got, want) {
		t.Fatalf("linked cleared tickets = %+v, want %+v", got, want)
	}
}

func TestAgentChatLinkLifecycleOnAttachmentRemarkStatusAndDelete(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)

	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_first", "@1", "window-1")
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_first" {
		t.Fatalf("AgentChatSessionId after attachment = %q, want ses_first", got)
	}

	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "session=ses_remark"); err != nil {
		t.Fatalf("Transition followed with remark session: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_remark" {
		t.Fatalf("AgentChatSessionId after followed remark = %q, want ses_remark", got)
	}

	if _, err := Transition(rail, db, tk.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition ready: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_remark" {
		t.Fatalf("AgentChatSessionId after returning ready = %q, want ses_remark", got)
	}

	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_second", "@2", "window-2")
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_second" {
		t.Fatalf("AgentChatSessionId after replacement attachment = %q, want ses_second", got)
	}

	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "no session token"); err != nil {
		t.Fatalf("Transition followed without session: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_second" {
		t.Fatalf("AgentChatSessionId after followed remark without session = %q, want ses_second", got)
	}
	if _, err := Transition(rail, db, tk.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition ready again: %v", err)
	}
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition followed: %v", err)
	}
	if _, err := Transition(rail, db, tk.RecordId, StatusDone, "done"); err != nil {
		t.Fatalf("Transition done: %v", err)
	}
	done := findListEntry(t, rail, db, tk.RecordId)
	if done.AgentAttachment != nil {
		t.Fatalf("done attachment = %+v, want nil", done.AgentAttachment)
	}
	if done.AgentChatSessionId != "ses_second" {
		t.Fatalf("AgentChatSessionId after done = %q, want ses_second", done.AgentChatSessionId)
	}

	if _, err := Delete(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := findDeletedEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "" {
		t.Fatalf("AgentChatSessionId after delete = %q, want empty", got)
	}
	if _, err := Restore(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "" {
		t.Fatalf("AgentChatSessionId after restore = %q, want empty", got)
	}

	closed := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{closed.RecordId}, "ses_closed", "@3", "window-3")
	if _, err := Transition(rail, db, closed.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition closed ticket followed: %v", err)
	}
	if _, err := Transition(rail, db, closed.RecordId, StatusClosed, ""); err != nil {
		t.Fatalf("Transition closed ticket closed: %v", err)
	}
	closedEntry := findListEntry(t, rail, db, closed.RecordId)
	if closedEntry.AgentAttachment != nil {
		t.Fatalf("closed attachment = %+v, want nil", closedEntry.AgentAttachment)
	}
	if closedEntry.AgentChatSessionId != "ses_closed" {
		t.Fatalf("AgentChatSessionId after closed = %q, want ses_closed", closedEntry.AgentChatSessionId)
	}
}

func TestAutoMigrateBackfillsLinksForActiveAttachmentsAndFollowedRemarksButNotDoneTickets(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	active := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{active.RecordId}, "ses_active_backfill", "@1", "window-1")
	remark := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, remark.RecordId, StatusFollowed, "session=ses_remark_backfill"); err != nil {
		t.Fatalf("Transition remark: %v", err)
	}
	done := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{done.RecordId}, "ses_done_backfill", "@2", "window-2")
	if _, err := Transition(rail, db, done.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition done ticket followed: %v", err)
	}
	if _, err := Transition(rail, db, done.RecordId, StatusDone, "done"); err != nil {
		t.Fatalf("Transition done ticket done: %v", err)
	}

	if err := db.Exec("DROP TABLE IF EXISTS " + TableAgentChatTicketLink).Error; err != nil {
		t.Fatalf("drop link table: %v", err)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate backfill: %v", err)
	}

	if got := findListEntry(t, rail, db, active.RecordId).AgentChatSessionId; got != "ses_active_backfill" {
		t.Fatalf("active ticket backfilled link = %q, want ses_active_backfill", got)
	}
	if got := findListEntry(t, rail, db, remark.RecordId).AgentChatSessionId; got != "ses_remark_backfill" {
		t.Fatalf("remark ticket backfilled link = %q, want ses_remark_backfill", got)
	}
	if got := findListEntry(t, rail, db, done.RecordId).AgentChatSessionId; got != "" {
		t.Fatalf("done ticket backfilled link = %q, want empty", got)
	}
}

func TestAgentChatAttachmentLifecycleFollowsLinksAcrossDoneDeleteAndLazyObservation(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_linked_done", "@1", "window")

	chat := findAgentChatBySession(t, rail, db, "ses_linked_done")
	if chat == nil || !slices.Equal(chat.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("chat after attachment = %+v, want attached to %s", chat, tk.RecordId)
	}
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition followed: %v", err)
	}
	if _, err := Transition(rail, db, tk.RecordId, StatusDone, "done"); err != nil {
		t.Fatalf("Transition done: %v", err)
	}
	chat = findAgentChatBySession(t, rail, db, "ses_linked_done")
	if chat == nil || !slices.Equal(chat.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("chat after done = %+v, want linked done ticket still attached", chat)
	}
	if _, err := RemoveAgentChat(rail, db, "ses_linked_done"); errorCode(err) != ErrCodeAgentChatAttached {
		t.Fatalf("remove linked done chat err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatAttached)
	}

	if err := db.Exec("DELETE FROM "+TableAgentChat+" WHERE session_id = ?", "ses_linked_done").Error; err != nil {
		t.Fatalf("delete Agent Chat row: %v", err)
	}
	if present, err := AgentChatSessionPresent(rail, db, "ses_linked_done"); err != nil || !present {
		t.Fatalf("AgentChatSessionPresent linked done session = %v, %v; want true", present, err)
	}
	if observed, err := ObserveAgentChatSession(rail, db, "ses_linked_done"); err != nil || !observed {
		t.Fatalf("ObserveAgentChatSession linked done session = %v, %v; want true", observed, err)
	}
	if chat = findAgentChatBySession(t, rail, db, "ses_linked_done"); chat == nil || !slices.Equal(chat.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("lazy observed chat = %+v, want linked done ticket attached", chat)
	}

	if _, err := Delete(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	chat = findAgentChatBySession(t, rail, db, "ses_linked_done")
	if chat == nil || len(chat.AttachedTicketIds) != 0 {
		t.Fatalf("chat after delete = %+v, want retained with no attached tickets", chat)
	}
	if _, err := RemoveAgentChat(rail, db, "ses_linked_done"); err != nil {
		t.Fatalf("remove detached chat after delete: %v", err)
	}
}

func TestAutoMigrateRestartPreservesNewerRemarkLinkOverActiveAttachment(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_first", "@1", "window-1")
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "session=ses_remark"); err != nil {
		t.Fatalf("Transition followed with remark session: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_remark" {
		t.Fatalf("AgentChatSessionId after remark = %q, want ses_remark", got)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate restart: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_remark" {
		t.Fatalf("AgentChatSessionId after restart = %q, want ses_remark preserved", got)
	}
}

func TestAutoMigrateRestartDoesNotRelinkRestoredTicket(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "session=ses_restore_restart"); err != nil {
		t.Fatalf("Transition followed: %v", err)
	}
	if _, err := Delete(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := Restore(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "" {
		t.Fatalf("AgentChatSessionId after restore = %q, want empty", got)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate restart: %v", err)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "" {
		t.Fatalf("AgentChatSessionId after restart = %q, want empty", got)
	}
}

func TestRestoreLiveTicketNoOpPreservesAgentChatLink(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_keep_on_noop_restore", "@1", "window")

	restored, err := Restore(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Restore live ticket: %v", err)
	}
	if restored.AgentChatSessionId != "ses_keep_on_noop_restore" {
		t.Fatalf("AgentChatSessionId from no-op restore = %q, want ses_keep_on_noop_restore", restored.AgentChatSessionId)
	}
	if got := findListEntry(t, rail, db, tk.RecordId).AgentChatSessionId; got != "ses_keep_on_noop_restore" {
		t.Fatalf("AgentChatSessionId in list after no-op restore = %q, want ses_keep_on_noop_restore", got)
	}
}
