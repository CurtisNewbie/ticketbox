// Seam: Spawn domain service — Home-attached Agent Chat liveness reconciliation, entry projection,
// Close Tmux detach, Remove rules and summary against temporary SQLite with fake tmux/opencode.
package spawn

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func createHomeChatRowFixture(t *testing.T, rail miso.Rail, db *gorm.DB, launcher *fakeTmuxLauncher, home string) NewChatResult {
	t.Helper()
	sessionId, err := newSessionId()
	if err != nil {
		t.Fatalf("newSessionId: %v", err)
	}
	windowId := launcher.newWindowID
	if windowId == "" {
		windowId = "@1"
	}
	windowName := home + "-" + shortId(sessionId)
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId:      sessionId,
		Agent:          AgentOpencode,
		Home:           home,
		TmuxSession:    "dev",
		TmuxWindowId:   windowId,
		TmuxWindowName: windowName,
	}); err != nil {
		t.Fatalf("CreateHomeAgentChat fixture: %v", err)
	}
	return NewChatResult{
		SessionId:   sessionId,
		Agent:       AgentOpencode,
		Home:        home,
		TmuxSession: "dev",
		WindowName:  windowName,
	}
}

func requireAgentChatEntry(t *testing.T, rail miso.Rail, db *gorm.DB, checker *Checker, sessionId string) ticket.AgentChatEntry {
	t.Helper()
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil {
		t.Fatalf("entries = %+v, missing %s", entries, sessionId)
	}
	return *entry
}

func requireHomeChatTarget(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId, wantWindowId string) {
	t.Helper()
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v", row, found, err)
	}
	if row.Home != "ticketbox" || row.TmuxWindowId != wantWindowId {
		t.Fatalf("row = %+v, want home ticketbox window %q", row, wantWindowId)
	}
	if wantWindowId == "" && (row.TmuxSession != "" || row.TmuxWindowName != "") {
		t.Fatalf("row = %+v, want cleared tmux target fields", row)
	}
}

