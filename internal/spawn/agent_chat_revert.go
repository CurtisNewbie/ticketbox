package spawn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type openCodeRevertFile struct {
	File      string `json:"file"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

type openCodeRevertState struct {
	MessageID string               `json:"messageID"`
	Files     []openCodeRevertFile `json:"files"`
}

type AgentChatRevertFile struct {
	File      string `json:"file"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

type AgentChatRevert struct {
	MessageId string                `json:"messageId"`
	Files     []AgentChatRevertFile `json:"files"`
}

type AgentChatRestored struct {
	Text   string               `json:"text"`
	Images []ticket.TicketImage `json:"images"`
}

func normalizeAgentChatRevert(raw *openCodeRevertState) *AgentChatRevert {
	if raw == nil {
		return nil
	}
	messageId := strings.TrimSpace(raw.MessageID)
	if messageId == "" {
		return nil
	}
	files := make([]AgentChatRevertFile, 0, len(raw.Files))
	for _, file := range raw.Files {
		additions := file.Additions
		if additions < 0 {
			additions = 0
		}
		deletions := file.Deletions
		if deletions < 0 {
			deletions = 0
		}
		files = append(files, AgentChatRevertFile{
			File:      file.File,
			Additions: additions,
			Deletions: deletions,
		})
	}
	return &AgentChatRevert{MessageId: messageId, Files: files}
}

func fetchAllOpenCodeMessages(endpoint openCodeEndpoint, sessionId, errorCode string) ([]openCodeMessage, error) {
	pages := make([]openCodeMessagePage, 0)
	seen := make(map[string]bool)
	cursor := ""
	for {
		if seen[cursor] {
			return nil, codedErr(errorCode, "OpenCode message pages for session %s loop at cursor %q", sessionId, cursor)
		}
		seen[cursor] = true
		page, err := fetchOpenCodeMessagePageWithErrorCode(endpoint, sessionId, cursor, errorCode)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
		next := strings.TrimSpace(page.Cursor.Next)
		if next == "" {
			break
		}
		cursor = next
	}
	messages := make([]openCodeMessage, 0)
	for p := len(pages) - 1; p >= 0; p-- {
		for i := len(pages[p].Data) - 1; i >= 0; i-- {
			messages = append(messages, pages[p].Data[i])
		}
	}
	return messages, nil
}

func findOpenCodeMessageIndex(messages []openCodeMessage, messageId string) int {
	id := strings.TrimSpace(messageId)
	if id == "" {
		return -1
	}
	for i, message := range messages {
		if strings.TrimSpace(message.ID) == id {
			return i
		}
	}
	return -1
}

func selectUndoOpenCodeUserMessage(messages []openCodeMessage, revert *openCodeRevertState) (openCodeMessage, bool) {
	boundaryId := ""
	if revert != nil {
		boundaryId = strings.TrimSpace(revert.MessageID)
	}
	if boundaryId == "" {
		for i := len(messages) - 1; i >= 0; i-- {
			if messages[i].Type == openCodeMessageTypeUser {
				return messages[i], true
			}
		}
		return openCodeMessage{}, false
	}
	boundaryIndex := findOpenCodeMessageIndex(messages, boundaryId)
	if boundaryIndex < 0 {
		return openCodeMessage{}, false
	}
	for i := boundaryIndex - 1; i >= 0; i-- {
		if messages[i].Type == openCodeMessageTypeUser {
			return messages[i], true
		}
	}
	return openCodeMessage{}, false
}

func selectRedoOpenCodeUserMessage(messages []openCodeMessage, boundaryId string) (target openCodeMessage, hasTarget bool, boundaryFound bool) {
	boundaryIndex := findOpenCodeMessageIndex(messages, boundaryId)
	if boundaryIndex < 0 {
		return openCodeMessage{}, false, false
	}
	for i := boundaryIndex + 1; i < len(messages); i++ {
		if messages[i].Type == openCodeMessageTypeUser {
			return messages[i], true, true
		}
	}
	return openCodeMessage{}, false, true
}

func openCodeRevertFailureStatus(resp *http.Response, sessionId, action string, expected int) error {
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	case http.StatusNotFound:
		payload := readOpenCodeErrorResponse(resp)
		if payload.Tag == openCodeErrorTagMessageNotFound {
			return codedErr(ErrCodeAgentSendFailed, "OpenCode revert %s message was not found", action)
		}
		return openCodeNotFoundFailure(payload, sessionId)
	case http.StatusConflict:
		return codedErr(ErrCodeAgentSendFailed, "OpenCode session is busy")
	}
	if resp.StatusCode != expected {
		return codedErr(ErrCodeAgentSendFailed, "OpenCode revert %s request returned status %d", action, resp.StatusCode)
	}
	return nil
}

