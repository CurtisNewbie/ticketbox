// Seam: Worker domain/service — concurrent Worker slots, capacity rechecks, per-session
// lifecycle, restart reconcile and Worker entry contract against temporary SQLite, real temporary
// Git repositories and fake launch/status/probe fixtures.
package worker

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func createGitWorkerHome(t *testing.T, rail miso.Rail, db *gorm.DB, name string, maxWorkers int) (homeoption.Entry, string, string) {
	t.Helper()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	return createWorkerHomeOptionFull(t, rail, db, name, repo, "", maxWorkers), root, repo
}

func workerSessionIdForTicket(t *testing.T, rail miso.Rail, db *gorm.DB, ticketId string) string {
	t.Helper()
	tk, err := ticket.Get(rail, db, ticketId)
	if err != nil {
		t.Fatalf("Get ticket %s: %v", ticketId, err)
	}
	sessionId := ticket.RemarkSessionId(tk.FollowedRemark)
	if sessionId == "" {
		t.Fatalf("ticket %s followed remark = %q, want session id", ticketId, tk.FollowedRemark)
	}
	return sessionId
}

func transitionAndFinishWorkerTicket(t *testing.T, rail miso.Rail, db *gorm.DB, svc *Service, ticketId, sessionId string, status *fakeWorkerStatus) {
	t.Helper()
	if _, err := ticket.Transition(rail, db, ticketId, ticket.StatusDone, "done"); err != nil {
		t.Fatalf("transition ticket %s done: %v", ticketId, err)
	}
	res, err := svc.Finish(rail, db, FinishParam{TicketId: ticketId, SessionId: sessionId, Reason: "done"})
	if err != nil || res.State != SessionStateFinishRequested {
		t.Fatalf("Finish ticket %s = %+v, %v; want finish_requested", ticketId, res, err)
	}
	if status != nil {
		status.set(sessionId, spawn.SessionStatusIdle)
	}
}

func workerEntryByHome(t *testing.T, rail miso.Rail, svc *Service, db *gorm.DB, homeOptionId string) Entry {
	t.Helper()
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range list.Workers {
		if entry.HomeOptionId == homeOptionId {
			return entry
		}
	}
	t.Fatalf("worker entry for Home Option %s not found in %+v", homeOptionId, list.Workers)
	return Entry{}
}

func workerWindowCount(launcher *fakeWorkerLauncher) int {
	launcher.mu.Lock()
	defer launcher.mu.Unlock()
	return len(launcher.windows)
}

func claimTicketFromEntry(entry ticket.Entry) ticket.Ticket {
	return ticket.Ticket{RecordId: entry.RecordId, Title: entry.Title, Home: entry.Home}
}

func activeHomeOptionForTest(t *testing.T, rail miso.Rail, db *gorm.DB, id string) homeoption.HomeOption {
	t.Helper()
	opt, err := loadActiveHomeOption(rail, db, id)
	if err != nil {
		t.Fatalf("load active Home Option %s: %v", id, err)
	}
	return opt
}

