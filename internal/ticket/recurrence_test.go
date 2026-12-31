// Seam: ticket domain service — recurring ticket fields, validation, draft-only edits, template
// transitions and restore-to-draft against a real temporary SQLite database.
package ticket

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func recurringWindow() (int64, int64) {
	start := time.Date(2026, time.January, 31, 9, 0, 0, 0, time.Local).UnixMilli()
	return start, start + 60*60*1000
}

func createRecurring(t *testing.T, rail miso.Rail, db *gorm.DB, recurrence string, start, end int64) Entry {
	t.Helper()
	entry, err := Create(rail, db, CreateParam{
		Title:                 "Recurring",
		Home:                  "ticketbox",
		Description:           "d",
		Status:                StatusDraft,
		Recurrence:            recurrence,
		RecurrenceWindowStart: start,
		RecurrenceWindowEnd:   end,
	})
	if err != nil {
		t.Fatalf("Create recurring: %v", err)
	}
	return entry
}

func TestCreateRecurringTicketStoresRecurrenceAndValidates(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start, end := recurringWindow()

	daily := createRecurring(t, rail, db, "daily", start, end)
	if daily.Recurrence != "daily" || daily.RecurrenceWindowStart != start || daily.RecurrenceWindowEnd != end {
		t.Fatalf("daily entry recurrence = %q/%d/%d, want daily/%d/%d", daily.Recurrence, daily.RecurrenceWindowStart, daily.RecurrenceWindowEnd, start, end)
	}
	storedDaily, err := loadTicket(rail, db, daily.RecordId)
	if err != nil {
		t.Fatalf("load daily: %v", err)
	}
	if storedDaily.RecurrenceAnchorDay != 0 {
		t.Fatalf("daily anchor day = %d, want 0", storedDaily.RecurrenceAnchorDay)
	}

	monthly := createRecurring(t, rail, db, "monthly", start, end)
	storedMonthly, err := loadTicket(rail, db, monthly.RecordId)
	if err != nil {
		t.Fatalf("load monthly: %v", err)
	}
	if storedMonthly.RecurrenceAnchorDay != 31 {
		t.Fatalf("monthly anchor day = %d, want 31", storedMonthly.RecurrenceAnchorDay)
	}

	encoded, err := json.Marshal(monthly)
	if err != nil {
		t.Fatalf("marshal entry: %v", err)
	}
	if strings.Contains(string(encoded), "recurrenceAnchorDay") {
		t.Fatalf("entry JSON exposes anchor day: %s", encoded)
	}
	for _, key := range []string{`"recurrence":"monthly"`, `"recurrenceWindowStart":`} {
		if !strings.Contains(string(encoded), key) {
			t.Fatalf("entry JSON missing %s: %s", key, encoded)
		}
	}

	invalid := map[string]CreateParam{
		"bad preset":          {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "yearly", RecurrenceWindowStart: start, RecurrenceWindowEnd: end},
		"missing window":      {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily"},
		"end not after start": {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusDraft, Recurrence: "daily", RecurrenceWindowStart: start, RecurrenceWindowEnd: start},
		"non-draft status":    {Title: "Invalid", Home: "ticketbox", Description: "d", Status: StatusReady, Recurrence: "daily", RecurrenceWindowStart: start, RecurrenceWindowEnd: end},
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
	if int(res.Total) != 2 {
		t.Fatalf("live total after invalid creates = %d, want 2", res.Total)
	}
}

func TestUpdateRecurrenceDraftOnlyAndClearing(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start, end := recurringWindow()
	draft := createRecurring(t, rail, db, "daily", start, end)

	nextStart := time.Date(2026, time.March, 31, 9, 0, 0, 0, time.Local).UnixMilli()
	nextEnd := nextStart + 60*60*1000
	updated, err := Update(rail, db, UpdateParam{
		RecordId:              draft.RecordId,
		Title:                 "Recurring",
		Home:                  "ticketbox",
		Description:           "d",
		Recurrence:            "monthly",
		RecurrenceWindowStart: nextStart,
		RecurrenceWindowEnd:   nextEnd,
	})
	if err != nil {
		t.Fatalf("Update draft recurrence: %v", err)
	}
	if updated.Recurrence != "monthly" || updated.RecurrenceWindowStart != nextStart || updated.RecurrenceWindowEnd != nextEnd {
		t.Fatalf("updated recurrence = %q/%d/%d, want monthly/%d/%d", updated.Recurrence, updated.RecurrenceWindowStart, updated.RecurrenceWindowEnd, nextStart, nextEnd)
	}
	stored, err := loadTicket(rail, db, draft.RecordId)
	if err != nil {
		t.Fatalf("load updated: %v", err)
	}
	if stored.RecurrenceAnchorDay != 31 {
		t.Fatalf("updated monthly anchor day = %d, want 31", stored.RecurrenceAnchorDay)
	}

	cleared, err := Update(rail, db, UpdateParam{
		RecordId:              draft.RecordId,
		Title:                 "Recurring",
		Home:                  "ticketbox",
		Description:           "d",
		Recurrence:            "",
		RecurrenceWindowStart: nextStart,
		RecurrenceWindowEnd:   nextEnd,
	})
	if err != nil {
		t.Fatalf("Clear recurrence: %v", err)
	}
	if cleared.Recurrence != "" || cleared.RecurrenceWindowStart != 0 || cleared.RecurrenceWindowEnd != 0 {
		t.Fatalf("cleared recurrence = %q/%d/%d, want empty zeros", cleared.Recurrence, cleared.RecurrenceWindowStart, cleared.RecurrenceWindowEnd)
	}
	storedCleared, err := loadTicket(rail, db, draft.RecordId)
	if err != nil {
		t.Fatalf("load cleared: %v", err)
	}
	if storedCleared.RecurrenceAnchorDay != 0 {
		t.Fatalf("cleared anchor day = %d, want 0", storedCleared.RecurrenceAnchorDay)
	}

	ready := seedTicket(t, db, StatusReady)
	_, err = Update(rail, db, UpdateParam{
		RecordId:              ready.RecordId,
		Title:                 ready.Title,
		Home:                  ready.Home,
		Description:           ready.Description,
		Recurrence:            "daily",
		RecurrenceWindowStart: start,
		RecurrenceWindowEnd:   end,
	})
	if code := errorCode(err); code != ErrCodeTicketReadOnly {
		t.Fatalf("Update ready recurrence err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
	}
	storedReady, err := loadTicket(rail, db, ready.RecordId)
	if err != nil {
		t.Fatalf("load ready: %v", err)
	}
	if storedReady.Recurrence != "" || storedReady.RecurrenceWindowStart != 0 || storedReady.RecurrenceWindowEnd != 0 {
		t.Fatalf("ready recurrence after rejected update = %q/%d/%d, want empty", storedReady.Recurrence, storedReady.RecurrenceWindowStart, storedReady.RecurrenceWindowEnd)
	}

	invalidDraft := createRecurring(t, rail, db, "daily", start, end)
	_, err = Update(rail, db, UpdateParam{
		RecordId:              invalidDraft.RecordId,
		Title:                 "Recurring",
		Home:                  "ticketbox",
		Description:           "d",
		Recurrence:            "daily",
		RecurrenceWindowStart: start,
		RecurrenceWindowEnd:   start,
	})
	if code := errorCode(err); code != ErrCodeValidationFailed {
		t.Fatalf("Update invalid window err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
	}
	storedInvalid, err := loadTicket(rail, db, invalidDraft.RecordId)
	if err != nil {
		t.Fatalf("load invalid draft: %v", err)
	}
	if storedInvalid.RecurrenceWindowStart != start || storedInvalid.RecurrenceWindowEnd != end {
		t.Fatalf("invalid update changed window to %d/%d, want %d/%d", storedInvalid.RecurrenceWindowStart, storedInvalid.RecurrenceWindowEnd, start, end)
	}
}

func TestUpdateRecurrencePreservesMonthlyAnchorAfterClamp(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	start := localMillis(2026, time.January, 31, 9, 0)
	end := start + 60*60*1000
	template := createRecurring(t, rail, db, RecurrenceMonthly, start, end)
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
		RecordId:              template.RecordId,
		Title:                 "Edited title",
		Home:                  "ticketbox",
		Description:           "d",
		Recurrence:            RecurrenceMonthly,
		RecurrenceWindowStart: stored.RecurrenceWindowStart,
		RecurrenceWindowEnd:   stored.RecurrenceWindowEnd,
	}); err != nil {
		t.Fatalf("Update title only: %v", err)
	}
	edited, err := loadTicket(rail, db, template.RecordId)
	if err != nil {
		t.Fatalf("load edited template: %v", err)
	}
	if edited.RecurrenceAnchorDay != 31 {
		t.Fatalf("anchor after title edit = %d, want 31", edited.RecurrenceAnchorDay)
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
	start, end := recurringWindow()
	entry := createRecurring(t, rail, db, "daily", start, end)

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

	second := createRecurring(t, rail, db, "weekly", start, end)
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
	start, end := recurringWindow()

	followed := createRecurring(t, rail, db, "daily", start, end)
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
	if restored.Recurrence != "daily" || restored.RecurrenceWindowStart != start || restored.RecurrenceWindowEnd != end {
		t.Fatalf("restored recurrence = %q/%d/%d, want daily window preserved", restored.Recurrence, restored.RecurrenceWindowStart, restored.RecurrenceWindowEnd)
	}

	closed := createRecurring(t, rail, db, "monthly", start, end)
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

	noop := createRecurring(t, rail, db, "weekly", start, end)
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
