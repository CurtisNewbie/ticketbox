package spawn

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestAgentChatMessagesExtractsWorkspaceMarkdownLocalFileLinks(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	outside := t.TempDir()
	docs := filepath.Join(workspace, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	write(filepath.Join(docs, "relative.md"), "# Relative\n\n**bold**")
	write(filepath.Join(docs, "markdown.markdown"), "# Markdown")
	write(filepath.Join(docs, "absolute.md"), "# Absolute")
	write(filepath.Join(docs, "fileuri.md"), "# File URI")
	write(filepath.Join(docs, "imageonly.md"), "# Image Only")
	write(filepath.Join(docs, "nested.md"), "# Nested")
	write(filepath.Join(docs, "bad.md"), "# Bad\n\xff")
	write(filepath.Join(docs, "nul.md"), "# Nul\x00")
	write(filepath.Join(docs, "empty.md"), "")
	write(filepath.Join(docs, "big.md"), strings.Repeat("x", maxAgentChatLocalFileSize+1))
	write(filepath.Join(docs, "notes.txt"), "# Notes")
	if err := os.Mkdir(filepath.Join(workspace, "folder"), 0o755); err != nil {
		t.Fatalf("mkdir folder: %v", err)
	}
	write(filepath.Join(outside, "outside.md"), "# Outside")
	if err := os.Symlink(filepath.Join(outside, "outside.md"), filepath.Join(workspace, "escape.md")); err != nil {
		t.Fatalf("symlink escape: %v", err)
	}
	shot := testAgentChatPNG("SHOT")
	write(filepath.Join(docs, "shot.png"), string(shot))
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		text := "Read [Relative](docs/relative.md), [Again](docs/relative.md), [Markdown](docs/markdown.markdown), " +
			"[Absolute](" + filepath.Join(docs, "absolute.md") + "), [File URI](file://" + filepath.Join(docs, "fileuri.md") + ") " +
			"and ![shot](docs/shot.png). " +
			"Reject [outside](" + filepath.Join(outside, "outside.md") + "), [trav](../outside.md), [escape](escape.md), " +
			"[missing](docs/missing.md), [folder](folder), [empty](docs/empty.md), [bad](docs/bad.md), [nul](docs/nul.md), " +
			"[big](docs/big.md), [txt](docs/notes.txt), [web](https://example.com/a.md), [mail](mailto:a@b.com) " +
			"and ![image doc](docs/imageonly.md) ![see [nested](docs/nested.md)](docs/notes.txt)."
		f.pages[""] = `{"data":[{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + jsonQuote(text) + `}]}],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{
			"msg_a": `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + jsonQuote(text) + `}]}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one assistant message", got.Messages)
	}
	message := got.Messages[0]
	if len(message.Images) != 1 || message.Images[0].Filename != "shot.png" {
		t.Fatalf("images = %+v, want accepted response image only", message.Images)
	}
	if strings.Contains(message.Text, "docs/shot.png") {
		t.Fatalf("message text = %q, accepted response image link must be removed", message.Text)
	}
	for _, want := range []string{
		"[Relative](docs/relative.md)",
		"[Again](docs/relative.md)",
		"[Markdown](docs/markdown.markdown)",
		"[File URI](file://" + filepath.Join(docs, "fileuri.md") + ")",
		"![image doc](docs/imageonly.md)",
		"![see [nested](docs/nested.md)](docs/notes.txt)",
		"[outside](" + filepath.Join(outside, "outside.md") + ")",
		"[trav](../outside.md)",
		"[escape](escape.md)",
	} {
		if !strings.Contains(message.Text, want) {
			t.Fatalf("message text = %q, want %q preserved", message.Text, want)
		}
	}
	wantHrefs := []string{
		"docs/relative.md",
		"docs/markdown.markdown",
		filepath.Join(docs, "absolute.md"),
		"file://" + filepath.Join(docs, "fileuri.md"),
	}
	wantFilenames := []string{"relative.md", "markdown.markdown", "absolute.md", "fileuri.md"}
	wantSizes := []int{len("# Relative\n\n**bold**"), len("# Markdown"), len("# Absolute"), len("# File URI")}
	if len(message.LocalFiles) != len(wantHrefs) {
		t.Fatalf("localFiles = %+v, want %d", message.LocalFiles, len(wantHrefs))
	}
	for i, file := range message.LocalFiles {
		if file.ID != "msg_a:"+string(rune('0'+i)) {
			t.Fatalf("localFiles[%d].id = %q, want msg_a:%d", i, file.ID, i)
		}
		if file.Filename != wantFilenames[i] {
			t.Fatalf("localFiles[%d].filename = %q, want %q", i, file.Filename, wantFilenames[i])
		}
		if file.ContentType != "text/markdown; charset=utf-8" {
			t.Fatalf("localFiles[%d].contentType = %q, want markdown", i, file.ContentType)
		}
		if file.Size != int64(wantSizes[i]) {
			t.Fatalf("localFiles[%d].size = %d, want %d", i, file.Size, wantSizes[i])
		}
		if file.Href != wantHrefs[i] {
			t.Fatalf("localFiles[%d].href = %q, want %q", i, file.Href, wantHrefs[i])
		}
		if !strings.HasPrefix(file.Url, "/ticket/agent-chats/file?") {
			t.Fatalf("localFiles[%d].url = %q, want relative file endpoint", i, file.Url)
		}
	}
	if len(message.Parts) != 1 || message.Parts[0].Text != message.Text {
		t.Fatalf("parts = %+v, want cleaned text part %q", message.Parts, message.Text)
	}

	download, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatFile: %v", err)
	}
	if download.Filename != "relative.md" || download.ContentType != "text/markdown; charset=utf-8" || string(download.Data) != "# Relative\n\n**bold**" {
		t.Fatalf("download = %+v, want relative.md markdown bytes", download)
	}
	write(filepath.Join(docs, "relative.md"), "# Updated")
	download, err = GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatFile refreshed: %v", err)
	}
	if string(download.Data) != "# Updated" {
		t.Fatalf("refreshed download = %q, want fresh file bytes", string(download.Data))
	}
	if err := os.Remove(filepath.Join(docs, "fileuri.md")); err != nil {
		t.Fatalf("remove file: %v", err)
	}
	if _, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "3"}); spawnErrorCode(err) != ErrCodeAgentChatFileNotFound {
		t.Fatalf("missing file err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFileNotFound)
	}
	if _, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "4"}); spawnErrorCode(err) != ErrCodeAgentChatFileNotFound {
		t.Fatalf("out of range err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFileNotFound)
	}
}

