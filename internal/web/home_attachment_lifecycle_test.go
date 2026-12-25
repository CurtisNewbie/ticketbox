// Seam: web HTTP handlers — Home-attached Agent Chat projection, Home filter, summary count,
// Close Tmux, Remove refusal/removal and unread/commands endpoints over the miso gin router with
// temporary SQLite, the shared spawn rig and the fake opencode service.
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
	"github.com/curtisnewbie/miso/util/atom"
)

func TestTicketlessAgentChatHomeProjectionFilterSummaryUnreadCommandsAndRemoveRefusal(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	workDir := t.TempDir()
	option := createSpawnHomeOption(t, engine, "Ticketbox", workDir, "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@w7"

	created := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox","text":"hello"}`))
	if created.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", created)
	}
	sessionId := created.Data.SessionId
	wantWindowName := "Ticketbox-" + sessionId[len(sessionId)-8:]
	if created.Data.WindowName != wantWindowName {
		t.Fatalf("windowName = %q, want %q", created.Data.WindowName, wantWindowName)
	}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@w7", WindowName: wantWindowName}}

	projection := func(label, path string) *ticket.AgentChatEntry {
		t.Helper()
		resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, path, ""))
		if resp.Error {
			t.Fatalf("GET %s %s: %+v", path, label, resp)
		}
		return findAgentChat(resp.Data.Chats, sessionId)
	}
	chat := projection("list", "/ticket/agent-chats?size=50")
	if chat == nil || chat.Home != "Ticketbox" || !chat.HomeAttached || chat.SessionName != wantWindowName {
		t.Fatalf("listed chat = %+v, want home Ticketbox attached with fallback name %q", chat, wantWindowName)
	}
	if chat.AttachedTicketIds == nil || len(chat.AttachedTicketIds) != 0 || len(chat.AttachedTickets) != 0 {
		t.Fatalf("listed chat attachments = %+v, want none", chat)
	}
	for _, filter := range []string{"ticketbox", "TICKETBOX"} {
		if got := projection("filtered "+filter, "/ticket/agent-chats?home="+filter); got == nil {
			t.Fatalf("home filter %q did not match ticketless chat", filter)
		}
	}
	if got := projection("filtered other", "/ticket/agent-chats?home=other"); got != nil {
		t.Fatalf("home filter other matched chat: %+v", got)
	}
	entryResp := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if entryResp.Error || entryResp.Data.Chat.Home != "Ticketbox" || !entryResp.Data.Chat.HomeAttached {
		t.Fatalf("entry = %+v, want home Ticketbox attached", entryResp)
	}

	update := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"Renamed","absolutePath":%q}`, option.ID, workDir)))
	if update.Error {
		t.Fatalf("rename Home Option: %+v", update)
	}
	if got := projection("after rename", "/ticket/agent-chats"); got == nil || got.Home != "Ticketbox" {
		t.Fatalf("chat after Home Option rename = %+v, want unchanged home snapshot Ticketbox", got)
	}
	removeOption := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/delete",
		fmt.Sprintf(`{"id":%q}`, option.ID)))
	if removeOption.Error {
		t.Fatalf("delete Home Option: %+v", removeOption)
	}
	if got := projection("after delete", "/ticket/agent-chats"); got == nil || got.Home != "Ticketbox" {
		t.Fatalf("chat after Home Option delete = %+v, want unchanged home snapshot Ticketbox", got)
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@w7", WindowName: wantWindowName}}
	if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/home-work"}}
		f.active = []string{sessionId}
		f.commandsByDir = map[string][]map[string]any{
			"/home-work": {{"name": "review", "description": "Review changes"}},
		}
	})
	if err := checker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary := decodeResp[spawn.AgentSummary](t, serve(t, engine, http.MethodGet, "/ticket/agent-summary", ""))
	if summary.Error || summary.Data.Attached != 1 {
		t.Fatalf("agent summary = %+v, want attached 1", summary)
	}
	if summary.Data.States[1].Value != spawn.SessionStatusWorking || summary.Data.States[1].Count != 1 {
		t.Fatalf("agent summary states = %+v, want working count 1", summary.Data.States)
	}

	commands := decodeResp[agentChatCommandsData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/commands?sessionId="+sessionId, ""))
	if commands.Error || commands.Data.SessionId != sessionId || len(commands.Data.Commands) == 0 {
		t.Fatalf("commands = %+v, want ticketless chat commands", commands)
	}

	if err := ticket.MarkAgentChatUnread(miso.EmptyRail(), testDB, sessionId); err != nil {
		t.Fatalf("mark unread: %v", err)
	}
	read := decodeResp[markAgentChatReadData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/read",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if read.Error || read.Data.Unread == nil || *read.Data.Unread {
		t.Fatalf("read = %+v, want unread false", read)
	}

	beforeRemove := oc.requestCount()
	attachedRemove := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if !attachedRemove.Error || attachedRemove.ErrorCode != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("attached remove = %+v, want %s", attachedRemove, ticket.ErrCodeAgentChatAttached)
	}
	if after := oc.requestCount(); after != beforeRemove {
		t.Fatalf("opencode requests after refused remove = %d, want unchanged %d", after, beforeRemove)
	}

	launcher.agentWindows = nil
	if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check missing window: %v", err)
	}
	detached := projection("after missing window", "/ticket/agent-chats")
	if detached == nil || detached.Home != "Ticketbox" || detached.HomeAttached || detached.Running || detached.CanCloseTmux {
		t.Fatalf("detached chat = %+v, want detached row with home snapshot", detached)
	}
	removed := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if removed.Error || removed.Data.SessionId != sessionId {
		t.Fatalf("detached remove = %+v, want success", removed)
	}
	afterRemove := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if afterRemove.Error || len(afterRemove.Data.Chats) != 0 {
		t.Fatalf("chats after remove = %+v, want none", afterRemove)
	}
}

func TestAgentSummaryReconcilesHomeChatLivenessWithoutPriorListOrTick(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@w12"
	created := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox","text":"hello"}`))
	if created.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", created)
	}
	sessionId := created.Data.SessionId
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@w12", WindowName: created.Data.WindowName}}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/home-work"}}
		f.active = []string{sessionId}
	})
	if summary := decodeResp[spawn.AgentSummary](t, serve(t, engine, http.MethodGet, "/ticket/agent-summary", "")); summary.Error {
		t.Fatalf("initial GET /ticket/agent-summary: %+v", summary)
	}
	if launcher.listWindowsCalls == 0 {
		t.Fatal("GET /ticket/agent-summary did not reconcile tmux windows for home chats")
	}
	if err := checker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary := decodeResp[spawn.AgentSummary](t, serve(t, engine, http.MethodGet, "/ticket/agent-summary", ""))
	if summary.Error || summary.Data.Attached != 1 {
		t.Fatalf("agent summary = %+v, want attached 1 after summary liveness reconcile", summary)
	}
	if len(summary.Data.States) < 2 || summary.Data.States[1].Value != spawn.SessionStatusWorking || summary.Data.States[1].Count != 1 {
		t.Fatalf("agent summary states = %+v, want working count 1", summary.Data.States)
	}
}

