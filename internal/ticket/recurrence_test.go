// Seam: ticket domain service — recurring ticket fields, time-only validation, computed next
// window, draft-only edits, template transitions and restore-to-draft against a real temporary
// SQLite database.
package ticket

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func createRecurring(t *testing.T, rail miso.Rail, db *gorm.DB, preset string, weekday, monthDay int, startTime, endTime string) Entry {
	t.Helper()
	entry, err := Create(rail, db, CreateParam{
		Title:               "Recurring",
		Home:                "ticketbox",
		Description:         "d",
		Status:              StatusDraft,
		Recurrence:          preset,
		RecurrenceWeekday:   weekday,
		RecurrenceMonthDay:  monthDay,
		RecurrenceStartTime: startTime,
		RecurrenceEndTime:   endTime,
	})
	if err != nil {
		t.Fatalf("Create recurring: %v", err)
	}
	return entry
}

func setTicketWindow(t *testing.T, db *gorm.DB, recordId string, start, end int64) {
	t.Helper()
	if err := db.Exec("UPDATE ticket SET recurrence_window_start = ?, recurrence_window_end = ? WHERE record_id = ?", start, end, recordId).Error; err != nil {
		t.Fatalf("set ticket window %s: %v", recordId, err)
	}
}

func localWindowMillis(year int, month time.Month, day, hour, min int) int64 {
	return time.Date(year, month, day, hour, min, 0, 0, time.Local).UnixMilli()
}

