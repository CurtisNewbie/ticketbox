// Seam: Ticket Image domain service — UploadImage, DownloadImage, Create with Ticket Images,
// rollback, ordering and delete/restore retention against a real temporary SQLite database.
package ticket

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func imageTestPNG() []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), []byte("domain-png-body")...)
}

func imageTestJPEG() []byte {
	return append([]byte{0xff, 0xd8, 0xff, 0xe0}, []byte("domain-jpeg-body")...)
}

func imageTestGIF() []byte {
	return append([]byte("GIF89a"), []byte("domain-gif-body")...)
}

func imageTestWebP() []byte {
	return append([]byte("RIFF\x10\x00\x00\x00WEBPVP8 "), []byte("domain-webp-body")...)
}

func overLimitImageIds() []string {
	ids := make([]string, MaxTicketImages+1)
	for i := range ids {
		ids[i] = "20123456789ABCDEFGHJKMNPQR" + string(rune('A'+i))
	}
	return ids
}

func uploadDomainImage(t *testing.T, rail miso.Rail, db *gorm.DB, filename string, data []byte) TicketImage {
	t.Helper()
	img, err := UploadImage(rail, db, UploadImageParam{Filename: filename, Data: data})
	if err != nil {
		t.Fatalf("UploadImage %q: %v", filename, err)
	}
	return img
}

func TestUploadImageSniffsTypesAndDownloadReturnsExactBytes(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := []struct {
		filename string
		data     []byte
		wantType string
	}{
		{"a.png", imageTestPNG(), ImageTypePNG},
		{"b.jpg", imageTestJPEG(), ImageTypeJPEG},
		{"c.gif", imageTestGIF(), ImageTypeGIF},
		{"d.webp", imageTestWebP(), ImageTypeWebP},
	}
	for _, c := range cases {
		t.Run(c.wantType, func(t *testing.T) {
			img := uploadDomainImage(t, rail, db, c.filename, c.data)
			if img.ContentType != c.wantType {
				t.Fatalf("contentType = %q, want %q", img.ContentType, c.wantType)
			}
			if img.Size != int64(len(c.data)) {
				t.Fatalf("size = %d, want %d", img.Size, len(c.data))
			}
			if img.Url != "/ticket/image?id="+img.RecordId {
				t.Fatalf("url = %q, want relative download url", img.Url)
			}
			got, err := DownloadImage(rail, db, img.RecordId)
			if err != nil {
				t.Fatalf("DownloadImage: %v", err)
			}
			if !bytes.Equal(got.Data, c.data) {
				t.Fatalf("downloaded bytes = %q, want exact %q", got.Data, c.data)
			}
			if got.Filename != img.Filename || got.ContentType != img.ContentType || got.Size != img.Size {
				t.Fatalf("download metadata = %+v, want %+v", got.TicketImage, img)
			}
		})
	}
}