func TestAgentChatMessagesAlwaysExtractsMarkdownLocalFiles(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	guide := "# Guide"
	if err := os.WriteFile(filepath.Join(workspace, "guide.md"), []byte(guide), 0o644); err != nil {
		t.Fatalf("write guide: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "notes.txt"), []byte("# Notes"), 0o644); err != nil {
		t.Fatalf("write notes: %v", err)
	}
	shot := testAgentChatPNG("SHOT")
	if err := os.WriteFile(filepath.Join(workspace, "shot.png"), shot, 0o644); err != nil {
		t.Fatalf("write shot: %v", err)
	}
	text := "Read [Guide](guide.md), [Notes](notes.txt) and ![shot](shot.png)"
	message := `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + jsonQuote(text) + `}]}`
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{"msg_a": message}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one", got.Messages)
	}
	messageView := got.Messages[0]
	if len(messageView.LocalFiles) != 1 {
		t.Fatalf("localFiles = %+v, want accepted Guide only", messageView.LocalFiles)
	}
	file := messageView.LocalFiles[0]
	if file.Filename != "guide.md" || file.Href != "guide.md" || file.ContentType != "text/markdown; charset=utf-8" || file.Size != int64(len(guide)) {
		t.Fatalf("localFile = %+v, want guide.md metadata", file)
	}
	if !strings.Contains(messageView.Text, "[Guide](guide.md)") || !strings.Contains(messageView.Text, "[Notes](notes.txt)") {
		t.Fatalf("text = %q, want links kept visible", messageView.Text)
	}
	if strings.Contains(messageView.Text, "shot.png") {
		t.Fatalf("text = %q, accepted response image link must be removed", messageView.Text)
	}
	if len(messageView.Images) != 1 {
		t.Fatalf("images = %+v, want response image unchanged", messageView.Images)
	}
	download, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatFile: %v", err)
	}
	if string(download.Data) != guide || download.Filename != "guide.md" {
		t.Fatalf("download = %+v, want guide bytes", download)
	}
}

func TestAgentChatMessagesCapsAndOrdersMarkdownLocalFilesAcrossParts(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	for i := 0; i < 21; i++ {
		name := "f" + string(rune('a'+i)) + ".md"
		if err := os.WriteFile(filepath.Join(workspace, name), []byte("# "+name), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	first := "[a](fa.md) [b](fb.md) [c](fc.md)"
	second := "[d](fd.md) [e](fe.md) [f](ff.md) [g](fg.md) [h](fh.md) [i](fi.md) [j](fj.md) [k](fk.md) [l](fl.md) [m](fm.md)"
	third := "[n](fn.md) [o](fo.md) [p](fp.md) [q](fq.md) [r](fr.md) [s](fs.md) [t](ft.md) [u](fu.md)"
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		message := `{"id":"msg_a","time":{"created":1000},"type":"assistant","content":[` +
			`{"type":"text","text":` + jsonQuote(first) + `},` +
			`{"type":"text","text":` + jsonQuote(second) + `},` +
			`{"type":"text","text":` + jsonQuote(third) + `}` +
			`]}`
		f.pages[""] = `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{"msg_a": message}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one", got.Messages)
	}
	message := got.Messages[0]
	if len(message.LocalFiles) != 20 {
		t.Fatalf("localFiles = %d, want 20", len(message.LocalFiles))
	}
	if message.LocalFiles[0].Href != "fa.md" || message.LocalFiles[2].Href != "fc.md" || message.LocalFiles[3].Href != "fd.md" || message.LocalFiles[19].Href != "ft.md" {
		t.Fatalf("localFiles order = %+v, want part and source order capped at 20", message.LocalFiles)
	}
	if !strings.Contains(message.Text, "[u](fu.md)") {
		t.Fatalf("message text = %q, over-cap link must remain ordinary markdown", message.Text)
	}
	download, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "19"})
	if err != nil {
		t.Fatalf("GetAgentChatFile cap index: %v", err)
	}
	if string(download.Data) != "# ft.md" {
		t.Fatalf("cap index bytes = %q, want # ft.md", string(download.Data))
	}
	if _, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "20"}); spawnErrorCode(err) != ErrCodeAgentChatFileNotFound {
		t.Fatalf("over-cap err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFileNotFound)
	}
}

