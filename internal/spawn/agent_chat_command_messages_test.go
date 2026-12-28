// Seam: opencode V2 HTTP boundary — Agent Chat command message placement against an httptest fake
// opencode server discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func appendAgentChatCommandMessageForTest(t *testing.T, rail miso.Rail, db *gorm.DB, sessionId, afterMessageId string, createdAt int64) ticket.AgentChatCommandMessage {
	t.Helper()
	row, err := ticket.AppendAgentChatCommandMessage(rail, db, ticket.AppendAgentChatCommandMessageParam{
		SessionId:      sessionId,
		Text:           "/compact",
		AfterMessageId: afterMessageId,
		CreatedAt:      atom.WrapTime(time.UnixMilli(createdAt)),
	})
	if err != nil {
		t.Fatalf("AppendAgentChatCommandMessage: %v", err)
	}
	return row
}

func openCodeMessageReadRequests(requests []fakeAgentChatOpenCodeRequest, sessionId string) ([]string, []string) {
	base := "/api/session/" + sessionId + "/message"
	pageCursors := make([]string, 0)
	singleIds := make([]string, 0)
	for _, req := range requests {
		if req.Method != http.MethodGet {
			continue
		}
		if req.Path == base {
			pageCursors = append(pageCursors, req.Cursor)
		}
		if strings.HasPrefix(req.Path, base+"/") {
			singleIds = append(singleIds, strings.TrimPrefix(req.Path, base+"/"))
		}
	}
	return pageCursors, singleIds
}

func assertAgentChatMessageIDs(t *testing.T, snapshot AgentChatMessages, want []string) []agentChatMessageJSON {
	t.Helper()
	messages := decodeAgentChatMessagesJSON(t, snapshot).Messages
	got := make([]string, len(messages))
	for i, message := range messages {
		got[i] = message.ID
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("message ids = %v, want %v (messages %+v)", got, want, messages)
	}
	return messages
}

func TestAgentChatMessagesCommandAnchoredOnNewestPageSkipsOlderPages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_latest","time":{"created":5000},"type":"assistant","content":[{"type":"text","text":"Latest"}]}],"cursor":{"previous":"","next":"older-1"}}`
		f.pages["older-1"] = `{"data":[{"id":"msg_older1","time":{"created":3000},"type":"user","text":"Older one"}],"cursor":{"previous":"","next":"older-2"}}`
		f.pages["older-2"] = `{"data":[{"id":"msg_older2","time":{"created":1000},"type":"user","text":"Older two"}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	command := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_latest", 4000)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	messages := assertAgentChatMessageIDs(t, got, []string{"msg_latest", command.RecordId})
	if messages[1].Text != "/compact" {
		t.Fatalf("anchored command text = %q, want /compact", messages[1].Text)
	}

	requests := oc.snapshotRequests()
	pageCursors, singleIds := openCodeMessageReadRequests(requests, "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{""}) {
		t.Fatalf("message page requests = %v, want only newest page", pageCursors)
	}
	if singleIds == nil || len(singleIds) != 0 {
		t.Fatalf("single message requests = %v, want none for anchor on requested page", singleIds)
	}
}

func TestAgentChatMessagesCommandAnchorOnAnotherPageUsesSingleLookupOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":5000},"type":"assistant","content":[{"type":"text","text":"New"}]}],"cursor":{"previous":"","next":"older"}}`
		f.pages["older"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"","next":""}}`
		f.messages["ses_chat"] = map[string]string{
			"msg_old": `{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	first := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_old", 6000)
	second := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_old", 7000)

	newest, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages newest: %v", err)
	}
	assertAgentChatMessageIDs(t, newest, []string{"msg_new"})
	pageCursors, singleIds := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{""}) {
		t.Fatalf("newest page requests = %v, want only newest page", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_old"}) {
		t.Fatalf("newest anchor lookups = %v, want one shared msg_old lookup", singleIds)
	}

	older, err := GetAgentChatMessages(rail, db, "ses_chat", "older")
	if err != nil {
		t.Fatalf("GetAgentChatMessages older: %v", err)
	}
	olderMessages := assertAgentChatMessageIDs(t, older, []string{"msg_old", first.RecordId, second.RecordId})
	if olderMessages[1].Text != "/compact" || olderMessages[2].Text != "/compact" {
		t.Fatalf("older messages = %+v, want anchored /compact commands", olderMessages)
	}
	pageCursors, singleIds = openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"", "older"}) {
		t.Fatalf("total page requests = %v, want newest then older without previous boundary read", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_old"}) {
		t.Fatalf("total anchor lookups = %v, want only the newest page lookup", singleIds)
	}
}