func TestUploadImageRejectsUnsupportedAndOversized(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	if _, err := UploadImage(rail, db, UploadImageParam{Filename: "note.txt", Data: []byte("hello")}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("unsupported err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	} else if !strings.Contains(errorMsg(err), "PNG") {
		t.Fatalf("unsupported msg = %q, want it to name allowed types", errorMsg(err))
	}

	over := make([]byte, MaxImageSize+1)
	copy(over, imageTestPNG())
	if _, err := UploadImage(rail, db, UploadImageParam{Filename: "huge.png", Data: over}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("oversized err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}

	atLimit := make([]byte, MaxImageSize)
	copy(atLimit, imageTestPNG())
	img, err := UploadImage(rail, db, UploadImageParam{Filename: "limit.png", Data: atLimit})
	if err != nil {
		t.Fatalf("upload at %d bytes: %v", MaxImageSize, err)
	}
	if img.Size != MaxImageSize {
		t.Fatalf("size = %d, want %d", img.Size, MaxImageSize)
	}
}

func TestUploadImageSanitizesFilename(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	data := imageTestPNG()

	longName := strings.Repeat("é", 300) + ".png"
	cases := []struct {
		name string
		in   string
		want string
		data []byte
	}{
		{"strips directory", "../../etc/passwd.png", "passwd.png", data},
		{"strips windows directory", `C:\temp\shot.png`, "shot.png", data},
		{"removes control characters", "a\x00b\r\nc.png", "abc.png", data},
		{"trims spaces", "  shot.png  ", "shot.png", data},
		{"empty fallback png", "  ", "image.png", data},
		{"empty fallback jpg", "", "image.jpg", imageTestJPEG()},
		{"empty fallback gif", "\x00", "image.gif", imageTestGIF()},
		{"empty fallback webp", ".", "image.webp", imageTestWebP()},
		{"caps runes not bytes", longName, strings.Repeat("é", MaxImageFilenameRunes), data},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			img := uploadDomainImage(t, rail, db, c.in, c.data)
			if img.Filename != c.want {
				t.Fatalf("filename = %q, want %q", img.Filename, c.want)
			}
			if utf8.RuneCountInString(img.Filename) > MaxImageFilenameRunes {
				t.Fatalf("filename runes = %d, want <= %d", utf8.RuneCountInString(img.Filename), MaxImageFilenameRunes)
			}
		})
	}
}

func TestDownloadImageMissingIdAndUnknownId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, id := range []string{"", "   "} {
		if _, err := DownloadImage(rail, db, id); errorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("DownloadImage(%q) err = %v (code %q), want %q", id, err, errorCode(err), ErrCodeValidationFailed)
		}
	}
	if _, err := DownloadImage(rail, db, "20123456789ABCDEFGHJKMNPQR0"); errorCode(err) != ErrCodeTicketImageNotFound {
		t.Fatalf("unknown image err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketImageNotFound)
	}
}

func TestCreateAttachesImagesInOrder(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.jpg", imageTestJPEG())
	c := uploadDomainImage(t, rail, db, "c.gif", imageTestGIF())

	entry, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{c.RecordId, a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := []TicketImage{c, a, b}
	assertImageOrder(t, "create", entry.Images, want)

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(res.Tickets) != 1 {
		t.Fatalf("list = %+v, want one ticket", res.Tickets)
	}
	assertImageOrder(t, "list", res.Tickets[0].Images, want)
}

func assertImageOrder(t *testing.T, label string, got []TicketImage, want []TicketImage) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s images = null, want %+v", label, want)
	}
	if len(got) != len(want) {
		t.Fatalf("%s images = %+v, want %+v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s images[%d] = %+v, want %+v", label, i, got[i], want[i])
		}
	}
}

func TestCreateImageValidationLeavesTicketAndImagesUnchanged(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.png", imageTestPNG())

	owner, err := Create(rail, db, CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId},
	})
	if err != nil {
		t.Fatalf("Create owner: %v", err)
	}

	base := CreateParam{Title: "t", Home: "h", Description: "d", Status: StatusDraft}
	invalidCases := []struct {
		name string
		ids  []string
		code string
	}{
		{"duplicate", []string{b.RecordId, b.RecordId}, ErrCodeValidationFailed},
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR0"}, ErrCodeTicketImageNotFound},
		{"foreign", []string{a.RecordId}, ErrCodeValidationFailed},
		{"missing", []string{""}, ErrCodeValidationFailed},
		{"over limit", make([]string, MaxTicketImages+1), ErrCodeValidationFailed},
	}
	for i := range invalidCases[4].ids {
		invalidCases[4].ids[i] = "20123456789ABCDEFGHJKMNPQR" + string(rune('0'+i%10))
	}
	for _, c := range invalidCases {
		t.Run(c.name, func(t *testing.T) {
			p := base
			p.ImageIds = c.ids
			if _, err := Create(rail, db, p); errorCode(err) != c.code {
				t.Fatalf("create with %s ids err = %v (code %q), want %q", c.name, err, errorCode(err), c.code)
			}
			res, err := List(rail, db, ListParam{})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != 1 {
				t.Fatalf("ticket total after %s = %d, want 1 (owner only)", c.name, res.Total)
			}
			ownerList, _ := List(rail, db, ListParam{})
			if len(ownerList.Tickets) != 1 || ownerList.Tickets[0].RecordId != owner.RecordId {
				t.Fatalf("tickets after %s = %+v, want owner unchanged", c.name, ownerList.Tickets)
			}
			assertImageOrder(t, "owner after "+c.name, ownerList.Tickets[0].Images, []TicketImage{a})
		})
	}

	entry, err := Create(rail, db, CreateParam{
		Title: "second", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{b.RecordId},
	})
	if err != nil {
		t.Fatalf("b should remain unbound after failed creates: %v", err)
	}
	assertImageOrder(t, "second", entry.Images, []TicketImage{b})
}