func requireAgentChatChange(t *testing.T, changes <-chan []string, sessionId string) {
	t.Helper()
	select {
	case ids := <-changes:
		if !slices.Contains(ids, sessionId) {
			t.Fatalf("agent-chats-changed ids = %v, want %s", ids, sessionId)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for agent-chats-changed")
	}
}

func requireNoAgentChatChange(t *testing.T, changes <-chan []string) {
	t.Helper()
	select {
	case ids := <-changes:
		t.Fatalf("unexpected agent-chats-changed ids = %v", ids)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestCheckerListsProcessesOnceForHomeChatAndRemarkSessions(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	const remarkSession = "ses_remark_shared_process"
	createRemarkAgentTicket(t, rail, db, "Remark", "session="+remarkSession)
	homeProcess := AgentProcess{
		Pid: 506, Tty: "ttys056",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	remarkProcess := AgentProcess{
		Pid: 507, Tty: "ttys057",
		Args: "/fake/bin/opencode --session " + remarkSession + " --prompt work",
	}
	launcher.processes = []AgentProcess{homeProcess, remarkProcess}
	launcher.agentWindows = []AgentWindow{
		{
			Session: "dev", WindowId: "@7", WindowName: res.WindowName,
			Panes: []AgentPane{{Pid: homeProcess.Pid, Tty: homeProcess.Tty}},
		},
		{
			Session: "dev", WindowId: "@8", WindowName: "remark-win",
			Panes: []AgentPane{{Pid: remarkProcess.Pid, Tty: remarkProcess.Tty}},
		},
	}
	checker := NewChecker()

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if launcher.listProcessesCalls != 1 {
		t.Fatalf("process listing calls = %d, want one shared snapshot", launcher.listProcessesCalls)
	}
	homeEntry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if !homeEntry.HomeAttached || !homeEntry.Running || !homeEntry.CanCloseTmux {
		t.Fatalf("home entry = %+v, want home-attached running closeable", homeEntry)
	}
	remarkEntry := requireAgentChatEntry(t, rail, db, checker, remarkSession)
	if !remarkEntry.Running || !remarkEntry.CanCloseTmux || remarkEntry.HomeAttached {
		t.Fatalf("remark entry = %+v, want remark running closeable", remarkEntry)
	}

	processCalls := launcher.listProcessesCalls
	launcher.listProcessesErr = errors.New("ps failed")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check process failure: %v", err)
	}
	if launcher.listProcessesCalls != processCalls+1 {
		t.Fatalf("process listing calls = %d, want %d", launcher.listProcessesCalls, processCalls+1)
	}
	homeEntry = requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if !homeEntry.HomeAttached || !homeEntry.Running || !homeEntry.CanCloseTmux {
		t.Fatalf("home entry = %+v, want window-existence fallback running", homeEntry)
	}
	remarkEntry = requireAgentChatEntry(t, rail, db, checker, remarkSession)
	if remarkEntry.Running || remarkEntry.CanCloseTmux {
		t.Fatalf("remark entry = %+v, want not running after shared process failure", remarkEntry)
	}
}

func TestReconcileHomeChatsDetachesMissingProcessAndPreservesOnProcessListingFailure(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 505, Tty: "ttys055",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: res.WindowName,
		Panes: []AgentPane{{Pid: process.Pid, Tty: process.Tty}},
	}}
	checker := NewChecker()

	processCalls := launcher.listProcessesCalls
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats live: %v", err)
	}
	if launcher.listProcessesCalls != processCalls+1 {
		t.Fatalf("process listing calls = %d, want %d", launcher.listProcessesCalls, processCalls+1)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")

	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)
	processCalls = launcher.listProcessesCalls
	launcher.listProcessesErr = errors.New("ps failed")
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats process failure: %v", err)
	}
	if launcher.listProcessesCalls != processCalls+1 {
		t.Fatalf("process listing calls = %d, want %d", launcher.listProcessesCalls, processCalls+1)
	}
	entry = requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")
	requireNoAgentChatChange(t, changes)

	launcher.listProcessesErr = nil
	launcher.processes = []AgentProcess{{Pid: 600, Tty: "ttys060", Args: "-zsh"}}
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats missing process: %v", err)
	}
	entry = requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || entry.HomeAttached || entry.Running || entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want detached not running", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "")
	requireAgentChatChange(t, changes, res.SessionId)
}

func TestHomeAttachedChatIgnoresDeadWindowWhenResolvingMatchingProcess(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 508, Tty: "ttys058",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{
		{
			Session: "dev", WindowId: "@8", WindowName: "dead", Dead: true,
			Panes: []AgentPane{{Pid: 999, Tty: "ttys058"}},
		},
		{
			Session: "dev", WindowId: "@7", WindowName: res.WindowName,
			Panes: []AgentPane{{Pid: process.Pid, Tty: "ttys077"}},
		},
	}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")
	requireNoAgentChatChange(t, changes)
}

func TestHomeAttachedChatFallsBackToWindowExistenceWhenListingHasNoPaneDetails(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	launcher.processes = []AgentProcess{{Pid: 600, Tty: "ttys060", Args: "-zsh"}}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")
	requireNoAgentChatChange(t, changes)
}

func TestHomeAttachedChatKeepsWindowExistenceVerdictWithEmptyProcessRows(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	launcher.processes = nil
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	checker := NewChecker()

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check live: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")

	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)
	launcher.agentWindows = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check missing window: %v", err)
	}
	entry = requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || entry.HomeAttached || entry.Running || entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want detached not running", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "")
	requireAgentChatChange(t, changes, res.SessionId)
}

func TestHomeAttachedChatKeepsRunningAndTargetWhenProcessListingFails(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 504, Tty: "ttys054",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: res.WindowName,
		Panes: []AgentPane{{Pid: process.Pid, Tty: process.Tty}},
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check live: %v", err)
	}
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	launcher.listProcessesErr = errors.New("ps failed")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check process listing failure: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")
	requireNoAgentChatChange(t, changes)
}

