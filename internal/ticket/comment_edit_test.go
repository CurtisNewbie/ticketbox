// Seam: ticket domain service — comment update and delete rules, image replacement, unread
// accounting and failure atomicity against a real temporary SQLite database.
package ticket

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestDeleteCommentRemovesCommentAndImagesAndReturnsCounts(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	killedImg := uploadDomainImage(t, rail, db, "killed.png", imageTestPNG())
	killed, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: seeded.RecordId,
		Content:  "delete me",
		Source:   CommentSourceUser,
		ImageIds: []string{killedImg.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}
	keptImg := uploadDomainImage(t, rail, db, "kept.png", imageTestPNG())
	kept, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: seeded.RecordId,
		Content:  "keep me",
		Source:   CommentSourceAgent,
		ImageIds: []string{keptImg.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages kept: %v", err)
	}

	result, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: killed.Id})
	if err != nil {
		t.Fatalf("DeleteComment: %v", err)
	}
	if result.RecordId != seeded.RecordId || result.CommentCount != 1 || result.UnreadCommentCount != 1 {
		t.Fatalf("result = %+v, want id %q commentCount 1 unreadCommentCount 1", result, seeded.RecordId)
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Id != kept.Id {
		t.Fatalf("comments after delete = %+v, want only %q", comments, kept.Id)
	}
	assertImageOrder(t, "kept comment images", comments[0].Images, []TicketImage{keptImg})
	if _, err := DownloadImage(rail, db, killedImg.RecordId); errorCode(err) != ErrCodeTicketImageNotFound {
		t.Fatalf("deleted comment image err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketImageNotFound)
	}
	if _, err := DownloadImage(rail, db, keptImg.RecordId); err != nil {
		t.Fatalf("kept comment image should remain downloadable: %v", err)
	}
}

func TestDeleteCommentErrorsLeaveTicketUnchanged(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	created, err := AppendComment(rail, db, seeded.RecordId, "note")
	if err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	baseline := ticketThroughList(t, rail, db, seeded.RecordId)

	cases := []struct {
		name string
		p    DeleteCommentParam
		code string
	}{
		{"blank ticket id", DeleteCommentParam{RecordId: "  ", CommentId: created.Id}, ErrCodeValidationFailed},
		{"blank comment id", DeleteCommentParam{RecordId: seeded.RecordId, CommentId: "  "}, ErrCodeValidationFailed},
		{"unknown ticket", DeleteCommentParam{RecordId: "424242", CommentId: created.Id}, ErrCodeTicketNotFound},
		{"unknown comment", DeleteCommentParam{RecordId: seeded.RecordId, CommentId: "424242"}, ErrCodeCommentNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := DeleteComment(rail, db, c.p)
			if code := errorCode(err); code != c.code {
				t.Fatalf("DeleteComment %s err = %v (code %q), want %q", c.name, err, code, c.code)
			}
			assertCommentStateUnchanged(t, rail, db, seeded.RecordId, []Comment{created}, baseline)
		})
	}

	deletedTicket := seedTicket(t, db, StatusDraft)
	deletedComment, err := AppendComment(rail, db, deletedTicket.RecordId, "stay")
	if err != nil {
		t.Fatalf("AppendComment deleted ticket: %v", err)
	}
	if _, err := Delete(rail, db, deletedTicket.RecordId); err != nil {
		t.Fatalf("Delete ticket: %v", err)
	}
	if _, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: deletedTicket.RecordId, CommentId: deletedComment.Id}); errorCode(err) != ErrCodeTicketReadOnly {
		t.Fatalf("DeleteComment deleted ticket err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketReadOnly)
	}
	comments, err := ListComments(rail, db, deletedTicket.RecordId)
	if err != nil {
		t.Fatalf("ListComments deleted ticket: %v", err)
	}
	if len(comments) != 1 || comments[0].Id != deletedComment.Id {
		t.Fatalf("deleted ticket comments = %+v, want unchanged comment", comments)
	}
}

