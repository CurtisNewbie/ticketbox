package spawn

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	eventReconnectMin           = 500 * time.Millisecond
	eventReconnectMax           = 10 * time.Second
	agentChatRefreshCoalesceGap = 200 * time.Millisecond
)

const (
	openCodeEventSessionTextDelta        = "session.text.delta"
	openCodeEventFormCreated             = "form.created"
	openCodeEventFormReplied             = "form.replied"
	openCodeEventFormCancelled           = "form.cancelled"
	openCodeEventPermissionAsked         = "permission.asked"
	openCodeEventPermissionReplied       = "permission.replied"
	openCodeEventSessionExecutionStarted = "session.execution.started"
	openCodeEventSessionTextStarted      = "session.text.started"
	openCodeEventSessionTextEnded        = "session.text.ended"
	openCodeEventSessionReasoningStarted = "session.reasoning.started"
	openCodeEventSessionReasoningDelta   = "session.reasoning.delta"
	openCodeEventSessionReasoningEnded   = "session.reasoning.ended"
	openCodeEventSessionToolCalled       = "session.tool.called"
	openCodeEventSessionToolDurable      = "session.tool.durable"
	openCodeEventSessionToolFailed       = "session.tool.failed"
	openCodeEventSessionToolInputDelta   = "session.tool.input.delta"
	openCodeEventSessionToolInputEnded   = "session.tool.input.ended"
	openCodeEventSessionToolInputStarted = "session.tool.input.started"
	openCodeEventSessionToolProgress     = "session.tool.progress"
	openCodeEventSessionToolSuccess      = "session.tool.success"
	openCodeEventSessionExecutionSuccess = "session.execution.succeeded"
	openCodeEventSessionExecutionFailed  = "session.execution.failed"
	openCodeEventSessionExecutionIntr    = "session.execution.interrupted"
	openCodeEventSessionStepStarted      = "session.step.started"
	openCodeEventSessionStepStreamed     = "session.step.streamed"
	openCodeEventSessionStepEnded        = "session.step.ended"
	openCodeEventSessionStepFailed       = "session.step.failed"
	openCodeEventSessionStepFirstToken   = "session.step.first-token"
	openCodeEventSessionUsageUpdated     = "session.usage.updated"
	openCodeEventSessionUsageRecorded    = "session.usage.recorded"
	openCodeEventSessionInboxEnqueued    = "session.inbox.enqueued"
	openCodeEventSessionInboxDelivered   = "session.inbox.delivered"
	openCodeEventSessionInboxCancelled   = "session.inbox.cancelled"
	openCodeEventSessionInboxDelivery    = "session.inbox.delivery.changed"
)

type agentChatRefreshCoalescer struct {
	mu       sync.Mutex
	window   time.Duration
	emit     func(sessionId string)
	sessions map[string]*agentChatRefreshWindow
	stopped  bool
}

type agentChatRefreshWindow struct {
	timer *time.Timer
	dirty bool
}

func newAgentChatRefreshCoalescer(window time.Duration, emit func(sessionId string)) *agentChatRefreshCoalescer {
	return &agentChatRefreshCoalescer{
		window:   window,
		emit:     emit,
		sessions: make(map[string]*agentChatRefreshWindow),
	}
}

func (c *agentChatRefreshCoalescer) notify(sessionId string) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return
	}
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return
	}
	if window, ok := c.sessions[id]; ok {
		window.dirty = true
		if window.timer != nil {
			window.timer.Stop()
		}
		window.timer = c.scheduleTrailing(id, window)
		c.mu.Unlock()
		return
	}
	window := &agentChatRefreshWindow{}
	c.sessions[id] = window
	window.timer = c.scheduleTrailing(id, window)
	emit := c.emit
	c.mu.Unlock()
	emit(id)
}

func (c *agentChatRefreshCoalescer) scheduleTrailing(sessionId string, window *agentChatRefreshWindow) *time.Timer {
	var timer *time.Timer
	timer = time.AfterFunc(c.window, func() {
		c.mu.Lock()
		current, ok := c.sessions[sessionId]
		if !ok || current != window || current.timer != timer {
			c.mu.Unlock()
			return
		}
		delete(c.sessions, sessionId)
		emit := current.dirty
		fn := c.emit
		c.mu.Unlock()
		if emit {
			fn(sessionId)
		}
	})
	return timer
}

