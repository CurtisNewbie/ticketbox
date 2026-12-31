// Seam: Worker domain/service — Worker Session release validation, force-finish, tmux close,
// ticket reset, Agent Chat link clearing, Worker auto-start and finished-session repair against
// temporary SQLite, fake launcher and real temporary Git repositories.
package worker

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestWorkerReleaseValidatesSessionIDAndRejectsUnknownOrNonWorkerSession(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	launcher := newFakeWorkerLauncher()
	svc := newTestWorkerService(launcher, nil)

	if _, err := svc.Release(rail, db, "   "); workerErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("Release blank error = %v, want %s", err, ErrCodeValidationFailed)
	}
	if _, err := svc.Release(rail, db, "ses_unknown_release"); workerErrorCode(err) != ErrCodeAgentSessionNotWorker {
		t.Fatalf("Release unknown error = %v, want %s", err, ErrCodeAgentSessionNotWorker)
	}
	if err := db.Create(&ticket.AgentChat{
		RecordId:  "rec_manual_release",
		SessionId: "ses_manual_release",
		Agent:     "opencode",
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed manual Agent Chat: %v", err)
	}
	if _, err := svc.Release(rail, db, "ses_manual_release"); workerErrorCode(err) != ErrCodeAgentSessionNotWorker {
		t.Fatalf("Release non-worker error = %v, want %s", err, ErrCodeAgentSessionNotWorker)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 || list.Workers[0].HomeOptionId != opt.RecordId || list.Workers[0].Started {
		t.Fatalf("workers after rejected releases = %+v, %v; want unchanged stopped", list.Workers, err)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	launcher.mu.Unlock()
	if len(killed) != 0 {
		t.Fatalf("killed windows after rejected releases = %v, want none", killed)
	}
}

func TestWorkerReleaseInsertsStartedWorkerStateWhenAbsent(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "No state row", ticket.StatusReady)
	const sessionId = "ses_release_insert_state"
	if err := db.Create(&WorkerSession{
		RecordId:     "rec_release_insert_state",
		SessionId:    sessionId,
		HomeOptionId: opt.RecordId,
		Home:         "ticketbox",
		TicketId:     tk.RecordId,
		State:        SessionStateActive,
		StartedAt:    atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed Worker Session: %v", err)
	}
	if _, found, err := loadWorkerState(rail, db, opt.RecordId); err != nil || found {
		t.Fatalf("worker state before release found=%v err=%v; want absent", found, err)
	}
	svc := newTestWorkerService(newFakeWorkerLauncher(), nil)
	res, err := svc.Release(rail, db, sessionId)
	if err != nil {
		t.Fatalf("Release: %v", err)
	}
	if res.SessionId != sessionId || res.TicketId != tk.RecordId {
		t.Fatalf("Release result = %+v, want session %s ticket %s", res, sessionId, tk.RecordId)
	}
	state, found, err := loadWorkerState(rail, db, opt.RecordId)
	if err != nil || !found || !state.Started {
		t.Fatalf("worker state after release = %+v found=%v err=%v; want inserted started=true", state, found, err)
	}
	var session WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.State != SessionStateFinished || session.FinishReason == nil || *session.FinishReason != "Released by user" {
		t.Fatalf("session after release = %+v, want finished with release reason", session)
	}
	after, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil || after.Status != ticket.StatusReady {
		t.Fatalf("ticket after release = %+v, %v; want ready unchanged", after, err)
	}
}

func TestWorkerReleaseMissingOrDeletedTicketWhenResetNeededFails(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
		const sessionId = "ses_missing_ticket"
		if err := db.Create(&WorkerSession{
			RecordId:     "rec_missing_ticket",
			SessionId:    sessionId,
			HomeOptionId: opt.RecordId,
			Home:         "ticketbox",
			TicketId:     "missingticketid",
			State:        SessionStateActive,
			StartedAt:    atom.Now(),
		}).Error; err != nil {
			t.Fatalf("seed Worker Session: %v", err)
		}
		svc := newTestWorkerService(newFakeWorkerLauncher(), nil)
		if _, err := svc.Release(rail, db, sessionId); workerErrorCode(err) != ErrCodeTicketNotFound {
			t.Fatalf("Release missing ticket error = %v, want %s", err, ErrCodeTicketNotFound)
		}
		var session WorkerSession
		if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
			t.Fatalf("load Worker Session: %v", err)
		}
		if session.State != SessionStateActive || session.FinishedAt != nil {
			t.Fatalf("session after failed release = %+v, want active unchanged", session)
		}
	})
	t.Run("deleted", func(t *testing.T) {
		db := newWorkerTestDB(t)
		rail := miso.EmptyRail()
		opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
		tk := createWorkerTicket(t, rail, db, "ticketbox", "Deleted", ticket.StatusReady)
		launcher := newFakeWorkerLauncher()
		svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil)
		if _, err := ticket.Delete(rail, db, tk.RecordId); err != nil {
			t.Fatalf("delete ticket: %v", err)
		}
		if _, err := svc.Release(rail, db, sessionId); workerErrorCode(err) != ErrCodeTicketNotFound {
			t.Fatalf("Release deleted ticket error = %v, want %s", err, ErrCodeTicketNotFound)
		}
		var session WorkerSession
		if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
			t.Fatalf("load Worker Session: %v", err)
		}
		if session.State != SessionStateActive || session.FinishedAt != nil {
			t.Fatalf("session after deleted-ticket release = %+v, want active unchanged", session)
		}
	})
}

