// Seam: Spawn domain service — Attach Agent Chat tmux window orchestration against temporary SQLite
// with fake tmux launcher, fake opencode seam and checker.
package spawn

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func seedDetachedHomeAgentChat(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId, home string) {
	t.Helper()
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId: sessionId,
		Agent:     AgentOpencode,
		Home:      home,
	}); err != nil {
		t.Fatalf("create home Agent Chat %s: %v", sessionId, err)
	}
}

func agentSpawnRows(t *testing.T, db *gorm.DB) []ticket.AgentSpawn {
	t.Helper()
	rows := make([]ticket.AgentSpawn, 0)
	if err := db.Table(ticket.TableAgentSpawn).Order("record_id").Find(&rows).Error; err != nil {
		t.Fatalf("list agent_spawn: %v", err)
	}
	return rows
}

func TestAttachAgentChatTmuxLaunchesHomeChatInNewestSessionWithExistingSessionId(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
	workDir := t.TempDir()
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "Ticketbox", AbsolutePath: workDir, ExtraPrompt: "ignored extra prompt",
	}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_0123456789abcdef"
	seedDetachedHomeAgentChat(t, rail, db, sessionId, "Ticketbox")
	launcher.sessions = []Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
		{Name: "middle", Activity: 150, LastAttached: 90, Created: 20},
	}
	launcher.newWindowID = "@8"
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()

	res, err := AttachAgentChatTmux(rail, db, "  "+sessionId+"  ", launcher, terminal, NewChecker())
	if err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if res.SessionId != sessionId {
		t.Fatalf("result sessionId = %q, want %q", res.SessionId, sessionId)
	}
	wantWindowName := "Ticketbox-89abcdef"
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
	wantCommand := `exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID"`
	if w.Command != wantCommand {
		t.Fatalf("window command = %q, want %q", w.Command, wantCommand)
	}
	requests, events := oc.snapshot()
	if len(requests) != 0 || len(events) != 0 {
		t.Fatalf("opencode requests/events = %+v/%q, want none", requests, events)
	}

	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v", row, found, err)
	}
	if row.Home != "Ticketbox" || row.TmuxSession != "newest" || row.TmuxWindowId != "@8" || row.TmuxWindowName != wantWindowName {
		t.Fatalf("row = %+v, want home Ticketbox target newest/@8/%s", row, wantWindowName)
	}
	select {
	case ids := <-changes:
		if !slices.Contains(ids, sessionId) {
			t.Fatalf("agent-chats-changed ids = %v, want %s", ids, sessionId)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for agent-chats-changed")
	}

	launcher.agentWindows = []AgentWindow{{Session: "newest", WindowId: "@8", WindowName: wantWindowName}}
	checker := NewChecker()
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil || !entry.HomeAttached || !entry.Running || entry.Home != "Ticketbox" || entry.SessionName != wantWindowName {
		t.Fatalf("entry = %+v, want home attached running with window name %q", entry, wantWindowName)
	}
}

