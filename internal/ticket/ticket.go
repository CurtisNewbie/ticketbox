package ticket

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/paging"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"github.com/curtisnewbie/miso/util/syncx"
	"gorm.io/gorm"
)

const TableTicket = "ticket"

const (
	StatusDraft    = "draft"
	StatusReady    = "ready"
	StatusFollowed = "followed"
	StatusDone     = "done"
	StatusClosed   = "closed"
)

const (
	RecurrenceDaily   = "daily"
	RecurrenceWeekly  = "weekly"
	RecurrenceMonthly = "monthly"
)

const (
	statusRankReady    = "1"
	statusRankFollowed = "2"
	statusRankDraft    = "3"
	statusRankDone     = "4"
	statusRankClosed   = "5"
	statusRankOther    = "6"
)

const activeListStatusOrder = "CASE ticket.status" +
	" WHEN '" + StatusReady + "' THEN " + statusRankReady +
	" WHEN '" + StatusFollowed + "' THEN " + statusRankFollowed +
	" WHEN '" + StatusDraft + "' THEN " + statusRankDraft +
	" WHEN '" + StatusDone + "' THEN " + statusRankDone +
	" WHEN '" + StatusClosed + "' THEN " + statusRankClosed +
	" ELSE " + statusRankOther + " END"

const (
	MaxTitleLen = 512
	MaxHomeLen  = 512

	DefaultSize = paging.DefaultSize
	MaxSize     = paging.MaxSize
)

const (
	RecordIdLen      = 27
	recordIdPrefix   = '2'
	recordIdAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
)

const (
	ErrCodeValidationFailed  = "VALIDATION_FAILED"
	ErrCodeInvalidTransition = "INVALID_TRANSITION"
	ErrCodeTicketNotFound    = "TICKET_NOT_FOUND"
	ErrCodeTicketReadOnly    = "TICKET_READ_ONLY"
	ErrCodeCommentNotFound   = "COMMENT_NOT_FOUND"
)

type Status struct {
	Value     string `json:"value"`
	Label     string `json:"label"`
	Creatable bool   `json:"creatable"`
	Remark    bool   `json:"remark"`
	Default   bool   `json:"default"`
}

// statusSpec is the one place each status's label, its creatable/editable flags, whether a move to
// it carries a remark, and its legal targets are stated.
type statusSpec struct {
	value     string
	label     string
	creatable bool
	editable  bool
	remark    bool
	isDefault bool
	next      []string
}

var statusTable = []statusSpec{
	{value: StatusDraft, label: "Draft", creatable: true, editable: true, next: []string{StatusReady, StatusClosed}},
	{value: StatusReady, label: "Ready", creatable: true, editable: true, isDefault: true, next: []string{StatusFollowed, StatusDraft, StatusClosed}},
	{value: StatusFollowed, label: "Followed", remark: true, next: []string{StatusDone, StatusReady, StatusDraft, StatusClosed}},
	{value: StatusDone, label: "Done", remark: true},
	{value: StatusClosed, label: "Closed", next: []string{StatusDraft}},
}

var recurringStatusNext = map[string][]string{
	StatusDraft:    {StatusFollowed, StatusClosed},
	StatusFollowed: {StatusDraft, StatusClosed},
	StatusClosed:   {StatusDraft},
}

func nextStatusesOf(t Ticket) []string {
	if t.Recurrence != "" {
		return recurringStatusNext[t.Status]
	}
	spec, _ := statusSpecOf(t.Status)
	return spec.next
}

type RecurrenceValues struct {
	Preset      string
	Weekday     int
	MonthDay    int
	StartTime   int
	EndTime     int
	WindowStart int64
	WindowEnd   int64
}

const minutesPerDay = 24 * 60

func ResolveRecurrence(preset string, weekday, monthDay int, startTime, endTime string) (RecurrenceValues, error) {
	preset = strings.TrimSpace(preset)
	if preset == "" {
		return RecurrenceValues{}, nil
	}
	switch preset {
	case RecurrenceDaily:
		if weekday != 0 || monthDay != 0 {
			return RecurrenceValues{}, validationErr("Recurrence weekday and month day must be 0 for daily")
		}
	case RecurrenceWeekly:
		if weekday < 1 || weekday > 7 {
			return RecurrenceValues{}, validationErr("Recurrence weekday must be 1 (Monday) to 7 (Sunday)")
		}
		if monthDay != 0 {
			return RecurrenceValues{}, validationErr("Recurrence month day must be 0 for weekly")
		}
	case RecurrenceMonthly:
		if monthDay < 1 || monthDay > 31 {
			return RecurrenceValues{}, validationErr("Recurrence month day must be 1 to 31")
		}
		if weekday != 0 {
			return RecurrenceValues{}, validationErr("Recurrence weekday must be 0 for monthly")
		}
	default:
		return RecurrenceValues{}, validationErr("Recurrence must be daily, weekly or monthly")
	}
	start, ok := parseRecurrenceTime(startTime)
	if !ok {
		return RecurrenceValues{}, validationErr("Recurrence start time must be HH:MM")
	}
	end, ok := parseRecurrenceTime(endTime)
	if !ok {
		return RecurrenceValues{}, validationErr("Recurrence end time must be HH:MM")
	}
	if end <= start {
		return RecurrenceValues{}, validationErr("Recurrence end time must be after start time")
	}
	return RecurrenceValues{Preset: preset, Weekday: weekday, MonthDay: monthDay, StartTime: start, EndTime: end}, nil
}

func parseRecurrenceTime(value string) (int, bool) {
	value = strings.TrimSpace(value)
	if len(value) != 5 || value[2] != ':' {
		return 0, false
	}
	hour, ok := twoDigitNumber(value[0:2])
	if !ok {
		return 0, false
	}
	minute, ok := twoDigitNumber(value[3:5])
	if !ok {
		return 0, false
	}
	if hour > 23 || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}

func twoDigitNumber(value string) (int, bool) {
	if len(value) != 2 || value[0] < '0' || value[0] > '9' || value[1] < '0' || value[1] > '9' {
		return 0, false
	}
	return int(value[0]-'0')*10 + int(value[1]-'0'), true
}

