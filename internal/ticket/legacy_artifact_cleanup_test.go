// Seam: ticket domain startup cleanup — drops the legacy ticket_artifact table and removes the
// legacy artifacts directory beside the SQLite database, idempotently.
package ticket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func TestCleanupLegacyArtifactsDropsTableAndRemovesDirectoryIdempotently(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS ticket_artifact (
		record_id TEXT PRIMARY KEY,
		ticket_record_id TEXT,
		filename TEXT NOT NULL,
		content_type TEXT NOT NULL,
		size INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	)`).Error; err != nil {
		t.Fatalf("create legacy ticket_artifact table: %v", err)
	}
	if err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_ticket_artifact_ticket_position ON ticket_artifact (ticket_record_id)`).Error; err != nil {
		t.Fatalf("create legacy ticket_artifact index: %v", err)
	}
	if err := db.Exec(`INSERT INTO ticket_artifact (record_id, filename, content_type, size, created_at, updated_at) VALUES ('20123456789ABCDEFGHJKMNPQR0', 'proto.html', 'text/html; charset=utf-8', 12, 1000, 1000)`).Error; err != nil {
		t.Fatalf("insert legacy ticket_artifact row: %v", err)
	}
	artifactDir := legacyArtifactDir()
	nested := filepath.Join(artifactDir, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("create legacy artifacts dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nested, "proto.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatalf("write legacy artifact file: %v", err)
	}
	keptDir := artifactDir + "-keep"
	if err := os.MkdirAll(keptDir, 0o755); err != nil {
		t.Fatalf("create sibling dir: %v", err)
	}

	if err := CleanupLegacyArtifacts(rail, db); err != nil {
		t.Fatalf("CleanupLegacyArtifacts: %v", err)
	}
	if db.Migrator().HasTable("ticket_artifact") {
		t.Fatal("legacy ticket_artifact table still exists after cleanup")
	}
	if _, err := os.Stat(artifactDir); !os.IsNotExist(err) {
		t.Fatalf("legacy artifacts dir stat err = %v, want not exist", err)
	}
	if _, err := os.Stat(keptDir); err != nil {
		t.Fatalf("sibling dir should remain: %v", err)
	}

	if err := CleanupLegacyArtifacts(rail, db); err != nil {
		t.Fatalf("second CleanupLegacyArtifacts: %v", err)
	}
	if db.Migrator().HasTable("ticket_artifact") {
		t.Fatal("legacy ticket_artifact table reappeared after second cleanup")
	}
	if _, err := os.Stat(artifactDir); !os.IsNotExist(err) {
		t.Fatalf("legacy artifacts dir stat err = %v, want still absent", err)
	}
}

func TestCleanupLegacyArtifactsWarnsOnDirectoryRemovalFailureWithoutBlockingStartup(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	artifactDir := legacyArtifactDir()
	if err := os.MkdirAll(artifactDir, 0o755); err != nil {
		t.Fatalf("create legacy artifacts dir: %v", err)
	}
	kept := filepath.Join(artifactDir, "proto.html")
	if err := os.WriteFile(kept, []byte("<html></html>"), 0o644); err != nil {
		t.Fatalf("write legacy artifact file: %v", err)
	}
	if err := os.Chmod(artifactDir, 0o555); err != nil {
		t.Fatalf("make legacy artifacts dir read-only: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(artifactDir, 0o755)
		_ = os.RemoveAll(artifactDir)
	})

	if err := CleanupLegacyArtifacts(rail, db); err != nil {
		t.Fatalf("CleanupLegacyArtifacts returned error on directory removal failure: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatalf("legacy artifact file should remain when directory removal fails: %v", err)
	}
}

func TestCleanupLegacyArtifactsReturnsDatabaseErrors(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}
	if err := CleanupLegacyArtifacts(rail, db); err == nil {
		t.Fatal("CleanupLegacyArtifacts on closed db = nil, want error")
	}
}
