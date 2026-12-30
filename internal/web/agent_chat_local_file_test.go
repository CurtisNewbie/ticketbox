package web

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func webJSONQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func checkAgentChatLocalFileSecurityHeaders(t *testing.T, header http.Header, wantCSP string) {
	t.Helper()
	if got := header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Fatalf("Referrer-Policy = %q, want no-referrer", got)
	}
	if got := header.Get("Content-Security-Policy"); got != wantCSP {
		t.Fatalf("Content-Security-Policy = %q, want %q", got, wantCSP)
	}
}

func TestAgentChatLocalFileMessagesAndEndpointServeMarkdown(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_local_file")
	workspace := t.TempDir()
	docs := filepath.Join(workspace, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	guide := "# Guide\n\n**bold**\n"
	older := "# Older\n"
	if err := os.WriteFile(filepath.Join(docs, "guide.md"), []byte(guide), 0o644); err != nil {
		t.Fatalf("write guide: %v", err)
	}
	if err := os.WriteFile(filepath.Join(docs, "older.md"), []byte(older), 0o644); err != nil {
		t.Fatalf("write older: %v", err)
	}
	newestText := "Read [Guide](docs/guide.md)."
	olderText := "Read [Older](docs/older.md)."
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_local_file", Directory: workspace}}
		newest := `{"id":"msg_new","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":` + webJSONQuote(newestText) + `}]}`
		oldest := `{"id":"msg_old","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + webJSONQuote(olderText) + `}]}`
		f.messages["ses_web_local_file"] = map[string]string{
			"msg_new": newest,
			"msg_old": oldest,
		}
		f.messagePages["ses_web_local_file"] = map[string]string{
			"":           `{"data":[` + newest + `],"cursor":{"previous":"","next":"older_page"}}`,
			"older_page": `{"data":[` + oldest + `],"cursor":{"previous":"","next":""}}`,
		}
	})

	latest := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_local_file", ""))
	if latest.Error {
		t.Fatalf("latest messages: %+v", latest)
	}
	if len(latest.Data.Messages) != 1 {
		t.Fatalf("latest messages = %+v, want one", latest.Data.Messages)
	}
	message := latest.Data.Messages[0]
	if message.Text != newestText {
		t.Fatalf("message text = %q, want %q", message.Text, newestText)
	}
	if len(message.LocalFiles) != 1 {
		t.Fatalf("localFiles = %+v, want one", message.LocalFiles)
	}
	file := message.LocalFiles[0]
	if file.ID != "msg_new:0" || file.Filename != "guide.md" || file.ContentType != "text/markdown; charset=utf-8" ||
		file.Size != int64(len(guide)) || file.Href != "docs/guide.md" {
		t.Fatalf("localFile metadata = %+v", file)
	}
	parsed, err := url.Parse(file.Url)
	if err != nil {
		t.Fatalf("parse local file url: %v", err)
	}
	if parsed.Path != "/ticket/agent-chats/file" || parsed.Query().Get("sessionId") != "ses_web_local_file" ||
		parsed.Query().Get("messageId") != "msg_new" || parsed.Query().Get("index") != "0" {
		t.Fatalf("local file url = %q, want relative file endpoint query", file.Url)
	}

	checkDownload := func(t *testing.T, path string, wantData, wantFilename string) {
		t.Helper()
		rec := serve(t, engine, http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d body %q, want 200", path, rec.Code, rec.Body.String())
		}
		if rec.Body.String() != wantData {
			t.Fatalf("GET %s body = %q, want %q", path, rec.Body.String(), wantData)
		}
		if got := rec.Header().Get("Content-Type"); got != "text/markdown; charset=utf-8" {
			t.Fatalf("Content-Type = %q, want markdown", got)
		}
		if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(len(wantData)) {
			t.Fatalf("Content-Length = %q, want %d", got, len(wantData))
		}
		mediaType, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
		if err != nil || mediaType != "inline" || params["filename"] != wantFilename {
			t.Fatalf("Content-Disposition = %q, want inline filename %q", rec.Header().Get("Content-Disposition"), wantFilename)
		}
		checkAgentChatLocalFileSecurityHeaders(t, rec.Header(), "")
	}
	checkDownload(t, file.Url, guide, "guide.md")

	olderPage := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_local_file&cursor=older_page", ""))
	if olderPage.Error {
		t.Fatalf("older messages: %+v", olderPage)
	}
	if len(olderPage.Data.Messages) != 1 || len(olderPage.Data.Messages[0].LocalFiles) != 1 {
		t.Fatalf("older messages = %+v, want localFiles metadata", olderPage.Data.Messages)
	}
	olderFile := olderPage.Data.Messages[0].LocalFiles[0]
	if olderFile.ID != "msg_old:0" || olderFile.Href != "docs/older.md" {
		t.Fatalf("older localFile = %+v", olderFile)
	}
	checkDownload(t, olderFile.Url, older, "older.md")

	oc.mu.Lock()
	requests := append([]webFakeOpenCodeMessageGetRequest(nil), oc.messageGetRequests...)
	oc.mu.Unlock()
	requested := map[string]bool{}
	for _, request := range requests {
		requested[request.MessageId] = true
	}
	if !requested["msg_new"] || !requested["msg_old"] {
		t.Fatalf("single message lookup requests = %+v, want msg_new and msg_old", requests)
	}
}

func TestAgentChatLocalFileMessagesAndEndpointForAuthenticatedRemoteSession(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_remote_local_file")
	workspace := t.TempDir()
	guide := "# Guide"
	page := "<!doctype html><html><body>remote</body></html>"
	if err := os.WriteFile(filepath.Join(workspace, "guide.md"), []byte(guide), 0o644); err != nil {
		t.Fatalf("write guide: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "page.html"), []byte(page), 0o644); err != nil {
		t.Fatalf("write page: %v", err)
	}
	text := "Read [Guide](guide.md) and open [Page](page.html)."
	message := `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + webJSONQuote(text) + `}]}`
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_remote_local_file", Directory: workspace}}
		f.messages["ses_remote_local_file"] = map[string]string{"msg_a": message}
		f.messagePages["ses_remote_local_file"] = map[string]string{
			"": `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`,
		}
	})
	const remoteAddr = "192.168.1.50:5555"
	messagesPath := "/ticket/agent-chats/messages?sessionId=ses_remote_local_file"
	filePath := "/ticket/agent-chats/file?sessionId=ses_remote_local_file&messageId=msg_a&index=0"
	htmlPath := "/ticket/agent-chats/file?sessionId=ses_remote_local_file&messageId=msg_a&index=1"

	unauthorized := serveRemote(t, engine, http.MethodGet, filePath, remoteAddr, "", nil)
	if unauthorized.Code != http.StatusUnauthorized || unauthorized.Body.Len() != 0 {
		t.Fatalf("remote file endpoint without session = %d body %q, want 401 empty", unauthorized.Code, unauthorized.Body.String())
	}
	unauthorizedMessages := serveRemote(t, engine, http.MethodGet, messagesPath, remoteAddr, "", nil)
	if unauthorizedMessages.Code != http.StatusUnauthorized || unauthorizedMessages.Body.Len() != 0 {
		t.Fatalf("remote messages without session = %d body %q, want 401 empty", unauthorizedMessages.Code, unauthorizedMessages.Body.String())
	}

	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, remoteAddr, "Phone")
	cookieHeader := map[string]string{"Cookie": cookie}

	rec := serveRemote(t, engine, http.MethodGet, messagesPath, remoteAddr, "", cookieHeader)
	if rec.Code != http.StatusOK {
		t.Fatalf("remote messages status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	remoteMessages := decodeRemoteResp[agentChatMessagesData](t, rec)
	if remoteMessages.Error || len(remoteMessages.Data.Messages) != 1 {
		t.Fatalf("remote messages = %+v", remoteMessages)
	}
	messageView := remoteMessages.Data.Messages[0]
	if messageView.Text != text {
		t.Fatalf("remote text = %q, want accepted links visible %q", messageView.Text, text)
	}
	if len(messageView.LocalFiles) != 2 {
		t.Fatalf("remote localFiles = %+v, want guide.md and page.html", messageView.LocalFiles)
	}
	if messageView.LocalFiles[0].Href != "guide.md" || messageView.LocalFiles[0].Filename != "guide.md" ||
		messageView.LocalFiles[0].ContentType != "text/markdown; charset=utf-8" {
		t.Fatalf("remote markdown localFile = %+v", messageView.LocalFiles[0])
	}
	if messageView.LocalFiles[1].Href != "page.html" || messageView.LocalFiles[1].Filename != "page.html" ||
		messageView.LocalFiles[1].ContentType != "text/html; charset=utf-8" {
		t.Fatalf("remote HTML localFile = %+v", messageView.LocalFiles[1])
	}

	guideRec := serveRemote(t, engine, http.MethodGet, filePath, remoteAddr, "", cookieHeader)
	if guideRec.Code != http.StatusOK || guideRec.Body.String() != guide {
		t.Fatalf("remote markdown endpoint = %d body %q, want 200 %q", guideRec.Code, guideRec.Body.String(), guide)
	}
	if got := guideRec.Header().Get("Content-Type"); got != "text/markdown; charset=utf-8" {
		t.Fatalf("remote markdown Content-Type = %q, want markdown", got)
	}
	checkAgentChatLocalFileSecurityHeaders(t, guideRec.Header(), "")

	htmlRec := serveRemote(t, engine, http.MethodGet, htmlPath, remoteAddr, "", cookieHeader)
	if htmlRec.Code != http.StatusOK || htmlRec.Body.String() != page {
		t.Fatalf("remote HTML endpoint = %d body %q, want 200 %q", htmlRec.Code, htmlRec.Body.String(), page)
	}
	if got := htmlRec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("remote HTML Content-Type = %q, want html", got)
	}
	expectedCSP := "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'"
	checkAgentChatLocalFileSecurityHeaders(t, htmlRec.Header(), expectedCSP)

	localRec := serve(t, engine, http.MethodGet, filePath, "")
	if localRec.Code != http.StatusOK || localRec.Body.String() != guide {
		t.Fatalf("local file endpoint = %d body %q, want 200 %q", localRec.Code, localRec.Body.String(), guide)
	}
	localMessages := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, messagesPath, ""))
	if localMessages.Error || len(localMessages.Data.Messages) != 1 || len(localMessages.Data.Messages[0].LocalFiles) != 2 {
		t.Fatalf("local messages = %+v, want localFiles metadata", localMessages)
	}

	*now = remoteTestNow + remote.SessionTTLMillis
	expired := serveRemote(t, engine, http.MethodGet, filePath, remoteAddr, "", cookieHeader)
	if expired.Code != http.StatusUnauthorized || expired.Body.Len() != 0 {
		t.Fatalf("expired Remote Session file endpoint = %d body %q, want 401 empty", expired.Code, expired.Body.String())
	}

	if err := remote.SetRemoteEnabled(miso.EmptyRail(), testDB, false); err != nil {
		t.Fatalf("disable remote access: %v", err)
	}
	disabled := serveRemote(t, engine, http.MethodGet, filePath, remoteAddr, "", cookieHeader)
	if disabled.Code != http.StatusUnauthorized || disabled.Body.Len() != 0 {
		t.Fatalf("remote disabled file endpoint = %d body %q, want 401 empty", disabled.Code, disabled.Body.String())
	}
}

