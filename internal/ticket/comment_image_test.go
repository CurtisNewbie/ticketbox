// Seam: ticket domain service — comment image binding, listing, ownership isolation, failure
// atomicity and unbound-image cleanup against a real temporary SQLite database.
package ticket

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func TestAppendCommentBindsOrderedImagesInImageOnlyComment(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.jpg", imageTestJPEG())
	c := uploadDomainImage(t, rail, db, "c.gif", imageTestGIF())

	created, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: seeded.RecordId,
		Content:  "   ",
		Source:   CommentSourceUser,
		ImageIds: []string{c.RecordId, a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}
	if created.Content != "" {
		t.Fatalf("content = %q, want empty after trim", created.Content)
	}
	assertImageOrder(t, "created comment", created.Images, []TicketImage{c, a, b})

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("comments = %+v, want one", comments)
	}
	assertImageOrder(t, "listed comment", comments[0].Images, []TicketImage{c, a, b})
	raw, err := json.Marshal(comments[0])
	if err != nil {
		t.Fatalf("marshal comment: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal comment: %v", err)
	}
	images, ok := fields["images"].([]any)
	if !ok || len(images) != 3 {
		t.Fatalf("json images = %v, want three image objects", fields["images"])
	}
	first, _ := images[0].(map[string]any)
	if first["id"] != c.RecordId || first["filename"] != c.Filename || first["contentType"] != c.ContentType ||
		first["size"] != float64(c.Size) || first["url"] != c.Url {
		t.Fatalf("first json image = %v, want metadata for %+v", first, c)
	}

	assertImageOrder(t, "ticket entry", ticketThroughList(t, rail, db, seeded.RecordId).Images, nil)

	got, err := DownloadImage(rail, db, a.RecordId)
	if err != nil {
		t.Fatalf("DownloadImage comment image: %v", err)
	}
	if !bytes.Equal(got.Data, imageTestPNG()) {
		t.Fatalf("downloaded bytes = %q, want exact uploaded bytes", got.Data)
	}
}

func TestAppendCommentImageValidationFailuresAreAtomic(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	target := seedTicket(t, db, StatusReady)

	kept := uploadDomainImage(t, rail, db, "kept.png", imageTestPNG())
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: target.RecordId,
		Content:  "owner",
		Source:   CommentSourceAgent,
		ImageIds: []string{kept.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages owner: %v", err)
	}
	fresh := uploadDomainImage(t, rail, db, "fresh.png", imageTestPNG())

	foreignDesc := uploadDomainImage(t, rail, db, "desc.png", imageTestPNG())
	if _, err := Create(rail, db, CreateParam{
		Title: "desc owner", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{foreignDesc.RecordId},
	}); err != nil {
		t.Fatalf("Create desc owner: %v", err)
	}
	other := seedTicket(t, db, StatusReady)
	foreignComment := uploadDomainImage(t, rail, db, "comment.png", imageTestPNG())
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: other.RecordId,
		Content:  "other",
		ImageIds: []string{foreignComment.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages other: %v", err)
	}
	tooMany := make([]string, 0, MaxTicketImages+1)
	for i := 0; i < MaxTicketImages+1; i++ {
		img := uploadDomainImage(t, rail, db, "many.png", imageTestPNG())
		tooMany = append(tooMany, img.RecordId)
	}

	baselineComments, err := ListComments(rail, db, target.RecordId)
	if err != nil {
		t.Fatalf("ListComments baseline: %v", err)
	}
	baselineEntry := ticketThroughList(t, rail, db, target.RecordId)

	cases := []struct {
		name     string
		content  string
		imageIds []string
		code     string
	}{
		{"unknown", "note", []string{"20123456789ABCDEFGHJKMNPQR0"}, ErrCodeTicketImageNotFound},
		{"attached to description", "note", []string{foreignDesc.RecordId}, ErrCodeValidationFailed},
		{"attached to comment", "note", []string{foreignComment.RecordId}, ErrCodeValidationFailed},
		{"duplicate", "note", []string{fresh.RecordId, fresh.RecordId}, ErrCodeValidationFailed},
		{"blank id", "note", []string{"   "}, ErrCodeValidationFailed},
		{"empty comment", "   ", nil, ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := AppendCommentWithImages(rail, db, AppendCommentParam{
				RecordId: target.RecordId,
				Content:  c.content,
				Source:   CommentSourceUser,
				ImageIds: c.imageIds,
			})
			if code := errorCode(err); code != c.code {
				t.Fatalf("AppendCommentWithImages %s err = %v (code %q), want %q", c.name, err, code, c.code)
			}
			assertCommentStateUnchanged(t, rail, db, target.RecordId, baselineComments, baselineEntry)
		})
	}
	t.Run("over limit", func(t *testing.T) {
		_, err := AppendCommentWithImages(rail, db, AppendCommentParam{
			RecordId: target.RecordId,
			Content:  "note",
			ImageIds: tooMany,
		})
		if code := errorCode(err); code != ErrCodeValidationFailed {
			t.Fatalf("AppendCommentWithImages over limit err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
		}
		assertCommentStateUnchanged(t, rail, db, target.RecordId, baselineComments, baselineEntry)
	})

	entry, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: target.RecordId,
		Content:  "after failures",
		ImageIds: []string{fresh.RecordId},
	})
	if err != nil {
		t.Fatalf("fresh image should remain unbound after failed appends: %v", err)
	}
	assertImageOrder(t, "fresh after failures", entry.Images, []TicketImage{fresh})
}

