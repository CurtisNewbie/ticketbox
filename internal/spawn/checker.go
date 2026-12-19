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
	mu                   sync.RWMutex
	checkMu              sync.Mutex
	states               map[string]bool
	remarkStates         map[string]remarkAgentState
	sessionStatuses      map[string]string
	spawnStatuses        map[string]string
	sessionStatusTickets map[string][]string
}

func NewChecker() *Checker {
	return &Checker{
		states:               make(map[string]bool),
		remarkStates:         make(map[string]remarkAgentState),
		sessionStatuses:      make(map[string]string),
		spawnStatuses:        make(map[string]string),
		sessionStatusTickets: make(map[string][]string),
	}
}

func (c *Checker) Running(spawnId string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.states[spawnId]
}

func (c *Checker) remark(sessionId string) (remarkAgentState, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state, ok := c.remarkStates[sessionId]
	if ok {
		state.TicketIds = append([]string(nil), state.TicketIds...)
	}
	return state, ok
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

	next := make(map[string]bool, len(attached))
	var windows []AgentWindow
	if len(attached) > 0 || len(remarkGroups) > 0 {
		tmuxPath, resolveErr := launcher.ResolveBinary("tmux")
		if resolveErr != nil {
			rail.Warnf("Agent Attachment checker could not resolve tmux: %v", resolveErr)
		} else {
			listed, listErr := launcher.ListWindows(tmuxPath)
			if listErr != nil {
				rail.Warnf("Agent Attachment checker could not list tmux windows: %v", listErr)
			} else {
				windows = listed
			}
		}
		live := liveWindowKeys(windows)
		for _, agent := range attached {
			next[agent.RecordId] = live[windowKey(agent.TmuxSession, agent.TmuxWindowId)]
		}
	}

	nextRemark := make(map[string]remarkAgentState, len(remarkGroups))
	if len(remarkGroups) > 0 {
		processes, processErr := launcher.ListProcesses()
		if processErr != nil {
			rail.Warnf("Agent Attachment checker could not list processes: %v", processErr)
			processes = nil
		}
		sessionIds := make([]string, 0, len(remarkGroups))
		for sessionId := range remarkGroups {
			sessionIds = append(sessionIds, sessionId)
		}
		sort.Strings(sessionIds)
		for _, sessionId := range sessionIds {
			state := remarkAgentState{TicketIds: append([]string(nil), remarkGroups[sessionId]...)}
			if processErr == nil {
				if process, found := findOpencodeProcess(processes, sessionId); found {
					state.Running = true
					state.Tty = strings.TrimSpace(process.Tty)
					if window, matched := findAgentWindowForProcess(windows, process); matched {
						state.TmuxSession = window.Session
						state.TmuxWindowId = window.WindowId
						state.TmuxWindowName = window.WindowName
						if window.Dead {
							state.Running = false
						}
					}
				}
			}
			nextRemark[sessionId] = state
		}
	}

	c.mu.Lock()
	previous := c.states
	previousRemark := c.remarkStates
	c.states = next
	c.remarkStates = nextRemark
	changedIds := make([]string, 0)
	changedSessionIds := make([]string, 0)
	for _, agent := range attached {
		running := next[agent.RecordId]
		wasRunning := previous[agent.RecordId]
		if running != wasRunning {
			changedIds = append(changedIds, agent.TicketIds...)
			if agent.SessionId != "" {
				changedSessionIds = append(changedSessionIds, agent.SessionId)
			}
		}
	}
	nextSessionIds := make([]string, 0, len(nextRemark))
	for sessionId := range nextRemark {
		nextSessionIds = append(nextSessionIds, sessionId)
	}
	sort.Strings(nextSessionIds)
	for _, sessionId := range nextSessionIds {
		state := nextRemark[sessionId]
		previousState, hadPrevious := previousRemark[sessionId]
		changedTicketIds := remarkStateChangedTicketIds(previousState, hadPrevious, state)
		if len(changedTicketIds) > 0 {
			changedIds = append(changedIds, changedTicketIds...)
			changedSessionIds = append(changedSessionIds, sessionId)
		}
	}
	previousSessionIds := make([]string, 0, len(previousRemark))
	for sessionId := range previousRemark {
		previousSessionIds = append(previousSessionIds, sessionId)
	}
	sort.Strings(previousSessionIds)
	for _, sessionId := range previousSessionIds {
		if _, still := nextRemark[sessionId]; !still {
			changedIds = append(changedIds, previousRemark[sessionId].TicketIds...)
			changedSessionIds = append(changedSessionIds, sessionId)
		}
	}
	c.mu.Unlock()

	if len(changedIds) > 0 {
		ticket.NotifyAgentAttachmentStateChanges(changedIds)
	}
	if len(changedSessionIds) > 0 {
		ticket.NotifyAgentChatsChanged(changedSessionIds)
	}
	return nil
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

func (c *Checker) MarkRemarkStopped(rail miso.Rail, db *gorm.DB, sessionId string) error {
	c.checkMu.Lock()
	c.mu.Lock()
	state, ok := c.remarkStates[sessionId]
	wasRunning := ok && state.Running
	if wasRunning {
		state.Running = false
		c.remarkStates[sessionId] = state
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
	var wg sync.WaitGroup
	wg.Add(2)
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
	return func() {
		cancel()
		wg.Wait()
	}
}

func windowKey(session, windowId string) string {
	return session + "\x00" + windowId
}

func liveWindowKeys(windows []AgentWindow) map[string]bool {
	live := make(map[string]bool, len(windows))
	for _, window := range windows {
		if window.Dead {
			continue
		}
		live[windowKey(window.Session, window.WindowId)] = true
	}
	return live
}
