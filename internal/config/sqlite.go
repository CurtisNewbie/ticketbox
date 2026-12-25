package config

import (
	"os"
	"path/filepath"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

const sqliteFileName = "ticketbox.db"

func ticketboxDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", errs.Wrap(err)
	}
	return filepath.Join(home, ".ticketbox"), nil
}

func ensureTicketboxDir() (string, error) {
	dir, err := ticketboxDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", errs.Wrapf(err, "failed to create ticketbox dir: %v", dir)
	}
	return dir, nil
}

// PrepareSqlite points the sqlite middleware at ~/.ticketbox/ticketbox.db, creating its directory.
func PrepareSqlite() error {
	dir, err := ensureTicketboxDir()
	if err != nil {
		return err
	}
	miso.SetProp(sqlite.PropSqliteFile, filepath.Join(dir, sqliteFileName))
	return nil
}

// SqlitePath returns the sqlite database file: <home>/.ticketbox/ticketbox.db
func SqlitePath() (string, error) {
	dir, err := ticketboxDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, sqliteFileName), nil
}
