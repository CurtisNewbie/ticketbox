// Seam: Ticket Artifact domain service — upload validation, filesystem storage, exact-byte
// download, filename sanitization and ticket binding against a temporary SQLite database and
// temporary artifact directory.
package ticket

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func artifactTestHTML(body string) []byte {
	return []byte("<!DOCTYPE html><html><body>" + body + "</body></html>")
}

func uploadDomainArtifact(t *testing.T, rail miso.Rail, db *gorm.DB, filename string, data []byte) TicketArtifact {
	t.Helper()
	artifact, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: filename, Data: data})
	if err != nil {
		t.Fatalf("UploadArtifact %q: %v", filename, err)
	}
	return artifact
}

func artifactDirEntries(t *testing.T) []os.DirEntry {
	t.Helper()
	entries, err := os.ReadDir(ArtifactDir())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read artifact dir: %v", err)
	}
	return entries
}

func TestUploadArtifactSniffsHTMLSanitizesFilenameAndDownloadReturnsExactBytes(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	data := artifactTestHTML("<h1>Prototype</h1><script>window.x = 1</script>")

	artifact := uploadDomainArtifact(t, rail, db, "  ../../etc/proto\r\n.html  ", data)
	if len(artifact.RecordId) != 27 {
		t.Fatalf("id = %q, want 27 characters", artifact.RecordId)
	}
	if artifact.Filename != "proto.html" {
		t.Fatalf("filename = %q, want %q", artifact.Filename, "proto.html")
	}
	if artifact.ContentType != ArtifactContentType {
		t.Fatalf("contentType = %q, want %q", artifact.ContentType, ArtifactContentType)
	}
	if artifact.Size != int64(len(data)) {
		t.Fatalf("size = %d, want %d", artifact.Size, len(data))
	}
	if artifact.Url != "/ticket/artifact?id="+artifact.RecordId {
		t.Fatalf("url = %q, want relative artifact url", artifact.Url)
	}

	stored, err := os.ReadFile(filepath.Join(ArtifactDir(), artifact.RecordId))
	if err != nil {
		t.Fatalf("stored artifact file: %v", err)
	}
	if !bytes.Equal(stored, data) {
		t.Fatalf("stored bytes = %q, want %q", stored, data)
	}

	got, err := DownloadArtifact(rail, db, artifact.RecordId)
	if err != nil {
		t.Fatalf("DownloadArtifact: %v", err)
	}
	if !bytes.Equal(got.Data, data) {
		t.Fatalf("downloaded bytes = %q, want exact uploaded %q", got.Data, data)
	}
	if got.Filename != artifact.Filename || got.ContentType != artifact.ContentType || got.Size != artifact.Size {
		t.Fatalf("download metadata = %+v, want %+v", got.TicketArtifact, artifact)
	}
}

func TestUploadArtifactSniffsImageTypesAndReturnsExactBytes(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := []struct {
		filename     string
		data         []byte
		wantType     string
		wantFilename string
	}{
		{"a.png", imageTestPNG(), ImageTypePNG, "a.png"},
		{"b.jpg", imageTestJPEG(), ImageTypeJPEG, "b.jpg"},
		{"c.gif", imageTestGIF(), ImageTypeGIF, "c.gif"},
		{"d.webp", imageTestWebP(), ImageTypeWebP, "d.webp"},
		{"mismatched.txt", imageTestPNG(), ImageTypePNG, "mismatched.txt"},
	}
	for _, c := range cases {
		t.Run(c.wantType+"/"+c.filename, func(t *testing.T) {
			artifact := uploadDomainArtifact(t, rail, db, c.filename, c.data)
			if artifact.ContentType != c.wantType {
				t.Fatalf("contentType = %q, want %q", artifact.ContentType, c.wantType)
			}
			if artifact.Filename != c.wantFilename {
				t.Fatalf("filename = %q, want %q", artifact.Filename, c.wantFilename)
			}
			if artifact.Size != int64(len(c.data)) {
				t.Fatalf("size = %d, want %d", artifact.Size, len(c.data))
			}
			if artifact.Url != "/ticket/artifact?id="+artifact.RecordId {
				t.Fatalf("url = %q, want relative artifact url", artifact.Url)
			}
			stored, err := os.ReadFile(filepath.Join(ArtifactDir(), artifact.RecordId))
			if err != nil {
				t.Fatalf("stored artifact file: %v", err)
			}
			if !bytes.Equal(stored, c.data) {
				t.Fatalf("stored bytes = %q, want exact uploaded %q", stored, c.data)
			}
			got, err := DownloadArtifact(rail, db, artifact.RecordId)
			if err != nil {
				t.Fatalf("DownloadArtifact: %v", err)
			}
			if !bytes.Equal(got.Data, c.data) {
				t.Fatalf("downloaded bytes = %q, want exact uploaded %q", got.Data, c.data)
			}
			if got.Filename != artifact.Filename || got.ContentType != artifact.ContentType || got.Size != artifact.Size {
				t.Fatalf("download metadata = %+v, want %+v", got.TicketArtifact, artifact)
			}
		})
	}
}