func TestAttachAgentChatTmuxTicketLinkedChatUsesAttachedTicketHomeAndRepointsSpawnTargets(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	workDir := t.TempDir()
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "Ticketbox", AbsolutePath: workDir,
	}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Attach linked")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	if _, err := ticket.ObserveAgentChatSession(rail, db, res.SessionId); err != nil {
		t.Fatalf("observe Agent Chat: %v", err)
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
	launcher.windows = nil
	launcher.newWindowID = "@9"
	launcher.onNewWindow = func() {
		req := launcher.windows[len(launcher.windows)-1]
		launcher.agentWindows = []AgentWindow{{
			Session: req.Session, WindowId: launcher.newWindowID, WindowName: req.WindowName,
		}}
	}
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()
	checker := NewChecker()

	attached, err := AttachAgentChatTmux(rail, db, res.SessionId, launcher, terminal, checker)
	if err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if attached.SessionId != res.SessionId {
		t.Fatalf("result sessionId = %q, want %q", attached.SessionId, res.SessionId)
	}
	wantWindowName := "Ticketbox-" + res.SessionId[len(res.SessionId)-8:]
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.Session != "dev" || w.WindowName != wantWindowName || w.WorkDir != workDir {
		t.Fatalf("window = %+v, want dev %q workdir %q", w, wantWindowName, workDir)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + res.SessionId,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q", w.Env, wantEnv)
	}

	rowAfter, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow after = %+v found=%v err=%v", rowAfter, found, err)
	}
	if !reflect.DeepEqual(rowAfter, rowBefore) {
		t.Fatalf("Agent Chat row changed: before %+v after %+v", rowBefore, rowAfter)
	}
	spawnsAfter := agentSpawnRows(t, db)
	if len(spawnsAfter) != len(spawnsBefore) || len(spawnsAfter) != 1 {
		t.Fatalf("Agent Spawn rows = %+v, want one row like before %+v", spawnsAfter, spawnsBefore)
	}
	if spawnsAfter[0].RecordId != spawnsBefore[0].RecordId || spawnsAfter[0].SessionId != spawnsBefore[0].SessionId ||
		spawnsAfter[0].Agent != spawnsBefore[0].Agent {
		t.Fatalf("Agent Spawn identity changed: before %+v after %+v", spawnsBefore[0], spawnsAfter[0])
	}
	if spawnsAfter[0].TmuxSession != "dev" || spawnsAfter[0].TmuxWindowId != "@9" || spawnsAfter[0].TmuxWindowName != wantWindowName {
		t.Fatalf("Agent Spawn target = %+v, want dev/@9/%s", spawnsAfter[0], wantWindowName)
	}
	ticketAfter := listTicketEntry(t, rail, db, tk.RecordId)
	if ticketAfter.Status != ticketBefore.Status || ticketAfter.AgentSpawnId != ticketBefore.AgentSpawnId ||
		ticketAfter.AgentChatSessionId != ticketBefore.AgentChatSessionId || ticketAfter.FollowedRemark != ticketBefore.FollowedRemark {
		t.Fatalf("ticket workflow fields changed: before %+v after %+v", ticketBefore, ticketAfter)
	}
	if ticketAfter.AgentAttachment == nil || ticketAfter.AgentAttachment.TmuxWindow != wantWindowName {
		t.Fatalf("Agent Attachment = %+v, want tmux window %s", ticketAfter.AgentAttachment, wantWindowName)
	}
	linkAfter, err := ticket.FindAgentChatSessionId(rail, db, tk.RecordId)
	if err != nil || linkAfter != linkBefore {
		t.Fatalf("FindAgentChatSessionId after = %q err=%v, want %q", linkAfter, err, linkBefore)
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, res.SessionId)
	if entry == nil || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want running and closable after attach", entry)
	}
	if _, err := AttachAgentChatTmux(rail, db, res.SessionId, launcher, terminal, NewChecker()); err != nil {
		t.Fatalf("second attach: %v", err)
	}
	if len(launcher.windows) != 1 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %d/%v, want one window and no kills", len(launcher.windows), launcher.killCalls)
	}
	if want := []string{launcher.tmuxPath, "dev", "@9"}; !slices.Equal(terminal.calls, want) {
		t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
	}
	select {
	case ids := <-changes:
		if !slices.Contains(ids, res.SessionId) {
			t.Fatalf("agent-chats-changed ids = %v, want %s", ids, res.SessionId)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for agent-chats-changed")
	}
}

func TestAttachAgentChatTmuxResolvesFirstAttachedTicketHomeInEntryOrder(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	first := createSpawnFixtureTicket(t, rail, db, "First home")
	second := createSpawnFixtureTicket(t, rail, db, "Second home")
	if err := db.Exec("UPDATE ticket SET home = ? WHERE record_id = ?", "home-one", first.RecordId).Error; err != nil {
		t.Fatalf("set first ticket home: %v", err)
	}
	if err := db.Exec("UPDATE ticket SET home = ? WHERE record_id = ?", "home-two", second.RecordId).Error; err != nil {
		t.Fatalf("set second ticket home: %v", err)
	}
	sessionId := "ses_first_ticket_home"
	for _, tk := range []ticket.Entry{first, second} {
		if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session="+sessionId); err != nil {
			t.Fatalf("followed %s: %v", tk.RecordId, err)
		}
	}
	entry, err := ticket.GetAgentChat(rail, db, sessionId)
	if err != nil {
		t.Fatalf("GetAgentChat: %v", err)
	}
	if len(entry.AttachedTickets) != 2 {
		t.Fatalf("attached tickets = %+v, want two", entry.AttachedTickets)
	}
	firstAttached := entry.AttachedTickets[0]
	firstDir := t.TempDir()
	secondDir := t.TempDir()
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: firstAttached.Home, AbsolutePath: firstDir}); err != nil {
		t.Fatalf("create first home option: %v", err)
	}
	otherHome := entry.AttachedTickets[1].Home
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: otherHome, AbsolutePath: secondDir}); err != nil {
		t.Fatalf("create second home option: %v", err)
	}

	if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker()); err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	wantWindowName := firstAttached.Home + "-" + sessionId[len(sessionId)-8:]
	if w.WorkDir != firstDir || w.WindowName != wantWindowName {
		t.Fatalf("window = %+v, want workdir %q window %q from first attached ticket %+v", w, firstDir, wantWindowName, firstAttached)
	}
}

