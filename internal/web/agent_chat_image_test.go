// Seam: web HTTP handlers — GET /ticket/agent-chats/image bytes and error envelope through the
// miso gin router with a temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/base64"
	"mime"
	"net/http"
	"strconv"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestDownloadAgentChatImageEndpointReturnsRawBytesAndHeaders(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_image")
	encode := func(value []byte) string {
		return base64.StdEncoding.EncodeToString(value)
	}
	sentPNG := testPNG()
	sentJPEG := testJPEG()
	oldWebP := testWebP()
	queuedPNG := testPNG()
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_image", Directory: "/dir-agent-chat"}}
		f.messagePages["ses_web_image"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_img","time":{"created":2000},"type":"user","text":"[image1] [image2]","files":[
						{"data":"` + encode(sentPNG) + `","mime":"image/png","name":"shot.png"},
						{"data":"` + encode([]byte("PDF")) + `","mime":"application/pdf","name":"doc.pdf"},
						{"data":"` + encode(sentJPEG) + `","mime":"image/jpeg","filename":"photo.jpg"}
					]}
				],
				"cursor": {"previous":"","next":"older_page"}
			}`,
			"older_page": `{
				"data": [
					{"id":"msg_old","time":{"created":1000},"type":"user","text":"","files":[
						{"uri":"data:image/webp;base64,` + encode(oldWebP) + `","name":"old.webp"}
					]}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.inboxBodies["ses_web_image"] = `{
			"data": [
				{"id":"inq_img","sessionID":"ses_web_image","type":"user","time":{"created":3000},"payload":{"text":"","files":[
					{"data":"` + encode(queuedPNG) + `","mime":"image/png","name":"queued.png"}
				]}}
			]
		}`
	})

	cases := []struct {
		name         string
		path         string
		wantBody     string
		wantFilename string
		wantType     string
	}{
		{
			name:         "sent indexed image",
			path:         "/ticket/agent-chats/image?sessionId=ses_web_image&messageId=msg_img&index=1",
			wantBody:     string(sentJPEG),
			wantFilename: "photo.jpg",
			wantType:     ticket.ImageTypeJPEG,
		},
		{
			name:         "sent explicit queued false",
			path:         "/ticket/agent-chats/image?sessionId=ses_web_image&messageId=msg_img&index=1&queued=false",
			wantBody:     string(sentJPEG),
			wantFilename: "photo.jpg",
			wantType:     ticket.ImageTypeJPEG,
		},
		{
			name:         "sent cursor page image",
			path:         "/ticket/agent-chats/image?sessionId=ses_web_image&messageId=msg_old&index=0&cursor=older_page",
			wantBody:     string(oldWebP),
			wantFilename: "old.webp",
			wantType:     ticket.ImageTypeWebP,
		},
		{
			name:         "queued inbox image",
			path:         "/ticket/agent-chats/image?sessionId=ses_web_image&messageId=inq_img&index=0&queued=true",
			wantBody:     string(queuedPNG),
			wantFilename: "queued.png",
			wantType:     ticket.ImageTypePNG,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(t, engine, http.MethodGet, c.path, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body = %q, want 200", rec.Code, rec.Body.String())
			}
			if rec.Body.String() != c.wantBody {
				t.Fatalf("body = %q, want %q", rec.Body.String(), c.wantBody)
			}
			if got := rec.Header().Get("Content-Type"); got != c.wantType {
				t.Fatalf("Content-Type = %q, want %q", got, c.wantType)
			}
			if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(len(c.wantBody)) {
				t.Fatalf("Content-Length = %q, want %d", got, len(c.wantBody))
			}
			mediaType, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
			if err != nil || mediaType != "inline" || params["filename"] != c.wantFilename {
				t.Fatalf("Content-Disposition = %q, want inline filename %q", rec.Header().Get("Content-Disposition"), c.wantFilename)
			}
		})
	}

	oc.mu.Lock()
	requests := append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	oc.mu.Unlock()
	foundCursors := map[string]bool{}
	for _, req := range requests {
		if req.SessionId != "ses_web_image" {
			t.Fatalf("message request = %+v, want session ses_web_image", req)
		}
		foundCursors[req.Cursor] = true
	}
	if !foundCursors[""] || !foundCursors["older_page"] {
		t.Fatalf("message request cursors = %v, want latest and older_page fetches", foundCursors)
	}
}

