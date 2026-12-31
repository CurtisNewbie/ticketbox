// Seam: Worker domain/service — public Worker list, start, stop and persistence operations against
// temporary SQLite with a fake launcher and OpenCode session status.
package worker

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func newWorkerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	dbPath := filepath.Join(t.TempDir(), "ticketbox.db")
	miso.SetProp(sqlite.PropSqliteFile, dbPath)
	db, err := sqlite.NewConn(dbPath, false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("migrate ticket: %v", err)
	}
	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("migrate homeoption: %v", err)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate worker: %v", err)
	}
	return db
}

func workerErrorCode(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Code()
	}
	return ""
}

func createWorkerHomeOption(t *testing.T, rail miso.Rail, db *gorm.DB, name, path string) homeoption.Entry {
	t.Helper()
	opt, err := homeoption.Create(rail, db, homeoption.CreateParam{Name: name, AbsolutePath: path})
	if err != nil {
		t.Fatalf("create home option %q: %v", name, err)
	}
	return opt
}

func setHomeOptionPath(t *testing.T, db *gorm.DB, recordId, path string) {
	t.Helper()
	if err := db.Exec("UPDATE "+homeoption.TableHomeOption+" SET absolute_path = ? WHERE record_id = ?", path, recordId).Error; err != nil {
		t.Fatalf("set home option path %q: %v", path, err)
	}
}

func TestWorkerListCoversActiveHomeOptionsWithBlockedStateAndOrder(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	svc := newTestWorkerService(nil, nil)
	usable := t.TempDir()
	createWorkerHomeOption(t, rail, db, "first", usable)
	blocked := createWorkerHomeOption(t, rail, db, "second", t.TempDir())
	setHomeOptionPath(t, db, blocked.RecordId, "")

	res, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Page != 1 || res.Size != 15 || res.Total != 2 {
		t.Fatalf("paging = %d/%d total %d, want 1/15 total 2", res.Page, res.Size, res.Total)
	}
	if len(res.Workers) != 2 {
		t.Fatalf("workers = %d, want 2", len(res.Workers))
	}
	if res.Workers[0].HomeOptionId != blocked.RecordId || res.Workers[0].Home != "second" {
		t.Fatalf("first worker = %+v, want newest Home Option second", res.Workers[0])
	}
	if !res.Workers[0].Blocked || res.Workers[0].BlockedReason == "" || res.Workers[0].State != StateStopped {
		t.Fatalf("blocked worker = %+v, want blocked stopped with reason", res.Workers[0])
	}
	if res.Workers[0].Started || res.Workers[0].Draining || len(res.Workers[0].CurrentTickets) != 0 || res.Workers[0].NextTicket != nil || res.Workers[0].QueuedCount != 0 {
		t.Fatalf("blocked worker fields = %+v, want zeroed state", res.Workers[0])
	}
	if res.Workers[1].Blocked || res.Workers[1].BlockedReason != "" || res.Workers[1].State != StateStopped {
		t.Fatalf("usable worker = %+v, want not blocked stopped", res.Workers[1])
	}

	page, err := svc.List(rail, db, 1, 1)
	if err != nil {
		t.Fatalf("paged List: %v", err)
	}
	if page.Total != 2 || len(page.Workers) != 1 || page.Workers[0].HomeOptionId != blocked.RecordId {
		t.Fatalf("page 1 = %+v, want newest only", page)
	}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {0, 201}} {
		_, err := svc.List(rail, db, p[0], p[1])
		if workerErrorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("List(%d,%d) error = %v, want %s", p[0], p[1], err, ErrCodeValidationFailed)
		}
	}
}

