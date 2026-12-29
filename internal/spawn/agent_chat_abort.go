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

type AgentChatAbortResult struct {
	SessionId   string `json:"sessionId"`
	Interrupted bool   `json:"interrupted"`
}

func AbortAgentChat(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChatAbortResult, error) {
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
	return AgentChatAbortResult{SessionId: id, Interrupted: interrupted}, nil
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
