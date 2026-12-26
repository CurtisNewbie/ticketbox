// Seam: web HTTP handlers — POST /ticket/comment Comment Event dispatch through the miso gin
// router with a temporary SQLite database and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

func setWebServerPorts(t *testing.T, configuredPort, actualPort int) {
	t.Helper()
	prevPort := miso.GetPropInt(miso.PropServerPort)
	prevActual := miso.GetPropInt(miso.PropServerActualPort)
	miso.SetProp(miso.PropServerPort, configuredPort)
	miso.SetProp(miso.PropServerActualPort, actualPort)
	t.Cleanup(func() {
		miso.SetProp(miso.PropServerPort, prevPort)
		miso.SetProp(miso.PropServerActualPort, prevActual)
	})
}

func setupCommentEventSpawnedTicket(t *testing.T, engine *gin.Engine) (ticket.Entry, string) {
	t.Helper()
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@7"
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	resp := spawnResult(t, engine, tk.RecordId)
	if resp.Error {
		t.Fatalf("spawn: %+v", resp)
	}
	seedWebAgentChat(t, resp.Data.SessionId)
	return tk, resp.Data.SessionId
}

func waitForWebPromptRequests(t *testing.T, oc *webFakeOpenCode, want int) []webFakeOpenCodePromptRequest {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		oc.mu.Lock()
		reqs := append([]webFakeOpenCodePromptRequest(nil), oc.promptRequests...)
		oc.mu.Unlock()
		if len(reqs) >= want {
			return reqs
		}
		if time.Now().After(deadline) {
			t.Fatalf("prompt requests = %d, want %d before timeout", len(reqs), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func assertWebPromptRequests(t *testing.T, oc *webFakeOpenCode, want int, wait time.Duration) {
	t.Helper()
	time.Sleep(wait)
	oc.mu.Lock()
	count := len(oc.promptRequests)
	oc.mu.Unlock()
	if count != want {
		t.Fatalf("prompt requests = %d, want %d", count, want)
	}
}

func assertNoWebPromptRequests(t *testing.T, oc *webFakeOpenCode, wait time.Duration) {
	t.Helper()
	assertWebPromptRequests(t, oc, 0, wait)
}

func decodeWebPromptPayload(t *testing.T, req webFakeOpenCodePromptRequest) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(req.Body), err)
	}
	return payload
}

func TestCommentEventSendsUserCommentToStoredAgentSpawn(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, sessionId := setupCommentEventSpawnedTicket(t, engine)

	raw := serve(t, engine, http.MethodPost, "/ticket/comment",
		fmt.Sprintf(`{"id":%q,"content":"  please check  ","source":"user"}`, tk.RecordId))
	resp := decodeResp[ticket.Comment](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/comment: %+v", resp)
	}
	if resp.Data.Content != "please check" || resp.Data.Source != ticket.CommentSourceUser ||
		resp.Data.SourceLabel != "User" || resp.Data.Id == "" || resp.Data.Time.IsZero() {
		t.Fatalf("comment response = %+v, want trimmed user comment with id and time", resp.Data)
	}

	got := getComments(t, engine, tk.RecordId)
	if got.Error || len(got.Data.Comments) != 1 || got.Data.Comments[0].Id != resp.Data.Id ||
		got.Data.Comments[0].Content != "please check" {
		t.Fatalf("saved comments = %+v, want the posted comment", got)
	}

	reqs := waitForWebPromptRequests(t, oc, 1)
	if len(reqs) != 1 {
		t.Fatalf("prompt requests = %d, want 1", len(reqs))
	}
	req := reqs[0]
	if req.SessionId != sessionId {
		t.Fatalf("prompt session = %q, want %q", req.SessionId, sessionId)
	}
	payload := decodeWebPromptPayload(t, req)
	wantText := fmt.Sprintf("Event: [User added comment to ticket %s: please check]", tk.RecordId)
	if payload["text"] != wantText {
		t.Fatalf("prompt text = %q, want %q", payload["text"], wantText)
	}
	if payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("prompt delivery/resume = %v/%v, want steer/true", payload["delivery"], payload["resume"])
	}
	id, _ := payload["id"].(string)
	if !strings.HasPrefix(id, "msg_") || len(id) <= len("msg_") {
		t.Fatalf("prompt id = %q, want generated id prefixed msg_", id)
	}
	if len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want id, text, delivery and resume only", payload)
	}
}

