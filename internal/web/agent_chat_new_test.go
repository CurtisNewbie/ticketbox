// Seam: web HTTP handlers — POST /ticket/agent-chats/new and Agent Chat home/homeAttached
// projection through the miso gin router with temporary SQLite and fake tmux launcher.
package web

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
)

var newAgentChatSessionIdPattern = regexp.MustCompile(`^ses_[a-z2-7]{26}$`)

func TestAgentChatNewEndpointLaunchesAndProjectsHomeEntry(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	t.Setenv("HOME", t.TempDir())
	workDir := t.TempDir()
	createSpawnHomeOption(t, engine, "Ticketbox", workDir, "extra spawn prompt")
	launcher.sessions = []spawn.Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
		{Name: "middle", Activity: 150, LastAttached: 90, Created: 20},
	}

	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"  TICKETBOX  "}`))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", resp)
	}
	res := resp.Data
	if !newAgentChatSessionIdPattern.MatchString(res.SessionId) {
		t.Fatalf("sessionId = %q, want ses_ plus 26 lowercase base32 chars", res.SessionId)
	}
	wantWindowName := "Ticketbox-" + res.SessionId[len(res.SessionId)-8:]
	if res.Agent != "opencode" || res.Home != "Ticketbox" || res.TmuxSession != "newest" || res.WindowName != wantWindowName {
		t.Fatalf("response = %+v, want opencode home Ticketbox session newest window %q", res, wantWindowName)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.WorkDir != workDir || w.Session != "newest" || w.WindowName != wantWindowName {
		t.Fatalf("window = %+v, want workdir %q session newest window %q", w, workDir, wantWindowName)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + res.SessionId,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", w.Env, wantEnv)
	}
	if strings.Contains(w.Command, "--prompt") || strings.Contains(w.Command, "extra spawn prompt") {
		t.Fatalf("window command = %q, must not pass a prompt", w.Command)
	}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "newest", WindowId: "@fake-window", WindowName: wantWindowName}}

	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, res.SessionId)
	if chat == nil {
		t.Fatalf("chats = %+v, missing %s", list.Data.Chats, res.SessionId)
	}
	if chat.Home != "Ticketbox" || !chat.HomeAttached || chat.SessionName != wantWindowName {
		t.Fatalf("chat = %+v, want home Ticketbox attached with session name %q", chat, wantWindowName)
	}
	if chat.AttachedTicketIds == nil || len(chat.AttachedTicketIds) != 0 {
		t.Fatalf("attachedTicketIds = %#v, want empty array", chat.AttachedTicketIds)
	}

	entry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+res.SessionId, ""))
	if entry.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v", entry)
	}
	if entry.Data.Chat.Home != "Ticketbox" || !entry.Data.Chat.HomeAttached || entry.Data.Chat.SessionName != wantWindowName {
		t.Fatalf("entry = %+v, want home Ticketbox attached with session name %q", entry.Data.Chat, wantWindowName)
	}
}

func TestAgentChatNewEndpointFailureCodesCreateNoWindowOrRow(t *testing.T) {
	prepare(t)
	t.Setenv("HOME", t.TempDir())
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "EmptyPath", "   ", "")
	createSpawnHomeOption(t, engine, "Relative", "relative/path", "")
	createSpawnHomeOption(t, engine, "Valid", t.TempDir(), "")

	cases := []struct {
		name    string
		body    string
		prepare func()
		code    string
		windows int
	}{
		{"blank home", `{"home":"   "}`, nil, spawn.ErrCodeValidationFailed, 0},
		{"missing home option", `{"home":"nowhere"}`, nil, spawn.ErrCodeHomeNotFound, 0},
		{"blank path", `{"home":"EmptyPath"}`, nil, spawn.ErrCodePathMissing, 0},
		{"relative path", `{"home":"Relative"}`, nil, spawn.ErrCodePathInvalid, 0},
		{"tmux unavailable", `{"home":"Valid"}`, func() { launcher.tmuxErr = fmt.Errorf("tmux missing") }, spawn.ErrCodeTmuxUnavailable, 0},
		{"opencode unavailable", `{"home":"Valid"}`, func() { launcher.opencodeErr = fmt.Errorf("opencode missing") }, spawn.ErrCodeOpencodeUnavailable, 0},
		{"no tmux session", `{"home":"Valid"}`, func() { launcher.sessions = nil }, spawn.ErrCodeNoTmuxSession, 0},
		{"window creation failure", `{"home":"Valid"}`, func() { launcher.windowErr = fmt.Errorf("can't find session") }, spawn.ErrCodeFailed, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			launcher.tmuxErr = nil
			launcher.opencodeErr = nil
			launcher.listErr = nil
			launcher.windowErr = nil
			launcher.windows = nil
			launcher.killCalls = nil
			launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
			if c.prepare != nil {
				c.prepare()
			}
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", c.body))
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
			list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
			if list.Error || len(list.Data.Chats) != 0 {
				t.Fatalf("chats = %+v, want none", list)
			}
		})
	}
}

func TestAgentChatNewEndpointKillsWindowWhenRowWriteFails(t *testing.T) {
	prepare(t)
	t.Setenv("HOME", t.TempDir())
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@9"
	const triggerName = "fail_agent_chat_insert_web_test"
	if err := testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
		t.Fatalf("drop stale trigger: %v", err)
	}
	if err := testDB.Exec("CREATE TRIGGER " + triggerName + " BEFORE INSERT ON agent_chat BEGIN SELECT RAISE(ABORT, 'boom'); END").Error; err != nil {
		t.Fatalf("create failing trigger: %v", err)
	}
	t.Cleanup(func() {
		_ = testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error
	})

	resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox"}`))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeFailed {
		t.Fatalf("response = %+v, want %q", resp, spawn.ErrCodeFailed)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
	}
	if !slices.Equal(launcher.killCalls, []string{"@9"}) {
		t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error || len(list.Data.Chats) != 0 {
		t.Fatalf("chats = %+v, want none", list)
	}
}
