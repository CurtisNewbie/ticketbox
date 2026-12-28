package spawn

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	ErrCodeAgentPermissionNotFound = "AGENT_PERMISSION_NOT_FOUND"
	ErrCodeAgentPermissionInvalid  = "AGENT_PERMISSION_INVALID"
	ErrCodeAgentPermissionFailed   = "AGENT_PERMISSION_FAILED"

	openCodePermissionDecisionOnce   = "once"
	openCodePermissionDecisionAlways = "always"
	openCodePermissionDecisionReject = "reject"
)

type AgentChatPendingPermission struct {
	ID        string         `json:"id"`
	SessionId string         `json:"sessionId"`
	Action    string         `json:"action"`
	Resources []string       `json:"resources"`
	Save      []string       `json:"save"`
	Metadata  map[string]any `json:"metadata"`
	Source    map[string]any `json:"source"`
	Message   string         `json:"message"`
}

type AgentChatPermissionReplyResult struct {
	SessionId          string                       `json:"sessionId"`
	RequestId          string                       `json:"requestId"`
	PendingPermissions []AgentChatPendingPermission `json:"pendingPermissions"`
}

type openCodePermissionRequest struct {
	ID        string         `json:"id"`
	SessionID string         `json:"sessionID"`
	Action    string         `json:"action"`
	Resources []string       `json:"resources"`
	Save      []string       `json:"save"`
	Metadata  map[string]any `json:"metadata"`
	Source    map[string]any `json:"source"`
	Message   string         `json:"message"`
}

func ReplyAgentChatPermission(rail miso.Rail, db *gorm.DB, sessionId, requestId, decision string) (AgentChatPermissionReplyResult, error) {
	sid, rid, dec, err := validateAgentChatPermissionReply(sessionId, requestId, decision)
	if err != nil {
		return AgentChatPermissionReplyResult{}, err
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, sid)
	if err != nil {
		return AgentChatPermissionReplyResult{}, err
	}
	if !observed {
		return AgentChatPermissionReplyResult{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", sid)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatPermissionReplyResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	tree, err := fetchAgentChatSessionTree(endpoint, sid)
	if err != nil {
		return AgentChatPermissionReplyResult{}, mapPermissionListError(err)
	}
	pending, err := fetchAgentChatPendingPermissionsForTree(endpoint, tree)
	if err != nil {
		return AgentChatPermissionReplyResult{}, mapPermissionListError(err)
	}
	owningSessionId := ""
	for _, permission := range pending {
		if permission.ID == rid {
			owningSessionId = permission.SessionId
			break
		}
	}
	if owningSessionId == "" {
		return AgentChatPermissionReplyResult{}, codedErr(ErrCodeAgentPermissionNotFound, "OpenCode permission request %s was not found", rid)
	}
	if err := postOpenCodePermissionReply(endpoint, owningSessionId, rid, dec); err != nil {
		return AgentChatPermissionReplyResult{}, err
	}
	updated, refreshErr := fetchAgentChatPendingPermissionsForTree(endpoint, tree)
	if refreshErr != nil {
		rail.Warnf("Failed to refresh pending OpenCode permission requests after replying to %s: %v", rid, refreshErr)
		updated = removePermissionById(pending, rid)
	}
	return AgentChatPermissionReplyResult{
		SessionId:          sid,
		RequestId:          rid,
		PendingPermissions: updated,
	}, nil
}

func validateAgentChatPermissionReply(sessionId, requestId, decision string) (string, string, string, error) {
	sid := strings.TrimSpace(sessionId)
	if sid == "" {
		return "", "", "", codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	rid := strings.TrimSpace(requestId)
	if rid == "" {
		return "", "", "", codedErr(ErrCodeValidationFailed, "Request id is required")
	}
	dec := strings.TrimSpace(decision)
	switch dec {
	case openCodePermissionDecisionOnce, openCodePermissionDecisionAlways, openCodePermissionDecisionReject:
	default:
		return "", "", "", codedErr(ErrCodeValidationFailed, "Decision must be once, always or reject")
	}
	return sid, rid, dec, nil
}

func mapPermissionListError(err error) error {
	if err == nil {
		return nil
	}
	var me *errs.MisoErr
	if errors.As(err, &me) && me.Code() == ErrCodeAgentServiceUnavailable {
		return err
	}
	return codedWrapErr(ErrCodeAgentPermissionFailed, err, "Failed to read pending OpenCode permission requests")
}

func fetchAgentChatPendingPermissionsForTree(endpoint openCodeEndpoint, tree agentChatSessionTree) ([]AgentChatPendingPermission, error) {
	requests, err := fetchOpenCodeLocationPermissions(endpoint, tree.rootDir)
	if err != nil {
		return nil, err
	}
	pending := make([]AgentChatPendingPermission, 0, len(requests))
	for _, request := range requests {
		if request.ID == "" || !tree.allowed[request.SessionID] {
			continue
		}
		resources := request.Resources
		if resources == nil {
			resources = make([]string, 0)
		} else {
			resources = append(make([]string, 0, len(resources)), resources...)
		}
		save := request.Save
		if save == nil {
			save = make([]string, 0)
		} else {
			save = append(make([]string, 0, len(save)), save...)
		}
		pending = append(pending, AgentChatPendingPermission{
			ID:        request.ID,
			SessionId: request.SessionID,
			Action:    request.Action,
			Resources: resources,
			Save:      save,
			Metadata:  request.Metadata,
			Source:    request.Source,
			Message:   request.Message,
		})
	}
	return pending, nil
}

func fetchOpenCodeLocationPermissions(endpoint openCodeEndpoint, directory string) ([]openCodePermissionRequest, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/permission/request"
	if strings.TrimSpace(directory) != "" {
		target += "?" + url.Values{"location[directory]": {directory}}.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode permission list request")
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
	if openCodeResponseIsLocationNotFound(resp) {
		return make([]openCodePermissionRequest, 0), nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode permission list request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data *[]openCodePermissionRequest `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode permission list response")
	}
	if envelope.Data == nil {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode permission list response has no data")
	}
	return *envelope.Data, nil
}

func postOpenCodePermissionReply(endpoint openCodeEndpoint, sessionId, requestId, decision string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/permission/" + url.PathEscape(requestId) + "/reply"
	payload, err := json.Marshal(map[string]any{"decision": decision})
	if err != nil {
		return codedWrapErr(ErrCodeAgentPermissionFailed, err, "Failed to build OpenCode permission reply request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(payload)))
	if err != nil {
		return codedWrapErr(ErrCodeAgentPermissionFailed, err, "Failed to build OpenCode permission reply request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNoContent:
		return nil
	case http.StatusUnauthorized:
		return codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	case http.StatusBadRequest:
		return codedErr(ErrCodeAgentPermissionInvalid, "OpenCode rejected the permission reply")
	case http.StatusNotFound:
		return codedErr(ErrCodeAgentPermissionNotFound, "OpenCode permission request %s was not found", requestId)
	default:
		return codedErr(ErrCodeAgentPermissionFailed, "OpenCode permission reply request returned status %d", resp.StatusCode)
	}
}

func removePermissionById(list []AgentChatPendingPermission, id string) []AgentChatPendingPermission {
	result := make([]AgentChatPendingPermission, 0, len(list))
	for _, permission := range list {
		if permission.ID == id {
			continue
		}
		result = append(result, permission)
	}
	return result
}
