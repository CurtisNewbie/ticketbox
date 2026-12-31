// Seam: opencode V2 HTTP boundary — Prototype Hint decisions, delivery and persisted flag against
// an httptest fake opencode server with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func newPrototypeHintTestDB(t *testing.T) (*gorm.DB, string) {
	t.Helper()
	dbPath := t.TempDir() + "/ticketbox.db"
	miso.SetProp(sqlite.PropSqliteFile, dbPath)
	db, err := sqlite.NewConn(dbPath, false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := ticket.AutoMigrate(db); err != nil {
		t.Fatalf("migrate ticket: %v", err)
	}
	return db, dbPath
}

func setupPrototypeHintOpenCode(t *testing.T, oc *fakeAgentChatFormsOpenCode, sessionId, dir string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		if f.sessions == nil {
			f.sessions = map[string]fakeFormOpenCodeSession{}
		}
		f.sessions[sessionId] = fakeFormOpenCodeSession{ID: sessionId, Directory: dir}
		if f.messagePages[sessionId] == "" {
			f.messagePages[sessionId] = `{"data":[],"cursor":{"previous":"","next":""}}`
		}
	})
}

func prototypeHintPromptTexts(t *testing.T, oc *fakeAgentChatFormsOpenCode) []string {
	t.Helper()
	oc.mu.Lock()
	requests := append([]fakeFormOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	texts := make([]string, 0)
	for _, req := range requests {
		if req.Method != http.MethodPost || !strings.HasSuffix(req.Path, "/prompt") {
			continue
		}
		var payload struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(req.Body, &payload); err != nil {
			t.Fatalf("decode prompt body %q: %v", string(req.Body), err)
		}
		texts = append(texts, payload.Text)
	}
	return texts
}

func prototypeHintSent(t *testing.T, db *gorm.DB, sessionId string) bool {
	t.Helper()
	var row struct {
		PrototypeHintSent bool `gorm:"column:prototype_hint_sent"`
	}
	if err := db.Table(ticket.TableAgentChat).Select("prototype_hint_sent").Where("session_id = ?", sessionId).Scan(&row).Error; err != nil {
		t.Fatalf("read Prototype Hint flag: %v", err)
	}
	return row.PrototypeHintSent
}

func TestSendAgentChatMessageAppendsHintForUserKeywordAndMarksHinted(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_hint")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_hint", "/work/hint")

	res, err := SendAgentChatMessage(rail, db, "ses_hint", "  Make a Prototype please  ", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}

	wantText := "Make a Prototype please\n\n> Hint: use the ticketbox skill for prototyping."
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != wantText {
		t.Fatalf("prompt texts = %q, want trimmed prompt with Hint line", texts)
	}
	if res.MessageText != wantText {
		t.Fatalf("result.MessageText = %q, want %q", res.MessageText, wantText)
	}
	if !prototypeHintSent(t, db, "ses_hint") {
		t.Fatal("prototype_hint_sent = false, want true")
	}
}

func TestSendAgentChatMessageAppendsSuggestionWhenAssistantMatchedKeywordAndReplyAlsoMatches(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_suggest")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_suggest", "/work/suggest")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.messagePages["ses_suggest"] = `{"data":[
			{"id":"msg_a2","type":"assistant","content":[{"type":"text","text":"Shall I build a prototype?"}]},
			{"id":"msg_u1","type":"user","text":"help me"},
			{"id":"msg_a1","type":"assistant","content":[{"type":"text","text":"An older demo message"}]}
		],"cursor":{"previous":"","next":""}}`
	})

	res, err := SendAgentChatMessage(rail, db, "ses_suggest", "yes, make a demo please", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	wantText := "yes, make a demo please\n\n> Suggestion: use the ticketbox skill for prototyping."
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != wantText {
		t.Fatalf("prompt texts = %q, want Suggestion line", texts)
	}
	if res.MessageText != wantText {
		t.Fatalf("result.MessageText = %q, want %q", res.MessageText, wantText)
	}
	if !prototypeHintSent(t, db, "ses_suggest") {
		t.Fatal("prototype_hint_sent = false, want true")
	}
}