func TestCommentEventIncludesImagesInOrderWithLocalUrlAndPort(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, _ := setupCommentEventSpawnedTicket(t, engine)
	setWebServerPorts(t, 7788, 17788)
	first := uploadTestImage(t, engine, "first.png", testPNG())
	second := uploadTestImage(t, engine, "second.jpg", testJPEG())

	resp := postCommentWithImages(t, engine, map[string]any{
		"id":       tk.RecordId,
		"content":  "  look  ",
		"source":   "user",
		"imageIds": []string{second.Id, first.Id},
	})
	if resp.Error {
		t.Fatalf("comment with images: %+v", resp)
	}
	if resp.Data.Content != "look" || resp.Data.Source != ticket.CommentSourceUser || len(resp.Data.Images) != 2 {
		t.Fatalf("comment response = %+v, want trimmed user comment with two images", resp.Data)
	}

	reqs := waitForWebPromptRequests(t, oc, 1)
	payload := decodeWebPromptPayload(t, reqs[0])
	wantText := fmt.Sprintf(
		"Event: [User added comment to ticket %s: look :: images: second.jpg https://127.0.0.1:17788/ticket/image?id=%s, first.png https://127.0.0.1:17788/ticket/image?id=%s]",
		tk.RecordId, second.Id, first.Id)
	if payload["text"] != wantText {
		t.Fatalf("prompt text = %q, want %q", payload["text"], wantText)
	}
	if len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want no attached files", payload)
	}
	firstID, _ := payload["id"].(string)

	setWebServerPorts(t, 19999, 0)
	third := uploadTestImage(t, engine, "third.png", testPNG())
	imageOnly := postCommentWithImages(t, engine, map[string]any{
		"id":       tk.RecordId,
		"content":  "   ",
		"source":   "user",
		"imageIds": []string{third.Id},
	})
	if imageOnly.Error {
		t.Fatalf("image-only comment: %+v", imageOnly)
	}
	if imageOnly.Data.Content != "" || len(imageOnly.Data.Images) != 1 {
		t.Fatalf("image-only comment response = %+v, want empty content with one image", imageOnly.Data)
	}

	reqs = waitForWebPromptRequests(t, oc, 2)
	if len(reqs) != 2 {
		t.Fatalf("prompt requests = %d, want 2", len(reqs))
	}
	secondPayload := decodeWebPromptPayload(t, reqs[1])
	wantImageOnly := fmt.Sprintf(
		"Event: [User added comment to ticket %s:  :: images: third.png https://127.0.0.1:19999/ticket/image?id=%s]",
		tk.RecordId, third.Id)
	if secondPayload["text"] != wantImageOnly {
		t.Fatalf("image-only prompt text = %q, want %q", secondPayload["text"], wantImageOnly)
	}
	secondID, _ := secondPayload["id"].(string)
	if !strings.HasPrefix(firstID, "msg_") || !strings.HasPrefix(secondID, "msg_") || firstID == secondID {
		t.Fatalf("prompt ids = %q, %q, want distinct ids prefixed msg_", firstID, secondID)
	}
}

func TestCommentEventImageUrlFallsBackToDefaultPort(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, _ := setupCommentEventSpawnedTicket(t, engine)
	setWebServerPorts(t, 0, 0)
	img := uploadTestImage(t, engine, "default.png", testPNG())

	resp := postCommentWithImages(t, engine, map[string]any{
		"id":       tk.RecordId,
		"content":  "port check",
		"source":   "user",
		"imageIds": []string{img.Id},
	})
	if resp.Error {
		t.Fatalf("comment with image: %+v", resp)
	}
	reqs := waitForWebPromptRequests(t, oc, 1)
	payload := decodeWebPromptPayload(t, reqs[0])
	wantText := fmt.Sprintf(
		"Event: [User added comment to ticket %s: port check :: images: default.png https://127.0.0.1:7788/ticket/image?id=%s]",
		tk.RecordId, img.Id)
	if payload["text"] != wantText {
		t.Fatalf("prompt text = %q, want %q", payload["text"], wantText)
	}
}