func FormatRecurrenceTime(minutes int) string {
	if minutes < 0 || minutes >= minutesPerDay {
		minutes = 0
	}
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

func StoredRecurrenceMonthDay(t Ticket) int {
	if t.Recurrence != RecurrenceMonthly {
		return 0
	}
	return t.RecurrenceAnchorDay
}

func isoWeekday(t time.Time) int {
	weekday := int(t.Weekday())
	if weekday == 0 {
		return 7
	}
	return weekday
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func NextRecurrenceWindow(v RecurrenceValues, now time.Time) (startMillis, endMillis int64) {
	if v.Preset == "" {
		return 0, 0
	}
	local := now.In(time.Local)
	nowMillis := local.UnixMilli()
	candidate := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.Local)
	switch v.Preset {
	case RecurrenceDaily:
		for {
			startMillis, endMillis = recurrenceWindowMillis(candidate, v.StartTime, v.EndTime)
			if endMillis >= nowMillis {
				return startMillis, endMillis
			}
			candidate = candidate.AddDate(0, 0, 1)
		}
	case RecurrenceWeekly:
		candidate = candidate.AddDate(0, 0, (v.Weekday-isoWeekday(local)+7)%7)
		for {
			startMillis, endMillis = recurrenceWindowMillis(candidate, v.StartTime, v.EndTime)
			if endMillis >= nowMillis {
				return startMillis, endMillis
			}
			candidate = candidate.AddDate(0, 0, 7)
		}
	case RecurrenceMonthly:
		year, month := local.Year(), local.Month()
		for {
			day := v.MonthDay
			if last := daysInMonth(year, month); day > last {
				day = last
			}
			startMillis, endMillis = recurrenceWindowMillis(
				time.Date(year, month, day, 0, 0, 0, 0, time.Local), v.StartTime, v.EndTime)
			if endMillis >= nowMillis {
				return startMillis, endMillis
			}
			month++
			if month > time.December {
				month = time.January
				year++
			}
		}
	default:
		return 0, 0
	}
}

func recurrenceWindowMillis(date time.Time, startMinutes, endMinutes int) (int64, int64) {
	year, month, day := date.Date()
	start := time.Date(year, month, day, startMinutes/60, startMinutes%60, 0, 0, time.Local).UnixMilli()
	end := time.Date(year, month, day, endMinutes/60, endMinutes%60, 0, 0, time.Local).UnixMilli()
	return start, end
}

var agentAttachmentClearingStatuses = []string{StatusDone, StatusReady, StatusClosed, StatusDraft}

func statusSpecOf(status string) (statusSpec, bool) {
	for _, spec := range statusTable {
		if spec.value == status {
			return spec, true
		}
	}
	return statusSpec{}, false
}

func Statuses() []Status {
	statuses := make([]Status, 0, len(statusTable))
	for _, spec := range statusTable {
		statuses = append(statuses, Status{Value: spec.value, Label: spec.label, Creatable: spec.creatable, Remark: spec.remark, Default: spec.isDefault})
	}
	return statuses
}

type Ticket struct {
	// RecordId is generated by the application (idutil.New, 27 characters) and is both the primary
	// key and the public handle; equal timestamps order by it, since those ids increase with time.
	RecordId              string           `json:"recordId" gorm:"primaryKey;size:27"`
	Title                 string           `json:"title" gorm:"not null"`
	Home                  string           `json:"home" gorm:"not null"`
	Description           string           `json:"description" gorm:"not null;default:''"`
	Status                string           `json:"status" gorm:"not null;index:idx_ticket_status_created,priority:1"`
	Prioritized           bool             `json:"prioritized" gorm:"not null;default:false"`
	FollowUpOf            string           `json:"followUpOf" gorm:"not null;default:''"`
	Recurrence            string           `json:"-" gorm:"not null;default:''"`
	RecurrenceWeekday     int              `json:"-" gorm:"not null;default:0"`
	RecurrenceStartTime   int              `json:"-" gorm:"not null;default:0"`
	RecurrenceEndTime     int              `json:"-" gorm:"not null;default:0"`
	RecurrenceWindowStart int64            `json:"-" gorm:"not null;default:0"`
	RecurrenceWindowEnd   int64            `json:"-" gorm:"not null;default:0"`
	RecurrenceAnchorDay   int              `json:"-" gorm:"not null;default:0"`
	FollowedRemark        string           `json:"followedRemark" gorm:"not null;default:''"`
	DoneRemark            string           `json:"doneRemark" gorm:"not null;default:''"`
	TraceId               string           `json:"traceId" gorm:"size:32;not null;default:''"`
	CreatedAt             atom.Time        `json:"createdAt" gorm:"autoCreateTime;index:idx_ticket_status_created,priority:2"`
	CreatedBy             string           `json:"createdBy" gorm:"size:255;not null;default:''"`
	UpdatedAt             atom.Time        `json:"updatedAt" gorm:"autoUpdateTime"`
	UpdatedBy             string           `json:"updatedBy" gorm:"size:255;not null;default:''"`
	Deleted               bool             `json:"deleted" gorm:"not null;default:0"`
	Comments              string           `json:"-" gorm:"type:json;not null;default:'[]'"`
	CommentCount          *int             `json:"-" gorm:"column:comment_count"`
	LastReadCommentCount  *int             `json:"-" gorm:"column:last_read_comment_count"`
	AgentSpawnId          *string          `json:"-" gorm:"size:27;index"`
	AgentAttachment       *AgentAttachment `json:"-" gorm:"-"`
	AgentChatSessionId    string           `json:"-" gorm:"-"`
}

func (Ticket) TableName() string {
	return TableTicket
}

type Entry struct {
	RecordId              string           `json:"id"`
	Title                 string           `json:"title"`
	Home                  string           `json:"home"`
	Description           string           `json:"description"`
	Status                string           `json:"status"`
	Prioritized           bool             `json:"prioritized"`
	FollowUpOf            string           `json:"followUpOf"`
	Recurrence            string           `json:"recurrence"`
	RecurrenceWeekday     int              `json:"recurrenceWeekday"`
	RecurrenceMonthDay    int              `json:"recurrenceMonthDay"`
	RecurrenceStartTime   string           `json:"recurrenceStartTime"`
	RecurrenceEndTime     string           `json:"recurrenceEndTime"`
	RecurrenceWindowStart int64            `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64            `json:"recurrenceWindowEnd"`
	FollowedRemark        string           `json:"followedRemark"`
	DoneRemark            string           `json:"doneRemark"`
	CreatedAt             atom.Time        `json:"createdAt"`
	UpdatedAt             atom.Time        `json:"updatedAt"`
	Editable              bool             `json:"editable"`
	Deletable             bool             `json:"deletable"`
	Restorable            bool             `json:"restorable"`
	NextStatuses          []string         `json:"nextStatuses"`
	Images                []TicketImage    `json:"images"`
	UnreadCommentCount    int              `json:"unreadCommentCount"`
	AgentAttachment       *AgentAttachment `json:"agentAttachment"`
	AgentChatSessionId    string           `json:"agentChatSessionId"`
	AgentSpawnId          string           `json:"-"`
}

type Comment struct {
	Id          string        `json:"id"`
	Content     string        `json:"content"`
	Time        atom.Time     `json:"time"`
	Source      string        `json:"source"`
	SourceLabel string        `json:"sourceLabel"`
	EditedAt    *atom.Time    `json:"editedAt,omitempty"`
	Images      []TicketImage `json:"images"`
}

type storedComment struct {
	Id       string     `json:"id"`
	Content  string     `json:"content"`
	Time     atom.Time  `json:"time"`
	Source   string     `json:"source"`
	EditedAt *atom.Time `json:"editedAt,omitempty"`
}

const (
	CommentSourceAgent = "agent"
	CommentSourceUser  = "user"
)

var commentSourceLabels = map[string]string{
	CommentSourceAgent: "Agent",
	CommentSourceUser:  "User",
}

func commentSourceLabel(source string) string {
	if label, ok := commentSourceLabels[source]; ok {
		return label
	}
	return source
}

func AutoMigrate(db *gorm.DB) error {
	// GORM's prepared SELECT * keeps the pre-ALTER column list after AutoMigrate adds a column.
	if prepared, ok := db.ConnPool.(*gorm.PreparedStmtDB); ok {
		defer prepared.Close()
	}
	if err := db.AutoMigrate(&Ticket{}); err != nil {
		return errs.Wrapf(err, "failed to migrate ticket table")
	}
	if err := db.AutoMigrate(&ticketImageRow{}); err != nil {
		return errs.Wrapf(err, "failed to migrate ticket_image table")
	}
	if err := db.AutoMigrate(&AgentSpawn{}); err != nil {
		return errs.Wrapf(err, "failed to migrate agent_spawn table")
	}
	if err := db.AutoMigrate(&AgentChat{}); err != nil {
		return errs.Wrapf(err, "failed to migrate agent_chat table")
	}
	if err := db.AutoMigrate(&AgentChatRepo{}); err != nil {
		return errs.Wrapf(err, "failed to migrate agent_chat_repo table")
	}
	if err := db.AutoMigrate(&AgentChatCommandMessage{}); err != nil {
		return errs.Wrapf(err, "failed to migrate agent_chat_command_message table")
	}
	linkTableExisted := db.Migrator().HasTable(&AgentChatTicketLink{})
	if err := db.AutoMigrate(&AgentChatTicketLink{}); err != nil {
		return errs.Wrapf(err, "failed to migrate agent_chat_ticket_link table")
	}
	if err := backfillRecurrenceTimes(miso.EmptyRail(), db); err != nil {
		return err
	}
	if err := backfillCommentCounts(miso.EmptyRail(), db); err != nil {
		return err
	}
	if err := backfillCommentIdentity(miso.EmptyRail(), db); err != nil {
		return err
	}
	if linkTableExisted {
		return nil
	}
	return backfillAgentChatTicketLinks(miso.EmptyRail(), db)
}

func backfillRecurrenceTimes(rail miso.Rail, db *gorm.DB) error {
	type legacyRow struct {
		RecordId              string `gorm:"column:record_id"`
		Recurrence            string `gorm:"column:recurrence"`
		RecurrenceWindowStart int64  `gorm:"column:recurrence_window_start"`
		RecurrenceWindowEnd   int64  `gorm:"column:recurrence_window_end"`
	}
	return db.Transaction(func(tx *gorm.DB) error {
		rows := make([]legacyRow, 0)
		if _, err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Select("record_id, recurrence, recurrence_window_start, recurrence_window_end").
			Where("recurrence != '' AND recurrence_end_time = 0 AND recurrence_window_start > 0 AND recurrence_window_end > recurrence_window_start").
			Scan(&rows); err != nil {
			return errs.Wrapf(err, "failed to load tickets for recurrence time backfill")
		}
		for _, row := range rows {
			start := time.UnixMilli(row.RecurrenceWindowStart).In(time.Local)
			end := time.UnixMilli(row.RecurrenceWindowEnd).In(time.Local)
			startMinutes := start.Hour()*60 + start.Minute()
			endMinutes := end.Hour()*60 + end.Minute()
			if endMinutes <= startMinutes {
				continue
			}
			weekday := 0
			if row.Recurrence == RecurrenceWeekly {
				weekday = isoWeekday(start)
			}
			if err := dbquery.NewQuery(rail, tx).
				Table(TableTicket).
				Eq("record_id", row.RecordId).
				NotInsertModelFields().
				Set("recurrence_weekday", weekday).
				Set("recurrence_start_time", startMinutes).
				Set("recurrence_end_time", endMinutes).
				UpdateAny(); err != nil {
				return errs.Wrapf(err, "failed to backfill recurrence times of ticket %s", row.RecordId)
			}
		}
		return nil
	})
}

func backfillCommentCounts(rail miso.Rail, db *gorm.DB) error {
	type legacyRow struct {
		RecordId string `gorm:"column:record_id"`
		Comments string `gorm:"column:comments"`
	}
	return db.Transaction(func(tx *gorm.DB) error {
		rows := make([]legacyRow, 0)
		if _, err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Select("record_id, comments").
			Where("comment_count IS NULL OR last_read_comment_count IS NULL").
			Scan(&rows); err != nil {
			return errs.Wrapf(err, "failed to load tickets for comment count backfill")
		}
		for _, row := range rows {
			comments, err := decodeComments(row.Comments)
			if err != nil {
				return err
			}
			count := len(comments)
			if err := dbquery.NewQuery(rail, tx).
				Table(TableTicket).
				Eq("record_id", row.RecordId).
				NotInsertModelFields().
				Set("comment_count", count).
				Set("last_read_comment_count", count).
				UpdateAny(); err != nil {
				return errs.Wrapf(err, "failed to backfill comment counts of ticket %s", row.RecordId)
			}
		}
		return nil
	})
}

func backfillCommentIdentity(rail miso.Rail, db *gorm.DB) error {
	type legacyRow struct {
		RecordId string `gorm:"column:record_id"`
		Comments string `gorm:"column:comments"`
	}
	return db.Transaction(func(tx *gorm.DB) error {
		rows := make([]legacyRow, 0)
		if _, err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Select("record_id, comments").
			Where("comments IS NOT NULL AND comments != '' AND comments != '[]'").
			Scan(&rows); err != nil {
			return errs.Wrapf(err, "failed to load tickets for comment identity backfill")
		}
		for _, row := range rows {
			comments, err := decodeComments(row.Comments)
			if err != nil {
				return err
			}
			changed := false
			for i := range comments {
				if comments[i].Id == "" {
					comments[i].Id = idutil.New()
					changed = true
				}
				if comments[i].Source == "" {
					comments[i].Source = CommentSourceAgent
					changed = true
				}
			}
			if !changed {
				continue
			}
			encoded, err := encodeComments(comments)
			if err != nil {
				return errs.Wrapf(err, "failed to encode comments of ticket %s", row.RecordId)
			}
			if err := dbquery.NewQuery(rail, tx).
				Table(TableTicket).
				Eq("record_id", row.RecordId).
				NotInsertModelFields().
				Set("comments", encoded).
				UpdateAny(); err != nil {
				return errs.Wrapf(err, "failed to backfill comment identity of ticket %s", row.RecordId)
			}
		}
		return nil
	})
}

type CreateParam struct {
	Title               string
	Home                string
	Description         string
	Status              string
	ImageIds            []string
	FollowUpOf          string
	Recurrence          string
	RecurrenceWeekday   int
	RecurrenceMonthDay  int
	RecurrenceStartTime string
	RecurrenceEndTime   string
}

func Create(rail miso.Rail, db *gorm.DB, p CreateParam) (Entry, error) {
	recurrence, err := ResolveRecurrence(p.Recurrence, p.RecurrenceWeekday, p.RecurrenceMonthDay, p.RecurrenceStartTime, p.RecurrenceEndTime)
	if err != nil {
		return Entry{}, err
	}
	now := atom.Now()
	windowStart, windowEnd := NextRecurrenceWindow(recurrence, now.Time)
	zero := 0
	t := Ticket{
		RecordId:              idutil.New(),
		Title:                 strings.TrimSpace(p.Title),
		Home:                  strings.TrimSpace(p.Home),
		Description:           strings.TrimSpace(p.Description),
		Status:                p.Status,
		FollowUpOf:            strings.TrimSpace(p.FollowUpOf),
		Recurrence:            recurrence.Preset,
		RecurrenceWeekday:     recurrence.Weekday,
		RecurrenceStartTime:   recurrence.StartTime,
		RecurrenceEndTime:     recurrence.EndTime,
		RecurrenceWindowStart: windowStart,
		RecurrenceWindowEnd:   windowEnd,
		RecurrenceAnchorDay:   recurrence.MonthDay,
		CreatedAt:             now,
		UpdatedAt:             now,
		CommentCount:          &zero,
		LastReadCommentCount:  &zero,
	}
	if err := validateNewTicket(t); err != nil {
		return Entry{}, err
	}
	if err := validateActiveHome(rail, db, t.Home); err != nil {
		return Entry{}, err
	}
	if len(p.ImageIds) > 0 {
		unlockImages := LockImageLifecycle()
		defer unlockImages()
	}
	unlock := ticketLocks.Lock(t.RecordId)
	defer unlock()

	images := make([]TicketImage, 0, len(p.ImageIds))
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := validatePreviousTicket(rail, tx, t.FollowUpOf); err != nil {
			return err
		}
		if err := validateImageIds(p.ImageIds); err != nil {
			return err
		}
		loaded, err := validateAndLoadImages(rail, tx, p.ImageIds, "")
		if err != nil {
			return err
		}
		if _, err := dbquery.NewQuery(rail, tx).Table(TableTicket).Create(&t); err != nil {
			return errs.Wrapf(err, "failed to create ticket")
		}
		attached, err := attachImages(rail, tx, t.RecordId, p.ImageIds, loaded, now)
		if err != nil {
			return err
		}
		images = attached
		return nil
	})
	if err != nil {
		return Entry{}, err
	}
	notifyTicketChanged()
	return toEntry(t, images), nil
}

func Transition(rail miso.Rail, db *gorm.DB, recordId string, target string, remark string) (Entry, error) {
	targetSpec, ok := statusSpecOf(target)
	if !ok {
		return Entry{}, validationErr("Unknown status %q", target)
	}
	remark = strings.TrimSpace(remark)
	if remark != "" && !targetSpec.remark {
		return Entry{}, validationErr("Remark is only allowed when moving to followed or done")
	}
	unlock := ticketLocks.Lock(recordId)
	defer unlock()

	t, err := loadTicket(rail, db, recordId)
	if err != nil {
		return Entry{}, err
	}
	if err := ensureChangeable(t, moveStatus); err != nil {
		return Entry{}, err
	}
	if !slices.Contains(nextStatusesOf(t), target) {
		// A closed ticket is read-only for status changes; only reopening to draft may proceed.
		if t.Status == StatusClosed {
			return Entry{}, readOnlyErr(t)
		}
		return Entry{}, errs.NewErrfCode(ErrCodeInvalidTransition, "Cannot change status from %s to %s", t.Status, target)
	}
	now := atom.Now()
	clearAttachment := clearsAgentAttachmentOnStatus(target)
	storedSession := ""
	if clearAttachment {
		storedSession, err = storedAgentSessionId(rail, db, t.AgentSpawnId)
		if err != nil {
			return Entry{}, err
		}
	}
	oldLinkSession, err := FindAgentChatSessionId(rail, db, t.RecordId)
	if err != nil {
		return Entry{}, err
	}
	newLinkSession := oldLinkSession
	remarkSession := ""
	if target == StatusFollowed {
		remarkSession = RemarkSessionId(remark)
		if remarkSession != "" {
			newLinkSession = remarkSession
		}
	}
	beforeRemarkSession := remarkAttachmentSessionId(t)
	afterTransition := t
	afterTransition.Status = target
	if target == StatusFollowed {
		afterTransition.FollowedRemark = remark
	}
	if clearAttachment {
		afterTransition.AgentSpawnId = nil
	}
	afterRemarkSession := remarkAttachmentSessionId(afterTransition)
	images, cleared, err := updateTicketWithAttachmentClear(rail, db, &t, clearAttachment, func(q *dbquery.Query) *dbquery.Query {
		update := q.Set("status", target).Set("updated_at", now)
		return applyRemark(update, &t, target, remark)
	}, func(tx *gorm.DB) error {
		if remarkSession == "" {
			return nil
		}
		return setAgentChatLink(rail, tx, t.RecordId, remarkSession)
	}, "failed to update status of ticket %s")
	if err != nil {
		return Entry{}, err
	}
	change := agentAttachmentChange{
		ticketId:            t.RecordId,
		storedSession:       storedSession,
		beforeRemarkSession: beforeRemarkSession,
		afterRemarkSession:  afterRemarkSession,
		beforeLinkSession:   oldLinkSession,
		afterLinkSession:    newLinkSession,
		cleared:             cleared,
	}
	if change.changed() {
		notifyAgentAttachmentSessionChange(change)
	}
	t.Status = target
	t.AgentChatSessionId = newLinkSession
	t.UpdatedAt = now
	return toEntry(t, images), nil
}

type agentAttachmentChange struct {
	ticketId            string
	storedSession       string
	beforeRemarkSession string
	afterRemarkSession  string
	beforeLinkSession   string
	afterLinkSession    string
	cleared             bool
}

func (c agentAttachmentChange) changed() bool {
	return c.cleared ||
		c.beforeRemarkSession != c.afterRemarkSession ||
		c.beforeLinkSession != c.afterLinkSession
}

func notifyAgentAttachmentSessionChange(c agentAttachmentChange) {
	NotifyAgentAttachmentsChanged([]string{c.ticketId})
	chatSessionIds := make([]string, 0, 5)
	if c.cleared {
		chatSessionIds = appendUnique(chatSessionIds, c.storedSession)
	}
	if c.beforeRemarkSession != c.afterRemarkSession {
		chatSessionIds = appendUnique(chatSessionIds, c.beforeRemarkSession, c.afterRemarkSession)
	}
	if c.beforeLinkSession != c.afterLinkSession {
		chatSessionIds = appendUnique(chatSessionIds, c.beforeLinkSession, c.afterLinkSession)
	}
	NotifyAgentChatsChanged(chatSessionIds)
}

func updateTicketWithAttachmentClear(rail miso.Rail, db *gorm.DB, t *Ticket, clearAttachment bool, buildUpdate func(*dbquery.Query) *dbquery.Query, afterUpdate func(*gorm.DB) error, failureMsg string) ([]TicketImage, bool, error) {
	clearedSpawnId := ""
	if clearAttachment && t.AgentSpawnId != nil && *t.AgentSpawnId != "" {
		clearedSpawnId = *t.AgentSpawnId
	}
	var images []TicketImage
	err := db.Transaction(func(tx *gorm.DB) error {
		update := buildUpdate(dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", t.RecordId))
		if clearedSpawnId != "" {
			update = update.Set("agent_spawn_id", nil)
		}
		if err := update.UpdateAny(); err != nil {
			return errs.Wrapf(err, failureMsg, t.RecordId)
		}
		if afterUpdate != nil {
			if err := afterUpdate(tx); err != nil {
				return err
			}
		}
		if clearedSpawnId != "" {
			if err := deleteOrphanAgentSpawn(rail, tx, clearedSpawnId); err != nil {
				return err
			}
		}
		var loadErr error
		images, loadErr = loadTicketImages(rail, tx, t.RecordId)
		return loadErr
	})
	if err != nil {
		return nil, false, err
	}
	cleared := clearedSpawnId != ""
	if cleared {
		t.AgentSpawnId = nil
		t.AgentAttachment = nil
	}
	notifyTicketChanged()
	return images, cleared, nil
}

// applyRemark writes the note to the column its target owns and to the entry being returned; a
// target without a remark column is left alone, so leaving followed keeps its note.
func applyRemark(q *dbquery.Query, t *Ticket, target string, remark string) *dbquery.Query {
	switch target {
	case StatusFollowed:
		t.FollowedRemark = remark
		return q.Set("followed_remark", remark)
	case StatusDone:
		t.DoneRemark = remark
		return q.Set("done_remark", remark)
	}
	return q
}

type UpdateParam struct {
	RecordId            string
	Title               string
	Home                string
	Description         string
	Prioritized         *bool
	ImageIds            []string
	Recurrence          string
	RecurrenceWeekday   int
	RecurrenceMonthDay  int
	RecurrenceStartTime string
	RecurrenceEndTime   string
}

func Update(rail miso.Rail, db *gorm.DB, p UpdateParam) (Entry, error) {
	title := strings.TrimSpace(p.Title)
	home := strings.TrimSpace(p.Home)
	description := strings.TrimSpace(p.Description)
	if err := validateFields(title, home); err != nil {
		return Entry{}, err
	}
	recurrence, err := ResolveRecurrence(p.Recurrence, p.RecurrenceWeekday, p.RecurrenceMonthDay, p.RecurrenceStartTime, p.RecurrenceEndTime)
	if err != nil {
		return Entry{}, err
	}
	if p.ImageIds != nil {
		unlockImages := LockImageLifecycle()
		defer unlockImages()
	}
	unlock := ticketLocks.Lock(p.RecordId)
	defer unlock()

	t, err := loadTicket(rail, db, p.RecordId)
	if err != nil {
		return Entry{}, err
	}
	if err := EnsureEditable(t); err != nil {
		return Entry{}, err
	}
	scheduleChanged := recurrence.Preset != t.Recurrence ||
		recurrence.Weekday != t.RecurrenceWeekday ||
		recurrence.MonthDay != StoredRecurrenceMonthDay(t) ||
		recurrence.StartTime != t.RecurrenceStartTime ||
		recurrence.EndTime != t.RecurrenceEndTime
	if t.Status != StatusDraft && scheduleChanged {
		return Entry{}, readOnlyErr(t)
	}
	if home != t.Home {
		if err := validateActiveHome(rail, db, home); err != nil {
			return Entry{}, err
		}
	}
	if p.ImageIds != nil {
		if err := validateImageIds(p.ImageIds); err != nil {
			return Entry{}, err
		}
	}
	now := atom.Now()
	windowStart, windowEnd := t.RecurrenceWindowStart, t.RecurrenceWindowEnd
	anchorDay := t.RecurrenceAnchorDay
	if scheduleChanged {
		windowStart, windowEnd = NextRecurrenceWindow(recurrence, now.Time)
		anchorDay = recurrence.MonthDay
	}
	var images []TicketImage
	err = db.Transaction(func(tx *gorm.DB) error {
		var ids []string
		var loaded map[string]ticketImageMetaRow
		if p.ImageIds != nil {
			ids = p.ImageIds
			loaded, err = validateAndLoadImages(rail, tx, ids, p.RecordId)
			if err != nil {
				return err
			}
		}
		update := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", p.RecordId).
			Set("title", title).
			Set("home", home).
			Set("description", description).
			Set("recurrence", recurrence.Preset).
			Set("recurrence_weekday", recurrence.Weekday).
			Set("recurrence_start_time", recurrence.StartTime).
			Set("recurrence_end_time", recurrence.EndTime).
			Set("recurrence_window_start", windowStart).
			Set("recurrence_window_end", windowEnd).
			Set("recurrence_anchor_day", anchorDay).
			Set("updated_at", now)
		if p.Prioritized != nil {
			update = update.Set("prioritized", *p.Prioritized)
		}
		if err := update.UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to update ticket %s", p.RecordId)
		}
		if p.ImageIds != nil {
			if err := applyTicketImages(rail, tx, p.RecordId, ids, loaded, now); err != nil {
				return err
			}
		}
		images, err = loadTicketImages(rail, tx, p.RecordId)
		return err
	})
	if err != nil {
		return Entry{}, err
	}
	notifyTicketChanged()
	t.Title, t.Home, t.Description = title, home, description
	t.Recurrence = recurrence.Preset
	t.RecurrenceWeekday = recurrence.Weekday
	t.RecurrenceStartTime = recurrence.StartTime
	t.RecurrenceEndTime = recurrence.EndTime
	t.RecurrenceWindowStart = windowStart
	t.RecurrenceWindowEnd = windowEnd
	t.RecurrenceAnchorDay = anchorDay
	if p.Prioritized != nil {
		t.Prioritized = *p.Prioritized
	}
	linkSession, err := FindAgentChatSessionId(rail, db, p.RecordId)
	if err != nil {
		return Entry{}, err
	}
	t.AgentChatSessionId = linkSession
	t.UpdatedAt = now
	return toEntry(t, images), nil
}

// EnsureEditable reports TICKET_READ_ONLY unless the ticket accepts field edits: draft or
// ready, and not deleted.
func EnsureEditable(t Ticket) error {
	return ensureChangeable(t, editFields)
}

// changeKind selects which read-only rule a change follows.
type changeKind int

const (
	editFields changeKind = iota
	moveStatus
)

// ensureChangeable reports TICKET_READ_ONLY unless the ticket accepts the change: nothing changes
// once deleted, a field edit needs an editable status, a status move needs a legal target.
func ensureChangeable(t Ticket, kind changeKind) error {
	spec, _ := statusSpecOf(t.Status)
	changeable := spec.editable
	if kind == moveStatus {
		changeable = len(nextStatusesOf(t)) > 0
	}
	if t.Deleted || !changeable {
		return readOnlyErr(t)
	}
	return nil
}

func readOnlyErr(t Ticket) error {
	if t.Deleted {
		return errs.NewErrfCode(ErrCodeTicketReadOnly, "Ticket %s is deleted", t.RecordId)
	}
	return errs.NewErrfCode(ErrCodeTicketReadOnly, "Ticket %s is read only in status %s", t.RecordId, t.Status)
}

// loadTicket reads the ticket by its record id, mapping a missing row to TICKET_NOT_FOUND.
func loadTicket(rail miso.Rail, db *gorm.DB, recordId string) (Ticket, error) {
	var t Ticket
	n, err := dbquery.NewQuery(rail, db).Table(TableTicket).Eq("record_id", recordId).Scan(&t)
	if err != nil {
		return Ticket{}, errs.Wrapf(err, "failed to load ticket %s", recordId)
	}
	if n < 1 {
		return Ticket{}, errs.NewErrfCode(ErrCodeTicketNotFound, "Ticket %s not found", recordId)
	}
	return t, nil
}

func Get(rail miso.Rail, db *gorm.DB, recordId string) (Entry, error) {
	id := strings.TrimSpace(recordId)
	if err := validateTicketRecordId(id); err != nil {
		return Entry{}, err
	}
	t, err := loadTicket(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	t.AgentChatSessionId, err = FindAgentChatSessionId(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	images, err := loadTicketImages(rail, db, id)
	if err != nil {
		return Entry{}, err
	}
	return toEntry(t, images), nil
}

// Delete flags a ticket from any status, leaving its row and status untouched. Flagging an already
// flagged ticket is a no-op.
func Delete(rail miso.Rail, db *gorm.DB, recordId string) (Entry, error) {
	return setDeleted(rail, db, recordId, true)
}

// Restore clears a ticket's delete flag, keeping its status. Restoring a ticket that is not flagged
// is a no-op.
func Restore(rail miso.Rail, db *gorm.DB, recordId string) (Entry, error) {
	return setDeleted(rail, db, recordId, false)
}

func setDeleted(rail miso.Rail, db *gorm.DB, recordId string, deleted bool) (Entry, error) {
	unlock := ticketLocks.Lock(recordId)
	defer unlock()

	t, err := loadTicket(rail, db, recordId)
	if err != nil {
		return Entry{}, err
	}
	if t.Deleted == deleted {
		t.AgentChatSessionId, err = FindAgentChatSessionId(rail, db, recordId)
		if err != nil {
			return Entry{}, err
		}
		images, err := loadTicketImages(rail, db, recordId)
		if err != nil {
			return Entry{}, err
		}
		return toEntry(t, images), nil
	}
	now := atom.Now()
	restoreStatus := t.Status
	if !deleted && t.Recurrence != "" {
		restoreStatus = StatusDraft
	}
	storedSession, err := storedAgentSessionId(rail, db, t.AgentSpawnId)
	if err != nil {
		return Entry{}, err
	}
	oldLinkSession, err := FindAgentChatSessionId(rail, db, recordId)
	if err != nil {
		return Entry{}, err
	}
	newLinkSession := oldLinkSession
	if deleted {
		newLinkSession = ""
	}
	beforeRemarkSession := remarkAttachmentSessionId(t)
	afterChange := t
	afterChange.Deleted = deleted
	afterChange.Status = restoreStatus
	afterChange.AgentSpawnId = nil
	afterRemarkSession := remarkAttachmentSessionId(afterChange)
	images, cleared, err := updateTicketWithAttachmentClear(rail, db, &t, true, func(q *dbquery.Query) *dbquery.Query {
		update := q.Set("deleted", deleted).Set("updated_at", now)
		if restoreStatus != t.Status {
			update = update.Set("status", restoreStatus)
		}
		return update
	}, func(tx *gorm.DB) error {
		if !deleted {
			return nil
		}
		return deleteAgentChatLink(rail, tx, recordId)
	}, "failed to update delete flag of ticket %s")
	if err != nil {
		return Entry{}, err
	}
	change := agentAttachmentChange{
		ticketId:            t.RecordId,
		storedSession:       storedSession,
		beforeRemarkSession: beforeRemarkSession,
		afterRemarkSession:  afterRemarkSession,
		beforeLinkSession:   oldLinkSession,
		afterLinkSession:    newLinkSession,
		cleared:             cleared,
	}
	if change.changed() {
		notifyAgentAttachmentSessionChange(change)
	}
	t.Deleted = deleted
	t.Status = restoreStatus
	t.AgentChatSessionId = newLinkSession
	t.UpdatedAt = now
	return toEntry(t, images), nil
}

type ListParam struct {
	Page     int
	Size     int
	Keyword  string
	Home     string
	Statuses []string
}

type ListResult struct {
	Page    int
	Size    int
	Total   int64
	Tickets []Entry
}

func List(rail miso.Rail, db *gorm.DB, p ListParam) (ListResult, error) {
	return list(rail, db, p, false)
}

// ListDeleted lists flagged tickets, sharing List's filters and paging, ordered by creation time.
func ListDeleted(rail miso.Rail, db *gorm.DB, p ListParam) (ListResult, error) {
	return list(rail, db, p, true)
}

func list(rail miso.Rail, db *gorm.DB, p ListParam, deleted bool) (ListResult, error) {
	normPage, normSize, err := paging.Normalize(p.Page, p.Size)
	if err != nil {
		return ListResult{}, err
	}
	p.Page = normPage
	p.Size = normSize
	for _, status := range p.Statuses {
		if !validStatus(status) {
			return ListResult{}, validationErr("Unknown status %q", status)
		}
	}

	applyFilters := func(q *dbquery.Query) *dbquery.Query {
		q = q.Table(TableTicket+" ticket").Eq("ticket.deleted", deleted)
		if p.Keyword != "" {
			like := likePattern(p.Keyword)
			match := `lower(ticket.title) LIKE lower(?) ESCAPE '\' OR lower(ticket.description) LIKE lower(?) ESCAPE '\'`
			args := []any{like, like}
			// A home-filtered listing already picks its repo, so the keyword must not match homes again.
			if p.Home == "" {
				match += ` OR lower(ticket.home) LIKE lower(?) ESCAPE '\'`
				args = append(args, like)
			}
			q = q.Where(match, args...)
		}
		if p.Home != "" {
			q = q.Where(`lower(ticket.home) LIKE lower(?) ESCAPE '\'`, likePattern(p.Home))
		}
		if len(p.Statuses) > 0 {
			q = q.In("ticket.status", p.Statuses)
		}
		return q
	}

	total, err := applyFilters(dbquery.NewQuery(rail, db)).Count()
	if err != nil {
		return ListResult{}, errs.Wrapf(err, "failed to count tickets")
	}

	// Count consumes its query's statement, so the page runs on a fresh one.
	type listRow struct {
		Ticket
		AgentName           *string `gorm:"column:agent_spawn_agent"`
		AgentTmuxSession    *string `gorm:"column:agent_spawn_tmux_session"`
		AgentTmuxWindowName *string `gorm:"column:agent_spawn_tmux_window_name"`
		AgentSessionId      *string `gorm:"column:agent_spawn_session_id"`
		AgentChatSessionId  *string `gorm:"column:agent_chat_session_id"`
	}
	rows := make([]listRow, 0, p.Size)
	page := applyFilters(dbquery.NewQuery(rail, db)).
		Select("ticket.*, spawn.agent AS agent_spawn_agent, spawn.tmux_session AS agent_spawn_tmux_session, spawn.tmux_window_name AS agent_spawn_tmux_window_name, spawn.session_id AS agent_spawn_session_id, link.session_id AS agent_chat_session_id").
		Joins("LEFT JOIN " + TableAgentSpawn + " spawn ON spawn.record_id = ticket.agent_spawn_id").
		Joins("LEFT JOIN " + TableAgentChatTicketLink + " link ON link.ticket_id = ticket.record_id")
	if deleted {
		page = page.OrderDesc("ticket.created_at")
	} else {
		page = page.Order(activeListStatusOrder).OrderDesc("ticket.updated_at")
	}
	if _, err := page.
		OrderDesc("ticket.record_id").
		Offset((p.Page - 1) * p.Size).
		Limit(p.Size).
		Scan(&rows); err != nil {
		return ListResult{}, errs.Wrapf(err, "failed to list tickets")
	}
	tickets := make([]Ticket, 0, len(rows))
	for _, row := range rows {
		t := row.Ticket
		t.AgentChatSessionId = derefString(row.AgentChatSessionId)
		if t.AgentSpawnId != nil && *t.AgentSpawnId != "" && row.AgentName != nil {
			t.AgentAttachment = &AgentAttachment{
				Agent:       *row.AgentName,
				TmuxSession: derefString(row.AgentTmuxSession),
				TmuxWindow:  derefString(row.AgentTmuxWindowName),
				SessionId:   derefString(row.AgentSessionId),
			}
		}
		tickets = append(tickets, t)
	}

	entries := make([]Entry, 0, len(tickets))
	ticketIds := make([]string, 0, len(tickets))
	for _, t := range tickets {
		ticketIds = append(ticketIds, t.RecordId)
	}
	imagesByTicket, err := loadImagesForTickets(rail, db, ticketIds)
	if err != nil {
		return ListResult{}, err
	}
	for _, t := range tickets {
		entries = append(entries, toEntry(t, imagesByTicket[t.RecordId]))
	}
	return ListResult{Page: p.Page, Size: p.Size, Total: total, Tickets: entries}, nil
}

