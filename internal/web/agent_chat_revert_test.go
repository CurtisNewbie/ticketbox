// Seam: web HTTP handlers — Agent Chat Revert commands, revert state and restored prompt through
// the miso gin router with temporary SQLite and fake opencode via HOME's service.json.
package web

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type agentChatRevertData struct {
	MessageId string `json:"messageId"`
	Files     []struct {
		File      string `json:"file"`
		Additions int    `json:"additions"`
		Deletions int    `json:"deletions"`
	} `json:"files"`
}

type agentChatMessagesRevertData struct {
	SessionId string               `json:"sessionId"`
	Revert    *agentChatRevertData `json:"revert"`
	Messages  []struct {
		ID   string `json:"id"`
		Role string `json:"role"`
		Text string `json:"text"`
	} `json:"messages"`
}

type agentChatRestoredData struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
	Restored  *struct {
		Text   string               `json:"text"`
		Images []agentChatImageData `json:"images"`
	} `json:"restored"`
}

func TestAgentChatUndoSendSelectsNewestUserMessageInterruptsCopiesImagesAndRestoresPrompt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_undo"
	seedWebAgentChat(t, sessionId)
	pngB64 := base64.StdEncoding.EncodeToString(testPNG())
	jpegB64 := base64.StdEncoding.EncodeToString(testJPEG())
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-undo"}}
		f.active = []string{sessionId}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[
				{"id":"msg_a3","time":{"created":3000},"type":"assistant","content":[{"type":"text","text":"reply"}]},
				{"id":"msg_u2","time":{"created":2000},"type":"user","text":"latest prompt","files":[
					{"uri":"data:image/png;base64,` + pngB64 + `","name":"one.png"},
					{"uri":"data:image/jpeg;base64,` + jpegB64 + `","name":"two.jpg"}
				]},
				{"id":"msg_u1","time":{"created":1000},"type":"user","text":"older prompt"}
			],"cursor":{"previous":"","next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"  /undo  "}`)
	resp := decodeResp[agentChatRestoredData](t, raw)
	if resp.Error {
		t.Fatalf("POST /undo: %+v", resp)
	}
	if resp.Data.SessionId != sessionId || resp.Data.MessageId != "" {
		t.Fatalf("send result = %+v, want sessionId %s and empty messageId", resp.Data, sessionId)
	}
	if resp.Data.Restored == nil {
		t.Fatalf("response body = %s, want restored object", raw.Body.String())
	}
	if resp.Data.Restored.Text != "latest prompt" {
		t.Fatalf("restored text = %q, want latest prompt", resp.Data.Restored.Text)
	}
	if len(resp.Data.Restored.Images) != 2 {
		t.Fatalf("restored images = %+v, want two images", resp.Data.Restored.Images)
	}
	wantImages := []struct {
		filename    string
		contentType string
		data        []byte
	}{
		{"one.png", ticket.ImageTypePNG, testPNG()},
		{"two.jpg", ticket.ImageTypeJPEG, testJPEG()},
	}
	for i, want := range wantImages {
		got := resp.Data.Restored.Images[i]
		if got.ID == "" || got.Filename != want.filename || got.ContentType != want.contentType || got.Size != int64(len(want.data)) {
			t.Fatalf("restored image %d = %+v, want %s %s %d bytes", i, got, want.filename, want.contentType, len(want.data))
		}
		rec := serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(got.ID), "")
		if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), want.data) {
			t.Fatalf("restored image %d download = status %d bytes %d, want 200 and %d bytes", i, rec.Code, rec.Body.Len(), len(want.data))
		}
	}

	oc.mu.Lock()
	interrupts := append([]webFakeOpenCodeInterruptRequest(nil), oc.interruptRequests...)
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	oc.mu.Unlock()
	if len(interrupts) != 1 {
		t.Fatalf("interrupt requests = %+v, want one", interrupts)
	}
	interrupt := interrupts[0]
	if interrupt.SessionId != sessionId || interrupt.Resume != "true" || interrupt.Path != "/api/session/"+sessionId+"/interrupt" ||
		!interrupt.AuthOK || interrupt.Username != "opencode" || interrupt.Password != oc.password {
		t.Fatalf("interrupt request = %+v, want authenticated resume=true interrupt for %s", interrupt, sessionId)
	}
	if len(reverts) != 1 {
		t.Fatalf("revert requests = %+v, want one stage request", reverts)
	}
	stage := reverts[0]
	if stage.Method != http.MethodPost || stage.Action != "stage" || stage.Path != "/api/session/"+sessionId+"/revert/stage" ||
		!stage.AuthOK || stage.Username != "opencode" || stage.Password != oc.password {
		t.Fatalf("stage request = %+v, want authenticated POST revert/stage", stage)
	}
	var stagePayload map[string]any
	if err := json.Unmarshal(stage.Body, &stagePayload); err != nil {
		t.Fatalf("decode stage body %q: %v", string(stage.Body), err)
	}
	if len(stagePayload) != 1 || stagePayload["messageID"] != "msg_u2" {
		t.Fatalf("stage payload = %#v, want only messageID msg_u2 without files", stagePayload)
	}

	history := getAgentChatHistory(t, engine, sessionId, "")
	if len(history.Messages) != 3 {
		t.Fatalf("messages after undo = %+v, want the three OpenCode messages only", history.Messages)
	}
	for _, message := range history.Messages {
		if message.Text == "/undo" {
			t.Fatalf("messages after undo = %+v, /undo must not be stored", history.Messages)
		}
	}
}

