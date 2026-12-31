// Seam: web HTTP handlers — /home-option/create, /home-option/list, /home-option/update and
// /home-option/delete through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"github.com/gin-gonic/gin"
)

type homeOptionEntryData struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	AbsolutePath string `json:"absolutePath"`
	ExtraPrompt  string `json:"extraPrompt"`
	MaxWorkers   int    `json:"maxWorkers"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
}

type homeOptionListData struct {
	Page        int                   `json:"page"`
	Size        int                   `json:"size"`
	Total       int64                 `json:"total"`
	MaxNameLen  int                   `json:"maxNameLen"`
	HomeOptions []homeOptionEntryData `json:"homeOptions"`
}

func postHomeOptionCreate(t *testing.T, engine *gin.Engine, name string) miso.GnResp[homeOptionEntryData] {
	t.Helper()
	body := fmt.Sprintf(`{"name":%q,"absolutePath":"/work/home"}`, name)
	return decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create", body))
}

func getHomeOptionList(t *testing.T, engine *gin.Engine, query string) miso.GnResp[homeOptionListData] {
	t.Helper()
	return decodeResp[homeOptionListData](t, serve(t, engine, http.MethodGet, "/home-option/list"+query, ""))
}

func TestHomeOptionListEndpointStartsEmpty(t *testing.T) {
	prepare(t)
	engine := newRouter()

	rec := serve(t, engine, http.MethodGet, "/home-option/list", "")
	resp := decodeResp[homeOptionListData](t, rec)
	if resp.Error {
		t.Fatalf("error response: %+v", resp)
	}
	data := resp.Data
	if data.Page != 1 || data.Size != homeoption.DefaultSize {
		t.Fatalf("page/size = %d/%d, want 1/%d", data.Page, data.Size, homeoption.DefaultSize)
	}
	if data.Total != 0 {
		t.Fatalf("total = %d, want 0", data.Total)
	}
	if data.MaxNameLen != homeoption.MaxNameLen {
		t.Fatalf("maxNameLen = %d, want %d", data.MaxNameLen, homeoption.MaxNameLen)
	}
	if data.HomeOptions == nil || len(data.HomeOptions) != 0 {
		t.Fatalf("homeOptions = %#v, want empty", data.HomeOptions)
	}
	if !strings.Contains(rec.Body.String(), `"homeOptions":[]`) {
		t.Fatalf("body = %s, want empty homeOptions array", rec.Body.String())
	}
}

func TestHomeOptionListEndpointPageSizeContract(t *testing.T) {
	prepare(t)
	engine := newRouter()

	for _, query := range []string{"", "?size=0", "?page=0", "?page=0&size=0"} {
		resp := getHomeOptionList(t, engine, query)
		if resp.Error {
			t.Fatalf("/home-option/list%s error: %+v", query, resp)
		}
		if resp.Data.Page != 1 || resp.Data.Size != 15 {
			t.Fatalf("/home-option/list%s = page %d size %d, want 1/15", query, resp.Data.Page, resp.Data.Size)
		}
	}
	for _, size := range []int{1, 7, 200} {
		query := fmt.Sprintf("?size=%d", size)
		resp := getHomeOptionList(t, engine, query)
		if resp.Error {
			t.Fatalf("/home-option/list%s error: %+v", query, resp)
		}
		if resp.Data.Page != 1 || resp.Data.Size != size {
			t.Fatalf("/home-option/list%s = page %d size %d, want 1/%d", query, resp.Data.Page, resp.Data.Size, size)
		}
	}
	for _, query := range []string{"?size=201", "?size=-1", "?page=-1"} {
		resp := getHomeOptionList(t, engine, query)
		if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
			t.Fatalf("/home-option/list%s = %+v, want %q", query, resp, homeoption.ErrCodeValidationFailed)
		}
	}
}

func TestHomeOptionCreateEndpointReturnsTrimmedEntry(t *testing.T) {
	prepare(t)
	engine := newRouter()

	rec := serve(t, engine, http.MethodPost, "/home-option/create", `{"name":"  TICKETBOX  ","absolutePath":"/work/ticketbox"}`)
	resp := decodeResp[homeOptionEntryData](t, rec)
	if resp.Error {
		t.Fatalf("error response: %+v", resp)
	}
	entry := resp.Data
	if len(entry.ID) != 27 {
		t.Fatalf("id = %q, %d characters, want 27", entry.ID, len(entry.ID))
	}
	if entry.Name != "TICKETBOX" {
		t.Fatalf("name = %q, want %q", entry.Name, "TICKETBOX")
	}
	if entry.CreatedAt <= 0 || entry.UpdatedAt <= 0 {
		t.Fatalf("timestamps = %d/%d, want positive", entry.CreatedAt, entry.UpdatedAt)
	}
	if strings.Contains(rec.Body.String(), `"recordId"`) {
		t.Fatalf("body = %s, must expose id, not recordId", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "nameFolded") || strings.Contains(rec.Body.String(), "name_folded") {
		t.Fatalf("body = %s, must not expose derived name_folded", rec.Body.String())
	}
	second := postHomeOptionCreate(t, engine, "portal")
	if second.Error || second.Data.ID == entry.ID {
		t.Fatalf("second create = %+v, want distinct id", second.Data)
	}
}

func TestHomeOptionCreateAndListEndpointsCarryFieldsAndRequirePath(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create",
		`{"name":"  TICKETBOX  ","absolutePath":"  /Users/me/./ticketbox/  ","extraPrompt":"  Load skill\nFollow steps  "}`))
	if created.Error {
		t.Fatalf("create: %+v", created)
	}
	if created.Data.AbsolutePath != "/Users/me/ticketbox" {
		t.Fatalf("absolutePath = %q, want cleaned %q", created.Data.AbsolutePath, "/Users/me/ticketbox")
	}
	if created.Data.ExtraPrompt != "Load skill\nFollow steps" {
		t.Fatalf("extraPrompt = %q, want trimmed with internal newline", created.Data.ExtraPrompt)
	}

	for _, body := range []string{
		`{"name":"portal"}`,
		`{"name":"blank","absolutePath":"   ","extraPrompt":" \n\t "}`,
	} {
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/create", body))
		if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
			t.Fatalf("create %s = %+v, want %q", body, resp, homeoption.ErrCodeValidationFailed)
		}
	}

	list := getHomeOptionList(t, engine, "")
	if list.Error {
		t.Fatalf("list: %+v", list)
	}
	if list.Data.Total != 1 || len(list.Data.HomeOptions) != 1 {
		t.Fatalf("list = %+v, want only valid entry", list.Data)
	}
	got := list.Data.HomeOptions[0]
	if got.AbsolutePath != "/Users/me/ticketbox" || got.ExtraPrompt != "Load skill\nFollow steps" {
		t.Fatalf("list entry = %+v, want stored fields", got)
	}
}

func TestHomeOptionCreateEndpointValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := postHomeOptionCreate(t, engine, "ticketbox")
	if created.Error {
		t.Fatalf("create ticketbox: %+v", created)
	}
	tooLong := strings.Repeat("x", homeoption.MaxNameLen+1)
	cases := map[string]string{
		"blank name":     `{"name":"   ","absolutePath":"/work/valid"}`,
		"overlong name":  fmt.Sprintf(`{"name":%q,"absolutePath":"/work/valid"}`, tooLong),
		"duplicate name": `{"name":"  TICKETBOX  ","absolutePath":"/work/valid"}`,
		"missing name":   `{"absolutePath":"/work/valid"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/create", body))
			if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, homeoption.ErrCodeValidationFailed)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
		})
	}
}

