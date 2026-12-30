// Seam: Spawn domain service — Show Agent Chat tmux window orchestration against temporary SQLite
// with fake tmux launcher and fake terminal launcher.
package spawn

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestShowAgentChatFocusesHomeAttachedLiveWindowWithClients(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	sessionId := "ses_show_home_live"
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId:      sessionId,
		Agent:          AgentOpencode,
		Home:           "ticketbox",
		TmuxSession:    "dev",
		TmuxWindowId:   "@7",
		TmuxWindowName: "ticketbox-live",
	}); err != nil {
		t.Fatalf("create home Agent Chat: %v", err)
	}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
	launcher.clients = []string{"/dev/ttys001"}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	res, err := ShowAgentChat(rail, db, "  "+sessionId+"  ", launcher, terminal, checker)
	if err != nil {
		t.Fatalf("ShowAgentChat: %v", err)
	}
	if res.Action != ActionTmux {
		t.Fatalf("action = %q, want %q", res.Action, ActionTmux)
	}
	wantSelect := []string{"/fake/bin/tmux", "dev", "@7"}
	if !slices.Equal(launcher.selectCalls, wantSelect) {
		t.Fatalf("select calls = %v, want %v", launcher.selectCalls, wantSelect)
	}
	wantSwitch := []string{"/fake/bin/tmux", "/dev/ttys001", "dev"}
	if !slices.Equal(launcher.switchCalls, wantSwitch) {
		t.Fatalf("switch calls = %v, want %v", launcher.switchCalls, wantSwitch)
	}
	if !slices.Equal(terminal.activateCalls, []string{"/dev/ttys001"}) {
		t.Fatalf("activate calls = %v, want [/dev/ttys001]", terminal.activateCalls)
	}
	if len(terminal.calls) != 0 {
		t.Fatalf("terminal calls = %v, want none", terminal.calls)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
}

func TestShowAgentChatFocusesTicketLinkedChatWithoutMutatingTicketOrWindows(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Show linked")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	if _, err := ticket.ObserveAgentChatSession(rail, db, res.SessionId); err != nil {
		t.Fatalf("observe Agent Chat: %v", err)
	}
	launcher.windows = nil
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
	launcher.clients = []string{"/dev/ttys001", "/dev/ttys002"}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	rowBefore, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow before = %+v found=%v err=%v", rowBefore, found, err)
	}
	spawnsBefore := agentSpawnRows(t, db)
	ticketBefore := listTicketEntry(t, rail, db, tk.RecordId)
	linkBefore, err := ticket.FindAgentChatSessionId(rail, db, tk.RecordId)
	if err != nil || linkBefore != res.SessionId {
		t.Fatalf("FindAgentChatSessionId before = %q err=%v, want %q", linkBefore, err, res.SessionId)
	}

	resShow, err := ShowAgentChat(rail, db, res.SessionId, launcher, terminal, checker)
	if err != nil {
		t.Fatalf("ShowAgentChat: %v", err)
	}
	if resShow.Action != ActionTmux {
		t.Fatalf("action = %q, want %q", resShow.Action, ActionTmux)
	}
	wantSelect := []string{"/fake/bin/tmux", "dev", "@7"}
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
	wantActivate := []string{"/dev/ttys001", "/dev/ttys002"}
	if !slices.Equal(terminal.activateCalls, wantActivate) {
		t.Fatalf("activate calls = %v, want %v", terminal.activateCalls, wantActivate)
	}
	if len(terminal.calls) != 0 {
		t.Fatalf("terminal calls = %v, want none", terminal.calls)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
	rowAfter, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found || !reflect.DeepEqual(rowAfter, rowBefore) {
		t.Fatalf("Agent Chat row = %+v found=%v err=%v, want unchanged %+v", rowAfter, found, err, rowBefore)
	}
	spawnsAfter := agentSpawnRows(t, db)
	if !reflect.DeepEqual(spawnsAfter, spawnsBefore) {
		t.Fatalf("Agent Spawn rows changed: before %+v after %+v", spawnsBefore, spawnsAfter)
	}
	ticketAfter := listTicketEntry(t, rail, db, tk.RecordId)
	if ticketAfter.Status != ticketBefore.Status || ticketAfter.AgentSpawnId != ticketBefore.AgentSpawnId ||
		ticketAfter.AgentChatSessionId != ticketBefore.AgentChatSessionId || ticketAfter.FollowedRemark != ticketBefore.FollowedRemark {
		t.Fatalf("ticket workflow fields changed: before %+v after %+v", ticketBefore, ticketAfter)
	}
	linkAfter, err := ticket.FindAgentChatSessionId(rail, db, tk.RecordId)
	if err != nil || linkAfter != linkBefore {
		t.Fatalf("FindAgentChatSessionId after = %q err=%v, want %q", linkAfter, err, linkBefore)
	}
}