func TestAgentChatMessagesMissingAnchorCommandsPlaceAcrossPageBoundaries(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new2","time":{"created":6000},"type":"assistant","content":[{"type":"text","text":"Newest reply"}]},{"id":"msg_new1","time":{"created":5000},"type":"user","text":"Newest prompt"}],"cursor":{"previous":"","next":"middle"}}`
		f.pages["middle"] = `{"data":[{"id":"msg_mid2","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"Middle reply"}]},{"id":"msg_mid1","time":{"created":3000},"type":"user","text":"Middle prompt"}],"cursor":{"previous":"","next":"last"}}`
		f.pages["last"] = `{"data":[{"id":"msg_last2","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"Last reply"}]},{"id":"msg_last1","time":{"created":1000},"type":"user","text":"Last prompt"}],"cursor":{"previous":"middle","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	lastCommand := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 1500)
	middleFirst := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 3500)
	middleSecond := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 4500)
	newestCommand := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 5500)

	before := len(oc.snapshotRequests())
	newest, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages newest: %v", err)
	}
	assertAgentChatMessageIDs(t, newest, []string{"msg_new1", newestCommand.RecordId, "msg_new2"})
	pageCursors, singleIds := openCodeMessageReadRequests(oc.snapshotRequests()[before:], "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{""}) {
		t.Fatalf("newest page requests = %v, want only newest page", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone"}) {
		t.Fatalf("newest anchor lookups = %v, want one shared lookup", singleIds)
	}

	before = len(oc.snapshotRequests())
	middle, err := GetAgentChatMessages(rail, db, "ses_chat", "middle")
	if err != nil {
		t.Fatalf("GetAgentChatMessages middle: %v", err)
	}
	assertAgentChatMessageIDs(t, middle, []string{"msg_mid1", middleFirst.RecordId, "msg_mid2", middleSecond.RecordId})
	if middle.NextCursor == nil || *middle.NextCursor != "last" {
		t.Fatalf("middle nextCursor = %v, want last", middle.NextCursor)
	}
	pageCursors, singleIds = openCodeMessageReadRequests(oc.snapshotRequests()[before:], "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"middle", ""}) {
		t.Fatalf("middle page requests = %v, want requested page then previous newest page", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone"}) {
		t.Fatalf("middle anchor lookups = %v, want one shared lookup", singleIds)
	}

	before = len(oc.snapshotRequests())
	last, err := GetAgentChatMessages(rail, db, "ses_chat", "last")
	if err != nil {
		t.Fatalf("GetAgentChatMessages last: %v", err)
	}
	assertAgentChatMessageIDs(t, last, []string{"msg_last1", lastCommand.RecordId, "msg_last2"})
	if last.NextCursor != nil {
		t.Fatalf("last nextCursor = %v, want nil", last.NextCursor)
	}
	pageCursors, singleIds = openCodeMessageReadRequests(oc.snapshotRequests()[before:], "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"last", "middle"}) {
		t.Fatalf("last page requests = %v, want requested page then previous middle page", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone"}) {
		t.Fatalf("last anchor lookups = %v, want one shared lookup", singleIds)
	}
}

func TestAgentChatMessagesCommandAnchorLookupFailureMapsError(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		code   string
	}{
		{name: "upstream error", status: http.StatusInternalServerError, code: ErrCodeAgentChatFailed},
		{name: "auth rejected", status: http.StatusUnauthorized, code: ErrCodeAgentServiceUnavailable},
		{name: "session not found", status: http.StatusNotFound, body: agentChatSessionNotFoundBody, code: ErrCodeAgentSessionNotFound},
		{name: "location not found", status: http.StatusNotFound, body: agentChatLocationNotFoundBodyWithDirectory, code: ErrCodeAgentSessionLocationNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_chat")
			oc := newFakeAgentChatOpenCode(t)
			oc.set(func(f *fakeAgentChatOpenCode) {
				f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":5000},"type":"user","text":"New"}],"cursor":{"previous":"","next":""}}`
				f.singleMessageStatus = c.status
				f.singleMessageBody = c.body
			})
			home := t.TempDir()
			t.Setenv("HOME", home)
			writeServiceFile(t, home, oc.server.URL, oc.password)
			appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 4000)

			_, err := GetAgentChatMessages(rail, db, "ses_chat", "")
			if spawnErrorCode(err) != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
		})
	}
}

func TestAgentChatMessagesCommandAnchorLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":1000},"type":"user","text":"New"}],"cursor":{"previous":"","next":""}}`
		f.singleMessageStatus = http.StatusNotFound
		f.singleMessageBody = agentChatLocationNotFoundBodyWithDirectory
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	command := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 2000)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	assertAgentChatMessageIDs(t, got, []string{"msg_new", command.RecordId})

	requests := oc.snapshotRequests()
	moveCount := 0
	for _, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moveCount++
		}
	}
	if moveCount != 1 {
		t.Fatalf("move requests = %d, want exactly one move", moveCount)
	}
	pageCursors, singleIds := openCodeMessageReadRequests(requests, "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"", ""}) {
		t.Fatalf("message page requests = %v, want initial and retried page read", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone", "msg_gone"}) {
		t.Fatalf("anchor lookups = %v, want initial and retried lookup", singleIds)
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatMessagesCommandAnchorLookupTreatsInvalidSuccessBodyAsExists(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":5000},"type":"assistant","content":[{"type":"text","text":"New"}]}],"cursor":{"previous":"","next":"older"}}`
		f.pages["older"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"","next":""}}`
		f.singleMessageBody = "not-valid-json"
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_old", 6000)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	assertAgentChatMessageIDs(t, got, []string{"msg_new"})
	pageCursors, singleIds := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{""}) {
		t.Fatalf("message page requests = %v, want only requested newest page", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_old"}) {
		t.Fatalf("anchor lookups = %v, want one msg_old lookup", singleIds)
	}
}

func TestAgentChatMessagesCommandsAppearOnceInOrderAcrossFullCursorTraversal(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new2","time":{"created":6000},"type":"assistant","content":[{"type":"text","text":"Newest reply"}]},{"id":"msg_new1","time":{"created":5000},"type":"user","text":"Newest prompt"}],"cursor":{"previous":"","next":"middle"}}`
		f.pages["middle"] = `{"data":[{"id":"msg_mid2","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"Middle reply"}]},{"id":"msg_mid1","time":{"created":3000},"type":"user","text":"Middle prompt"}],"cursor":{"previous":"","next":"last"}}`
		f.pages["last"] = `{"data":[{"id":"msg_last2","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"Last reply"}]},{"id":"msg_last1","time":{"created":1000},"type":"user","text":"Last prompt"}],"cursor":{"previous":"middle","next":""}}`
		f.messages["ses_chat"] = map[string]string{
			"msg_new1":  `{"id":"msg_new1","time":{"created":5000},"type":"user","text":"Newest prompt"}`,
			"msg_mid1":  `{"id":"msg_mid1","time":{"created":3000},"type":"user","text":"Middle prompt"}`,
			"msg_last1": `{"id":"msg_last1","time":{"created":1000},"type":"user","text":"Last prompt"}`,
		}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	lastAnchor := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_last1", 1100)
	lastEmpty := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "", 1500)
	lastDeleted := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 2500)
	midAnchor := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_mid1", 3500)
	midDeleted := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 4100)
	midEmpty := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "", 4500)
	newAnchor := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_new1", 5200)
	newEmpty := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "", 5300)
	newDeleted := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 5400)

	expectedPages := [][]string{
		{"msg_new1", newAnchor.RecordId, newEmpty.RecordId, newDeleted.RecordId, "msg_new2"},
		{"msg_mid1", midAnchor.RecordId, "msg_mid2", midDeleted.RecordId, midEmpty.RecordId},
		{"msg_last1", lastAnchor.RecordId, lastEmpty.RecordId, "msg_last2", lastDeleted.RecordId},
	}
	wantCommandOrder := []string{
		lastAnchor.RecordId, lastEmpty.RecordId, lastDeleted.RecordId,
		midAnchor.RecordId, midDeleted.RecordId, midEmpty.RecordId,
		newAnchor.RecordId, newEmpty.RecordId, newDeleted.RecordId,
	}
	commandIDs := make(map[string]bool, len(wantCommandOrder))
	for _, id := range wantCommandOrder {
		commandIDs[id] = true
	}

	pageCommands := make([][]string, 0, len(expectedPages))
	cursor := ""
	for pageIndex := range expectedPages {
		got, err := GetAgentChatMessages(rail, db, "ses_chat", cursor)
		if err != nil {
			t.Fatalf("GetAgentChatMessages page %d cursor %q: %v", pageIndex, cursor, err)
		}
		messages := assertAgentChatMessageIDs(t, got, expectedPages[pageIndex])
		pageCommandIDs := make([]string, 0)
		for _, message := range messages {
			if commandIDs[message.ID] {
				pageCommandIDs = append(pageCommandIDs, message.ID)
			}
		}
		pageCommands = append(pageCommands, pageCommandIDs)
		if pageIndex < len(expectedPages)-1 {
			if got.NextCursor == nil {
				t.Fatalf("page %d nextCursor = nil, want next page", pageIndex)
			}
			cursor = *got.NextCursor
		} else if got.NextCursor != nil {
			t.Fatalf("last page nextCursor = %q, want nil", *got.NextCursor)
		}
	}

	seen := make(map[string]int, len(wantCommandOrder))
	ordered := make([]string, 0, len(wantCommandOrder))
	for i := len(pageCommands) - 1; i >= 0; i-- {
		for _, id := range pageCommands[i] {
			seen[id]++
			ordered = append(ordered, id)
		}
	}
	for _, id := range wantCommandOrder {
		if seen[id] != 1 {
			t.Fatalf("command %s appeared %d times across traversal, want once", id, seen[id])
		}
	}
	if !reflect.DeepEqual(ordered, wantCommandOrder) {
		t.Fatalf("command order across traversal = %v, want %v", ordered, wantCommandOrder)
	}
}

