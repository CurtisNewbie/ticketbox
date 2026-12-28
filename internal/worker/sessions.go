package worker

import (
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/paging"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

type SessionTicket struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Status  string `json:"status"`
	Deleted bool   `json:"deleted"`
}

type SessionEntry struct {
	SessionId         string        `json:"sessionId"`
	HomeOptionId      string        `json:"homeOptionId"`
	Home              string        `json:"home"`
	Ticket            SessionTicket `json:"ticket"`
	State             string        `json:"state"`
	FinishReason      string        `json:"finishReason"`
	StartedAt         atom.Time     `json:"startedAt"`
	FinishRequestedAt *atom.Time    `json:"finishRequestedAt"`
	FinishedAt        *atom.Time    `json:"finishedAt"`
}

type SessionListResult struct {
	Page     int
	Size     int
	Total    int64
	Sessions []SessionEntry
}

func (s *Service) ListSessions(rail miso.Rail, db *gorm.DB, homeOptionId string, page, size int) (SessionListResult, error) {
	id := strings.TrimSpace(homeOptionId)
	if id == "" {
		return SessionListResult{}, codedErr(ErrCodeValidationFailed, "Home Option id is required")
	}
	page, size, err := paging.Normalize(page, size)
	if err != nil {
		return SessionListResult{}, err
	}
	if _, err := loadActiveHomeOption(rail, db, id); err != nil {
		return SessionListResult{}, err
	}
	total, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Eq("home_option_id", id).
		Count()
	if err != nil {
		return SessionListResult{}, errs.Wrapf(err, "failed to count Worker Sessions for Home Option %s", id)
	}
	type row struct {
		SessionId         string     `gorm:"column:session_id"`
		HomeOptionId      string     `gorm:"column:home_option_id"`
		Home              string     `gorm:"column:home"`
		TicketId          string     `gorm:"column:ticket_id"`
		State             string     `gorm:"column:state"`
		FinishReason      *string    `gorm:"column:finish_reason"`
		StartedAt         atom.Time  `gorm:"column:started_at"`
		FinishRequestedAt *atom.Time `gorm:"column:finish_requested_at"`
		FinishedAt        *atom.Time `gorm:"column:finished_at"`
		TicketTitle       string     `gorm:"column:ticket_title"`
		TicketStatus      string     `gorm:"column:ticket_status"`
		TicketDeleted     bool       `gorm:"column:ticket_deleted"`
	}
	rows := make([]row, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession+" session").
		Select("session.session_id, session.home_option_id, session.home, session.ticket_id, session.state, session.finish_reason, session.started_at, session.finish_requested_at, session.finished_at, COALESCE(ticket.title, '') AS ticket_title, COALESCE(ticket.status, '') AS ticket_status, COALESCE(ticket.deleted, 0) AS ticket_deleted").
		Joins("LEFT JOIN "+ticket.TableTicket+" ticket ON ticket.record_id = session.ticket_id").
		Eq("session.home_option_id", id).
		OrderDesc("session.started_at").
		OrderDesc("session.record_id").
		Offset((page - 1) * size).
		Limit(size).
		Scan(&rows); err != nil {
		return SessionListResult{}, errs.Wrapf(err, "failed to list Worker Sessions for Home Option %s", id)
	}
	entries := make([]SessionEntry, 0, len(rows))
	for _, r := range rows {
		reason := ""
		if r.FinishReason != nil {
			reason = *r.FinishReason
		}
		entries = append(entries, SessionEntry{
			SessionId:    r.SessionId,
			HomeOptionId: r.HomeOptionId,
			Home:         r.Home,
			Ticket: SessionTicket{
				ID:      r.TicketId,
				Title:   r.TicketTitle,
				Status:  r.TicketStatus,
				Deleted: r.TicketDeleted,
			},
			State:             r.State,
			FinishReason:      reason,
			StartedAt:         r.StartedAt,
			FinishRequestedAt: r.FinishRequestedAt,
			FinishedAt:        r.FinishedAt,
		})
	}
	return SessionListResult{Page: page, Size: size, Total: total, Sessions: entries}, nil
}

func SessionStatesBySessionIds(rail miso.Rail, db *gorm.DB, sessionIds []string) (map[string]string, error) {
	result := make(map[string]string, len(sessionIds))
	ids := make([]string, 0, len(sessionIds))
	seen := make(map[string]bool, len(sessionIds))
	for _, raw := range sessionIds {
		id := strings.TrimSpace(raw)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return result, nil
	}
	rows := make([]struct {
		SessionId string `gorm:"column:session_id"`
		State     string `gorm:"column:state"`
	}, 0, len(ids))
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableWorkerSession).
		Select("session_id, state").
		In("session_id", ids).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Worker Session states")
	}
	for _, row := range rows {
		result[row.SessionId] = row.State
	}
	return result, nil
}