func TestHomeOptionListEndpointOrdersSearchesAndPages(t *testing.T) {
	prepare(t)
	engine := newRouter()

	first := postHomeOptionCreate(t, engine, "Alpha TICKETBOX")
	second := postHomeOptionCreate(t, engine, "Beta portal")
	if first.Error || second.Error {
		t.Fatalf("create: %+v / %+v", first, second)
	}

	pageOne := getHomeOptionList(t, engine, "?page=1&size=1")
	if pageOne.Error {
		t.Fatalf("list page 1: %+v", pageOne)
	}
	if pageOne.Data.Total != 2 || len(pageOne.Data.HomeOptions) != 1 || pageOne.Data.HomeOptions[0].ID != second.Data.ID {
		t.Fatalf("page 1 = %+v, want newest %q", pageOne.Data, second.Data.ID)
	}
	if pageOne.Data.HomeOptions[0].Name != "Beta portal" {
		t.Fatalf("name = %q, want %q", pageOne.Data.HomeOptions[0].Name, "Beta portal")
	}

	search := getHomeOptionList(t, engine, "?q=%20ticketbox%20")
	if search.Error {
		t.Fatalf("search: %+v", search)
	}
	if search.Data.Total != 1 || len(search.Data.HomeOptions) != 1 || search.Data.HomeOptions[0].ID != first.Data.ID {
		t.Fatalf("search ticketbox = %+v, want only %q", search.Data, first.Data.ID)
	}
	if search.Data.MaxNameLen != homeoption.MaxNameLen {
		t.Fatalf("maxNameLen = %d, want %d", search.Data.MaxNameLen, homeoption.MaxNameLen)
	}

	if max := getHomeOptionList(t, engine, "?size=200"); max.Error {
		t.Fatalf("max size: %+v", max)
	}
	for _, query := range []string{"?page=-1", "?size=-1", "?size=201"} {
		t.Run(query, func(t *testing.T) {
			resp := getHomeOptionList(t, engine, query)
			if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, homeoption.ErrCodeValidationFailed)
			}
		})
	}
}

