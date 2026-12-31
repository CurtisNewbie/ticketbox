// Seam: ticket domain service — comment append and list rules against a real temporary SQLite database.
package ticket

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestAppendCommentDefaultsSourceAgentAndAssignsStableId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	created, err := AppendComment(rail, db, seeded.RecordId, "first")
	if err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	createdFields := jsonFields(t, created)
	if createdFields["source"] != "agent" {
		t.Fatalf("source = %v, want %q", createdFields["source"], "agent")
	}
	createdId, _ := createdFields["id"].(string)
	if createdId == "" {
		t.Fatalf("id = %v, want generated id", createdFields["id"])
	}

	second, err := AppendComment(rail, db, seeded.RecordId, "second")
	if err != nil {
		t.Fatalf("AppendComment second: %v", err)
	}
	secondFields := jsonFields(t, second)
	secondId, _ := secondFields["id"].(string)
	if secondId == "" || secondId == createdId {
		t.Fatalf("second id = %q, want non-empty id distinct from %q", secondId, createdId)
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	rawList, err := json.Marshal(comments)
	if err != nil {
		t.Fatalf("marshal comments: %v", err)
	}
	var stored []map[string]any
	if err := json.Unmarshal(rawList, &stored); err != nil {
		t.Fatalf("unmarshal comments: %v", err)
	}
	if len(stored) != 2 {
		t.Fatalf("comments = %v, want two", stored)
	}
	if stored[0]["id"] != secondId || stored[0]["source"] != "agent" {
		t.Fatalf("newest comment = %v, want id %q source agent", stored[0], secondId)
	}
	if stored[1]["id"] != createdId || stored[1]["source"] != "agent" {
		t.Fatalf("older comment = %v, want id %q source agent", stored[1], createdId)
	}
}

func jsonFields(t *testing.T, value any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return fields
}

func TestAppendCommentAcceptsUserSource(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	created, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: seeded.RecordId, Content: "from user", Source: "user"})
	if err != nil {
		t.Fatalf("AppendComment user: %v", err)
	}
	if fields := jsonFields(t, created); fields["source"] != "user" {
		t.Fatalf("source = %v, want %q", fields["source"], "user")
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("comments = %+v, want one", comments)
	}
	if fields := jsonFields(t, comments[0]); fields["source"] != "user" {
		t.Fatalf("stored source = %v, want %q", fields["source"], "user")
	}
}

func TestAppendCommentRejectsInvalidSource(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	for _, source := range []string{"bot", "Agent", "user-agent"} {
		t.Run(source, func(t *testing.T) {
			_, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: seeded.RecordId, Content: "note", Source: source})
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("AppendComment source %q err = %v (code %q), want %q", source, err, code, ErrCodeValidationFailed)
			}
		})
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 0 {
		t.Fatalf("comments = %+v, want none after rejected sources", comments)
	}
}

func TestAppendCommentStoresTrimmedCommentAndReturnsServerTime(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	before := atom.Now()
	created, err := AppendComment(rail, db, seeded.RecordId, "  first note  ")
	if err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	after := atom.Now()
	if created.Content != "first note" {
		t.Fatalf("content = %q, want trimmed %q", created.Content, "first note")
	}
	if created.Time.IsZero() {
		t.Fatal("comment time is zero, want server time")
	}
	if created.Time.Before(before) || created.Time.After(after) {
		t.Fatalf("time = %v, want between %v and %v", created.Time, before, after)
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("comments = %+v, want one", comments)
	}
	if comments[0].Content != "first note" {
		t.Fatalf("stored content = %q, want %q", comments[0].Content, "first note")
	}
	if comments[0].Time.UnixMilli() != created.Time.UnixMilli() {
		t.Fatalf("stored time = %v, want %v", comments[0].Time, created.Time)
	}
}