// likePattern escapes LIKE wildcards so the keyword matches literally; case folding happens in SQL.
func likePattern(keyword string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(keyword)
	return "%" + escaped + "%"
}

func validStatus(status string) bool {
	_, ok := statusSpecOf(status)
	return ok
}

func validateNewTicket(t Ticket) error {
	if err := validateFields(t.Title, t.Home); err != nil {
		return err
	}
	spec, _ := statusSpecOf(t.Status)
	if !spec.creatable {
		return validationErr("Status must be %s", creatableStatusList())
	}
	if t.Recurrence != "" && t.Status != StatusDraft {
		return validationErr("Recurrence requires draft status")
	}
	return nil
}

// creatableStatusList names the statuses a new ticket may start in, joined for a message.
func creatableStatusList() string {
	labels := make([]string, 0, len(statusTable))
	for _, spec := range statusTable {
		if spec.creatable {
			labels = append(labels, spec.value)
		}
	}
	return strings.Join(labels, " or ")
}

func validatePreviousTicket(rail miso.Rail, db *gorm.DB, followUpOf string) error {
	if followUpOf == "" {
		return nil
	}
	if err := validateTicketRecordId(followUpOf); err != nil {
		return validationErr("Previous Ticket %s is invalid", followUpOf)
	}
	var previous struct {
		Deleted bool `gorm:"column:deleted"`
	}
	n, err := dbquery.NewQuery(rail, db).Table(TableTicket).Select("deleted").Eq("record_id", followUpOf).Limit(1).Scan(&previous)
	if err != nil {
		return errs.Wrapf(err, "failed to load previous ticket %s", followUpOf)
	}
	if n < 1 {
		return validationErr("Previous Ticket %s does not exist", followUpOf)
	}
	if previous.Deleted {
		return validationErr("Previous Ticket %s is deleted", followUpOf)
	}
	return nil
}

