// Seam: Spawn domain service — remark fallback Agent Attachment resolution, projection and Show
// Agent orchestration against temporary SQLite with fake tmux, process and terminal launchers.
package spawn

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func createRemarkAgentTicket(t *testing.T, rail miso.Rail, db *gorm.DB, title, remark string) ticket.Entry {
	t.Helper()
	ready := createSpawnFixtureTicket(t, rail, db, title)
	followed, err := ticket.Transition(rail, db, ready.RecordId, ticket.StatusFollowed, remark)
	if err != nil {
		t.Fatalf("transition to followed: %v", err)
	}
	return followed
}

func expectAttachmentStateEvent(t *testing.T, events <-chan []string, wantIds []string) {
	t.Helper()
	select {
	case ids := <-events:
		if !slices.Equal(ids, wantIds) {
			t.Fatalf("state event ticketIds = %v, want %v", ids, wantIds)
		}
	case <-time.After(time.Second):
		t.Fatalf("no agent attachment state event for %v", wantIds)
	}
}

func expectNoAttachmentStateEvent(t *testing.T, events <-chan []string) {
	t.Helper()
	select {
	case ids := <-events:
		t.Fatalf("unexpected state event %v", ids)
	case <-time.After(50 * time.Millisecond):
	}
}

func findEntryById(entries []ticket.Entry, id string) *ticket.Entry {
	for i := range entries {
		if entries[i].RecordId == id {
			return &entries[i]
		}
	}
	return nil
}

func TestCheckerTracksRemarkAttachmentLifecycleAndEmitsStateEvents(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createRemarkAgentTicket(t, rail, db, "Remark", "session=ses_alpha")
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "remark-win",
		Panes: []AgentPane{{Pid: 500, Tty: "/dev/ttys009"}},
	}}
	launcher.processes = []AgentProcess{{
		Pid: 600, Ppid: 500, Tty: "ttys009", Args: "opencode --session ses_alpha --prompt hi",
	}}
	checker := NewChecker()
	events, unsubscribe := ticket.SubscribeAgentAttachmentStateChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	state, ok := checker.remarkSession("ses_alpha")
	if !ok {
		t.Fatal("remark state missing after check")
	}
	if !state.Running || state.TmuxSession != "dev" || state.TmuxWindowId != "@9" ||
		state.TmuxWindowName != "remark-win" || state.Tty != "ttys009" ||
		!slices.Equal(state.TicketIds, []string{tk.RecordId}) {
		t.Fatalf("remark state = %+v, want running tmux dev/@9 through pane tty", state)
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check repeat: %v", err)
	}
	expectNoAttachmentStateEvent(t, events)

	launcher.processes = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check process stopped: %v", err)
	}
	state, ok = checker.remarkSession("ses_alpha")
	if !ok || state.Running {
		t.Fatalf("state after process stopped = %+v (ok %v), want present running false", state, ok)
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})

	launcher.processes = []AgentProcess{{
		Pid: 600, Ppid: 500, Tty: "ttys009", Args: "opencode --session ses_alpha --prompt hi",
	}}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "remark-win",
		Panes: []AgentPane{{Pid: 500, Tty: "/dev/ttys009"}},
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check process restarted: %v", err)
	}
	if state, _ = checker.remarkSession("ses_alpha"); !state.Running {
		t.Fatal("running = false after process restarted, want true")
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})

	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "remark-win", Dead: true,
		Panes: []AgentPane{{Pid: 500, Tty: "/dev/ttys009"}},
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check dead pane: %v", err)
	}
	if state, _ = checker.remarkSession("ses_alpha"); state.Running {
		t.Fatal("running = true for dead pane, want false")
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})

	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "remark-win",
		Panes: []AgentPane{{Pid: 500, Tty: "/dev/ttys009"}},
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check live again: %v", err)
	}
	if state, _ = checker.remarkSession("ses_alpha"); !state.Running {
		t.Fatal("running = false after live window again")
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})

	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("transition to ready: %v", err)
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check after leaving followed: %v", err)
	}
	if _, ok := checker.remarkSession("ses_alpha"); ok {
		t.Fatal("remark state still present after ticket left followed")
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})
}