func TestWorkerListOrdersNonStoppedFirstBeforePagingAndKeepsHomeOptionOrder(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)

	alpha := createWorkerHomeOption(t, rail, db, "alpha", t.TempDir())
	settleTickets()
	beta := createWorkerHomeOption(t, rail, db, "beta", t.TempDir())
	settleTickets()
	gamma := createWorkerHomeOption(t, rail, db, "gamma", t.TempDir())
	settleTickets()
	delta := createWorkerHomeOption(t, rail, db, "delta", t.TempDir())
	settleTickets()
	epsilon := createWorkerHomeOption(t, rail, db, "epsilon", t.TempDir())
	readyTickets := map[string]ticket.Entry{}
	for _, home := range []string{"alpha", "beta", "gamma"} {
		readyTickets[home] = createWorkerTicket(t, rail, db, home, home+" ticket", ticket.StatusReady)
	}

	for _, opt := range []homeoption.Entry{alpha, beta, gamma, epsilon} {
		if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Start %s: %v", opt.Name, err)
		}
	}
	status.set(workerSessionIdForTicket(t, rail, db, readyTickets["alpha"].RecordId), spawn.SessionStatusIdle)
	status.set(workerSessionIdForTicket(t, rail, db, readyTickets["beta"].RecordId), spawn.SessionStatusIdle)
	status.set(workerSessionIdForTicket(t, rail, db, readyTickets["gamma"].RecordId), spawn.SessionStatusWaiting)

	res, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	wantOrder := []string{epsilon.RecordId, gamma.RecordId, beta.RecordId, alpha.RecordId, delta.RecordId}
	if len(res.Workers) != len(wantOrder) || res.Total != int64(len(wantOrder)) {
		t.Fatalf("workers = %+v, total %d; want %d entries", res.Workers, res.Total, len(wantOrder))
	}
	for i, wantId := range wantOrder {
		if res.Workers[i].HomeOptionId != wantId {
			t.Fatalf("worker[%d] = %q (%s), want %q; order %+v", i, res.Workers[i].HomeOptionId, res.Workers[i].Home, wantId, res.Workers)
		}
	}
	wantStates := []string{StateIdle, StateWaiting, StateRunning, StateRunning, StateStopped}
	for i, wantState := range wantStates {
		if res.Workers[i].State != wantState {
			t.Fatalf("worker[%d] state = %q, want %q; order %+v", i, res.Workers[i].State, wantState, res.Workers)
		}
	}

	pageOne, err := svc.List(rail, db, 1, 2)
	if err != nil {
		t.Fatalf("List page 1: %v", err)
	}
	if pageOne.Total != 5 || len(pageOne.Workers) != 2 || pageOne.Workers[0].HomeOptionId != epsilon.RecordId || pageOne.Workers[1].HomeOptionId != gamma.RecordId {
		t.Fatalf("page 1 = %+v, want idle epsilon then waiting gamma", pageOne)
	}
	pageTwo, err := svc.List(rail, db, 2, 2)
	if err != nil {
		t.Fatalf("List page 2: %v", err)
	}
	if len(pageTwo.Workers) != 2 || pageTwo.Workers[0].HomeOptionId != beta.RecordId || pageTwo.Workers[1].HomeOptionId != alpha.RecordId {
		t.Fatalf("page 2 = %+v, want running beta then alpha", pageTwo)
	}
	pageThree, err := svc.List(rail, db, 3, 2)
	if err != nil {
		t.Fatalf("List page 3: %v", err)
	}
	if len(pageThree.Workers) != 1 || pageThree.Workers[0].HomeOptionId != delta.RecordId {
		t.Fatalf("page 3 = %+v, want stopped delta", pageThree)
	}
	pageFour, err := svc.List(rail, db, 4, 2)
	if err != nil {
		t.Fatalf("List page 4: %v", err)
	}
	if pageFour.Total != 5 || len(pageFour.Workers) != 0 || pageFour.Workers == nil {
		t.Fatalf("page 4 = %+v, want empty non-nil page with total 5", pageFour)
	}
}

func TestWorkerStartStopPersistAndAreIdempotent(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	svc := newTestWorkerService(nil, nil)
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())

	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !started.Started || started.State != StateIdle || started.Draining || started.HomeOptionId != opt.RecordId || started.Home != "ticketbox" {
		t.Fatalf("started entry = %+v, want started idle", started)
	}
	again, err := svc.Start(rail, db, opt.RecordId)
	if err != nil || !again.Started || again.State != StateIdle {
		t.Fatalf("second Start = %+v, %v; want idempotent started idle", again, err)
	}
	restarted := newTestWorkerService(nil, nil)
	persisted, err := restarted.List(rail, db, 0, 0)
	if err != nil || len(persisted.Workers) != 1 || !persisted.Workers[0].Started || persisted.Workers[0].State != StateIdle {
		t.Fatalf("list after restart = %+v, %v; want started idle", persisted, err)
	}

	stopped, err := svc.Stop(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if stopped.Started || stopped.State != StateStopped || stopped.Draining {
		t.Fatalf("stopped entry = %+v, want stopped", stopped)
	}
	stoppedAgain, err := svc.Stop(rail, db, opt.RecordId)
	if err != nil || stoppedAgain.Started || stoppedAgain.State != StateStopped {
		t.Fatalf("second Stop = %+v, %v; want idempotent stopped", stoppedAgain, err)
	}
}