func TestAttachAgentChatTmuxFocusesLiveResolvedTmuxWindow(t *testing.T) {
	t.Run("home target live", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		sessionId := "ses_home_live_target"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); err != nil {
			t.Fatalf("AttachAgentChatTmux: %v", err)
		}
		if want := []string{launcher.tmuxPath, "dev", "@7"}; !slices.Equal(terminal.calls, want) {
			t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || !found || row.TmuxWindowId != "@7" || row.TmuxWindowName != "ticketbox-live" {
			t.Fatalf("row = %+v found=%v err=%v, want unchanged live target", row, found, err)
		}
	})

	t.Run("spawn target live", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		tk := createSpawnFixtureTicket(t, rail, db, "Live spawn")
		res := spawnFixture(t, rail, db, launcher, tk.RecordId)
		if _, err := ticket.ObserveAgentChatSession(rail, db, res.SessionId); err != nil {
			t.Fatalf("ObserveAgentChatSession: %v", err)
		}
		launcher.windows = nil
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: res.WindowName}}

		if _, err := AttachAgentChatTmux(rail, db, res.SessionId, launcher, terminal, NewChecker()); err != nil {
			t.Fatalf("AttachAgentChatTmux: %v", err)
		}
		if want := []string{launcher.tmuxPath, "dev", "@7"}; !slices.Equal(terminal.calls, want) {
			t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
	})

	t.Run("dead window is not live", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		sessionId := "ses_home_dead_target"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-dead",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-dead", Dead: true}}
		launcher.newWindowID = "@8"

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker()); err != nil {
			t.Fatalf("AttachAgentChatTmux: %v", err)
		}
		if len(launcher.windows) != 1 {
			t.Fatalf("windows = %d, want 1", len(launcher.windows))
		}
		row, _, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || row.TmuxWindowId != "@8" {
			t.Fatalf("row = %+v err=%v, want target updated to @8", row, err)
		}
	})
}

func TestAttachAgentChatTmuxBindsAndFocusesLiveOpencodeProcessWindowWithoutRecordedTarget(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_attach_process_live"
	seedDetachedHomeAgentChat(t, rail, db, sessionId, "ticketbox")
	launcher.processes = []AgentProcess{{
		Pid: 77, Tty: "ttys077",
		Args: "/fake/bin/opencode --session " + sessionId,
	}}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@proc", WindowName: "ticketbox-proc",
		Panes: []AgentPane{{Pid: 77, Tty: "ttys077"}},
	}}
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)
	checker := NewChecker()

	if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, checker); err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if want := []string{launcher.tmuxPath, "dev", "@proc"}; !slices.Equal(terminal.calls, want) {
		t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found || row.Home != "ticketbox" || row.TmuxSession != "dev" ||
		row.TmuxWindowId != "@proc" || row.TmuxWindowName != "ticketbox-proc" {
		t.Fatalf("row = %+v found=%v err=%v, want home ticketbox target dev/@proc/ticketbox-proc", row, found, err)
	}
	if !checker.homeChatRunning(sessionId) {
		t.Fatal("checker home running = false, want true after attach bind")
	}
	entry, err := GetAgentChatEntry(rail, db, checker, sessionId)
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if !entry.HomeAttached || !entry.Running || !entry.CanCloseTmux {
		t.Fatalf("entry = %+v, want home-attached running closeable", entry)
	}
	requireAgentChatChange(t, changes, sessionId)
}

