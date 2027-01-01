package ticket

import (
	"regexp"
	"slices"
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

const TableAgentSpawn = "agent_spawn"

type AgentAttachment struct {
	Agent              string `json:"agent"`
	TmuxSession        string `json:"tmuxSession"`
	TmuxWindow         string `json:"tmuxWindow"`
	Running            bool   `json:"running"`
	SessionStatus      string `json:"sessionStatus"`
	SessionStatusLabel string `json:"sessionStatusLabel"`
	SessionId          string `json:"sessionId"`
	Unread             bool   `json:"unread"`
}

type AgentSpawn struct {
	RecordId       string    `json:"id" gorm:"primaryKey;size:27"`
	Agent          string    `json:"agent" gorm:"not null"`
	SessionId      string    `json:"sessionId" gorm:"not null"`
	TmuxSession    string    `json:"tmuxSession" gorm:"not null"`
	TmuxWindowId   string    `json:"tmuxWindowId" gorm:"not null"`
	TmuxWindowName string    `json:"tmuxWindowName" gorm:"not null"`
	CreatedAt      atom.Time `json:"createdAt" gorm:"not null"`
}

func (AgentSpawn) TableName() string {
	return TableAgentSpawn
}

type AttachedAgent struct {
	AgentSpawn
	TicketIds []string
}

type RecordAgentAttachmentsParam struct {
	TicketIds      []string
	Agent          string
	SessionId      string
	TmuxSession    string
	TmuxWindowId   string
	TmuxWindowName string
}

func RecordAgentAttachments(rail miso.Rail, db *gorm.DB, p RecordAgentAttachmentsParam) error {
	if len(p.TicketIds) == 0 {
		return validationErr("Ticket ids are required")
	}
	ticketIds := make([]string, 0, len(p.TicketIds))
	for _, raw := range p.TicketIds {
		id := strings.TrimSpace(raw)
		if id == "" {
			return validationErr("Ticket id is required")
		}
		ticketIds = appendUnique(ticketIds, id)
	}
	spawn := AgentSpawn{
		RecordId:       idutil.New(),
		Agent:          p.Agent,
		SessionId:      p.SessionId,
		TmuxSession:    p.TmuxSession,
		TmuxWindowId:   p.TmuxWindowId,
		TmuxWindowName: p.TmuxWindowName,
		CreatedAt:      atom.Now(),
	}
	oldSessionIds := make([]string, 0, len(ticketIds))
	oldLinkSessionIds := make([]string, 0, len(ticketIds))
	err := db.Transaction(func(tx *gorm.DB) error {
		if _, err := dbquery.NewQuery(rail, tx).Table(TableAgentSpawn).Create(&spawn); err != nil {
			return errs.Wrapf(err, "failed to create agent spawn")
		}
		oldSpawnIds := make([]string, 0, len(ticketIds))
		for _, ticketId := range ticketIds {
			var row struct {
				AgentSpawnId       *string `gorm:"column:agent_spawn_id"`
				AgentChatSessionId *string `gorm:"column:agent_chat_session_id"`
			}
			n, err := dbquery.NewQuery(rail, tx).
				Table(TableTicket+" ticket").
				Select("ticket.agent_spawn_id, link.session_id AS agent_chat_session_id").
				Joins("LEFT JOIN "+TableAgentChatTicketLink+" link ON link.ticket_id = ticket.record_id").
				Eq("ticket.record_id", ticketId).
				Scan(&row)
			if err != nil {
				return errs.Wrapf(err, "failed to load ticket %s", ticketId)
			}
			if n < 1 {
				return errs.NewErrfCode(ErrCodeTicketNotFound, "Ticket %s not found", ticketId)
			}
			if row.AgentSpawnId != nil && *row.AgentSpawnId != "" && *row.AgentSpawnId != spawn.RecordId {
				oldSpawnIds = appendUnique(oldSpawnIds, *row.AgentSpawnId)
			}
			oldLinkSessionIds = appendUnique(oldLinkSessionIds, derefString(row.AgentChatSessionId))
			if err := dbquery.NewQuery(rail, tx).
				Table(TableTicket).
				Eq("record_id", ticketId).
				NotInsertModelFields().
				Set("agent_spawn_id", spawn.RecordId).
				UpdateAny(); err != nil {
				return errs.Wrapf(err, "failed to record Agent Attachment for ticket %s", ticketId)
			}
			if err := setAgentChatLink(rail, tx, ticketId, p.SessionId); err != nil {
				return err
			}
		}
		for _, oldSpawnId := range oldSpawnIds {
			sessionId, err := AgentSpawnSessionId(rail, tx, oldSpawnId)
			if err != nil {
				return err
			}
			if sessionId != "" {
				oldSessionIds = appendUnique(oldSessionIds, sessionId)
			}
			if err := deleteOrphanAgentSpawn(rail, tx, oldSpawnId); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	NotifyAgentAttachmentsChanged(ticketIds)
	chatSessionIds := appendUnique(nil, oldSessionIds...)
	chatSessionIds = appendUnique(chatSessionIds, oldLinkSessionIds...)
	chatSessionIds = appendUnique(chatSessionIds, p.SessionId)
	NotifyAgentChatsChanged(chatSessionIds)
	return nil
}

func ListAttachedAgents(rail miso.Rail, db *gorm.DB) ([]AttachedAgent, error) {
	return listAttachedAgents(rail, db, false)
}

func ListAttachedAgentsNonDeleted(rail miso.Rail, db *gorm.DB) ([]AttachedAgent, error) {
	return listAttachedAgents(rail, db, true)
}

func listAttachedAgents(rail miso.Rail, db *gorm.DB, nonDeletedOnly bool) ([]AttachedAgent, error) {
	type row struct {
		RecordId       string    `gorm:"column:record_id"`
		Agent          string    `gorm:"column:agent"`
		SessionId      string    `gorm:"column:session_id"`
		TmuxSession    string    `gorm:"column:tmux_session"`
		TmuxWindowId   string    `gorm:"column:tmux_window_id"`
		TmuxWindowName string    `gorm:"column:tmux_window_name"`
		CreatedAt      atom.Time `gorm:"column:created_at"`
		TicketId       string    `gorm:"column:ticket_id"`
	}
	rows := make([]row, 0)
	q := dbquery.NewQuery(rail, db).
		Table(TableAgentSpawn + " spawn").
		Select("spawn.record_id, spawn.agent, spawn.session_id, spawn.tmux_session, spawn.tmux_window_id, spawn.tmux_window_name, spawn.created_at, ticket.record_id AS ticket_id").
		Joins("JOIN " + TableTicket + " ticket ON ticket.agent_spawn_id = spawn.record_id")
	if nonDeletedOnly {
		q = q.Eq("ticket.deleted", false)
	}
	if _, err := q.
		Order("spawn.record_id").
		Order("ticket.record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list attached agents")
	}
	attached := make([]AttachedAgent, 0)
	indexById := make(map[string]int)
	for _, r := range rows {
		idx, ok := indexById[r.RecordId]
		if !ok {
			idx = len(attached)
			indexById[r.RecordId] = idx
			attached = append(attached, AttachedAgent{
				AgentSpawn: AgentSpawn{
					RecordId:       r.RecordId,
					Agent:          r.Agent,
					SessionId:      r.SessionId,
					TmuxSession:    r.TmuxSession,
					TmuxWindowId:   r.TmuxWindowId,
					TmuxWindowName: r.TmuxWindowName,
					CreatedAt:      r.CreatedAt,
				},
				TicketIds: make([]string, 0, 1),
			})
		}
		if !containsString(attached[idx].TicketIds, r.TicketId) {
			attached[idx].TicketIds = append(attached[idx].TicketIds, r.TicketId)
		}
	}
	return attached, nil
}

func FindAgentSpawn(rail miso.Rail, db *gorm.DB, ticketId string) (AgentSpawn, bool, error) {
	t, err := loadTicket(rail, db, ticketId)
	if err != nil {
		return AgentSpawn{}, false, err
	}
	if t.AgentSpawnId == nil || strings.TrimSpace(*t.AgentSpawnId) == "" {
		return AgentSpawn{}, false, nil
	}
	var spawn AgentSpawn
	n, err := dbquery.NewQuery(rail, db).Table(TableAgentSpawn).Eq("record_id", *t.AgentSpawnId).Scan(&spawn)
	if err != nil {
		return AgentSpawn{}, false, errs.Wrapf(err, "failed to load agent spawn for ticket %s", ticketId)
	}
	if n < 1 {
		return AgentSpawn{}, false, nil
	}
	return spawn, true, nil
}

type RemarkAgentTicket struct {
	TicketId  string
	SessionId string
}

var remarkSessionPattern = regexp.MustCompile(`(?:^|[^A-Za-z0-9_-])session=(ses_[A-Za-z0-9_-]+)`)

// RemarkSessionId returns the opencode session id carried by a followed remark as
// session=ses_..., or empty when the remark has no such token.
func RemarkSessionId(remark string) string {
	match := remarkSessionPattern.FindStringSubmatch(remark)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

func remarkAttachmentSessionId(t Ticket) string {
	if t.Deleted || t.Status != StatusFollowed {
		return ""
	}
	if t.AgentSpawnId != nil && strings.TrimSpace(*t.AgentSpawnId) != "" {
		return ""
	}
	return RemarkSessionId(t.FollowedRemark)
}

func ListRemarkAgentTickets(rail miso.Rail, db *gorm.DB) ([]RemarkAgentTicket, error) {
	type row struct {
		RecordId       string `gorm:"column:record_id"`
		FollowedRemark string `gorm:"column:followed_remark"`
	}
	rows := make([]row, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicket).
		Select("record_id, followed_remark").
		Eq("deleted", false).
		Eq("status", StatusFollowed).
		Where("agent_spawn_id IS NULL OR agent_spawn_id = ''").
		Order("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list remark agent tickets")
	}
	result := make([]RemarkAgentTicket, 0, len(rows))
	for _, row := range rows {
		if sessionId := RemarkSessionId(row.FollowedRemark); sessionId != "" {
			result = append(result, RemarkAgentTicket{TicketId: row.RecordId, SessionId: sessionId})
		}
	}
	return result, nil
}

// FindRemarkAgentSession returns the fallback remark session id for a ticket, empty when the
// ticket has no fallback Agent Attachment, and TICKET_NOT_FOUND when the ticket does not exist.
func FindRemarkAgentSession(rail miso.Rail, db *gorm.DB, ticketId string) (string, error) {
	t, err := loadTicket(rail, db, ticketId)
	if err != nil {
		return "", err
	}
	return remarkAttachmentSessionId(t), nil
}

func AgentSpawnTicketIds(rail miso.Rail, db *gorm.DB, spawnId string) ([]string, error) {
	var rows []struct {
		RecordId string `gorm:"column:record_id"`
	}
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicket).
		Select("record_id").
		Eq("agent_spawn_id", spawnId).
		Order("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list tickets for agent spawn")
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.RecordId)
	}
	return ids, nil
}