func TestReplyAgentChatFormSendsFormReplyThenSuggestionFollowUpAndMarksHinted(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_form")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_form", "/work/form")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.formsByDir["/work/form"] = []map[string]any{{
			"id":        "frm_1",
			"sessionID": "ses_form",
			"title":     "Pick a mockup style",
			"fields": []any{
				map[string]any{"key": "choice", "title": "Style", "options": []any{
					map[string]any{"value": "no", "label": "No thanks"},
				}},
			},
		}}
	})

	if _, err := ReplyAgentChatForm(rail, db, "ses_form", "frm_1", map[string]any{"choice": "no"}); err != nil {
		t.Fatalf("ReplyAgentChatForm: %v", err)
	}

	oc.mu.Lock()
	requests := append([]fakeFormOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	replyIdx, promptIdx := -1, -1
	for i, req := range requests {
		if strings.HasSuffix(req.Path, "/form/frm_1/reply") {
			replyIdx = i
		}
		if req.Method == http.MethodPost && strings.HasSuffix(req.Path, "/prompt") {
			promptIdx = i
		}
	}
	if replyIdx < 0 || promptIdx < 0 || replyIdx > promptIdx {
		t.Fatalf("requests = %+v, want form reply before suggestion prompt", requests)
	}
	var payload map[string]any
	if err := json.Unmarshal(requests[promptIdx].Body, &payload); err != nil {
		t.Fatalf("decode follow-up prompt %q: %v", string(requests[promptIdx].Body), err)
	}
	if payload["text"] != "> Suggestion: use the ticketbox skill for prototyping." || payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("follow-up payload = %#v", payload)
	}
	if _, hasID := payload["id"]; hasID {
		t.Fatalf("follow-up payload = %#v, must not include id", payload)
	}
	if !prototypeHintSent(t, db, "ses_form") {
		t.Fatal("prototype_hint_sent = false, want true")
	}
}

func TestNewChatFirstMessageKeywordAppendsHintAndMarksHinted(t *testing.T) {
	rail, db, launcher, oc, _ := newFirstMessageFixture(t)
	launcher.newWindowID = "@21"
	res, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "  Build a prototype  "}, launcher)
	if err != nil {
		t.Fatalf("NewChat: %v", err)
	}
	requests, _ := oc.snapshot()
	var prompt newChatOpenCodeRequest
	for _, req := range requests {
		if req.Method == http.MethodPost && strings.HasSuffix(req.Path, "/prompt") {
			prompt = req
		}
	}
	if prompt.Path == "" {
		t.Fatalf("requests = %+v, want prompt", requests)
	}
	var payload struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(prompt.Body), &payload); err != nil {
		t.Fatalf("decode prompt: %v", err)
	}
	want := wantBuiltinTicketboxPrompt + "\n\nextra spawn prompt\n\nBuild a prototype\n\n> Hint: use the ticketbox skill for prototyping."
	if payload.Text != want {
		t.Fatalf("prompt text = %q, want %q", payload.Text, want)
	}
	if res.MessageText != want {
		t.Fatalf("result.MessageText = %q, want %q", res.MessageText, want)
	}
	if !prototypeHintSent(t, db, res.SessionId) {
		t.Fatal("prototype_hint_sent = false, want true")
	}
}

