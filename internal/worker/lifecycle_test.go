// Seam: Worker domain/service — ticket transition fallback, unexpected dead-session policy, launch
// failure policy, Stop drain with waiting question/permission, no runtime limits, and restart
// reconcile over persisted state against temporary SQLite, fake launcher and fake status.
package worker

import (
	"errors"
	"slices"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestWorkerTicketTransitionsCloseTmuxAndClaimNext(t *testing.T) {
	for _, c := range []string{ticket.StatusDone, ticket.StatusClosed, "deleted"} {
		t.Run(c, func(t *testing.T) {
			db := newWorkerTestDB(t)
			rail := miso.EmptyRail()
			opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
			first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
			settleTickets()
			second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
			launcher := newFakeWorkerLauncher()
			svc, _, firstSession := startWorkerClaim(t, rail, db, opt, launcher, nil)

			switch c {
			case ticket.StatusDone:
				if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
					t.Fatalf("transition done: %v", err)
				}
			case ticket.StatusClosed:
				if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusClosed, ""); err != nil {
					t.Fatalf("transition closed: %v", err)
				}
			case "deleted":
				if _, err := ticket.Delete(rail, db, first.RecordId); err != nil {
					t.Fatalf("delete ticket: %v", err)
				}
			}
			if err := svc.Reconcile(rail, db); err != nil {
				t.Fatalf("Reconcile: %v", err)
			}
			launcher.mu.Lock()
			killed := slices.Clone(launcher.killCalls)
			windowCount := len(launcher.windows)
			launcher.mu.Unlock()
			if len(killed) < 1 || killed[0] != "@w1" {
				t.Fatalf("killed windows = %v, want @w1 closed immediately", killed)
			}
			if windowCount != 2 {
				t.Fatalf("windows = %d, want next ticket claimed in a new window", windowCount)
			}
			list, err := svc.List(rail, db, 0, 0)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != second.RecordId {
				t.Fatalf("worker after transition = %+v, want running on second ticket", list.Workers)
			}
			comments, err := ticket.ListComments(rail, db, first.RecordId)
			if err != nil || len(comments) != 0 {
				t.Fatalf("transition fallback comments = %+v, %v; want none", comments, err)
			}
			if c != "deleted" {
				res, err := svc.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: firstSession})
				if err != nil || res.State != SessionStateFinished {
					t.Fatalf("Finish first session = %+v, %v; want finished", res, err)
				}
			}
		})
	}
}

func TestWorkerTicketDoneWhileActiveWithoutFinishClosesImmediately(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil)
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if len(killed) != 1 || killed[0] != "@w1" {
		t.Fatalf("killed windows = %v, want [@w1] closed without finish request", killed)
	}
	if windowCount != 2 {
		t.Fatalf("windows = %d, want next ticket claimed", windowCount)
	}
	var session WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.State != SessionStateFinished || session.FinishedAt == nil {
		t.Fatalf("session after Done without finish = %+v, want finished", session)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != second.RecordId {
		t.Fatalf("worker after Done without finish = %+v, want running on second ticket", list.Workers)
	}
	comments, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(comments) != 0 {
		t.Fatalf("comments after Done without finish = %+v, %v; want none", comments, err)
	}
}

