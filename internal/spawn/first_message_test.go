// Seam: Spawn domain service — first-message launch orchestration for a Home Option Agent
// Chat against temporary SQLite, a fake tmux launcher and a fake OpenCode HTTP service.
package spawn

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func newFirstMessageFixture(t *testing.T) (miso.Rail, *gorm.DB, *fakeTmuxLauncher, *fakeNewChatOpenCode, homeoption.Entry) {
	t.Helper()
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
	opt, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "Ticketbox", AbsolutePath: t.TempDir(), ExtraPrompt: "extra spawn prompt",
	})
	if err != nil {
		t.Fatalf("create home option: %v", err)
	}
	return rail, db, launcher, oc, opt
}

func TestNewChatFirstMessageTextLaunchesAndDeliversPromptWithClientMessageId(t *testing.T) {
	rail, db, launcher, oc, opt := newFirstMessageFixture(t)
	launcher.newWindowID = "@7"
	launcher.onNewWindow = func() { oc.recordEvent("window") }

	res, err := NewChat(rail, db, NewChatParam{
		Home: "  TICKETBOX  ", Text: "  Hello first  ", MessageId: "  msg_client_1  ",
	}, launcher)
	if err != nil {
		t.Fatalf("NewChat: %v", err)
	}
	wantWindowName := "Ticketbox-" + res.SessionId[len(res.SessionId)-8:]
	if !newChatSessionIdPattern.MatchString(res.SessionId) {
		t.Fatalf("sessionId = %q, want ses_ plus 26 lowercase base32 chars", res.SessionId)
	}
	if res.Agent != AgentOpencode || res.Home != "Ticketbox" || res.TmuxSession != "dev" ||
		res.WindowName != wantWindowName || res.MessageId != "msg_admitted" ||
		res.MessageErrorCode != "" || res.MessageError != "" ||
		res.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\nHello first" {
		t.Fatalf("result = %+v, want launched chat with delivered message msg_admitted, no errors and composed messageText", res)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.WorkDir != opt.AbsolutePath || w.Session != "dev" || w.WindowName != wantWindowName {
		t.Fatalf("window = %+v, want workdir %q session dev window %q", w, opt.AbsolutePath, wantWindowName)
	}
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + res.SessionId,
	}
	if len(w.Env) != len(wantEnv) || w.Env[0] != wantEnv[0] || w.Env[1] != wantEnv[1] {
		t.Fatalf("window env = %q, want %q without prompt", w.Env, wantEnv)
	}
	if strings.Contains(w.Command, "--prompt") || strings.Contains(w.Command, "TICKETBOX_PROMPT") {
		t.Fatalf("window command = %q, must not pass an initial prompt", w.Command)
	}
	requests, events := oc.snapshot()
	if len(events) != 3 || events[0] != "create" || events[1] != "window" || events[2] != "prompt" {
		t.Fatalf("events = %q, want create, window then prompt", events)
	}
	prompts := requestsByMethod(requests, http.MethodPost)
	var prompt newChatOpenCodeRequest
	foundPrompt := false
	for _, req := range prompts {
		if strings.HasSuffix(req.Path, "/prompt") {
			prompt = req
			foundPrompt = true
		}
	}
	if !foundPrompt {
		t.Fatalf("requests = %+v, want one prompt request", requests)
	}
	if prompt.Path != "/api/session/"+res.SessionId+"/prompt" || !prompt.AuthOK {
		t.Fatalf("prompt request = %+v, want authenticated path /api/session/%s/prompt", prompt, res.SessionId)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(prompt.Body), &payload); err != nil {
		t.Fatalf("decode prompt body %q: %v", prompt.Body, err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\nHello first" || payload["id"] != "msg_client_1" ||
		payload["delivery"] != "steer" || payload["resume"] != true || len(payload) != 4 {
		t.Fatalf("prompt payload = %#v, want builtin prefix then trimmed text with client id, steer and resume", payload)
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v, want recorded row", row, found, err)
	}
	if row.Home != "Ticketbox" || row.TmuxSession != "dev" || row.TmuxWindowId != "@7" || row.TmuxWindowName != wantWindowName {
		t.Fatalf("row = %+v, want Home snapshot and tmux target", row)
	}
}

func TestNewChatFirstMessageImagesUsePromptFilesAndDeleteOnlyAfterDelivery(t *testing.T) {
	rail, db, launcher, oc, _ := newFirstMessageFixture(t)
	launcher.newWindowID = "@8"
	launcher.onNewWindow = func() { oc.recordEvent("window") }
	pngData := append([]byte("\x89PNG\r\n\x1a\n"), []byte("first-image")...)
	jpegData := append([]byte{0xff, 0xd8, 0xff, 0xe0}, []byte("second-image")...)
	a := uploadAgentChatSendImage(t, rail, db, "first.png", pngData)
	b := uploadAgentChatSendImage(t, rail, db, "second.jpg", jpegData)

	res, err := NewChat(rail, db, NewChatParam{
		Home: "ticketbox", Text: "  /compact  ", ImageIds: []string{b.RecordId, a.RecordId}, MessageId: "msg_img",
	}, launcher)
	if err != nil {
		t.Fatalf("NewChat with images: %v", err)
	}
	if res.MessageId != "msg_admitted" || res.MessageErrorCode != "" || res.MessageError != "" ||
		res.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n/compact" {
		t.Fatalf("result = %+v, want delivered image prompt msg_admitted with composed messageText and no errors", res)
	}
	requests, events := oc.snapshot()
	if len(events) != 3 || events[0] != "create" || events[1] != "window" || events[2] != "prompt" {
		t.Fatalf("events = %q, want create, window then prompt", events)
	}
	if len(requests) != 3 {
		t.Fatalf("requests = %+v, want session create, session read and prompt", requests)
	}
	var req newChatOpenCodeRequest
	for _, candidate := range requests {
		if candidate.Method == http.MethodPost && strings.HasSuffix(candidate.Path, "/prompt") {
			req = candidate
		}
	}
	if req.Path != "/api/session/"+res.SessionId+"/prompt" {
		t.Fatalf("prompt request = %+v, want /api/session/%s/prompt", req, res.SessionId)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(req.Body), &payload); err != nil {
		t.Fatalf("decode prompt body %q: %v", req.Body, err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n/compact" || payload["id"] != "msg_img" || payload["delivery"] != "steer" || payload["resume"] != true {
		t.Fatalf("prompt payload = %#v, want builtin prefix then /compact with image prompt semantics", payload)
	}
	files, ok := payload["files"].([]any)
	if !ok || len(files) != 2 {
		t.Fatalf("prompt files = %#v, want two ordered files", payload["files"])
	}
	wantFiles := []struct {
		uri  string
		name string
	}{
		{"data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpegData), "second.jpg"},
		{"data:image/png;base64," + base64.StdEncoding.EncodeToString(pngData), "first.png"},
	}
	for i, want := range wantFiles {
		file, _ := files[i].(map[string]any)
		if file["uri"] != want.uri || file["name"] != want.name {
			t.Fatalf("prompt files[%d] = %#v, want uri %q name %q", i, file, want.uri, want.name)
		}
	}
	for _, image := range []ticket.TicketImage{a, b} {
		if _, err := ticket.DownloadImage(rail, db, image.RecordId); spawnErrorCode(err) != ticket.ErrCodeTicketImageNotFound {
			t.Fatalf("staged image after successful first message err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeTicketImageNotFound)
		}
	}
}

func TestNewChatFirstMessageSlashCommandTextIsDeliveredAsPrefixedNormalPrompt(t *testing.T) {
	for _, text := range []string{"/review main...dev", "/compact"} {
		t.Run(text, func(t *testing.T) {
			rail, db, launcher, oc, _ := newFirstMessageFixture(t)
			launcher.newWindowID = "@9"
			launcher.onNewWindow = func() { oc.recordEvent("window") }
			res, err := NewChat(rail, db, NewChatParam{
				Home: "ticketbox", Text: "  " + text + "  ", MessageId: "msg_slash",
			}, launcher)
			if err != nil {
				t.Fatalf("NewChat slash text: %v", err)
			}
			if res.MessageId != "msg_admitted" || res.MessageErrorCode != "" || res.MessageError != "" ||
				res.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n"+text {
				t.Fatalf("result = %+v, want delivered prompt msg_admitted, composed messageText and no errors", res)
			}
			requests, events := oc.snapshot()
			if len(events) != 3 || events[0] != "create" || events[1] != "window" || events[2] != "prompt" {
				t.Fatalf("events = %q, want create, window then prompt", events)
			}
			if len(requests) != 3 {
				t.Fatalf("requests = %+v, want session create, session read and prompt", requests)
			}
			req := requests[2]
			if req.Path != "/api/session/"+res.SessionId+"/prompt" {
				t.Fatalf("prompt request = %+v, want /api/session/%s/prompt", req, res.SessionId)
			}
			var payload map[string]any
			if err := json.Unmarshal([]byte(req.Body), &payload); err != nil {
				t.Fatalf("decode prompt body %q: %v", req.Body, err)
			}
			if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n"+text || payload["id"] != "msg_slash" ||
				payload["delivery"] != "steer" || payload["resume"] != true || len(payload) != 4 {
				t.Fatalf("prompt payload = %#v, want builtin prefix then %q with client id, steer and resume", payload, text)
			}
		})
	}
}

func TestNewChatFirstMessageImageOnlyPrependsBuiltinPrompt(t *testing.T) {
	rail, db, launcher, oc, _ := newFirstMessageFixture(t)
	launcher.newWindowID = "@14"
	launcher.onNewWindow = func() { oc.recordEvent("window") }
	data := append([]byte("\x89PNG\r\n\x1a\n"), []byte("only-image")...)
	img := uploadAgentChatSendImage(t, rail, db, "only.png", data)

	res, err := NewChat(rail, db, NewChatParam{
		Home: "ticketbox", ImageIds: []string{img.RecordId},
	}, launcher)
	if err != nil {
		t.Fatalf("NewChat image-only: %v", err)
	}
	if res.MessageId != "msg_admitted" || res.MessageErrorCode != "" || res.MessageError != "" ||
		res.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n" {
		t.Fatalf("result = %+v, want delivered image-only prompt msg_admitted with composed messageText and no errors", res)
	}
	requests, events := oc.snapshot()
	if len(events) != 3 || events[0] != "create" || events[1] != "window" || events[2] != "prompt" {
		t.Fatalf("events = %q, want create, window then prompt", events)
	}
	if len(requests) != 3 {
		t.Fatalf("requests = %+v, want session create, session read and prompt", requests)
	}
	req := requests[2]
	var payload map[string]any
	if err := json.Unmarshal([]byte(req.Body), &payload); err != nil {
		t.Fatalf("decode prompt body %q: %v", req.Body, err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\n" {
		t.Fatalf("prompt text = %#v, want builtin prompt, extra prompt and blank lines", payload["text"])
	}
	files, ok := payload["files"].([]any)
	if !ok || len(files) != 1 {
		t.Fatalf("prompt files = %#v, want one image file", payload["files"])
	}
}

func TestNewChatFirstMessageOmitsEmptyExtraPrompt(t *testing.T) {
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "Ticketbox", AbsolutePath: t.TempDir(), ExtraPrompt: " \n\t ",
	}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	launcher.newWindowID = "@15"

	res, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "Hello"}, launcher)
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
	if prompt.Path != "/api/session/"+res.SessionId+"/prompt" {
		t.Fatalf("prompt request = %+v, want /api/session/%s/prompt", prompt, res.SessionId)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(prompt.Body), &payload); err != nil {
		t.Fatalf("decode prompt body %q: %v", prompt.Body, err)
	}
	if payload["text"] != wantBuiltinTicketboxPrompt+"\n\nHello" {
		t.Fatalf("prompt text = %#v, want builtin prompt then blank line then Hello", payload["text"])
	}
	if res.MessageText != wantBuiltinTicketboxPrompt+"\n\nHello" {
		t.Fatalf("result.MessageText = %q, want builtin prompt then blank line then Hello", res.MessageText)
	}
}