func TestAttachAgentChatTmuxTicketLinkedChatRefreshesRunningAndSecondAttachFocuses(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	workDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", workDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Attach linked running")
	sessionId := "ses_attach_linked_running"
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session="+sessionId); err != nil {
		t.Fatalf("followed remark: %v", err)
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, sessionId)
	if err != nil || !observed {
		t.Fatalf("ObserveAgentChatSession observed=%v err=%v", observed, err)
	}
	launcher.newWindowID = "@new"
	launcher.onNewWindow = func() {
		req := launcher.windows[len(launcher.windows)-1]
		launcher.processes = []AgentProcess{{
			Pid: 42, Tty: "ttys042",
			Args: launcher.opencodePath + " --session " + sessionId,
		}}
		launcher.agentWindows = []AgentWindow{{
			Session: req.Session, WindowId: launcher.newWindowID, WindowName: req.WindowName,
			Panes: []AgentPane{{Pid: 42, Tty: "ttys042"}},
		}}
	}
	checker := NewChecker()

	if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, checker); err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil || !entry.Running || !entry.CanCloseTmux || !slices.Equal(entry.AttachedTicketIds, []string{tk.RecordId}) {
		t.Fatalf("entry = %+v, want attached running and closable", entry)
	}

	if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); err != nil {
		t.Fatalf("second attach: %v", err)
	}
	if len(launcher.windows) != 1 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want only the first window", launcher.windows, launcher.killCalls)
	}
	if want := []string{launcher.tmuxPath, "dev", "@new"}; !slices.Equal(terminal.calls, want) {
		t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
	}
}

func TestAttachAgentChatTmuxDoesNotCreateRowForSessionWithAttachmentOnly(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Attach no row")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	if _, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId); err != nil || found {
		t.Fatalf("FindAgentChatRow before attach found=%v err=%v, want absent", found, err)
	}
	launcher.windows = nil

	if _, err := AttachAgentChatTmux(rail, db, res.SessionId, launcher, nil, NewChecker()); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
	if _, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId); err != nil || found {
		t.Fatalf("FindAgentChatRow after attach found=%v err=%v, want no row created", found, err)
	}
}