func TestWorkerTransitionToReadyClosesTmuxWhileStopped(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc, _, _ := startWorkerClaim(t, rail, db, opt, launcher, nil)
	if _, err := svc.Stop(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusReady, ""); err != nil {
		t.Fatalf("transition ready: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if len(killed) != 1 || killed[0] != "@w1" {
		t.Fatalf("killed windows = %v, want [@w1]", killed)
	}
	if windowCount != 1 {
		t.Fatalf("windows = %d, want no claim while stopped", windowCount)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || list.Workers[0].State != StateStopped || len(list.Workers[0].CurrentTickets) != 0 || list.Workers[0].Draining {
		t.Fatalf("worker = %+v, want stopped without current ticket", list.Workers)
	}
	secondNow, err := ticket.Get(rail, db, second.RecordId)
	if err != nil || secondNow.Status != ticket.StatusReady {
		t.Fatalf("second ticket = %+v, %v; want still ready", secondNow, err)
	}
}

func TestWorkerUnexpectedDeadActiveSessionCommentsFinishesLeavesFollowedAndStopsWorker(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	probe := newFakeWorkerProbe()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil, WithOpenCodeSessionProbe(probe.probe))
	probe.set(sessionId, spawn.OpenCodeSessionProbe{Known: true})
	launcher.removeWindow("@w1")
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	comments, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Content == "" {
		t.Fatalf("failure comments = %+v, want one concise failure comment", comments)
	}
	after, err := ticket.Get(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Get first: %v", err)
	}
	if after.Status != ticket.StatusFollowed {
		t.Fatalf("ticket status after dead session = %q, want followed", after.Status)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 {
		t.Fatalf("workers = %+v, want one", list.Workers)
	}
	w := list.Workers[0]
	if w.Started || w.State != StateStopped || w.Draining || len(w.CurrentTickets) != 0 {
		t.Fatalf("worker after dead session = %+v, want stopped without current ticket", w)
	}
	if w.QueuedCount != 1 || w.NextTicket == nil || w.NextTicket.ID != second.RecordId {
		t.Fatalf("queue after dead session = %d %+v, want second queued not claimed", w.QueuedCount, w.NextTicket)
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 1 {
		t.Fatalf("windows = %d, want no automatic retry", windowCount)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("second Reconcile: %v", err)
	}
	commentsAgain, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(commentsAgain) != 1 {
		t.Fatalf("comments after second reconcile = %+v, %v; want no retry", commentsAgain, err)
	}
	launcher.mu.Lock()
	windowCount = len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 1 {
		t.Fatalf("windows after second reconcile = %d, want still one", windowCount)
	}
}

func TestWorkerTmuxWindowCloseKeepsActiveSessionRunning(t *testing.T) {
	for _, c := range []struct {
		name  string
		probe spawn.OpenCodeSessionProbe
	}{
		{"session exists", spawn.OpenCodeSessionProbe{Known: true, Exists: true}},
		{"session probe unknown", spawn.OpenCodeSessionProbe{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := newWorkerTestDB(t)
			rail := miso.EmptyRail()
			opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
			first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
			settleTickets()
			second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
			launcher := newFakeWorkerLauncher()
			probe := newFakeWorkerProbe()
			svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil, WithOpenCodeSessionProbe(probe.probe))
			probe.set(sessionId, c.probe)
			launcher.removeWindow("@w1")
			if err := svc.Reconcile(rail, db); err != nil {
				t.Fatalf("Reconcile: %v", err)
			}
			list, err := svc.List(rail, db, 0, 0)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(list.Workers) != 1 || !list.Workers[0].Started || list.Workers[0].State != StateRunning ||
				len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
				t.Fatalf("worker after tmux close = %+v, want still running on first ticket", list.Workers)
			}
			var session WorkerSession
			if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
				t.Fatalf("load Worker Session: %v", err)
			}
			if session.State != SessionStateActive || session.FinishedAt != nil {
				t.Fatalf("session after tmux close = %+v, want active", session)
			}
			if comments, err := ticket.ListComments(rail, db, first.RecordId); err != nil || len(comments) != 0 {
				t.Fatalf("comments after tmux close = %+v, %v; want none", comments, err)
			}
			if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
				t.Fatalf("transition done: %v", err)
			}
			if err := svc.Reconcile(rail, db); err != nil {
				t.Fatalf("Reconcile after Done: %v", err)
			}
			list, err = svc.List(rail, db, 0, 0)
			if err != nil {
				t.Fatalf("List after Done: %v", err)
			}
			if len(list.Workers) != 1 || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != second.RecordId {
				t.Fatalf("worker after Done with tmux closed = %+v, want next ticket claimed", list.Workers)
			}
			comments, err := ticket.ListComments(rail, db, first.RecordId)
			if err != nil || len(comments) != 0 {
				t.Fatalf("comments after Done with tmux closed = %+v, %v; want none", comments, err)
			}
		})
	}
}

