// Seam: web HTTP handlers — POST /ticket/spawn through the miso gin router with a fake launcher
// seam for login-shell binary lookup, tmux session listing and tmux window creation.
package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"github.com/gin-gonic/gin"
)

type fakeLauncher struct {
	tmuxPath         string
	tmuxErr          error
	opencodePath     string
	opencodeErr      error
	resolveCalls     []string
	sessions         []spawn.Session
	listErr          error
	listCalls        []string
	windowErr        error
	windowId         string
	windows          []spawn.WindowRequest
	killCalls        []string
	killErr          error
	agentWindows     []spawn.AgentWindow
	listWindowsErr   error
	listWindowsCalls int
	processes        []spawn.AgentProcess
	listProcessesErr error
	clients          []string
	clientsErr       error
	selectCalls      []string
	selectErr        error
	switchCalls      []string
	switchErr        error
}

func newFakeLauncher() *fakeLauncher {
	return &fakeLauncher{
		tmuxPath:     "/fake/bin/tmux",
		opencodePath: "/fake/bin/opencode",
	}
}

func (f *fakeLauncher) ResolveBinary(tool string) (string, error) {
	f.resolveCalls = append(f.resolveCalls, tool)
	switch tool {
	case "tmux":
		if f.tmuxErr != nil {
			return "", f.tmuxErr
		}
		return f.tmuxPath, nil
	case "opencode":
		if f.opencodeErr != nil {
			return "", f.opencodeErr
		}
		return f.opencodePath, nil
	default:
		return "", errors.New("unknown tool: " + tool)
	}
}

func (f *fakeLauncher) ListSessions(tmuxPath string) ([]spawn.Session, error) {
	f.listCalls = append(f.listCalls, tmuxPath)
	if f.listErr != nil {
		return nil, f.listErr
	}
	return append([]spawn.Session(nil), f.sessions...), nil
}

func (f *fakeLauncher) NewWindow(req spawn.WindowRequest) (string, error) {
	f.windows = append(f.windows, req)
	if f.windowErr != nil {
		return "", f.windowErr
	}
	id := f.windowId
	if id == "" {
		id = "@fake-window"
	}
	return id, nil
}

func (f *fakeLauncher) NewSessionWindow(req spawn.WindowRequest) (string, error) {
	id, err := f.NewWindow(req)
	if err != nil {
		return "", err
	}
	f.agentWindows = append(f.agentWindows, spawn.AgentWindow{Session: req.Session, WindowId: id, WindowName: req.WindowName})
	return id, nil
}

func (f *fakeLauncher) KillSession(tmuxPath, session string) error {
	windows := make([]spawn.AgentWindow, 0, len(f.agentWindows))
	for _, window := range f.agentWindows {
		if window.Session != session {
			windows = append(windows, window)
		}
	}
	f.agentWindows = windows
	return nil
}

func (f *fakeLauncher) ListWindows(string) ([]spawn.AgentWindow, error) {
	f.listWindowsCalls++
	if f.listWindowsErr != nil {
		return nil, f.listWindowsErr
	}
	return append([]spawn.AgentWindow(nil), f.agentWindows...), nil
}

func (f *fakeLauncher) ListProcesses() ([]spawn.AgentProcess, error) {
	if f.listProcessesErr != nil {
		return nil, f.listProcessesErr
	}
	return append([]spawn.AgentProcess(nil), f.processes...), nil
}

func (f *fakeLauncher) ListClients(string) ([]string, error) {
	if f.clientsErr != nil {
		return nil, f.clientsErr
	}
	return append([]string(nil), f.clients...), nil
}

func (f *fakeLauncher) SelectWindow(tmuxPath, session, windowId string) error {
	f.selectCalls = append(f.selectCalls, tmuxPath, session, windowId)
	return f.selectErr
}

func (f *fakeLauncher) SwitchClient(tmuxPath, client, session string) error {
	f.switchCalls = append(f.switchCalls, tmuxPath, client, session)
	return f.switchErr
}

