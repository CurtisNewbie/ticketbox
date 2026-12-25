// Seam: web HTTP handlers — POST /ticket/agent-chats/unknown/attach through the miso gin router
// with temporary SQLite, fake tmux launcher and fake opencode service discovered through HOME's
// service.json.
package web

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type attachUnknownAgentChatData struct {
	SessionId string `json:"sessionId"`
}

func TestUnknownAgentChatAttachEndpointAttachesChatOnlyBindsAndSpawns(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	launcher.sessions = []spawn.Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
	}

	t.Run("chat-only active session", func(t *testing.T) {
		sessionId := "ses_web_unknown_active"
		dir := t.TempDir()
		launcher.windows = nil
		launcher.killCalls = nil
		launcher.processes = nil
		launcher.agentWindows = nil
		oc.set(func(f *webFakeOpenCode) {
			f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: sessionId, Title: "Active", Directory: dir})
			f.active = []string{sessionId}
		})
		resp := decodeResp[attachUnknownAgentChatData](t, serve(t, engine, http.MethodPost,
			"/ticket/agent-chats/unknown/attach", fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
		if resp.Error || resp.Data.SessionId != sessionId {
			t.Fatalf("attach = %+v, want success sessionId %s", resp, sessionId)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId)
		if err != nil || !found || row.Home != filepath.Base(dir) || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
			t.Fatalf("row = %+v found=%v err=%v, want home %q empty target", row, found, err, filepath.Base(dir))
		}
		list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
		if list.Error {
			t.Fatalf("GET /ticket/agent-chats: %+v", list)
		}
		chat := findAgentChat(list.Data.Chats, sessionId)
		if chat == nil || chat.HomeAttached || chat.Running || chat.Home != filepath.Base(dir) {
			t.Fatalf("chat = %+v, want listed not running chat-only with home %q", chat, filepath.Base(dir))
		}
	})

	t.Run("bind live tmux window", func(t *testing.T) {
		sessionId := "ses_web_unknown_bind"
		dir := t.TempDir()
		createSpawnHomeOption(t, engine, "BindHome", dir, "")
		launcher.windows = nil
		launcher.killCalls = nil
		launcher.processes = []spawn.AgentProcess{{
			Pid: 77, Ppid: 1, Tty: "ttys077",
			Args: "/fake/bin/opencode --session " + sessionId,
		}}
		launcher.agentWindows = []spawn.AgentWindow{{
			Session: "dev", WindowId: "@bind", WindowName: "bind-win",
			Panes: []spawn.AgentPane{{Pid: 77, Tty: "ttys077"}},
		}}
		oc.set(func(f *webFakeOpenCode) {
			f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: sessionId, Title: "Bind", Directory: dir})
			f.active = nil
		})
		resp := decodeResp[attachUnknownAgentChatData](t, serve(t, engine, http.MethodPost,
			"/ticket/agent-chats/unknown/attach", fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
		if resp.Error || resp.Data.SessionId != sessionId {
			t.Fatalf("attach = %+v, want success sessionId %s", resp, sessionId)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none for bind", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId)
		if err != nil || !found || row.Home != "BindHome" || row.TmuxSession != "dev" || row.TmuxWindowId != "@bind" || row.TmuxWindowName != "bind-win" {
			t.Fatalf("row = %+v found=%v err=%v, want BindHome dev/@bind/bind-win", row, found, err)
		}
		if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
			t.Fatalf("checker check after bind: %v", err)
		}
		list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
		chat := findAgentChat(list.Data.Chats, sessionId)
		if chat == nil || !chat.HomeAttached || !chat.Running || chat.Home != "BindHome" {
			t.Fatalf("chat = %+v, want home attached running with home BindHome", chat)
		}
	})

	t.Run("spawn idle session", func(t *testing.T) {
		sessionId := "ses_web_unknown_spawn"
		dir := t.TempDir()
		createSpawnHomeOption(t, engine, "SpawnHome", dir, "")
		launcher.windows = nil
		launcher.killCalls = nil
		launcher.processes = nil
		launcher.agentWindows = nil
		launcher.windowId = "@new"
		oc.set(func(f *webFakeOpenCode) {
			f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: sessionId, Title: "Spawn", Directory: dir})
			f.active = nil
		})
		resp := decodeResp[attachUnknownAgentChatData](t, serve(t, engine, http.MethodPost,
			"/ticket/agent-chats/unknown/attach", fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
		if resp.Error || resp.Data.SessionId != sessionId {
			t.Fatalf("attach = %+v, want success sessionId %s", resp, sessionId)
		}
		wantWindowName := "SpawnHome-" + sessionId[len(sessionId)-8:]
		if len(launcher.windows) != 1 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want one window and no kills", launcher.windows, launcher.killCalls)
		}
		w := launcher.windows[0]
		if w.Session != "newest" || w.WindowName != wantWindowName || w.WorkDir != dir {
			t.Fatalf("window = %+v, want newest %q workdir %q", w, wantWindowName, dir)
		}
		wantEnv := []string{
			"TICKETBOX_OPENCODE=" + launcher.opencodePath,
			"TICKETBOX_SESSION_ID=" + sessionId,
		}
		if !slices.Equal(w.Env, wantEnv) {
			t.Fatalf("window env = %q, want %q", w.Env, wantEnv)
		}
		row, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId)
		if err != nil || !found || row.Home != "SpawnHome" || row.TmuxSession != "newest" || row.TmuxWindowId != "@new" || row.TmuxWindowName != wantWindowName {
			t.Fatalf("row = %+v found=%v err=%v, want SpawnHome newest/@new/%s", row, found, err, wantWindowName)
		}
		launcher.agentWindows = []spawn.AgentWindow{{Session: "newest", WindowId: "@new", WindowName: wantWindowName}}
		if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
			t.Fatalf("checker check after spawn: %v", err)
		}
		list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
		chat := findAgentChat(list.Data.Chats, sessionId)
		if chat == nil || !chat.HomeAttached || !chat.Running || chat.Home != "SpawnHome" {
			t.Fatalf("chat = %+v, want home attached running with home SpawnHome", chat)
		}
	})
}