func TestWorkerFinishRequestedTmuxWindowCloseWaitsForOpenCodeStatus(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	probe := newFakeWorkerProbe()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil, WithOpenCodeSessionProbe(probe.probe))
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	if _, err := svc.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	probe.set(sessionId, spawn.OpenCodeSessionProbe{Known: true, Exists: true, Status: spawn.SessionStatusWorking})
	launcher.removeWindow("@w1")
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile working: %v", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("worker while finishing pty closed = %+v, %v; want waiting on first ticket", list.Workers, err)
	}
	var session WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.State != SessionStateFinishRequested {
		t.Fatalf("session while working = %+v, want finish_requested", session)
	}
	probe.set(sessionId, spawn.OpenCodeSessionProbe{Known: true, Exists: true, Status: spawn.SessionStatusIdle})
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile idle: %v", err)
	}
	list, err = svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != second.RecordId {
		t.Fatalf("worker after finish pty closed = %+v, %v; want next ticket claimed", list.Workers, err)
	}
	if comments, err := ticket.ListComments(rail, db, first.RecordId); err != nil || len(comments) != 0 {
		t.Fatalf("comments after finish = %+v, %v; want none", comments, err)
	}
}

func TestWorkerLaunchFailureUsesDeadSessionPolicy(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	launcher.newWindowErr = errors.New("tmux failed")
	svc := newTestWorkerService(launcher, nil)
	entry, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if entry.Started || entry.State != StateStopped {
		t.Fatalf("entry after launch failure = %+v, want stopped", entry)
	}
	after, err := ticket.Get(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Get first: %v", err)
	}
	if after.Status != ticket.StatusFollowed || ticket.RemarkSessionId(after.FollowedRemark) == "" {
		t.Fatalf("ticket after launch failure = %+v, want followed with session remark", after)
	}
	if after.AgentChatSessionId != ticket.RemarkSessionId(after.FollowedRemark) {
		t.Fatalf("link = %q, want remark session", after.AgentChatSessionId)
	}
	if _, attached, err := ticket.FindAgentSpawn(rail, db, first.RecordId); err != nil || attached {
		t.Fatalf("agent attachment after launch failure = attached %v err %v, want none", attached, err)
	}
	comments, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(comments) != 1 {
		t.Fatalf("failure comments = %+v, %v; want one", comments, err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || list.Workers[0].State != StateStopped || list.Workers[0].NextTicket == nil || list.Workers[0].NextTicket.ID != second.RecordId {
		t.Fatalf("worker after launch failure reconcile = %+v, want stopped with second queued", list.Workers)
	}
}

func TestWorkerActiveSessionNeverTimesOutOrFailsOnIdleOrError(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
	for i := 0; i < 3; i++ {
		for _, st := range []string{spawn.SessionStatusIdle, spawn.SessionStatusError, spawn.SessionStatusWorking} {
			status.set(sessionId, st)
			if err := svc.Reconcile(rail, db); err != nil {
				t.Fatalf("Reconcile: %v", err)
			}
		}
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || list.Workers[0].State != StateRunning || !list.Workers[0].Started || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("worker after idle/error polls = %+v, want still running on first ticket", list.Workers)
	}
	comments, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(comments) != 0 {
		t.Fatalf("comments = %+v, %v; want none", comments, err)
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 1 {
		t.Fatalf("windows = %d, want still one live session", windowCount)
	}
}

func TestWorkerStopDrainsCurrentSessionIncludingWaitingQuestionForm(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
	status.set(sessionId, spawn.SessionStatusWorking)

	stopped, err := svc.Stop(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if stopped.Started || !stopped.Draining || stopped.State != StateRunning || len(stopped.CurrentTickets) != 1 || stopped.CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("stopped draining entry = %+v, want started false draining running on first", stopped)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile working: %v", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || !list.Workers[0].Draining || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("worker while draining working = %+v, %v", list.Workers, err)
	}

	status.set(sessionId, spawn.SessionStatusWaiting)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile waiting: %v", err)
	}
	list, err = svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || !list.Workers[0].Draining || list.Workers[0].State != StateWaiting || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("worker while draining waiting = %+v, %v", list.Workers, err)
	}
	if _, err := svc.Stop(rail, db, opt.RecordId); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile waiting repeat: %v", err)
	}
	launcher.mu.Lock()
	windowsDuringWait := len(launcher.windows)
	killsDuringWait := len(launcher.killCalls)
	launcher.mu.Unlock()
	if windowsDuringWait != 1 || killsDuringWait != 0 {
		t.Fatalf("windows/kills during waiting = %d/%d, want 1/0 (session alive, no new claim)", windowsDuringWait, killsDuringWait)
	}

	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	finishResult, err := svc.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId})
	if err != nil || finishResult.State != SessionStateFinishRequested {
		t.Fatalf("Finish while waiting = %+v, %v; want finish_requested", finishResult, err)
	}
	for i := 0; i < 2; i++ {
		if err := svc.Reconcile(rail, db); err != nil {
			t.Fatalf("Reconcile finish waiting: %v", err)
		}
		list, err = svc.List(rail, db, 0, 0)
		if err != nil || len(list.Workers) != 1 || !list.Workers[0].Draining || list.Workers[0].State != StateWaiting || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
			t.Fatalf("worker finish waiting = %+v, %v; want still draining waiting current", list.Workers, err)
		}
	}

	status.set(sessionId, spawn.SessionStatusIdle)
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile idle drain: %v", err)
	}
	list, err = svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].Started || list.Workers[0].Draining || list.Workers[0].State != StateStopped || len(list.Workers[0].CurrentTickets) != 0 {
		t.Fatalf("worker after drain = %+v, %v; want stopped", list.Workers, err)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	killSessions := slices.Clone(launcher.killSessionCalls)
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if len(killed) != 1 || killed[0] != "@w1" {
		t.Fatalf("killed windows = %v, want [@w1]", killed)
	}
	wantSession := "ticketbox-worker-ticketbox-" + opt.RecordId[len(opt.RecordId)-8:]
	if len(killSessions) != 1 || killSessions[0] != wantSession {
		t.Fatalf("killed tmux sessions = %v, want [%s] once empty after stop", killSessions, wantSession)
	}
	if windowCount != 1 {
		t.Fatalf("windows = %d, want second ticket never claimed", windowCount)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile after stopped: %v", err)
	}
	launcher.mu.Lock()
	windowCount = len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 1 {
		t.Fatalf("windows after stopped reconcile = %d, want no claim", windowCount)
	}
	secondAfter, err := ticket.Get(rail, db, second.RecordId)
	if err != nil || secondAfter.Status != ticket.StatusReady {
		t.Fatalf("second ticket = %+v, %v; want still ready", secondAfter, err)
	}
}

