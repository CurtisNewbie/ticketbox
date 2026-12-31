// Seam: web HTTP handlers — /ticket/image upload and download, and Ticket entry image
// metadata through the miso gin router.
package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type imageMetaResp struct {
	Id          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
}

type ticketImageEnvelope struct {
	ErrorCode string        `json:"errorCode"`
	Msg       string        `json:"msg"`
	Error     bool          `json:"error"`
	Data      imageMetaResp `json:"data"`
}

func testPNG() []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), []byte("png-body-bytes")...)
}

func testJPEG() []byte {
	return append([]byte{0xff, 0xd8, 0xff, 0xe0}, []byte("jpeg-body-bytes")...)
}

func testGIF() []byte {
	return append([]byte("GIF89a"), []byte("gif-body-bytes")...)
}

func testWebP() []byte {
	return append([]byte("RIFF\x10\x00\x00\x00WEBPVP8 "), []byte("webp-body-bytes")...)
}

func uploadMultipart(t *testing.T, engine *gin.Engine, partName, filename string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(partName, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/ticket/image", &buf)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func uploadTestImage(t *testing.T, engine *gin.Engine, filename string, data []byte) imageMetaResp {
	t.Helper()
	rec := uploadMultipart(t, engine, "file", filename, data)
	resp := decodeResp[imageMetaResp](t, rec)
	if resp.Error {
		t.Fatalf("upload %q: %+v", filename, resp)
	}
	return resp.Data
}

func TestUploadTicketImageEndpointStoresAndReturnsMetadata(t *testing.T) {
	prepare(t)
	engine := newRouter()
	data := testPNG()

	rec := uploadMultipart(t, engine, "file", "  screen shot.png  ", data)
	resp := decodeResp[imageMetaResp](t, rec)
	if resp.Error {
		t.Fatalf("upload: errorCode=%q msg=%q", resp.ErrorCode, resp.Msg)
	}
	img := resp.Data
	if len(img.Id) != 27 {
		t.Fatalf("id = %q (%d chars), want 27", img.Id, len(img.Id))
	}
	if img.Filename != "screen shot.png" {
		t.Fatalf("filename = %q, want trimmed %q", img.Filename, "screen shot.png")
	}
	if img.ContentType != "image/png" {
		t.Fatalf("contentType = %q, want %q", img.ContentType, "image/png")
	}
	if img.Size != int64(len(data)) {
		t.Fatalf("size = %d, want %d", img.Size, len(data))
	}
	if img.Url != "/ticket/image?id="+img.Id {
		t.Fatalf("url = %q, want %q", img.Url, "/ticket/image?id="+img.Id)
	}
}

func TestUploadTicketImageEndpointRejectsInvalidUploads(t *testing.T) {
	prepare(t)
	engine := newRouter()

	cases := []struct {
		name       string
		partName   string
		filename   string
		data       []byte
		wantCode   string
		wantMsgSub string
	}{
		{"missing file part", "other", "a.png", testPNG(), "VALIDATION_FAILED", ""},
		{"unsupported content type", "file", "note.txt", []byte("hello"), "VALIDATION_FAILED", "PNG"},
		{"over 10 MiB", "file", "huge.png", append(testPNG(), bytes.Repeat([]byte{0}, 10*1024*1024)...), "VALIDATION_FAILED", "10"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := uploadMultipart(t, engine, c.partName, c.filename, c.data)
			resp := decodeResp[any](t, rec)
			if !resp.Error {
				t.Fatalf("expected error response, got %s", rec.Body.String())
			}
			if resp.ErrorCode != c.wantCode {
				t.Fatalf("errorCode = %q, want %q", resp.ErrorCode, c.wantCode)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
			if c.wantMsgSub != "" && !strings.Contains(resp.Msg, c.wantMsgSub) {
				t.Fatalf("msg = %q, want it to mention %q", resp.Msg, c.wantMsgSub)
			}
		})
	}
}

func TestDownloadTicketImageEndpointReturnsRawBytesAndHeaders(t *testing.T) {
	prepare(t)
	engine := newRouter()
	data := testPNG()
	img := uploadTestImage(t, engine, "shot.png", data)

	rec := serve(t, engine, http.MethodGet, img.Url, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Equal(rec.Body.Bytes(), data) {
		t.Fatalf("body bytes = %q, want exact uploaded %q", rec.Body.Bytes(), data)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q, want %q", got, "image/png")
	}
	if got := rec.Header().Get("Content-Length"); got != fmt.Sprintf("%d", len(data)) {
		t.Fatalf("Content-Length = %q, want %d", got, len(data))
	}
	cd := rec.Header().Get("Content-Disposition")
	if !strings.HasPrefix(cd, "inline") || !strings.Contains(cd, "shot.png") {
		t.Fatalf("Content-Disposition = %q, want inline with sanitized filename", cd)
	}
}

func TestDownloadTicketImageEndpointErrorsUseJSONEnvelope(t *testing.T) {
	prepare(t)
	engine := newRouter()

	cases := []struct {
		name string
		url  string
		code string
	}{
		{"missing id", "/ticket/image", "VALIDATION_FAILED"},
		{"empty id", "/ticket/image?id=", "VALIDATION_FAILED"},
		{"unknown id", "/ticket/image?id=999999", "TICKET_IMAGE_NOT_FOUND"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(t, engine, http.MethodGet, c.url, "")
			resp := decodeResp[any](t, rec)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want errorCode %q", resp, c.code)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
		})
	}
}

func TestUploadTicketImageEndpointAcceptsSniffedTypes(t *testing.T) {
	prepare(t)
	engine := newRouter()

	cases := []struct {
		filename string
		data     []byte
		wantType string
	}{
		{"a.png", testPNG(), "image/png"},
		{"b.jpg", testJPEG(), "image/jpeg"},
		{"c.gif", testGIF(), "image/gif"},
		{"d.webp", testWebP(), "image/webp"},
	}
	for _, c := range cases {
		t.Run(c.wantType, func(t *testing.T) {
			img := uploadTestImage(t, engine, c.filename, c.data)
			if img.ContentType != c.wantType {
				t.Fatalf("contentType = %q, want %q", img.ContentType, c.wantType)
			}
		})
	}
}

func TestUploadTicketImageEndpointSanitizesFilename(t *testing.T) {
	prepare(t)
	engine := newRouter()
	data := testPNG()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"strips directory", "../../etc/passwd.png", "passwd.png"},
		{"strips windows directory", `C:\temp\shot.png`, "shot.png"},
		{"falls back to content type", "   ", "image.png"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			img := uploadTestImage(t, engine, c.in, data)
			if img.Filename != c.want {
				t.Fatalf("filename = %q, want %q", img.Filename, c.want)
			}
		})
	}
}

