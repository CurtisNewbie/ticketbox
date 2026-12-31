// Seam: Worker domain/service — claim eligibility, ordering, attached-ticket skip, atomic
// Ready-to-Followed claim, dedicated tmux session naming, launch window and exact worker prompt.
package worker

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

type fakeWorkerLauncher struct {
	mu               sync.Mutex
	tmuxPath         string
	opencodePath     string
	resolveErr       error
	listWindowsErr   error
	sessions         []spawn.Session
	windows          []spawn.WindowRequest
	agentWindows     []spawn.AgentWindow
	newWindowErr     error
	newWindowEntered chan<- struct{}
	newWindowRelease <-chan struct{}
	nextWindow       int
	killCalls        []string
	killSessionCalls []string
	sessionNames     map[string]bool
	processes        []spawn.AgentProcess
}

func newFakeWorkerLauncher() *fakeWorkerLauncher {
	return &fakeWorkerLauncher{
		tmuxPath:     "/fake/bin/tmux",
		opencodePath: "/fake/bin/opencode",
		sessionNames: map[string]bool{},
	}
}

func (f *fakeWorkerLauncher) ResolveBinary(tool string) (string, error) {
	if f.resolveErr != nil {
		return "", f.resolveErr
	}
	if tool == "tmux" {
		return f.tmuxPath, nil
	}
	if tool == "opencode" {
		return f.opencodePath, nil
	}
	return "", fmt.Errorf("unknown tool %s", tool)
}

func (f *fakeWorkerLauncher) ListSessions(string) ([]spawn.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]spawn.Session(nil), f.sessions...), nil
}

func (f *fakeWorkerLauncher) NewWindow(req spawn.WindowRequest) (string, error) {
	return f.NewSessionWindow(req)
}

func (f *fakeWorkerLauncher) NewSessionWindow(req spawn.WindowRequest) (string, error) {
	if f.newWindowEntered != nil {
		f.newWindowEntered <- struct{}{}
	}
	if f.newWindowRelease != nil {
		<-f.newWindowRelease
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.windows = append(f.windows, req)
	if f.newWindowErr != nil {
		return "", f.newWindowErr
	}
	f.nextWindow++
	id := fmt.Sprintf("@w%d", f.nextWindow)
	f.sessionNames[req.Session] = true
	f.agentWindows = append(f.agentWindows, spawn.AgentWindow{
		Session: req.Session, WindowId: id, WindowName: req.WindowName,
	})
	return id, nil
}

func (f *fakeWorkerLauncher) ListWindows(string) ([]spawn.AgentWindow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listWindowsErr != nil {
		return nil, f.listWindowsErr
	}
	return append([]spawn.AgentWindow(nil), f.agentWindows...), nil
}

func (f *fakeWorkerLauncher) ListProcesses() ([]spawn.AgentProcess, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]spawn.AgentProcess(nil), f.processes...), nil
}

func (f *fakeWorkerLauncher) ListClients(string) ([]string, error) {
	return nil, nil
}

func (f *fakeWorkerLauncher) SelectWindow(string, string, string) error {
	return nil
}

func (f *fakeWorkerLauncher) SwitchClient(string, string, string) error {
	return nil
}

func (f *fakeWorkerLauncher) KillWindow(tmuxPath, windowId string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.killCalls = append(f.killCalls, windowId)
	windows := make([]spawn.AgentWindow, 0, len(f.agentWindows))
	for _, window := range f.agentWindows {
		if window.WindowId != windowId {
			windows = append(windows, window)
		}
	}
	f.agentWindows = windows
	return nil
}

func (f *fakeWorkerLauncher) KillSession(tmuxPath, session string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.killSessionCalls = append(f.killSessionCalls, session)
	delete(f.sessionNames, session)
	return nil
}

func (f *fakeWorkerLauncher) removeWindow(windowId string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	windows := make([]spawn.AgentWindow, 0, len(f.agentWindows))
	for _, window := range f.agentWindows {
		if window.WindowId != windowId {
			windows = append(windows, window)
		}
	}
	f.agentWindows = windows
}

func (f *fakeWorkerLauncher) lastWindow(t *testing.T) spawn.WindowRequest {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.windows) == 0 {
		t.Fatal("no window created")
	}
	return f.windows[len(f.windows)-1]
}

