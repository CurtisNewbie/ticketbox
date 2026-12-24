// Seam: Spawn domain service — New Chat launch, validation, compensation and ticket Agent Chat
// list/entry projection against temporary SQLite and a fake tmux launcher.
package spawn

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

var newChatSessionIdPattern = regexp.MustCompile(`^ses_[a-z2-7]{26}$`)

type opencodeFailLauncher struct {
	*fakeTmuxLauncher
	err error
}

func (f *opencodeFailLauncher) ResolveBinary(tool string) (string, error) {
	if tool == AgentOpencode {
		return "", f.err
	}
	return f.fakeTmuxLauncher.ResolveBinary(tool)
}

func createNewChatHomeOption(t *testing.T, rail miso.Rail, db *gorm.DB, name, path string) homeoption.Entry {
	t.Helper()
	opt, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: path})
	if err != nil {
		t.Fatalf("create home option %q: %v", name, err)
	}
	return opt
}

func TestNewChatLaunchesInMostRecentSessionWithoutPromptAndRecordsHomeAgentChat(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	workDir := t.TempDir()
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "Ticketbox", AbsolutePath: workDir, ExtraPrompt: "extra spawn prompt",
	}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.sessions = []Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
		{Name: "middle", Activity: 150, LastAttached: 90, Created: 20},
	}

	res, err := NewChat(rail, db, NewChatParam{Home: "  TICKETBOX  "}, launcher)
	if err != nil {
		t.Fatalf("NewChat: %v", err)
	}
	if !newChatSessionIdPattern.MatchString(res.SessionId) {
		t.Fatalf("sessionId = %q, want ses_ plus 26 lowercase base32 chars", res.SessionId)
	}
	wantWindowName := "Ticketbox-" + res.SessionId[len(res.SessionId)-8:]
	if res.Agent != AgentOpencode || res.Home != "Ticketbox" || res.TmuxSession != "newest" || res.WindowName != wantWindowName {
		t.Fatalf("result = %+v, want opencode home Ticketbox session newest window %q", res, wantWindowName)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.TmuxBinary != launcher.tmuxPath || w.Session != "newest" || w.WindowName != wantWindowName || w.WorkDir != workDir {
		t.Fatalf("window = %+v, want tmux %q session newest window %q workdir %q", w, launcher.tmuxPath, wantWindowName, workDir)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + res.SessionId,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", w.Env, wantEnv)
	}
	if strings.Contains(w.Command, "--prompt") || strings.Contains(w.Command, "TICKETBOX_PROMPT") {
		t.Fatalf("window command = %q, must not pass an initial prompt", w.Command)
	}
	for _, leaked := range []string{"extra spawn prompt", workDir, launcher.opencodePath} {
		if strings.Contains(w.Command, leaked) {
			t.Fatalf("window command = %q, must not interpolate %q", w.Command, leaked)
		}
	}

	entries, err := ListAgentChats(rail, db, NewChecker())
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil {
		t.Fatalf("entries = %+v, missing %s", entries, res.SessionId)
	}
	if entry.Home != "Ticketbox" || !entry.HomeAttached || entry.SessionName != wantWindowName {
		t.Fatalf("entry = %+v, want home Ticketbox attached with window name %q", entry, wantWindowName)
	}
	if entry.AttachedTicketIds == nil || len(entry.AttachedTicketIds) != 0 {
		t.Fatalf("attachedTicketIds = %#v, want empty array", entry.AttachedTicketIds)
	}

	single, err := GetAgentChatEntry(rail, db, NewChecker(), res.SessionId)
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if single.Home != "Ticketbox" || !single.HomeAttached || single.SessionName != wantWindowName {
		t.Fatalf("entry response = %+v, want home Ticketbox attached with window name %q", single, wantWindowName)
	}
}

func TestNewChatAllowsMultipleTicketlessChatsForOneHomeAndKeepsTicketRowsEmpty(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	workDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", workDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	first, err := NewChat(rail, db, NewChatParam{Home: "ticketbox"}, launcher)
	if err != nil {
		t.Fatalf("first NewChat: %v", err)
	}
	launcher.newWindowID = "@8"
	second, err := NewChat(rail, db, NewChatParam{Home: "ticketbox"}, launcher)
	if err != nil {
		t.Fatalf("second NewChat: %v", err)
	}
	if first.SessionId == second.SessionId {
		t.Fatalf("session ids = %q and %q, want distinct", first.SessionId, second.SessionId)
	}
	if len(launcher.windows) != 2 || launcher.windows[0].WindowName != first.WindowName || launcher.windows[1].WindowName != second.WindowName {
		t.Fatalf("windows = %+v, want both launches", launcher.windows)
	}

	tk := createSpawnFixtureTicket(t, rail, db, "Ticket Work")
	spawned := spawnFixture(t, rail, db, launcher, tk.RecordId)

	entries, err := ListAgentChats(rail, db, NewChecker())
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, sessionId := range []string{first.SessionId, second.SessionId} {
		entry := findAgentChatEntry(entries, sessionId)
		if entry == nil || entry.Home != "ticketbox" || !entry.HomeAttached {
			t.Fatalf("ticketless entry %s = %+v, want home ticketbox attached", sessionId, entry)
		}
	}
	ticketEntry := findAgentChatEntry(entries, spawned.SessionId)
	if ticketEntry == nil || ticketEntry.Home != "" || ticketEntry.HomeAttached {
		t.Fatalf("ticket entry = %+v, want empty home and homeAttached false", ticketEntry)
	}
	_ = ticket.StatusReady
}

