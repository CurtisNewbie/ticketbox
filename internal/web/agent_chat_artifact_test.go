// Seam: web HTTP handlers — /ticket/artifact upload sessionId attaches to an Agent Chat and
// notifies refresh, and /ticket/agent-chats/messages returns chat artifacts newest first through
// the miso gin router with a temporary SQLite database and fake opencode service.
package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/util/atom"
)

type agentChatMessagesArtifactsData struct {
	SessionId string                  `json:"sessionId"`
	Artifacts []ticket.TicketArtifact `json:"artifacts"`
	Messages  []struct {
		ID     string               `json:"id"`
		Role   string               `json:"role"`
		Text   string               `json:"text"`
		Images []agentChatImageData `json:"images"`
	} `json:"messages"`
}

func TestUploadArtifactWithSessionIdAttachesToAgentChatNotifiesRefreshAndMessagesReturnsArtifacts(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_artifacts")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_artifacts", Directory: "/dir-agent-chat"}}
		f.messagePages["ses_web_artifacts"] = map[string]string{
			"": `{"data":[` +
				`{"id":"msg_2","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"Prototype ready"}]},` +
				`{"id":"msg_1","time":{"created":1000},"type":"user","text":"Build a prototype"}` +
				`],"cursor":{"previous":"","next":""}}`,
		}
	})

	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)

	first := uploadArtifactMultipart(t, engine, []multipartPart{{field: "file", filename: "first.png", data: testPNG()}}, map[string]string{"sessionId": "  ses_web_artifacts  "})
	firstResp := decodeResp[ticket.TicketArtifact](t, first)
	if firstResp.Error {
		t.Fatalf("upload first: %+v", firstResp)
	}
	event, data := nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat || !strings.Contains(data, `"sessionId":"ses_web_artifacts"`) || !strings.Contains(data, `"type":"refresh"`) {
		t.Fatalf("upload refresh event = %q %s, want agent-chat refresh for ses_web_artifacts", event, data)
	}

	second := uploadArtifactMultipart(t, engine, []multipartPart{{field: "file", filename: "second.html", data: testArtifactHTML("SECOND_ARTIFACT_BYTES")}}, map[string]string{"sessionId": "ses_web_artifacts"})
	secondResp := decodeResp[ticket.TicketArtifact](t, second)
	if secondResp.Error {
		t.Fatalf("upload second: %+v", secondResp)
	}
	event, data = nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat || !strings.Contains(data, `"type":"refresh"`) {
		t.Fatalf("second upload refresh event = %q %s, want agent-chat refresh", event, data)
	}

	for id, millis := range map[string]int64{
		firstResp.Data.RecordId:  1000,
		secondResp.Data.RecordId: 2000,
	} {
		if err := testDB.Table(ticket.TableTicketArtifact).Where("record_id = ?", id).
			Update("created_at", atom.WrapTime(time.UnixMilli(millis))).Error; err != nil {
			t.Fatalf("set created_at %s: %v", id, err)
		}
	}

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_artifacts", "")
	resp := decodeResp[agentChatMessagesArtifactsData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/messages: %+v", resp)
	}
	if len(resp.Data.Messages) != 2 || resp.Data.Messages[0].ID != "msg_1" || resp.Data.Messages[1].ID != "msg_2" ||
		resp.Data.Messages[0].Text != "Build a prototype" || resp.Data.Messages[1].Text != "Prototype ready" {
		t.Fatalf("messages = %+v, want existing order and text unchanged", resp.Data.Messages)
	}
	if resp.Data.Artifacts == nil || len(resp.Data.Artifacts) != 2 {
		t.Fatalf("artifacts = %#v, want 2 chat artifacts", resp.Data.Artifacts)
	}
	if resp.Data.Artifacts[0].RecordId != secondResp.Data.RecordId || resp.Data.Artifacts[0].Filename != "second.html" ||
		resp.Data.Artifacts[0].ContentType != ticket.ArtifactContentType {
		t.Fatalf("artifacts[0] = %+v, want newest second.html", resp.Data.Artifacts[0])
	}
	if resp.Data.Artifacts[1].RecordId != firstResp.Data.RecordId || resp.Data.Artifacts[1].Filename != "first.png" ||
		resp.Data.Artifacts[1].ContentType != ticket.ImageTypePNG || resp.Data.Artifacts[1].Size != int64(len(testPNG())) {
		t.Fatalf("artifacts[1] = %+v, want older first.png image", resp.Data.Artifacts[1])
	}
	if strings.Contains(raw.Body.String(), "png-body-bytes") || strings.Contains(raw.Body.String(), "SECOND_ARTIFACT_BYTES") {
		t.Fatalf("messages response leaked artifact bytes: %s", raw.Body.String())
	}

	seedWebAgentChat(t, "ses_web_empty")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: "ses_web_empty", Directory: "/dir-agent-chat"})
		f.messagePages["ses_web_empty"] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})
	emptyRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_empty", "")
	emptyResp := decodeResp[agentChatMessagesArtifactsData](t, emptyRaw)
	if emptyResp.Error {
		t.Fatalf("GET empty messages: %+v", emptyResp)
	}
	if emptyResp.Data.Artifacts == nil || len(emptyResp.Data.Artifacts) != 0 {
		t.Fatalf("empty artifacts = %#v, want non-nil empty array", emptyResp.Data.Artifacts)
	}
	if !strings.Contains(emptyRaw.Body.String(), `"artifacts":[]`) {
		t.Fatalf("empty messages body = %s, want artifacts empty array", emptyRaw.Body.String())
	}
}