func (f *fakeLauncher) KillWindow(tmuxPath, windowId string) error {
	f.killCalls = append(f.killCalls, windowId)
	if f.killErr != nil {
		return f.killErr
	}
	windows := make([]spawn.AgentWindow, 0, len(f.agentWindows))
	for _, window := range f.agentWindows {
		if window.WindowId != windowId {
			windows = append(windows, window)
		}
	}
	f.agentWindows = windows
	return nil
}

func withSpawnLauncher(t *testing.T, l spawn.Launcher) {
	t.Helper()
	prev := spawnLauncher
	spawnLauncher = l
	t.Cleanup(func() { spawnLauncher = prev })
}

func createSpawnTicket(t *testing.T, engine *gin.Engine, home, status string) ticket.Entry {
	t.Helper()
	if home == "ticketbox" {
		home = ensureWebHomeOption(t, "ticketbox")
	}
	body := fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":%q}`, home, status)
	resp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
	if resp.Error {
		t.Fatalf("create ticket %q/%q: %+v", home, status, resp)
	}
	return resp.Data
}

func mustPostStatus(t *testing.T, engine *gin.Engine, id, status string) {
	t.Helper()
	if resp := postStatus(t, engine, id, status); resp.Error {
		t.Fatalf("status %q for %s: %+v", status, id, resp)
	}
}

func createSpawnHomeOption(t *testing.T, engine *gin.Engine, name, absolutePath, extraPrompt string) homeOptionEntryData {
	t.Helper()
	body, err := json.Marshal(map[string]string{
		"name":         name,
		"absolutePath": absolutePath,
		"extraPrompt":  extraPrompt,
	})
	if err != nil {
		t.Fatalf("marshal home option: %v", err)
	}
	resp := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create", string(body)))
	if resp.Error {
		t.Fatalf("create home option %q: %+v", name, resp)
	}
	return resp.Data
}

func createLegacyHomeOption(t *testing.T, name, absolutePath, extraPrompt string) homeOptionEntryData {
	t.Helper()
	now := atom.Now()
	row := homeoption.HomeOption{
		RecordId:     idutil.New(),
		Name:         name,
		NameFolded:   strings.ToLower(name),
		AbsolutePath: absolutePath,
		ExtraPrompt:  extraPrompt,
		MaxWorkers:   homeoption.DefaultMaxWorkers,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := testDB.Create(&row).Error; err != nil {
		t.Fatalf("insert legacy home option %q: %v", name, err)
	}
	return homeOptionEntryData{
		ID:           row.RecordId,
		Name:         row.Name,
		AbsolutePath: row.AbsolutePath,
		ExtraPrompt:  row.ExtraPrompt,
		MaxWorkers:   row.MaxWorkers,
		CreatedAt:    row.CreatedAt.UnixMilli(),
		UpdatedAt:    row.UpdatedAt.UnixMilli(),
	}
}

func seedHistoricalSpawnTicket(t *testing.T, home string) ticket.Entry {
	t.Helper()
	tk := ticket.Ticket{
		RecordId: idutil.New(), Title: "t", Home: home, Description: "d", Status: ticket.StatusReady,
	}
	if err := testDB.Create(&tk).Error; err != nil {
		t.Fatalf("seed historical ticket home %q: %v", home, err)
	}
	return ticket.Entry{RecordId: tk.RecordId, Title: tk.Title, Home: tk.Home, Description: tk.Description, Status: tk.Status}
}

func spawnBody(t *testing.T, engine *gin.Engine, id string) miso.GnResp[any] {
	t.Helper()
	body, err := json.Marshal(map[string]string{"id": id, "agent": "opencode"})
	if err != nil {
		t.Fatalf("marshal spawn request: %v", err)
	}
	return decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/spawn", string(body)))
}

func TestSpawnEndpointRejectsInvalidRequest(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	cases := []struct {
		name string
		body string
		code string
	}{
		{"missing id", `{"agent":"opencode"}`, spawn.ErrCodeValidationFailed},
		{"blank id", `{"id":"   ","agent":"opencode"}`, spawn.ErrCodeValidationFailed},
		{"missing agent", `{"id":"any"}`, spawn.ErrCodeValidationFailed},
		{"blank agent", `{"id":"any","agent":"  "}`, spawn.ErrCodeValidationFailed},
		{"unsupported agent", `{"id":"any","agent":"claude"}`, spawn.ErrCodeAgentUnsupported},
		{"unsupported agent with empty batch", `{"ticketIds":[],"agent":"claude"}`, spawn.ErrCodeAgentUnsupported},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/spawn", c.body))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
			if len(launcher.windows) != 0 {
				t.Fatalf("windows = %+v, want none", launcher.windows)
			}
		})
	}
}

