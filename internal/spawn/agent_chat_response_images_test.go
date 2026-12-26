// Seam: opencode V2 HTTP boundary — Agent Chat response images against an httptest fake opencode
// server discovered through HOME's service.json, with a temporary SQLite database and workspace.
package spawn

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatMessagesExtractsWorkspaceMarkdownResponseImages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	imagesDir := filepath.Join(workspace, "images")
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		t.Fatalf("mkdir images: %v", err)
	}
	shotPNG := testAgentChatPNG("SHOT")
	photoJPEG := testAgentChatJPEG("PHOTO")
	spacePNG := testAgentChatPNG("SPACE")
	if err := os.WriteFile(filepath.Join(imagesDir, "shot.png"), shotPNG, 0o644); err != nil {
		t.Fatalf("write shot: %v", err)
	}
	if err := os.WriteFile(filepath.Join(imagesDir, "photo.jpg"), photoJPEG, 0o644); err != nil {
		t.Fatalf("write photo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(imagesDir, "my shot.png"), spacePNG, 0o644); err != nil {
		t.Fatalf("write spaced image: %v", err)
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"Here is ![shot](images/shot.png) and [photo](file://` + workspace + `/images/photo.jpg) and ![space](images/my%20shot.png).\n\nAbsolute ![abs](` + workspace + `/images/shot.png) ![remote](https://example.com/x.png)"}]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one assistant message", got.Messages)
	}
	message := got.Messages[0]
	if strings.Contains(message.Text, "shot.png") || strings.Contains(message.Text, "photo.jpg") || strings.Contains(message.Text, "my%20shot.png") {
		t.Fatalf("message text = %q, accepted file links must be removed", message.Text)
	}
	if !strings.Contains(message.Text, "![remote](https://example.com/x.png)") {
		t.Fatalf("message text = %q, remote link must stay", message.Text)
	}
	if len(message.Images) != 4 {
		t.Fatalf("images = %+v, want 4", message.Images)
	}
	wantFilenames := []string{"shot.png", "photo.jpg", "my shot.png", "shot.png"}
	for i, want := range wantFilenames {
		if message.Images[i].Filename != want {
			t.Fatalf("images[%d].filename = %q, want %q", i, message.Images[i].Filename, want)
		}
		if message.Images[i].ID != "msg_a:"+string(rune('0'+i)) {
			t.Fatalf("images[%d].id = %q, want msg_a:%d", i, message.Images[i].ID, i)
		}
		if !strings.HasPrefix(message.Images[i].Url, "/ticket/agent-chats/image?") {
			t.Fatalf("images[%d].url = %q, want relative image endpoint", i, message.Images[i].Url)
		}
	}
	if message.Images[0].ContentType != ticket.ImageTypePNG || message.Images[1].ContentType != ticket.ImageTypeJPEG {
		t.Fatalf("image content types = %q, %q", message.Images[0].ContentType, message.Images[1].ContentType)
	}
	if message.Images[0].Size != int64(len(shotPNG)) {
		t.Fatalf("image size = %d, want %d", message.Images[0].Size, len(shotPNG))
	}
	if len(message.Parts) != 1 || message.Parts[0].Text != message.Text {
		t.Fatalf("parts = %+v, want cleaned text part %q", message.Parts, message.Text)
	}
}