func TestWorkerSlotsFillToMaxWorkersInPriorityOldestOrderAndStayIdempotent(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, root, _ := createGitWorkerHome(t, rail, db, "Ticketbox", 3)
	other := createWorkerTicket(t, rail, db, "other", "Other home", ticket.StatusReady)
	normalOld := createWorkerTicket(t, rail, db, "ticketbox", "Old normal", ticket.StatusReady)
	settleTickets()
	prioritizedOld := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized old", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, prioritizedOld, true)
	settleTickets()
	prioritizedNew := createWorkerTicket(t, rail, db, "ticketbox", "Prioritized new", ticket.StatusReady)
	prioritizeWorkerTicket(t, rail, db, prioritizedNew, true)
	settleTickets()
	normalNew := createWorkerTicket(t, rail, db, "ticketbox", "New normal", ticket.StatusReady)

	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if started.State != StateRunning || !started.Started || started.Draining {
		t.Fatalf("started entry = %+v, want running started not draining", started)
	}
	if started.MaxWorkers != 3 || started.ActiveCount != 3 || started.QueuedCount != 1 || started.NextTicket == nil || started.NextTicket.ID != normalNew.RecordId {
		t.Fatalf("started counts = %+v, want max 3 active 3 queued 1 next normal new", started)
	}
	if len(started.CurrentTickets) != 3 {
		t.Fatalf("currentTickets = %+v, want 3", started.CurrentTickets)
	}
	gotCurrent := map[string]bool{}
	for _, current := range started.CurrentTickets {
		gotCurrent[current.ID] = true
		if current.Status != ticket.StatusFollowed {
			t.Fatalf("current ticket %+v status = %q, want followed", current, current.Status)
		}
	}
	for _, want := range []ticket.Entry{prioritizedOld, prioritizedNew, normalOld} {
		if !gotCurrent[want.RecordId] {
			t.Fatalf("currentTickets = %+v, missing %s", started.CurrentTickets, want.Title)
		}
	}
	claimedIds := map[string]bool{}
	for _, want := range []ticket.Entry{prioritizedOld, prioritizedNew, normalOld} {
		now, err := ticket.Get(rail, db, want.RecordId)
		if err != nil || now.Status != ticket.StatusFollowed {
			t.Fatalf("ticket %s after Start = %+v, %v; want followed", want.Title, now, err)
		}
		claimedIds[want.RecordId] = true
		short := want.RecordId[len(want.RecordId)-8:]
		info, err := os.Stat(filepath.Join(root, "repo-worker-"+short))
		if err != nil || !info.IsDir() {
			t.Fatalf("worktree for %s = %+v, %v; want directory", want.Title, info, err)
		}
		sessionId := workerSessionIdForTicket(t, rail, db, want.RecordId)
		for id := range claimedIds {
			if id != want.RecordId && sessionId == workerSessionIdForTicket(t, rail, db, id) {
				t.Fatalf("tickets %s and %s share session %s", want.RecordId, id, sessionId)
			}
		}
	}
	for _, untouched := range []struct {
		entry  ticket.Entry
		status string
	}{{normalNew, ticket.StatusReady}, {other, ticket.StatusReady}} {
		now, err := ticket.Get(rail, db, untouched.entry.RecordId)
		if err != nil || now.Status != untouched.status {
			t.Fatalf("untouched ticket %s = %+v, %v; want %s", untouched.entry.Title, now, err, untouched.status)
		}
	}
	launcher.mu.Lock()
	windowNames := make([]string, 0, len(launcher.windows))
	for _, window := range launcher.windows {
		windowNames = append(windowNames, window.WindowName)
	}
	launcher.mu.Unlock()
	wantNames := []string{"Ticketbox-Prioritized old", "Ticketbox-Prioritized new", "Ticketbox-Old normal"}
	if !slices.Equal(windowNames, wantNames) {
		t.Fatalf("window names = %v, want claim order %v", windowNames, wantNames)
	}

	again, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("second Start: %v", err)
	}
	if again.ActiveCount != 3 || len(again.CurrentTickets) != 3 || workerWindowCount(launcher) != 3 {
		t.Fatalf("second Start = %+v windows %d, want no duplicates", again, workerWindowCount(launcher))
	}
}

func TestWorkerStartAlreadyStartedFillsNewFreeSlotWithoutDuplicates(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if started.ActiveCount != 1 || started.MaxWorkers != 2 {
		t.Fatalf("started = %+v, want 1/2 slots", started)
	}
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	filled, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("second Start: %v", err)
	}
	if filled.ActiveCount != 2 || len(filled.CurrentTickets) != 2 || workerWindowCount(launcher) != 2 {
		t.Fatalf("filled = %+v windows %d, want 2 active windows", filled, workerWindowCount(launcher))
	}
	ids := []string{filled.CurrentTickets[0].ID, filled.CurrentTickets[1].ID}
	if !slices.Contains(ids, first.RecordId) || !slices.Contains(ids, second.RecordId) {
		t.Fatalf("currentTickets = %+v, want both tickets", filled.CurrentTickets)
	}
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil || workerWindowCount(launcher) != 2 {
		t.Fatalf("third Start err %v windows %d, want idempotent", err, workerWindowCount(launcher))
	}
}

