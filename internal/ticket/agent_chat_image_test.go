// Seam: Ticket Image domain service — loading and deleting Agent Chat Images (unbound Ticket
// Images sent with an Agent Chat message) against a real temporary SQLite database.
package ticket

import (
	"bytes"
	"testing"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func TestLoadAgentChatImagesReturnsUnboundInOrderAndRejectsInvalidIds(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.jpg", imageTestJPEG())
	c := uploadDomainImage(t, rail, db, "c.gif", imageTestGIF())

	empty, err := LoadAgentChatImages(rail, db, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("LoadAgentChatImages(nil) = %+v, err %v; want empty", empty, err)
	}

	loaded, err := LoadAgentChatImages(rail, db, []string{c.RecordId, a.RecordId, b.RecordId})
	if err != nil {
		t.Fatalf("LoadAgentChatImages: %v", err)
	}
	want := []struct {
		meta TicketImage
		data []byte
	}{
		{c, imageTestGIF()},
		{a, imageTestPNG()},
		{b, imageTestJPEG()},
	}
	if len(loaded) != len(want) {
		t.Fatalf("loaded = %+v, want %d images in order", loaded, len(want))
	}
	for i := range want {
		if loaded[i].RecordId != want[i].meta.RecordId || loaded[i].Filename != want[i].meta.Filename ||
			loaded[i].ContentType != want[i].meta.ContentType || loaded[i].Size != want[i].meta.Size ||
			loaded[i].Url != want[i].meta.Url {
			t.Fatalf("loaded[%d] meta = %+v, want %+v", i, loaded[i].TicketImage, want[i].meta)
		}
		if !bytes.Equal(loaded[i].Data, want[i].data) {
			t.Fatalf("loaded[%d] data = %q, want %q", i, loaded[i].Data, want[i].data)
		}
	}

	target := seedTicket(t, db, StatusReady)
	descImg := uploadDomainImage(t, rail, db, "desc.png", imageTestPNG())
	if _, err := Create(rail, db, CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{descImg.RecordId},
	}); err != nil {
		t.Fatalf("Create owner: %v", err)
	}
	commentImg := uploadDomainImage(t, rail, db, "comment.png", imageTestPNG())
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: target.RecordId, Content: "note", Source: CommentSourceUser,
		ImageIds: []string{commentImg.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}
	fresh := uploadDomainImage(t, rail, db, "fresh.png", imageTestPNG())

	overLimit := make([]string, MaxTicketImages+1)
	for i := range overLimit {
		overLimit[i] = "20123456789ABCDEFGHJKMNPQR" + string(rune('A'+i))
	}
	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"blank id", []string{"   "}, ErrCodeValidationFailed},
		{"duplicate id", []string{fresh.RecordId, fresh.RecordId}, ErrCodeValidationFailed},
		{"over limit", overLimit, ErrCodeValidationFailed},
		{"unknown id", []string{"20123456789ABCDEFGHJKMNPQR0"}, ErrCodeTicketImageNotFound},
		{"description image", []string{descImg.RecordId}, ErrCodeValidationFailed},
		{"comment image", []string{commentImg.RecordId}, ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := LoadAgentChatImages(rail, db, c.ids); errorCode(err) != c.code {
				t.Fatalf("LoadAgentChatImages %s err = %v (code %q), want %q", c.name, err, errorCode(err), c.code)
			}
		})
	}

	if got, err := DownloadImage(rail, db, fresh.RecordId); err != nil || !bytes.Equal(got.Data, imageTestPNG()) {
		t.Fatalf("fresh image after rejected loads = %+v, err %v; want unbound original bytes", got, err)
	}
}

func TestDeleteUnboundImagesForAgentChatLeavesAttachedUntouched(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	staged := uploadDomainImage(t, rail, db, "staged.png", imageTestPNG())
	descImg := uploadDomainImage(t, rail, db, "desc.png", imageTestPNG())
	if _, err := Create(rail, db, CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{descImg.RecordId},
	}); err != nil {
		t.Fatalf("Create owner: %v", err)
	}
	target := seedTicket(t, db, StatusReady)
	commentImg := uploadDomainImage(t, rail, db, "comment.png", imageTestPNG())
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: target.RecordId, Content: "note", Source: CommentSourceUser,
		ImageIds: []string{commentImg.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		return DeleteUnboundImages(rail, tx, []string{staged.RecordId, descImg.RecordId, commentImg.RecordId})
	})
	if err != nil {
		t.Fatalf("DeleteUnboundImages: %v", err)
	}
	if _, err := DownloadImage(rail, db, staged.RecordId); errorCode(err) != ErrCodeTicketImageNotFound {
		t.Fatalf("staged DownloadImage err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketImageNotFound)
	}
	if got, err := DownloadImage(rail, db, descImg.RecordId); err != nil || !bytes.Equal(got.Data, imageTestPNG()) {
		t.Fatalf("description image after cleanup = %+v, err %v; want preserved", got, err)
	}
	if got, err := DownloadImage(rail, db, commentImg.RecordId); err != nil || !bytes.Equal(got.Data, imageTestPNG()) {
		t.Fatalf("comment image after cleanup = %+v, err %v; want preserved", got, err)
	}
}