type ticketEntryImagesResp struct {
	Id          string          `json:"id"`
	Title       string          `json:"title"`
	Home        string          `json:"home"`
	Description string          `json:"description"`
	Images      []imageMetaResp `json:"images"`
}

type ticketListImagesData struct {
	Tickets []ticketEntryImagesResp `json:"tickets"`
}

func decodeEntryImages(t *testing.T, rec *httptest.ResponseRecorder) ticketEntryImagesResp {
	t.Helper()
	resp := decodeResp[ticketEntryImagesResp](t, rec)
	if resp.Error {
		t.Fatalf("response error: %+v", resp)
	}
	return resp.Data
}

func requireEmptyImages(t *testing.T, label string, images []imageMetaResp) {
	t.Helper()
	if images == nil {
		t.Fatalf("%s images = null, want []", label)
	}
	if len(images) != 0 {
		t.Fatalf("%s images = %+v, want []", label, images)
	}
}

func TestTicketEntriesIncludeEmptyImagesArray(t *testing.T) {
	prepare(t)
	engine := newRouter()
	home := ensureWebHomeOption(t, "ticketbox")

	body := fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"ready"}`, home)
	created := decodeEntryImages(t, serve(t, engine, http.MethodPost, "/ticket/create", body))
	requireEmptyImages(t, "create", created.Images)

	listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if listed.Error {
		t.Fatalf("list: %+v", listed)
	}
	requireEmptyImages(t, "list", listed.Data.Tickets[0].Images)

	status := decodeEntryImages(t, serve(t, engine, http.MethodPost, "/ticket/status", `{"id":"`+created.Id+`","status":"followed","remark":""}`))
	requireEmptyImages(t, "status", status.Images)

	deleted := decodeEntryImages(t, serve(t, engine, http.MethodPost, "/ticket/delete", `{"id":"`+created.Id+`"}`))
	requireEmptyImages(t, "delete", deleted.Images)

	deletedList := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/deleted", ""))
	if deletedList.Error {
		t.Fatalf("deleted list: %+v", deletedList)
	}
	requireEmptyImages(t, "deleted list", deletedList.Data.Tickets[0].Images)

	restored := decodeEntryImages(t, serve(t, engine, http.MethodPost, "/ticket/restore", `{"id":"`+created.Id+`"}`))
	requireEmptyImages(t, "restore", restored.Images)
}

func postUpdateWithImages(t *testing.T, engine *gin.Engine, id string) miso.GnResp[ticketEntryImagesResp] {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"id":          id,
		"title":       "Edited",
		"home":        "ticketbox",
		"description": "edited description",
	})
	if err != nil {
		t.Fatalf("marshal update body: %v", err)
	}
	return decodeResp[ticketEntryImagesResp](t, serve(t, engine, http.MethodPost, "/ticket/update", string(body)))
}

func TestUpdateTicketEndpointKeepsAndReturnsImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	img := uploadTestImage(t, engine, "a.png", testPNG())
	created := createTicketWithImages(t, engine, "draft", []string{img.Id})
	if created.Error {
		t.Fatalf("create: %+v", created)
	}

	updated := postUpdateWithImages(t, engine, created.Data.Id)
	if updated.Error {
		t.Fatalf("update: %+v", updated)
	}
	requireImagesEqual(t, "update", updated.Data.Images, []imageMetaResp{img})

	listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if listed.Error {
		t.Fatalf("list: %+v", listed)
	}
	requireImagesEqual(t, "list after update", listed.Data.Tickets[0].Images, []imageMetaResp{img})
}

func postUpdateImageIds(t *testing.T, engine *gin.Engine, id string, imageIds []string) miso.GnResp[ticketEntryImagesResp] {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"id":          id,
		"title":       "Edited",
		"home":        "ticketbox",
		"description": "edited description",
		"imageIds":    imageIds,
	})
	if err != nil {
		t.Fatalf("marshal update body: %v", err)
	}
	return decodeResp[ticketEntryImagesResp](t, serve(t, engine, http.MethodPost, "/ticket/update", string(body)))
}

func listTicketEntry(t *testing.T, engine *gin.Engine, id string) ticketEntryImagesResp {
	t.Helper()
	listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if listed.Error {
		t.Fatalf("list: %+v", listed)
	}
	for _, entry := range listed.Data.Tickets {
		if entry.Id == id {
			return entry
		}
	}
	t.Fatalf("ticket %q not in list %+v", id, listed.Data.Tickets)
	return ticketEntryImagesResp{}
}

func TestUpdateTicketEndpointRemovesAllImagesWithEmptyList(t *testing.T) {
	prepare(t)
	engine := newRouter()
	img := uploadTestImage(t, engine, "a.png", testPNG())
	created := createTicketWithImages(t, engine, "draft", []string{img.Id})
	if created.Error {
		t.Fatalf("create: %+v", created)
	}

	updated := postUpdateImageIds(t, engine, created.Data.Id, []string{})
	if updated.Error {
		t.Fatalf("update empty list: %+v", updated)
	}
	requireEmptyImages(t, "update", updated.Data.Images)
	requireEmptyImages(t, "list", listTicketEntry(t, engine, created.Data.Id).Images)

	download := decodeResp[any](t, serve(t, engine, http.MethodGet, img.Url, ""))
	if !download.Error || download.ErrorCode != "TICKET_IMAGE_NOT_FOUND" {
		t.Fatalf("download removed image = %+v, want TICKET_IMAGE_NOT_FOUND", download)
	}
}

func TestUpdateTicketEndpointReplacesOrderedImageSet(t *testing.T) {
	prepare(t)
	engine := newRouter()
	a := uploadTestImage(t, engine, "a.png", testPNG())
	removed := uploadTestImage(t, engine, "removed.png", testPNG())
	b := uploadTestImage(t, engine, "b.png", testPNG())
	added := uploadTestImage(t, engine, "added.png", testPNG())
	created := createTicketWithImages(t, engine, "draft", []string{a.Id, removed.Id, b.Id})
	if created.Error {
		t.Fatalf("create: %+v", created)
	}

	updated := postUpdateImageIds(t, engine, created.Data.Id, []string{b.Id, added.Id, a.Id})
	if updated.Error {
		t.Fatalf("update ordered list: %+v", updated)
	}
	want := []imageMetaResp{b, added, a}
	requireImagesEqual(t, "update", updated.Data.Images, want)
	requireImagesEqual(t, "list", listTicketEntry(t, engine, created.Data.Id).Images, want)

	download := decodeResp[any](t, serve(t, engine, http.MethodGet, removed.Url, ""))
	if !download.Error || download.ErrorCode != "TICKET_IMAGE_NOT_FOUND" {
		t.Fatalf("download removed image = %+v, want TICKET_IMAGE_NOT_FOUND", download)
	}
}

func TestUpdateTicketEndpointNullImageIdsPreservesImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	img := uploadTestImage(t, engine, "a.png", testPNG())
	created := createTicketWithImages(t, engine, "draft", []string{img.Id})
	if created.Error {
		t.Fatalf("create: %+v", created)
	}

	updated := postUpdateImageIds(t, engine, created.Data.Id, nil)
	if updated.Error {
		t.Fatalf("update null imageIds: %+v", updated)
	}
	requireImagesEqual(t, "update", updated.Data.Images, []imageMetaResp{img})
	requireImagesEqual(t, "list", listTicketEntry(t, engine, created.Data.Id).Images, []imageMetaResp{img})
}

func TestUpdateTicketEndpointRejectsInvalidImageIds(t *testing.T) {
	prepare(t)
	engine := newRouter()
	okImg := uploadTestImage(t, engine, "ok.png", testPNG())
	foreignImg := uploadTestImage(t, engine, "foreign.png", testPNG())
	fresh := uploadTestImage(t, engine, "fresh.png", testPNG())
	owner := createTicketWithImages(t, engine, "draft", []string{foreignImg.Id})
	if owner.Error {
		t.Fatalf("owner create: %+v", owner)
	}
	target := createTicketWithImages(t, engine, "draft", []string{okImg.Id})
	if target.Error {
		t.Fatalf("target create: %+v", target)
	}
	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"duplicate", []string{fresh.Id, fresh.Id}, "VALIDATION_FAILED"},
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR0"}, "TICKET_IMAGE_NOT_FOUND"},
		{"foreign", []string{fresh.Id, foreignImg.Id}, "VALIDATION_FAILED"},
		{"missing", []string{""}, "VALIDATION_FAILED"},
		{"over limit", overLimitImageIds(), "VALIDATION_FAILED"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := postUpdateImageIds(t, engine, target.Data.Id, c.ids)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", resp, c.code)
			}
			stored := listTicketEntry(t, engine, target.Data.Id)
			if stored.Title != "Ticket with images" || stored.Home != "ticketbox" || stored.Description != "describe" {
				t.Fatalf("fields after %s = %q/%q/%q, want original", c.name, stored.Title, stored.Home, stored.Description)
			}
			requireImagesEqual(t, "Ticket Images after "+c.name, stored.Images, []imageMetaResp{okImg})
		})
	}
	retry := postUpdateImageIds(t, engine, target.Data.Id, []string{okImg.Id, fresh.Id})
	if retry.Error {
		t.Fatalf("fresh image should remain unbound after failed updates: %+v", retry)
	}
	requireImagesEqual(t, "retry", retry.Data.Images, []imageMetaResp{okImg, fresh})
}

func TestUpdateTicketEndpointReadOnlyAndDeletedRejectImageChanges(t *testing.T) {
	engine := newRouter()

	for _, target := range []string{"followed", "done", "closed"} {
		t.Run(target, func(t *testing.T) {
			prepare(t)
			img := uploadTestImage(t, engine, target+".png", testPNG())
			ticket := createTicketWithImages(t, engine, "ready", []string{img.Id})
			if ticket.Error {
				t.Fatalf("create: %+v", ticket)
			}
			if target == "done" || target == "closed" {
				if resp := postStatus(t, engine, ticket.Data.Id, "followed"); resp.Error {
					t.Fatalf("to followed: %+v", resp)
				}
			}
			if resp := postStatus(t, engine, ticket.Data.Id, target); resp.Error {
				t.Fatalf("to %s: %+v", target, resp)
			}
			resp := postUpdateImageIds(t, engine, ticket.Data.Id, []string{})
			if !resp.Error || resp.ErrorCode != "TICKET_READ_ONLY" {
				t.Fatalf("update %s = %+v, want TICKET_READ_ONLY", target, resp)
			}
			malformed := postUpdateImageIds(t, engine, ticket.Data.Id, []string{""})
			if !malformed.Error || malformed.ErrorCode != "TICKET_READ_ONLY" {
				t.Fatalf("update %s with malformed imageIds = %+v, want TICKET_READ_ONLY", target, malformed)
			}
			requireImagesEqual(t, target, listTicketEntry(t, engine, ticket.Data.Id).Images, []imageMetaResp{img})
		})
	}

	t.Run("deleted", func(t *testing.T) {
		prepare(t)
		img := uploadTestImage(t, engine, "deleted.png", testPNG())
		ticket := createTicketWithImages(t, engine, "draft", []string{img.Id})
		if ticket.Error {
			t.Fatalf("create: %+v", ticket)
		}
		if resp := postID(t, engine, "/ticket/delete", ticket.Data.Id); resp.Error {
			t.Fatalf("delete: %+v", resp)
		}
		resp := postUpdateImageIds(t, engine, ticket.Data.Id, []string{})
		if !resp.Error || resp.ErrorCode != "TICKET_READ_ONLY" {
			t.Fatalf("update deleted = %+v, want TICKET_READ_ONLY", resp)
		}
		malformed := postUpdateImageIds(t, engine, ticket.Data.Id, []string{""})
		if !malformed.Error || malformed.ErrorCode != "TICKET_READ_ONLY" {
			t.Fatalf("update deleted with malformed imageIds = %+v, want TICKET_READ_ONLY", malformed)
		}
		deleted := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/deleted", ""))
		if deleted.Error || len(deleted.Data.Tickets) != 1 {
			t.Fatalf("deleted list = %+v, want one ticket", deleted)
		}
		requireImagesEqual(t, "deleted", deleted.Data.Tickets[0].Images, []imageMetaResp{img})
	})
}

func createTicketWithImages(t *testing.T, engine *gin.Engine, status string, imageIds []string) miso.GnResp[ticketEntryImagesResp] {
	t.Helper()
	home := ensureWebHomeOption(t, "ticketbox")
	body, err := json.Marshal(map[string]any{
		"title":       "Ticket with images",
		"home":        home,
		"description": "describe",
		"status":      status,
		"imageIds":    imageIds,
	})
	if err != nil {
		t.Fatalf("marshal create body: %v", err)
	}
	return decodeResp[ticketEntryImagesResp](t, serve(t, engine, http.MethodPost, "/ticket/create", string(body)))
}

func requireImagesEqual(t *testing.T, label string, got []imageMetaResp, want []imageMetaResp) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s images = null, want %+v", label, want)
	}
	if len(got) != len(want) {
		t.Fatalf("%s images = %+v, want %+v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s images[%d] = %+v, want %+v", label, i, got[i], want[i])
		}
	}
}

func TestCreateTicketEndpointAttachesImagesInRequestedOrder(t *testing.T) {
	prepare(t)
	engine := newRouter()

	first := uploadTestImage(t, engine, "first.png", testPNG())
	second := uploadTestImage(t, engine, "second.png", testJPEG())
	third := uploadTestImage(t, engine, "third.jpg", testGIF())

	resp := createTicketWithImages(t, engine, "draft", []string{third.Id, first.Id, second.Id})
	if resp.Error {
		t.Fatalf("create: %+v", resp)
	}
	want := []imageMetaResp{third, first, second}
	requireImagesEqual(t, "create", resp.Data.Images, want)

	listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if listed.Error {
		t.Fatalf("list: %+v", listed)
	}
	if len(listed.Data.Tickets) != 1 || listed.Data.Tickets[0].Id != resp.Data.Id {
		t.Fatalf("listed tickets = %+v, want ticket %q", listed.Data.Tickets, resp.Data.Id)
	}
	requireImagesEqual(t, "list", listed.Data.Tickets[0].Images, want)

	status := decodeEntryImages(t, serve(t, engine, http.MethodPost, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"ready","remark":""}`, resp.Data.Id)))
	requireImagesEqual(t, "status", status.Images, want)
}