func TestAttachAgentChatTmuxValidationHomeAndToolFailuresCreateNoWindowOrTarget(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	missing := filepath.Join(root, "missing")

	t.Run("blank session id", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		if _, err := AttachAgentChatTmux(rail, db, "   ", launcher, nil, NewChecker()); spawnErrorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
		}
		if len(launcher.windows) != 0 {
			t.Fatalf("windows = %+v, want none", launcher.windows)
		}
	})

	t.Run("unknown chat", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		if _, err := AttachAgentChatTmux(rail, db, "ses_missing", launcher, nil, NewChecker()); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
		}
	})

	homeCases := []struct {
		name  string
		home  string
		setup func(t *testing.T, rail miso.Rail, db *gorm.DB)
		code  string
	}{
		{"no home and no attached ticket", "", nil, ErrCodeHomeNotFound},
		{"missing home option", "nowhere", nil, ErrCodeHomeNotFound},
		{"blank path", "EmptyPath", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createLegacyNewChatHomeOption(t, rail, db, "EmptyPath", "   ")
		}, ErrCodePathMissing},
		{"relative path", "relative", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createLegacyNewChatHomeOption(t, rail, db, "relative", "relative/path")
		}, ErrCodePathInvalid},
		{"missing directory", "missingdir", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createNewChatHomeOption(t, rail, db, "missingdir", missing)
		}, ErrCodePathInvalid},
		{"file path", "filehome", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			createNewChatHomeOption(t, rail, db, "filehome", file)
		}, ErrCodePathInvalid},
		{"deleted home option", "deletedhome", func(t *testing.T, rail miso.Rail, db *gorm.DB) {
			opt := createNewChatHomeOption(t, rail, db, "deletedhome", root)
			if _, err := homeoption.Delete(rail, db, opt.RecordId); err != nil {
				t.Fatalf("delete home option: %v", err)
			}
		}, ErrCodeHomeNotFound},
	}
	for _, c := range homeCases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _ := newAgentSpawnFixture(t)
			if c.setup != nil {
				c.setup(t, rail, db)
			}
			sessionId := "ses_attach_home_fail"
			if c.home == "" {
				seedAgentChatRow(t, db, sessionId)
			} else {
				seedDetachedHomeAgentChat(t, rail, db, sessionId, c.home)
			}
			if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker()); spawnErrorCode(err) != c.code {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
			}
			row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
			if err != nil || !found || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
				t.Fatalf("row = %+v found=%v err=%v, want unchanged empty target", row, found, err)
			}
		})
	}

	toolCases := []struct {
		name    string
		prepare func(launcher *fakeTmuxLauncher) Launcher
		code    string
		windows int
	}{
		{"tmux unavailable", func(l *fakeTmuxLauncher) Launcher {
			l.resolveTmuxErr = errors.New("tmux missing")
			return l
		}, ErrCodeTmuxUnavailable, 0},
		{"opencode unavailable", func(l *fakeTmuxLauncher) Launcher {
			return &opencodeFailLauncher{fakeTmuxLauncher: l, err: errors.New("opencode missing")}
		}, ErrCodeOpencodeUnavailable, 0},
		{"tmux execute failure", func(l *fakeTmuxLauncher) Launcher {
			l.listSessionsErr = errors.Join(ErrToolUnavailable, errors.New("permission denied"))
			return l
		}, ErrCodeTmuxUnavailable, 0},
		{"no tmux session", func(l *fakeTmuxLauncher) Launcher {
			l.sessions = nil
			return l
		}, ErrCodeNoTmuxSession, 0},
		{"list sessions failure", func(l *fakeTmuxLauncher) Launcher {
			l.listSessionsErr = errors.New("no server running")
			return l
		}, ErrCodeNoTmuxSession, 0},
		{"window creation failure", func(l *fakeTmuxLauncher) Launcher {
			l.newWindowErr = errors.New("can't find session")
			return l
		}, ErrCodeFailed, 1},
		{"list windows failure", func(l *fakeTmuxLauncher) Launcher {
			l.listWindowsErr = errors.New("no server running")
			return l
		}, ErrCodeFailed, 0},
		{"list windows tool unavailable", func(l *fakeTmuxLauncher) Launcher {
			l.listWindowsErr = errors.Join(ErrToolUnavailable, errors.New("permission denied"))
			return l
		}, ErrCodeTmuxUnavailable, 0},
	}
	for _, c := range toolCases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _ := newAgentSpawnFixture(t)
			if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			sessionId := "ses_attach_tool_fail"
			seedDetachedHomeAgentChat(t, rail, db, sessionId, "ticketbox")
			launcher.tmuxPath = "/fake/bin/tmux"
			launcher.opencodePath = "/fake/bin/opencode"
			launcher.sessions = []Session{{Name: "dev", Activity: 1}}
			used := c.prepare(launcher)
			if _, err := AttachAgentChatTmux(rail, db, sessionId, used, nil, NewChecker()); spawnErrorCode(err) != c.code {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if len(launcher.windows) != c.windows {
				t.Fatalf("window attempts = %d, want %d", len(launcher.windows), c.windows)
			}
			if len(launcher.killCalls) != 0 {
				t.Fatalf("kill calls = %v, want none", launcher.killCalls)
			}
			row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
			if err != nil || !found || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
				t.Fatalf("row = %+v found=%v err=%v, want unchanged empty target", row, found, err)
			}
		})
	}
}

func TestAttachAgentChatTmuxKillsCreatedWindowWhenTargetWriteFails(t *testing.T) {
	for _, killErr := range []error{nil, errors.New("kill failed")} {
		name := "kill succeeds"
		if killErr != nil {
			name = "kill failure is logged and swallowed"
		}
		t.Run(name, func(t *testing.T) {
			rail, db, launcher, _ := newAgentSpawnFixture(t)
			if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
				t.Fatalf("create home option: %v", err)
			}
			sessionId := "ses_attach_write_fail"
			seedDetachedHomeAgentChat(t, rail, db, sessionId, "ticketbox")
			launcher.newWindowID = "@9"
			launcher.killErr = killErr
			const triggerName = "fail_agent_chat_attach_update"
			if err := db.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
				t.Fatalf("drop stale trigger: %v", err)
			}
			if err := db.Exec("CREATE TRIGGER " + triggerName + " BEFORE UPDATE ON agent_chat BEGIN SELECT RAISE(ABORT, 'boom'); END").Error; err != nil {
				t.Fatalf("create failing trigger: %v", err)
			}
			t.Cleanup(func() {
				_ = db.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error
			})

			if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker()); spawnErrorCode(err) != ErrCodeFailed {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
			}
			if len(launcher.windows) != 1 {
				t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
			}
			if !slices.Equal(launcher.killCalls, []string{"@9"}) {
				t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
			}
			if err := db.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
				t.Fatalf("drop trigger: %v", err)
			}
			row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
			if err != nil || !found || row.TmuxSession != "" || row.TmuxWindowId != "" || row.TmuxWindowName != "" {
				t.Fatalf("row = %+v found=%v err=%v, want unchanged empty target", row, found, err)
			}
		})
	}
}