func TestHomeAttachedChatKeepsRunningAndTargetWhenWindowListingFails(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 503, Tty: "ttys053",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: res.WindowName,
		Panes: []AgentPane{{Pid: process.Pid, Tty: process.Tty}},
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check live: %v", err)
	}
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	launcher.listWindowsErr = errors.New("tmux unavailable")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check listing failure: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")
	requireNoAgentChatChange(t, changes)
}

func TestHomeAttachedChatRebindsWhenMatchingProcessResolvesToDifferentWindow(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 502, Tty: "ttys051",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{
		{
			Session: "dev", WindowId: "@7", WindowName: res.WindowName,
			Panes: []AgentPane{{Pid: 600, Tty: "ttys060"}},
		},
		{
			Session: "dev", WindowId: "@8", WindowName: "other",
			Panes: []AgentPane{{Pid: 777, Tty: "ttys051"}},
		},
	}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@8")
	row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found || row.Home != "ticketbox" || row.TmuxSession != "dev" ||
		row.TmuxWindowId != "@8" || row.TmuxWindowName != "other" {
		t.Fatalf("row = %+v found=%v err=%v, want home ticketbox target dev/@8/other", row, found, err)
	}
	requireAgentChatChange(t, changes, res.SessionId)
	if len(launcher.killCalls) != 0 || len(launcher.windows) != 0 {
		t.Fatalf("kills/windows = %v/%+v, want none", launcher.killCalls, launcher.windows)
	}
}

func TestHomeAttachedChatRebindsWhenRecordedWindowMissingAndProcessWindowLive(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 509, Tty: "ttys059",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "other-session", WindowId: "@9", WindowName: "moved",
		Panes: []AgentPane{{Pid: process.Pid, Tty: process.Tty}},
	}}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found || row.Home != "ticketbox" || row.TmuxSession != "other-session" ||
		row.TmuxWindowId != "@9" || row.TmuxWindowName != "moved" {
		t.Fatalf("row = %+v found=%v err=%v, want home ticketbox target other-session/@9/moved", row, found, err)
	}
	requireAgentChatChange(t, changes, res.SessionId)
	if len(launcher.killCalls) != 0 || len(launcher.windows) != 0 {
		t.Fatalf("kills/windows = %v/%+v, want none", launcher.killCalls, launcher.windows)
	}
}

func TestReconcileHomeChatsRebindsStaleTargetToLiveProcessWindow(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 510, Tty: "ttys061",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "reconciled",
		Panes: []AgentPane{{Pid: process.Pid, Tty: process.Tty}},
	}}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found || row.Home != "ticketbox" || row.TmuxSession != "dev" ||
		row.TmuxWindowId != "@9" || row.TmuxWindowName != "reconciled" {
		t.Fatalf("row = %+v found=%v err=%v, want home ticketbox target dev/@9/reconciled", row, found, err)
	}
	requireAgentChatChange(t, changes, res.SessionId)
	if len(launcher.killCalls) != 0 || len(launcher.windows) != 0 {
		t.Fatalf("kills/windows = %v/%+v, want none", launcher.killCalls, launcher.windows)
	}
}

func TestHomeAttachedChatDetachesWhenRecordedWindowHostsDifferentOpencodeSession(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	other := AgentProcess{Pid: 502, Tty: "ttys052", Args: "opencode --session ses_other --prompt work"}
	launcher.processes = []AgentProcess{other}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: res.WindowName,
		Panes: []AgentPane{{Pid: other.Pid, Tty: other.Tty}},
	}}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || entry.HomeAttached || entry.Running || entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want detached not running", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "")
	requireAgentChatChange(t, changes, res.SessionId)
}

func TestHomeAttachedChatStaysRunningWhenRecordedWindowHostsMatchingOpencodeProcess(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	process := AgentProcess{
		Pid: 501, Tty: "ttys050",
		Args: "/fake/bin/opencode --session " + res.SessionId + " --prompt hi",
	}
	launcher.processes = []AgentProcess{process}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: res.WindowName,
		Panes: []AgentPane{{Pid: process.Pid, Tty: process.Tty}},
	}}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "@7")
	requireNoAgentChatChange(t, changes)
}

