// Seam: ticket domain service — unread Comment state, read marking and startup backfill against a
// real temporary SQLite database.
package ticket

import (
	"testing"

	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

func TestAppendCommentIncrementsUnreadAndMarkReadResetsIt(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	created, err := Create(rail, db, CreateParam{
		Title: "Ticket", Home: "ticketbox", Description: "desc", Status: StatusReady,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.UnreadCommentCount != 0 {
		t.Fatalf("new ticket unreadCommentCount = %d, want 0", created.UnreadCommentCount)
	}

	for _, content := range []string{"first", "second"} {
		if _, err := AppendComment(rail, db, created.RecordId, content); err != nil {
			t.Fatalf("AppendComment %q: %v", content, err)
		}
	}
	entry := findListEntry(t, rail, db, created.RecordId)
	if entry.UnreadCommentCount != 2 {
		t.Fatalf("unreadCommentCount after two appends = %d, want 2", entry.UnreadCommentCount)
	}

	res, err := MarkCommentsRead(rail, db, created.RecordId)
	if err != nil {
		t.Fatalf("MarkCommentsRead: %v", err)
	}
	if res.RecordId != created.RecordId || res.UnreadCommentCount != 0 {
		t.Fatalf("mark read result = %+v, want id %q with 0 unread", res, created.RecordId)
	}
	entry = findListEntry(t, rail, db, created.RecordId)
	if entry.UnreadCommentCount != 0 {
		t.Fatalf("unreadCommentCount after mark read = %d, want 0", entry.UnreadCommentCount)
	}

	if _, err := MarkCommentsRead(rail, db, created.RecordId); err != nil {
		t.Fatalf("repeat MarkCommentsRead: %v", err)
	}
	entry = findListEntry(t, rail, db, created.RecordId)
	if entry.UnreadCommentCount != 0 {
		t.Fatalf("unreadCommentCount after repeat mark read = %d, want 0", entry.UnreadCommentCount)
	}
}

func TestUserAppendAdvancesTotalAndLastReadKeepingUnreadUnchanged(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	created, err := Create(rail, db, CreateParam{
		Title: "Ticket", Home: "ticketbox", Description: "desc", Status: StatusReady,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	readCounts := func(step string) (int, int, int) {
		t.Helper()
		var counts struct {
			CommentCount         *int
			LastReadCommentCount *int
		}
		if err := db.Raw(`SELECT comment_count, last_read_comment_count FROM ticket WHERE record_id = ?`, created.RecordId).Scan(&counts).Error; err != nil {
			t.Fatalf("select counts after %s: %v", step, err)
		}
		total, lastRead := 0, 0
		if counts.CommentCount != nil {
			total = *counts.CommentCount
		}
		if counts.LastReadCommentCount != nil {
			lastRead = *counts.LastReadCommentCount
		}
		return total, lastRead, findListEntry(t, rail, db, created.RecordId).UnreadCommentCount
	}

	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: created.RecordId, Content: "user first", Source: CommentSourceUser}); err != nil {
		t.Fatalf("AppendComment user first: %v", err)
	}
	total, lastRead, unread := readCounts("user first")
	if total != 1 || lastRead != 1 || unread != 0 {
		t.Fatalf("after user first = total %d lastRead %d unread %d, want 1 1 0", total, lastRead, unread)
	}

	if _, err := AppendComment(rail, db, created.RecordId, "agent note"); err != nil {
		t.Fatalf("AppendComment agent: %v", err)
	}
	total, lastRead, unread = readCounts("agent")
	if total != 2 || lastRead != 1 || unread != 1 {
		t.Fatalf("after agent = total %d lastRead %d unread %d, want 2 1 1", total, lastRead, unread)
	}

	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: created.RecordId, Content: "user second", Source: CommentSourceUser}); err != nil {
		t.Fatalf("AppendComment user second: %v", err)
	}
	total, lastRead, unread = readCounts("user second")
	if total != 3 || lastRead != 2 || unread != 1 {
		t.Fatalf("after user second = total %d lastRead %d unread %d, want 3 2 1", total, lastRead, unread)
	}
}

func TestMarkCommentsReadAllowsDoneAndClosedAndRejectsDeleted(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, status := range []string{StatusDone, StatusClosed} {
		t.Run(status, func(t *testing.T) {
			seeded := seedTicket(t, db, status)
			if seeded.UnreadCommentCount != 0 {
				t.Fatalf("seeded unreadCommentCount = %d, want 0", seeded.UnreadCommentCount)
			}
			if _, err := AppendComment(rail, db, seeded.RecordId, "note"); err != nil {
				t.Fatalf("AppendComment: %v", err)
			}
			if _, err := MarkCommentsRead(rail, db, seeded.RecordId); err != nil {
				t.Fatalf("MarkCommentsRead in %s: %v", status, err)
			}
			if got := findListEntry(t, rail, db, seeded.RecordId).UnreadCommentCount; got != 0 {
				t.Fatalf("unreadCommentCount in %s = %d, want 0", status, got)
			}
		})
	}

	deleted := seedTicket(t, db, StatusDraft)
	if _, err := AppendComment(rail, db, deleted.RecordId, "note"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	if _, err := Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := MarkCommentsRead(rail, db, deleted.RecordId); errorCode(err) != ErrCodeTicketReadOnly {
		t.Fatalf("MarkCommentsRead deleted err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketReadOnly)
	}
	if _, err := MarkCommentsRead(rail, db, "424242"); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("MarkCommentsRead unknown err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
	if _, err := MarkCommentsRead(rail, db, "  "); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("MarkCommentsRead blank id err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
}

func TestMarkCommentsReadDoesNotChangeUpdatedAt(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	if _, err := AppendComment(rail, db, seeded.RecordId, "note"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	before := findListEntry(t, rail, db, seeded.RecordId)
	if _, err := MarkCommentsRead(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("MarkCommentsRead: %v", err)
	}
	after := findListEntry(t, rail, db, seeded.RecordId)
	if !after.UpdatedAt.Equal(before.UpdatedAt.Unwrap()) {
		t.Fatalf("updatedAt after mark read = %v, want unchanged %v", after.UpdatedAt, before.UpdatedAt)
	}
}

func TestAutoMigrateBackfillsExistingCommentsAsRead(t *testing.T) {
	db, err := sqlite.NewConn(t.TempDir()+"/legacy.db", false)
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
		deleted numeric NOT NULL DEFAULT 0,
		comments json NOT NULL DEFAULT '[]'
	)`
	if err := db.Exec(legacy).Error; err != nil {
		t.Fatalf("create legacy table: %v", err)
	}
	const legacyComments = `[{"content":"old one","time":1700000000000},{"content":"old two","time":1700000001000}]`
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status, comments) VALUES ('201M9SR9ZX1ACCWSRVHM6RW6PY0', 'old', 'h', 'd', 'done', ?)`, legacyComments).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate legacy table: %v", err)
	}

	entry := findListEntry(t, miso.EmptyRail(), db, "201M9SR9ZX1ACCWSRVHM6RW6PY0")
	if entry.UnreadCommentCount != 0 {
		t.Fatalf("legacy unreadCommentCount = %d, want 0 (existing Comments start read)", entry.UnreadCommentCount)
	}
	var counts struct {
		CommentCount         *int
		LastReadCommentCount *int
	}
	if err := db.Raw(`SELECT comment_count, last_read_comment_count FROM ticket WHERE record_id = ?`, "201M9SR9ZX1ACCWSRVHM6RW6PY0").Scan(&counts).Error; err != nil {
		t.Fatalf("select counts: %v", err)
	}
	if counts.CommentCount == nil || *counts.CommentCount != 2 || counts.LastReadCommentCount == nil || *counts.LastReadCommentCount != 2 {
		t.Fatalf("legacy counts = %+v, want comment_count 2 and last_read_comment_count 2", counts)
	}
}