func TestSpawnEndpointRejectsMissingAndNotReadyTickets(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	draft := createSpawnTicket(t, engine, "ticketbox", ticket.StatusDraft)
	followed := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	mustPostStatus(t, engine, followed.RecordId, ticket.StatusFollowed)
	done := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	mustPostStatus(t, engine, done.RecordId, ticket.StatusFollowed)
	mustPostStatus(t, engine, done.RecordId, ticket.StatusDone)
	closed := createSpawnTicket(t, engine, "ticketbox", ticket.StatusDraft)
	mustPostStatus(t, engine, closed.RecordId, ticket.StatusClosed)
	deleted := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postID(t, engine, "/ticket/delete", deleted.RecordId); resp.Error {
		t.Fatalf("delete ticket: %+v", resp)
	}

	cases := []struct {
		name string
		id   string
		code string
	}{
		{"unknown id", "nosuchid", spawn.ErrCodeTicketNotFound},
		{"draft ticket", draft.RecordId, spawn.ErrCodeTicketNotReady},
		{"followed ticket", followed.RecordId, spawn.ErrCodeTicketNotReady},
		{"done ticket", done.RecordId, spawn.ErrCodeTicketNotReady},
		{"closed ticket", closed.RecordId, spawn.ErrCodeTicketNotReady},
		{"deleted ticket", deleted.RecordId, spawn.ErrCodeTicketNotReady},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"id":%q,"agent":"opencode"}`, c.id)
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/spawn", body))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
			if len(launcher.windows) != 0 {
				t.Fatalf("windows = %+v, want none", launcher.windows)
			}
		})
	}
}

func TestSpawnEndpointRejectsHomeAndPathProblems(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	missing := filepath.Join(dir, "missing")
	_, statErr := os.Stat(missing)
	if statErr == nil {
		t.Fatal("missing directory unexpectedly exists")
	}
	missingDetail := statErr.Error()

	noMatch := seedHistoricalSpawnTicket(t, "nowhere")
	createSpawnHomeOption(t, engine, "other", dir, "")

	goneOption := createSpawnHomeOption(t, engine, "gone", dir, "")
	gone := createSpawnTicket(t, engine, "gone", ticket.StatusReady)
	if resp := postHomeOptionDelete(t, engine, goneOption.ID); resp.Error {
		t.Fatalf("delete home option: %+v", resp)
	}

	createLegacyHomeOption(t, "EmptyPath", "   ", "")
	emptyPath := createSpawnTicket(t, engine, "EmptyPath", ticket.StatusReady)
	setWebTicketHome(t, emptyPath.RecordId, "emptypath")

	createLegacyHomeOption(t, "relative", "relative/path", "")
	relative := createSpawnTicket(t, engine, "relative", ticket.StatusReady)
	setWebTicketHome(t, relative.RecordId, "RELATIVE")

	createSpawnHomeOption(t, engine, "missingdir", missing, "")
	missingDir := createSpawnTicket(t, engine, "missingdir", ticket.StatusReady)

	createSpawnHomeOption(t, engine, "filehome", file, "")
	fileHome := createSpawnTicket(t, engine, "filehome", ticket.StatusReady)

	cases := []struct {
		name        string
		ticket      ticket.Entry
		code        string
		msgContains string
	}{
		{"no active home option", noMatch, spawn.ErrCodeHomeNotFound, ""},
		{"deleted home option ignored", gone, spawn.ErrCodeHomeNotFound, ""},
		{"empty absolute path", emptyPath, spawn.ErrCodePathMissing, ""},
		{"relative path", relative, spawn.ErrCodePathInvalid, ""},
		{"missing directory", missingDir, spawn.ErrCodePathInvalid, missingDetail},
		{"file instead of directory", fileHome, spawn.ErrCodePathInvalid, "is not a directory"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := spawnBody(t, engine, c.ticket.RecordId)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
			if c.msgContains != "" && !strings.Contains(resp.Msg, c.msgContains) {
				t.Fatalf("response msg = %q, want it to contain %q", resp.Msg, c.msgContains)
			}
			if len(launcher.windows) != 0 {
				t.Fatalf("windows = %+v, want none", launcher.windows)
			}
			if len(launcher.resolveCalls) != 0 {
				t.Fatalf("resolve calls = %v, want none before validation passes", launcher.resolveCalls)
			}
		})
	}
}

func TestSpawnEndpointRejectsUnavailableTools(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	dir := t.TempDir()
	createSpawnHomeOption(t, engine, "ticketbox", dir, "")
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)

	launcher.tmuxErr = errors.New("tmux not in login shell PATH")
	resp := spawnBody(t, engine, tk.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeTmuxUnavailable {
		t.Fatalf("tmux missing response = %+v, want %q", resp, spawn.ErrCodeTmuxUnavailable)
	}
	if !strings.Contains(resp.Msg, "tmux") {
		t.Fatalf("tmux missing msg = %q, want it to name tmux", resp.Msg)
	}
	if len(launcher.listCalls) != 0 || len(launcher.windows) != 0 {
		t.Fatalf("calls after tmux failure = list %v windows %+v, want none", launcher.listCalls, launcher.windows)
	}

	launcher.tmuxErr = nil
	launcher.opencodeErr = errors.New("opencode not in login shell PATH")
	resp = spawnBody(t, engine, tk.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeOpencodeUnavailable {
		t.Fatalf("opencode missing response = %+v, want %q", resp, spawn.ErrCodeOpencodeUnavailable)
	}
	if !strings.Contains(resp.Msg, "opencode") {
		t.Fatalf("opencode missing msg = %q, want it to name opencode", resp.Msg)
	}
	if len(launcher.listCalls) != 0 || len(launcher.windows) != 0 {
		t.Fatalf("calls after opencode failure = list %v windows %+v, want none", launcher.listCalls, launcher.windows)
	}
	if len(launcher.resolveCalls) < 3 || launcher.resolveCalls[len(launcher.resolveCalls)-2] != "tmux" || launcher.resolveCalls[len(launcher.resolveCalls)-1] != "opencode" {
		t.Fatalf("resolve calls = %v, want tmux then opencode", launcher.resolveCalls)
	}
}

func TestSpawnEndpointRejectsMissingTmuxSession(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	dir := t.TempDir()
	createSpawnHomeOption(t, engine, "ticketbox", dir, "")
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)

	launcher.sessions = nil
	resp := spawnBody(t, engine, tk.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeNoTmuxSession {
		t.Fatalf("empty sessions response = %+v, want %q", resp, spawn.ErrCodeNoTmuxSession)
	}
	if resp.Msg == "" {
		t.Fatal("empty sessions error has no msg")
	}
	if len(launcher.listCalls) != 1 || launcher.listCalls[0] != launcher.tmuxPath {
		t.Fatalf("list calls = %v, want [%q]", launcher.listCalls, launcher.tmuxPath)
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows = %+v, want none", launcher.windows)
	}

	launcher.listErr = errors.New("no server running on /tmp/tmux-501/default")
	resp = spawnBody(t, engine, tk.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeNoTmuxSession {
		t.Fatalf("list failure response = %+v, want %q", resp, spawn.ErrCodeNoTmuxSession)
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows after list failure = %+v, want none", launcher.windows)
	}

	launcher.listErr = errors.Join(spawn.ErrToolUnavailable, errors.New("tmux list-sessions failed: permission denied"))
	resp = spawnBody(t, engine, tk.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeTmuxUnavailable {
		t.Fatalf("tool unavailable list response = %+v, want %q", resp, spawn.ErrCodeTmuxUnavailable)
	}
	if resp.Msg == "" {
		t.Fatal("tool unavailable list error has no msg")
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows after tool unavailable list failure = %+v, want none", launcher.windows)
	}
}

func spawnResult(t *testing.T, engine *gin.Engine, id string) miso.GnResp[spawn.Result] {
	t.Helper()
	body, err := json.Marshal(map[string]string{"id": id, "agent": "opencode"})
	if err != nil {
		t.Fatalf("marshal spawn request: %v", err)
	}
	return decodeResp[spawn.Result](t, serve(t, engine, http.MethodPost, "/ticket/spawn", string(body)))
}

func TestSpawnEndpointLaunchesAgentInMostRecentSession(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	workDir := t.TempDir()
	extraPrompt := "Do 'this' \"now\"\nline2 $(echo hi) ; rm -rf /"
	option := createSpawnHomeOption(t, engine, "Ticketbox", workDir, "")
	storedExtra := "  " + extraPrompt + "  "
	if err := db.Exec("UPDATE home_option SET extra_prompt = ? WHERE record_id = ?", storedExtra, option.ID).Error; err != nil {
		t.Fatalf("store extra prompt: %v", err)
	}
	tk := createSpawnTicket(t, engine, "Ticketbox", ticket.StatusReady)
	setWebTicketHome(t, tk.RecordId, "TICKETBOX")
	before := listTicket(t, engine, tk.RecordId)

	launcher.sessions = []spawn.Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
		{Name: "middle", Activity: 150, LastAttached: 90, Created: 20},
	}

	resp := spawnResult(t, engine, tk.RecordId)
	if resp.Error {
		t.Fatalf("spawn: %+v", resp)
	}
	res := resp.Data
	if len(res.TicketIds) != 1 || res.TicketIds[0] != tk.RecordId {
		t.Fatalf("ticketIds = %v, want [%q]", res.TicketIds, tk.RecordId)
	}
	if res.Agent != "opencode" {
		t.Fatalf("agent = %q, want opencode", res.Agent)
	}
	sessionIdPattern := regexp.MustCompile(`^ses_[a-z2-7]{26}$`)
	if !sessionIdPattern.MatchString(res.SessionId) {
		t.Fatalf("sessionId = %q, want ses_ plus 26 lowercase base32 chars", res.SessionId)
	}
	if res.TmuxSession != "newest" {
		t.Fatalf("tmuxSession = %q, want newest", res.TmuxSession)
	}
	wantWindowName := "Ticketbox-" + tk.Title
	if res.WindowName != wantWindowName {
		t.Fatalf("windowName = %q, want %q", res.WindowName, wantWindowName)
	}
	if len(launcher.listCalls) != 1 || launcher.listCalls[0] != launcher.tmuxPath {
		t.Fatalf("list calls = %v, want [%q]", launcher.listCalls, launcher.tmuxPath)
	}
	if launcher.listWindowsCalls != 0 {
		t.Fatalf("spawn handler ran the agent checker synchronously: list windows calls = %d, want 0", launcher.listWindowsCalls)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
		"Load ticketbox skill, work on ticket " + tk.RecordId + " (" + tk.Title + ")\n" +
		"Once you have read the ticket content, rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).\n" +
		"Update the ticket as \"followed\" with remark.\n" +
		extraPrompt + "\n" +
		"Once you are done, set the ticket from ticketbox as done with remark."
	w := launcher.windows[0]
	if w.TmuxBinary != launcher.tmuxPath {
		t.Fatalf("tmux binary = %q, want %q", w.TmuxBinary, launcher.tmuxPath)
	}
	if w.Session != "newest" {
		t.Fatalf("window session = %q, want newest", w.Session)
	}
	if w.WindowName != wantWindowName {
		t.Fatalf("window name = %q, want %q", w.WindowName, wantWindowName)
	}
	if w.WorkDir != workDir {
		t.Fatalf("window workdir = %q, want %q", w.WorkDir, workDir)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + res.SessionId,
		"TICKETBOX_PROMPT=" + wantPrompt,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q", w.Env, wantEnv)
	}
	wantCommand := `exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID" --prompt "$TICKETBOX_PROMPT"`
	if w.Command != wantCommand {
		t.Fatalf("window command = %q, want %q", w.Command, wantCommand)
	}
	for _, leaked := range []string{extraPrompt, tk.RecordId, workDir, launcher.opencodePath} {
		if strings.Contains(w.Command, leaked) {
			t.Fatalf("window command = %q, must not interpolate %q", w.Command, leaked)
		}
	}

	second := createSpawnTicket(t, engine, "Ticketbox", ticket.StatusReady)
	setWebTicketHome(t, second.RecordId, "TICKETBOX")
	again := spawnResult(t, engine, second.RecordId)
	if again.Error {
		t.Fatalf("repeat spawn: %+v", again)
	}
	if again.Data.SessionId == res.SessionId {
		t.Fatalf("repeat sessionId = %q, want a fresh id", again.Data.SessionId)
	}
	if !sessionIdPattern.MatchString(again.Data.SessionId) {
		t.Fatalf("repeat sessionId = %q, want ses_ plus 26 lowercase base32 chars", again.Data.SessionId)
	}
	if len(launcher.windows) != 2 {
		t.Fatalf("windows after repeat = %d, want 2", len(launcher.windows))
	}
	if launcher.windows[1].Env[1] != "TICKETBOX_SESSION_ID="+again.Data.SessionId {
		t.Fatalf("repeat session env = %q, want %q", launcher.windows[1].Env[1], "TICKETBOX_SESSION_ID="+again.Data.SessionId)
	}

	after := listTicket(t, engine, tk.RecordId)
	if after.Status != ticket.StatusReady || after.Title != before.Title || after.Home != before.Home ||
		after.Description != before.Description || after.FollowedRemark != before.FollowedRemark ||
		after.DoneRemark != before.DoneRemark || after.UpdatedAt.Compare(before.UpdatedAt) != 0 {
		t.Fatalf("ticket changed by spawn: before %+v, after %+v", before, after)
	}
	comments := decodeResp[ListTicketCommentsRes](t, serve(t, engine, http.MethodGet, "/ticket/comments?id="+tk.RecordId, ""))
	if comments.Error || len(comments.Data.Comments) != 0 {
		t.Fatalf("comments after spawn = %+v, want none", comments)
	}
	options := getHomeOptionList(t, engine, "")
	if options.Error || len(options.Data.HomeOptions) != 1 {
		t.Fatalf("home options after spawn = %+v, want one", options)
	}
	if got := options.Data.HomeOptions[0]; got.ID != option.ID || got.AbsolutePath != workDir || got.ExtraPrompt != storedExtra {
		t.Fatalf("home option changed by spawn: %+v", got)
	}
}

