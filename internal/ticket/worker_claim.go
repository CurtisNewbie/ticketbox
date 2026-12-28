package ticket

import (
	"errors"
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

type WorkerClaimParam struct {
	TicketId      string
	SessionId     string
	Validate      func(tx *gorm.DB, t Ticket) (bool, error)
	RecordSession func(tx *gorm.DB, t Ticket, now atom.Time) error
}

func ClaimForWorker(rail miso.Rail, db *gorm.DB, p WorkerClaimParam) (Entry, bool, error) {
	recordId := strings.TrimSpace(p.TicketId)
	if recordId == "" {
		return Entry{}, false, validationErr("Ticket id is required")
	}
	sessionId := strings.TrimSpace(p.SessionId)
	if sessionId == "" {
		return Entry{}, false, validationErr("Session id is required")
	}
	unlock := ticketLocks.Lock(recordId)
	defer unlock()

	var entry Entry
	var change agentAttachmentChange
	claimed := false
	err := db.Transaction(func(tx *gorm.DB) error {
		t, err := loadTicket(rail, tx, recordId)
		if err != nil {
			var me *errs.MisoErr
			if errors.As(err, &me) && me.Code() == ErrCodeTicketNotFound {
				return nil
			}
			return err
		}
		if t.Deleted || t.Status != StatusReady {
			return nil
		}
		if t.AgentSpawnId != nil && strings.TrimSpace(*t.AgentSpawnId) != "" {
			return nil
		}
		if p.Validate != nil {
			ok, err := p.Validate(tx, t)
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
		}
		remark := "session=" + sessionId
		remarkSession := RemarkSessionId(remark)
		if remarkSession == "" {
			return validationErr("Session id %q is invalid", sessionId)
		}
		oldLink, err := FindAgentChatSessionId(rail, tx, t.RecordId)
		if err != nil {
			return err
		}
		now := atom.Now()
		if err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", recordId).
			NotInsertModelFields().
			Set("status", StatusFollowed).
			Set("followed_remark", remark).
			Set("updated_at", now).
			UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to claim ticket %s", recordId)
		}
		if err := setAgentChatLink(rail, tx, t.RecordId, remarkSession); err != nil {
			return err
		}
		if p.RecordSession != nil {
			if err := p.RecordSession(tx, t, now); err != nil {
				return err
			}
		}
		beforeRemark := remarkAttachmentSessionId(t)
		after := t
		after.Status = StatusFollowed
		after.FollowedRemark = remark
		after.UpdatedAt = now
		afterRemark := remarkAttachmentSessionId(after)
		change = agentAttachmentChange{
			ticketId:            t.RecordId,
			beforeRemarkSession: beforeRemark,
			afterRemarkSession:  afterRemark,
			beforeLinkSession:   oldLink,
			afterLinkSession:    remarkSession,
		}
		after.AgentChatSessionId = remarkSession
		entry = toEntry(after, nil, nil)
		claimed = true
		return nil
	})
	if err != nil {
		return Entry{}, false, err
	}
	if !claimed {
		return Entry{}, false, nil
	}
	notifyTicketChanged()
	if change.changed() {
		notifyAgentAttachmentSessionChange(change)
	}
	return entry, true, nil
}