func TestAgentChatMessagesCommandPreviousPageFailureMapsError(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":5000},"type":"user","text":"New"}],"cursor":{"previous":"","next":"older"}}`
		f.pages["older"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"","next":""}}`
		f.pageStatusByCursor[""] = http.StatusInternalServerError
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 3000)

	_, err := GetAgentChatMessages(rail, db, "ses_chat", "older")
	if spawnErrorCode(err) != ErrCodeAgentChatFailed {
		t.Fatalf("err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentChatFailed)
	}
	pageCursors, singleIds := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"older", ""}) {
		t.Fatalf("message page requests = %v, want requested page then failed previous page", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone"}) {
		t.Fatalf("anchor lookups = %v, want one lookup", singleIds)
	}
}

func TestAgentChatMessagesCommandPreviousPageLocationNotFoundMovesSessionAndRetriesOnce(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_chat", "chat-home")
	chatDir := t.TempDir()
	if _, err := createFixtureHomeOption(t, rail, db, "chat-home", chatDir); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":5000},"type":"user","text":"New"}],"cursor":{"previous":"","next":"older"}}`
		f.pages["older"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"","next":""}}`
		f.pageStatusByCursor[""] = http.StatusNotFound
		f.pageBodyByCursor[""] = agentChatLocationNotFoundBodyWithDirectory
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	command := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 3000)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "older")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	assertAgentChatMessageIDs(t, got, []string{"msg_old", command.RecordId})

	requests := oc.snapshotRequests()
	moveCount := 0
	for _, req := range requests {
		if req.Method == http.MethodPost && req.Path == "/api/session/ses_chat/move" {
			moveCount++
		}
	}
	if moveCount != 1 {
		t.Fatalf("move requests = %d, want exactly one move", moveCount)
	}
	pageCursors, singleIds := openCodeMessageReadRequests(requests, "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"older", "", "older", ""}) {
		t.Fatalf("message page requests = %v, want requested and failed previous page twice around move", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone", "msg_gone"}) {
		t.Fatalf("anchor lookups = %v, want initial and retried lookup", singleIds)
	}
	assertAgentChatOpenCodeMove(t, requests, "/api/session/ses_chat/move", chatDir, oc.password)
}

func TestAgentChatMessagesCommandBoundaryReadDoesNotMapPreviousPage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_prev","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"Previous summary"},{"type":"tool","id":"call_prev","name":"question","time":{"created":4100},"state":{"status":"completed","input":{"questions":[{"header":"Header","question":"Prompt?"}]},"metadata":{"answers":[["Answer"]]}}}]}],"cursor":{"previous":"","next":"older"}}`
		f.pages["older"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	command := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 1500)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "older")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	assertAgentChatMessageIDs(t, got, []string{"msg_old", command.RecordId})
	if settled := decodeSettledFormsJSON(t, got); len(settled) != 0 {
		t.Fatalf("settledForms = %+v, want empty from previous page not mapped", settled)
	}
	pageCursors, singleIds := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"older", ""}) {
		t.Fatalf("message page requests = %v, want requested page then previous page", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone"}) {
		t.Fatalf("anchor lookups = %v, want one lookup", singleIds)
	}
}

