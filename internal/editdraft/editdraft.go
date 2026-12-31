package editdraft

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	TableTicketEdit    = "ticket_edit"
	TableNewTicketEdit = "new_ticket_edit"

	RecordIdLen     = ticket.RecordIdLen
	RetentionMillis = int64(7 * 24 * 60 * 60 * 1000)
)

type ticketEdit struct {
	RecordId       string `gorm:"primaryKey;size:27"`
	TicketRecordId string `gorm:"not null;size:27;uniqueIndex"`
	Payload        string `gorm:"not null;type:text"`
	EditedAt       int64  `gorm:"not null;index"`
}

func (ticketEdit) TableName() string {
	return TableTicketEdit
}

type newTicketEdit struct {
	RecordId string `gorm:"primaryKey;size:27"`
	Payload  string `gorm:"not null;type:text"`
	EditedAt int64  `gorm:"not null;index"`
}

func (newTicketEdit) TableName() string {
	return TableNewTicketEdit
}

type ticketEditPayload struct {
	Title                 string   `json:"title"`
	Home                  string   `json:"home"`
	Description           string   `json:"description"`
	Prioritized           bool     `json:"prioritized"`
	ImageIds              []string `json:"imageIds"`
	Recurrence            string   `json:"recurrence"`
	RecurrenceWindowStart int64    `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64    `json:"recurrenceWindowEnd"`
}

type newTicketEditPayload struct {
	Title                 string   `json:"title"`
	Home                  string   `json:"home"`
	Description           string   `json:"description"`
	Status                string   `json:"status"`
	ImageIds              []string `json:"imageIds"`
	FollowUpOf            string   `json:"followUpOf"`
	Recurrence            string   `json:"recurrence"`
	RecurrenceWindowStart int64    `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64    `json:"recurrenceWindowEnd"`
}

type TicketEditEntry struct {
	RecordId              string               `json:"recordId"`
	TicketId              string               `json:"ticketId"`
	Title                 string               `json:"title"`
	Home                  string               `json:"home"`
	Description           string               `json:"description"`
	Prioritized           bool                 `json:"prioritized"`
	Recurrence            string               `json:"recurrence"`
	RecurrenceWindowStart int64                `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64                `json:"recurrenceWindowEnd"`
	EditedAt              int64                `json:"editedAt"`
	Images                []ticket.TicketImage `json:"images"`
}

type TicketEditParam struct {
	RecordId              string
	TicketId              string
	Title                 string
	Home                  string
	Description           string
	Prioritized           bool
	EditedAt              int64
	ImageIds              []string
	Recurrence            string
	RecurrenceWindowStart int64
	RecurrenceWindowEnd   int64
}

type NewTicketEditEntry struct {
	RecordId              string               `json:"recordId"`
	Title                 string               `json:"title"`
	Home                  string               `json:"home"`
	Description           string               `json:"description"`
	Status                string               `json:"status"`
	FollowUpOf            string               `json:"followUpOf"`
	Recurrence            string               `json:"recurrence"`
	RecurrenceWindowStart int64                `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64                `json:"recurrenceWindowEnd"`
	EditedAt              int64                `json:"editedAt"`
	Images                []ticket.TicketImage `json:"images"`
}

type NewTicketEditParam struct {
	RecordId              string
	Title                 string
	Home                  string
	Description           string
	Status                string
	EditedAt              int64
	ImageIds              []string
	FollowUpOf            string
	Recurrence            string
	RecurrenceWindowStart int64
	RecurrenceWindowEnd   int64
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&ticketEdit{}); err != nil {
		return errs.Wrapf(err, "failed to migrate ticket_edit table")
	}
	if err := db.AutoMigrate(&newTicketEdit{}); err != nil {
		return errs.Wrapf(err, "failed to migrate new_ticket_edit table")
	}
	return nil
}

func withImageLifecycleTx(rail miso.Rail, db *gorm.DB, fn func(tx *gorm.DB) error) error {
	unlock := ticket.LockImageLifecycle()
	defer unlock()
	return db.Transaction(fn)
}