func TestHomeOptionUpdateReplacesFieldsAndRequiresPath(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create",
		`{"name":"ticketbox","absolutePath":"/old","extraPrompt":"old prompt"}`))
	if created.Error {
		t.Fatalf("create: %+v", created)
	}

	updated := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"ticketbox","absolutePath":"  /new/path  ","extraPrompt":"  prompt A\nprompt B  "}`, created.Data.ID)))
	if updated.Error {
		t.Fatalf("update fields: %+v", updated)
	}
	if updated.Data.AbsolutePath != "/new/path" || updated.Data.ExtraPrompt != "prompt A\nprompt B" {
		t.Fatalf("updated fields = %q / %q, want trimmed values with newline", updated.Data.AbsolutePath, updated.Data.ExtraPrompt)
	}

	for _, body := range []string{
		fmt.Sprintf(`{"id":%q,"name":"ticketbox"}`, created.Data.ID),
		fmt.Sprintf(`{"id":%q,"name":"ticketbox","absolutePath":"   ","extraPrompt":" \n\t "}`, created.Data.ID),
	} {
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/update", body))
		if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
			t.Fatalf("update %s = %+v, want %q", body, resp, homeoption.ErrCodeValidationFailed)
		}
	}

	partial := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"ticketbox","absolutePath":"/only"}`, created.Data.ID)))
	if partial.Error {
		t.Fatalf("update partial fields: %+v", partial)
	}
	if partial.Data.AbsolutePath != "/only" || partial.Data.ExtraPrompt != "" {
		t.Fatalf("partial update fields = %q / %q, want /only and empty", partial.Data.AbsolutePath, partial.Data.ExtraPrompt)
	}

	list := getHomeOptionList(t, engine, "")
	if list.Error || len(list.Data.HomeOptions) != 1 {
		t.Fatalf("list = %+v, want one entry", list)
	}
	if list.Data.HomeOptions[0].AbsolutePath != "/only" || list.Data.HomeOptions[0].ExtraPrompt != "" {
		t.Fatalf("list after update = %+v, want /only and empty prompt", list.Data.HomeOptions[0])
	}
}

func postHomeOptionUpdate(t *testing.T, engine *gin.Engine, id, name string) miso.GnResp[homeOptionEntryData] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"name":%q,"absolutePath":"/work/home"}`, id, name)
	return decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/update", body))
}

func postHomeOptionDelete(t *testing.T, engine *gin.Engine, id string) miso.GnResp[homeOptionEntryData] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q}`, id)
	return decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/delete", body))
}