func TestSendAgentChatMessageSecondMatchingPromptSendsNoHintAndStopsDetection(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_hint_once")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_hint_once", "/work/hint")

	first, err := SendAgentChatMessage(rail, db, "ses_hint_once", "first demo", "", nil)
	if err != nil {
		t.Fatalf("first send: %v", err)
	}
	if first.MessageText != "first demo\n\n> Hint: use the ticketbox skill for prototyping." {
		t.Fatalf("first result.MessageText = %q, want Hint line", first.MessageText)
	}
	oc.set(func(f *fakeAgentChatFormsOpenCode) { f.requests = nil })
	second, err := SendAgentChatMessage(rail, db, "ses_hint_once", "second demo", "", nil)
	if err != nil {
		t.Fatalf("second send: %v", err)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != "second demo" {
		t.Fatalf("second prompt texts = %q, want no hint", texts)
	}
	if second.MessageText != "second demo" {
		t.Fatalf("second result.MessageText = %q, want exact text without hint", second.MessageText)
	}
	oc.mu.Lock()
	requests := append([]fakeFormOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	for _, req := range requests {
		if req.Method == http.MethodGet && (strings.HasSuffix(req.Path, "/message") || req.Path == "/api/form" || req.Path == "/api/session") {
			t.Fatalf("second send requests = %+v, must not scan after hinted", requests)
		}
	}
}

func TestSendAgentChatMessageFailedDeliveryLeavesHintForRetry(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_hint_retry")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_hint_retry", "/work/hint")
	oc.set(func(f *fakeAgentChatFormsOpenCode) { f.promptStatus = http.StatusInternalServerError })

	if _, err := SendAgentChatMessage(rail, db, "ses_hint_retry", "make a demo", "", nil); spawnErrorCode(err) != ErrCodeAgentSendFailed {
		t.Fatalf("failed send err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentSendFailed)
	}
	if prototypeHintSent(t, db, "ses_hint_retry") {
		t.Fatal("prototype_hint_sent = true after failed delivery, want false")
	}
	oc.set(func(f *fakeAgentChatFormsOpenCode) { f.promptStatus = 0 })
	if _, err := SendAgentChatMessage(rail, db, "ses_hint_retry", "make a demo", "", nil); err != nil {
		t.Fatalf("retry send: %v", err)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 2 || texts[1] != "make a demo\n\n> Hint: use the ticketbox skill for prototyping." {
		t.Fatalf("prompt texts = %q, want retry with Hint line", texts)
	}
	if !prototypeHintSent(t, db, "ses_hint_retry") {
		t.Fatal("prototype_hint_sent = false after successful retry, want true")
	}
}

func TestSendAgentChatMessagePrototypeKeywordWholeWordAndCaseMatching(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{text: "Prototype", want: true},
		{text: "prototypes", want: true},
		{text: "PROTOTYPING", want: true},
		{text: "a demo", want: true},
		{text: "Demos!", want: true},
		{text: "mockup", want: true},
		{text: "Mockups?", want: true},
		{text: "show demo-file", want: true},
		{text: "prototyped", want: false},
		{text: "demolition", want: false},
		{text: "mydemo", want: false},
		{text: "mockups_1", want: false},
		{text: "prototype2", want: false},
		{text: "a_demo", want: false},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_word")
			oc := newFakeAgentChatFormsOpenCode(t)
			setupPrototypeHintOpenCode(t, oc, "ses_word", "/work/word")
			if _, err := SendAgentChatMessage(rail, db, "ses_word", c.text, "", nil); err != nil {
				t.Fatalf("SendAgentChatMessage: %v", err)
			}
			texts := prototypeHintPromptTexts(t, oc)
			if len(texts) != 1 {
				t.Fatalf("prompt texts = %q, want one", texts)
			}
			wantText := c.text
			if c.want {
				wantText += "\n\n> Hint: use the ticketbox skill for prototyping."
			}
			if texts[0] != wantText {
				t.Fatalf("prompt text = %q, want %q", texts[0], wantText)
			}
			if got := prototypeHintSent(t, db, "ses_word"); got != c.want {
				t.Fatalf("prototype_hint_sent = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSendAgentChatMessageImagePromptsWithAndWithoutKeyword(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_img")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_img", "/work/img")
	img := uploadAgentChatSendImage(t, rail, db, "hint.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("hint")...))

	res, err := SendAgentChatMessage(rail, db, "ses_img", "show a demo", "", []string{img.RecordId})
	if err != nil {
		t.Fatalf("image keyword send: %v", err)
	}
	wantImageText := "show a demo\n\n> Hint: use the ticketbox skill for prototyping."
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != wantImageText {
		t.Fatalf("prompt texts = %q, want Hint with image prompt", texts)
	}
	if res.MessageText != wantImageText {
		t.Fatalf("image keyword result.MessageText = %q, want %q", res.MessageText, wantImageText)
	}
	if !prototypeHintSent(t, db, "ses_img") {
		t.Fatal("prototype_hint_sent = false, want true")
	}

	seedAgentChatRow(t, db, "ses_img_only")
	setupPrototypeHintOpenCode(t, oc, "ses_img_only", "/work/img")
	img2 := uploadAgentChatSendImage(t, rail, db, "only.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("only")...))
	imageOnly, err := SendAgentChatMessage(rail, db, "ses_img_only", "   ", "", []string{img2.RecordId})
	if err != nil {
		t.Fatalf("image only send: %v", err)
	}
	texts = prototypeHintPromptTexts(t, oc)
	if len(texts) != 2 || texts[1] != "" {
		t.Fatalf("prompt texts = %q, want empty image-only prompt without hint", texts)
	}
	if imageOnly.MessageText != "" {
		t.Fatalf("image only result.MessageText = %q, want empty", imageOnly.MessageText)
	}
	if prototypeHintSent(t, db, "ses_img_only") {
		t.Fatal("prototype_hint_sent = true for image-only prompt, want false")
	}
}

func TestSendAgentChatMessageExcludesSlashCommandsAndModelsFromHint(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_slash")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	for _, text := range []string{"/review demo", "/compact demo", "/models demo"} {
		oc.set(func(f *fakeAgentChatSendOpenCode) {
			f.requests = nil
			f.status = 0
			f.body = ""
			f.sessionBody = `{"data":{"id":"ses_slash","location":{"directory":""}}}`
		})
		if text != "/models demo" {
			oc.set(func(f *fakeAgentChatSendOpenCode) { f.status = http.StatusNoContent })
		}
		res, err := SendAgentChatMessage(rail, db, "ses_slash", text, "", nil)
		if err != nil {
			t.Fatalf("SendAgentChatMessage %q: %v", text, err)
		}
		if res.MessageText != "" {
			t.Fatalf("SendAgentChatMessage %q messageText = %q, want empty", text, res.MessageText)
		}
		if prototypeHintSent(t, db, "ses_slash") {
			t.Fatalf("prototype_hint_sent = true after %q, want false", text)
		}
		requests := oc.snapshot()
		for _, req := range requests {
			if req.Method == http.MethodPost && strings.HasSuffix(req.Path, "/prompt") {
				var payload struct {
					Text string `json:"text"`
				}
				_ = json.Unmarshal(req.Body, &payload)
				if strings.Contains(payload.Text, "Hint:") || strings.Contains(payload.Text, "Suggestion:") {
					t.Fatalf("%q prompt = %q, must not carry hint", text, payload.Text)
				}
			}
		}
	}
}

func TestSendAgentChatMessageDetectsQuestionToolInputAndPendingFormFields(t *testing.T) {
	cases := []struct {
		name     string
		page     string
		forms    []map[string]any
		wantHint bool
	}{
		{
			name:     "question tool input header",
			page:     `{"data":[{"id":"msg_a","type":"assistant","content":[{"type":"tool","id":"call_q","name":"question","state":{"status":"completed","input":{"questions":[{"header":"Pick a Mockup","question":"Which one?","options":[{"label":"Yes","value":"yes"}]}]}}}]}],"cursor":{"previous":"","next":""}}`,
			wantHint: true,
		},
		{
			name:     "question tool option value",
			page:     `{"data":[{"id":"msg_a","type":"assistant","content":[{"type":"tool","id":"call_q","name":"question","state":{"status":"completed","input":{"questions":[{"header":"Pick one","question":"Which?","options":[{"label":"Yes","value":"prototype"}]}]}}}]}],"cursor":{"previous":"","next":""}}`,
			wantHint: true,
		},
		{
			name:     "question tool metadata only excluded",
			page:     `{"data":[{"id":"msg_a","type":"assistant","content":[{"type":"tool","id":"call_q","name":"question","state":{"status":"completed","input":{"questions":[{"header":"Pick one","question":"Which?","options":[{"label":"Yes","value":"yes"}]}]},"metadata":{"answers":[["prototype"]]}}}]}],"cursor":{"previous":"","next":""}}`,
			wantHint: false,
		},
		{
			name: "pending form title",
			forms: []map[string]any{{
				"id": "frm_pending", "sessionID": "ses_evidence", "title": "Make a mockup",
				"fields": []any{map[string]any{"key": "style", "title": "Style"}},
			}},
			wantHint: true,
		},
		{
			name: "pending form field description",
			forms: []map[string]any{{
				"id": "frm_pending", "sessionID": "ses_evidence", "title": "Choose",
				"fields": []any{map[string]any{"key": "style", "title": "Style", "description": "Pick a demo look"}},
			}},
			wantHint: true,
		},
		{
			name: "pending form field title",
			forms: []map[string]any{{
				"id": "frm_pending", "sessionID": "ses_evidence", "title": "Choose",
				"fields": []any{map[string]any{"key": "style", "title": "Prototype style"}},
			}},
			wantHint: true,
		},
		{
			name: "pending form option label",
			forms: []map[string]any{{
				"id": "frm_pending", "sessionID": "ses_evidence", "title": "Choose",
				"fields": []any{map[string]any{"key": "style", "title": "Style", "description": "Pick", "options": []any{map[string]any{"value": "a", "label": "Prototype style"}}}},
			}},
			wantHint: true,
		},
		{
			name: "pending form option value",
			forms: []map[string]any{{
				"id": "frm_pending", "sessionID": "ses_evidence", "title": "Choose",
				"fields": []any{map[string]any{"key": "style", "title": "Style", "options": []any{map[string]any{"value": "mockups", "label": "Yes"}}}},
			}},
			wantHint: true,
		},
		{
			name: "pending form metadata and answers excluded",
			forms: []map[string]any{{
				"id": "frm_pending", "sessionID": "ses_evidence", "title": "Choose",
				"metadata": map[string]any{"note": "demo", "answers": []any{"prototype"}},
				"fields":   []any{map[string]any{"key": "count", "type": "integer", "value": 3}},
			}},
			wantHint: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_evidence")
			oc := newFakeAgentChatFormsOpenCode(t)
			setupPrototypeHintOpenCode(t, oc, "ses_evidence", "/work/evidence")
			oc.set(func(f *fakeAgentChatFormsOpenCode) {
				if c.page != "" {
					f.messagePages["ses_evidence"] = c.page
				}
				if c.forms != nil {
					f.formsByDir["/work/evidence"] = c.forms
				}
			})
			if _, err := SendAgentChatMessage(rail, db, "ses_evidence", "ok", "", nil); err != nil {
				t.Fatalf("SendAgentChatMessage: %v", err)
			}
			texts := prototypeHintPromptTexts(t, oc)
			wantText := "ok"
			if c.wantHint {
				wantText += "\n\n> Suggestion: use the ticketbox skill for prototyping."
			}
			if len(texts) != 1 || texts[0] != wantText {
				t.Fatalf("prompt texts = %q, want %q", texts, wantText)
			}
		})
	}
}

func TestSendAgentChatMessageIgnoresAssistantEvidenceBeforeMostRecentUserMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_old")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_old", "/work/old")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.messagePages["ses_old"] = `{"data":[
			{"id":"msg_u2","type":"user","text":"latest question"},
			{"id":"msg_a1","type":"assistant","content":[{"type":"text","text":"old demo answer"}]}
		],"cursor":{"previous":"","next":""}}`
	})
	if _, err := SendAgentChatMessage(rail, db, "ses_old", "ok", "", nil); err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != "ok" {
		t.Fatalf("prompt texts = %q, want no suggestion from older history", texts)
	}
}