func (c *agentChatRefreshCoalescer) stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopped = true
	for sessionId, window := range c.sessions {
		window.timer.Stop()
		delete(c.sessions, sessionId)
	}
}

type openCodeEventSubscriber struct {
	rail       miso.Rail
	db         *gorm.DB
	client     *http.Client
	minBackoff time.Duration
	maxBackoff time.Duration
	coalescer  *agentChatRefreshCoalescer
}

func newOpenCodeEventSubscriber(rail miso.Rail, db *gorm.DB) *openCodeEventSubscriber {
	s := &openCodeEventSubscriber{
		rail:       rail,
		db:         db,
		client:     &http.Client{},
		minBackoff: eventReconnectMin,
		maxBackoff: eventReconnectMax,
	}
	s.coalescer = newAgentChatRefreshCoalescer(agentChatRefreshCoalesceGap, ticket.NotifyAgentChatRefresh)
	return s
}

func (s *openCodeEventSubscriber) notifyAgentChatRefresh(sessionId string) {
	s.coalescer.notify(sessionId)
}

func (s *openCodeEventSubscriber) notifyAgentChatRefreshImmediate(sessionId string) {
	if strings.TrimSpace(sessionId) != "" {
		ticket.NotifyAgentChatRefresh(sessionId)
	}
}

func StartOpenCodeEventSubscriber(rail miso.Rail, db *gorm.DB) func() {
	return newOpenCodeEventSubscriber(rail, db).start()
}

func (s *openCodeEventSubscriber) start() func() {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.run(ctx)
	}()
	return func() {
		cancel()
		wg.Wait()
		s.coalescer.stop()
	}
}

func (s *openCodeEventSubscriber) run(ctx context.Context) {
	backoff := s.minBackoff
	if backoff <= 0 {
		backoff = eventReconnectMin
	}
	maxBackoff := s.maxBackoff
	if maxBackoff <= 0 || maxBackoff < backoff {
		maxBackoff = backoff
	}
	needsRefresh := false
	for ctx.Err() == nil {
		endpoint, ok := readOpenCodeEndpoint(s.rail)
		if !ok {
			needsRefresh = true
			if !sleepContext(ctx, backoff) {
				return
			}
			backoff = nextEventBackoff(backoff, maxBackoff)
			continue
		}
		var onConnected func()
		if needsRefresh {
			onConnected = func() {
				needsRefresh = false
				s.notifyReconnectRefresh()
			}
		}
		connected := s.stream(ctx, endpoint, onConnected)
		if ctx.Err() != nil {
			return
		}
		needsRefresh = true
		if connected {
			backoff = s.minBackoff
			if backoff <= 0 {
				backoff = eventReconnectMin
			}
		}
		if !sleepContext(ctx, backoff) {
			return
		}
		backoff = nextEventBackoff(backoff, maxBackoff)
	}
}

func nextEventBackoff(current, max time.Duration) time.Duration {
	next := current * 2
	if next > max {
		return max
	}
	return next
}

func sleepContext(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (s *openCodeEventSubscriber) notifyReconnectRefresh() {
	rows := make([]ticket.AgentChat, 0)
	if _, err := dbquery.NewQuery(s.rail, s.db).
		Table(ticket.TableAgentChat).
		Select("session_id").
		Order("session_id").
		Scan(&rows); err != nil {
		s.rail.Warnf("Failed to list Agent Chats for OpenCode reconnect refresh: %v", err)
		return
	}
	for _, row := range rows {
		if row.SessionId != "" {
			markAgentChatFooterStale(row.SessionId)
			s.notifyAgentChatRefresh(row.SessionId)
		}
	}
}

func (s *openCodeEventSubscriber) stream(ctx context.Context, endpoint openCodeEndpoint, onConnected func()) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.baseURL+"/api/event", nil)
	if err != nil {
		s.rail.Warnf("Failed to build OpenCode event request: %v", err)
		return false
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			s.rail.Warnf("OpenCode event stream request failed: %v", err)
		}
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		s.rail.Warnf("OpenCode event stream returned status %d", resp.StatusCode)
		return false
	}
	if onConnected != nil {
		onConnected()
	}
	reader := bufio.NewReader(resp.Body)
	var dataLines []string
	flush := func() {
		if len(dataLines) == 0 {
			return
		}
		payload := strings.Join(dataLines, "\n")
		dataLines = nil
		s.handleEvent(payload)
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if line != "" {
				s.handleSSELine(strings.TrimRight(line, "\r\n"), &dataLines, flush)
			}
			flush()
			if ctx.Err() == nil {
				s.rail.Warnf("OpenCode event stream disconnected: %v", err)
			}
			return true
		}
		s.handleSSELine(strings.TrimRight(line, "\r\n"), &dataLines, flush)
	}
}

