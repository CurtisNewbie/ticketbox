// Seam: web HTTP handlers — /ticket/artifact upload and download, ticket artifactIds/artifacts
// contract and Remote access gate through the miso gin router.
package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/gin-gonic/gin"
)

const expectedArtifactCSP = "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'"

func testArtifactHTML(body string) []byte {
	return []byte("<!DOCTYPE html><html><body>" + body + "</body></html>")
}

type multipartPart struct {
	field    string
	filename string
	data     []byte
}

func buildArtifactMultipart(t *testing.T, parts []multipartPart, fields map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, part := range parts {
		fw, err := w.CreateFormFile(part.field, part.filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := fw.Write(part.data); err != nil {
			t.Fatalf("write form file: %v", err)
		}
	}
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			t.Fatalf("write form field %s: %v", name, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return &buf, w.FormDataContentType()
}

func uploadArtifactMultipart(t *testing.T, engine *gin.Engine, parts []multipartPart, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := buildArtifactMultipart(t, parts, fields)
	req := httptest.NewRequest(http.MethodPost, "/ticket/artifact", body)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func uploadTestArtifact(t *testing.T, engine *gin.Engine, filename string, data []byte) ticket.TicketArtifact {
	t.Helper()
	rec := uploadArtifactMultipart(t, engine, []multipartPart{{field: "file", filename: filename, data: data}}, nil)
	resp := decodeResp[ticket.TicketArtifact](t, rec)
	if resp.Error {
		t.Fatalf("upload %q: %+v", filename, resp)
	}
	return resp.Data
}

func artifactCountAndFiles(t *testing.T) (int64, []string) {
	t.Helper()
	var count int64
	if err := testDB.Table(ticket.TableTicketArtifact).Count(&count).Error; err != nil {
		t.Fatalf("count artifacts: %v", err)
	}
	entries, err := os.ReadDir(ticket.ArtifactDir())
	if os.IsNotExist(err) {
		return count, nil
	}
	if err != nil {
		t.Fatalf("read artifact dir: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return count, names
}

func TestUploadTicketArtifactEndpointStoresAndReturnsMetadata(t *testing.T) {
	prepare(t)
	engine := newRouter()
	data := testArtifactHTML("<h1>Hello</h1>")

	rec := uploadArtifactMultipart(t, engine, []multipartPart{{field: "file", filename: "  proto.html  ", data: data}}, map[string]string{"sessionId": "ses_ignored"})
	resp := decodeResp[ticket.TicketArtifact](t, rec)
	if resp.Error {
		t.Fatalf("upload: errorCode=%q msg=%q", resp.ErrorCode, resp.Msg)
	}
	artifact := resp.Data
	if len(artifact.RecordId) != 27 {
		t.Fatalf("id = %q (%d chars), want 27", artifact.RecordId, len(artifact.RecordId))
	}
	if artifact.Filename != "proto.html" {
		t.Fatalf("filename = %q, want %q", artifact.Filename, "proto.html")
	}
	if artifact.ContentType != "text/html; charset=utf-8" {
		t.Fatalf("contentType = %q, want text/html; charset=utf-8", artifact.ContentType)
	}
	if artifact.Size != int64(len(data)) {
		t.Fatalf("size = %d, want %d", artifact.Size, len(data))
	}
	if artifact.Url != "/ticket/artifact?id="+artifact.RecordId {
		t.Fatalf("url = %q, want /ticket/artifact?id=%s", artifact.Url, artifact.RecordId)
	}
}

func TestUploadTicketArtifactEndpointAcceptsImageTypes(t *testing.T) {
	prepare(t)
	engine := newRouter()

	cases := []struct {
		filename     string
		data         []byte
		wantType     string
		wantFilename string
	}{
		{"  shot.txt  ", testPNG(), "image/png", "shot.txt"},
		{"photo.jpg", testJPEG(), "image/jpeg", "photo.jpg"},
		{"anim.gif", testGIF(), "image/gif", "anim.gif"},
		{"pic.webp", testWebP(), "image/webp", "pic.webp"},
		{"   ", testPNG(), "image/png", "artifact.png"},
	}
	for _, c := range cases {
		t.Run(c.wantType+"/"+c.filename, func(t *testing.T) {
			rec := uploadArtifactMultipart(t, engine, []multipartPart{{field: "file", filename: c.filename, data: c.data}}, nil)
			resp := decodeResp[ticket.TicketArtifact](t, rec)
			if resp.Error {
				t.Fatalf("upload: errorCode=%q msg=%q", resp.ErrorCode, resp.Msg)
			}
			artifact := resp.Data
			if artifact.ContentType != c.wantType {
				t.Fatalf("contentType = %q, want %q", artifact.ContentType, c.wantType)
			}
			if artifact.Filename != c.wantFilename {
				t.Fatalf("filename = %q, want %q", artifact.Filename, c.wantFilename)
			}
			if artifact.Size != int64(len(c.data)) {
				t.Fatalf("size = %d, want %d", artifact.Size, len(c.data))
			}
			if artifact.Url != "/ticket/artifact?id="+artifact.RecordId {
				t.Fatalf("url = %q, want /ticket/artifact?id=%s", artifact.Url, artifact.RecordId)
			}
		})
	}
}

func TestUploadTicketArtifactEndpointRejectsInvalidUploads(t *testing.T) {
	prepare(t)
	engine := newRouter()

	cases := []struct {
		name       string
		parts      []multipartPart
		fields     map[string]string
		wantMsgSub string
	}{
		{"missing file part", []multipartPart{{field: "other", filename: "a.html", data: testArtifactHTML("a")}}, nil, ""},
		{"text field named file", nil, map[string]string{"file": string(testArtifactHTML("a"))}, "file"},
		{"multiple file parts", []multipartPart{
			{field: "file", filename: "a.html", data: testArtifactHTML("a")},
			{field: "file", filename: "b.html", data: testArtifactHTML("b")},
		}, nil, ""},
		{"empty file", []multipartPart{{field: "file", filename: "a.html", data: nil}}, nil, "empty"},
		{"non-html", []multipartPart{{field: "file", filename: "a.txt", data: []byte("plain text")}}, nil, "HTML"},
		{"svg", []multipartPart{{field: "file", filename: "icon.svg", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}}, nil, "HTML"},
		{"pdf", []multipartPart{{field: "file", filename: "doc.pdf", data: []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n")}}, nil, "HTML"},
		{"text named png", []multipartPart{{field: "file", filename: "fake.png", data: []byte("not an image")}}, nil, "HTML"},
		{"over 10 MiB", []multipartPart{{field: "file", filename: "huge.html", data: append(testArtifactHTML(""), bytes.Repeat([]byte("x"), 10*1024*1024)...)}}, nil, "10"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := uploadArtifactMultipart(t, engine, c.parts, c.fields)
			resp := decodeResp[any](t, rec)
			if !resp.Error {
				t.Fatalf("expected error response, got %s", rec.Body.String())
			}
			if resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
			if c.wantMsgSub != "" && !strings.Contains(strings.ToLower(resp.Msg), strings.ToLower(c.wantMsgSub)) {
				t.Fatalf("msg = %q, want it to mention %q", resp.Msg, c.wantMsgSub)
			}
		})
	}

	req := httptest.NewRequest(http.MethodPost, "/ticket/artifact", strings.NewReader(`{"file":"x"}`))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	resp := decodeResp[any](t, rec)
	if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("non-multipart response = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}

	count, files := artifactCountAndFiles(t)
	if count != 0 || len(files) != 0 {
		t.Fatalf("failed uploads left rows=%d files=%v, want none", count, files)
	}
}

func TestDownloadTicketArtifactEndpointReturnsExactBytesAndIsolationHeaders(t *testing.T) {
	prepare(t)
	engine := newRouter()
	data := testArtifactHTML("<canvas id=\"c\"></canvas><script>document.title='x'</script>")
	artifact := uploadTestArtifact(t, engine, "proto.html", data)

	check := func(label string, rec *httptest.ResponseRecorder) {
		t.Helper()
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200; body=%s", label, rec.Code, rec.Body.String())
		}
		if !bytes.Equal(rec.Body.Bytes(), data) {
			t.Fatalf("%s body bytes = %q, want exact uploaded %q", label, rec.Body.Bytes(), data)
		}
		if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Fatalf("%s Content-Type = %q, want text/html; charset=utf-8", label, got)
		}
		if got := rec.Header().Get("Content-Length"); got != fmt.Sprintf("%d", len(data)) {
			t.Fatalf("%s Content-Length = %q, want %d", label, got, len(data))
		}
		cd := rec.Header().Get("Content-Disposition")
		if !strings.HasPrefix(cd, "inline") || !strings.Contains(cd, "proto.html") {
			t.Fatalf("%s Content-Disposition = %q, want inline with sanitized filename", label, cd)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("%s X-Content-Type-Options = %q, want nosniff", label, got)
		}
		if got := rec.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Fatalf("%s Referrer-Policy = %q, want no-referrer", label, got)
		}
		if got := rec.Header().Get("Content-Security-Policy"); got != expectedArtifactCSP {
			t.Fatalf("%s Content-Security-Policy = %q, want %q", label, got, expectedArtifactCSP)
		}
	}

	check("preview", serve(t, engine, http.MethodGet, artifact.Url, ""))

	req := httptest.NewRequest(http.MethodGet, artifact.Url, nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Dest", "document")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	check("direct navigation", rec)
}

func TestDownloadTicketArtifactEndpointReturnsImageBytesAndIsolationHeadersWithoutSandboxCSP(t *testing.T) {
	prepare(t)
	engine := newRouter()

	cases := []struct {
		filename string
		data     []byte
		wantType string
	}{
		{"shot.png", testPNG(), "image/png"},
		{"photo.jpg", testJPEG(), "image/jpeg"},
		{"anim.gif", testGIF(), "image/gif"},
		{"pic.webp", testWebP(), "image/webp"},
	}
	for _, c := range cases {
		t.Run(c.wantType, func(t *testing.T) {
			artifact := uploadTestArtifact(t, engine, c.filename, c.data)
			check := func(label string, rec *httptest.ResponseRecorder) {
				t.Helper()
				if rec.Code != http.StatusOK {
					t.Fatalf("%s status = %d, want 200; body=%s", label, rec.Code, rec.Body.String())
				}
				if !bytes.Equal(rec.Body.Bytes(), c.data) {
					t.Fatalf("%s body bytes = %q, want exact uploaded %q", label, rec.Body.Bytes(), c.data)
				}
				if got := rec.Header().Get("Content-Type"); got != c.wantType {
					t.Fatalf("%s Content-Type = %q, want %q", label, got, c.wantType)
				}
				if got := rec.Header().Get("Content-Length"); got != fmt.Sprintf("%d", len(c.data)) {
					t.Fatalf("%s Content-Length = %q, want %d", label, got, len(c.data))
				}
				cd := rec.Header().Get("Content-Disposition")
				if !strings.HasPrefix(cd, "inline") || !strings.Contains(cd, c.filename) {
					t.Fatalf("%s Content-Disposition = %q, want inline with sanitized filename", label, cd)
				}
				if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
					t.Fatalf("%s X-Content-Type-Options = %q, want nosniff", label, got)
				}
				if got := rec.Header().Get("Referrer-Policy"); got != "no-referrer" {
					t.Fatalf("%s Referrer-Policy = %q, want no-referrer", label, got)
				}
				if got := rec.Header().Get("Content-Security-Policy"); got != "" {
					t.Fatalf("%s Content-Security-Policy = %q, want it omitted for images", label, got)
				}
			}

			check("preview", serve(t, engine, http.MethodGet, artifact.Url, ""))

			req := httptest.NewRequest(http.MethodGet, artifact.Url, nil)
			req.RemoteAddr = "127.0.0.1:12345"
			req.Header.Set("Accept", c.wantType)
			req.Header.Set("Sec-Fetch-Mode", "no-cors")
			req.Header.Set("Sec-Fetch-Dest", "image")
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			check("direct navigation", rec)
		})
	}
}

func TestDownloadTicketArtifactEndpointErrorsUseJSONEnvelope(t *testing.T) {
	prepare(t)
	engine := newRouter()

	for _, c := range []struct {
		name string
		url  string
	}{
		{"missing id", "/ticket/artifact"},
		{"empty id", "/ticket/artifact?id="},
		{"blank id", "/ticket/artifact?id=%20%20"},
		{"unknown id", "/ticket/artifact?id=20123456789ABCDEFGHJKMNPQR0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(t, engine, http.MethodGet, c.url, "")
			resp := decodeResp[any](t, rec)
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketArtifactNotFound {
				t.Fatalf("response = %+v, want errorCode %q", resp, ticket.ErrCodeTicketArtifactNotFound)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
		})
	}
}

func TestTicketEndpointsBindArtifacts(t *testing.T) {
	prepare(t)
	engine := newRouter()
	a := uploadTestArtifact(t, engine, "a.html", testArtifactHTML("a"))
	b := uploadTestArtifact(t, engine, "b.html", testArtifactHTML("b"))
	c := uploadTestArtifact(t, engine, "c.html", testArtifactHTML("c"))

	createBody := fmt.Sprintf(`{"title":"t","home":"h","description":"d","status":"draft","artifactIds":[%q,%q]}`, b.RecordId, a.RecordId)
	createdRec := serve(t, engine, http.MethodPost, "/ticket/create", createBody)
	created := decodeResp[ticket.Entry](t, createdRec)
	if created.Error {
		t.Fatalf("create: %+v", created)
	}
	if len(created.Data.Artifacts) != 2 || created.Data.Artifacts[0] != b || created.Data.Artifacts[1] != a {
		t.Fatalf("created artifacts = %+v, want [%+v %+v]", created.Data.Artifacts, b, a)
	}

	listRaw := serve(t, engine, http.MethodGet, "/ticket/list", "")
	if !strings.Contains(listRaw.Body.String(), `"artifacts":[{`) {
		t.Fatalf("list body = %s, want artifacts array", listRaw.Body.String())
	}
	list := decodeResp[struct {
		Tickets []ticket.Entry `json:"tickets"`
	}](t, listRaw)
	if list.Error || len(list.Data.Tickets) != 1 || len(list.Data.Tickets[0].Artifacts) != 2 ||
		list.Data.Tickets[0].Artifacts[0].RecordId != b.RecordId || list.Data.Tickets[0].Artifacts[1].RecordId != a.RecordId {
		t.Fatalf("list = %+v, want ordered artifacts in ticket entry", list)
	}

	empty := createTicket(t, engine, ticket.StatusDraft)
	emptyRaw := serve(t, engine, http.MethodGet, "/ticket/get?id="+empty.RecordId, "")
	if !strings.Contains(emptyRaw.Body.String(), `"artifacts":[]`) {
		t.Fatalf("empty ticket body = %s, want artifacts empty array", emptyRaw.Body.String())
	}

	keptRec := serve(t, engine, http.MethodPost, "/ticket/update", fmt.Sprintf(`{"id":%q,"title":"t2","home":"h","description":"d"}`, created.Data.RecordId))
	kept := decodeResp[ticket.Entry](t, keptRec)
	if kept.Error || len(kept.Data.Artifacts) != 2 || kept.Data.Artifacts[0].RecordId != b.RecordId || kept.Data.Artifacts[1].RecordId != a.RecordId {
		t.Fatalf("update omitted artifacts = %+v, want kept order", kept)
	}

	replaceRec := serve(t, engine, http.MethodPost, "/ticket/update", fmt.Sprintf(`{"id":%q,"title":"t3","home":"h","description":"d","artifactIds":[%q,%q]}`, created.Data.RecordId, c.RecordId, a.RecordId))
	replaced := decodeResp[ticket.Entry](t, replaceRec)
	if replaced.Error || len(replaced.Data.Artifacts) != 2 ||
		replaced.Data.Artifacts[0].RecordId != c.RecordId || replaced.Data.Artifacts[1].RecordId != a.RecordId {
		t.Fatalf("update replace artifacts = %+v, want [%s %s]", replaced, c.RecordId, a.RecordId)
	}
	if _, err := os.Stat(filepath.Join(ticket.ArtifactDir(), b.RecordId)); !os.IsNotExist(err) {
		t.Fatalf("removed artifact b file stat err = %v, want not exist", err)
	}

	clearRec := serve(t, engine, http.MethodPost, "/ticket/update", fmt.Sprintf(`{"id":%q,"title":"t4","home":"h","description":"d","artifactIds":[]}`, created.Data.RecordId))
	cleared := decodeResp[ticket.Entry](t, clearRec)
	if cleared.Error || cleared.Data.Artifacts == nil || len(cleared.Data.Artifacts) != 0 {
		t.Fatalf("update clear artifacts = %+v, want empty array", cleared)
	}
	if !strings.Contains(clearRec.Body.String(), `"artifacts":[]`) {
		t.Fatalf("clear response body = %s, want artifacts empty array", clearRec.Body.String())
	}

	d := uploadTestArtifact(t, engine, "d.html", testArtifactHTML("d"))
	otherBody := fmt.Sprintf(`{"title":"other","home":"h","description":"d","status":"draft","artifactIds":[%q]}`, d.RecordId)
	otherRec := serve(t, engine, http.MethodPost, "/ticket/create", otherBody)
	other := decodeResp[ticket.Entry](t, otherRec)
	if other.Error || len(other.Data.Artifacts) != 1 || other.Data.Artifacts[0].RecordId != d.RecordId {
		t.Fatalf("create other = %+v, want d", other)
	}

	invalidCases := []struct {
		name   string
		body   string
		code   string
		msgSub string
	}{
		{"unknown", fmt.Sprintf(`{"title":"x","home":"h","description":"d","status":"draft","artifactIds":["20123456789ABCDEFGHJKMNPQR0"]}`), ticket.ErrCodeTicketArtifactNotFound, ""},
		{"foreign attached", fmt.Sprintf(`{"title":"x","home":"h","description":"d","status":"draft","artifactIds":[%q]}`, d.RecordId), ticket.ErrCodeValidationFailed, "already attached"},
		{"blank", `{"title":"x","home":"h","description":"d","status":"draft","artifactIds":["  "]}`, ticket.ErrCodeValidationFailed, ""},
		{"duplicate", fmt.Sprintf(`{"title":"x","home":"h","description":"d","status":"draft","artifactIds":[%q,%q]}`, a.RecordId, a.RecordId), ticket.ErrCodeValidationFailed, ""},
	}
	for _, c := range invalidCases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(t, engine, http.MethodPost, "/ticket/create", c.body)
			resp := decodeResp[any](t, rec)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want errorCode %q", resp, c.code)
			}
			if c.msgSub != "" && !strings.Contains(resp.Msg, c.msgSub) {
				t.Fatalf("msg = %q, want it to mention %q", resp.Msg, c.msgSub)
			}
		})
	}
}

func uploadArtifactRemote(t *testing.T, engine *gin.Engine, remoteAddr, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := buildArtifactMultipart(t, []multipartPart{{field: "file", filename: "remote.html", data: testArtifactHTML("remote")}}, nil)
	req := httptest.NewRequest(http.MethodPost, "/ticket/artifact", body)
	req.RemoteAddr = remoteAddr
	req.Host = "box.local:7788"
	req.Header.Set("Content-Type", contentType)
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestTicketArtifactEndpointFollowsRemoteAccessGate(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	localData := testArtifactHTML("remote download")
	local := uploadTestArtifact(t, engine, "local.html", localData)

	unauthorizedGet := serveRemote(t, engine, http.MethodGet, local.Url, "192.168.1.50:5555", "", nil)
	if unauthorizedGet.Code != http.StatusUnauthorized || unauthorizedGet.Body.Len() != 0 {
		t.Fatalf("remote GET without session = %d body %q, want 401 empty", unauthorizedGet.Code, unauthorizedGet.Body.String())
	}
	unauthorizedUpload := uploadArtifactRemote(t, engine, "192.168.1.50:5555", "")
	if unauthorizedUpload.Code != http.StatusUnauthorized || unauthorizedUpload.Body.Len() != 0 {
		t.Fatalf("remote POST without session = %d body %q, want 401 empty", unauthorizedUpload.Code, unauthorizedUpload.Body.String())
	}

	cookie := remoteSessionCookie(t, engine)
	rec := serveRemote(t, engine, http.MethodGet, local.Url, "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), localData) {
		t.Fatalf("remote GET with session = %d len %d, want 200 with exact bytes", rec.Code, rec.Body.Len())
	}
	if got := rec.Header().Get("Content-Security-Policy"); got != expectedArtifactCSP {
		t.Fatalf("remote CSP = %q, want %q", got, expectedArtifactCSP)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("remote X-Content-Type-Options = %q, want nosniff", got)
	}

	remoteUpload := uploadArtifactRemote(t, engine, "192.168.1.50:5555", cookie)
	resp := decodeResp[ticket.TicketArtifact](t, remoteUpload)
	if resp.Error {
		t.Fatalf("remote POST upload with session = %+v", resp)
	}
	if resp.Data.Url != "/ticket/artifact?id="+resp.Data.RecordId || resp.Data.ContentType != "text/html; charset=utf-8" {
		t.Fatalf("remote upload metadata = %+v", resp.Data)
	}

	var raw map[string]any
	if err := json.Unmarshal(remoteUpload.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode remote upload raw: %v", err)
	}
}