func TestDeleteCommentAcceptsEveryStatus(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	for _, status := range []string{StatusDraft, StatusReady, StatusFollowed, StatusDone, StatusClosed} {
		t.Run(status, func(t *testing.T) {
			seeded := seedTicket(t, db, status)
			created, err := AppendComment(rail, db, seeded.RecordId, "note")
			if err != nil {
				t.Fatalf("AppendComment: %v", err)
			}
			result, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: created.Id})
			if err != nil {
				t.Fatalf("DeleteComment in %s: %v", status, err)
			}
			if result.CommentCount != 0 {
				t.Fatalf("commentCount in %s = %d, want 0", status, result.CommentCount)
			}
			comments, err := ListComments(rail, db, seeded.RecordId)
			if err != nil {
				t.Fatalf("ListComments: %v", err)
			}
			if len(comments) != 0 {
				t.Fatalf("comments in %s = %+v, want none", status, comments)
			}
		})
	}
}

func TestDeleteCommentKeepsUnreadCountAndLastReadMarkerConsistent(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	readCounts := func(t *testing.T, id string) (int, int, int) {
		t.Helper()
		var counts struct {
			CommentCount         *int
			LastReadCommentCount *int
		}
		if err := db.Raw(`SELECT comment_count, last_read_comment_count FROM ticket WHERE record_id = ?`, id).Scan(&counts).Error; err != nil {
			t.Fatalf("select counts: %v", err)
		}
		total, lastRead := 0, 0
		if counts.CommentCount != nil {
			total = *counts.CommentCount
		}
		if counts.LastReadCommentCount != nil {
			lastRead = *counts.LastReadCommentCount
		}
		return total, lastRead, findListEntry(t, rail, db, id).UnreadCommentCount
	}

	t.Run("deleting unread comment lowers total and unread", func(t *testing.T) {
		seeded := seedTicket(t, db, StatusReady)
		a, err := AppendComment(rail, db, seeded.RecordId, "read")
		if err != nil {
			t.Fatalf("AppendComment a: %v", err)
		}
		_ = a
		if _, err := MarkCommentsRead(rail, db, seeded.RecordId); err != nil {
			t.Fatalf("MarkCommentsRead: %v", err)
		}
		b, err := AppendComment(rail, db, seeded.RecordId, "unread")
		if err != nil {
			t.Fatalf("AppendComment b: %v", err)
		}
		if total, lastRead, unread := readCounts(t, seeded.RecordId); total != 2 || lastRead != 1 || unread != 1 {
			t.Fatalf("before delete = total %d lastRead %d unread %d, want 2 1 1", total, lastRead, unread)
		}
		result, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: b.Id})
		if err != nil {
			t.Fatalf("DeleteComment unread: %v", err)
		}
		if result.CommentCount != 1 || result.UnreadCommentCount != 0 {
			t.Fatalf("result = %+v, want commentCount 1 unreadCommentCount 0", result)
		}
		if total, lastRead, unread := readCounts(t, seeded.RecordId); total != 1 || lastRead != 1 || unread != 0 {
			t.Fatalf("after unread delete = total %d lastRead %d unread %d, want 1 1 0", total, lastRead, unread)
		}
	})

	t.Run("deleting read comment lowers last read keeping unread", func(t *testing.T) {
		seeded := seedTicket(t, db, StatusReady)
		a, err := AppendComment(rail, db, seeded.RecordId, "read")
		if err != nil {
			t.Fatalf("AppendComment a: %v", err)
		}
		if _, err := MarkCommentsRead(rail, db, seeded.RecordId); err != nil {
			t.Fatalf("MarkCommentsRead: %v", err)
		}
		b, err := AppendComment(rail, db, seeded.RecordId, "unread")
		if err != nil {
			t.Fatalf("AppendComment b: %v", err)
		}
		result, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: a.Id})
		if err != nil {
			t.Fatalf("DeleteComment read: %v", err)
		}
		if result.CommentCount != 1 || result.UnreadCommentCount != 1 {
			t.Fatalf("result = %+v, want commentCount 1 unreadCommentCount 1", result)
		}
		if total, lastRead, unread := readCounts(t, seeded.RecordId); total != 1 || lastRead != 0 || unread != 1 {
			t.Fatalf("after read delete = total %d lastRead %d unread %d, want 1 0 1", total, lastRead, unread)
		}
		result, err = DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: b.Id})
		if err != nil {
			t.Fatalf("DeleteComment remaining: %v", err)
		}
		if result.CommentCount != 0 || result.UnreadCommentCount != 0 {
			t.Fatalf("remaining result = %+v, want 0/0", result)
		}
		if total, lastRead, unread := readCounts(t, seeded.RecordId); total != 0 || lastRead != 0 || unread != 0 {
			t.Fatalf("after remaining delete = total %d lastRead %d unread %d, want 0 0 0", total, lastRead, unread)
		}
	})

	t.Run("all read comment delete never goes negative", func(t *testing.T) {
		seeded := seedTicket(t, db, StatusReady)
		a, err := AppendComment(rail, db, seeded.RecordId, "read")
		if err != nil {
			t.Fatalf("AppendComment a: %v", err)
		}
		if _, err := MarkCommentsRead(rail, db, seeded.RecordId); err != nil {
			t.Fatalf("MarkCommentsRead: %v", err)
		}
		result, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: a.Id})
		if err != nil {
			t.Fatalf("DeleteComment read: %v", err)
		}
		if result.CommentCount != 0 || result.UnreadCommentCount != 0 {
			t.Fatalf("result = %+v, want 0/0", result)
		}
		if total, lastRead, unread := readCounts(t, seeded.RecordId); total != 0 || lastRead != 0 || unread != 0 {
			t.Fatalf("counts = total %d lastRead %d unread %d, want 0 0 0", total, lastRead, unread)
		}
	})

	t.Run("edit leaves counts unchanged", func(t *testing.T) {
		seeded := seedTicket(t, db, StatusReady)
		if _, err := AppendComment(rail, db, seeded.RecordId, "first"); err != nil {
			t.Fatalf("AppendComment first: %v", err)
		}
		second, err := AppendComment(rail, db, seeded.RecordId, "second")
		if err != nil {
			t.Fatalf("AppendComment second: %v", err)
		}
		if _, err := UpdateComment(rail, db, UpdateCommentParam{RecordId: seeded.RecordId, CommentId: second.Id, Content: "edited"}); err != nil {
			t.Fatalf("UpdateComment: %v", err)
		}
		if total, lastRead, unread := readCounts(t, seeded.RecordId); total != 2 || lastRead != 0 || unread != 2 {
			t.Fatalf("after edit = total %d lastRead %d unread %d, want 2 0 2", total, lastRead, unread)
		}
	})
}