func TestNewChatFirstMessageValidationFailuresCreateNothingAndKeepStagedImages(t *testing.T) {
	cases := []struct {
		name  string
		code  string
		build func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam
	}{
		{"blank home", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			return NewChatParam{Home: "   ", Text: "hello"}
		}},
		{"blank text without images", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			return NewChatParam{Home: "ticketbox", Text: "  \n "}
		}},
		{"invalid message id", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			return NewChatParam{Home: "ticketbox", Text: "hello", MessageId: "client_1"}
		}},
		{"blank image id", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			return NewChatParam{Home: "ticketbox", Text: "hello", ImageIds: []string{"   "}}
		}},
		{"duplicate image id", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			return NewChatParam{Home: "ticketbox", Text: "hello", ImageIds: []string{fresh.RecordId, fresh.RecordId}}
		}},
		{"over limit", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			ids := make([]string, ticket.MaxTicketImages+1)
			for i := range ids {
				ids[i] = "20123456789ABCDEFGHJKMNPQR" + string(rune('A'+i))
			}
			return NewChatParam{Home: "ticketbox", Text: "hello", ImageIds: ids}
		}},
		{"unknown image id", ticket.ErrCodeTicketImageNotFound, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			return NewChatParam{Home: "ticketbox", Text: "hello", ImageIds: []string{"20123456789ABCDEFGHJKMNPQR0"}}
		}},
		{"attached description image", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			img := uploadAgentChatSendImage(t, rail, db, "desc.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("desc")...))
			if _, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
				Title: "owner", Home: "h", Description: "d", Status: ticket.StatusDraft, ImageIds: []string{img.RecordId},
			}); err != nil {
				t.Fatalf("Create owner: %v", err)
			}
			return NewChatParam{Home: "ticketbox", Text: "hello", ImageIds: []string{img.RecordId}}
		}},
		{"attached comment image", ErrCodeValidationFailed, func(t *testing.T, rail miso.Rail, db *gorm.DB, fresh ticket.TicketImage) NewChatParam {
			img := uploadAgentChatSendImage(t, rail, db, "comment.png", append([]byte("\x89PNG\r\n\x1a\n"), []byte("comment")...))
			owner, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
				Title: "owner", Home: "h", Description: "d", Status: ticket.StatusDraft,
			})
			if err != nil {
				t.Fatalf("Create owner: %v", err)
			}
			if _, err := ticket.AppendCommentWithImages(rail, db, ticket.AppendCommentParam{
				RecordId: owner.RecordId, Content: "note", Source: ticket.CommentSourceUser, ImageIds: []string{img.RecordId},
			}); err != nil {
				t.Fatalf("AppendCommentWithImages: %v", err)
			}
			return NewChatParam{Home: "ticketbox", Text: "hello", ImageIds: []string{img.RecordId}}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, oc, _ := newFirstMessageFixture(t)
			freshData := append([]byte("\x89PNG\r\n\x1a\n"), []byte("fresh")...)
			fresh := uploadAgentChatSendImage(t, rail, db, "fresh.png", freshData)
			param := c.build(t, rail, db, fresh)
			res, err := NewChat(rail, db, param, launcher)
			if spawnErrorCode(err) != c.code {
				t.Fatalf("NewChat err = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if res.MessageText != "" {
				t.Fatalf("result = %+v, want no messageText on pre-launch failure", res)
			}
			if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %v/%v, want none", launcher.windows, launcher.killCalls)
			}
			requests, _ := oc.snapshot()
			if len(requests) != 0 {
				t.Fatalf("opencode requests = %+v, want none", requests)
			}
			entries, err := ListAgentChats(rail, db, NewChecker())
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			if len(entries) != 0 {
				t.Fatalf("entries = %+v, want none", entries)
			}
			download, err := ticket.DownloadImage(rail, db, fresh.RecordId)
			if err != nil || string(download.Data) != string(freshData) {
				t.Fatalf("fresh image after failure = %+v err=%v, want unbound original bytes", download, err)
			}
		})
	}
}

