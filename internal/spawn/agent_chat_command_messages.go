package spawn

import (
	"sort"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type agentChatPageEntry struct {
	rawId        string
	rawCreatedAt int64
	visible      bool
	message      AgentChatMessage
	forms        []AgentChatSettledForm
	visibleCount int
}

type agentChatPageView struct {
	entries        []agentChatPageEntry
	visibleEntries []agentChatPageEntry
	anchorIndex    map[string]int
	oldest         int64
	hasOldest      bool
}

func buildAgentChatPageView(rail miso.Rail, page openCodeMessagePage, sessionId, cursor string, workspace *agentChatWorkspace) agentChatPageView {
	entries := make([]agentChatPageEntry, 0, len(page.Data))
	for i := len(page.Data) - 1; i >= 0; i-- {
		raw := page.Data[i]
		entry := agentChatPageEntry{
			rawId:        strings.TrimSpace(raw.ID),
			rawCreatedAt: raw.Time.Created,
		}
		if message, forms, ok := openCodeMessageView(rail, raw, sessionId, cursor, workspace); ok {
			entry.visible = true
			entry.message = message
			entry.forms = forms
		}
		entries = append(entries, entry)
	}
	view := agentChatPageView{
		anchorIndex: make(map[string]int, len(entries)),
	}
	visibleCount := 0
	for i := range entries {
		if entries[i].rawId != "" {
			view.anchorIndex[entries[i].rawId] = i
		}
		if !view.hasOldest || entries[i].rawCreatedAt < view.oldest {
			view.oldest = entries[i].rawCreatedAt
			view.hasOldest = true
		}
		if entries[i].visible {
			visibleCount++
		}
		entries[i].visibleCount = visibleCount
		if entries[i].visible {
			view.visibleEntries = append(view.visibleEntries, entries[i])
		}
	}
	view.entries = entries
	return view
}

func assignAgentChatCommandPageByTime(createdAt int64, views []agentChatPageView) int {
	if len(views) <= 1 {
		return 0
	}
	for i := 0; i < len(views)-1; i++ {
		if views[i].hasOldest && createdAt >= views[i].oldest {
			return i
		}
	}
	return len(views) - 1
}

func mergeAgentChatCommandMessages(rail miso.Rail, pages []openCodeMessagePage, requestedIndex int, sessionId, requestedCursor string, commands []ticket.AgentChatCommandMessage, workspace *agentChatWorkspace) ([]AgentChatMessage, []AgentChatSettledForm) {
	views := make([]agentChatPageView, len(pages))
	anchorPage := make(map[string]int)
	for i, page := range pages {
		cursor := ""
		if i == requestedIndex {
			cursor = requestedCursor
		}
		views[i] = buildAgentChatPageView(rail, page, sessionId, cursor, workspace)
		for _, entry := range views[i].entries {
			if entry.rawId == "" {
				continue
			}
			if _, exists := anchorPage[entry.rawId]; !exists {
				anchorPage[entry.rawId] = i
			}
		}
	}

	sort.SliceStable(commands, func(i, j int) bool {
		if !commands[i].CreatedAt.Time.Equal(commands[j].CreatedAt.Time) {
			return commands[i].CreatedAt.Time.Before(commands[j].CreatedAt.Time)
		}
		return commands[i].RecordId < commands[j].RecordId
	})

	assigned := make([]int, len(commands))
	for i, command := range commands {
		anchor := strings.TrimSpace(command.AfterMessageId)
		if anchor != "" {
			if pageIndex, ok := anchorPage[anchor]; ok {
				assigned[i] = pageIndex
				continue
			}
		}
		assigned[i] = assignAgentChatCommandPageByTime(command.CreatedAt.UnixMilli(), views)
	}

	requestedView := views[requestedIndex]
	visibleCount := len(requestedView.visibleEntries)
	slots := make([][]ticket.AgentChatCommandMessage, visibleCount+1)
	for i, command := range commands {
		if assigned[i] != requestedIndex {
			continue
		}
		anchor := strings.TrimSpace(command.AfterMessageId)
		if anchor != "" {
			if idx, ok := requestedView.anchorIndex[anchor]; ok {
				slot := requestedView.entries[idx].visibleCount
				slots[slot] = append(slots[slot], command)
				continue
			}
		}
		createdAt := command.CreatedAt.UnixMilli()
		slot := 0
		for _, entry := range requestedView.visibleEntries {
			if entry.message.CreatedAt <= createdAt {
				slot++
			}
		}
		slots[slot] = append(slots[slot], command)
	}

	messages := make([]AgentChatMessage, 0, visibleCount+len(commands))
	settledForms := make([]AgentChatSettledForm, 0)
	for slot := 0; slot <= visibleCount; slot++ {
		for _, command := range slots[slot] {
			messages = append(messages, AgentChatMessage{
				ID:        command.RecordId,
				Role:      agentChatRoleUser,
				Text:      command.Text,
				CreatedAt: command.CreatedAt.UnixMilli(),
			})
		}
		if slot < visibleCount {
			entry := requestedView.visibleEntries[slot]
			messages = append(messages, entry.message)
			settledForms = append(settledForms, entry.forms...)
		}
	}
	return messages, settledForms
}
