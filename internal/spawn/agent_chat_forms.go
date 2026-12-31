package spawn

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	ErrCodeAgentFormInvalid  = "AGENT_FORM_INVALID"
	ErrCodeAgentFormNotFound = "AGENT_FORM_NOT_FOUND"
	ErrCodeAgentFormSettled  = "AGENT_FORM_SETTLED"
	ErrCodeAgentFormFailed   = "AGENT_FORM_FAILED"

	openCodeFormActionReply   = "reply"
	openCodeFormActionDismiss = "dismiss"
)

type openCodeSessionSummary struct {
	ID       string               `json:"id"`
	ParentID string               `json:"parentID"`
	Title    string               `json:"title"`
	Outcome  string               `json:"outcome"`
	Location openCodeLocation     `json:"location"`
	Model    *openCodeModelRef    `json:"model"`
	Revert   *openCodeRevertState `json:"revert"`
}

type openCodeForm struct {
	ID        string           `json:"id"`
	SessionID string           `json:"sessionID"`
	Title     string           `json:"title"`
	Metadata  map[string]any   `json:"metadata"`
	Fields    []map[string]any `json:"fields"`
}

type AgentChatFormResult struct {
	SessionId string `json:"sessionId"`
	FormId    string `json:"formId"`
}

func ReplyAgentChatForm(rail miso.Rail, db *gorm.DB, sessionId, formId string, answer map[string]any) (AgentChatFormResult, error) {
	sid, fid, err := validateAgentChatFormTarget(sessionId, formId)
	if err != nil {
		return AgentChatFormResult{}, err
	}
	if !validFormAnswer(answer) {
		return AgentChatFormResult{}, codedErr(ErrCodeValidationFailed, "A valid answer map is required")
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatFormResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	unlock := ticket.LockAgentChat(sid)
	defer unlock()
	found, hinted := agentChatHintState(rail, db, sid)
	shouldSuggest := found && !hinted && prototypeHintEvidenceMatches(rail, endpoint, sid, fid)
	if err := proxyOpenCodeForm(endpoint, http.MethodPost, sid, fid, openCodeFormActionReply, answer); err != nil {
		return AgentChatFormResult{}, err
	}
	if shouldSuggest {
		markPrototypeHintSent(rail, db, sid)
		_, err := deliverAgentChatMessage(rail, db, endpoint, sid, agentChatMessage{content: prototypeSuggestionPrompt})
		if err != nil {
			rail.Warnf("Failed to send Prototype Hint suggestion follow-up for Agent Chat %s: %v", sid, err)
		}
	}
	return AgentChatFormResult{SessionId: sid, FormId: fid}, nil
}

func DismissAgentChatForm(rail miso.Rail, sessionId, formId string) (AgentChatFormResult, error) {
	sid, fid, err := validateAgentChatFormTarget(sessionId, formId)
	if err != nil {
		return AgentChatFormResult{}, err
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatFormResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	if err := proxyOpenCodeForm(endpoint, http.MethodDelete, sid, fid, openCodeFormActionDismiss, nil); err != nil {
		return AgentChatFormResult{}, err
	}
	return AgentChatFormResult{SessionId: sid, FormId: fid}, nil
}

func validateAgentChatFormTarget(sessionId, formId string) (string, string, error) {
	sid := strings.TrimSpace(sessionId)
	if sid == "" {
		return "", "", codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	fid := strings.TrimSpace(formId)
	if fid == "" {
		return "", "", codedErr(ErrCodeValidationFailed, "Form id is required")
	}
	return sid, fid, nil
}

func validFormAnswer(answer map[string]any) bool {
	if answer == nil {
		return false
	}
	for key, value := range answer {
		if strings.TrimSpace(key) == "" || !validFormAnswerValue(value) {
			return false
		}
	}
	return true
}

func validFormAnswerValue(value any) bool {
	switch v := value.(type) {
	case string, bool, []string:
		return true
	case float64:
		return !math.IsNaN(v) && !math.IsInf(v, 0)
	case float32:
		f := float64(v)
		return !math.IsNaN(f) && !math.IsInf(f, 0)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	case json.Number:
		_, err := v.Float64()
		return err == nil
	case []any:
		for _, item := range v {
			if _, ok := item.(string); !ok {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func proxyOpenCodeForm(endpoint openCodeEndpoint, method, sessionId, formId, action string, answer map[string]any) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/form/" + url.PathEscape(formId)
	var body *strings.Reader
	if action == openCodeFormActionReply {
		target += "/reply"
		payload, err := json.Marshal(map[string]any{"answer": answer})
		if err != nil {
			return codedWrapErr(ErrCodeAgentFormFailed, err, "Failed to build OpenCode form reply request")
		}
		body = strings.NewReader(string(payload))
	}
	var req *http.Request
	var err error
	if body != nil {
		req, err = http.NewRequestWithContext(ctx, method, target, body)
	} else {
		req, err = http.NewRequestWithContext(ctx, method, target, nil)
	}
	if err != nil {
		return codedWrapErr(ErrCodeAgentFormFailed, err, "Failed to build OpenCode form request")
	}
	if action == openCodeFormActionReply {
		req.Header.Set("Content-Type", "application/json")
	}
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
		if action == openCodeFormActionReply {
			return codedErr(ErrCodeAgentFormInvalid, "OpenCode rejected the form answer")
		}
		return codedErr(ErrCodeAgentFormFailed, "OpenCode form request returned status %d", resp.StatusCode)
	case http.StatusNotFound:
		return codedErr(ErrCodeAgentFormNotFound, "OpenCode form %s was not found", formId)
	case http.StatusConflict:
		return codedErr(ErrCodeAgentFormSettled, "OpenCode form %s was already settled", formId)
	default:
		return codedErr(ErrCodeAgentFormFailed, "OpenCode form request returned status %d", resp.StatusCode)
	}
}

type agentChatSessionTree struct {
	rootDir     string
	rootOutcome string
	rootRevert  *openCodeRevertState
	allowed     map[string]bool
}

func fetchAgentChatSessionTree(endpoint openCodeEndpoint, rootId string) (agentChatSessionTree, error) {
	root, err := fetchOpenCodeSession(endpoint, rootId)
	if err != nil {
		return agentChatSessionTree{}, err
	}
	sessions, err := fetchOpenCodeSessionList(endpoint)
	if err != nil {
		return agentChatSessionTree{}, err
	}
	children, byID := buildOpenCodeSessionTree(sessions)
	allowed := make(map[string]bool)
	rootDir := root.Location.Directory
	for _, sessionId := range descendantSessionIds(rootId, children) {
		if sessionId == rootId {
			allowed[sessionId] = true
			continue
		}
		dir := byID[sessionId].Location.Directory
		if dir == rootDir {
			allowed[sessionId] = true
		}
	}
	return agentChatSessionTree{
		rootDir:     rootDir,
		rootOutcome: strings.TrimSpace(root.Outcome),
		rootRevert:  root.Revert,
		allowed:     allowed,
	}, nil
}

func buildOpenCodeSessionTree(sessions []openCodeSessionSummary) (map[string][]string, map[string]openCodeSessionSummary) {
	children := make(map[string][]string, len(sessions))
	byID := make(map[string]openCodeSessionSummary, len(sessions))
	for _, session := range sessions {
		id := strings.TrimSpace(session.ID)
		if id == "" {
			continue
		}
		byID[id] = session
		if parent := strings.TrimSpace(session.ParentID); parent != "" {
			children[parent] = append(children[parent], id)
		}
	}
	return children, byID
}

func fetchAgentChatPendingForms(endpoint openCodeEndpoint, tree agentChatSessionTree) ([]AgentChatPendingForm, error) {
	forms, err := fetchOpenCodeLocationForms(endpoint, tree.rootDir)
	if err != nil {
		return nil, err
	}
	pending := make([]AgentChatPendingForm, 0, len(forms))
	for _, form := range forms {
		if form.ID == "" || !tree.allowed[form.SessionID] {
			continue
		}
		fields := form.Fields
		if fields == nil {
			fields = make([]map[string]any, 0)
		}
		pending = append(pending, AgentChatPendingForm{
			ID:        form.ID,
			SessionId: form.SessionID,
			Title:     form.Title,
			Metadata:  form.Metadata,
			Fields:    fields,
		})
	}
	return pending, nil
}

func fetchOpenCodeSession(endpoint openCodeEndpoint, sessionId string) (openCodeSessionSummary, error) {
	return fetchOpenCodeSessionWithErrorCode(endpoint, sessionId, ErrCodeAgentChatFailed)
}

func fetchOpenCodeSessionWithErrorCode(endpoint openCodeEndpoint, sessionId, errorCode string) (openCodeSessionSummary, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return openCodeSessionSummary{}, codedWrapErr(errorCode, err, "Failed to build OpenCode session request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return openCodeSessionSummary{}, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return openCodeSessionSummary{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode == http.StatusNotFound {
		return openCodeSessionSummary{}, openCodeResponseNotFoundFailure(resp, sessionId)
	}
	if resp.StatusCode != http.StatusOK {
		return openCodeSessionSummary{}, codedErr(errorCode, "OpenCode session request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data *openCodeSessionSummary `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return openCodeSessionSummary{}, codedWrapErr(errorCode, err, "Failed to decode OpenCode session response")
	}
	if envelope.Data == nil {
		return openCodeSessionSummary{}, codedErr(errorCode, "OpenCode session response has no data")
	}
	return *envelope.Data, nil
}

func fetchOpenCodeSessionList(endpoint openCodeEndpoint) ([]openCodeSessionSummary, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session?" + url.Values{"limit": {"100"}, "order": {"desc"}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode session list request")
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
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode session list request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data *[]openCodeSessionSummary `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode session list response")
	}
	if envelope.Data == nil {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode session list response has no data")
	}
	return *envelope.Data, nil
}

func fetchOpenCodeLocationForms(endpoint openCodeEndpoint, directory string) ([]openCodeForm, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/form"
	if strings.TrimSpace(directory) != "" {
		target += "?" + url.Values{"location[directory]": {directory}}.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode form list request")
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
		return []openCodeForm{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode form list request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data *[]openCodeForm `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode form list response")
	}
	if envelope.Data == nil {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode form list response has no data")
	}
	return *envelope.Data, nil
}