func stageOpenCodeRevert(endpoint openCodeEndpoint, sessionId, messageId string) (openCodeRevertState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		MessageID string `json:"messageID"`
	}{MessageID: messageId})
	if err != nil {
		return openCodeRevertState{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode revert stage request")
	}
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/revert/stage"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(payload)))
	if err != nil {
		return openCodeRevertState{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode revert stage request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return openCodeRevertState{}, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if err := openCodeRevertFailureStatus(resp, sessionId, "stage", http.StatusOK); err != nil {
		return openCodeRevertState{}, err
	}
	var decoded struct {
		Data *openCodeRevertState `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return openCodeRevertState{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to decode OpenCode revert stage response")
	}
	if decoded.Data == nil || strings.TrimSpace(decoded.Data.MessageID) == "" {
		return openCodeRevertState{}, codedErr(ErrCodeAgentSendFailed, "OpenCode revert stage response has no message id")
	}
	return *decoded.Data, nil
}

func stageOpenCodeRestoreRevert(endpoint openCodeEndpoint, sessionId, messageId string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		MessageID string `json:"messageID"`
		Files     bool   `json:"files"`
	}{MessageID: messageId, Files: false})
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode revert stage request")
	}
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/revert/stage"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(payload)))
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode revert stage request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return openCodeRestoreTransportError(err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if err := openCodeRestoreRevertFailureStatus(resp, "stage", http.StatusOK); err != nil {
		return err
	}
	var decoded struct {
		Data *openCodeRevertState `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode revert stage response")
	}
	if decoded.Data == nil || strings.TrimSpace(decoded.Data.MessageID) == "" {
		return codedErr(ErrCodeAgentChatFailed, "OpenCode revert stage response has no message id")
	}
	return nil
}

func openCodeRestoreRevertFailureStatus(resp *http.Response, action string, expected int) error {
	if resp.StatusCode == http.StatusUnauthorized {
		return codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode != expected {
		return codedErr(ErrCodeAgentChatFailed, "OpenCode revert %s request returned status %d", action, resp.StatusCode)
	}
	return nil
}

func commitOpenCodeRestoreRevert(endpoint openCodeEndpoint, sessionId string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/revert/commit"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, nil)
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode revert commit request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return openCodeRestoreTransportError(err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	return openCodeRestoreRevertFailureStatus(resp, "commit", http.StatusNoContent)
}

func clearOpenCodeRevert(endpoint openCodeEndpoint, sessionId string) error {
	return mutateOpenCodeRevert(endpoint, sessionId, http.MethodDelete, "/revert", "clear")
}

func commitOpenCodeRevert(endpoint openCodeEndpoint, sessionId string) error {
	return mutateOpenCodeRevert(endpoint, sessionId, http.MethodPost, "/revert/commit", "commit")
}

func mutateOpenCodeRevert(endpoint openCodeEndpoint, sessionId, method, suffix, action string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + suffix
	req, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to build OpenCode revert %s request", action)
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if err := openCodeRevertFailureStatus(resp, sessionId, action, http.StatusNoContent); err != nil {
		return err
	}
	return nil
}

func commitOpenCodeRevertIfActive(endpoint openCodeEndpoint, sessionId string) error {
	session, err := fetchOpenCodeSessionWithErrorCode(endpoint, sessionId, ErrCodeAgentSendFailed)
	if err != nil {
		return err
	}
	if session.Revert == nil {
		return nil
	}
	return commitOpenCodeRevert(endpoint, sessionId)
}

func performAgentChatUndoWithRecovery(rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId string) (AgentChatSendResult, error) {
	var uploadedIds []string
	return withAgentChatLocationRecoveryRetry(rail, db, endpoint, sessionId,
		func() (AgentChatSendResult, error) {
			uploadedIds = nil
			return performAgentChatUndo(rail, db, endpoint, sessionId, &uploadedIds)
		},
		func() error {
			if len(uploadedIds) == 0 {
				return nil
			}
			return deleteAgentChatImages(rail, db, uploadedIds)
		})
}

func performAgentChatUndo(rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId string, uploadedIds *[]string) (AgentChatSendResult, error) {
	session, err := fetchOpenCodeSessionWithErrorCode(endpoint, sessionId, ErrCodeAgentSendFailed)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	messages, err := fetchAllOpenCodeMessages(endpoint, sessionId, ErrCodeAgentSendFailed)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	target, ok := selectUndoOpenCodeUserMessage(messages, session.Revert)
	if !ok {
		return AgentChatSendResult{SessionId: sessionId}, nil
	}
	active, err := fetchOpenCodeActiveSessionsWithCode(endpoint, ErrCodeAgentSendFailed)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	if active[sessionId] {
		if _, err := interruptOpenCodeSessionWithCode(endpoint, sessionId, ErrCodeAgentSendFailed); err != nil {
			return AgentChatSendResult{}, err
		}
	}
	decoded := decodeOpenCodeFileImages(rail, target.Files)
	if len(decoded) > ticket.MaxTicketImages {
		decoded = decoded[:ticket.MaxTicketImages]
	}
	images := make([]ticket.TicketImage, 0, len(decoded))
	if len(decoded) > 0 {
		if err := uploadAgentChatUndoImages(rail, db, decoded, &images, uploadedIds); err != nil {
			return AgentChatSendResult{}, codedWrapErr(ErrCodeAgentSendFailed, err, "Failed to restore Agent Chat Image")
		}
	}
	if _, err := stageOpenCodeRevert(endpoint, sessionId, target.ID); err != nil {
		return AgentChatSendResult{}, err
	}
	return AgentChatSendResult{
		SessionId: sessionId,
		Restored: &AgentChatRestored{
			Text:   target.Text,
			Images: images,
		},
	}, nil
}

func uploadAgentChatUndoImages(rail miso.Rail, db *gorm.DB, decoded []openCodeDecodedImage, images *[]ticket.TicketImage, uploadedIds *[]string) error {
	unlock := ticket.LockImageLifecycle()
	defer unlock()
	for _, image := range decoded {
		uploaded, err := ticket.UploadImage(rail, db, ticket.UploadImageParam{
			Filename: image.filename,
			Data:     image.data,
		})
		if err != nil {
			return err
		}
		*images = append(*images, uploaded)
		if uploadedIds != nil {
			*uploadedIds = append(*uploadedIds, uploaded.RecordId)
		}
	}
	return nil
}

func performAgentChatRedo(endpoint openCodeEndpoint, sessionId string) (AgentChatSendResult, error) {
	session, err := fetchOpenCodeSessionWithErrorCode(endpoint, sessionId, ErrCodeAgentSendFailed)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	if session.Revert == nil {
		return AgentChatSendResult{SessionId: sessionId}, nil
	}
	messages, err := fetchAllOpenCodeMessages(endpoint, sessionId, ErrCodeAgentSendFailed)
	if err != nil {
		return AgentChatSendResult{}, err
	}
	target, hasTarget, boundaryFound := selectRedoOpenCodeUserMessage(messages, session.Revert.MessageID)
	if !boundaryFound {
		return AgentChatSendResult{}, codedErr(ErrCodeAgentSendFailed, "OpenCode revert boundary message %s was not found", strings.TrimSpace(session.Revert.MessageID))
	}
	if hasTarget {
		if _, err := stageOpenCodeRevert(endpoint, sessionId, target.ID); err != nil {
			return AgentChatSendResult{}, err
		}
		return AgentChatSendResult{SessionId: sessionId}, nil
	}
	if err := clearOpenCodeRevert(endpoint, sessionId); err != nil {
		return AgentChatSendResult{}, err
	}
	return AgentChatSendResult{SessionId: sessionId}, nil
}