func SaveNewTicketEdit(rail miso.Rail, db *gorm.DB, p NewTicketEditParam) (NewTicketEditEntry, error) {
	title := strings.TrimSpace(p.Title)
	home := strings.TrimSpace(p.Home)
	description := strings.TrimSpace(p.Description)
	followUpOf := strings.TrimSpace(p.FollowUpOf)
	imageIds := normalizeImageIds(p.ImageIds)
	recurrence, err := ticket.ResolveRecurrence(p.Recurrence, p.RecurrenceWindowStart, p.RecurrenceWindowEnd)
	if err != nil {
		return NewTicketEditEntry{}, err
	}
	if err := validateNewTicketEdit(p.RecordId, title, home, p.Status, len(imageIds) > 0, recurrence.Preset != ""); err != nil {
		return NewTicketEditEntry{}, err
	}
	var entry NewTicketEditEntry
	err = withImageLifecycleTx(rail, db, func(tx *gorm.DB) error {
		existing, err := loadNewByRecordId(rail, tx, p.RecordId)
		if err != nil {
			return err
		}
		if existing != nil {
			stored, err := newToEntry(rail, tx, *existing)
			if err != nil {
				return err
			}
			if p.EditedAt <= stored.EditedAt {
				entry = stored
				return nil
			}
		}
		if err := ticket.ValidateUnsavedEditImageIds(rail, tx, "", imageIds); err != nil {
			return err
		}
		payload, err := json.Marshal(newTicketEditPayload{
			Title:                 title,
			Home:                  home,
			Description:           description,
			Status:                p.Status,
			ImageIds:              imageIds,
			FollowUpOf:            followUpOf,
			Recurrence:            recurrence.Preset,
			RecurrenceWindowStart: recurrence.WindowStart,
			RecurrenceWindowEnd:   recurrence.WindowEnd,
		})
		if err != nil {
			return errs.Wrapf(err, "failed to encode new ticket edit payload")
		}
		row := newTicketEdit{
			RecordId: p.RecordId,
			Payload:  string(payload),
			EditedAt: p.EditedAt,
		}
		if existing != nil {
			if err := dbquery.NewQuery(rail, tx).
				Table(TableNewTicketEdit).
				Eq("record_id", p.RecordId).
				Set("payload", row.Payload).
				Set("edited_at", row.EditedAt).
				UpdateAny(); err != nil {
				return errs.Wrapf(err, "failed to update new ticket edit %s", p.RecordId)
			}
			entry, err = newToEntry(rail, tx, row)
			return err
		}
		if _, err := dbquery.NewQuery(rail, tx).Table(TableNewTicketEdit).Create(&row); err != nil {
			return errs.Wrapf(err, "failed to create new ticket edit %s", p.RecordId)
		}
		entry, err = newToEntry(rail, tx, row)
		return err
	})
	if err != nil {
		return NewTicketEditEntry{}, err
	}
	return entry, nil
}

