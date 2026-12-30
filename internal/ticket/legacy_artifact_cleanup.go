package ticket

import (
	"os"
	"path/filepath"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const legacyArtifactTable = "ticket_artifact"

func legacyArtifactDir() string {
	return filepath.Join(filepath.Dir(miso.GetPropStr(sqlite.PropSqliteFile)), "artifacts")
}

func CleanupLegacyArtifacts(rail miso.Rail, db *gorm.DB) error {
	if err := db.Migrator().DropTable(legacyArtifactTable); err != nil {
		return errs.Wrapf(err, "failed to drop legacy ticket_artifact table")
	}
	dir := legacyArtifactDir()
	if err := os.RemoveAll(dir); err != nil {
		rail.Warnf("Failed to remove legacy Ticket Artifact directory %s: %v", dir, err)
	}
	return nil
}