func TestDeletedTicketKeepsImagesAndDownloadsWork(t *testing.T) {
	prepare(t)
	engine := newRouter()
	data := testPNG()
	img := uploadTestImage(t, engine, "kept.png", data)

	created := createTicketWithImages(t, engine, "ready", []string{img.Id})
	if created.Error {
		t.Fatalf("create: %+v", created)
	}
	want := []imageMetaResp{img}
	requireImagesEqual(t, "create", created.Data.Images, want)

	deleted := decodeEntryImages(t, serve(t, engine, http.MethodPost, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, created.Data.Id)))
	requireImagesEqual(t, "delete", deleted.Images, want)

	deletedList := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/deleted", ""))
	if deletedList.Error {
		t.Fatalf("deleted list: %+v", deletedList)
	}
	if len(deletedList.Data.Tickets) != 1 || deletedList.Data.Tickets[0].Id != created.Data.Id {
		t.Fatalf("deleted list = %+v, want ticket %q", deletedList.Data.Tickets, created.Data.Id)
	}
	requireImagesEqual(t, "deleted list", deletedList.Data.Tickets[0].Images, want)

	rec := serve(t, engine, http.MethodGet, img.Url, "")
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), data) {
		t.Fatalf("deleted ticket image download = status %d body %q, want exact bytes", rec.Code, rec.Body.Bytes())
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("download Content-Type = %q, want image/png", got)
	}

	restored := decodeEntryImages(t, serve(t, engine, http.MethodPost, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, created.Data.Id)))
	requireImagesEqual(t, "restore", restored.Images, want)
}

