// Seam: web HTTP handlers — recurrence fields, validation, template transitions and edit-draft
// payloads through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type recurrenceScheduleJSON struct {
	Recurrence          string `json:"recurrence"`
	RecurrenceWeekday   int    `json:"recurrenceWeekday"`
	RecurrenceMonthDay  int    `json:"recurrenceMonthDay"`
	RecurrenceStartTime string `json:"recurrenceStartTime"`
	RecurrenceEndTime   string `json:"recurrenceEndTime"`
}

type recurrenceEntryJSON struct {
	RecordId              string   `json:"id"`
	Title                 string   `json:"title"`
	Status                string   `json:"status"`
	RecurrenceWindowStart int64    `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64    `json:"recurrenceWindowEnd"`
	NextStatuses          []string `json:"nextStatuses"`
	Editable              bool     `json:"editable"`
	recurrenceScheduleJSON
}

type recurrenceListJSON struct {
	Total   int64                 `json:"total"`
	Tickets []recurrenceEntryJSON `json:"tickets"`
}

type recurrenceEditJSON struct {
	RecordId string `json:"recordId"`
	TicketId string `json:"ticketId"`
	Title    string `json:"title"`
	recurrenceScheduleJSON
}

func recurrenceJSON(preset string, weekday, monthDay int, startTime, endTime string) string {
	return fmt.Sprintf(`"recurrence":%q,"recurrenceWeekday":%d,"recurrenceMonthDay":%d,"recurrenceStartTime":%q,"recurrenceEndTime":%q`, preset, weekday, monthDay, startTime, endTime)
}

func assertRecurrenceSchedule(t *testing.T, name string, got recurrenceScheduleJSON, preset string, weekday, monthDay int, startTime, endTime string) {
	t.Helper()
	if got.Recurrence != preset || got.RecurrenceWeekday != weekday || got.RecurrenceMonthDay != monthDay ||
		got.RecurrenceStartTime != startTime || got.RecurrenceEndTime != endTime {
		t.Fatalf("%s recurrence = %+v, want preset %q weekday %d month day %d %q-%q", name, got, preset, weekday, monthDay, startTime, endTime)
	}
}

func assertRecurrenceWindow(t *testing.T, name string, entry recurrenceEntryJSON, startTime, endTime string, after time.Time) time.Time {
	t.Helper()
	if entry.RecurrenceWindowStart <= 0 || entry.RecurrenceWindowEnd <= entry.RecurrenceWindowStart {
		t.Fatalf("%s window = %d/%d, want valid window", name, entry.RecurrenceWindowStart, entry.RecurrenceWindowEnd)
	}
	start := time.UnixMilli(entry.RecurrenceWindowStart).In(time.Local)
	end := time.UnixMilli(entry.RecurrenceWindowEnd).In(time.Local)
	if start.Format("15:04") != startTime || end.Format("15:04") != endTime {
		t.Fatalf("%s window times = %s - %s, want %s - %s", name, start.Format("15:04"), end.Format("15:04"), startTime, endTime)
	}
	if end.Before(after) {
		t.Fatalf("%s window end %v is before %v", name, end, after)
	}
	return start
}

func postCreateRecurring(t *testing.T, engine *gin.Engine, status, preset string, weekday, monthDay int, startTime, endTime string) miso.GnResp[recurrenceEntryJSON] {
	t.Helper()
	home := ensureWebHomeOption(t, "ticketbox")
	body := fmt.Sprintf(`{"title":"Recurring","home":%q,"description":"d","status":%q,%s}`, home, status, recurrenceJSON(preset, weekday, monthDay, startTime, endTime))
	return decodeResp[recurrenceEntryJSON](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
}

func getRecurrenceEntry(t *testing.T, engine *gin.Engine, id string) recurrenceEntryJSON {
	t.Helper()
	resp := decodeResp[recurrenceEntryJSON](t, serve(t, engine, http.MethodGet, "/ticket/get?id="+id, ""))
	if resp.Error {
		t.Fatalf("get: %+v", resp)
	}
	return resp.Data
}

func listRecurrenceEntry(t *testing.T, engine *gin.Engine, id string) recurrenceEntryJSON {
	t.Helper()
	resp := decodeResp[recurrenceListJSON](t, serve(t, engine, http.MethodGet, "/ticket/list?size=50", ""))
	if resp.Error {
		t.Fatalf("list: %+v", resp)
	}
	for _, entry := range resp.Data.Tickets {
		if entry.RecordId == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not returned by list", id)
	return recurrenceEntryJSON{}
}

func updateRecurrenceRaw(t *testing.T, engine *gin.Engine, id, title, preset string, weekday, monthDay int, startTime, endTime string) miso.GnResp[recurrenceEntryJSON] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"title":%q,"home":"ticketbox","description":"d",%s}`, id, title, recurrenceJSON(preset, weekday, monthDay, startTime, endTime))
	return decodeResp[recurrenceEntryJSON](t, serve(t, engine, http.MethodPost, "/ticket/update", body))
}

