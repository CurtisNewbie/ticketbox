// Seam: web HTTP handlers — GET /ticket/agent-chats/commands through the miso gin router with a
// temporary SQLite database and fake opencode service installed through HOME's service.json.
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

type agentChatCommandsData struct {
	SessionId string `json:"sessionId"`
	Commands  []struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	} `json:"commands"`
}

func TestAgentChatCommandsEndpointMergesSortsDedupesAndScopesCommands(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_commands")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_commands", Directory: "  /dir-commands  "}}
		f.commandsByDir = map[string][]map[string]any{
			"/dir-commands": {
				{"name": "zeta", "description": "Zeta command"},
				{"name": "compact", "description": "upstream compact"},
				{"name": "models", "description": "upstream models"},
				{"name": "redo", "description": "upstream redo"},
				{"name": "undo", "description": "upstream undo"},
				{"name": "  ", "description": "blank name"},
				{"name": "", "description": "empty name"},
				{"name": "Beta"},
				{"name": "alpha"},
				{"name": "Alpha"},
				{"name": "gamma", "description": ""},
				{"name": "review", "description": "Review changes"},
				{"name": "review", "description": "Review changes"},
				{"name": "/slash", "description": "Slash prefixed"},
			},
			"/other-dir": {{"name": "other-dir-command"}},
		}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands?sessionId=%20ses_web_commands%20", "")
	resp := decodeResp[agentChatCommandsData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/commands: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_commands" {
		t.Fatalf("sessionId = %q, want trimmed ses_web_commands", resp.Data.SessionId)
	}
	gotNames := make([]string, 0, len(resp.Data.Commands))
	descriptions := map[string]*string{}
	for _, cmd := range resp.Data.Commands {
		gotNames = append(gotNames, cmd.Name)
		descriptions[cmd.Name] = cmd.Description
	}
	wantNames := []string{"Alpha", "alpha", "Beta", "compact", "gamma", "models", "redo", "review", "slash", "undo", "zeta"}
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("command names = %v, want %v", gotNames, wantNames)
	}
	for _, local := range []string{"compact", "models", "redo", "undo"} {
		if desc := descriptions[local]; desc != nil {
			t.Fatalf("%s description = %q, want local %s without description", local, *desc, local)
		}
	}
	if desc := descriptions["gamma"]; desc == nil || *desc != "" {
		t.Fatalf("gamma description = %v, want present empty string", desc)
	}
	if desc := descriptions["review"]; desc == nil || *desc != "Review changes" {
		t.Fatalf("review description = %v, want Review changes", desc)
	}
	if desc := descriptions["slash"]; desc == nil || *desc != "Slash prefixed" {
		t.Fatalf("slash description = %v, want Slash prefixed", desc)
	}
	if desc := descriptions["zeta"]; desc == nil || *desc != "Zeta command" {
		t.Fatalf("zeta description = %v, want Zeta command", desc)
	}
	for _, name := range []string{"Alpha", "alpha", "Beta"} {
		if desc := descriptions[name]; desc != nil {
			t.Fatalf("%s description = %q, want absent", name, *desc)
		}
	}
	if !strings.Contains(raw.Body.String(), `"commands":[`) {
		t.Fatalf("response body = %s, want commands array", raw.Body.String())
	}
	var wire struct {
		Data struct {
			Commands []map[string]json.RawMessage `json:"commands"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw.Body.Bytes(), &wire); err != nil {
		t.Fatalf("decode raw command response %s: %v", raw.Body.String(), err)
	}
	hasDescription := map[string]bool{}
	rawDescriptions := map[string]string{}
	for _, cmd := range wire.Data.Commands {
		var name string
		if err := json.Unmarshal(cmd["name"], &name); err != nil {
			t.Fatalf("decode command name %s: %v", string(cmd["name"]), err)
		}
		if desc, ok := cmd["description"]; ok {
			hasDescription[name] = true
			rawDescriptions[name] = string(desc)
		}
	}
	for _, name := range []string{"compact", "models", "redo", "undo", "Alpha", "alpha", "Beta"} {
		if hasDescription[name] {
			t.Fatalf("%s wire response has description %s, want absent", name, rawDescriptions[name])
		}
	}
	if got := rawDescriptions["gamma"]; got != `""` {
		t.Fatalf("gamma wire description = %s, want present empty string", got)
	}
	if got := rawDescriptions["review"]; got != `"Review changes"` {
		t.Fatalf("review wire description = %s, want supplied description", got)
	}

	oc.mu.Lock()
	reads := append([]webFakeOpenCodeReadRequest(nil), oc.readRequests...)
	oc.mu.Unlock()
	if len(reads) != 2 {
		t.Fatalf("upstream reads = %+v, want session read then command-list read", reads)
	}
	for i, req := range reads {
		if req.Method != http.MethodGet || !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("upstream read %d = %+v, want GET with opencode basic auth", i, req)
		}
	}
	if reads[0].Path != "/api/session/ses_web_commands" || reads[0].RawQuery != "" {
		t.Fatalf("session read = %+v, want /api/session/ses_web_commands without query", reads[0])
	}
	if reads[1].Path != "/api/command" || reads[1].Directory != "/dir-commands" {
		t.Fatalf("command-list read = %+v, want /api/command scoped to /dir-commands", reads[1])
	}
	query, err := url.ParseQuery(reads[1].RawQuery)
	if err != nil {
		t.Fatalf("parse command-list query %q: %v", reads[1].RawQuery, err)
	}
	if len(query) != 1 || query.Get("location[directory]") != "/dir-commands" {
		t.Fatalf("command-list query = %v, want only location[directory]=/dir-commands", query)
	}
}

func TestAgentChatCommandsEndpointOmitsEmptyLocationAndReturnsLocalCommands(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_commands_empty")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_commands_empty", Directory: "   "}}
		f.commandsByDir = map[string][]map[string]any{
			"/other-dir": {{"name": "other-dir-command"}},
		}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands?sessionId=ses_web_commands_empty", "")
	resp := decodeResp[agentChatCommandsData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/commands: %+v", resp)
	}
	if resp.Data.SessionId != "ses_web_commands_empty" {
		t.Fatalf("sessionId = %q, want ses_web_commands_empty", resp.Data.SessionId)
	}
	if len(resp.Data.Commands) != 4 ||
		resp.Data.Commands[0].Name != "compact" || resp.Data.Commands[0].Description != nil ||
		resp.Data.Commands[1].Name != "models" || resp.Data.Commands[1].Description != nil ||
		resp.Data.Commands[2].Name != "redo" || resp.Data.Commands[2].Description != nil ||
		resp.Data.Commands[3].Name != "undo" || resp.Data.Commands[3].Description != nil {
		t.Fatalf("commands = %+v, want compact, models, redo and undo without descriptions", resp.Data.Commands)
	}
	if strings.Contains(raw.Body.String(), `"description"`) {
		t.Fatalf("response body = %s, want no description for local commands", raw.Body.String())
	}

	oc.mu.Lock()
	reads := append([]webFakeOpenCodeReadRequest(nil), oc.readRequests...)
	oc.mu.Unlock()
	if len(reads) != 2 {
		t.Fatalf("upstream reads = %+v, want session read then command-list read", reads)
	}
	for i, req := range reads {
		if req.Method != http.MethodGet || !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("upstream read %d = %+v, want GET with opencode basic auth", i, req)
		}
	}
	if reads[1].Path != "/api/command" || reads[1].RawQuery != "" || reads[1].Directory != "" {
		t.Fatalf("command-list read = %+v, want /api/command without location query", reads[1])
	}
}

func TestAgentChatCommandsEndpointFailureCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedWebAgentChat(t, "ses_web_commands_fail")
	reset := func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_commands_fail", Directory: "/dir-fail"}}
		f.commandsByDir = map[string][]map[string]any{"/dir-fail": {{"name": "review"}}}
		f.sessionGetStatus = 0
		f.sessionBody = ""
		f.commandStatus = 0
		f.commandBody = ""
		f.readRequests = nil
	}
	oc.set(reset)

	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands", "")); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("missing sessionId = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands?sessionId=%20%20", "")); !resp.Error || resp.ErrorCode != spawn.ErrCodeValidationFailed {
		t.Fatalf("blank sessionId = %+v, want %s", resp, spawn.ErrCodeValidationFailed)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands?sessionId=ses_web_commands_unknown", "")); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("unknown chat = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
	oc.mu.Lock()
	if n := len(oc.readRequests); n != 0 {
		oc.mu.Unlock()
		t.Fatalf("upstream reads before valid session = %d, want 0", n)
	}
	oc.mu.Unlock()

	cases := []struct {
		name      string
		setup     func(*webFakeOpenCode)
		code      string
		wantReads int
	}{
		{name: "session auth rejected", setup: func(f *webFakeOpenCode) { f.sessionGetStatus = http.StatusUnauthorized }, code: spawn.ErrCodeAgentServiceUnavailable, wantReads: 1},
		{name: "session not found", setup: func(f *webFakeOpenCode) { f.sessionGetStatus = http.StatusNotFound }, code: spawn.ErrCodeAgentSessionNotFound, wantReads: 1},
		{name: "session upstream error", setup: func(f *webFakeOpenCode) { f.sessionGetStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentChatFailed, wantReads: 1},
		{name: "session malformed response", setup: func(f *webFakeOpenCode) { f.sessionBody = "{not json" }, code: spawn.ErrCodeAgentChatFailed, wantReads: 1},
		{name: "session missing data", setup: func(f *webFakeOpenCode) { f.sessionBody = `{"data":null}` }, code: spawn.ErrCodeAgentChatFailed, wantReads: 1},
		{name: "command auth rejected", setup: func(f *webFakeOpenCode) { f.commandStatus = http.StatusUnauthorized }, code: spawn.ErrCodeAgentServiceUnavailable, wantReads: 2},
		{name: "command not found", setup: func(f *webFakeOpenCode) { f.commandStatus = http.StatusNotFound }, code: spawn.ErrCodeAgentChatFailed, wantReads: 2},
		{name: "command upstream error", setup: func(f *webFakeOpenCode) { f.commandStatus = http.StatusInternalServerError }, code: spawn.ErrCodeAgentChatFailed, wantReads: 2},
		{name: "command malformed response", setup: func(f *webFakeOpenCode) { f.commandBody = "{not json" }, code: spawn.ErrCodeAgentChatFailed, wantReads: 2},
		{name: "command missing data", setup: func(f *webFakeOpenCode) { f.commandBody = `{"data":null}` }, code: spawn.ErrCodeAgentChatFailed, wantReads: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oc.set(func(f *webFakeOpenCode) {
				reset(f)
				c.setup(f)
			})
			raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands?sessionId=ses_web_commands_fail", "")
			resp := decodeResp[any](t, raw)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
			if strings.Contains(raw.Body.String(), "compact") {
				t.Fatalf("failure response must not include partial commands: %s", raw.Body.String())
			}
			oc.mu.Lock()
			readCount := len(oc.readRequests)
			oc.mu.Unlock()
			if readCount != c.wantReads {
				t.Fatalf("upstream reads = %d, want %d with no retry", readCount, c.wantReads)
			}
		})
	}

	oc.set(reset)
	if err := removeWebServiceFile(); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands?sessionId=ses_web_commands_fail", "")); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("missing service file = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}

	closed := newWebFakeOpenCode(t)
	closed.server.Close()
	installWebServiceFile(t, closed)
	if resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/commands?sessionId=ses_web_commands_fail", "")); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentServiceUnavailable {
		t.Fatalf("connection refused = %+v, want %s", resp, spawn.ErrCodeAgentServiceUnavailable)
	}
}