func TestAgentChatMessagesIgnoresUnsafeMissingAndNonImageMarkdownLinks(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	outside := t.TempDir()
	outsidePNG := testAgentChatPNG("OUTSIDE")
	if err := os.WriteFile(filepath.Join(outside, "outside.png"), outsidePNG, 0o644); err != nil {
		t.Fatalf("write outside image: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "note.txt"), []byte("plain text"), 0o644); err != nil {
		t.Fatalf("write non-image: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "doc.pdf"), []byte("%PDF-1.4"), 0o644); err != nil {
		t.Fatalf("write unsupported image: %v", err)
	}
	if err := os.Mkdir(filepath.Join(workspace, "folder"), 0o755); err != nil {
		t.Fatalf("mkdir folder: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "outside.png"), filepath.Join(workspace, "escape.png")); err != nil {
		t.Fatalf("symlink escape: %v", err)
	}
	oversized := append(testAgentChatPNG("BIG"), make([]byte, ticket.MaxImageSize)...)
	if err := os.WriteFile(filepath.Join(workspace, "big.png"), oversized, 0o644); err != nil {
		t.Fatalf("write oversized image: %v", err)
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"![outside](` + outside + `/outside.png) ![trav](../outside.png) ![escape](escape.png) ![missing](missing.png) ![folder](folder) ![note](note.txt) ![pdf](doc.pdf) ![big](big.png)"}]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one assistant message", got.Messages)
	}
	message := got.Messages[0]
	if len(message.Images) != 0 {
		t.Fatalf("images = %+v, want none", message.Images)
	}
	wantText := "![outside](" + outside + "/outside.png) ![trav](../outside.png) ![escape](escape.png) ![missing](missing.png) ![folder](folder) ![note](note.txt) ![pdf](doc.pdf) ![big](big.png)"
	if message.Text != wantText {
		t.Fatalf("message text = %q, want unchanged %q", message.Text, wantText)
	}
}

func TestAgentChatMessagesRetainsImageOnlyAssistantMessageAndCapsResponseImages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	png := testAgentChatPNG("SHOT")
	if err := os.WriteFile(filepath.Join(workspace, "shot.png"), png, 0o644); err != nil {
		t.Fatalf("write image: %v", err)
	}
	links := make([]string, 0, ticket.MaxTicketImages+1)
	for i := 0; i < ticket.MaxTicketImages+1; i++ {
		links = append(links, "![shot](shot.png)")
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"` + strings.Join(links, " ") + `"}]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one assistant message", got.Messages)
	}
	message := got.Messages[0]
	if len(message.Images) != ticket.MaxTicketImages {
		t.Fatalf("images = %d, want %d", len(message.Images), ticket.MaxTicketImages)
	}
	if strings.TrimSpace(message.Text) != "![shot](shot.png)" {
		t.Fatalf("message text = %q, want the over-cap link left as markdown", message.Text)
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[{"id":"msg_only","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"![shot](shot.png)"}]}],"cursor":{"previous":"","next":""}}`
	})
	only, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages image-only: %v", err)
	}
	if len(only.Messages) != 1 || only.Messages[0].Text != "" || len(only.Messages[0].Images) != 1 {
		t.Fatalf("image-only messages = %+v, want empty text and one image", only.Messages)
	}
}

func TestGetAgentChatImageDownloadsMessageAbsentFromLatestPage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	png := testAgentChatPNG("ARCHIVED")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{
			"msg_archived": `{"id":"msg_archived","time":{"created":500},"type":"user","text":"","files":[{"data":"` + encodeAgentChatImageTestBytes(png) + `","mime":"image/png","name":"archived.png"}]}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_archived", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatImage archived message: %v", err)
	}
	if got.Filename != "archived.png" || got.ContentType != ticket.ImageTypePNG || string(got.Data) != string(png) {
		t.Fatalf("archived image = %+v, want archived.png image/png %q", got, png)
	}
	oc.mu.Lock()
	requests := append([]fakeAgentChatOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	singleRequests := 0
	for _, req := range requests {
		if req.Path == "/api/session/ses_chat/message" {
			t.Fatalf("unexpected page lookup request: %+v", req)
		}
		if req.Path == "/api/session/ses_chat/message/msg_archived" {
			singleRequests++
		}
	}
	if singleRequests != 1 {
		t.Fatalf("single message requests = %d, want 1", singleRequests)
	}
}

func TestGetAgentChatImageMapsSingleMessageLookupErrors(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.messages["ses_chat"] = map[string]string{}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	_, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_missing", Index: "0"})
	if spawnErrorCode(err) != ErrCodeAgentChatImageNotFound {
		t.Fatalf("missing message err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatImageNotFound)
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = `{"_tag":"SessionNotFoundError"}`
	})
	_, err = GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_missing", Index: "0"})
	if spawnErrorCode(err) != ErrCodeAgentSessionNotFound {
		t.Fatalf("session not found err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentSessionNotFound)
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = `{"_tag":"LocationNotFoundError","location":{"directory":"/gone"}}`
	})
	_, err = GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_missing", Index: "0"})
	if spawnErrorCode(err) != ErrCodeAgentSessionLocationNotFound {
		t.Fatalf("location not found err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentSessionLocationNotFound)
	}
}

func TestGetAgentChatImageServesAssistantResponseImagesAndRejectsOutOfWorkspaceLinks(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	outside := t.TempDir()
	png := testAgentChatPNG("ASSISTANT")
	jpeg := testAgentChatJPEG("SECOND")
	if err := os.WriteFile(filepath.Join(workspace, "shot.png"), png, 0o644); err != nil {
		t.Fatalf("write shot: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "second.jpg"), jpeg, 0o644); err != nil {
		t.Fatalf("write second: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "outside.png"), png, 0o644); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.messages["ses_chat"] = map[string]string{
			"msg_a":   `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"![one](shot.png) ![two](second.jpg) ![out](` + outside + `/outside.png)"}]}`,
			"msg_old": `{"id":"msg_old","time":{"created":500},"type":"assistant","content":[{"type":"text","text":"![one](shot.png)"}]}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	first, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatImage assistant index 0: %v", err)
	}
	if first.Filename != "shot.png" || first.ContentType != ticket.ImageTypePNG || string(first.Data) != string(png) {
		t.Fatalf("assistant index 0 = %+v, want shot.png", first)
	}
	second, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "1"})
	if err != nil {
		t.Fatalf("GetAgentChatImage assistant index 1: %v", err)
	}
	if second.Filename != "second.jpg" || second.ContentType != ticket.ImageTypeJPEG || string(second.Data) != string(jpeg) {
		t.Fatalf("assistant index 1 = %+v, want second.jpg", second)
	}
	if _, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "2"}); spawnErrorCode(err) != ErrCodeAgentChatImageNotFound {
		t.Fatalf("outside link err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatImageNotFound)
	}
	older, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_old", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatImage assistant older message: %v", err)
	}
	if older.Filename != "shot.png" || string(older.Data) != string(png) {
		t.Fatalf("assistant older message = %+v, want shot.png", older)
	}
}