func ListNewTicketEdits(rail miso.Rail, db *gorm.DB) ([]NewTicketEditEntry, error) {
	rows := make([]newTicketEdit, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableNewTicketEdit).
		OrderDesc("edited_at").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list new ticket edits")
	}
	entries := make([]NewTicketEditEntry, 0, len(rows))
	for _, row := range rows {
		entry, err := newToEntry(rail, db, row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func DiscardNewTicketEdit(rail miso.Rail, db *gorm.DB, recordId string) error {
	return discardUnsavedEdit(rail, db, TableNewTicketEdit, recordId)
}

func ListTicketEdits(rail miso.Rail, db *gorm.DB) ([]TicketEditEntry, error) {
	rows := make([]ticketEdit, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketEdit).
		OrderDesc("edited_at").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list ticket edits")
	}
	entries := make([]TicketEditEntry, 0, len(rows))
	for _, row := range rows {
		entry, err := toEntry(rail, db, row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func SaveTicketEdit(rail miso.Rail, db *gorm.DB, p TicketEditParam) (TicketEditEntry, error) {
	title := strings.TrimSpace(p.Title)
	home := strings.TrimSpace(p.Home)
	description := strings.TrimSpace(p.Description)
	if err := validateTicketEdit(p.RecordId, title, home); err != nil {
		return TicketEditEntry{}, err
	}
	recurrence, err := ticket.ResolveRecurrence(p.Recurrence, p.RecurrenceWindowStart, p.RecurrenceWindowEnd)
	if err != nil {
		return TicketEditEntry{}, err
	}
	imageIds := normalizeImageIds(p.ImageIds)
	var entry TicketEditEntry
	err = withImageLifecycleTx(rail, db, func(tx *gorm.DB) error {
		tk, err := loadTicket(rail, tx, p.TicketId)
		if err != nil {
			return err
		}
		if err := ticket.EnsureEditable(tk); err != nil {
			return err
		}
		if tk.Status != ticket.StatusDraft && (recurrence.Preset != tk.Recurrence ||
			recurrence.WindowStart != tk.RecurrenceWindowStart ||
			recurrence.WindowEnd != tk.RecurrenceWindowEnd) {
			return errs.NewErrfCode(ticket.ErrCodeTicketReadOnly, "Ticket %s is read only in status %s", tk.RecordId, tk.Status)
		}
		existingByTicket, err := loadByTicket(rail, tx, p.TicketId)
		if err != nil {
			return err
		}
		if existingByTicket != nil {
			stored, err := toEntry(rail, tx, *existingByTicket)
			if err != nil {
				return err
			}
			if p.EditedAt <= stored.EditedAt {
				entry = stored
				return nil
			}
		}
		existingByRecord, err := loadByRecordId(rail, tx, p.RecordId)
		if err != nil {
			return err
		}
		if existingByRecord != nil {
			stored, err := toEntry(rail, tx, *existingByRecord)
			if err != nil {
				return err
			}
			if p.EditedAt <= stored.EditedAt {
				entry = stored
				return nil
			}
		}
		if err := ticket.ValidateUnsavedEditImageIds(rail, tx, p.TicketId, imageIds); err != nil {
			return err
		}
		payload, err := json.Marshal(ticketEditPayload{
			Title:                 title,
			Home:                  home,
			Description:           description,
			Prioritized:           p.Prioritized,
			ImageIds:              imageIds,
			Recurrence:            recurrence.Preset,
			RecurrenceWindowStart: recurrence.WindowStart,
			RecurrenceWindowEnd:   recurrence.WindowEnd,
		})
		if err != nil {
			return errs.Wrapf(err, "failed to encode ticket edit payload")
		}
		row := ticketEdit{
			RecordId:       p.RecordId,
			TicketRecordId: p.TicketId,
			Payload:        string(payload),
			EditedAt:       p.EditedAt,
		}
		if existingByTicket != nil {
			if existingByTicket.RecordId == p.RecordId {
				if err := dbquery.NewQuery(rail, tx).
					Table(TableTicketEdit).
					Eq("record_id", p.RecordId).
					Set("payload", row.Payload).
					Set("edited_at", row.EditedAt).
					UpdateAny(); err != nil {
					return errs.Wrapf(err, "failed to update ticket edit %s", p.RecordId)
				}
				entry, err = toEntry(rail, tx, row)
				return err
			}
			if err := dbquery.NewQuery(rail, tx).
				Table(TableTicketEdit).
				Eq("record_id", existingByTicket.RecordId).
				DeleteAny(); err != nil {
				return errs.Wrapf(err, "failed to replace ticket edit %s", existingByTicket.RecordId)
			}
		}
		if existingByRecord != nil {
			if err := dbquery.NewQuery(rail, tx).
				Table(TableTicketEdit).
				Eq("record_id", p.RecordId).
				Set("ticket_record_id", p.TicketId).
				Set("payload", row.Payload).
				Set("edited_at", row.EditedAt).
				UpdateAny(); err != nil {
				return errs.Wrapf(err, "failed to update ticket edit %s", p.RecordId)
			}
			entry, err = toEntry(rail, tx, row)
			return err
		}
		if _, err := dbquery.NewQuery(rail, tx).Table(TableTicketEdit).Create(&row); err != nil {
			return errs.Wrapf(err, "failed to create ticket edit %s", p.RecordId)
		}
		entry, err = toEntry(rail, tx, row)
		return err
	})
	if err != nil {
		return TicketEditEntry{}, err
	}
	return entry, nil
}

func GetTicketEdit(rail miso.Rail, db *gorm.DB, ticketId string) (*TicketEditEntry, error) {
	row, err := loadByTicket(rail, db, ticketId)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	entry, err := toEntry(rail, db, *row)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func DiscardTicketEdit(rail miso.Rail, db *gorm.DB, recordId string) error {
	return discardUnsavedEdit(rail, db, TableTicketEdit, recordId)
}

type unsavedEditPayloadRow struct {
	Payload string `gorm:"column:payload"`
}

func discardUnsavedEdit(rail miso.Rail, db *gorm.DB, table string, recordId string) error {
	unlock := ticket.LockImageLifecycle()
	defer unlock()
	return db.Transaction(func(tx *gorm.DB) error {
		var row unsavedEditPayloadRow
		n, err := dbquery.NewQuery(rail, tx).
			Table(table).
			Eq("record_id", recordId).
			Scan(&row)
		if err != nil {
			return errs.Wrapf(err, "failed to load %s %s", table, recordId)
		}
		if n < 1 {
			return nil
		}
		if err := dbquery.NewQuery(rail, tx).
			Table(table).
			Eq("record_id", recordId).
			DeleteAny(); err != nil {
			return errs.Wrapf(err, "failed to discard %s %s", table, recordId)
		}
		imageIds, err := payloadImageIds(row.Payload)
		if err != nil {
			return errs.Wrapf(err, "failed to decode %s payload %s", table, recordId)
		}
		if len(imageIds) == 0 {
			return nil
		}
		referenced, err := referencedUnsavedEditImageIds(rail, tx)
		if err != nil {
			return err
		}
		release := make([]string, 0, len(imageIds))
		for _, id := range imageIds {
			if _, ok := referenced[id]; !ok {
				release = append(release, id)
			}
		}
		return ticket.DeleteUnboundImages(rail, tx, release)
	})
}

func payloadImageIds(raw string) ([]string, error) {
	var payload struct {
		ImageIds []string `json:"imageIds"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, err
	}
	return payload.ImageIds, nil
}

func referencedUnsavedEditImageIds(rail miso.Rail, db *gorm.DB) (map[string]struct{}, error) {
	referenced := make(map[string]struct{})
	for _, table := range []string{TableTicketEdit, TableNewTicketEdit} {
		rows := make([]unsavedEditPayloadRow, 0)
		if _, err := dbquery.NewQuery(rail, db).
			Table(table).
			Select("payload").
			Scan(&rows); err != nil {
			return nil, errs.Wrapf(err, "failed to load %s payloads", table)
		}
		for _, row := range rows {
			ids, err := payloadImageIds(row.Payload)
			if err != nil {
				return nil, errs.Wrapf(err, "failed to decode %s payload", table)
			}
			for _, id := range ids {
				referenced[id] = struct{}{}
			}
		}
	}
	return referenced, nil
}

func Sweep(rail miso.Rail, db *gorm.DB, nowMillis int64) error {
	cutoff := nowMillis - RetentionMillis
	unlock := ticket.LockImageLifecycle()
	defer unlock()
	return db.Transaction(func(tx *gorm.DB) error {
		if err := dbquery.NewQuery(rail, tx).
			Table(TableNewTicketEdit).
			Where("edited_at < ?", cutoff).
			DeleteAny(); err != nil {
			return errs.Wrapf(err, "failed to delete expired new ticket edits")
		}
		if err := dbquery.NewQuery(rail, tx).
			Table(TableTicketEdit).
			Where("edited_at < ?", cutoff).
			DeleteAny(); err != nil {
			return errs.Wrapf(err, "failed to delete expired ticket edits")
		}
		if err := dbquery.NewQuery(rail, tx).
			Table(TableTicketEdit).
			Where("ticket_record_id NOT IN (SELECT record_id FROM "+ticket.TableTicket+" WHERE deleted = ? AND status IN ?)",
				false, []string{ticket.StatusDraft, ticket.StatusReady}).
			DeleteAny(); err != nil {
			return errs.Wrapf(err, "failed to delete orphaned ticket edits")
		}
		referenced, err := referencedUnsavedEditImageIds(rail, tx)
		if err != nil {
			return err
		}
		return ticket.DeleteUnboundImagesBefore(rail, tx, cutoff, referenced)
	})
}

func loadTicket(rail miso.Rail, db *gorm.DB, recordId string) (ticket.Ticket, error) {
	var t ticket.Ticket
	n, err := dbquery.NewQuery(rail, db).Table(ticket.TableTicket).Eq("record_id", recordId).Scan(&t)
	if err != nil {
		return ticket.Ticket{}, errs.Wrapf(err, "failed to load ticket %s", recordId)
	}
	if n < 1 {
		return ticket.Ticket{}, errs.NewErrfCode(ticket.ErrCodeTicketNotFound, "Ticket %s not found", recordId)
	}
	return t, nil
}

func loadByTicket(rail miso.Rail, db *gorm.DB, ticketId string) (*ticketEdit, error) {
	var row ticketEdit
	n, err := dbquery.NewQuery(rail, db).Table(TableTicketEdit).Eq("ticket_record_id", ticketId).Scan(&row)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load ticket edit for ticket %s", ticketId)
	}
	if n < 1 {
		return nil, nil
	}
	return &row, nil
}

func loadByRecordId(rail miso.Rail, db *gorm.DB, recordId string) (*ticketEdit, error) {
	var row ticketEdit
	n, err := dbquery.NewQuery(rail, db).Table(TableTicketEdit).Eq("record_id", recordId).Scan(&row)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load ticket edit %s", recordId)
	}
	if n < 1 {
		return nil, nil
	}
	return &row, nil
}

func loadNewByRecordId(rail miso.Rail, db *gorm.DB, recordId string) (*newTicketEdit, error) {
	var row newTicketEdit
	n, err := dbquery.NewQuery(rail, db).Table(TableNewTicketEdit).Eq("record_id", recordId).Scan(&row)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load new ticket edit %s", recordId)
	}
	if n < 1 {
		return nil, nil
	}
	return &row, nil
}

func toEntry(rail miso.Rail, db *gorm.DB, row ticketEdit) (TicketEditEntry, error) {
	var payload ticketEditPayload
	if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		return TicketEditEntry{}, errs.Wrapf(err, "failed to decode ticket edit payload %s", row.RecordId)
	}
	images, err := ticket.ResolveImages(rail, db, payload.ImageIds)
	if err != nil {
		return TicketEditEntry{}, err
	}
	return TicketEditEntry{
		RecordId:              row.RecordId,
		TicketId:              row.TicketRecordId,
		Title:                 payload.Title,
		Home:                  payload.Home,
		Description:           payload.Description,
		Prioritized:           payload.Prioritized,
		Recurrence:            payload.Recurrence,
		RecurrenceWindowStart: payload.RecurrenceWindowStart,
		RecurrenceWindowEnd:   payload.RecurrenceWindowEnd,
		EditedAt:              row.EditedAt,
		Images:                images,
	}, nil
}

func newToEntry(rail miso.Rail, db *gorm.DB, row newTicketEdit) (NewTicketEditEntry, error) {
	var payload newTicketEditPayload
	if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		return NewTicketEditEntry{}, errs.Wrapf(err, "failed to decode new ticket edit payload %s", row.RecordId)
	}
	images, err := ticket.ResolveImages(rail, db, payload.ImageIds)
	if err != nil {
		return NewTicketEditEntry{}, err
	}
	return NewTicketEditEntry{
		RecordId:              row.RecordId,
		Title:                 payload.Title,
		Home:                  payload.Home,
		Description:           payload.Description,
		Status:                payload.Status,
		FollowUpOf:            payload.FollowUpOf,
		Recurrence:            payload.Recurrence,
		RecurrenceWindowStart: payload.RecurrenceWindowStart,
		RecurrenceWindowEnd:   payload.RecurrenceWindowEnd,
		EditedAt:              row.EditedAt,
		Images:                images,
	}, nil
}

func normalizeImageIds(ids []string) []string {
	if ids == nil {
		return make([]string, 0)
	}
	return ids
}

func validateNewTicketEdit(recordId, title, home, status string, hasImages bool, hasRecurrence bool) error {
	if err := validateRecordId(recordId); err != nil {
		return err
	}
	if !hasImages && title == "" {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Title is required")
	}
	if err := validateTitleHomeLengths(title, home); err != nil {
		return err
	}
	if !creatableStatus(status) {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Status %q is not creatable", status)
	}
	if hasRecurrence && status != ticket.StatusDraft {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Recurrence requires draft status")
	}
	return nil
}

func creatableStatus(status string) bool {
	for _, s := range ticket.Statuses() {
		if s.Value == status {
			return s.Creatable
		}
	}
	return false
}

func validateRecordId(recordId string) error {
	if !ticket.IsValidRecordId(recordId) {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, ticket.RecordIdFormatMessage())
	}
	return nil
}

func validateTitleHomeLengths(title, home string) error {
	if utf8.RuneCountInString(title) > ticket.MaxTitleLen {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Title must be at most %d characters", ticket.MaxTitleLen)
	}
	if utf8.RuneCountInString(home) > ticket.MaxHomeLen {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Home must be at most %d characters", ticket.MaxHomeLen)
	}
	return nil
}

func validateTicketEdit(recordId, title, home string) error {
	if err := validateRecordId(recordId); err != nil {
		return err
	}
	return validateTitleHomeLengths(title, home)
}
