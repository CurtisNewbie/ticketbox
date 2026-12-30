// Seam: web HTTP handlers — POST /ticket/agent-chats/tmux/attach through the miso gin router with
// temporary SQLite and the fake tmux launcher.
package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type attachAgentChatTmuxData struct {
	SessionId string `json:"sessionId"`
}

func seedWebHomeAgentChat(t *testing.T, sessionId, home string) {
	t.Helper()
	if err := ticket.CreateHomeAgentChat(miso.EmptyRail(), testDB, ticket.CreateHomeAgentChatParam{
		SessionId: sessionId,
		Agent:     "opencode",
		Home:      home,
	}); err != nil {
		t.Fatalf("create home Agent Chat %s: %v", sessionId, err)
	}
}

func TestAgentChatAttachEndpointSpawnsWindowAndEntryBecomesRunning(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	workDir := t.TempDir()
	createSpawnHomeOption(t, engine, "Ticketbox", workDir, "")
	launcher.sessions = []spawn.Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
		{Name: "middle", Activity: 150, LastAttached: 90, Created: 20},
	}
	sessionId := "ses_web_attach_home"
	seedWebHomeAgentChat(t, sessionId, "Ticketbox")
	launcher.windowId = "@new"

	resp := decodeResp[attachAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/attach",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if resp.Error || resp.Data.SessionId != sessionId {
		t.Fatalf("attach = %+v, want success sessionId %s", resp, sessionId)
	}
	wantWindowName := "Ticketbox-" + sessionId[len(sessionId)-8:]
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.TmuxBinary != launcher.tmuxPath || w.Session != "newest" || w.WindowName != wantWindowName || w.WorkDir != workDir {
		t.Fatalf("window = %+v, want tmux %q session newest window %q workdir %q", w, launcher.tmuxPath, wantWindowName, workDir)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + sessionId,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", w.Env, wantEnv)
	}
	if strings.Contains(w.Command, "--prompt") || strings.Contains(w.Command, "TICKETBOX_PROMPT") {
		t.Fatalf("window command = %q, must not pass a prompt", w.Command)
	}
	row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId)
	if err != nil || !found || row.Home != "Ticketbox" || row.TmuxSession != "newest" ||
		row.TmuxWindowId != "@new" || row.TmuxWindowName != wantWindowName {
		t.Fatalf("row = %+v found=%v err=%v, want home Ticketbox target newest/@new/%s", row, found, err, wantWindowName)
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "newest", WindowId: "@new", WindowName: wantWindowName}}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, sessionId)
	if chat == nil || !chat.HomeAttached || !chat.Running || chat.SessionName != wantWindowName {
		t.Fatalf("chat = %+v, want home attached running with name %q", chat, wantWindowName)
	}
	entry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if entry.Error || !entry.Data.Chat.HomeAttached || !entry.Data.Chat.Running {
		t.Fatalf("entry = %+v, want home attached running", entry)
	}
}

func TestAgentChatAttachEndpointFocusesLiveRecordedWindow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	sessionId := "ses_web_attach_live_recorded"
	if err := ticket.CreateHomeAgentChat(miso.EmptyRail(), testDB, ticket.CreateHomeAgentChatParam{
		SessionId: sessionId, Agent: "opencode", Home: "Ticketbox",
		TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "Valid-live",
	}); err != nil {
		t.Fatalf("create live home Agent Chat: %v", err)
	}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "Valid-live"}}

	resp := decodeResp[attachAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/attach",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if resp.Error || resp.Data.SessionId != sessionId {
		t.Fatalf("attach = %+v, want success sessionId %s", resp, sessionId)
	}
	if want := []string{launcher.tmuxPath, "dev", "@7"}; !slices.Equal(terminal.calls, want) {
		t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId)
	if err != nil || !found || row.TmuxSession != "dev" || row.TmuxWindowId != "@7" || row.TmuxWindowName != "Valid-live" {
		t.Fatalf("row = %+v found=%v err=%v, want unchanged dev/@7/Valid-live", row, found, err)
	}
}

func TestAgentChatAttachEndpointBindsAndFocusesLiveProcessWindow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	sessionId := "ses_web_attach_live_process"
	seedWebHomeAgentChat(t, sessionId, "Ticketbox")
	launcher.processes = []spawn.AgentProcess{{
		Pid: 91, Tty: "ttys091",
		Args: "/fake/bin/opencode --session " + sessionId,
	}}
	launcher.agentWindows = []spawn.AgentWindow{{
		Session: "dev", WindowId: "@proc", WindowName: "Ticketbox-proc",
		Panes: []spawn.AgentPane{{Pid: 91, Tty: "ttys091"}},
	}}

	resp := decodeResp[attachAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/attach",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if resp.Error || resp.Data.SessionId != sessionId {
		t.Fatalf("attach = %+v, want success sessionId %s", resp, sessionId)
	}
	if want := []string{launcher.tmuxPath, "dev", "@proc"}; !slices.Equal(terminal.calls, want) {
		t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId)
	if err != nil || !found || row.Home != "Ticketbox" || row.TmuxSession != "dev" ||
		row.TmuxWindowId != "@proc" || row.TmuxWindowName != "Ticketbox-proc" {
		t.Fatalf("row = %+v found=%v err=%v, want Ticketbox dev/@proc/Ticketbox-proc", row, found, err)
	}
}

