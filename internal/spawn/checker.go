package spawn

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const CheckInterval = 3 * time.Second

type Checker struct {
	mu              sync.RWMutex
	checkMu         sync.Mutex
	states          map[string]bool
	homeChats       map[string]bool
	trackedSessions map[string]trackedSessionState
	sessionSnapshot sessionStatusSnapshot
}

func NewChecker() *Checker {
	return &Checker{
		states:          make(map[string]bool),
		homeChats:       make(map[string]bool),
		trackedSessions: make(map[string]trackedSessionState),
		sessionSnapshot: newSessionStatusSnapshot(),
	}
}

func (c *Checker) Running(spawnId string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.states[spawnId]
}

func (c *Checker) homeChatRunning(sessionId string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.homeChats[sessionId]
}

func (c *Checker) trackedSession(sessionId string) (trackedSessionState, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state, ok := c.trackedSessions[sessionId]
	if ok {
		state.TicketIds = append([]string(nil), state.TicketIds...)
	}
	return state, ok
}

func (c *Checker) remarkSession(sessionId string) (trackedSessionState, bool) {
	state, ok := c.trackedSession(sessionId)
	if !ok || state.LinkedCleared {
		return trackedSessionState{}, false
	}
	return state, true
}

func (c *Checker) Check(rail miso.Rail, db *gorm.DB, launcher Launcher) error {
	c.checkMu.Lock()
	defer c.checkMu.Unlock()

	attached, err := ticket.ListAttachedAgents(rail, db)
	if err != nil {
		return err
	}
	remarkTickets, err := ticket.ListRemarkAgentTickets(rail, db)
	if err != nil {
		return err
	}
	remarkGroups := groupRemarkTickets(remarkTickets)
	linkedGroups, err := listLinkedClearedGroups(rail, db, attached, remarkGroups)
	if err != nil {
		return err
	}
	homeChats, err := ticket.ListHomeAttachedAgentChats(rail, db)
	if err != nil {
		return err
	}

	next := make(map[string]bool, len(attached))
	liveness := homeChatLivenessSnapshot{}
	if len(attached) > 0 || len(remarkGroups) > 0 || len(linkedGroups) > 0 || len(homeChats) > 0 {
		liveness.tmux = snapshotTmuxWindows(rail, launcher, "Agent Attachment checker")
		for _, agent := range attached {
			next[agent.RecordId] = liveness.tmux.live[windowKey(agent.TmuxSession, agent.TmuxWindowId)]
		}
	}
	var clearErr error
	if liveness.tmux.listed {
		for _, agent := range attached {
			if liveness.tmux.hasWindow(agent.TmuxSession, agent.TmuxWindowId) {
				continue
			}
			if err := ticket.ClearDeadAgentAttachments(rail, db, agent.RecordId, agent.SessionId); err != nil {
				rail.Warnf("Agent Attachment clear failed for spawn %s: %v", agent.RecordId, err)
				if clearErr == nil {
					clearErr = err
				}
			}
		}
	}
	if len(homeChats) > 0 || len(remarkGroups) > 0 || len(linkedGroups) > 0 {
		liveness.processes, liveness.processErr = snapshotProcesses(rail, launcher, "Agent Attachment checker")
	}
	if err := c.applyHomeChatLiveness(rail, db, homeChats, liveness); err != nil {
		return err
	}

	nextTracked := make(map[string]trackedSessionState, len(remarkGroups)+len(linkedGroups))
	if len(remarkGroups) > 0 || len(linkedGroups) > 0 {
		type trackedGroup struct {
			ticketIds []string
			linked    bool
		}
		tracked := make(map[string]trackedGroup, len(remarkGroups)+len(linkedGroups))
		for sessionId, ticketIds := range remarkGroups {
			tracked[sessionId] = trackedGroup{ticketIds: ticketIds}
		}
		for sessionId, ticketIds := range linkedGroups {
			tracked[sessionId] = trackedGroup{ticketIds: ticketIds, linked: true}
		}
		sessionIds := make([]string, 0, len(tracked))
		for sessionId := range tracked {
			sessionIds = append(sessionIds, sessionId)
		}
		sort.Strings(sessionIds)
		for _, sessionId := range sessionIds {
			group := tracked[sessionId]
			state := trackedSessionState{
				TicketIds:     append([]string(nil), group.ticketIds...),
				LinkedCleared: group.linked,
			}
			if liveness.processErr == nil {
				if process, found := findOpencodeProcess(liveness.processes, sessionId); found {
					state.Running = true
					state.Tty = strings.TrimSpace(process.Tty)
					if window, matched := findAgentWindowForProcess(liveness.tmux.windows, process); matched {
						state.TmuxSession = window.Session
						state.TmuxWindowId = window.WindowId
						state.TmuxWindowName = window.WindowName
						if window.Dead {
							state.Running = false
						}
					}
				}
			}
			nextTracked[sessionId] = state
		}
	}

	c.mu.Lock()
	previous := c.states
	previousTracked := c.trackedSessions
	c.states = next
	c.trackedSessions = nextTracked
	changes := newTrackedStateChanges()
	for _, agent := range attached {
		running := next[agent.RecordId]
		wasRunning := previous[agent.RecordId]
		if running != wasRunning {
			changes.addTicketIds(agent.TicketIds...)
			changes.addSession(agent.SessionId)
		}
	}
	collectTrackedSessionChanges(previousTracked, nextTracked, changes)
	c.mu.Unlock()

	if len(changes.ticketIds) > 0 {
		ticket.NotifyAgentAttachmentStateChanges(changes.ticketIds)
	}
	if len(changes.sessionIds) > 0 {
		ticket.NotifyAgentChatsChanged(changes.sessionIds)
	}
	return clearErr
}