func TestWorkerClaimValidationRechecksFreshMaxWorkersAndUnfinishedTicket(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
	one := 1
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: opt.AbsolutePath, MaxWorkers: &one,
	}); err != nil {
		t.Fatalf("lower maxWorkers: %v", err)
	}
	activeTicket := createWorkerTicket(t, rail, db, "ticketbox", "Active", ticket.StatusReady)
	if _, err := ticket.Transition(rail, db, activeTicket.RecordId, ticket.StatusFollowed, "manual"); err != nil {
		t.Fatalf("follow active ticket: %v", err)
	}
	now := atom.Now()
	if err := db.Create(&WorkerSession{
		RecordId: "rec_slot_existing", SessionId: "ses_slot_existing", HomeOptionId: opt.RecordId,
		Home: opt.Name, TicketId: activeTicket.RecordId, State: SessionStateActive, StartedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed active session: %v", err)
	}
	candidate := createWorkerTicket(t, rail, db, "ticketbox", "Candidate", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	staleOpt := activeHomeOptionForTest(t, rail, db, opt.RecordId)
	staleOpt.MaxWorkers = 2
	claimed, err := svc.claimTicketLocked(rail, db, staleOpt, claimTicketFromEntry(candidate))
	if err != nil {
		t.Fatalf("claimTicketLocked full slot: %v", err)
	}
	if claimed || workerWindowCount(launcher) != 0 {
		t.Fatalf("claim at cap claimed %v windows %d, want rejected by fresh maxWorkers", claimed, workerWindowCount(launcher))
	}
	after, err := ticket.Get(rail, db, candidate.RecordId)
	if err != nil || after.Status != ticket.StatusReady {
		t.Fatalf("candidate after rejected claim = %+v, %v; want ready", after, err)
	}

	two := 2
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: opt.AbsolutePath, MaxWorkers: &two,
	}); err != nil {
		t.Fatalf("raise maxWorkers: %v", err)
	}
	freshOpt := activeHomeOptionForTest(t, rail, db, opt.RecordId)
	claimed, err = svc.claimTicketLocked(rail, db, freshOpt, claimTicketFromEntry(candidate))
	if err != nil || !claimed {
		t.Fatalf("claim with free slot = %v, %v; want claimed", claimed, err)
	}
	other := createWorkerTicket(t, rail, db, "ticketbox", "Other candidate", ticket.StatusReady)
	byTicket := createWorkerTicket(t, rail, db, "ticketbox", "Duplicated ticket", ticket.StatusReady)
	if _, err := ticket.Transition(rail, db, byTicket.RecordId, ticket.StatusFollowed, "manual"); err != nil {
		t.Fatalf("follow duplicated ticket: %v", err)
	}
	if err := db.Create(&WorkerSession{
		RecordId: "rec_ticket_existing", SessionId: "ses_ticket_existing", HomeOptionId: opt.RecordId,
		Home: opt.Name, TicketId: byTicket.RecordId, State: SessionStateActive, StartedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed ticket session: %v", err)
	}
	if _, err := ticket.Transition(rail, db, byTicket.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("return duplicated ticket ready: %v", err)
	}
	four := 4
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: opt.AbsolutePath, MaxWorkers: &four,
	}); err != nil {
		t.Fatalf("raise maxWorkers to 4: %v", err)
	}
	freshOpt = activeHomeOptionForTest(t, rail, db, opt.RecordId)
	claimed, err = svc.claimTicketLocked(rail, db, freshOpt, claimTicketFromEntry(byTicket))
	if err != nil || claimed {
		t.Fatalf("claim ticket with unfinished session = %v, %v; want rejected", claimed, err)
	}
	claimed, err = svc.claimTicketLocked(rail, db, freshOpt, claimTicketFromEntry(other))
	if err != nil || !claimed {
		t.Fatalf("claim other candidate = %v, %v; want claimed", claimed, err)
	}
}

func TestWorkerSlotsNeverExceedMaxWorkersUnderConcurrentStart(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
	for i := 0; i < 5; i++ {
		createWorkerTicket(t, rail, db, "ticketbox", "Ticket", ticket.StatusReady)
		settleTickets()
	}
	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)
	errsCh := make(chan error, 4)
	for i := 0; i < 4; i++ {
		go func() {
			_, err := svc.Start(rail, db, opt.RecordId)
			errsCh <- err
		}()
	}
	for i := 0; i < 4; i++ {
		if err := <-errsCh; err != nil {
			t.Fatalf("concurrent Start: %v", err)
		}
	}
	entry := workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.ActiveCount != 2 || len(entry.CurrentTickets) != 2 || entry.MaxWorkers != 2 {
		t.Fatalf("entry = %+v, want exactly 2 active sessions", entry)
	}
	if windows := workerWindowCount(launcher); windows != 2 {
		t.Fatalf("windows = %d, want exactly 2 claimed sessions", windows)
	}
	if entry.QueuedCount != 3 {
		t.Fatalf("queued = %d, want 3 remaining", entry.QueuedCount)
	}
}

