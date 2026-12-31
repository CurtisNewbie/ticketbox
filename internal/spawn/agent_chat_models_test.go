// Seam: opencode V2 HTTP boundary — Agent Chat /models picker catalog and model switch against an
// httptest fake opencode server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type wireAgentChatModel struct {
	ProviderId   string `json:"providerId"`
	ProviderName string `json:"providerName"`
	ModelId      string `json:"modelId"`
	Name         string `json:"name"`
}

type wireAgentChatModelPicker struct {
	Query   string               `json:"query"`
	Current *wireAgentChatModel  `json:"current,omitempty"`
	Models  []wireAgentChatModel `json:"models"`
}

type wireAgentChatSendResult struct {
	SessionId   string                    `json:"sessionId"`
	MessageId   string                    `json:"messageId"`
	ModelPicker *wireAgentChatModelPicker `json:"modelPicker,omitempty"`
}

func decodeAgentChatSendResult(t *testing.T, raw json.RawMessage) wireAgentChatSendResult {
	t.Helper()
	var wire wireAgentChatSendResult
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("decode send result %s: %v", string(raw), err)
	}
	return wire
}

func agentChatSendRequestTargets(requests []fakeAgentChatSendRequest) []string {
	targets := make([]string, 0, len(requests))
	for _, req := range requests {
		target := req.Method + " " + req.Path
		if req.RawQuery != "" {
			target += "?" + req.RawQuery
		}
		targets = append(targets, target)
	}
	return targets
}

func assertAgentChatModelLocationQuery(t *testing.T, req fakeAgentChatSendRequest, directory string) {
	t.Helper()
	if directory == "" {
		if req.RawQuery != "" {
			t.Fatalf("request %s %s query = %q, want no query", req.Method, req.Path, req.RawQuery)
		}
		return
	}
	query, err := url.ParseQuery(req.RawQuery)
	if err != nil {
		t.Fatalf("parse request %s query %q: %v", req.Path, req.RawQuery, err)
	}
	if len(query) != 1 || query.Get("location[directory]") != directory {
		t.Fatalf("request %s query = %v, want only location[directory]=%s", req.Path, query, directory)
	}
}

