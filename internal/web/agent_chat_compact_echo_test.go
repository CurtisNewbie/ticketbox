// Seam: web HTTP handlers — POST /ticket/agent-chats/messages, GET /ticket/agent-chats/messages
// and POST /ticket/agent-chats/remove through the miso gin router with a temporary SQLite database
// and fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/gin-gonic/gin"
)

func jsonInt(value int64) string {
	return strconv.FormatInt(value, 10)
}

func postAgentChatMessage(t *testing.T, engine *gin.Engine, sessionId, text string, imageIds []string) miso.GnResp[agentChatSendData] {
	t.Helper()
	payload := map[string]any{"sessionId": sessionId, "text": text}
	if imageIds != nil {
		payload["imageIds"] = imageIds
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal send body: %v", err)
	}
	return decodeResp[agentChatSendData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", string(body)))
}

func getAgentChatHistory(t *testing.T, engine *gin.Engine, sessionId, cursor string) agentChatMessagesData {
	t.Helper()
	path := "/ticket/agent-chats/messages?sessionId=" + url.QueryEscape(sessionId)
	if cursor != "" {
		path += "&cursor=" + url.QueryEscape(cursor)
	}
	resp := decodeResp[agentChatMessagesData](t, serve(t, engine, http.MethodGet, path, ""))
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/messages: %+v", resp)
	}
	return resp.Data
}