func TestWorkerMaxWorkersRaiseFillsSlotsAndLowerOnlyLimitsFutureClaims(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 1)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	settleTickets()
	third := createWorkerTicket(t, rail, db, "ticketbox", "Third", ticket.StatusReady)
	settleTickets()
	fourth := createWorkerTicket(t, rail, db, "ticketbox", "Fourth", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)

	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if started.ActiveCount != 1 || started.MaxWorkers != 1 || len(started.CurrentTickets) != 1 || started.CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("started = %+v, want only first", started)
	}
	two := 2
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: opt.AbsolutePath, MaxWorkers: &two,
	}); err != nil {
		t.Fatalf("raise maxWorkers to 2: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile raise 2: %v", err)
	}
	entry := workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.MaxWorkers != 2 || entry.ActiveCount != 2 || len(entry.CurrentTickets) != 2 || workerWindowCount(launcher) != 2 {
		t.Fatalf("after raise 2 = %+v windows %d, want second claimed", entry, workerWindowCount(launcher))
	}
	three := 3
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: opt.AbsolutePath, MaxWorkers: &three,
	}); err != nil {
		t.Fatalf("raise maxWorkers to 3: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile raise 3: %v", err)
	}
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.MaxWorkers != 3 || entry.ActiveCount != 3 || entry.QueuedCount != 1 || workerWindowCount(launcher) != 3 {
		t.Fatalf("after raise 3 = %+v windows %d, want third claimed and fourth queued", entry, workerWindowCount(launcher))
	}
	fourthNow, err := ticket.Get(rail, db, fourth.RecordId)
	if err != nil || fourthNow.Status != ticket.StatusReady {
		t.Fatalf("fourth after raise 3 = %+v, %v; want ready", fourthNow, err)
	}

	one := 1
	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: opt.AbsolutePath, MaxWorkers: &one,
	}); err != nil {
		t.Fatalf("lower maxWorkers to 1: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile lower 1: %v", err)
	}
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.MaxWorkers != 1 || entry.ActiveCount != 3 || len(entry.CurrentTickets) != 3 || workerWindowCount(launcher) != 3 {
		t.Fatalf("after lower 1 = %+v windows %d, want active sessions untouched", entry, workerWindowCount(launcher))
	}

	sessions := map[string]string{
		first.RecordId:  workerSessionIdForTicket(t, rail, db, first.RecordId),
		second.RecordId: workerSessionIdForTicket(t, rail, db, second.RecordId),
		third.RecordId:  workerSessionIdForTicket(t, rail, db, third.RecordId),
	}
	for _, ticketId := range []string{third.RecordId, second.RecordId} {
		transitionAndFinishWorkerTicket(t, rail, db, svc, ticketId, sessions[ticketId], status)
		if err := svc.Reconcile(rail, db); err != nil {
			t.Fatalf("Reconcile after finishing one above limit: %v", err)
		}
		entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
		if entry.ActiveCount != map[string]int{third.RecordId: 2, second.RecordId: 1}[ticketId] || workerWindowCount(launcher) != 3 {
			t.Fatalf("after finishing %s = %+v windows %d, want no claim until below maxWorkers", ticketId, entry, workerWindowCount(launcher))
		}
		fourthNow, err := ticket.Get(rail, db, fourth.RecordId)
		if err != nil || fourthNow.Status != ticket.StatusReady {
			t.Fatalf("fourth while at cap = %+v, %v; want ready", fourthNow, err)
		}
	}
	transitionAndFinishWorkerTicket(t, rail, db, svc, first.RecordId, sessions[first.RecordId], status)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile below cap: %v", err)
	}
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.ActiveCount != 1 || len(entry.CurrentTickets) != 1 || entry.CurrentTickets[0].ID != fourth.RecordId || workerWindowCount(launcher) != 4 {
		t.Fatalf("after finishing below cap = %+v windows %d, want fourth claimed", entry, workerWindowCount(launcher))
	}
}

func TestWorkerStopDrainsAllSessionsAndStartDuringDrainRejected(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	settleTickets()
	third := createWorkerTicket(t, rail, db, "ticketbox", "Third", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	stopped, err := svc.Stop(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if stopped.Started || !stopped.Draining || stopped.State != StateRunning || stopped.ActiveCount != 2 || stopped.MaxWorkers != 2 || len(stopped.CurrentTickets) != 2 {
		t.Fatalf("stopped draining = %+v, want 2 draining sessions", stopped)
	}
	if _, err := svc.Start(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeWorkerDraining {
		t.Fatalf("Start during drain error = %v, want %s", err, ErrCodeWorkerDraining)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile draining: %v", err)
	}
	if windows := workerWindowCount(launcher); windows != 2 {
		t.Fatalf("windows while draining = %d, want no new claim", windows)
	}
	firstSession := workerSessionIdForTicket(t, rail, db, first.RecordId)
	secondSession := workerSessionIdForTicket(t, rail, db, second.RecordId)
	transitionAndFinishWorkerTicket(t, rail, db, svc, first.RecordId, firstSession, status)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile after first drain finish: %v", err)
	}
	entry := workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.Started || !entry.Draining || entry.ActiveCount != 1 || len(entry.CurrentTickets) != 1 || entry.CurrentTickets[0].ID != second.RecordId || workerWindowCount(launcher) != 2 {
		t.Fatalf("after first drained = %+v windows %d, want second still draining and no claim", entry, workerWindowCount(launcher))
	}
	thirdNow, err := ticket.Get(rail, db, third.RecordId)
	if err != nil || thirdNow.Status != ticket.StatusReady {
		t.Fatalf("third while draining = %+v, %v; want ready", thirdNow, err)
	}
	transitionAndFinishWorkerTicket(t, rail, db, svc, second.RecordId, secondSession, status)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile after second drain finish: %v", err)
	}
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.Started || entry.Draining || entry.State != StateStopped || entry.ActiveCount != 0 || len(entry.CurrentTickets) != 0 || workerWindowCount(launcher) != 2 {
		t.Fatalf("after drain = %+v windows %d, want stopped", entry, workerWindowCount(launcher))
	}
	restarted, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start after drain: %v", err)
	}
	if !restarted.Started || restarted.Draining || restarted.ActiveCount != 1 || len(restarted.CurrentTickets) != 1 || restarted.CurrentTickets[0].ID != third.RecordId || workerWindowCount(launcher) != 3 {
		t.Fatalf("restarted = %+v windows %d, want third claimed", restarted, workerWindowCount(launcher))
	}
}

