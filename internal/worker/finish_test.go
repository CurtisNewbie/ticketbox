// Seam: Worker domain/service — POST /ticket/agent/session/finish equivalent Finish operation:
// validation, idempotency, no ticket status change, drain to idle/error with tmux close and finish
// persistence while keeping the ticket's Agent Chat link.
package worker

import (
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestWorkerFinishValidatesTicketAndWorkerSession(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	claimed := createWorkerTicket(t, rail, db, "ticketbox", "Claimed", ticket.StatusReady)
	other := createWorkerTicket(t, rail, db, "ticketbox", "Other", ticket.StatusReady)
	deleted := createWorkerTicket(t, rail, db, "ticketbox", "Deleted", ticket.StatusReady)
	if _, err := ticket.Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}
	launcher := newFakeWorkerLauncher()
	svc, claimedEntry, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil)

	cases := []struct {
		name string
		p    FinishParam
		code string
	}{
		{"blank ticket", FinishParam{TicketId: "  ", SessionId: sessionId}, ErrCodeValidationFailed},
		{"blank session", FinishParam{TicketId: claimed.RecordId, SessionId: "  "}, ErrCodeValidationFailed},
		{"unknown ticket", FinishParam{TicketId: "nosuchid", SessionId: sessionId}, ErrCodeTicketNotFound},
		{"deleted ticket", FinishParam{TicketId: deleted.RecordId, SessionId: sessionId}, ErrCodeTicketNotFound},
		{"non worker session", FinishParam{TicketId: claimed.RecordId, SessionId: "ses_manual"}, ErrCodeAgentSessionNotWorker},
		{"other ticket", FinishParam{TicketId: other.RecordId, SessionId: sessionId}, ErrCodeWorkerSessionMismatch},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := svc.Finish(rail, db, c.p)
			if workerErrorCode(err) != c.code {
				t.Fatalf("Finish error = %v, want %s", err, c.code)
			}
		})
	}
	still, err := ticket.Get(rail, db, claimed.RecordId)
	if err != nil {
		t.Fatalf("Get claimed: %v", err)
	}
	if still.Status != ticket.StatusFollowed || still.FollowedRemark != claimedEntry.FollowedRemark {
		t.Fatalf("ticket after failed finishes = %+v, want unchanged followed", still)
	}
}

func TestWorkerFinishRequiresDoneTicketForActiveSession(t *testing.T) {
	for _, target := range []string{ticket.StatusFollowed, ticket.StatusReady, ticket.StatusClosed} {
		t.Run(target, func(t *testing.T) {
			db := newWorkerTestDB(t)
			rail := miso.EmptyRail()
			opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
			claimed := createWorkerTicket(t, rail, db, "ticketbox", "Claimed", ticket.StatusReady)
			launcher := newFakeWorkerLauncher()
			status := newFakeWorkerStatus()
			svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
			status.set(sessionId, spawn.SessionStatusWorking)
			if target != ticket.StatusFollowed {
				if _, err := ticket.Transition(rail, db, claimed.RecordId, target, ""); err != nil {
					t.Fatalf("transition to %s: %v", target, err)
				}
			}

			_, err := svc.Finish(rail, db, FinishParam{TicketId: claimed.RecordId, SessionId: sessionId, Reason: "ignored"})
			if workerErrorCode(err) != ErrCodeWorkerTicketNotDone {
				t.Fatalf("Finish on %s ticket error = %v, want %s", target, err, ErrCodeWorkerTicketNotDone)
			}
			if err == nil || !strings.Contains(err.Error(), "merge the code") || !strings.Contains(err.Error(), "user's agreement") || !strings.Contains(err.Error(), "Done") {
				t.Fatalf("Finish on %s ticket error message = %v, want merge-and-user-agreement Done hint", target, err)
			}
			var session WorkerSession
			if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
				t.Fatalf("load Worker Session: %v", err)
			}
			if session.State != SessionStateActive || session.FinishReason != nil || session.FinishRequestedAt != nil || session.FinishedAt != nil {
				t.Fatalf("session after refused finish = %+v, want active with no finish fields", session)
			}
			after, err := ticket.Get(rail, db, claimed.RecordId)
			if err != nil {
				t.Fatalf("Get ticket: %v", err)
			}
			if after.Status != target || after.AgentChatSessionId != sessionId {
				t.Fatalf("ticket after refused finish = %+v, want %s with retained chat link %s", after, target, sessionId)
			}
		})
	}
}

