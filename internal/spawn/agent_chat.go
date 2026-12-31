package spawn

import (
	"sort"
	"strings"
	"sync"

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

func ListAgentChats(rail miso.Rail, db *gorm.DB, checker *Checker) ([]ticket.AgentChatEntry, error) {
	entries, err := listAllAgentChats(rail, db, checker)
	if err != nil {
		return nil, err
	}
	sortAgentChatEntries(entries)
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
	entries, err := listAllAgentChats(rail, db, checker)
	if err != nil {
		return AgentChatListResult{}, err
	}
	home := strings.TrimSpace(p.Home)
	if home != "" {
		matched := make([]ticket.AgentChatEntry, 0, len(entries))
		for _, entry := range entries {
			if strings.EqualFold(entry.Home, home) {
				matched = append(matched, entry)
				continue
			}
			for _, attached := range entry.AttachedTickets {
				if strings.EqualFold(attached.Home, home) {
					matched = append(matched, entry)
					break
				}
			}
		}
		entries = matched
	}
	if attachedFilter != nil {
		matched := make([]ticket.AgentChatEntry, 0, len(entries))
		for _, entry := range entries {
			if agentChatEntryAttached(entry) == *attachedFilter {
				matched = append(matched, entry)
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
	tailAgentChatSkillsBestEffort(rail, db, sessionId)
	entry, err := ticket.GetAgentChat(rail, db, sessionId)
	if err != nil {
		return ticket.AgentChatEntry{}, err
	}
	enricher, err := newAgentChatEnricher(rail, db, checker)
	if err != nil {
		return ticket.AgentChatEntry{}, err
	}
	enricher.refreshAndPersistTitles(rail, db, []ticket.AgentChatEntry{entry})
	enricher.enrich(&entry)
	footer := getAgentChatFooter(rail, entry.SessionId)
	entry.ContextUsage = footer.ContextUsage
	entry.ContextUsageError = footer.ContextUsageError
	entry.LastResponse = footer.LastResponse
	entry.SessionUsage = footer.SessionUsage
	entry.SessionUsageError = footer.SessionUsageError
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
	enricher.refreshAndPersistTitles(rail, db, entries)
	for i := range entries {
		enricher.enrich(&entries[i])
	}
	return entries, nil
}

func sortAgentChatEntries(entries []ticket.AgentChatEntry) {
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		aRank, bRank := agentChatStatusRank(a), agentChatStatusRank(b)
		if aRank != bRank {
			return aRank < bRank
		}
		return ticket.AgentChatNewerFirst(a, b)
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

const agentChatTitleFetchConcurrency = 8

type agentChatEnricher struct {
	endpoint        openCodeEndpoint
	canFetchMissing bool
	sessionTitles   map[string]string
	spawnsBySession map[string][]ticket.AttachedAgent
	checker         *Checker
}

func newAgentChatEnricher(rail miso.Rail, db *gorm.DB, checker *Checker) (*agentChatEnricher, error) {
	lookup := openCodeSessionTitles(rail)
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
		endpoint:        lookup.endpoint,
		canFetchMissing: lookup.canFetchMissing,
		sessionTitles:   lookup.titles,
		spawnsBySession: spawnsBySession,
		checker:         checker,
	}, nil
}

func (e *agentChatEnricher) refreshAndPersistTitles(rail miso.Rail, db *gorm.DB, entries []ticket.AgentChatEntry) {
	if e.canFetchMissing {
		e.fetchMissingSessionTitles(rail, entries)
	}
	for _, entry := range entries {
		id := strings.TrimSpace(entry.SessionId)
		title := strings.TrimSpace(e.sessionTitles[id])
		if id == "" || title == "" || title == strings.TrimSpace(entry.StoredSessionTitle) {
			continue
		}
		if err := ticket.UpdateAgentChatSessionTitle(rail, db, id, title); err != nil {
			rail.Warnf("Failed to persist OpenCode session title for %s: %v", id, err)
		}
	}
}

func (e *agentChatEnricher) fetchMissingSessionTitles(rail miso.Rail, entries []ticket.AgentChatEntry) {
	ids := make([]string, 0)
	seen := make(map[string]bool)
	for _, entry := range entries {
		id := strings.TrimSpace(entry.SessionId)
		if id == "" || seen[id] || strings.TrimSpace(e.sessionTitles[id]) != "" {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	workers := agentChatTitleFetchConcurrency
	if len(ids) < workers {
		workers = len(ids)
	}
	jobs := make(chan string, len(ids))
	for _, id := range ids {
		jobs <- id
	}
	close(jobs)
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for id := range jobs {
				session, err := fetchOpenCodeSession(e.endpoint, id)
				if err != nil {
					rail.Warnf("Failed to fetch OpenCode session title for %s: %v", id, err)
					continue
				}
				if returnedId := strings.TrimSpace(session.ID); returnedId != id {
					rail.Warnf("Ignoring OpenCode session title response with id %q while fetching %s", returnedId, id)
					continue
				}
				title := strings.TrimSpace(session.Title)
				if title == "" {
					continue
				}
				mu.Lock()
				e.sessionTitles[id] = title
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
}

func (e *agentChatEnricher) enrich(entry *ticket.AgentChatEntry) {
	spawns := e.spawnsBySession[entry.SessionId]
	var remarkState trackedSessionState
	hasRemark := false
	if e.checker != nil {
		remarkState, hasRemark = e.checker.remarkSession(entry.SessionId)
	}
	entry.SessionName = e.resolveSessionName(*entry, spawns, remarkState, hasRemark)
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

type openCodeTitleLookup struct {
	titles          map[string]string
	endpoint        openCodeEndpoint
	canFetchMissing bool
}

func openCodeSessionTitles(rail miso.Rail) openCodeTitleLookup {
	lookup := openCodeTitleLookup{titles: make(map[string]string)}
	endpoint, ok := readOpenCodeEndpoint(rail)
	lookup.endpoint = endpoint
	if !ok {
		return lookup
	}
	sessions, err := fetchOpenCodeSessionList(endpoint)
	if err != nil {
		rail.Warnf("Failed to fetch OpenCode session titles: %v", err)
		return lookup
	}
	for _, session := range sessions {
		id := strings.TrimSpace(session.ID)
		if id == "" {
			continue
		}
		if title := strings.TrimSpace(session.Title); title != "" {
			lookup.titles[id] = title
		}
	}
	lookup.canFetchMissing = true
	return lookup
}

func (e *agentChatEnricher) resolveSessionName(entry ticket.AgentChatEntry, spawns []ticket.AttachedAgent, remarkState trackedSessionState, hasRemark bool) string {
	if title := strings.TrimSpace(e.sessionTitles[strings.TrimSpace(entry.SessionId)]); title != "" {
		return title
	}
	if storedTitle := strings.TrimSpace(entry.StoredSessionTitle); storedTitle != "" {
		return storedTitle
	}
	firstWindow := ""
	for _, spawn := range spawns {
		name := strings.TrimSpace(spawn.TmuxWindowName)
		if name == "" {
			continue
		}
		if e.checker != nil && e.checker.Running(spawn.RecordId) {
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
	if name := strings.TrimSpace(entry.SessionName); name != "" {
		return name
	}
	return entry.SessionId
}
