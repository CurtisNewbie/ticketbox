// Seam: web HTTP handlers — POST /ticket/agent-chats/new through the miso gin router with
// temporary SQLite, the shared spawn rig, the fake tmux launcher and the fake OpenCode service.
package web

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

var newAgentChatSessionIdPattern = regexp.MustCompile(`^ses_[a-z2-7]{26}$`)

const wantBuiltinTicketboxPrompt = "This session is initiated by Ticketbox. Follow the ticketbox skill to manage the session conversation. When you create or use a worktree, or modify another repository, report its directory to Ticketbox with the ticketbox skill so Branch diff can include it."

func writeAgentChatServiceFile(t *testing.T, home, url, password string) {
	t.Helper()
	path := filepath.Join(home, ".local", "state", "opencode", "service.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir service dir: %v", err)
	}
	payload, err := json.Marshal(map[string]any{"url": url, "password": password, "pid": 4321})
	if err != nil {
		t.Fatalf("marshal service file: %v", err)
	}
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatalf("write service file: %v", err)
	}
}

func promptRequestsForSession(oc *webFakeOpenCode, sessionId string) []webFakeOpenCodePromptRequest {
	oc.mu.Lock()
	defer oc.mu.Unlock()
	result := make([]webFakeOpenCodePromptRequest, 0)
	for _, req := range oc.promptRequests {
		if req.SessionId == sessionId {
			result = append(result, req)
		}
	}
	return result
}