func TestDescriptionImageLimitErrorMessageIsUnchanged(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	_, err := Create(rail, db, CreateParam{
		Title: "too many", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: overLimitImageIds(),
	})
	if code := errorCode(err); code != ErrCodeValidationFailed {
		t.Fatalf("Create over limit err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
	}
	want := fmt.Sprintf("A Ticket can have at most %d images", MaxTicketImages)
	if msg := errorMsg(err); msg != want {
		t.Fatalf("Create over limit message = %q, want %q", msg, want)
	}
}

func TestCreateRollsBackTicketWhenImageAttachFails(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.png", imageTestPNG())

	if err := db.Exec(`CREATE TRIGGER fail_second_image BEFORE UPDATE ON ticket_image
		WHEN NEW.position >= 1 BEGIN SELECT RAISE(ABORT, 'boom'); END`).Error; err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	if _, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId, b.RecordId},
	}); err == nil {
		t.Fatal("Create should fail when Ticket Image update fails")
	}
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 0 {
		t.Fatalf("ticket total = %d, want 0 after rollback", res.Total)
	}

	if err := db.Exec("DROP TRIGGER fail_second_image").Error; err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	entry, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId},
	})
	if err != nil {
		t.Fatalf("Create after rollback should attach unbound image: %v", err)
	}
	assertImageOrder(t, "after rollback", entry.Images, []TicketImage{a})
}

func TestUpdateImageIdsOmittedPreservesAndEmptyRemovesAll(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.png", imageTestPNG())

	created, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	omitted, err := Update(rail, db, UpdateParam{
		RecordId: created.RecordId, Title: "edited", Home: "h", Description: "d",
	})
	if err != nil {
		t.Fatalf("Update omitted: %v", err)
	}
	assertImageOrder(t, "omitted", omitted.Images, []TicketImage{a, b})

	cleared, err := Update(rail, db, UpdateParam{
		RecordId: created.RecordId, Title: "edited", Home: "h", Description: "d",
		ImageIds: []string{},
	})
	if err != nil {
		t.Fatalf("Update empty: %v", err)
	}
	assertImageOrder(t, "empty", cleared.Images, nil)
	stored := ticketThroughList(t, rail, db, created.RecordId)
	assertImageOrder(t, "list after empty", stored.Images, nil)

	for _, img := range []TicketImage{a, b} {
		if _, err := DownloadImage(rail, db, img.RecordId); errorCode(err) != ErrCodeTicketImageNotFound {
			t.Fatalf("DownloadImage(%s) after removal err = %v (code %q), want %q", img.RecordId, err, errorCode(err), ErrCodeTicketImageNotFound)
		}
	}
}

