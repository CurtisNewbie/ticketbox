// Seam: ticket domain service — remarks recorded by the moves into followed and done against a real temporary SQLite database.
package ticket

import (
	"path/filepath"
	"testing"

	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

func TestTransitionRecordsRemarkForFollowedAndDone(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	ready := seedTicket(t, db, StatusReady)

	followed, err := Transition(rail, db, ready.RecordId, StatusFollowed, "  agent takes it  ")
	if err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	if followed.FollowedRemark != "agent takes it" {
		t.Fatalf("followedRemark = %q, want trimmed %q", followed.FollowedRemark, "agent takes it")
	}
	if followed.DoneRemark != "" {
		t.Fatalf("doneRemark = %q, want empty", followed.DoneRemark)
	}

	done, err := Transition(rail, db, ready.RecordId, StatusDone, "finished the work")
	if err != nil {
		t.Fatalf("Transition to done: %v", err)
	}
	if done.DoneRemark != "finished the work" {
		t.Fatalf("doneRemark = %q, want %q", done.DoneRemark, "finished the work")
	}
	if done.FollowedRemark != "agent takes it" {
		t.Fatalf("followedRemark after done = %q, want %q", done.FollowedRemark, "agent takes it")
	}

	stored := ticketThroughList(t, rail, db, ready.RecordId)
	if stored.FollowedRemark != "agent takes it" || stored.DoneRemark != "finished the work" {
		t.Fatalf("stored remarks = %q/%q, want both kept", stored.FollowedRemark, stored.DoneRemark)
	}
}

func TestFollowedRemarkSurvivesLeavingFollowed(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	ready := seedTicket(t, db, StatusReady)

	if _, err := Transition(rail, db, ready.RecordId, StatusFollowed, "first pass"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	back, err := Transition(rail, db, ready.RecordId, StatusReady, "")
	if err != nil {
		t.Fatalf("Transition back to ready: %v", err)
	}
	if back.FollowedRemark != "first pass" {
		t.Fatalf("followedRemark after returning to ready = %q, want %q", back.FollowedRemark, "first pass")
	}

	again, err := Transition(rail, db, ready.RecordId, StatusFollowed, "second pass")
	if err != nil {
		t.Fatalf("Transition to followed again: %v", err)
	}
	if again.FollowedRemark != "second pass" {
		t.Fatalf("followedRemark on re-entry = %q, want %q", again.FollowedRemark, "second pass")
	}

	closed, err := Transition(rail, db, ready.RecordId, StatusClosed, "")
	if err != nil {
		t.Fatalf("Transition to closed: %v", err)
	}
	if closed.FollowedRemark != "second pass" {
		t.Fatalf("followedRemark after closing = %q, want %q", closed.FollowedRemark, "second pass")
	}
}

func TestFollowedRemarkSurvivesDraftMoves(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	ready := seedTicket(t, db, StatusReady)

	if _, err := Transition(rail, db, ready.RecordId, StatusFollowed, "first pass"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	draft, err := Transition(rail, db, ready.RecordId, StatusDraft, "")
	if err != nil {
		t.Fatalf("Transition followed to draft: %v", err)
	}
	if draft.FollowedRemark != "first pass" {
		t.Fatalf("followedRemark after followed to draft = %q, want %q", draft.FollowedRemark, "first pass")
	}
	if _, err := Transition(rail, db, ready.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition draft to ready: %v", err)
	}
	back, err := Transition(rail, db, ready.RecordId, StatusDraft, "")
	if err != nil {
		t.Fatalf("Transition ready to draft: %v", err)
	}
	if back.FollowedRemark != "first pass" {
		t.Fatalf("followedRemark after ready to draft = %q, want %q", back.FollowedRemark, "first pass")
	}
}

func TestDraftMovesAcceptWhitespaceRemark(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	ready := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, ready.RecordId, StatusDraft, "   "); err != nil {
		t.Fatalf("Transition ready to draft with whitespace remark: %v", err)
	}

	followed := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, followed.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	if _, err := Transition(rail, db, followed.RecordId, StatusDraft, "   "); err != nil {
		t.Fatalf("Transition followed to draft with whitespace remark: %v", err)
	}
}

func TestEnteringFollowedWithBlankRemarkRecordsEmpty(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	ready := seedTicket(t, db, StatusReady)

	if _, err := Transition(rail, db, ready.RecordId, StatusFollowed, "old note"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	if _, err := Transition(rail, db, ready.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition back to ready: %v", err)
	}
	again, err := Transition(rail, db, ready.RecordId, StatusFollowed, "   ")
	if err != nil {
		t.Fatalf("Transition to followed with blank remark: %v", err)
	}
	if again.FollowedRemark != "" {
		t.Fatalf("followedRemark = %q, want empty", again.FollowedRemark)
	}
}

func TestRemarkRejectedForOtherTargets(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := []struct {
		from   string
		target string
	}{
		{StatusDraft, StatusReady},
		{StatusDraft, StatusClosed},
		{StatusReady, StatusClosed},
		{StatusReady, StatusDraft},
		{StatusFollowed, StatusReady},
		{StatusFollowed, StatusDraft},
		{StatusFollowed, StatusClosed},
		{StatusClosed, StatusDraft},
	}
	for _, c := range cases {
		t.Run(c.from+" to "+c.target, func(t *testing.T) {
			seeded := seedTicket(t, db, c.from)

			_, err := Transition(rail, db, seeded.RecordId, c.target, "not allowed here")
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("Transition %s to %q err = %v (code %q), want %q", c.from, c.target, err, code, ErrCodeValidationFailed)
			}
			if got := statusThroughList(t, rail, db, seeded.RecordId); got != c.from {
				t.Fatalf("status after rejected transition = %q, want %q", got, c.from)
			}
		})
	}
}

func TestTicketEntryCarriesEmptyRemarks(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	created, err := Create(rail, db, CreateParam{Title: "t", Home: "h", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.FollowedRemark != "" || created.DoneRemark != "" {
		t.Fatalf("remarks = %q/%q, want both empty", created.FollowedRemark, created.DoneRemark)
	}
}

func TestDeleteAndRestoreKeepRemarks(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	ready := seedTicket(t, db, StatusReady)

	if _, err := Transition(rail, db, ready.RecordId, StatusFollowed, "why it is followed"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	if _, err := Transition(rail, db, ready.RecordId, StatusDone, "what was done"); err != nil {
		t.Fatalf("Transition to done: %v", err)
	}
	if _, err := Delete(rail, db, ready.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	deleted, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	if len(deleted.Tickets) != 1 {
		t.Fatalf("deleted tickets = %+v, want one", deleted.Tickets)
	}
	flagged := deleted.Tickets[0]
	if flagged.Status != StatusDone || flagged.FollowedRemark != "why it is followed" || flagged.DoneRemark != "what was done" {
		t.Fatalf("deleted entry = %+v, want done with both remarks", flagged)
	}

	restored, err := Restore(rail, db, ready.RecordId)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored.Status != StatusDone || restored.FollowedRemark != "why it is followed" || restored.DoneRemark != "what was done" {
		t.Fatalf("restored entry = %+v, want done with both remarks", restored)
	}
}

func TestAutoMigrateAddsRemarkColumnsToExistingRows(t *testing.T) {
	db, err := sqlite.NewConn(filepath.Join(t.TempDir(), "legacy.db"), false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	legacy := `CREATE TABLE ticket (
		record_id text(27) PRIMARY KEY,
		title text NOT NULL,
		home text NOT NULL,
		description text NOT NULL DEFAULT '',
		status text NOT NULL,
		trace_id text(32) NOT NULL DEFAULT '',
		created_at datetime,
		created_by text(255) NOT NULL DEFAULT '',
		updated_at datetime,
		updated_by text(255) NOT NULL DEFAULT '',
		deleted numeric NOT NULL DEFAULT 0
	)`
	if err := db.Exec(legacy).Error; err != nil {
		t.Fatalf("create legacy table: %v", err)
	}
	const recordId = "201M9SR9ZX1ACCWSRVHM6RW6PY0"
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status) VALUES (?, 'old', 'h', 'd', 'done')`, recordId).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate legacy table: %v", err)
	}
	stored := ticketThroughList(t, miso.EmptyRail(), db, recordId)
	if stored.FollowedRemark != "" || stored.DoneRemark != "" {
		t.Fatalf("legacy remarks = %q/%q, want both empty", stored.FollowedRemark, stored.DoneRemark)
	}
}
