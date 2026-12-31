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

type recurrenceEntryJSON struct {
	RecordId              string   `json:"id"`
	Title                 string   `json:"title"`
	Status                string   `json:"status"`
	Recurrence            string   `json:"recurrence"`
	RecurrenceWindowStart int64    `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64    `json:"recurrenceWindowEnd"`
	NextStatuses          []string `json:"nextStatuses"`
	Editable              bool     `json:"editable"`
}

type recurrenceListJSON struct {
	Total   int64                 `json:"total"`
	Tickets []recurrenceEntryJSON `json:"tickets"`
}

type recurrenceEditJSON struct {
	RecordId              string `json:"recordId"`
	TicketId              string `json:"ticketId"`
	Title                 string `json:"title"`
	Status                string `json:"status"`
	Recurrence            string `json:"recurrence"`
	RecurrenceWindowStart int64  `json:"recurrenceWindowStart"`
	RecurrenceWindowEnd   int64  `json:"recurrenceWindowEnd"`
}

func recurrenceWindow() (int64, int64) {
	start := time.Date(2026, time.January, 31, 9, 0, 0, 0, time.Local).UnixMilli()
	return start, start + 60*60*1000
}

func postCreateRecurring(t *testing.T, engine *gin.Engine, status, recurrence string, start, end int64) miso.GnResp[recurrenceEntryJSON] {
	t.Helper()
	home := ensureWebHomeOption(t, "ticketbox")
	body := fmt.Sprintf(`{"title":"Recurring","home":%q,"description":"d","status":%q,"recurrence":%q,"recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, home, status, recurrence, start, end)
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

func updateRecurrenceRaw(t *testing.T, engine *gin.Engine, id, title, recurrence string, start, end int64) miso.GnResp[recurrenceEntryJSON] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"title":%q,"home":"ticketbox","description":"d","recurrence":%q,"recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, id, title, recurrence, start, end)
	return decodeResp[recurrenceEntryJSON](t, serve(t, engine, http.MethodPost, "/ticket/update", body))
}

func TestCreateTicketEndpointRecurrenceAndValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	start, end := recurrenceWindow()

	created := postCreateRecurring(t, engine, ticket.StatusDraft, "daily", start, end)
	if created.Error {
		t.Fatalf("create recurring: %+v", created)
	}
	if created.Data.Recurrence != "daily" || created.Data.RecurrenceWindowStart != start || created.Data.RecurrenceWindowEnd != end {
		t.Fatalf("created recurrence = %q %d %d, want daily %d %d", created.Data.Recurrence, created.Data.RecurrenceWindowStart, created.Data.RecurrenceWindowEnd, start, end)
	}
	got := getRecurrenceEntry(t, engine, created.Data.RecordId)
	if got.Recurrence != "daily" || got.RecurrenceWindowStart != start || got.RecurrenceWindowEnd != end {
		t.Fatalf("get recurrence = %+v, want daily window", got)
	}
	listed := listRecurrenceEntry(t, engine, created.Data.RecordId)
	if listed.Recurrence != "daily" || listed.RecurrenceWindowStart != start || listed.RecurrenceWindowEnd != end {
		t.Fatalf("list recurrence = %+v, want daily window", listed)
	}

	invalid := map[string]string{
		"bad preset":          fmt.Sprintf(`{"title":"t","home":"ticketbox","description":"d","status":"draft","recurrence":"yearly","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, start, end),
		"missing start":       fmt.Sprintf(`{"title":"t","home":"ticketbox","description":"d","status":"draft","recurrence":"daily","recurrenceWindowStart":0,"recurrenceWindowEnd":%d}`, end),
		"end not after start": fmt.Sprintf(`{"title":"t","home":"ticketbox","description":"d","status":"draft","recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, start, start),
		"non-draft status":    fmt.Sprintf(`{"title":"t","home":"ticketbox","description":"d","status":"ready","recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, start, end),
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
	if list.Error || list.Data.Total != 1 {
		t.Fatalf("list after failed creates = %+v, want total 1", list)
	}
}

func TestUpdateTicketEndpointRecurrenceDraftOnly(t *testing.T) {
	prepare(t)
	engine := newRouter()
	start, end := recurrenceWindow()

	created := postCreateRecurring(t, engine, ticket.StatusDraft, "daily", start, end)
	if created.Error {
		t.Fatalf("create recurring: %+v", created)
	}
	nextStart := start + 24*60*60*1000
	nextEnd := nextStart + 60*60*1000
	updated := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Renamed", "weekly", nextStart, nextEnd)
	if updated.Error {
		t.Fatalf("update recurring: %+v", updated)
	}
	if updated.Data.Recurrence != "weekly" || updated.Data.RecurrenceWindowStart != nextStart || updated.Data.RecurrenceWindowEnd != nextEnd {
		t.Fatalf("updated recurrence = %+v, want weekly next window", updated.Data)
	}
	if stored := listRecurrenceEntry(t, engine, created.Data.RecordId); stored.Recurrence != "weekly" || stored.RecurrenceWindowStart != nextStart || stored.RecurrenceWindowEnd != nextEnd {
		t.Fatalf("stored recurrence = %+v, want weekly next window", stored)
	}

	cleared := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Renamed", "", nextStart, nextEnd)
	if cleared.Error {
		t.Fatalf("clear recurrence: %+v", cleared)
	}
	if cleared.Data.Recurrence != "" || cleared.Data.RecurrenceWindowStart != 0 || cleared.Data.RecurrenceWindowEnd != 0 {
		t.Fatalf("cleared recurrence = %+v, want empty zeros", cleared.Data)
	}

	ordinaryReady := createTicket(t, engine, ticket.StatusReady)
	rejected := updateRecurrenceRaw(t, engine, ordinaryReady.RecordId, ordinaryReady.Title, "daily", start, end)
	if !rejected.Error || rejected.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("update ready recurrence response = %+v, want %q", rejected, ticket.ErrCodeTicketReadOnly)
	}
	if stored := listRecurrenceEntry(t, engine, ordinaryReady.RecordId); stored.Recurrence != "" || stored.RecurrenceWindowStart != 0 || stored.RecurrenceWindowEnd != 0 {
		t.Fatalf("ready recurrence after rejected update = %+v, want empty", stored)
	}

	invalid := updateRecurrenceRaw(t, engine, created.Data.RecordId, "Renamed", "bogus", start, end)
	if !invalid.Error || invalid.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("invalid update response = %+v, want %q", invalid, ticket.ErrCodeValidationFailed)
	}
}

func TestRecurringTemplateStatusEndpointGraphAndRestore(t *testing.T) {
	prepare(t)
	engine := newRouter()
	start, end := recurrenceWindow()

	created := postCreateRecurring(t, engine, ticket.StatusDraft, "daily", start, end)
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

	second := postCreateRecurring(t, engine, ticket.StatusDraft, "monthly", start, end)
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
	if restored.Data.Recurrence != "monthly" || restored.Data.RecurrenceWindowStart != start || restored.Data.RecurrenceWindowEnd != end {
		t.Fatalf("restored recurring fields = %+v, want monthly window preserved", restored.Data)
	}
}

func TestEditDraftEndpointsCarryRecurrenceFields(t *testing.T) {
	prepare(t)
	engine := newRouter()
	start, end := recurrenceWindow()

	newBody := fmt.Sprintf(`{"recordId":%q,"title":"New recurring","home":"ticketbox","description":"d","status":"draft","editedAt":10,"recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, newEditRecord1, start, end)
	newResp := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", newBody))
	if newResp.Error {
		t.Fatalf("save new ticket edit: %+v", newResp)
	}
	if newResp.Data.Recurrence != "daily" || newResp.Data.RecurrenceWindowStart != start || newResp.Data.RecurrenceWindowEnd != end {
		t.Fatalf("new edit recurrence = %+v, want daily window", newResp.Data)
	}
	newList := decodeResp[struct {
		Edits []recurrenceEditJSON `json:"edits"`
	}](t, serve(t, engine, http.MethodGet, "/edit-draft/new/list", ""))
	if newList.Error || len(newList.Data.Edits) != 1 || newList.Data.Edits[0].Recurrence != "daily" || newList.Data.Edits[0].RecurrenceWindowEnd != end {
		t.Fatalf("new edit list = %+v, want daily window", newList)
	}

	newInvalid := []string{
		fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"ready","editedAt":1,"recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, newEditRecord2, start, end),
		fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"draft","editedAt":1,"recurrence":"bogus","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, newEditRecord2, start, end),
		fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"draft","editedAt":1,"recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, newEditRecord2, start, start),
	}
	for _, body := range newInvalid {
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", body))
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("new edit invalid response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
		}
	}

	draft := postCreateRecurring(t, engine, ticket.StatusDraft, "daily", start, end)
	if draft.Error {
		t.Fatalf("create draft recurring: %+v", draft)
	}
	nextStart := start + 24*60*60*1000
	nextEnd := nextStart + 60*60*1000
	ticketEditBody := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"Edited","home":"ticketbox","description":"d","prioritized":false,"editedAt":20,"recurrence":"monthly","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, newEditRecord3, draft.Data.RecordId, nextStart, nextEnd)
	ticketEdit := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", ticketEditBody))
	if ticketEdit.Error {
		t.Fatalf("save ticket edit: %+v", ticketEdit)
	}
	if ticketEdit.Data.Recurrence != "monthly" || ticketEdit.Data.RecurrenceWindowStart != nextStart || ticketEdit.Data.RecurrenceWindowEnd != nextEnd {
		t.Fatalf("ticket edit recurrence = %+v, want monthly next window", ticketEdit.Data)
	}
	gotEdit := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+draft.Data.RecordId, ""))
	if gotEdit.Error || gotEdit.Data.Recurrence != "monthly" || gotEdit.Data.RecurrenceWindowStart != nextStart || gotEdit.Data.RecurrenceWindowEnd != nextEnd {
		t.Fatalf("get ticket edit = %+v, want monthly next window", gotEdit)
	}

	ready := createTicket(t, engine, ticket.StatusReady)
	rejectedBody := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"Edited","home":"ticketbox","description":"d","editedAt":30,"recurrence":"daily","recurrenceWindowStart":%d,"recurrenceWindowEnd":%d}`, "20123456789ABCDEFGHJKMNPQR4", ready.RecordId, start, end)
	rejected := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", rejectedBody))
	if !rejected.Error || rejected.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("ready ticket edit recurrence response = %+v, want %q", rejected, ticket.ErrCodeTicketReadOnly)
	}
	allowedBody := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"Edited","home":"ticketbox","description":"d","editedAt":31,"recurrence":"","recurrenceWindowStart":0,"recurrenceWindowEnd":0}`, "20123456789ABCDEFGHJKMNPQR5", ready.RecordId)
	allowed := decodeResp[recurrenceEditJSON](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", allowedBody))
	if allowed.Error {
		t.Fatalf("ready ticket ordinary edit: %+v", allowed)
	}
}
