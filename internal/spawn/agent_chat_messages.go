package spawn

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	openCodeErrorTagCommandNotFound     = "CommandNotFoundError"
	openCodeErrorTagLocationNotFound    = "LocationNotFoundError"
	openCodeErrorTagMessageNotFound     = "MessageNotFoundError"
	openCodeErrorMessageStepInterrupted = "Step interrupted"
)

const (
	ErrCodeAgentServiceUnavailable      = "AGENT_SERVICE_UNAVAILABLE"
	ErrCodeAgentSessionNotFound         = "AGENT_SESSION_NOT_FOUND"
	ErrCodeAgentSessionLocationNotFound = "AGENT_SESSION_LOCATION_NOT_FOUND"
	ErrCodeAgentChatFailed              = "AGENT_CHAT_FAILED"
)

type openCodeLocation struct {
	Directory string `json:"directory"`
}

type openCodeErrorResponse struct {
	Tag      string           `json:"_tag"`
	Location openCodeLocation `json:"location"`
}

func readOpenCodeErrorResponse(resp *http.Response) openCodeErrorResponse {
	var payload openCodeErrorResponse
	_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&payload)
	return payload
}

func openCodeNotFoundFailure(payload openCodeErrorResponse, sessionId string) error {
	if payload.Tag == openCodeErrorTagLocationNotFound {
		directory := strings.TrimSpace(payload.Location.Directory)
		if directory != "" {
			return codedErr(ErrCodeAgentSessionLocationNotFound, "OpenCode session location %s not found", directory)
		}
		return codedErr(ErrCodeAgentSessionLocationNotFound, "OpenCode session location not found")
	}
	return codedErr(ErrCodeAgentSessionNotFound, "OpenCode session %s not found", sessionId)
}

func openCodeResponseNotFoundFailure(resp *http.Response, sessionId string) error {
	return openCodeNotFoundFailure(readOpenCodeErrorResponse(resp), sessionId)
}

const (
	openCodeMessageTypeUser          = "user"
	openCodeMessageTypeAssistant     = "assistant"
	openCodeMessageTypeCompaction    = "compaction"
	openCodeMessageTypeShell         = "shell"
	openCodeMessageTypeSynthetic     = "synthetic"
	openCodeMessageTypeIdle          = "idle"
	openCodeCompactionStatusComplete = "completed"
	openCodeCompactionTemplateOpen   = "<template>"
	openCodeCompactionTemplateClose  = "</template>"
	openCodeContentPartTypeText      = "text"
	openCodeContentPartTypeTool      = "tool"
	openCodeContentPartTypeFile      = "file"
	openCodeContentPartTypeReasoning = "reasoning"
	openCodeQuestionToolName         = "question"
	openCodeMessageStatusPending     = "pending"
	openCodeMessageStatusQueued      = "queued"
	openCodeToolStatusPending        = "pending"
	openCodeToolStatusRunning        = "running"
	openCodeToolStatusCompleted      = "completed"
	openCodeToolStatusError          = "error"
	openCodeQuestionStatusComplete   = "completed"
	openCodeQuestionStatusError      = "error"
	openCodeQuestionErrorAborted     = "aborted"
	agentChatSettledStatusAnswered   = "answered"
	agentChatSettledStatusDismissed  = "dismissed"
	agentChatSettledLabelAnswered    = "Answered"
	agentChatSettledLabelDismissed   = "Dismissed"
	agentChatRoleUser                = "user"
	agentChatRoleAssistant           = "assistant"
	agentChatRoleCompaction          = "compaction"
	agentChatImagesSentPlaceholder   = "Images sent"
	agentChatPartTypeText            = "text"
	agentChatPartTypeTool            = "tool"
	agentChatToolStatusRunning       = "running"
	agentChatToolStatusCompleted     = "completed"
	agentChatToolStatusFailed        = "failed"
	agentChatToolLabelRunning        = "Running"
	agentChatToolLabelCompleted      = "Completed"
	agentChatToolLabelFailed         = "Failed"
)

type AgentChatImage struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
}

type AgentChatPart struct {
	Type        string         `json:"type"`
	Text        string         `json:"text"`
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	StatusLabel string         `json:"statusLabel"`
	Input       map[string]any `json:"input"`
	Output      string         `json:"output"`
	Error       string         `json:"error"`
	Truncated   bool           `json:"truncated"`
	CreatedAt   int64          `json:"createdAt"`
}