func TestAttachAgentChatTmuxToleratesProcessListFailure(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_attach_process_list_error"
	seedDetachedHomeAgentChat(t, rail, db, sessionId, "ticketbox")
	launcher.listProcessesErr = errors.New("ps failed")
	launcher.newWindowID = "@8"

	res, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker())
	if err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if res.SessionId != sessionId {
		t.Fatalf("result sessionId = %q, want %q", res.SessionId, sessionId)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	wantWindowName := "ticketbox-" + sessionId[len(sessionId)-8:]
	if err != nil || !found || row.TmuxSession != "dev" || row.TmuxWindowId != "@8" || row.TmuxWindowName != wantWindowName {
		t.Fatalf("row = %+v found=%v err=%v, want dev/@8/%s", row, found, err, wantWindowName)
	}
}

func TestAttachAgentChatTmuxRejectsNilLauncher(t *testing.T) {
	rail, db, _, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_attach_nil_launcher"
	seedDetachedHomeAgentChat(t, rail, db, sessionId, "ticketbox")

	if _, err := AttachAgentChatTmux(rail, db, sessionId, nil, nil, NewChecker()); spawnErrorCode(err) != ErrCodeTmuxUnavailable {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeTmuxUnavailable)
	}
	if _, err := AttachAgentChatTmux(rail, db, "   ", nil, nil, NewChecker()); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
}

func TestAttachAgentChatTmuxKillsCreatedWindowWhenAgentSpawnTargetWriteFails(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "Ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Attach spawn rollback")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	if _, err := ticket.ObserveAgentChatSession(rail, db, res.SessionId); err != nil {
		t.Fatalf("observe Agent Chat: %v", err)
	}
	rowBefore, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow before = %+v found=%v err=%v", rowBefore, found, err)
	}
	spawnsBefore := agentSpawnRows(t, db)
	launcher.windows = nil
	launcher.newWindowID = "@9"
	launcher.onNewWindow = func() {
		req := launcher.windows[len(launcher.windows)-1]
		launcher.agentWindows = []AgentWindow{{
			Session: req.Session, WindowId: launcher.newWindowID, WindowName: req.WindowName,
		}}
	}
	const triggerName = "fail_agent_spawn_attach_update"
	if err := db.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
		t.Fatalf("drop stale trigger: %v", err)
	}
	if err := db.Exec("CREATE TRIGGER " + triggerName + " BEFORE UPDATE ON " + ticket.TableAgentSpawn + " BEGIN SELECT RAISE(ABORT, 'boom'); END").Error; err != nil {
		t.Fatalf("create failing trigger: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error
	})

	if _, err := AttachAgentChatTmux(rail, db, res.SessionId, launcher, nil, NewChecker()); spawnErrorCode(err) != ErrCodeFailed {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
	}
	if !slices.Equal(launcher.killCalls, []string{"@9"}) {
		t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
	}
	if err := db.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	spawnsAfter := agentSpawnRows(t, db)
	if !reflect.DeepEqual(spawnsAfter, spawnsBefore) {
		t.Fatalf("Agent Spawn rows changed: before %+v after %+v", spawnsBefore, spawnsAfter)
	}
	rowAfter, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found || !reflect.DeepEqual(rowAfter, rowBefore) {
		t.Fatalf("Agent Chat row = %+v found=%v err=%v, want unchanged %+v", rowAfter, found, err, rowBefore)
	}
}

