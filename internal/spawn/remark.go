package spawn

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type trackedSessionState struct {
	Running        bool
	TmuxSession    string
	TmuxWindowId   string
	TmuxWindowName string
	Tty            string
	TicketIds      []string
	LinkedCleared  bool
}

func groupTicketsBySession[T any](items []T, ticketId, sessionId func(T) string) map[string][]string {
	groups := make(map[string][]string)
	for _, item := range items {
		session := sessionId(item)
		groups[session] = append(groups[session], ticketId(item))
	}
	return groups
}

func groupRemarkTickets(tickets []ticket.RemarkAgentTicket) map[string][]string {
	return groupTicketsBySession(tickets,
		func(t ticket.RemarkAgentTicket) string { return t.TicketId },
		func(t ticket.RemarkAgentTicket) string { return t.SessionId })
}

func groupLinkedClearedTickets(tickets []ticket.LinkedClearedAgentTicket) map[string][]string {
	return groupTicketsBySession(tickets,
		func(t ticket.LinkedClearedAgentTicket) string { return t.TicketId },
		func(t ticket.LinkedClearedAgentTicket) string { return t.SessionId })
}

func linkedClearedSessionRunning(state trackedSessionState, status string) bool {
	if !state.LinkedCleared || !state.Running {
		return false
	}
	switch status {
	case SessionStatusWorking, SessionStatusWaiting, SessionStatusError:
		return true
	case SessionStatusIdle:
		_, ok := tmuxWindowTargetKey(state.TmuxSession, state.TmuxWindowId)
		return ok
	}
	return false
}

func findOpencodeProcess(processes []AgentProcess, sessionId string) (AgentProcess, bool) {
	if sessionId == "" {
		return AgentProcess{}, false
	}
	for _, process := range processes {
		if processRunsOpencode(process.Args, sessionId) {
			return process, true
		}
	}
	return AgentProcess{}, false
}

func processRunsOpencode(args, sessionId string) bool {
	fields := strings.Fields(args)
	if len(fields) == 0 || filepath.Base(fields[0]) != AgentOpencode {
		return false
	}
	for i := 1; i < len(fields); i++ {
		if fields[i] == "--prompt" {
			break
		}
		if fields[i] == "--session" && i+1 < len(fields) && fields[i+1] == sessionId {
			return true
		}
		if fields[i] == "--session="+sessionId {
			return true
		}
	}
	return false
}

func findAgentWindowForProcess(windows []AgentWindow, process AgentProcess) (AgentWindow, bool) {
	processTty := ttyName(process.Tty)
	for _, window := range windows {
		for _, pane := range window.Panes {
			if process.Pid > 0 && pane.Pid == process.Pid {
				return window, true
			}
			if processTty != "" && ttyName(pane.Tty) == processTty {
				return window, true
			}
		}
	}
	return AgentWindow{}, false
}

func linkedClearedStateChanged(previous, next trackedSessionState) bool {
	return previous.Running != next.Running ||
		!slices.Equal(previous.TicketIds, next.TicketIds) ||
		previous.TmuxSession != next.TmuxSession ||
		previous.TmuxWindowId != next.TmuxWindowId ||
		previous.TmuxWindowName != next.TmuxWindowName ||
		previous.Tty != next.Tty
}

func remarkStateChangedTicketIds(previous trackedSessionState, hadPrevious bool, next trackedSessionState) []string {
	if !hadPrevious {
		return append([]string(nil), next.TicketIds...)
	}
	previousIds := make(map[string]bool, len(previous.TicketIds))
	for _, id := range previous.TicketIds {
		previousIds[id] = true
	}
	nextIds := make(map[string]bool, len(next.TicketIds))
	for _, id := range next.TicketIds {
		nextIds[id] = true
	}
	changed := make([]string, 0)
	seen := make(map[string]bool)
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			changed = append(changed, id)
		}
	}
	for _, id := range next.TicketIds {
		if !previousIds[id] {
			add(id)
		}
	}
	for _, id := range previous.TicketIds {
		if !nextIds[id] {
			add(id)
		}
	}
	if previous.Running != next.Running {
		for _, id := range next.TicketIds {
			add(id)
		}
		for _, id := range previous.TicketIds {
			add(id)
		}
	}
	return changed
}