func (s *openCodeEventSubscriber) handleSSELine(line string, dataLines *[]string, flush func()) {
	if line == "" {
		flush()
		return
	}
	if strings.HasPrefix(line, "data:") {
		value := strings.TrimPrefix(line, "data:")
		value = strings.TrimPrefix(value, " ")
		*dataLines = append(*dataLines, value)
	}
}

type openCodeEventEnvelope struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type openCodeEventSessionData struct {
	SessionID string `json:"sessionID"`
}

type openCodeEventSessionTextEndedData struct {
	SessionID string `json:"sessionID"`
	Text      string `json:"text"`
}

type openCodeEventTextDeltaData struct {
	SessionID          string `json:"sessionID"`
	AssistantMessageID string `json:"assistantMessageID"`
	Ordinal            int    `json:"ordinal"`
	Delta              string `json:"delta"`
}

type openCodeEventFormCreatedData struct {
	Form struct {
		SessionID string `json:"sessionID"`
	} `json:"form"`
}

func decodeOpenCodeEventData[T any](s *openCodeEventSubscriber, label string, envelope openCodeEventEnvelope) (T, bool) {
	var data T
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		s.rail.Warnf("Failed to decode OpenCode %s event %s: %v", label, envelope.Type, err)
		return data, false
	}
	return data, true
}

func (s *openCodeEventSubscriber) handleEvent(payload string) {
	var envelope openCodeEventEnvelope
	if err := json.Unmarshal([]byte(payload), &envelope); err != nil {
		s.rail.Warnf("Failed to decode OpenCode event: %v", err)
		return
	}
	switch envelope.Type {
	case openCodeEventSessionTextDelta:
		data, ok := decodeOpenCodeEventData[openCodeEventTextDeltaData](s, "text delta", envelope)
		if !ok {
			return
		}
		if !s.observeAgentChat(data.SessionID) {
			return
		}
		ticket.NotifyAgentChatDelta(data.SessionID, data.AssistantMessageID, data.Ordinal, data.Delta)
	case openCodeEventFormCreated:
		data, ok := decodeOpenCodeEventData[openCodeEventFormCreatedData](s, "form created", envelope)
		if !ok {
			return
		}
		s.notifyAgentChatUnreadRoot(data.Form.SessionID)
	case openCodeEventFormReplied, openCodeEventFormCancelled:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionData](s, "form", envelope)
		if !ok {
			return
		}
		s.refreshAgentChatRoot(data.SessionID)
	case openCodeEventPermissionAsked:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionData](s, "permission asked", envelope)
		if !ok {
			return
		}
		s.notifyAgentChatUnreadRoot(data.SessionID)
	case openCodeEventPermissionReplied:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionData](s, "permission replied", envelope)
		if !ok {
			return
		}
		s.refreshAgentChatRoot(data.SessionID)
	case openCodeEventSessionExecutionStarted:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionData](s, "session", envelope)
		if !ok {
			return
		}
		if !s.observeAgentChat(data.SessionID) {
			return
		}
		tailAgentChatSkillsBestEffort(s.rail, s.db, data.SessionID)
		markAgentChatFooterStale(data.SessionID)
		s.notifyAgentChatRefresh(data.SessionID)
	case openCodeEventSessionTextEnded:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionTextEndedData](s, "text ended", envelope)
		if !ok {
			return
		}
		if !s.observeAgentChat(data.SessionID) {
			return
		}
		tailAgentChatSkillsBestEffort(s.rail, s.db, data.SessionID)
		markAgentChatFooterStale(data.SessionID)
		if strings.TrimSpace(data.Text) != "" {
			s.markAgentChatUnread(data.SessionID)
		}
		s.notifyAgentChatRefresh(data.SessionID)
	case openCodeEventSessionToolCalled, openCodeEventSessionToolDurable, openCodeEventSessionToolFailed,
		openCodeEventSessionToolSuccess:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionData](s, "session", envelope)
		if !ok {
			return
		}
		if !s.observeAgentChat(data.SessionID) {
			return
		}
		tailAgentChatSkillsBestEffort(s.rail, s.db, data.SessionID)
		markAgentChatFooterStale(data.SessionID)
		s.notifyAgentChatRefresh(data.SessionID)
	case openCodeEventSessionTextStarted,
		openCodeEventSessionReasoningStarted, openCodeEventSessionReasoningDelta, openCodeEventSessionReasoningEnded,
		openCodeEventSessionToolInputDelta, openCodeEventSessionToolInputEnded, openCodeEventSessionToolInputStarted,
		openCodeEventSessionToolProgress:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionData](s, "session", envelope)
		if !ok {
			return
		}
		s.observeAgentChat(data.SessionID)
	case openCodeEventSessionExecutionSuccess, openCodeEventSessionExecutionFailed, openCodeEventSessionExecutionIntr,
		openCodeEventSessionStepStarted, openCodeEventSessionStepStreamed, openCodeEventSessionStepEnded,
		openCodeEventSessionStepFailed, openCodeEventSessionStepFirstToken,
		openCodeEventSessionUsageUpdated, openCodeEventSessionUsageRecorded,
		openCodeEventSessionInboxEnqueued, openCodeEventSessionInboxDelivered,
		openCodeEventSessionInboxCancelled, openCodeEventSessionInboxDelivery:
		data, ok := decodeOpenCodeEventData[openCodeEventSessionData](s, "session state", envelope)
		if !ok {
			return
		}
		if !s.observeAgentChat(data.SessionID) {
			return
		}
		tailAgentChatSkillsBestEffort(s.rail, s.db, data.SessionID)
		markAgentChatFooterStale(data.SessionID)
		s.notifyAgentChatRefresh(data.SessionID)
	}
}