func TestHomeAttachedChatDetachesWhenLiveWindowHasNoMatchingOpencodeProcess(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	launcher.processes = []AgentProcess{{Pid: 600, Tty: "ttys060", Args: "-zsh"}}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@7", WindowName: res.WindowName,
		Panes: []AgentPane{{Pid: 600, Tty: "ttys060"}},
	}}
	checker := NewChecker()
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	entry := requireAgentChatEntry(t, rail, db, checker, res.SessionId)
	if entry.Home != "ticketbox" || entry.HomeAttached || entry.Running || entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want detached not running", entry)
	}
	requireHomeChatTarget(t, rail, db, res.SessionId, "")
	requireAgentChatChange(t, changes, res.SessionId)
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
}

func TestHomeAttachedChatDetachesWhenSuccessfulTmuxListingMissesWindowAndPreservesOnListingFailure(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	checker := NewChecker()

	requireHomeAttached := func(label string, want bool) {
		t.Helper()
		entries, err := ListAgentChats(rail, db, checker)
		if err != nil {
			t.Fatalf("ListAgentChats %s: %v", label, err)
		}
		entry := findAgentChatEntry(entries, res.SessionId)
		if entry == nil {
			t.Fatalf("%s entries = %+v, missing %s", label, entries, res.SessionId)
		}
		if entry.Home != "ticketbox" || entry.HomeAttached != want {
			t.Fatalf("%s entry = %+v, want home ticketbox homeAttached %v", label, entry, want)
		}
	}

	requireHomeAttached("after launch", true)

	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check live window: %v", err)
	}
	requireHomeAttached("after live listing", true)

	launcher.agentWindows = nil
	launcher.listWindowsErr = errors.New("tmux unavailable")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check failed listing: %v", err)
	}
	requireHomeAttached("after failed listing", true)

	launcher.listWindowsErr = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check missing window: %v", err)
	}
	requireHomeAttached("after missing window listing", false)

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats after detach: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.Home != "ticketbox" {
		t.Fatalf("detached entry = %+v, want listed with home snapshot", entry)
	}
}

func TestHomeAttachedChatEntryReportsRunningAndCloseableUntilDetached(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	checker := NewChecker()
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check live window: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("attached entry = %+v, want home-attached running and closeable", entry)
	}

	launcher.agentWindows = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats detached: %v", err)
	}
	entry = findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.HomeAttached || entry.Running || entry.CanCloseTmux {
		t.Fatalf("detached entry = %+v, want not home-attached, not running, not closeable", entry)
	}
}

func TestRemoveHomeAttachedChatIsRefusedUntilDetachedAndDeletesRowAndCommands(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	if _, err := ticket.AppendAgentChatCommandMessage(rail, db, ticket.AppendAgentChatCommandMessageParam{
		SessionId: res.SessionId, Text: "/compact", CreatedAt: atom.Now(),
	}); err != nil {
		t.Fatalf("append command message: %v", err)
	}

	if _, err := ticket.RemoveAgentChat(rail, db, res.SessionId); spawnErrorCode(err) != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("attached remove err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatAttached)
	}
	if err := ticket.ClearHomeAgentChatTarget(rail, db, res.SessionId); err != nil {
		t.Fatalf("clear target: %v", err)
	}
	removed, err := ticket.RemoveAgentChat(rail, db, res.SessionId)
	if err != nil {
		t.Fatalf("detached remove: %v", err)
	}
	if removed.SessionId != res.SessionId {
		t.Fatalf("removed sessionId = %q, want %q", removed.SessionId, res.SessionId)
	}
	entries, err := ListAgentChats(rail, db, NewChecker())
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if findAgentChatEntry(entries, res.SessionId) != nil {
		t.Fatalf("entries = %+v, removed chat must not be listed", entries)
	}
	commands, err := ticket.ListAgentChatCommandMessages(rail, db, res.SessionId)
	if err != nil {
		t.Fatalf("list command messages: %v", err)
	}
	if len(commands) != 0 {
		t.Fatalf("commands = %+v, want removed with Agent Chat row", commands)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none for Remove", launcher.killCalls)
	}
}