func TestUploadArtifactRejectsEmptyUnsupportedAndOversizedWithoutRowOrFile(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := []struct {
		name   string
		data   []byte
		msgSub string
	}{
		{"empty", nil, "empty"},
		{"non-html", []byte("just some text"), "HTML"},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "HTML"},
		{"pdf", []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n"), "HTML"},
		{"oversized", append(artifactTestHTML(""), bytes.Repeat([]byte("x"), MaxArtifactSize)...), "10"},
		{"oversized image", append(imageTestPNG(), bytes.Repeat([]byte("x"), MaxArtifactSize)...), "10"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "a.html", Data: c.data})
			if errorCode(err) != ErrCodeValidationFailed {
				t.Fatalf("UploadArtifact err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
			}
			if !strings.Contains(strings.ToLower(errorMsg(err)), strings.ToLower(c.msgSub)) {
				t.Fatalf("msg = %q, want it to mention %q", errorMsg(err), c.msgSub)
			}
		})
	}

	var rows int64
	if err := db.Table(TableTicketArtifact).Count(&rows).Error; err != nil {
		t.Fatalf("count artifacts: %v", err)
	}
	if rows != 0 {
		t.Fatalf("artifact rows = %d, want 0 after failed uploads", rows)
	}
	if entries := artifactDirEntries(t); len(entries) != 0 {
		t.Fatalf("artifact files = %d, want 0 after failed uploads", len(entries))
	}
}

func TestUploadArtifactInsertFailureRemovesWrittenFile(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	trigger := `CREATE TRIGGER fail_artifact_insert BEFORE INSERT ON ` + TableTicketArtifact + `
		WHEN NEW.filename = 'fail.html' BEGIN SELECT RAISE(ABORT, 'insert failed'); END`
	if err := db.Exec(trigger).Error; err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	_, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "fail.html", Data: artifactTestHTML("fail")})
	if err == nil {
		t.Fatal("UploadArtifact should fail when metadata insert fails")
	}
	var count int64
	if err := db.Table(TableTicketArtifact).Count(&count).Error; err != nil {
		t.Fatalf("count artifacts: %v", err)
	}
	entries := artifactDirEntries(t)
	if count != 0 || len(entries) != 0 {
		t.Fatalf("failed insert left rows=%d files=%d, want none", count, len(entries))
	}
}

func TestUploadArtifactAcceptsExactSizeLimit(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	data := make([]byte, MaxArtifactSize)
	copy(data, artifactTestHTML(""))
	artifact := uploadDomainArtifact(t, rail, db, "limit.html", data)
	if artifact.Size != MaxArtifactSize {
		t.Fatalf("size = %d, want %d", artifact.Size, MaxArtifactSize)
	}
}

func TestUploadArtifactSanitizesFilename(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	data := artifactTestHTML("sanitize")
	longName := strings.Repeat("é", 300) + ".html"

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"strips directory", "../../etc/passwd.html", "passwd.html"},
		{"strips windows directory", `C:\temp\proto.html`, "proto.html"},
		{"removes control characters", "a\x00b\r\nc.html", "abc.html"},
		{"trims spaces", "  proto.html  ", "proto.html"},
		{"blank fallback", "  ", "artifact.html"},
		{"control fallback", "\x00", "artifact.html"},
		{"dot fallback", ".", "artifact.html"},
		{"caps runes not bytes", longName, strings.Repeat("é", MaxArtifactFilenameRunes)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			artifact := uploadDomainArtifact(t, rail, db, c.in, data)
			if artifact.Filename != c.want {
				t.Fatalf("filename = %q, want %q", artifact.Filename, c.want)
			}
			if utf8.RuneCountInString(artifact.Filename) > MaxArtifactFilenameRunes {
				t.Fatalf("filename runes = %d, want <= %d", utf8.RuneCountInString(artifact.Filename), MaxArtifactFilenameRunes)
			}
		})
	}
}

