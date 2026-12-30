package spawn

import (
	"net/http"
	"net/url"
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
	index, err := parseAgentChatNonNegativeIndex(p.Index, "Image")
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
		message, err := fetchOpenCodeMessage(endpoint, sessionId, messageId, ErrCodeAgentChatImageNotFound, "Agent Chat Image %s not found")
		if err != nil {
			return AgentChatImageDownload{}, err
		}
		switch message.Type {
		case openCodeMessageTypeUser:
			images = decodeOpenCodeFileImages(rail, message.Files)
		case openCodeMessageTypeAssistant:
			content := extractOpenCodeAssistantContent(rail, message, newAgentChatWorkspace(endpoint, sessionId), openCodeAssistantContentOptions{})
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

func fetchOpenCodeMessage(endpoint openCodeEndpoint, sessionId, messageId, notFoundCode, notFoundMessage string) (openCodeMessage, error) {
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
				return errs.NewErrfCode(notFoundCode, notFoundMessage, messageId)
			}
			return openCodeNotFoundFailure(payload, sessionId)
		},
	}, &response)
	if err != nil {
		return openCodeMessage{}, err
	}
	return response.Data, nil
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