func TestAgentChatCompactCommandEchoStoresOnlyAcceptedTextOnlyCompact(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_send"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_anchor","time":{"created":1000},"type":"user","text":"Before"}],"cursor":{"previous":"","next":""}}`,
		}
	})

	before := time.Now().UnixMilli()
	sent := postAgentChatMessage(t, engine, sessionId, "  /compact  ", nil)
	after := time.Now().UnixMilli()
	if sent.Error {
		t.Fatalf("POST /ticket/agent-chats/messages /compact: %+v", sent)
	}
	if sent.Data.SessionId != sessionId || sent.Data.MessageId != "msg_web_compacted" {
		t.Fatalf("send result = %+v, want sessionId %s messageId msg_web_compacted", sent.Data, sessionId)
	}

	history := getAgentChatHistory(t, engine, sessionId, "")
	if len(history.Messages) != 2 {
		t.Fatalf("messages = %+v, want anchor then /compact", history.Messages)
	}
	local := history.Messages[1]
	if local.Role != "user" || local.Text != "/compact" {
		t.Fatalf("local message = %+v, want user /compact", local)
	}
	if len(local.ID) != 27 || local.ID == "msg_anchor" || local.ID == "msg_web_compacted" {
		t.Fatalf("local message id = %q, want 27-character local id distinct from opencode ids", local.ID)
	}
	if local.CreatedAt < before || local.CreatedAt > after {
		t.Fatalf("local createdAt = %d, want between %d and %d", local.CreatedAt, before, after)
	}
	again := getAgentChatHistory(t, engine, sessionId, "")
	if len(again.Messages) != 2 || again.Messages[1].ID != local.ID {
		t.Fatalf("reloaded messages = %+v, want stable local id %q", again.Messages, local.ID)
	}

	oc.set(func(f *webFakeOpenCode) { f.compactStatus = http.StatusConflict })
	rejected := postAgentChatMessage(t, engine, sessionId, "/compact", nil)
	if !rejected.Error || rejected.ErrorCode != spawn.ErrCodeAgentSendFailed {
		t.Fatalf("rejected compact = %+v, want %s", rejected, spawn.ErrCodeAgentSendFailed)
	}
	afterRejected := getAgentChatHistory(t, engine, sessionId, "")
	if len(afterRejected.Messages) != 2 {
		t.Fatalf("messages after rejected compact = %+v, want unchanged 2 messages", afterRejected.Messages)
	}

	oc.set(func(f *webFakeOpenCode) { f.compactStatus = 0 })
	review := postAgentChatMessage(t, engine, sessionId, "/review main...dev", nil)
	if review.Error {
		t.Fatalf("POST /review: %+v", review)
	}
	afterReview := getAgentChatHistory(t, engine, sessionId, "")
	if len(afterReview.Messages) != 2 {
		t.Fatalf("messages after /review = %+v, want only accepted /compact echo", afterReview.Messages)
	}

	image := uploadTestImage(t, engine, "compact.png", testPNG())
	withImage := postAgentChatMessage(t, engine, sessionId, "  /compact  ", []string{image.Id})
	if withImage.Error {
		t.Fatalf("POST /compact with image: %+v", withImage)
	}
	if withImage.Data.MessageId != "msg_web_admitted" {
		t.Fatalf("image compact result = %+v, want normal prompt messageId msg_web_admitted", withImage.Data)
	}
	afterImage := getAgentChatHistory(t, engine, sessionId, "")
	if len(afterImage.Messages) != 2 {
		t.Fatalf("messages after image compact = %+v, want no local echo", afterImage.Messages)
	}
}

func TestAgentChatCompactCommandEchoPlacesRepeatedCompactsAfterAnchorBeforeCompactionSummary(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_anchor"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_anchor","time":{"created":1000},"type":"user","text":"Before"}],"cursor":{"previous":"","next":""}}`,
		}
	})

	for i := 0; i < 2; i++ {
		sent := postAgentChatMessage(t, engine, sessionId, " /compact ", nil)
		if sent.Error {
			t.Fatalf("compact send %d: %+v", i+1, sent)
		}
	}

	oc.set(func(f *webFakeOpenCode) {
		f.messagePages[sessionId] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_later","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"Later reply"}]},
					{"id":"msg_compaction","time":{"created":3000},"type":"compaction","status":"completed","summary":"<template>\n# Summary\nKept\n</template>"},
					{"id":"msg_anchor","time":{"created":1000},"type":"user","text":"Before"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
	})

	history := getAgentChatHistory(t, engine, sessionId, "")
	if len(history.Messages) != 5 {
		t.Fatalf("messages = %+v, want anchor, two /compact messages, compaction and later reply", history.Messages)
	}
	wantOrder := []struct {
		id, role, text string
	}{
		{"msg_anchor", "user", "Before"},
		{"", "user", "/compact"},
		{"", "user", "/compact"},
		{"msg_compaction", "compaction", "# Summary\nKept"},
		{"msg_later", "assistant", "Later reply"},
	}
	for i, want := range wantOrder {
		got := history.Messages[i]
		if got.Role != want.role || got.Text != want.text {
			t.Fatalf("messages[%d] = %+v, want role %q text %q", i, got, want.role, want.text)
		}
		if want.id != "" && got.ID != want.id {
			t.Fatalf("messages[%d].id = %q, want %q", i, got.ID, want.id)
		}
	}
	first, second := history.Messages[1], history.Messages[2]
	if len(first.ID) != 27 || len(second.ID) != 27 || first.ID == second.ID {
		t.Fatalf("compact ids = %q/%q, want distinct 27-character local ids", first.ID, second.ID)
	}
	if first.CreatedAt > second.CreatedAt {
		t.Fatalf("compact createdAt = %d/%d, want send order", first.CreatedAt, second.CreatedAt)
	}

	oc.mu.Lock()
	compacts := append([]webFakeOpenCodeCompactRequest(nil), oc.compactRequests...)
	oc.mu.Unlock()
	if len(compacts) != 2 {
		t.Fatalf("compact requests = %+v, want two", compacts)
	}
	if first.CreatedAt > compacts[0].ReceivedAt || second.CreatedAt > compacts[1].ReceivedAt {
		t.Fatalf("compact createdAt = %d/%d, want captured before compact request %d/%d",
			first.CreatedAt, second.CreatedAt, compacts[0].ReceivedAt, compacts[1].ReceivedAt)
	}
}