func TestUpdatePreservesImageUpdatedAtWhenImageUnchanged(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.png", imageTestPNG())
	removed := uploadDomainImage(t, rail, db, "removed.png", imageTestPNG())
	added := uploadDomainImage(t, rail, db, "added.png", imageTestPNG())

	created, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId, b.RecordId, removed.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	old := atom.WrapTime(time.UnixMilli(1000))
	if err := db.Table(TableTicketImage).
		Where("record_id IN ?", []string{a.RecordId, b.RecordId, removed.RecordId}).
		Update("updated_at", old).Error; err != nil {
		t.Fatalf("set old updated_at: %v", err)
	}

	entry, err := Update(rail, db, UpdateParam{
		RecordId: created.RecordId, Title: "t", Home: "h", Description: "d",
		ImageIds: []string{a.RecordId, b.RecordId, added.RecordId},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertImageOrder(t, "update", entry.Images, []TicketImage{a, b, added})

	type updatedRow struct {
		RecordId  string
		Position  int
		UpdatedAt atom.Time
	}
	rows := make([]updatedRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Select("record_id, position, updated_at").
		Eq("ticket_record_id", created.RecordId).
		OrderAsc("position").
		Scan(&rows); err != nil {
		t.Fatalf("load image rows: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("attached rows = %d, want 3", len(rows))
	}
	for i := 0; i < 2; i++ {
		if !rows[i].UpdatedAt.Time.Equal(old.Time) {
			t.Fatalf("unchanged image %s updated_at = %v, want preserved %v", rows[i].RecordId, rows[i].UpdatedAt, old)
		}
	}
	if !rows[2].UpdatedAt.After(old) {
		t.Fatalf("newly attached image %s updated_at = %v, want after %v", rows[2].RecordId, rows[2].UpdatedAt, old)
	}
}

func TestUpdateReplacesImageSetInOrderAndKeepsContiguousPositions(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.png", imageTestPNG())
	removed := uploadDomainImage(t, rail, db, "removed.png", imageTestPNG())
	added := uploadDomainImage(t, rail, db, "added.png", imageTestPNG())

	created, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId, removed.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	entry, err := Update(rail, db, UpdateParam{
		RecordId: created.RecordId, Title: "edited", Home: "h", Description: "d",
		ImageIds: []string{b.RecordId, added.RecordId, a.RecordId},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	want := []TicketImage{b, added, a}
	assertImageOrder(t, "update", entry.Images, want)
	assertImageOrder(t, "list", ticketThroughList(t, rail, db, created.RecordId).Images, want)

	var rows []ticketImageRow
	if _, err := dbquery.NewQuery(rail, db).Table(TableTicketImage).
		Eq("ticket_record_id", created.RecordId).
		OrderAsc("position").
		Scan(&rows); err != nil {
		t.Fatalf("load image rows: %v", err)
	}
	if len(rows) != len(want) {
		t.Fatalf("attached rows = %d, want %d", len(rows), len(want))
	}
	for i, row := range rows {
		if row.RecordId != want[i].RecordId || row.Position != i {
			t.Fatalf("row[%d] = (%s, position %d), want (%s, %d)", i, row.RecordId, row.Position, want[i].RecordId, i)
		}
	}
	if _, err := DownloadImage(rail, db, removed.RecordId); errorCode(err) != ErrCodeTicketImageNotFound {
		t.Fatalf("removed image still downloadable err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketImageNotFound)
	}
}

func TestUpdateRejectsInvalidImageIdsWithoutChangingTicketOrImages(t *testing.T) {
	db := newDBWithHomes(t, "edited", "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.png", imageTestPNG())
	removed := uploadDomainImage(t, rail, db, "removed.png", imageTestPNG())
	fresh := uploadDomainImage(t, rail, db, "fresh.png", imageTestPNG())
	foreign := uploadDomainImage(t, rail, db, "foreign.png", imageTestPNG())

	if _, err := Create(rail, db, CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{foreign.RecordId},
	}); err != nil {
		t.Fatalf("Create owner: %v", err)
	}

	created, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId, removed.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	base := UpdateParam{RecordId: created.RecordId, Title: "edited", Home: "edited", Description: "edited"}
	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"duplicate", []string{fresh.RecordId, fresh.RecordId}, ErrCodeValidationFailed},
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR0"}, ErrCodeTicketImageNotFound},
		{"foreign", []string{fresh.RecordId, foreign.RecordId}, ErrCodeValidationFailed},
		{"missing", []string{""}, ErrCodeValidationFailed},
		{"over limit", overLimitImageIds(), ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := base
			p.ImageIds = c.ids
			if _, err := Update(rail, db, p); errorCode(err) != c.code {
				t.Fatalf("Update with %s ids err = %v (code %q), want %q", c.name, err, errorCode(err), c.code)
			}
			stored := ticketThroughList(t, rail, db, created.RecordId)
			if stored.Title != "t" || stored.Home != "h" || stored.Description != "d" {
				t.Fatalf("fields after %s = %q/%q/%q, want original", c.name, stored.Title, stored.Home, stored.Description)
			}
			assertImageOrder(t, "images after "+c.name, stored.Images, []TicketImage{a, removed, b})
		})
	}

	entry, err := Update(rail, db, UpdateParam{
		RecordId: created.RecordId, Title: "ok", Home: "h", Description: "d",
		ImageIds: []string{fresh.RecordId},
	})
	if err != nil {
		t.Fatalf("fresh image should remain unbound after failed updates: %v", err)
	}
	assertImageOrder(t, "attach fresh", entry.Images, []TicketImage{fresh})
}

func TestUpdateRejectsImageChangesOnReadOnlyTickets(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	paths := []struct {
		name      string
		target    string
		preFollow bool
	}{
		{"followed", StatusFollowed, false},
		{"done", StatusDone, true},
		{"closed", StatusClosed, true},
	}
	for _, c := range paths {
		t.Run(c.name, func(t *testing.T) {
			img := uploadDomainImage(t, rail, db, c.name+".png", imageTestPNG())
			created, err := Create(rail, db, CreateParam{
				Title: "t", Home: "h", Description: "d", Status: StatusReady,
				ImageIds: []string{img.RecordId},
			})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if c.preFollow {
				if _, err := Transition(rail, db, created.RecordId, StatusFollowed, ""); err != nil {
					t.Fatalf("Transition followed: %v", err)
				}
			}
			if _, err := Transition(rail, db, created.RecordId, c.target, ""); err != nil {
				t.Fatalf("Transition %s: %v", c.target, err)
			}
			_, err = Update(rail, db, UpdateParam{
				RecordId: created.RecordId, Title: "edited", Home: "h", Description: "d",
				ImageIds: []string{},
			})
			if code := errorCode(err); code != ErrCodeTicketReadOnly {
				t.Fatalf("Update %s err = %v (code %q), want %q", c.name, err, code, ErrCodeTicketReadOnly)
			}
			assertImageOrder(t, "images after "+c.name, ticketThroughList(t, rail, db, created.RecordId).Images, []TicketImage{img})
		})
	}

	t.Run("deleted", func(t *testing.T) {
		img := uploadDomainImage(t, rail, db, "deleted.png", imageTestPNG())
		created, err := Create(rail, db, CreateParam{
			Title: "t2", Home: "h", Description: "d", Status: StatusDraft,
			ImageIds: []string{img.RecordId},
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := Delete(rail, db, created.RecordId); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		_, err = Update(rail, db, UpdateParam{
			RecordId: created.RecordId, Title: "edited", Home: "h", Description: "d",
			ImageIds: []string{},
		})
		if code := errorCode(err); code != ErrCodeTicketReadOnly {
			t.Fatalf("Update deleted err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
		}
		del, err := ListDeleted(rail, db, ListParam{})
		if err != nil {
			t.Fatalf("ListDeleted: %v", err)
		}
		if len(del.Tickets) != 1 {
			t.Fatalf("deleted tickets = %+v, want one", del.Tickets)
		}
		assertImageOrder(t, "deleted images", del.Tickets[0].Images, []TicketImage{img})
	})
}

func TestUpdateRollsBackFieldsAndImagesOnFailure(t *testing.T) {
	db := newDBWithHomes(t, "edited", "h")
	rail := miso.EmptyRail()
	a := uploadDomainImage(t, rail, db, "a.png", imageTestPNG())
	b := uploadDomainImage(t, rail, db, "b.png", imageTestPNG())
	c := uploadDomainImage(t, rail, db, "c.png", imageTestPNG())

	created, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ImageIds: []string{a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Run("image attach failure rolls back fields and removal", func(t *testing.T) {
		if err := db.Exec(`CREATE TRIGGER fail_attach_new BEFORE UPDATE ON ticket_image
			WHEN NEW.record_id = '` + c.RecordId + `' BEGIN SELECT RAISE(ABORT, 'boom'); END`).Error; err != nil {
			t.Fatalf("create trigger: %v", err)
		}
		_, err := Update(rail, db, UpdateParam{
			RecordId: created.RecordId, Title: "edited", Home: "edited", Description: "edited",
			ImageIds: []string{a.RecordId, c.RecordId},
		})
		if err == nil {
			t.Fatal("Update should fail when Ticket Image update fails")
		}
		if err := db.Exec("DROP TRIGGER fail_attach_new").Error; err != nil {
			t.Fatalf("drop trigger: %v", err)
		}
		stored := ticketThroughList(t, rail, db, created.RecordId)
		if stored.Title != "t" || stored.Home != "h" || stored.Description != "d" {
			t.Fatalf("fields after rollback = %q/%q/%q, want original", stored.Title, stored.Home, stored.Description)
		}
		assertImageOrder(t, "images after rollback", stored.Images, []TicketImage{a, b})
		if _, err := DownloadImage(rail, db, b.RecordId); err != nil {
			t.Fatalf("omitted image b should still exist after rollback: %v", err)
		}
	})

	t.Run("ticket update failure keeps images", func(t *testing.T) {
		if err := db.Exec(`CREATE TRIGGER fail_ticket_update BEFORE UPDATE ON ticket
			WHEN NEW.title = 'boom' BEGIN SELECT RAISE(ABORT, 'boom'); END`).Error; err != nil {
			t.Fatalf("create trigger: %v", err)
		}
		_, err := Update(rail, db, UpdateParam{
			RecordId: created.RecordId, Title: "boom", Home: "h", Description: "d",
			ImageIds: []string{},
		})
		if err == nil {
			t.Fatal("Update should fail when ticket update fails")
		}
		if err := db.Exec("DROP TRIGGER fail_ticket_update").Error; err != nil {
			t.Fatalf("drop trigger: %v", err)
		}
		stored := ticketThroughList(t, rail, db, created.RecordId)
		if stored.Title != "t" {
			t.Fatalf("title after rollback = %q, want original", stored.Title)
		}
		assertImageOrder(t, "images after ticket failure", stored.Images, []TicketImage{a, b})
	})

	entry, err := Update(rail, db, UpdateParam{
		RecordId: created.RecordId, Title: "ok", Home: "h", Description: "d",
		ImageIds: []string{a.RecordId, c.RecordId},
	})
	if err != nil {
		t.Fatalf("Update after rollback: %v", err)
	}
	assertImageOrder(t, "update after rollback", entry.Images, []TicketImage{a, c})
}

func TestDeleteRestoreKeepImagesAndDownload(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	img := uploadDomainImage(t, rail, db, "kept.png", imageTestPNG())

	created, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusReady,
		ImageIds: []string{img.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertImageOrder(t, "create", created.Images, []TicketImage{img})

	deleted, err := Delete(rail, db, created.RecordId)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertImageOrder(t, "delete", deleted.Images, []TicketImage{img})

	del, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	if len(del.Tickets) != 1 {
		t.Fatalf("deleted list = %+v, want one ticket", del.Tickets)
	}
	assertImageOrder(t, "deleted list", del.Tickets[0].Images, []TicketImage{img})

	got, err := DownloadImage(rail, db, img.RecordId)
	if err != nil {
		t.Fatalf("DownloadImage deleted ticket image: %v", err)
	}
	if !bytes.Equal(got.Data, imageTestPNG()) {
		t.Fatalf("downloaded bytes = %q, want exact bytes", got.Data)
	}

	restored, err := Restore(rail, db, created.RecordId)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	assertImageOrder(t, "restore", restored.Images, []TicketImage{img})
}