func TestAgentChatNewEndpointLaunchesAndProjectsHomeEntry(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	workDir := t.TempDir()
	createSpawnHomeOption(t, engine, "Ticketbox", workDir, "extra spawn prompt")
	launcher.sessions = []spawn.Session{
		{Name: "older", Activity: 100, LastAttached: 50, Created: 10},
		{Name: "newest", Activity: 200, LastAttached: 20, Created: 5},
		{Name: "middle", Activity: 150, LastAttached: 90, Created: 20},
	}
	launcher.windowId = "@new"

	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"  TICKETBOX  ","text":"  Hello first  ","messageId":"  msg_client_1  "}`))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new: %+v", resp)
	}
	res := resp.Data
	if !newAgentChatSessionIdPattern.MatchString(res.SessionId) {
		t.Fatalf("sessionId = %q, want ses_ plus 26 lowercase base32 chars", res.SessionId)
	}
	wantWindowName := "Ticketbox-" + res.SessionId[len(res.SessionId)-8:]
	if res.Agent != "opencode" || res.Home != "Ticketbox" || res.TmuxSession != "newest" ||
		res.WindowName != wantWindowName || res.MessageId != "msg_web_admitted" ||
		res.MessageErrorCode != "" || res.MessageError != "" ||
		res.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\nHello first" {
		t.Fatalf("response = %+v, want launched chat with delivered message msg_web_admitted, no errors and composed messageText", res)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.WorkDir != workDir || w.Session != "newest" || w.WindowName != wantWindowName {
		t.Fatalf("window = %+v, want workdir %q session newest window %q", w, workDir, wantWindowName)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + res.SessionId,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q without a prompt", w.Env, wantEnv)
	}
	if strings.Contains(w.Command, "--prompt") || strings.Contains(w.Command, "extra spawn prompt") {
		t.Fatalf("window command = %q, must not pass a prompt", w.Command)
	}
	prompts := promptRequestsForSession(oc, res.SessionId)
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one", prompts)
	}
	prompt := prompts[0]
	if !prompt.AuthOK || prompt.Username != "opencode" || prompt.Password != oc.password {
		t.Fatalf("prompt auth = %q/%q ok=%v, want opencode/%q", prompt.Username, prompt.Password, prompt.AuthOK, oc.password)
	}
	var payload map[string]any
	if err := json.Unmarshal(prompt.Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(prompt.Body), err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\nHello first" || payload["id"] != "msg_client_1" ||
		payload["delivery"] != "steer" || payload["resume"] != true || len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want builtin prefix, extra prompt then trimmed text with client id, steer and resume", payload)
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "newest", WindowId: "@new", WindowName: wantWindowName}}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, res.SessionId)
	if chat == nil {
		t.Fatalf("chats = %+v, missing %s", list.Data.Chats, res.SessionId)
	}
	if chat.Home != "Ticketbox" || !chat.HomeAttached || chat.SessionName != wantWindowName {
		t.Fatalf("chat = %+v, want home Ticketbox attached with session name %q", chat, wantWindowName)
	}
	if chat.AttachedTicketIds == nil || len(chat.AttachedTicketIds) != 0 {
		t.Fatalf("attachedTicketIds = %#v, want empty array", chat.AttachedTicketIds)
	}

	entry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		"/ticket/agent-chats/entry?sessionId="+res.SessionId, ""))
	if entry.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v", entry)
	}
	if entry.Data.Chat.Home != "Ticketbox" || !entry.Data.Chat.HomeAttached || entry.Data.Chat.SessionName != wantWindowName {
		t.Fatalf("entry = %+v, want home Ticketbox attached with session name %q", entry.Data.Chat, wantWindowName)
	}
}

func TestAgentChatNewEndpointDeliversImageFirstMessageAndDeletesStagedImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "extra spawn prompt")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@img"
	first := uploadTestImage(t, engine, "first.png", testPNG())
	second := uploadTestImage(t, engine, "second.jpg", testJPEG())

	body, err := json.Marshal(map[string]any{
		"home":      "ticketbox",
		"text":      "  /compact  ",
		"imageIds":  []string{second.Id, first.Id},
		"messageId": "msg_img_1",
	})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", string(body)))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new with images: %+v", resp)
	}
	if resp.Data.MessageId != "msg_web_admitted" || resp.Data.MessageErrorCode != "" || resp.Data.MessageError != "" ||
		resp.Data.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n/compact" {
		t.Fatalf("response = %+v, want delivered image prompt msg_web_admitted, composed messageText and no errors", resp.Data)
	}
	prompts := promptRequestsForSession(oc, resp.Data.SessionId)
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one", prompts)
	}
	var payload map[string]any
	if err := json.Unmarshal(prompts[0].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(prompts[0].Body), err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n/compact" || payload["id"] != "msg_img_1" || payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("prompt payload = %#v, want builtin prefix, extra prompt then /compact normal image prompt with client id", payload)
	}
	files, ok := payload["files"].([]any)
	if !ok || len(files) != 2 {
		t.Fatalf("prompt files = %#v, want two ordered files", payload["files"])
	}
	wantFiles := []struct {
		uri  string
		name string
	}{
		{"data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(testJPEG()), "second.jpg"},
		{"data:image/png;base64," + base64.StdEncoding.EncodeToString(testPNG()), "first.png"},
	}
	for i, want := range wantFiles {
		file, _ := files[i].(map[string]any)
		if file["uri"] != want.uri || file["name"] != want.name {
			t.Fatalf("prompt files[%d] = %#v, want uri %q name %q", i, file, want.uri, want.name)
		}
	}
	for _, id := range []string{first.Id, second.Id} {
		dl := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(id), ""))
		if !dl.Error || dl.ErrorCode != ticket.ErrCodeTicketImageNotFound {
			t.Fatalf("staged image %s after successful first message = %+v, want %s", id, dl, ticket.ErrCodeTicketImageNotFound)
		}
	}
}

func TestAgentChatNewEndpointDeliversImageOnlyFirstMessageWithComposedMessageText(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "extra spawn prompt")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@imgonly"
	img := uploadTestImage(t, engine, "only.png", testPNG())

	body, err := json.Marshal(map[string]any{
		"home":      "ticketbox",
		"imageIds":  []string{img.Id},
		"messageId": "msg_img_only",
	})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", string(body)))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new image-only: %+v", resp)
	}
	wantText := wantBuiltinTicketboxPrompt + "\n\nextra spawn prompt\n\n"
	if resp.Data.MessageId != "msg_web_admitted" || resp.Data.MessageErrorCode != "" || resp.Data.MessageError != "" ||
		resp.Data.MessageText != wantText {
		t.Fatalf("response = %+v, want delivered image-only prompt msg_web_admitted, composed messageText %q and no errors", resp.Data, wantText)
	}
	prompts := promptRequestsForSession(oc, resp.Data.SessionId)
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one", prompts)
	}
	var payload map[string]any
	if err := json.Unmarshal(prompts[0].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(prompts[0].Body), err)
	}
	if payload["text"] != wantText || payload["id"] != "msg_img_only" || payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("prompt payload = %#v, want composed image-only text with client id, steer and resume", payload)
	}
}

func TestAgentChatNewEndpointDeliversSlashCommandTextAsPrefixedPrompt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "extra spawn prompt")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@cmd"

	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"ticketbox","text":"  /review main...dev  ","messageId":"msg_ignored"}`))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new slash text: %+v", resp)
	}
	if resp.Data.MessageId != "msg_web_admitted" || resp.Data.MessageErrorCode != "" || resp.Data.MessageError != "" ||
		resp.Data.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n/review main...dev" {
		t.Fatalf("response = %+v, want delivered prompt msg_web_admitted, composed messageText and no errors", resp.Data)
	}
	oc.mu.Lock()
	commands := append([]webFakeOpenCodePromptRequest(nil), oc.commandRequests...)
	oc.mu.Unlock()
	if len(commands) != 0 {
		t.Fatalf("command requests = %+v, want none for slash-like first message", commands)
	}
	prompts := promptRequestsForSession(oc, resp.Data.SessionId)
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one", prompts)
	}
	var payload map[string]any
	if err := json.Unmarshal(prompts[0].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(prompts[0].Body), err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n/review main...dev" || payload["id"] != "msg_ignored" ||
		payload["delivery"] != "steer" || payload["resume"] != true || len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want builtin prefix, extra prompt then slash text with client id, steer and resume", payload)
	}
}