func TestNewChatValidationAndLaunchFailuresCreateNoWindowOrRow(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	missing := filepath.Join(root, "missing")

	cases := []struct {
		name  string
		home  string
		setup func(t *testing.T, rail miso.Rail, db *gorm.DB)
		code  string
	}{
		{"blank home", "   ", nil, ErrCodeValidationFailed},
		{"missing home option", "nowhere", nil, ErrCodeHomeNotFound},
		{"blank path", "EmptyPath", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createNewChatHomeOption(t, rail, db, "EmptyPath", "   ")
		}, ErrCodePathMissing},
		{"relative path", "relative", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createNewChatHomeOption(t, rail, db, "relative", "relative/path")
		}, ErrCodePathInvalid},
		{"missing directory", "missingdir", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createNewChatHomeOption(t, rail, db, "missingdir", missing)
		}, ErrCodePathInvalid},
		{"file path", "filehome", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createNewChatHomeOption(t, rail, db, "filehome", file)
		}, ErrCodePathInvalid},
		{"deleted home option", "deletedhome", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			opt := createNewChatHomeOption(t, rail, db, "deletedhome", root)
			if _, err := homeoption.Delete(rail, db, opt.RecordId); err != nil {
				t.Fatalf("delete home option: %v", err)
			}
		}, ErrCodeHomeNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _ := newAgentSpawnFixture(t)
			t.Setenv("HOME", t.TempDir())
			if c.setup != nil {
				c.setup(t, rail, db)
			}
			if _, err := NewChat(rail, db, NewChatParam{Home: c.home}, launcher); spawnErrorCode(err) != c.code {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %v/%v, want none", launcher.windows, launcher.killCalls)
			}
			entries, err := ListAgentChats(rail, db, NewChecker())
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			if len(entries) != 0 {
				t.Fatalf("entries = %+v, want none", entries)
			}
		})
	}
}

func TestNewChatToolAndWindowFailuresMapToSpawnCodesWithoutRow(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(launcher *fakeTmuxLauncher) Launcher
		code    string
		windows int
	}{
		{"tmux unavailable", func(l *fakeTmuxLauncher) Launcher {
			l.resolveTmuxErr = errors.New("tmux missing")
			return l
		}, ErrCodeTmuxUnavailable, 0},
		{"opencode unavailable", func(l *fakeTmuxLauncher) Launcher {
			return &opencodeFailLauncher{fakeTmuxLauncher: l, err: errors.New("opencode missing")}
		}, ErrCodeOpencodeUnavailable, 0},
		{"tmux execute failure", func(l *fakeTmuxLauncher) Launcher {
			l.listSessionsErr = errors.Join(ErrToolUnavailable, errors.New("permission denied"))
			return l
		}, ErrCodeTmuxUnavailable, 0},
		{"no tmux session", func(l *fakeTmuxLauncher) Launcher {
			l.sessions = nil
			return l
		}, ErrCodeNoTmuxSession, 0},
		{"list sessions failure", func(l *fakeTmuxLauncher) Launcher {
			l.listSessionsErr = errors.New("no server running")
			return l
		}, ErrCodeNoTmuxSession, 0},
		{"window creation failure", func(l *fakeTmuxLauncher) Launcher {
			l.newWindowErr = errors.New("can't find session")
			return l
		}, ErrCodeFailed, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, base, _ := newAgentSpawnFixture(t)
			t.Setenv("HOME", t.TempDir())
			if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			launcher := c.prepare(base)
			if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox"}, launcher); spawnErrorCode(err) != c.code {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if len(base.windows) != c.windows {
				t.Fatalf("window attempts = %d, want %d", len(base.windows), c.windows)
			}
			entries, err := ListAgentChats(rail, db, NewChecker())
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			if len(entries) != 0 {
				t.Fatalf("entries = %+v, want none", entries)
			}
		})
	}
}

func TestNewChatKillsCreatedWindowWhenRowWriteFails(t *testing.T) {
	for _, killErr := range []error{nil, errors.New("kill failed")} {
		name := "kill succeeds"
		if killErr != nil {
			name = "kill failure is logged and swallowed"
		}
		t.Run(name, func(t *testing.T) {
			rail, db, launcher, _ := newAgentSpawnFixture(t)
			if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			launcher.newWindowID = "@9"
			launcher.killErr = killErr
			launcher.onNewWindow = func() {
				if err := db.Exec("DROP TABLE " + ticket.TableAgentChat).Error; err != nil {
					t.Fatalf("drop agent_chat: %v", err)
				}
			}
			if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox"}, launcher); spawnErrorCode(err) != ErrCodeFailed {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
			}
			if len(launcher.windows) != 1 {
				t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
			}
			if !slices.Equal(launcher.killCalls, []string{"@9"}) {
				t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
			}
		})
	}
}