func TestDownloadAgentChatImageEndpointErrorsUseJSONEnvelope(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_image_err")
	encode := func(value []byte) string {
		return base64.StdEncoding.EncodeToString(value)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_image_err", Directory: "/dir-agent-chat"}}
		f.messagePages["ses_web_image_err"] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_img","time":{"created":2000},"type":"user","text":"[image1]","files":[
						{"data":"` + encode(testPNG()) + `","mime":"image/png","name":"shot.png"}
					]}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.inboxBodies["ses_web_image_err"] = `{
			"data": [
				{"id":"inq_img","sessionID":"ses_web_image_err","type":"user","time":{"created":3000},"payload":{"text":"","files":[
					{"data":"` + encode(testPNG()) + `","mime":"image/png","name":"queued.png"}
				]}}
			]
		}`
	})
	assertError := func(t *testing.T, label, path, wantCode string) {
		t.Helper()
		resp := decodeResp[any](t, serve(t, engine, http.MethodGet, path, ""))
		if !resp.Error || resp.ErrorCode != wantCode {
			t.Fatalf("%s = %+v, want %s", label, resp, wantCode)
		}
	}

	base := "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=msg_img&index=0"
	for _, c := range []struct{ label, path string }{
		{"missing session", "/ticket/agent-chats/image?messageId=msg_img&index=0"},
		{"blank session", "/ticket/agent-chats/image?sessionId=%20%20&messageId=msg_img&index=0"},
		{"missing message", "/ticket/agent-chats/image?sessionId=ses_web_image_err&index=0"},
		{"blank message", "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=%20%20&index=0"},
		{"missing index", "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=msg_img"},
		{"malformed index", "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=msg_img&index=abc"},
		{"signed index", "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=msg_img&index=%2B0"},
		{"negative index", base[:len(base)-1] + "-1"},
		{"malformed queued", base + "&queued=maybe"},
		{"numeric queued", base + "&queued=1"},
	} {
		assertError(t, c.label, c.path, spawn.ErrCodeValidationFailed)
	}
	assertError(t, "unknown chat", "/ticket/agent-chats/image?sessionId=ses_unknown&messageId=msg_img&index=0", ticket.ErrCodeAgentChatNotFound)
	assertError(t, "missing message", "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=msg_missing&index=0", spawn.ErrCodeAgentChatImageNotFound)
	assertError(t, "out of range image", base[:len(base)-1]+"5", spawn.ErrCodeAgentChatImageNotFound)
	assertError(t, "missing queued item", "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=inq_missing&index=0&queued=true", spawn.ErrCodeAgentChatImageNotFound)

	sentCases := []struct {
		name  string
		setup func(*webFakeOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusUnauthorized }, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "session missing", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusNotFound }, code: spawn.ErrCodeAgentSessionNotFound},
		{name: "unexpected status", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentChatFailed},
		{name: "malformed json", setup: func(f *webFakeOpenCode) { f.messagePages["ses_web_image_err"][""] = "{not json" }, code: spawn.ErrCodeAgentChatFailed},
	}
	for _, c := range sentCases {
		t.Run("sent "+c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.messageStatus = 0
				f.messagePages["ses_web_image_err"][""] = `{"data":[{"id":"msg_img","time":{"created":2000},"type":"user","text":"[image1]","files":[{"data":"` + encode(testPNG()) + `","mime":"image/png","name":"shot.png"}]}],"cursor":{"previous":"","next":""}}`
				c.setup(f)
			})
			assertError(t, c.name, base, c.code)
		})
	}

	queuedCases := []struct {
		name  string
		setup func(*webFakeOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *webFakeOpenCode) { f.inboxStatus = http.StatusUnauthorized }, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "session missing", setup: func(f *webFakeOpenCode) { f.inboxStatus = http.StatusNotFound }, code: spawn.ErrCodeAgentSessionNotFound},
		{name: "unexpected status", setup: func(f *webFakeOpenCode) { f.inboxStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "malformed json", setup: func(f *webFakeOpenCode) { f.inboxBodies["ses_web_image_err"] = "{not json" }, code: spawn.ErrCodeAgentServiceUnavailable},
	}
	for _, c := range queuedCases {
		t.Run("queued "+c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.inboxStatus = 0
				f.inboxBodies["ses_web_image_err"] = `{"data":[{"id":"inq_img","sessionID":"ses_web_image_err","type":"user","time":{"created":3000},"payload":{"text":"","files":[{"data":"` + encode(testPNG()) + `","mime":"image/png","name":"queued.png"}]}}]}`
				c.setup(f)
			})
			assertError(t, c.name, "/ticket/agent-chats/image?sessionId=ses_web_image_err&messageId=inq_img&index=0&queued=true", c.code)
		})
	}

	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	assertError(t, "missing service file", base, spawn.ErrCodeAgentServiceUnavailable)
}
