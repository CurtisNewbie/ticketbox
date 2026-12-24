package spawn

import (
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	ActionTmux     = "tmux"
	ActionTerminal = "terminal"
)

const (
	ErrCodeAgentNotAttached = "AGENT_NOT_ATTACHED"
	ErrCodeAgentNotRunning  = "AGENT_NOT_RUNNING"
	ErrCodeAgentShowFailed  = "AGENT_SHOW_FAILED"
)

type ShowResult struct {
	Action string `json:"action"`
}

func requireTicketId(ticketId string) (string, error) {
	id := strings.TrimSpace(ticketId)
	if id == "" {
		return "", codedErr(ErrCodeValidationFailed, "Ticket id is required")
	}
	return id, nil
}

func ShowAgent(rail miso.Rail, db *gorm.DB, ticketId string, launcher Launcher, terminal TerminalLauncher, checker *Checker) (ShowResult, error) {
	id, err := requireTicketId(ticketId)
	if err != nil {
		return ShowResult{}, err
	}
	if checker == nil {
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent status is unavailable")
	}
	if terminal == nil {
		return ShowResult{}, codedErr(ErrCodeAgentShowFailed, "Terminal is unavailable")
	}
	spawn, attached, err := ticket.FindAgentSpawn(rail, db, id)
	if err != nil {
		return ShowResult{}, err
	}
	if attached {
		return showStoredAgent(rail, db, id, spawn, launcher, terminal, checker)
	}
	sessionId, err := ticket.FindRemarkAgentSession(rail, db, id)
	if err != nil {
		return ShowResult{}, err
	}
	if sessionId == "" {
		return ShowResult{}, codedErr(ErrCodeAgentNotAttached, "Ticket %s has no Agent Attachment", id)
	}
	state, ok := checker.remarkSession(sessionId)
	if !ok || !state.Running {
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent for ticket %s is not running", id)
	}
	if state.TmuxSession != "" && state.TmuxWindowId != "" {
		tmuxPath, err := launcher.ResolveBinary("tmux")
		if err != nil {
			return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "tmux is unavailable: %v", err)
		}
		windows, err := launcher.ListWindows(tmuxPath)
		if err != nil {
			return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to list tmux windows: %v", err)
		}
		if !liveWindowKeys(windows)[windowKey(state.TmuxSession, state.TmuxWindowId)] {
			if err := checker.MarkSessionStopped(rail, db, sessionId); err != nil {
				rail.Warnf("Failed to mark remark Agent Attachment %s stopped: %v", sessionId, err)
			}
			return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent for ticket %s is not running", id)
		}
		return showTmuxTarget(tmuxPath, state.TmuxSession, state.TmuxWindowId, launcher, terminal)
	}
	if state.Tty == "" {
		return ShowResult{}, codedErr(ErrCodeAgentShowFailed, "Agent for ticket %s has no terminal to show", id)
	}
	if err := terminal.ActivateClient(state.Tty); err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to activate terminal app: %v", err)
	}
	return ShowResult{Action: ActionTerminal}, nil
}

func showStoredAgent(rail miso.Rail, db *gorm.DB, id string, spawn ticket.AgentSpawn, launcher Launcher, terminal TerminalLauncher, checker *Checker) (ShowResult, error) {
	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "tmux is unavailable: %v", err)
	}
	if !checker.Running(spawn.RecordId) {
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent for ticket %s is not running", id)
	}
	windows, err := launcher.ListWindows(tmuxPath)
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to list tmux windows: %v", err)
	}
	if !liveWindowKeys(windows)[windowKey(spawn.TmuxSession, spawn.TmuxWindowId)] {
		if err := checker.MarkStopped(rail, db, spawn.RecordId); err != nil {
			rail.Warnf("Failed to mark Agent Attachment %s stopped: %v", spawn.RecordId, err)
		}
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent for ticket %s is not running", id)
	}
	return showTmuxTarget(tmuxPath, spawn.TmuxSession, spawn.TmuxWindowId, launcher, terminal)
}

func showTmuxTarget(tmuxPath, session, windowId string, launcher Launcher, terminal TerminalLauncher) (ShowResult, error) {
	clients, err := launcher.ListClients(tmuxPath)
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to list tmux clients: %v", err)
	}
	if len(clients) > 0 {
		if err := launcher.SelectWindow(tmuxPath, session, windowId); err != nil {
			return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to select tmux window: %v", err)
		}
		for _, client := range clients {
			if err := launcher.SwitchClient(tmuxPath, client, session); err != nil {
				return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to switch tmux client: %v", err)
			}
		}
		for _, client := range clients {
			if err := terminal.ActivateClient(client); err != nil {
				return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to activate terminal app: %v", err)
			}
		}
		return ShowResult{Action: ActionTmux}, nil
	}
	if err := terminal.OpenTerminal(tmuxPath, session, windowId); err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to open Terminal: %v", err)
	}
	return ShowResult{Action: ActionTerminal}, nil
}

func ListTickets(rail miso.Rail, db *gorm.DB, p ticket.ListParam, deleted bool, checker *Checker) (ticket.ListResult, error) {
	var res ticket.ListResult
	var err error
	if deleted {
		res, err = ticket.ListDeleted(rail, db, p)
	} else {
		res, err = ticket.List(rail, db, p)
	}
	if err != nil {
		return ticket.ListResult{}, err
	}
	if err := applyTicketAttachments(rail, db, res.Tickets, deleted, checker); err != nil {
		return ticket.ListResult{}, err
	}
	return res, nil
}