func TestAgentChatMessagesMiddlePageTimeCandidateOlderThanPageSkipsPreviousBoundary(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":6000},"type":"assistant","content":[{"type":"text","text":"Newest"}]}],"cursor":{"previous":"","next":"middle"}}`
		f.pages["middle"] = `{"data":[{"id":"msg_mid2","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"Middle reply"}]},{"id":"msg_mid1","time":{"created":3000},"type":"user","text":"Middle prompt"}],"cursor":{"previous":"","next":"last"}}`
		f.pageStatusByCursor[""] = http.StatusInternalServerError
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 2000)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "middle")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	assertAgentChatMessageIDs(t, got, []string{"msg_mid1", "msg_mid2"})
	pageCursors, singleIds := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{"middle"}) {
		t.Fatalf("message page requests = %v, want only requested middle page without previous boundary read", pageCursors)
	}
	if !reflect.DeepEqual(singleIds, []string{"msg_gone"}) {
		t.Fatalf("anchor lookups = %v, want one shared lookup", singleIds)
	}
}

func TestAgentChatMessagesUnrequestedOlderPageImagePayloadNotMapped(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	requestedPNG := testAgentChatPNG("REQUESTED")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_latest","time":{"created":5000},"type":"user","text":"Latest","files":[{"uri":"data:image/png;base64,` + encodeAgentChatImageTestBytes(requestedPNG) + `","name":"latest.png"}]}],"cursor":{"previous":"","next":"older"}}`
		f.pages["older"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old","files":[{"uri":"data:image/png;base64,!!!not-valid-base64","name":"broken.png"}]}],"cursor":{"previous":"","next":""}}`
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	command := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_latest", 6000)

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	messages := assertAgentChatMessageIDs(t, got, []string{"msg_latest", command.RecordId})
	images := decodeAgentChatImagesJSON(t, messages[0].Images)
	if len(images) != 1 || images[0].Filename != "latest.png" {
		t.Fatalf("requested message images = %+v, want only latest.png", images)
	}
	pageCursors, singleIds := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
	if !reflect.DeepEqual(pageCursors, []string{""}) {
		t.Fatalf("message page requests = %v, want only requested newest page", pageCursors)
	}
	if singleIds == nil || len(singleIds) != 0 {
		t.Fatalf("single message requests = %v, want none for anchor on requested page", singleIds)
	}
}

func TestAgentChatMessagesEmptyRequestedPageTimePlacement(t *testing.T) {
	t.Run("newest page without older page owns command", func(t *testing.T) {
		db := newSpawnTestDB(t)
		rail := miso.EmptyRail()
		seedAgentChatRow(t, db, "ses_chat")
		oc := newFakeAgentChatOpenCode(t)
		oc.set(func(f *fakeAgentChatOpenCode) {
			f.pages[""] = `{"data":[],"cursor":{"previous":"","next":""}}`
		})
		home := t.TempDir()
		t.Setenv("HOME", home)
		writeServiceFile(t, home, oc.server.URL, oc.password)
		command := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 6000)

		got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
		if err != nil {
			t.Fatalf("GetAgentChatMessages: %v", err)
		}
		assertAgentChatMessageIDs(t, got, []string{command.RecordId})
		pageCursors, _ := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
		if !reflect.DeepEqual(pageCursors, []string{""}) {
			t.Fatalf("message page requests = %v, want only requested newest page", pageCursors)
		}
	})

	t.Run("newest page with older page excludes command", func(t *testing.T) {
		db := newSpawnTestDB(t)
		rail := miso.EmptyRail()
		seedAgentChatRow(t, db, "ses_chat")
		oc := newFakeAgentChatOpenCode(t)
		oc.set(func(f *fakeAgentChatOpenCode) {
			f.pages[""] = `{"data":[],"cursor":{"previous":"","next":"older"}}`
			f.pages["older"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"","next":""}}`
		})
		home := t.TempDir()
		t.Setenv("HOME", home)
		writeServiceFile(t, home, oc.server.URL, oc.password)
		appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 6000)

		got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
		if err != nil {
			t.Fatalf("GetAgentChatMessages: %v", err)
		}
		assertAgentChatMessageIDs(t, got, []string{})
		pageCursors, _ := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
		if !reflect.DeepEqual(pageCursors, []string{""}) {
			t.Fatalf("message page requests = %v, want only requested newest page", pageCursors)
		}
	})

	t.Run("middle page excludes command without previous boundary read", func(t *testing.T) {
		db := newSpawnTestDB(t)
		rail := miso.EmptyRail()
		seedAgentChatRow(t, db, "ses_chat")
		oc := newFakeAgentChatOpenCode(t)
		oc.set(func(f *fakeAgentChatOpenCode) {
			f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":5000},"type":"user","text":"New"}],"cursor":{"previous":"","next":"middle"}}`
			f.pages["middle"] = `{"data":[],"cursor":{"previous":"","next":"last"}}`
			f.pages["last"] = `{"data":[{"id":"msg_old","time":{"created":1000},"type":"user","text":"Old"}],"cursor":{"previous":"middle","next":""}}`
		})
		home := t.TempDir()
		t.Setenv("HOME", home)
		writeServiceFile(t, home, oc.server.URL, oc.password)
		appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 6000)

		got, err := GetAgentChatMessages(rail, db, "ses_chat", "middle")
		if err != nil {
			t.Fatalf("GetAgentChatMessages: %v", err)
		}
		assertAgentChatMessageIDs(t, got, []string{})
		pageCursors, _ := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
		if !reflect.DeepEqual(pageCursors, []string{"middle"}) {
			t.Fatalf("message page requests = %v, want only requested middle page", pageCursors)
		}
	})

	t.Run("last page owns command older than previous page oldest", func(t *testing.T) {
		db := newSpawnTestDB(t)
		rail := miso.EmptyRail()
		seedAgentChatRow(t, db, "ses_chat")
		oc := newFakeAgentChatOpenCode(t)
		oc.set(func(f *fakeAgentChatOpenCode) {
			f.pages[""] = `{"data":[{"id":"msg_new","time":{"created":5000},"type":"user","text":"New"}],"cursor":{"previous":"","next":"last"}}`
			f.pages["last"] = `{"data":[],"cursor":{"previous":"","next":""}}`
		})
		home := t.TempDir()
		t.Setenv("HOME", home)
		writeServiceFile(t, home, oc.server.URL, oc.password)
		command := appendAgentChatCommandMessageForTest(t, rail, db, "ses_chat", "msg_gone", 4000)

		got, err := GetAgentChatMessages(rail, db, "ses_chat", "last")
		if err != nil {
			t.Fatalf("GetAgentChatMessages: %v", err)
		}
		assertAgentChatMessageIDs(t, got, []string{command.RecordId})
		pageCursors, _ := openCodeMessageReadRequests(oc.snapshotRequests(), "ses_chat")
		if !reflect.DeepEqual(pageCursors, []string{"last", ""}) {
			t.Fatalf("message page requests = %v, want requested last page then previous page", pageCursors)
		}
	})
}