func createWorkerTicket(t *testing.T, rail miso.Rail, db *gorm.DB, home, title, status string) ticket.Entry {
	t.Helper()
	trimmedHome := strings.TrimSpace(home)
	opt, found, err := homeoption.FindActiveByName(rail, db, trimmedHome)
	if err != nil {
		t.Fatalf("find home option for home %q: %v", home, err)
	}
	if found {
		entry, err := ticket.Create(rail, db, ticket.CreateParam{
			Title: title, Home: opt.Name, Description: "d", Status: status,
		})
		if err != nil {
			t.Fatalf("create ticket %q: %v", title, err)
		}
		if trimmedHome != opt.Name {
			if err := db.Exec("UPDATE "+ticket.TableTicket+" SET home = ? WHERE record_id = ?", trimmedHome, entry.RecordId).Error; err != nil {
				t.Fatalf("set historical ticket home %q: %v", trimmedHome, err)
			}
			entry.Home = trimmedHome
		}
		return entry
	}
	zero := 0
	tk := ticket.Ticket{
		RecordId: idutil.New(), Title: title, Home: trimmedHome, Description: "d", Status: status,
		CommentCount: &zero, LastReadCommentCount: &zero,
	}
	if err := db.Create(&tk).Error; err != nil {
		t.Fatalf("seed historical ticket %q: %v", title, err)
	}
	return ticket.Entry{RecordId: tk.RecordId, Title: tk.Title, Home: tk.Home, Description: tk.Description, Status: tk.Status}
}

func settleTickets() {
	time.Sleep(5 * time.Millisecond)
}

const testBuiltinPrompt = "This session is initiated by Ticketbox. Follow the ticketbox skill to manage the session conversation. When you create or use a worktree, or modify another repository, report its directory to Ticketbox with the ticketbox skill so Branch diff can include it."

func expectedWorkerPrompt(home, ticketId, ticketTitle, sessionId, extraPrompt string) string {
	lines := []string{
		testBuiltinPrompt,
		fmt.Sprintf("You are the Ticketbox Worker for Home %q. Work on ticket %s (%s). The ticket is already Followed with followed remark session=%s; do not move it to Followed.", home, ticketId, ticketTitle, sessionId),
		"Load the ticketbox skill and the dev-flow skill. Before you start, follow dev-flow strictly: determine which lane to follow, grill the ticket with the user, and confirm the lane and plan with the user. Do not start work until the user confirms. Read the ticket description and its comments newest first, then implement, test and verify the ticket in the Home Option path.",
		"Rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).",
		"Commit the verified change on its branch and append a concise handover comment to the ticket. Keep the ticket Followed and stop this turn without calling finish; the Worker keeps the session while the ticket stays Followed and waits for the user's review.",
		fmt.Sprintf(`Only after the code is merged and the user explicitly agrees that the task is done, move the ticket to done with the required remark and call POST /ticket/agent/session/finish with {"id":"%s","sessionId":"%s","reason":"<short reason>"} so the Worker releases this session. Do not move the ticket to done or call finish earlier. Never move a completed ticket back to ready; hand it back to ready only when the user agrees the task is not done (for example wrong, unclear, blocked or already solved), and confirm with the user first. If the ticket leaves Followed, stop without calling finish; the Worker closes the session when the ticket leaves Followed. Do not call finish while still working, and do not change the ticket status only to finish.`, ticketId, sessionId),
		"After finish, the Worker waits for this turn to become idle and then closes the tmux window; the Agent Chat remains viewable.",
	}
	if extraPrompt = strings.TrimSpace(extraPrompt); extraPrompt != "" {
		lines = append(lines, extraPrompt)
	}
	return strings.Join(lines, "\n")
}

func prioritizeWorkerTicket(t *testing.T, rail miso.Rail, db *gorm.DB, entry ticket.Entry, prioritized bool) ticket.Entry {
	t.Helper()
	value := prioritized
	updated, err := ticket.Update(rail, db, ticket.UpdateParam{
		RecordId: entry.RecordId, Title: entry.Title, Home: entry.Home, Description: entry.Description,
		Prioritized: &value,
	})
	if err != nil {
		t.Fatalf("set prioritized=%v on ticket %q: %v", prioritized, entry.Title, err)
	}
	return updated
}