func (s *openCodeEventSubscriber) markAgentChatUnread(sessionId string) {
	if err := ticket.MarkAgentChatUnread(s.rail, s.db, sessionId); err != nil {
		s.rail.Warnf("Failed to mark Agent Chat %s unread: %v", sessionId, err)
	}
}

func (s *openCodeEventSubscriber) notifyAgentChatUnreadRoot(sessionId string) {
	root := s.rootAgentChatSessionId(sessionId)
	if root == "" {
		return
	}
	tailAgentChatSkillsBestEffort(s.rail, s.db, root)
	markAgentChatFooterStale(root)
	s.markAgentChatUnread(root)
	s.notifyAgentChatRefreshImmediate(root)
}

func (s *openCodeEventSubscriber) refreshAgentChatRoot(sessionId string) {
	root := s.rootAgentChatSessionId(sessionId)
	if root == "" {
		return
	}
	tailAgentChatSkillsBestEffort(s.rail, s.db, root)
	markAgentChatFooterStale(root)
	s.notifyAgentChatRefreshImmediate(root)
}

func (s *openCodeEventSubscriber) rootAgentChatSessionId(sessionId string) string {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return ""
	}
	if s.isPresentAgentChat(id) {
		return id
	}
	endpoint, ok := readOpenCodeEndpoint(s.rail)
	if !ok {
		return ""
	}
	visited := map[string]bool{}
	for current := id; current != "" && !visited[current]; {
		visited[current] = true
		session, err := fetchOpenCodeSession(endpoint, current)
		if err != nil {
			s.rail.Warnf("Failed to fetch OpenCode session %s while resolving root Agent Chat %s: %v", current, id, err)
			return ""
		}
		parent := strings.TrimSpace(session.ParentID)
		if parent != "" && s.isPresentAgentChat(parent) {
			return parent
		}
		current = parent
	}
	return ""
}

func (s *openCodeEventSubscriber) isPresentAgentChat(sessionId string) bool {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return false
	}
	present, err := ticket.AgentChatSessionPresent(s.rail, s.db, id)
	if err != nil {
		s.rail.Warnf("Failed to check Agent Chat %s for OpenCode event: %v", id, err)
		return false
	}
	return present
}

func (s *openCodeEventSubscriber) observeAgentChat(sessionId string) bool {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return false
	}
	observed, err := ticket.ObserveAgentChatSession(s.rail, s.db, id)
	if err != nil {
		s.rail.Warnf("Failed to observe Agent Chat %s for OpenCode event: %v", id, err)
		return false
	}
	return observed
}