func TestAgentChatCompactCommandEchoFallsBackToCreationTimeForEmptyOrMissingAnchor(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)

	t.Run("empty session", func(t *testing.T) {
		const sessionId = "ses_web_compact_empty"
		seedWebAgentChat(t, sessionId)
		oc.set(func(f *webFakeOpenCode) {
			f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: sessionId, Directory: "/dir-agent-chat"})
			f.messagePages[sessionId] = map[string]string{
				"": `{"data":[],"cursor":{"previous":"","next":""}}`,
			}
		})
		if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
			t.Fatalf("send compact in empty session: %+v", sent)
		}
		afterSend := time.Now().UnixMilli()
		oc.set(func(f *webFakeOpenCode) {
			f.messagePages[sessionId] = map[string]string{
				"": `{
					"data": [
						{"id":"msg_late_reply","time":{"created":` + jsonInt(afterSend+2000) + `},"type":"assistant","content":[{"type":"text","text":"Later reply"}]},
						{"id":"msg_after_compact","time":{"created":` + jsonInt(afterSend+1000) + `},"type":"user","text":"After compact"}
					],
					"cursor": {"previous":"","next":""}
				}`,
			}
		})
		history := getAgentChatHistory(t, engine, sessionId, "")
		if len(history.Messages) != 3 {
			t.Fatalf("messages = %+v, want /compact before later messages", history.Messages)
		}
		if history.Messages[0].Role != "user" || history.Messages[0].Text != "/compact" ||
			history.Messages[1].ID != "msg_after_compact" || history.Messages[2].ID != "msg_late_reply" {
			t.Fatalf("messages = %+v, want /compact then later messages", history.Messages)
		}
	})

	t.Run("anchor no longer exists upstream", func(t *testing.T) {
		const sessionId = "ses_web_compact_missing_anchor"
		seedWebAgentChat(t, sessionId)
		oc.set(func(f *webFakeOpenCode) {
			f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: sessionId, Directory: "/dir-agent-chat"})
			f.messagePages[sessionId] = map[string]string{
				"": `{"data":[{"id":"msg_gone","time":{"created":1000},"type":"user","text":"Removed"}],"cursor":{"previous":"","next":""}}`,
			}
		})
		beforeSend := time.Now().UnixMilli()
		if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
			t.Fatalf("send compact with missing anchor: %+v", sent)
		}
		afterSend := time.Now().UnixMilli()
		oc.set(func(f *webFakeOpenCode) {
			f.messagePages[sessionId] = map[string]string{
				"": `{
					"data": [
						{"id":"msg_new","time":{"created":` + jsonInt(afterSend+5000) + `},"type":"assistant","content":[{"type":"text","text":"New"}]},
						{"id":"msg_old","time":{"created":` + jsonInt(beforeSend-5000) + `},"type":"user","text":"Old"}
					],
					"cursor": {"previous":"","next":""}
				}`,
			}
		})
		history := getAgentChatHistory(t, engine, sessionId, "")
		if len(history.Messages) != 3 {
			t.Fatalf("messages = %+v, want /compact placed by created time", history.Messages)
		}
		if history.Messages[0].ID != "msg_old" || history.Messages[1].Text != "/compact" || history.Messages[2].ID != "msg_new" {
			t.Fatalf("messages = %+v, want old, /compact, new", history.Messages)
		}
	})

	t.Run("anchor read fails", func(t *testing.T) {
		const sessionId = "ses_web_compact_read_fail"
		seedWebAgentChat(t, sessionId)
		oc.set(func(f *webFakeOpenCode) {
			f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: sessionId, Directory: "/dir-agent-chat"})
			delete(f.messagePages, sessionId)
		})
		if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
			t.Fatalf("send compact despite anchor read failure: %+v", sent)
		}
		afterSend := time.Now().UnixMilli()
		oc.set(func(f *webFakeOpenCode) {
			f.messagePages[sessionId] = map[string]string{
				"": `{
					"data": [
						{"id":"msg_later","time":{"created":` + jsonInt(afterSend+1000) + `},"type":"assistant","content":[{"type":"text","text":"Later"}]}
					],
					"cursor": {"previous":"","next":""}
				}`,
			}
		})
		history := getAgentChatHistory(t, engine, sessionId, "")
		if len(history.Messages) != 2 || history.Messages[0].Text != "/compact" || history.Messages[1].ID != "msg_later" {
			t.Fatalf("messages = %+v, want /compact before later message after anchor read failure", history.Messages)
		}
	})
}

