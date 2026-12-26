package spawn

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type AgentChatCancelResult struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
	Cancelled bool   `json:"cancelled"`
	Text      string `json:"text"`
}

func CancelAgentChatMessage(rail miso.Rail, db *gorm.DB, sessionId, messageId string) (AgentChatCancelResult, error) {
	id, mid, err := validateAgentChatCancelTarget(sessionId, messageId)
	if err != nil {
		return AgentChatCancelResult{}, err
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatCancelResult{}, err
	}
	if !observed {
		return AgentChatCancelResult{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatCancelResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	return withAgentChatLocationRecovery(rail, db, endpoint, id, func() (AgentChatCancelResult, error) {
		inbox, err := fetchOpenCodeInbox(endpoint, id)
		if err != nil {
			return AgentChatCancelResult{}, err
		}
		item, found := findQueuedOpenCodeInboxItem(inbox, mid)
		if !found {
			return AgentChatCancelResult{SessionId: id, MessageId: mid}, nil
		}
		if err := deleteOpenCodeInboxItem(endpoint, id, mid); err != nil {
			return AgentChatCancelResult{}, err
		}
		page, err := fetchOpenCodeMessagePage(endpoint, id, "")
		if err != nil {
			rail.Warnf("Failed to verify OpenCode inbox cancellation for session %s message %s: %v", id, mid, err)
			return AgentChatCancelResult{SessionId: id, MessageId: mid, Cancelled: true, Text: item.Payload.Text}, nil
		}
		for _, message := range page.Data {
			if message.ID == mid {
				return AgentChatCancelResult{SessionId: id, MessageId: mid}, nil
			}
		}
		return AgentChatCancelResult{SessionId: id, MessageId: mid, Cancelled: true, Text: item.Payload.Text}, nil
	})
}

func validateAgentChatCancelTarget(sessionId, messageId string) (string, string, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return "", "", codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	mid := strings.TrimSpace(messageId)
	if mid == "" {
		return "", "", codedErr(ErrCodeValidationFailed, "Message id is required")
	}
	if !strings.HasPrefix(mid, "msg_") {
		return "", "", codedErr(ErrCodeValidationFailed, "Message id must start with msg_")
	}
	return id, mid, nil
}

func findQueuedOpenCodeInboxItem(items []openCodeInboxItem, messageId string) (openCodeInboxItem, bool) {
	for _, item := range items {
		if item.Type == openCodeMessageTypeUser && item.ID == messageId {
			return item, true
		}
	}
	return openCodeInboxItem{}, false
}

func deleteOpenCodeInboxItem(endpoint openCodeEndpoint, sessionId, messageId string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/inbox/" + url.PathEscape(messageId)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, target, nil)
	if err != nil {
		return codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to build OpenCode inbox cancel request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode == http.StatusNotFound {
		return openCodeResponseNotFoundFailure(resp, sessionId)
	}
	if resp.StatusCode != http.StatusNoContent {
		return codedErr(ErrCodeAgentChatFailed, "OpenCode inbox cancel request returned status %d", resp.StatusCode)
	}
	return nil
}
