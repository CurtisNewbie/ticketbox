// Seam: Spawn domain service — ordered validation and error chaining against a real temporary
// SQLite database and a fake launcher.
package spawn

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type failLauncher struct{}

func (failLauncher) ResolveBinary(string) (string, error) {
	return "", errors.New("unexpected ResolveBinary call")
}

func (failLauncher) ListSessions(string) ([]Session, error) {
	return nil, errors.New("unexpected ListSessions call")
}

func (failLauncher) NewWindow(WindowRequest) (string, error) {
	return "", errors.New("unexpected NewWindow call")
}

func (failLauncher) NewSessionWindow(WindowRequest) (string, error) {
	return "", errors.New("unexpected NewSessionWindow call")
}

func (failLauncher) KillSession(string, string) error {
	return errors.New("unexpected KillSession call")
}

func (failLauncher) ListWindows(string) ([]AgentWindow, error) {
	return nil, errors.New("unexpected ListWindows call")
}

func (failLauncher) ListProcesses() ([]AgentProcess, error) {
	return nil, errors.New("unexpected ListProcesses call")
}

func (failLauncher) ListClients(string) ([]string, error) {
	return nil, errors.New("unexpected ListClients call")
}

func (failLauncher) SelectWindow(string, string, string) error {
	return errors.New("unexpected SelectWindow call")
}

func (failLauncher) SwitchClient(string, string, string) error {
	return errors.New("unexpected SwitchClient call")
}

func (failLauncher) KillWindow(string, string) error {
	return errors.New("unexpected KillWindow call")
}

func newSpawnTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ticketbox.db")
	miso.SetProp(sqlite.PropSqliteFile, dbPath)
	db, err := sqlite.NewConn(dbPath, false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("migrate ticket: %v", err)
	}
	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("migrate homeoption: %v", err)
	}
	return db
}

func spawnErrorCode(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Code()
	}
	return ""
}

func spawnErrorMessage(t *testing.T, err error) string {
	t.Helper()
	var me *errs.MisoErr
	if !errors.As(err, &me) {
		t.Fatalf("error = %v (%T), want *errs.MisoErr", err, err)
	}
	return me.Msg()
}

func TestSpawnChainsTicketLoadFailure(t *testing.T) {
	db := newSpawnTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("underlying sql db: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close sql db: %v", err)
	}

	_, err = Spawn(miso.EmptyRail(), db, Param{TicketId: "any", Agent: AgentOpencode}, failLauncher{})
	if spawnErrorCode(err) != ErrCodeFailed {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
	}
	if msg := spawnErrorMessage(t, err); msg != "Failed to load ticket any" {
		t.Fatalf("error msg = %q, want user-readable message without query detail", msg)
	}
	if errors.Unwrap(err) == nil {
		t.Fatalf("error = %v, want chained ticket query error", err)
	}
}

func TestSpawnChainsHomeOptionLoadFailure(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	created, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "t", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create ticket: %v", err)
	}
	if err := db.Exec("DROP TABLE " + homeoption.TableHomeOption).Error; err != nil {
		t.Fatalf("drop home_option: %v", err)
	}

	_, err = Spawn(rail, db, Param{TicketId: created.RecordId, Agent: AgentOpencode}, failLauncher{})
	if spawnErrorCode(err) != ErrCodeFailed {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
	}
	if msg := spawnErrorMessage(t, err); msg != `Failed to load Home Option for "ticketbox"` {
		t.Fatalf("error msg = %q, want user-readable message without query detail", msg)
	}
	if errors.Unwrap(err) == nil {
		t.Fatalf("error = %v, want chained Home Option query error", err)
	}
}

func TestSpawnPathInvalidDistinguishesStatErrorFromNotDirectory(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, "missing")
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	_, statErr := os.Stat(missing)
	if statErr == nil {
		t.Fatal("missing path unexpectedly exists")
	}

	cases := []struct {
		name       string
		path       string
		wantDetail string
		wantNot    string
		wantCause  bool
	}{
		{"missing path", missing, statErr.Error(), "is not a directory", true},
		{"file path", file, "is not a directory", statErr.Error(), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
				Name: "ticketbox", AbsolutePath: c.path,
			}); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			created, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
				Title: "t", Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
			})
			if err != nil {
				t.Fatalf("create ticket: %v", err)
			}

			_, err = Spawn(rail, db, Param{TicketId: created.RecordId, Agent: AgentOpencode}, failLauncher{})
			if spawnErrorCode(err) != ErrCodePathInvalid {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodePathInvalid)
			}
			msg := spawnErrorMessage(t, err)
			if !strings.Contains(msg, c.wantDetail) {
				t.Fatalf("error msg = %q, want detail %q", msg, c.wantDetail)
			}
			if strings.Contains(msg, c.wantNot) {
				t.Fatalf("error msg = %q, must not contain %q", msg, c.wantNot)
			}
			hasCause := errors.Unwrap(err) != nil
			if hasCause != c.wantCause {
				t.Fatalf("error has cause = %v, want %v (error: %v)", hasCause, c.wantCause, err)
			}
		})
	}
}