func (p AgentChatPart) MarshalJSON() ([]byte, error) {
	if p.Type == agentChatPartTypeText {
		return json.Marshal(struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{Type: p.Type, Text: p.Text})
	}
	input := p.Input
	if input == nil {
		input = map[string]any{}
	}
	return json.Marshal(struct {
		Type        string         `json:"type"`
		ID          string         `json:"id"`
		Name        string         `json:"name"`
		Status      string         `json:"status"`
		StatusLabel string         `json:"statusLabel"`
		Input       map[string]any `json:"input"`
		Output      string         `json:"output"`
		Error       string         `json:"error"`
		Truncated   bool           `json:"truncated"`
		CreatedAt   int64          `json:"createdAt"`
	}{
		Type:        p.Type,
		ID:          p.ID,
		Name:        p.Name,
		Status:      p.Status,
		StatusLabel: p.StatusLabel,
		Input:       input,
		Output:      p.Output,
		Error:       p.Error,
		Truncated:   p.Truncated,
		CreatedAt:   p.CreatedAt,
	})
}

type AgentChatMessage struct {
	ID         string               `json:"id"`
	Role       string               `json:"role"`
	Text       string               `json:"text"`
	CreatedAt  int64                `json:"createdAt"`
	Images     []AgentChatImage     `json:"images"`
	LocalFiles []AgentChatLocalFile `json:"localFiles"`
	Parts      []AgentChatPart      `json:"parts,omitempty"`
	Error      string               `json:"error,omitempty"`
}

func (m AgentChatMessage) MarshalJSON() ([]byte, error) {
	type agentChatMessageAlias struct {
		ID         string               `json:"id"`
		Role       string               `json:"role"`
		Text       string               `json:"text"`
		CreatedAt  int64                `json:"createdAt"`
		Images     []AgentChatImage     `json:"images"`
		LocalFiles []AgentChatLocalFile `json:"localFiles"`
		Parts      *[]AgentChatPart     `json:"parts,omitempty"`
		Error      string               `json:"error,omitempty"`
	}
	images := m.Images
	if images == nil {
		images = []AgentChatImage{}
	}
	localFiles := m.LocalFiles
	if localFiles == nil {
		localFiles = []AgentChatLocalFile{}
	}
	out := agentChatMessageAlias{
		ID:         m.ID,
		Role:       m.Role,
		Text:       m.Text,
		CreatedAt:  m.CreatedAt,
		Images:     images,
		LocalFiles: localFiles,
		Error:      m.Error,
	}
	if m.Role == agentChatRoleAssistant {
		parts := m.Parts
		if parts == nil {
			parts = []AgentChatPart{}
		}
		out.Parts = &parts
	}
	return json.Marshal(out)
}

type AgentChatPendingForm struct {
	ID        string           `json:"id"`
	SessionId string           `json:"sessionId"`
	Title     string           `json:"title"`
	Metadata  map[string]any   `json:"metadata"`
	Fields    []map[string]any `json:"fields"`
}

type AgentChatSettledQuestion struct {
	Title   string   `json:"title"`
	Prompt  string   `json:"prompt"`
	Answers []string `json:"answers"`
}

type AgentChatSettledForm struct {
	ID          string                     `json:"id"`
	MessageId   string                     `json:"messageId"`
	CreatedAt   int64                      `json:"createdAt"`
	Status      string                     `json:"status"`
	StatusLabel string                     `json:"statusLabel"`
	Questions   []AgentChatSettledQuestion `json:"questions"`
}

type AgentChatMessages struct {
	SessionId          string                       `json:"sessionId"`
	Interrupted        bool                         `json:"interrupted"`
	MaxImages          int                          `json:"maxImages"`
	Messages           []AgentChatMessage           `json:"messages"`
	QueuedMessages     []AgentChatMessage           `json:"queuedMessages"`
	NextCursor         *string                      `json:"nextCursor"`
	PendingForms       []AgentChatPendingForm       `json:"pendingForms"`
	PendingPermissions []AgentChatPendingPermission `json:"pendingPermissions"`
	SettledForms       []AgentChatSettledForm       `json:"settledForms"`
	Revert             *AgentChatRevert             `json:"revert"`
}

type openCodeMessagePage struct {
	Data   []openCodeMessage `json:"data"`
	Cursor struct {
		Previous string `json:"previous"`
		Next     string `json:"next"`
	} `json:"cursor"`
}