func TestHomeOptionUpdateEndpointRenamesAndValidates(t *testing.T) {
	prepare(t)
	engine := newRouter()

	ticketbox := postHomeOptionCreate(t, engine, "ticketbox")
	if ticketbox.Error {
		t.Fatalf("create ticketbox: %+v", ticketbox)
	}
	portal := postHomeOptionCreate(t, engine, "portal")
	if portal.Error {
		t.Fatalf("create portal: %+v", portal)
	}

	renamed := postHomeOptionUpdate(t, engine, ticketbox.Data.ID, "  TICKETBOX  ")
	if renamed.Error {
		t.Fatalf("rename: %+v", renamed)
	}
	if renamed.Data.ID != ticketbox.Data.ID || renamed.Data.Name != "TICKETBOX" {
		t.Fatalf("renamed = %+v, want id %q named TICKETBOX", renamed.Data, ticketbox.Data.ID)
	}
	if renamed.Data.CreatedAt != ticketbox.Data.CreatedAt {
		t.Fatalf("createdAt = %d, want unchanged %d", renamed.Data.CreatedAt, ticketbox.Data.CreatedAt)
	}
	if renamed.Data.UpdatedAt < ticketbox.Data.UpdatedAt {
		t.Fatalf("updatedAt = %d, want not before %d", renamed.Data.UpdatedAt, ticketbox.Data.UpdatedAt)
	}

	cases := []struct {
		name string
		body string
		code string
	}{
		{"duplicate case-insensitive", fmt.Sprintf(`{"id":%q,"name":"PORTAL","absolutePath":"/work/valid"}`, ticketbox.Data.ID), homeoption.ErrCodeValidationFailed},
		{"blank name", fmt.Sprintf(`{"id":%q,"name":"  ","absolutePath":"/work/valid"}`, ticketbox.Data.ID), homeoption.ErrCodeValidationFailed},
		{"unknown id", `{"id":"nosuchid","name":"valid","absolutePath":"/work/valid"}`, homeoption.ErrCodeHomeOptionNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/update", c.body))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
		})
	}
}

func TestHomeOptionDeleteEndpointHidesAndAllowsReAdd(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := postHomeOptionCreate(t, engine, "ticketbox")
	if created.Error {
		t.Fatalf("create: %+v", created)
	}
	deleted := postHomeOptionDelete(t, engine, created.Data.ID)
	if deleted.Error {
		t.Fatalf("delete: %+v", deleted)
	}
	if deleted.Data.ID != created.Data.ID || deleted.Data.Name != "ticketbox" {
		t.Fatalf("deleted = %+v, want original entry", deleted.Data)
	}
	again := postHomeOptionDelete(t, engine, created.Data.ID)
	if again.Error || again.Data.ID != created.Data.ID {
		t.Fatalf("second delete = %+v, want idempotent success", again)
	}

	list := getHomeOptionList(t, engine, "")
	if list.Error || list.Data.Total != 0 || len(list.Data.HomeOptions) != 0 {
		t.Fatalf("list after delete = %+v, want empty", list.Data)
	}
	if search := getHomeOptionList(t, engine, "?q=ticketbox"); search.Error || search.Data.Total != 0 {
		t.Fatalf("search after delete = %+v, want no match", search.Data)
	}
	if resp := postHomeOptionUpdate(t, engine, created.Data.ID, "renamed"); !resp.Error || resp.ErrorCode != homeoption.ErrCodeHomeOptionNotFound {
		t.Fatalf("update deleted = %+v, want %q", resp, homeoption.ErrCodeHomeOptionNotFound)
	}
	if resp := postHomeOptionDelete(t, engine, "nosuchid"); !resp.Error || resp.ErrorCode != homeoption.ErrCodeHomeOptionNotFound {
		t.Fatalf("delete unknown = %+v, want %q", resp, homeoption.ErrCodeHomeOptionNotFound)
	}

	reAdded := postHomeOptionCreate(t, engine, "TICKETBOX")
	if reAdded.Error {
		t.Fatalf("re-add: %+v", reAdded)
	}
	if reAdded.Data.ID == created.Data.ID {
		t.Fatalf("re-added id = %q, want a new id", reAdded.Data.ID)
	}
	restore := serve(t, engine, http.MethodPost, "/home-option/restore", fmt.Sprintf(`{"id":%q}`, created.Data.ID))
	if restore.Code != http.StatusNotFound {
		t.Fatalf("restore status = %d, want 404 (no restore endpoint)", restore.Code)
	}
}

