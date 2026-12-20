package spawn

import (
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func ListAgentChats(rail miso.Rail, db *gorm.DB, checker *Checker) ([]ticket.AgentChatEntry, error) {
	entries, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		return nil, err
	}
	if checker == nil {
		return entries, nil
	}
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
		if len(entry.AttachedTicketIds) == 0 {
			continue
		}
		spawns := spawnsBySession[entry.SessionId]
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
		if state, ok := checker.remark(entry.SessionId); ok && state.Running {
			running = true
			if _, target := tmuxWindowTargetKey(state.TmuxSession, state.TmuxWindowId); target {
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