type openCodeInboxItem struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Time struct {
		Created int64 `json:"created"`
	} `json:"time"`
	Payload struct {
		Text  string            `json:"text"`
		Files []json.RawMessage `json:"files"`
	} `json:"payload"`
}

type openCodeMessage struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	Finish  string `json:"finish"`
	Outcome string `json:"outcome"`
	Time    struct {
		Created int64 `json:"created"`
	} `json:"time"`
	Text    string                `json:"text"`
	Summary string                `json:"summary"`
	Files   []json.RawMessage     `json:"files"`
	Content []openCodeContentPart `json:"content"`
	Error   json.RawMessage       `json:"error"`
}

type openCodeMessageError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func openCodeMessageErrorText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return strings.TrimSpace(text)
	}
	var failure openCodeMessageError
	if err := json.Unmarshal(raw, &failure); err != nil {
		return ""
	}
	if message := strings.TrimSpace(failure.Message); message != "" {
		return message
	}
	return strings.TrimSpace(failure.Type)
}

type openCodeContentPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
	ID   string `json:"id"`
	Name string `json:"name"`
	Time struct {
		Created int64 `json:"created"`
	} `json:"time"`
	State json.RawMessage `json:"state"`
}

type openCodeQuestionToolState struct {
	Status   string          `json:"status"`
	Input    json.RawMessage `json:"input"`
	Metadata json.RawMessage `json:"metadata"`
	Error    json.RawMessage `json:"error"`
}

type openCodeToolError struct {
	Message string `json:"message"`
}

type openCodeQuestionToolError struct {
	Type string `json:"type"`
}

type openCodeQuestionToolInput struct {
	Questions []struct {
		Header   string `json:"header"`
		Question string `json:"question"`
	} `json:"questions"`
}

type openCodeQuestionToolMetadata struct {
	Answers [][]string `json:"answers"`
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
	trimmedCursor := strings.TrimSpace(cursor)
	return withAgentChatLocationRecovery(rail, db, endpoint, id, func() (AgentChatMessages, error) {
		var inboxItems []openCodeInboxItem
		if trimmedCursor == "" {
			items, err := fetchOpenCodeInbox(endpoint, id)
			if err != nil {
				if isAgentChatLocationNotFoundFailure(err) {
					return AgentChatMessages{}, err
				}
				rail.Warnf("Failed to read OpenCode inbox for session %s: %v", id, err)
			} else {
				inboxItems = items
			}
		}
		page, err := fetchOpenCodeMessagePage(endpoint, id, trimmedCursor)
		if err != nil {
			return AgentChatMessages{}, err
		}
		commands, err := ticket.ListAgentChatCommandMessages(rail, db, id)
		if err != nil {
			return AgentChatMessages{}, err
		}
		next := page.Cursor.Next
		workspace := newAgentChatWorkspace(endpoint, id)
		messages, settledForms, err := mergeAgentChatCommandMessages(rail, endpoint, id, trimmedCursor, page, commands, workspace)
		if err != nil {
			return AgentChatMessages{}, err
		}
		queuedMessages := mapOpenCodeQueuedMessages(rail, inboxItems, messages, id)
		var nextCursor *string
		if next != "" {
			value := next
			nextCursor = &value
		}
		tree, err := fetchAgentChatSessionTree(endpoint, id)
		if err != nil {
			return AgentChatMessages{}, err
		}
		pendingForms, err := fetchAgentChatPendingForms(endpoint, tree)
		if err != nil {
			return AgentChatMessages{}, err
		}
		pendingPermissions, err := fetchAgentChatPendingPermissionsForTree(endpoint, tree)
		if err != nil {
			return AgentChatMessages{}, err
		}
		return AgentChatMessages{
			SessionId:          id,
			Interrupted:        tree.rootOutcome == sessionOutcomeInterrupted,
			MaxImages:          ticket.MaxTicketImages,
			Messages:           messages,
			QueuedMessages:     queuedMessages,
			NextCursor:         nextCursor,
			PendingForms:       pendingForms,
			PendingPermissions: pendingPermissions,
			SettledForms:       settledForms,
			Revert:             normalizeAgentChatRevert(tree.rootRevert),
		}, nil
	})
}

type openCodeGetSpec struct {
	path      string
	name      string
	errorCode string
	notFound  func(*http.Response) error
	decodeErr func(error) error
}