type trackedStateChanges struct {
	ticketIds    []string
	sessionIds   []string
	seenSessions map[string]bool
}

func newTrackedStateChanges() *trackedStateChanges {
	return &trackedStateChanges{seenSessions: make(map[string]bool)}
}

func (c *trackedStateChanges) addTicketIds(ids ...string) {
	c.ticketIds = append(c.ticketIds, ids...)
}

func (c *trackedStateChanges) addSession(sessionId string) {
	if sessionId == "" || c.seenSessions[sessionId] {
		return
	}
	c.seenSessions[sessionId] = true
	c.sessionIds = append(c.sessionIds, sessionId)
}

func collectTrackedSessionChanges(previous, next map[string]trackedSessionState, changes *trackedStateChanges) {
	ids := make(map[string]bool, len(previous)+len(next))
	for sessionId := range previous {
		ids[sessionId] = true
	}
	for sessionId := range next {
		ids[sessionId] = true
	}
	sessionIds := make([]string, 0, len(ids))
	for sessionId := range ids {
		sessionIds = append(sessionIds, sessionId)
	}
	sort.Strings(sessionIds)
	for _, sessionId := range sessionIds {
		previousState, hadPrevious := previous[sessionId]
		nextState, hasNext := next[sessionId]
		collectRemarkSessionChange(sessionId, previousState, hadPrevious, nextState, hasNext, changes)
		collectLinkedClearedSessionChange(sessionId, previousState, hadPrevious, nextState, hasNext, changes)
	}
}

func collectRemarkSessionChange(sessionId string, previous trackedSessionState, hadPrevious bool, next trackedSessionState, hasNext bool, changes *trackedStateChanges) {
	previousRemark := hadPrevious && !previous.LinkedCleared
	nextRemark := hasNext && !next.LinkedCleared
	if previousRemark && !nextRemark {
		changes.addTicketIds(previous.TicketIds...)
		changes.addSession(sessionId)
		return
	}
	if !nextRemark {
		return
	}
	var base trackedSessionState
	if previousRemark {
		base = previous
	}
	changedTicketIds := remarkStateChangedTicketIds(base, previousRemark, next)
	if len(changedTicketIds) > 0 {
		changes.addTicketIds(changedTicketIds...)
		changes.addSession(sessionId)
	}
}

func collectLinkedClearedSessionChange(sessionId string, previous trackedSessionState, hadPrevious bool, next trackedSessionState, hasNext bool, changes *trackedStateChanges) {
	previousLinked := hadPrevious && previous.LinkedCleared
	nextLinked := hasNext && next.LinkedCleared
	if nextLinked {
		if !previousLinked || linkedClearedStateChanged(previous, next) {
			changes.addSession(sessionId)
		}
		return
	}
	if previousLinked {
		changes.addSession(sessionId)
	}
}

func (c *Checker) ReconcileHomeChats(rail miso.Rail, db *gorm.DB, launcher Launcher) error {
	if c == nil {
		return nil
	}
	c.checkMu.Lock()
	defer c.checkMu.Unlock()
	homeChats, err := ticket.ListHomeAttachedAgentChats(rail, db)
	if err != nil {
		return err
	}
	if len(homeChats) == 0 {
		c.mu.Lock()
		c.homeChats = make(map[string]bool)
		c.mu.Unlock()
		return nil
	}
	liveness := homeChatLivenessSnapshot{tmux: snapshotTmuxWindows(rail, launcher, "Agent Chat reader")}
	liveness.processes, liveness.processErr = snapshotProcesses(rail, launcher, "Agent Chat reader")
	return c.applyHomeChatLiveness(rail, db, homeChats, liveness)
}

