package spawn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	ErrCodeAgentServiceUnavailable = "AGENT_SERVICE_UNAVAILABLE"
	ErrCodeAgentSessionNotFound    = "AGENT_SESSION_NOT_FOUND"
	ErrCodeAgentChatFailed         = "AGENT_CHAT_FAILED"
)

const (
	openCodeMessageTypeUser      = "user"
	openCodeMessageTypeAssistant = "assistant"
	openCodeContentPartTypeText  = "text"
	agentChatRoleUser            = "user"
	agentChatRoleAssistant       = "assistant"
)

type AgentChatMessage struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Text      string `json:"text"`
	CreatedAt int64  `json:"createdAt"`
}

type AgentChatPendingForm struct {
	ID        string           `json:"id"`
	SessionId string           `json:"sessionId"`
	Title     string           `json:"title"`
	Metadata  map[string]any   `json:"metadata"`
	Fields    []map[string]any `json:"fields"`
}

type AgentChatMessages struct {
	SessionId    string                 `json:"sessionId"`
	Messages     []AgentChatMessage     `json:"messages"`
	NextCursor   *string                `json:"nextCursor"`
	PendingForms []AgentChatPendingForm `json:"pendingForms"`
}

type openCodeMessagePage struct {
	Data   []openCodeMessage `json:"data"`
	Cursor struct {
		Next string `json:"next"`
	} `json:"cursor"`
}

type openCodeMessage struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Time struct {
		Created int64 `json:"created"`
	} `json:"time"`
	Text    string                `json:"text"`
	Content []openCodeContentPart `json:"content"`
}

type openCodeContentPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func GetAgentChatMessages(rail miso.Rail, db *gorm.DB, sessionId, cursor string) (AgentChatMessages, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatMessages{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatMessages{}, err
	}
	if !observed {
		return AgentChatMessages{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}

	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatMessages{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	page, err := fetchOpenCodeMessagePage(endpoint, id, strings.TrimSpace(cursor))
	if err != nil {
		return AgentChatMessages{}, err
	}
	messages := make([]AgentChatMessage, 0, len(page.Data))
	for i := len(page.Data) - 1; i >= 0; i-- {
		if message, ok := openCodeMessageText(page.Data[i]); ok {
			messages = append(messages, message)
		}
	}
	var nextCursor *string
	if page.Cursor.Next != "" {
		value := page.Cursor.Next
		nextCursor = &value
	}
	pendingForms, err := fetchAgentChatPendingForms(endpoint, id)
	if err != nil {
		return AgentChatMessages{}, err
	}
	return AgentChatMessages{
		SessionId:    id,
		Messages:     messages,
		NextCursor:   nextCursor,
		PendingForms: pendingForms,
	}, nil
}

func fetchOpenCodeMessagePage(endpoint openCodeEndpoint, sessionId, cursor string) (openCodeMessagePage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/message"
	if cursor != "" {
		target += "?" + url.Values{"cursor": {cursor}}.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return openCodeMessagePage{}, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode message request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return openCodeMessagePage{}, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return openCodeMessagePage{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode == http.StatusNotFound {
		return openCodeMessagePage{}, codedErr(ErrCodeAgentSessionNotFound, "OpenCode session %s not found", sessionId)
	}
	if resp.StatusCode != http.StatusOK {
		return openCodeMessagePage{}, codedErr(ErrCodeAgentChatFailed, "OpenCode message request returned status %d", resp.StatusCode)
	}
	var page openCodeMessagePage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return openCodeMessagePage{}, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode message response")
	}
	return page, nil
}

func openCodeMessageText(message openCodeMessage) (AgentChatMessage, bool) {
	switch message.Type {
	case openCodeMessageTypeUser:
		return AgentChatMessage{ID: message.ID, Role: agentChatRoleUser, Text: message.Text, CreatedAt: message.Time.Created}, true
	case openCodeMessageTypeAssistant:
		parts := make([]string, 0, len(message.Content))
		for _, part := range message.Content {
			if part.Type == openCodeContentPartTypeText && strings.TrimSpace(part.Text) != "" {
				parts = append(parts, part.Text)
			}
		}
		if len(parts) == 0 {
			return AgentChatMessage{}, false
		}
		return AgentChatMessage{ID: message.ID, Role: agentChatRoleAssistant, Text: strings.Join(parts, "\n\n"), CreatedAt: message.Time.Created}, true
	default:
		return AgentChatMessage{}, false
	}
}