func openCodeGetJSON(endpoint openCodeEndpoint, spec openCodeGetSpec, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + spec.path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return codedWrapErr(spec.errorCode, err, "Failed to build OpenCode %s request", spec.name)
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
		return spec.notFound(resp)
	}
	if resp.StatusCode != http.StatusOK {
		return codedErr(spec.errorCode, "OpenCode %s request returned status %d", spec.name, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		if spec.decodeErr != nil {
			return spec.decodeErr(err)
		}
		return codedWrapErr(spec.errorCode, err, "Failed to decode OpenCode %s response", spec.name)
	}
	return nil
}

func fetchOpenCodeInbox(endpoint openCodeEndpoint, sessionId string) ([]openCodeInboxItem, error) {
	var response struct {
		Data []openCodeInboxItem `json:"data"`
	}
	err := openCodeGetJSON(endpoint, openCodeGetSpec{
		path:      "/api/session/" + url.PathEscape(sessionId) + "/inbox",
		name:      "inbox",
		errorCode: ErrCodeAgentServiceUnavailable,
		notFound: func(resp *http.Response) error {
			return openCodeResponseNotFoundFailure(resp, sessionId)
		},
		decodeErr: func(_ error) error {
			return codedErr(ErrCodeAgentServiceUnavailable, "Failed to decode OpenCode inbox response")
		},
	}, &response)
	if err != nil {
		return nil, err
	}
	return response.Data, nil
}

func mapOpenCodeQueuedMessages(rail miso.Rail, items []openCodeInboxItem, messages []AgentChatMessage, sessionId string) []AgentChatMessage {
	delivered := make(map[string]bool, len(messages))
	for _, message := range messages {
		delivered[message.ID] = true
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Time.Created < items[j].Time.Created
	})
	queued := make([]AgentChatMessage, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if item.Type != openCodeMessageTypeUser || item.ID == "" || seen[item.ID] || delivered[item.ID] {
			continue
		}
		seen[item.ID] = true
		queued = append(queued, AgentChatMessage{
			ID:        item.ID,
			Role:      agentChatRoleUser,
			Text:      openCodeUserMessageText(item.Payload.Text, item.Payload.Files),
			CreatedAt: item.Time.Created,
			Images:    openCodeMessageImages(rail, sessionId, item.ID, "", true, item.Payload.Files),
		})
	}
	return queued
}

func fetchOpenCodeMessagePage(endpoint openCodeEndpoint, sessionId, cursor string) (openCodeMessagePage, error) {
	return fetchOpenCodeMessagePageWithErrorCode(endpoint, sessionId, cursor, ErrCodeAgentChatFailed)
}

func fetchOpenCodeMessagePageWithErrorCode(endpoint openCodeEndpoint, sessionId, cursor, errorCode string) (openCodeMessagePage, error) {
	target := "/api/session/" + url.PathEscape(sessionId) + "/message"
	if cursor != "" {
		target += "?" + url.Values{"cursor": {cursor}}.Encode()
	}
	var page openCodeMessagePage
	err := openCodeGetJSON(endpoint, openCodeGetSpec{
		path:      target,
		name:      "message",
		errorCode: errorCode,
		notFound: func(resp *http.Response) error {
			return openCodeResponseNotFoundFailure(resp, sessionId)
		},
	}, &page)
	if err != nil {
		return openCodeMessagePage{}, err
	}
	return page, nil
}