func RecordIdFormatMessage() string {
	return fmt.Sprintf("RecordId must be %d characters: leading %c and %d Crockford base32 characters",
		RecordIdLen, recordIdPrefix, RecordIdLen-1)
}

func IsValidRecordId(id string) bool {
	if len(id) != RecordIdLen || id[0] != recordIdPrefix {
		return false
	}
	for i := 1; i < len(id); i++ {
		if strings.IndexByte(recordIdAlphabet, id[i]) < 0 {
			return false
		}
	}
	return true
}

func validateTicketRecordId(id string) error {
	if id == "" {
		return validationErr("Ticket id is required")
	}
	if !IsValidRecordId(id) {
		return validationErr("Ticket id %q is invalid", id)
	}
	return nil
}

func validateFields(title, home string) error {
	if title == "" {
		return validationErr("Title is required")
	}
	if home == "" {
		return validationErr("Home is required")
	}
	if utf8.RuneCountInString(title) > MaxTitleLen {
		return validationErr("Title must be at most %d characters", MaxTitleLen)
	}
	if utf8.RuneCountInString(home) > MaxHomeLen {
		return validationErr("Home must be at most %d characters", MaxHomeLen)
	}
	return nil
}

func validateActiveHome(rail miso.Rail, db *gorm.DB, home string) error {
	_, found, err := homeoption.FindActiveByExactName(rail, db, home)
	if err != nil {
		return err
	}
	if !found {
		return validationErr("Home must be an active Home Option")
	}
	return nil
}