func TestCheckerEmitsRemarkAttachmentPresenceWhenProcessNotRunning(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createRemarkAgentTicket(t, rail, db, "Remark", "session=ses_idle")
	checker := NewChecker()
	events, unsubscribe := ticket.SubscribeAgentAttachmentStateChanges()
	t.Cleanup(unsubscribe)

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	state, ok := checker.remarkSession("ses_idle")
	if !ok || state.Running {
		t.Fatalf("remark state = %+v (ok %v), want present running false", state, ok)
	}
	if !slices.Equal(state.TicketIds, []string{tk.RecordId}) {
		t.Fatalf("ticketIds = %v, want [%s]", state.TicketIds, tk.RecordId)
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check repeat: %v", err)
	}
	expectNoAttachmentStateEvent(t, events)
}

func TestCheckerBatchesStoredAndRemarkTmuxQuery(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	stored := createSpawnFixtureTicket(t, rail, db, "Stored")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{stored.RecordId}, Agent: AgentOpencode, SessionId: "ses_stored",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "stored-win",
	}); err != nil {
		t.Fatalf("record stored attachment: %v", err)
	}
	remarkTk := createRemarkAgentTicket(t, rail, db, "Remark", "session=ses_remark")
	launcher.agentWindows = []AgentWindow{
		{Session: "dev", WindowId: "@1", WindowName: "stored-win"},
		{
			Session: "dev", WindowId: "@2", WindowName: "remark-win",
			Panes: []AgentPane{{Pid: 700, Tty: "ttys012"}},
		},
	}
	launcher.processes = []AgentProcess{{
		Pid: 701, Ppid: 700, Tty: "/dev/ttys012", Args: "opencode --session ses_remark",
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if launcher.listWindowsCalls != 1 {
		t.Fatalf("list windows calls = %d, want one batched query", launcher.listWindowsCalls)
	}
	state, ok := checker.remarkSession("ses_remark")
	if !ok || !state.Running || state.TmuxSession != "dev" || state.TmuxWindowId != "@2" {
		t.Fatalf("remark state = %+v (ok %v), want live @2", state, ok)
	}
	if !slices.Equal(state.TicketIds, []string{remarkTk.RecordId}) {
		t.Fatalf("remark ticketIds = %v, want [%s]", state.TicketIds, remarkTk.RecordId)
	}
	attached, err := ticket.ListAttachedAgents(rail, db)
	if err != nil || len(attached) != 1 {
		t.Fatalf("attached = %+v, err %v", attached, err)
	}
	if !checker.Running(attached[0].RecordId) {
		t.Fatal("stored attachment running = false, want true")
	}
}

func TestCheckerRemarkProcessOutsideTmuxKeepsRunningAndTty(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createRemarkAgentTicket(t, rail, db, "Outside", "session=ses_outside")
	launcher.processes = []AgentProcess{{
		Pid: 800, Ppid: 1, Tty: "ttys010", Args: "/opt/bin/opencode --session ses_outside --prompt x",
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	state, ok := checker.remarkSession("ses_outside")
	if !ok || !state.Running || state.Tty != "ttys010" || state.TmuxSession != "" || state.TmuxWindowId != "" {
		t.Fatalf("state = %+v (ok %v), want running with tty and empty tmux fields", state, ok)
	}
	list, err := ListTickets(rail, db, ticket.ListParam{}, false, checker)
	if err != nil {
		t.Fatalf("ListTickets: %v", err)
	}
	entry := findEntryById(list.Tickets, tk.RecordId)
	if entry == nil || entry.AgentAttachment == nil {
		t.Fatalf("entry = %+v, want fallback attachment", entry)
	}
	if entry.AgentAttachment.Agent != AgentOpencode || !entry.AgentAttachment.Running ||
		entry.AgentAttachment.TmuxSession != "" || entry.AgentAttachment.TmuxWindow != "" {
		t.Fatalf("attachment = %+v, want opencode running with empty tmux fields", entry.AgentAttachment)
	}
}

func TestListTicketsAndGetAgentAttachmentProjectRemarkFallback(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createRemarkAgentTicket(t, rail, db, "Remark", "session=ses_fallback")
	checker := NewChecker()

	list, err := ListTickets(rail, db, ticket.ListParam{}, false, checker)
	if err != nil {
		t.Fatalf("ListTickets without checker state: %v", err)
	}
	entry := findEntryById(list.Tickets, tk.RecordId)
	if entry == nil || entry.AgentAttachment == nil {
		t.Fatalf("entry = %+v, want fallback attachment before checker state", entry)
	}
	if entry.AgentAttachment.Agent != AgentOpencode || entry.AgentAttachment.Running ||
		entry.AgentAttachment.TmuxSession != "" || entry.AgentAttachment.TmuxWindow != "" {
		t.Fatalf("attachment before checker = %+v, want opencode running false", entry.AgentAttachment)
	}
	att, err := GetAgentAttachment(rail, db, tk.RecordId, checker)
	if err != nil {
		t.Fatalf("GetAgentAttachment without checker state: %v", err)
	}
	if att == nil || att.Agent != AgentOpencode || att.Running {
		t.Fatalf("attachment response = %+v, want opencode running false", att)
	}

	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@5", WindowName: "fallback-win",
		Panes: []AgentPane{{Pid: 900, Tty: "/dev/ttys020"}},
	}}
	launcher.processes = []AgentProcess{{
		Pid: 901, Ppid: 900, Tty: "ttys020", Args: "opencode --session ses_fallback",
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	list, err = ListTickets(rail, db, ticket.ListParam{}, false, checker)
	if err != nil {
		t.Fatalf("ListTickets live: %v", err)
	}
	entry = findEntryById(list.Tickets, tk.RecordId)
	if entry == nil || entry.AgentAttachment == nil {
		t.Fatalf("entry = %+v, want fallback attachment", entry)
	}
	if entry.AgentAttachment.Agent != AgentOpencode || !entry.AgentAttachment.Running ||
		entry.AgentAttachment.TmuxSession != "dev" || entry.AgentAttachment.TmuxWindow != "fallback-win" {
		t.Fatalf("attachment live = %+v, want running dev/fallback-win", entry.AgentAttachment)
	}
	att, err = GetAgentAttachment(rail, db, tk.RecordId, checker)
	if err != nil {
		t.Fatalf("GetAgentAttachment live: %v", err)
	}
	if att == nil || !att.Running || att.TmuxSession != "dev" || att.TmuxWindow != "fallback-win" {
		t.Fatalf("attachment response live = %+v, want running dev/fallback-win", att)
	}

	old := createSpawnFixtureTicket(t, rail, db, "Old remark")
	if _, err := ticket.Transition(rail, db, old.RecordId, ticket.StatusFollowed, "session=ses_old"); err != nil {
		t.Fatalf("transition followed: %v", err)
	}
	if _, err := ticket.Transition(rail, db, old.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("transition ready: %v", err)
	}
	list, err = ListTickets(rail, db, ticket.ListParam{}, false, checker)
	if err != nil {
		t.Fatalf("ListTickets old remark: %v", err)
	}
	if entry = findEntryById(list.Tickets, old.RecordId); entry == nil || entry.AgentAttachment != nil {
		t.Fatalf("ready ticket with old remark attachment = %+v, want nil", entry)
	}
	if att, err = GetAgentAttachment(rail, db, old.RecordId, checker); err != nil || att != nil {
		t.Fatalf("ready ticket attachment = %+v, %v; want nil", att, err)
	}

	if _, err := ticket.Delete(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Delete followed remark ticket: %v", err)
	}
	deleted, err := ListTickets(rail, db, ticket.ListParam{}, true, checker)
	if err != nil {
		t.Fatalf("ListTickets deleted: %v", err)
	}
	if entry = findEntryById(deleted.Tickets, tk.RecordId); entry == nil || entry.AgentAttachment != nil {
		t.Fatalf("deleted ticket attachment = %+v, want nil", entry)
	}
	if att, err = GetAgentAttachment(rail, db, tk.RecordId, checker); err != nil || att != nil {
		t.Fatalf("deleted ticket attachment response = %+v, %v; want nil", att, err)
	}

	if _, err := GetAgentAttachment(rail, db, "nosuch", checker); spawnErrorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("unknown id err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeTicketNotFound)
	}
}

func TestListTicketsPrefersStoredAgentAttachmentOverRemarkFallback(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Stored wins")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_stored",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "stored-win",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session=ses_remark_same"); err != nil {
		t.Fatalf("transition followed: %v", err)
	}
	launcher.agentWindows = []AgentWindow{
		{Session: "dev", WindowId: "@1", WindowName: "stored-win"},
		{
			Session: "dev", WindowId: "@2", WindowName: "remark-win",
			Panes: []AgentPane{{Pid: 950, Tty: "ttys030"}},
		},
	}
	launcher.processes = []AgentProcess{{
		Pid: 951, Ppid: 950, Tty: "ttys030", Args: "opencode --session ses_remark_same",
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	list, err := ListTickets(rail, db, ticket.ListParam{}, false, checker)
	if err != nil {
		t.Fatalf("ListTickets: %v", err)
	}
	entry := findEntryById(list.Tickets, tk.RecordId)
	if entry == nil || entry.AgentAttachment == nil {
		t.Fatalf("entry = %+v, want stored attachment", entry)
	}
	if entry.AgentAttachment.TmuxWindow != "stored-win" || entry.AgentAttachment.TmuxSession != "dev" || !entry.AgentAttachment.Running {
		t.Fatalf("attachment = %+v, want stored-window from stored spawn", entry.AgentAttachment)
	}
	if _, ok := checker.remarkSession("ses_remark_same"); ok {
		t.Fatal("remark state exists for ticket with stored Agent Attachment, want excluded")
	}
}

func TestShowAgentFallbackUsesTmuxWindowOrProcessTty(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	tk := createRemarkAgentTicket(t, rail, db, "Show", "session=ses_show")
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "show-win",
		Panes: []AgentPane{{Pid: 1000, Tty: "/dev/ttys009"}},
	}}
	launcher.processes = []AgentProcess{{
		Pid: 1001, Ppid: 1000, Tty: "ttys009", Args: "opencode --session ses_show --prompt x",
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	launcher.clients = []string{"/dev/ttys001"}
	res, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
	if err != nil {
		t.Fatalf("ShowAgent tmux: %v", err)
	}
	if res.Action != ActionTmux {
		t.Fatalf("action = %q, want %q", res.Action, ActionTmux)
	}
	if !slices.Equal(launcher.selectCalls, []string{"/fake/bin/tmux", "dev", "@9"}) {
		t.Fatalf("select calls = %v, want fallback tmux window", launcher.selectCalls)
	}
	if !slices.Equal(launcher.switchCalls, []string{"/fake/bin/tmux", "/dev/ttys001", "dev"}) {
		t.Fatalf("switch calls = %v, want fallback tmux session", launcher.switchCalls)
	}
	if !slices.Equal(terminal.activateCalls, []string{"/dev/ttys001"}) {
		t.Fatalf("activate calls = %v, want client activation", terminal.activateCalls)
	}

	launcher.clients = nil
	launcher.selectCalls = nil
	launcher.switchCalls = nil
	terminal.activateCalls = nil
	terminal.calls = nil
	res, err = ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
	if err != nil {
		t.Fatalf("ShowAgent no client: %v", err)
	}
	if res.Action != ActionTerminal {
		t.Fatalf("action = %q, want %q", res.Action, ActionTerminal)
	}
	if !slices.Equal(terminal.calls, []string{"/fake/bin/tmux", "dev", "@9"}) {
		t.Fatalf("terminal calls = %v, want fallback tmux target", terminal.calls)
	}

	outside := createRemarkAgentTicket(t, rail, db, "Outside", "session=ses_outside_show")
	launcher.agentWindows = nil
	launcher.processes = []AgentProcess{{
		Pid: 1100, Ppid: 1, Tty: "ttys010", Args: "opencode --session ses_outside_show",
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check outside: %v", err)
	}
	terminal.activateCalls = nil
	terminal.calls = nil
	res, err = ShowAgent(rail, db, outside.RecordId, launcher, terminal, checker)
	if err != nil {
		t.Fatalf("ShowAgent tty: %v", err)
	}
	if res.Action != ActionTerminal {
		t.Fatalf("tty action = %q, want success action %q", res.Action, ActionTerminal)
	}
	if !slices.Equal(terminal.activateCalls, []string{"ttys010"}) {
		t.Fatalf("activate calls = %v, want process tty", terminal.activateCalls)
	}
	if len(terminal.calls) != 0 {
		t.Fatalf("terminal open calls = %v, want none for tty activation", terminal.calls)
	}
}

func TestShowAgentFallbackNotRunningAndMissingWindowFlipsRemarkState(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	tk := createRemarkAgentTicket(t, rail, db, "Show", "session=ses_show")
	checker := NewChecker()

	if _, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("not running err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}

	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "show-win",
		Panes: []AgentPane{{Pid: 1200, Tty: "ttys040"}},
	}}
	launcher.processes = []AgentProcess{{
		Pid: 1201, Ppid: 1200, Tty: "ttys040", Args: "opencode --session ses_show",
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check: %v", err)
	}
	events, unsubscribe := ticket.SubscribeAgentAttachmentStateChanges()
	t.Cleanup(unsubscribe)
	launcher.agentWindows = nil
	_, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
	if spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("missing window err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
	state, ok := checker.remarkSession("ses_show")
	if !ok || state.Running {
		t.Fatalf("remark state = %+v (ok %v), want present running false after missing window", state, ok)
	}
	expectAttachmentStateEvent(t, events, []string{tk.RecordId})
	if _, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker); spawnErrorCode(err) != ErrCodeAgentNotRunning {
		t.Fatalf("cached stopped err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
	}
}

func TestShowAgentFallbackErrors(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*fakeTmuxLauncher, *fakeTerminalLauncher)
		tmux  bool
	}{
		{"tmux unavailable", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) { l.resolveTmuxErr = errors.New("no tmux") }, true},
		{"list windows failure", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) { l.listWindowsErr = errors.New("tmux failed") }, true},
		{"select failure", func(l *fakeTmuxLauncher, _ *fakeTerminalLauncher) {
			l.clients = []string{"/dev/ttys001"}
			l.selectErr = errors.New("select failed")
		}, true},
		{"open terminal failure", func(l *fakeTmuxLauncher, t *fakeTerminalLauncher) {
			l.clients = nil
			t.openErr = errors.New("open failed")
		}, true},
		{"tty activation failure", func(_ *fakeTmuxLauncher, t *fakeTerminalLauncher) {
			t.activateErr = errors.New("activate failed")
		}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, terminal := newAgentSpawnFixture(t)
			var tk ticket.Entry
			if c.tmux {
				tk = createRemarkAgentTicket(t, rail, db, "Show", "session=ses_error")
				launcher.agentWindows = []AgentWindow{{
					Session: "dev", WindowId: "@9", WindowName: "show-win",
					Panes: []AgentPane{{Pid: 1300, Tty: "ttys050"}},
				}}
				launcher.processes = []AgentProcess{{
					Pid: 1301, Ppid: 1300, Tty: "ttys050", Args: "opencode --session ses_error",
				}}
			} else {
				tk = createRemarkAgentTicket(t, rail, db, "Show", "session=ses_error")
				launcher.processes = []AgentProcess{{
					Pid: 1302, Ppid: 1, Tty: "ttys051", Args: "opencode --session ses_error",
				}}
			}
			checker := NewChecker()
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("Check: %v", err)
			}
			c.setup(launcher, terminal)
			_, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker)
			if spawnErrorCode(err) != ErrCodeAgentShowFailed {
				t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
			}
		})
	}

	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	tk := createRemarkAgentTicket(t, rail, db, "No tty", "session=ses_no_tty")
	launcher.processes = []AgentProcess{{
		Pid: 1400, Ppid: 1, Tty: "", Args: "opencode --session ses_no_tty",
	}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("Check empty tty: %v", err)
	}
	if _, err := ShowAgent(rail, db, tk.RecordId, launcher, terminal, checker); spawnErrorCode(err) != ErrCodeAgentShowFailed {
		t.Fatalf("empty tty err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
	}
}

func TestSpawnAllowsReadyTicketWithOldFollowedRemarkSession(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Old session")
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session=ses_old_session"); err != nil {
		t.Fatalf("transition followed: %v", err)
	}
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("transition ready: %v", err)
	}
	if _, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher); err != nil {
		t.Fatalf("Spawn ready ticket with old remark session: %v", err)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
}