func TestSendAgentChatMessageModelsReturnsPickerPayloadCatalogOrderAndCurrent(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":"  /dir-models  "},"model":{"id":"gpt-4","providerID":"openai","variant":"high"},"revert":{"messageID":"msg_rev","files":[]}}}`
		f.modelsBody = `{"data":[
			{"id":"zzz-model","providerID":"openai","name":"GPT Z","status":"active"},
			{"id":"gpt-5-nano","providerID":"opencode","name":"Nano","status":"active"},
			{"id":"opencode-model-b","providerID":"opencode","name":"  ","status":"active"},
			{"id":"old-model","providerID":"anthropic","name":"Old","status":"deprecated"},
			{"id":"claude-a","providerID":"anthropic","name":"Claude A","status":"active"},
			{"id":"opencode-model-a","providerID":"opencode","name":"Opencode A","status":"beta"},
			{"id":"gpt-4","providerID":"openai","name":"GPT 4","status":"active"},
			{"id":"blank-name","providerID":"zeta","name":"   ","status":"active"},
			{"id":"nano-openai","providerID":"openai","name":"Nano OpenAI","status":"active"}
		]}`
		f.providersBody = `{"data":[
			{"id":"openai","name":"  OpenAI  "},
			{"id":"opencode","name":"OpenCode"},
			{"id":"anthropic","name":"  "},
			{"id":"unused","name":"Unused"}
		]}`
	})

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "  /models   flash  pro  ", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /models: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	wire := decodeAgentChatSendResult(t, raw)
	if wire.SessionId != "ses_chat" || wire.MessageId != "" {
		t.Fatalf("result = %+v, want sessionId ses_chat with empty messageId", wire)
	}
	if wire.ModelPicker == nil {
		t.Fatalf("result = %s, want modelPicker", string(raw))
	}
	if wire.ModelPicker.Query != "flash  pro" {
		t.Fatalf("modelPicker query = %q, want trimmed flash  pro", wire.ModelPicker.Query)
	}
	if wire.ModelPicker.Current == nil || wire.ModelPicker.Current.ProviderId != "openai" || wire.ModelPicker.Current.ModelId != "gpt-4" {
		t.Fatalf("modelPicker current = %+v, want openai/gpt-4", wire.ModelPicker.Current)
	}
	wantModels := []wireAgentChatModel{
		{ProviderId: "opencode", ProviderName: "OpenCode", ModelId: "opencode-model-b", Name: "opencode-model-b"},
		{ProviderId: "opencode", ProviderName: "OpenCode", ModelId: "opencode-model-a", Name: "Opencode A"},
		{ProviderId: "anthropic", ProviderName: "anthropic", ModelId: "claude-a", Name: "Claude A"},
		{ProviderId: "openai", ProviderName: "OpenAI", ModelId: "zzz-model", Name: "GPT Z"},
		{ProviderId: "openai", ProviderName: "OpenAI", ModelId: "gpt-4", Name: "GPT 4"},
		{ProviderId: "openai", ProviderName: "OpenAI", ModelId: "nano-openai", Name: "Nano OpenAI"},
		{ProviderId: "zeta", ProviderName: "zeta", ModelId: "blank-name", Name: "blank-name"},
	}
	if !slices.Equal(wire.ModelPicker.Models, wantModels) {
		t.Fatalf("modelPicker models = %+v, want %+v", wire.ModelPicker.Models, wantModels)
	}

	requests := oc.snapshot()
	wantTargets := []string{
		"GET /api/session/ses_chat",
		"GET /api/model",
		"GET /api/provider",
	}
	if got := agentChatSendRequestTargets(requests); len(requests) != 3 ||
		requests[0].Method != http.MethodGet || requests[0].Path != "/api/session/ses_chat" ||
		requests[1].Method != http.MethodGet || requests[1].Path != "/api/model" ||
		requests[2].Method != http.MethodGet || requests[2].Path != "/api/provider" {
		t.Fatalf("requests = %v, want %v", got, wantTargets)
	}
	for i, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request %d auth = %q/%q ok=%v, want opencode/%q", i, req.Username, req.Password, req.AuthOK, oc.password)
		}
	}
	if requests[0].RawQuery != "" {
		t.Fatalf("session read query = %q, want none", requests[0].RawQuery)
	}
	assertAgentChatModelLocationQuery(t, requests[1], "/dir-models")
	assertAgentChatModelLocationQuery(t, requests[2], "/dir-models")
	var commandMessages int64
	if err := db.Table(ticket.TableAgentChatCommandMessage).Count(&commandMessages).Error; err != nil {
		t.Fatalf("count command messages: %v", err)
	}
	if commandMessages != 0 {
		t.Fatalf("command messages = %d, want 0", commandMessages)
	}
}

func TestSendAgentChatMessageModelsOmitsCurrentAndKeepsEmptyNonNullModelsWithoutLocation(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":"   "}}}`
		f.modelsBody = `{"data":[]}`
		f.providersBody = `{"data":[]}`
	})

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "/models", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /models: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !json.Valid(raw) {
		t.Fatalf("result JSON = %s, want valid JSON", string(raw))
	}
	if strings.Contains(string(raw), `"current"`) {
		t.Fatalf("result = %s, want omitted current", string(raw))
	}
	if !strings.Contains(string(raw), `"modelPicker"`) {
		t.Fatalf("result = %s, want modelPicker", string(raw))
	}
	if !strings.Contains(string(raw), `"models":[]`) {
		t.Fatalf("result = %s, want models empty array", string(raw))
	}
	wire := decodeAgentChatSendResult(t, raw)
	if wire.ModelPicker == nil || wire.ModelPicker.Query != "" {
		t.Fatalf("modelPicker = %+v, want present with empty query", wire.ModelPicker)
	}
	if wire.ModelPicker.Current != nil {
		t.Fatalf("modelPicker current = %+v, want omitted", wire.ModelPicker.Current)
	}
	if wire.ModelPicker.Models == nil || len(wire.ModelPicker.Models) != 0 {
		t.Fatalf("modelPicker models = %#v, want non-nil empty array", wire.ModelPicker.Models)
	}
	requests := oc.snapshot()
	if len(requests) != 3 || requests[0].Path != "/api/session/ses_chat" ||
		requests[1].Path != "/api/model" || requests[2].Path != "/api/provider" {
		t.Fatalf("requests = %v, want session, model and provider reads", agentChatSendRequestTargets(requests))
	}
	assertAgentChatModelLocationQuery(t, requests[1], "")
	assertAgentChatModelLocationQuery(t, requests[2], "")
}