func TestAgentChatMessagesRejectsNonRegularMarkdownEntry(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(workspace, "pipe.md"), 0o600); err != nil {
		t.Fatalf("mkfifo: %v", err)
	}
	text := "Read [Pipe](pipe.md)."
	message := `{"id":"msg_pipe","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + jsonQuote(text) + `}]}`
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{"msg_pipe": message}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 || len(got.Messages[0].LocalFiles) != 0 || got.Messages[0].Text != text {
		t.Fatalf("messages = %+v, want non-regular FIFO rejected as ordinary markdown", got.Messages)
	}
	if _, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_pipe", Index: "0"}); spawnErrorCode(err) != ErrCodeAgentChatFileNotFound {
		t.Fatalf("FIFO file err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFileNotFound)
	}
}

func TestGetAgentChatFileMapsValidationAndLookupErrors(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.messages["ses_chat"] = map[string]string{
			"msg_user": `{"id":"msg_user","time":{"created":1000},"type":"user","text":"[x](guide.md)"}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	cases := []struct {
		name string
		p    AgentChatFileParam
		code string
	}{
		{"missing session", AgentChatFileParam{MessageId: "msg_a", Index: "0"}, ErrCodeValidationFailed},
		{"blank session", AgentChatFileParam{SessionId: "  ", MessageId: "msg_a", Index: "0"}, ErrCodeValidationFailed},
		{"missing message", AgentChatFileParam{SessionId: "ses_chat", Index: "0"}, ErrCodeValidationFailed},
		{"missing index", AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a"}, ErrCodeValidationFailed},
		{"malformed index", AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "abc"}, ErrCodeValidationFailed},
		{"signed index", AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_a", Index: "+0"}, ErrCodeValidationFailed},
		{"unknown chat", AgentChatFileParam{SessionId: "ses_unknown", MessageId: "msg_a", Index: "0"}, ticket.ErrCodeAgentChatNotFound},
		{"missing message lookup", AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_missing", Index: "0"}, ErrCodeAgentChatFileNotFound},
		{"user message", AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_user", Index: "0"}, ErrCodeAgentChatFileNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := GetAgentChatFile(rail, db, c.p); spawnErrorCode(err) != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
		})
	}
}

