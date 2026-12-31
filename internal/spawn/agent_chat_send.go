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
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

const (
	ErrCodeAgentSendFailed       = "AGENT_SEND_FAILED"
	ErrCodeAgentCommandNotFound  = "AGENT_COMMAND_NOT_FOUND"
	agentChatOpenCodeCommandPath = "/command"
	agentChatMessageIdPrefix     = "msg_"
)

type agentChatMessage struct {
	content   string
	messageId string
	imageIds  []string
	images    []ticket.ImageDownload
}

func validateAgentChatMessage(text, messageId string, imageIds []string) (string, string, error) {
	content := strings.TrimSpace(text)
	if content == "" && len(imageIds) == 0 {
		return "", "", codedErr(ErrCodeValidationFailed, "Message text is required")
	}
	clientMessageId := strings.TrimSpace(messageId)
	if clientMessageId != "" && !strings.HasPrefix(clientMessageId, agentChatMessageIdPrefix) {
		return "", "", codedErr(ErrCodeValidationFailed, "Message id must start with msg_")
	}
	return content, clientMessageId, nil
}

type AgentChatSendResult struct {
	SessionId   string                `json:"sessionId"`
	MessageId   string                `json:"messageId"`
	MessageText string                `json:"messageText,omitempty"`
	Restored    *AgentChatRestored    `json:"restored,omitempty"`
	ModelPicker *AgentChatModelPicker `json:"modelPicker,omitempty"`
}

type openCodePromptResponse struct {
	Data struct {
		ID string `json:"id"`
	} `json:"data"`
}

func SendAgentChatMessage(rail miso.Rail, db *gorm.DB, sessionId, text, messageId string, imageIds []string) (AgentChatSendResult, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatSendResult{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	content, clientMessageId, err := validateAgentChatMessage(text, messageId, imageIds)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	if !observed {
		return AgentChatSendResult{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	markAgentChatFooterStale(id)
	var images []ticket.ImageDownload
	if len(imageIds) > 0 {
		loaded, err := loadAgentChatImagesForSend(rail, db, imageIds)
		if err != nil {
			return AgentChatSendResult{}, err
		}
		images = loaded
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	message := agentChatMessage{
		content:   content,
		messageId: clientMessageId,
		imageIds:  imageIds,
		images:    images,
	}
	if isPrototypeHintEligiblePrompt(message.content, len(message.images) > 0) {
		return deliverAgentChatPromptWithHint(rail, db, endpoint, id, message)
	}
	return deliverAgentChatMessage(rail, db, endpoint, id, message)
}

func loadAgentChatImagesForSend(rail miso.Rail, db *gorm.DB, imageIds []string) ([]ticket.ImageDownload, error) {
	if len(imageIds) == 0 {
		return nil, nil
	}
	unlockImages := ticket.LockImageLifecycle()
	loaded, err := ticket.LoadAgentChatImages(rail, db, imageIds)
	unlockImages()
	if err != nil {
		return nil, err
	}
	return loaded, nil
}

func deliverAgentChatMessage(rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId string, message agentChatMessage) (AgentChatSendResult, error) {
	if len(message.images) == 0 {
		if name, args, ok := parseAgentChatSlashCommand(message.content); ok && args == "" {
			if name == agentChatUndoCommand {
				return performAgentChatUndoWithRecovery(rail, db, endpoint, sessionId)
			}
			if name == agentChatRedoCommand {
				return withAgentChatLocationRecovery(rail, db, endpoint, sessionId, func() (AgentChatSendResult, error) {
					return performAgentChatRedo(endpoint, sessionId)
				})
			}
		}
	}
	return withAgentChatLocationRecovery(rail, db, endpoint, sessionId, func() (AgentChatSendResult, error) {
		if len(message.images) == 0 {
			if name, args, ok := parseAgentChatSlashCommand(message.content); ok && name == agentChatModelsCommand {
				return loadAgentChatModelPicker(endpoint, sessionId, args)
			}
		}
		if err := commitOpenCodeRevertIfActive(endpoint, sessionId); err != nil {
			return AgentChatSendResult{}, err
		}
		if len(message.images) > 0 {
			result, err := promptOpenCodeSession(endpoint, sessionId, message.content, message.messageId, openCodePromptFiles(message.images))
			if err != nil {
				return AgentChatSendResult{}, err
			}
			if err := deleteAgentChatImages(rail, db, message.imageIds); err != nil {
				rail.Warnf("Failed to delete Agent Chat Images for session %s: %v", sessionId, err)
			}
			return result, nil
		}
		if name, args, ok := parseAgentChatSlashCommand(message.content); ok {
			if name == agentChatCompactCommand && args == "" {
				return compactAgentChatCommand(rail, db, endpoint, sessionId, message.content)
			}
			return runOpenCodeCommand(endpoint, sessionId, name, args)
		}
		return promptOpenCodeSession(endpoint, sessionId, message.content, message.messageId, nil)
	})
}

type openCodePromptFile struct {
	URI  string `json:"uri"`
	Name string `json:"name"`
}

func openCodePromptFiles(images []ticket.ImageDownload) []openCodePromptFile {
	files := make([]openCodePromptFile, 0, len(images))
	for _, image := range images {
		files = append(files, openCodePromptFile{
			URI:  image.DataURL(),
			Name: image.Filename,
		})
	}
	return files
}

func deleteAgentChatImages(rail miso.Rail, db *gorm.DB, ids []string) error {
	unlockImages := ticket.LockImageLifecycle()
	defer unlockImages()
	return db.Transaction(func(tx *gorm.DB) error {
		return ticket.DeleteUnboundImages(rail, tx, ids)
	})
}

func parseAgentChatSlashCommand(text string) (string, string, bool) {
	if !strings.HasPrefix(text, "/") || len(text) < 2 {
		return "", "", false
	}
	rest := text[1:]
	idx := strings.IndexAny(rest, " \t\r\n")
	if idx < 0 {
		return rest, "", true
	}
	name := rest[:idx]
	if name == "" {
		return "", "", false
	}
	return name, strings.TrimSpace(rest[idx+1:]), true
}

func compactAgentChatCommand(rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId, text string) (AgentChatSendResult, error) {
	createdAt := atom.Now()
	anchor := ""
	latest, err := latestOpenCodeMessageId(endpoint, sessionId)
	if err != nil {
		rail.Warnf("Failed to read latest OpenCode message for session %s before compact: %v", sessionId, err)
	} else {
		anchor = latest
	}
	result, err := compactOpenCodeSession(endpoint, sessionId)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	if _, err := ticket.AppendAgentChatCommandMessage(rail, db, ticket.AppendAgentChatCommandMessageParam{
		SessionId:      sessionId,
		Text:           text,
		AfterMessageId: anchor,
		CreatedAt:      createdAt,
	}); err != nil {
		rail.Warnf("Failed to store Agent Chat Command message for session %s: %v", sessionId, err)
	}
	return result, nil
}

func latestOpenCodeMessageId(endpoint openCodeEndpoint, sessionId string) (string, error) {
	page, err := fetchOpenCodeMessagePage(endpoint, sessionId, "")
	if err != nil {
		return "", err
	}
	for _, message := range page.Data {
		if id := strings.TrimSpace(message.ID); id != "" {
			return id, nil
		}
	}
	return "", nil
}

func compactOpenCodeSession(endpoint openCodeEndpoint, sessionId string) (AgentChatSendResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/compact"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(`{"delivery":"steer"}`))
	if err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode compact request")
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
		return AgentChatSendResult{}, openCodeResponseNotFoundFailure(resp, sessionId)
	}
	if resp.StatusCode != http.StatusOK {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentSendFailed, "OpenCode compact request returned status %d", resp.StatusCode)
	}
	var decoded openCodePromptResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to decode OpenCode compact response")
	}
	if strings.TrimSpace(decoded.Data.ID) == "" {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentSendFailed, "OpenCode compact response has no message id")
	}
	return AgentChatSendResult{SessionId: sessionId, MessageId: decoded.Data.ID}, nil
}