func TestCreateTicketEndpointRejectsDuplicateImageIds(t *testing.T) {
	prepare(t)
	engine := newRouter()
	a := uploadTestImage(t, engine, "a.png", testPNG())

	resp := createTicketWithImages(t, engine, "draft", []string{a.Id, a.Id})
	if !resp.Error || resp.ErrorCode != "VALIDATION_FAILED" {
		t.Fatalf("response = %+v, want VALIDATION_FAILED", resp)
	}
	if listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", "")); listed.Error || len(listed.Data.Tickets) != 0 {
		t.Fatalf("list = %+v, want no ticket created", listed)
	}
	retry := createTicketWithImages(t, engine, "draft", []string{a.Id})
	if retry.Error {
		t.Fatalf("retry with unbound image: %+v", retry)
	}
	requireImagesEqual(t, "retry", retry.Data.Images, []imageMetaResp{a})
}

func TestCreateTicketEndpointRejectsUnknownImageIds(t *testing.T) {
	prepare(t)
	engine := newRouter()

	resp := createTicketWithImages(t, engine, "draft", []string{"20123456789ABCDEFGHJKMNPQR0"})
	if !resp.Error || resp.ErrorCode != "TICKET_IMAGE_NOT_FOUND" {
		t.Fatalf("response = %+v, want TICKET_IMAGE_NOT_FOUND", resp)
	}
	if listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", "")); listed.Error || len(listed.Data.Tickets) != 0 {
		t.Fatalf("list = %+v, want no ticket created", listed)
	}
}

