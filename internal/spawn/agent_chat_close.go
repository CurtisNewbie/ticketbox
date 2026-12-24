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

type tmuxCloseTarget struct {
	session  string
	windowId string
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
	targets := make([]tmuxCloseTarget, 0, len(spawns)+2)
	seen := make(map[string]bool, len(spawns)+2)
	addTarget := func(session, windowId string) {
		key, ok := tmuxWindowTargetKey(session, windowId)
		if !ok || seen[key] {
			return
		}
		seen[key] = true
		targets = append(targets, tmuxCloseTarget{session: session, windowId: windowId})
	}
	for _, spawn := range spawns {
		addTarget(spawn.TmuxSession, spawn.TmuxWindowId)
	}
	if homeTargetRecorded {
		addTarget(row.TmuxSession, row.TmuxWindowId)
	}
	state, hasTrackedState := checker.trackedSession(id)
	if hasTrackedState {
		addTarget(state.TmuxSession, state.TmuxWindowId)
	}
	if len(targets) == 0 {
		return CloseAgentChatTmuxResult{}, codedErr(ErrCodeAgentNotRunning, "Agent Chat %s has no running tmux window", id)
	}

	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "tmux is unavailable: %v", err)
	}
	windows, err := launcher.ListWindows(tmuxPath)
	if err != nil {
		return CloseAgentChatTmuxResult{}, codedWrapErr(ErrCodeAgentCloseFailed, err, "Failed to list tmux windows: %v", err)
	}
	live := liveWindowKeys(windows)
	liveTargets := make([]tmuxCloseTarget, 0, len(targets))
	for _, target := range targets {
		if live[windowKey(target.session, target.windowId)] {
			liveTargets = append(liveTargets, target)
		}
	}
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

func tmuxWindowTargetKey(session, windowId string) (string, bool) {
	if session == "" || windowId == "" {
		return "", false
	}
	return windowKey(session, windowId), true
}