func TestSpawnEndpointMapsWindowCreationFailureToSpawnFailed(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	dir := t.TempDir()
	createSpawnHomeOption(t, engine, "ticketbox", dir, "")
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowErr = errors.New("can't find session")

	resp := spawnResult(t, engine, tk.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeFailed {
		t.Fatalf("window failure response = %+v, want %q", resp, spawn.ErrCodeFailed)
	}
	if resp.Msg == "" {
		t.Fatal("window failure error has no msg")
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("window attempts = %d, want 1", len(launcher.windows))
	}
}

func TestSpawnEndpointOmitsEmptyExtraPromptLine(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	dir := t.TempDir()
	createSpawnHomeOption(t, engine, "empty", dir, "")
	emptyTicket := createSpawnTicket(t, engine, "empty", ticket.StatusReady)

	opt := createSpawnHomeOption(t, engine, "spaces", dir, "")
	if err := db.Exec("UPDATE home_option SET extra_prompt = ? WHERE record_id = ?", " \n\t ", opt.ID).Error; err != nil {
		t.Fatalf("store whitespace extra prompt: %v", err)
	}
	spacesTicket := createSpawnTicket(t, engine, "spaces", ticket.StatusReady)

	for _, tk := range []ticket.Entry{emptyTicket, spacesTicket} {
		t.Run(tk.Home, func(t *testing.T) {
			resp := spawnResult(t, engine, tk.RecordId)
			if resp.Error {
				t.Fatalf("spawn: %+v", resp)
			}
			wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
				"Load ticketbox skill, work on ticket " + tk.RecordId + " (" + tk.Title + ")\n" +
				"Once you have read the ticket content, rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).\n" +
				"Update the ticket as \"followed\" with remark.\n" +
				"Once you are done, set the ticket from ticketbox as done with remark."
			last := launcher.windows[len(launcher.windows)-1]
			wantPromptEnv := "TICKETBOX_PROMPT=" + wantPrompt
			if len(last.Env) < 3 || last.Env[2] != wantPromptEnv {
				t.Fatalf("prompt env = %q, want %q", last.Env, wantPromptEnv)
			}
		})
	}
}

func TestSpawnEndpointBreaksSessionTiesByLastAttachedCreatedAndName(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	dir := t.TempDir()
	createSpawnHomeOption(t, engine, "ticketbox", dir, "")

	cases := []struct {
		name     string
		sessions []spawn.Session
		want     string
	}{
		{
			"last attached",
			[]spawn.Session{
				{Name: "a", Activity: 100, LastAttached: 5, Created: 10},
				{Name: "b", Activity: 100, LastAttached: 9, Created: 1},
			},
			"b",
		},
		{
			"created",
			[]spawn.Session{
				{Name: "a", Activity: 100, LastAttached: 5, Created: 10},
				{Name: "b", Activity: 100, LastAttached: 5, Created: 20},
			},
			"b",
		},
		{
			"name",
			[]spawn.Session{
				{Name: "alpha", Activity: 100, LastAttached: 5, Created: 10},
				{Name: "beta", Activity: 100, LastAttached: 5, Created: 10},
			},
			"beta",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
			launcher.sessions = c.sessions
			resp := spawnResult(t, engine, tk.RecordId)
			if resp.Error {
				t.Fatalf("spawn: %+v", resp)
			}
			if resp.Data.TmuxSession != c.want {
				t.Fatalf("tmuxSession = %q, want %q", resp.Data.TmuxSession, c.want)
			}
			last := launcher.windows[len(launcher.windows)-1]
			if last.Session != c.want {
				t.Fatalf("window session = %q, want %q", last.Session, c.want)
			}
		})
	}
}

