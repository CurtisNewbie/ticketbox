// Seam: web HTTP handlers — linked cleared-attachment Agent Chats through GET /ticket/agent-chats
// and POST /ticket/agent-chats/tmux/close over the miso gin router with fake tmux and opencode.
package web

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatsEndpointShowsLinkedDoneChatRunningFromLiveProcess(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	launcher.processes = []spawn.AgentProcess{{
		Pid: 900, Ppid: 1, Tty: "ttys101",
		Args: "/fake/bin/opencode --session " + sessionId + " --prompt work",
	}}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-linked-done"}}
		f.active = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, sessionId)
	if chat == nil {
		t.Fatalf("chats = %+v, missing %s", list.Data.Chats, sessionId)
	}
	if !chat.Running || chat.SessionStatus != "working" || chat.SessionStatusLabel != "Working" {
		t.Fatalf("chat status = running %v %q/%q, want working/Working", chat.Running, chat.SessionStatus, chat.SessionStatusLabel)
	}
	if chat.CanCloseTmux {
		t.Fatalf("chat CanCloseTmux = true, want false for tty-only process")
	}
	if len(chat.AttachedTicketIds) != 1 || chat.AttachedTicketIds[0] != tk.RecordId {
		t.Fatalf("chat attachedTicketIds = %v, want [%s]", chat.AttachedTicketIds, tk.RecordId)
	}
}

func TestCloseAgentChatTmuxEndpointClosesIdleLinkedDoneChatWithLiveWindow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: "ticketbox-t",
		Panes: []spawn.AgentPane{{Pid: 901, Tty: "ttys101"}},
	}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	launcher.processes = []spawn.AgentProcess{{
		Pid: 900, Ppid: 1, Tty: "ttys101",
		Args: "/fake/bin/opencode --session " + sessionId + " --prompt work",
	}}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-linked-done"}}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, sessionId)
	if chat == nil || !chat.Running || !chat.CanCloseTmux || chat.SessionStatus != "idle" || chat.SessionStatusLabel != "Idle" {
		t.Fatalf("chat = %+v, want idle linked chat running with Idle label and closable", chat)
	}
	single := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if single.Error || !single.Data.Chat.Running || single.Data.Chat.SessionStatus != "idle" ||
		single.Data.Chat.SessionStatusLabel != "Idle" || !single.Data.Chat.CanCloseTmux {
		t.Fatalf("single chat = %+v, want idle linked chat running with Idle label and closable", single.Data.Chat)
	}
	closeResp := decodeResp[closeAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/close",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if closeResp.Error || closeResp.Data.SessionId != sessionId {
		t.Fatalf("close = %+v, want success sessionId %s", closeResp, sessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@7"}) {
		t.Fatalf("kill calls = %v, want [@7]", launcher.killCalls)
	}
	after := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if after.Error {
		t.Fatalf("GET /ticket/agent-chats after close: %+v", after)
	}
	kept := findAgentChat(after.Data.Chats, sessionId)
	if kept == nil || kept.Running || kept.CanCloseTmux || !slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("chat after close = %+v, want kept linked row not running", kept)
	}
}

func TestCloseAgentChatTmuxEndpointClosesLinkedDoneChatWindowAndKeepsRow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: "ticketbox-t",
		Panes: []spawn.AgentPane{{Pid: 901, Tty: "ttys101"}},
	}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	launcher.processes = []spawn.AgentProcess{{
		Pid: 900, Ppid: 1, Tty: "ttys101",
		Args: "/fake/bin/opencode --session " + sessionId + " --prompt work",
	}}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-linked-done"}}
		f.active = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, sessionId)
	if chat == nil || !chat.Running || chat.SessionStatus != "working" || !chat.CanCloseTmux {
		t.Fatalf("chat = %+v, want running working with canCloseTmux", chat)
	}

	closeChat := func() miso.GnResp[closeAgentChatTmuxData] {
		t.Helper()
		return decodeResp[closeAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/close",
			fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	}
	ok := closeChat()
	if ok.Error || ok.Data.SessionId != sessionId {
		t.Fatalf("close = %+v, want success sessionId %s", ok, sessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@7"}) {
		t.Fatalf("kill calls = %v, want [@7]", launcher.killCalls)
	}
	after := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if after.Error {
		t.Fatalf("GET /ticket/agent-chats after close: %+v", after)
	}
	kept := findAgentChat(after.Data.Chats, sessionId)
	if kept == nil || kept.Running || kept.CanCloseTmux || kept.SessionStatus != "" || kept.SessionStatusLabel != "" ||
		!slices.Equal(kept.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("chat after close = %+v, want kept linked row, not running, empty status", kept)
	}
	second := closeChat()
	if !second.Error || second.ErrorCode != spawn.ErrCodeAgentNotRunning {
		t.Fatalf("second close = %+v, want %s", second, spawn.ErrCodeAgentNotRunning)
	}
}

func TestAgentChatsEndpointKeepsIdleLinkedDoneChatTtyOnlyNotRunningAndRejectsClose(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	launcher.processes = []spawn.AgentProcess{{
		Pid: 900, Ppid: 1, Tty: "ttys101",
		Args: "/fake/bin/opencode --session " + sessionId + " --prompt work",
	}}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-linked-done"}}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, sessionId)
	if chat == nil || chat.Running || chat.CanCloseTmux || chat.SessionStatus != "" || chat.SessionStatusLabel != "" {
		t.Fatalf("chat = %+v, want not running, not closable, empty status", chat)
	}
	single := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if single.Error || single.Data.Chat.Running || single.Data.Chat.CanCloseTmux ||
		single.Data.Chat.SessionStatus != "" || single.Data.Chat.SessionStatusLabel != "" {
		t.Fatalf("single chat = %+v, want not running, not closable, empty status", single.Data.Chat)
	}
	closeResp := decodeResp[closeAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/close",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if !closeResp.Error || closeResp.ErrorCode != spawn.ErrCodeAgentNotRunning {
		t.Fatalf("close = %+v, want %s", closeResp, spawn.ErrCodeAgentNotRunning)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none", launcher.killCalls)
	}
}