func runOpenCodeCommand(endpoint openCodeEndpoint, sessionId, name, args string) (AgentChatSendResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		Name     string `json:"name"`
		Text     string `json:"text"`
		Delivery string `json:"delivery"`
	}{Name: name, Text: args, Delivery: "steer"})
	if err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode command request")
	}
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + agentChatOpenCodeCommandPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(payload)))
	if err != nil {
		return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode command request")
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
		payload := readOpenCodeErrorResponse(resp)
		if payload.Tag == openCodeErrorTagCommandNotFound {
			return AgentChatSendResult{}, codedErr(ErrCodeAgentCommandNotFound, "OpenCode command %q was not found", name)
		}
		return AgentChatSendResult{}, openCodeNotFoundFailure(payload, sessionId)
	}
	if resp.StatusCode != http.StatusNoContent {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentSendFailed, "OpenCode command %q returned status %d", name, resp.StatusCode)
	}
	return AgentChatSendResult{SessionId: sessionId}, nil
}

func promptOpenCodeSession(endpoint openCodeEndpoint, sessionId, text, messageId string, files []openCodePromptFile) (AgentChatSendResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		ID       string               `json:"id,omitempty"`
		Text     string               `json:"text"`
		Delivery string               `json:"delivery"`
		Resume   bool                 `json:"resume"`
		Files    []openCodePromptFile `json:"files,omitempty"`
	}{ID: messageId, Text: text, Delivery: "steer", Resume: true, Files: files})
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
		return AgentChatSendResult{}, openCodeResponseNotFoundFailure(resp, sessionId)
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