func TestUnknownAgentChatAttachEndpointFailureCodesPropagate(t *testing.T) {
	cases := []struct {
		name    string
		body    func(sessionId string) string
		setup   func(t *testing.T, launcher *fakeLauncher, oc *webFakeOpenCode, sessionId, dir string)
		want    string
		windows int
	}{
		{
			name: "blank session id",
			body: func(string) string { return `{"sessionId":"   "}` },
			want: spawn.ErrCodeValidationFailed,
		},
		{
			name: "duplicate existing Agent Chat",
			setup: func(t *testing.T, _ *fakeLauncher, _ *webFakeOpenCode, sessionId, _ string) {
				seedWebHomeAgentChat(t, sessionId, "Existing")
			},
			want: ticket.ErrCodeAgentChatExists,
		},
		{
			name: "missing service file",
			setup: func(t *testing.T, _ *fakeLauncher, _ *webFakeOpenCode, _, _ string) {
				t.Setenv("HOME", t.TempDir())
			},
			want: spawn.ErrCodeAgentServiceUnavailable,
		},
		{
			name: "session list failure",
			setup: func(t *testing.T, _ *fakeLauncher, oc *webFakeOpenCode, _, _ string) {
				oc.set(func(f *webFakeOpenCode) { f.sessionsStatus = http.StatusInternalServerError })
			},
			want: spawn.ErrCodeAgentServiceUnavailable,
		},
		{
			name: "missing session",
			setup: func(t *testing.T, _ *fakeLauncher, oc *webFakeOpenCode, _, _ string) {
				oc.set(func(f *webFakeOpenCode) { f.sessions = nil })
			},
			want: spawn.ErrCodeAgentSessionNotFound,
		},
		{
			name: "non-root session",
			setup: func(t *testing.T, _ *fakeLauncher, oc *webFakeOpenCode, sessionId, dir string) {
				oc.set(func(f *webFakeOpenCode) {
					f.sessions = []webFakeOpenCodeSession{{
						ID: sessionId, HasParent: true, ParentID: "ses_parent", Directory: dir,
					}}
				})
			},
			want: spawn.ErrCodeAgentSessionNotFound,
		},
		{
			name: "invalid spawn directory",
			setup: func(t *testing.T, _ *fakeLauncher, oc *webFakeOpenCode, sessionId, dir string) {
				missing := filepath.Join(dir, "missing")
				oc.set(func(f *webFakeOpenCode) {
					f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: missing}}
				})
			},
			want: spawn.ErrCodePathInvalid,
		},
		{
			name: "tmux unavailable",
			setup: func(t *testing.T, launcher *fakeLauncher, _ *webFakeOpenCode, _, _ string) {
				launcher.tmuxErr = errors.New("tmux missing")
			},
			want: spawn.ErrCodeTmuxUnavailable,
		},
		{
			name: "opencode unavailable",
			setup: func(t *testing.T, launcher *fakeLauncher, _ *webFakeOpenCode, _, _ string) {
				launcher.opencodeErr = errors.New("opencode missing")
			},
			want: spawn.ErrCodeOpencodeUnavailable,
		},
		{
			name: "no tmux session",
			setup: func(t *testing.T, launcher *fakeLauncher, _ *webFakeOpenCode, _, _ string) {
				launcher.sessions = nil
			},
			want: spawn.ErrCodeNoTmuxSession,
		},
		{
			name: "window creation failure",
			setup: func(t *testing.T, launcher *fakeLauncher, _ *webFakeOpenCode, _, _ string) {
				launcher.windowErr = errors.New("can't find session")
			},
			want:    spawn.ErrCodeFailed,
			windows: 1,
		},
		{
			name: "list windows failure",
			setup: func(t *testing.T, launcher *fakeLauncher, _ *webFakeOpenCode, _, _ string) {
				launcher.listWindowsErr = errors.New("no server running")
			},
			want: spawn.ErrCodeFailed,
		},
		{
			name: "list windows tool unavailable",
			setup: func(t *testing.T, launcher *fakeLauncher, _ *webFakeOpenCode, _, _ string) {
				launcher.listWindowsErr = errors.Join(spawn.ErrToolUnavailable, errors.New("permission denied"))
			},
			want: spawn.ErrCodeTmuxUnavailable,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prepare(t)
			engine := newRouter()
			launcher := newFakeLauncher()
			withSpawnAgentRig(t, launcher, &fakeTerminal{})
			oc := newWebFakeOpenCode(t)
			installWebServiceFile(t, oc)
			launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
			sessionId := "ses_web_attach_fail_" + strings.ReplaceAll(c.name, " ", "_")
			dir := t.TempDir()
			oc.set(func(f *webFakeOpenCode) {
				f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: dir}}
				f.active = nil
			})
			if c.setup != nil {
				c.setup(t, launcher, oc, sessionId, dir)
			}
			body := fmt.Sprintf(`{"sessionId":%q}`, sessionId)
			if c.body != nil {
				body = c.body(sessionId)
			}
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/unknown/attach", body))
			if !resp.Error || resp.ErrorCode != c.want {
				t.Fatalf("response = %+v, want %q", resp, c.want)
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

func TestUnknownAgentChatAttachEndpointRollsBackSpawnedWindowWhenPersistenceFails(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@9"
	sessionId := "ses_web_unknown_rollback"
	dir := t.TempDir()
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: dir}}
		f.active = nil
	})
	const triggerName = "fail_agent_chat_attach_insert_web_test"
	if err := testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
		t.Fatalf("drop stale trigger: %v", err)
	}
	if err := testDB.Exec("CREATE TRIGGER " + triggerName + " BEFORE INSERT ON agent_chat BEGIN SELECT RAISE(ABORT, 'boom'); END").Error; err != nil {
		t.Fatalf("create failing trigger: %v", err)
	}
	t.Cleanup(func() {
		_ = testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error
	})

	resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/unknown/attach",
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
	if _, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, sessionId); err != nil || found {
		t.Fatalf("FindAgentChatRow found=%v err=%v, want no row", found, err)
	}
}