func TestCreateRecurringTicketStoresRecurrenceAndValidates(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	before := time.Now()

	daily := createRecurring(t, rail, db, RecurrenceDaily, 0, 0, "09:00", "10:00")
	if daily.Recurrence != RecurrenceDaily || daily.RecurrenceWeekday != 0 || daily.RecurrenceMonthDay != 0 ||
		daily.RecurrenceStartTime != "09:00" || daily.RecurrenceEndTime != "10:00" {
		t.Fatalf("daily entry = %+v, want daily/0/0/09:00/10:00", daily)
	}
	if daily.RecurrenceWindowStart == 0 || daily.RecurrenceWindowEnd <= daily.RecurrenceWindowStart {
		t.Fatalf("daily window = %d/%d, want valid window", daily.RecurrenceWindowStart, daily.RecurrenceWindowEnd)
	}
	windowStart := time.UnixMilli(daily.RecurrenceWindowStart).In(time.Local)
	windowEnd := time.UnixMilli(daily.RecurrenceWindowEnd).In(time.Local)
	if windowStart.Hour() != 9 || windowStart.Minute() != 0 || windowEnd.Hour() != 10 || windowEnd.Minute() != 0 {
		t.Fatalf("daily window times = %v - %v, want 09:00 - 10:00", windowStart, windowEnd)
	}
	if windowEnd.Before(before) {
		t.Fatalf("daily window end %v is before create time %v", windowEnd, before)
	}
	storedDaily, err := loadTicket(rail, db, daily.RecordId)
	if err != nil {
		t.Fatalf("load daily: %v", err)
	}
	if storedDaily.RecurrenceAnchorDay != 0 || storedDaily.RecurrenceWeekday != 0 {
		t.Fatalf("daily anchor/weekday = %d/%d, want 0/0", storedDaily.RecurrenceAnchorDay, storedDaily.RecurrenceWeekday)
	}
	if storedDaily.RecurrenceStartTime != 9*60 || storedDaily.RecurrenceEndTime != 10*60 {
		t.Fatalf("daily stored times = %d/%d, want 540/600", storedDaily.RecurrenceStartTime, storedDaily.RecurrenceEndTime)
	}

	monthly := createRecurring(t, rail, db, RecurrenceMonthly, 0, 31, "09:00", "10:00")
	if monthly.RecurrenceMonthDay != 31 || monthly.RecurrenceStartTime != "09:00" {
		t.Fatalf("monthly entry = %+v, want month day 31 and 09:00", monthly)
	}
	storedMonthly, err := loadTicket(rail, db, monthly.RecordId)
	if err != nil {
		t.Fatalf("load monthly: %v", err)
	}
	if storedMonthly.RecurrenceAnchorDay != 31 {
		t.Fatalf("monthly anchor day = %d, want 31", storedMonthly.RecurrenceAnchorDay)
	}

	weekly := createRecurring(t, rail, db, RecurrenceWeekly, 3, 0, "08:15", "09:45")
	storedWeekly, err := loadTicket(rail, db, weekly.RecordId)
	if err != nil {
		t.Fatalf("load weekly: %v", err)
	}
	if storedWeekly.RecurrenceWeekday != 3 || storedWeekly.RecurrenceStartTime != 8*60+15 || storedWeekly.RecurrenceEndTime != 9*60+45 {
		t.Fatalf("weekly stored = weekday %d times %d/%d, want 3 495/585", storedWeekly.RecurrenceWeekday, storedWeekly.RecurrenceStartTime, storedWeekly.RecurrenceEndTime)
	}

	encoded, err := json.Marshal(monthly)
	if err != nil {
		t.Fatalf("marshal entry: %v", err)
	}
	if strings.Contains(string(encoded), "recurrenceAnchorDay") {
		t.Fatalf("entry JSON exposes anchor day: %s", encoded)
	}
	for _, key := range []string{
		`"recurrence":"monthly"`, `"recurrenceWeekday":0`, `"recurrenceMonthDay":31`,
		`"recurrenceStartTime":"09:00"`, `"recurrenceEndTime":"10:00"`,
		`"recurrenceWindowStart":`, `"recurrenceWindowEnd":`,
	} {
		if !strings.Contains(string(encoded), key) {
			t.Fatalf("entry JSON missing %s: %s", key, encoded)
		}
	}

	invalid := map[string]CreateParam{
		"bad preset":          {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "yearly", RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"missing times":       {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily"},
		"end not after start": {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceStartTime: "10:00", RecurrenceEndTime: "09:00"},
		"end equals start":    {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceStartTime: "09:00", RecurrenceEndTime: "09:00"},
		"bad start format":    {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceStartTime: "9:00", RecurrenceEndTime: "10:00"},
		"bad end format":      {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceStartTime: "09:00", RecurrenceEndTime: "24:00"},
		"bad minute format":   {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceStartTime: "09:60", RecurrenceEndTime: "10:00"},
		"non-draft status":    {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusReady, Recurrence: "daily", RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"daily weekday":       {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceWeekday: 1, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"daily month day":     {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceMonthDay: 1, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"weekly weekday 0":    {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "weekly", RecurrenceWeekday: 0, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"weekly weekday 8":    {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "weekly", RecurrenceWeekday: 8, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"weekly month day":    {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "weekly", RecurrenceWeekday: 1, RecurrenceMonthDay: 5, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"monthly day 0":       {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "monthly", RecurrenceMonthDay: 0, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"monthly day 32":      {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "monthly", RecurrenceMonthDay: 32, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
		"monthly weekday":     {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "monthly", RecurrenceWeekday: 1, RecurrenceMonthDay: 5, RecurrenceStartTime: "09:00", RecurrenceEndTime: "10:00"},
	}
	for name, p := range invalid {
		t.Run(name, func(t *testing.T) {
			_, err := Create(rail, db, p)
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("Create invalid err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
			}
		})
	}
	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if int(res.Total) != 3 {
		t.Fatalf("live total after invalid creates = %d, want 3", res.Total)
	}
}

func TestResolveRecurrenceClearsWhenPresetEmpty(t *testing.T) {
	v, err := ResolveRecurrence("", 3, 31, "25:99", "bad")
	if err != nil {
		t.Fatalf("ResolveRecurrence empty preset err = %v, want nil", err)
	}
	if v != (RecurrenceValues{}) {
		t.Fatalf("ResolveRecurrence empty preset = %+v, want zero values", v)
	}
	v, err = ResolveRecurrence(" daily ", 0, 0, "09:00", "10:00")
	if err != nil {
		t.Fatalf("ResolveRecurrence trimmed preset err = %v", err)
	}
	if v.Preset != RecurrenceDaily || v.StartTime != 540 || v.EndTime != 600 {
		t.Fatalf("ResolveRecurrence daily = %+v, want daily 540/600", v)
	}
}

func TestNextRecurrenceWindowComputesTimeOnlySchedule(t *testing.T) {
	now := time.Date(2026, time.January, 31, 10, 30, 0, 0, time.Local)
	cases := []struct {
		name     string
		preset   string
		weekday  int
		monthDay int
		start    string
		end      string
		now      time.Time
		wantDay  time.Time
	}{
		{"daily inside window", RecurrenceDaily, 0, 0, "09:00", "11:00", now, time.Date(2026, time.January, 31, 0, 0, 0, 0, time.Local)},
		{"daily past window", RecurrenceDaily, 0, 0, "09:00", "10:00", now, time.Date(2026, time.February, 1, 0, 0, 0, 0, time.Local)},
		{"weekly same weekday inside window", RecurrenceWeekly, 6, 0, "09:00", "11:00", now, time.Date(2026, time.January, 31, 0, 0, 0, 0, time.Local)},
		{"weekly same weekday past window", RecurrenceWeekly, 6, 0, "09:00", "10:00", now, time.Date(2026, time.February, 7, 0, 0, 0, 0, time.Local)},
		{"weekly next monday", RecurrenceWeekly, 1, 0, "09:00", "10:00", now, time.Date(2026, time.February, 2, 0, 0, 0, 0, time.Local)},
		{"monthly current day inside window", RecurrenceMonthly, 0, 31, "09:00", "11:00", now, time.Date(2026, time.January, 31, 0, 0, 0, 0, time.Local)},
		{"monthly clamp to february", RecurrenceMonthly, 0, 31, "09:00", "10:00", now, time.Date(2026, time.February, 28, 0, 0, 0, 0, time.Local)},
		{"monthly past day advances", RecurrenceMonthly, 0, 15, "09:00", "10:00", now, time.Date(2026, time.February, 15, 0, 0, 0, 0, time.Local)},
		{"monthly clamped window ended returns to anchor", RecurrenceMonthly, 0, 31, "09:00", "10:00", time.Date(2026, time.February, 28, 12, 0, 0, 0, time.Local), time.Date(2026, time.March, 31, 0, 0, 0, 0, time.Local)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v, err := ResolveRecurrence(c.preset, c.weekday, c.monthDay, c.start, c.end)
			if err != nil {
				t.Fatalf("ResolveRecurrence: %v", err)
			}
			startMillis, endMillis := NextRecurrenceWindow(v, c.now)
			wantStart := time.Date(c.wantDay.Year(), c.wantDay.Month(), c.wantDay.Day(), v.StartTime/60, v.StartTime%60, 0, 0, time.Local).UnixMilli()
			wantEnd := time.Date(c.wantDay.Year(), c.wantDay.Month(), c.wantDay.Day(), v.EndTime/60, v.EndTime%60, 0, 0, time.Local).UnixMilli()
			if startMillis != wantStart || endMillis != wantEnd {
				t.Fatalf("window = %v - %v, want %v - %v",
					time.UnixMilli(startMillis).In(time.Local), time.UnixMilli(endMillis).In(time.Local),
					time.UnixMilli(wantStart).In(time.Local), time.UnixMilli(wantEnd).In(time.Local))
			}
		})
	}

	emptyStart, emptyEnd := NextRecurrenceWindow(RecurrenceValues{}, now)
	if emptyStart != 0 || emptyEnd != 0 {
		t.Fatalf("empty preset window = %d/%d, want 0/0", emptyStart, emptyEnd)
	}
}

func TestUpdateRecurrenceDraftOnlyAndClearing(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	before := time.Now()
	draft := createRecurring(t, rail, db, RecurrenceDaily, 0, 0, "09:00", "10:00")

	updated, err := Update(rail, db, UpdateParam{
		RecordId:            draft.RecordId,
		Title:               "Recurring",
		Home:                "ticketbox",
		Description:         "d",
		Recurrence:          RecurrenceWeekly,
		RecurrenceWeekday:   3,
		RecurrenceStartTime: "08:15",
		RecurrenceEndTime:   "09:45",
	})
	if err != nil {
		t.Fatalf("Update draft recurrence: %v", err)
	}
	if updated.Recurrence != RecurrenceWeekly || updated.RecurrenceWeekday != 3 || updated.RecurrenceMonthDay != 0 ||
		updated.RecurrenceStartTime != "08:15" || updated.RecurrenceEndTime != "09:45" {
		t.Fatalf("updated recurrence = %+v, want weekly/3/0/08:15/09:45", updated)
	}
	updatedStart := time.UnixMilli(updated.RecurrenceWindowStart).In(time.Local)
	updatedEnd := time.UnixMilli(updated.RecurrenceWindowEnd).In(time.Local)
	if isoWeekday(updatedStart) != 3 || updatedStart.Hour() != 8 || updatedStart.Minute() != 15 ||
		updatedEnd.Hour() != 9 || updatedEnd.Minute() != 45 {
		t.Fatalf("updated window = %v - %v, want Wednesday 08:15 - 09:45", updatedStart, updatedEnd)
	}
	if updatedEnd.Before(before) {
		t.Fatalf("updated window end %v is before update time %v", updatedEnd, before)
	}
	stored, err := loadTicket(rail, db, draft.RecordId)
	if err != nil {
		t.Fatalf("load updated: %v", err)
	}
	if stored.RecurrenceAnchorDay != 0 || stored.RecurrenceWeekday != 3 ||
		stored.RecurrenceStartTime != 8*60+15 || stored.RecurrenceEndTime != 9*60+45 {
		t.Fatalf("stored schedule = anchor %d weekday %d times %d/%d, want 0/3/495/585",
			stored.RecurrenceAnchorDay, stored.RecurrenceWeekday, stored.RecurrenceStartTime, stored.RecurrenceEndTime)
	}

	cleared, err := Update(rail, db, UpdateParam{
		RecordId:            draft.RecordId,
		Title:               "Recurring",
		Home:                "ticketbox",
		Description:         "d",
		Recurrence:          "",
		RecurrenceWeekday:   3,
		RecurrenceMonthDay:  12,
		RecurrenceStartTime: "08:15",
		RecurrenceEndTime:   "09:45",
	})
	if err != nil {
		t.Fatalf("Clear recurrence: %v", err)
	}
	if cleared.Recurrence != "" || cleared.RecurrenceWeekday != 0 || cleared.RecurrenceMonthDay != 0 ||
		cleared.RecurrenceStartTime != "" || cleared.RecurrenceEndTime != "" ||
		cleared.RecurrenceWindowStart != 0 || cleared.RecurrenceWindowEnd != 0 {
		t.Fatalf("cleared recurrence = %+v, want empty zeros", cleared)
	}
	storedCleared, err := loadTicket(rail, db, draft.RecordId)
	if err != nil {
		t.Fatalf("load cleared: %v", err)
	}
	if storedCleared.RecurrenceAnchorDay != 0 || storedCleared.RecurrenceWeekday != 0 ||
		storedCleared.RecurrenceStartTime != 0 || storedCleared.RecurrenceEndTime != 0 {
		t.Fatalf("cleared stored schedule = anchor %d weekday %d times %d/%d, want zeros",
			storedCleared.RecurrenceAnchorDay, storedCleared.RecurrenceWeekday, storedCleared.RecurrenceStartTime, storedCleared.RecurrenceEndTime)
	}

	ready := seedTicket(t, db, StatusReady)
	_, err = Update(rail, db, UpdateParam{
		RecordId:            ready.RecordId,
		Title:               ready.Title,
		Home:                ready.Home,
		Description:         ready.Description,
		Recurrence:          RecurrenceDaily,
		RecurrenceStartTime: "09:00",
		RecurrenceEndTime:   "10:00",
	})
	if code := errorCode(err); code != ErrCodeTicketReadOnly {
		t.Fatalf("Update ready recurrence err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
	}
	storedReady, err := loadTicket(rail, db, ready.RecordId)
	if err != nil {
		t.Fatalf("load ready: %v", err)
	}
	if storedReady.Recurrence != "" || storedReady.RecurrenceStartTime != 0 || storedReady.RecurrenceEndTime != 0 ||
		storedReady.RecurrenceWindowStart != 0 || storedReady.RecurrenceWindowEnd != 0 {
		t.Fatalf("ready recurrence after rejected update = %+v, want empty", storedReady)
	}

	invalidDraft := createRecurring(t, rail, db, RecurrenceDaily, 0, 0, "09:00", "10:00")
	original, err := loadTicket(rail, db, invalidDraft.RecordId)
	if err != nil {
		t.Fatalf("load invalid draft: %v", err)
	}
	_, err = Update(rail, db, UpdateParam{
		RecordId:            invalidDraft.RecordId,
		Title:               "Recurring",
		Home:                "ticketbox",
		Description:         "d",
		Recurrence:          RecurrenceDaily,
		RecurrenceStartTime: "10:00",
		RecurrenceEndTime:   "09:00",
	})
	if code := errorCode(err); code != ErrCodeValidationFailed {
		t.Fatalf("Update invalid window err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
	}
	storedInvalid, err := loadTicket(rail, db, invalidDraft.RecordId)
	if err != nil {
		t.Fatalf("load invalid draft after rejection: %v", err)
	}
	if storedInvalid.RecurrenceWindowStart != original.RecurrenceWindowStart || storedInvalid.RecurrenceWindowEnd != original.RecurrenceWindowEnd ||
		storedInvalid.RecurrenceStartTime != original.RecurrenceStartTime || storedInvalid.RecurrenceEndTime != original.RecurrenceEndTime {
		t.Fatalf("invalid update changed schedule to %+v, want unchanged %+v", storedInvalid, original)
	}
}

func TestUpdateNonScheduleEditKeepsStoredWindow(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	monthly := createRecurring(t, rail, db, RecurrenceMonthly, 0, 31, "09:00", "10:00")
	storedStart := localWindowMillis(2026, time.January, 31, 9, 0)
	storedEnd := localWindowMillis(2026, time.January, 31, 10, 0)
	setTicketWindow(t, db, monthly.RecordId, storedStart, storedEnd)

	prioritized := true
	edited, err := Update(rail, db, UpdateParam{
		RecordId:            monthly.RecordId,
		Title:               "Edited title",
		Home:                "ticketbox",
		Description:         "new description",
		Prioritized:         &prioritized,
		Recurrence:          RecurrenceMonthly,
		RecurrenceMonthDay:  31,
		RecurrenceStartTime: "09:00",
		RecurrenceEndTime:   "10:00",
	})
	if err != nil {
		t.Fatalf("Update non-schedule fields: %v", err)
	}
	if edited.RecurrenceWindowStart != storedStart || edited.RecurrenceWindowEnd != storedEnd {
		t.Fatalf("edited window = %d/%d, want stored %d/%d", edited.RecurrenceWindowStart, edited.RecurrenceWindowEnd, storedStart, storedEnd)
	}
	stored, err := loadTicket(rail, db, monthly.RecordId)
	if err != nil {
		t.Fatalf("load edited: %v", err)
	}
	if stored.RecurrenceWindowStart != storedStart || stored.RecurrenceWindowEnd != storedEnd || stored.RecurrenceAnchorDay != 31 {
		t.Fatalf("stored after non-schedule edit = window %d/%d anchor %d, want unchanged %d/%d anchor 31",
			stored.RecurrenceWindowStart, stored.RecurrenceWindowEnd, stored.RecurrenceAnchorDay, storedStart, storedEnd)
	}

	beforeChange := time.Now()
	changed, err := Update(rail, db, UpdateParam{
		RecordId:            monthly.RecordId,
		Title:               "Edited title",
		Home:                "ticketbox",
		Description:         "new description",
		Recurrence:          RecurrenceMonthly,
		RecurrenceMonthDay:  31,
		RecurrenceStartTime: "07:00",
		RecurrenceEndTime:   "08:00",
	})
	if err != nil {
		t.Fatalf("Update schedule fields: %v", err)
	}
	changedStart := time.UnixMilli(changed.RecurrenceWindowStart).In(time.Local)
	changedEnd := time.UnixMilli(changed.RecurrenceWindowEnd).In(time.Local)
	if changed.RecurrenceStartTime != "07:00" || changed.RecurrenceEndTime != "08:00" ||
		changedStart.Hour() != 7 || changedEnd.Hour() != 8 {
		t.Fatalf("changed schedule = %+v window %v - %v, want 07:00 - 08:00", changed, changedStart, changedEnd)
	}
	if changedStart.UnixMilli() == storedStart || changedEnd.Before(beforeChange) {
		t.Fatalf("changed window = %v - %v, want recomputed from now %v", changedStart, changedEnd, beforeChange)
	}
}

func TestUpdateRecurrencePreservesMonthlyAnchorAfterClamp(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start := localMillis(2026, time.January, 31, 9, 0)
	end := localMillis(2026, time.January, 31, 10, 0)
	template := createRecurring(t, rail, db, RecurrenceMonthly, 0, 31, "09:00", "10:00")
	setTicketWindow(t, db, template.RecordId, start, end)
	if _, err := Transition(rail, db, template.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("follow template: %v", err)
	}
	if err := RunRecurrenceScheduler(rail, db, localMillis(2026, time.January, 31, 9, 30)); err != nil {
		t.Fatalf("RunRecurrenceScheduler Jan: %v", err)
	}
	stored, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load template: %v", err)
	}
	febStart := localMillis(2026, time.February, 28, 9, 0)
	if stored.RecurrenceWindowStart != febStart || stored.RecurrenceAnchorDay != 31 {
		t.Fatalf("window after Jan clamp = %d anchor %d, want %d anchor 31", stored.RecurrenceWindowStart, stored.RecurrenceAnchorDay, febStart)
	}
	if _, err := Transition(rail, db, template.RecordId, StatusDraft, ""); err != nil {
		t.Fatalf("draft template: %v", err)
	}
	if _, err := Update(rail, db, UpdateParam{
		RecordId:            template.RecordId,
		Title:               "Edited title",
		Home:                "ticketbox",
		Description:         "d",
		Recurrence:          RecurrenceMonthly,
		RecurrenceMonthDay:  31,
		RecurrenceStartTime: "09:00",
		RecurrenceEndTime:   "10:00",
	}); err != nil {
		t.Fatalf("Update title only: %v", err)
	}
	edited, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load edited template: %v", err)
	}
	if edited.RecurrenceAnchorDay != 31 || edited.RecurrenceWindowStart != febStart {
		t.Fatalf("after title edit anchor %d window %d, want 31 and %d", edited.RecurrenceAnchorDay, edited.RecurrenceWindowStart, febStart)
	}
	if _, err := Transition(rail, db, template.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("follow edited template: %v", err)
	}
	if err := RunRecurrenceScheduler(rail, db, localMillis(2026, time.February, 28, 9, 30)); err != nil {
		t.Fatalf("RunRecurrenceScheduler Feb: %v", err)
	}
	final, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load final template: %v", err)
	}
	wantStart := localMillis(2026, time.March, 31, 9, 0)
	if final.RecurrenceWindowStart != wantStart || final.RecurrenceAnchorDay != 31 {
		t.Fatalf("window after Feb spawn = %d anchor %d, want %d anchor 31", final.RecurrenceWindowStart, final.RecurrenceAnchorDay, wantStart)
	}
}

func TestRecurringTemplateTransitionsAndNextStatuses(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	entry := createRecurring(t, rail, db, RecurrenceDaily, 0, 0, "09:00", "10:00")

	got, err := Get(rail, db, entry.RecordId)
	if err != nil {
		t.Fatalf("Get draft recurring: %v", err)
	}
	if !got.Editable || !slices.Equal(got.NextStatuses, []string{StatusFollowed, StatusClosed}) {
		t.Fatalf("draft recurring editable=%v next=%v, want true [followed closed]", got.Editable, got.NextStatuses)
	}
	for _, target := range []string{StatusReady, StatusDone} {
		_, err := Transition(rail, db, entry.RecordId, target, "")
		if code := errorCode(err); code != ErrCodeInvalidTransition {
			t.Fatalf("draft recurring to %s err = %v (code %q), want %q", target, err, code, ErrCodeInvalidTransition)
		}
	}

	followed, err := Transition(rail, db, entry.RecordId, StatusFollowed, "")
	if err != nil {
		t.Fatalf("draft to followed: %v", err)
	}
	if followed.Editable || !slices.Equal(followed.NextStatuses, []string{StatusDraft, StatusClosed}) {
		t.Fatalf("followed recurring editable=%v next=%v, want false [draft closed]", followed.Editable, followed.NextStatuses)
	}
	for _, target := range []string{StatusReady, StatusDone} {
		_, err := Transition(rail, db, entry.RecordId, target, "")
		if code := errorCode(err); code != ErrCodeInvalidTransition {
			t.Fatalf("followed recurring to %s err = %v (code %q), want %q", target, err, code, ErrCodeInvalidTransition)
		}
	}
	closed, err := Transition(rail, db, entry.RecordId, StatusClosed, "")
	if err != nil {
		t.Fatalf("followed to closed: %v", err)
	}
	if closed.Editable || !slices.Equal(closed.NextStatuses, []string{StatusDraft}) {
		t.Fatalf("closed recurring editable=%v next=%v, want false [draft]", closed.Editable, closed.NextStatuses)
	}
	for _, target := range []string{StatusReady, StatusFollowed, StatusDone} {
		_, err := Transition(rail, db, entry.RecordId, target, "")
		if code := errorCode(err); code != ErrCodeTicketReadOnly {
			t.Fatalf("closed recurring to %s err = %v (code %q), want %q", target, err, code, ErrCodeTicketReadOnly)
		}
	}
	reopened, err := Transition(rail, db, entry.RecordId, StatusDraft, "")
	if err != nil || reopened.Status != StatusDraft {
		t.Fatalf("closed to draft = %+v, err %v; want draft", reopened, err)
	}

	second := createRecurring(t, rail, db, RecurrenceWeekly, 1, 0, "09:00", "10:00")
	if _, err := Transition(rail, db, second.RecordId, StatusClosed, ""); err != nil {
		t.Fatalf("second draft to closed: %v", err)
	}
	if reopenedSecond, err := Transition(rail, db, second.RecordId, StatusDraft, ""); err != nil || reopenedSecond.Status != StatusDraft {
		t.Fatalf("second closed to draft = %+v, err %v; want draft", reopenedSecond, err)
	}
}

func TestRestoreRecurringTemplateReturnsToDraft(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	followed := createRecurring(t, rail, db, RecurrenceDaily, 0, 0, "09:00", "10:00")
	if _, err := Transition(rail, db, followed.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("follow recurring: %v", err)
	}
	if _, err := Delete(rail, db, followed.RecordId); err != nil {
		t.Fatalf("delete followed recurring: %v", err)
	}
	restored, err := Restore(rail, db, followed.RecordId)
	if err != nil {
		t.Fatalf("restore followed recurring: %v", err)
	}
	if restored.Status != StatusDraft {
		t.Fatalf("restored followed recurring status = %q, want %q", restored.Status, StatusDraft)
	}
	if restored.Recurrence != RecurrenceDaily || restored.RecurrenceStartTime != "09:00" || restored.RecurrenceEndTime != "10:00" ||
		restored.RecurrenceWindowStart != followed.RecurrenceWindowStart || restored.RecurrenceWindowEnd != followed.RecurrenceWindowEnd {
		t.Fatalf("restored recurrence = %+v, want daily 09:00-10:00 with window preserved", restored)
	}

	closed := createRecurring(t, rail, db, RecurrenceMonthly, 0, 31, "09:00", "10:00")
	if _, err := Transition(rail, db, closed.RecordId, StatusClosed, ""); err != nil {
		t.Fatalf("close recurring: %v", err)
	}
	if _, err := Delete(rail, db, closed.RecordId); err != nil {
		t.Fatalf("delete closed recurring: %v", err)
	}
	restoredClosed, err := Restore(rail, db, closed.RecordId)
	if err != nil {
		t.Fatalf("restore closed recurring: %v", err)
	}
	if restoredClosed.Status != StatusDraft {
		t.Fatalf("restored closed recurring status = %q, want %q", restoredClosed.Status, StatusDraft)
	}

	ordinary := seedTicket(t, db, StatusReady)
	if _, err := Delete(rail, db, ordinary.RecordId); err != nil {
		t.Fatalf("delete ordinary: %v", err)
	}
	restoredOrdinary, err := Restore(rail, db, ordinary.RecordId)
	if err != nil {
		t.Fatalf("restore ordinary: %v", err)
	}
	if restoredOrdinary.Status != StatusReady {
		t.Fatalf("restored ordinary status = %q, want %q", restoredOrdinary.Status, StatusReady)
	}

	noop := createRecurring(t, rail, db, RecurrenceWeekly, 3, 0, "09:00", "10:00")
	if _, err := Transition(rail, db, noop.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("follow noop: %v", err)
	}
	kept, err := Restore(rail, db, noop.RecordId)
	if err != nil {
		t.Fatalf("restore non-deleted recurring: %v", err)
	}
	if kept.Status != StatusFollowed {
		t.Fatalf("restore non-deleted recurring status = %q, want unchanged %q", kept.Status, StatusFollowed)
	}
}

func TestAutoMigrateBackfillsRecurrenceTimes(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()

	weeklyStart := localMillis(2026, time.January, 5, 9, 0)
	weekly := Ticket{
		RecordId: idutil.New(), Title: "Legacy weekly", Home: "ticketbox", Description: "d",
		Status: StatusDraft, Recurrence: RecurrenceWeekly,
		RecurrenceWindowStart: weeklyStart, RecurrenceWindowEnd: localMillis(2026, time.January, 5, 10, 30),
	}
	monthly := Ticket{
		RecordId: idutil.New(), Title: "Legacy monthly", Home: "ticketbox", Description: "d",
		Status: StatusDraft, Recurrence: RecurrenceMonthly, RecurrenceAnchorDay: 31,
		RecurrenceWindowStart: localMillis(2026, time.January, 31, 14, 0), RecurrenceWindowEnd: localMillis(2026, time.January, 31, 15, 15),
	}
	daily := Ticket{
		RecordId: idutil.New(), Title: "Legacy daily", Home: "ticketbox", Description: "d",
		Status: StatusDraft, Recurrence: RecurrenceDaily,
		RecurrenceWindowStart: localMillis(2026, time.January, 10, 8, 0), RecurrenceWindowEnd: localMillis(2026, time.January, 10, 9, 0),
	}
	incomplete := Ticket{
		RecordId: idutil.New(), Title: "Legacy incomplete", Home: "ticketbox", Description: "d",
		Status: StatusDraft, Recurrence: RecurrenceDaily,
	}
	alreadyMigrated := Ticket{
		RecordId: idutil.New(), Title: "Already time-only", Home: "ticketbox", Description: "d",
		Status: StatusDraft, Recurrence: RecurrenceWeekly, RecurrenceWeekday: 2,
		RecurrenceStartTime: 60, RecurrenceEndTime: 120,
		RecurrenceWindowStart: localMillis(2026, time.January, 6, 9, 0), RecurrenceWindowEnd: localMillis(2026, time.January, 6, 10, 0),
	}
	ordinary := Ticket{
		RecordId: idutil.New(), Title: "Ordinary", Home: "ticketbox", Description: "d", Status: StatusDraft,
	}
	for _, row := range []*Ticket{&weekly, &monthly, &daily, &incomplete, &alreadyMigrated, &ordinary} {
		if err := db.Create(row).Error; err != nil {
			t.Fatalf("seed legacy ticket %s: %v", row.Title, err)
		}
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate backfill: %v", err)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate repeated: %v", err)
	}

	checks := []struct {
		name    string
		id      string
		weekday int
		start   int
		end     int
	}{
		{"weekly", weekly.RecordId, 1, 9 * 60, 10*60 + 30},
		{"monthly", monthly.RecordId, 0, 14 * 60, 15*60 + 15},
		{"daily", daily.RecordId, 0, 8 * 60, 9 * 60},
		{"incomplete", incomplete.RecordId, 0, 0, 0},
		{"already migrated", alreadyMigrated.RecordId, 2, 60, 120},
		{"ordinary", ordinary.RecordId, 0, 0, 0},
	}
	for _, c := range checks {
		stored, err := loadTicket(rail, db, c.id)
		if err != nil {
			t.Fatalf("load %s: %v", c.name, err)
		}
		if stored.RecurrenceWeekday != c.weekday || stored.RecurrenceStartTime != c.start || stored.RecurrenceEndTime != c.end {
			t.Fatalf("%s backfilled = weekday %d times %d/%d, want %d %d/%d",
				c.name, stored.RecurrenceWeekday, stored.RecurrenceStartTime, stored.RecurrenceEndTime, c.weekday, c.start, c.end)
		}
	}
	storedMonthly, err := loadTicket(rail, db, monthly.RecordId)
	if err != nil {
		t.Fatalf("load monthly: %v", err)
	}
	if storedMonthly.RecurrenceAnchorDay != 31 {
		t.Fatalf("monthly anchor after backfill = %d, want 31", storedMonthly.RecurrenceAnchorDay)
	}
	storedWeekly, err := loadTicket(rail, db, weekly.RecordId)
	if err != nil {
		t.Fatalf("load weekly: %v", err)
	}
	if storedWeekly.RecurrenceWindowStart != weeklyStart || storedWeekly.RecurrenceWindowEnd != localMillis(2026, time.January, 5, 10, 30) {
		t.Fatalf("weekly window changed by backfill = %d/%d", storedWeekly.RecurrenceWindowStart, storedWeekly.RecurrenceWindowEnd)
	}
	entry, err := Get(rail, db, weekly.RecordId)
	if err != nil {
		t.Fatalf("Get backfilled weekly: %v", err)
	}
	if entry.RecurrenceWeekday != 1 || entry.RecurrenceStartTime != "09:00" || entry.RecurrenceEndTime != "10:30" {
		t.Fatalf("backfilled weekly entry = %+v, want weekday 1 09:00-10:30", entry)
	}
}
