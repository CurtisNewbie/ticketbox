// Seam: Spawn domain service — New Chat launch, validation, compensation and ticket Agent Chat
// list/entry projection against temporary SQLite and a fake tmux launcher.
package spawn

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

var newChatSessionIdPattern = regexp.MustCompile(`^ses_[a-z2-7]{26}$`)

type newChatOpenCodeRequest struct {
	Method   string
	Path     string
	Username string
	Password string
	AuthOK   bool
	Body     string
}

type fakeNewChatOpenCode struct {
	mu            sync.Mutex
	server        *httptest.Server
	password      string
	createStatus  int
	createBody    string
	deleteStatus  int
	promptStatus  int
	promptBody    string
	commandStatus int
	commandBody   string
	compactStatus int
	compactBody   string
	requests      []newChatOpenCodeRequest
	events        []string
}

func newFakeNewChatOpenCode(t *testing.T) *fakeNewChatOpenCode {
	t.Helper()
	f := &fakeNewChatOpenCode{password: "new-chat-secret"}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeNewChatOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	username, password, authOK := r.BasicAuth()
	f.mu.Lock()
	f.requests = append(f.requests, newChatOpenCodeRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Body:     string(body),
	})
	if r.Method == http.MethodPost && r.URL.Path == "/api/session" {
		f.events = append(f.events, "create")
	}
	if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/session/") {
		f.events = append(f.events, "delete")
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/prompt") {
		f.events = append(f.events, "prompt")
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/command") {
		f.events = append(f.events, "command")
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/compact") {
		f.events = append(f.events, "compact")
	}
	createStatus := f.createStatus
	createBody := f.createBody
	deleteStatus := f.deleteStatus
	promptStatus := f.promptStatus
	promptBody := f.promptBody
	commandStatus := f.commandStatus
	commandBody := f.commandBody
	compactStatus := f.compactStatus
	compactBody := f.compactBody
	expectedPassword := f.password
	f.mu.Unlock()
	if !authOK || username != "opencode" || password != expectedPassword {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/session":
		if createStatus != 0 && createStatus != http.StatusOK {
			w.WriteHeader(createStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if createBody != "" {
			_, _ = w.Write([]byte(createBody))
			return
		}
		var req struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(body, &req)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": req.ID}})
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/session/"):
		if deleteStatus == 0 {
			_, _ = w.Write([]byte("{}"))
			return
		}
		w.WriteHeader(deleteStatus)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/prompt"):
		if promptStatus != 0 && promptStatus != http.StatusOK {
			w.WriteHeader(promptStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if promptBody != "" {
			_, _ = w.Write([]byte(promptBody))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"id":"msg_admitted"}}`))
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/command"):
		if commandStatus != 0 && commandStatus != http.StatusNoContent {
			w.WriteHeader(commandStatus)
			if commandBody != "" {
				_, _ = w.Write([]byte(commandBody))
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/compact"):
		if compactStatus != 0 && compactStatus != http.StatusOK {
			w.WriteHeader(compactStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if compactBody != "" {
			_, _ = w.Write([]byte(compactBody))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"id":"msg_compacted"}}`))
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message"):
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && !strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/"):
		w.Header().Set("Content-Type", "application/json")
		id := strings.TrimPrefix(r.URL.Path, "/api/session/")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"id":       id,
			"location": map[string]any{"directory": ""},
		}})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeNewChatOpenCode) set(fn func(*fakeNewChatOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeNewChatOpenCode) recordEvent(event string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, event)
}

func (f *fakeNewChatOpenCode) snapshot() ([]newChatOpenCodeRequest, []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]newChatOpenCodeRequest(nil), f.requests...), append([]string(nil), f.events...)
}

func installNewChatOpenCode(t *testing.T, f *fakeNewChatOpenCode) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, f.server.URL, f.password)
}

func requestsByMethod(requests []newChatOpenCodeRequest, method string) []newChatOpenCodeRequest {
	result := make([]newChatOpenCodeRequest, 0)
	for _, req := range requests {
		if req.Method == method {
			result = append(result, req)
		}
	}
	return result
}

func closedServiceURL(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for closed port: %v", err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}
	return "http://" + addr
}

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