func TestAgentChatLocalFileEndpointErrorsUseJSONEnvelope(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_local_file_err")
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "guide.md"), []byte("# Guide"), 0o644); err != nil {
		t.Fatalf("write guide: %v", err)
	}
	assistant := `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"Read [Guide](guide.md)."}]}`
	user := `{"id":"msg_user","time":{"created":900},"type":"user","text":"Read [Guide](guide.md)."}`
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_local_file_err", Directory: workspace}}
		f.messages["ses_web_local_file_err"] = map[string]string{
			"msg_a":    assistant,
			"msg_user": user,
		}
	})
	assertError := func(t *testing.T, label, path, wantCode string) {
		t.Helper()
		resp := decodeResp[any](t, serve(t, engine, http.MethodGet, path, ""))
		if !resp.Error || resp.ErrorCode != wantCode {
			t.Fatalf("%s = %+v, want %s", label, resp, wantCode)
		}
	}
	for _, c := range []struct{ label, path string }{
		{"missing session", "/ticket/agent-chats/file?messageId=msg_a&index=0"},
		{"blank session", "/ticket/agent-chats/file?sessionId=%20%20&messageId=msg_a&index=0"},
		{"missing message", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&index=0"},
		{"blank message", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=%20%20&index=0"},
		{"missing index", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_a"},
		{"malformed index", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_a&index=abc"},
		{"signed index", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_a&index=%2B0"},
		{"negative index", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_a&index=-1"},
	} {
		assertError(t, c.label, c.path, spawn.ErrCodeValidationFailed)
	}
	assertError(t, "unknown chat", "/ticket/agent-chats/file?sessionId=ses_unknown&messageId=msg_a&index=0", ticket.ErrCodeAgentChatNotFound)
	assertError(t, "missing message", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_missing&index=0", spawn.ErrCodeAgentChatFileNotFound)
	assertError(t, "out of range", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_a&index=5", spawn.ErrCodeAgentChatFileNotFound)
	assertError(t, "user message", "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_user&index=0", spawn.ErrCodeAgentChatFileNotFound)

	base := "/ticket/agent-chats/file?sessionId=ses_web_local_file_err&messageId=msg_a&index=0"
	for _, c := range []struct {
		name  string
		setup func(*webFakeOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusUnauthorized }, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "session missing", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusNotFound }, code: spawn.ErrCodeAgentSessionNotFound},
		{name: "unexpected status", setup: func(f *webFakeOpenCode) { f.messageStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentChatFailed},
		{name: "malformed json", setup: func(f *webFakeOpenCode) { f.messages["ses_web_local_file_err"]["msg_a"] = "{not json" }, code: spawn.ErrCodeAgentChatFailed},
	} {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				f.messageStatus = 0
				f.messages["ses_web_local_file_err"]["msg_a"] = assistant
				c.setup(f)
			})
			assertError(t, c.name, base, c.code)
		})
	}
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	assertError(t, "missing service file", base, spawn.ErrCodeAgentServiceUnavailable)
}

func TestAgentChatLocalFileEndpointRejectsStaleFile(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_local_file_stale")
	workspace := t.TempDir()
	path := filepath.Join(workspace, "guide.md")
	if err := os.WriteFile(path, []byte("# Guide"), 0o644); err != nil {
		t.Fatalf("write guide: %v", err)
	}
	assistant := `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"Read [Guide](guide.md)."}]}`
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_local_file_stale", Directory: workspace}}
		f.messages["ses_web_local_file_stale"] = map[string]string{"msg_a": assistant}
	})
	base := "/ticket/agent-chats/file?sessionId=ses_web_local_file_stale&messageId=msg_a&index=0"
	rec := serve(t, engine, http.MethodGet, base, "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "# Guide" {
		t.Fatalf("file endpoint = %d body %q, want # Guide", rec.Code, rec.Body.String())
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove guide: %v", err)
	}
	resp := decodeResp[any](t, serve(t, engine, http.MethodGet, base, ""))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentChatFileNotFound {
		t.Fatalf("stale file = %+v, want %s", resp, spawn.ErrCodeAgentChatFileNotFound)
	}
}

