package ticket

import "sync"

const (
	EventTicketsChanged          = "tickets-changed"
	EventAgentAttachmentsChanged = "agent-attachments-changed"
	EventAgentChatsChanged       = "agent-chats-changed"
	EventAgentChat               = "agent-chat"
	EventWorkersChanged          = "workers-changed"
)

const (
	AgentChatEventDelta   = "delta"
	AgentChatEventRefresh = "refresh"
)

type AgentChatEvent struct {
	SessionId          string
	Type               string
	AssistantMessageId string
	Ordinal            int
	Delta              string
}

type AgentAttachmentsChanged struct {
	TicketIds []string `json:"ticketIds"`
}

type AgentChatsChanged struct {
	SessionIds []string `json:"sessionIds"`
}

var ticketChanges = &changeHub{subscribers: make(map[chan struct{}]struct{})}

var workerChanges = &changeHub{subscribers: make(map[chan struct{}]struct{})}

var agentAttachmentChanges = newAgentChangeHub()

var agentAttachmentStateChanges = newAgentChangeHub()

var agentChatChanges = newAgentChangeHub()

var agentChatEvents = newAgentChatEventHub()

type agentChangeHub struct {
	mu          sync.Mutex
	subscribers map[chan []string]struct{}
}

func newAgentChangeHub() *agentChangeHub {
	return &agentChangeHub{subscribers: make(map[chan []string]struct{})}
}

func (h *agentChangeHub) subscribe() (<-chan []string, func()) {
	ch := make(chan []string, 16)
	h.mu.Lock()
	h.subscribers[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, ok := h.subscribers[ch]; ok {
			delete(h.subscribers, ch)
			close(ch)
		}
	}
}

func (h *agentChangeHub) notify(ticketIds []string) {
	ids := make([]string, 0, len(ticketIds))
	seen := make(map[string]struct{}, len(ticketIds))
	for _, id := range ticketIds {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subscribers {
		copyIds := append([]string(nil), ids...)
		select {
		case ch <- copyIds:
		default:
		}
	}
}

func SubscribeAgentAttachmentChanges() (<-chan []string, func()) {
	return agentAttachmentChanges.subscribe()
}

func SubscribeAgentAttachmentStateChanges() (<-chan []string, func()) {
	return agentAttachmentStateChanges.subscribe()
}

func SubscribeAgentChatChanges() (<-chan []string, func()) {
	return agentChatChanges.subscribe()
}

func NotifyAgentAttachmentsChanged(ticketIds []string) {
	agentAttachmentChanges.notify(ticketIds)
}

func NotifyAgentAttachmentStateChanges(ticketIds []string) {
	agentAttachmentStateChanges.notify(ticketIds)
}

func NotifyAgentChatsChanged(sessionIds []string) {
	agentChatChanges.notify(sessionIds)
}

type agentChatEventHub struct {
	mu          sync.Mutex
	subscribers map[chan AgentChatEvent]struct{}
}

func newAgentChatEventHub() *agentChatEventHub {
	return &agentChatEventHub{subscribers: make(map[chan AgentChatEvent]struct{})}
}

func (h *agentChatEventHub) subscribe() (<-chan AgentChatEvent, func()) {
	ch := make(chan AgentChatEvent, 64)
	h.mu.Lock()
	h.subscribers[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, ok := h.subscribers[ch]; ok {
			delete(h.subscribers, ch)
			close(ch)
		}
	}
}

func (h *agentChatEventHub) notify(event AgentChatEvent) {
	if event.SessionId == "" || event.Type == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func SubscribeAgentChatEvents() (<-chan AgentChatEvent, func()) {
	return agentChatEvents.subscribe()
}

func NotifyAgentChatDelta(sessionId, assistantMessageId string, ordinal int, delta string) {
	agentChatEvents.notify(AgentChatEvent{
		SessionId:          sessionId,
		Type:               AgentChatEventDelta,
		AssistantMessageId: assistantMessageId,
		Ordinal:            ordinal,
		Delta:              delta,
	})
}

func NotifyAgentChatRefresh(sessionId string) {
	agentChatEvents.notify(AgentChatEvent{SessionId: sessionId, Type: AgentChatEventRefresh})
}

type changeHub struct {
	mu          sync.Mutex
	subscribers map[chan struct{}]struct{}
}

func SubscribeTicketChanges() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	ticketChanges.mu.Lock()
	ticketChanges.subscribers[ch] = struct{}{}
	ticketChanges.mu.Unlock()
	return ch, func() {
		ticketChanges.mu.Lock()
		defer ticketChanges.mu.Unlock()
		if _, ok := ticketChanges.subscribers[ch]; ok {
			delete(ticketChanges.subscribers, ch)
			close(ch)
		}
	}
}

func TicketChangeSubscriberCount() int {
	ticketChanges.mu.Lock()
	defer ticketChanges.mu.Unlock()
	return len(ticketChanges.subscribers)
}

func SubscribeWorkerChanges() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	workerChanges.mu.Lock()
	workerChanges.subscribers[ch] = struct{}{}
	workerChanges.mu.Unlock()
	return ch, func() {
		workerChanges.mu.Lock()
		defer workerChanges.mu.Unlock()
		if _, ok := workerChanges.subscribers[ch]; ok {
			delete(workerChanges.subscribers, ch)
			close(ch)
		}
	}
}

func NotifyWorkersChanged() {
	workerChanges.mu.Lock()
	defer workerChanges.mu.Unlock()
	for ch := range workerChanges.subscribers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func notifyTicketChanged() {
	ticketChanges.mu.Lock()
	defer ticketChanges.mu.Unlock()
	for ch := range ticketChanges.subscribers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