func validationErr(msg string, args ...any) error {
	return errs.NewErrfCode(ErrCodeValidationFailed, msg, args...)
}

type AppendCommentParam struct {
	RecordId string
	Content  string
	Source   string
	ImageIds []string
}

func AppendComment(rail miso.Rail, db *gorm.DB, recordId string, content string) (Comment, error) {
	return AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: recordId,
		Content:  content,
	})
}

func AppendCommentWithImages(rail miso.Rail, db *gorm.DB, p AppendCommentParam) (Comment, error) {
	recordId := strings.TrimSpace(p.RecordId)
	if recordId == "" {
		return Comment{}, validationErr("Ticket id is required")
	}
	content := strings.TrimSpace(p.Content)
	if content == "" && len(p.ImageIds) == 0 {
		return Comment{}, validationErr("Content is required")
	}
	source := strings.TrimSpace(p.Source)
	if source == "" {
		source = CommentSourceAgent
	}
	if source != CommentSourceAgent && source != CommentSourceUser {
		return Comment{}, validationErr("Unknown comment source %q", source)
	}
	if len(p.ImageIds) > 0 {
		unlockImages := LockImageLifecycle()
		defer unlockImages()
	}
	unlock := ticketLocks.Lock(recordId)
	defer unlock()

	var comment Comment
	err := db.Transaction(func(tx *gorm.DB) error {
		t, err := loadTicket(rail, tx, recordId)
		if err != nil {
			return err
		}
		if t.Deleted {
			return readOnlyErr(t)
		}
		comments, err := decodeComments(t.Comments)
		if err != nil {
			return err
		}
		if err := validateImageIds(p.ImageIds); err != nil {
			return err
		}
		loaded, err := validateAndLoadCommentImages(rail, tx, p.ImageIds, "")
		if err != nil {
			return err
		}
		now := atom.Now()
		comment = Comment{
			Id:          idutil.New(),
			Content:     content,
			Time:        now,
			Source:      source,
			SourceLabel: commentSourceLabel(source),
			Images:      make([]TicketImage, 0),
		}
		if len(p.ImageIds) > 0 {
			attached, err := applyCommentImages(rail, tx, comment.Id, p.ImageIds, loaded, now)
			if err != nil {
				return err
			}
			comment.Images = attached
		}
		comments = slices.Insert(comments, 0, comment)
		encoded, err := encodeComments(comments)
		if err != nil {
			return errs.Wrapf(err, "failed to encode comments of ticket %s", recordId)
		}
		update := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", recordId).
			NotInsertModelFields().
			Set("comments", encoded).
			Set("comment_count", len(comments))
		if source == CommentSourceUser {
			update = update.Set("last_read_comment_count", intValue(t.LastReadCommentCount)+1)
		}
		if err := update.UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to append comment to ticket %s", recordId)
		}
		return nil
	})
	if err != nil {
		return Comment{}, err
	}
	notifyTicketChanged()
	return comment, nil
}

