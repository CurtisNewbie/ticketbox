// Seam: Spawn domain service — Agent Attachment recording, orphan cleanup, running-state checker and
// Show Agent orchestration against temporary SQLite with fake tmux and terminal launchers.
package spawn

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func createFixtureHomeOption(t *testing.T, rail miso.Rail, db *gorm.DB, name, path string) (homeoption.Entry, error) {
	t.Helper()
	return homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: path})
}

type fakeTmuxLauncher struct {
	tmuxPath           string
	opencodePath       string
	resolveTmuxErr     error
	sessions           []Session
	listSessionsErr    error
	windows            []WindowRequest
	newWindowID        string
	newWindowErr       error
	onNewWindow        func()
	killCalls          []string
	killErr            error
	agentWindows       []AgentWindow
	listWindowsErr     error
	listWindowsCalls   int
	listWindowsCh      chan struct{}
	processes          []AgentProcess
	listProcessesErr   error
	listProcessesCalls int
	clients            []string
	clientsErr         error
	clientCalls        int
	ops                []string
	selectCalls        []string
	selectErr          error
	switchCalls        []string
	switchErr          error
}

func (f *fakeTmuxLauncher) ResolveBinary(tool string) (string, error) {
	if tool == "tmux" {
		if f.resolveTmuxErr != nil {
			return "", f.resolveTmuxErr
		}
		return f.tmuxPath, nil
	}
	return f.opencodePath, nil
}

func (f *fakeTmuxLauncher) ListSessions(string) ([]Session, error) {
	if f.listSessionsErr != nil {
		return nil, f.listSessionsErr
	}
	return append([]Session(nil), f.sessions...), nil
}

func (f *fakeTmuxLauncher) NewWindow(req WindowRequest) (string, error) {
	f.windows = append(f.windows, req)
	if f.onNewWindow != nil {
		f.onNewWindow()
	}
	if f.newWindowErr != nil {
		return "", f.newWindowErr
	}
	id := f.newWindowID
	if id == "" {
		id = "@1"
	}
	return id, nil
}

func (f *fakeTmuxLauncher) NewSessionWindow(req WindowRequest) (string, error) {
	return f.NewWindow(req)
}

func (f *fakeTmuxLauncher) KillSession(string, string) error {
	return nil
}

func (f *fakeTmuxLauncher) ListWindows(tmuxPath string) ([]AgentWindow, error) {
	f.listWindowsCalls++
	if f.listWindowsCh != nil {
		f.listWindowsCh <- struct{}{}
	}
	if f.listWindowsErr != nil {
		return nil, f.listWindowsErr
	}
	return append([]AgentWindow(nil), f.agentWindows...), nil
}

func (f *fakeTmuxLauncher) ListProcesses() ([]AgentProcess, error) {
	f.listProcessesCalls++
	if f.listProcessesErr != nil {
		return nil, f.listProcessesErr
	}
	return append([]AgentProcess(nil), f.processes...), nil
}

func (f *fakeTmuxLauncher) ListClients(tmuxPath string) ([]string, error) {
	f.clientCalls++
	if f.clientsErr != nil {
		return nil, f.clientsErr
	}
	return append([]string(nil), f.clients...), nil
}

func (f *fakeTmuxLauncher) SelectWindow(tmuxPath, session, windowId string) error {
	f.selectCalls = append(f.selectCalls, tmuxPath, session, windowId)
	f.ops = append(f.ops, "select:"+session+":"+windowId)
	return f.selectErr
}

func (f *fakeTmuxLauncher) SwitchClient(tmuxPath, client, session string) error {
	f.switchCalls = append(f.switchCalls, tmuxPath, client, session)
	f.ops = append(f.ops, "switch:"+client+":"+session)
	return f.switchErr
}