func TestHomeAgentChatSummaryExcludesTmuxUnavailableHomeChat(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@w11"
	created := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox","text":"hello"}`))
	if created.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", created)
	}
	sessionId := created.Data.SessionId
	launcher.listWindowsErr = errors.New("tmux unavailable")
	if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check unavailable: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/home-work"}}
		f.active = []string{sessionId}
	})
	if err := checker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary := decodeResp[spawn.AgentSummary](t, serve(t, engine, http.MethodGet, "/ticket/agent-summary", ""))
	if summary.Error || summary.Data.Attached != 0 {
		t.Fatalf("agent summary = %+v, want attached 0", summary)
	}
	for _, state := range summary.Data.States {
		if state.Count != 0 {
			t.Fatalf("agent summary state = %+v, want zero count", state)
		}
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, sessionId)
	if chat == nil || chat.Home != "Ticketbox" || !chat.HomeAttached || chat.Running || chat.CanCloseTmux {
		t.Fatalf("listed chat = %+v, want attachment preserved without running", chat)
	}
	entry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if entry.Error || entry.Data.Chat.Home != "Ticketbox" || !entry.Data.Chat.HomeAttached ||
		entry.Data.Chat.Running || entry.Data.Chat.CanCloseTmux {
		t.Fatalf("entry = %+v, want attachment preserved without running", entry)
	}
}