func TestUploadArtifactImageFilenameFallbacksUseDetectedType(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	cases := []struct {
		name string
		in   string
		data []byte
		want string
	}{
		{"blank png", "  ", imageTestPNG(), "artifact.png"},
		{"control jpg", "\x00", imageTestJPEG(), "artifact.jpg"},
		{"dot gif", ".", imageTestGIF(), "artifact.gif"},
		{"blank webp", "", imageTestWebP(), "artifact.webp"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			artifact := uploadDomainArtifact(t, rail, db, c.in, c.data)
			if artifact.Filename != c.want {
				t.Fatalf("filename = %q, want %q", artifact.Filename, c.want)
			}
		})
	}
}

func TestDownloadArtifactMissingUnknownAndUnreadableFile(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, id := range []string{"", "   ", "20123456789ABCDEFGHJKMNPQR0"} {
		if _, err := DownloadArtifact(rail, db, id); errorCode(err) != ErrCodeTicketArtifactNotFound {
			t.Fatalf("DownloadArtifact(%q) err = %v (code %q), want %q", id, err, errorCode(err), ErrCodeTicketArtifactNotFound)
		}
	}

	artifact := uploadDomainArtifact(t, rail, db, "gone.html", artifactTestHTML("gone"))
	if err := os.Remove(filepath.Join(ArtifactDir(), artifact.RecordId)); err != nil {
		t.Fatalf("remove stored artifact file: %v", err)
	}
	_, err := DownloadArtifact(rail, db, artifact.RecordId)
	if err == nil {
		t.Fatal("DownloadArtifact with missing stored file returned nil error")
	}
	if code := errorCode(err); code == ErrCodeTicketArtifactNotFound || code == ErrCodeValidationFailed {
		t.Fatalf("DownloadArtifact missing file err = %v (code %q), want internal error", err, code)
	}
}

func assertArtifactOrder(t *testing.T, label string, got []TicketArtifact, want []TicketArtifact) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s artifacts = null, want array", label)
	}
	if len(got) != len(want) {
		t.Fatalf("%s artifacts = %+v, want %+v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s artifacts[%d] = %+v, want %+v", label, i, got[i], want[i])
		}
	}
}

