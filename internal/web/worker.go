package web

import (
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

var workerService = worker.NewDynamicService(
	func() spawn.Launcher { return spawnLauncher },
	func(sessionId string) string {
		if spawnChecker == nil {
			return ""
		}
		return spawnChecker.SessionStatus(sessionId)
	},
	worker.WithOpenCodeSessionProbe(spawn.ProbeOpenCodeSession),
)

type ListWorkersReq struct {
	Page int `json:"page" form:"page"`
	Size int `json:"size" form:"size"`
}

type ListWorkersRes struct {
	Page    int            `json:"page"`
	Size    int            `json:"size"`
	Total   int64          `json:"total"`
	Workers []worker.Entry `json:"workers"`
}

type WorkerHomeOptionReq struct {
	HomeOptionId string `json:"homeOptionId"`
}

type ListWorkerSessionsReq struct {
	HomeOptionId string `json:"homeOptionId" form:"homeOptionId"`
	Page         int    `json:"page" form:"page"`
	Size         int    `json:"size" form:"size"`
}

type ListWorkerSessionsRes struct {
	Page     int                   `json:"page"`
	Size     int                   `json:"size"`
	Total    int64                 `json:"total"`
	Sessions []worker.SessionEntry `json:"sessions"`
}

type FinishAgentSessionReq struct {
	RecordId  string `json:"id"`
	SessionId string `json:"sessionId"`
	Reason    string `json:"reason"`
}

type ReleaseAgentSessionReq struct {
	SessionId string `json:"sessionId"`
}

// misoapi-http: GET /ticket/workers
// misoapi-desc: List Workers for active Home Options with non-stopped Workers (running, waiting, idle) first and stopped Workers last, each group in Home Option list order, before paging, with existing list paging defaults and limits; each entry carries state (waiting if any unfinished Worker Session waits, otherwise running if any unfinished session exists, otherwise stopped when stopped or blocked, otherwise idle), persisted started intent, draining (started=false with activeCount greater than 0), blocked and blockedReason for a Home Option without a usable absolute path or, when maxWorkers is greater than 1, without a Git worktree root path, maxWorkers, activeCount, currentTickets as a non-null array of {id,title,status} ordered oldest unfinished session first by startedAt then record id, queuedCount of claimable Ready tickets matching the Home name case-insensitively without a live Agent Attachment, and nextTicket {id,title} or null; invalid paging returns VALIDATION_FAILED
func ListWorkers(inb *miso.Inbound, req ListWorkersReq) (ListWorkersRes, error) {
	res, err := workerService.List(inb.Rail(), sqlite.GetDB(), req.Page, req.Size)
	if err != nil {
		return ListWorkersRes{}, err
	}
	return ListWorkersRes{Page: res.Page, Size: res.Size, Total: res.Total, Workers: res.Workers}, nil
}

// misoapi-http: GET /ticket/workers/sessions
// misoapi-desc: List a Home Option's Worker Sessions newest first by started time then record id with existing list paging defaults and limits; each entry carries sessionId, homeOptionId, home name snapshot, ticket {id,title,status,deleted} joined from the ticket row including deleted tickets, state (active, finish_requested or finished), finishReason (empty when none), startedAt, finishRequestedAt and finishedAt; returns VALIDATION_FAILED for blank homeOptionId or invalid paging and HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option
func ListWorkerSessions(inb *miso.Inbound, req ListWorkerSessionsReq) (ListWorkerSessionsRes, error) {
	res, err := workerService.ListSessions(inb.Rail(), sqlite.GetDB(), req.HomeOptionId, req.Page, req.Size)
	if err != nil {
		return ListWorkerSessionsRes{}, err
	}
	return ListWorkerSessionsRes{Page: res.Page, Size: res.Size, Total: res.Total, Sessions: res.Sessions}, nil
}

// misoapi-http: POST /ticket/workers/start
// misoapi-desc: Start a Home Option's Worker; persists started=true and claims Ready tickets into free Worker Session slots up to its maxWorkers; idempotent when already started and fills remaining free slots; returns the Worker entry; failure codes VALIDATION_FAILED for blank id, HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option, WORKER_HOME_PATH_MISSING for a Home Option without a usable absolute path, WORKER_HOME_NOT_GIT for a Home Option with maxWorkers greater than 1 whose path is not a Git repository root, and WORKER_DRAINING while a stopped Worker still drains its unfinished Worker Sessions
func StartWorker(inb *miso.Inbound, req WorkerHomeOptionReq) (worker.Entry, error) {
	return workerService.Start(inb.Rail(), sqlite.GetDB(), req.HomeOptionId)
}

// misoapi-http: POST /ticket/workers/stop
// misoapi-desc: Stop a Home Option's Worker; persists started=false, claims no new tickets and lets all active Worker Sessions continue draining; idempotent when already stopped or idle; returns the Worker entry; failure codes VALIDATION_FAILED for blank id and HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option
func StopWorker(inb *miso.Inbound, req WorkerHomeOptionReq) (worker.Entry, error) {
	return workerService.Stop(inb.Rail(), sqlite.GetDB(), req.HomeOptionId)
}

// misoapi-http: POST /ticket/agent/session/finish
// misoapi-desc: Request finish for a Worker Session without changing ticket status; validates a non-deleted ticket and matching Worker Session, rejects non-worker sessions with AGENT_SESSION_NOT_WORKER and Worker Sessions of another ticket with WORKER_SESSION_MISMATCH, rejects blank fields with VALIDATION_FAILED and unknown or deleted tickets with TICKET_NOT_FOUND, requires the ticket to be Done for an active session and otherwise fails with WORKER_TICKET_NOT_DONE and a merge-and-user-agreement hint without changing state, moves an active Done-ticket session to finish_requested with trimmed reason, returns success unchanged for an already finish_requested or finished matching session, and responds {id, sessionId, state}
func FinishAgentSession(inb *miso.Inbound, req FinishAgentSessionReq) (worker.FinishResult, error) {
	return workerService.Finish(inb.Rail(), sqlite.GetDB(), worker.FinishParam{
		TicketId:  req.RecordId,
		SessionId: req.SessionId,
		Reason:    req.Reason,
	})
}

// misoapi-http: POST /ticket/agent/session/release
// misoapi-desc: Force release one Worker Session under the per-Home Worker lock: validates a trimmed sessionId rejecting blank input with VALIDATION_FAILED, unknown or non-worker sessions with AGENT_SESSION_NOT_WORKER, and a missing or deleted linked ticket when reset is needed with TICKET_NOT_FOUND; closes the tmux target and finishes an active or finish_requested session with finishReason "Released by user" while keeping an already finished session row unchanged; moves a linked non-deleted Followed ticket to Ready with an empty remark leaving Done or other ticket statuses unchanged; clears the Agent Chat ticket link while keeping the Agent Chat row, transcript, worktree and branch; sets the Home Worker started=true without the draining rejection even when other Worker Sessions remain; notifies workers-changed and wakes the Home Worker; leaves other Worker Sessions untouched and responds {sessionId, ticketId}
func ReleaseAgentSession(inb *miso.Inbound, req ReleaseAgentSessionReq) (worker.ReleaseResult, error) {
	return workerService.Release(inb.Rail(), sqlite.GetDB(), req.SessionId)
}

func StartWorkers(rail miso.Rail) func() {
	return workerService.Run(rail, sqlite.GetDB())
}