func spawnIdsBody(t *testing.T, engine *gin.Engine, ids []string, agent string) miso.GnResp[spawn.Result] {
	t.Helper()
	payload := map[string]any{"ticketIds": ids, "agent": agent}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal spawn request: %v", err)
	}
	return decodeResp[spawn.Result](t, serve(t, engine, http.MethodPost, "/ticket/spawn", string(body)))
}

func TestSpawnEndpointAcceptsTicketIdsBatch(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	workDir := t.TempDir()
	createSpawnHomeOption(t, engine, "ticketbox", workDir, "extra")
	first := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	second := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	setWebTicketHome(t, second.RecordId, "Ticketbox")

	resp := spawnIdsBody(t, engine, []string{second.RecordId, first.RecordId, first.RecordId}, "opencode")
	if resp.Error {
		t.Fatalf("spawn batch: %+v", resp)
	}
	res := resp.Data
	wantIds := []string{second.RecordId, first.RecordId}
	if !slices.Equal(res.TicketIds, wantIds) {
		t.Fatalf("ticketIds = %v, want %v", res.TicketIds, wantIds)
	}
	wantWindowName := "ticketbox-" + second.RecordId[len(second.RecordId)-8:] + ", " + first.RecordId[len(first.RecordId)-8:]
	if res.WindowName != wantWindowName {
		t.Fatalf("windowName = %q, want %q", res.WindowName, wantWindowName)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.WorkDir != workDir || w.WindowName != res.WindowName || w.Session != "dev" {
		t.Fatalf("window = %+v, want workdir %q in dev", w, workDir)
	}
	wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
		"Load ticketbox skill, work on tickets " + second.RecordId + " (" + second.Title + "), " + first.RecordId + " (" + first.Title + ")\n" +
		"Once you have read the tickets' contents, rename this opencode session to a short meaningful title that you derive from the tickets (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).\n" +
		"Update all of the tickets as \"followed\" with remark before starting.\n" +
		"Work through the tickets one at a time in this order; if tickets belong together, you may merge them and work on them together in a single spec. As each ticket's work is verified, set it from ticketbox as done with remark.\n" +
		"extra"
	if got := w.Env[2]; got != "TICKETBOX_PROMPT="+wantPrompt {
		t.Fatalf("prompt env = %q, want %q", got, "TICKETBOX_PROMPT="+wantPrompt)
	}
}

func TestSpawnEndpointBatchRejectsMixedHomesAndIneligibleTickets(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	createSpawnHomeOption(t, engine, "other", t.TempDir(), "")
	a := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	b := createSpawnTicket(t, engine, "other", ticket.StatusReady)
	draft := createSpawnTicket(t, engine, "ticketbox", ticket.StatusDraft)

	resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/spawn",
		fmt.Sprintf(`{"ticketIds":[%q,%q],"agent":"opencode"}`, a.RecordId, b.RecordId)))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeMixedHomes {
		t.Fatalf("mixed homes response = %+v, want %q", resp, spawn.ErrCodeMixedHomes)
	}
	resp = decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/spawn",
		fmt.Sprintf(`{"ticketIds":[%q,%q],"agent":"opencode"}`, a.RecordId, draft.RecordId)))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeTicketNotReady {
		t.Fatalf("draft batch response = %+v, want %q", resp, spawn.ErrCodeTicketNotReady)
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows = %+v, want none", launcher.windows)
	}
}