func TestAttachAgentChatTmuxUsesChatHomeBeforeAttachedTicketHome(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	chatDir := t.TempDir()
	ticketDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create chat home option: %v", err)
	}
	if _, err := createFixtureHomeOption(t, rail, db, "ticket-home", ticketDir); err != nil {
		t.Fatalf("create ticket home option: %v", err)
	}
	tk, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "Ticket home", Home: "ticket-home", Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create ticket: %v", err)
	}
	sessionId := "ses_chat_home_wins"
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId: sessionId, Agent: AgentOpencode, Home: "chat-home",
	}); err != nil {
		t.Fatalf("create home Agent Chat: %v", err)
	}
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, "session="+sessionId); err != nil {
		t.Fatalf("followed: %v", err)
	}

	if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker()); err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.WorkDir != chatDir || !strings.HasPrefix(w.WindowName, "chat-home-") {
		t.Fatalf("window = %+v, want chat home workdir %q and chat-home window prefix", w, chatDir)
	}
}

func TestAttachAgentChatTmuxFocusFailureKeepsBoundTargetAndRetryFocuses(t *testing.T) {
	t.Run("open terminal failure on live recorded target", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		sessionId := "ses_focus_open_fail"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
		terminal.openErr = errors.New("open failed")

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); spawnErrorCode(err) != ErrCodeAgentShowFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || !found || row.TmuxWindowId != "@7" || row.TmuxWindowName != "ticketbox-live" {
			t.Fatalf("row after failure = %+v found=%v err=%v, want kept @7 target", row, found, err)
		}

		terminal.openErr = nil
		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); err != nil {
			t.Fatalf("retry attach: %v", err)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills after retry = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		want := []string{launcher.tmuxPath, "dev", "@7", launcher.tmuxPath, "dev", "@7"}
		if !slices.Equal(terminal.calls, want) {
			t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
		}
	})

	t.Run("activate client failure on live recorded target", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		sessionId := "ses_focus_activate_fail"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
		launcher.clients = []string{"ttys001"}
		terminal.activateErr = errors.New("activate failed")

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); spawnErrorCode(err) != ErrCodeAgentShowFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || !found || row.TmuxWindowId != "@7" {
			t.Fatalf("row after failure = %+v found=%v err=%v, want kept @7 target", row, found, err)
		}

		terminal.activateErr = nil
		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); err != nil {
			t.Fatalf("retry attach: %v", err)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills after retry = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		if want := []string{"ttys001", "ttys001"}; !slices.Equal(terminal.activateCalls, want) {
			t.Fatalf("activate calls = %q, want %q", terminal.activateCalls, want)
		}
	})

	t.Run("process window bind focus failure keeps bound target", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		sessionId := "ses_focus_process_fail"
		seedDetachedHomeAgentChat(t, rail, db, sessionId, "ticketbox")
		launcher.processes = []AgentProcess{{
			Pid: 78, Tty: "ttys078",
			Args: "/fake/bin/opencode --session " + sessionId,
		}}
		launcher.agentWindows = []AgentWindow{{
			Session: "dev", WindowId: "@proc", WindowName: "ticketbox-proc",
			Panes: []AgentPane{{Pid: 78, Tty: "ttys078"}},
		}}
		terminal.openErr = errors.New("open failed")

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); spawnErrorCode(err) != ErrCodeAgentShowFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || !found || row.Home != "ticketbox" || row.TmuxSession != "dev" ||
			row.TmuxWindowId != "@proc" || row.TmuxWindowName != "ticketbox-proc" {
			t.Fatalf("row after failure = %+v found=%v err=%v, want bound dev/@proc/ticketbox-proc", row, found, err)
		}

		terminal.openErr = nil
		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); err != nil {
			t.Fatalf("retry attach: %v", err)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills after retry = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		want := []string{launcher.tmuxPath, "dev", "@proc", launcher.tmuxPath, "dev", "@proc"}
		if !slices.Equal(terminal.calls, want) {
			t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
		}
	})
}

