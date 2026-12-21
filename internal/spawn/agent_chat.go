package spawn

import (
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func ListAgentChats(rail miso.Rail, db *gorm.DB, checker *Checker) ([]ticket.AgentChatEntry, error) {
	entries, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		return nil, err
	}
	titles := openCodeSessionTitles(rail)
	attached, err := ticket.ListAttachedAgentsNonDeleted(rail, db)
	if err != nil {
		return nil, err
	}
	spawnsBySession := make(map[string][]ticket.AttachedAgent)
	for _, agent := range attached {
		if agent.SessionId != "" {
			spawnsBySession[agent.SessionId] = append(spawnsBySession[agent.SessionId], agent)
		}
	}
	for i := range entries {
		entry := &entries[i]
		spawns := spawnsBySession[entry.SessionId]
		var remarkState remarkAgentState
		hasRemark := false
		if checker != nil {
			remarkState, hasRemark = checker.remark(entry.SessionId)
		}
		entry.SessionName = resolveAgentChatSessionName(entry.SessionId, titles[entry.SessionId], spawns, checker, remarkState, hasRemark)
		if checker == nil || len(entry.AttachedTicketIds) == 0 {
			continue
		}
		running := false
		canClose := false
		for _, spawn := range spawns {
			if !checker.Running(spawn.RecordId) {
				continue
			}
			running = true
			if _, ok := tmuxWindowTargetKey(spawn.TmuxSession, spawn.TmuxWindowId); ok {
				canClose = true
			}
		}
		if hasRemark && remarkState.Running {
			running = true
			if _, target := tmuxWindowTargetKey(remarkState.TmuxSession, remarkState.TmuxWindowId); target {
				canClose = true
			}
		}
		entry.Running = running
		entry.CanCloseTmux = running && canClose
		if !running {
			continue
		}
		status := ""
		if len(spawns) > 0 {
			for _, spawn := range spawns {
				if value := checker.spawnStatus(spawn.RecordId); value != "" {
					status = value
					break
				}
			}
		} else {
			status = checker.sessionStatus(entry.SessionId)
		}
		if sessionStatusLabel(status) == "" {
			status = ""
		}
		entry.SessionStatus = status
		entry.SessionStatusLabel = sessionStatusLabel(status)
	}
	return entries, nil
}

func openCodeSessionTitles(rail miso.Rail) map[string]string {
	titles := make(map[string]string)
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return titles
	}
	sessions, err := fetchOpenCodeSessionList(endpoint)
	if err != nil {
		rail.Warnf("Failed to fetch OpenCode session titles: %v", err)
		return titles
	}
	for _, session := range sessions {
		id := strings.TrimSpace(session.ID)
		title := strings.TrimSpace(session.Title)
		if id != "" && title != "" {
			titles[id] = title
		}
	}
	return titles
}

func resolveAgentChatSessionName(sessionId, title string, spawns []ticket.AttachedAgent, checker *Checker, remarkState remarkAgentState, hasRemark bool) string {
	if title = strings.TrimSpace(title); title != "" {
		return title
	}
	firstWindow := ""
	for _, spawn := range spawns {
		name := strings.TrimSpace(spawn.TmuxWindowName)
		if name == "" {
			continue
		}
		if checker != nil && checker.Running(spawn.RecordId) {
			return name
		}
		if firstWindow == "" {
			firstWindow = name
		}
	}
	if firstWindow != "" {
		return firstWindow
	}
	if hasRemark {
		if name := strings.TrimSpace(remarkState.TmuxWindowName); name != "" {
			return name
		}
	}
	return sessionId
}