func TestUpdateCommentImageIdsOmittedKeepsListReplacesClearsAndDetachesRemoved(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.jpg", imageTestJPEG())
	c := uploadDomainImage(t, rail, db, "c.gif", imageTestGIF())
	created, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: seeded.RecordId,
		Content:  "original",
		Source:   CommentSourceUser,
		ImageIds: []string{a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}

	kept, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  seeded.RecordId,
		CommentId: created.Id,
		Content:   "text only change",
	})
	if err != nil {
		t.Fatalf("UpdateComment omitted imageIds: %v", err)
	}
	if kept.Content != "text only change" {
		t.Fatalf("content = %q, want updated content", kept.Content)
	}
	assertImageOrder(t, "omitted imageIds", kept.Images, []TicketImage{a, b})

	replaced, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  seeded.RecordId,
		CommentId: created.Id,
		Content:   "reordered",
		ImageIds:  []string{b.RecordId, c.RecordId, a.RecordId},
	})
	if err != nil {
		t.Fatalf("UpdateComment replacement list: %v", err)
	}
	assertImageOrder(t, "replacement list", replaced.Images, []TicketImage{b, c, a})
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	assertImageOrder(t, "listed replacement images", comments[0].Images, []TicketImage{b, c, a})

	cleared, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  seeded.RecordId,
		CommentId: created.Id,
		Content:   "no images left",
		ImageIds:  []string{},
	})
	if err != nil {
		t.Fatalf("UpdateComment clear images: %v", err)
	}
	if cleared.Images == nil || len(cleared.Images) != 0 {
		t.Fatalf("cleared images = %#v, want empty slice", cleared.Images)
	}
	comments, err = ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments after clear: %v", err)
	}
	if comments[0].Images == nil || len(comments[0].Images) != 0 {
		t.Fatalf("listed cleared images = %#v, want empty slice", comments[0].Images)
	}
	for _, img := range []TicketImage{a, b, c} {
		if _, err := DownloadImage(rail, db, img.RecordId); err != nil {
			t.Fatalf("removed image %s should remain unbound and downloadable until swept: %v", img.RecordId, err)
		}
	}
	if err := DeleteUnboundImages(rail, db, []string{a.RecordId, b.RecordId, c.RecordId}); err != nil {
		t.Fatalf("DeleteUnboundImages: %v", err)
	}
	if _, err := DownloadImage(rail, db, a.RecordId); errorCode(err) != ErrCodeTicketImageNotFound {
		t.Fatalf("swept image err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketImageNotFound)
	}
}

