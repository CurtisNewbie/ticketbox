// Seam: editdraft sweep — expired unbound Ticket Artifacts are deleted with their files while
// recent and attached artifacts remain, against a temporary SQLite database and artifact directory.
package editdraft

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func uploadAgedArtifact(t *testing.T, rail miso.Rail, db *gorm.DB, filename string, createdAtMillis int64) ticket.TicketArtifact {
	t.Helper()
	artifact, err := ticket.UploadArtifact(rail, db, ticket.UploadArtifactParam{
		Filename: filename,
		Data:     []byte("<!DOCTYPE html><html><body>" + filename + "</body></html>"),
	})
	if err != nil {
		t.Fatalf("upload artifact %q: %v", filename, err)
	}
	ageArtifact(t, db, artifact.RecordId, createdAtMillis)
	return artifact
}

func ageArtifact(t *testing.T, db *gorm.DB, id string, createdAtMillis int64) {
	t.Helper()
	if err := db.Table(ticket.TableTicketArtifact).
		Where("record_id = ?", id).
		Update("created_at", atom.WrapTime(time.UnixMilli(createdAtMillis))).Error; err != nil {
		t.Fatalf("age artifact %s to %d: %v", id, createdAtMillis, err)
	}
}

func assertArtifactDeleted(t *testing.T, rail miso.Rail, db *gorm.DB, id string) {
	t.Helper()
	if _, err := ticket.DownloadArtifact(rail, db, id); errorCode(err) != ticket.ErrCodeTicketArtifactNotFound {
		t.Fatalf("artifact %s err = %v (code %q), want deleted (%q)", id, err, errorCode(err), ticket.ErrCodeTicketArtifactNotFound)
	}
	if _, err := os.Stat(filepath.Join(ticket.ArtifactDir(), id)); !os.IsNotExist(err) {
		t.Fatalf("artifact %s file stat err = %v, want not exist", id, err)
	}
}

func assertArtifactKept(t *testing.T, rail miso.Rail, db *gorm.DB, id string) {
	t.Helper()
	if _, err := ticket.DownloadArtifact(rail, db, id); err != nil {
		t.Fatalf("artifact %s should remain downloadable: %v", id, err)
	}
	if _, err := os.Stat(filepath.Join(ticket.ArtifactDir(), id)); err != nil {
		t.Fatalf("artifact %s file should remain: %v", id, err)
	}
}

func TestSweepDeletesExpiredUnboundArtifactsAndKeepsRecentAttachedAndChat(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	cutoff := now - sweepRetentionMillis
	oldAt := cutoff - 1

	old := uploadAgedArtifact(t, rail, db, "old.html", oldAt)
	exact := uploadAgedArtifact(t, rail, db, "exact.html", cutoff)
	recent := uploadAgedArtifact(t, rail, db, "recent.html", cutoff+1)

	ticketArtifact := uploadAgedArtifact(t, rail, db, "ticket.html", oldAt)
	if _, err := ticket.Create(rail, db, ticket.CreateParam{
		Title: "t", Home: "h", Description: "d", Status: ticket.StatusReady,
		ArtifactIds: []string{ticketArtifact.RecordId},
	}); err != nil {
		t.Fatalf("create ticket with artifact: %v", err)
	}
	ageArtifact(t, db, ticketArtifact.RecordId, oldAt)

	chatArtifact := uploadAgedArtifact(t, rail, db, "chat.html", oldAt)
	if err := db.Table(ticket.TableTicketArtifact).
		Where("record_id = ?", chatArtifact.RecordId).
		Update("agent_chat_session_id", "ses_chat_keep").Error; err != nil {
		t.Fatalf("attach artifact to chat: %v", err)
	}
	ageArtifact(t, db, chatArtifact.RecordId, oldAt)

	commentArtifact := uploadAgedArtifact(t, rail, db, "comment.html", oldAt)
	if err := db.Table(ticket.TableTicketArtifact).
		Where("record_id = ?", commentArtifact.RecordId).
		Update("comment_record_id", "20123456789ABCDEFGHJKMNPQR2").Error; err != nil {
		t.Fatalf("attach artifact to comment: %v", err)
	}
	ageArtifact(t, db, commentArtifact.RecordId, oldAt)

	if err := Sweep(rail, db, now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	assertArtifactDeleted(t, rail, db, old.RecordId)
	assertArtifactKept(t, rail, db, exact.RecordId)
	assertArtifactKept(t, rail, db, recent.RecordId)
	assertArtifactKept(t, rail, db, ticketArtifact.RecordId)
	assertArtifactKept(t, rail, db, chatArtifact.RecordId)
	assertArtifactKept(t, rail, db, commentArtifact.RecordId)
}