func TestAgentChatCompactCommandEchoPagedHistoryShowsEachOnceInPosition(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_paged"
	seedWebAgentChat(t, sessionId)
	base := time.Now().UnixMilli()

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_old2","time":{"created":` + jsonInt(base-10000) + `},"type":"assistant","content":[{"type":"text","text":"Old answer"}]}],"cursor":{"previous":"","next":"older"}}`,
		}
	})
	if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
		t.Fatalf("first compact send: %+v", sent)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_hidden","time":{"created":` + jsonInt(base+15000) + `},"type":"assistant","content":[{"type":"reasoning","text":"hidden reasoning"}]}],"cursor":{"previous":"","next":"older"}}`,
		}
	})
	if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
		t.Fatalf("second compact send: %+v", sent)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.messagePages[sessionId] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_new2","time":{"created":` + jsonInt(base+20000) + `},"type":"assistant","content":[{"type":"text","text":"Later reply"}]},
					{"id":"msg_hidden","time":{"created":` + jsonInt(base+15000) + `},"type":"assistant","content":[{"type":"reasoning","text":"hidden reasoning"}]},
					{"id":"msg_new1","time":{"created":` + jsonInt(base+10000) + `},"type":"user","text":"New prompt"}
				],
				"cursor": {"previous":"","next":"older"}
			}`,
			"older": `{
				"data": [
					{"id":"msg_old2","time":{"created":` + jsonInt(base-10000) + `},"type":"assistant","content":[{"type":"text","text":"Old answer"}]},
					{"id":"msg_old1","time":{"created":` + jsonInt(base-20000) + `},"type":"user","text":"Old prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.messages[sessionId] = map[string]string{
			"msg_hidden": `{"id":"msg_hidden","time":{"created":` + jsonInt(base+15000) + `},"type":"assistant","content":[{"type":"reasoning","text":"hidden reasoning"}]}`,
			"msg_old2":   `{"id":"msg_old2","time":{"created":` + jsonInt(base-10000) + `},"type":"assistant","content":[{"type":"text","text":"Old answer"}]}`,
		}
	})

	newest := getAgentChatHistory(t, engine, sessionId, "")
	if newest.NextCursor == nil || *newest.NextCursor != "older" {
		t.Fatalf("newest nextCursor = %v, want older", newest.NextCursor)
	}
	if len(newest.Messages) != 3 {
		t.Fatalf("newest messages = %+v, want new prompt, /compact after hidden anchor, later reply", newest.Messages)
	}
	if newest.Messages[0].ID != "msg_new1" || newest.Messages[1].Role != "user" || newest.Messages[1].Text != "/compact" ||
		newest.Messages[2].ID != "msg_new2" {
		t.Fatalf("newest messages = %+v, want msg_new1, /compact, msg_new2", newest.Messages)
	}
	newestLocalID := newest.Messages[1].ID

	older := getAgentChatHistory(t, engine, sessionId, "older")
	if older.NextCursor != nil {
		t.Fatalf("older nextCursor = %v, want nil", older.NextCursor)
	}
	if len(older.Messages) != 3 {
		t.Fatalf("older messages = %+v, want old prompt, old answer, /compact", older.Messages)
	}
	if older.Messages[0].ID != "msg_old1" || older.Messages[1].ID != "msg_old2" ||
		older.Messages[2].Role != "user" || older.Messages[2].Text != "/compact" {
		t.Fatalf("older messages = %+v, want msg_old1, msg_old2, /compact", older.Messages)
	}
	olderLocalID := older.Messages[2].ID
	if len(newestLocalID) != 27 || len(olderLocalID) != 27 || newestLocalID == olderLocalID {
		t.Fatalf("local ids = %q/%q, want distinct 27-character ids", newestLocalID, olderLocalID)
	}
}