func TestGetAgentChatImageAssistantResponseIgnoresWorkspaceLookupFailure(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "shot.png"), testAgentChatPNG("ASSISTANT"), 0o644); err != nil {
		t.Fatalf("write shot: %v", err)
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = filepath.Join(workspace, "missing")
		f.messages["ses_chat"] = map[string]string{
			"msg_a": `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"![one](shot.png)"}]}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	if _, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "0"}); spawnErrorCode(err) != ErrCodeAgentChatImageNotFound {
		t.Fatalf("missing workspace err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatImageNotFound)
	}
}

func TestAgentChatMessagesExtractsToolResultResponseImagesInOrder(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	linkedPNG := testAgentChatPNG("LINKED")
	toolPNG := testAgentChatPNG("TOOL-PNG")
	toolJPEG := testAgentChatJPEG("TOOL-JPEG")
	toolWebP := testAgentChatWebP("TOOL-WEBP")
	if err := os.WriteFile(filepath.Join(workspace, "linked.png"), linkedPNG, 0o644); err != nil {
		t.Fatalf("write linked image: %v", err)
	}
	oversized := append(testAgentChatPNG("TOO-BIG"), make([]byte, ticket.MaxImageSize)...)
	toolContent := `[
		{"type":"file","uri":"data:image/png;base64,` + encodeAgentChatImageTestBytes(toolPNG) + `","name":"tool.png"},
		{"type":"text","text":"tool output"},
		{"type":"file","data":"` + encodeAgentChatImageTestBytes(toolJPEG) + `","mime":"image/jpeg","filename":"photo.jpg"},
		{"type":"file","uri":"data:application/pdf;base64,` + encodeAgentChatImageTestBytes([]byte("PDF")) + `","name":"doc.pdf"},
		{"type":"file","uri":"data:image/png;base64,not-valid-base64!","name":"broken.png"},
		{"type":"file","uri":"data:image/png;base64,` + encodeAgentChatImageTestBytes(oversized) + `","name":"big.png"},
		{"type":"file","uri":"data:image/webp;base64,` + encodeAgentChatImageTestBytes(toolWebP) + `","name":"tool.webp"}
	]`
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		message := `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[
			{"type":"text","text":"Linked ![linked](linked.png)"},
			{"type":"tool","id":"call_read","name":"read","state":{"status":"completed","input":{"path":"linked.png"},"content":` + toolContent + `}},
			{"type":"text","text":"After"}
		]}`
		f.pages[""] = `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{"msg_a": message}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one assistant message", got.Messages)
	}
	message := got.Messages[0]
	if len(message.Images) != 4 {
		t.Fatalf("images = %+v, want linked + three tool images", message.Images)
	}
	wantFilenames := []string{"linked.png", "tool.png", "photo.jpg", "tool.webp"}
	for i, want := range wantFilenames {
		if message.Images[i].Filename != want {
			t.Fatalf("images[%d].filename = %q, want %q", i, message.Images[i].Filename, want)
		}
	}
	if message.Images[0].ContentType != ticket.ImageTypePNG ||
		message.Images[1].ContentType != ticket.ImageTypePNG ||
		message.Images[2].ContentType != ticket.ImageTypeJPEG ||
		message.Images[3].ContentType != ticket.ImageTypeWebP {
		t.Fatalf("image types = %+v", message.Images)
	}
	if strings.Contains(message.Text, "linked.png") {
		t.Fatalf("message text = %q, accepted markdown link must be removed", message.Text)
	}
	if len(message.Parts) != 3 {
		t.Fatalf("parts = %+v, want text, tool, text", message.Parts)
	}
	if message.Parts[1].Output != "tool output" {
		t.Fatalf("tool output = %q, want tool output", message.Parts[1].Output)
	}

	for index, want := range []struct {
		filename    string
		contentType string
		data        []byte
	}{
		{"tool.png", ticket.ImageTypePNG, toolPNG},
		{"photo.jpg", ticket.ImageTypeJPEG, toolJPEG},
		{"tool.webp", ticket.ImageTypeWebP, toolWebP},
	} {
		download, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_a", Index: string(rune('1' + index))})
		if err != nil {
			t.Fatalf("GetAgentChatImage tool index %d: %v", index+1, err)
		}
		if download.Filename != want.filename || download.ContentType != want.contentType || string(download.Data) != string(want.data) {
			t.Fatalf("tool image %d = %+v, want %s", index+1, download, want.filename)
		}
	}
}

