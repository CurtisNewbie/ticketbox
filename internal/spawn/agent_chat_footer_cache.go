package spawn

import (
	"strings"
	"sync"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

const agentChatFooterMaxAge = 30 * time.Second

var agentChatFooterNow = time.Now

type agentChatFooterResult struct {
	ContextUsage      *ticket.AgentChatContextUsage
	ContextUsageError bool
	LastResponse      *ticket.AgentChatLastResponse
	SessionUsage      *ticket.AgentChatUsage
	SessionUsageError bool
}

type agentChatMessageContribution struct {
	Responses        int64
	OutputTokens     int64
	InputTokens      int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	DurationMs       int64

	Type            string
	Created         int64
	Completed       int64
	FirstToken      *int64
	Streamed        *int64
	ModelId         string
	TokensOutput    int64
	TokensReasoning int64
	ContentPresent  bool
	ReasoningChars  int64
	Order           int64
}

type agentChatFooterFreshness struct {
	stale       bool
	lastRefresh time.Time
}

func (f agentChatFooterFreshness) fresh(now time.Time) bool {
	return !f.stale && !f.lastRefresh.IsZero() && now.Sub(f.lastRefresh) <= agentChatFooterMaxAge
}

type agentChatFooterEntry struct {
	mu               sync.Mutex
	endpointID       string
	generation       uint64
	contextFreshness agentChatFooterFreshness
	messageFreshness agentChatFooterFreshness
	contextUsage     *ticket.AgentChatContextUsage
	lastResponse     *ticket.AgentChatLastResponse
	sessionUsage     *ticket.AgentChatUsage
	contributions    map[string]agentChatMessageContribution
	refreshing       bool
	done             chan struct{}
	lastResult       agentChatFooterResult
}

type agentChatFooterCache struct {
	mu      sync.Mutex
	entries map[string]*agentChatFooterEntry
}

var agentChatFooters = &agentChatFooterCache{entries: make(map[string]*agentChatFooterEntry)}

func (c *agentChatFooterCache) entry(sessionId string) *agentChatFooterEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := c.entries[sessionId]
	if entry == nil {
		entry = &agentChatFooterEntry{}
		c.entries[sessionId] = entry
	}
	return entry
}

func (c *agentChatFooterCache) lookup(sessionId string) *agentChatFooterEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[sessionId]
}

func markAgentChatFooterStale(sessionId string) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return
	}
	entry := agentChatFooters.lookup(id)
	if entry == nil {
		return
	}
	entry.mu.Lock()
	entry.contextFreshness.stale = true
	entry.messageFreshness.stale = true
	entry.generation++
	entry.mu.Unlock()
}

func openCodeEndpointIdentity(endpoint openCodeEndpoint) string {
	return endpoint.baseURL + "\x00" + endpoint.password
}

func (e *agentChatFooterEntry) result() agentChatFooterResult {
	return agentChatFooterResult{
		ContextUsage: e.contextUsage,
		LastResponse: e.lastResponse,
		SessionUsage: e.sessionUsage,
	}
}

func getAgentChatFooter(rail miso.Rail, sessionId string) agentChatFooterResult {
	sessionId = strings.TrimSpace(sessionId)
	if sessionId == "" {
		return agentChatFooterResult{}
	}
	endpoint, endpointOK := readOpenCodeEndpoint(rail)
	identity := ""
	if endpointOK {
		identity = openCodeEndpointIdentity(endpoint)
	}
	entry := agentChatFooters.entry(sessionId)
	entry.mu.Lock()
	for entry.refreshing {
		done := entry.done
		entry.mu.Unlock()
		<-done
		entry.mu.Lock()
		result := entry.lastResult
		entry.mu.Unlock()
		return result
	}
	if endpointOK && entry.endpointID != "" && entry.endpointID != identity {
		entry.endpointID = identity
		entry.generation++
		entry.contextFreshness = agentChatFooterFreshness{}
		entry.messageFreshness = agentChatFooterFreshness{}
		entry.contextUsage = nil
		entry.lastResponse = nil
		entry.sessionUsage = nil
		entry.contributions = nil
	}
	if endpointOK && entry.endpointID == "" {
		entry.endpointID = identity
	}
	now := agentChatFooterNow()
	needContext := !entry.contextFreshness.fresh(now)
	needMessages := !entry.messageFreshness.fresh(now)
	if !needContext && !needMessages && (!endpointOK || entry.endpointID == identity) {
		result := entry.result()
		entry.mu.Unlock()
		return result
	}
	entry.refreshing = true
	done := make(chan struct{})
	entry.done = done
	startGeneration := entry.generation
	known := entry.contributions
	entry.mu.Unlock()

	var ctxRes contextUsageResult
	if needContext {
		ctxRes = fetchOpenCodeContextUsage(rail, sessionId)
	}
	var msgRes openCodeSessionMessagesResult
	if needMessages {
		msgRes = fetchOpenCodeSessionMessages(rail, sessionId, known)
	}

	entry.mu.Lock()
	result := agentChatFooterResult{}
	if needContext {
		if ctxRes.TransientError {
			if entry.contextUsage != nil {
				result.ContextUsage = entry.contextUsage
			} else {
				result.ContextUsageError = true
			}
		} else {
			entry.contextUsage = ctxRes.Usage
			result.ContextUsage = entry.contextUsage
			entry.contextFreshness.lastRefresh = agentChatFooterNow()
			entry.contextFreshness.stale = entry.generation != startGeneration
		}
	} else {
		result.ContextUsage = entry.contextUsage
	}
	if needMessages {
		if msgRes.CursorCycle {
			if entry.lastResponse != nil || entry.sessionUsage != nil {
				result.LastResponse = entry.lastResponse
				result.SessionUsage = entry.sessionUsage
			} else {
				result.LastResponse = msgRes.LastResponse
			}
		} else {
			switch {
			case msgRes.TransientError:
				if entry.lastResponse != nil {
					result.LastResponse = entry.lastResponse
				} else {
					result.LastResponse = msgRes.LastResponse
				}
				if entry.sessionUsage != nil {
					result.SessionUsage = entry.sessionUsage
				} else {
					result.SessionUsageError = true
				}
			case msgRes.DefinitiveFail:
				entry.lastResponse = nil
				entry.sessionUsage = nil
				entry.contributions = nil
			default:
				entry.lastResponse = msgRes.LastResponse
				entry.sessionUsage = msgRes.Usage
				entry.contributions = msgRes.Contributions
				result.LastResponse = entry.lastResponse
				result.SessionUsage = entry.sessionUsage
			}
			if !msgRes.TransientError {
				entry.messageFreshness.lastRefresh = agentChatFooterNow()
				entry.messageFreshness.stale = entry.generation != startGeneration
			}
		}
	} else {
		result.LastResponse = entry.lastResponse
		result.SessionUsage = entry.sessionUsage
	}
	entry.refreshing = false
	entry.lastResult = result
	close(done)
	entry.mu.Unlock()
	return result
}