func TestWorkerFinishIsIdempotentAndDoesNotChangeTicketStatus(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	claimed := createWorkerTicket(t, rail, db, "ticketbox", "Claimed", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	status := newFakeWorkerStatus()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
	status.set(sessionId, spawn.SessionStatusWorking)
	if _, err := ticket.Transition(rail, db, claimed.RecordId, ticket.StatusDone, "merged"); err != nil {
		t.Fatalf("move ticket to done: %v", err)
	}

	first, err := svc.Finish(rail, db, FinishParam{TicketId: claimed.RecordId, SessionId: sessionId, Reason: "  turn done  "})
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if first.TicketId != claimed.RecordId || first.SessionId != sessionId || first.State != SessionStateFinishRequested {
		t.Fatalf("finish result = %+v, want finish_requested", first)
	}
	var session WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.FinishReason == nil || *session.FinishReason != "turn done" || session.FinishRequestedAt == nil {
		t.Fatalf("session after Finish = %+v, want trimmed reason and finish_requested_at", session)
	}
	after, err := ticket.Get(rail, db, claimed.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if after.Status != ticket.StatusDone {
		t.Fatalf("ticket status after Finish = %q, want done unchanged", after.Status)
	}
	again, err := svc.Finish(rail, db, FinishParam{TicketId: claimed.RecordId, SessionId: sessionId, Reason: "different"})
	if err != nil {
		t.Fatalf("second Finish: %v", err)
	}
	if again.State != SessionStateFinishRequested {
		t.Fatalf("second Finish state = %q, want finish_requested unchanged", again.State)
	}
	var unchanged WorkerSession
	if err := db.Where("session_id = ?", sessionId).First(&unchanged).Error; err != nil {
		t.Fatalf("reload Worker Session: %v", err)
	}
	if unchanged.FinishReason == nil || *unchanged.FinishReason != "turn done" {
		t.Fatalf("finish reason after second Finish = %+v, want first trimmed reason", unchanged.FinishReason)
	}
}

func TestWorkerFinishFinishedSessionOnNonDoneTicketIsIdempotent(t *testing.T) {
	db := newWorkerTestDB(t)
	rail := miso.EmptyRail()
	opt := createWorkerHomeOption(t, rail, db, "ticketbox", t.TempDir())
	claimed := createWorkerTicket(t, rail, db, "ticketbox", "Claimed", ticket.StatusReady)
	launcher := newFakeWorkerLauncher()
	svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, nil)
	if _, err := ticket.Transition(rail, db, claimed.RecordId, ticket.StatusClosed, ""); err != nil {
		t.Fatalf("close ticket: %v", err)
	}
	if err := svc.Reconcile(rail, db); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	res, err := svc.Finish(rail, db, FinishParam{TicketId: claimed.RecordId, SessionId: sessionId})
	if err != nil || res.State != SessionStateFinished {
		t.Fatalf("Finish closed-ticket finished session = %+v, %v; want idempotent finished", res, err)
	}
	after, err := ticket.Get(rail, db, claimed.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if after.Status != ticket.StatusClosed {
		t.Fatalf("ticket status after idempotent Finish = %q, want closed unchanged", after.Status)
	}
}

func TestWorkerFinishRequestedDrainsUntilIdleThenClosesTmuxAndKeepsLink(t *testing.T) {
	for _, finalStatus := range []string{spawn.SessionStatusIdle, spawn.SessionStatusError} {
		t.Run(finalStatus, func(t *testing.T) {
			db := newWorkerTestDB(t)
			rail := miso.EmptyRail()
			workDir := t.TempDir()
			opt := createWorkerHomeOption(t, rail, db, "ticketbox", workDir)
			claimed := createWorkerTicket(t, rail, db, "ticketbox", "Claimed", ticket.StatusReady)
			settleTickets()
			next := createWorkerTicket(t, rail, db, "ticketbox", "Next", ticket.StatusReady)
			launcher := newFakeWorkerLauncher()
			status := newFakeWorkerStatus()
			svc, _, sessionId := startWorkerClaim(t, rail, db, opt, launcher, status)
			status.set(sessionId, spawn.SessionStatusWorking)
			if _, err := ticket.Transition(rail, db, claimed.RecordId, ticket.StatusDone, "merged"); err != nil {
				t.Fatalf("move ticket to done: %v", err)
			}
			requested, err := svc.Finish(rail, db, FinishParam{TicketId: claimed.RecordId, SessionId: sessionId, Reason: "  done  "})
			if err != nil || requested.State != SessionStateFinishRequested {
				t.Fatalf("Finish = %+v, %v; want finish_requested", requested, err)
			}
			for _, alive := range []string{spawn.SessionStatusWorking, spawn.SessionStatusWaiting, ""} {
				status.set(sessionId, alive)
				if err := svc.Reconcile(rail, db); err != nil {
					t.Fatalf("Reconcile with status %q: %v", alive, err)
				}
				list, err := svc.List(rail, db, 0, 0)
				if err != nil {
					t.Fatalf("List: %v", err)
				}
				wantState := StateRunning
				if alive == spawn.SessionStatusWaiting {
					wantState = StateWaiting
				}
				if len(list.Workers) != 1 || !list.Workers[0].Started || list.Workers[0].State != wantState || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != claimed.RecordId {
					t.Fatalf("worker while drain status %q = %+v, want started %s with current ticket %s", alive, list.Workers, wantState, claimed.RecordId)
				}
				var session WorkerSession
				if err := db.Where("session_id = ?", sessionId).First(&session).Error; err != nil {
					t.Fatalf("load Worker Session: %v", err)
				}
				if session.State != SessionStateFinishRequested || session.FinishedAt != nil {
					t.Fatalf("session while drain status %q = %+v, want finish_requested without finished_at", alive, session)
				}
				launcher.mu.Lock()
				killed := slices.Clone(launcher.killCalls)
				launcher.mu.Unlock()
				if len(killed) != 0 {
					t.Fatalf("tmux killed before idle with status %q: %v", alive, killed)
				}
			}

			status.set(sessionId, finalStatus)
			if err := svc.Reconcile(rail, db); err != nil {
				t.Fatalf("Reconcile final: %v", err)
			}
			list, err := svc.List(rail, db, 0, 0)
			if err != nil {
				t.Fatalf("List final: %v", err)
			}
			if len(list.Workers) != 1 || list.Workers[0].State != StateRunning || len(list.Workers[0].CurrentTickets) != 1 || list.Workers[0].CurrentTickets[0].ID != next.RecordId {
				t.Fatalf("worker after drain = %+v, want running with next ticket %s claimed", list.Workers, next.RecordId)
			}
			launcher.mu.Lock()
			killed := slices.Clone(launcher.killCalls)
			windowCount := len(launcher.windows)
			launcher.mu.Unlock()
			if len(killed) != 1 || killed[0] != "@w1" {
				t.Fatalf("killed windows = %v, want [@w1]", killed)
			}
			if windowCount != 2 {
				t.Fatalf("windows = %d, want next ticket claimed after finish", windowCount)
			}
			finished, err := svc.Finish(rail, db, FinishParam{TicketId: claimed.RecordId, SessionId: sessionId})
			if err != nil {
				t.Fatalf("Finish after drain: %v", err)
			}
			if finished.State != SessionStateFinished {
				t.Fatalf("Finish after drain state = %q, want finished", finished.State)
			}
			ticketAfter, err := ticket.Get(rail, db, claimed.RecordId)
			if err != nil {
				t.Fatalf("Get ticket: %v", err)
			}
			if ticketAfter.Status != ticket.StatusDone || ticketAfter.AgentChatSessionId != sessionId {
				t.Fatalf("ticket after finish = %+v, want done with retained link %s", ticketAfter, sessionId)
			}
			comments, err := ticket.ListComments(rail, db, claimed.RecordId)
			if err != nil || len(comments) != 0 {
				t.Fatalf("comments after clean finish = %+v, %v; want none", comments, err)
			}
		})
	}
}