func TestWorkerStartAndStopValidationAndBlockedPath(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	svc := newTestWorkerService(nil, nil)
	blocked := createWorkerHomeOption(t, rail, db, "blocked", t.TempDir())
	setHomeOptionPath(t, db, blocked.RecordId, "")
	usable := createWorkerHomeOption(t, rail, db, "usable", t.TempDir())

	if _, err := svc.Start(rail, db, "   "); workerErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("Start blank error = %v, want %s", err, ErrCodeValidationFailed)
	}
	if _, err := svc.Stop(rail, db, "   "); workerErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("Stop blank error = %v, want %s", err, ErrCodeValidationFailed)
	}
	if _, err := svc.Start(rail, db, "nosuchid"); workerErrorCode(err) != ErrCodeHomeOptionNotFound {
		t.Fatalf("Start unknown error = %v, want %s", err, ErrCodeHomeOptionNotFound)
	}
	if _, err := svc.Stop(rail, db, "nosuchid"); workerErrorCode(err) != ErrCodeHomeOptionNotFound {
		t.Fatalf("Stop unknown error = %v, want %s", err, ErrCodeHomeOptionNotFound)
	}
	if _, err := svc.Start(rail, db, blocked.RecordId); workerErrorCode(err) != ErrCodeWorkerHomePathMissing {
		t.Fatalf("Start blocked error = %v, want %s", err, ErrCodeWorkerHomePathMissing)
	}
	if _, err := svc.Start(rail, db, blocked.RecordId); workerErrorCode(err) != ErrCodeWorkerHomePathMissing {
		t.Fatalf("Start blocked again error = %v, want %s", err, ErrCodeWorkerHomePathMissing)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range list.Workers {
		if entry.HomeOptionId == blocked.RecordId && entry.Started {
			t.Fatalf("blocked worker started = true after failed Start: %+v", entry)
		}
	}
	if _, err := svc.Start(rail, db, usable.RecordId); err != nil {
		t.Fatalf("Start usable: %v", err)
	}
}

func TestWorkerStartAlreadyStartedIsIdempotentWhenHomePathBecameUnusable(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	svc := newTestWorkerService(nil, nil)
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil || !started.Started || started.State != StateIdle {
		t.Fatalf("first Start = %+v, %v; want started idle", started, err)
	}
	setHomeOptionPath(t, db, opt.RecordId, "")
	again, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start already started Worker with unusable path = %v, want idempotent entry", err)
	}
	if !again.Started || again.HomeOptionId != opt.RecordId || !again.Blocked || again.BlockedReason == "" || again.State != StateStopped {
		t.Fatalf("idempotent Start entry = %+v, want started blocked stopped entry", again)
	}
}

func TestWorkerBlockedHomeWithUnfinishedSessionShowsSessionStateAndDraining(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
	setHomeOptionPath(t, db, opt.RecordId, "")
	status.set(sessionId, spawn.SessionStatusWorking)
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 {
		t.Fatalf("List = %+v, %v", list, err)
	}
	w := list.Workers[0]
	if !w.Blocked || w.BlockedReason == "" || !w.Started || w.Draining || w.State != StateRunning || len(w.CurrentTickets) != 1 || w.CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("blocked running worker = %+v, want blocked started running with current ticket", w)
	}
	status.set(sessionId, spawn.SessionStatusWaiting)
	list, err = svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateWaiting || !list.Workers[0].Blocked || list.Workers[0].Draining {
		t.Fatalf("blocked waiting worker = %+v, %v; want blocked started waiting", list.Workers, err)
	}
	stopped, err := svc.Stop(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if stopped.Blocked == false || stopped.Started || !stopped.Draining || stopped.State != StateWaiting || len(stopped.CurrentTickets) != 1 || stopped.CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("blocked draining worker = %+v, want blocked draining waiting with current ticket", stopped)
	}
	status.set(sessionId, spawn.SessionStatusWorking)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	list, err = svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateRunning || !list.Workers[0].Draining || !list.Workers[0].Blocked || list.Workers[0].Started {
		t.Fatalf("blocked draining running worker = %+v, %v; want blocked draining running", list.Workers, err)
	}
}