func TestAgentChatLocalFileEndpointServesHTMLWithSandboxCSP(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_local_html")
	workspace := t.TempDir()
	page := "<!doctype html><html><body><script>document.body.textContent='ok'</script></body></html>"
	if err := os.WriteFile(filepath.Join(workspace, "page.html"), []byte(page), 0o644); err != nil {
		t.Fatalf("write page.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "fake.html"), []byte("not html"), 0o644); err != nil {
		t.Fatalf("write fake.html: %v", err)
	}
	text := "Open [Page](page.html) and [Fake](fake.html)."
	message := `{"id":"msg_html","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + webJSONQuote(text) + `}]}`
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_local_html", Directory: workspace}}
		f.messages["ses_web_local_html"] = map[string]string{"msg_html": message}
		f.messagePages["ses_web_local_html"] = map[string]string{
			"": `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`,
		}
	})
	messages := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_local_html", ""))
	if messages.Error || len(messages.Data.Messages) != 1 {
		t.Fatalf("messages = %+v", messages)
	}
	localFiles := messages.Data.Messages[0].LocalFiles
	if len(localFiles) != 1 || localFiles[0].Filename != "page.html" || localFiles[0].ContentType != "text/html; charset=utf-8" ||
		localFiles[0].Href != "page.html" || localFiles[0].Size != int64(len(page)) {
		t.Fatalf("localFiles = %+v, want accepted HTML metadata only", localFiles)
	}
	rec := serve(t, engine, http.MethodGet, localFiles[0].Url, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d body = %q, want 200", localFiles[0].Url, rec.Code, rec.Body.String())
	}
	if rec.Body.String() != page {
		t.Fatalf("body = %q, want exact HTML bytes %q", rec.Body.String(), page)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want html", got)
	}
	if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(len(page)) {
		t.Fatalf("Content-Length = %q, want %d", got, len(page))
	}
	mediaType, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
	if err != nil || mediaType != "inline" || params["filename"] != "page.html" {
		t.Fatalf("Content-Disposition = %q, want inline filename page.html", rec.Header().Get("Content-Disposition"))
	}
	expectedCSP := "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'"
	checkAgentChatLocalFileSecurityHeaders(t, rec.Header(), expectedCSP)
	if strings.Contains(rec.Header().Get("Content-Security-Policy"), "allow-same-origin") {
		t.Fatalf("HTML preview CSP must not allow same origin")
	}
	resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/file?sessionId=ses_web_local_html&messageId=msg_html&index=1", ""))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentChatFileNotFound {
		t.Fatalf("non-HTML index = %+v, want %s", resp, spawn.ErrCodeAgentChatFileNotFound)
	}
}