func TestSendAgentChatMessageModelsReadsCamelCaseSessionModelRef(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""},"model":{"providerId":"anthropic","modelId":"claude-x"}}}`
	})

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "/models", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /models: %v", err)
	}
	if res.ModelPicker == nil || res.ModelPicker.Current == nil ||
		res.ModelPicker.Current.ProviderId != "anthropic" || res.ModelPicker.Current.ModelId != "claude-x" {
		t.Fatalf("modelPicker = %+v, want current anthropic/claude-x", res.ModelPicker)
	}
}

func TestSendAgentChatMessageModelsWithImageStaysPlainPrompt(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	markAgentChatHinted(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	img := uploadAgentChatSendImage(t, rail, db, "models.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("models-image")...))

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "  /models  ", "", []string{img.RecordId})
	if err != nil {
		t.Fatalf("SendAgentChatMessage /models with image: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if strings.Contains(string(raw), `"modelPicker"`) {
		t.Fatalf("result = %s, want no modelPicker for image send", string(raw))
	}
	requests := oc.snapshot()
	if len(requests) != 2 || requests[0].Method != http.MethodGet || requests[0].Path != "/api/session/ses_chat" ||
		requests[1].Method != http.MethodPost || requests[1].Path != "/api/session/ses_chat/prompt" {
		t.Fatalf("requests = %v, want session read then prompt", agentChatSendRequestTargets(requests))
	}
	var payload map[string]any
	if err := json.Unmarshal(requests[1].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(requests[1].Body), err)
	}
	if payload["text"] != "/models" {
		t.Fatalf("prompt text = %#v, want /models", payload["text"])
	}
	files, _ := payload["files"].([]any)
	if len(files) != 1 {
		t.Fatalf("prompt files = %#v, want one file", payload["files"])
	}
}

func TestSendAgentChatMessageModelsLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.failLocationUntilMoved = true
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":"/dir-after-move"}}}`
	})

	res, err := SendAgentChatMessage(rail, db, "ses_chat", "/models", "", nil)
	if err != nil {
		t.Fatalf("SendAgentChatMessage /models: %v", err)
	}
	if res.SessionId != "ses_chat" || res.ModelPicker == nil || res.ModelPicker.Current != nil {
		t.Fatalf("result = %+v, want modelPicker without current", res)
	}
	requests := oc.snapshot()
	want := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodPost, "/api/session/ses_chat/move"},
		{http.MethodGet, "/api/session/ses_chat"},
		{http.MethodGet, "/api/model"},
		{http.MethodGet, "/api/provider"},
	}
	if len(requests) != len(want) {
		t.Fatalf("requests = %v, want failed session read, move, retried session read, model list and provider list", agentChatSendRequestTargets(requests))
	}
	for i, w := range want {
		if requests[i].Method != w.method || requests[i].Path != w.path {
			t.Fatalf("request %d = %s %s, want %s %s", i, requests[i].Method, requests[i].Path, w.method, w.path)
		}
	}
	assertAgentChatSendMove(t, requests, "/api/session/ses_chat/move", chatDir)
	assertAgentChatModelLocationQuery(t, requests[3], "/dir-after-move")
	assertAgentChatModelLocationQuery(t, requests[4], "/dir-after-move")
}