func clearsAgentAttachmentOnStatus(target string) bool {
	return slices.Contains(agentAttachmentClearingStatuses, target)
}

func ClearDeadAgentAttachments(rail miso.Rail, db *gorm.DB, spawnId string, sessionId string) error {
	spawnId = strings.TrimSpace(spawnId)
	if spawnId == "" {
		return nil
	}
	var rows []struct {
		RecordId string `gorm:"column:record_id"`
	}
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicket).
		Select("record_id").
		Eq("agent_spawn_id", spawnId).
		Eq("status", StatusReady).
		Eq("deleted", false).
		Order("record_id").
		Scan(&rows); err != nil {
		return errs.Wrapf(err, "failed to list Ready tickets for dead agent spawn %s", spawnId)
	}
	cleared := make([]string, 0, len(rows))
	var clearErr error
	for _, row := range rows {
		ok, err := clearReadyAgentAttachment(rail, db, row.RecordId, spawnId)
		if err != nil {
			clearErr = err
			break
		}
		if ok {
			cleared = append(cleared, row.RecordId)
		}
	}
	if len(cleared) > 0 {
		notifyTicketChanged()
		NotifyAgentAttachmentsChanged(cleared)
		NotifyAgentChatsChanged([]string{sessionId})
		NotifyWorkersChanged()
	}
	return clearErr
}

