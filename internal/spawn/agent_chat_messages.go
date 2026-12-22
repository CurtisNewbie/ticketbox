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

const (
	ErrCodeAgentServiceUnavailable = "AGENT_SERVICE_UNAVAILABLE"
	ErrCodeAgentSessionNotFound    = "AGENT_SESSION_NOT_FOUND"
	ErrCodeAgentChatFailed         = "AGENT_CHAT_FAILED"
)

const (
	openCodeMessageTypeUser          = "user"
	openCodeMessageTypeAssistant     = "assistant"
	openCodeMessageTypeCompaction    = "compaction"
	openCodeCompactionStatusComplete = "completed"
	openCodeCompactionTemplateOpen   = "<template>"
	openCodeCompactionTemplateClose  = "</template>"
	openCodeContentPartTypeText      = "text"
	openCodeContentPartTypeTool      = "tool"
	openCodeQuestionToolName         = "question"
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
)

type AgentChatMessage struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Text      string `json:"text"`
	CreatedAt int64  `json:"createdAt"`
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
	SessionId    string                 `json:"sessionId"`
	MaxImages    int                    `json:"maxImages"`
	Messages     []AgentChatMessage     `json:"messages"`
	NextCursor   *string                `json:"nextCursor"`
	PendingForms []AgentChatPendingForm `json:"pendingForms"`
	SettledForms []AgentChatSettledForm `json:"settledForms"`
}

type openCodeMessagePage struct {
	Data   []openCodeMessage `json:"data"`
	Cursor struct {
		Next string `json:"next"`
	} `json:"cursor"`
}

type openCodeMessage struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Time   struct {
		Created int64 `json:"created"`
	} `json:"time"`
	Text    string                `json:"text"`
	Summary string                `json:"summary"`
	Files   []json.RawMessage     `json:"files"`
	Content []openCodeContentPart `json:"content"`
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
	page, err := fetchOpenCodeMessagePage(endpoint, id, strings.TrimSpace(cursor))
	if err != nil {
		return AgentChatMessages{}, err
	}
	messages := make([]AgentChatMessage, 0, len(page.Data))
	settledForms := make([]AgentChatSettledForm, 0)
	for i := len(page.Data) - 1; i >= 0; i-- {
		if message, forms, ok := openCodeMessageView(page.Data[i]); ok {
			messages = append(messages, message)
			settledForms = append(settledForms, forms...)
		}
	}
	var nextCursor *string
	if page.Cursor.Next != "" {
		value := page.Cursor.Next
		nextCursor = &value
	}
	pendingForms, err := fetchAgentChatPendingForms(endpoint, id)
	if err != nil {
		return AgentChatMessages{}, err
	}
	return AgentChatMessages{
		SessionId:    id,
		MaxImages:    ticket.MaxTicketImages,
		Messages:     messages,
		NextCursor:   nextCursor,
		PendingForms: pendingForms,
		SettledForms: settledForms,
	}, nil
}

func fetchOpenCodeMessagePage(endpoint openCodeEndpoint, sessionId, cursor string) (openCodeMessagePage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/message"
	if cursor != "" {
		target += "?" + url.Values{"cursor": {cursor}}.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return openCodeMessagePage{}, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode message request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return openCodeMessagePage{}, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return openCodeMessagePage{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode == http.StatusNotFound {
		return openCodeMessagePage{}, codedErr(ErrCodeAgentSessionNotFound, "OpenCode session %s not found", sessionId)
	}
	if resp.StatusCode != http.StatusOK {
		return openCodeMessagePage{}, codedErr(ErrCodeAgentChatFailed, "OpenCode message request returned status %d", resp.StatusCode)
	}
	var page openCodeMessagePage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return openCodeMessagePage{}, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode message response")
	}
	return page, nil
}

func openCodeMessageView(message openCodeMessage) (AgentChatMessage, []AgentChatSettledForm, bool) {
	switch message.Type {
	case openCodeMessageTypeUser:
		text := message.Text
		if len(message.Files) > 0 && text == "" {
			text = agentChatImagesSentPlaceholder
		}
		return AgentChatMessage{ID: message.ID, Role: agentChatRoleUser, Text: text, CreatedAt: message.Time.Created}, nil, true
	case openCodeMessageTypeAssistant:
		parts := make([]string, 0, len(message.Content))
		settledForms := make([]AgentChatSettledForm, 0)
		for _, part := range message.Content {
			if part.Type == openCodeContentPartTypeText && strings.TrimSpace(part.Text) != "" {
				parts = append(parts, part.Text)
				continue
			}
			if form, ok := openCodeQuestionSettledForm(message.ID, part); ok {
				settledForms = append(settledForms, form)
			}
		}
		if len(parts) == 0 && len(settledForms) == 0 {
			return AgentChatMessage{}, nil, false
		}
		return AgentChatMessage{ID: message.ID, Role: agentChatRoleAssistant, Text: strings.Join(parts, "\n\n"), CreatedAt: message.Time.Created}, settledForms, true
	case openCodeMessageTypeCompaction:
		summary := openCodeCompactionSummaryText(message.Summary)
		if message.Status != openCodeCompactionStatusComplete || summary == "" {
			return AgentChatMessage{}, nil, false
		}
		return AgentChatMessage{ID: message.ID, Role: agentChatRoleCompaction, Text: summary, CreatedAt: message.Time.Created}, nil, true
	default:
		return AgentChatMessage{}, nil, false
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