func (f *fakeTmuxLauncher) KillWindow(tmuxPath, windowId string) error {
	f.killCalls = append(f.killCalls, windowId)
	if f.killErr != nil {
		return f.killErr
	}
	windows := make([]AgentWindow, 0, len(f.agentWindows))
	for _, window := range f.agentWindows {
		if window.WindowId != windowId {
			windows = append(windows, window)
		}
	}
	f.agentWindows = windows
	return nil
}

type fakeTerminalLauncher struct {
	calls         []string
	openErr       error
	activateCalls []string
	activateErr   error
}

func (f *fakeTerminalLauncher) OpenTerminal(tmuxPath, session, windowId string) error {
	f.calls = append(f.calls, tmuxPath, session, windowId)
	return f.openErr
}

func (f *fakeTerminalLauncher) ActivateClient(clientTty string) error {
	f.activateCalls = append(f.activateCalls, clientTty)
	return f.activateErr
}

func newAgentSpawnFixture(t *testing.T) (miso.Rail, *gorm.DB, *fakeTmuxLauncher, *fakeTerminalLauncher) {
	t.Helper()
	rail := miso.EmptyRail()
	db := newSpawnTestDB(t)
	launcher := &fakeTmuxLauncher{
		tmuxPath:     "/fake/bin/tmux",
		opencodePath: "/fake/bin/opencode",
		sessions:     []Session{{Name: "dev", Activity: 1}},
		newWindowID:  "@7",
	}
	terminal := &fakeTerminalLauncher{}
	return rail, db, launcher, terminal
}

func createSpawnFixtureTicket(t *testing.T, rail miso.Rail, db *gorm.DB, title string) ticket.Entry {
	t.Helper()
	created, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: title, Home: "ticketbox", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create ticket: %v", err)
	}
	return created
}

func spawnFixture(t *testing.T, rail miso.Rail, db *gorm.DB, launcher Launcher, ids ...string) Result {
	t.Helper()
	res, err := Spawn(rail, db, Param{TicketIds: ids, Agent: AgentOpencode}, launcher)
	if err != nil {
		t.Fatalf("Spawn: %v", err)
	}
	return res
}

func listTicketEntry(t *testing.T, rail miso.Rail, db *gorm.DB, id string) ticket.Entry {
	t.Helper()
	res, err := ticket.List(rail, db, ticket.ListParam{})
	if err != nil {
		t.Fatalf("ticket.List: %v", err)
	}
	for _, entry := range res.Tickets {
		if entry.RecordId == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not found in list", id)
	return ticket.Entry{}
}

func TestSpawnRecordsSharedAgentAttachmentAfterWindowLaunch(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	workDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", workDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	first := createSpawnFixtureTicket(t, rail, db, "First")
	second := createSpawnFixtureTicket(t, rail, db, "Second")

	res := spawnFixture(t, rail, db, launcher, first.RecordId, second.RecordId)
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	if len(launcher.killCalls) != 0 {
		t.Fatalf("kill calls = %v, want none", launcher.killCalls)
	}
	attached, err := ticket.ListAttachedAgents(rail, db)
	if err != nil {
		t.Fatalf("ListAttachedAgents: %v", err)
	}
	if len(attached) != 1 {
		t.Fatalf("attached agents = %+v, want one shared", attached)
	}
	spawn := attached[0]
	if !slices.Equal(spawn.TicketIds, []string{first.RecordId, second.RecordId}) {
		t.Fatalf("ticketIds = %v, want batch order", spawn.TicketIds)
	}
	if spawn.Agent != AgentOpencode || spawn.SessionId != res.SessionId || spawn.TmuxSession != "dev" ||
		spawn.TmuxWindowId != "@7" || spawn.TmuxWindowName != res.WindowName {
		t.Fatalf("agent spawn = %+v, want result fields and window @7", spawn.AgentSpawn)
	}
	for _, id := range []string{first.RecordId, second.RecordId} {
		entry := listTicketEntry(t, rail, db, id)
		if entry.AgentAttachment == nil {
			t.Fatalf("ticket %s agentAttachment = nil, want attachment", id)
		}
		if entry.AgentAttachment.Agent != AgentOpencode || entry.AgentAttachment.TmuxSession != "dev" || entry.AgentAttachment.TmuxWindow != res.WindowName {
			t.Fatalf("ticket %s agentAttachment = %+v", id, entry.AgentAttachment)
		}
	}
}

func TestSpawnRejectsTicketWithAgentAttachment(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "First")

	firstRes := spawnFixture(t, rail, db, launcher, tk.RecordId)
	launcher.newWindowID = "@8"
	_, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher)
	if spawnErrorCode(err) != ErrCodeAgentAttached {
		t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentAttached)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want no new window for attached ticket", len(launcher.windows))
	}
	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment == nil || entry.AgentAttachment.TmuxWindow != firstRes.WindowName {
		t.Fatalf("attachment = %+v, want unchanged first spawn window", entry.AgentAttachment)
	}
}

