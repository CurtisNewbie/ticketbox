package spawn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	openCodeModelListPath    = "/api/model"
	openCodeProviderListPath = "/api/provider"

	agentChatModelRefSuffix       = "/model"
	agentChatOpenCodeProviderID   = "opencode"
	agentChatDeprecatedModelState = "deprecated"
	agentChatNanoModelMarker      = "-nano"
)

type AgentChatModel struct {
	ProviderId   string `json:"providerId"`
	ProviderName string `json:"providerName"`
	ModelId      string `json:"modelId"`
	Name         string `json:"name"`
}

type AgentChatModelRef struct {
	ProviderId string `json:"providerId"`
	ModelId    string `json:"modelId"`
}

type AgentChatModelPicker struct {
	Query   string             `json:"query"`
	Current *AgentChatModelRef `json:"current,omitempty"`
	Models  []AgentChatModel   `json:"models"`
}

type AgentChatModelSwitchResult struct {
	SessionId  string `json:"sessionId"`
	ProviderId string `json:"providerId"`
	ModelId    string `json:"modelId"`
}

type openCodeModelRef struct {
	ID         string `json:"id"`
	ModelID    string `json:"modelID,omitempty"`
	ProviderID string `json:"providerID"`
}

type openCodeModelInfo struct {
	ID         string `json:"id"`
	ProviderID string `json:"providerID"`
	Name       string `json:"name"`
	Status     string `json:"status"`
}

type openCodeProviderInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func loadAgentChatModelPicker(endpoint openCodeEndpoint, sessionId, query string) (AgentChatSendResult, error) {
	session, err := fetchOpenCodeSessionWithErrorCode(endpoint, sessionId, ErrCodeAgentSendFailed)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	models, err := fetchOpenCodeModels(endpoint, session.Location.Directory)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	providers, err := fetchOpenCodeProviders(endpoint, session.Location.Directory)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	picker := normalizeAgentChatModelPicker(query, session.Model, models, providers)
	return AgentChatSendResult{SessionId: sessionId, ModelPicker: &picker}, nil
}

func SwitchAgentChatModel(rail miso.Rail, db *gorm.DB, sessionId, providerId, modelId string) (AgentChatModelSwitchResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatModelSwitchResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	provider := strings.TrimSpace(providerId)
	if provider == "" {
		return AgentChatModelSwitchResult{}, codedErr(ErrCodeValidationFailed, "Provider id is required")
	}
	model := strings.TrimSpace(modelId)
	if model == "" {
		return AgentChatModelSwitchResult{}, codedErr(ErrCodeValidationFailed, "Model id is required")
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatModelSwitchResult{}, err
	}
	if !observed {
		return AgentChatModelSwitchResult{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatModelSwitchResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	if err := switchOpenCodeSessionModel(endpoint, id, provider, model); err != nil {
		return AgentChatModelSwitchResult{}, err
	}
	return AgentChatModelSwitchResult{SessionId: id, ProviderId: provider, ModelId: model}, nil
}

func switchOpenCodeSessionModel(endpoint openCodeEndpoint, sessionId, providerId, modelId string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		Model openCodeModelRef `json:"model"`
	}{Model: openCodeModelRef{ID: modelId, ProviderID: providerId}})
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode model switch request")
	}
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + agentChatModelRefSuffix
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(payload)))
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode model switch request")
	}
	req.Header.Set("Content-Type", "application/json")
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
		return codedErr(ErrCodeAgentSessionNotFound, "OpenCode session %s not found", sessionId)
	}
	if resp.StatusCode != http.StatusNoContent {
		return codedErr(ErrCodeAgentChatFailed, "OpenCode model switch request returned status %d", resp.StatusCode)
	}
	return nil
}

func fetchOpenCodeModels(endpoint openCodeEndpoint, directory string) ([]openCodeModelInfo, error) {
	return fetchOpenCodeLocationList[openCodeModelInfo](endpoint, openCodeModelListPath, directory, "model list")
}