func TestCloseHomeAgentChatTmuxKillsWindowClearsTargetAndKeepsRowListed(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	if _, err := ticket.AppendAgentChatCommandMessage(rail, db, ticket.AppendAgentChatCommandMessageParam{
		SessionId: res.SessionId, Text: "/compact", CreatedAt: atom.Now(),
	}); err != nil {
		t.Fatalf("append command message: %v", err)
	}
	checker := NewChecker()
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	closed, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if err != nil {
		t.Fatalf("CloseAgentChatTmux: %v", err)
	}
	if closed.SessionId != res.SessionId {
		t.Fatalf("closed session = %q, want %q", closed.SessionId, res.SessionId)
	}
	if !slices.Equal(launcher.killCalls, []string{"@7"}) {
		t.Fatalf("kill calls = %v, want [@7]", launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v, found=%v, err=%v; want row kept", row, found, err)
	}
	if row.Home != "ticketbox" || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
		t.Fatalf("row after close = %+v, want home kept and target cleared", row)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.Home != "ticketbox" || entry.HomeAttached || entry.Running || entry.CanCloseTmux {
		t.Fatalf("entry after close = %+v, want detached row with home snapshot", entry)
	}
	commands, err := ticket.ListAgentChatCommandMessages(rail, db, res.SessionId)
	if err != nil {
		t.Fatalf("list command messages: %v", err)
	}
	if len(commands) != 1 {
		t.Fatalf("commands after close = %+v, want kept until Remove", commands)
	}
	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("second close err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
}

func TestCloseHomeAgentChatTmuxDetachesWhenRecordedWindowVanished(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	checker := NewChecker()
	launcher.agentWindows = nil
	closed, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker)
	if err != nil {
		t.Fatalf("CloseAgentChatTmux vanished window: %v", err)
	}
	if closed.SessionId != res.SessionId {
		t.Fatalf("closed session = %q, want %q", closed.SessionId, res.SessionId)
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none for vanished window", launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v; want row kept", row, found, err)
	}
	if row.Home != "ticketbox" || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
		t.Fatalf("row after vanished close = %+v, want home kept and target cleared", row)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.Home != "ticketbox" || entry.HomeAttached || entry.Running || entry.CanCloseTmux {
		t.Fatalf("entry after vanished close = %+v, want detached row with home snapshot", entry)
	}
	if _, err := CloseAgentChatTmux(rail, db, res.SessionId, launcher, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("close already detached err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
}

func TestHomeAgentChatSummaryAndEntryDoNotReportRunningWhenTmuxUnavailable(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	launcher.listWindowsErr = errors.New("tmux unavailable")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check unavailable: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/home-work"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if summary.Attached != 0 {
		t.Fatalf("summary = %+v, want attached 0 when tmux unavailable", summary)
	}
	for _, state := range summary.States {
		if state.Count != 0 {
			t.Fatalf("summary state = %+v, want zero count", state)
		}
	}
	for _, label := range []string{"list", "entry"} {
		var entry ticket.AgentChatEntry
		if label == "list" {
			entries, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			found := findAgentChatEntry(entries, res.SessionId)
			if found == nil {
				t.Fatalf("list entries = %+v, missing %s", entries, res.SessionId)
			}
			entry = *found
		} else {
			entry, err = GetAgentChatEntry(rail, db, checker, res.SessionId)
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
		}
		if entry.Home != "ticketbox" || !entry.HomeAttached || entry.Running || entry.CanCloseTmux {
			t.Fatalf("%s entry = %+v, want home-attached without running/closeable when tmux unavailable", label, entry)
		}
	}
}

func TestHomeChatRunningStateIsPreservedWhenTmuxBecomesUnavailable(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check live: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/home-work"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	requireRunning := func(label string) {
		t.Helper()
		entries, err := ListAgentChats(rail, db, checker)
		if err != nil {
			t.Fatalf("ListAgentChats %s: %v", label, err)
		}
		entry := findAgentChatEntry(entries, res.SessionId)
		if entry == nil || !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
			t.Fatalf("%s entry = %+v, want home-attached running and closeable", label, entry)
		}
		summary, err := checker.Summarize(rail, db)
		if err != nil {
			t.Fatalf("Summarize %s: %v", label, err)
		}
		if summary.Attached != 1 || summary.States[1].Value != SessionStatusWorking || summary.States[1].Count != 1 {
			t.Fatalf("%s summary = %+v, want attached 1 working", label, summary)
		}
	}
	requireRunning("live")

	launcher.listWindowsErr = errors.New("tmux unavailable")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check unavailable: %v", err)
	}
	requireRunning("check unavailable")
	row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found || row.TmuxWindowId != "@7" {
		t.Fatalf("row after unavailable check = %+v found=%v err=%v, want target kept", row, found, err)
	}

	launcher.listWindowsErr = nil
	launcher.resolveTmuxErr = errors.New("tmux missing")
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats unavailable: %v", err)
	}
	requireRunning("reconcile unavailable")
	row, found, err = ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found || row.TmuxWindowId != "@7" {
		t.Fatalf("row after unavailable reconcile = %+v found=%v err=%v, want target kept", row, found, err)
	}
}