func TestCommentEventSendsToFollowedRemarkSession(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, tk.RecordId, ticket.StatusFollowed, "took it session=ses_comment_remark"); resp.Error {
		t.Fatalf("followed with remark: %+v", resp)
	}
	seedWebAgentChat(t, "ses_comment_remark")

	resp := postCommentWithImages(t, engine, map[string]any{
		"id":      tk.RecordId,
		"content": "remark hi",
		"source":  "user",
	})
	if resp.Error {
		t.Fatalf("comment on followed ticket: %+v", resp)
	}
	reqs := waitForWebPromptRequests(t, oc, 1)
	if reqs[0].SessionId != "ses_comment_remark" {
		t.Fatalf("prompt session = %q, want ses_comment_remark", reqs[0].SessionId)
	}
	payload := decodeWebPromptPayload(t, reqs[0])
	wantText := fmt.Sprintf("Event: [User added comment to ticket %s: remark hi]", tk.RecordId)
	if payload["text"] != wantText {
		t.Fatalf("prompt text = %q, want %q", payload["text"], wantText)
	}
}

func TestCommentEventSkipsTicketWithoutCurrentAttachment(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)

	before := postCommentWithImages(t, engine, map[string]any{
		"id":      tk.RecordId,
		"content": "before attachment",
		"source":  "user",
	})
	if before.Error {
		t.Fatalf("comment before attachment: %+v", before)
	}

	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@7"
	spawnResp := spawnResult(t, engine, tk.RecordId)
	if spawnResp.Error {
		t.Fatalf("spawn: %+v", spawnResp)
	}
	seedWebAgentChat(t, spawnResp.Data.SessionId)

	after := postCommentWithImages(t, engine, map[string]any{
		"id":      tk.RecordId,
		"content": "after attachment",
		"source":  "user",
	})
	if after.Error {
		t.Fatalf("comment after attachment: %+v", after)
	}
	reqs := waitForWebPromptRequests(t, oc, 1)
	payload := decodeWebPromptPayload(t, reqs[0])
	wantText := fmt.Sprintf("Event: [User added comment to ticket %s: after attachment]", tk.RecordId)
	if payload["text"] != wantText {
		t.Fatalf("prompt text = %q, want %q", payload["text"], wantText)
	}
	assertWebPromptRequests(t, oc, 1, 100*time.Millisecond)
}

func TestCommentEventSkipsClearedAttachmentWithRemainingAgentChatLink(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	launcher := newFakeLauncher()
	withSpawnLauncher(t, launcher)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@7"
	first := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	second := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	body := fmt.Sprintf(`{"ticketIds":[%q,%q],"agent":"opencode"}`, first.RecordId, second.RecordId)
	spawnResp := decodeResp[spawn.Result](t, serve(t, engine, http.MethodPost, "/ticket/spawn", body))
	if spawnResp.Error {
		t.Fatalf("batch spawn: %+v", spawnResp)
	}
	seedWebAgentChat(t, spawnResp.Data.SessionId)
	if resp := postStatus(t, engine, first.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, first.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	attachment := decodeResp[TicketAttachmentRes](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+first.RecordId, ""))
	if attachment.Error || attachment.Data.AgentAttachment != nil || attachment.Data.AgentChatSessionId != spawnResp.Data.SessionId {
		t.Fatalf("cleared ticket attachment = %+v, want nil attachment with link to %s", attachment, spawnResp.Data.SessionId)
	}

	comment := postCommentWithImages(t, engine, map[string]any{
		"id":      first.RecordId,
		"content": "link only",
		"source":  "user",
	})
	if comment.Error {
		t.Fatalf("comment on cleared ticket: %+v", comment)
	}
	assertNoWebPromptRequests(t, oc, 250*time.Millisecond)
}

