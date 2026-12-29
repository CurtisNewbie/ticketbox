package spawn

import (
	"sort"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/paging"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type AgentChatListParam struct {
	Page     int
	Size     int
	Home     string
	Attached string
}

type AgentChatListResult struct {
	Page  int
	Size  int
	Total int64
	Chats []ticket.AgentChatEntry
}

func agentChatHomeCandidates(entry ticket.AgentChatEntry) []string {
	candidates := make([]string, 0, 1+len(entry.AttachedTickets))
	seen := make(map[string]bool)
	add := func(raw string) {
		name := strings.TrimSpace(raw)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			return
		}
		seen[key] = true
		candidates = append(candidates, name)
	}
	add(entry.Home)
	for _, attachedTicket := range entry.AttachedTickets {
		add(attachedTicket.Home)
	}
	return candidates
}

type agentChatSessionMetadata struct {
	title           string
	updatedAtMillis int64
}

type agentChatListEntry struct {
	entry                 ticket.AgentChatEntry
	interactionTimeMillis int64
}

func ListAgentChats(rail miso.Rail, db *gorm.DB, checker *Checker) ([]ticket.AgentChatEntry, error) {
	items, err := listAllAgentChats(rail, db, checker)
	if err != nil {
		return nil, err
	}
	sortAgentChatEntries(items)
	entries := make([]ticket.AgentChatEntry, len(items))
	for i := range items {
		entries[i] = items[i].entry
	}
	return entries, nil
}

func parseAgentChatAttachedFilter(raw string) (*bool, error) {
	switch raw {
	case "":
		return nil, nil
	case "true":
		value := true
		return &value, nil
	case "false":
		value := false
		return &value, nil
	default:
		return nil, codedErr(ErrCodeValidationFailed, "Attached must be true or false")
	}
}

func agentChatEntryAttached(entry ticket.AgentChatEntry) bool {
	return entry.Running || entry.CanCloseTmux || entry.HomeAttached
}

func ListAgentChatsPaged(rail miso.Rail, db *gorm.DB, checker *Checker, p AgentChatListParam) (AgentChatListResult, error) {
	page, size, err := paging.Normalize(p.Page, p.Size)
	if err != nil {
		return AgentChatListResult{}, err
	}
	attachedFilter, err := parseAgentChatAttachedFilter(p.Attached)
	if err != nil {
		return AgentChatListResult{}, err
	}
	items, err := listAllAgentChats(rail, db, checker)
	if err != nil {
		return AgentChatListResult{}, err
	}
	home := strings.TrimSpace(p.Home)
	if home != "" {
		matched := make([]agentChatListEntry, 0, len(items))
		for _, item := range items {
			if strings.EqualFold(item.entry.Home, home) {
				matched = append(matched, item)
				continue
			}
			for _, attached := range item.entry.AttachedTickets {
				if strings.EqualFold(attached.Home, home) {
					matched = append(matched, item)
					break
				}
			}
		}
		items = matched
	}
	if attachedFilter != nil {
		matched := make([]agentChatListEntry, 0, len(items))
		for _, item := range items {
			if agentChatEntryAttached(item.entry) == *attachedFilter {
				matched = append(matched, item)
			}
		}
		items = matched
	}
	sortAgentChatEntries(items)
	chats := make([]ticket.AgentChatEntry, 0)
	total := len(items)
	pages := total / size
	if total%size != 0 {
		pages++
	}
	if page <= pages {
		start := (page - 1) * size
		end := start + size
		if end > total {
			end = total
		}
		for i := start; i < end; i++ {
			chats = append(chats, items[i].entry)
		}
	}
	return AgentChatListResult{Page: page, Size: size, Total: int64(total), Chats: chats}, nil
}

func GetAgentChatEntry(rail miso.Rail, db *gorm.DB, checker *Checker, sessionId string) (ticket.AgentChatEntry, error) {
	entry, err := ticket.GetAgentChat(rail, db, sessionId)
	if err != nil {
		return ticket.AgentChatEntry{}, err
	}
	enricher, err := newAgentChatEnricher(rail, db, checker)
	if err != nil {
		return ticket.AgentChatEntry{}, err
	}
	enricher.enrich(&entry)
	footer := getAgentChatFooter(rail, entry.SessionId)
	entry.ContextUsage = footer.ContextUsage
	entry.ContextUsageError = footer.ContextUsageError
	entry.LastResponse = footer.LastResponse
	entry.SessionUsage = footer.SessionUsage
	entry.SessionUsageError = footer.SessionUsageError
	return entry, nil
}

func listAllAgentChats(rail miso.Rail, db *gorm.DB, checker *Checker) ([]agentChatListEntry, error) {
	entries, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		return nil, err
	}
	enricher, err := newAgentChatEnricher(rail, db, checker)
	if err != nil {
		return nil, err
	}
	items := make([]agentChatListEntry, len(entries))
	for i := range entries {
		enricher.enrich(&entries[i])
		items[i] = agentChatListEntry{
			entry:                 entries[i],
			interactionTimeMillis: enricher.interactionTimeMillis(entries[i]),
		}
	}
	return items, nil
}