func (c *Checker) markHomeChatStopped(sessionId string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.homeChats[sessionId] = false
	c.mu.Unlock()
}

type homeChatLivenessSnapshot struct {
	tmux       tmuxWindowSnapshot
	processes  []AgentProcess
	processErr error
}

func (c *Checker) applyHomeChatLiveness(rail miso.Rail, db *gorm.DB, homeChats []ticket.AgentChat, liveness homeChatLivenessSnapshot) error {
	c.mu.RLock()
	previous := make(map[string]bool, len(c.homeChats))
	for sessionId, running := range c.homeChats {
		previous[sessionId] = running
	}
	c.mu.RUnlock()
	next := make(map[string]bool, len(homeChats))
	for _, chat := range homeChats {
		if !liveness.tmux.listed {
			next[chat.SessionId] = previous[chat.SessionId]
			continue
		}
		result := homeChatLiveness(chat, liveness)
		next[chat.SessionId] = result.running
		if result.rebound {
			if err := ticket.SetHomeAgentChatTarget(rail, db, ticket.SetHomeAgentChatTargetParam{
				SessionId:      chat.SessionId,
				Home:           chat.Home,
				TmuxSession:    result.window.Session,
				TmuxWindowId:   result.window.WindowId,
				TmuxWindowName: result.window.WindowName,
			}); err != nil {
				return err
			}
			continue
		}
		if result.running {
			continue
		}
		if err := ticket.ClearHomeAgentChatTarget(rail, db, chat.SessionId); err != nil {
			return err
		}
	}
	c.mu.Lock()
	c.homeChats = next
	c.mu.Unlock()
	return nil
}

type homeChatLivenessResult struct {
	running bool
	window  AgentWindow
	rebound bool
}

func homeChatLiveness(chat ticket.AgentChat, liveness homeChatLivenessSnapshot) homeChatLivenessResult {
	snapshot := liveness.tmux
	recordedLive := snapshot.live[windowKey(chat.TmuxSession, chat.TmuxWindowId)]
	if liveness.processErr != nil || len(liveness.processes) == 0 {
		return homeChatLivenessResult{running: recordedLive}
	}
	if !snapshot.hasPanes {
		return homeChatLivenessResult{running: recordedLive}
	}
	process, found := findOpencodeProcess(liveness.processes, chat.SessionId)
	if !found {
		return homeChatLivenessResult{}
	}
	window, matched := findAgentWindowForProcess(snapshot.liveWindows, process)
	if !matched {
		return homeChatLivenessResult{}
	}
	if window.Session == chat.TmuxSession && window.WindowId == chat.TmuxWindowId {
		return homeChatLivenessResult{running: true, window: window}
	}
	return homeChatLivenessResult{running: true, window: window, rebound: true}
}

func liveAgentWindows(windows []AgentWindow) []AgentWindow {
	live := make([]AgentWindow, 0, len(windows))
	for _, window := range windows {
		if !window.Dead {
			live = append(live, window)
		}
	}
	return live
}

func windowsHavePanes(windows []AgentWindow) bool {
	for _, window := range windows {
		if len(window.Panes) > 0 {
			return true
		}
	}
	return false
}

type tmuxWindowSnapshot struct {
	listed      bool
	windows     []AgentWindow
	live        map[string]bool
	listedKeys  map[string]bool
	liveWindows []AgentWindow
	hasPanes    bool
}

func (s tmuxWindowSnapshot) hasWindow(session, windowId string) bool {
	return s.listedKeys[windowKey(session, windowId)]
}

func snapshotTmuxWindows(rail miso.Rail, launcher Launcher, label string) tmuxWindowSnapshot {
	if launcher == nil {
		return tmuxWindowSnapshot{}
	}
	tmuxPath, resolveErr := launcher.ResolveBinary("tmux")
	if resolveErr != nil {
		rail.Warnf("%s could not resolve tmux: %v", label, resolveErr)
		return tmuxWindowSnapshot{}
	}
	windows, listErr := launcher.ListWindows(tmuxPath)
	if listErr != nil {
		rail.Warnf("%s could not list tmux windows: %v", label, listErr)
		return tmuxWindowSnapshot{}
	}
	return tmuxWindowSnapshot{
		listed:      true,
		windows:     windows,
		live:        liveWindowKeys(windows),
		listedKeys:  listedWindowKeys(windows),
		liveWindows: liveAgentWindows(windows),
		hasPanes:    windowsHavePanes(windows),
	}
}