func TestNewChatFirstMessageRequiresOpenCodeServiceEndpoint(t *testing.T) {
	t.Run("missing service file", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		t.Setenv("HOME", t.TempDir())
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("NewChat err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %v/%v, want none", launcher.windows, launcher.killCalls)
		}
		entries, err := ListAgentChats(rail, db, NewChecker())
		if err != nil {
			t.Fatalf("ListAgentChats: %v", err)
		}
		if len(entries) != 0 {
			t.Fatalf("entries = %+v, want none", entries)
		}
	})

	t.Run("invalid service file", func(t *testing.T) {
		rail, db, launcher, _ := newAgentSpawnFixture(t)
		home := t.TempDir()
		t.Setenv("HOME", home)
		path := filepath.Join(home, ".local", "state", "opencode", "service.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir service dir: %v", err)
		}
		if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
			t.Fatalf("write invalid service file: %v", err)
		}
		if _, err := createFixtureHomeOption(t, rail, db, "ticketbox", t.TempDir()); err != nil {
			t.Fatalf("create home option: %v", err)
		}
		if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("NewChat err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %v/%v, want none", launcher.windows, launcher.killCalls)
		}
	})

	t.Run("unreachable service", func(t *testing.T) {
		rail, db, launcher, oc, _ := newFirstMessageFixture(t)
		writeServiceFile(t, os.Getenv("HOME"), closedServiceURL(t), oc.password)
		if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("NewChat err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
		if len(launcher.windows) != 0 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %v/%v, want none", launcher.windows, launcher.killCalls)
		}
	})
}

