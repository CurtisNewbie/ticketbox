// Seam: Worker domain/service — Home Option deletion guard and manual Spawn exclusion of reserved
// Worker tmux sessions against temporary SQLite and fake tmux launcher.
package worker

import (
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
)

func spawnErrorCode(err error) string {
	var me *errs.MisoErr
	if errors.As(err, &me) {
		return me.Code()
	}
	return ""
}

func TestWorkerHomeOptionDeleteGuardBlocksStartedOrUnfinishedWorker(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	stopped := createWorkerHomeOption(t, rail, db, "stopped", t.TempDir())
	deleted, err := DeleteHomeOption(rail, db, stopped.RecordId)
	if err != nil || deleted.RecordId != stopped.RecordId {
		t.Fatalf("idle stopped Home Option delete = %+v, %v; want deleted entry", deleted, err)
	}
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := DeleteHomeOption(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeHomeOptionWorkerActive {
		t.Fatalf("started Worker delete = %v, want %s", err, ErrCodeHomeOptionWorkerActive)
	}
	if _, err := loadActiveHomeOption(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Home Option after refused started delete = %v, want still active", err)
	}
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile claim: %v", err)
	}
	claimed, err := ticket.Get(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	if _, err := svc.Stop(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := DeleteHomeOption(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeHomeOptionWorkerActive {
		t.Fatalf("draining Worker delete = %v, want %s", err, ErrCodeHomeOptionWorkerActive)
	}
	if _, err := loadActiveHomeOption(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Home Option after refused draining delete = %v, want still active", err)
	}
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	if _, err := svc.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	status.set(sessionId, spawn.SessionStatusIdle)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile drain: %v", err)
	}
	deleted, err = DeleteHomeOption(rail, db, opt.RecordId)
	if err != nil || deleted.RecordId != opt.RecordId {
		t.Fatalf("stopped Worker with only finished sessions delete = %+v, %v; want deleted entry", deleted, err)
	}
	if _, err := loadActiveHomeOption(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeHomeOptionNotFound {
		t.Fatalf("active Home Option after delete = %v, want %s", err, ErrCodeHomeOptionNotFound)
	}
}

func TestWorkerSpawnIgnoresReservedWorkerTmuxSessions(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	workDir := t.TempDir()
	createWorkerHomeOption(t, rail, db, "ticketbox", workDir)
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Ready", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	workerSession := spawn.WorkerTmuxSessionPrefix + "ticketbox-12345678"
	launcher.sessions = []spawn.Session{{Name: workerSession, Activity: 10}, {Name: "ticketbox-worker-other-abcdefgh", Activity: 20}}

	_, err := spawn.Spawn(rail, db, spawn.Param{TicketId: tk.RecordId, Agent: spawn.AgentOpencode}, launcher)
	if spawnErrorCode(err) != spawn.ErrCodeNoTmuxSession {
		t.Fatalf("Spawn with only Worker sessions error = %v, want %s", err, spawn.ErrCodeNoTmuxSession)
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 0 {
		t.Fatalf("windows created = %d, want none", windowCount)
	}

	launcher.sessions = append(launcher.sessions, spawn.Session{Name: "user-dev", Activity: 1})
	res, err := spawn.Spawn(rail, db, spawn.Param{TicketId: tk.RecordId, Agent: spawn.AgentOpencode}, launcher)
	if err != nil {
		t.Fatalf("Spawn with user session: %v", err)
	}
	if res.TmuxSession != "user-dev" {
		t.Fatalf("Spawn tmux session = %q, want user-dev", res.TmuxSession)
	}
	launcher.mu.Lock()
	defer launcher.mu.Unlock()
	if len(launcher.windows) != 1 || launcher.windows[0].Session != "user-dev" {
		t.Fatalf("spawn windows = %+v, want one window in user-dev", launcher.windows)
	}
}

func TestWorkerBatchSpawnIgnoresReservedWorkerTmuxSessions(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "One", ticket.StatusReady)
	second := createWorkerTicket(t, rail, db, "ticketbox", "Two", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	launcher.sessions = []spawn.Session{{Name: spawn.WorkerTmuxSessionPrefix + "ticketbox-12345678", Activity: 10}}
	_, err := spawn.Spawn(rail, db, spawn.Param{TicketIds: []string{first.RecordId, second.RecordId}, Agent: spawn.AgentOpencode}, launcher)
	if spawnErrorCode(err) != spawn.ErrCodeNoTmuxSession {
		t.Fatalf("batch Spawn with only Worker sessions error = %v, want %s", err, spawn.ErrCodeNoTmuxSession)
	}
	launcher.sessions = append(launcher.sessions, spawn.Session{Name: "user-dev", Activity: 1})
	res, err := spawn.Spawn(rail, db, spawn.Param{TicketIds: []string{first.RecordId, second.RecordId}, Agent: spawn.AgentOpencode}, launcher)
	if err != nil {
		t.Fatalf("batch Spawn with user session: %v", err)
	}
	if !slices.Equal(res.TicketIds, []string{first.RecordId, second.RecordId}) || res.TmuxSession != "user-dev" {
		t.Fatalf("batch result = %+v, want user session with both tickets", res)
	}
}

func TestWorkerBlockedStateReportsRelativeFileAndMissingPaths(t *testing.T) {
	cases := []struct {
		name string
		path func(t *testing.T) string
	}{
		{"relative", func(t *testing.T) string { return "relative/path" }},
		{"file", func(t *testing.T) string {
			path := t.TempDir() + "/file.txt"
			if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
				t.Fatalf("write file: %v", err)
			}
			return path
		}},
		{"missing", func(t *testing.T) string { return t.TempDir() + "/missing" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newWorkerTestDB(t)
			rail := miso.EmptyRail()
			opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
			setHomeOptionPath(t, db, opt.RecordId, c.path(t))
			svc := newTestWorkerService(nil, nil)
			list, err := svc.List(rail, db, 0, 0)
			if err != nil || len(list.Workers) != 1 {
				t.Fatalf("List = %+v, %v", list, err)
			}
			if !list.Workers[0].Blocked || list.Workers[0].BlockedReason == "" || list.Workers[0].State != StateStopped {
				t.Fatalf("worker = %+v, want blocked stopped with reason", list.Workers[0])
			}
			if _, err := svc.Start(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeWorkerHomePathMissing {
				t.Fatalf("Start error = %v, want %s", err, ErrCodeWorkerHomePathMissing)
			}
		})
	}
}

func TestWorkerDeleteHomeOptionSerializesWithInFlightStart(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	entered := make(chan struct{})
	release := make(chan struct{})
	launcher.newWindowEntered = entered
	launcher.newWindowRelease = release
	svc := newTestWorkerService(launcher, nil)

	startErr := make(chan error, 1)
	go func() {
		_, err := svc.Start(rail, db, opt.RecordId)
		startErr <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("Start did not reach tmux window launch")
	}
	deleteCh := make(chan error, 1)
	go func() {
		_, err := DeleteHomeOption(rail, db, opt.RecordId)
		deleteCh <- err
	}()
	select {
	case err := <-deleteCh:
		t.Fatalf("DeleteHomeOption returned before in-flight Start finished: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-startErr; err != nil {
		t.Fatalf("in-flight Start failed: %v", err)
	}
	if err := <-deleteCh; workerErrorCode(err) != ErrCodeHomeOptionWorkerActive {
		t.Fatalf("DeleteHomeOption after Start error = %v, want %s", err, ErrCodeHomeOptionWorkerActive)
	}
	if _, err := loadActiveHomeOption(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Home Option after refused delete = %v, want still active", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || !list.Workers[0].Started {
		t.Fatalf("Worker after refused delete = %+v, %v; want started", list.Workers, err)
	}
}

func TestWorkerDeleteHomeOptionDeletesStoppedIdleWorkerHome(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	svc := newTestWorkerService(nil, nil)
	if _, err := svc.Start(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := svc.Stop(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	deleted, err := DeleteHomeOption(rail, db, opt.RecordId)
	if err != nil || deleted.RecordId != opt.RecordId {
		t.Fatalf("DeleteHomeOption = %+v, %v; want deleted Home Option", deleted, err)
	}
	if _, err := loadActiveHomeOption(rail, db, opt.RecordId); workerErrorCode(err) != ErrCodeHomeOptionNotFound {
		t.Fatalf("active Home Option after delete = %v, want %s", err, ErrCodeHomeOptionNotFound)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 0 {
		t.Fatalf("Workers after delete = %+v, %v; want none", list.Workers, err)
	}
}

func TestWorkerStartRejectsHomeOptionDeletedBeforeAcquiringHomeLock(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	svc := newTestWorkerService(nil, nil)
	unlock := homeLocks.Lock(opt.RecordId)
	startErr := make(chan error, 1)
	go func() {
		_, err := svc.Start(rail, db, opt.RecordId)
		startErr <- err
	}()
	time.Sleep(50 * time.Millisecond)
	if _, err := homeoption.Delete(rail, db, opt.RecordId); err != nil {
		unlock()
		t.Fatalf("delete Home Option while Start waits: %v", err)
	}
	unlock()
	select {
	case err := <-startErr:
		if workerErrorCode(err) != ErrCodeHomeOptionNotFound {
			t.Fatalf("Start deleted Home Option error = %v, want %s", err, ErrCodeHomeOptionNotFound)
		}
	case <-time.After(time.Second):
		t.Fatal("Start did not return after Home Option delete")
	}
	state, found, err := loadWorkerState(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("load Worker state: %v", err)
	}
	if found {
		t.Fatalf("Worker state after rejected Start = %+v, want none", state)
	}
}

func TestWorkerStopRejectsHomeOptionDeletedBeforeAcquiringHomeLock(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	svc := newTestWorkerService(nil, nil)
	unlock := homeLocks.Lock(opt.RecordId)
	stopErr := make(chan error, 1)
	go func() {
		_, err := svc.Stop(rail, db, opt.RecordId)
		stopErr <- err
	}()
	time.Sleep(50 * time.Millisecond)
	if _, err := homeoption.Delete(rail, db, opt.RecordId); err != nil {
		unlock()
		t.Fatalf("delete Home Option while Stop waits: %v", err)
	}
	unlock()
	select {
	case err := <-stopErr:
		if workerErrorCode(err) != ErrCodeHomeOptionNotFound {
			t.Fatalf("Stop deleted Home Option error = %v, want %s", err, ErrCodeHomeOptionNotFound)
		}
	case <-time.After(time.Second):
		t.Fatal("Stop did not return after Home Option delete")
	}
	state, found, err := loadWorkerState(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("load Worker state: %v", err)
	}
	if found {
		t.Fatalf("Worker state after rejected Stop = %+v, want none", state)
	}
}
