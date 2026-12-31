// Seam: web HTTP handlers — /ticket/create, /ticket/list, /ticket/status, /ticket/update,
// /ticket/delete, /ticket/restore and /ticket/deleted through the miso gin router.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	testDBOnce sync.Once
	testDBPath string
	testDB     *gorm.DB
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ticketbox-web-test")
	if err != nil {
		os.Stderr.WriteString("temp dir: " + err.Error() + "\n")
		os.Exit(1)
	}
	testDBPath = filepath.Join(dir, "ticketbox.db")
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func prepare(t *testing.T) *gorm.DB {
	t.Helper()
	testDBOnce.Do(func() {
		miso.SetProp(sqlite.PropSqliteFile, testDBPath)
		testDB = sqlite.GetDB()
		if err := ticket.AutoMigrate(testDB); err != nil {
			t.Fatalf("migrate ticket: %v", err)
		}
		if err := editdraft.AutoMigrate(testDB); err != nil {
			t.Fatalf("migrate editdraft: %v", err)
		}
		if err := homeoption.AutoMigrate(testDB); err != nil {
			t.Fatalf("migrate homeoption: %v", err)
		}
		if err := remote.AutoMigrate(testDB); err != nil {
			t.Fatalf("migrate remote: %v", err)
		}
		if err := worker.AutoMigrate(testDB); err != nil {
			t.Fatalf("migrate worker: %v", err)
		}
	})
	if err := testDB.Exec("DELETE FROM " + ticket.TableTicket).Error; err != nil {
		t.Fatalf("clear tickets: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + ticket.TableAgentChat).Error; err != nil {
		t.Fatalf("clear agent chats: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + ticket.TableAgentChatCommandMessage).Error; err != nil {
		t.Fatalf("clear agent chat command messages: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + ticket.TableAgentChatRepo).Error; err != nil {
		t.Fatalf("clear agent chat repositories: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + ticket.TableAgentChatTicketLink).Error; err != nil {
		t.Fatalf("clear agent chat links: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + ticket.TableTicketImage).Error; err != nil {
		t.Fatalf("clear ticket images: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + editdraft.TableTicketEdit).Error; err != nil {
		t.Fatalf("clear ticket edits: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + editdraft.TableNewTicketEdit).Error; err != nil {
		t.Fatalf("clear new ticket edits: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + homeoption.TableHomeOption).Error; err != nil {
		t.Fatalf("clear home options: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + remote.TableRemoteSession).Error; err != nil {
		t.Fatalf("clear remote sessions: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + remote.TableRemoteSetting).Error; err != nil {
		t.Fatalf("clear remote setting: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + worker.TableWorkerSession).Error; err != nil {
		t.Fatalf("clear worker sessions: %v", err)
	}
	if err := testDB.Exec("DELETE FROM " + worker.TableWorkerState).Error; err != nil {
		t.Fatalf("clear worker states: %v", err)
	}
	return testDB
}

func ensureWebHomeOption(t *testing.T, name string) string {
	t.Helper()
	rail := miso.EmptyRail()
	if row, found, err := homeoption.FindActiveByExactName(rail, testDB, name); err != nil {
		t.Fatalf("find home option %q: %v", name, err)
	} else if found {
		return row.Name
	}
	if row, found, err := homeoption.FindActiveByName(rail, testDB, name); err != nil {
		t.Fatalf("find home option %q folded: %v", name, err)
	} else if found {
		return row.Name
	}
	created, err := homeoption.Create(rail, testDB, homeoption.CreateParam{Name: name, AbsolutePath: "/work/home"})
	if err != nil {
		t.Fatalf("ensure home option %q: %v", name, err)
	}
	return created.Name
}

func setWebTicketHome(t *testing.T, id, home string) {
	t.Helper()
	if err := testDB.Exec("UPDATE "+ticket.TableTicket+" SET home = ? WHERE record_id = ?", home, id).Error; err != nil {
		t.Fatalf("set ticket home %q: %v", home, err)
	}
}

var registerApiOnce sync.Once

func newRouter() *gin.Engine {
	registerApiOnce.Do(RegisterApi)
	return miso.TestRouter()
}

func serve(t *testing.T, engine *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:12345"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func decodeResp[T any](t *testing.T, rec *httptest.ResponseRecorder) miso.GnResp[T] {
	t.Helper()
	var resp miso.GnResp[T]
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp
}

func TestCreateTicketEndpoint(t *testing.T) {
	prepare(t)
	engine := newRouter()
	home := ensureWebHomeOption(t, "ticketbox")

	body := fmt.Sprintf(`{"title":"Ship the box","home":%q,"description":"The box lists tickets.","status":"ready"}`, home)
	rec := serve(t, engine, http.MethodPost, "/ticket/create", body)

	resp := decodeResp[ticket.Entry](t, rec)
	if resp.Error {
		t.Fatalf("error response: %+v", resp)
	}
	if resp.Data.RecordId == "" {
		t.Fatal("created ticket has no id")
	}
	if len(resp.Data.RecordId) != 27 {
		t.Fatalf("id = %q, %d characters, want 27", resp.Data.RecordId, len(resp.Data.RecordId))
	}
	if resp.Data.Title != "Ship the box" || resp.Data.Home != "ticketbox" || resp.Data.Description != "The box lists tickets." {
		t.Fatalf("entry fields = %+v", resp.Data)
	}
	if resp.Data.Status != ticket.StatusReady {
		t.Fatalf("status = %q, want %q", resp.Data.Status, ticket.StatusReady)
	}
	if resp.Data.CreatedAt.IsZero() || resp.Data.UpdatedAt.IsZero() {
		t.Fatalf("timestamps not set: %+v", resp.Data)
	}
}

type prioritizedEntryResult struct {
	Error          bool
	ErrorCode      string
	Msg            string
	Data           ticket.Entry
	HasPrioritized bool
}

func decodePrioritizedEntry(t *testing.T, rec *httptest.ResponseRecorder) prioritizedEntryResult {
	t.Helper()
	raw := decodeResp[json.RawMessage](t, rec)
	result := prioritizedEntryResult{Error: raw.Error, ErrorCode: raw.ErrorCode, Msg: raw.Msg}
	if len(raw.Data) == 0 || string(raw.Data) == "null" {
		return result
	}
	if err := json.Unmarshal(raw.Data, &result.Data); err != nil {
		t.Fatalf("decode entry data %s: %v", raw.Data, err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw.Data, &fields); err != nil {
		t.Fatalf("decode entry fields %s: %v", raw.Data, err)
	}
	_, result.HasPrioritized = fields["prioritized"]
	return result
}

func TestCreateTicketEndpointDefaultsPrioritizedFalseAndExposesField(t *testing.T) {
	prepare(t)
	engine := newRouter()
	home := ensureWebHomeOption(t, "ticketbox")

	body := fmt.Sprintf(`{"title":"Ship the box","home":%q,"description":"The box lists tickets.","status":"ready"}`, home)
	rec := serve(t, engine, http.MethodPost, "/ticket/create", body)
	resp := decodePrioritizedEntry(t, rec)
	if resp.Error {
		t.Fatalf("error response: %+v", resp)
	}
	if !resp.HasPrioritized {
		t.Fatalf("created response missing prioritized: %s", rec.Body.String())
	}
	if resp.Data.Prioritized {
		t.Fatalf("created prioritized = %v, want false", resp.Data.Prioritized)
	}

	getResp := decodePrioritizedEntry(t, serve(t, engine, http.MethodGet, "/ticket/get?id="+resp.Data.RecordId, ""))
	if getResp.Error {
		t.Fatalf("get: %+v", getResp)
	}
	if !getResp.HasPrioritized || getResp.Data.Prioritized {
		t.Fatalf("get prioritized = %+v, want present false", getResp)
	}
}

func TestCreateTicketEndpointGivesEachTicketItsOwnRecordId(t *testing.T) {
	prepare(t)
	engine := newRouter()

	first := createTicket(t, engine, ticket.StatusDraft)
	second := createTicket(t, engine, ticket.StatusDraft)
	if first.RecordId == second.RecordId {
		t.Fatalf("both creates returned id %q, want distinct ids", first.RecordId)
	}
	for _, id := range []string{first.RecordId, second.RecordId} {
		if len(id) != 27 {
			t.Fatalf("id = %q, %d characters, want 27", id, len(id))
		}
	}
}

func TestCreateTicketEndpointRejectsInvalidRequest(t *testing.T) {
	prepare(t)
	engine := newRouter()

	cases := map[string]string{
		"blank title":    `{"title":"  ","home":"ticketbox","description":"d","status":"draft"}`,
		"unknown status": `{"title":"t","home":"ticketbox","description":"d","status":"done"}`,
		"missing home":   `{"title":"t","description":"d","status":"draft"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			rec := serve(t, engine, http.MethodPost, "/ticket/create", body)

			resp := decodeResp[any](t, rec)
			if !resp.Error {
				t.Fatalf("expected error response, got %q", rec.Body.String())
			}
			if resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
		})
	}
}

func TestCreateTicketEndpointAllowsEmptyDescription(t *testing.T) {
	prepare(t)
	engine := newRouter()
	home := ensureWebHomeOption(t, "ticketbox")

	for _, body := range []string{
		fmt.Sprintf(`{"title":"t","home":%q,"status":"ready"}`, home),
		fmt.Sprintf(`{"title":"t","home":%q,"description":"   ","status":"draft"}`, home),
	} {
		resp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
		if resp.Error {
			t.Fatalf("create with body %s: %+v", body, resp)
		}
		if resp.Data.Description != "" {
			t.Fatalf("description = %q, want empty", resp.Data.Description)
		}
	}
}

func TestTicketListStatusesCarryDefaultFlag(t *testing.T) {
	prepare(t)
	engine := newRouter()
	type statusOptionJSON struct {
		Value     string `json:"value"`
		Default   *bool  `json:"default"`
		Creatable bool   `json:"creatable"`
	}
	type statusesRes struct {
		Statuses []statusOptionJSON `json:"statuses"`
	}
	for _, path := range []string{"/ticket/list?page=1&size=1", "/ticket/deleted?page=1&size=1"} {
		t.Run(path, func(t *testing.T) {
			resp := decodeResp[statusesRes](t, serve(t, engine, http.MethodGet, path, ""))
			if resp.Error {
				t.Fatalf("list: %+v", resp)
			}
			for _, status := range resp.Data.Statuses {
				if status.Default == nil {
					t.Fatalf("status %q has no default field", status.Value)
				}
				want := status.Value == ticket.StatusReady
				if *status.Default != want {
					t.Fatalf("status %q default = %v, want %v", status.Value, *status.Default, want)
				}
			}
		})
	}
}

func TestListTicketsEndpoint(t *testing.T) {
	prepare(t)
	engine := newRouter()
	home := ensureWebHomeOption(t, "ticketbox")

	for _, title := range []string{"older", "newer"} {
		body := fmt.Sprintf(`{"title":%q,"home":%q,"description":"d","status":"draft"}`, title, home)
		if rec := serve(t, engine, http.MethodPost, "/ticket/create", body); rec.Code != http.StatusOK {
			t.Fatalf("create %q: %d %s", title, rec.Code, rec.Body.String())
		}
	}

	rec := serve(t, engine, http.MethodGet, "/ticket/list?page=1&size=1", "")

	resp := decodeResp[ListTicketRes](t, rec)
	if resp.Error {
		t.Fatalf("error response: %+v", resp)
	}
	data := resp.Data
	if data.Page != 1 || data.Size != 1 {
		t.Fatalf("page/size = %d/%d, want 1/1", data.Page, data.Size)
	}
	if data.Total != 2 {
		t.Fatalf("total = %d, want 2", data.Total)
	}
	if data.MaxTitleLen != ticket.MaxTitleLen || data.MaxHomeLen != ticket.MaxHomeLen {
		t.Fatalf("limits = %d/%d, want %d/%d", data.MaxTitleLen, data.MaxHomeLen, ticket.MaxTitleLen, ticket.MaxHomeLen)
	}
	wantStatuses := []ticket.Status{
		{Value: "draft", Label: "Draft", Creatable: true},
		{Value: "ready", Label: "Ready", Creatable: true, Default: true},
		{Value: "followed", Label: "Followed", Remark: true},
		{Value: "done", Label: "Done", Remark: true},
		{Value: "closed", Label: "Closed"},
	}
	if len(data.Statuses) != len(wantStatuses) {
		t.Fatalf("statuses = %+v, want %+v", data.Statuses, wantStatuses)
	}
	for i, want := range wantStatuses {
		if data.Statuses[i] != want {
			t.Fatalf("statuses[%d] = %+v, want %+v", i, data.Statuses[i], want)
		}
	}
	if len(data.Tickets) != 1 || data.Tickets[0].Title != "newer" {
		t.Fatalf("tickets = %+v, want one row titled newer", data.Tickets)
	}
}

func createTicket(t *testing.T, engine *gin.Engine, status string) ticket.Entry {
	t.Helper()
	home := ensureWebHomeOption(t, "ticketbox")
	body := `{"title":"t","home":"` + home + `","description":"d","status":"` + status + `"}`
	resp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
	if resp.Error {
		t.Fatalf("create %q: %+v", status, resp)
	}
	return resp.Data
}

func postStatus(t *testing.T, engine *gin.Engine, id string, status string) miso.GnResp[ticket.Entry] {
	t.Helper()
	return postStatusRemark(t, engine, id, status, "")
}

func postStatusRemark(t *testing.T, engine *gin.Engine, id string, status string, remark string) miso.GnResp[ticket.Entry] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"status":%q,"remark":%q}`, id, status, remark)
	return decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/status", body))
}

func TestStatusTicketEndpointStoresRemark(t *testing.T) {
	prepare(t)
	engine := newRouter()

	ready := createTicket(t, engine, ticket.StatusReady)
	followed := postStatusRemark(t, engine, ready.RecordId, ticket.StatusFollowed, "  agent takes it  ")
	if followed.Error {
		t.Fatalf("ready to followed: %+v", followed)
	}
	if followed.Data.FollowedRemark != "agent takes it" {
		t.Fatalf("followedRemark = %q, want trimmed %q", followed.Data.FollowedRemark, "agent takes it")
	}
	if followed.Data.DoneRemark != "" {
		t.Fatalf("doneRemark = %q, want empty", followed.Data.DoneRemark)
	}

	done := postStatusRemark(t, engine, ready.RecordId, ticket.StatusDone, "finished it")
	if done.Error {
		t.Fatalf("followed to done: %+v", done)
	}
	if done.Data.DoneRemark != "finished it" || done.Data.FollowedRemark != "agent takes it" {
		t.Fatalf("remarks = %q/%q, want both kept", done.Data.FollowedRemark, done.Data.DoneRemark)
	}

	wrong := createTicket(t, engine, ticket.StatusReady)
	if resp := postStatusRemark(t, engine, wrong.RecordId, ticket.StatusClosed, "no"); resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("remark on close errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
	}
}

func TestStatusTicketEndpointReturnsUpdatedEntry(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := createTicket(t, engine, ticket.StatusDraft)
	if !created.Editable {
		t.Fatalf("created draft editable = false, want true")
	}
	if !slices.Equal(created.NextStatuses, []string{ticket.StatusReady, ticket.StatusClosed}) {
		t.Fatalf("created draft nextStatuses = %v, want [ready closed]", created.NextStatuses)
	}

	resp := postStatus(t, engine, created.RecordId, ticket.StatusReady)
	if resp.Error {
		t.Fatalf("status ready: %+v", resp)
	}
	if resp.Data.RecordId != created.RecordId {
		t.Fatalf("id = %q, want %q", resp.Data.RecordId, created.RecordId)
	}
	if resp.Data.Status != ticket.StatusReady {
		t.Fatalf("status = %q, want %q", resp.Data.Status, ticket.StatusReady)
	}
	if !resp.Data.Editable {
		t.Fatal("ready ticket editable = false, want true")
	}
	if !slices.Equal(resp.Data.NextStatuses, []string{ticket.StatusFollowed, ticket.StatusDraft, ticket.StatusClosed}) {
		t.Fatalf("ready nextStatuses = %v, want [followed draft closed]", resp.Data.NextStatuses)
	}
}

func TestStatusTicketEndpointMovesReadyAndFollowedToDraft(t *testing.T) {
	prepare(t)
	engine := newRouter()

	ready := createTicket(t, engine, ticket.StatusReady)
	time.Sleep(10 * time.Millisecond)
	readyDraft := postStatus(t, engine, ready.RecordId, ticket.StatusDraft)
	if readyDraft.Error {
		t.Fatalf("ready to draft: %+v", readyDraft)
	}
	if readyDraft.Data.Status != ticket.StatusDraft {
		t.Fatalf("status = %q, want %q", readyDraft.Data.Status, ticket.StatusDraft)
	}
	if !readyDraft.Data.Editable {
		t.Fatal("draft ticket editable = false, want true")
	}
	if !slices.Equal(readyDraft.Data.NextStatuses, []string{ticket.StatusReady, ticket.StatusClosed}) {
		t.Fatalf("draft nextStatuses = %v, want [ready closed]", readyDraft.Data.NextStatuses)
	}
	if !readyDraft.Data.UpdatedAt.After(ready.UpdatedAt) {
		t.Fatalf("updatedAt = %v, want after %v", readyDraft.Data.UpdatedAt, ready.UpdatedAt)
	}
	if readyDraft.Data.Title != ready.Title || readyDraft.Data.Home != ready.Home || readyDraft.Data.Description != ready.Description {
		t.Fatalf("draft entry = %+v, want fields unchanged from %+v", readyDraft.Data, ready)
	}

	followedReady := createTicket(t, engine, ticket.StatusReady)
	followed := postStatusRemark(t, engine, followedReady.RecordId, ticket.StatusFollowed, "agent takes it")
	if followed.Error {
		t.Fatalf("ready to followed: %+v", followed)
	}
	time.Sleep(10 * time.Millisecond)
	followedDraft := postStatus(t, engine, followedReady.RecordId, ticket.StatusDraft)
	if followedDraft.Error {
		t.Fatalf("followed to draft: %+v", followedDraft)
	}
	if followedDraft.Data.Status != ticket.StatusDraft {
		t.Fatalf("status = %q, want %q", followedDraft.Data.Status, ticket.StatusDraft)
	}
	if !followedDraft.Data.Editable {
		t.Fatal("draft ticket editable = false, want true")
	}
	if !slices.Equal(followedDraft.Data.NextStatuses, []string{ticket.StatusReady, ticket.StatusClosed}) {
		t.Fatalf("draft nextStatuses = %v, want [ready closed]", followedDraft.Data.NextStatuses)
	}
	if !followedDraft.Data.UpdatedAt.After(followed.Data.UpdatedAt) {
		t.Fatalf("updatedAt = %v, want after %v", followedDraft.Data.UpdatedAt, followed.Data.UpdatedAt)
	}
	if followedDraft.Data.FollowedRemark != "agent takes it" {
		t.Fatalf("followedRemark = %q, want %q", followedDraft.Data.FollowedRemark, "agent takes it")
	}
}

func TestStatusTicketEndpointRejectsRemarkOnDraftMoves(t *testing.T) {
	prepare(t)
	engine := newRouter()

	ready := createTicket(t, engine, ticket.StatusReady)
	if resp := postStatusRemark(t, engine, ready.RecordId, ticket.StatusDraft, "no"); resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("ready to draft with remark errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
	}

	followed := createTicket(t, engine, ticket.StatusReady)
	if resp := postStatus(t, engine, followed.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("ready to followed: %+v", resp)
	}
	if resp := postStatusRemark(t, engine, followed.RecordId, ticket.StatusDraft, "no"); resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("followed to draft with remark errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
	}
}

func TestStatusTicketEndpointErrorCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()

	draft := createTicket(t, engine, ticket.StatusDraft)
	if resp := postStatus(t, engine, draft.RecordId, ticket.StatusDone); resp.ErrorCode != ticket.ErrCodeInvalidTransition {
		t.Fatalf("draft to done errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeInvalidTransition)
	}
	if resp := postStatus(t, engine, "999999", ticket.StatusReady); resp.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown id errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketNotFound)
	}

	ready := createTicket(t, engine, ticket.StatusReady)
	if resp := postStatus(t, engine, ready.RecordId, ticket.StatusDone); resp.ErrorCode != ticket.ErrCodeInvalidTransition {
		t.Fatalf("ready to done errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeInvalidTransition)
	}
	if resp := postStatus(t, engine, ready.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("ready to followed: %+v", resp)
	}
	if resp := postStatus(t, engine, ready.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("followed to done: %+v", resp)
	}
	if resp := postStatus(t, engine, ready.RecordId, ticket.StatusReady); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("done to ready errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}

	for _, target := range []string{"bogus", ""} {
		if resp := postStatus(t, engine, draft.RecordId, target); resp.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("draft to %q errorCode = %q, want %q", target, resp.ErrorCode, ticket.ErrCodeValidationFailed)
		}
	}
	if resp := postStatus(t, engine, ready.RecordId, "bogus"); resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("done to unknown status errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
	}
}

func TestStatusTicketEndpointReopensClosedTicket(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := createTicket(t, engine, ticket.StatusDraft)
	if resp := postStatus(t, engine, created.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("draft to closed: %+v", resp)
	}
	resp := postStatus(t, engine, created.RecordId, ticket.StatusDraft)
	if resp.Error {
		t.Fatalf("closed to draft: %+v", resp)
	}
	if resp.Data.Status != ticket.StatusDraft {
		t.Fatalf("status = %q, want %q", resp.Data.Status, ticket.StatusDraft)
	}
}

func postUpdate(t *testing.T, engine *gin.Engine, id string, title, home, description string) miso.GnResp[ticket.Entry] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"title":%q,"home":%q,"description":%q}`, id, title, home, description)
	return decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/update", body))
}

func listTicket(t *testing.T, engine *gin.Engine, id string) ticket.Entry {
	t.Helper()
	resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if resp.Error {
		t.Fatalf("list: %+v", resp)
	}
	for _, entry := range resp.Data.Tickets {
		if entry.RecordId == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not returned by list", id)
	return ticket.Entry{}
}

func TestUpdateTicketEndpointReturnsUpdatedEntry(t *testing.T) {
	prepare(t)
	engine := newRouter()
	portal := ensureWebHomeOption(t, "portal")

	created := createTicket(t, engine, ticket.StatusDraft)

	resp := postUpdate(t, engine, created.RecordId, "Edited title", portal, "Edited description")
	if resp.Error {
		t.Fatalf("update: %+v", resp)
	}
	if resp.Data.RecordId != created.RecordId {
		t.Fatalf("id = %q, want %q", resp.Data.RecordId, created.RecordId)
	}
	if resp.Data.Title != "Edited title" || resp.Data.Home != portal || resp.Data.Description != "Edited description" {
		t.Fatalf("entry fields = %+v", resp.Data)
	}
	if resp.Data.Status != ticket.StatusDraft {
		t.Fatalf("status = %q, want %q", resp.Data.Status, ticket.StatusDraft)
	}
	if !resp.Data.Editable {
		t.Fatal("edited draft editable = false, want true")
	}

	stored := listTicket(t, engine, created.RecordId)
	if stored.Title != "Edited title" || stored.Home != "portal" || stored.Description != "Edited description" {
		t.Fatalf("listed ticket = %+v, want the edited fields", stored)
	}
}

func TestUpdateTicketEndpointAcceptsClearedDescription(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := createTicket(t, engine, ticket.StatusDraft)

	resp := postUpdate(t, engine, created.RecordId, "title", "ticketbox", "")
	if resp.Error {
		t.Fatalf("update: %+v", resp)
	}
	if stored := listTicket(t, engine, created.RecordId); stored.Description != "" {
		t.Fatalf("listed description = %q, want empty", stored.Description)
	}
}

func postUpdatePriority(t *testing.T, engine *gin.Engine, id, title, home, description string, prioritized bool) prioritizedEntryResult {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"title":%q,"home":%q,"description":%q,"prioritized":%t}`, id, title, home, description, prioritized)
	return decodePrioritizedEntry(t, serve(t, engine, http.MethodPost, "/ticket/update", body))
}

func TestUpdateTicketEndpointStoresPreservesAndClearsPrioritized(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := createTicket(t, engine, ticket.StatusReady)

	set := postUpdatePriority(t, engine, created.RecordId, "title", "ticketbox", "d", true)
	if set.Error {
		t.Fatalf("set prioritized: %+v", set)
	}
	if !set.HasPrioritized || !set.Data.Prioritized {
		t.Fatalf("updated prioritized = %+v, want present true", set)
	}
	stored := listTicket(t, engine, created.RecordId)
	if !stored.Prioritized {
		t.Fatalf("listed prioritized = %v, want true", stored.Prioritized)
	}

	omitted := postUpdate(t, engine, created.RecordId, "renamed", "ticketbox", "d")
	if omitted.Error || !omitted.Data.Prioritized {
		t.Fatalf("omitted prioritized response = %+v, want preserved true", omitted)
	}
	if stored := listTicket(t, engine, created.RecordId); !stored.Prioritized {
		t.Fatalf("listed prioritized after omit = %v, want true", stored.Prioritized)
	}

	cleared := postUpdatePriority(t, engine, created.RecordId, "renamed", "ticketbox", "d", false)
	if cleared.Error {
		t.Fatalf("clear prioritized: %+v", cleared)
	}
	if !cleared.HasPrioritized || cleared.Data.Prioritized {
		t.Fatalf("cleared prioritized = %+v, want present false", cleared)
	}
	if stored := listTicket(t, engine, created.RecordId); stored.Prioritized {
		t.Fatalf("listed prioritized after clear = %v, want false", stored.Prioritized)
	}
}

func TestUpdatePrioritizedOnNonEditableTicketReturnsReadOnlyAndKeepsValue(t *testing.T) {
	prepare(t)
	engine := newRouter()

	followedTicket := createTicket(t, engine, ticket.StatusReady)
	if resp := postUpdatePriority(t, engine, followedTicket.RecordId, "title", "ticketbox", "d", true); resp.Error {
		t.Fatalf("set ready prioritized: %+v", resp)
	}
	if resp := postStatus(t, engine, followedTicket.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("follow: %+v", resp)
	}
	if resp := postUpdatePriority(t, engine, followedTicket.RecordId, "title", "ticketbox", "d", false); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("followed errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}
	if stored := listTicket(t, engine, followedTicket.RecordId); !stored.Prioritized {
		t.Fatalf("followed prioritized = %v, want true", stored.Prioritized)
	}

	doneTicket := createTicket(t, engine, ticket.StatusReady)
	if resp := postUpdatePriority(t, engine, doneTicket.RecordId, "title", "ticketbox", "d", true); resp.Error {
		t.Fatalf("set done candidate prioritized: %+v", resp)
	}
	if resp := postStatus(t, engine, doneTicket.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("follow done candidate: %+v", resp)
	}
	if resp := postStatus(t, engine, doneTicket.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if resp := postUpdatePriority(t, engine, doneTicket.RecordId, "title", "ticketbox", "d", false); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("done errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}
	if stored := listTicket(t, engine, doneTicket.RecordId); !stored.Prioritized {
		t.Fatalf("done prioritized = %v, want true", stored.Prioritized)
	}

	closedTicket := createTicket(t, engine, ticket.StatusDraft)
	if resp := postUpdatePriority(t, engine, closedTicket.RecordId, "title", "ticketbox", "d", true); resp.Error {
		t.Fatalf("set closed candidate prioritized: %+v", resp)
	}
	if resp := postStatus(t, engine, closedTicket.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("close: %+v", resp)
	}
	if resp := postUpdatePriority(t, engine, closedTicket.RecordId, "title", "ticketbox", "d", false); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("closed errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}
	if stored := listTicket(t, engine, closedTicket.RecordId); !stored.Prioritized {
		t.Fatalf("closed prioritized = %v, want true", stored.Prioritized)
	}
}

func TestTicketPrioritizedPersistsAcrossTransitionsDeleteAndRestore(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := createTicket(t, engine, ticket.StatusReady)
	if resp := postUpdatePriority(t, engine, created.RecordId, "title", "ticketbox", "d", true); resp.Error {
		t.Fatalf("set prioritized: %+v", resp)
	}
	followed := decodePrioritizedEntry(t, serve(t, engine, http.MethodPost, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":%q,"remark":""}`, created.RecordId, ticket.StatusFollowed)))
	if followed.Error || !followed.HasPrioritized || !followed.Data.Prioritized {
		t.Fatalf("followed prioritized = %+v, want present true", followed)
	}
	done := decodePrioritizedEntry(t, serve(t, engine, http.MethodPost, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":%q,"remark":"done"}`, created.RecordId, ticket.StatusDone)))
	if done.Error || !done.HasPrioritized || !done.Data.Prioritized {
		t.Fatalf("done prioritized = %+v, want present true", done)
	}
	deleted := decodePrioritizedEntry(t, serve(t, engine, http.MethodPost, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, created.RecordId)))
	if deleted.Error || !deleted.HasPrioritized || !deleted.Data.Prioritized {
		t.Fatalf("deleted prioritized = %+v, want present true", deleted)
	}
	restored := decodePrioritizedEntry(t, serve(t, engine, http.MethodPost, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, created.RecordId)))
	if restored.Error || !restored.HasPrioritized || !restored.Data.Prioritized {
		t.Fatalf("restored prioritized = %+v, want present true", restored)
	}

	closed := createTicket(t, engine, ticket.StatusDraft)
	if resp := postUpdatePriority(t, engine, closed.RecordId, "title", "ticketbox", "d", true); resp.Error {
		t.Fatalf("set draft prioritized: %+v", resp)
	}
	if resp := postStatus(t, engine, closed.RecordId, ticket.StatusClosed); resp.Error || !resp.Data.Prioritized {
		t.Fatalf("closed prioritized = %+v, want true", resp)
	}
	reopened := postStatus(t, engine, closed.RecordId, ticket.StatusDraft)
	if reopened.Error || !reopened.Data.Prioritized {
		t.Fatalf("reopened prioritized = %+v, want true", reopened)
	}
}

func TestListTicketsEndpointKeepsUpdatedAtOrderForPrioritizedTicket(t *testing.T) {
	prepare(t)
	engine := newRouter()

	prioritized := createTicket(t, engine, ticket.StatusReady)
	if resp := postUpdatePriority(t, engine, prioritized.RecordId, prioritized.Title, prioritized.Home, prioritized.Description, true); resp.Error {
		t.Fatalf("set prioritized: %+v", resp)
	}
	nonPrioritized := createTicket(t, engine, ticket.StatusReady)
	time.Sleep(5 * time.Millisecond)
	if resp := postUpdate(t, engine, nonPrioritized.RecordId, "Updated later", nonPrioritized.Home, nonPrioritized.Description); resp.Error {
		t.Fatalf("update non-prioritized: %+v", resp)
	}

	resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list?status=ready&size=10", ""))
	if resp.Error {
		t.Fatalf("list: %+v", resp)
	}
	if len(resp.Data.Tickets) != 2 {
		t.Fatalf("tickets = %+v, want both ready tickets", resp.Data.Tickets)
	}
	if resp.Data.Tickets[0].RecordId != nonPrioritized.RecordId || resp.Data.Tickets[1].RecordId != prioritized.RecordId {
		t.Fatalf("list order = %s, %s; want updated non-prioritized %s before prioritized %s",
			resp.Data.Tickets[0].Title, resp.Data.Tickets[1].Title, nonPrioritized.RecordId, prioritized.RecordId)
	}
	if resp.Data.Tickets[0].Prioritized || !resp.Data.Tickets[1].Prioritized {
		t.Fatalf("list priorities = %v, %v; want false, true", resp.Data.Tickets[0].Prioritized, resp.Data.Tickets[1].Prioritized)
	}
}

func TestUpdateTicketEndpointErrorCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()

	draft := createTicket(t, engine, ticket.StatusDraft)
	if resp := postUpdate(t, engine, draft.RecordId, "  ", "ticketbox", "d"); resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank title errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
	}
	if resp := postUpdate(t, engine, "999999", "t", "ticketbox", "d"); resp.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown id errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketNotFound)
	}

	closed := createTicket(t, engine, ticket.StatusDraft)
	if resp := postStatus(t, engine, closed.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("draft to closed: %+v", resp)
	}
	if resp := postUpdate(t, engine, closed.RecordId, "t", "ticketbox", "d"); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("closed errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}

	done := createTicket(t, engine, ticket.StatusReady)
	if resp := postStatus(t, engine, done.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("ready to followed: %+v", resp)
	}
	if resp := postStatus(t, engine, done.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("followed to done: %+v", resp)
	}
	if resp := postUpdate(t, engine, done.RecordId, "t", "ticketbox", "d"); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("done errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}
}

func TestListTicketsEndpointFilters(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	home := ensureWebHomeOption(t, "ticketbox")
	otherRepo := ensureWebHomeOption(t, "OtherRepo")

	bodies := []string{
		fmt.Sprintf(`{"title":"Alpha draft","home":%q,"description":"d","status":"draft"}`, home),
		fmt.Sprintf(`{"title":"Alpha ready","home":%q,"description":"d","status":"ready"}`, home),
		fmt.Sprintf(`{"title":"Beta ready","home":%q,"description":"d","status":"ready"}`, home),
		fmt.Sprintf(`{"title":"Gamma done","home":%q,"description":"d","status":"ready"}`, home),
		fmt.Sprintf(`{"title":"Delta followed","home":%q,"description":"d","status":"ready"}`, home),
		fmt.Sprintf(`{"title":"Epsilon closed","home":%q,"description":"d","status":"draft"}`, otherRepo),
	}
	for _, body := range bodies {
		if rec := serve(t, engine, http.MethodPost, "/ticket/create", body); rec.Code != http.StatusOK {
			t.Fatalf("create %s: %d %s", body, rec.Code, rec.Body.String())
		}
	}
	if err := db.Exec("UPDATE "+ticket.TableTicket+" SET status = ? WHERE title = ?", ticket.StatusDone, "Gamma done").Error; err != nil {
		t.Fatalf("mark done: %v", err)
	}
	if err := db.Exec("UPDATE "+ticket.TableTicket+" SET status = ? WHERE title = ?", ticket.StatusFollowed, "Delta followed").Error; err != nil {
		t.Fatalf("mark followed: %v", err)
	}
	if err := db.Exec("UPDATE "+ticket.TableTicket+" SET status = ? WHERE title = ?", ticket.StatusClosed, "Epsilon closed").Error; err != nil {
		t.Fatalf("mark closed: %v", err)
	}

	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{"repeated status", "?status=draft&status=done", []string{"Alpha draft", "Gamma done"}},
		{"two statuses", "?status=ready&status=draft", []string{"Beta ready", "Alpha ready", "Alpha draft"}},
		{"trimmed keyword", "?q=%20alpha%20", []string{"Alpha ready", "Alpha draft"}},
		{"keyword and status", "?q=%20alpha%20&status=ready", []string{"Alpha ready"}},
		{"followed only", "?status=followed", []string{"Delta followed"}},
		{"home substring", "?home=otherrepo", []string{"Epsilon closed"}},
		{"home and status", "?home=ticketbox&status=ready", []string{"Beta ready", "Alpha ready"}},
		{"home makes keyword skip home", "?home=other&q=otherrepo", nil},
		{"home keeps keyword on title", "?home=other&q=epsilon", []string{"Epsilon closed"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(t, engine, http.MethodGet, "/ticket/list"+c.query, "")
			resp := decodeResp[ListTicketRes](t, rec)
			if resp.Error {
				t.Fatalf("error response: %+v", resp)
			}
			if int(resp.Data.Total) != len(c.want) {
				t.Fatalf("total = %d, want %d", resp.Data.Total, len(c.want))
			}
			if len(resp.Data.Tickets) != len(c.want) {
				t.Fatalf("tickets = %+v, want %v", resp.Data.Tickets, c.want)
			}
			for i, title := range c.want {
				if resp.Data.Tickets[i].Title != title {
					t.Fatalf("tickets[%d].title = %q, want %q", i, resp.Data.Tickets[i].Title, title)
				}
			}
		})
	}
}

func TestListTicketsEndpointRejectsUnknownStatus(t *testing.T) {
	prepare(t)
	engine := newRouter()

	for _, query := range []string{"?status=bogus", "?status=draft&status=bogus"} {
		t.Run(query, func(t *testing.T) {
			rec := serve(t, engine, http.MethodGet, "/ticket/list"+query, "")
			resp := decodeResp[ListTicketRes](t, rec)
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
			}
		})
	}
}

func postID(t *testing.T, engine *gin.Engine, path string, id string) miso.GnResp[ticket.Entry] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q}`, id)
	return decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, path, body))
}

func TestDeleteTicketEndpoint(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := createTicket(t, engine, ticket.StatusReady)

	resp := postID(t, engine, "/ticket/delete", created.RecordId)
	if resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	if resp.Data.RecordId != created.RecordId || resp.Data.Status != ticket.StatusReady {
		t.Fatalf("deleted entry = %+v, want id %q in status %q", resp.Data, created.RecordId, ticket.StatusReady)
	}
	if resp.Data.Deletable {
		t.Fatal("deleted entry deletable = true, want false")
	}

	list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if list.Error || list.Data.Total != 0 || len(list.Data.Tickets) != 0 {
		t.Fatalf("list after delete = %+v, want empty", list)
	}

	del := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/deleted", ""))
	if del.Error {
		t.Fatalf("deleted list: %+v", del)
	}
	if del.Data.Total != 1 || len(del.Data.Tickets) != 1 {
		t.Fatalf("deleted list = %d rows, total %d, want 1", len(del.Data.Tickets), del.Data.Total)
	}
	entry := del.Data.Tickets[0]
	if entry.RecordId != created.RecordId || entry.Status != ticket.StatusReady {
		t.Fatalf("deleted entry = %+v, want id %q in status %q", entry, created.RecordId, ticket.StatusReady)
	}
	if !entry.Restorable {
		t.Fatal("deleted entry restorable = false, want true")
	}
}

func TestRestoreTicketEndpoint(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := createTicket(t, engine, ticket.StatusDraft)
	if resp := postID(t, engine, "/ticket/delete", created.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}

	resp := postID(t, engine, "/ticket/restore", created.RecordId)
	if resp.Error {
		t.Fatalf("restore: %+v", resp)
	}
	if resp.Data.RecordId != created.RecordId || resp.Data.Status != ticket.StatusDraft {
		t.Fatalf("restored entry = %+v, want id %q in status %q", resp.Data, created.RecordId, ticket.StatusDraft)
	}
	if resp.Data.Restorable || !resp.Data.Deletable {
		t.Fatalf("restored flags = restorable %v deletable %v, want false/true", resp.Data.Restorable, resp.Data.Deletable)
	}

	list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if list.Error || list.Data.Total != 1 {
		t.Fatalf("list after restore = %+v, want one ticket", list)
	}
	del := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/deleted", ""))
	if del.Error || del.Data.Total != 0 {
		t.Fatalf("deleted list after restore = %+v, want empty", del)
	}
}

func TestDeleteAndRestoreEndpointsUnknownId(t *testing.T) {
	prepare(t)
	engine := newRouter()

	for _, path := range []string{"/ticket/delete", "/ticket/restore"} {
		t.Run(path, func(t *testing.T) {
			resp := postID(t, engine, path, "999999")
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketNotFound {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeTicketNotFound)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
		})
	}
}

func TestDeletedTicketsEndpointFiltersAndPages(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	home := ensureWebHomeOption(t, "ticketbox")

	created := make(map[string]ticket.Entry)
	for _, spec := range []struct{ title, status string }{
		{"needle draft", ticket.StatusDraft},
		{"needle ready", ticket.StatusReady},
		{"other ready", ticket.StatusReady},
		{"live needle", ticket.StatusDraft},
	} {
		body := fmt.Sprintf(`{"title":%q,"home":%q,"description":"d","status":%q}`, spec.title, home, spec.status)
		resp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
		if resp.Error {
			t.Fatalf("create %q: %+v", spec.title, resp)
		}
		created[spec.title] = resp.Data
	}
	for _, title := range []string{"needle draft", "needle ready", "other ready"} {
		if rec := serve(t, engine, http.MethodPost, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, created[title].RecordId)); rec.Code != http.StatusOK {
			t.Fatalf("delete %q: %d %s", title, rec.Code, rec.Body.String())
		}
	}
	if err := db.Exec("UPDATE "+ticket.TableTicket+" SET status = ? WHERE record_id = ?", ticket.StatusDone, created["needle draft"].RecordId).Error; err != nil {
		t.Fatalf("mark done: %v", err)
	}

	cases := []struct {
		name  string
		query string
		total int
		want  []string
	}{
		{"all", "", 3, []string{"other ready", "needle ready", "needle draft"}},
		{"keyword", "?q=%20NEEDLE%20", 2, []string{"needle ready", "needle draft"}},
		{"status", "?status=ready", 2, []string{"other ready", "needle ready"}},
		{"keyword and status", "?q=needle&status=done", 1, []string{"needle draft"}},
		{"page one", "?page=1&size=2", 3, []string{"other ready", "needle ready"}},
		{"page two", "?page=2&size=2", 3, []string{"needle draft"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/deleted"+c.query, ""))
			if resp.Error {
				t.Fatalf("deleted list: %+v", resp)
			}
			data := resp.Data
			if data.MaxTitleLen != ticket.MaxTitleLen || data.MaxHomeLen != ticket.MaxHomeLen {
				t.Fatalf("limits = %d/%d, want %d/%d", data.MaxTitleLen, data.MaxHomeLen, ticket.MaxTitleLen, ticket.MaxHomeLen)
			}
			if len(data.Statuses) != len(ticket.Statuses()) {
				t.Fatalf("statuses = %+v, want the full option list", data.Statuses)
			}
			if data.Page < 1 || data.Size < 1 {
				t.Fatalf("page/size = %d/%d, want defaults applied", data.Page, data.Size)
			}
			if int(data.Total) != c.total || len(data.Tickets) != len(c.want) {
				t.Fatalf("deleted list = %d rows, total %d, want %d rows of %d", len(data.Tickets), data.Total, len(c.want), c.total)
			}
			for i, title := range c.want {
				if data.Tickets[i].Title != title {
					t.Fatalf("tickets[%d].title = %q, want %q", i, data.Tickets[i].Title, title)
				}
				if !data.Tickets[i].Restorable || data.Tickets[i].Deletable {
					t.Fatalf("tickets[%d] flags = restorable %v deletable %v, want true/false",
						i, data.Tickets[i].Restorable, data.Tickets[i].Deletable)
				}
			}
		})
	}
}

func TestDeletedTicketsEndpointRejectsUnknownStatus(t *testing.T) {
	prepare(t)
	engine := newRouter()

	resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/deleted?status=bogus", ""))
	if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
	}
}

func TestListTicketsEndpointDefaultsAndSizeRange(t *testing.T) {
	prepare(t)
	engine := newRouter()

	rec := serve(t, engine, http.MethodGet, "/ticket/list", "")
	resp := decodeResp[ListTicketRes](t, rec)
	if resp.Error {
		t.Fatalf("error response: %+v", resp)
	}
	if resp.Data.Page != 1 || resp.Data.Size != ticket.DefaultSize {
		t.Fatalf("defaults = page %d size %d, want 1/%d", resp.Data.Page, resp.Data.Size, ticket.DefaultSize)
	}
	if resp.Data.Tickets == nil {
		t.Fatal("empty list serialized tickets as null, want []")
	}

	rec = serve(t, engine, http.MethodGet, "/ticket/list?size=201", "")
	resp = decodeResp[ListTicketRes](t, rec)
	if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("size 201 response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
	}

	for _, query := range []string{"?page=-1", "?size=-1"} {
		rec = serve(t, engine, http.MethodGet, "/ticket/list"+query, "")
		resp = decodeResp[ListTicketRes](t, rec)
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("%s response = %+v, want %q", query, resp, ticket.ErrCodeValidationFailed)
		}
	}
}

func TestTicketListEndpointsPageSizeContract(t *testing.T) {
	prepare(t)
	engine := newRouter()

	for _, endpoint := range []string{"/ticket/list", "/ticket/deleted"} {
		t.Run(endpoint, func(t *testing.T) {
			for _, query := range []string{"", "?size=0", "?page=0", "?page=0&size=0"} {
				resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, endpoint+query, ""))
				if resp.Error {
					t.Fatalf("%s%s error: %+v", endpoint, query, resp)
				}
				if resp.Data.Page != 1 || resp.Data.Size != 15 {
					t.Fatalf("%s%s = page %d size %d, want 1/15", endpoint, query, resp.Data.Page, resp.Data.Size)
				}
			}
			for _, size := range []int{1, 7, 200} {
				query := fmt.Sprintf("?size=%d", size)
				resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, endpoint+query, ""))
				if resp.Error {
					t.Fatalf("%s%s error: %+v", endpoint, query, resp)
				}
				if resp.Data.Page != 1 || resp.Data.Size != size {
					t.Fatalf("%s%s = page %d size %d, want 1/%d", endpoint, query, resp.Data.Page, resp.Data.Size, size)
				}
			}
			for _, query := range []string{"?size=201", "?size=-1", "?page=-1"} {
				resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, endpoint+query, ""))
				if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
					t.Fatalf("%s%s = %+v, want %q", endpoint, query, resp, ticket.ErrCodeValidationFailed)
				}
			}
		})
	}
}