func assertCommentStateUnchanged(t *testing.T, rail miso.Rail, db *gorm.DB, ticketId string, baselineComments []Comment, baselineEntry Entry) {
	t.Helper()
	comments, err := ListComments(rail, db, ticketId)
	if err != nil {
		t.Fatalf("ListComments after failure: %v", err)
	}
	if len(comments) != len(baselineComments) {
		t.Fatalf("comments after failure = %+v, want unchanged %+v", comments, baselineComments)
	}
	for i := range baselineComments {
		if comments[i].Id != baselineComments[i].Id || comments[i].Content != baselineComments[i].Content {
			t.Fatalf("comments[%d] after failure = %+v, want unchanged %+v", i, comments[i], baselineComments[i])
		}
		assertImageOrder(t, "comment images after failure", comments[i].Images, baselineComments[i].Images)
	}
	entry := ticketThroughList(t, rail, db, ticketId)
	if entry.UnreadCommentCount != baselineEntry.UnreadCommentCount {
		t.Fatalf("unreadCommentCount after failure = %d, want unchanged %d", entry.UnreadCommentCount, baselineEntry.UnreadCommentCount)
	}
	assertImageOrder(t, "ticket images after failure", entry.Images, baselineEntry.Images)
}

func TestCommentImagesCannotBecomeDescriptionOrUnsavedEditImages(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	target := seedTicket(t, db, StatusDraft)
	img := uploadDomainImage(t, rail, db, "comment.png", imageTestPNG())
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: target.RecordId,
		Content:  "with image",
		ImageIds: []string{img.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}

	if _, err := Update(rail, db, UpdateParam{
		RecordId: target.RecordId, Title: "t", Home: "h", Description: "d",
		ImageIds: []string{img.RecordId},
	}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("Update with comment image err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	assertImageOrder(t, "ticket images after rejected update", ticketThroughList(t, rail, db, target.RecordId).Images, nil)
	comments, err := ListComments(rail, db, target.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("comments = %+v, want one", comments)
	}
	assertImageOrder(t, "comment images after rejected update", comments[0].Images, []TicketImage{img})

	if _, err := Create(rail, db, CreateParam{
		Title: "steal", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{img.RecordId},
	}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("Create with comment image err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	if err := ValidateUnsavedEditImageIds(rail, db, "", []string{img.RecordId}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("ValidateUnsavedEditImageIds with comment image err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}

	got, err := DownloadImage(rail, db, img.RecordId)
	if err != nil {
		t.Fatalf("DownloadImage comment image after rejected owner changes: %v", err)
	}
	if !bytes.Equal(got.Data, imageTestPNG()) {
		t.Fatalf("downloaded bytes = %q, want exact uploaded bytes", got.Data)
	}
}

func TestUnboundImageCleanupKeepsCommentImages(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	target := seedTicket(t, db, StatusReady)
	commentImg := uploadDomainImage(t, rail, db, "comment.png", imageTestPNG())
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: target.RecordId,
		Content:  "keep",
		ImageIds: []string{commentImg.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}
	orphan := uploadDomainImage(t, rail, db, "orphan.png", imageTestPNG())

	if err := DeleteUnboundImages(rail, db, []string{commentImg.RecordId, orphan.RecordId}); err != nil {
		t.Fatalf("DeleteUnboundImages: %v", err)
	}
	if _, err := DownloadImage(rail, db, orphan.RecordId); errorCode(err) != ErrCodeTicketImageNotFound {
		t.Fatalf("orphan DownloadImage err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketImageNotFound)
	}
	if _, err := DownloadImage(rail, db, commentImg.RecordId); err != nil {
		t.Fatalf("comment image should survive DeleteUnboundImages: %v", err)
	}

	cutoff := atom.Now().Add(time.Hour).UnixMilli()
	if err := DeleteUnboundImagesBefore(rail, db, cutoff, nil); err != nil {
		t.Fatalf("DeleteUnboundImagesBefore: %v", err)
	}
	if _, err := DownloadImage(rail, db, commentImg.RecordId); err != nil {
		t.Fatalf("comment image should survive DeleteUnboundImagesBefore: %v", err)
	}
}