func TestWorkerFinishOneSessionFreesSlotAndRefillsWhileOtherSessionContinues(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	settleTickets()
	third := createWorkerTicket(t, rail, db, "ticketbox", "Third", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	firstSession := workerSessionIdForTicket(t, rail, db, first.RecordId)
	secondSession := workerSessionIdForTicket(t, rail, db, second.RecordId)
	status.set(secondSession, spawn.SessionStatusWorking)
	transitionAndFinishWorkerTicket(t, rail, db, svc, first.RecordId, firstSession, status)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile finish first: %v", err)
	}
	entry := workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.Started != true || entry.Draining || entry.ActiveCount != 2 || len(entry.CurrentTickets) != 2 || workerWindowCount(launcher) != 3 {
		t.Fatalf("after finish first = %+v windows %d, want refilled to 2", entry, workerWindowCount(launcher))
	}
	ids := []string{entry.CurrentTickets[0].ID, entry.CurrentTickets[1].ID}
	if slices.Contains(ids, first.RecordId) || !slices.Contains(ids, second.RecordId) || !slices.Contains(ids, third.RecordId) {
		t.Fatalf("currentTickets = %+v, want second and third", entry.CurrentTickets)
	}
	var secondRow WorkerSession
	if err := db.Where("session_id = ?", secondSession).First(&secondRow).Error; err != nil {
		t.Fatalf("load second session: %v", err)
	}
	if secondRow.State != SessionStateActive || secondRow.FinishedAt != nil {
		t.Fatalf("second session = %+v, want still active", secondRow)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	launcher.mu.Unlock()
	if !slices.Equal(killed, []string{"@w1"}) {
		t.Fatalf("killed windows = %v, want only first session window", killed)
	}
	if comments, err := ticket.ListComments(rail, db, second.RecordId); err != nil || len(comments) != 0 {
		t.Fatalf("second ticket comments = %+v, %v; want none", comments, err)
	}

	launcher.removeWindow("@w2")
	status.set(secondSession, spawn.SessionStatusWorking)
	if _, err := ticket.Transition(rail, db, second.RecordId, ticket.StatusClosed, ""); err != nil {
		t.Fatalf("close second: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile transition second: %v", err)
	}
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.ActiveCount != 1 || len(entry.CurrentTickets) != 1 || entry.CurrentTickets[0].ID != third.RecordId {
		t.Fatalf("after transition second = %+v, want only third active", entry)
	}
}

func TestWorkerUnexpectedDeathOfOneSessionStopsClaimsWhileOtherDrains(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	settleTickets()
	third := createWorkerTicket(t, rail, db, "ticketbox", "Third", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	probe := newFakeWorkerProbe()
	svc := newTestWorkerService(launcher, status.get, WithOpenCodeSessionProbe(probe.probe))
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	firstSession := workerSessionIdForTicket(t, rail, db, first.RecordId)
	secondSession := workerSessionIdForTicket(t, rail, db, second.RecordId)
	status.set(secondSession, spawn.SessionStatusWorking)
	probe.set(firstSession, spawn.OpenCodeSessionProbe{Known: true})
	launcher.removeWindow("@w1")
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile death: %v", err)
	}
	comments, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(comments) != 1 || comments[0].Content == "" {
		t.Fatalf("death comments = %+v, %v; want one", comments, err)
	}
	entry := workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.Started || !entry.Draining || entry.State != StateRunning || entry.ActiveCount != 1 || len(entry.CurrentTickets) != 1 || entry.CurrentTickets[0].ID != second.RecordId {
		t.Fatalf("after death = %+v, want stopped claims with second draining", entry)
	}
	if entry.QueuedCount != 1 || entry.NextTicket == nil || entry.NextTicket.ID != third.RecordId || workerWindowCount(launcher) != 2 {
		t.Fatalf("queue after death = %+v windows %d, want third queued", entry, workerWindowCount(launcher))
	}
	firstRow, err := ticket.Get(rail, db, first.RecordId)
	if err != nil || firstRow.Status != ticket.StatusFollowed {
		t.Fatalf("first ticket after death = %+v, %v; want followed", firstRow, err)
	}
	if comments, err := ticket.ListComments(rail, db, second.RecordId); err != nil || len(comments) != 0 {
		t.Fatalf("second ticket comments = %+v, %v; want none", comments, err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("second Reconcile: %v", err)
	}
	if windows := workerWindowCount(launcher); windows != 2 {
		t.Fatalf("windows after second reconcile = %d, want no new claims", windows)
	}
	transitionAndFinishWorkerTicket(t, rail, db, svc, second.RecordId, secondSession, status)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile drain second: %v", err)
	}
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.Started || entry.Draining || entry.State != StateStopped || entry.ActiveCount != 0 {
		t.Fatalf("after second drained = %+v, want stopped", entry)
	}
	thirdNow, err := ticket.Get(rail, db, third.RecordId)
	if err != nil || thirdNow.Status != ticket.StatusReady {
		t.Fatalf("third after drain = %+v, %v; want ready", thirdNow, err)
	}
}

func TestWorkerRestartReconcileProcessesEverySessionAndFillsWhenStarted(t *testing.T) {
	t.Run("dead finish_requested and live active fills slot", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		settleTickets()
		second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
		settleTickets()
		third := createWorkerTicket(t, rail, db, "ticketbox", "Third", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		status := newFakeWorkerStatus()
		svc1 := newTestWorkerService(launcher, status.get)
		if _, err := svc1.Start(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Start: %v", err)
		}
		firstSession := workerSessionIdForTicket(t, rail, db, first.RecordId)
		secondSession := workerSessionIdForTicket(t, rail, db, second.RecordId)
		if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "done"); err != nil {
			t.Fatalf("transition first done: %v", err)
		}
		if _, err := svc1.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: firstSession}); err != nil {
			t.Fatalf("Finish first: %v", err)
		}
		status.set(secondSession, spawn.SessionStatusWorking)
		launcher.removeWindow("@w1")
		probe := newFakeWorkerProbe()
		probe.set(firstSession, spawn.OpenCodeSessionProbe{Known: true})
		svc2 := newTestWorkerService(launcher, status.get, WithOpenCodeSessionProbe(probe.probe))
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		entry := workerEntryByHome(t, rail, svc2, db, opt.RecordId)
		if !entry.Started || entry.Draining || entry.ActiveCount != 2 || len(entry.CurrentTickets) != 2 || workerWindowCount(launcher) != 3 {
			t.Fatalf("restarted entry = %+v windows %d, want live second plus claimed third", entry, workerWindowCount(launcher))
		}
		ids := []string{entry.CurrentTickets[0].ID, entry.CurrentTickets[1].ID}
		if slices.Contains(ids, first.RecordId) || !slices.Contains(ids, second.RecordId) || !slices.Contains(ids, third.RecordId) {
			t.Fatalf("currentTickets = %+v, want second and third", entry.CurrentTickets)
		}
		if comments, err := ticket.ListComments(rail, db, first.RecordId); err != nil || len(comments) != 0 {
			t.Fatalf("first comments = %+v, %v; want none", comments, err)
		}
		thirdNow, err := ticket.Get(rail, db, third.RecordId)
		if err != nil || thirdNow.Status != ticket.StatusFollowed {
			t.Fatalf("third after restart = %+v, %v; want followed", thirdNow, err)
		}
	})

	t.Run("dead active stops claims while live active drains", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		settleTickets()
		second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
		settleTickets()
		third := createWorkerTicket(t, rail, db, "ticketbox", "Third", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		status := newFakeWorkerStatus()
		svc1 := newTestWorkerService(launcher, status.get)
		if _, err := svc1.Start(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Start: %v", err)
		}
		firstSession := workerSessionIdForTicket(t, rail, db, first.RecordId)
		secondSession := workerSessionIdForTicket(t, rail, db, second.RecordId)
		status.set(secondSession, spawn.SessionStatusWorking)
		launcher.removeWindow("@w1")
		probe := newFakeWorkerProbe()
		probe.set(firstSession, spawn.OpenCodeSessionProbe{Known: true})
		svc2 := newTestWorkerService(launcher, status.get, WithOpenCodeSessionProbe(probe.probe))
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		entry := workerEntryByHome(t, rail, svc2, db, opt.RecordId)
		if entry.Started || !entry.Draining || entry.State != StateRunning || entry.ActiveCount != 1 || len(entry.CurrentTickets) != 1 || entry.CurrentTickets[0].ID != second.RecordId || workerWindowCount(launcher) != 2 {
			t.Fatalf("restart dead active entry = %+v windows %d, want second draining no claim", entry, workerWindowCount(launcher))
		}
		if comments, err := ticket.ListComments(rail, db, first.RecordId); err != nil || len(comments) != 1 {
			t.Fatalf("first comments = %+v, %v; want one", comments, err)
		}
		thirdNow, err := ticket.Get(rail, db, third.RecordId)
		if err != nil || thirdNow.Status != ticket.StatusReady {
			t.Fatalf("third after restart = %+v, %v; want ready", thirdNow, err)
		}
		transitionAndFinishWorkerTicket(t, rail, db, svc2, second.RecordId, secondSession, status)
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("Reconcile drain: %v", err)
		}
		entry = workerEntryByHome(t, rail, svc2, db, opt.RecordId)
		if entry.Started || entry.Draining || entry.State != StateStopped || entry.ActiveCount != 0 {
			t.Fatalf("after restart drain = %+v, want stopped", entry)
		}
	})

	t.Run("stopped draining tracks all sessions without claiming", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		settleTickets()
		second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
		settleTickets()
		third := createWorkerTicket(t, rail, db, "ticketbox", "Third", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		status := newFakeWorkerStatus()
		svc1 := newTestWorkerService(launcher, status.get)
		if _, err := svc1.Start(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Start: %v", err)
		}
		if _, err := svc1.Stop(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		firstSession := workerSessionIdForTicket(t, rail, db, first.RecordId)
		secondSession := workerSessionIdForTicket(t, rail, db, second.RecordId)
		status.set(firstSession, spawn.SessionStatusWorking)
		status.set(secondSession, spawn.SessionStatusWorking)
		svc2 := newTestWorkerService(launcher, status.get)
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		entry := workerEntryByHome(t, rail, svc2, db, opt.RecordId)
		if entry.Started || !entry.Draining || entry.ActiveCount != 2 || len(entry.CurrentTickets) != 2 || workerWindowCount(launcher) != 2 {
			t.Fatalf("restart draining entry = %+v windows %d, want two draining no claim", entry, workerWindowCount(launcher))
		}
		transitionAndFinishWorkerTicket(t, rail, db, svc2, first.RecordId, firstSession, status)
		transitionAndFinishWorkerTicket(t, rail, db, svc2, second.RecordId, secondSession, status)
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart drain Reconcile: %v", err)
		}
		entry = workerEntryByHome(t, rail, svc2, db, opt.RecordId)
		if entry.Started || entry.Draining || entry.State != StateStopped || entry.ActiveCount != 0 || workerWindowCount(launcher) != 2 {
			t.Fatalf("restart after drain = %+v windows %d, want stopped", entry, workerWindowCount(launcher))
		}
		thirdNow, err := ticket.Get(rail, db, third.RecordId)
		if err != nil || thirdNow.Status != ticket.StatusReady {
			t.Fatalf("third after stopped drain = %+v, %v; want ready", thirdNow, err)
		}
	})
}