func sortAgentChatEntries(items []agentChatListEntry) {
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		aRank, bRank := agentChatStatusRank(a.entry), agentChatStatusRank(b.entry)
		if aRank != bRank {
			return aRank < bRank
		}
		if a.interactionTimeMillis != b.interactionTimeMillis {
			return a.interactionTimeMillis > b.interactionTimeMillis
		}
		return a.entry.SessionId < b.entry.SessionId
	})
}

func agentChatStatusRank(entry ticket.AgentChatEntry) int {
	switch entry.SessionStatus {
	case SessionStatusWaiting:
		return 0
	case SessionStatusWorking:
		return 1
	case SessionStatusIdle, SessionStatusError:
		return 2
	}
	if entry.Running {
		return 3
	}
	return 4
}

type agentChatEnricher struct {
	sessionMetadata map[string]agentChatSessionMetadata
	spawnsBySession map[string][]ticket.AttachedAgent
	checker         *Checker
}

func newAgentChatEnricher(rail miso.Rail, db *gorm.DB, checker *Checker) (*agentChatEnricher, error) {
	metadata := openCodeSessionMetadata(rail)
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
	return &agentChatEnricher{
		sessionMetadata: metadata,
		spawnsBySession: spawnsBySession,
		checker:         checker,
	}, nil
}

func (e *agentChatEnricher) interactionTimeMillis(entry ticket.AgentChatEntry) int64 {
	if updated := e.sessionMetadata[entry.SessionId].updatedAtMillis; updated > 0 {
		return updated
	}
	return entry.CreatedAt.UnixMilli()
}

func (e *agentChatEnricher) enrich(entry *ticket.AgentChatEntry) {
	spawns := e.spawnsBySession[entry.SessionId]
	var remarkState trackedSessionState
	hasRemark := false
	if e.checker != nil {
		remarkState, hasRemark = e.checker.remarkSession(entry.SessionId)
	}
	fallbackSessionName := entry.SessionName
	entry.SessionName = resolveAgentChatSessionName(entry.SessionId, e.sessionMetadata[entry.SessionId].title, spawns, e.checker, remarkState, hasRemark, fallbackSessionName)
	if e.checker == nil {
		return
	}
	homeRunning := entry.HomeAttached && e.checker.homeChatRunning(entry.SessionId)
	if homeRunning {
		entry.Running = true
		entry.CanCloseTmux = true
	}
	status := ""
	applyStatus := false
	switch {
	case len(entry.AttachedTicketIds) == 0:
		if homeRunning {
			status = e.checker.sessionStatus(entry.SessionId)
			applyStatus = true
		}
	case len(spawns) == 0 && !hasRemark:
		state, ok := e.checker.trackedSession(entry.SessionId)
		if ok {
			if state.Running {
				if _, target := tmuxWindowTargetKey(state.TmuxSession, state.TmuxWindowId); target {
					entry.CanCloseTmux = true
				}
			}
			status = e.checker.sessionStatus(entry.SessionId)
			if linkedClearedSessionRunning(state, status) {
				entry.Running = true
				applyStatus = true
			} else if homeRunning {
				applyStatus = true
			}
		} else if homeRunning {
			status = e.checker.sessionStatus(entry.SessionId)
			applyStatus = true
		}
	default:
		running := false
		canClose := false
		for _, spawn := range spawns {
			if !e.checker.Running(spawn.RecordId) {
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
		entry.Running = entry.Running || running
		entry.CanCloseTmux = entry.CanCloseTmux || canClose
		if running || homeRunning {
			if len(spawns) > 0 {
				for _, spawn := range spawns {
					if value := e.checker.spawnStatus(spawn.RecordId); value != "" {
						status = value
						break
					}
				}
				if status == "" && homeRunning {
					status = e.checker.sessionStatus(entry.SessionId)
				}
			} else {
				status = e.checker.sessionStatus(entry.SessionId)
			}
			applyStatus = true
		}
	}
	if applyStatus {
		applyAgentChatStatus(entry, status)
	}
	if entry.Running {
		entry.RunningSubagentCount = e.checker.subagentCount(entry.SessionId)
		entry.RunningSubagentNames = e.checker.subagentNames(entry.SessionId)
	}
}

func applyAgentChatStatus(entry *ticket.AgentChatEntry, status string) {
	if sessionStatusLabel(status) == "" {
		status = ""
	}
	entry.SessionStatus = status
	entry.SessionStatusLabel = sessionStatusLabel(status)
}

func openCodeSessionMetadata(rail miso.Rail) map[string]agentChatSessionMetadata {
	metadata := make(map[string]agentChatSessionMetadata)
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return metadata
	}
	sessions, err := fetchOpenCodeSessionList(endpoint)
	if err != nil {
		rail.Warnf("Failed to fetch OpenCode session metadata: %v", err)
		return metadata
	}
	for _, session := range sessions {
		id := strings.TrimSpace(session.ID)
		if id == "" {
			continue
		}
		meta := metadata[id]
		if title := strings.TrimSpace(session.Title); title != "" {
			meta.title = title
		}
		if session.Time.Updated > 0 {
			meta.updatedAtMillis = session.Time.Updated
		}
		metadata[id] = meta
	}
	return metadata
}

func resolveAgentChatSessionName(sessionId, title string, spawns []ticket.AttachedAgent, checker *Checker, remarkState trackedSessionState, hasRemark bool, fallback string) string {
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
	if name := strings.TrimSpace(fallback); name != "" {
		return name
	}
	return sessionId
}