func clearReadyAgentAttachment(rail miso.Rail, db *gorm.DB, ticketId, spawnId string) (bool, error) {
	unlock := ticketLocks.Lock(ticketId)
	defer unlock()
	cleared := false
	err := db.Transaction(func(tx *gorm.DB) error {
		rowsAffected, err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", ticketId).
			Eq("agent_spawn_id", spawnId).
			Eq("status", StatusReady).
			Eq("deleted", false).
			Set("agent_spawn_id", nil).
			Set("updated_at", atom.Now()).
			Update()
		if err != nil {
			return errs.Wrapf(err, "failed to clear Agent Attachment for ticket %s", ticketId)
		}
		if err := deleteOrphanAgentSpawn(rail, tx, spawnId); err != nil {
			return err
		}
		cleared = rowsAffected > 0
		return nil
	})
	return cleared, err
}

func deleteOrphanAgentSpawn(rail miso.Rail, db *gorm.DB, spawnId string) error {
	if strings.TrimSpace(spawnId) == "" {
		return nil
	}
	if _, err := dbquery.NewQuery(rail, db).Exec(
		"DELETE FROM "+TableAgentSpawn+" WHERE record_id = ? AND NOT EXISTS (SELECT 1 FROM "+TableTicket+" WHERE agent_spawn_id = ?)",
		spawnId, spawnId); err != nil {
		return errs.Wrapf(err, "failed to delete orphaned agent spawn %s", spawnId)
	}
	return nil
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func appendUnique(list []string, values ...string) []string {
	for _, value := range values {
		if value != "" && !containsString(list, value) {
			list = append(list, value)
		}
	}
	return list
}