func TestWorkerEntryOrdersCurrentTicketsAndReportsWaitingPrecedenceCounts(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 3)
	oldTicket := createWorkerTicket(t, rail, db, "ticketbox", "Old ticket", ticket.StatusReady)
	firstSame := createWorkerTicket(t, rail, db, "ticketbox", "First same", ticket.StatusReady)
	secondSame := createWorkerTicket(t, rail, db, "ticketbox", "Second same", ticket.StatusReady)
	unused := createWorkerTicket(t, rail, db, "ticketbox", "Unused", ticket.StatusReady)
	for _, id := range []string{oldTicket.RecordId, firstSame.RecordId, secondSame.RecordId} {
		if _, err := ticket.Transition(rail, db, id, ticket.StatusFollowed, "manual"); err != nil {
			t.Fatalf("follow ticket %s: %v", id, err)
		}
	}
	base := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	sameTime := atom.WrapTime(base)
	rows := []WorkerSession{
		{RecordId: "rec_b", SessionId: "ses_b", HomeOptionId: opt.RecordId, Home: opt.Name, TicketId: secondSame.RecordId, State: SessionStateActive, StartedAt: sameTime},
		{RecordId: "rec_old", SessionId: "ses_old", HomeOptionId: opt.RecordId, Home: opt.Name, TicketId: oldTicket.RecordId, State: SessionStateFinishRequested, StartedAt: atom.WrapTime(base.Add(-time.Minute))},
		{RecordId: "rec_a", SessionId: "ses_a", HomeOptionId: opt.RecordId, Home: opt.Name, TicketId: firstSame.RecordId, State: SessionStateActive, StartedAt: sameTime},
	}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatalf("seed session %s: %v", rows[i].SessionId, err)
		}
	}
	if err := db.Create(&WorkerState{HomeOptionId: opt.RecordId, Started: true, CreatedAt: atom.Now(), UpdatedAt: atom.Now()}).Error; err != nil {
		t.Fatalf("seed worker state: %v", err)
	}
	status := newFakeWorkerStatus()
	status.set("ses_a", spawn.SessionStatusWorking)
	status.set("ses_b", spawn.SessionStatusWorking)
	status.set("ses_old", spawn.SessionStatusWorking)
	svc := newTestWorkerService(nil, status.get)

	entry := workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if !entry.Started || entry.Draining || entry.MaxWorkers != 3 || entry.ActiveCount != 3 || entry.State != StateRunning {
		t.Fatalf("entry = %+v, want started running 3/3", entry)
	}
	wantOrder := []CurrentTicket{
		{ID: oldTicket.RecordId, Title: "Old ticket", Status: ticket.StatusFollowed},
		{ID: firstSame.RecordId, Title: "First same", Status: ticket.StatusFollowed},
		{ID: secondSame.RecordId, Title: "Second same", Status: ticket.StatusFollowed},
	}
	if !slices.Equal(entry.CurrentTickets, wantOrder) {
		t.Fatalf("currentTickets = %+v, want oldest session then startedAt tie by record id %+v", entry.CurrentTickets, wantOrder)
	}
	if entry.QueuedCount != 1 || entry.NextTicket == nil || entry.NextTicket.ID != unused.RecordId {
		t.Fatalf("queue = %+v, want unused queued", entry)
	}

	status.set("ses_b", spawn.SessionStatusWaiting)
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.State != StateWaiting || entry.ActiveCount != 3 {
		t.Fatalf("entry with one waiting session = %+v, want waiting", entry)
	}

	stopped, err := svc.Stop(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if stopped.Started || !stopped.Draining || stopped.State != StateWaiting || stopped.ActiveCount != 3 || len(stopped.CurrentTickets) != 3 {
		t.Fatalf("stopped waiting entry = %+v, want draining waiting with 3 tickets", stopped)
	}
	status.set("ses_b", spawn.SessionStatusWorking)
	entry = workerEntryByHome(t, rail, svc, db, opt.RecordId)
	if entry.State != StateRunning || !entry.Draining || entry.ActiveCount != 3 {
		t.Fatalf("draining entry all working = %+v, want running draining", entry)
	}

	empty := createWorkerHomeOption(t, rail, db, "empty", t.TempDir())
	idle, err := svc.Start(rail, db, empty.RecordId)
	if err != nil {
		t.Fatalf("Start empty: %v", err)
	}
	if !idle.Started || idle.State != StateIdle || idle.MaxWorkers != 1 || idle.ActiveCount != 0 || idle.CurrentTickets == nil || len(idle.CurrentTickets) != 0 {
		t.Fatalf("idle entry = %+v, want started idle with non-null empty currentTickets", idle)
	}
	stoppedEmpty, err := svc.Stop(rail, db, empty.RecordId)
	if err != nil {
		t.Fatalf("Stop empty: %v", err)
	}
	if stoppedEmpty.Started || stoppedEmpty.Draining || stoppedEmpty.State != StateStopped || stoppedEmpty.ActiveCount != 0 || stoppedEmpty.CurrentTickets == nil || len(stoppedEmpty.CurrentTickets) != 0 {
		t.Fatalf("stopped empty entry = %+v, want stopped with non-null empty currentTickets", stoppedEmpty)
	}
}

