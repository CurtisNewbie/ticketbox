// Seam: Spawn domain service — Unknown Session attach against temporary SQLite, fake tmux launcher
// and fake opencode HTTP service discovered through HOME's service.json.
package spawn

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestAttachUnknownAgentSessionBindsLiveTmuxWindowWithExactHomeOptionMatch(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	workDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "Ticketbox", workDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_bind_live"
	launcher.processes = []AgentProcess{{
		Pid: 77, Ppid: 1, Tty: "ttys077",
		Args: "/fake/bin/opencode --session " + sessionId,
	}}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@proc", WindowName: "ticketbox-proc",
		Panes: []AgentPane{{Pid: 77, Tty: "ttys077"}},
	}}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: sessionId, Title: "  Bind me  ", Directory: "  " + workDir + "/  "}}
		f.active = nil
	})
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()

	res, err := AttachUnknownAgentSession(rail, db, "  "+sessionId+"  ", launcher)
	if err != nil {
		t.Fatalf("AttachUnknownAgentSession: %v", err)
	}
	if res.SessionId != sessionId {
		t.Fatalf("result = %+v, want sessionId %q", res, sessionId)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none for bind", launcher.windows, launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v", row, found, err)
	}
	if row.Home != "Ticketbox" || row.TmuxSession != "dev" || row.TmuxWindowId != "@proc" || row.TmuxWindowName != "ticketbox-proc" {
		t.Fatalf("row = %+v, want home Ticketbox target dev/@proc/ticketbox-proc", row)
	}
	oc.mu.Lock()
	for _, request := range oc.requests {
		if request.Method != "GET" {
			oc.mu.Unlock()
			t.Fatalf("opencode request = %+v, want GET only", request)
		}
	}
	oc.mu.Unlock()
	select {
	case ids := <-changes:
		if !slices.Contains(ids, sessionId) {
			t.Fatalf("agent-chats-changed ids = %v, want %s", ids, sessionId)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for agent-chats-changed")
	}

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil || !entry.HomeAttached || !entry.Running || entry.Home != "Ticketbox" {
		t.Fatalf("entry = %+v, want home attached running in Home Ticketbox", entry)
	}
}

func TestAttachUnknownAgentSessionAttachesChatOnlyWhenSessionIsActiveAndHomeUsesDirectoryBasename(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	sessionId := "ses_chat_only_active"
	dir := t.TempDir()
	opt, err := createFixtureHomeOption(t, rail, db, "DeletedMatch", dir)
	if err != nil {
		t.Fatalf("create home option: %v", err)
	}
	if _, err := homeoption.Delete(rail, db, opt.RecordId); err != nil {
		t.Fatalf("delete home option: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: dir}}
		f.active = []string{sessionId}
	})

	res, err := AttachUnknownAgentSession(rail, db, sessionId, launcher)
	if err != nil {
		t.Fatalf("AttachUnknownAgentSession: %v", err)
	}
	if res.SessionId != sessionId {
		t.Fatalf("result = %+v, want sessionId %q", res, sessionId)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none for chat-only", launcher.windows, launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v", row, found, err)
	}
	if row.Home != filepath.Base(dir) || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
		t.Fatalf("row = %+v, want home %q with empty tmux target", row, filepath.Base(dir))
	}

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil || entry.HomeAttached || entry.Running || entry.Home != filepath.Base(dir) {
		t.Fatalf("entry = %+v, want listed not running chat-only with home %q", entry, filepath.Base(dir))
	}
	if _, err := ticket.RemoveAgentChat(rail, db, sessionId); err != nil {
		t.Fatalf("RemoveAgentChat chat-only: %v", err)
	}
}