func TestAgentChatNewEndpointOmitsEmptyExtraPrompt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "   ")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@empty"

	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"ticketbox","text":"Hello"}`))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new with empty extra prompt: %+v", resp)
	}
	prompts := promptRequestsForSession(oc, resp.Data.SessionId)
	if len(prompts) != 1 {
		t.Fatalf("prompt requests = %+v, want one", prompts)
	}
	var payload map[string]any
	if err := json.Unmarshal(prompts[0].Body, &payload); err != nil {
		t.Fatalf("decode prompt payload %q: %v", string(prompts[0].Body), err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nHello" {
		t.Fatalf("prompt text = %#v, want builtin prompt then blank line then Hello", payload["text"])
	}
	if resp.Data.MessageText != wantBuiltinTicketboxPrompt+"\n\nHello" {
		t.Fatalf("response = %+v, want messageText builtin prompt then blank line then Hello", resp.Data)
	}
}

func TestAgentChatNewEndpointFailureCodesCreateNoWindowOrRow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createLegacyHomeOption(t, "EmptyPath", "   ", "")
	createLegacyHomeOption(t, "Relative", "relative/path", "")
	createSpawnHomeOption(t, engine, "Valid", t.TempDir(), "")
	fresh := uploadTestImage(t, engine, "fresh.png", testPNG())
	desc := uploadTestImage(t, engine, "desc.png", testPNG())
	if owner := createTicketWithImages(t, engine, "draft", []string{desc.Id}); owner.Error {
		t.Fatalf("create owner ticket: %+v", owner)
	}
	overBody, err := json.Marshal(map[string]any{"home": "Valid", "text": "hello", "imageIds": overLimitImageIds()})
	if err != nil {
		t.Fatalf("marshal over limit body: %v", err)
	}
	dupBody, err := json.Marshal(map[string]any{"home": "Valid", "text": "hello", "imageIds": []string{fresh.Id, fresh.Id}})
	if err != nil {
		t.Fatalf("marshal duplicate body: %v", err)
	}
	descBody, err := json.Marshal(map[string]any{"home": "Valid", "text": "hello", "imageIds": []string{desc.Id}})
	if err != nil {
		t.Fatalf("marshal attached image body: %v", err)
	}

	cases := []struct {
		name    string
		body    string
		service string
		prepare func(launcher *fakeLauncher, oc *webFakeOpenCode)
		code    string
		windows int
	}{
		{"blank home", `{"home":"   ","text":"hello"}`, "ok", nil, spawn.ErrCodeValidationFailed, 0},
		{"blank text", `{"home":"Valid","text":"   "}`, "ok", nil, spawn.ErrCodeValidationFailed, 0},
		{"invalid message id", `{"home":"Valid","text":"hello","messageId":"client_1"}`, "ok", nil, spawn.ErrCodeValidationFailed, 0},
		{"blank image id", `{"home":"Valid","text":"hello","imageIds":["   "]}`, "ok", nil, spawn.ErrCodeValidationFailed, 0},
		{"duplicate image id", string(dupBody), "ok", nil, spawn.ErrCodeValidationFailed, 0},
		{"over image limit", string(overBody), "ok", nil, spawn.ErrCodeValidationFailed, 0},
		{"unknown image id", `{"home":"Valid","text":"hello","imageIds":["20123456789ABCDEFGHJKMNPQR0"]}`, "ok", nil, ticket.ErrCodeTicketImageNotFound, 0},
		{"attached image", string(descBody), "ok", nil, spawn.ErrCodeValidationFailed, 0},
		{"missing home option", `{"home":"nowhere","text":"hello"}`, "ok", nil, spawn.ErrCodeHomeNotFound, 0},
		{"blank path", `{"home":"EmptyPath","text":"hello"}`, "ok", nil, spawn.ErrCodePathMissing, 0},
		{"relative path", `{"home":"Relative","text":"hello"}`, "ok", nil, spawn.ErrCodePathInvalid, 0},
		{"tmux unavailable", `{"home":"Valid","text":"hello"}`, "ok", func(launcher *fakeLauncher, oc *webFakeOpenCode) {
			launcher.tmuxErr = fmt.Errorf("tmux missing")
		}, spawn.ErrCodeTmuxUnavailable, 0},
		{"opencode unavailable", `{"home":"Valid","text":"hello"}`, "ok", func(launcher *fakeLauncher, oc *webFakeOpenCode) {
			launcher.opencodeErr = fmt.Errorf("opencode missing")
		}, spawn.ErrCodeOpencodeUnavailable, 0},
		{"no tmux session", `{"home":"Valid","text":"hello"}`, "ok", func(launcher *fakeLauncher, oc *webFakeOpenCode) {
			launcher.sessions = nil
		}, spawn.ErrCodeNoTmuxSession, 0},
		{"missing service file", `{"home":"Valid","text":"hello"}`, "missing", nil, spawn.ErrCodeAgentServiceUnavailable, 0},
		{"service auth rejected on create", `{"home":"Valid","text":"hello"}`, "wrong", nil, spawn.ErrCodeAgentServiceUnavailable, 0},
		{"session create failure", `{"home":"Valid","text":"hello"}`, "ok", func(launcher *fakeLauncher, oc *webFakeOpenCode) {
			oc.set(func(f *webFakeOpenCode) { f.createStatus = http.StatusInternalServerError })
		}, spawn.ErrCodeFailed, 0},
		{"window creation failure", `{"home":"Valid","text":"hello"}`, "ok", func(launcher *fakeLauncher, oc *webFakeOpenCode) {
			launcher.windowErr = fmt.Errorf("can't find session")
		}, spawn.ErrCodeFailed, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			launcher.tmuxErr = nil
			launcher.opencodeErr = nil
			launcher.listErr = nil
			launcher.windowErr = nil
			launcher.windows = nil
			launcher.killCalls = nil
			launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
			oc := newWebFakeOpenCode(t)
			switch c.service {
			case "ok":
				installWebServiceFile(t, oc)
			case "missing":
				t.Setenv("HOME", t.TempDir())
			case "wrong":
				home := t.TempDir()
				t.Setenv("HOME", home)
				writeAgentChatServiceFile(t, home, oc.server.URL, "wrong-password")
			}
			if c.prepare != nil {
				c.prepare(launcher, oc)
			}
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", c.body))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
			if resp.Data != nil {
				t.Fatalf("error response data = %+v, want no launch response with messageText", resp.Data)
			}
			if resp.Msg == "" {
				t.Fatal("error response has no msg")
			}
			if len(launcher.windows) != c.windows {
				t.Fatalf("window attempts = %d, want %d", len(launcher.windows), c.windows)
			}
			if len(launcher.killCalls) != 0 {
				t.Fatalf("kill calls = %v, want none", launcher.killCalls)
			}
			list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
			if list.Error || len(list.Data.Chats) != 0 {
				t.Fatalf("chats = %+v, want none", list)
			}
			if rec := serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(fresh.Id), ""); rec.Code != http.StatusOK {
				t.Fatalf("fresh image status after rejected request = %d, want 200", rec.Code)
			}
		})
	}
}

func TestAgentChatNewEndpointDeliveryFailureReturnsPartialSuccessAndKeepsChat(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@partial"
	oc.set(func(f *webFakeOpenCode) { f.promptStatus = http.StatusInternalServerError })
	img := uploadTestImage(t, engine, "kept.png", testPNG())

	body, err := json.Marshal(map[string]any{
		"home": "ticketbox", "text": "hello", "imageIds": []string{img.Id}, "messageId": "msg_client_1",
	})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new", string(body)))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new partial delivery failure: %+v", resp)
	}
	res := resp.Data
	if !newAgentChatSessionIdPattern.MatchString(res.SessionId) || res.Agent != "opencode" ||
		res.Home != "Ticketbox" || res.TmuxSession != "dev" || res.WindowName == "" {
		t.Fatalf("response = %+v, want launch fields kept", res)
	}
	if res.MessageId != "" || res.MessageErrorCode != spawn.ErrCodeAgentSendFailed || res.MessageError == "" ||
		res.MessageText != wantBuiltinTicketboxPrompt+"\n\nhello" {
		t.Fatalf("response = %+v, want empty messageId, composed messageText and delivery error fields", res)
	}
	if len(launcher.windows) != 1 || len(launcher.killCalls) != 0 {
		t.Fatalf("windows/kills = %d/%v, want window kept and no kill", len(launcher.windows), launcher.killCalls)
	}
	if rec := serve(t, engine, http.MethodGet, "/ticket/image?id="+url.QueryEscape(img.Id), ""); rec.Code != http.StatusOK {
		t.Fatalf("staged image status after failed delivery = %d, want 200", rec.Code)
	}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@partial", WindowName: res.WindowName}}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", list)
	}
	chat := findAgentChat(list.Data.Chats, res.SessionId)
	if chat == nil || chat.Home != "Ticketbox" || !chat.HomeAttached || chat.SessionName != res.WindowName {
		t.Fatalf("launched chat after delivery failure = %+v, want home-attached row kept", chat)
	}
}

func TestAgentChatNewEndpointResolvesHomeOptionAtSendTime(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	firstDir := t.TempDir()
	secondDir := t.TempDir()
	option := createSpawnHomeOption(t, engine, "Ticketbox", firstDir, "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@edit"

	update := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"Ticketbox","absolutePath":%q}`, option.ID, secondDir)))
	if update.Error {
		t.Fatalf("edit Home Option path: %+v", update)
	}
	resp := decodeResp[spawn.NewChatResult](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"  ticketbox  ","text":"hello"}`))
	if resp.Error {
		t.Fatalf("POST /ticket/agent-chats/new after path edit: %+v", resp)
	}
	if len(launcher.windows) != 1 || launcher.windows[0].WorkDir != secondDir || resp.Data.Home != "Ticketbox" {
		t.Fatalf("window/response = %+v/%+v, want edited path %q used at send time", launcher.windows, resp.Data, secondDir)
	}

	rename := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/update",
		fmt.Sprintf(`{"id":%q,"name":"Renamed","absolutePath":%q}`, option.ID, secondDir)))
	if rename.Error {
		t.Fatalf("rename Home Option: %+v", rename)
	}
	windowsBefore := len(launcher.windows)
	missingOld := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"ticketbox","text":"hello"}`))
	if !missingOld.Error || missingOld.ErrorCode != spawn.ErrCodeHomeNotFound {
		t.Fatalf("renamed Home Option response = %+v, want %s", missingOld, spawn.ErrCodeHomeNotFound)
	}
	if len(launcher.windows) != windowsBefore {
		t.Fatalf("windows after renamed Home Option failure = %d, want unchanged %d", len(launcher.windows), windowsBefore)
	}
	remove := decodeResp[any](t, serve(t, engine, http.MethodPost, "/home-option/delete",
		fmt.Sprintf(`{"id":%q}`, option.ID)))
	if remove.Error {
		t.Fatalf("delete Home Option: %+v", remove)
	}
	missingDeleted := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"Renamed","text":"hello"}`))
	if !missingDeleted.Error || missingDeleted.ErrorCode != spawn.ErrCodeHomeNotFound {
		t.Fatalf("deleted Home Option response = %+v, want %s", missingDeleted, spawn.ErrCodeHomeNotFound)
	}
}

func TestAgentChatNewEndpointKillsWindowWhenRowWriteFails(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@9"
	const triggerName = "fail_agent_chat_insert_web_test"
	if err := testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error; err != nil {
		t.Fatalf("drop stale trigger: %v", err)
	}
	if err := testDB.Exec("CREATE TRIGGER " + triggerName + " BEFORE INSERT ON agent_chat BEGIN SELECT RAISE(ABORT, 'boom'); END").Error; err != nil {
		t.Fatalf("create failing trigger: %v", err)
	}
	t.Cleanup(func() {
		_ = testDB.Exec("DROP TRIGGER IF EXISTS " + triggerName).Error
	})

	resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/new",
		`{"home":"ticketbox","text":"hello"}`))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeFailed {
		t.Fatalf("response = %+v, want %q", resp, spawn.ErrCodeFailed)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1 attempted", len(launcher.windows))
	}
	if !slices.Equal(launcher.killCalls, []string{"@9"}) {
		t.Fatalf("kill calls = %v, want [@9]", launcher.killCalls)
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error || len(list.Data.Chats) != 0 {
		t.Fatalf("chats = %+v, want none", list)
	}
}