func TestAgentChatUndoStacksBeforeActiveBoundaryAcrossPages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_undo_stack"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-stack",
			Revert:    map[string]any{"messageID": "msg_u3", "files": []map[string]any{}},
		}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[
				{"id":"msg_a3","time":{"created":6000},"type":"assistant","content":[{"type":"text","text":"third reply"}]},
				{"id":"msg_u3","time":{"created":5000},"type":"user","text":"third prompt"}
			],"cursor":{"previous":"","next":"older"}}`,
			"older": `{"data":[
				{"id":"msg_a2","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"second reply"}]},
				{"id":"msg_u2","time":{"created":3000},"type":"user","text":"second prompt"},
				{"id":"msg_a1","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"first reply"}]},
				{"id":"msg_u1","time":{"created":1000},"type":"user","text":"first prompt"}
			],"cursor":{"previous":"","next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/undo"}`)
	resp := decodeResp[agentChatRestoredData](t, raw)
	if resp.Error || resp.Data.Restored == nil {
		t.Fatalf("POST /undo = %+v body=%s, want restored prompt", resp, raw.Body.String())
	}
	if resp.Data.Restored.Text != "second prompt" || len(resp.Data.Restored.Images) != 0 {
		t.Fatalf("restored = %+v, want second prompt with empty images", resp.Data.Restored)
	}
	if !strings.Contains(raw.Body.String(), `"images":[]`) {
		t.Fatalf("response body = %s, want non-null empty images array", raw.Body.String())
	}

	oc.mu.Lock()
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	interrupts := len(oc.interruptRequests)
	oc.mu.Unlock()
	if interrupts != 0 {
		t.Fatalf("interrupt requests = %d, want none for inactive session", interrupts)
	}
	if len(reverts) != 1 || reverts[0].Action != "stage" {
		t.Fatalf("revert requests = %+v, want one stage request", reverts)
	}
	var stagePayload map[string]any
	if err := json.Unmarshal(reverts[0].Body, &stagePayload); err != nil {
		t.Fatalf("decode stage body: %v", err)
	}
	if len(stagePayload) != 1 || stagePayload["messageID"] != "msg_u2" {
		t.Fatalf("stage payload = %#v, want messageID msg_u2 before active boundary", stagePayload)
	}
}

func TestAgentChatUndoAndRedoAreSilentNoOpsWhenNothingToDo(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_revert_noop"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-noop"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[
				{"id":"msg_a1","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":"only reply"}]}
			],"cursor":{"previous":"","next":""}}`,
		}
	})

	undoRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/undo"}`)
	undo := decodeResp[agentChatSendData](t, undoRaw)
	if undo.Error || undo.Data.SessionId != sessionId || undo.Data.MessageId != "" {
		t.Fatalf("no-op /undo = %+v, want sessionId only", undo)
	}
	if strings.Contains(undoRaw.Body.String(), `"restored"`) {
		t.Fatalf("no-op /undo body = %s, restored must be absent", undoRaw.Body.String())
	}

	oc.set(func(f *webFakeOpenCode) { f.messageRequests = nil })
	redoRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/redo"}`)
	redo := decodeResp[agentChatSendData](t, redoRaw)
	if redo.Error || redo.Data.SessionId != sessionId || redo.Data.MessageId != "" {
		t.Fatalf("no-op /redo = %+v, want sessionId only", redo)
	}
	if strings.Contains(redoRaw.Body.String(), `"restored"`) {
		t.Fatalf("no-op /redo body = %s, restored must be absent", redoRaw.Body.String())
	}

	oc.mu.Lock()
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	interrupts := len(oc.interruptRequests)
	messageRequests := len(oc.messageRequests)
	oc.mu.Unlock()
	if len(reverts) != 0 || interrupts != 0 {
		t.Fatalf("revert/interrupt requests = %+v/%d, want none for silent no-ops", reverts, interrupts)
	}
	if messageRequests != 0 {
		t.Fatalf("message requests for no-revert /redo = %d, want none", messageRequests)
	}
	var imageCount int64
	if err := testDB.Table("ticket_image").Count(&imageCount).Error; err != nil {
		t.Fatalf("count images: %v", err)
	}
	if imageCount != 0 {
		t.Fatalf("Ticket Image rows = %d, want none for silent no-ops", imageCount)
	}

	history := getAgentChatHistory(t, engine, sessionId, "")
	if len(history.Messages) != 1 || history.Messages[0].ID != "msg_a1" {
		t.Fatalf("messages after no-ops = %+v, want unchanged history", history.Messages)
	}
}