func TestWorkerClaimsPrioritizedReadyTicketsFirstOldestFirstAndKeepsEligibility(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())

	deleted := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized deleted", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, deleted, true)
	if _, err := ticket.Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("delete prioritized ticket: %v", err)
	}
	attached := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized attached", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, attached, true)
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{attached.RecordId}, Agent: spawn.AgentOpencode, SessionId: "ses_manual",
		TmuxSession: "dev", TmuxWindowId: "@manual", TmuxWindowName: "manual",
	}); err != nil {
		t.Fatalf("attach prioritized ticket: %v", err)
	}
	otherHome := createWorkerTicket(t, rail, db, "other", "Prioritized other home", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, otherHome, true)
	followed := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized followed", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, followed, true)
	if _, err := ticket.Transition(rail, db, followed.RecordId, ticket.StatusFollowed, "manual"); err != nil {
		t.Fatalf("follow prioritized ticket: %v", err)
	}
	draft := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized draft", ticket.StatusDraft)
	prioritizeWorkerTicket(t, rail, db, draft, true)

	settleTickets()
	oldNormal := createWorkerTicket(t, rail, db, "ticketbox", "Old normal", ticket.StatusReady)
	settleTickets()
	secondNormal := createWorkerTicket(t, rail, db, " TICKETBOX ", "Second normal", ticket.StatusReady)
	settleTickets()
	prioritizedOld := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized old", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, prioritizedOld, true)
	settleTickets()
	prioritizedNew := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized new", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, prioritizedNew, true)

	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || list.Workers[0].QueuedCount != 4 ||
		list.Workers[0].NextTicket == nil || list.Workers[0].NextTicket.ID != prioritizedOld.RecordId {
		t.Fatalf("worker before start = %+v, want queued 4 and next prioritized old", list.Workers)
	}

	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if len(started.CurrentTickets) != 1 || started.CurrentTickets[0].ID != prioritizedOld.RecordId {
		t.Fatalf("started currentTickets = %+v, want prioritized old %s", started.CurrentTickets, prioritizedOld.RecordId)
	}
	if started.QueuedCount != 3 || started.NextTicket == nil || started.NextTicket.ID != prioritizedNew.RecordId {
		t.Fatalf("started queue = %d %+v, want queued 3 and next prioritized new", started.QueuedCount, started.NextTicket)
	}
	claimed, err := ticket.Get(rail, db, prioritizedOld.RecordId)
	if err != nil {
		t.Fatalf("Get claimed ticket: %v", err)
	}
	if !claimed.Prioritized {
		t.Fatalf("claimed prioritized = %v, want true", claimed.Prioritized)
	}

	steps := []struct {
		current         ticket.Entry
		expectedCurrent *ticket.Entry
		expectedNext    *ticket.Entry
		queue           int
	}{
		{prioritizedOld, &prioritizedNew, &oldNormal, 2},
		{prioritizedNew, &oldNormal, &secondNormal, 1},
		{oldNormal, &secondNormal, nil, 0},
	}
	for _, step := range steps {
		if _, err := ticket.Transition(rail, db, step.current.RecordId, ticket.StatusDone, "done"); err != nil {
			t.Fatalf("transition %s done: %v", step.current.Title, err)
		}
		if err := svc.Reconcile(rail, db); err != nil {
			t.Fatalf("Reconcile: %v", err)
		}
		list, err := svc.List(rail, db, 0, 0)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list.Workers) != 1 {
			t.Fatalf("workers after %s = %+v, want one worker", step.current.Title, list.Workers)
		}
		currentTickets := list.Workers[0].CurrentTickets
		if step.expectedCurrent == nil {
			if len(currentTickets) != 0 {
				t.Fatalf("current tickets after %s = %+v, want none", step.current.Title, currentTickets)
			}
		} else if len(currentTickets) != 1 || currentTickets[0].ID != step.expectedCurrent.RecordId {
			t.Fatalf("current tickets after %s = %+v, want %s", step.current.Title, currentTickets, step.expectedCurrent.Title)
		}
		if list.Workers[0].QueuedCount != step.queue {
			t.Fatalf("queued count after %s = %d, want %d", step.current.Title, list.Workers[0].QueuedCount, step.queue)
		}
		next := list.Workers[0].NextTicket
		if step.expectedNext == nil {
			if next != nil {
				t.Fatalf("next ticket after %s = %+v, want nil", step.current.Title, next)
			}
		} else if next == nil || next.ID != step.expectedNext.RecordId {
			t.Fatalf("next ticket after %s = %+v, want %s", step.current.Title, next, step.expectedNext.Title)
		}
		done, err := ticket.Get(rail, db, step.current.RecordId)
		if err != nil {
			t.Fatalf("Get done ticket: %v", err)
		}
		wantPrioritized := step.current.RecordId == prioritizedOld.RecordId || step.current.RecordId == prioritizedNew.RecordId
		if done.Prioritized != wantPrioritized {
			t.Fatalf("%s prioritized after Done = %v, want %v", step.current.Title, done.Prioritized, wantPrioritized)
		}
	}
}