func TestAttachUnknownAgentSessionSpawnsIdleSessionWindowWithPromptlessCommandAndNoTicketRecords(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	sessionId := "ses_spawn_idle"
	dir := t.TempDir()
	home := filepath.Base(dir)
	launcher.sessions = []Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
		{Name: "middle", Activity: 150, LastAttached: 90, Created: 20},
	}
	launcher.newWindowID = "@8"
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: sessionId, Title: "Idle", Directory: " " + dir + " "}}
		f.active = nil
	})
	tk := createSpawnFixtureTicket(t, rail, db, "Untouched")
	var ticketsBefore, spawnsBefore, linksBefore, attachmentsBefore int64
	for _, count := range []struct {
		table string
		out   *int64
	}{
		{ticket.TableTicket, &ticketsBefore},
		{ticket.TableAgentSpawn, &spawnsBefore},
		{ticket.TableAgentChatTicketLink, &linksBefore},
		{ticket.TableAgentChat, &attachmentsBefore},
	} {
		if err := db.Table(count.table).Count(count.out).Error; err != nil {
			t.Fatalf("count %s: %v", count.table, err)
		}
	}

	res, err := AttachUnknownAgentSession(rail, db, sessionId, launcher)
	if err != nil {
		t.Fatalf("AttachUnknownAgentSession: %v", err)
	}
	if res.SessionId != sessionId {
		t.Fatalf("result = %+v, want sessionId %q", res, sessionId)
	}
	wantWindowName := home + "-" + sessionId[len(sessionId)-8:]
	if len(launcher.windows) != 1 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want one window and no kills", launcher.windows, launcher.killCalls)
	}
	w := launcher.windows[0]
	if w.TmuxBinary != launcher.tmuxPath || w.Session != "newest" || w.WindowName != wantWindowName || w.WorkDir != dir {
		t.Fatalf("window = %+v, want tmux %q session newest window %q workdir %q", w, launcher.tmuxPath, wantWindowName, dir)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + sessionId,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", w.Env, wantEnv)
	}
	if w.Command != NewChatWindowCommand {
		t.Fatalf("window command = %q, want %q", w.Command, NewChatWindowCommand)
	}
	if strings.Contains(w.Command, "--prompt") || strings.Contains(w.Command, "TICKETBOX_PROMPT") {
		t.Fatalf("window command = %q, must not pass an initial prompt", w.Command)
	}

	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v", row, found, err)
	}
	if row.Home != home || row.TmuxSession != "newest" || row.TmuxWindowId != "@8" || row.TmuxWindowName != wantWindowName {
		t.Fatalf("row = %+v, want home %q target newest/@8/%s", row, home, wantWindowName)
	}
	for _, count := range []struct {
		table  string
		before int64
	}{
		{ticket.TableTicket, ticketsBefore},
		{ticket.TableAgentSpawn, spawnsBefore},
		{ticket.TableAgentChatTicketLink, linksBefore},
		{ticket.TableAgentChat, 1},
	} {
		var after int64
		if err := db.Table(count.table).Count(&after).Error; err != nil {
			t.Fatalf("count %s after: %v", count.table, err)
		}
		if after != count.before {
			t.Fatalf("%s rows = %d, want %d", count.table, after, count.before)
		}
	}
	updatedTicket, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("ticket.Get: %v", err)
	}
	if updatedTicket.Status != ticket.StatusReady {
		t.Fatalf("ticket status = %q, want ready unchanged", updatedTicket.Status)
	}
	oc.mu.Lock()
	for _, request := range oc.requests {
		if request.Method != "GET" {
			oc.mu.Unlock()
			t.Fatalf("opencode request = %+v, want GET only", request)
		}
	}
	oc.mu.Unlock()

	launcher.agentWindows = []AgentWindow{{Session: "newest", WindowId: "@8", WindowName: wantWindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil || !entry.HomeAttached || !entry.Running || entry.Home != home {
		t.Fatalf("entry = %+v, want home attached running with home %q", entry, home)
	}
}

func TestAttachUnknownAgentSessionAttachesChatOnlyWhenProcessRunsOutsideTmuxAndLeavesHomeEmptyForBlankDirectory(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	sessionId := "ses_chat_only_external"
	launcher.processes = []AgentProcess{{
		Pid: 88, Ppid: 1, Tty: "ttys088",
		Args: "/fake/bin/opencode --session " + sessionId,
	}}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: "   "}}
		f.active = nil
	})

	res, err := AttachUnknownAgentSession(rail, db, sessionId, launcher)
	if err != nil {
		t.Fatalf("AttachUnknownAgentSession: %v", err)
	}
	if res.SessionId != sessionId {
		t.Fatalf("result = %+v, want sessionId %q", res, sessionId)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none for external process chat-only", launcher.windows, launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v", row, found, err)
	}
	if row.Home != "" || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
		t.Fatalf("row = %+v, want empty home and empty tmux target", row)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil || entry.HomeAttached || entry.Running || entry.Home != "" {
		t.Fatalf("entry = %+v, want listed not running chat-only with empty home", entry)
	}
	if _, err := ticket.RemoveAgentChat(rail, db, sessionId); err != nil {
		t.Fatalf("RemoveAgentChat chat-only: %v", err)
	}
}

