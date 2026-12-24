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
	Page int
	Size int
	Home string
}

type AgentChatListResult struct {
	Page  int
	Size  int
	Total int64
	Chats []ticket.AgentChatEntry
}

func ListAgentChats(rail miso.Rail, db *gorm.DB, checker *Checker) ([]ticket.AgentChatEntry, error) {
	entries, err := listAllAgentChats(rail, db, checker)
	if err != nil {
		return nil, err
	}
	sortAgentChatEntries(entries)
	return entries, nil
}

func ListAgentChatsPaged(rail miso.Rail, db *gorm.DB, checker *Checker, p AgentChatListParam) (AgentChatListResult, error) {
	page, size, err := paging.Normalize(p.Page, p.Size)
	if err != nil {
		return AgentChatListResult{}, err
	}
	entries, err := listAllAgentChats(rail, db, checker)
	if err != nil {
		return AgentChatListResult{}, err
	}
	home := strings.TrimSpace(p.Home)
	if home != "" {
		matched := make([]ticket.AgentChatEntry, 0, len(entries))
		for _, entry := range entries {
			for _, attached := range entry.AttachedTickets {
				if strings.EqualFold(attached.Home, home) {
					matched = append(matched, entry)
					break
				}
			}
		}
		entries = matched
	}
	sortAgentChatEntries(entries)
	chats := make([]ticket.AgentChatEntry, 0)
	total := len(entries)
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
		chats = append(chats, entries[start:end]...)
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
	usageResult := fetchOpenCodeContextUsage(rail, entry.SessionId)
	entry.ContextUsage = usageResult.Usage
	entry.ContextUsageError = usageResult.TransientError
	return entry, nil
}

func listAllAgentChats(rail miso.Rail, db *gorm.DB, checker *Checker) ([]ticket.AgentChatEntry, error) {
	entries, err := ticket.ListAgentChats(rail, db)
	if err != nil {
		return nil, err
	}
	enricher, err := newAgentChatEnricher(rail, db, checker)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		enricher.enrich(&entries[i])
	}
	return entries, nil
}

func sortAgentChatEntries(entries []ticket.AgentChatEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		aAttached := len(a.AttachedTicketIds) > 0
		bAttached := len(b.AttachedTicketIds) > 0
		if aAttached != bAttached {
			return aAttached
		}
		aRank, bRank := agentChatStatusRank(a), agentChatStatusRank(b)
		if aRank != bRank {
			return aRank < bRank
		}
		if !a.CreatedAt.Equal(b.CreatedAt.Time) {
			return a.CreatedAt.After(b.CreatedAt)
		}
		return a.SessionId < b.SessionId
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
	titles          map[string]string
	spawnsBySession map[string][]ticket.AttachedAgent
	checker         *Checker
}

func newAgentChatEnricher(rail miso.Rail, db *gorm.DB, checker *Checker) (*agentChatEnricher, error) {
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
	return &agentChatEnricher{
		titles:          titles,
		spawnsBySession: spawnsBySession,
		checker:         checker,
	}, nil
}

func (e *agentChatEnricher) enrich(entry *ticket.AgentChatEntry) {
	spawns := e.spawnsBySession[entry.SessionId]
	var remarkState trackedSessionState
	hasRemark := false
	if e.checker != nil {
		remarkState, hasRemark = e.checker.remarkSession(entry.SessionId)
	}
	entry.SessionName = resolveAgentChatSessionName(entry.SessionId, e.titles[entry.SessionId], spawns, e.checker, remarkState, hasRemark)
	if e.checker == nil || len(entry.AttachedTicketIds) == 0 {
		return
	}
	if len(spawns) == 0 && !hasRemark {
		state, ok := e.checker.trackedSession(entry.SessionId)
		if !ok {
			return
		}
		status := e.checker.sessionStatus(entry.SessionId)
		if !linkedClearedSessionRunning(state, status) {
			return
		}
		entry.Running = true
		applyAgentChatStatus(entry, status)
		if _, ok := tmuxWindowTargetKey(state.TmuxSession, state.TmuxWindowId); ok {
			entry.CanCloseTmux = true
		}
		return
	}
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
	entry.Running = running
	entry.CanCloseTmux = running && canClose
	if !running {
		return
	}
	status := ""
	if len(spawns) > 0 {
		for _, spawn := range spawns {
			if value := e.checker.spawnStatus(spawn.RecordId); value != "" {
				status = value
				break
			}
		}
	} else {
		status = e.checker.sessionStatus(entry.SessionId)
	}
	applyAgentChatStatus(entry, status)
}

func applyAgentChatStatus(entry *ticket.AgentChatEntry, status string) {
	if sessionStatusLabel(status) == "" {
		status = ""
	}
	entry.SessionStatus = status
	entry.SessionStatusLabel = sessionStatusLabel(status)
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

func resolveAgentChatSessionName(sessionId, title string, spawns []ticket.AttachedAgent, checker *Checker, remarkState trackedSessionState, hasRemark bool) string {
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