func TestCreateBindsArtifactsInOrderAndEntriesCarryArtifactArrays(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	a := uploadDomainArtifact(t, rail, db, "a.html", artifactTestHTML("a"))
	b := uploadDomainArtifact(t, rail, db, "b.png", imageTestPNG())
	c := uploadDomainArtifact(t, rail, db, "c.html", artifactTestHTML("c"))

	entry, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ArtifactIds: []string{c.RecordId, a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := []TicketArtifact{c, a, b}
	assertArtifactOrder(t, "create", entry.Artifacts, want)

	got, err := Get(rail, db, entry.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertArtifactOrder(t, "get", got.Artifacts, want)

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(res.Tickets) != 1 {
		t.Fatalf("list = %+v, want one ticket", res.Tickets)
	}
	assertArtifactOrder(t, "list", res.Tickets[0].Artifacts, want)

	if _, err := Create(rail, db, CreateParam{Title: "empty", Home: "h", Description: "d", Status: StatusDraft}); err != nil {
		t.Fatalf("Create empty: %v", err)
	}
	empty, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List with empty ticket: %v", err)
	}
	var emptyEntry Entry
	for _, candidate := range empty.Tickets {
		if candidate.Title == "empty" {
			emptyEntry = candidate
		}
	}
	assertArtifactOrder(t, "empty", emptyEntry.Artifacts, nil)
	if emptyEntry.Artifacts == nil {
		t.Fatal("empty artifacts = nil, want empty array")
	}
}

func TestTicketArtifactBindingValidationIsAtomic(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	a := uploadDomainArtifact(t, rail, db, "a.html", artifactTestHTML("a"))
	b := uploadDomainArtifact(t, rail, db, "b.html", artifactTestHTML("b"))

	owner, err := Create(rail, db, CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: StatusDraft,
		ArtifactIds: []string{a.RecordId},
	})
	if err != nil {
		t.Fatalf("Create owner: %v", err)
	}
	other, err := Create(rail, db, CreateParam{
		Title: "other", Home: "h", Description: "d", Status: StatusDraft,
		ArtifactIds: []string{b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create other: %v", err)
	}
	commentOwned := uploadDomainArtifact(t, rail, db, "comment.html", artifactTestHTML("comment"))
	commentId := "20123456789ABCDEFGHJKMNPQR2"
	if err := db.Table(TableTicketArtifact).Where("record_id = ?", commentOwned.RecordId).Update("comment_record_id", commentId).Error; err != nil {
		t.Fatalf("mark artifact comment-owned: %v", err)
	}

	overLimit := make([]string, MaxTicketArtifacts+1)
	for i := range overLimit {
		overLimit[i] = "20123456789ABCDEFGHJKMNPQR" + string(rune('0'+i%10)) + string(rune('A'+i/10))
	}

	base := CreateParam{Title: "invalid", Home: "h", Description: "d", Status: StatusDraft}
	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"duplicate", []string{a.RecordId, a.RecordId}, ErrCodeValidationFailed},
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR0"}, ErrCodeTicketArtifactNotFound},
		{"foreign ticket", []string{b.RecordId}, ErrCodeValidationFailed},
		{"comment owned", []string{commentOwned.RecordId}, ErrCodeValidationFailed},
		{"blank", []string{"  "}, ErrCodeValidationFailed},
		{"over limit", overLimit, ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := base
			p.ArtifactIds = c.ids
			_, err := Create(rail, db, p)
			if code := errorCode(err); code != c.code {
				t.Fatalf("Create with %s ids err = %v (code %q), want %q", c.name, err, code, c.code)
			}
			if c.name == "foreign ticket" || c.name == "comment owned" {
				if msg := errorMsg(err); !strings.Contains(msg, "is already attached") {
					t.Fatalf("attached err msg = %q, want already attached wording", msg)
				}
			}
			res, err := List(rail, db, ListParam{})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if res.Total != 2 {
				t.Fatalf("ticket total after %s = %d, want 2", c.name, res.Total)
			}
			gotOwner, err := Get(rail, db, owner.RecordId)
			if err != nil {
				t.Fatalf("Get owner: %v", err)
			}
			assertArtifactOrder(t, "owner after "+c.name, gotOwner.Artifacts, []TicketArtifact{a})
			gotOther, err := Get(rail, db, other.RecordId)
			if err != nil {
				t.Fatalf("Get other: %v", err)
			}
			assertArtifactOrder(t, "other after "+c.name, gotOther.Artifacts, []TicketArtifact{b})
		})
	}

	updated, err := Update(rail, db, UpdateParam{
		RecordId: owner.RecordId, Title: "owner", Home: "h", Description: "d",
		ArtifactIds: []string{other.Artifacts[0].RecordId},
	})
	if code := errorCode(err); code != ErrCodeValidationFailed {
		t.Fatalf("Update claiming foreign artifact err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
	}
	if updated.RecordId != "" {
		t.Fatalf("rejected update returned entry %+v", updated)
	}
	gotOwner, err := Get(rail, db, owner.RecordId)
	if err != nil {
		t.Fatalf("Get owner after rejected update: %v", err)
	}
	assertArtifactOrder(t, "owner after rejected update", gotOwner.Artifacts, []TicketArtifact{a})
}