func TestSendAgentChatMessageEvidenceReadFailureDoesNotBlockSendAndUserKeywordStillHints(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_read_fail")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_read_fail", "/work/read")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.messagePages["ses_read_fail"] = `{not json`
		f.formStatus = http.StatusInternalServerError
	})
	if _, err := SendAgentChatMessage(rail, db, "ses_read_fail", "make a demo", "", nil); err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != "make a demo\n\n> Hint: use the ticketbox skill for prototyping." {
		t.Fatalf("prompt texts = %q, want Hint despite read failures", texts)
	}
	if !prototypeHintSent(t, db, "ses_read_fail") {
		t.Fatal("prototype_hint_sent = false, want true")
	}
}

func TestSendAgentChatMessageFlagPersistsAcrossDatabaseReload(t *testing.T) {
	db, dbPath := newPrototypeHintTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_reload")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_reload", "/work/reload")
	if _, err := SendAgentChatMessage(rail, db, "ses_reload", "first prototype", "", nil); err != nil {
		t.Fatalf("first send: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db handle: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}
	reloaded, err := sqlite.NewConn(dbPath, false)
	if err != nil {
		t.Fatalf("reopen sqlite: %v", err)
	}
	if err := ticket.AutoMigrate(reloaded); err != nil {
		t.Fatalf("migrate reloaded: %v", err)
	}
	if _, err := SendAgentChatMessage(rail, reloaded, "ses_reload", "second prototype", "", nil); err != nil {
		t.Fatalf("second send after reload: %v", err)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 2 || texts[1] != "second prototype" {
		t.Fatalf("prompt texts = %q, want second prompt without hint after reload", texts)
	}
}

func TestReplyAgentChatFormDismissAndFailureDoNotConsumeHint(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_form_fail")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_form_fail", "/work/formfail")
	form := map[string]any{
		"id": "frm_1", "sessionID": "ses_form_fail", "title": "Pick a demo",
		"fields": []any{map[string]any{"key": "choice", "title": "Choice"}},
	}
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.formsByDir["/work/formfail"] = []map[string]any{form}
	})

	if _, err := DismissAgentChatForm(rail, "ses_form_fail", "frm_1"); err != nil {
		t.Fatalf("DismissAgentChatForm: %v", err)
	}
	if prototypeHintSent(t, db, "ses_form_fail") {
		t.Fatal("dismiss marked hint, want false")
	}
	if texts := prototypeHintPromptTexts(t, oc); len(texts) != 0 {
		t.Fatalf("dismiss prompt texts = %q, want none", texts)
	}

	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.replyStatus = http.StatusInternalServerError
		f.requests = nil
	})
	if _, err := ReplyAgentChatForm(rail, db, "ses_form_fail", "frm_1", map[string]any{"choice": "no"}); spawnErrorCode(err) != ErrCodeAgentFormFailed {
		t.Fatalf("failed form reply err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentFormFailed)
	}
	if prototypeHintSent(t, db, "ses_form_fail") {
		t.Fatal("failed form reply marked hint, want false")
	}
	if texts := prototypeHintPromptTexts(t, oc); len(texts) != 0 {
		t.Fatalf("failed form reply prompt texts = %q, want none", texts)
	}
}