func TestCreateTicketEndpointRejectsMissingImageId(t *testing.T) {
	prepare(t)
	engine := newRouter()

	resp := createTicketWithImages(t, engine, "draft", []string{""})
	if !resp.Error || resp.ErrorCode != "VALIDATION_FAILED" {
		t.Fatalf("response = %+v, want VALIDATION_FAILED", resp)
	}
	if listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", "")); listed.Error || len(listed.Data.Tickets) != 0 {
		t.Fatalf("list = %+v, want no ticket created", listed)
	}
}

func TestCreateTicketEndpointRejectsForeignImageIds(t *testing.T) {
	prepare(t)
	engine := newRouter()
	img := uploadTestImage(t, engine, "a.png", testPNG())

	owner := createTicketWithImages(t, engine, "draft", []string{img.Id})
	if owner.Error {
		t.Fatalf("owner create: %+v", owner)
	}
	steal := createTicketWithImages(t, engine, "ready", []string{img.Id})
	if !steal.Error || steal.ErrorCode != "VALIDATION_FAILED" {
		t.Fatalf("foreign create = %+v, want VALIDATION_FAILED", steal)
	}
	listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if listed.Error || len(listed.Data.Tickets) != 1 || listed.Data.Tickets[0].Id != owner.Data.Id {
		t.Fatalf("list = %+v, want only owner ticket", listed)
	}
	requireImagesEqual(t, "owner", listed.Data.Tickets[0].Images, []imageMetaResp{img})
}