func TestWorkerReleaseActiveSessionResetsTicketKeepsOtherSessionAgentChatWorktreeAndStartsWorker(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initWorkerGitRepo(t, repo)
	opt := createWorkerHomeOptionFull(t, rail, db, "ticketbox", repo, "", 2)
	first := createWorkerTicket(t, rail, db, "ticketbox", "First", ticket.StatusReady)
	settleTickets()
	second := createWorkerTicket(t, rail, db, "ticketbox", "Second", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc := newTestWorkerService(launcher, status.get)

	started, err := svc.Start(rail, db, opt.RecordId)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if len(started.CurrentTickets) != 2 {
		t.Fatalf("started currentTickets = %+v, want two", started.CurrentTickets)
	}
	firstNow, err := ticket.Get(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Get first: %v", err)
	}
	secondNow, err := ticket.Get(rail, db, second.RecordId)
	if err != nil {
		t.Fatalf("Get second: %v", err)
	}
	firstSession := ticket.RemarkSessionId(firstNow.FollowedRemark)
	secondSession := ticket.RemarkSessionId(secondNow.FollowedRemark)
	if firstSession == "" || secondSession == "" || firstSession == secondSession {
		t.Fatalf("sessions = %q/%q, want distinct", firstSession, secondSession)
	}
	firstSpawn, found, err := ticket.FindAgentSpawn(rail, db, first.RecordId)
	if err != nil || !found {
		t.Fatalf("FindAgentSpawn first = %+v found=%v err=%v", firstSpawn, found, err)
	}
	secondSpawn, found, err := ticket.FindAgentSpawn(rail, db, second.RecordId)
	if err != nil || !found {
		t.Fatalf("FindAgentSpawn second = %+v found=%v err=%v", secondSpawn, found, err)
	}
	if _, err := ticket.ObserveAgentChatSession(rail, db, firstSession); err != nil {
		t.Fatalf("observe first Agent Chat: %v", err)
	}
	if _, err := ticket.ObserveAgentChatSession(rail, db, secondSession); err != nil {
		t.Fatalf("observe second Agent Chat: %v", err)
	}
	firstShort := ticketShortId(first.RecordId)
	firstWorktree := filepath.Join(root, "repo-worker-"+firstShort)
	firstBranch := "ticket-" + firstShort
	keepFile := filepath.Join(firstWorktree, "keep.txt")
	if err := os.WriteFile(keepFile, []byte("review state"), 0o644); err != nil {
		t.Fatalf("write worktree review state: %v", err)
	}

	stopped, err := svc.Stop(rail, db, opt.RecordId)
	if err != nil || stopped.Started || !stopped.Draining {
		t.Fatalf("Stop = %+v, %v; want stopped draining", stopped, err)
	}
	changes, unsubscribe := ticket.SubscribeWorkerChanges()
	defer unsubscribe()

	res, err := svc.Release(rail, db, firstSession)
	if err != nil {
		t.Fatalf("Release: %v", err)
	}
	if res.SessionId != firstSession || res.TicketId != first.RecordId {
		t.Fatalf("Release result = %+v, want session %s ticket %s", res, firstSession, first.RecordId)
	}
	expectWorkerChanged(t, changes)

	var released WorkerSession
	if err := db.Where("session_id = ?", firstSession).First(&released).Error; err != nil {
		t.Fatalf("load released session: %v", err)
	}
	if released.State != SessionStateFinished || released.FinishReason == nil || *released.FinishReason != "Released by user" || released.FinishedAt == nil {
		t.Fatalf("released session = %+v, want finished with release reason and finished_at", released)
	}
	var other WorkerSession
	if err := db.Where("session_id = ?", secondSession).First(&other).Error; err != nil {
		t.Fatalf("load other session: %v", err)
	}
	if other.State != SessionStateActive || other.FinishReason != nil || other.FinishedAt != nil {
		t.Fatalf("other session = %+v, want active unchanged", other)
	}

	firstAfter, err := ticket.Get(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Get first after release: %v", err)
	}
	if firstAfter.Status != ticket.StatusReady || firstAfter.AgentChatSessionId != "" {
		t.Fatalf("first ticket after release = %+v, want ready without chat link", firstAfter)
	}
	if link, err := ticket.FindAgentChatSessionId(rail, db, first.RecordId); err != nil || link != "" {
		t.Fatalf("first ticket link after release = %q, %v; want cleared", link, err)
	}
	if _, attached, err := ticket.FindAgentSpawn(rail, db, first.RecordId); err != nil || attached {
		t.Fatalf("first ticket attachment after release = %v, %v; want cleared", attached, err)
	}
	secondAfter, err := ticket.Get(rail, db, second.RecordId)
	if err != nil {
		t.Fatalf("Get second after release: %v", err)
	}
	if secondAfter.Status != ticket.StatusFollowed || secondAfter.AgentChatSessionId != secondSession {
		t.Fatalf("second ticket after release = %+v, want followed with retained link %s", secondAfter, secondSession)
	}
	if _, attached, err := ticket.FindAgentSpawn(rail, db, second.RecordId); err != nil || !attached {
		t.Fatalf("second ticket attachment after release = %v, %v; want retained", attached, err)
	}
	if _, found, err := ticket.FindAgentChatRow(rail, db, firstSession); err != nil || !found {
		t.Fatalf("released Agent Chat row found=%v err=%v; want retained", found, err)
	}
	if _, found, err := ticket.FindAgentChatRow(rail, db, secondSession); err != nil || !found {
		t.Fatalf("other Agent Chat row found=%v err=%v; want retained", found, err)
	}
	if info, err := os.Stat(firstWorktree); err != nil || !info.IsDir() {
		t.Fatalf("worktree after release = %+v, %v; want retained", info, err)
	}
	if data, err := os.ReadFile(keepFile); err != nil || string(data) != "review state" {
		t.Fatalf("worktree review file after release = %q, %v; want retained", data, err)
	}
	if got := runWorkerGit(t, firstWorktree, "rev-parse", "--abbrev-ref", "HEAD"); got != firstBranch {
		t.Fatalf("worktree branch after release = %q, want %q", got, firstBranch)
	}

	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if !slices.Contains(killed, firstSpawn.TmuxWindowId) || slices.Contains(killed, secondSpawn.TmuxWindowId) {
		t.Fatalf("killed windows = %v, want %s closed and %s kept", killed, firstSpawn.TmuxWindowId, secondSpawn.TmuxWindowId)
	}
	if windowCount != 2 {
		t.Fatalf("windows = %d, want no new claim during release", windowCount)
	}

	state, found, err := loadWorkerState(rail, db, opt.RecordId)
	if err != nil || !found || !state.Started {
		t.Fatalf("worker state after release = %+v found=%v err=%v; want started=true", state, found, err)
	}
	list, err := svc.List(rail, db, 0, 0)
	if err != nil || len(list.Workers) != 1 {
		t.Fatalf("List after release = %+v, %v", list, err)
	}
	entry := list.Workers[0]
	if !entry.Started || entry.Draining || entry.ActiveCount != 1 || len(entry.CurrentTickets) != 1 || entry.CurrentTickets[0].ID != second.RecordId {
		t.Fatalf("worker entry after release = %+v, want started with only second ticket active", entry)
	}
}

func TestWorkerReleaseFinishRequestedSessionForceFinishesAndKeepsDoneTicket(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Done ticket", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
	spawnRow, found, err := ticket.FindAgentSpawn(rail, db, tk.RecordId)
	if err != nil || !found {
		t.Fatalf("FindAgentSpawn = %+v found=%v err=%v", spawnRow, found, err)
	}
	status.set(sessionId, spawn.SessionStatusWorking)
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusDone, "merged"); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	if _, err := svc.Finish(rail, db, FinishParam{TicketId: tk.RecordId, SessionId: sessionId, Reason: "turn done"}); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if _, err := ticket.ObserveAgentChatSession(rail, db, sessionId); err != nil {
		t.Fatalf("observe Agent Chat: %v", err)
	}
	if _, err := svc.Stop(rail, db, opt.RecordId); err != nil {
		t.Fatalf("Stop: %v", err)
	}

	res, err := svc.Release(rail, db, sessionId)
	if err != nil {
		t.Fatalf("Release: %v", err)
	}
	if res.SessionId != sessionId || res.TicketId != tk.RecordId {
		t.Fatalf("Release result = %+v, want session %s ticket %s", res, sessionId, tk.RecordId)
	}
	var session WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.State != SessionStateFinished || session.FinishReason == nil || *session.FinishReason != "Released by user" || session.FinishedAt == nil {
		t.Fatalf("session after release = %+v, want forced finished with release reason", session)
	}
	after, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Get ticket: %v", err)
	}
	if after.Status != ticket.StatusDone || after.DoneRemark != "merged" || after.AgentChatSessionId != "" {
		t.Fatalf("done ticket after release = %+v, want done unchanged without chat link", after)
	}
	if link, err := ticket.FindAgentChatSessionId(rail, db, tk.RecordId); err != nil || link != "" {
		t.Fatalf("link after release = %q, %v; want cleared", link, err)
	}
	if _, found, err := ticket.FindAgentChatRow(rail, db, sessionId); err != nil || !found {
		t.Fatalf("Agent Chat row after release found=%v err=%v; want retained", found, err)
	}
	launcher.mu.Lock()
	killed := slices.Clone(launcher.killCalls)
	launcher.mu.Unlock()
	if !slices.Contains(killed, spawnRow.TmuxWindowId) {
		t.Fatalf("killed windows = %v, want %s closed", killed, spawnRow.TmuxWindowId)
	}
	state, found, err := loadWorkerState(rail, db, opt.RecordId)
	if err != nil || !found || !state.Started {
		t.Fatalf("worker state after release = %+v found=%v err=%v; want started=true", state, found, err)
	}
}

