package ticket

import (
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

const TableAgentChatTicketLink = "agent_chat_ticket_link"

type AgentChatTicketLink struct {
	TicketId  string    `json:"ticketId" gorm:"primaryKey;size:27"`
	SessionId string    `json:"sessionId" gorm:"not null;index"`
	CreatedAt atom.Time `json:"createdAt" gorm:"not null"`
}

func (AgentChatTicketLink) TableName() string {
	return TableAgentChatTicketLink
}

type agentChatLinkRow struct {
	TicketId  string `gorm:"column:ticket_id"`
	SessionId string `gorm:"column:session_id"`
}

func FindAgentChatSessionId(rail miso.Rail, db *gorm.DB, ticketId string) (string, error) {
	id := strings.TrimSpace(ticketId)
	if id == "" {
		return "", nil
	}
	var row struct {
		SessionId string `gorm:"column:session_id"`
	}
	n, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChatTicketLink).
		Select("session_id").
		Eq("ticket_id", id).
		Scan(&row)
	if err != nil {
		return "", errs.Wrapf(err, "failed to load Agent Chat link for ticket %s", id)
	}
	if n < 1 {
		return "", nil
	}
	return strings.TrimSpace(row.SessionId), nil
}

func insertAgentChatLink(rail miso.Rail, tx *gorm.DB, ticketId, sessionId string) error {
	row := AgentChatTicketLink{
		TicketId:  ticketId,
		SessionId: sessionId,
		CreatedAt: atom.Now(),
	}
	if _, err := dbquery.NewQuery(rail, tx).Table(TableAgentChatTicketLink).Create(&row); err != nil {
		return errs.Wrapf(err, "failed to create Agent Chat link for ticket %s", ticketId)
	}
	return nil
}

func setAgentChatLink(rail miso.Rail, tx *gorm.DB, ticketId, sessionId string) error {
	sessionId = strings.TrimSpace(sessionId)
	if sessionId == "" {
		return nil
	}
	existing, err := FindAgentChatSessionId(rail, tx, ticketId)
	if err != nil {
		return err
	}
	if existing == sessionId {
		return nil
	}
	if existing == "" {
		return insertAgentChatLink(rail, tx, ticketId, sessionId)
	}
	if err := dbquery.NewQuery(rail, tx).
		Table(TableAgentChatTicketLink).
		Eq("ticket_id", ticketId).
		NotInsertModelFields().
		Set("session_id", sessionId).
		Set("created_at", atom.Now()).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to replace Agent Chat link for ticket %s", ticketId)
	}
	return nil
}

func backfillAgentChatTicketLink(rail miso.Rail, tx *gorm.DB, ticketId, sessionId string) error {
	sessionId = strings.TrimSpace(sessionId)
	if sessionId == "" {
		return nil
	}
	existing, err := FindAgentChatSessionId(rail, tx, ticketId)
	if err != nil {
		return err
	}
	if existing != "" {
		return nil
	}
	return insertAgentChatLink(rail, tx, ticketId, sessionId)
}

func deleteAgentChatLink(rail miso.Rail, tx *gorm.DB, ticketId string) error {
	if err := dbquery.NewQuery(rail, tx).
		Table(TableAgentChatTicketLink).
		Eq("ticket_id", ticketId).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to delete Agent Chat link for ticket %s", ticketId)
	}
	return nil
}

func ClearAgentChatLink(rail miso.Rail, db *gorm.DB, ticketId string) error {
	id := strings.TrimSpace(ticketId)
	if id == "" {
		return nil
	}
	unlock := ticketLocks.Lock(id)
	defer unlock()
	oldSession, err := FindAgentChatSessionId(rail, db, id)
	if err != nil {
		return err
	}
	if err := deleteAgentChatLink(rail, db, id); err != nil {
		return err
	}
	notifyTicketChanged()
	NotifyAgentAttachmentsChanged([]string{id})
	if oldSession != "" {
		NotifyAgentChatsChanged([]string{oldSession})
	}
	return nil
}

func listNonDeletedAgentChatLinks(rail miso.Rail, db *gorm.DB) ([]agentChatLinkRow, error) {
	rows := make([]agentChatLinkRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChatTicketLink+" link").
		Select("link.ticket_id, link.session_id").
		Joins("JOIN "+TableTicket+" ticket ON ticket.record_id = link.ticket_id").
		Eq("ticket.deleted", false).
		Order("link.ticket_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Agent Chat links")
	}
	return rows, nil
}

type LinkedClearedAgentTicket struct {
	TicketId  string
	SessionId string
}

func ListLinkedClearedAgentTickets(rail miso.Rail, db *gorm.DB) ([]LinkedClearedAgentTicket, error) {
	rows := make([]agentChatLinkRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChatTicketLink+" link").
		Select("link.ticket_id, link.session_id").
		Joins("JOIN "+TableTicket+" ticket ON ticket.record_id = link.ticket_id").
		Eq("ticket.deleted", false).
		In("ticket.status", agentAttachmentClearingStatuses).
		Where("ticket.agent_spawn_id IS NULL OR ticket.agent_spawn_id = ''").
		Order("link.ticket_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list linked cleared Agent Chats")
	}
	result := make([]LinkedClearedAgentTicket, 0, len(rows))
	for _, row := range rows {
		result = append(result, LinkedClearedAgentTicket{TicketId: row.TicketId, SessionId: row.SessionId})
	}
	return result, nil
}

func backfillAgentChatTicketLinks(rail miso.Rail, db *gorm.DB) error {
	attached, err := ListAttachedAgentsNonDeleted(rail, db)
	if err != nil {
		return err
	}
	remarks, err := ListRemarkAgentTickets(rail, db)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, agent := range attached {
			for _, ticketId := range agent.TicketIds {
				if err := backfillAgentChatTicketLink(rail, tx, ticketId, agent.SessionId); err != nil {
					return err
				}
			}
		}
		for _, remark := range remarks {
			if err := backfillAgentChatTicketLink(rail, tx, remark.TicketId, remark.SessionId); err != nil {
				return err
			}
		}
		return nil
	})
}