func TestShowAgentChatMissingWindowMarksHomeChatStoppedAndNotifies(t *testing.T) {
	for _, dead := range []bool{false, true} {
		name := "missing window"
		if dead {
			name = "dead window"
		}
		t.Run(name, func(t *testing.T) {
			rail, db, launcher, terminal := newAgentSpawnFixture(t)
			sessionId := "ses_show_home_stale"
			if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
				SessionId:      sessionId,
				Agent:          AgentOpencode,
				Home:           "ticketbox",
				TmuxSession:    "dev",
				TmuxWindowId:   "@7",
				TmuxWindowName: "ticketbox-live",
			}); err != nil {
				t.Fatalf("create home Agent Chat: %v", err)
			}
			launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
			checker := NewChecker()
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			before, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats before: %v", err)
			}
			if entry := findAgentChatEntry(before, sessionId); entry == nil || !entry.Running {
				t.Fatalf("entry before = %+v, want running", entry)
			}
			rowBefore, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
			if err != nil || !found {
				t.Fatalf("FindAgentChatRow before = %+v found=%v err=%v", rowBefore, found, err)
			}
			if dead {
				launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live", Dead: true}}
			} else {
				launcher.agentWindows = nil
			}
			changes, unsubscribe := ticket.SubscribeAgentChatChanges()
			defer unsubscribe()

			_, err = ShowAgentChat(rail, db, sessionId, launcher, terminal, checker)
			if spawnErrorCode(err) != ErrCodeAgentNotRunning {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
			}
			after, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats after: %v", err)
			}
			if entry := findAgentChatEntry(after, sessionId); entry == nil || entry.Running {
				t.Fatalf("entry after = %+v, want not running", entry)
			}
			rowAfter, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
			if err != nil || !found || !reflect.DeepEqual(rowAfter, rowBefore) {
				t.Fatalf("Agent Chat row = %+v found=%v err=%v, want unchanged %+v", rowAfter, found, err, rowBefore)
			}
			if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
			}
			if len(launcher.selectCalls) != 0 || len(launcher.switchCalls) != 0 ||
				len(terminal.activateCalls) != 0 || len(terminal.calls) != 0 {
				t.Fatalf("focus calls = select %v switch %v activate %v open %v, want none",
					launcher.selectCalls, launcher.switchCalls, terminal.activateCalls, terminal.calls)
			}
			select {
			case ids := <-changes:
				if !slices.Contains(ids, sessionId) {
					t.Fatalf("agent-chats-changed ids = %v, want %s", ids, sessionId)
				}
			case <-time.After(time.Second):
				t.Fatal("timed out waiting for agent-chats-changed")
			}
		})
	}
}

func TestShowAgentChatValidationUnknownAndNilDependencies(t *testing.T) {
	t.Run("blank session id", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := ShowAgentChat(rail, db, "   ", launcher, terminal, NewChecker()); spawnErrorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
		}
	})

	t.Run("unknown chat", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := ShowAgentChat(rail, db, "ses_missing", launcher, terminal, NewChecker()); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
		}
	})

	t.Run("attachment only session does not create row", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		tk := createSpawnFixtureTicket(t, rail, db, "Show attachment only")
		res := spawnFixture(t, rail, db, launcher, tk.RecordId)
		if _, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId); err != nil || found {
			t.Fatalf("FindAgentChatRow before found=%v err=%v, want absent", found, err)
		}
		launcher.windows = nil
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}

		if _, err := ShowAgentChat(rail, db, res.SessionId, launcher, terminal, NewChecker()); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
		}
		if _, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId); err != nil || found {
			t.Fatalf("FindAgentChatRow after found=%v err=%v, want no row created", found, err)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
	})

	t.Run("nil checker", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		sessionId := "ses_show_nil_checker"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
		if _, err := ShowAgentChat(rail, db, sessionId, launcher, terminal, nil); spawnErrorCode(err) != ErrCodeAgentNotRunning {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
		}
	})

	t.Run("nil terminal", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		sessionId := "ses_show_nil_terminal"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
		if _, err := ShowAgentChat(rail, db, sessionId, launcher, nil, NewChecker()); spawnErrorCode(err) != ErrCodeAgentShowFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
		}
	})

	t.Run("nil launcher", func(t *testing.T) {
		rail, db, _, terminal := newAgentSpawnFixture(t)
		sessionId := "ses_show_nil_launcher"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		_, err := ShowAgentChat(rail, db, sessionId, nil, terminal, NewChecker())
		if spawnErrorCode(err) != ErrCodeAgentShowFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
		}
		if msg := spawnErrorMessage(t, err); msg != "tmux is unavailable" {
			t.Fatalf("error msg = %q, want %q", msg, "tmux is unavailable")
		}
	})

	t.Run("unknown chat with nil dependencies", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		cases := []struct {
			name     string
			launcher Launcher
			terminal TerminalLauncher
			checker  *Checker
		}{
			{"nil checker", launcher, terminal, nil},
			{"nil terminal", launcher, nil, NewChecker()},
			{"nil launcher", nil, terminal, NewChecker()},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				if _, err := ShowAgentChat(rail, db, "ses_missing", c.launcher, c.terminal, c.checker); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
					t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
				}
			})
		}
	})
}