func TestCreateTicketEndpointRecurrenceAndValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	before := time.Now()

	created := postCreateRecurring(t, engine, ticket.StatusDraft, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	if created.Error {
		t.Fatalf("create recurring: %+v", created)
	}
	assertRecurrenceSchedule(t, "created", created.Data.recurrenceScheduleJSON, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	assertRecurrenceWindow(t, "created", created.Data, "09:00", "10:00", before)

	got := getRecurrenceEntry(t, engine, created.Data.RecordId)
	assertRecurrenceSchedule(t, "get", got.recurrenceScheduleJSON, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	if got.RecurrenceWindowStart != created.Data.RecurrenceWindowStart || got.RecurrenceWindowEnd != created.Data.RecurrenceWindowEnd {
		t.Fatalf("get window = %d/%d, want %d/%d", got.RecurrenceWindowStart, got.RecurrenceWindowEnd, created.Data.RecurrenceWindowStart, created.Data.RecurrenceWindowEnd)
	}

	listed := listRecurrenceEntry(t, engine, created.Data.RecordId)
	assertRecurrenceSchedule(t, "list", listed.recurrenceScheduleJSON, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")

	weekly := postCreateRecurring(t, engine, ticket.StatusDraft, ticket.RecurrenceWeekly, 1, 0, "08:15", "09:45")
	if weekly.Error {
		t.Fatalf("create weekly recurring: %+v", weekly)
	}
	assertRecurrenceSchedule(t, "weekly", weekly.Data.recurrenceScheduleJSON, ticket.RecurrenceWeekly, 1, 0, "08:15", "09:45")
	if start := assertRecurrenceWindow(t, "weekly", weekly.Data, "08:15", "09:45", before); start.Weekday() != time.Monday {
		t.Fatalf("weekly window weekday = %v, want Monday", start.Weekday())
	}

	monthly := postCreateRecurring(t, engine, ticket.StatusDraft, ticket.RecurrenceMonthly, 0, 31, "14:00", "15:15")
	if monthly.Error {
		t.Fatalf("create monthly recurring: %+v", monthly)
	}
	assertRecurrenceSchedule(t, "monthly", monthly.Data.recurrenceScheduleJSON, ticket.RecurrenceMonthly, 0, 31, "14:00", "15:15")
	if start := assertRecurrenceWindow(t, "monthly", monthly.Data, "14:00", "15:15", before); start.Day() != time.Date(start.Year(), start.Month()+1, 0, 0, 0, 0, 0, time.Local).Day() {
		t.Fatalf("monthly window day = %d, want clamped last day of %s", start.Day(), start.Month())
	}

	home := ensureWebHomeOption(t, "ticketbox")
	invalid := map[string]string{
		"bad preset":                fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("yearly", 0, 0, "09:00", "10:00")),
		"missing start":             fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("daily", 0, 0, "", "10:00")),
		"invalid time":              fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("daily", 0, 0, "24:00", "25:00")),
		"end not after start":       fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("daily", 0, 0, "10:00", "10:00")),
		"weekly without weekday":    fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("weekly", 0, 0, "09:00", "10:00")),
		"weekly with month day":     fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("weekly", 1, 15, "09:00", "10:00")),
		"monthly without month day": fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("monthly", 0, 0, "09:00", "10:00")),
		"monthly with weekday":      fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("monthly", 1, 15, "09:00", "10:00")),
		"daily with weekday":        fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft",%s}`, home, recurrenceJSON("daily", 1, 0, "09:00", "10:00")),
		"non-draft status":          fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"ready",%s}`, home, recurrenceJSON("daily", 0, 0, "09:00", "10:00")),
	}
	for name, body := range invalid {
		t.Run(name, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
			}
		})
	}
	list := decodeResp[recurrenceListJSON](t, serve(t, engine, http.MethodGet, "/ticket/list?size=50", ""))
	if list.Error || list.Data.Total != 3 {
		t.Fatalf("list after failed creates = %+v, want total 3", list)
	}
}

func TestUpdateTicketEndpointRecurrenceDraftOnly(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := postCreateRecurring(t, engine, ticket.StatusDraft, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	if created.Error {
		t.Fatalf("create recurring: %+v", created)
	}
	before := time.Now()
	updated := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Renamed", ticket.RecurrenceWeekly, 1, 0, "08:15", "09:45")
	if updated.Error {
		t.Fatalf("update recurring: %+v", updated)
	}
	assertRecurrenceSchedule(t, "updated", updated.Data.recurrenceScheduleJSON, ticket.RecurrenceWeekly, 1, 0, "08:15", "09:45")
	if start := assertRecurrenceWindow(t, "updated", updated.Data, "08:15", "09:45", before); start.Weekday() != time.Monday {
		t.Fatalf("updated weekly window weekday = %v, want Monday", start.Weekday())
	}
	stored := listRecurrenceEntry(t, engine, created.Data.RecordId)
	assertRecurrenceSchedule(t, "stored", stored.recurrenceScheduleJSON, ticket.RecurrenceWeekly, 1, 0, "08:15", "09:45")
	if stored.RecurrenceWindowStart != updated.Data.RecurrenceWindowStart || stored.RecurrenceWindowEnd != updated.Data.RecurrenceWindowEnd {
		t.Fatalf("stored window = %d/%d, want %d/%d", stored.RecurrenceWindowStart, stored.RecurrenceWindowEnd, updated.Data.RecurrenceWindowStart, updated.Data.RecurrenceWindowEnd)
	}

	retitled := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Only title changed", ticket.RecurrenceWeekly, 1, 0, "08:15", "09:45")
	if retitled.Error {
		t.Fatalf("update title with same schedule: %+v", retitled)
	}
	assertRecurrenceSchedule(t, "retitled", retitled.Data.recurrenceScheduleJSON, ticket.RecurrenceWeekly, 1, 0, "08:15", "09:45")
	if retitled.Data.Title != "Only title changed" {
		t.Fatalf("retitled title = %q, want Only title changed", retitled.Data.Title)
	}
	if retitled.Data.RecurrenceWindowStart != updated.Data.RecurrenceWindowStart || retitled.Data.RecurrenceWindowEnd != updated.Data.RecurrenceWindowEnd {
		t.Fatalf("non-schedule update window = %d/%d, want stored %d/%d", retitled.Data.RecurrenceWindowStart, retitled.Data.RecurrenceWindowEnd, updated.Data.RecurrenceWindowStart, updated.Data.RecurrenceWindowEnd)
	}

	cleared := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Renamed", "", 0, 0, "", "")
	if cleared.Error {
		t.Fatalf("clear recurrence: %+v", cleared)
	}
	assertRecurrenceSchedule(t, "cleared", cleared.Data.recurrenceScheduleJSON, "", 0, 0, "", "")
	if cleared.Data.RecurrenceWindowStart != 0 || cleared.Data.RecurrenceWindowEnd != 0 {
		t.Fatalf("cleared window = %d/%d, want 0/0", cleared.Data.RecurrenceWindowStart, cleared.Data.RecurrenceWindowEnd)
	}

	ordinaryReady := createTicket(t, engine, ticket.StatusReady)
	rejected := updateRecurrenceRaw(t, engine, ordinaryReady.RecordId, ordinaryReady.Title, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	if !rejected.Error || rejected.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("update ready recurrence response = %+v, want %q", rejected, ticket.ErrCodeTicketReadOnly)
	}
	if stored := listRecurrenceEntry(t, engine, ordinaryReady.RecordId); stored.Recurrence != "" || stored.RecurrenceWindowStart != 0 || stored.RecurrenceWindowEnd != 0 {
		t.Fatalf("ready recurrence after rejected update = %+v, want empty", stored)
	}
	ordinaryUpdated := updateRecurrenceRaw(t, engine, ordinaryReady.RecordId, "Ordinary renamed", "", 0, 0, "", "")
	if ordinaryUpdated.Error {
		t.Fatalf("update ready ordinary ticket: %+v", ordinaryUpdated)
	}
	if ordinaryUpdated.Data.RecurrenceWindowStart != 0 || ordinaryUpdated.Data.RecurrenceWindowEnd != 0 {
		t.Fatalf("ordinary ticket window = %d/%d, want 0/0", ordinaryUpdated.Data.RecurrenceWindowStart, ordinaryUpdated.Data.RecurrenceWindowEnd)
	}

	invalid := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Renamed", "bogus", 0, 0, "09:00", "10:00")
	if !invalid.Error || invalid.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("invalid update response = %+v, want %q", invalid, ticket.ErrCodeValidationFailed)
	}
	invalidWindow := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Renamed", ticket.RecurrenceDaily, 0, 0, "10:00", "09:00")
	if !invalidWindow.Error || invalidWindow.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("invalid window update response = %+v, want %q", invalidWindow, ticket.ErrCodeValidationFailed)
	}
}

func TestRecurringTemplateStatusEndpointGraphAndRestore(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := postCreateRecurring(t, engine, ticket.StatusDraft, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	if created.Error {
		t.Fatalf("create recurring: %+v", created)
	}
	if !created.Data.Editable {
		t.Fatal("draft recurring editable = false, want true")
	}
	if fmt.Sprint(created.Data.NextStatuses) != "[followed closed]" {
		t.Fatalf("draft recurring nextStatuses = %v, want [followed closed]", created.Data.NextStatuses)
	}
	for _, target := range []string{ticket.StatusReady, ticket.StatusDone} {
		if resp := postStatus(t, engine, created.Data.RecordId, target); resp.ErrorCode != ticket.ErrCodeInvalidTransition {
			t.Fatalf("draft recurring to %s errorCode = %q, want %q", target, resp.ErrorCode, ticket.ErrCodeInvalidTransition)
		}
	}

	followed := postStatus(t, engine, created.Data.RecordId, ticket.StatusFollowed)
	if followed.Error {
		t.Fatalf("draft to followed: %+v", followed)
	}
	if followed.Data.Editable {
		t.Fatal("followed recurring editable = true, want false")
	}
	if fmt.Sprint(followed.Data.NextStatuses) != "[draft closed]" {
		t.Fatalf("followed recurring nextStatuses = %v, want [draft closed]", followed.Data.NextStatuses)
	}
	for _, target := range []string{ticket.StatusReady, ticket.StatusDone} {
		if resp := postStatus(t, engine, created.Data.RecordId, target); resp.ErrorCode != ticket.ErrCodeInvalidTransition {
			t.Fatalf("followed recurring to %s errorCode = %q, want %q", target, resp.ErrorCode, ticket.ErrCodeInvalidTransition)
		}
	}

	closed := postStatus(t, engine, created.Data.RecordId, ticket.StatusClosed)
	if closed.Error {
		t.Fatalf("followed to closed: %+v", closed)
	}
	if fmt.Sprint(closed.Data.NextStatuses) != "[draft]" {
		t.Fatalf("closed recurring nextStatuses = %v, want [draft]", closed.Data.NextStatuses)
	}
	for _, target := range []string{ticket.StatusReady, ticket.StatusFollowed, ticket.StatusDone} {
		if resp := postStatus(t, engine, created.Data.RecordId, target); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
			t.Fatalf("closed recurring to %s errorCode = %q, want %q", target, resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
		}
	}
	reopened := postStatus(t, engine, created.Data.RecordId, ticket.StatusDraft)
	if reopened.Error || reopened.Data.Status != ticket.StatusDraft {
		t.Fatalf("closed to draft = %+v, want draft", reopened)
	}

	second := postCreateRecurring(t, engine, ticket.StatusDraft, ticket.RecurrenceMonthly, 0, 31, "14:00", "15:15")
	if second.Error {
		t.Fatalf("create second recurring: %+v", second)
	}
	if resp := postStatus(t, engine, second.Data.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("second to followed: %+v", resp)
	}
	if resp := postID(t, engine, "/ticket/delete", second.Data.RecordId); resp.Error {
		t.Fatalf("delete followed recurring: %+v", resp)
	}
	restored := decodeResp[recurrenceEntryJSON](t, serve(t, engine, http.MethodPost, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, second.Data.RecordId)))
	if restored.Error {
		t.Fatalf("restore recurring: %+v", restored)
	}
	if restored.Data.Status != ticket.StatusDraft {
		t.Fatalf("restored recurring status = %q, want %q", restored.Data.Status, ticket.StatusDraft)
	}
	assertRecurrenceSchedule(t, "restored", restored.Data.recurrenceScheduleJSON, ticket.RecurrenceMonthly, 0, 31, "14:00", "15:15")
	if restored.Data.RecurrenceWindowStart != second.Data.RecurrenceWindowStart || restored.Data.RecurrenceWindowEnd != second.Data.RecurrenceWindowEnd {
		t.Fatalf("restored window = %d/%d, want preserved %d/%d", restored.Data.RecurrenceWindowStart, restored.Data.RecurrenceWindowEnd, second.Data.RecurrenceWindowStart, second.Data.RecurrenceWindowEnd)
	}
}

func TestEditDraftEndpointsCarryRecurrenceFields(t *testing.T) {
	prepare(t)
	engine := newRouter()

	newBody := fmt.Sprintf(`{"recordId":%q,"title":"New recurring","home":"ticketbox","description":"d","status":"draft","editedAt":10,%s}`, newEditRecord1, recurrenceJSON(ticket.RecurrenceDaily, 0, 0, "09:00", "10:00"))
	newResp := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", newBody))
	if newResp.Error {
		t.Fatalf("save new ticket edit: %+v", newResp)
	}
	assertRecurrenceSchedule(t, "new edit", newResp.Data.recurrenceScheduleJSON, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	newList := decodeResp[struct {
		Edits []recurrenceEditJSON `json:"edits"`
	}](t, serve(t, engine, http.MethodGet, "/edit-draft/new/list", ""))
	if newList.Error || len(newList.Data.Edits) != 1 {
		t.Fatalf("new edit list = %+v, want one edit", newList)
	}
	assertRecurrenceSchedule(t, "new edit list", newList.Data.Edits[0].recurrenceScheduleJSON, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")

	newInvalid := []string{
		fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"ready","editedAt":1,%s}`, newEditRecord2, recurrenceJSON(ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")),
		fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"draft","editedAt":1,%s}`, newEditRecord2, recurrenceJSON("bogus", 0, 0, "09:00", "10:00")),
		fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"draft","editedAt":1,%s}`, newEditRecord2, recurrenceJSON(ticket.RecurrenceDaily, 0, 0, "09:00", "09:00")),
		fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"draft","editedAt":1,%s}`, newEditRecord2, recurrenceJSON(ticket.RecurrenceWeekly, 0, 0, "09:00", "10:00")),
	}
	for _, body := range newInvalid {
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", body))
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("new edit invalid response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
		}
	}

	draft := postCreateRecurring(t, engine, ticket.StatusDraft, ticket.RecurrenceDaily, 0, 0, "09:00", "10:00")
	if draft.Error {
		t.Fatalf("create draft recurring: %+v", draft)
	}
	ticketEditBody := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"Edited","home":"ticketbox","description":"d","prioritized":false,"editedAt":20,%s}`, newEditRecord3, draft.Data.RecordId, recurrenceJSON(ticket.RecurrenceMonthly, 0, 31, "14:00", "15:15"))
	ticketEdit := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", ticketEditBody))
	if ticketEdit.Error {
		t.Fatalf("save ticket edit: %+v", ticketEdit)
	}
	assertRecurrenceSchedule(t, "ticket edit", ticketEdit.Data.recurrenceScheduleJSON, ticket.RecurrenceMonthly, 0, 31, "14:00", "15:15")
	gotEdit := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+draft.Data.RecordId, ""))
	if gotEdit.Error {
		t.Fatalf("get ticket edit: %+v", gotEdit)
	}
	assertRecurrenceSchedule(t, "get ticket edit", gotEdit.Data.recurrenceScheduleJSON, ticket.RecurrenceMonthly, 0, 31, "14:00", "15:15")

	ticketEditInvalid := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"Edited","home":"ticketbox","description":"d","editedAt":21,%s}`, newEditRecord3, draft.Data.RecordId, recurrenceJSON(ticket.RecurrenceMonthly, 1, 31, "14:00", "15:15"))
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", ticketEditInvalid)); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("ticket edit invalid response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
	}

	ready := createTicket(t, engine, ticket.StatusReady)
	rejectedBody := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"Edited","home":"ticketbox","description":"d","editedAt":30,%s}`, "20123456789ABCDEFGHJKMNPQR4", ready.RecordId, recurrenceJSON(ticket.RecurrenceDaily, 0, 0, "09:00", "10:00"))
	rejected := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", rejectedBody))
	if !rejected.Error || rejected.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("ready ticket edit recurrence response = %+v, want %q", rejected, ticket.ErrCodeTicketReadOnly)
	}
	allowedBody := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"Edited","home":"ticketbox","description":"d","editedAt":31,%s}`, "20123456789ABCDEFGHJKMNPQR5", ready.RecordId, recurrenceJSON("", 0, 0, "", ""))
	allowed := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", allowedBody))
	if allowed.Error {
		t.Fatalf("ready ticket ordinary edit: %+v", allowed)
	}
	assertRecurrenceSchedule(t, "allowed ready edit", allowed.Data.recurrenceScheduleJSON, "", 0, 0, "", "")
}