func TestWorkerStartClaimsOldestEligibleTicketWithExactPromptAndDedicatedSession(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	workDir := t.TempDir()
	opt := createWorkerHomeOption(t, rail, db, "Ticketbox", workDir)
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: "Ticketbox", AbsolutePath: workDir, ExtraPrompt: "  Follow Home rules  ",
	}); err != nil {
		t.Fatalf("update home option prompt: %v", err)
	}

	draft := createWorkerTicket(t, rail, db, "ticketbox", "Draft", ticket.StatusDraft)
	followed := createWorkerTicket(t, rail, db, "ticketbox", "Followed", ticket.StatusReady)
	if _, err := ticket.Transition(rail, db, followed.RecordId, ticket.StatusFollowed, "manual"); err != nil {
		t.Fatalf("follow ticket: %v", err)
	}
	done := createWorkerTicket(t, rail, db, "ticketbox", "Done", ticket.StatusReady)
	if _, err := ticket.Transition(rail, db, done.RecordId, ticket.StatusFollowed, "manual"); err != nil {
		t.Fatalf("follow done ticket: %v", err)
	}
	if _, err := ticket.Transition(rail, db, done.RecordId, ticket.StatusDone, "done"); err != nil {
		t.Fatalf("done ticket: %v", err)
	}
	closed := createWorkerTicket(t, rail, db, "ticketbox", "Closed", ticket.StatusReady)
	if _, err := ticket.Transition(rail, db, closed.RecordId, ticket.StatusClosed, ""); err != nil {
		t.Fatalf("close ticket: %v", err)
	}
	deleted := createWorkerTicket(t, rail, db, "ticketbox", "Deleted", ticket.StatusReady)
	if _, err := ticket.Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}
	attached := createWorkerTicket(t, rail, db, "ticketbox", "Attached", ticket.StatusReady)
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{attached.RecordId}, Agent: spawn.AgentOpencode, SessionId: "ses_manual",
		TmuxSession: "dev", TmuxWindowId: "@manual", TmuxWindowName: "manual",
	}); err != nil {
		t.Fatalf("attach ticket: %v", err)
	}
	otherHome := createWorkerTicket(t, rail, db, "other", "Other home", ticket.StatusReady)

	settleTickets()
	older := createWorkerTicket(t, rail, db, " TICKETBOX ", "Old title", ticket.StatusReady)
	settleTickets()
	newer := createWorkerTicket(t, rail, db, "ticketbox", "New title", ticket.StatusReady)
	if otherHome.RecordId == "" || draft.RecordId == "" {
		t.Fatal("fixture tickets were not created")
	}

	launcher := newFakeWorkerLauncher()
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, nil)
	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if started.State != StateRunning || !started.Started || started.Draining {
		t.Fatalf("started entry = %+v, want running started not draining", started)
	}
	if len(started.CurrentTickets) != 1 || started.CurrentTickets[0].ID != older.RecordId || started.CurrentTickets[0].Title != "Old title" || started.CurrentTickets[0].Status != ticket.StatusFollowed {
		t.Fatalf("currentTickets = %+v, want claimed oldest ticket %s", started.CurrentTickets, older.RecordId)
	}
	if started.QueuedCount != 1 || started.NextTicket == nil || started.NextTicket.ID != newer.RecordId || started.NextTicket.Title != "New title" {
		t.Fatalf("queue = %d %+v, want newer ticket queued", started.QueuedCount, started.NextTicket)
	}

	claimed, err := ticket.Get(rail, db, older.RecordId)
	if err != nil {
		t.Fatalf("Get claimed ticket: %v", err)
	}
	if claimed.Status != ticket.StatusFollowed {
		t.Fatalf("claimed status = %q, want followed", claimed.Status)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	if sessionId == "" || claimed.FollowedRemark != "session="+sessionId || !strings.HasPrefix(sessionId, "ses_") {
		t.Fatalf("followed remark = %q, want session=<ses_...>", claimed.FollowedRemark)
	}
	if claimed.AgentChatSessionId != sessionId {
		t.Fatalf("AgentChatSessionId = %q, want %q", claimed.AgentChatSessionId, sessionId)
	}
	attachment, attachedFound, err := ticket.FindAgentSpawn(rail, db, older.RecordId)
	if err != nil || !attachedFound {
		t.Fatalf("FindAgentSpawn = %+v, %v, %v; want agent attachment", attachment, attachedFound, err)
	}
	if attachment.Agent != spawn.AgentOpencode || attachment.SessionId != sessionId {
		t.Fatalf("attachment = %+v, want opencode session %s", attachment, sessionId)
	}
	wantSession := "ticketbox-worker-Ticketbox-" + opt.RecordId[len(opt.RecordId)-8:]
	if attachment.TmuxSession != wantSession {
		t.Fatalf("dedicated tmux session = %q, want %q", attachment.TmuxSession, wantSession)
	}

	window := launcher.lastWindow(t)
	if window.Session != wantSession {
		t.Fatalf("window session = %q, want %q", window.Session, wantSession)
	}
	if window.WorkDir != workDir {
		t.Fatalf("window workdir = %q, want %q", window.WorkDir, workDir)
	}
	if window.Command != spawn.NewChatWindowCommand {
		t.Fatalf("window command = %q, want %q", window.Command, spawn.NewChatWindowCommand)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + sessionId,
	}
	if !slices.Equal(window.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", window.Env, wantEnv)
	}
	creates, prompts, _ := oc.snapshot()
	if len(creates) != 1 || creates[0].sessionId != sessionId || creates[0].workDir != workDir {
		t.Fatalf("session creates = %+v, want one for %s in %s", creates, sessionId, workDir)
	}
	wantPrompt := expectedWorkerPrompt("Ticketbox", older.RecordId, "Old title", sessionId, "Follow Home rules")
	if len(prompts) != 1 || prompts[0].sessionId != sessionId || prompts[0].text != wantPrompt {
		t.Fatalf("prompts = %+v, want exact Worker prompt for %s", prompts, sessionId)
	}
	if attachment.TmuxWindowId != "@w1" || attachment.TmuxWindowName != window.WindowName || window.WindowName == "" {
		t.Fatalf("attachment window = %+v, request window name %q, want @w1", attachment, window.WindowName)
	}

	for _, untouched := range []struct {
		id     string
		status string
	}{
		{draft.RecordId, ticket.StatusDraft},
		{followed.RecordId, ticket.StatusFollowed},
		{done.RecordId, ticket.StatusDone},
		{closed.RecordId, ticket.StatusClosed},
		{attached.RecordId, ticket.StatusReady},
		{otherHome.RecordId, ticket.StatusReady},
		{newer.RecordId, ticket.StatusReady},
	} {
		entry, err := ticket.Get(rail, db, untouched.id)
		if err != nil {
			t.Fatalf("Get untouched %s: %v", untouched.id, err)
		}
		if entry.Status != untouched.status {
			t.Fatalf("untouched ticket %s status = %q, want %q", untouched.id, entry.Status, untouched.status)
		}
	}
}

func TestWorkerPromptOmitsEmptyExtraPrompt(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Only ticket", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc, oc := newTestWorkerServiceWithOpenCode(launcher, nil)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	claimed, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	wantPrompt := expectedWorkerPrompt("ticketbox", tk.RecordId, "Only ticket", sessionId, "")
	_, prompts, _ := oc.snapshot()
	if len(prompts) != 1 || prompts[0].text != wantPrompt {
		t.Fatalf("prompts = %+v, want exact prompt %q", prompts, wantPrompt)
	}
}

func TestWorkerConcurrentReconcileClaimsTicketOnce(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Racy", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := ticket.Create(rail, db, ticket.CreateParam{Title: "next", Home: "ticketbox", Description: "d", Status: ticket.StatusReady}); err != nil {
		t.Fatalf("create next: %v", err)
	}
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err == nil {
		t.Fatal("manual transition of claimed ticket succeeded, want read-only followed")
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := svc.Reconcile(rail, db); err != nil {
				t.Errorf("Reconcile: %v", err)
			}
		}()
	}
	wg.Wait()
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 1 {
		t.Fatalf("windows = %d, want exactly one claimed session", windowCount)
	}
}
