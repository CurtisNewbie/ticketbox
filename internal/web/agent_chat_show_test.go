// Seam: web HTTP handlers — POST /ticket/agent-chats/show through the miso gin router with
// temporary SQLite, fake tmux launcher and fake terminal launcher.
package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func seedWebHomeAgentChatTarget(t *testing.T, sessionId, home, tmuxSession, windowId, windowName string) {
	t.Helper()
	if err := ticket.CreateHomeAgentChat(miso.EmptyRail(), testDB, ticket.CreateHomeAgentChatParam{
		SessionId:      sessionId,
		Agent:          "opencode",
		Home:           home,
		TmuxSession:    tmuxSession,
		TmuxWindowId:   windowId,
		TmuxWindowName: windowName,
	}); err != nil {
		t.Fatalf("create home Agent Chat %s: %v", sessionId, err)
	}
}

func TestAgentChatShowEndpointFocusesHomeChatWithClientsAndOpensTerminalWithoutClients(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	sessionId := "ses_web_show_home"
	seedWebHomeAgentChatTarget(t, sessionId, "Ticketbox", "dev", "@7", "Ticketbox-live")
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "Ticketbox-live"}}
	launcher.clients = []string{"/dev/ttys001"}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	postShow := func() miso.GnResp[spawn.ShowResult] {
		t.Helper()
		return decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/show",
			fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	}

	resp := postShow()
	if resp.Error || resp.Data.Action != spawn.ActionTmux {
		t.Fatalf("tmux show response = %+v, want action %s", resp, spawn.ActionTmux)
	}
	if !slices.Equal(launcher.selectCalls, []string{"/fake/bin/tmux", "dev", "@7"}) {
		t.Fatalf("select calls = %v, want tmux select of chat window", launcher.selectCalls)
	}
	if !slices.Equal(launcher.switchCalls, []string{"/fake/bin/tmux", "/dev/ttys001", "dev"}) {
		t.Fatalf("switch calls = %v, want tmux switch of client to session", launcher.switchCalls)
	}
	if !slices.Equal(terminal.activateCalls, []string{"/dev/ttys001"}) {
		t.Fatalf("activate calls = %v, want terminal activation", terminal.activateCalls)
	}
	if len(terminal.calls) != 0 || len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("terminal/windows/kills = %v/%d/%v, want none", terminal.calls, len(launcher.windows), launcher.killCalls)
	}

	launcher.clients = nil
	terminal.calls = nil
	terminal.activateCalls = nil
	resp = postShow()
	if resp.Error || resp.Data.Action != spawn.ActionTerminal {
		t.Fatalf("terminal show response = %+v, want action %s", resp, spawn.ActionTerminal)
	}
	if !slices.Equal(terminal.calls, []string{"/fake/bin/tmux", "dev", "@7"}) {
		t.Fatalf("terminal calls = %v, want open Terminal on chat window", terminal.calls)
	}
	if len(terminal.activateCalls) != 0 || len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("activate/windows/kills = %v/%d/%v, want none", terminal.activateCalls, len(launcher.windows), launcher.killCalls)
	}
}

func TestAgentChatShowEndpointFailureCodesAndStaleEntry(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	sessionId := "ses_web_show_errors"
	seedWebHomeAgentChatTarget(t, sessionId, "Ticketbox", "dev", "@7", "Ticketbox-live")
	postShow := func(body string) miso.GnResp[spawn.ShowResult] {
		t.Helper()
		return decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/show", body))
	}

	if resp := postShow(`{"sessionId":"   "}`); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank response = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := postShow(`{"sessionId":"ses_missing"}`); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown response = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "Ticketbox-live"}}
	launcher.clients = []string{"/dev/ttys001"}
	terminal.activateErr = errors.New("activate failed")
	if resp := postShow(fmt.Sprintf(`{"sessionId":%q}`, sessionId)); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentShowFailed {
		t.Fatalf("command failure response = %+v, want %s", resp, spawn.ErrCodeAgentShowFailed)
	}

	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	liveEntry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if liveEntry.Error || !liveEntry.Data.Chat.Running {
		t.Fatalf("live entry = %+v, want running before stale show", liveEntry)
	}
	terminal.activateErr = nil
	launcher.agentWindows = nil
	if resp := postShow(fmt.Sprintf(`{"sessionId":%q}`, sessionId)); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentNotRunning {
		t.Fatalf("stale window response = %+v, want %s", resp, spawn.ErrCodeAgentNotRunning)
	}
	entry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if entry.Error || entry.Data.Chat.Running {
		t.Fatalf("entry = %+v, want not running after stale show", entry)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %d/%v, want none", len(launcher.windows), launcher.killCalls)
	}
}
