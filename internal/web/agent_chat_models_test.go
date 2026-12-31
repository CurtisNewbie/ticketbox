// Seam: web HTTP handlers — POST /ticket/agent-chats/messages /models modelPicker and
// POST /ticket/agent-chats/model through the miso gin router with a temporary SQLite database and
// fake opencode service installed through HOME's service.json.
package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type webWireAgentChatModel struct {
	ProviderId   string `json:"providerId"`
	ProviderName string `json:"providerName"`
	ModelId      string `json:"modelId"`
	Name         string `json:"name"`
}

type webWireAgentChatModelRef struct {
	ProviderId string `json:"providerId"`
	ModelId    string `json:"modelId"`
}

type webAgentChatSendModelsData struct {
	SessionId   string `json:"sessionId"`
	MessageId   string `json:"messageId"`
	ModelPicker *struct {
		Query   string                    `json:"query"`
		Current *webWireAgentChatModelRef `json:"current"`
		Models  []webWireAgentChatModel   `json:"models"`
	} `json:"modelPicker"`
}

func TestAgentChatSendEndpointReturnsModelPickerOnlyForModels(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_models")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{
			ID:        "ses_web_models",
			Directory: "/dir-web-models",
			Model:     map[string]any{"id": "gpt-4", "providerID": "openai", "variant": "high"},
			Revert:    map[string]any{"messageID": "msg_rev", "files": []any{}},
		}}
		f.models = []map[string]any{
			{"id": "opencode-m", "providerID": "opencode", "name": "Opencode M", "status": "active"},
			{"id": "gpt-5-nano", "providerID": "opencode", "name": "Nano", "status": "active"},
			{"id": "old", "providerID": "openai", "name": "Old", "status": "deprecated"},
			{"id": "gpt-4", "providerID": "openai", "name": "GPT 4", "status": "active"},
		}
		f.providers = []map[string]any{
			{"id": "openai", "name": "OpenAI"},
			{"id": "opencode", "name": "OpenCode"},
		}
	})

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":" ses_web_models ","text":" /models   gpt  "}`)
	resp := decodeResp[webAgentChatSendModelsData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/messages /models: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_models" || resp.Data.MessageId != "" {
		t.Fatalf("send result = %+v, want sessionId ses_web_models with empty messageId", resp.Data)
	}
	if resp.Data.ModelPicker == nil {
		t.Fatalf("response body = %s, want modelPicker", raw.Body.String())
	}
	if resp.Data.ModelPicker.Query != "gpt" {
		t.Fatalf("modelPicker query = %q, want trimmed gpt", resp.Data.ModelPicker.Query)
	}
	wantCurrent := &webWireAgentChatModelRef{ProviderId: "openai", ModelId: "gpt-4"}
	if resp.Data.ModelPicker.Current == nil || *resp.Data.ModelPicker.Current != *wantCurrent {
		t.Fatalf("modelPicker current = %+v, want openai/gpt-4", resp.Data.ModelPicker.Current)
	}
	wantModels := []webWireAgentChatModel{
		{ProviderId: "opencode", ProviderName: "OpenCode", ModelId: "opencode-m", Name: "Opencode M"},
		{ProviderId: "openai", ProviderName: "OpenAI", ModelId: "gpt-4", Name: "GPT 4"},
	}
	if !slices.Equal(resp.Data.ModelPicker.Models, wantModels) {
		t.Fatalf("modelPicker models = %+v, want %+v", resp.Data.ModelPicker.Models, wantModels)
	}

	oc.mu.Lock()
	reads := append([]webFakeOpenCodeReadRequest(nil), oc.readRequests...)
	prompts := append([]webFakeOpenCodePromptRequest(nil), oc.promptRequests...)
	compacts := append([]webFakeOpenCodeCompactRequest(nil), oc.compactRequests...)
	commands := append([]webFakeOpenCodePromptRequest(nil), oc.commandRequests...)
	reverts := append([]webFakeOpenCodeRevertRequest(nil), oc.revertRequests...)
	switches := append([]webFakeOpenCodeModelSwitchRequest(nil), oc.modelSwitchRequests...)
	oc.mu.Unlock()
	if len(reads) != 3 {
		t.Fatalf("reads = %+v, want session, model and provider reads", reads)
	}
	wantReads := []struct {
		path string
		dir  string
	}{
		{"/api/session/ses_web_models", ""},
		{"/api/model", "/dir-web-models"},
		{"/api/provider", "/dir-web-models"},
	}
	for i, want := range wantReads {
		req := reads[i]
		if req.Method != http.MethodGet || req.Path != want.path || req.Directory != want.dir ||
			!req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("read %d = %+v, want GET %s directory %q with opencode basic auth", i, req, want.path, want.dir)
		}
		if want.dir == "" {
			if req.RawQuery != "" {
				t.Fatalf("read %d query = %q, want none", i, req.RawQuery)
			}
			continue
		}
		query, err := url.ParseQuery(req.RawQuery)
		if err != nil {
			t.Fatalf("parse read %d query %q: %v", i, req.RawQuery, err)
		}
		if len(query) != 1 || query.Get("location[directory]") != want.dir {
			t.Fatalf("read %d query = %v, want only location[directory]=%s", i, query, want.dir)
		}
	}
	if len(prompts) != 0 || len(compacts) != 0 || len(commands) != 0 || len(reverts) != 0 || len(switches) != 0 {
		t.Fatalf("other requests prompts=%d compacts=%d commands=%d reverts=%d switches=%d, want none",
			len(prompts), len(compacts), len(commands), len(reverts), len(switches))
	}
	var commandMessages int64
	if err := testDB.Table(ticket.TableAgentChatCommandMessage).Count(&commandMessages).Error; err != nil {
		t.Fatalf("count command messages: %v", err)
	}
	if commandMessages != 0 {
		t.Fatalf("command messages = %d, want 0", commandMessages)
	}
}