func TestNewChatFirstMessageDeliveryFailureKeepsLaunchAndUnboundImages(t *testing.T) {
	cases := []struct {
		name       string
		promptCode int
		wantCode   string
	}{
		{"upstream error", http.StatusInternalServerError, ErrCodeAgentSendFailed},
		{"auth rejected", http.StatusUnauthorized, ErrCodeAgentServiceUnavailable},
		{"session not found", http.StatusNotFound, ErrCodeAgentSessionNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, oc, _ := newFirstMessageFixture(t)
			launcher.newWindowID = "@11"
			oc.set(func(f *fakeNewChatOpenCode) { f.promptStatus = c.promptCode })
			res, err := NewChat(rail, db, NewChatParam{
				Home: "ticketbox", Text: "hello", MessageId: "msg_client_1",
			}, launcher)
			if err != nil {
				t.Fatalf("NewChat err = %v, want successful envelope with delivery error fields", err)
			}
			if res.SessionId == "" || res.Home != "Ticketbox" || res.TmuxSession != "dev" || res.WindowName == "" {
				t.Fatalf("result = %+v, want launched fields kept", res)
			}
			if res.MessageId != "" || res.MessageErrorCode != c.wantCode || res.MessageError == "" ||
				res.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\nhello" {
				t.Fatalf("result = %+v, want messageId empty, composed messageText and message error code %q with message", res, c.wantCode)
			}
			if len(launcher.windows) != 1 || len(launcher.killCalls) != 0 {
				t.Fatalf("windows/kills = %d/%v, want window kept and no kill", len(launcher.windows), launcher.killCalls)
			}
			requests, _ := oc.snapshot()
			if deletes := requestsByMethod(requests, http.MethodDelete); len(deletes) != 0 {
				t.Fatalf("delete requests = %+v, want none after delivery failure", deletes)
			}
			row, found, err := ticket.FindAgentChatRow(rail, db, res.SessionId)
			if err != nil || !found || row.Home != "Ticketbox" || row.TmuxWindowId != "@11" {
				t.Fatalf("row = %+v found=%v err=%v, want kept home-attached row", row, found, err)
			}
			entries, err := ListAgentChats(rail, db, NewChecker())
			if err != nil {
				t.Fatalf("ListAgentChats: %v", err)
			}
			if entry := findAgentChatEntry(entries, res.SessionId); entry == nil || !entry.HomeAttached {
				t.Fatalf("entries = %+v, want launched chat listed", entries)
			}
		})
	}

	t.Run("image delivery failure keeps staged image unbound", func(t *testing.T) {
		rail, db, launcher, oc, _ := newFirstMessageFixture(t)
		launcher.newWindowID = "@12"
		oc.set(func(f *fakeNewChatOpenCode) { f.promptStatus = http.StatusInternalServerError })
		data := append([]byte("\x89PNG\r\n\x1a\n"), []byte("delivery-failed")...)
		img := uploadAgentChatSendImage(t, rail, db, "failed.png", data)
		res, err := NewChat(rail, db, NewChatParam{
			Home: "ticketbox", Text: "hello", ImageIds: []string{img.RecordId},
		}, launcher)
		if err != nil {
			t.Fatalf("NewChat err = %v, want successful envelope with delivery error fields", err)
		}
		if res.MessageId != "" || res.MessageErrorCode != ErrCodeAgentSendFailed || res.MessageError == "" ||
			res.MessageText != wantBuiltinTicketboxPrompt+"\n\nextra spawn prompt\n\nhello" {
			t.Fatalf("result = %+v, want delivery failure fields with composed messageText", res)
		}
		download, err := ticket.DownloadImage(rail, db, img.RecordId)
		if err != nil || string(download.Data) != string(data) {
			t.Fatalf("staged image after delivery failure = %+v err=%v, want unbound original bytes", download, err)
		}
		if len(launcher.windows) != 1 || len(launcher.killCalls) != 0 {
			t.Fatalf("windows/kills = %d/%v, want window kept and no kill", len(launcher.windows), launcher.killCalls)
		}
	})
}