func TestSpawnAllowsTicketAfterAttachmentCleared(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "First")

	spawnFixture(t, rail, db, launcher, tk.RecordId)
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("transition to followed: %v", err)
	}
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("transition to ready: %v", err)
	}
	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment != nil {
		t.Fatalf("attachment after clear = %+v, want nil", entry.AgentAttachment)
	}
	launcher.newWindowID = "@8"
	if _, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher); err != nil {
		t.Fatalf("Spawn after attachment cleared: %v", err)
	}
	if len(launcher.windows) != 2 {
		t.Fatalf("windows = %d, want 2 after respawn", len(launcher.windows))
	}
}

func TestSpawnKillsNewWindowWhenAttachmentPersistenceFails(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "First")
	launcher.newWindowID = "@11"
	launcher.killErr = errors.New("kill failed")
	launcher.onNewWindow = func() {
		if err := db.Exec("DROP TABLE " + ticket.TableAgentSpawn).Error; err != nil {
			t.Errorf("drop agent_spawn: %v", err)
		}
	}

	_, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher)
	if spawnErrorCode(err) != ErrCodeFailed {
		t.Fatalf("Spawn err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
	}
	if !slices.Equal(launcher.killCalls, []string{"@11"}) {
		t.Fatalf("kill calls = %v, want [@11] best-effort rollback of new window", launcher.killCalls)
	}
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("restore schema after failure: %v", err)
	}
	entry := listTicketEntry(t, rail, db, tk.RecordId)
	if entry.AgentAttachment != nil {
		t.Fatalf("attachment = %+v after persistence failure, want nil", entry.AgentAttachment)
	}
}

func TestCheckerReconcilesCachedRunningStateWithOneBatchedQuery(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	first := createSpawnFixtureTicket(t, rail, db, "First")
	second := createSpawnFixtureTicket(t, rail, db, "Second")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{first.RecordId, second.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	attached, err := ticket.ListAttachedAgents(rail, db)
	if err != nil || len(attached) != 1 {
		t.Fatalf("attached = %+v, err %v", attached, err)
	}
	spawnId := attached[0].RecordId
	launcher.agentWindows = []AgentWindow{
		{Session: "dev", WindowId: "@1", WindowName: "window"},
		{Session: "dev", WindowId: "@2", WindowName: "other"},
	}
	checker := NewChecker()
	events, unsubscribe := ticket.SubscribeAgentAttachmentStateChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !checker.Running(spawnId) {
		t.Fatal("running = false, want true for live window")
	}
	if launcher.listWindowsCalls != 1 {
		t.Fatalf("list windows calls = %d, want one batched query", launcher.listWindowsCalls)
	}
	select {
	case ids := <-events:
		if !slices.Equal(ids, []string{first.RecordId, second.RecordId}) {
			t.Fatalf("event ticketIds = %v, want both linked tickets", ids)
		}
	case <-time.After(time.Second):
		t.Fatal("no change event when running became true")
	}

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check repeat: %v", err)
	}
	select {
	case ids := <-events:
		t.Fatalf("unexpected change event with unchanged state: %v", ids)
	case <-time.After(50 * time.Millisecond):
	}

	launcher.agentWindows = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check after window disappears: %v", err)
	}
	if checker.Running(spawnId) {
		t.Fatal("running = true after window disappeared, want false")
	}
	select {
	case ids := <-events:
		if !slices.Equal(ids, []string{first.RecordId, second.RecordId}) {
			t.Fatalf("event ticketIds = %v, want both linked tickets", ids)
		}
	case <-time.After(time.Second):
		t.Fatal("no change event when running became false")
	}
}