func TestUpdateCommentAcceptsEveryStatusAndRejectsDeletedTicket(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	for _, status := range []string{StatusDraft, StatusReady, StatusFollowed, StatusDone, StatusClosed} {
		t.Run(status, func(t *testing.T) {
			seeded := seedTicket(t, db, status)
			created, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: seeded.RecordId, Content: "note", Source: CommentSourceUser})
			if err != nil {
				t.Fatalf("AppendComment: %v", err)
			}
			updated, err := UpdateComment(rail, db, UpdateCommentParam{
				RecordId:  seeded.RecordId,
				CommentId: created.Id,
				Content:   "edited in " + status,
			})
			if err != nil {
				t.Fatalf("UpdateComment in %s: %v", status, err)
			}
			if updated.Content != "edited in "+status || updated.Source != CommentSourceUser {
				t.Fatalf("updated = %+v, want edited content with user source", updated)
			}
		})
	}

	deletedTicket := seedTicket(t, db, StatusReady)
	deletedComment, err := AppendComment(rail, db, deletedTicket.RecordId, "stay")
	if err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	if _, err := Delete(rail, db, deletedTicket.RecordId); err != nil {
		t.Fatalf("Delete ticket: %v", err)
	}
	if _, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  deletedTicket.RecordId,
		CommentId: deletedComment.Id,
		Content:   "blocked",
	}); errorCode(err) != ErrCodeTicketReadOnly {
		t.Fatalf("UpdateComment deleted ticket err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketReadOnly)
	}
	comments, err := ListComments(rail, db, deletedTicket.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Content != "stay" || comments[0].EditedAt != nil {
		t.Fatalf("deleted ticket comments = %+v, want unchanged comment", comments)
	}
}

func TestUpdateCommentRejectsInvalidRequestsAtomically(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	target := seedTicket(t, db, StatusReady)
	other := seedTicket(t, db, StatusReady)
	kept := uploadDomainImage(t, rail, db, "kept.png", imageTestPNG())
	fresh := uploadDomainImage(t, rail, db, "fresh.png", imageTestPNG())
	withImage, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: target.RecordId,
		Content:  "owner",
		Source:   CommentSourceAgent,
		ImageIds: []string{kept.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}
	plain, err := AppendComment(rail, db, target.RecordId, "plain")
	if err != nil {
		t.Fatalf("AppendComment plain: %v", err)
	}
	foreignDesc := uploadDomainImage(t, rail, db, "desc.png", imageTestPNG())
	if _, err := Create(rail, db, CreateParam{
		Title: "desc owner", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{foreignDesc.RecordId},
	}); err != nil {
		t.Fatalf("Create desc owner: %v", err)
	}
	foreignCommentImg := uploadDomainImage(t, rail, db, "comment.png", imageTestPNG())
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: other.RecordId,
		Content:  "other",
		ImageIds: []string{foreignCommentImg.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages other: %v", err)
	}
	tooMany := make([]string, 0, MaxTicketImages+1)
	for i := 0; i < MaxTicketImages+1; i++ {
		tooMany = append(tooMany, uploadDomainImage(t, rail, db, "many.png", imageTestPNG()).RecordId)
	}

	baselineComments, err := ListComments(rail, db, target.RecordId)
	if err != nil {
		t.Fatalf("ListComments baseline: %v", err)
	}
	baselineEntry := ticketThroughList(t, rail, db, target.RecordId)

	cases := []struct {
		name string
		p    UpdateCommentParam
		code string
	}{
		{"blank ticket id", UpdateCommentParam{RecordId: "  ", CommentId: plain.Id, Content: "x"}, ErrCodeValidationFailed},
		{"blank comment id", UpdateCommentParam{RecordId: target.RecordId, CommentId: "  ", Content: "x"}, ErrCodeValidationFailed},
		{"unknown ticket", UpdateCommentParam{RecordId: "424242", CommentId: plain.Id, Content: "x"}, ErrCodeTicketNotFound},
		{"unknown comment", UpdateCommentParam{RecordId: target.RecordId, CommentId: "424242", Content: "x"}, ErrCodeCommentNotFound},
		{"empty content omitted on plain", UpdateCommentParam{RecordId: target.RecordId, CommentId: plain.Id, Content: "   "}, ErrCodeValidationFailed},
		{"empty content clears images", UpdateCommentParam{RecordId: target.RecordId, CommentId: withImage.Id, Content: "   ", ImageIds: []string{}}, ErrCodeValidationFailed},
		{"unknown image", UpdateCommentParam{RecordId: target.RecordId, CommentId: plain.Id, Content: "x", ImageIds: []string{"20123456789ABCDEFGHJKMNPQR0"}}, ErrCodeTicketImageNotFound},
		{"image attached to description", UpdateCommentParam{RecordId: target.RecordId, CommentId: plain.Id, Content: "x", ImageIds: []string{foreignDesc.RecordId}}, ErrCodeValidationFailed},
		{"image attached to other comment", UpdateCommentParam{RecordId: target.RecordId, CommentId: plain.Id, Content: "x", ImageIds: []string{foreignCommentImg.RecordId}}, ErrCodeValidationFailed},
		{"duplicate image", UpdateCommentParam{RecordId: target.RecordId, CommentId: plain.Id, Content: "x", ImageIds: []string{fresh.RecordId, fresh.RecordId}}, ErrCodeValidationFailed},
		{"blank image id", UpdateCommentParam{RecordId: target.RecordId, CommentId: plain.Id, Content: "x", ImageIds: []string{"   "}}, ErrCodeValidationFailed},
		{"over limit", UpdateCommentParam{RecordId: target.RecordId, CommentId: plain.Id, Content: "x", ImageIds: tooMany}, ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := UpdateComment(rail, db, c.p)
			if code := errorCode(err); code != c.code {
				t.Fatalf("UpdateComment %s err = %v (code %q), want %q", c.name, err, code, c.code)
			}
			assertCommentStateUnchanged(t, rail, db, target.RecordId, baselineComments, baselineEntry)
		})
	}

	imageOnly, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  target.RecordId,
		CommentId: plain.Id,
		Content:   "   ",
		ImageIds:  []string{fresh.RecordId},
	})
	if err != nil {
		t.Fatalf("fresh image should remain unbound and attach on retry: %v", err)
	}
	if imageOnly.Content != "" {
		t.Fatalf("image-only content = %q, want empty", imageOnly.Content)
	}
	assertImageOrder(t, "image-only update", imageOnly.Images, []TicketImage{fresh})

	keptEmptyContent, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  target.RecordId,
		CommentId: withImage.Id,
		Content:   "  ",
	})
	if err != nil {
		t.Fatalf("empty content keeping existing image should be valid: %v", err)
	}
	if keptEmptyContent.Content != "" {
		t.Fatalf("content = %q, want empty", keptEmptyContent.Content)
	}
	assertImageOrder(t, "kept image on empty content", keptEmptyContent.Images, []TicketImage{kept})
}