func openCodeMessageExists(endpoint openCodeEndpoint, sessionId, messageId string) (bool, error) {
	exists := true
	err := openCodeGetJSON(endpoint, openCodeGetSpec{
		path:      "/api/session/" + url.PathEscape(sessionId) + "/message/" + url.PathEscape(messageId),
		name:      "message",
		errorCode: ErrCodeAgentChatFailed,
		notFound: func(resp *http.Response) error {
			payload := readOpenCodeErrorResponse(resp)
			if payload.Tag == openCodeErrorTagMessageNotFound {
				exists = false
				return nil
			}
			return openCodeNotFoundFailure(payload, sessionId)
		},
	}, nil)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func fetchOpenCodeMessagePageChain(endpoint openCodeEndpoint, sessionId, requestedCursor string, requestedPage openCodeMessagePage) ([]openCodeMessagePage, int, error) {
	pages := make([]openCodeMessagePage, 0)
	seen := make(map[string]bool)
	requestedIndex := -1
	cursor := ""
	for {
		if seen[cursor] {
			return nil, -1, codedErr(ErrCodeAgentChatFailed, "OpenCode message page chain for session %s loops at cursor %q", sessionId, cursor)
		}
		seen[cursor] = true
		var page openCodeMessagePage
		if cursor == requestedCursor {
			page = requestedPage
			requestedIndex = len(pages)
		} else {
			fetched, err := fetchOpenCodeMessagePage(endpoint, sessionId, cursor)
			if err != nil {
				return nil, -1, err
			}
			page = fetched
		}
		pages = append(pages, page)
		next := strings.TrimSpace(page.Cursor.Next)
		if next == "" {
			break
		}
		cursor = next
	}
	if requestedIndex < 0 {
		return nil, -1, codedErr(ErrCodeAgentChatFailed, "OpenCode message cursor %q was not found in session %s", requestedCursor, sessionId)
	}
	return pages, requestedIndex, nil
}

func openCodeUserMessageText(text string, files []json.RawMessage) string {
	if len(files) > 0 && text == "" {
		return agentChatImagesSentPlaceholder
	}
	return text
}

type openCodeDecodedImage struct {
	filename    string
	contentType string
	data        []byte
}

func decodeOpenCodeFileImages(rail miso.Rail, files []json.RawMessage) []openCodeDecodedImage {
	return decodeOpenCodeFileImagesWithLimit(rail, files, 0)
}

func decodeOpenCodeFileImagesWithLimit(rail miso.Rail, files []json.RawMessage, maxSize int) []openCodeDecodedImage {
	var images []openCodeDecodedImage
	for _, raw := range files {
		var file struct {
			URI      string `json:"uri"`
			Data     string `json:"data"`
			Mime     string `json:"mime"`
			Name     string `json:"name"`
			Filename string `json:"filename"`
		}
		if err := json.Unmarshal(raw, &file); err != nil {
			rail.Warnf("Failed to decode OpenCode file attachment: %v", err)
			continue
		}
		declaredType, encoded, ok := openCodeFileImageEncoding(file.URI, file.Data, file.Mime)
		if !ok {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			rail.Warnf("Failed to decode OpenCode %s image base64: %v", declaredType, err)
			continue
		}
		if maxSize > 0 && len(data) > maxSize {
			continue
		}
		contentType := http.DetectContentType(data)
		if !ticket.IsAllowedImageType(contentType) {
			continue
		}
		fileName := file.Name
		if strings.TrimSpace(fileName) == "" {
			fileName = file.Filename
		}
		images = append(images, openCodeDecodedImage{
			filename:    ticket.SanitizeImageFilename(fileName, contentType),
			contentType: contentType,
			data:        data,
		})
	}
	return images
}

func openCodeFileImageEncoding(uri, data, mime string) (string, string, bool) {
	contentType := ""
	encoded := ""
	if strings.HasPrefix(uri, "data:") {
		rest := strings.TrimPrefix(uri, "data:")
		comma := strings.IndexByte(rest, ',')
		if comma < 0 {
			return "", "", false
		}
		meta := rest[:comma]
		if !strings.HasSuffix(meta, ";base64") {
			return "", "", false
		}
		contentType = meta[:len(meta)-len(";base64")]
		encoded = rest[comma+1:]
	} else if data != "" && mime != "" {
		contentType = mime
		encoded = data
	} else {
		return "", "", false
	}
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	if !ticket.IsAllowedImageType(contentType) {
		return "", "", false
	}
	return contentType, encoded, true
}

func agentChatImageUrl(sessionId, messageId string, index int, cursor string, queued bool) string {
	values := url.Values{}
	values.Set("sessionId", sessionId)
	values.Set("messageId", messageId)
	values.Set("index", strconv.Itoa(index))
	if trimmed := strings.TrimSpace(cursor); trimmed != "" {
		values.Set("cursor", trimmed)
	}
	if queued {
		values.Set("queued", "true")
	}
	return "/ticket/agent-chats/image?" + values.Encode()
}

func openCodeDecodedImagesMetadata(sessionId, messageId, cursor string, queued bool, decoded []openCodeDecodedImage) []AgentChatImage {
	if len(decoded) > ticket.MaxTicketImages {
		decoded = decoded[:ticket.MaxTicketImages]
	}
	if len(decoded) == 0 {
		return nil
	}
	images := make([]AgentChatImage, 0, len(decoded))
	for index, img := range decoded {
		images = append(images, AgentChatImage{
			ID:          messageId + ":" + strconv.Itoa(index),
			Filename:    img.filename,
			ContentType: img.contentType,
			Size:        int64(len(img.data)),
			Url:         agentChatImageUrl(sessionId, messageId, index, cursor, queued),
		})
	}
	return images
}

func openCodeMessageImages(rail miso.Rail, sessionId, messageId, cursor string, queued bool, files []json.RawMessage) []AgentChatImage {
	return openCodeDecodedImagesMetadata(sessionId, messageId, cursor, queued, decodeOpenCodeFileImages(rail, files))
}

func openCodeMessageView(rail miso.Rail, message openCodeMessage, sessionId, cursor string, workspace *agentChatWorkspace) (AgentChatMessage, []AgentChatSettledForm, bool) {
	switch message.Type {
	case openCodeMessageTypeUser:
		text := openCodeUserMessageText(message.Text, message.Files)
		return AgentChatMessage{
			ID:        message.ID,
			Role:      agentChatRoleUser,
			Text:      text,
			CreatedAt: message.Time.Created,
			Images:    openCodeMessageImages(rail, sessionId, message.ID, cursor, false, message.Files),
		}, nil, true
	case openCodeMessageTypeAssistant:
		content := extractOpenCodeAssistantContent(rail, message, workspace, openCodeAssistantContentOptions{includeLocalFiles: true})
		messageError := openCodeMessageErrorText(message.Error)
		if messageError == openCodeErrorMessageStepInterrupted {
			messageError = ""
		}
		if messageError == "" && len(content.textParts) == 0 && len(content.settledForms) == 0 && !content.hasToolPart && len(content.images) == 0 {
			return AgentChatMessage{}, nil, false
		}
		var parts []AgentChatPart
		if len(content.chatParts) > 0 {
			parts = content.chatParts
		}
		return AgentChatMessage{
			ID:         message.ID,
			Role:       agentChatRoleAssistant,
			Text:       strings.Join(content.textParts, "\n\n"),
			CreatedAt:  message.Time.Created,
			Images:     openCodeDecodedImagesMetadata(sessionId, message.ID, cursor, false, content.images),
			LocalFiles: openCodeLocalFilesMetadata(sessionId, message.ID, content.localFiles),
			Parts:      parts,
			Error:      messageError,
		}, content.settledForms, true
	case openCodeMessageTypeCompaction:
		summary, ok := openCodeCompactionMessageText(message)
		if !ok {
			return AgentChatMessage{}, nil, false
		}
		return AgentChatMessage{ID: message.ID, Role: agentChatRoleCompaction, Text: summary, CreatedAt: message.Time.Created}, nil, true
	default:
		return AgentChatMessage{}, nil, false
	}
}

func openCodeToolPart(part openCodeContentPart) (AgentChatPart, bool) {
	if part.Type != openCodeContentPartTypeTool || part.Name == openCodeQuestionToolName {
		return AgentChatPart{}, false
	}
	id := part.ID
	name := part.Name
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" {
		return AgentChatPart{}, false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(part.State, &fields); err != nil {
		fields = map[string]json.RawMessage{}
	}
	status := normalizeOpenCodeToolStatus(openCodeToolStatusText(fields["status"]))
	return AgentChatPart{
		Type:        agentChatPartTypeTool,
		ID:          id,
		Name:        name,
		Status:      status,
		StatusLabel: agentChatToolStatusLabel(status),
		Input:       openCodeToolInput(fields["input"]),
		Output:      openCodeToolOutput(fields["content"]),
		Error:       openCodeToolErrorText(fields["error"]),
		Truncated:   openCodeToolTruncated(fields["metadata"]),
		CreatedAt:   part.Time.Created,
	}, true
}

func agentChatToolStatusLabel(status string) string {
	switch status {
	case agentChatToolStatusRunning:
		return agentChatToolLabelRunning
	case agentChatToolStatusCompleted:
		return agentChatToolLabelCompleted
	case agentChatToolStatusFailed:
		return agentChatToolLabelFailed
	default:
		return agentChatToolLabelRunning
	}
}

func openCodeToolStatusText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var status string
	if err := json.Unmarshal(raw, &status); err != nil {
		return ""
	}
	return status
}