func TestAgentChatMessagesToolImagesWorkWhenWorkspaceUnavailable(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	toolPNG := testAgentChatPNG("TOOL")
	if err := os.WriteFile(filepath.Join(workspace, "linked.png"), testAgentChatPNG("LINKED"), 0o644); err != nil {
		t.Fatalf("write linked image: %v", err)
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = filepath.Join(workspace, "missing")
		message := `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[
			{"type":"text","text":"![linked](linked.png)"},
			{"type":"tool","id":"call_read","name":"read","state":{"status":"completed","content":[
				{"type":"file","uri":"data:image/png;base64,` + encodeAgentChatImageTestBytes(toolPNG) + `","name":"tool.png"}
			]}}
		]}`
		f.pages[""] = `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{"msg_a": message}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one assistant message", got.Messages)
	}
	message := got.Messages[0]
	if len(message.Images) != 1 || message.Images[0].Filename != "tool.png" {
		t.Fatalf("images = %+v, want one tool image", message.Images)
	}
	if message.Text != "![linked](linked.png)" {
		t.Fatalf("message text = %q, want unchanged markdown link", message.Text)
	}
	download, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatImage tool image: %v", err)
	}
	if string(download.Data) != string(toolPNG) {
		t.Fatalf("tool image data mismatch")
	}
	if _, err := GetAgentChatImage(rail, db, AgentChatImageParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "1"}); spawnErrorCode(err) != ErrCodeAgentChatImageNotFound {
		t.Fatalf("markdown link err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatImageNotFound)
	}
}

func TestAgentChatMessagesCapsCombinedMarkdownAndToolResponseImages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "shot.png"), testAgentChatPNG("SHOT"), 0o644); err != nil {
		t.Fatalf("write shot: %v", err)
	}
	toolPNG := testAgentChatPNG("TOOL")
	links := make([]string, 0, ticket.MaxTicketImages)
	for i := 0; i < ticket.MaxTicketImages; i++ {
		links = append(links, "![shot](shot.png)")
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[
			{"type":"tool","id":"call_read","name":"read","state":{"status":"completed","content":[
				{"type":"file","uri":"data:image/png;base64,` + encodeAgentChatImageTestBytes(toolPNG) + `","name":"tool.png"}
			]}},
			{"type":"text","text":"` + strings.Join(links, " ") + `"}
		]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one assistant message", got.Messages)
	}
	message := got.Messages[0]
	if len(message.Images) != ticket.MaxTicketImages {
		t.Fatalf("images = %d, want %d", len(message.Images), ticket.MaxTicketImages)
	}
	if message.Images[0].Filename != "tool.png" {
		t.Fatalf("images[0] = %+v, want tool image first", message.Images[0])
	}
	if got := strings.Count(message.Text, "![shot](shot.png)"); got != 1 {
		t.Fatalf("remaining markdown links = %d, want 1 (text %q)", got, message.Text)
	}
}