func TestListAgentChatsPagedHomeFilterMatchesHomeSnapshotCaseInsensitively(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "Ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")

	matched, err := ListAgentChatsPaged(rail, db, NewChecker(), AgentChatListParam{Page: 1, Size: 10, Home: "  tIcKeTbOx  "})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged matched: %v", err)
	}
	if matched.Total != 1 || len(matched.Chats) != 1 || matched.Chats[0].SessionId != res.SessionId {
		t.Fatalf("matched = %+v, want ticketless chat for Ticketbox", matched)
	}
	missed, err := ListAgentChatsPaged(rail, db, NewChecker(), AgentChatListParam{Page: 1, Size: 10, Home: "other"})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged missed: %v", err)
	}
	if missed.Total != 0 || len(missed.Chats) != 0 {
		t.Fatalf("missed = %+v, want no chats", missed)
	}
}

func TestAgentSummaryCountsRunningHomeAttachedChat(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/home-work"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if summary.Attached != 1 {
		t.Fatalf("summary = %+v, want attached 1", summary)
	}
	wantStates := []AgentSummaryState{
		{Value: SessionStatusWaiting, Label: "Waiting", Count: 0},
		{Value: SessionStatusWorking, Label: "Working", Count: 1},
		{Value: SessionStatusIdle, Label: "Idle", Count: 0},
		{Value: SessionStatusError, Label: "Error", Count: 0},
	}
	if !slices.Equal(summary.States, wantStates) {
		t.Fatalf("summary states = %+v, want %+v", summary.States, wantStates)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || entry.SessionStatus != SessionStatusWorking || entry.SessionStatusLabel != "Working" {
		t.Fatalf("entry = %+v, want working status", entry)
	}
}

func TestReconcileHomeChatsFeedsSessionStatusAndSummaryWithoutCheckerTick(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: res.SessionId, Directory: "/home-work"}}
		f.active = []string{res.SessionId}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	if summary.Attached != 1 || summary.States[1].Value != SessionStatusWorking || summary.States[1].Count != 1 {
		t.Fatalf("summary = %+v, want attached 1 working", summary)
	}
}