func TestCheckerFlipsOnDeadPaneAndToleratesTmuxFailure(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "First")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	attached, _ := ticket.ListAttachedAgents(rail, db)
	spawnId := attached[0].RecordId
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check live: %v", err)
	}
	if !checker.Running(spawnId) {
		t.Fatal("running = false for live window")
	}

	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window", Dead: true}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check dead pane: %v", err)
	}
	if checker.Running(spawnId) {
		t.Fatal("running = true for dead pane, want false")
	}

	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check live again: %v", err)
	}
	if !checker.Running(spawnId) {
		t.Fatal("running = false after live again")
	}
	launcher.listWindowsErr = errors.New("tmux unavailable")
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check tmux failure: %v", err)
	}
	if checker.Running(spawnId) {
		t.Fatal("running = true after tmux failure, want Not Running")
	}
}

func TestCheckerSkipsTmuxWhenNoAttachmentsExist(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if launcher.listWindowsCalls != 0 {
		t.Fatalf("list windows calls = %d, want 0 when no attachments exist", launcher.listWindowsCalls)
	}
}

func TestCheckerStartupCheckRunsImmediatelyAndIntervalIsThreeSeconds(t *testing.T) {
	if CheckInterval != 3*time.Second {
		t.Fatalf("CheckInterval = %v, want 3s", CheckInterval)
	}
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "First")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	attached, _ := ticket.ListAttachedAgents(rail, db)
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
	checker := NewChecker()
	stop := checker.Start(rail, db, launcher)
	t.Cleanup(stop)
	if !checker.Running(attached[0].RecordId) {
		t.Fatal("running = false immediately after Start, want startup check applied")
	}
}

func TestCheckerStateChangeDoesNotSelfTriggerExtraCheck(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "First")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
	launcher.listWindowsCh = make(chan struct{}, 8)
	checker := NewChecker()
	stop := checker.Start(rail, db, launcher)
	t.Cleanup(stop)

	select {
	case <-launcher.listWindowsCh:
	case <-time.After(time.Second):
		t.Fatal("startup check did not list tmux windows")
	}
	select {
	case <-launcher.listWindowsCh:
		t.Fatal("running-state change triggered an extra checker run")
	case <-time.After(500 * time.Millisecond):
	}

	second := createSpawnFixtureTicket(t, rail, db, "Second")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{second.RecordId}, Agent: AgentOpencode, SessionId: "ses_2",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record second attachment: %v", err)
	}
	select {
	case <-launcher.listWindowsCh:
	case <-time.After(time.Second):
		t.Fatal("attachment lifecycle change did not trigger a checker run")
	}
}

