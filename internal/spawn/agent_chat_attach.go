package spawn

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const ErrCodeAgentAlreadyRunning = "AGENT_ALREADY_RUNNING"

type AttachAgentChatTmuxResult struct {
	SessionId string `json:"sessionId"`
}

func AttachAgentChatTmux(rail miso.Rail, db *gorm.DB, sessionId string, launcher Launcher, checker *Checker) (AttachAgentChatTmuxResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AttachAgentChatTmuxResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	if launcher == nil {
		return AttachAgentChatTmuxResult{}, codedErr(ErrCodeTmuxUnavailable, "tmux is unavailable")
	}
	entry, err := ticket.LoadAgentChatEntry(rail, db, id)
	if err != nil {
		var misoErr *errs.MisoErr
		if errors.As(err, &misoErr) && misoErr.Code() == ticket.ErrCodeAgentChatNotFound {
			return AttachAgentChatTmuxResult{}, err
		}
		return AttachAgentChatTmuxResult{}, codedWrapErr(ErrCodeFailed, err, "Failed to load Agent Chat %s: %v", id, err)
	}
	spawns, err := agentChatSpawnRecords(rail, db, id)
	if err != nil {
		return AttachAgentChatTmuxResult{}, codedWrapErr(ErrCodeFailed, err, "Failed to load Agent Chat %s spawn records: %v", id, err)
	}
	if err := rejectLiveAgentChatTmux(rail, db, id, spawns, launcher, checker); err != nil {
		return AttachAgentChatTmuxResult{}, err
	}

	chatHome := strings.TrimSpace(entry.Home)
	home := chatHome
	if home == "" && len(entry.AttachedTickets) > 0 {
		home = strings.TrimSpace(entry.AttachedTickets[0].Home)
	}
	launch, err := prepareHomeTarget(rail, db, launcher, home)
	if err != nil {
		return AttachAgentChatTmuxResult{}, err
	}
	launch.sessionId = id
	homeSnapshot := strings.TrimSpace(launch.option.Name)
	windowName := fmt.Sprintf("%s-%s", homeSnapshot, shortId(id))
	windowId, err := launch.createWindow(launcher, windowName, nil, NewChatWindowCommand)
	if err != nil {
		return AttachAgentChatTmuxResult{}, err
	}
	if chatHome != "" {
		if err := ticket.SetHomeAgentChatTarget(rail, db, ticket.SetHomeAgentChatTargetParam{
			SessionId:      id,
			Home:           chatHome,
			TmuxSession:    launch.sessionName,
			TmuxWindowId:   windowId,
			TmuxWindowName: windowName,
		}); err != nil {
			rollbackAgentWindow(rail, launcher, launch.tmuxPath, windowId, "Agent Chat")
			return AttachAgentChatTmuxResult{}, codedWrapErr(ErrCodeFailed, err, "Failed to record Agent Chat: %v", err)
		}
	} else {
		if len(spawns) > 0 {
			if err := ticket.SetAgentSpawnTmuxTarget(rail, db, ticket.SetAgentSpawnTmuxTargetParam{
				SessionId:      id,
				TmuxSession:    launch.sessionName,
				TmuxWindowId:   windowId,
				TmuxWindowName: windowName,
			}); err != nil {
				rollbackAgentWindow(rail, launcher, launch.tmuxPath, windowId, "Agent Spawn")
				return AttachAgentChatTmuxResult{}, codedWrapErr(ErrCodeFailed, err, "Failed to record Agent Spawn tmux target: %v", err)
			}
		}
		if checker != nil {
			if err := checker.Check(rail, db, launcher); err != nil {
				rail.Warnf("Agent Chat attach check failed for %s: %v", id, err)
			}
		}
		ticket.NotifyAgentChatsChanged([]string{id})
	}
	return AttachAgentChatTmuxResult{SessionId: id}, nil
}

func rejectLiveAgentChatTmux(rail miso.Rail, db *gorm.DB, sessionId string, spawns []ticket.AgentSpawn, launcher Launcher, checker *Checker) error {
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil {
		return codedWrapErr(ErrCodeFailed, err, "Failed to load Agent Chat %s: %v", sessionId, err)
	}
	var rowPtr *ticket.AgentChat
	if found {
		rowPtr = &row
	}
	targets, _ := agentChatTmuxTargets(spawns, rowPtr, checker, sessionId)
	listing, err := liveAgentChatTmuxListing(launcher, targets)
	if err != nil {
		return mapTmuxListingError(err, ErrCodeFailed, ErrCodeTmuxUnavailable)
	}
	if len(listing.liveTargets) > 0 {
		return agentChatAlreadyRunningError(sessionId)
	}
	return rejectLiveOpencodeProcessWindow(rail, launcher, listing, sessionId)
}

func agentChatAlreadyRunningError(sessionId string) error {
	return codedErr(ErrCodeAgentAlreadyRunning, "Agent Chat %s already has a live tmux window", sessionId)
}

func rejectLiveOpencodeProcessWindow(rail miso.Rail, launcher Launcher, listing agentChatTmuxListing, sessionId string) error {
	processes, err := launcher.ListProcesses()
	if err != nil {
		rail.Warnf("Agent Chat attach could not list processes: %v", err)
		return nil
	}
	process, found := findOpencodeProcess(processes, sessionId)
	if !found {
		return nil
	}
	liveWindows := make([]AgentWindow, 0, len(listing.windows))
	for _, window := range listing.windows {
		if listing.live[windowKey(window.Session, window.WindowId)] {
			liveWindows = append(liveWindows, window)
		}
	}
	if _, matched := findAgentWindowForProcess(liveWindows, process); matched {
		return agentChatAlreadyRunningError(sessionId)
	}
	return nil
}