func TestAttachUnknownAgentSessionRejectsExistingAndConcurrentDuplicateChat(t *testing.T) {
	t.Run("existing row before side effects", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		t.Setenv("HOME", t.TempDir())
		sessionId := "ses_duplicate_existing"
		seedAgentChatRow(t, db, sessionId)
		if _, err := AttachUnknownAgentSession(rail, db, sessionId, launcher); spawnErrorCode(err) != ticket.ErrCodeAgentChatExists {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatExists)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
	})

	t.Run("concurrent row inserted before persistence kills spawned window", func(t *testing.T) {
		rail, db, launcher, _, oc := newSessionStatusFixture(t)
		sessionId := "ses_duplicate_concurrent"
		dir := t.TempDir()
		launcher.newWindowID = "@8"
		launcher.onNewWindow = func() {
			if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
				SessionId: sessionId, Agent: AgentOpencode, Home: "Concurrent",
			}); err != nil {
				t.Fatalf("create concurrent Agent Chat: %v", err)
			}
		}
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: dir}}
			f.active = nil
		})

		if _, err := AttachUnknownAgentSession(rail, db, sessionId, launcher); spawnErrorCode(err) != ticket.ErrCodeAgentChatExists {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatExists)
		}
		if len(launcher.windows) != 1 {
			t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
		}
		if !slices.Equal(launcher.killCalls, []string{"@8"}) {
			t.Fatalf("kill calls = %v, want [@8]", launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || !found || row.Home != "Concurrent" {
			t.Fatalf("row = %+v found=%v err=%v, want existing Concurrent row unchanged", row, found, err)
		}
		var count int64
		if err := db.Table(ticket.TableAgentChat).Count(&count).Error; err != nil {
			t.Fatalf("count agent_chat: %v", err)
		}
		if count != 1 {
			t.Fatalf("agent_chat rows = %d, want 1", count)
		}
	})
}

func TestAttachUnknownAgentSessionMapsValidationServiceAndSessionFailures(t *testing.T) {
	t.Run("blank session id", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		if _, err := AttachUnknownAgentSession(rail, db, "   ", launcher); spawnErrorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
	})

	t.Run("database read failure", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatalf("underlying sql db: %v", err)
		}
		if err := sqlDB.Close(); err != nil {
			t.Fatalf("close sql db: %v", err)
		}
		if _, err := AttachUnknownAgentSession(rail, db, "ses_db_fail", launcher); spawnErrorCode(err) != ErrCodeFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
		}
	})

	t.Run("missing service file", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		t.Setenv("HOME", t.TempDir())
		if _, err := AttachUnknownAgentSession(rail, db, "ses_no_service", launcher); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("invalid service file", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		home := t.TempDir()
		t.Setenv("HOME", home)
		path := filepath.Join(home, ".local", "state", "opencode", "service.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir service dir: %v", err)
		}
		if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
			t.Fatalf("write invalid service file: %v", err)
		}
		if _, err := AttachUnknownAgentSession(rail, db, "ses_invalid_service", launcher); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("session list request failure", func(t *testing.T) {
		rail, db, launcher, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) { f.sessionsStatus = http.StatusInternalServerError })
		if _, err := AttachUnknownAgentSession(rail, db, "ses_list_fail", launcher); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("missing session", func(t *testing.T) {
		rail, db, launcher, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) { f.sessions = []fakeOpenCodeSession{{ID: "ses_other", Directory: t.TempDir()}} })
		if _, err := AttachUnknownAgentSession(rail, db, "ses_missing", launcher); spawnErrorCode(err) != ErrCodeAgentSessionNotFound {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentSessionNotFound)
		}
	})

	t.Run("non-root session", func(t *testing.T) {
		rail, db, launcher, _, oc := newSessionStatusFixture(t)
		sessionId := "ses_child_only"
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{
				ID: sessionId, HasParent: true, ParentID: "ses_parent", Directory: t.TempDir(),
			}}
		})
		if _, err := AttachUnknownAgentSession(rail, db, sessionId, launcher); spawnErrorCode(err) != ErrCodeAgentSessionNotFound {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentSessionNotFound)
		}
	})
}

