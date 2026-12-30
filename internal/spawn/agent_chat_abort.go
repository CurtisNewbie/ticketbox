package spawn

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const agentChatRestoreWaitTimeout = 30 * time.Second

type AgentChatAbortResult struct {
	SessionId   string             `json:"sessionId"`
	Interrupted bool               `json:"interrupted"`
	Restored    *AgentChatRestored `json:"restored,omitempty"`
}

func AbortAgentChat(rail miso.Rail, db *gorm.DB, sessionId string, restore bool) (AgentChatAbortResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatAbortResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatAbortResult{}, err
	}
	if !observed {
		return AgentChatAbortResult{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	markAgentChatFooterStale(id)
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatAbortResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	sessions, err := fetchOpenCodeSessionList(endpoint)
	if err != nil {
		return AgentChatAbortResult{}, err
	}
	children, _ := buildOpenCodeSessionTree(sessions)
	active, err := fetchOpenCodeActiveSessions(endpoint)
	if err != nil {
		return AgentChatAbortResult{}, err
	}
	interrupted := false
	for _, sid := range descendantSessionIds(id, children) {
		if !active[sid] {
			continue
		}
		didInterrupt, err := interruptOpenCodeSession(endpoint, sid)
		if err != nil {
			return AgentChatAbortResult{}, err
		}
		if didInterrupt {
			interrupted = true
		}
	}
	var restored *AgentChatRestored
	if restore && interrupted {
		restored, err = restoreInterruptedAgentChat(rail, db, endpoint, id)
		if err != nil {
			return AgentChatAbortResult{}, err
		}
	}
	return AgentChatAbortResult{SessionId: id, Interrupted: interrupted, Restored: restored}, nil
}

func restoreInterruptedAgentChat(rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId string) (*AgentChatRestored, error) {
	if err := waitOpenCodeSessionIdle(endpoint, sessionId); err != nil {
		return nil, err
	}
	messages, err := fetchAllOpenCodeMessages(endpoint, sessionId, ErrCodeAgentChatFailed)
	if err != nil {
		return nil, openCodeRestoreStepError(err)
	}
	targetIndex := -1
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Type == openCodeMessageTypeUser {
			targetIndex = i
			break
		}
	}
	if targetIndex < 0 {
		return nil, nil
	}
	if agentChatRestoreGuardFails(messages[targetIndex+1:]) {
		return nil, nil
	}
	target := messages[targetIndex]
	decoded := decodeOpenCodeFileImages(rail, target.Files)
	if len(decoded) > ticket.MaxTicketImages {
		decoded = decoded[:ticket.MaxTicketImages]
	}
	images := make([]ticket.TicketImage, 0, len(decoded))
	if len(decoded) > 0 {
		if err := uploadAgentChatUndoImages(rail, db, decoded, &images, nil); err != nil {
			return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to restore Agent Chat Image")
		}
	}
	if err := stageOpenCodeRestoreRevert(endpoint, sessionId, target.ID); err != nil {
		return nil, err
	}
	if err := commitOpenCodeRestoreRevert(endpoint, sessionId); err != nil {
		return nil, err
	}
	return &AgentChatRestored{Text: target.Text, Images: images}, nil
}

func agentChatRestoreGuardFails(messages []openCodeMessage) bool {
	for _, message := range messages {
		switch message.Type {
		case openCodeMessageTypeCompaction, openCodeMessageTypeShell, openCodeMessageTypeSynthetic:
			return true
		}
		if message.Type != openCodeMessageTypeAssistant {
			continue
		}
		for _, part := range message.Content {
			if part.Type == openCodeContentPartTypeTool {
				return true
			}
			if part.Type == openCodeContentPartTypeText && strings.TrimSpace(part.Text) != "" {
				return true
			}
		}
	}
	return false
}

func waitOpenCodeSessionIdle(endpoint openCodeEndpoint, sessionId string) error {
	ctx, cancel := context.WithTimeout(context.Background(), agentChatRestoreWaitTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/experimental/session/" + url.PathEscape(sessionId) + "/wait"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, nil)
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode session wait request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return openCodeRestoreTransportError(err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode != http.StatusNoContent {
		return codedErr(ErrCodeAgentChatFailed, "OpenCode session wait request returned status %d", resp.StatusCode)
	}
	return nil
}

func openCodeRestoreTransportError(err error, msg string) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return codedWrapErr(ErrCodeAgentChatFailed, err, msg)
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return codedWrapErr(ErrCodeAgentChatFailed, err, msg)
	}
	return codedWrapErr(ErrCodeAgentServiceUnavailable, err, msg)
}

func openCodeRestoreStepError(err error) error {
	var misoErr *errs.MisoErr
	if errors.As(err, &misoErr) {
		switch misoErr.Code() {
		case ErrCodeAgentChatFailed, ErrCodeAgentServiceUnavailable:
			return err
		}
	}
	return codedWrapErr(ErrCodeAgentChatFailed, err, "Agent Chat restore failed")
}

func fetchOpenCodeActiveSessions(endpoint openCodeEndpoint) (map[string]bool, error) {
	return fetchOpenCodeActiveSessionsWithCode(endpoint, ErrCodeAgentChatFailed)
}

func fetchOpenCodeActiveSessionsWithCode(endpoint openCodeEndpoint, errorCode string) (map[string]bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/active"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, codedWrapErr(errorCode, err, "Failed to build OpenCode active session request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, codedErr(errorCode, "OpenCode active session request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, codedWrapErr(errorCode, err, "Failed to decode OpenCode active session response")
	}
	if envelope.Data == nil {
		return nil, codedErr(errorCode, "OpenCode active session response has no data")
	}
	active := make(map[string]bool, len(envelope.Data))
	for id := range envelope.Data {
		active[id] = true
	}
	return active, nil
}

func interruptOpenCodeSession(endpoint openCodeEndpoint, sessionId string) (bool, error) {
	return interruptOpenCodeSessionWithCode(endpoint, sessionId, ErrCodeAgentChatFailed)
}

func interruptOpenCodeSessionWithCode(endpoint openCodeEndpoint, sessionId, errorCode string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/interrupt?" + url.Values{"resume": {"true"}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, nil)
	if err != nil {
		return false, codedWrapErr(errorCode, err, "Failed to build OpenCode interrupt request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return false, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return false, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode != http.StatusOK {
		return false, codedErr(errorCode, "OpenCode interrupt request returned status %d", resp.StatusCode)
	}
	var decoded struct {
		Interrupted bool `json:"interrupted"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return false, codedWrapErr(errorCode, err, "Failed to decode OpenCode interrupt response")
	}
	return decoded.Interrupted, nil
}