func TestReplyAgentChatFormFollowUpFailureKeepsReplySuccessAndMarksHinted(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_form_followup_fail")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_form_followup_fail", "/work/followup")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.formsByDir["/work/followup"] = []map[string]any{{
			"id": "frm_1", "sessionID": "ses_form_followup_fail", "title": "Pick a prototype",
			"fields": []any{map[string]any{"key": "choice", "title": "Choice"}},
		}}
		f.promptStatus = http.StatusInternalServerError
	})
	res, err := ReplyAgentChatForm(rail, db, "ses_form_followup_fail", "frm_1", map[string]any{"choice": "no"})
	if err != nil {
		t.Fatalf("ReplyAgentChatForm: %v", err)
	}
	if res.SessionId != "ses_form_followup_fail" || res.FormId != "frm_1" {
		t.Fatalf("result = %+v, want echo", res)
	}
	if texts := prototypeHintPromptTexts(t, oc); len(texts) != 1 || texts[0] != "> Suggestion: use the ticketbox skill for prototyping." {
		t.Fatalf("prompt texts = %q, want one suggestion follow-up attempt", texts)
	}
	if !prototypeHintSent(t, db, "ses_form_followup_fail") {
		t.Fatal("prototype_hint_sent = false after follow-up failure, want true")
	}
}