func TestAppendCommentRejectsBlankContentBeforeLookup(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	for _, content := range []string{"", "   ", "\t\n"} {
		t.Run("unknown id "+content, func(t *testing.T) {
			_, err := AppendComment(rail, db, "424242", content)
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("AppendComment blank content on unknown id err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
			}
		})
		t.Run("existing id "+content, func(t *testing.T) {
			_, err := AppendComment(rail, db, seeded.RecordId, content)
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("AppendComment blank content err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
			}
		})
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 0 {
		t.Fatalf("comments = %+v, want none after rejected appends", comments)
	}
}

func TestAppendCommentRejectsDeletedTicket(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)
	if _, err := Delete(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := AppendComment(rail, db, seeded.RecordId, "note")
	if code := errorCode(err); code != ErrCodeTicketReadOnly {
		t.Fatalf("AppendComment on deleted ticket err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 0 {
		t.Fatalf("comments = %+v, want none after rejected append", comments)
	}
}

func TestAppendCommentUnknownId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	_, err := AppendComment(rail, db, "424242", "note")
	if code := errorCode(err); code != ErrCodeTicketNotFound {
		t.Fatalf("AppendComment unknown id err = %v (code %q), want %q", err, code, ErrCodeTicketNotFound)
	}
}

func TestAppendCommentAcceptsEveryNonDeletedStatus(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, status := range []string{StatusDraft, StatusReady, StatusFollowed, StatusDone, StatusClosed} {
		t.Run(status, func(t *testing.T) {
			seeded := seedTicket(t, db, status)
			created, err := AppendComment(rail, db, seeded.RecordId, "  "+status+" note  ")
			if err != nil {
				t.Fatalf("AppendComment in status %s: %v", status, err)
			}
			if created.Content != status+" note" {
				t.Fatalf("content = %q, want %q", created.Content, status+" note")
			}
			comments, err := ListComments(rail, db, seeded.RecordId)
			if err != nil {
				t.Fatalf("ListComments: %v", err)
			}
			if len(comments) != 1 || comments[0].Content != status+" note" {
				t.Fatalf("comments = %+v, want one comment %q", comments, status+" note")
			}
		})
	}
}

func TestAppendCommentHasNoLengthCap(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	long := strings.Repeat("x", 26000)

	created, err := AppendComment(rail, db, seeded.RecordId, long)
	if err != nil {
		t.Fatalf("AppendComment long content: %v", err)
	}
	if created.Content != long {
		t.Fatalf("content length = %d, want %d", len(created.Content), len(long))
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Content != long {
		t.Fatalf("stored comment length = %d, want %d", len(comments[0].Content), len(long))
	}
}

func TestListCommentsReturnsNewestFirst(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	for _, content := range []string{"first", "second", "third"} {
		if _, err := AppendComment(rail, db, seeded.RecordId, content); err != nil {
			t.Fatalf("AppendComment %q: %v", content, err)
		}
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	want := []string{"third", "second", "first"}
	if len(comments) != len(want) {
		t.Fatalf("comments = %+v, want %v", comments, want)
	}
	for i, content := range want {
		if comments[i].Content != content {
			t.Fatalf("comments[%d] = %q, want %q (newest first)", i, comments[i].Content, content)
		}
	}
}

func TestListCommentsEmptyArrayForTicketWithoutComments(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if comments == nil {
		t.Fatal("comments = nil, want empty array")
	}
	if len(comments) != 0 {
		t.Fatalf("comments = %+v, want empty", comments)
	}
}

func TestListCommentsAllowsDeletedTicket(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	if _, err := AppendComment(rail, db, seeded.RecordId, "before delete"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	if _, err := Delete(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments deleted: %v", err)
	}
	if len(comments) != 1 || comments[0].Content != "before delete" {
		t.Fatalf("comments = %+v, want the comment before delete", comments)
	}
}

func TestListCommentsTrimsIdAndRejectsBlankUnknownId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	for _, id := range []string{"", "   ", "\t\n"} {
		t.Run("blank id "+id, func(t *testing.T) {
			_, err := ListComments(rail, db, id)
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("ListComments %q err = %v (code %q), want %q", id, err, code, ErrCodeValidationFailed)
			}
		})
	}
	t.Run("unknown id", func(t *testing.T) {
		_, err := ListComments(rail, db, "424242")
		if code := errorCode(err); code != ErrCodeTicketNotFound {
			t.Fatalf("ListComments unknown err = %v (code %q), want %q", err, code, ErrCodeTicketNotFound)
		}
	})
	t.Run("trimmed id", func(t *testing.T) {
		comments, err := ListComments(rail, db, "  "+seeded.RecordId+"  ")
		if err != nil {
			t.Fatalf("ListComments trimmed: %v", err)
		}
		if len(comments) != 0 {
			t.Fatalf("comments = %+v, want none", comments)
		}
	})
}

func TestAppendCommentWithImagesTrimsTicketIdAndRejectsBlankTicketId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	for _, id := range []string{"", "   ", "\t\n"} {
		t.Run("blank id "+id, func(t *testing.T) {
			_, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: id, Content: "note"})
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("AppendCommentWithImages %q err = %v (code %q), want %q", id, err, code, ErrCodeValidationFailed)
			}
		})
	}
	created, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: "  " + seeded.RecordId + "  ",
		Content:  "  trimmed  ",
		Source:   CommentSourceUser,
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages trimmed: %v", err)
	}
	if created.Content != "trimmed" || created.Source != CommentSourceUser {
		t.Fatalf("created = %+v, want trimmed content and user source", created)
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Id != created.Id {
		t.Fatalf("comments = %+v, want comment %q", comments, created.Id)
	}
}