func TestTicketUpdateArtifactIdsKeepReplaceClearAndDeleteRemovedFiles(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	a := uploadDomainArtifact(t, rail, db, "a.html", artifactTestHTML("a"))
	b := uploadDomainArtifact(t, rail, db, "b.html", artifactTestHTML("b"))
	c := uploadDomainArtifact(t, rail, db, "c.html", artifactTestHTML("c"))
	entry, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusDraft,
		ArtifactIds: []string{a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	kept, err := Update(rail, db, UpdateParam{
		RecordId: entry.RecordId, Title: "t2", Home: "h", Description: "d",
	})
	if err != nil {
		t.Fatalf("Update omitted artifacts: %v", err)
	}
	assertArtifactOrder(t, "omitted", kept.Artifacts, []TicketArtifact{a, b})

	replaced, err := Update(rail, db, UpdateParam{
		RecordId: entry.RecordId, Title: "t3", Home: "h", Description: "d",
		ArtifactIds: []string{b.RecordId, c.RecordId},
	})
	if err != nil {
		t.Fatalf("Update replace artifacts: %v", err)
	}
	assertArtifactOrder(t, "replaced", replaced.Artifacts, []TicketArtifact{b, c})
	if _, err := DownloadArtifact(rail, db, a.RecordId); errorCode(err) != ErrCodeTicketArtifactNotFound {
		t.Fatalf("removed artifact a err = %v (code %q), want not found", err, errorCode(err))
	}
	if _, err := os.Stat(filepath.Join(ArtifactDir(), a.RecordId)); !os.IsNotExist(err) {
		t.Fatalf("removed artifact a file stat err = %v, want not exist", err)
	}
	if _, err := DownloadArtifact(rail, db, b.RecordId); err != nil {
		t.Fatalf("kept artifact b should remain downloadable: %v", err)
	}

	cleared, err := Update(rail, db, UpdateParam{
		RecordId: entry.RecordId, Title: "t4", Home: "h", Description: "d",
		ArtifactIds: []string{},
	})
	if err != nil {
		t.Fatalf("Update clear artifacts: %v", err)
	}
	assertArtifactOrder(t, "cleared", cleared.Artifacts, nil)
	for _, id := range []string{b.RecordId, c.RecordId} {
		if _, err := DownloadArtifact(rail, db, id); errorCode(err) != ErrCodeTicketArtifactNotFound {
			t.Fatalf("cleared artifact %s err = %v (code %q), want not found", id, err, errorCode(err))
		}
		if _, err := os.Stat(filepath.Join(ArtifactDir(), id)); !os.IsNotExist(err) {
			t.Fatalf("cleared artifact %s file stat err = %v, want not exist", id, err)
		}
	}

	fresh := uploadDomainArtifact(t, rail, db, "fresh.html", artifactTestHTML("fresh"))
	reordered, err := Update(rail, db, UpdateParam{
		RecordId: entry.RecordId, Title: "t5", Home: "h", Description: "d",
		ArtifactIds: []string{fresh.RecordId},
	})
	if err != nil {
		t.Fatalf("Update attach fresh artifact: %v", err)
	}
	assertArtifactOrder(t, "fresh", reordered.Artifacts, []TicketArtifact{fresh})
	keptAgain, err := Update(rail, db, UpdateParam{
		RecordId: entry.RecordId, Title: "t6", Home: "h", Description: "d",
		ArtifactIds: []string{fresh.RecordId},
	})
	if err != nil {
		t.Fatalf("Update idempotent artifacts: %v", err)
	}
	assertArtifactOrder(t, "idempotent", keptAgain.Artifacts, []TicketArtifact{fresh})
	if _, err := DownloadArtifact(rail, db, fresh.RecordId); err != nil {
		t.Fatalf("idempotent update removed fresh artifact: %v", err)
	}
}

func TestTicketDeleteAndRestorePreserveArtifacts(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	a := uploadDomainArtifact(t, rail, db, "a.html", artifactTestHTML("a"))
	entry, err := Create(rail, db, CreateParam{
		Title: "t", Home: "h", Description: "d", Status: StatusReady,
		ArtifactIds: []string{a.RecordId},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	deleted, err := Delete(rail, db, entry.RecordId)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertArtifactOrder(t, "deleted", deleted.Artifacts, []TicketArtifact{a})
	if _, err := DownloadArtifact(rail, db, a.RecordId); err != nil {
		t.Fatalf("deleted ticket artifact should remain downloadable: %v", err)
	}

	restored, err := Restore(rail, db, entry.RecordId)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	assertArtifactOrder(t, "restored", restored.Artifacts, []TicketArtifact{a})
	if _, err := DownloadArtifact(rail, db, a.RecordId); err != nil {
		t.Fatalf("restored ticket artifact should remain downloadable: %v", err)
	}
}
