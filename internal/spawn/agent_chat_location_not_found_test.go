// Seam: opencode V2 HTTP boundary — Agent Chat operations against an httptest fake opencode
// server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"net/http"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

const (
	agentChatLocationNotFoundBodyWithDirectory    = `{"_tag":"LocationNotFoundError","location":{"directory":"/work/gone"},"message":"Location not found: /work/gone"}`
	agentChatLocationNotFoundBodyWithoutDirectory = `{"_tag":"LocationNotFoundError","message":"Location not found"}`
	agentChatSessionNotFoundBody                  = `{"_tag":"SessionNotFoundError","sessionID":"ses_chat","message":"Session not found"}`
	agentChatUnknownNotFoundBody                  = `{"_tag":"SomethingElseError","message":"upstream secret detail"}`
)

func assertAgentChatCodedError(t *testing.T, err error, code, message string) {
	t.Helper()
	if got := spawnErrorCode(err); got != code {
		t.Fatalf("err = %v (code %q), want code %q", err, got, code)
	}
	if got := spawnErrorMessage(t, err); got != message {
		t.Fatalf("err message = %q, want %q", got, message)
	}
}

func TestAgentChatPromptLocationNotFoundMapsToLocationNotFoundCodeAndMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})

	_, err := SendAgentChatMessage(rail, db, "ses_chat", "hello", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
}

func TestAgentChatCompactLocationNotFoundMapsToLocationNotFoundCodeAndMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithoutDirectory
	})

	_, err := SendAgentChatMessage(rail, db, "ses_chat", "/compact", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location not found")
}

func TestAgentChatCommandSendLocationNotFoundMapsAndKeepsOtherNotFoundCodes(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatSendOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err := SendAgentChatMessage(rail, db, "ses_chat", "/review", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = `{"_tag":"CommandNotFoundError","command":"missing","message":"Command not found"}`
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/missing", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentCommandNotFound, `OpenCode command "missing" was not found`)

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatSessionNotFoundBody
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/review", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatSendOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatUnknownNotFoundBody
	})
	_, err = SendAgentChatMessage(rail, db, "ses_chat", "/review", "", nil)
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}

func TestAgentChatCommandListLocationNotFoundMapsAndKeepsSessionNotFoundCode(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err := ListAgentChatCommands(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatSessionNotFoundBody
	})
	_, err = ListAgentChatCommands(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatUnknownNotFoundBody
	})
	_, err = ListAgentChatCommands(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}

func TestAgentChatMessagePageLocationNotFoundMapsAndKeepsSessionNotFoundCode(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatSessionNotFoundBody
	})
	_, err = GetAgentChatMessages(rail, db, "ses_chat", "")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.status = http.StatusNotFound
		f.body = agentChatUnknownNotFoundBody
	})
	_, err = GetAgentChatMessages(rail, db, "ses_chat", "")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}

func TestAgentChatCancelInboxNotFoundMapsLocationAndKeepsSessionNotFoundCodes(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxBodies["ses_chat"] = `{"data":[{"id":"msg_queued","type":"user","time":{"created":1000},"payload":{"text":"restore","files":[]}}]}`
		f.inboxDeleteStatus = http.StatusNotFound
		f.inboxDeleteBody = agentChatLocationNotFoundBodyWithDirectory
	})

	_, err := CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxDeleteStatus = http.StatusNotFound
		f.inboxDeleteBody = agentChatSessionNotFoundBody
	})
	_, err = CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxDeleteStatus = http.StatusNotFound
		f.inboxDeleteBody = agentChatUnknownNotFoundBody
	})
	_, err = CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.inboxDeleteStatus = 0
		f.inboxDeleteBody = ""
		f.inboxStatus = http.StatusNotFound
		f.inboxBody = agentChatLocationNotFoundBodyWithDirectory
	})
	_, err = CancelAgentChatMessage(rail, db, "ses_chat", "msg_queued")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")
}

func TestAgentChatDiffLocationNotFoundMapsAndKeepsSessionNotFoundCode(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatDiffOpenCode(t)
	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_1","time":{"created":1000},"type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`
		f.diffStatus = http.StatusNotFound
		f.diffBody = agentChatLocationNotFoundBodyWithDirectory
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	_, err := GetAgentChatDiff(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionLocationNotFound, "OpenCode session location /work/gone not found")

	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.diffStatus = http.StatusNotFound
		f.diffBody = agentChatSessionNotFoundBody
	})
	_, err = GetAgentChatDiff(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")

	oc.set(func(f *fakeAgentChatDiffOpenCode) {
		f.diffStatus = http.StatusNotFound
		f.diffBody = agentChatUnknownNotFoundBody
	})
	_, err = GetAgentChatDiff(rail, db, "ses_chat")
	assertAgentChatCodedError(t, err, ErrCodeAgentSessionNotFound, "OpenCode session ses_chat not found")
}
