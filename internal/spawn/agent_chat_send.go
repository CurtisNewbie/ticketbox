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

const ErrCodeAgentSendFailed = "AGENT_SEND_FAILED"

type AgentChatSendResult struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
}

type openCodePromptResponse struct {
	Data struct {
		ID string `json:"id"`
	} `json:"data"`
}

func SendAgentChatMessage(rail miso.Rail, db *gorm.DB, sessionId, text string) (AgentChatSendResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatSendResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	content := strings.TrimSpace(text)
	if content == "" {
		return AgentChatSendResult{}, codedErr(ErrCodeValidationFailed, "Message text is required")
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	if !observed {
		return AgentChatSendResult{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	return promptOpenCodeSession(endpoint, id, content)
}

func promptOpenCodeSession(endpoint openCodeEndpoint, sessionId, text string) (AgentChatSendResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		Text     string `json:"text"`
		Delivery string `json:"delivery"`
		Resume   bool   `json:"resume"`
	}{Text: text, Delivery: "steer", Resume: true})
	if err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode prompt request")
	}
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/prompt"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(payload)))
	if err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode prompt request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode == http.StatusNotFound {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentSessionNotFound, "OpenCode session %s not found", sessionId)
	}
	if resp.StatusCode != http.StatusOK {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentSendFailed, "OpenCode prompt request returned status %d", resp.StatusCode)
	}
	var decoded openCodePromptResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to decode OpenCode prompt response")
	}
	if strings.TrimSpace(decoded.Data.ID) == "" {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentSendFailed, "OpenCode prompt response has no message id")
	}
	return AgentChatSendResult{SessionId: sessionId, MessageId: decoded.Data.ID}, nil
}