func TestAgentChatRedoMovesBoundaryForwardOrClearsWhenNoLaterUserMessage(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_redo"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-redo",
			Revert:    map[string]any{"messageID": "msg_u1", "files": []map[string]any{}},
		}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[
				{"id":"msg_a2","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"second reply"}]},
				{"id":"msg_u2","time":{"created":3000},"type":"user","text":"second prompt"},
				{"id":"msg_a1","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"first reply"}]},
				{"id":"msg_u1","time":{"created":1000},"type":"user","text":"first prompt"}
			],"cursor":{"previous":"","next":""}}`,
		}
	})

	firstRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/redo"}`)
	first := decodeResp[agentChatSendData](t, firstRaw)
	if first.Error || first.Data.SessionId != sessionId || first.Data.MessageId != "" {
		t.Fatalf("POST /redo = %+v, want sessionId only", first)
	}
	if strings.Contains(firstRaw.Body.String(), `"restored"`) {
		t.Fatalf("redo body = %s, restored must be absent", firstRaw.Body.String())
	}
	oc.mu.Lock()
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	oc.mu.Unlock()
	if len(reverts) != 1 || reverts[0].Action != "stage" {
		t.Fatalf("redo revert requests = %+v, want one stage request", reverts)
	}
	var stagePayload map[string]any
	if err := json.Unmarshal(reverts[0].Body, &stagePayload); err != nil {
		t.Fatalf("decode stage body: %v", err)
	}
	if len(stagePayload) != 1 || stagePayload["messageID"] != "msg_u2" {
		t.Fatalf("redo stage payload = %#v, want next user message msg_u2", stagePayload)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-redo",
			Revert:    map[string]any{"messageID": "msg_u2", "files": []map[string]any{}},
		}}
		f.revertRequests = nil
	})
	secondRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/redo"}`)
	second := decodeResp[agentChatSendData](t, secondRaw)
	if second.Error || second.Data.SessionId != sessionId || second.Data.MessageId != "" {
		t.Fatalf("final POST /redo = %+v, want sessionId only", second)
	}
	if strings.Contains(secondRaw.Body.String(), `"restored"`) {
		t.Fatalf("final redo body = %s, restored must be absent", secondRaw.Body.String())
	}
	oc.mu.Lock()
	reverts = append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	oc.mu.Unlock()
	if len(reverts) != 1 || reverts[0].Action != "clear" || reverts[0].Method != http.MethodDelete ||
		reverts[0].Path != "/api/session/"+sessionId+"/revert" || !reverts[0].AuthOK {
		t.Fatalf("final redo revert requests = %+v, want authenticated DELETE revert clear", reverts)
	}
}