func TestSpawnEndpointRejectsAttachedTicketsBeforeAnyTmuxAction(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	attached := setUpSpawnedAgent(t, engine, launcher)
	launcher.windows = nil
	ready := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)

	resp := spawnBody(t, engine, attached.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentAttached {
		t.Fatalf("single attached response = %+v, want %q", resp, spawn.ErrCodeAgentAttached)
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows after single attached spawn = %+v, want none", launcher.windows)
	}

	batch := spawnIdsBody(t, engine, []string{ready.RecordId, attached.RecordId}, "opencode")
	if !batch.Error || batch.ErrorCode != spawn.ErrCodeAgentAttached {
		t.Fatalf("batch attached response = %+v, want %q", batch, spawn.ErrCodeAgentAttached)
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows after batch attached spawn = %+v, want none", launcher.windows)
	}
}

func TestSpawnEndpointRejectsIdAndTicketIdsTogether(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)

	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	body := fmt.Sprintf(`{"id":%q,"ticketIds":[%q],"agent":"opencode"}`, tk.RecordId, tk.RecordId)
	resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/spawn", body))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("response = %+v, want %q", resp, spawn.ErrCodeValidationFailed)
	}

	for _, raw := range []string{
		`{"ticketIds":[],"agent":"opencode"}`,
		`{"ticketIds":["   "],"agent":"opencode"}`,
	} {
		resp = decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/spawn", raw))
		if !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
			t.Fatalf("body %s response = %+v, want %q", raw, resp, spawn.ErrCodeValidationFailed)
		}
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows = %+v, want none", launcher.windows)
	}
}