func snapshotProcesses(rail miso.Rail, launcher Launcher, label string) ([]AgentProcess, error) {
	if launcher == nil {
		return nil, nil
	}
	processes, err := launcher.ListProcesses()
	if err != nil {
		rail.Warnf("%s could not list processes: %v", label, err)
		return nil, err
	}
	return processes, nil
}

func (c *Checker) MarkStopped(rail miso.Rail, db *gorm.DB, spawnId string) error {
	c.checkMu.Lock()
	c.mu.Lock()
	wasRunning := c.states[spawnId]
	if wasRunning {
		c.states[spawnId] = false
	}
	c.mu.Unlock()
	c.checkMu.Unlock()
	if !wasRunning {
		return nil
	}
	ticketIds, err := ticket.AgentSpawnTicketIds(rail, db, spawnId)
	if err != nil {
		return err
	}
	sessionId, err := ticket.AgentSpawnSessionId(rail, db, spawnId)
	if err != nil {
		return err
	}
	ticket.NotifyAgentAttachmentStateChanges(ticketIds)
	if sessionId != "" {
		ticket.NotifyAgentChatsChanged([]string{sessionId})
	}
	return nil
}

func (c *Checker) MarkSessionStopped(rail miso.Rail, db *gorm.DB, sessionId string) error {
	c.checkMu.Lock()
	c.mu.Lock()
	state, ok := c.trackedSessions[sessionId]
	wasRunning := ok && state.Running
	if wasRunning {
		state.Running = false
		c.trackedSessions[sessionId] = state
	}
	c.mu.Unlock()
	c.checkMu.Unlock()
	if !wasRunning {
		return nil
	}
	ticketIds := append([]string(nil), state.TicketIds...)
	if len(ticketIds) == 0 {
		remarkTickets, err := ticket.ListRemarkAgentTickets(rail, db)
		if err != nil {
			return err
		}
		for _, item := range remarkTickets {
			if item.SessionId == sessionId {
				ticketIds = append(ticketIds, item.TicketId)
			}
		}
	}
	ticket.NotifyAgentAttachmentStateChanges(ticketIds)
	ticket.NotifyAgentChatsChanged([]string{sessionId})
	return nil
}

func (c *Checker) Start(rail miso.Rail, db *gorm.DB, launcher Launcher) func() {
	ctx, cancel := context.WithCancel(context.Background())
	changes, unsubscribe := ticket.SubscribeAgentAttachmentChanges()
	if err := c.Check(rail, db, launcher); err != nil {
		rail.Warnf("Agent Attachment startup check failed: %v", err)
	}
	if err := c.checkSessionStatus(ctx, rail, db); err != nil {
		rail.Warnf("Agent session status startup check failed: %v", err)
	}
	c.CheckAgentChatSkills(rail, db)
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		defer unsubscribe()
		ticker := time.NewTicker(CheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-changes:
				if !ok {
					return
				}
				if err := c.Check(rail, db, launcher); err != nil {
					rail.Warnf("Agent Attachment check failed: %v", err)
				}
			case <-ticker.C:
				if err := c.Check(rail, db, launcher); err != nil {
					rail.Warnf("Agent Attachment check failed: %v", err)
				}
			}
		}
	}()
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(SessionStatusCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := c.checkSessionStatus(ctx, rail, db); err != nil {
					rail.Warnf("Agent session status check failed: %v", err)
				}
			}
		}
	}()
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(agentChatSkillTailInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.CheckAgentChatSkills(rail, db)
			}
		}
	}()
	return func() {
		cancel()
		wg.Wait()
	}
}

func windowKey(session, windowId string) string {
	return session + "\x00" + windowId
}

func listedWindowKeys(windows []AgentWindow) map[string]bool {
	keys := make(map[string]bool, len(windows))
	for _, window := range windows {
		keys[windowKey(window.Session, window.WindowId)] = true
	}
	return keys
}

func liveWindowKeys(windows []AgentWindow) map[string]bool {
	liveWindows := liveAgentWindows(windows)
	live := make(map[string]bool, len(liveWindows))
	for _, window := range liveWindows {
		live[windowKey(window.Session, window.WindowId)] = true
	}
	return live
}
