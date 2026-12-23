package ticket

import (
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

const TableAgentChatCommandMessage = "agent_chat_command_message"

type AgentChatCommandMessage struct {
	RecordId       string    `json:"-" gorm:"primaryKey;size:27"`
	SessionId      string    `json:"sessionId" gorm:"not null;index"`
	Text           string    `json:"text" gorm:"not null"`
	AfterMessageId string    `json:"afterMessageId" gorm:"not null;default:''"`
	CreatedAt      atom.Time `json:"createdAt" gorm:"not null"`
}

func (AgentChatCommandMessage) TableName() string {
	return TableAgentChatCommandMessage
}

type AppendAgentChatCommandMessageParam struct {
	SessionId      string
	Text           string
	AfterMessageId string
	CreatedAt      atom.Time
}

func AppendAgentChatCommandMessage(rail miso.Rail, db *gorm.DB, p AppendAgentChatCommandMessageParam) (AgentChatCommandMessage, error) {
	row := AgentChatCommandMessage{
		RecordId:       idutil.New(),
		SessionId:      strings.TrimSpace(p.SessionId),
		Text:           p.Text,
		AfterMessageId: p.AfterMessageId,
		CreatedAt:      p.CreatedAt,
	}
	if _, err := dbquery.NewQuery(rail, db).Table(TableAgentChatCommandMessage).Create(&row); err != nil {
		return AgentChatCommandMessage{}, errs.Wrapf(err, "failed to create Agent Chat Command message for session %s", row.SessionId)
	}
	return row, nil
}

func ListAgentChatCommandMessages(rail miso.Rail, db *gorm.DB, sessionId string) ([]AgentChatCommandMessage, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return nil, nil
	}
	rows := make([]AgentChatCommandMessage, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChatCommandMessage).
		Eq("session_id", id).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Agent Chat Command messages for session %s", id)
	}
	return rows, nil
}

func deleteAgentChatCommandMessages(rail miso.Rail, tx *gorm.DB, sessionId string) error {
	if err := dbquery.NewQuery(rail, tx).
		Table(TableAgentChatCommandMessage).
		Eq("session_id", sessionId).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to delete Agent Chat Command messages for session %s", sessionId)
	}
	return nil
}