func fetchOpenCodeProviders(endpoint openCodeEndpoint, directory string) ([]openCodeProviderInfo, error) {
	return fetchOpenCodeLocationList[openCodeProviderInfo](endpoint, openCodeProviderListPath, directory, "provider list")
}

func fetchOpenCodeLocationList[T any](endpoint openCodeEndpoint, path, directory, label string) ([]T, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	directory = strings.TrimSpace(directory)
	target := endpoint.baseURL + path
	if directory != "" {
		target += "?" + url.Values{"location[directory]": {directory}}.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode %s request", label)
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
	if resp.StatusCode == http.StatusNotFound {
		payload := readOpenCodeErrorResponse(resp)
		if payload.Tag == openCodeErrorTagLocationNotFound {
			return nil, openCodeNotFoundFailure(payload, "")
		}
		return nil, codedErr(ErrCodeAgentSendFailed, "OpenCode %s request returned status %d", label, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, codedErr(ErrCodeAgentSendFailed, "OpenCode %s request returned status %d", label, resp.StatusCode)
	}
	var envelope struct {
		Data *[]T `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to decode OpenCode %s response", label)
	}
	if envelope.Data == nil {
		return nil, codedErr(ErrCodeAgentSendFailed, "OpenCode %s response has no data", label)
	}
	return *envelope.Data, nil
}

func normalizeAgentChatModelPicker(query string, current *openCodeModelRef, models []openCodeModelInfo, providers []openCodeProviderInfo) AgentChatModelPicker {
	providerNames := make(map[string]string, len(providers))
	for _, provider := range providers {
		id := strings.TrimSpace(provider.ID)
		if id == "" {
			continue
		}
		name := strings.TrimSpace(provider.Name)
		if name == "" {
			name = id
		}
		providerNames[id] = name
	}
	type providerGroup struct {
		id     string
		name   string
		models []AgentChatModel
	}
	groups := make(map[string]*providerGroup)
	for _, model := range models {
		id := strings.TrimSpace(model.ID)
		providerId := strings.TrimSpace(model.ProviderID)
		if id == "" || providerId == "" {
			continue
		}
		if strings.TrimSpace(model.Status) == agentChatDeprecatedModelState {
			continue
		}
		if providerId == agentChatOpenCodeProviderID && strings.Contains(id, agentChatNanoModelMarker) {
			continue
		}
		group := groups[providerId]
		if group == nil {
			name := providerNames[providerId]
			if name == "" {
				name = providerId
			}
			group = &providerGroup{id: providerId, name: name}
			groups[providerId] = group
		}
		modelName := strings.TrimSpace(model.Name)
		if modelName == "" {
			modelName = id
		}
		group.models = append(group.models, AgentChatModel{
			ProviderId:   providerId,
			ProviderName: group.name,
			ModelId:      id,
			Name:         modelName,
		})
	}
	orderedGroups := make([]*providerGroup, 0, len(groups))
	for _, group := range groups {
		orderedGroups = append(orderedGroups, group)
	}
	sort.Slice(orderedGroups, func(i, j int) bool {
		a, b := orderedGroups[i], orderedGroups[j]
		aOpenCode := a.id == agentChatOpenCodeProviderID
		bOpenCode := b.id == agentChatOpenCodeProviderID
		if aOpenCode != bOpenCode {
			return aOpenCode
		}
		aName, bName := strings.ToLower(a.name), strings.ToLower(b.name)
		if aName != bName {
			return aName < bName
		}
		return a.id < b.id
	})
	picker := AgentChatModelPicker{Query: query, Models: make([]AgentChatModel, 0, len(models))}
	for _, group := range orderedGroups {
		picker.Models = append(picker.Models, group.models...)
	}
	if current != nil {
		providerId := strings.TrimSpace(current.ProviderID)
		modelId := strings.TrimSpace(current.ID)
		if modelId == "" {
			modelId = strings.TrimSpace(current.ModelID)
		}
		if providerId != "" && modelId != "" {
			picker.Current = &AgentChatModelRef{ProviderId: providerId, ModelId: modelId}
		}
	}
	return picker
}