type UpdateCommentParam struct {
	RecordId  string
	CommentId string
	Content   string
	ImageIds  []string
}

func commentNotFoundErr(id string) error {
	return errs.NewErrfCode(ErrCodeCommentNotFound, "Comment %s not found", id)
}

func commentIndex(comments []Comment, id string) int {
	for i := range comments {
		if comments[i].Id == id {
			return i
		}
	}
	return -1
}

func UpdateComment(rail miso.Rail, db *gorm.DB, p UpdateCommentParam) (Comment, error) {
	recordId := strings.TrimSpace(p.RecordId)
	if recordId == "" {
		return Comment{}, validationErr("Ticket id is required")
	}
	commentId := strings.TrimSpace(p.CommentId)
	if commentId == "" {
		return Comment{}, validationErr("Comment id is required")
	}
	content := strings.TrimSpace(p.Content)
	if p.ImageIds != nil {
		unlockImages := LockImageLifecycle()
		defer unlockImages()
	}
	unlock := ticketLocks.Lock(recordId)
	defer unlock()

	var updated Comment
	err := db.Transaction(func(tx *gorm.DB) error {
		t, err := loadTicket(rail, tx, recordId)
		if err != nil {
			return err
		}
		if t.Deleted {
			return readOnlyErr(t)
		}
		comments, err := decodeComments(t.Comments)
		if err != nil {
			return err
		}
		idx := commentIndex(comments, commentId)
		if idx < 0 {
			return commentNotFoundErr(commentId)
		}
		var images []TicketImage
		var loaded map[string]ticketImageMetaRow
		if p.ImageIds != nil {
			if err := validateImageIds(p.ImageIds); err != nil {
				return err
			}
			loaded, err = validateAndLoadCommentImages(rail, tx, p.ImageIds, commentId)
			if err != nil {
				return err
			}
		} else {
			existing, err := loadImagesForComments(rail, tx, []string{commentId})
			if err != nil {
				return err
			}
			images = existing[commentId]
			if images == nil {
				images = make([]TicketImage, 0)
			}
		}
		imageCount := len(images)
		if p.ImageIds != nil {
			imageCount = len(p.ImageIds)
		}
		if content == "" && imageCount == 0 {
			return validationErr("Content is required")
		}
		now := atom.Now()
		if p.ImageIds != nil {
			applied, err := applyCommentImages(rail, tx, commentId, p.ImageIds, loaded, now)
			if err != nil {
				return err
			}
			images = applied
		}
		comment := comments[idx]
		comment.Content = content
		comment.EditedAt = &now
		comment.Images = images
		comments[idx] = comment
		encoded, err := encodeComments(comments)
		if err != nil {
			return errs.Wrapf(err, "failed to encode comments of ticket %s", recordId)
		}
		if err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", recordId).
			NotInsertModelFields().
			Set("comments", encoded).
			UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to update comment on ticket %s", recordId)
		}
		updated = comment
		return nil
	})
	if err != nil {
		return Comment{}, err
	}
	notifyTicketChanged()
	return updated, nil
}