func TestHomeOptionMutationsLeaveTicketsUnchanged(t *testing.T) {
	prepare(t)
	engine := newRouter()

	created := postHomeOptionCreate(t, engine, "ticketbox")
	if created.Error {
		t.Fatalf("create home option: %+v", created)
	}
	ticketRec := serve(t, engine, http.MethodPost, "/ticket/create", `{"title":"t","home":"ticketbox","description":"d","status":"draft"}`)
	if ticketRec.Code != http.StatusOK {
		t.Fatalf("create ticket: %d %s", ticketRec.Code, ticketRec.Body.String())
	}
	if resp := postHomeOptionUpdate(t, engine, created.Data.ID, "portal"); resp.Error {
		t.Fatalf("rename home option: %+v", resp)
	}
	if resp := postHomeOptionDelete(t, engine, created.Data.ID); resp.Error {
		t.Fatalf("delete home option: %+v", resp)
	}

	list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if list.Error {
		t.Fatalf("ticket list: %+v", list)
	}
	if len(list.Data.Tickets) != 1 || list.Data.Tickets[0].Home != "ticketbox" {
		t.Fatalf("tickets = %+v, want Home ticketbox unchanged", list.Data.Tickets)
	}
}

func TestHomeOptionMaxWorkersDefaultsValidatesPreservesAndIsReturned(t *testing.T) {
	prepare(t)
	engine := newRouter()

	defaultedRec := serve(t, engine, http.MethodPost, "/home-option/create", `{"name":"defaulted","absolutePath":"/work/defaulted"}`)
	defaulted := decodeResp[homeOptionEntryData](t, defaultedRec)
	if defaulted.Error {
		t.Fatalf("create defaulted: %+v", defaulted)
	}
	if defaulted.Data.MaxWorkers != homeoption.DefaultMaxWorkers {
		t.Fatalf("default maxWorkers = %d, want %d", defaulted.Data.MaxWorkers, homeoption.DefaultMaxWorkers)
	}
	if !strings.Contains(defaultedRec.Body.String(), `"maxWorkers":1`) {
		t.Fatalf("create body = %s, want maxWorkers", defaultedRec.Body.String())
	}

	explicitRec := serve(t, engine, http.MethodPost, "/home-option/create", `{"name":"explicit","absolutePath":"/work/explicit","maxWorkers":4}`)
	explicit := decodeResp[homeOptionEntryData](t, explicitRec)
	if explicit.Error {
		t.Fatalf("create explicit: %+v", explicit)
	}
	if explicit.Data.MaxWorkers != 4 {
		t.Fatalf("created maxWorkers = %d, want 4", explicit.Data.MaxWorkers)
	}

	for _, body := range []string{
		`{"name":"zero","absolutePath":"/work/zero","maxWorkers":0}`,
		`{"name":"negative","absolutePath":"/work/negative","maxWorkers":-1}`,
		`{"name":"too-many","absolutePath":"/work/too-many","maxWorkers":11}`,
	} {
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/create", body))
		if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
			t.Fatalf("create invalid %s = %+v, want %q", body, resp, homeoption.ErrCodeValidationFailed)
		}
	}

	preserved := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"explicit","absolutePath":"/work/explicit"}`, explicit.Data.ID)))
	if preserved.Error {
		t.Fatalf("update omitted maxWorkers: %+v", preserved)
	}
	if preserved.Data.MaxWorkers != 4 {
		t.Fatalf("omitted update maxWorkers = %d, want preserved 4", preserved.Data.MaxWorkers)
	}

	changed := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"explicit","absolutePath":"/work/explicit","maxWorkers":10}`, explicit.Data.ID)))
	if changed.Error {
		t.Fatalf("update maxWorkers: %+v", changed)
	}
	if changed.Data.MaxWorkers != 10 {
		t.Fatalf("updated maxWorkers = %d, want 10", changed.Data.MaxWorkers)
	}

	for _, bad := range []int{0, -1, 11} {
		body := fmt.Sprintf(`{"id":%q,"name":"changed-with-%d","absolutePath":"/work/explicit","maxWorkers":%d}`, explicit.Data.ID, bad, bad)
		resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/update", body))
		if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
			t.Fatalf("update invalid maxWorkers %d = %+v, want %q", bad, resp, homeoption.ErrCodeValidationFailed)
		}
	}

	listRec := serve(t, engine, http.MethodGet, "/home-option/list", "")
	list := decodeResp[homeOptionListData](t, listRec)
	if list.Error {
		t.Fatalf("list: %+v", list)
	}
	if list.Data.Total != 2 || len(list.Data.HomeOptions) != 2 {
		t.Fatalf("list = %+v, want two entries", list.Data)
	}
	byId := map[string]homeOptionEntryData{}
	for _, entry := range list.Data.HomeOptions {
		byId[entry.ID] = entry
	}
	if byId[explicit.Data.ID].Name != "explicit" || byId[explicit.Data.ID].MaxWorkers != 10 {
		t.Fatalf("persisted explicit = %+v, want name explicit and maxWorkers 10 unchanged", byId[explicit.Data.ID])
	}
	if byId[defaulted.Data.ID].MaxWorkers != homeoption.DefaultMaxWorkers {
		t.Fatalf("persisted defaulted = %+v, want maxWorkers %d", byId[defaulted.Data.ID], homeoption.DefaultMaxWorkers)
	}
	if !strings.Contains(listRec.Body.String(), `"maxWorkers":10`) {
		t.Fatalf("list body = %s, want maxWorkers", listRec.Body.String())
	}

	deletedRec := serve(t, engine, http.MethodPost, "/home-option/delete", fmt.Sprintf(`{"id":%q}`, explicit.Data.ID))
	deleted := decodeResp[homeOptionEntryData](t, deletedRec)
	if deleted.Error {
		t.Fatalf("delete: %+v", deleted)
	}
	if deleted.Data.MaxWorkers != 10 || !strings.Contains(deletedRec.Body.String(), `"maxWorkers":10`) {
		t.Fatalf("delete response = %+v body %s, want maxWorkers 10", deleted.Data, deletedRec.Body.String())
	}
}