func TestShowAgentSelectsWindowOrOpensTerminal(t *testing.T) {
	setup := func(t *testing.T) (miso.Rail, *gorm.DB, *fakeTmuxLauncher, *fakeTerminalLauncher, *Checker, ticket.Entry, ticket.AgentSpawn) {
		t.Helper()
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		tk := createSpawnFixtureTicket(t, rail, db, "First")
		if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
			TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
			TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
		}); err != nil {
			t.Fatalf("record attachment: %v", err)
		}
		attached, _ := ticket.ListAttachedAgents(rail, db)
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
		checker := NewChecker()
		if err := checker.Check(rail, db, launcher); err != nil {
			t.Fatalf("Check: %v", err)
		}
		return rail, db, launcher, terminal, checker, tk, attached[0].AgentSpawn
	}

	t.Run("tmux client attached", func(t *testing.T) {
		rail, db, launcher, terminal, checker, tk, _ := setup(t)
		launcher.clients = []string{"/dev/ttys001"}
		res, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
		if err != nil {
			t.Fatalf("ShowAgent: %v", err)
		}
		if res.Action != ActionTmux {
			t.Fatalf("action = %q, want %q", res.Action, ActionTmux)
		}
		wantSelect := []string{"/fake/bin/tmux", "dev", "@1"}
		if !slices.Equal(launcher.selectCalls, wantSelect) {
			t.Fatalf("select calls = %v, want %v", launcher.selectCalls, wantSelect)
		}
		wantSwitch := []string{"/fake/bin/tmux", "/dev/ttys001", "dev"}
		if !slices.Equal(launcher.switchCalls, wantSwitch) {
			t.Fatalf("switch calls = %v, want %v", launcher.switchCalls, wantSwitch)
		}
		if len(terminal.calls) != 0 {
			t.Fatalf("terminal calls = %v, want none", terminal.calls)
		}
		wantActivate := []string{"/dev/ttys001"}
		if !slices.Equal(terminal.activateCalls, wantActivate) {
			t.Fatalf("activate calls = %v, want %v", terminal.activateCalls, wantActivate)
		}
	})

	t.Run("no client attached opens Terminal", func(t *testing.T) {
		rail, db, launcher, terminal, checker, tk, _ := setup(t)
		launcher.clients = nil
		res, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
		if err != nil {
			t.Fatalf("ShowAgent: %v", err)
		}
		if res.Action != ActionTerminal {
			t.Fatalf("action = %q, want %q", res.Action, ActionTerminal)
		}
		wantOpen := []string{"/fake/bin/tmux", "dev", "@1"}
		if !slices.Equal(terminal.calls, wantOpen) {
			t.Fatalf("terminal calls = %v, want %v", terminal.calls, wantOpen)
		}
		if len(launcher.selectCalls) != 0 {
			t.Fatalf("select calls = %v, want none", launcher.selectCalls)
		}
		if len(launcher.switchCalls) != 0 {
			t.Fatalf("switch calls = %v, want none", launcher.switchCalls)
		}
		if len(terminal.activateCalls) != 0 {
			t.Fatalf("activate calls = %v, want none", terminal.activateCalls)
		}
	})
}

func TestShowAgentSwitchesClientsAttachedElsewhereToTargetSession(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "First")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
	launcher.clients = []string{"/dev/ttys001", "/dev/ttys002"}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}

	res, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
	if err != nil {
		t.Fatalf("ShowAgent: %v", err)
	}
	if res.Action != ActionTmux {
		t.Fatalf("action = %q, want %q", res.Action, ActionTmux)
	}
	wantSelect := []string{"/fake/bin/tmux", "dev", "@1"}
	if !slices.Equal(launcher.selectCalls, wantSelect) {
		t.Fatalf("select calls = %v, want %v", launcher.selectCalls, wantSelect)
	}
	wantSwitch := []string{
		"/fake/bin/tmux", "/dev/ttys001", "dev",
		"/fake/bin/tmux", "/dev/ttys002", "dev",
	}
	if !slices.Equal(launcher.switchCalls, wantSwitch) {
		t.Fatalf("switch calls = %v, want %v", launcher.switchCalls, wantSwitch)
	}
	wantOps := []string{"select:dev:@1", "switch:/dev/ttys001:dev", "switch:/dev/ttys002:dev"}
	if !slices.Equal(launcher.ops, wantOps) {
		t.Fatalf("operations = %v, want %v", launcher.ops, wantOps)
	}
	if len(terminal.calls) != 0 {
		t.Fatalf("terminal calls = %v, want none", terminal.calls)
	}
	wantActivate := []string{"/dev/ttys001", "/dev/ttys002"}
	if !slices.Equal(terminal.activateCalls, wantActivate) {
		t.Fatalf("activate calls = %v, want %v", terminal.activateCalls, wantActivate)
	}
}