func TestShowAgentChatOpensTerminalWhenNoClientAttached(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	sessionId := "ses_show_home_terminal"
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId:      sessionId,
		Agent:          AgentOpencode,
		Home:           "ticketbox",
		TmuxSession:    "dev",
		TmuxWindowId:   "@7",
		TmuxWindowName: "ticketbox-live",
	}); err != nil {
		t.Fatalf("create home Agent Chat: %v", err)
	}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
	launcher.clients = nil
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	res, err := ShowAgentChat(rail, db, sessionId, launcher, terminal, checker)
	if err != nil {
		t.Fatalf("ShowAgentChat: %v", err)
	}
	if res.Action != ActionTerminal {
		t.Fatalf("action = %q, want %q", res.Action, ActionTerminal)
	}
	wantOpen := []string{"/fake/bin/tmux", "dev", "@7"}
	if !slices.Equal(terminal.calls, wantOpen) {
		t.Fatalf("terminal calls = %v, want %v", terminal.calls, wantOpen)
	}
	if len(launcher.selectCalls) != 0 || len(launcher.switchCalls) != 0 || len(terminal.activateCalls) != 0 {
		t.Fatalf("focus calls = select %v switch %v activate %v, want none",
			launcher.selectCalls, launcher.switchCalls, terminal.activateCalls)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
}