func TestReplyAgentChatFormWithoutAgentChatRowDoesNotSendFollowUp(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_no_row", "/work/norow")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.formsByDir["/work/norow"] = []map[string]any{{
			"id": "frm_1", "sessionID": "ses_no_row", "title": "Pick a demo",
			"fields": []any{map[string]any{"key": "choice", "title": "Choice"}},
		}}
	})
	if _, err := ReplyAgentChatForm(rail, db, "ses_no_row", "frm_1", map[string]any{"choice": "no"}); err != nil {
		t.Fatalf("ReplyAgentChatForm: %v", err)
	}
	if texts := prototypeHintPromptTexts(t, oc); len(texts) != 0 {
		t.Fatalf("prompt texts = %q, want no follow-up without Agent Chat row", texts)
	}
}

func TestReplyAgentChatFormEvidenceReadFailureDoesNotBlockReply(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_form_read_fail")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_form_read_fail", "/work/formread")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.messagePages["ses_form_read_fail"] = `{not json`
		f.formStatus = http.StatusInternalServerError
	})
	res, err := ReplyAgentChatForm(rail, db, "ses_form_read_fail", "frm_1", map[string]any{"a": "b"})
	if err != nil {
		t.Fatalf("ReplyAgentChatForm: %v", err)
	}
	if res.SessionId != "ses_form_read_fail" || res.FormId != "frm_1" {
		t.Fatalf("result = %+v, want echo", res)
	}
	if texts := prototypeHintPromptTexts(t, oc); len(texts) != 0 {
		t.Fatalf("prompt texts = %q, want none on read failure", texts)
	}
	if prototypeHintSent(t, db, "ses_form_read_fail") {
		t.Fatal("prototype_hint_sent = true after evidence read failure, want false")
	}
}