func TestReconcileHomeChatsClearsMissingTargetAndPreservesOnTmuxFailure(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	checker := NewChecker()
	requireEntry := func(label string, wantAttached, wantRunning, wantClose bool) {
		t.Helper()
		entries, err := ListAgentChats(rail, db, checker)
		if err != nil {
			t.Fatalf("ListAgentChats %s: %v", label, err)
		}
		entry := findAgentChatEntry(entries, res.SessionId)
		if entry == nil {
			t.Fatalf("%s entries = %+v, missing %s", label, entries, res.SessionId)
		}
		if entry.HomeAttached != wantAttached || entry.Running != wantRunning || entry.CanCloseTmux != wantClose {
			t.Fatalf("%s entry = %+v, want homeAttached %v running %v canCloseTmux %v", label, entry, wantAttached, wantRunning, wantClose)
		}
		single, err := GetAgentChatEntry(rail, db, checker, res.SessionId)
		if err != nil {
			t.Fatalf("GetAgentChatEntry %s: %v", label, err)
		}
		if single.HomeAttached != wantAttached || single.Running != wantRunning || single.CanCloseTmux != wantClose {
			t.Fatalf("%s single = %+v, want homeAttached %v running %v canCloseTmux %v", label, single, wantAttached, wantRunning, wantClose)
		}
	}
	requireRowTarget := func(label string, want string) {
		t.Helper()
		row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
		if err != nil || !found {
			t.Fatalf("FindAgentChatRow %s = %+v found=%v err=%v", label, row, found, err)
		}
		if row.TmuxWindowId != want {
			t.Fatalf("%s row window = %q, want %q", label, row.TmuxWindowId, want)
		}
	}

	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats live: %v", err)
	}
	requireRowTarget("live listing", "@7")
	requireEntry("live listing", true, true, true)

	launcher.resolveTmuxErr = errors.New("tmux missing")
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats resolve failure: %v", err)
	}
	requireRowTarget("resolve failure", "@7")
	requireEntry("resolve failure", true, true, true)

	launcher.resolveTmuxErr = nil
	launcher.listWindowsErr = errors.New("tmux unavailable")
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats list failure: %v", err)
	}
	requireRowTarget("list failure", "@7")
	requireEntry("list failure", true, true, true)

	launcher.listWindowsErr = nil
	launcher.agentWindows = nil
	if err := checker.ReconcileHomeChats(rail, db, launcher); err != nil {
		t.Fatalf("ReconcileHomeChats missing window: %v", err)
	}
	requireRowTarget("missing window", "")
	requireEntry("missing window", false, false, false)
	if removed, err := ticket.RemoveAgentChat(rail, db, res.SessionId); err != nil {
		t.Fatalf("RemoveAgentChat after reconcile detach: %v", err)
	} else if removed.SessionId != res.SessionId {
		t.Fatalf("removed session = %q, want %q", removed.SessionId, res.SessionId)
	}
}

func TestHomeOptionRenameAndDeleteKeepExistingChatHomeSnapshot(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	t.Setenv("HOME", t.TempDir())
	option, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir())
	if err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@7"
	res := createHomeChatRowFixture(t, rail, db, launcher, "ticketbox")
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: option.RecordId, Name: "renamed", AbsolutePath: option.AbsolutePath,
	}); err != nil {
		t.Fatalf("rename home option: %v", err)
	}
	requireSnapshot := func(label string) {
		t.Helper()
		entries, err := ListAgentChats(rail, db, NewChecker())
		if err != nil {
			t.Fatalf("ListAgentChats %s: %v", label, err)
		}
		entry := findAgentChatEntry(entries, res.SessionId)
		if entry == nil || entry.Home != "ticketbox" {
			t.Fatalf("%s entry = %+v, want unchanged home snapshot ticketbox", label, entry)
		}
	}
	requireSnapshot("after rename")
	if _, err := homeoption.Delete(rail, db, option.RecordId); err != nil {
		t.Fatalf("delete home option: %v", err)
	}
	requireSnapshot("after delete")

	if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeHomeNotFound {
		t.Fatalf("old home launch err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeHomeNotFound)
	}
	if _, err := NewChat(rail, db, NewChatParam{Home: "renamed", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeHomeNotFound {
		t.Fatalf("deleted home launch err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeHomeNotFound)
	}
}