func TestWorkerHomeOptionDeleteBlockedUntilAllSessionsEnd(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt, _, _ := createGitWorkerHome(t, rail, db, "ticketbox", 2)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := DeleteHomeOption(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeHomeOptionWorkerActive {
		t.Fatalf("delete started multi-worker = %v, want %s", err, ErrCodeHomeOptionWorkerActive)
	}
	if _, err := svc.Stop(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	firstSession := workerSessionIdForTicket(t, rail, db, first.RecordId)
	secondSession := workerSessionIdForTicket(t, rail, db, second.RecordId)
	transitionAndFinishWorkerTicket(t, rail, db, svc, first.RecordId, firstSession, status)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile one finished: %v", err)
	}
	if _, err := DeleteHomeOption(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeHomeOptionWorkerActive {
		t.Fatalf("delete draining multi-worker = %v, want %s", err, ErrCodeHomeOptionWorkerActive)
	}
	transitionAndFinishWorkerTicket(t, rail, db, svc, second.RecordId, secondSession, status)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile both finished: %v", err)
	}
	deleted, err := DeleteHomeOption(rail, db, opt.RecordId)
	if err != nil || deleted.RecordId != opt.RecordId {
		t.Fatalf("delete after sessions ended = %+v, %v; want deleted", deleted, err)
	}
}