func openCodeToolTruncated(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var metadata map[string]json.RawMessage
	if err := json.Unmarshal(raw, &metadata); err != nil {
		return false
	}
	var flag bool
	if err := json.Unmarshal(metadata["truncated"], &flag); err != nil {
		return false
	}
	return flag
}

func openCodeToolErrorText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var toolErr openCodeToolError
	if err := json.Unmarshal(raw, &toolErr); err != nil {
		return ""
	}
	return toolErr.Message
}

func openCodeToolOutput(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		return ""
	}
	texts := make([]string, 0, len(content))
	for _, entry := range content {
		if entry.Type == openCodeContentPartTypeText {
			texts = append(texts, entry.Text)
		}
	}
	return strings.Join(texts, "\n\n")
}

func openCodeToolInput(raw json.RawMessage) map[string]any {
	input := map[string]any{}
	if len(raw) == 0 {
		return input
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return input
	}
	return parsed
}

func normalizeOpenCodeToolStatus(status string) string {
	switch status {
	case openCodeToolStatusPending, openCodeToolStatusRunning:
		return agentChatToolStatusRunning
	case openCodeToolStatusCompleted:
		return agentChatToolStatusCompleted
	case openCodeToolStatusError:
		return agentChatToolStatusFailed
	default:
		return agentChatToolStatusRunning
	}
}