func TestWorkerFinishRequestedLostSessionFinishesAndContinues(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	probe := newFakeWorkerProbe()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil, WithOpenCodeSessionProbe(probe.probe))
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	if _, err := svc.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	probe.set(sessionId, spawn.OpenCodeSessionProbe{Known: true})
	launcher.removeWindow("@w1")
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != second.RecordId {
		t.Fatalf("worker after lost finish_requested = %+v, want next ticket claimed", list.Workers)
	}
	comments, err := ticket.ListComments(rail, db, first.RecordId)
	if err != nil || len(comments) != 0 {
		t.Fatalf("comments on lost finish_requested = %+v, %v; want none", comments, err)
	}
	finished, err := svc.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId})
	if err != nil || finished.State != SessionStateFinished {
		t.Fatalf("Finish lost session = %+v, %v; want finished", finished, err)
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 2 {
		t.Fatalf("windows = %d, want next ticket claimed", windowCount)
	}
}

func TestWorkerRestartReconcileResumesLiveActiveSession(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc1, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
	status.set(sessionId, spawn.SessionStatusWorking)

	svc2 := newTestWorkerService(launcher, status.get)
	if err := svc2.Reconcile(rail, db); err != nil {
		t.Fatalf("restart Reconcile: %v", err)
	}
	list, err := svc2.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateRunning || !list.Workers[0].Started || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("restarted live active worker = %+v, %v; want resumed running", list.Workers, err)
	}
	if comments, err := ticket.ListComments(rail, db, first.RecordId); err != nil || len(comments) != 0 {
		t.Fatalf("comments after live restart = %+v, %v; want none", comments, err)
	}
	status.set(sessionId, spawn.SessionStatusIdle)
	if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	if _, err := svc2.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil {
		t.Fatalf("Finish via restarted service: %v", err)
	}
	if err := svc2.Reconcile(rail, db); err != nil {
		t.Fatalf("restart drain Reconcile: %v", err)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	launcher.mu.Unlock()
	if len(killed) != 1 || killed[0] != "@w1" {
		t.Fatalf("killed windows after restarted drain = %v, want [@w1]", killed)
	}
	_ = svc1
}