func TestShowAgentChatMissingWindowMarksLinkedSpawnAndTrackedSessionStopped(t *testing.T) {
	t.Run("spawn linked chat", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		tk := createSpawnFixtureTicket(t, rail, db, "Show linked stale")
		res := spawnFixture(t, rail, db, launcher, tk.RecordId)
		if _, err := ticket.ObserveAgentChatSession(rail, db, res.SessionId); err != nil {
			t.Fatalf("observe Agent Chat: %v", err)
		}
		launcher.windows = nil
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}
		checker := NewChecker()
		if err := checker.Check(rail, db, launcher); err != nil {
			t.Fatalf("checker check: %v", err)
		}
		spawnsBefore := agentSpawnRows(t, db)
		if len(spawnsBefore) != 1 {
			t.Fatalf("spawn rows = %+v, want one", spawnsBefore)
		}
		spawnId := spawnsBefore[0].RecordId
		if !checker.Running(spawnId) {
			t.Fatal("spawn not running after check")
		}
		ticketBefore := listTicketEntry(t, rail, db, tk.RecordId)
		launcher.agentWindows = nil
		changes, unsubscribe := ticket.SubscribeAgentChatChanges()
		defer unsubscribe()

		_, err := ShowAgentChat(rail, db, res.SessionId, launcher, terminal, checker)
		if spawnErrorCode(err) != ErrCodeAgentNotRunning {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
		}
		if checker.Running(spawnId) {
			t.Fatal("spawn still running after missing window show")
		}
		entries, err := ListAgentChats(rail, db, checker)
		if err != nil {
			t.Fatalf("ListAgentChats after: %v", err)
		}
		if entry := findAgentChatEntry(entries, res.SessionId); entry == nil || entry.Running {
			t.Fatalf("entry after = %+v, want not running", entry)
		}
		spawnsAfter := agentSpawnRows(t, db)
		if !reflect.DeepEqual(spawnsAfter, spawnsBefore) {
			t.Fatalf("Agent Spawn rows changed: before %+v after %+v", spawnsBefore, spawnsAfter)
		}
		ticketAfter := listTicketEntry(t, rail, db, tk.RecordId)
		if ticketAfter.Status != ticketBefore.Status || ticketAfter.AgentSpawnId != ticketBefore.AgentSpawnId ||
			ticketAfter.AgentChatSessionId != ticketBefore.AgentChatSessionId || ticketAfter.FollowedRemark != ticketBefore.FollowedRemark {
			t.Fatalf("ticket workflow fields changed: before %+v after %+v", ticketBefore, ticketAfter)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		select {
		case ids := <-changes:
			if !slices.Contains(ids, res.SessionId) {
				t.Fatalf("agent-chats-changed ids = %v, want %s", ids, res.SessionId)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for agent-chats-changed")
		}
	})

	t.Run("tracked remark session", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		tk := createSpawnFixtureTicket(t, rail, db, "Show remark stale")
		sessionId := "ses_show_remark_stale"
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session="+sessionId); err != nil {
			t.Fatalf("followed remark: %v", err)
		}
		launcher.processes = []AgentProcess{{
			Pid: 12, Tty: "ttys001",
			Args: "/fake/bin/opencode --session " + sessionId + " --prompt work",
		}}
		launcher.agentWindows = []AgentWindow{{
			Session: "dev", WindowId: "@9", WindowName: "remark-win",
			Panes: []AgentPane{{Pid: 12, Tty: "ttys001"}},
		}}
		checker := NewChecker()
		if err := checker.Check(rail, db, launcher); err != nil {
			t.Fatalf("checker check: %v", err)
		}
		before, err := ListAgentChats(rail, db, checker)
		if err != nil {
			t.Fatalf("ListAgentChats before: %v", err)
		}
		if entry := findAgentChatEntry(before, sessionId); entry == nil || !entry.Running || !entry.CanCloseTmux {
			t.Fatalf("entry before = %+v, want running and closable", entry)
		}
		launcher.agentWindows = nil
		changes, unsubscribe := ticket.SubscribeAgentChatChanges()
		defer unsubscribe()

		_, err = ShowAgentChat(rail, db, sessionId, launcher, terminal, checker)
		if spawnErrorCode(err) != ErrCodeAgentNotRunning {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentNotRunning)
		}
		after, err := ListAgentChats(rail, db, checker)
		if err != nil {
			t.Fatalf("ListAgentChats after: %v", err)
		}
		if entry := findAgentChatEntry(after, sessionId); entry == nil || entry.Running {
			t.Fatalf("entry after = %+v, want not running", entry)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		select {
		case ids := <-changes:
			if !slices.Contains(ids, sessionId) {
				t.Fatalf("agent-chats-changed ids = %v, want %s", ids, sessionId)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for agent-chats-changed")
		}
	})
}

func TestShowAgentChatCommandFailuresReturnShowFailedAndLeaveStateUntouched(t *testing.T) {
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
		{"activate failure", func(l *fakeTmuxLauncher, term *fakeTerminalLauncher) {
			l.clients = []string{"/dev/ttys001"}
			term.activateErr = errors.New("activate failed")
		}},
		{"terminal failure", func(l *fakeTmuxLauncher, term *fakeTerminalLauncher) {
			l.clients = nil
			term.openErr = errors.New("open failed")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, terminal := newAgentSpawnFixture(t)
			sessionId := "ses_show_tool_fail"
			if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
				SessionId:      sessionId,
				Agent:          AgentOpencode,
				Home:           "ticketbox",
				TmuxSession:    "dev",
				TmuxWindowId:   "@7",
				TmuxWindowName: "ticketbox-live",
			}); err != nil {
				t.Fatalf("create home Agent Chat: %v", err)
			}
			launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
			checker := NewChecker()
			if err := checker.Check(rail, db, launcher); err != nil {
				t.Fatalf("checker check: %v", err)
			}
			rowBefore, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
			if err != nil || !found {
				t.Fatalf("FindAgentChatRow before = %+v found=%v err=%v", rowBefore, found, err)
			}
			c.setup(launcher, terminal)

			_, err = ShowAgentChat(rail, db, sessionId, launcher, terminal, checker)
			if spawnErrorCode(err) != ErrCodeAgentShowFailed {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
			}
			rowAfter, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
			if err != nil || !found || !reflect.DeepEqual(rowAfter, rowBefore) {
				t.Fatalf("Agent Chat row = %+v found=%v err=%v, want unchanged %+v", rowAfter, found, err, rowBefore)
			}
			if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
			}
			entries, err := ListAgentChats(rail, db, checker)
			if err != nil {
				t.Fatalf("ListAgentChats after: %v", err)
			}
			if entry := findAgentChatEntry(entries, sessionId); entry == nil || !entry.Running {
				t.Fatalf("entry after = %+v, want still running after tool failure", entry)
			}
		})
	}
}