func TestAgentChatMessagesExtractsWorkspaceHTMLLocalFileLinksAndRejectsNonHTML(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	workspace := t.TempDir()
	html := "<!doctype html><html><body><script>document.body.textContent='ok'</script></body></html>"
	htm := "<html><body><p>htm</p></body></html>"
	if err := os.WriteFile(filepath.Join(workspace, "page.html"), []byte(html), 0o644); err != nil {
		t.Fatalf("write page.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "fragment.htm"), []byte(htm), 0o644); err != nil {
		t.Fatalf("write fragment.htm: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "fake.html"), []byte("plain text, not html"), 0o644); err != nil {
		t.Fatalf("write fake.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "empty.html"), nil, 0o644); err != nil {
		t.Fatalf("write empty.html: %v", err)
	}
	big := strings.Repeat("x", maxAgentChatLocalFileSize+1)
	if err := os.WriteFile(filepath.Join(workspace, "big.html"), []byte(html+big), 0o644); err != nil {
		t.Fatalf("write big.html: %v", err)
	}
	text := "Open [Page](page.html), [Frag](fragment.htm), [Fake](fake.html), [Empty](empty.html), [Big](big.html)."
	message := `{"id":"msg_html","time":{"created":1000},"type":"assistant","content":[{"type":"text","text":` + jsonQuote(text) + `}]}`
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.sessionDir = workspace
		f.pages[""] = `{"data":[` + message + `],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{"msg_html": message}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("messages = %+v, want one", got.Messages)
	}
	messageView := got.Messages[0]
	if messageView.Text != text {
		t.Fatalf("text = %q, want preserved links %q", messageView.Text, text)
	}
	if len(messageView.LocalFiles) != 2 {
		t.Fatalf("localFiles = %+v, want two accepted HTML links", messageView.LocalFiles)
	}
	if messageView.LocalFiles[0].Href != "page.html" || messageView.LocalFiles[0].ContentType != "text/html; charset=utf-8" ||
		messageView.LocalFiles[0].Filename != "page.html" || messageView.LocalFiles[0].Size != int64(len(html)) {
		t.Fatalf("localFiles[0] = %+v", messageView.LocalFiles[0])
	}
	if messageView.LocalFiles[1].Href != "fragment.htm" || messageView.LocalFiles[1].ContentType != "text/html; charset=utf-8" ||
		messageView.LocalFiles[1].Filename != "fragment.htm" || messageView.LocalFiles[1].Size != int64(len(htm)) {
		t.Fatalf("localFiles[1] = %+v", messageView.LocalFiles[1])
	}
	download, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_html", Index: "0"})
	if err != nil {
		t.Fatalf("GetAgentChatFile HTML: %v", err)
	}
	if download.Filename != "page.html" || download.ContentType != "text/html; charset=utf-8" || string(download.Data) != html {
		t.Fatalf("download = %+v, want exact page.html bytes", download)
	}
	if _, err := GetAgentChatFile(rail, db, AgentChatFileParam{SessionId: "ses_chat", MessageId: "msg_html", Index: "2"}); spawnErrorCode(err) != ErrCodeAgentChatFileNotFound {
		t.Fatalf("non-HTML index err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFileNotFound)
	}
}