func TestSendAgentChatMessageModelsMapsFailures(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	reset := func(f *fakeAgentChatSendOpenCode) {
		f.status = 0
		f.body = ""
		f.sessionStatus = 0
		f.sessionBody = `{"data":{"id":"ses_chat","location":{"directory":""}}}`
		f.modelsStatus = 0
		f.modelsBody = `{"data":[]}`
		f.providersStatus = 0
		f.providersBody = `{"data":[]}`
		f.requests = nil
		f.moved = false
		f.failLocationUntilMoved = false
	}
	oc.set(reset)

	cases := []struct {
		name    string
		setup   func(*fakeAgentChatSendOpenCode)
		code    string
		message string
	}{
		{
			name:    "session auth rejected",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.sessionStatus = http.StatusUnauthorized },
			code:    ErrCodeAgentServiceUnavailable,
			message: "OpenCode service rejected authentication",
		},
		{
			name: "session not found",
			setup: func(f *fakeAgentChatSendOpenCode) {
				f.sessionStatus = http.StatusNotFound
				f.sessionBody = agentChatSessionNotFoundBody
			},
			code:    ErrCodeAgentSessionNotFound,
			message: "OpenCode session ses_chat not found",
		},
		{
			name: "session location not found",
			setup: func(f *fakeAgentChatSendOpenCode) {
				f.sessionStatus = http.StatusNotFound
				f.sessionBody = agentChatLocationNotFoundBodyWithDirectory
			},
			code:    ErrCodeAgentSessionLocationNotFound,
			message: "OpenCode session location /work/gone not found",
		},
		{
			name:    "model list auth rejected",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.modelsStatus = http.StatusUnauthorized },
			code:    ErrCodeAgentServiceUnavailable,
			message: "OpenCode service rejected authentication",
		},
		{
			name:    "model list upstream error",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.modelsStatus = http.StatusInternalServerError },
			code:    ErrCodeAgentSendFailed,
			message: "OpenCode model list request returned status 500",
		},
		{
			name:    "model list malformed",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.modelsBody = "{not json" },
			code:    ErrCodeAgentSendFailed,
			message: "Failed to decode OpenCode model list response",
		},
		{
			name:    "model list missing data",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.modelsBody = `{}` },
			code:    ErrCodeAgentSendFailed,
			message: "OpenCode model list response has no data",
		},
		{
			name: "model list location not found",
			setup: func(f *fakeAgentChatSendOpenCode) {
				f.modelsStatus = http.StatusNotFound
				f.modelsBody = agentChatLocationNotFoundBodyWithDirectory
			},
			code:    ErrCodeAgentSessionLocationNotFound,
			message: "OpenCode session location /work/gone not found",
		},
		{
			name:    "provider list auth rejected",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.providersStatus = http.StatusUnauthorized },
			code:    ErrCodeAgentServiceUnavailable,
			message: "OpenCode service rejected authentication",
		},
		{
			name:    "provider list upstream error",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.providersStatus = http.StatusInternalServerError },
			code:    ErrCodeAgentSendFailed,
			message: "OpenCode provider list request returned status 500",
		},
		{
			name:    "provider list malformed",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.providersBody = "{not json" },
			code:    ErrCodeAgentSendFailed,
			message: "Failed to decode OpenCode provider list response",
		},
		{
			name:    "provider list missing data",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.providersBody = `{}` },
			code:    ErrCodeAgentSendFailed,
			message: "OpenCode provider list response has no data",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *fakeAgentChatSendOpenCode) {
				reset(f)
				c.setup(f)
			})
			res, err := SendAgentChatMessage(rail, db, "ses_chat", "/models", "", nil)
			if res.ModelPicker != nil {
				t.Fatalf("result = %+v, want no partial picker on failure", res)
			}
			if got := spawnErrorCode(err); got != c.code {
				t.Fatalf("err = %v (code %q), want code %q", err, got, c.code)
			}
			assertAgentChatCodedError(t, err, c.code, c.message)
			for _, req := range oc.snapshot() {
				if strings.HasSuffix(req.Path, "/prompt") || strings.HasSuffix(req.Path, "/command") ||
					strings.HasSuffix(req.Path, "/compact") ||
					(strings.HasPrefix(req.Path, "/api/session/") && strings.HasSuffix(req.Path, "/model")) ||
					strings.Contains(req.Path, "/revert") {
					t.Fatalf("requests = %v, must not prompt, run command, switch model or touch revert on /models failure", agentChatSendRequestTargets(oc.snapshot()))
				}
			}
		})
	}

	oc.set(reset)
	missingHome := t.TempDir()
	t.Setenv("HOME", missingHome)
	res, err := SendAgentChatMessage(rail, db, "ses_chat", "/models", "", nil)
	if res.ModelPicker != nil || spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file result = %+v err = %v (code %q), want %q with no picker", res, err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
	}
	closed := newFakeAgentChatSendOpenCode(t)
	closed.server.Close()
	writeServiceFile(t, missingHome, closed.server.URL, closed.password)
	res, err = SendAgentChatMessage(rail, db, "ses_chat", "/models", "", nil)
	if res.ModelPicker != nil || spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
		t.Fatalf("unreachable service result = %+v err = %v (code %q), want %q with no picker", res, err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
	}
}

