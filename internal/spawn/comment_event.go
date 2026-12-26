package spawn

import (
	"fmt"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

const defaultCommentEventPort = 7788

func commentEventText(ticketId string, comment ticket.Comment) string {
	text := fmt.Sprintf("Event: [User added comment to ticket %s: %s", ticketId, comment.Content)
	if len(comment.Images) > 0 {
		port := remote.ActualPort()
		if port <= 0 {
			port = defaultCommentEventPort
		}
		refs := make([]string, 0, len(comment.Images))
		for _, image := range comment.Images {
			refs = append(refs, fmt.Sprintf("%s https://127.0.0.1:%d/ticket/image?id=%s", image.Filename, port, image.RecordId))
		}
		text += " :: images: " + strings.Join(refs, ", ")
	}
	return text + "]"
}

func resolveCommentEventSessionId(rail miso.Rail, db *gorm.DB, ticketId string) (string, error) {
	agentSpawn, attached, err := ticket.FindAgentSpawn(rail, db, ticketId)
	if err != nil {
		return "", err
	}
	if attached {
		return strings.TrimSpace(agentSpawn.SessionId), nil
	}
	sessionId, err := ticket.FindRemarkAgentSession(rail, db, ticketId)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(sessionId), nil
}

func DispatchCommentEvent(rail miso.Rail, db *gorm.DB, ticketId string, comment ticket.Comment) {
	sessionId, err := resolveCommentEventSessionId(rail, db, ticketId)
	if err != nil {
		rail.Warnf("Failed to resolve Agent Attachment for ticket %s Comment Event: %v", ticketId, err)
		return
	}
	if sessionId == "" {
		return
	}
	text := commentEventText(ticketId, comment)
	messageId := agentChatMessageIdPrefix + idutil.New()
	go func(rail miso.Rail) {
		if _, err := SendAgentChatMessage(rail, db, sessionId, text, messageId, nil); err != nil {
			rail.Warnf("Failed to deliver Comment Event for ticket %s: %v", ticketId, err)
		}
	}(rail.NewCtx())
}