func TestAttachAgentChatTmuxRejectsNilTerminalForLiveWindow(t *testing.T) {
	t.Run("live recorded target", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		sessionId := "ses_nil_terminal_recorded"
		if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
			TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
		}); err != nil {
			t.Fatalf("create home Agent Chat: %v", err)
		}
		launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker()); spawnErrorCode(err) != ErrCodeAgentShowFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || !found || row.TmuxWindowId != "@7" {
			t.Fatalf("row = %+v found=%v err=%v, want unchanged @7 target", row, found, err)
		}
	})

	t.Run("live process window", func(t *testing.T) {
		rail, db, launcher, terminal := newAgentSpawnFixture(t)
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		sessionId := "ses_nil_terminal_process"
		seedDetachedHomeAgentChat(t, rail, db, sessionId, "ticketbox")
		launcher.processes = []AgentProcess{{
			Pid: 79, Tty: "ttys079",
			Args: "/fake/bin/opencode --session " + sessionId,
		}}
		launcher.agentWindows = []AgentWindow{{
			Session: "dev", WindowId: "@proc", WindowName: "ticketbox-proc",
			Panes: []AgentPane{{Pid: 79, Tty: "ttys079"}},
		}}

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, nil, NewChecker()); spawnErrorCode(err) != ErrCodeAgentShowFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentShowFailed)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
		row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
		if err != nil || !found || row.Home != "ticketbox" || row.TmuxSession != "dev" ||
			row.TmuxWindowId != "@proc" || row.TmuxWindowName != "ticketbox-proc" {
			t.Fatalf("row = %+v found=%v err=%v, want bound dev/@proc/ticketbox-proc with home ticketbox", row, found, err)
		}

		if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); err != nil {
			t.Fatalf("retry attach: %v", err)
		}
		if want := []string{launcher.tmuxPath, "dev", "@proc"}; !slices.Equal(terminal.calls, want) {
			t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills after retry = %+v/%v, want none", launcher.windows, launcher.killCalls)
		}
	})
}

func TestAttachAgentChatTmuxBindsSpawnTargetWhenProcessWindowFound(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	tk := createSpawnFixtureTicket(t, rail, db, "Process spawn bind")
	res := spawnFixture(t, rail, db, launcher, tk.RecordId)
	if _, err := ticket.ObserveAgentChatSession(rail, db, res.SessionId); err != nil {
		t.Fatalf("ObserveAgentChatSession: %v", err)
	}
	launcher.windows = nil
	launcher.processes = []AgentProcess{{
		Pid: 88, Tty: "ttys088",
		Args: "/fake/bin/opencode --session " + res.SessionId,
	}}
	launcher.agentWindows = []AgentWindow{{
		Session: "dev", WindowId: "@proc", WindowName: "ticketbox-proc",
		Panes: []AgentPane{{Pid: 88, Tty: "ttys088"}},
	}}
	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	t.Cleanup(unsubscribe)

	if _, err := AttachAgentChatTmux(rail, db, res.SessionId, launcher, terminal, NewChecker()); err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
	if want := []string{launcher.tmuxPath, "dev", "@proc"}; !slices.Equal(terminal.calls, want) {
		t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
	}
	spawns := agentSpawnRows(t, db)
	if len(spawns) != 1 || spawns[0].TmuxSession != "dev" || spawns[0].TmuxWindowId != "@proc" || spawns[0].TmuxWindowName != "ticketbox-proc" {
		t.Fatalf("Agent Spawn rows = %+v, want one dev/@proc/ticketbox-proc target", spawns)
	}
	requireAgentChatChange(t, changes, res.SessionId)
}

func TestAttachAgentChatTmuxFocusesLiveRecordedTargetWhenProcessListingFails(t *testing.T) {
	rail, db, launcher, terminal := newAgentSpawnFixture(t)
	if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	sessionId := "ses_process_list_fallback"
	if err := ticket.CreateHomeAgentChat(rail, db, ticket.CreateHomeAgentChatParam{
		SessionId: sessionId, Agent: AgentOpencode, Home: "ticketbox",
		TmuxSession: "dev", TmuxWindowId: "@7", TmuxWindowName: "ticketbox-live",
	}); err != nil {
		t.Fatalf("create home Agent Chat: %v", err)
	}
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-live"}}
	launcher.listProcessesErr = errors.New("ps failed")

	if _, err := AttachAgentChatTmux(rail, db, sessionId, launcher, terminal, NewChecker()); err != nil {
		t.Fatalf("AttachAgentChatTmux: %v", err)
	}
	if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %+v/%v, want none", launcher.windows, launcher.killCalls)
	}
	if want := []string{launcher.tmuxPath, "dev", "@7"}; !slices.Equal(terminal.calls, want) {
		t.Fatalf("terminal calls = %q, want %q", terminal.calls, want)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil || !found || row.TmuxSession != "dev" || row.TmuxWindowId != "@7" || row.TmuxWindowName != "ticketbox-live" {
		t.Fatalf("row = %+v found=%v err=%v, want unchanged dev/@7/ticketbox-live", row, found, err)
	}
}