func GetTicket(rail miso.Rail, db *gorm.DB, recordId string, checker *Checker) (ticket.Entry, error) {
	entry, err := ticket.Get(rail, db, recordId)
	if err != nil {
		return ticket.Entry{}, err
	}
	entries := []ticket.Entry{entry}
	if err := applyTicketAttachments(rail, db, entries, entry.Restorable, checker); err != nil {
		return ticket.Entry{}, err
	}
	return entries[0], nil
}

func applyTicketAttachments(rail miso.Rail, db *gorm.DB, entries []ticket.Entry, deleted bool, checker *Checker) error {
	for i := range entries {
		entry := &entries[i]
		if entry.AgentSpawnId != "" && entry.AgentAttachment == nil {
			spawn, attached, err := ticket.FindAgentSpawn(rail, db, entry.RecordId)
			if err != nil {
				return err
			}
			if attached {
				entry.AgentAttachment = &ticket.AgentAttachment{
					Agent:       spawn.Agent,
					TmuxSession: spawn.TmuxSession,
					TmuxWindow:  spawn.TmuxWindowName,
					SessionId:   spawn.SessionId,
				}
			}
		}
		if entry.AgentAttachment != nil && entry.AgentSpawnId != "" {
			if checker != nil {
				entry.AgentAttachment.Running = checker.Running(entry.AgentSpawnId)
				applyAttachmentSessionStatus(entry.AgentAttachment, checker.spawnStatus(entry.AgentSpawnId))
			}
			continue
		}
		if deleted || entry.Status != ticket.StatusFollowed || entry.AgentSpawnId != "" || entry.AgentAttachment != nil {
			continue
		}
		sessionId := ticket.RemarkSessionId(entry.FollowedRemark)
		if sessionId == "" {
			continue
		}
		var state trackedSessionState
		if checker != nil {
			state, _ = checker.remarkSession(sessionId)
		}
		entry.AgentAttachment = &ticket.AgentAttachment{
			Agent:       AgentOpencode,
			TmuxSession: state.TmuxSession,
			TmuxWindow:  state.TmuxWindowName,
			Running:     state.Running,
			SessionId:   sessionId,
		}
		if checker != nil {
			applyAttachmentSessionStatus(entry.AgentAttachment, checker.sessionStatus(sessionId))
		}
	}
	sessionIds := make([]string, 0, len(entries))
	for i := range entries {
		attachment := entries[i].AgentAttachment
		if attachment != nil && attachment.SessionId != "" {
			sessionIds = append(sessionIds, attachment.SessionId)
		}
	}
	unreadBySession, err := ticket.AgentChatUnreadBySessionIds(rail, db, sessionIds)
	if err != nil {
		return err
	}
	for i := range entries {
		attachment := entries[i].AgentAttachment
		if attachment != nil {
			attachment.Unread = unreadBySession[attachment.SessionId]
		}
	}
	return nil
}

type TicketAttachment struct {
	AgentAttachment    *ticket.AgentAttachment
	AgentChatSessionId string
}

func GetTicketAttachment(rail miso.Rail, db *gorm.DB, ticketId string, checker *Checker) (TicketAttachment, error) {
	attachment, err := GetAgentAttachment(rail, db, ticketId, checker)
	if err != nil {
		return TicketAttachment{}, err
	}
	sessionId, err := ticket.FindAgentChatSessionId(rail, db, ticketId)
	if err != nil {
		return TicketAttachment{}, err
	}
	return TicketAttachment{AgentAttachment: attachment, AgentChatSessionId: sessionId}, nil
}

func GetAgentAttachment(rail miso.Rail, db *gorm.DB, ticketId string, checker *Checker) (*ticket.AgentAttachment, error) {
	id, err := requireTicketId(ticketId)
	if err != nil {
		return nil, err
	}
	if checker == nil {
		return nil, codedErr(ErrCodeAgentNotRunning, "Agent status is unavailable")
	}
	spawn, attached, err := ticket.FindAgentSpawn(rail, db, id)
	if err != nil {
		return nil, err
	}
	if attached {
		attachment := &ticket.AgentAttachment{
			Agent:       spawn.Agent,
			TmuxSession: spawn.TmuxSession,
			TmuxWindow:  spawn.TmuxWindowName,
			Running:     checker.Running(spawn.RecordId),
			SessionId:   spawn.SessionId,
		}
		applyAttachmentSessionStatus(attachment, checker.spawnStatus(spawn.RecordId))
		if err := applyAttachmentUnread(rail, db, attachment); err != nil {
			return nil, err
		}
		return attachment, nil
	}
	sessionId, err := ticket.FindRemarkAgentSession(rail, db, id)
	if err != nil {
		return nil, err
	}
	if sessionId == "" {
		return nil, nil
	}
	state, _ := checker.remarkSession(sessionId)
	attachment := &ticket.AgentAttachment{
		Agent:       AgentOpencode,
		TmuxSession: state.TmuxSession,
		TmuxWindow:  state.TmuxWindowName,
		Running:     state.Running,
		SessionId:   sessionId,
	}
	applyAttachmentSessionStatus(attachment, checker.sessionStatus(sessionId))
	if err := applyAttachmentUnread(rail, db, attachment); err != nil {
		return nil, err
	}
	return attachment, nil
}

func applyAttachmentUnread(rail miso.Rail, db *gorm.DB, attachment *ticket.AgentAttachment) error {
	if attachment == nil || attachment.SessionId == "" {
		return nil
	}
	unreadBySession, err := ticket.AgentChatUnreadBySessionIds(rail, db, []string{attachment.SessionId})
	if err != nil {
		return err
	}
	attachment.Unread = unreadBySession[attachment.SessionId]
	return nil
}