func TestCommentSourceLabelDerivedFromServerTableAndNotStored(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	agent, err := AppendComment(rail, db, seeded.RecordId, "agent note")
	if err != nil {
		t.Fatalf("AppendComment agent: %v", err)
	}
	if fields := jsonFields(t, agent); fields["source"] != CommentSourceAgent || fields["sourceLabel"] != "Agent" {
		t.Fatalf("agent comment fields = %v, want source agent sourceLabel Agent", fields)
	}

	user, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: seeded.RecordId,
		Content:  "user note",
		Source:   CommentSourceUser,
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages user: %v", err)
	}
	if fields := jsonFields(t, user); fields["source"] != CommentSourceUser || fields["sourceLabel"] != "User" {
		t.Fatalf("user comment fields = %v, want source user sourceLabel User", fields)
	}

	updated, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  seeded.RecordId,
		CommentId: user.Id,
		Content:   "edited user note",
	})
	if err != nil {
		t.Fatalf("UpdateComment: %v", err)
	}
	if fields := jsonFields(t, updated); fields["source"] != CommentSourceUser || fields["sourceLabel"] != "User" {
		t.Fatalf("updated comment fields = %v, want source user sourceLabel User", fields)
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 2 {
		t.Fatalf("comments = %+v, want two", comments)
	}
	if fields := jsonFields(t, comments[0]); fields["id"] != user.Id || fields["sourceLabel"] != "User" {
		t.Fatalf("newest listed comment = %v, want user comment with sourceLabel User", fields)
	}
	if fields := jsonFields(t, comments[1]); fields["id"] != agent.Id || fields["sourceLabel"] != "Agent" {
		t.Fatalf("older listed comment = %v, want agent comment with sourceLabel Agent", fields)
	}

	var raw string
	if err := db.Raw(`SELECT comments FROM ticket WHERE record_id = ?`, seeded.RecordId).Scan(&raw).Error; err != nil {
		t.Fatalf("select stored comments: %v", err)
	}
	if strings.Contains(raw, "sourceLabel") {
		t.Fatalf("stored comments = %s, want sourceLabel not persisted", raw)
	}

	const unknownRaw = `[{"id":"c-bot","content":"legacy bot","time":1700000000000,"source":"bot"}]`
	if err := db.Exec(`UPDATE ticket SET comments = ? WHERE record_id = ?`, unknownRaw, seeded.RecordId).Error; err != nil {
		t.Fatalf("write legacy unknown source: %v", err)
	}
	legacy, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments unknown source: %v", err)
	}
	if len(legacy) != 1 {
		t.Fatalf("legacy comments = %+v, want one", legacy)
	}
	if fields := jsonFields(t, legacy[0]); fields["source"] != "bot" || fields["sourceLabel"] != "bot" {
		t.Fatalf("unknown source comment fields = %v, want raw source label bot", fields)
	}
}