func TestAgentChatAttachEndpointFailureCodesPropagate(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	createSpawnHomeOption(t, engine, "Valid", t.TempDir(), "")
	createLegacyHomeOption(t, "EmptyPath", "   ", "")
	createLegacyHomeOption(t, "Relative", "relative/path", "")

	cases := []struct {
		name    string
		body    string
		prepare func()
		code    string
		windows int
	}{
		{"blank session id", `{"sessionId":"   "}`, nil, spawn.ErrCodeValidationFailed, 0},
		{"unknown chat", `{"sessionId":"ses_missing"}`, nil, ticket.ErrCodeAgentChatNotFound, 0},
		{"missing home option", `{"sessionId":"ses_web_attach_missing_home"}`, nil, spawn.ErrCodeHomeNotFound, 0},
		{"blank path", `{"sessionId":"ses_web_attach_blank_path"}`, nil, spawn.ErrCodePathMissing, 0},
		{"relative path", `{"sessionId":"ses_web_attach_relative"}`, nil, spawn.ErrCodePathInvalid, 0},
		{"tmux unavailable", `{"sessionId":"ses_web_attach_tmux"}`, func() { launcher.tmuxErr = errors.New("tmux missing") }, spawn.ErrCodeTmuxUnavailable, 0},
		{"opencode unavailable", `{"sessionId":"ses_web_attach_opencode"}`, func() { launcher.opencodeErr = errors.New("opencode missing") }, spawn.ErrCodeOpencodeUnavailable, 0},
		{"no tmux session", `{"sessionId":"ses_web_attach_no_session"}`, func() { launcher.sessions = nil }, spawn.ErrCodeNoTmuxSession, 0},
		{"window creation failure", `{"sessionId":"ses_web_attach_window"}`, func() { launcher.windowErr = errors.New("can't find session") }, spawn.ErrCodeFailed, 1},
	}
	seeded := map[string]bool{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			launcher.tmuxErr = nil
			launcher.opencodeErr = nil
			launcher.listErr = nil
			launcher.windowErr = nil
			launcher.windows = nil
			launcher.killCalls = nil
			launcher.agentWindows = nil
			launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
			if c.prepare != nil {
				c.prepare()
			}
			seed := map[string]string{
				"ses_web_attach_missing_home": "nowhere",
				"ses_web_attach_blank_path":   "EmptyPath",
				"ses_web_attach_relative":     "Relative",
				"ses_web_attach_tmux":         "Valid",
				"ses_web_attach_opencode":     "Valid",
				"ses_web_attach_no_session":   "Valid",
				"ses_web_attach_window":       "Valid",
			}
			for sessionId, home := range seed {
				if !strings.Contains(c.body, sessionId) || seeded[sessionId] {
					continue
				}
				seeded[sessionId] = true
				seedWebHomeAgentChat(t, sessionId, home)
			}
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/attach", c.body))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
			if len(launcher.windows) != c.windows {
				t.Fatalf("window attempts = %d, want %d", len(launcher.windows), c.windows)
			}
			if len(launcher.killCalls) != 0 {
				t.Fatalf("kill calls = %v, want none", launcher.killCalls)
			}
		})
	}
}

func TestAgentChatAttachEndpointKillsWindowWhenTargetWriteFails(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@9"
	sessionId := "ses_web_attach_rollback"
	seedWebHomeAgentChat(t, sessionId, "ticketbox")
	const triggerName = "fail_agent_chat_attach_update_web_test"
	if err := testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
		t.Fatalf("drop stale trigger: %v", err)
	}
	if err := testDB.Exec("CREATE TRIGGER " + triggerName + " BEFORE UPDATE ON agent_chat BEGIN SELECT RAISE(ABORT, 'boom'); END").Error; err != nil {
		t.Fatalf("create failing trigger: %v", err)
	}
	t.Cleanup(func() {
		_ = testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error
	})

	resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/attach",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeFailed {
		t.Fatalf("response = %+v, want %q", resp, spawn.ErrCodeFailed)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
	}
	if !slices.Equal(launcher.killCalls, []string{"@9"}) {
		t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
	}
	if err := testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId)
	if err != nil || !found || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
		t.Fatalf("row = %+v found=%v err=%v, want unchanged empty target", row, found, err)
	}
}