func TestRemoveAgentChatRemovesCompactCommandEcho(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_remove"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_anchor","time":{"created":1000},"type":"user","text":"Before"}],"cursor":{"previous":"","next":""}}`,
		}
	})
	if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
		t.Fatalf("compact send: %+v", sent)
	}
	before := getAgentChatHistory(t, engine, sessionId, "")
	if len(before.Messages) != 2 || before.Messages[1].Text != "/compact" {
		t.Fatalf("messages before remove = %+v, want anchor and /compact", before.Messages)
	}
	localID := before.Messages[1].ID

	removed := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		`{"sessionId":"`+sessionId+`"}`))
	if removed.Error || removed.Data.SessionId != sessionId {
		t.Fatalf("remove Agent Chat = %+v, want success sessionId", removed)
	}

	seedWebAgentChat(t, sessionId)
	after := getAgentChatHistory(t, engine, sessionId, "")
	if len(after.Messages) != 1 || after.Messages[0].ID != "msg_anchor" {
		t.Fatalf("messages after remove = %+v, want only opencode message without removed /compact", after.Messages)
	}
	for _, message := range after.Messages {
		if message.ID == localID || message.Text == "/compact" {
			t.Fatalf("messages after remove = %+v, removed /compact %s must not appear", after.Messages, localID)
		}
	}
}

func TestAgentChatCompactCommandEchoStoreFailureStillReturnsAcceptedSend(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_store_fail"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_anchor","time":{"created":1000},"type":"user","text":"Before"}],"cursor":{"previous":"","next":""}}`,
		}
	})
	if err := db.Exec(`CREATE TRIGGER fail_agent_chat_command_insert BEFORE INSERT ON agent_chat_command_message BEGIN SELECT RAISE(ABORT, 'fail insert'); END`).Error; err != nil {
		t.Fatalf("create insert trigger: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Exec(`DROP TRIGGER IF EXISTS fail_agent_chat_command_insert`).Error
	})

	sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil)
	if sent.Error {
		t.Fatalf("POST /ticket/agent-chats/messages /compact with local store failure: %+v", sent)
	}
	if sent.Data.SessionId != sessionId || sent.Data.MessageId != "msg_web_compacted" {
		t.Fatalf("send result = %+v, want accepted sessionId %s messageId msg_web_compacted", sent.Data, sessionId)
	}
	oc.mu.Lock()
	compacts := len(oc.compactRequests)
	oc.mu.Unlock()
	if compacts != 1 {
		t.Fatalf("compact requests = %d, want 1 accepted upstream request", compacts)
	}
	history := getAgentChatHistory(t, engine, sessionId, "")
	if len(history.Messages) != 1 || history.Messages[0].ID != "msg_anchor" {
		t.Fatalf("messages with failed local store = %+v, want only opencode message", history.Messages)
	}
}

func TestAgentChatCompactCommandEchoMissingAnchorInPageGapAppearsOnceOnOlderPage(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_gap"
	seedWebAgentChat(t, sessionId)
	base := time.Now().UnixMilli()

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_gone","time":{"created":` + jsonInt(base-30000) + `},"type":"user","text":"Removed"}],"cursor":{"previous":"","next":"older"}}`,
		}
	})
	if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
		t.Fatalf("compact send: %+v", sent)
	}
	afterSend := time.Now().UnixMilli()
	oc.set(func(f *webFakeOpenCode) {
		f.messagePages[sessionId] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_new2","time":{"created":` + jsonInt(afterSend+20000) + `},"type":"assistant","content":[{"type":"text","text":"Newest reply"}]},
					{"id":"msg_new1","time":{"created":` + jsonInt(afterSend+10000) + `},"type":"user","text":"Newest prompt"}
				],
				"cursor": {"previous":"","next":"older"}
			}`,
			"older": `{
				"data": [
					{"id":"msg_old2","time":{"created":` + jsonInt(base-50000) + `},"type":"assistant","content":[{"type":"text","text":"Older reply"}]},
					{"id":"msg_old1","time":{"created":` + jsonInt(base-60000) + `},"type":"user","text":"Older prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
	})

	newest := getAgentChatHistory(t, engine, sessionId, "")
	if len(newest.Messages) != 2 || newest.Messages[0].ID != "msg_new1" || newest.Messages[1].ID != "msg_new2" {
		t.Fatalf("newest messages = %+v, want newest page opencode messages without /compact", newest.Messages)
	}
	if newest.NextCursor == nil || *newest.NextCursor != "older" {
		t.Fatalf("newest nextCursor = %v, want older", newest.NextCursor)
	}

	older := getAgentChatHistory(t, engine, sessionId, "older")
	if older.NextCursor != nil {
		t.Fatalf("older nextCursor = %v, want nil", older.NextCursor)
	}
	if len(older.Messages) != 3 {
		t.Fatalf("older messages = %+v, want older prompt, older reply, /compact at end", older.Messages)
	}
	if older.Messages[0].ID != "msg_old1" || older.Messages[1].ID != "msg_old2" ||
		older.Messages[2].Role != "user" || older.Messages[2].Text != "/compact" || len(older.Messages[2].ID) != 27 {
		t.Fatalf("older messages = %+v, want msg_old1, msg_old2, /compact", older.Messages)
	}
}