func TestWorkerReleaseFinishedSessionRepairsStuckFollowedTicketAndDeadLink(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	tk := createWorkerTicket(t, rail, db, "ticketbox", "Failed launch", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	probe := newFakeWorkerProbe()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil, WithOpenCodeSessionProbe(probe.probe))
	probe.set(sessionId, spawn.OpenCodeSessionProbe{Known: true})
	launcher.removeWindow("@w1")
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile failed-launch policy: %v", err)
	}
	var before WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&before).Error; err != nil {
		t.Fatalf("load finished Worker Session: %v", err)
	}
	if before.State != SessionStateFinished || before.FinishedAt == nil {
		t.Fatalf("session before release = %+v, want finished by failure policy", before)
	}
	stuck, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil || stuck.Status != ticket.StatusFollowed || stuck.AgentChatSessionId != sessionId {
		t.Fatalf("stuck ticket before release = %+v, %v; want followed linked to %s", stuck, err, sessionId)
	}
	if _, err := ticket.ObserveAgentChatSession(rail, db, sessionId); err != nil {
		t.Fatalf("observe Agent Chat: %v", err)
	}
	changes, unsubscribe := ticket.SubscribeWorkerChanges()
	defer unsubscribe()

	res, err := svc.Release(rail, db, sessionId)
	if err != nil {
		t.Fatalf("Release: %v", err)
	}
	if res.SessionId != sessionId || res.TicketId != tk.RecordId {
		t.Fatalf("Release result = %+v, want session %s ticket %s", res, sessionId, tk.RecordId)
	}
	expectWorkerChanged(t, changes)
	var afterSession WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&afterSession).Error; err != nil {
		t.Fatalf("load Worker Session after release: %v", err)
	}
	if afterSession.State != SessionStateFinished || afterSession.FinishedAt == nil || afterSession.FinishedAt.UnixMilli() != before.FinishedAt.UnixMilli() || afterSession.FinishReason != nil {
		t.Fatalf("finished session after release = %+v, want finished row kept unchanged", afterSession)
	}
	after, err := ticket.Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Get ticket after release: %v", err)
	}
	if after.Status != ticket.StatusReady || after.AgentChatSessionId != "" {
		t.Fatalf("ticket after release = %+v, want ready without chat link", after)
	}
	if link, err := ticket.FindAgentChatSessionId(rail, db, tk.RecordId); err != nil || link != "" {
		t.Fatalf("link after release = %q, %v; want cleared", link, err)
	}
	if _, found, err := ticket.FindAgentChatRow(rail, db, sessionId); err != nil || !found {
		t.Fatalf("Agent Chat row after release found=%v err=%v; want retained", found, err)
	}
	comments, err := ticket.ListComments(rail, db, tk.RecordId)
	if err != nil || len(comments) != 1 || !strings.Contains(comments[0].Content, "ended unexpectedly") {
		t.Fatalf("failure comments after release = %+v, %v; want retained failure comment", comments, err)
	}
	state, found, err := loadWorkerState(rail, db, opt.RecordId)
	if err != nil || !found || !state.Started {
		t.Fatalf("worker state after finished release = %+v found=%v err=%v; want started=true", state, found, err)
	}
	launcher.mu.Lock()
	windowCount := len(launcher.windows)
	launcher.mu.Unlock()
	if windowCount != 1 {
		t.Fatalf("windows after release = %d, want no automatic retry during release", windowCount)
	}
}