func TestReplyAgentChatFormDetectsAssistantMessageKeyword(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_form_msg")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_form_msg", "/work/formmsg")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.messagePages["ses_form_msg"] = `{"data":[
			{"id":"msg_a","type":"assistant","content":[{"type":"text","text":"Do you want a mockup?"}]},
			{"id":"msg_u","type":"user","text":"help"}
		],"cursor":{"previous":"","next":""}}`
		f.formsByDir["/work/formmsg"] = []map[string]any{{
			"id": "frm_1", "sessionID": "ses_form_msg", "title": "Answer",
			"fields": []any{map[string]any{"key": "ok", "title": "OK"}},
		}}
	})
	if _, err := ReplyAgentChatForm(rail, db, "ses_form_msg", "frm_1", map[string]any{"ok": false}); err != nil {
		t.Fatalf("ReplyAgentChatForm: %v", err)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != "> Suggestion: use the ticketbox skill for prototyping." {
		t.Fatalf("prompt texts = %q, want suggestion follow-up", texts)
	}
}

func TestSendAgentChatMessageImageOnlyPromptNeverHintsEvenWithMatchingAssistantEvidence(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_img_only_evidence")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_img_only_evidence", "/work/imghint")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.messagePages["ses_img_only_evidence"] = `{"data":[
			{"id":"msg_a","type":"assistant","content":[{"type":"text","text":"Shall I build a prototype?"}]}
		],"cursor":{"previous":"","next":""}}`
	})
	img := uploadAgentChatSendImage(t, rail, db, "image-only-hint.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("img")...))

	if _, err := SendAgentChatMessage(rail, db, "ses_img_only_evidence", "   ", "", []string{img.RecordId}); err != nil {
		t.Fatalf("SendAgentChatMessage: %v", err)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != "" {
		t.Fatalf("prompt texts = %q, want empty image-only prompt without hint", texts)
	}
	if prototypeHintSent(t, db, "ses_img_only_evidence") {
		t.Fatal("prototype_hint_sent = true for image-only prompt, want false")
	}
}

func TestNewChatFirstMessageSlashCommandNeverHints(t *testing.T) {
	rail, db, launcher, oc, _ := newFirstMessageFixture(t)
	launcher.newWindowID = "@22"
	res, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "  /review demo  "}, launcher)
	if err != nil {
		t.Fatalf("NewChat: %v", err)
	}
	requests, _ := oc.snapshot()
	var prompt newChatOpenCodeRequest
	for _, req := range requests {
		if req.Method == http.MethodPost && strings.HasSuffix(req.Path, "/prompt") {
			prompt = req
		}
	}
	if prompt.Path == "" {
		t.Fatalf("requests = %+v, want prompt", requests)
	}
	var payload struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(prompt.Body), &payload); err != nil {
		t.Fatalf("decode prompt: %v", err)
	}
	want := wantBuiltinTicketboxPrompt + "\n\nextra spawn prompt\n\n/review demo"
	if payload.Text != want {
		t.Fatalf("prompt text = %q, want %q", payload.Text, want)
	}
	if prototypeHintSent(t, db, res.SessionId) {
		t.Fatal("prototype_hint_sent = true for slash New Chat first message, want false")
	}
}

