package spawn

import (
	"errors"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const ErrCodeAgentCloseFailed = "AGENT_CLOSE_FAILED"

type CloseAgentChatTmuxResult struct {
	SessionId string `json:"sessionId"`
}

func CloseAgentChatTmux(rail miso.Rail, db *gorm.DB, sessionId string, launcher Launcher, checker *Checker) (CloseAgentChatTmuxResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return CloseAgentChatTmuxResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return CloseAgentChatTmuxResult{}, err
	}
	if !observed {
		return CloseAgentChatTmuxResult{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	if checker == nil {
		return CloseAgentChatTmuxResult{}, codedErr(ErrCodeAgentNotRunning, "Agent status is unavailable")
	}
	if launcher == nil {
		return CloseAgentChatTmuxResult{}, codedErr(ErrCodeAgentCloseFailed, "tmux is unavailable")
	}
	spawns, err := agentChatSpawnRecords(rail, db, id)
	if err != nil {
		return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to load Agent Chat %s spawn records: %v", id, err)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, id)
	if err != nil {
		return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to load Agent Chat %s: %v", id, err)
	}
	homeTargetRecorded := found && ticket.AgentChatHomeAttached(row)
	var rowPtr *ticket.AgentChat
	if found {
		rowPtr = &row
	}
	targets, hasTrackedState := agentChatTmuxTargets(spawns, rowPtr, checker, id)
	if len(targets) == 0 {
		return CloseAgentChatTmuxResult{}, codedErr(ErrCodeAgentNotRunning, "Agent Chat %s has no running tmux window", id)
	}

	listing, err := liveAgentChatTmuxListing(launcher, targets)
	if err != nil {
		return CloseAgentChatTmuxResult{}, mapTmuxListingError(err, ErrCodeAgentCloseFailed, ErrCodeAgentCloseFailed)
	}
	tmuxPath := listing.tmuxPath
	liveTargets := listing.liveTargets
	if len(liveTargets) == 0 {
		if !homeTargetRecorded {
			return CloseAgentChatTmuxResult{}, codedErr(ErrCodeAgentNotRunning, "Agent Chat %s has no running tmux window", id)
		}
		return detachHomeAgentChat(rail, db, checker, spawns, hasTrackedState, id)
	}
	for _, target := range liveTargets {
		if err := launcher.KillWindow(tmuxPath, target.windowId); err != nil {
			return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to close tmux window %s: %v", target.windowId, err)
		}
	}
	if homeTargetRecorded {
		return detachHomeAgentChat(rail, db, checker, spawns, hasTrackedState, id)
	}
	if err := markAgentChatStopped(rail, db, checker, spawns, hasTrackedState, id); err != nil {
		return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to update Agent Chat %s state: %v", id, err)
	}
	if _, err := ticket.RemoveAgentChat(rail, db, id); err != nil {
		var misoErr *errs.MisoErr
		if !(errors.As(err, &misoErr) && misoErr.Code() == ticket.ErrCodeAgentChatAttached) {
			return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to remove detached Agent Chat %s: %v", id, err)
		}
	}
	return CloseAgentChatTmuxResult{SessionId: id}, nil
}

func detachHomeAgentChat(rail miso.Rail, db *gorm.DB, checker *Checker, spawns []ticket.AgentSpawn, hasTrackedState bool, sessionId string) (CloseAgentChatTmuxResult, error) {
	if err := markAgentChatStopped(rail, db, checker, spawns, hasTrackedState, sessionId); err != nil {
		return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to update Agent Chat %s state: %v", sessionId, err)
	}
	if err := ticket.ClearHomeAgentChatTarget(rail, db, sessionId); err != nil {
		return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to clear Agent Chat %s tmux target: %v", sessionId, err)
	}
	checker.markHomeChatStopped(sessionId)
	return CloseAgentChatTmuxResult{SessionId: sessionId}, nil
}

func agentChatSpawnRecords(rail miso.Rail, db *gorm.DB, sessionId string) ([]ticket.AgentSpawn, error) {
	rows := make([]ticket.AgentSpawn, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(ticket.TableAgentSpawn).
		Eq("session_id", sessionId).
		Order("record_id").
		Scan(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func markAgentChatStopped(rail miso.Rail, db *gorm.DB, checker *Checker, spawns []ticket.AgentSpawn, hasTrackedState bool, sessionId string) error {
	for _, spawn := range spawns {
		if err := checker.MarkStopped(rail, db, spawn.RecordId); err != nil {
			return err
		}
	}
	if hasTrackedState {
		if err := checker.MarkSessionStopped(rail, db, sessionId); err != nil {
			return err
		}
	}
	return nil
}