func assertNoModelPickerKey(t *testing.T, body string) {
	t.Helper()
	var envelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatalf("decode response %s: %v", body, err)
	}
	if _, exists := envelope.Data["modelPicker"]; exists {
		t.Fatalf("response = %s, want omitted modelPicker", body)
	}
}

func TestAgentChatSendEndpointOmitsModelPickerForOtherSends(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_models_other")
	markWebAgentChatHinted(t, "ses_web_models_other")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_models_other", Directory: "/dir-other"}}
	})

	reset := func(f *webFakeOpenCode) {
		f.promptRequests = nil
		f.compactRequests = nil
		f.commandRequests = nil
		f.revertRequests = nil
		f.modelSwitchRequests = nil
		f.readRequests = nil
		f.modelsBody = ""
		f.providerBody = ""
	}
	oc.set(reset)

	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_models_other","text":"hello"}`)
	if resp := decodeResp[webAgentChatSendModelsData](t, raw); resp.Error || resp.Data.ModelPicker != nil {
		t.Fatalf("plain send = %+v, want success without modelPicker", resp)
	}
	assertNoModelPickerKey(t, raw.Body.String())
	oc.mu.Lock()
	if len(oc.promptRequests) != 1 || len(oc.readRequests) != 1 {
		t.Fatalf("plain send requests prompts=%d reads=%d, want one prompt and session read", len(oc.promptRequests), len(oc.readRequests))
	}
	oc.mu.Unlock()

	oc.set(reset)
	oc.set(func(f *webFakeOpenCode) { f.readRequests = nil })
	raw = serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_models_other","text":"/compact"}`)
	if resp := decodeResp[webAgentChatSendModelsData](t, raw); resp.Error || resp.Data.ModelPicker != nil {
		t.Fatalf("compact send = %+v, want success without modelPicker", resp)
	}
	assertNoModelPickerKey(t, raw.Body.String())
	oc.mu.Lock()
	if len(oc.compactRequests) != 1 {
		t.Fatalf("compact requests = %d, want 1", len(oc.compactRequests))
	}
	oc.mu.Unlock()

	oc.set(func(f *webFakeOpenCode) {
		f.compactRequests = nil
		f.readRequests = nil
		f.commandRequests = nil
	})
	raw = serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_web_models_other","text":"/review main"}`)
	if resp := decodeResp[webAgentChatSendModelsData](t, raw); resp.Error || resp.Data.ModelPicker != nil {
		t.Fatalf("command send = %+v, want success without modelPicker", resp)
	}
	assertNoModelPickerKey(t, raw.Body.String())
	oc.mu.Lock()
	if len(oc.commandRequests) != 1 {
		t.Fatalf("command requests = %d, want 1", len(oc.commandRequests))
	}
	oc.mu.Unlock()

	img := uploadTestImage(t, engine, "models-web.png", testPNG())
	body, err := json.Marshal(map[string]any{
		"sessionId": "ses_web_models_other",
		"text":      "/models",
		"imageIds":  []string{img.Id},
	})
	if err != nil {
		t.Fatalf("marshal image send: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.promptRequests = nil
		f.readRequests = nil
		f.commandRequests = nil
	})
	raw = serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages", string(body))
	if resp := decodeResp[webAgentChatSendModelsData](t, raw); resp.Error || resp.Data.ModelPicker != nil {
		t.Fatalf("image /models send = %+v, want prompt success without modelPicker", resp)
	}
	assertNoModelPickerKey(t, raw.Body.String())
	oc.mu.Lock()
	if len(oc.promptRequests) != 1 {
		t.Fatalf("image /models prompt requests = %d, want 1", len(oc.promptRequests))
	}
	for _, req := range oc.readRequests {
		if req.Path == "/api/model" || req.Path == "/api/provider" {
			t.Fatalf("image /models reads = %+v, must not read model catalog", oc.readRequests)
		}
	}
	oc.mu.Unlock()
}