func TestUpdateLegacyCommentWithoutEditedAtKeepsSourceAndTime(t *testing.T) {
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
	const legacyComments = `[{"content":"old one","time":1700000000000}]`
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status, comments, comment_count, last_read_comment_count, updated_at) VALUES (?, 'old', 'h', 'd', 'ready', ?, 1, 1, '2024-01-02 03:04:05.123')`, legacyId, legacyComments).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate legacy table: %v", err)
	}
	rail := miso.EmptyRail()
	comments, err := ListComments(rail, db, legacyId)
	if err != nil {
		t.Fatalf("ListComments legacy: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("legacy comments = %+v, want one", comments)
	}
	if comments[0].EditedAt != nil {
		t.Fatalf("legacy editedAt = %v, want nil", comments[0].EditedAt)
	}
	if _, ok := jsonFields(t, comments[0])["editedAt"]; ok {
		t.Fatalf("legacy comment JSON = %v, want editedAt absent", jsonFields(t, comments[0]))
	}
	updated, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  legacyId,
		CommentId: comments[0].Id,
		Content:   "new text",
	})
	if err != nil {
		t.Fatalf("UpdateComment legacy: %v", err)
	}
	if updated.Content != "new text" || updated.Source != CommentSourceAgent || updated.Time.UnixMilli() != 1700000000000 {
		t.Fatalf("updated legacy = %+v, want new content with agent source and original time", updated)
	}
	if updated.EditedAt == nil {
		t.Fatal("updated legacy editedAt = nil, want edit time")
	}
}

func TestUpdateAndDeleteCommentNotifyTicketChangedOnlyOnSuccess(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	created, err := AppendComment(rail, db, seeded.RecordId, "note")
	if err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	changes, unsubscribe := SubscribeTicketChanges()
	defer unsubscribe()
	expectChanged := func(step string) {
		t.Helper()
		select {
		case _, ok := <-changes:
			if !ok {
				t.Fatalf("%s: subscription channel closed", step)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: no ticket change notification", step)
		}
	}
	expectNoChanged := func(step string) {
		t.Helper()
		select {
		case <-changes:
			t.Fatalf("%s: unexpected ticket change notification", step)
		case <-time.After(50 * time.Millisecond):
		}
	}

	if _, err := UpdateComment(rail, db, UpdateCommentParam{RecordId: seeded.RecordId, CommentId: created.Id, Content: "edited"}); err != nil {
		t.Fatalf("UpdateComment: %v", err)
	}
	expectChanged("update")
	if _, err := UpdateComment(rail, db, UpdateCommentParam{RecordId: seeded.RecordId, CommentId: "424242", Content: "x"}); errorCode(err) != ErrCodeCommentNotFound {
		t.Fatalf("failed update err = %v, want %q", err, ErrCodeCommentNotFound)
	}
	expectNoChanged("failed update")
	if _, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: created.Id}); err != nil {
		t.Fatalf("DeleteComment: %v", err)
	}
	expectChanged("delete")
	if _, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: created.Id}); errorCode(err) != ErrCodeCommentNotFound {
		t.Fatalf("failed delete err = %v, want %q", err, ErrCodeCommentNotFound)
	}
	expectNoChanged("failed delete")
}

func TestUpdateCommentEditsContentKeepsSourceAndTimeAndSetsEditedAt(t *testing.T) {
	for _, source := range []string{CommentSourceAgent, CommentSourceUser} {
		t.Run(source, func(t *testing.T) {
			db := newDB(t)
			rail := miso.EmptyRail()
			seeded := seedTicket(t, db, StatusReady)
			created, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: seeded.RecordId, Content: "first", Source: source})
			if err != nil {
				t.Fatalf("AppendComment: %v", err)
			}
			if _, ok := jsonFields(t, created)["editedAt"]; ok {
				t.Fatalf("unedited comment JSON = %v, want editedAt absent", jsonFields(t, created))
			}
			untouched, err := AppendCommentWithImages(rail, db, AppendCommentParam{RecordId: seeded.RecordId, Content: "untouched", Source: source})
			if err != nil {
				t.Fatalf("AppendComment untouched: %v", err)
			}
			time.Sleep(5 * time.Millisecond)
			before := atom.Now()
			updated, err := UpdateComment(rail, db, UpdateCommentParam{
				RecordId:  seeded.RecordId,
				CommentId: created.Id,
				Content:   "  edited note  ",
			})
			if err != nil {
				t.Fatalf("UpdateComment: %v", err)
			}
			after := atom.Now()

			if updated.Id != created.Id {
				t.Fatalf("id = %q, want %q", updated.Id, created.Id)
			}
			if updated.Content != "edited note" {
				t.Fatalf("content = %q, want trimmed %q", updated.Content, "edited note")
			}
			if updated.Source != source {
				t.Fatalf("source = %q, want preserved %q", updated.Source, source)
			}
			if updated.Time.UnixMilli() != created.Time.UnixMilli() {
				t.Fatalf("time = %v, want preserved %v", updated.Time, created.Time)
			}
			if updated.EditedAt == nil {
				t.Fatal("editedAt = nil, want server edit time")
			}
			if updated.EditedAt.Before(before) || updated.EditedAt.After(after) {
				t.Fatalf("editedAt = %v, want between %v and %v", updated.EditedAt, before, after)
			}
			fields := jsonFields(t, updated)
			if got, ok := fields["editedAt"]; !ok || got != float64(updated.EditedAt.UnixMilli()) {
				t.Fatalf("updated comment JSON editedAt = %v, want %d", got, updated.EditedAt.UnixMilli())
			}

			comments, err := ListComments(rail, db, seeded.RecordId)
			if err != nil {
				t.Fatalf("ListComments: %v", err)
			}
			if len(comments) != 2 {
				t.Fatalf("comments = %+v, want two", comments)
			}
			if comments[1].Id != created.Id || comments[1].Content != "edited note" {
				t.Fatalf("stored edited comment = %+v, want edited content", comments[1])
			}
			if comments[1].Source != source || comments[1].Time.UnixMilli() != created.Time.UnixMilli() {
				t.Fatalf("stored edited comment = %+v, want preserved source %q and time %v", comments[1], source, created.Time)
			}
			if comments[1].EditedAt == nil || comments[1].EditedAt.UnixMilli() != updated.EditedAt.UnixMilli() {
				t.Fatalf("stored editedAt = %v, want %v", comments[1].EditedAt, updated.EditedAt)
			}
			if comments[0].Id != untouched.Id || comments[0].EditedAt != nil {
				t.Fatalf("untouched comment = %+v, want editedAt nil", comments[0])
			}
			if _, ok := jsonFields(t, comments[0])["editedAt"]; ok {
				t.Fatalf("untouched comment JSON = %v, want editedAt absent", jsonFields(t, comments[0]))
			}
		})
	}
}
