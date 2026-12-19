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
	spawnIdsBySession := make(map[string][]string)
	for _, agent := range attached {
		if agent.SessionId != "" {
			spawnIdsBySession[agent.SessionId] = append(spawnIdsBySession[agent.SessionId], agent.RecordId)
		}
	}
	for i := range entries {
		entry := &entries[i]
		if len(entry.AttachedTicketIds) == 0 {
			continue
		}
		spawnIds := spawnIdsBySession[entry.SessionId]
		running := false
		for _, spawnId := range spawnIds {
			if checker.Running(spawnId) {
				running = true
				break
			}
		}
		if state, ok := checker.remark(entry.SessionId); ok && state.Running {
			running = true
		}
		entry.Running = running
		if !running {
			continue
		}
		status := ""
		if len(spawnIds) > 0 {
			for _, spawnId := range spawnIds {
				if value := checker.spawnStatus(spawnId); value != "" {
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