func TestAgentChatRedoMissingBoundaryFailsWithoutClearingRevert(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_redo_missing"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-redo-missing",
			Revert:    map[string]any{"messageID": "msg_missing", "files": []map[string]any{}},
		}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[
				{"id":"msg_u2","time":{"created":2000},"type":"user","text":"latest"},
				{"id":"msg_u1","time":{"created":1000},"type":"user","text":"older"}
			],"cursor":{"previous":"","next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/redo"}`)
	resp := decodeResp[any](t, raw)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentSendFailed {
		t.Fatalf("POST /redo with missing boundary = %+v, want %s", resp, spawn.ErrCodeAgentSendFailed)
	}
	oc.mu.Lock()
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	messageRequests := len(oc.messageRequests)
	oc.mu.Unlock()
	if len(reverts) != 0 {
		t.Fatalf("revert requests for missing boundary = %+v, want none", reverts)
	}
	if messageRequests == 0 {
		t.Fatalf("message requests = 0, want boundary lookup against fetched messages")
	}
}

func TestAgentChatUndoLocationRecoveryRetryDeletesFirstAttemptImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_undo_recovery"
	seedWebAgentChat(t, sessionId)
	recoveryDir := t.TempDir()
	createSpawnHomeOption(t, engine, "recovery-home", recoveryDir, "")
	if err := testDB.Model(&ticket.AgentChat{}).Where("session_id = ?", sessionId).Update("home", "recovery-home").Error; err != nil {
		t.Fatalf("set Agent Chat home: %v", err)
	}
	pngB64 := base64.StdEncoding.EncodeToString(testPNG())
	jpegB64 := base64.StdEncoding.EncodeToString(testJPEG())
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-undo-recovery"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[
				{"id":"msg_u1","time":{"created":1000},"type":"user","text":"recovery prompt","files":[
					{"uri":"data:image/png;base64,` + pngB64 + `","name":"one.png"},
					{"uri":"data:image/jpeg;base64,` + jpegB64 + `","name":"two.jpg"}
				]}
			],"cursor":{"previous":"","next":""}}`,
		}
		f.revertStageLocationFail = 1
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/undo"}`)
	resp := decodeResp[agentChatRestoredData](t, raw)
	if resp.Error || resp.Data.Restored == nil {
		t.Fatalf("POST /undo after location recovery = %+v body=%s, want restored prompt", resp, raw.Body.String())
	}
	if resp.Data.Restored.Text != "recovery prompt" || len(resp.Data.Restored.Images) != 2 {
		t.Fatalf("restored = %+v, want recovery prompt with two images", resp.Data.Restored)
	}

	oc.mu.Lock()
	moves := append([]webFakeOpenCodeMoveRequest(nil), oc.moveRequests...)
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	oc.mu.Unlock()
	if len(moves) != 1 || !moves[0].AuthOK || moves[0].Method != http.MethodPost ||
		moves[0].Path != "/api/session/"+sessionId+"/move" {
		t.Fatalf("move requests = %+v, want one authenticated POST session move", moves)
	}
	var movePayload map[string]any
	if err := json.Unmarshal(moves[0].Body, &movePayload); err != nil {
		t.Fatalf("decode move payload %q: %v", string(moves[0].Body), err)
	}
	if movePayload["directory"] != recoveryDir || movePayload["delivery"] != "steer" {
		t.Fatalf("move payload = %#v, want directory %q delivery steer", movePayload, recoveryDir)
	}
	stages := 0
	for _, req := range reverts {
		if req.Action == "stage" {
			stages++
		}
	}
	if stages != 2 {
		t.Fatalf("stage requests = %d, want first location failure plus successful retry", stages)
	}

	var storedIds []string
	if err := testDB.Table(ticket.TableTicketImage).Pluck("record_id", &storedIds).Error; err != nil {
		t.Fatalf("list Ticket Image rows: %v", err)
	}
	if len(storedIds) != 2 {
		t.Fatalf("Ticket Image rows = %d, want exactly 2 after location-recovery retry", len(storedIds))
	}
	stored := map[string]bool{}
	for _, id := range storedIds {
		stored[id] = true
	}
	returned := map[string]bool{}
	for _, img := range resp.Data.Restored.Images {
		if !stored[img.ID] {
			t.Fatalf("restored image %s is not in stored Ticket Image rows %v", img.ID, storedIds)
		}
		returned[img.ID] = true
	}
	if len(returned) != 2 {
		t.Fatalf("restored image ids = %v, want two distinct stored rows", returned)
	}
}