func TestHomeOptionCreateAndUpdateValidateAndExpandAbsolutePath(t *testing.T) {
	prepare(t)
	engine := newRouter()
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Fatalf("UserHomeDir: %v", err)
	}

	created := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create",
		`{"name":"tilde","absolutePath":"  ~/repo/app  "}`))
	if created.Error {
		t.Fatalf("create tilde: %+v", created)
	}
	wantTilde := filepath.Join(home, "repo", "app")
	if created.Data.AbsolutePath != wantTilde {
		t.Fatalf("created absolutePath = %q, want %q", created.Data.AbsolutePath, wantTilde)
	}
	hyphen := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create",
		`{"name":"hyphen","absolutePath":"/Users/me/ticketbox-worker-7J83R7QZ"}`))
	if hyphen.Error || hyphen.Data.AbsolutePath != "/Users/me/ticketbox-worker-7J83R7QZ" {
		t.Fatalf("create hyphen = %+v, want accepted", hyphen)
	}

	updated := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"tilde","absolutePath":"  ~/other/./dir/  "}`, created.Data.ID)))
	if updated.Error {
		t.Fatalf("update tilde: %+v", updated)
	}
	if want := filepath.Join(home, "other", "dir"); updated.Data.AbsolutePath != want {
		t.Fatalf("updated absolutePath = %q, want %q", updated.Data.AbsolutePath, want)
	}

	invalid := []string{"", "   ", "relative", "/work/../escape", "/work/-segment", "~user", "~user/repo", "~/../escape"}
	for _, path := range invalid {
		t.Run("create "+path, func(t *testing.T) {
			body := fmt.Sprintf(`{"name":"invalid","absolutePath":%q}`, path)
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/create", body))
			if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, homeoption.ErrCodeValidationFailed)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
		})
		t.Run("update "+path, func(t *testing.T) {
			body := fmt.Sprintf(`{"id":%q,"name":"tilde","absolutePath":%q}`, created.Data.ID, path)
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/update", body))
			if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, homeoption.ErrCodeValidationFailed)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
		})
	}

	list := getHomeOptionList(t, engine, "")
	if list.Error || list.Data.Total != 2 {
		t.Fatalf("list = %+v, want two entries", list)
	}
	byId := map[string]homeOptionEntryData{}
	for _, entry := range list.Data.HomeOptions {
		byId[entry.ID] = entry
	}
	if got := byId[created.Data.ID]; got.AbsolutePath != filepath.Join(home, "other", "dir") {
		t.Fatalf("stored path = %q, want expanded cleaned path", got.AbsolutePath)
	}
	if got := byId[hyphen.Data.ID]; got.AbsolutePath != "/Users/me/ticketbox-worker-7J83R7QZ" {
		t.Fatalf("stored hyphen path = %q, want unchanged", got.AbsolutePath)
	}
}

func createTicketWithActiveHomeEndpoint(t *testing.T, engine *gin.Engine, home string) ticket.Entry {
	t.Helper()
	body := fmt.Sprintf(`{"title":%q,"home":%q,"description":"d","status":"draft"}`, "Ticket "+home, home)
	resp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
	if resp.Error {
		t.Fatalf("create ticket home %q: %+v", home, resp)
	}
	if resp.Data.Home != home {
		t.Fatalf("created ticket home = %q, want %q", resp.Data.Home, home)
	}
	return resp.Data
}

func seedHistoricalWebTicket(t *testing.T, home string) ticket.Entry {
	t.Helper()
	zero := 0
	tk := ticket.Ticket{
		RecordId:             idutil.New(),
		Title:                "Historical " + home,
		Home:                 home,
		Description:          "d",
		Status:               ticket.StatusDraft,
		CommentCount:         &zero,
		LastReadCommentCount: &zero,
	}
	if err := testDB.Create(&tk).Error; err != nil {
		t.Fatalf("seed historical ticket home %q: %v", home, err)
	}
	return ticket.Entry{RecordId: tk.RecordId, Title: tk.Title, Home: tk.Home, Description: tk.Description, Status: tk.Status}
}

func TestHomeOptionListEndpointRanksByNonDeletedTicketCount(t *testing.T) {
	prepare(t)
	engine := newRouter()

	other := postHomeOptionCreate(t, engine, "other")
	ticketbox := postHomeOptionCreate(t, engine, "ticketbox")
	portal := postHomeOptionCreate(t, engine, "portal")
	if other.Error || ticketbox.Error || portal.Error {
		t.Fatalf("create options: %+v / %+v / %+v", other, ticketbox, portal)
	}

	seedHistoricalWebTicket(t, "TICKETBOX")
	createTicketWithActiveHomeEndpoint(t, engine, "ticketbox")
	createTicketWithActiveHomeEndpoint(t, engine, "portal")
	portalDeleted := seedHistoricalWebTicket(t, "Portal")
	if rec := serve(t, engine, http.MethodPost, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, portalDeleted.RecordId)); rec.Code != http.StatusOK {
		t.Fatalf("delete ticket: %d %s", rec.Code, rec.Body.String())
	}

	pageOneRec := serve(t, engine, http.MethodGet, "/home-option/list?page=1&size=1", "")
	pageOne := decodeResp[homeOptionListData](t, pageOneRec)
	if pageOne.Error {
		t.Fatalf("list page 1: %+v", pageOne)
	}
	if pageOne.Data.Total != 3 || len(pageOne.Data.HomeOptions) != 1 || pageOne.Data.HomeOptions[0].ID != ticketbox.Data.ID {
		t.Fatalf("page 1 = %+v, want ticketbox first with total 3", pageOne.Data)
	}
	if strings.Contains(pageOneRec.Body.String(), "ticketCount") {
		t.Fatalf("body = %s, must not add ticketCount", pageOneRec.Body.String())
	}

	pageTwo := getHomeOptionList(t, engine, "?page=2&size=1")
	if pageTwo.Error || pageTwo.Data.Total != 3 || len(pageTwo.Data.HomeOptions) != 1 || pageTwo.Data.HomeOptions[0].ID != portal.Data.ID {
		t.Fatalf("page 2 = %+v, want portal second", pageTwo.Data)
	}
	pageThree := getHomeOptionList(t, engine, "?page=3&size=1")
	if pageThree.Error || pageThree.Data.Total != 3 || len(pageThree.Data.HomeOptions) != 1 || pageThree.Data.HomeOptions[0].ID != other.Data.ID {
		t.Fatalf("page 3 = %+v, want other third", pageThree.Data)
	}

	search := getHomeOptionList(t, engine, "?q=ticket")
	if search.Error || search.Data.Total != 1 || len(search.Data.HomeOptions) != 1 || search.Data.HomeOptions[0].ID != ticketbox.Data.ID {
		t.Fatalf("search ticket = %+v, want only ticketbox", search.Data)
	}
	if search.Data.HomeOptions[0].Name != "ticketbox" || search.Data.HomeOptions[0].AbsolutePath != "/work/home" {
		t.Fatalf("search entry = %+v, want unchanged fields", search.Data.HomeOptions[0])
	}
}