func TestSwitchAgentChatModelPostsModelRefWithoutVariant(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	res, err := SwitchAgentChatModel(rail, db, " ses_chat ", " openai ", " gpt-4 ")
	if err != nil {
		t.Fatalf("SwitchAgentChatModel: %v", err)
	}
	if res.SessionId != "ses_chat" || res.ProviderId != "openai" || res.ModelId != "gpt-4" {
		t.Fatalf("result = %+v, want trimmed ses_chat openai gpt-4", res)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	var wire struct {
		SessionId  string `json:"sessionId"`
		ProviderId string `json:"providerId"`
		ModelId    string `json:"modelId"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("decode result %s: %v", string(raw), err)
	}
	if wire.SessionId != "ses_chat" || wire.ProviderId != "openai" || wire.ModelId != "gpt-4" {
		t.Fatalf("wire result = %s, want sessionId ses_chat providerId openai modelId gpt-4", string(raw))
	}

	requests := oc.snapshot()
	if len(requests) != 1 || requests[0].Method != http.MethodPost || requests[0].Path != "/api/session/ses_chat/model" || requests[0].RawQuery != "" {
		t.Fatalf("requests = %v, want one POST /api/session/ses_chat/model without query", agentChatSendRequestTargets(requests))
	}
	req := requests[0]
	if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
		t.Fatalf("switch request auth = %q/%q ok=%v, want opencode/%q", req.Username, req.Password, req.AuthOK, oc.password)
	}
	var payload map[string]any
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		t.Fatalf("decode switch payload %q: %v", string(req.Body), err)
	}
	if len(payload) != 1 {
		t.Fatalf("switch payload = %#v, want only model", payload)
	}
	model, ok := payload["model"].(map[string]any)
	if !ok || len(model) != 2 || model["id"] != "gpt-4" || model["providerID"] != "openai" {
		t.Fatalf("switch payload model = %#v, want only id gpt-4 and providerID openai", payload["model"])
	}
}

func TestSwitchAgentChatModelValidationUnknownChatAndFailures(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	if _, err := SwitchAgentChatModel(rail, db, "  ", "openai", "gpt-4"); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank session err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	if _, err := SwitchAgentChatModel(rail, db, "ses_chat", "  ", "gpt-4"); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank provider err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	if _, err := SwitchAgentChatModel(rail, db, "ses_chat", "openai", "  "); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank model err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
	if _, err := SwitchAgentChatModel(rail, db, "ses_missing", "openai", "gpt-4"); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
	}
	if len(oc.snapshot()) != 0 {
		t.Fatalf("requests before valid switch = %v, want 0", agentChatSendRequestTargets(oc.snapshot()))
	}

	reset := func(f *fakeAgentChatSendOpenCode) {
		f.modelSwitchStatus = 0
		f.modelSwitchBody = ""
		f.requests = nil
	}
	cases := []struct {
		name    string
		setup   func(*fakeAgentChatSendOpenCode)
		code    string
		message string
	}{
		{
			name:    "auth rejected",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.modelSwitchStatus = http.StatusUnauthorized },
			code:    ErrCodeAgentServiceUnavailable,
			message: "OpenCode service rejected authentication",
		},
		{
			name: "session not found",
			setup: func(f *fakeAgentChatSendOpenCode) {
				f.modelSwitchStatus = http.StatusNotFound
				f.modelSwitchBody = agentChatSessionNotFoundBody
			},
			code:    ErrCodeAgentSessionNotFound,
			message: "OpenCode session ses_chat not found",
		},
		{
			name: "location not found 404 maps session not found",
			setup: func(f *fakeAgentChatSendOpenCode) {
				f.modelSwitchStatus = http.StatusNotFound
				f.modelSwitchBody = agentChatLocationNotFoundBodyWithDirectory
			},
			code:    ErrCodeAgentSessionNotFound,
			message: "OpenCode session ses_chat not found",
		},
		{
			name:    "upstream error",
			setup:   func(f *fakeAgentChatSendOpenCode) { f.modelSwitchStatus = http.StatusInternalServerError },
			code:    ErrCodeAgentChatFailed,
			message: "OpenCode model switch request returned status 500",
		},
		{
			name: "non-204 ok",
			setup: func(f *fakeAgentChatSendOpenCode) {
				f.modelSwitchStatus = http.StatusOK
				f.modelSwitchBody = `{"data":{"ok":true}}`
			},
			code:    ErrCodeAgentChatFailed,
			message: "OpenCode model switch request returned status 200",
		},
		{
			name: "malformed non-204 response",
			setup: func(f *fakeAgentChatSendOpenCode) {
				f.modelSwitchStatus = http.StatusOK
				f.modelSwitchBody = "{not json"
			},
			code:    ErrCodeAgentChatFailed,
			message: "OpenCode model switch request returned status 200",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *fakeAgentChatSendOpenCode) {
				reset(f)
				c.setup(f)
			})
			_, err := SwitchAgentChatModel(rail, db, "ses_chat", "openai", "gpt-4")
			assertAgentChatCodedError(t, err, c.code, c.message)
			requests := oc.snapshot()
			if len(requests) != 1 || requests[0].Method != http.MethodPost || requests[0].Path != "/api/session/ses_chat/model" {
				t.Fatalf("requests = %v, want one POST /api/session/ses_chat/model", agentChatSendRequestTargets(requests))
			}
		})
	}

	oc.set(reset)
	missingHome := t.TempDir()
	t.Setenv("HOME", missingHome)
	if _, err := SwitchAgentChatModel(rail, db, "ses_chat", "openai", "gpt-4"); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
	}
	closed := newFakeAgentChatSendOpenCode(t)
	closed.server.Close()
	writeServiceFile(t, missingHome, closed.server.URL, closed.password)
	if _, err := SwitchAgentChatModel(rail, db, "ses_chat", "openai", "gpt-4"); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
		t.Fatalf("unreachable service err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
	}
}

func TestNewChatFirstMessageModelsStaysOrdinaryPrompt(t *testing.T) {
	rail, db, launcher, oc, _ := newFirstMessageFixture(t)
	launcher.newWindowID = "@15"
	res, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "  /models  ", MessageId: "msg_models_first"}, launcher)
	if err != nil {
		t.Fatalf("NewChat /models: %v", err)
	}
	if res.MessageId != "msg_admitted" || res.MessageErrorCode != "" || res.MessageError != "" {
		t.Fatalf("result = %+v, want delivered prompt msg_admitted and no errors", res)
	}
	requests, _ := oc.snapshot()
	if len(requests) != 3 {
		t.Fatalf("requests = %+v, want session create, session read and prompt", requests)
	}
	for _, req := range requests {
		if req.Path == "/api/model" || req.Path == "/api/provider" || strings.HasSuffix(req.Path, "/model") {
			t.Fatalf("requests = %+v, must not read models for New Chat first message", requests)
		}
	}
	req := requests[2]
	if req.Path != "/api/session/"+res.SessionId+"/prompt" {
		t.Fatalf("prompt request = %+v, want /api/session/%s/prompt", req, res.SessionId)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(req.Body), &payload); err != nil {
		t.Fatalf("decode prompt body %q: %v", req.Body, err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n/models" || payload["id"] != "msg_models_first" ||
		payload["delivery"] != "steer" || payload["resume"] != true || len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want builtin prefix then /models with client id, steer and resume", payload)
	}
}