func TestShowAgentErrorsAndMissingWindowFlipsCache(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "First")

	if _, err := ShowAgent(rail, db, "  ", launcher, terminal, NewChecker()); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank id err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	if _, err := ShowAgent(rail, db, "nosuch", launcher, terminal, NewChecker()); spawnErrorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("unknown id err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeTicketNotFound)
	}
	if _, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, NewChecker()); spawnErrorCode(err) != ErrCodeAgentNotAttached {
		t.Fatalf("not attached err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotAttached)
	}

	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	attached, _ := ticket.ListAttachedAgents(rail, db)
	spawnId := attached[0].RecordId
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if _, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker); err != nil {
		t.Fatalf("ShowAgent live: %v", err)
	}
	before := listTicketEntry(t, rail, db, tk.RecordId)

	events, unsubscribe := ticket.SubscribeAgentAttachmentStateChanges()
	t.Cleanup(unsubscribe)
	launcher.agentWindows = nil
	_, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
	if spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("missing window err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	if checker.Running(spawnId) {
		t.Fatal("cache running = true after Show Agent found missing window")
	}
	select {
	case ids := <-events:
		if !slices.Equal(ids, []string{tk.RecordId}) {
			t.Fatalf("event ticketIds = %v, want [%s]", ids, tk.RecordId)
		}
	case <-time.After(time.Second):
		t.Fatal("no agent-attachments-changed event on missing window")
	}
	after := listTicketEntry(t, rail, db, tk.RecordId)
	if after.Status != before.Status || after.UpdatedAt.Compare(before.UpdatedAt) != 0 {
		t.Fatalf("Show Agent changed ticket: before %+v, after %+v", before, after)
	}

	if _, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("not running err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
}

func TestShowAgentCommandFailuresReturnShowFailed(t *testing.T) {
	liveSetup := func(t *testing.T) (miso.Rail, *gorm.DB, *fakeTmuxLauncher, *fakeTerminalLauncher, *Checker, ticket.Entry) {
		t.Helper()
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		tk := createSpawnFixtureTicket(t, rail, db, "First")
		if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
			TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
			TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "window",
		}); err != nil {
			t.Fatalf("record attachment: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "window"}}
		checker := NewChecker()
		if err := checker.Check(rail, db, launcher); err != nil {
			t.Fatalf("Check: %v", err)
		}
		return rail, db, launcher, terminal, checker, tk
	}

	cases := []struct {
		name  string
		setup func(*fakeTmuxLauncher, *fakeTerminalLauncher)
	}{
		{"tmux unavailable", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) { l.resolveTmuxErr = errors.New("no tmux") }},
		{"list windows failure", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) { l.listWindowsErr = errors.New("tmux failed") }},
		{"clients failure", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) { l.clientsErr = errors.New("clients failed") }},
		{"select failure", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) {
			l.clients = []string{"/dev/ttys001"}
			l.selectErr = errors.New("select failed")
		}},
		{"switch failure", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) {
			l.clients = []string{"/dev/ttys001"}
			l.switchErr = errors.New("switch failed")
		}},
		{"activate failure", func(l *fakeTmuxLauncher, t *fakeTerminalLauncher) {
			l.clients = []string{"/dev/ttys001"}
			t.activateErr = errors.New("activate failed")
		}},
		{"terminal failure", func(l *fakeTmuxLauncher, t *fakeTerminalLauncher) {
			l.clients = nil
			t.openErr = errors.New("open failed")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, terminal, checker, tk := liveSetup(t)
			c.setup(launcher, terminal)
			_, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
			if spawnErrorCode(err) != ErrCodeAgentShowFailed {
				t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
			}
		})
	}
}
