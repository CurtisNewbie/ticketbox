package spawn

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const ErrCodeAgentChatImageNotFound = "AGENT_CHAT_IMAGE_NOT_FOUND"

type AgentChatImageParam struct {
	SessionId string
	MessageId string
	Index     string
	Queued    string
}

type AgentChatImageDownload struct {
	Filename    string
	ContentType string
	Data        []byte
}

func GetAgentChatImage(rail miso.Rail, db *gorm.DB, p AgentChatImageParam) (AgentChatImageDownload, error) {
	sessionId := strings.TrimSpace(p.SessionId)
	if sessionId == "" {
		return AgentChatImageDownload{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	messageId := strings.TrimSpace(p.MessageId)
	if messageId == "" {
		return AgentChatImageDownload{}, codedErr(ErrCodeValidationFailed, "Message id is required")
	}
	index, err := parseAgentChatImageIndex(p.Index)
	if err != nil {
		return AgentChatImageDownload{}, err
	}
	queued, err := parseAgentChatImageQueued(p.Queued)
	if err != nil {
		return AgentChatImageDownload{}, err
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, sessionId)
	if err != nil {
		return AgentChatImageDownload{}, err
	}
	if !observed {
		return AgentChatImageDownload{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", sessionId)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatImageDownload{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	var images []openCodeDecodedImage
	if queued {
		items, err := fetchOpenCodeInbox(endpoint, sessionId)
		if err != nil {
			return AgentChatImageDownload{}, err
		}
		for _, item := range items {
			if strings.TrimSpace(item.ID) == messageId && item.Type == openCodeMessageTypeUser {
				images = decodeOpenCodeFileImages(rail, item.Payload.Files)
				break
			}
		}
	} else {
		message, err := fetchOpenCodeMessage(endpoint, sessionId, messageId)
		if err != nil {
			return AgentChatImageDownload{}, err
		}
		switch message.Type {
		case openCodeMessageTypeUser:
			images = decodeOpenCodeFileImages(rail, message.Files)
		case openCodeMessageTypeAssistant:
			content := extractOpenCodeAssistantContent(rail, message, newAgentChatWorkspace(endpoint, sessionId))
			images = content.images
		}
	}
	if index < len(images) && index < ticket.MaxTicketImages {
		image := images[index]
		return AgentChatImageDownload{
			Filename:    image.filename,
			ContentType: image.contentType,
			Data:        image.data,
		}, nil
	}
	return AgentChatImageDownload{}, errs.NewErrfCode(ErrCodeAgentChatImageNotFound, "Agent Chat Image %s[%d] not found", messageId, index)
}

func fetchOpenCodeMessage(endpoint openCodeEndpoint, sessionId, messageId string) (openCodeMessage, error) {
	var response struct {
		Data openCodeMessage `json:"data"`
	}
	err := openCodeGetJSON(endpoint, openCodeGetSpec{
		path:      "/api/session/" + url.PathEscape(sessionId) + "/message/" + url.PathEscape(messageId),
		name:      "message",
		errorCode: ErrCodeAgentChatFailed,
		notFound: func(resp *http.Response) error {
			payload := readOpenCodeErrorResponse(resp)
			if payload.Tag == openCodeErrorTagMessageNotFound {
				return errs.NewErrfCode(ErrCodeAgentChatImageNotFound, "Agent Chat Image %s not found", messageId)
			}
			return openCodeNotFoundFailure(payload, sessionId)
		},
	}, &response)
	if err != nil {
		return openCodeMessage{}, err
	}
	return response.Data, nil
}

func parseAgentChatImageIndex(raw string) (int, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, codedErr(ErrCodeValidationFailed, "Image index must be a non-negative integer")
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return 0, codedErr(ErrCodeValidationFailed, "Image index must be a non-negative integer")
		}
	}
	index, err := strconv.Atoi(value)
	if err != nil {
		return 0, codedErr(ErrCodeValidationFailed, "Image index must be a non-negative integer")
	}
	return index, nil
}

func parseAgentChatImageQueued(raw string) (bool, error) {
	switch strings.TrimSpace(raw) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, codedErr(ErrCodeValidationFailed, "Queued must be true or false")
	}
}