type DeleteCommentParam struct {
	RecordId  string
	CommentId string
}

type DeleteCommentResult struct {
	RecordId           string
	CommentCount       int
	UnreadCommentCount int
}

func DeleteComment(rail miso.Rail, db *gorm.DB, p DeleteCommentParam) (DeleteCommentResult, error) {
	recordId := strings.TrimSpace(p.RecordId)
	if recordId == "" {
		return DeleteCommentResult{}, validationErr("Ticket id is required")
	}
	commentId := strings.TrimSpace(p.CommentId)
	if commentId == "" {
		return DeleteCommentResult{}, validationErr("Comment id is required")
	}
	unlockImages := LockImageLifecycle()
	defer unlockImages()
	unlock := ticketLocks.Lock(recordId)
	defer unlock()

	var result DeleteCommentResult
	err := db.Transaction(func(tx *gorm.DB) error {
		t, err := loadTicket(rail, tx, recordId)
		if err != nil {
			return err
		}
		if t.Deleted {
			return readOnlyErr(t)
		}
		comments, err := decodeComments(t.Comments)
		if err != nil {
			return err
		}
		idx := commentIndex(comments, commentId)
		if idx < 0 {
			return commentNotFoundErr(commentId)
		}
		totalBefore := len(comments)
		lastRead := intValue(t.LastReadCommentCount)
		if lastRead < 0 {
			lastRead = 0
		}
		if lastRead > totalBefore {
			lastRead = totalBefore
		}
		wasUnread := idx < totalBefore-lastRead
		comments = slices.Delete(comments, idx, idx+1)
		totalAfter := len(comments)
		lastReadAfter := lastRead
		if !wasUnread {
			lastReadAfter--
		}
		if lastReadAfter < 0 {
			lastReadAfter = 0
		}
		if lastReadAfter > totalAfter {
			lastReadAfter = totalAfter
		}
		unreadAfter := totalAfter - lastReadAfter
		if err := deleteCommentImages(rail, tx, commentId); err != nil {
			return err
		}
		encoded, err := encodeComments(comments)
		if err != nil {
			return errs.Wrapf(err, "failed to encode comments of ticket %s", recordId)
		}
		if err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", recordId).
			NotInsertModelFields().
			Set("comments", encoded).
			Set("comment_count", totalAfter).
			Set("last_read_comment_count", lastReadAfter).
			UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to delete comment on ticket %s", recordId)
		}
		result = DeleteCommentResult{
			RecordId:           recordId,
			CommentCount:       totalAfter,
			UnreadCommentCount: unreadAfter,
		}
		return nil
	})
	if err != nil {
		return DeleteCommentResult{}, err
	}
	notifyTicketChanged()
	return result, nil
}