func TestAgentChatSendCommitsActiveRevertBeforePromptCompactAndCommand(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_commit"
	seedWebAgentChat(t, sessionId)
	reset := func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-commit",
			Revert:    map[string]any{"messageID": "msg_u1", "files": []map[string]any{}},
		}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
		f.revertRequests = nil
		f.promptRequests = nil
		f.compactRequests = nil
		f.commandRequests = nil
		f.revertCommitStatus = 0
		f.revertCommitBody = ""
	}
	cases := []struct {
		name string
		text string
	}{
		{name: "prompt", text: "hello"},
		{name: "compact", text: "/compact"},
		{name: "command", text: "/review main...dev"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(reset)
			raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
				`{"sessionId":"`+sessionId+`","text":"`+c.text+`"}`)
			resp := decodeResp[agentChatSendData](t, raw)
			if resp.Error {
				t.Fatalf("send %s: %+v", c.name, resp)
			}
			oc.mu.Lock()
			commits := 0
			for _, req := range oc.revertRequests {
				if req.Action == "commit" && req.Method == http.MethodPost &&
					req.Path == "/api/session/"+sessionId+"/revert/commit" && req.AuthOK {
					commits++
				}
			}
			prompts := len(oc.promptRequests)
			compacts := len(oc.compactRequests)
			commands := len(oc.commandRequests)
			stages := 0
			clears := 0
			for _, req := range oc.revertRequests {
				if req.Action == "stage" {
					stages++
				}
				if req.Action == "clear" {
					clears++
				}
			}
			oc.mu.Unlock()
			if commits != 1 || stages != 0 || clears != 0 {
				t.Fatalf("%s revert requests = %+v, want one commit only", c.name, oc.revertRequests)
			}
			switch c.name {
			case "prompt":
				if prompts != 1 || compacts != 0 || commands != 0 {
					t.Fatalf("prompt activity = %d/%d/%d, want prompt only", prompts, compacts, commands)
				}
			case "compact":
				if prompts != 0 || compacts != 1 || commands != 0 {
					t.Fatalf("compact activity = %d/%d/%d, want compact only", prompts, compacts, commands)
				}
			case "command":
				if prompts != 0 || compacts != 0 || commands != 1 {
					t.Fatalf("command activity = %d/%d/%d, want command only", prompts, compacts, commands)
				}
			}
		})
	}

	t.Run("commit failure fails send before delivery", func(t *testing.T) {
		oc.set(reset)
		oc.set(func(f *webFakeOpenCode) {
			f.revertCommitStatus = http.StatusConflict
			f.revertCommitBody = `{"_tag":"SessionBusyError"}`
		})
		raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
			`{"sessionId":"`+sessionId+`","text":"hello"}`)
		resp := decodeResp[any](t, raw)
		if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentSendFailed {
			t.Fatalf("send with commit failure = %+v, want %s", resp, spawn.ErrCodeAgentSendFailed)
		}
		oc.mu.Lock()
		prompts := len(oc.promptRequests)
		oc.mu.Unlock()
		if prompts != 0 {
			t.Fatalf("prompt requests after commit failure = %d, want none", prompts)
		}
	})
}