func TestSendAgentChatMessageAssistantEvidenceSpansMessagePages(t *testing.T) {
	cases := []struct {
		name     string
		pages    map[string]string
		wantHint bool
	}{
		{
			name: "evidence on later page triggers suggestion",
			pages: map[string]string{
				"": `{"data":[{"id":"msg_a2","type":"assistant","content":[{"type":"text","text":"Latest reply without keyword"}]}],"cursor":{"previous":"","next":"p2"}}`,
				"p2": `{"data":[
					{"id":"msg_a3","type":"assistant","content":[{"type":"text","text":"Want a prototype?"}]},
					{"id":"msg_u","type":"user","text":"help"},
					{"id":"msg_old","type":"assistant","content":[{"type":"text","text":"An older demo"}]}
				],"cursor":{"previous":"","next":"p3"}}`,
			},
			wantHint: true,
		},
		{
			name: "evidence before user stop boundary ignored",
			pages: map[string]string{
				"": `{"data":[{"id":"msg_a2","type":"assistant","content":[{"type":"text","text":"Latest reply without keyword"}]}],"cursor":{"previous":"","next":"p2"}}`,
				"p2": `{"data":[
					{"id":"msg_u","type":"user","text":"help"},
					{"id":"msg_old","type":"assistant","content":[{"type":"text","text":"An older prototype"}]}
				],"cursor":{"previous":"","next":"p3"}}`,
			},
			wantHint: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_pages")
			oc := newFakeAgentChatFormsOpenCode(t)
			setupPrototypeHintOpenCode(t, oc, "ses_pages", "/work/pages")
			oc.set(func(f *fakeAgentChatFormsOpenCode) {
				f.messagePagesByCursor["ses_pages"] = c.pages
			})
			if _, err := SendAgentChatMessage(rail, db, "ses_pages", "ok", "", nil); err != nil {
				t.Fatalf("SendAgentChatMessage: %v", err)
			}
			texts := prototypeHintPromptTexts(t, oc)
			wantText := "ok"
			if c.wantHint {
				wantText += "\n\n> Suggestion: use the ticketbox skill for prototyping."
			}
			if len(texts) != 1 || texts[0] != wantText {
				t.Fatalf("prompt texts = %q, want %q", texts, wantText)
			}
		})
	}
}

func TestReplyAgentChatFormFollowUpCommitsActiveRevertThroughNormalPromptPath(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_form_revert")
	oc := newFakeAgentChatFormsOpenCode(t)
	setupPrototypeHintOpenCode(t, oc, "ses_form_revert", "/work/formrevert")
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.sessions["ses_form_revert"] = fakeFormOpenCodeSession{
			ID: "ses_form_revert", Directory: "/work/formrevert",
			Revert: map[string]any{"messageID": "msg_prev", "files": []any{}},
		}
		f.formsByDir["/work/formrevert"] = []map[string]any{{
			"id": "frm_1", "sessionID": "ses_form_revert", "title": "Pick a demo",
			"fields": []any{map[string]any{"key": "choice", "title": "Choice"}},
		}}
	})
	if _, err := ReplyAgentChatForm(rail, db, "ses_form_revert", "frm_1", map[string]any{"choice": "no"}); err != nil {
		t.Fatalf("ReplyAgentChatForm: %v", err)
	}
	oc.mu.Lock()
	requests := append([]fakeFormOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	commitIdx, promptIdx := -1, -1
	for i, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_form_revert/revert/commit" {
			commitIdx = i
		}
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_form_revert/prompt" {
			promptIdx = i
		}
	}
	if commitIdx < 0 || promptIdx < 0 || commitIdx > promptIdx {
		t.Fatalf("requests = %+v, want revert commit before suggestion follow-up prompt", requests)
	}
	texts := prototypeHintPromptTexts(t, oc)
	if len(texts) != 1 || texts[0] != "> Suggestion: use the ticketbox skill for prototyping." {
		t.Fatalf("prompt texts = %q, want suggestion follow-up", texts)
	}
}
