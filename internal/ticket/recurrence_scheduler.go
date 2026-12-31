package ticket

import (
	"errors"
	"time"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func RunRecurrenceScheduler(rail miso.Rail, db *gorm.DB, nowMillis int64) error {
	type dueRow struct {
		RecordId string
	}
	rows := make([]dueRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicket).
		Select("record_id").
		Eq("deleted", false).
		Eq("status", StatusFollowed).
		Where("recurrence != ''").
		Where("recurrence_window_start <= ?", nowMillis).
		OrderAsc("record_id").
		Scan(&rows); err != nil {
		return errs.Wrapf(err, "failed to load due recurring tickets")
	}
	failures := make([]error, 0)
	for _, row := range rows {
		spawned, err := processRecurringTicket(rail, db, row.RecordId, nowMillis)
		if err != nil {
			failures = append(failures, errs.Wrapf(err, "failed to process recurring ticket %s", row.RecordId))
			continue
		}
		if spawned {
			notifyTicketChanged()
		}
	}
	return errors.Join(failures...)
}

func processRecurringTicket(rail miso.Rail, db *gorm.DB, recordId string, nowMillis int64) (spawned bool, err error) {
	unlockImages := LockImageLifecycle()
	defer unlockImages()
	unlock := ticketLocks.Lock(recordId)
	defer unlock()

	err = db.Transaction(func(tx *gorm.DB) error {
		t, err := loadTicket(rail, tx, recordId)
		if err != nil {
			return err
		}
		if t.Deleted || t.Status != StatusFollowed || t.Recurrence == "" || t.RecurrenceWindowStart > nowMillis {
			return nil
		}
		if !validStoredRecurrence(t) {
			rail.Warnf("Skipping ticket %s with invalid recurrence configuration", t.RecordId)
			return nil
		}
		start, end := t.RecurrenceWindowStart, t.RecurrenceWindowEnd
		for end < nowMillis {
			start, end = advanceRecurrenceWindow(t.Recurrence, start, end, t.RecurrenceAnchorDay)
		}
		if start <= nowMillis && nowMillis <= end {
			if err := spawnRecurringTicket(rail, tx, t, nowMillis); err != nil {
				return err
			}
			start, end = advanceRecurrenceWindow(t.Recurrence, start, end, t.RecurrenceAnchorDay)
			spawned = true
		}
		if start != t.RecurrenceWindowStart || end != t.RecurrenceWindowEnd {
			now := atom.WrapTime(time.UnixMilli(nowMillis))
			if err := dbquery.NewQuery(rail, tx).
				Table(TableTicket).
				Eq("record_id", t.RecordId).
				Set("recurrence_window_start", start).
				Set("recurrence_window_end", end).
				Set("recurrence_anchor_day", t.RecurrenceAnchorDay).
				Set("updated_at", now).
				UpdateAny(); err != nil {
				return errs.Wrapf(err, "failed to update recurrence window of ticket %s", t.RecordId)
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return spawned, nil
}

func validStoredRecurrence(t Ticket) bool {
	if t.RecurrenceWindowStart <= 0 || t.RecurrenceWindowEnd <= t.RecurrenceWindowStart {
		return false
	}
	switch t.Recurrence {
	case RecurrenceDaily, RecurrenceWeekly:
		return t.RecurrenceAnchorDay == 0
	case RecurrenceMonthly:
		return t.RecurrenceAnchorDay >= 1 && t.RecurrenceAnchorDay <= 31
	default:
		return false
	}
}

func advanceRecurrenceWindow(preset string, start, end int64, anchorDay int) (int64, int64) {
	current := time.UnixMilli(start).In(time.Local)
	var nextStart time.Time
	switch preset {
	case RecurrenceDaily:
		nextStart = current.AddDate(0, 0, 1)
	case RecurrenceWeekly:
		nextStart = current.AddDate(0, 0, 7)
	case RecurrenceMonthly:
		year, month, _ := current.Date()
		firstOfTarget := time.Date(year, month+1, 1, current.Hour(), current.Minute(), current.Second(), current.Nanosecond(), time.Local)
		lastDay := time.Date(firstOfTarget.Year(), firstOfTarget.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
		day := anchorDay
		if day > lastDay {
			day = lastDay
		}
		if day < 1 {
			day = 1
		}
		nextStart = time.Date(firstOfTarget.Year(), firstOfTarget.Month(), day, current.Hour(), current.Minute(), current.Second(), current.Nanosecond(), time.Local)
	default:
		return start, end
	}
	nextStartMillis := nextStart.UnixMilli()
	return nextStartMillis, nextStartMillis + (end - start)
}

func spawnRecurringTicket(rail miso.Rail, tx *gorm.DB, template Ticket, nowMillis int64) error {
	now := atom.WrapTime(time.UnixMilli(nowMillis))
	zero := 0
	spawned := Ticket{
		RecordId:             idutil.New(),
		Title:                template.Title,
		Home:                 template.Home,
		Description:          template.Description,
		Status:               StatusReady,
		CreatedAt:            now,
		UpdatedAt:            now,
		CommentCount:         &zero,
		LastReadCommentCount: &zero,
	}
	if _, err := dbquery.NewQuery(rail, tx).Table(TableTicket).Create(&spawned); err != nil {
		return errs.Wrapf(err, "failed to spawn recurring ticket from %s", template.RecordId)
	}
	return cloneTicketImages(rail, tx, template.RecordId, spawned.RecordId, now)
}

func cloneTicketImages(rail miso.Rail, tx *gorm.DB, fromTicketId, toTicketId string, now atom.Time) error {
	rows := make([]ticketImageRow, 0)
	if _, err := dbquery.NewQuery(rail, tx).
		Table(TableTicketImage).
		Eq("ticket_record_id", fromTicketId).
		OrderAsc("position").
		OrderAsc("record_id").
		Scan(&rows); err != nil {
		return errs.Wrapf(err, "failed to load Ticket Images of ticket %s", fromTicketId)
	}
	owner := toTicketId
	for _, row := range rows {
		clone := ticketImageRow{
			RecordId:       idutil.New(),
			TicketRecordId: &owner,
			Position:       row.Position,
			Filename:       row.Filename,
			ContentType:    row.ContentType,
			Size:           row.Size,
			Data:           append([]byte(nil), row.Data...),
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if _, err := dbquery.NewQuery(rail, tx).Table(TableTicketImage).Create(&clone); err != nil {
			return errs.Wrapf(err, "failed to clone Ticket Image %s", row.RecordId)
		}
	}
	return nil
}