func TestNewChatFirstMessageResolvesHomeOptionPathAtSendTime(t *testing.T) {
	rail, db, launcher, _, opt := newFirstMessageFixture(t)
	launcher.newWindowID = "@13"
	newDir := t.TempDir()
	updated, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: opt.Name, AbsolutePath: newDir, ExtraPrompt: opt.ExtraPrompt,
	})
	if err != nil {
		t.Fatalf("update home option: %v", err)
	}
	res, err := NewChat(rail, db, NewChatParam{Home: "  ticketbox  ", Text: "hello"}, launcher)
	if err != nil {
		t.Fatalf("NewChat after path edit: %v", err)
	}
	if res.Home != updated.Name || len(launcher.windows) != 1 || launcher.windows[0].WorkDir != newDir {
		t.Fatalf("result/window = %+v/%+v, want edited path %q used at send time", res, launcher.windows, newDir)
	}

	if _, err := homeoption.Update(rail, db, homeoption.UpdateParam{
		RecordId: opt.RecordId, Name: "Renamed", AbsolutePath: newDir, ExtraPrompt: opt.ExtraPrompt,
	}); err != nil {
		t.Fatalf("rename home option: %v", err)
	}
	windowsBefore := len(launcher.windows)
	entriesBefore, err := ListAgentChats(rail, db, NewChecker())
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if _, err := NewChat(rail, db, NewChatParam{Home: "ticketbox", Text: "hello"}, launcher); spawnErrorCode(err) != ErrCodeHomeNotFound {
		t.Fatalf("renamed home launch err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeHomeNotFound)
	}
	if len(launcher.windows) != windowsBefore {
		t.Fatalf("windows after renamed failure = %d, want unchanged %d", len(launcher.windows), windowsBefore)
	}
	entriesAfter, err := ListAgentChats(rail, db, NewChecker())
	if err != nil {
		t.Fatalf("ListAgentChats after failure: %v", err)
	}
	if len(entriesAfter) != len(entriesBefore) {
		t.Fatalf("entries after renamed failure = %+v, want unchanged %d", entriesAfter, len(entriesBefore))
	}
}