func createLegacyNewChatHomeOption(t *testing.T, rail miso.Rail, db *gorm.DB, name, path string) homeoption.Entry {
	t.Helper()
	opt := createNewChatHomeOption(t, rail, db, name, t.TempDir())
	if err := db.Exec("UPDATE "+homeoption.TableHomeOption+" SET absolute_path = ? WHERE record_id = ?", path, opt.RecordId).Error; err != nil {
		t.Fatalf("store legacy home option path %q: %v", path, err)
	}
	opt.AbsolutePath = path
	return opt
}

func TestNewChatLaunchesInMostRecentSessionWithoutPromptAndRecordsHomeAgentChat(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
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

	res, err := NewChat(rail, db, NewChatParam{Home: "  TICKETBOX  ", Text: "hello"}, launcher)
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
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
	workDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", workDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	first, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher)
	if err != nil {
		t.Fatalf("first NewChat: %v", err)
	}
	launcher.newWindowID = "@8"
	second, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher)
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
			createLegacyNewChatHomeOption(t, rail, db, "EmptyPath", "   ")
		}, ErrCodePathMissing},
		{"relative path", "relative", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createLegacyNewChatHomeOption(t, rail, db, "relative", "relative/path")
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
			if _, err := NewChat(rail, db, NewChatParam{Home: c.home, Text: "hello"}, launcher); spawnErrorCode(err) != c.code {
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
			oc := newFakeNewChatOpenCode(t)
			installNewChatOpenCode(t, oc)
			if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			launcher := c.prepare(base)
			if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != c.code {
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
			oc := newFakeNewChatOpenCode(t)
			installNewChatOpenCode(t, oc)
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
			if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeFailed {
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

func TestNewChatCreatesOpenCodeSessionBeforeWindowAndKeepsNoPrompt(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
	workDir := t.TempDir()
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "Ticketbox", AbsolutePath: workDir,
	}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.onNewWindow = func() { oc.recordEvent("window") }

	res, err := NewChat(rail, db, NewChatParam{Home: "Ticketbox", Text: "hello"}, launcher)
	if err != nil {
		t.Fatalf("NewChat: %v", err)
	}
	requests, events := oc.snapshot()
	creates := make([]newChatOpenCodeRequest, 0)
	for _, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session" {
			creates = append(creates, req)
		}
	}
	if len(creates) != 1 {
		t.Fatalf("requests = %+v, want one POST /api/session", requests)
	}
	create := creates[0]
	if !create.AuthOK || create.Username != "opencode" || create.Password != oc.password {
		t.Fatalf("auth = %q/%q ok=%v, want opencode/%s", create.Username, create.Password, create.AuthOK, oc.password)
	}
	var payload struct {
		ID       string `json:"id"`
		Location struct {
			Directory string `json:"directory"`
		} `json:"location"`
	}
	if err := json.Unmarshal([]byte(create.Body), &payload); err != nil {
		t.Fatalf("decode create body %q: %v", create.Body, err)
	}
	if payload.ID != res.SessionId || payload.Location.Directory != workDir {
		t.Fatalf("create payload = %+v, want id %q directory %q", payload, res.SessionId, workDir)
	}
	if !slices.Equal(events, []string{"create", "window", "prompt"}) {
		t.Fatalf("events = %q, want create before window before prompt", events)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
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
}

func TestNewChatOpenCodeSessionCreateFailureCreatesNoWindowOrRow(t *testing.T) {
	cases := []struct {
		name      string
		configure func(t *testing.T, oc *fakeNewChatOpenCode)
		code      string
	}{
		{"500", func(t *testing.T, oc *fakeNewChatOpenCode) {
			oc.set(func(f *fakeNewChatOpenCode) { f.createStatus = http.StatusInternalServerError })
		}, ErrCodeFailed},
		{"401", func(t *testing.T, oc *fakeNewChatOpenCode) {
			oc.set(func(f *fakeNewChatOpenCode) { f.createStatus = http.StatusUnauthorized })
		}, ErrCodeAgentServiceUnavailable},
		{"auth rejection", func(t *testing.T, oc *fakeNewChatOpenCode) {
			writeServiceFile(t, os.Getenv("HOME"), oc.server.URL, "wrong-password")
		}, ErrCodeAgentServiceUnavailable},
		{"mismatched id", func(t *testing.T, oc *fakeNewChatOpenCode) {
			oc.set(func(f *fakeNewChatOpenCode) { f.createBody = `{"data":{"id":"ses_other"}}` })
		}, ErrCodeFailed},
		{"missing id", func(t *testing.T, oc *fakeNewChatOpenCode) {
			oc.set(func(f *fakeNewChatOpenCode) { f.createBody = `{"data":{}}` })
		}, ErrCodeFailed},
		{"malformed response", func(t *testing.T, oc *fakeNewChatOpenCode) {
			oc.set(func(f *fakeNewChatOpenCode) { f.createBody = `{` })
		}, ErrCodeFailed},
		{"unreachable", func(t *testing.T, oc *fakeNewChatOpenCode) {
			writeServiceFile(t, os.Getenv("HOME"), closedServiceURL(t), oc.password)
		}, ErrCodeAgentServiceUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _ := newAgentSpawnFixture(t)
			oc := newFakeNewChatOpenCode(t)
			installNewChatOpenCode(t, oc)
			if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
				Name: "ticketbox", AbsolutePath: t.TempDir(),
			}); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			c.configure(t, oc)
			if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != c.code {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %v/%v, want none", launcher.windows, launcher.killCalls)
			}
			requests, _ := oc.snapshot()
			if deletes := requestsByMethod(requests, http.MethodDelete); len(deletes) != 0 {
				t.Fatalf("delete requests = %+v, want none", deletes)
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

func TestNewChatDeletesOpenCodeSessionWhenWindowCreationFails(t *testing.T) {
	for _, deleteStatus := range []int{http.StatusOK, http.StatusInternalServerError} {
		name := "delete succeeds"
		if deleteStatus != http.StatusOK {
			name = "delete failure is logged and swallowed"
		}
		t.Run(name, func(t *testing.T) {
			rail, db, launcher, _ := newAgentSpawnFixture(t)
			oc := newFakeNewChatOpenCode(t)
			oc.set(func(f *fakeNewChatOpenCode) { f.deleteStatus = deleteStatus })
			installNewChatOpenCode(t, oc)
			if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
				Name: "ticketbox", AbsolutePath: t.TempDir(),
			}); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			launcher.newWindowErr = errors.New("can't find session")

			if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeFailed {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
			}
			requests, _ := oc.snapshot()
			posts := requestsByMethod(requests, http.MethodPost)
			deletes := requestsByMethod(requests, http.MethodDelete)
			if len(posts) != 1 || len(deletes) != 1 {
				t.Fatalf("requests = %+v, want one create and one delete", requests)
			}
			var payload struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal([]byte(posts[0].Body), &payload); err != nil {
				t.Fatalf("decode create body %q: %v", posts[0].Body, err)
			}
			if deletes[0].Path != "/api/session/"+payload.ID {
				t.Fatalf("delete path = %q, want /api/session/%s", deletes[0].Path, payload.ID)
			}
			if !deletes[0].AuthOK || deletes[0].Username != "opencode" || deletes[0].Password != oc.password {
				t.Fatalf("delete auth = %q/%q ok=%v, want opencode/%s", deletes[0].Username, deletes[0].Password, deletes[0].AuthOK, oc.password)
			}
			if len(launcher.windows) != 1 {
				t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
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

func TestNewChatDeletesOpenCodeSessionWhenRowWriteFails(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "ticketbox", AbsolutePath: t.TempDir(),
	}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@9"
	launcher.onNewWindow = func() {
		if err := db.Exec("DROP TABLE " + ticket.TableAgentChat).Error; err != nil {
			t.Fatalf("drop agent_chat: %v", err)
		}
	}
	if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeFailed {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
	}
	if !slices.Equal(launcher.killCalls, []string{"@9"}) {
		t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
	}
	requests, _ := oc.snapshot()
	posts := requestsByMethod(requests, http.MethodPost)
	deletes := requestsByMethod(requests, http.MethodDelete)
	if len(posts) != 1 || len(deletes) != 1 {
		t.Fatalf("requests = %+v, want one create and one delete", requests)
	}
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(posts[0].Body), &payload); err != nil {
		t.Fatalf("decode create body %q: %v", posts[0].Body, err)
	}
	if deletes[0].Path != "/api/session/"+payload.ID {
		t.Fatalf("delete path = %q, want /api/session/%s", deletes[0].Path, payload.ID)
	}
}
