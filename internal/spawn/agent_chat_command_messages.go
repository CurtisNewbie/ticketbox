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

type agentChatPageOldest struct {
	createdAt int64
	hasOldest bool
}

func (o *agentChatPageOldest) observe(createdAt int64) {
	if !o.hasOldest || createdAt < o.createdAt {
		o.createdAt = createdAt
		o.hasOldest = true
	}
}

func (o agentChatPageOldest) atOrAfter(createdAt int64) bool {
	return o.hasOldest && createdAt >= o.createdAt
}

func (o agentChatPageOldest) allowsOlder(createdAt int64) bool {
	return !o.hasOldest || createdAt < o.createdAt
}

func openCodeMessagePageOldest(page openCodeMessagePage) agentChatPageOldest {
	var oldest agentChatPageOldest
	for _, raw := range page.Data {
		oldest.observe(raw.Time.Created)
	}
	return oldest
}

type agentChatPageView struct {
	entries        []agentChatPageEntry
	visibleEntries []agentChatPageEntry
	anchorIndex    map[string]int
	oldest         agentChatPageOldest
}

func buildAgentChatPageView(rail miso.Rail, page openCodeMessagePage, sessionId, cursor string, workspace *agentChatWorkspace, localAccess bool) agentChatPageView {
	entries := make([]agentChatPageEntry, 0, len(page.Data))
	for i := len(page.Data) - 1; i >= 0; i-- {
		raw := page.Data[i]
		entry := agentChatPageEntry{
			rawId:        strings.TrimSpace(raw.ID),
			rawCreatedAt: raw.Time.Created,
		}
		if message, forms, ok := openCodeMessageView(rail, raw, sessionId, cursor, workspace, localAccess); ok {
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
		view.oldest.observe(entries[i].rawCreatedAt)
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

type agentChatCommandPageBounds struct {
	newestPage      bool
	hasOlderPage    bool
	requestedOldest agentChatPageOldest
	previousOldest  agentChatPageOldest
}

func (b agentChatCommandPageBounds) allowsTimePlacement(createdAt int64) bool {
	if b.hasOlderPage && !b.requestedOldest.atOrAfter(createdAt) {
		return false
	}
	if b.newestPage {
		return true
	}
	return b.previousOldest.allowsOlder(createdAt)
}

func agentChatCommandsNeedPreviousBoundary(commands []ticket.AgentChatCommandMessage, timeCandidates []int, bounds agentChatCommandPageBounds) bool {
	for _, i := range timeCandidates {
		if bounds.allowsTimePlacement(commands[i].CreatedAt.UnixMilli()) {
			return true
		}
	}
	return false
}

func mergeAgentChatCommandMessages(rail miso.Rail, endpoint openCodeEndpoint, sessionId, requestedCursor string, page openCodeMessagePage, commands []ticket.AgentChatCommandMessage, workspace *agentChatWorkspace, localAccess bool) ([]AgentChatMessage, []AgentChatSettledForm, error) {
	view := buildAgentChatPageView(rail, page, sessionId, requestedCursor, workspace, localAccess)

	sort.SliceStable(commands, func(i, j int) bool {
		if !commands[i].CreatedAt.Time.Equal(commands[j].CreatedAt.Time) {
			return commands[i].CreatedAt.Time.Before(commands[j].CreatedAt.Time)
		}
		return commands[i].RecordId < commands[j].RecordId
	})

	assignedSlots := make([]int, len(commands))
	for i := range assignedSlots {
		assignedSlots[i] = -1
	}
	timeCandidates := make([]int, 0)
	anchorLookups := make(map[string]bool)
	for i, command := range commands {
		anchor := strings.TrimSpace(command.AfterMessageId)
		if anchor != "" {
			if idx, ok := view.anchorIndex[anchor]; ok {
				assignedSlots[i] = view.entries[idx].visibleCount
				continue
			}
			exists, lookedUp := anchorLookups[anchor]
			if !lookedUp {
				var err error
				exists, err = openCodeMessageExists(endpoint, sessionId, anchor)
				if err != nil {
					return nil, nil, err
				}
				anchorLookups[anchor] = exists
			}
			if exists {
				continue
			}
		}
		timeCandidates = append(timeCandidates, i)
	}
	if len(timeCandidates) > 0 {
		bounds := agentChatCommandPageBounds{
			newestPage:      strings.TrimSpace(requestedCursor) == "",
			hasOlderPage:    strings.TrimSpace(page.Cursor.Next) != "",
			requestedOldest: view.oldest,
		}
		if !bounds.newestPage && (!bounds.hasOlderPage || agentChatCommandsNeedPreviousBoundary(commands, timeCandidates, bounds)) {
			previousPage, err := fetchOpenCodeMessagePage(endpoint, sessionId, strings.TrimSpace(page.Cursor.Previous))
			if err != nil {
				return nil, nil, err
			}
			bounds.previousOldest = openCodeMessagePageOldest(previousPage)
		}
		for _, i := range timeCandidates {
			createdAt := commands[i].CreatedAt.UnixMilli()
			if !bounds.allowsTimePlacement(createdAt) {
				continue
			}
			slot := 0
			for _, entry := range view.visibleEntries {
				if entry.message.CreatedAt <= createdAt {
					slot++
				}
			}
			assignedSlots[i] = slot
		}
	}

	visibleCount := len(view.visibleEntries)
	slots := make([][]ticket.AgentChatCommandMessage, visibleCount+1)
	for i, command := range commands {
		slot := assignedSlots[i]
		if slot < 0 || slot > visibleCount {
			continue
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
			entry := view.visibleEntries[slot]
			messages = append(messages, entry.message)
			settledForms = append(settledForms, entry.forms...)
		}
	}
	return messages, settledForms, nil
}