func TestAgentChatModelSwitchEndpointTrimsForwardsAndMapsFailures(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_model_switch")

	reset := func(f *webFakeOpenCode) {
		f.modelSwitchStatus = 0
		f.modelSwitchBody = ""
		f.modelSwitchRequests = nil
		f.promptRequests = nil
		f.readRequests = nil
	}
	oc.set(reset)

	type switchData struct {
		SessionId  string `json:"sessionId"`
		ProviderId string `json:"providerId"`
		ModelId    string `json:"modelId"`
	}
	raw := serve(t, engine, http.MethodPost, "/ticket/agent-chats/model",
		`{"sessionId":" ses_web_model_switch ","providerId":" openai ","modelId":" gpt-4 "}`)
	resp := decodeResp[switchData](t, raw)
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/model: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_model_switch" || resp.Data.ProviderId != "openai" || resp.Data.ModelId != "gpt-4" {
		t.Fatalf("switch result = %+v, want trimmed sessionId ses_web_model_switch providerId openai modelId gpt-4", resp.Data)
	}
	oc.mu.Lock()
	switches := append([]webFakeOpenCodeModelSwitchRequest(nil), oc.modelSwitchRequests...)
	prompts := len(oc.promptRequests)
	reads := len(oc.readRequests)
	oc.mu.Unlock()
	if len(switches) != 1 {
		t.Fatalf("switch requests = %+v, want one", switches)
	}
	req := switches[0]
	if req.Path != "/api/session/ses_web_model_switch/model" || req.RawQuery != "" || !req.AuthOK ||
		req.Username != "opencode" || req.Password != oc.password {
		t.Fatalf("switch request = %+v, want authenticated POST /api/session/ses_web_model_switch/model without query", req)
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
	if prompts != 0 || reads != 0 {
		t.Fatalf("switch side requests prompts=%d reads=%d, want none", prompts, reads)
	}

	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/model", `{"sessionId":" ","providerId":"openai","modelId":"gpt-4"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank session = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/model", `{"sessionId":"ses_web_model_switch","providerId":" ","modelId":"gpt-4"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank provider = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/model", `{"sessionId":"ses_web_model_switch","providerId":"openai","modelId":" "}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank model = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/model", `{"sessionId":"ses_missing","providerId":"openai","modelId":"gpt-4"}`)); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
	oc.mu.Lock()
	if n := len(oc.modelSwitchRequests); n != 1 {
		oc.mu.Unlock()
		t.Fatalf("switch requests before valid switch = %d, want 1", n)
	}
	oc.mu.Unlock()

	cases := []struct {
		name  string
		setup func(*webFakeOpenCode)
		code  string
	}{
		{name: "auth rejected", setup: func(f *webFakeOpenCode) { f.modelSwitchStatus = http.StatusUnauthorized }, code: spawn.ErrCodeAgentServiceUnavailable},
		{name: "session not found", setup: func(f *webFakeOpenCode) {
			f.modelSwitchStatus = http.StatusNotFound
			f.modelSwitchBody = `{"_tag":"SessionNotFoundError","sessionID":"ses_web_model_switch","message":"Session not found: ses_web_model_switch"}`
		}, code: spawn.ErrCodeAgentSessionNotFound},
		{name: "upstream error", setup: func(f *webFakeOpenCode) { f.modelSwitchStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentChatFailed},
		{name: "non-204 ok", setup: func(f *webFakeOpenCode) {
			f.modelSwitchStatus = http.StatusOK
			f.modelSwitchBody = `{"data":{"ok":true}}`
		}, code: spawn.ErrCodeAgentChatFailed},
		{name: "malformed non-204 response", setup: func(f *webFakeOpenCode) {
			f.modelSwitchStatus = http.StatusOK
			f.modelSwitchBody = "{not json"
		}, code: spawn.ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				reset(f)
				c.setup(f)
			})
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/model",
				`{"sessionId":"ses_web_model_switch","providerId":"openai","modelId":"gpt-4"}`))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
			oc.mu.Lock()
			count := len(oc.modelSwitchRequests)
			oc.mu.Unlock()
			if count != 1 {
				t.Fatalf("switch requests = %d, want 1", count)
			}
		})
	}

	oc.set(reset)
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/model",
		`{"sessionId":"ses_web_model_switch","providerId":"openai","modelId":"gpt-4"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}
	closed := newWebFakeOpenCode(t)
	closed.server.Close()
	installWebServiceFile(t, closed)
	if resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/model",
		`{"sessionId":"ses_web_model_switch","providerId":"openai","modelId":"gpt-4"}`)); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("connection refused = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}
	if strings.Contains(raw.Body.String(), `"providerId":"openai","modelId":"gpt-4"`) == false {
		t.Fatalf("success response = %s, want trimmed ids", raw.Body.String())
	}
}