func TestWorkerRestartReconcileFinishesDeadFinishRequestedAndDrainingSessions(t *testing.T) {
	t.Run("dead finish_requested continues", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		settleTickets()
		second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		svc1, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil)
		if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
			t.Fatalf("transition done: %v", err)
		}
		if _, err := svc1.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil {
			t.Fatalf("Finish: %v", err)
		}
		launcher.removeWindow("@w1")
		probe := newFakeWorkerProbe()
		probe.set(sessionId, spawn.OpenCodeSessionProbe{Known: true})
		svc2 := newTestWorkerService(launcher, nil, WithOpenCodeSessionProbe(probe.probe))
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		list, err := svc2.List(rail, db, 0, 0)
		if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != second.RecordId {
			t.Fatalf("restarted worker = %+v, %v; want next ticket claimed", list.Workers, err)
		}
		if comments, err := ticket.ListComments(rail, db, first.RecordId); err != nil || len(comments) != 0 {
			t.Fatalf("comments = %+v, %v; want none", comments, err)
		}
		if res, err := svc2.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil || res.State != SessionStateFinished {
			t.Fatalf("Finish first = %+v, %v; want finished", res, err)
		}
	})

	t.Run("live finish_requested resumes tracking", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		status := newFakeWorkerStatus()
		svc1, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
		status.set(sessionId, spawn.SessionStatusWorking)
		if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
			t.Fatalf("transition done: %v", err)
		}
		if _, err := svc1.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil {
			t.Fatalf("Finish: %v", err)
		}
		launcher.mu.Lock()
		launcher.processes = []spawn.AgentProcess{{Pid: 42, Args: "opencode --session " + sessionId}}
		for i := range launcher.agentWindows {
			if launcher.agentWindows[i].WindowId == "@w1" {
				launcher.agentWindows[i].Panes = []spawn.AgentPane{{Pid: 42}}
			}
		}
		launcher.mu.Unlock()
		svc2 := newTestWorkerService(launcher, status.get)
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		list, err := svc2.List(rail, db, 0, 0)
		if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 {
			t.Fatalf("restarted live finish_requested = %+v, %v; want still running", list.Workers, err)
		}
		res, err := svc2.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId})
		if err != nil || res.State != SessionStateFinishRequested {
			t.Fatalf("Finish after live restart = %+v, %v; want finish_requested", res, err)
		}
		status.set(sessionId, spawn.SessionStatusIdle)
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("drain Reconcile: %v", err)
		}
		launcher.mu.Lock()
		killed := slices.Clone(launcher.killCalls)
		launcher.mu.Unlock()
		if len(killed) != 1 || killed[0] != "@w1" {
			t.Fatalf("killed windows = %v, want [@w1]", killed)
		}
	})

	t.Run("dead active applies dead policy", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		settleTickets()
		second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		svc1 := newTestWorkerService(launcher, nil)
		if _, err := svc1.Start(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Start: %v", err)
		}
		claimed, err := ticket.Get(rail, db, first.RecordId)
		if err != nil {
			t.Fatalf("Get claimed ticket: %v", err)
		}
		sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
		probe := newFakeWorkerProbe()
		probe.set(sessionId, spawn.OpenCodeSessionProbe{Known: true})
		launcher.removeWindow("@w1")
		svc2 := newTestWorkerService(launcher, nil, WithOpenCodeSessionProbe(probe.probe))
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		comments, err := ticket.ListComments(rail, db, first.RecordId)
		if err != nil || len(comments) != 1 {
			t.Fatalf("comments = %+v, %v; want one failure comment", comments, err)
		}
		list, err := svc2.List(rail, db, 0, 0)
		if err != nil || len(list.Workers) != 1 || list.Workers[0].Started || list.Workers[0].State != StateStopped || len(list.Workers[0].CurrentTickets) != 0 || list.Workers[0].NextTicket == nil || list.Workers[0].NextTicket.ID != second.RecordId {
			t.Fatalf("restarted dead worker = %+v, %v; want stopped not retried", list.Workers, err)
		}
	})

	t.Run("stopped draining tracks without claiming then stops", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		settleTickets()
		second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		status := newFakeWorkerStatus()
		svc1, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
		if _, err := svc1.Stop(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		status.set(sessionId, spawn.SessionStatusWorking)
		svc2 := newTestWorkerService(launcher, status.get)
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		list, err := svc2.List(rail, db, 0, 0)
		if err != nil || len(list.Workers) != 1 || !list.Workers[0].Draining || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
			t.Fatalf("restarted draining worker = %+v, %v", list.Workers, err)
		}
		if _, err := ticket.Transition(rail, db, first.RecordId, ticket.StatusDone, "finished"); err != nil {
			t.Fatalf("transition done: %v", err)
		}
		if _, err := svc2.Finish(rail, db, FinishParam{TicketId: first.RecordId, SessionId: sessionId}); err != nil {
			t.Fatalf("Finish: %v", err)
		}
		status.set(sessionId, spawn.SessionStatusIdle)
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("drain Reconcile: %v", err)
		}
		list, err = svc2.List(rail, db, 0, 0)
		if err != nil || len(list.Workers) != 1 || list.Workers[0].Started || list.Workers[0].Draining || list.Workers[0].State != StateStopped {
			t.Fatalf("worker after drain = %+v, %v; want stopped", list.Workers, err)
		}
		secondAfter, err := ticket.Get(rail, db, second.RecordId)
		if err != nil || secondAfter.Status != ticket.StatusReady {
			t.Fatalf("second ticket = %+v, %v; want not claimed", secondAfter, err)
		}
	})

	t.Run("started with no unfinished session claims after restart", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
		launcher := newFakeWorkerLauncher()
		svc1 := newTestWorkerService(launcher, nil)
		if _, err := svc1.Start(rail, db, opt.RecordId); err != nil {
			t.Fatalf("Start: %v", err)
		}
		first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
		svc2 := newTestWorkerService(launcher, nil)
		if _, err := svc2.List(rail, db, 0, 0); err != nil {
			t.Fatalf("List: %v", err)
		}
		if err := svc2.Reconcile(rail, db); err != nil {
			t.Fatalf("restart Reconcile: %v", err)
		}
		list, err := svc2.List(rail, db, 0, 0)
		if err != nil || len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != first.RecordId {
			t.Fatalf("worker after restart = %+v, %v; want first claimed", list.Workers, err)
		}
	})
}