func openCodeCompactionSummaryText(summary string) string {
	text := strings.TrimSpace(summary)
	if len(text) >= len(openCodeCompactionTemplateOpen) && strings.EqualFold(text[:len(openCodeCompactionTemplateOpen)], openCodeCompactionTemplateOpen) {
		text = strings.TrimSpace(text[len(openCodeCompactionTemplateOpen):])
	}
	if len(text) >= len(openCodeCompactionTemplateClose) && strings.EqualFold(text[len(text)-len(openCodeCompactionTemplateClose):], openCodeCompactionTemplateClose) {
		text = strings.TrimSpace(text[:len(text)-len(openCodeCompactionTemplateClose)])
	}
	return text
}

func openCodeCompactionMessageText(message openCodeMessage) (string, bool) {
	if message.Type != openCodeMessageTypeCompaction || message.Status != openCodeCompactionStatusComplete {
		return "", false
	}
	summary := openCodeCompactionSummaryText(message.Summary)
	if summary == "" {
		return "", false
	}
	return summary, true
}

func openCodeQuestionSettledForm(messageID string, part openCodeContentPart) (AgentChatSettledForm, bool) {
	if part.Type != openCodeContentPartTypeTool || part.Name != openCodeQuestionToolName || part.ID == "" || messageID == "" {
		return AgentChatSettledForm{}, false
	}
	var state openCodeQuestionToolState
	if err := json.Unmarshal(part.State, &state); err != nil {
		return AgentChatSettledForm{}, false
	}
	status := ""
	statusLabel := ""
	switch state.Status {
	case openCodeQuestionStatusComplete:
		status = agentChatSettledStatusAnswered
		statusLabel = agentChatSettledLabelAnswered
	case openCodeQuestionStatusError:
		var toolErr openCodeQuestionToolError
		if err := json.Unmarshal(state.Error, &toolErr); err != nil || toolErr.Type != openCodeQuestionErrorAborted {
			return AgentChatSettledForm{}, false
		}
		status = agentChatSettledStatusDismissed
		statusLabel = agentChatSettledLabelDismissed
	default:
		return AgentChatSettledForm{}, false
	}
	var input openCodeQuestionToolInput
	if err := json.Unmarshal(state.Input, &input); err != nil || len(input.Questions) == 0 {
		return AgentChatSettledForm{}, false
	}
	var metadata openCodeQuestionToolMetadata
	if status == agentChatSettledStatusAnswered && len(state.Metadata) > 0 {
		if err := json.Unmarshal(state.Metadata, &metadata); err != nil {
			return AgentChatSettledForm{}, false
		}
	}
	questions := make([]AgentChatSettledQuestion, 0, len(input.Questions))
	for i, question := range input.Questions {
		answers := make([]string, 0)
		if i < len(metadata.Answers) && metadata.Answers[i] != nil {
			answers = append(answers, metadata.Answers[i]...)
		}
		questions = append(questions, AgentChatSettledQuestion{
			Title:   question.Header,
			Prompt:  question.Question,
			Answers: answers,
		})
	}
	return AgentChatSettledForm{
		ID:          part.ID,
		MessageId:   messageID,
		CreatedAt:   part.Time.Created,
		Status:      status,
		StatusLabel: statusLabel,
		Questions:   questions,
	}, true
}