func TestAgentChatCompactCommandEchoAnchoredRecordNotDuplicatedOnNewestPage(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_anchor_dup"
	seedWebAgentChat(t, sessionId)
	base := time.Now().UnixMilli()

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_old_anchor","time":{"created":` + jsonInt(base-20000) + `},"type":"assistant","content":[{"type":"text","text":"Anchor answer"}]}],"cursor":{"previous":"","next":"older"}}`,
		}
	})
	if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
		t.Fatalf("compact send: %+v", sent)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.messagePages[sessionId] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_conc_new","time":{"created":` + jsonInt(base+10000) + `},"type":"assistant","content":[{"type":"text","text":"Concurrent reply"}]},
					{"id":"msg_conc_old","time":{"created":` + jsonInt(base-10000) + `},"type":"user","text":"Concurrent prompt"}
				],
				"cursor": {"previous":"","next":"older"}
			}`,
			"older": `{
				"data": [
					{"id":"msg_old_anchor","time":{"created":` + jsonInt(base-20000) + `},"type":"assistant","content":[{"type":"text","text":"Anchor answer"}]},
					{"id":"msg_old_first","time":{"created":` + jsonInt(base-40000) + `},"type":"user","text":"First prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
		f.messages[sessionId] = map[string]string{
			"msg_old_anchor": `{"id":"msg_old_anchor","time":{"created":` + jsonInt(base-20000) + `},"type":"assistant","content":[{"type":"text","text":"Anchor answer"}]}`,
		}
	})

	newest := getAgentChatHistory(t, engine, sessionId, "")
	if len(newest.Messages) != 2 || newest.Messages[0].ID != "msg_conc_old" || newest.Messages[1].ID != "msg_conc_new" {
		t.Fatalf("newest messages = %+v, want concurrent opencode messages without anchored /compact", newest.Messages)
	}
	older := getAgentChatHistory(t, engine, sessionId, "older")
	if len(older.Messages) != 3 {
		t.Fatalf("older messages = %+v, want first prompt, anchor answer, /compact after anchor", older.Messages)
	}
	if older.Messages[0].ID != "msg_old_first" || older.Messages[1].ID != "msg_old_anchor" ||
		older.Messages[2].Role != "user" || older.Messages[2].Text != "/compact" || len(older.Messages[2].ID) != 27 {
		t.Fatalf("older messages = %+v, want msg_old_first, msg_old_anchor, /compact", older.Messages)
	}
}

func TestAgentChatCompactCommandEchoEmptyAnchorAcrossPagesAppearsBeforeLaterMessages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_compact_empty_paged"
	seedWebAgentChat(t, sessionId)
	base := time.Now().UnixMilli()

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})
	if sent := postAgentChatMessage(t, engine, sessionId, "/compact", nil); sent.Error {
		t.Fatalf("compact send in empty session: %+v", sent)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.messagePages[sessionId] = map[string]string{
			"": `{
				"data": [
					{"id":"msg_new2","time":{"created":` + jsonInt(base+300000) + `},"type":"assistant","content":[{"type":"text","text":"Newest reply"}]},
					{"id":"msg_new1","time":{"created":` + jsonInt(base+200000) + `},"type":"user","text":"Newest prompt"}
				],
				"cursor": {"previous":"","next":"older"}
			}`,
			"older": `{
				"data": [
					{"id":"msg_old2","time":{"created":` + jsonInt(base+200000) + `},"type":"assistant","content":[{"type":"text","text":"Older reply"}]},
					{"id":"msg_old1","time":{"created":` + jsonInt(base+100000) + `},"type":"user","text":"Older prompt"}
				],
				"cursor": {"previous":"","next":""}
			}`,
		}
	})

	newest := getAgentChatHistory(t, engine, sessionId, "")
	if len(newest.Messages) != 2 || newest.Messages[0].ID != "msg_new1" || newest.Messages[1].ID != "msg_new2" {
		t.Fatalf("newest messages = %+v, want newest page messages without /compact", newest.Messages)
	}
	older := getAgentChatHistory(t, engine, sessionId, "older")
	if len(older.Messages) != 3 || older.Messages[0].Text != "/compact" ||
		older.Messages[1].ID != "msg_old1" || older.Messages[2].ID != "msg_old2" {
		t.Fatalf("older messages = %+v, want /compact before all later messages", older.Messages)
	}
}