type MarkCommentsReadResult struct {
	RecordId           string
	UnreadCommentCount int
}

func MarkCommentsRead(rail miso.Rail, db *gorm.DB, recordId string) (MarkCommentsReadResult, error) {
	id := strings.TrimSpace(recordId)
	if id == "" {
		return MarkCommentsReadResult{}, validationErr("Ticket id is required")
	}
	unlock := ticketLocks.Lock(id)
	defer unlock()

	var result MarkCommentsReadResult
	err := db.Transaction(func(tx *gorm.DB) error {
		t, err := loadTicket(rail, tx, id)
		if err != nil {
			return err
		}
		if t.Deleted {
			return readOnlyErr(t)
		}
		if err := dbquery.NewQuery(rail, tx).
			Table(TableTicket).
			Eq("record_id", id).
			NotInsertModelFields().
			Set("last_read_comment_count", intValue(t.CommentCount)).
			UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to mark comments read on ticket %s", id)
		}
		result = MarkCommentsReadResult{RecordId: id, UnreadCommentCount: 0}
		return nil
	})
	if err != nil {
		return MarkCommentsReadResult{}, err
	}
	notifyTicketChanged()
	return result, nil
}

func ListComments(rail miso.Rail, db *gorm.DB, recordId string) ([]Comment, error) {
	id := strings.TrimSpace(recordId)
	if id == "" {
		return nil, validationErr("Ticket id is required")
	}
	t, err := loadTicket(rail, db, id)
	if err != nil {
		return nil, err
	}
	comments, err := decodeComments(t.Comments)
	if err != nil {
		return nil, err
	}
	commentIds := make([]string, 0, len(comments))
	for i := range comments {
		comments[i].Images = make([]TicketImage, 0)
		if comments[i].Id != "" {
			commentIds = append(commentIds, comments[i].Id)
		}
	}
	imagesByComment, err := loadImagesForComments(rail, db, commentIds)
	if err != nil {
		return nil, err
	}
	for i := range comments {
		if images, ok := imagesByComment[comments[i].Id]; ok {
			comments[i].Images = images
		}
	}
	return comments, nil
}

func encodeComments(comments []Comment) (string, error) {
	stored := make([]storedComment, len(comments))
	for i, comment := range comments {
		stored[i] = storedComment{
			Id:       comment.Id,
			Content:  comment.Content,
			Time:     comment.Time,
			Source:   comment.Source,
			EditedAt: comment.EditedAt,
		}
	}
	encoded, err := json.Marshal(stored)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func decodeComments(raw string) ([]Comment, error) {
	if strings.TrimSpace(raw) == "" {
		return make([]Comment, 0), nil
	}
	var comments []Comment
	if err := json.Unmarshal([]byte(raw), &comments); err != nil {
		return nil, errs.Wrapf(err, "failed to decode comments")
	}
	if comments == nil {
		comments = make([]Comment, 0)
	}
	for i := range comments {
		comments[i].SourceLabel = commentSourceLabel(comments[i].Source)
	}
	return comments, nil
}

func toEntry(t Ticket, images []TicketImage) Entry {
	nextSpec := nextStatusesOf(t)
	next := make([]string, 0, len(nextSpec))
	if !t.Deleted {
		next = append(next, nextSpec...)
	}
	if images == nil {
		images = make([]TicketImage, 0)
	}
	startTime, endTime := "", ""
	if t.Recurrence != "" && (t.RecurrenceStartTime != 0 || t.RecurrenceEndTime != 0) {
		startTime = FormatRecurrenceTime(t.RecurrenceStartTime)
		endTime = FormatRecurrenceTime(t.RecurrenceEndTime)
	}
	return Entry{
		RecordId:              t.RecordId,
		Title:                 t.Title,
		Home:                  t.Home,
		Description:           t.Description,
		Status:                t.Status,
		Prioritized:           t.Prioritized,
		FollowUpOf:            t.FollowUpOf,
		Recurrence:            t.Recurrence,
		RecurrenceWeekday:     t.RecurrenceWeekday,
		RecurrenceMonthDay:    StoredRecurrenceMonthDay(t),
		RecurrenceStartTime:   startTime,
		RecurrenceEndTime:     endTime,
		RecurrenceWindowStart: t.RecurrenceWindowStart,
		RecurrenceWindowEnd:   t.RecurrenceWindowEnd,
		FollowedRemark:        t.FollowedRemark,
		DoneRemark:            t.DoneRemark,
		CreatedAt:             t.CreatedAt,
		UpdatedAt:             t.UpdatedAt,
		Editable:              EnsureEditable(t) == nil,
		Deletable:             !t.Deleted,
		Restorable:            t.Deleted,
		NextStatuses:          next,
		Images:                images,
		UnreadCommentCount:    unreadCommentCountOf(t),
		AgentAttachment:       t.AgentAttachment,
		AgentChatSessionId:    t.AgentChatSessionId,
		AgentSpawnId:          derefString(t.AgentSpawnId),
	}
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func unreadCommentCountOf(t Ticket) int {
	unread := intValue(t.CommentCount) - intValue(t.LastReadCommentCount)
	if unread < 0 {
		return 0
	}
	return unread
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

var ticketLocks = syncx.NewKeyedLock()