func TestAgentChatUndoWithImagesOrArgumentsKeepsExistingRouting(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_undo_route"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-route",
			Revert:    map[string]any{"messageID": "msg_u1", "files": []map[string]any{}},
		}}
	})
	staged := uploadTestImage(t, engine, "undo.png", testPNG())

	imageBody, _ := json.Marshal(map[string]any{
		"sessionId": sessionId,
		"text":      "/undo",
		"imageIds":  []string{staged.Id},
	})
	imageRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", string(imageBody))
	imageResp := decodeResp[agentChatSendData](t, imageRaw)
	if imageResp.Error || imageResp.Data.MessageId != "msg_web_admitted" {
		t.Fatalf("image /undo = %+v, want normal prompt send", imageResp)
	}
	if strings.Contains(imageRaw.Body.String(), `"restored"`) {
		t.Fatalf("image /undo body = %s, restored must be absent", imageRaw.Body.String())
	}
	oc.mu.Lock()
	prompts := append([]webFakeOpenCodePromptRequest(nil), oc.promptRequests...)
	stages := 0
	commits := 0
	for _, req := range oc.revertRequests {
		if req.Action == "stage" {
			stages++
		}
		if req.Action == "commit" {
			commits++
		}
	}
	oc.mu.Unlock()
	if len(prompts) != 1 || prompts[0].SessionId != sessionId || !prompts[0].AuthOK {
		t.Fatalf("prompt requests = %+v, want one authenticated prompt for image /undo", prompts)
	}
	var promptPayload map[string]any
	if err := json.Unmarshal(prompts[0].Body, &promptPayload); err != nil {
		t.Fatalf("decode image /undo payload: %v", err)
	}
	files, _ := promptPayload["files"].([]any)
	if promptPayload["text"] != "/undo" || len(files) != 1 {
		t.Fatalf("image /undo payload = %#v, want /undo text with one file", promptPayload)
	}
	if stages != 0 || commits != 1 {
		t.Fatalf("image /undo stage/commit = %d/%d, want none and one commit before prompt", stages, commits)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-route"}}
		f.revertRequests = nil
		f.commandRequests = nil
	})
	argsRaw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/undo more"}`)
	argsResp := decodeResp[agentChatSendData](t, argsRaw)
	if argsResp.Error || argsResp.Data.MessageId != "" {
		t.Fatalf("argument /undo = %+v, want command response sessionId without messageId", argsResp)
	}
	if strings.Contains(argsRaw.Body.String(), `"restored"`) {
		t.Fatalf("argument /undo body = %s, restored must be absent", argsRaw.Body.String())
	}
	oc.mu.Lock()
	commands := append([]webFakeOpenCodePromptRequest(nil), oc.commandRequests...)
	argsReverts := len(oc.revertRequests)
	oc.mu.Unlock()
	if argsReverts != 0 {
		t.Fatalf("argument /undo revert requests = %d, want none", argsReverts)
	}
	if len(commands) != 1 || !commands[0].AuthOK {
		t.Fatalf("command requests = %+v, want one authenticated command request", commands)
	}
	var commandPayload map[string]any
	if err := json.Unmarshal(commands[0].Body, &commandPayload); err != nil {
		t.Fatalf("decode command payload: %v", err)
	}
	if commandPayload["name"] != "undo" || commandPayload["text"] != "more" || commandPayload["delivery"] != "steer" {
		t.Fatalf("command payload = %#v, want name undo text more delivery steer", commandPayload)
	}
}