func TestCreateTicketEndpointImageLimit(t *testing.T) {
	t.Run("over limit rejected", func(t *testing.T) {
		prepare(t)
		engine := newRouter()
		ids := make([]string, 0, 21)
		for i := 0; i < 21; i++ {
			img := uploadTestImage(t, engine, fmt.Sprintf("img-%d.png", i), testPNG())
			ids = append(ids, img.Id)
		}
		resp := createTicketWithImages(t, engine, "draft", ids)
		if !resp.Error || resp.ErrorCode != "VALIDATION_FAILED" {
			t.Fatalf("response = %+v, want VALIDATION_FAILED", resp)
		}
		if listed := decodeResp[ticketListImagesData](t, serve(t, engine, http.MethodGet, "/ticket/list", "")); listed.Error || len(listed.Data.Tickets) != 0 {
			t.Fatalf("list = %+v, want no ticket created", listed)
		}
	})

	t.Run("at limit accepted", func(t *testing.T) {
		prepare(t)
		engine := newRouter()
		want := make([]imageMetaResp, 0, 20)
		ids := make([]string, 0, 20)
		for i := 0; i < 20; i++ {
			img := uploadTestImage(t, engine, fmt.Sprintf("img-%d.png", i), testPNG())
			ids = append(ids, img.Id)
			want = append(want, img)
		}
		resp := createTicketWithImages(t, engine, "draft", ids)
		if resp.Error {
			t.Fatalf("create at limit: %+v", resp)
		}
		requireImagesEqual(t, "create", resp.Data.Images, want)
	})
}

func TestCreateTicketEndpointReadOnlyStatusesRejectImagesConsistently(t *testing.T) {
	prepare(t)
	engine := newRouter()
	img := uploadTestImage(t, engine, "a.png", testPNG())

	for _, status := range []string{"followed", "done", "closed"} {
		t.Run(status, func(t *testing.T) {
			resp := createTicketWithImages(t, engine, status, []string{img.Id})
			if !resp.Error || resp.ErrorCode != "VALIDATION_FAILED" {
				t.Fatalf("response = %+v, want VALIDATION_FAILED", resp)
			}
		})
	}
	ok := createTicketWithImages(t, engine, "draft", []string{img.Id})
	if ok.Error {
		t.Fatalf("image should remain unbound and attachable: %+v", ok)
	}
	requireImagesEqual(t, "attach", ok.Data.Images, []imageMetaResp{img})
}