func TestAgentChatMessagesEndpointCommandOnNewestPageSkipsOlderPages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_command_newest"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"":        `{"data":[{"id":"msg_latest","time":{"created":5000},"type":"assistant","content":[{"type":"text","text":"Latest"}]}],"cursor":{"previous":"","next":"older-1"}}`,
			"older-1": `{"data":[{"id":"msg_older1","time":{"created":3000},"type":"user","text":"Older one"}],"cursor":{"previous":"","next":"older-2"}}`,
			"older-2": `{"data":[{"id":"msg_older2","time":{"created":1000},"type":"user","text":"Older two"}],"cursor":{"previous":"","next":""}}`,
		}
	})
	command, err := ticket.AppendAgentChatCommandMessage(miso.EmptyRail(), testDB, ticket.AppendAgentChatCommandMessageParam{
		SessionId:      sessionId,
		Text:           "/compact",
		AfterMessageId: "msg_latest",
		CreatedAt:      atom.WrapTime(time.UnixMilli(4000)),
	})
	if err != nil {
		t.Fatalf("AppendAgentChatCommandMessage: %v", err)
	}

	history := getAgentChatHistory(t, engine, sessionId, "")
	if len(history.Messages) != 2 || history.Messages[0].ID != "msg_latest" ||
		history.Messages[1].ID != command.RecordId || history.Messages[1].Text != "/compact" {
		t.Fatalf("messages = %+v, want msg_latest then anchored /compact %s", history.Messages, command.RecordId)
	}
	oc.mu.Lock()
	requests := append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	lookups := append([]webFakeOpenCodeMessageGetRequest(nil), oc.messageGetRequests...)
	oc.mu.Unlock()
	if len(requests) != 1 || requests[0].SessionId != sessionId || requests[0].Cursor != "" || !requests[0].AuthOK {
		t.Fatalf("message page requests = %+v, want only authenticated newest page", requests)
	}
	if len(lookups) != 0 {
		t.Fatalf("single message requests = %+v, want none for anchor on requested page", lookups)
	}
}

func TestAgentChatMessagesEndpointCommandAnchorOnAnotherPageUsesSingleLookup(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_command_other_page"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.messagePages[sessionId] = map[string]string{
			"":      `{"data":[{"id":"msg_new","time":{"created":5000},"type":"assistant","content":[{"type":"text","text":"New"}]}],"cursor":{"previous":"","next":"older"}}`,
			"older": `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"","next":""}}`,
		}
		f.messages[sessionId] = map[string]string{
			"msg_old": `{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}`,
		}
	})
	command, err := ticket.AppendAgentChatCommandMessage(miso.EmptyRail(), testDB, ticket.AppendAgentChatCommandMessageParam{
		SessionId:      sessionId,
		Text:           "/compact",
		AfterMessageId: "msg_old",
		CreatedAt:      atom.WrapTime(time.UnixMilli(6000)),
	})
	if err != nil {
		t.Fatalf("AppendAgentChatCommandMessage: %v", err)
	}

	newest := getAgentChatHistory(t, engine, sessionId, "")
	if len(newest.Messages) != 1 || newest.Messages[0].ID != "msg_new" {
		t.Fatalf("newest messages = %+v, want only msg_new without anchored command from another page", newest.Messages)
	}
	oc.mu.Lock()
	requests := append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	lookups := append([]webFakeOpenCodeMessageGetRequest(nil), oc.messageGetRequests...)
	oc.mu.Unlock()
	if len(requests) != 1 || requests[0].Cursor != "" {
		t.Fatalf("newest page requests = %+v, want only newest page", requests)
	}
	if len(lookups) != 1 || lookups[0].SessionId != sessionId || lookups[0].MessageId != "msg_old" ||
		!lookups[0].AuthOK || lookups[0].Username != "opencode" || lookups[0].Password != oc.password {
		t.Fatalf("single message requests = %+v, want one authenticated msg_old lookup", lookups)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.messageRequests = nil
		f.messageGetRequests = nil
	})
	older := getAgentChatHistory(t, engine, sessionId, "older")
	if len(older.Messages) != 2 || older.Messages[0].ID != "msg_old" ||
		older.Messages[1].ID != command.RecordId || older.Messages[1].Text != "/compact" {
		t.Fatalf("older messages = %+v, want msg_old then anchored /compact %s", older.Messages, command.RecordId)
	}
	oc.mu.Lock()
	requests = append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	lookups = append([]webFakeOpenCodeMessageGetRequest(nil), oc.messageGetRequests...)
	oc.mu.Unlock()
	if len(requests) != 1 || requests[0].Cursor != "older" {
		t.Fatalf("older page requests = %+v, want only requested older page without previous boundary read", requests)
	}
	if len(lookups) != 0 {
		t.Fatalf("older single message requests = %+v, want none for anchor on requested page", lookups)
	}
}
