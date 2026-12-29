// Seam: web HTTP handlers — /ticket/artifact upload sessionId attaches to an Agent Chat and
// notifies refresh, /ticket/agent-chats/messages returns chat artifacts newest first, and
// /ticket/agent-chats/artifacts/remove removes one chat prototype through the miso gin router with
// a temporary SQLite database and fake opencode service.
package web

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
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

type removeAgentChatArtifactData struct {
	SessionId  string `json:"sessionId"`
	ArtifactId string `json:"artifactId"`
}

func TestRemoveAgentChatArtifactEndpointRemovesPrototypeNotifiesRefreshAndUpdatesMessages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_remove")
	seedWebAgentChat(t, "ses_web_other")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_web_remove", Directory: "/dir-agent-chat"},
			{ID: "ses_web_other", Directory: "/dir-agent-chat"},
		}
		empty := `{"data":[],"cursor":{"previous":"","next":""}}`
		f.messagePages["ses_web_remove"] = map[string]string{"": empty}
		f.messagePages["ses_web_other"] = map[string]string{"": empty}
	})

	upload := func(filename, sessionId string) ticket.TicketArtifact {
		t.Helper()
		rec := uploadArtifactMultipart(t, engine, []multipartPart{{field: "file", filename: filename, data: testArtifactHTML(filename)}}, map[string]string{"sessionId": sessionId})
		resp := decodeResp[ticket.TicketArtifact](t, rec)
		if resp.Error {
			t.Fatalf("upload %s: %+v", filename, resp)
		}
		return resp.Data
	}
	chatOnly := upload("chat-only.html", "ses_web_remove")
	shared := upload("shared.html", "ses_web_remove")
	sibling := upload("sibling.html", "ses_web_remove")
	other := upload("other.html", "ses_web_other")

	createResp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create",
		fmt.Sprintf(`{"title":"owner","home":"h","description":"d","status":"ready","artifactIds":[%q]}`, shared.RecordId)))
	if createResp.Error {
		t.Fatalf("create ticket: %+v", createResp)
	}

	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)

	postRemove := func(sessionId, artifactId string) miso.GnResp[removeAgentChatArtifactData] {
		t.Helper()
		before := oc.requestCount()
		raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/artifacts/remove",
			fmt.Sprintf(`{"sessionId":%q,"artifactId":%q}`, sessionId, artifactId))
		if after := oc.requestCount(); after != before {
			t.Fatalf("opencode requests after remove = %d, want unchanged %d", after, before)
		}
		return decodeResp[removeAgentChatArtifactData](t, raw)
	}

	if resp := postRemove("  ", chatOnly.RecordId); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank session remove = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := postRemove("ses_web_remove", "  "); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank artifact remove = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := postRemove("ses_missing", chatOnly.RecordId); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat remove = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
	if resp := postRemove("ses_web_remove", "art_missing"); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketArtifactNotFound {
		t.Fatalf("unknown artifact remove = %+v, want %s", resp, ticket.ErrCodeTicketArtifactNotFound)
	}
	if resp := postRemove("ses_web_remove", other.RecordId); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("other chat artifact remove = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}

	chatOnlyResp := postRemove("  ses_web_remove  ", "  "+chatOnly.RecordId+"  ")
	if chatOnlyResp.Error || chatOnlyResp.Data.SessionId != "ses_web_remove" || chatOnlyResp.Data.ArtifactId != chatOnly.RecordId {
		t.Fatalf("remove chat-only = %+v, want trimmed success fields", chatOnlyResp)
	}
	event, data := nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat || !strings.Contains(data, `"sessionId":"ses_web_remove"`) || !strings.Contains(data, `"type":"refresh"`) {
		t.Fatalf("remove refresh event = %q %s, want agent-chat refresh for ses_web_remove", event, data)
	}
	missing := decodeResp[ticket.TicketArtifact](t, serve(t, engine, http.MethodGet, "/ticket/artifact?id="+chatOnly.RecordId, ""))
	if !missing.Error || missing.ErrorCode != ticket.ErrCodeTicketArtifactNotFound {
		t.Fatalf("deleted chat-only artifact download = %+v, want %s", missing, ticket.ErrCodeTicketArtifactNotFound)
	}
	messages := decodeResp[agentChatMessagesArtifactsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_remove", ""))
	if messages.Error {
		t.Fatalf("GET messages after chat-only removal: %+v", messages)
	}
	if len(messages.Data.Artifacts) != 2 {
		t.Fatalf("messages artifacts after chat-only removal = %+v, want shared and sibling", messages.Data.Artifacts)
	}
	for _, artifact := range messages.Data.Artifacts {
		if artifact.RecordId == chatOnly.RecordId {
			t.Fatalf("messages artifacts still include removed chat-only artifact: %+v", messages.Data.Artifacts)
		}
	}
	sharedDownload := serve(t, engine, http.MethodGet, "/ticket/artifact?id="+shared.RecordId, "")
	if sharedDownload.Code != http.StatusOK || !strings.Contains(sharedDownload.Body.String(), "shared.html") {
		t.Fatalf("shared artifact download status=%d body=%q, want kept bytes", sharedDownload.Code, sharedDownload.Body.String())
	}

	sharedResp := postRemove("ses_web_remove", shared.RecordId)
	if sharedResp.Error || sharedResp.Data.ArtifactId != shared.RecordId {
		t.Fatalf("remove shared = %+v, want success", sharedResp)
	}
	event, data = nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat || !strings.Contains(data, `"sessionId":"ses_web_remove"`) || !strings.Contains(data, `"type":"refresh"`) {
		t.Fatalf("shared remove refresh event = %q %s, want agent-chat refresh for ses_web_remove", event, data)
	}
	messages = decodeResp[agentChatMessagesArtifactsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_remove", ""))
	if messages.Error || len(messages.Data.Artifacts) != 1 || messages.Data.Artifacts[0].RecordId != sibling.RecordId {
		t.Fatalf("messages artifacts after shared removal = %+v, want only sibling", messages)
	}
	ticketResp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodGet, "/ticket/get?id="+createResp.Data.RecordId, ""))
	if ticketResp.Error || len(ticketResp.Data.Artifacts) != 1 || ticketResp.Data.Artifacts[0].RecordId != shared.RecordId {
		t.Fatalf("ticket after shared removal = %+v, want shared artifact kept", ticketResp)
	}
	sharedDownload = serve(t, engine, http.MethodGet, "/ticket/artifact?id="+shared.RecordId, "")
	if sharedDownload.Code != http.StatusOK || !strings.Contains(sharedDownload.Body.String(), "shared.html") {
		t.Fatalf("shared artifact download after detach status=%d body=%q, want kept bytes", sharedDownload.Code, sharedDownload.Body.String())
	}

	siblingResp := postRemove("ses_web_remove", sibling.RecordId)
	if siblingResp.Error || siblingResp.Data.ArtifactId != sibling.RecordId {
		t.Fatalf("remove sibling = %+v, want success", siblingResp)
	}
	event, data = nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat || !strings.Contains(data, `"sessionId":"ses_web_remove"`) || !strings.Contains(data, `"type":"refresh"`) {
		t.Fatalf("sibling remove refresh event = %q %s, want agent-chat refresh", event, data)
	}
	emptyRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_web_remove", "")
	emptyMessages := decodeResp[agentChatMessagesArtifactsData](t, emptyRaw)
	if emptyMessages.Error || emptyMessages.Data.Artifacts == nil || len(emptyMessages.Data.Artifacts) != 0 {
		t.Fatalf("messages artifacts after all removals = %+v, want non-nil empty array", emptyMessages)
	}
	if !strings.Contains(emptyRaw.Body.String(), `"artifacts":[]`) {
		t.Fatalf("messages body after all removals = %s, want artifacts empty array", emptyRaw.Body.String())
	}
}