func TestAppendCommentOnlyChangesCommentsColumn(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)
	if _, err := Transition(rail, db, seeded.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition to ready: %v", err)
	}
	if _, err := Transition(rail, db, seeded.RecordId, StatusFollowed, "why it is followed"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	before := ticketThroughList(t, rail, db, seeded.RecordId)
	time.Sleep(10 * time.Millisecond)

	if _, err := AppendComment(rail, db, seeded.RecordId, "extra note"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	after := ticketThroughList(t, rail, db, seeded.RecordId)
	if !after.UpdatedAt.Equal(before.UpdatedAt.Unwrap()) {
		t.Fatalf("updatedAt = %v, want unchanged %v", after.UpdatedAt, before.UpdatedAt)
	}
	if after.Title != before.Title || after.Home != before.Home || after.Description != before.Description {
		t.Fatalf("fields = %+v, want unchanged %+v", after, before)
	}
	if after.Status != before.Status || after.FollowedRemark != before.FollowedRemark || after.DoneRemark != before.DoneRemark {
		t.Fatalf("status/remarks = %+v, want unchanged %+v", after, before)
	}
	if after.CreatedAt.UnixMilli() != before.CreatedAt.UnixMilli() {
		t.Fatalf("createdAt = %v, want unchanged %v", after.CreatedAt, before.CreatedAt)
	}
	if after.Editable != before.Editable || after.Deletable != before.Deletable || after.Restorable != before.Restorable {
		t.Fatalf("flags = %+v, want unchanged %+v", after, before)
	}
}

func TestCommentsSurviveStatusUpdateDeleteAndRestore(t *testing.T) {
	db := newDBWithHomes(t, "home")
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	if _, err := AppendComment(rail, db, seeded.RecordId, "keep me"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	check := func(step string) {
		t.Helper()
		comments, err := ListComments(rail, db, seeded.RecordId)
		if err != nil {
			t.Fatalf("ListComments after %s: %v", step, err)
		}
		if len(comments) != 1 || comments[0].Content != "keep me" {
			t.Fatalf("comments after %s = %+v, want kept comment", step, comments)
		}
	}

	if _, err := Update(rail, db, UpdateParam{RecordId: seeded.RecordId, Title: "Edited", Home: "home", Description: "desc"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	check("update")
	if _, err := Transition(rail, db, seeded.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition ready: %v", err)
	}
	check("status")
	if _, err := Delete(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	check("delete")
	if _, err := Restore(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	check("restore")
}

func TestKeywordSearchIgnoresCommentContent(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	if _, err := AppendComment(rail, db, seeded.RecordId, "uniquecommentword"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}

	res, err := List(rail, db, ListParam{Keyword: "uniquecommentword"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 0 || len(res.Tickets) != 0 {
		t.Fatalf("search matched comments = %+v, want none", res)
	}
	res, err = List(rail, db, ListParam{Keyword: "ticket"})
	if err != nil {
		t.Fatalf("List title: %v", err)
	}
	if res.Total != 1 || len(res.Tickets) != 1 || res.Tickets[0].RecordId != seeded.RecordId {
		t.Fatalf("title search = %+v, want the ticket", res)
	}
}

func TestAutoMigrateBackfillsCommentIdsAndAgentSourceWithoutChangingCountsOrUpdatedAt(t *testing.T) {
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
		followed_remark text NOT NULL DEFAULT '',
		done_remark text NOT NULL DEFAULT '',
		trace_id text(32) NOT NULL DEFAULT '',
		created_at datetime,
		created_by text(255) NOT NULL DEFAULT '',
		updated_at datetime,
		updated_by text(255) NOT NULL DEFAULT '',
		deleted numeric NOT NULL DEFAULT 0,
		comments json NOT NULL DEFAULT '[]',
		comment_count integer,
		last_read_comment_count integer,
		agent_spawn_id text(27)
	)`
	if err := db.Exec(legacy).Error; err != nil {
		t.Fatalf("create legacy table: %v", err)
	}
	const legacyId = "201M9SR9ZX1ACCWSRVHM6RW6PY0"
	const legacyComments = `[{"content":"old one","time":1700000000000},{"content":"old two","time":1700000001000}]`
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status, comments, comment_count, last_read_comment_count, updated_at) VALUES (?, 'old', 'h', 'd', 'ready', ?, 2, 1, '2024-01-02 03:04:05.123')`, legacyId, legacyComments).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	readState := func() (string, int, int) {
		t.Helper()
		var row struct {
			UpdatedAt string `gorm:"column:updated_at"`
			Count     int    `gorm:"column:comment_count"`
			LastRead  int    `gorm:"column:last_read_comment_count"`
		}
		if err := db.Raw(`SELECT updated_at, comment_count, last_read_comment_count FROM ticket WHERE record_id = ?`, legacyId).Scan(&row).Error; err != nil {
			t.Fatalf("select state: %v", err)
		}
		return row.UpdatedAt, row.Count, row.LastRead
	}
	beforeUpdated, beforeCount, beforeLastRead := readState()

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate legacy table: %v", err)
	}

	comments, err := ListComments(miso.EmptyRail(), db, legacyId)
	if err != nil {
		t.Fatalf("ListComments legacy row: %v", err)
	}
	if len(comments) != 2 {
		t.Fatalf("comments = %+v, want two", comments)
	}
	if comments[0].Content != "old one" || comments[1].Content != "old two" {
		t.Fatalf("comments = %+v, want original content and order", comments)
	}
	if comments[0].Time.UnixMilli() != 1700000000000 || comments[1].Time.UnixMilli() != 1700000001000 {
		t.Fatalf("comment times = %v, %v, want original times", comments[0].Time, comments[1].Time)
	}
	if comments[0].Id == "" || comments[1].Id == "" || comments[0].Id == comments[1].Id {
		t.Fatalf("comment ids = %q, %q, want two distinct generated ids", comments[0].Id, comments[1].Id)
	}
	if comments[0].Source != CommentSourceAgent || comments[1].Source != CommentSourceAgent {
		t.Fatalf("comment sources = %q, %q, want %q", comments[0].Source, comments[1].Source, CommentSourceAgent)
	}

	afterUpdated, afterCount, afterLastRead := readState()
	if afterUpdated != beforeUpdated || afterCount != beforeCount || afterLastRead != beforeLastRead {
		t.Fatalf("state after migration = updatedAt %q count %d lastRead %d, want unchanged %q %d %d",
			afterUpdated, afterCount, afterLastRead, beforeUpdated, beforeCount, beforeLastRead)
	}
	if afterCount != 2 || afterLastRead != 1 {
		t.Fatalf("counts = %d/%d, want legacy counts 2/1 unchanged", afterCount, afterLastRead)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("second AutoMigrate: %v", err)
	}
	again, err := ListComments(miso.EmptyRail(), db, legacyId)
	if err != nil {
		t.Fatalf("ListComments after second migrate: %v", err)
	}
	if again[0].Id != comments[0].Id || again[1].Id != comments[1].Id {
		t.Fatalf("ids after second migration = %q, %q, want stable %q, %q",
			again[0].Id, again[1].Id, comments[0].Id, comments[1].Id)
	}
}

func TestAutoMigrateAddsCommentsDefaultEmptyArray(t *testing.T) {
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
	const legacyId = "201M9SR9ZX1ACCWSRVHM6RW6PY0"
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status) VALUES (?, 'old', 'h', 'd', 'done')`, legacyId).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate legacy table: %v", err)
	}

	var got string
	if err := db.Raw(`SELECT comments FROM ticket WHERE record_id = ?`, legacyId).Scan(&got).Error; err != nil {
		t.Fatalf("select legacy comments: %v", err)
	}
	if got != "[]" {
		t.Fatalf("legacy comments default = %q, want %q", got, "[]")
	}

	const rawId = "201M9SR9ZX1ACCWSRVHM6RW6PY1"
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status) VALUES (?, 'raw', 'h', 'd', 'draft')`, rawId).Error; err != nil {
		t.Fatalf("insert raw row omitting comments: %v", err)
	}
	if err := db.Raw(`SELECT comments FROM ticket WHERE record_id = ?`, rawId).Scan(&got).Error; err != nil {
		t.Fatalf("select raw comments: %v", err)
	}
	if got != "[]" {
		t.Fatalf("raw insert comments default = %q, want %q", got, "[]")
	}

	comments, err := ListComments(miso.EmptyRail(), db, legacyId)
	if err != nil {
		t.Fatalf("ListComments legacy row: %v", err)
	}
	if comments == nil || len(comments) != 0 {
		t.Fatalf("legacy comments = %+v, want empty array", comments)
	}
}

func TestConcurrentAppendsKeepEveryComment(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	const attempts = 8
	var wg sync.WaitGroup
	errsCh := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := AppendComment(rail, db, seeded.RecordId, fmt.Sprintf("note %d", i))
			errsCh <- err
		}(i)
	}
	wg.Wait()
	close(errsCh)
	for err := range errsCh {
		if err != nil {
			t.Fatalf("AppendComment: %v", err)
		}
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != attempts {
		t.Fatalf("comments = %d, want %d", len(comments), attempts)
	}
	seen := make(map[string]bool, attempts)
	for _, comment := range comments {
		seen[comment.Content] = true
	}
	for i := 0; i < attempts; i++ {
		if !seen[fmt.Sprintf("note %d", i)] {
			t.Fatalf("missing comment %q in %+v", fmt.Sprintf("note %d", i), comments)
		}
	}
}