func TestAgentChatRevertFailureMapping(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_revert_fail"
	seedWebAgentChat(t, sessionId)
	baseReset := func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-fail"}}
		f.messagePages[sessionId] = map[string]string{
			"": `{"data":[{"id":"msg_u1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`,
		}
		f.sessionGetStatus = 0
		f.sessionBody = ""
		f.messageStatus = 0
		f.revertStageStatus = 0
		f.revertStageBody = ""
		f.revertClearStatus = 0
		f.revertClearBody = ""
		f.revertRequests = nil
		f.interruptRequests = nil
	}
	cases := []struct {
		name      string
		text      string
		setup     func(*webFakeOpenCode)
		wantCode  string
		wantStage int
	}{
		{
			name: "undo session unauthorized",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.sessionGetStatus = http.StatusUnauthorized
			},
			wantCode: spawn.ErrCodeAgentServiceUnavailable,
		},
		{
			name: "undo session not found",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.sessionGetStatus = http.StatusNotFound
			},
			wantCode: spawn.ErrCodeAgentSessionNotFound,
		},
		{
			name: "undo session location not found",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.sessionGetStatus = http.StatusNotFound
				f.sessionBody = `{"_tag":"LocationNotFoundError","location":{"directory":"/gone"},"message":"Location not found: /gone"}`
			},
			wantCode: spawn.ErrCodeAgentSessionLocationNotFound,
		},
		{
			name: "undo session malformed response",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.sessionGetStatus = http.StatusOK
				f.sessionBody = `{not json`
			},
			wantCode: spawn.ErrCodeAgentSendFailed,
		},
		{
			name: "undo message page decode failure",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.messagePages[sessionId] = map[string]string{
					"": `{not json`,
				}
			},
			wantCode: spawn.ErrCodeAgentSendFailed,
		},
		{
			name: "undo stage message not found",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.revertStageStatus = http.StatusNotFound
				f.revertStageBody = `{"_tag":"MessageNotFoundError"}`
			},
			wantCode:  spawn.ErrCodeAgentSendFailed,
			wantStage: 1,
		},
		{
			name: "undo stage busy",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.revertStageStatus = http.StatusConflict
				f.revertStageBody = `{"_tag":"SessionBusyError"}`
			},
			wantCode:  spawn.ErrCodeAgentSendFailed,
			wantStage: 1,
		},
		{
			name: "undo stage upstream error",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.revertStageStatus = http.StatusInternalServerError
			},
			wantCode:  spawn.ErrCodeAgentSendFailed,
			wantStage: 1,
		},
		{
			name: "undo stage malformed response",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.revertStageBody = `{not json`
			},
			wantCode:  spawn.ErrCodeAgentSendFailed,
			wantStage: 1,
		},
		{
			name: "undo stage missing data",
			text: "/undo",
			setup: func(f *webFakeOpenCode) {
				f.revertStageBody = `{"data":null}`
			},
			wantCode:  spawn.ErrCodeAgentSendFailed,
			wantStage: 1,
		},
		{
			name: "redo clear busy",
			text: "/redo",
			setup: func(f *webFakeOpenCode) {
				f.sessions = []webFakeOpenCodeSession{{
					ID:        sessionId,
					Directory: "/dir-fail",
					Revert:    map[string]any{"messageID": "msg_u1", "files": []map[string]any{}},
				}}
				f.revertClearStatus = http.StatusConflict
				f.revertClearBody = `{"_tag":"SessionBusyError"}`
			},
			wantCode: spawn.ErrCodeAgentSendFailed,
		},
		{
			name: "redo stage message not found",
			text: "/redo",
			setup: func(f *webFakeOpenCode) {
				f.sessions = []webFakeOpenCodeSession{{
					ID:        sessionId,
					Directory: "/dir-fail",
					Revert:    map[string]any{"messageID": "msg_u1", "files": []map[string]any{}},
				}}
				f.messagePages[sessionId] = map[string]string{
					"": `{"data":[
						{"id":"msg_u2","time":{"created":2000},"type":"user","text":"later"},
						{"id":"msg_u1","time":{"created":1000},"type":"user","text":"prompt"}
					],"cursor":{"previous":"","next":""}}`,
				}
				f.revertStageStatus = http.StatusNotFound
				f.revertStageBody = `{"_tag":"MessageNotFoundError"}`
			},
			wantCode:  spawn.ErrCodeAgentSendFailed,
			wantStage: 1,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				baseReset(f)
				c.setup(f)
			})
			raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
				`{"sessionId":"`+sessionId+`","text":"`+c.text+`"}`)
			resp := decodeResp[any](t, raw)
			if !resp.Error || resp.ErrorCode != c.wantCode {
				t.Fatalf("response = %+v, want %s", resp, c.wantCode)
			}
			oc.mu.Lock()
			stages := 0
			for _, req := range oc.revertRequests {
				if req.Action == "stage" {
					stages++
				}
			}
			oc.mu.Unlock()
			if stages != c.wantStage {
				t.Fatalf("stage requests = %d, want %d", stages, c.wantStage)
			}
			oc.set(baseReset)
			history := getAgentChatHistory(t, engine, sessionId, "")
			for _, message := range history.Messages {
				if message.Text == c.text {
					t.Fatalf("failed %s left a transcript message: %+v", c.text, history.Messages)
				}
			}
		})
	}

	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/undo"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file /undo = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}

	closed := newWebFakeOpenCode(t)
	closed.server.Close()
	installWebServiceFile(t, closed)
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"`+sessionId+`","text":"/undo"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("connection refused /undo = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}
}