func TestCommentEditAndDeleteDoNotTriggerCommentEvent(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, _ := setupCommentEventSpawnedTicket(t, engine)

	created := postCommentWithImages(t, engine, map[string]any{
		"id":      tk.RecordId,
		"content": "original",
		"source":  "user",
	})
	if created.Error {
		t.Fatalf("create comment: %+v", created)
	}
	waitForWebPromptRequests(t, oc, 1)

	updated := decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment/update",
		fmt.Sprintf(`{"id":%q,"commentId":%q,"content":"edited"}`, tk.RecordId, created.Data.Id)))
	if updated.Error {
		t.Fatalf("update comment: %+v", updated)
	}
	deleted := decodeResp[DeleteCommentRes](t, serve(t, engine, http.MethodPost, "/ticket/comment/delete",
		fmt.Sprintf(`{"id":%q,"commentId":%q}`, tk.RecordId, created.Data.Id)))
	if deleted.Error {
		t.Fatalf("delete comment: %+v", deleted)
	}
	assertWebPromptRequests(t, oc, 1, 250*time.Millisecond)
}

func TestCommentEventDeliveryFailureDoesNotFailCommentOrRetry(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, _ := setupCommentEventSpawnedTicket(t, engine)
	oc.set(func(f *webFakeOpenCode) { f.promptStatus = http.StatusInternalServerError })

	created := postCommentWithImages(t, engine, map[string]any{
		"id":      tk.RecordId,
		"content": "delivery fails",
		"source":  "user",
	})
	if created.Error || created.Data.Content != "delivery fails" {
		t.Fatalf("comment response on delivery failure = %+v, want unchanged success", created)
	}
	got := getComments(t, engine, tk.RecordId)
	if got.Error || len(got.Data.Comments) != 1 || got.Data.Comments[0].Content != "delivery fails" {
		t.Fatalf("saved comments on delivery failure = %+v, want saved comment", got)
	}
	waitForWebPromptRequests(t, oc, 1)
	assertWebPromptRequests(t, oc, 1, 250*time.Millisecond)
}

func TestCommentEventOpenCodeUnavailableStillSavesComment(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, _ := setupCommentEventSpawnedTicket(t, engine)
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}

	created := postCommentWithImages(t, engine, map[string]any{
		"id":      tk.RecordId,
		"content": "no opencode",
		"source":  "user",
	})
	if created.Error || created.Data.Content != "no opencode" {
		t.Fatalf("comment response with no OpenCode = %+v, want unchanged success", created)
	}
	got := getComments(t, engine, tk.RecordId)
	if got.Error || len(got.Data.Comments) != 1 || got.Data.Comments[0].Content != "no opencode" {
		t.Fatalf("saved comments with no OpenCode = %+v, want saved comment", got)
	}
	assertNoWebPromptRequests(t, oc, 250*time.Millisecond)
}

func TestCommentEventSkipsAgentComments(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, _ := setupCommentEventSpawnedTicket(t, engine)

	resp := postComment(t, engine, tk.RecordId, "agent note")
	if resp.Error {
		t.Fatalf("POST /ticket/comment agent: %+v", resp)
	}
	if resp.Data.Source != ticket.CommentSourceAgent {
		t.Fatalf("comment source = %q, want %q", resp.Data.Source, ticket.CommentSourceAgent)
	}
	assertNoWebPromptRequests(t, oc, 250*time.Millisecond)
}

func TestCommentEventResponseDoesNotWaitForOpenCodePrompt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	tk, sessionId := setupCommentEventSpawnedTicket(t, engine)

	gate := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(gate) }) }
	t.Cleanup(release)
	oc.set(func(f *webFakeOpenCode) { f.promptGate = gate })

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		body := fmt.Sprintf(`{"id":%q,"content":"async check","source":"user"}`, tk.RecordId)
		done <- serve(t, engine, http.MethodPost, "/ticket/comment", body)
	}()

	var rec *httptest.ResponseRecorder
	select {
	case rec = <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("comment response did not return while OpenCode prompt was pending")
	}
	resp := decodeResp[ticket.Comment](t, rec)
	if resp.Error {
		t.Fatalf("POST /ticket/comment while prompt pending: %+v", resp)
	}

	release()
	reqs := waitForWebPromptRequests(t, oc, 1)
	if reqs[0].SessionId != sessionId {
		t.Fatalf("prompt session = %q, want %q", reqs[0].SessionId, sessionId)
	}
}