func TestAttachUnknownAgentSessionSpawnDirectoryToolAndListingFailuresCreateNoWindowOrRow(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	missing := filepath.Join(root, "missing")

	directoryCases := []struct {
		name      string
		directory string
	}{
		{"empty directory", ""},
		{"relative directory", "relative/path"},
		{"missing directory", missing},
		{"file directory", file},
	}
	for _, c := range directoryCases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _, oc := newSessionStatusFixture(t)
			sessionId := "ses_bad_directory"
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: c.directory}}
				f.active = nil
			})
			if _, err := AttachUnknownAgentSession(rail, db, sessionId, launcher); spawnErrorCode(err) != ErrCodePathInvalid {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodePathInvalid)
			}
			if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
			}
			if _, found, err := ticket.FindAgentChatRow(rail, db, sessionId); err != nil || found {
				t.Fatalf("FindAgentChatRow found=%v err=%v, want no row", found, err)
			}
		})
	}

	toolCases := []struct {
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
		{"list windows failure", func(l *fakeTmuxLauncher) Launcher {
			l.listWindowsErr = errors.New("no server running")
			return l
		}, ErrCodeFailed, 0},
		{"list windows tool unavailable", func(l *fakeTmuxLauncher) Launcher {
			l.listWindowsErr = errors.Join(ErrToolUnavailable, errors.New("permission denied"))
			return l
		}, ErrCodeTmuxUnavailable, 0},
	}
	for _, c := range toolCases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _, oc := newSessionStatusFixture(t)
			sessionId := "ses_tool_fail"
			launcher.tmuxPath = "/fake/bin/tmux"
			launcher.opencodePath = "/fake/bin/opencode"
			launcher.sessions = []Session{{Name: "dev", Activity: 1}}
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: t.TempDir()}}
				f.active = nil
			})
			used := c.prepare(launcher)
			if _, err := AttachUnknownAgentSession(rail, db, sessionId, used); spawnErrorCode(err) != c.code {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if len(launcher.windows) != c.windows {
				t.Fatalf("window attempts = %d, want %d", len(launcher.windows), c.windows)
			}
			if len(launcher.killCalls) != 0 {
				t.Fatalf("kill calls = %v, want none", launcher.killCalls)
			}
			if _, found, err := ticket.FindAgentChatRow(rail, db, sessionId); err != nil || found {
				t.Fatalf("FindAgentChatRow found=%v err=%v, want no row", found, err)
			}
		})
	}
}

func TestAttachUnknownAgentSessionSpawnRollsBackWindowOnPersistenceFailureAndToleratesProcessListingFailure(t *testing.T) {
	for _, killErr := range []error{nil, errors.New("kill failed")} {
		name := "rollback kill succeeds"
		if killErr != nil {
			name = "rollback kill failure is logged and swallowed"
		}
		t.Run(name, func(t *testing.T) {
			rail, db, launcher, _, oc := newSessionStatusFixture(t)
			sessionId := "ses_rollback"
			launcher.newWindowID = "@9"
			launcher.killErr = killErr
			launcher.onNewWindow = func() {
				if err := db.Exec("DROP TABLE " + ticket.TableAgentChat).Error; err != nil {
					t.Fatalf("drop agent_chat: %v", err)
				}
			}
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: t.TempDir()}}
				f.active = nil
			})
			if _, err := AttachUnknownAgentSession(rail, db, sessionId, launcher); spawnErrorCode(err) != ErrCodeFailed {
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

	t.Run("process listing failure tolerated and spawn proceeds", func(t *testing.T) {
		rail, db, launcher, _, oc := newSessionStatusFixture(t)
		sessionId := "ses_process_list_error"
		dir := t.TempDir()
		launcher.listProcessesErr = errors.New("ps failed")
		launcher.newWindowID = "@8"
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: sessionId, Directory: dir}}
			f.active = nil
		})
		res, err := AttachUnknownAgentSession(rail, db, sessionId, launcher)
		if err != nil {
			t.Fatalf("AttachUnknownAgentSession: %v", err)
		}
		if res.SessionId != sessionId {
			t.Fatalf("result = %+v, want sessionId %q", res, sessionId)
		}
		if len(launcher.windows) != 1 {
			t.Fatalf("windows = %d, want 1", len(launcher.windows))
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		wantWindowName := filepath.Base(dir) + "-" + sessionId[len(sessionId)-8:]
		if err != nil || !found || row.TmuxSession != "dev" || row.TmuxWindowId != "@8" || row.TmuxWindowName != wantWindowName {
			t.Fatalf("row = %+v found=%v err=%v, want dev/@8/%s", row, found, err, wantWindowName)
		}
	})
}