func TestAgentChatMessagesEndpointExposesAlwaysPresentRevertField(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	const sessionId = "ses_web_revert_messages"
	seedWebAgentChat(t, sessionId)
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-messages"}}
		f.messagePages[sessionId] = map[string]string{
			"":           `{"data":[{"id":"msg_u1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":"older"}}`,
			"older_page": `{"data":[],"cursor":{"previous":"","next":""}}`,
		}
	})

	inactiveRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId="+sessionId, "")
	if !strings.Contains(inactiveRaw.Body.String(), `"revert":null`) {
		t.Fatalf("inactive body = %s, want revert null", inactiveRaw.Body.String())
	}
	inactive := decodeResp[agentChatMessagesRevertData](t, inactiveRaw)
	if inactive.Error || inactive.Data.Revert != nil {
		t.Fatalf("inactive messages = %+v, want nil revert", inactive)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-messages",
			Revert: map[string]any{
				"messageID": "msg_u1",
				"partID":    "prt_secret",
				"snapshot":  "snap_secret",
				"files": []map[string]any{
					{"file": "a.go", "patch": "secret patch", "additions": 3, "deletions": 1, "status": "modified"},
					{"file": "b.go", "additions": 0, "deletions": 2},
				},
			},
		}}
	})
	activeRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId="+sessionId, "")
	active := decodeResp[agentChatMessagesRevertData](t, activeRaw)
	if active.Error || active.Data.Revert == nil {
		t.Fatalf("active messages = %+v, want active revert", active)
	}
	revert := active.Data.Revert
	if revert.MessageId != "msg_u1" || len(revert.Files) != 2 ||
		revert.Files[0].File != "a.go" || revert.Files[0].Additions != 3 || revert.Files[0].Deletions != 1 ||
		revert.Files[1].File != "b.go" || revert.Files[1].Additions != 0 || revert.Files[1].Deletions != 2 {
		t.Fatalf("revert = %+v, want msg_u1 with ordered file counts", revert)
	}
	for _, excluded := range []string{"partID", "prt_secret", "snapshot", "snap_secret", "patch", "secret patch", `"status"`} {
		if strings.Contains(activeRaw.Body.String(), excluded) {
			t.Fatalf("active body = %s, must omit %q", activeRaw.Body.String(), excluded)
		}
	}
	olderRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId="+sessionId+"&cursor=older_page", "")
	older := decodeResp[agentChatMessagesRevertData](t, olderRaw)
	if older.Error || older.Data.Revert == nil || older.Data.Revert.MessageId != "msg_u1" || len(older.Data.Revert.Files) != 2 {
		t.Fatalf("older page = %+v, want same active revert", older)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        sessionId,
			Directory: "/dir-messages",
			Revert:    map[string]any{"messageID": "msg_u1"},
		}}
	})
	missingFilesRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId="+sessionId, "")
	missingFiles := decodeResp[agentChatMessagesRevertData](t, missingFilesRaw)
	if missingFiles.Error || missingFiles.Data.Revert == nil || missingFiles.Data.Revert.Files == nil || len(missingFiles.Data.Revert.Files) != 0 {
		t.Fatalf("revert without files = %+v, want nil error and non-null empty files", missingFiles.Data.Revert)
	}
	if !strings.Contains(missingFilesRaw.Body.String(), `"files":[]`) {
		t.Fatalf("body = %s, want files empty array", missingFilesRaw.Body.String())
	}
}