func TestAgentChatReadAndRemovePathsReconcileHomeChatTargetImmediately(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@w5"

	created := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox","text":"hello"}`))
	if created.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", created)
	}
	sessionId := created.Data.SessionId
	projection := func(label, path string) *ticket.AgentChatEntry {
		t.Helper()
		resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, path, ""))
		if resp.Error {
			t.Fatalf("GET %s %s: %+v", path, label, resp)
		}
		return findAgentChat(resp.Data.Chats, sessionId)
	}
	entryProjection := func(label string) *ticket.AgentChatEntry {
		t.Helper()
		resp := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
			"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
		if resp.Error {
			t.Fatalf("GET entry %s: %+v", label, resp)
		}
		return &resp.Data.Chat
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@w5", WindowName: created.Data.WindowName}}
	chat := projection("live window", "/ticket/agent-chats")
	if chat == nil || !chat.HomeAttached || !chat.Running || !chat.CanCloseTmux {
		t.Fatalf("live list chat = %+v, want home-attached running and closeable", chat)
	}
	if single := entryProjection("live window"); !single.HomeAttached || !single.Running || !single.CanCloseTmux {
		t.Fatalf("live entry = %+v, want home-attached running and closeable", single)
	}

	launcher.listWindowsErr = errors.New("tmux unavailable")
	chat = projection("failed listing", "/ticket/agent-chats")
	if chat == nil || !chat.HomeAttached || !chat.Running || !chat.CanCloseTmux {
		t.Fatalf("failed-listing list chat = %+v, want attachment and running state preserved", chat)
	}
	if single := entryProjection("failed listing"); !single.HomeAttached || !single.Running || !single.CanCloseTmux {
		t.Fatalf("failed-listing entry = %+v, want attachment and running state preserved", single)
	}
	refused := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if !refused.Error || refused.ErrorCode != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("remove on failed listing = %+v, want %s", refused, ticket.ErrCodeAgentChatAttached)
	}

	launcher.listWindowsErr = nil
	launcher.agentWindows = nil
	chat = projection("missing window", "/ticket/agent-chats")
	if chat == nil || chat.Home != "Ticketbox" || chat.HomeAttached || chat.Running || chat.CanCloseTmux {
		t.Fatalf("missing-window list chat = %+v, want detached row with home snapshot", chat)
	}
	if single := entryProjection("missing window"); single.Home != "Ticketbox" || single.HomeAttached {
		t.Fatalf("missing-window entry = %+v, want detached row with home snapshot", single)
	}
	removed := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if removed.Error || removed.Data.SessionId != sessionId {
		t.Fatalf("remove after list reconcile = %+v, want success", removed)
	}

	launcher.windowId = "@w6"
	second := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox","text":"hello"}`))
	if second.Error {
		t.Fatalf("second POST /ticket/agent-chats/new: %+v", second)
	}
	removeSecond := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		fmt.Sprintf(`{"sessionId":%q}`, second.Data.SessionId)))
	if removeSecond.Error || removeSecond.Data.SessionId != second.Data.SessionId {
		t.Fatalf("remove with vanished window = %+v, want reconcile then success", removeSecond)
	}
}

func TestCloseAgentChatTmuxEndpointDetachesTicketlessChatWithVanishedWindow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@w10"
	created := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox","text":"hello"}`))
	if created.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", created)
	}
	sessionId := created.Data.SessionId
	launcher.agentWindows = nil
	closed := decodeResp[closeAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/close",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if closed.Error || closed.Data.SessionId != sessionId {
		t.Fatalf("close vanished window = %+v, want success %s", closed, sessionId)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none", launcher.killCalls)
	}
	if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	kept := findAgentChat(list.Data.Chats, sessionId)
	if kept == nil || kept.Home != "Ticketbox" || kept.HomeAttached || kept.Running || kept.CanCloseTmux {
		t.Fatalf("chat after vanished close = %+v, want detached row with home snapshot", kept)
	}
}

func TestCloseAgentChatTmuxEndpointDetachesTicketlessChatAndRemoveDeletesRowAndCommands(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@w9"
	created := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", `{"home":"ticketbox","text":"hello"}`))
	if created.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", created)
	}
	sessionId := created.Data.SessionId
	if _, err := ticket.AppendAgentChatCommandMessage(miso.EmptyRail(), testDB, ticket.AppendAgentChatCommandMessageParam{
		SessionId: sessionId, Text: "/compact", CreatedAt: atom.Now(),
	}); err != nil {
		t.Fatalf("append command message: %v", err)
	}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@w9", WindowName: created.Data.WindowName}}
	if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	beforeClose := oc.requestCount()
	closed := decodeResp[closeAgentChatTmuxData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/tmux/close",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if closed.Error || closed.Data.SessionId != sessionId {
		t.Fatalf("close = %+v, want success %s", closed, sessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@w9"}) {
		t.Fatalf("kill calls = %v, want [@w9]", launcher.killCalls)
	}
	if after := oc.requestCount(); after != beforeClose {
		t.Fatalf("opencode requests after close = %d, want unchanged %d", after, beforeClose)
	}

	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	kept := findAgentChat(list.Data.Chats, sessionId)
	if kept == nil || kept.Home != "Ticketbox" || kept.HomeAttached || kept.Running || kept.CanCloseTmux {
		t.Fatalf("chat after close = %+v, want detached row with home snapshot", kept)
	}
	entry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+sessionId, ""))
	if entry.Error || entry.Data.Chat.Home != "Ticketbox" || entry.Data.Chat.HomeAttached {
		t.Fatalf("entry after close = %+v, want detached home snapshot", entry)
	}

	beforeRemove := oc.requestCount()
	removed := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
	if removed.Error || removed.Data.SessionId != sessionId {
		t.Fatalf("remove after close = %+v, want success", removed)
	}
	if after := oc.requestCount(); after != beforeRemove {
		t.Fatalf("opencode requests after remove = %d, want unchanged %d", after, beforeRemove)
	}
	afterRemove := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if afterRemove.Error || len(afterRemove.Data.Chats) != 0 {
		t.Fatalf("chats after remove = %+v, want none", afterRemove)
	}
	commands, err := ticket.ListAgentChatCommandMessages(miso.EmptyRail(), testDB, sessionId)
	if err != nil {
		t.Fatalf("list command messages: %v", err)
	}
	if len(commands) != 0 {
		t.Fatalf("commands = %+v, want removed with Agent Chat row", commands)
	}
}
