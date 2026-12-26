// Seam: web HTTP handlers — GET /ticket/agent-chats/messages and GET /ticket/agent-chats/image for
// Agent Chat Response Images through the miso gin router with a temporary SQLite database, a
// temporary workspace and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/base64"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestAgentChatResponseImagesMessagesAndEndpointServeBytes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_response")
	workspace := t.TempDir()
	linkedPNG := testPNG()
	toolJPEG := testJPEG()
	olderToolWebP := testWebP()
	if err := os.WriteFile(filepath.Join(workspace, "linked.png"), linkedPNG, 0o644); err != nil {
		t.Fatalf("write linked image: %v", err)
	}
	encode := func(value []byte) string {
		return base64.StdEncoding.EncodeToString(value)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_response", Directory: workspace}}
		assistant := `{"id":"msg_assistant","time":{"created":2000},"type":"assistant","content":[
						{"type":"text","text":"See ![linked](linked.png)"},
						{"type":"tool","id":"call_read","name":"read","state":{"status":"completed","content":[
							{"type":"file","uri":"data:image/jpeg;base64,` + encode(toolJPEG) + `","name":"tool.jpg"}
						]}}
					]}`
		older := `{"id":"msg_old","time":{"created":1000},"type":"assistant","content":[
						{"type":"text","text":"![linked](linked.png)"},
						{"type":"tool","id":"call_old","name":"read","state":{"status":"completed","content":[
							{"type":"file","uri":"data:image/webp;base64,` + encode(olderToolWebP) + `","name":"old-tool.webp"}
						]}}
					]}`
		f.messages["ses_web_response"] = map[string]string{
			"msg_assistant": assistant,
			"msg_old":       older,
		}
		f.messagePages["ses_web_response"] = map[string]string{
			"": `{
				"data": [` + assistant + `],
				"cursor": {"previous":"","next":"older_page"}
			}`,
			"older_page": `{
				"data": [` + older + `],
				"cursor": {"previous":"","next":""}
			}`,
		}
	})

	latest := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_response", ""))
	if latest.Error {
		t.Fatalf("latest messages: %+v", latest)
	}
	if len(latest.Data.Messages) != 1 {
		t.Fatalf("latest messages = %+v, want one assistant message", latest.Data.Messages)
	}
	message := latest.Data.Messages[0]
	if strings.Contains(message.Text, "linked.png") {
		t.Fatalf("message text = %q, accepted link must be removed", message.Text)
	}
	if len(message.Images) != 2 {
		t.Fatalf("images = %+v, want linked and tool images", message.Images)
	}
	if message.Images[0].Filename != "linked.png" || message.Images[0].ContentType != ticket.ImageTypePNG ||
		message.Images[0].Size != int64(len(linkedPNG)) {
		t.Fatalf("linked image metadata = %+v", message.Images[0])
	}
	if message.Images[1].Filename != "tool.jpg" || message.Images[1].ContentType != ticket.ImageTypeJPEG ||
		message.Images[1].Size != int64(len(toolJPEG)) {
		t.Fatalf("tool image metadata = %+v", message.Images[1])
	}
	for _, image := range message.Images {
		if !strings.HasPrefix(image.Url, "/ticket/agent-chats/image?") {
			t.Fatalf("image url = %q, want relative image endpoint", image.Url)
		}
	}

	checkImage := func(t *testing.T, imageURL string, wantBody []byte, wantFilename, wantType string) {
		t.Helper()
		rec := serve(t, engine, http.MethodGet, imageURL, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d body = %q, want 200", imageURL, rec.Code, rec.Body.String())
		}
		if rec.Body.String() != string(wantBody) {
			t.Fatalf("GET %s body = %q, want %q", imageURL, rec.Body.String(), string(wantBody))
		}
		if got := rec.Header().Get("Content-Type"); got != wantType {
			t.Fatalf("Content-Type = %q, want %q", got, wantType)
		}
		if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(len(wantBody)) {
			t.Fatalf("Content-Length = %q, want %d", got, len(wantBody))
		}
		mediaType, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
		if err != nil || mediaType != "inline" || params["filename"] != wantFilename {
			t.Fatalf("Content-Disposition = %q, want inline filename %q", rec.Header().Get("Content-Disposition"), wantFilename)
		}
	}
	checkImage(t, message.Images[0].Url, linkedPNG, "linked.png", ticket.ImageTypePNG)
	checkImage(t, message.Images[1].Url, toolJPEG, "tool.jpg", ticket.ImageTypeJPEG)

	older := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_response&cursor=older_page", ""))
	if older.Error {
		t.Fatalf("older messages: %+v", older)
	}
	if len(older.Data.Messages) != 1 || len(older.Data.Messages[0].Images) != 2 {
		t.Fatalf("older messages = %+v, want one assistant message with two images", older.Data.Messages)
	}
	for _, image := range older.Data.Messages[0].Images {
		olderURL, err := url.Parse(image.Url)
		if err != nil {
			t.Fatalf("parse older image url: %v", err)
		}
		if got := olderURL.Query().Get("cursor"); got != "older_page" {
			t.Fatalf("older image cursor = %q, want older_page", got)
		}
	}
	checkImage(t, older.Data.Messages[0].Images[0].Url, linkedPNG, "linked.png", ticket.ImageTypePNG)
	checkImage(t, older.Data.Messages[0].Images[1].Url, olderToolWebP, "old-tool.webp", ticket.ImageTypeWebP)

	resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/image?sessionId=ses_web_response&messageId=msg_assistant&index=2", ""))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentChatImageNotFound {
		t.Fatalf("out of range assistant image = %+v, want %s", resp, spawn.ErrCodeAgentChatImageNotFound)
	}
}
