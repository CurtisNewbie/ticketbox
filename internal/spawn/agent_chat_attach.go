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

type AttachAgentChatTmuxResult struct {
	SessionId string `json:"sessionId"`
}

func AttachAgentChatTmux(rail miso.Rail, db *gorm.DB, sessionId string, launcher Launcher, terminal TerminalLauncher, checker *Checker) (AttachAgentChatTmuxResult, error) {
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
	chatHome := strings.TrimSpace(entry.Home)
	row, found, err := ticket.FindAgentChatRow(rail, db, id)
	if err != nil {
		return AttachAgentChatTmuxResult{}, codedWrapErr(ErrCodeFailed, err, "Failed to load Agent Chat %s: %v", id, err)
	}
	var rowPtr *ticket.AgentChat
	if found {
		rowPtr = &row
	}
	targets, _ := agentChatTmuxTargets(spawns, rowPtr, checker, id)
	listing, err := liveAgentChatTmuxListing(launcher, targets)
	if err != nil {
		return AttachAgentChatTmuxResult{}, mapTmuxListingError(err, ErrCodeFailed, ErrCodeTmuxUnavailable)
	}
	window, matched := liveOpencodeProcessWindow(rail, launcher, listing, id)
	if matched {
		if err := bindAndRefreshAttachAgentChatTarget(rail, db, id, chatHome, spawns, window, launcher, checker); err != nil {
			return AttachAgentChatTmuxResult{}, err
		}
	}
	if matched || len(listing.liveTargets) > 0 {
		if terminal == nil {
			return AttachAgentChatTmuxResult{}, codedErr(ErrCodeAgentShowFailed, "Terminal is unavailable")
		}
		session, windowId := window.Session, window.WindowId
		if !matched {
			target := listing.liveTargets[0]
			session, windowId = target.session, target.windowId
		}
		if _, err := showTmuxTarget(listing.tmuxPath, session, windowId, launcher, terminal); err != nil {
			return AttachAgentChatTmuxResult{}, err
		}
		return AttachAgentChatTmuxResult{SessionId: id}, nil
	}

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

func liveOpencodeProcessWindow(rail miso.Rail, launcher Launcher, listing agentChatTmuxListing, sessionId string) (AgentWindow, bool) {
	processes, err := launcher.ListProcesses()
	if err != nil {
		rail.Warnf("Agent Chat attach could not list processes: %v", err)
		return AgentWindow{}, false
	}
	process, found := findOpencodeProcess(processes, sessionId)
	if !found {
		return AgentWindow{}, false
	}
	window, matched := findAgentWindowForProcess(liveWindowsFromListing(listing), process)
	if !matched {
		return AgentWindow{}, false
	}
	return window, true
}

func bindAndRefreshAttachAgentChatTarget(rail miso.Rail, db *gorm.DB, id, chatHome string, spawns []ticket.AgentSpawn, window AgentWindow, launcher Launcher, checker *Checker) error {
	wroteSpawnTarget := false
	if chatHome != "" {
		if err := ticket.SetHomeAgentChatTarget(rail, db, ticket.SetHomeAgentChatTargetParam{
			SessionId:      id,
			Home:           chatHome,
			TmuxSession:    window.Session,
			TmuxWindowId:   window.WindowId,
			TmuxWindowName: window.WindowName,
		}); err != nil {
			return codedWrapErr(ErrCodeFailed, err, "Failed to record Agent Chat: %v", err)
		}
	} else if len(spawns) > 0 {
		if err := ticket.SetAgentSpawnTmuxTarget(rail, db, ticket.SetAgentSpawnTmuxTargetParam{
			SessionId:      id,
			TmuxSession:    window.Session,
			TmuxWindowId:   window.WindowId,
			TmuxWindowName: window.WindowName,
		}); err != nil {
			return codedWrapErr(ErrCodeFailed, err, "Failed to record Agent Spawn tmux target: %v", err)
		}
		wroteSpawnTarget = true
	}
	if checker != nil {
		if err := checker.Check(rail, db, launcher); err != nil {
			rail.Warnf("Agent Chat attach check failed for %s: %v", id, err)
		}
	}
	if wroteSpawnTarget {
		ticket.NotifyAgentChatsChanged([]string{id})
	}
	return nil
}
