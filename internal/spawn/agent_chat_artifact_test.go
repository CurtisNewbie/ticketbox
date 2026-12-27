// Seam: opencode V2 HTTP boundary — Agent Chat messages response carries chat-level Ticket
// Artifacts newest first against an httptest fake opencode server and temporary SQLite database.
package spawn

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestAgentChatMessagesReturnsChatArtifactsNewestFirstWithoutBytesAndKeepsMessagesUnchanged(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_chat")
	oc := newFakeAgentChatOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	first, err := ticket.UploadArtifact(rail, db, ticket.UploadArtifactParam{
		Filename: "first.html", Data: []byte("<!DOCTYPE html><html><body>FIRST_BYTES</body></html>"), SessionId: "ses_chat",
	})
	if err != nil {
		t.Fatalf("upload first: %v", err)
	}
	second, err := ticket.UploadArtifact(rail, db, ticket.UploadArtifactParam{
		Filename: "second.html", Data: []byte("<!DOCTYPE html><html><body>SECOND_BYTES</body></html>"), SessionId: "ses_chat",
	})
	if err != nil {
		t.Fatalf("upload second: %v", err)
	}
	for id, millis := range map[string]int64{first.RecordId: 1000, second.RecordId: 2000} {
		if err := db.Table(ticket.TableTicketArtifact).Where("record_id = ?", id).
			Update("created_at", atom.WrapTime(time.UnixMilli(millis))).Error; err != nil {
			t.Fatalf("set created_at %s: %v", id, err)
		}
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[` +
			`{"id":"msg_2","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"See /ticket/artifact?id=` + second.RecordId + `"}]},` +
			`{"id":"msg_1","time":{"created":1000},"type":"user","text":"show me"}` +
			`],"cursor":{"previous":"","next":""}}`
	})

	got, err := GetAgentChatMessages(rail, db, "ses_chat", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if len(got.Messages) != 2 {
		t.Fatalf("messages = %+v, want user then assistant unchanged", got.Messages)
	}
	if got.Messages[0].ID != "msg_1" || got.Messages[0].Role != "user" || got.Messages[0].Text != "show me" {
		t.Fatalf("messages[0] = %+v, want unchanged user message", got.Messages[0])
	}
	if got.Messages[1].ID != "msg_2" || got.Messages[1].Role != "assistant" ||
		got.Messages[1].Text != "See /ticket/artifact?id="+second.RecordId {
		t.Fatalf("messages[1] = %+v, want unchanged assistant text with artifact URL", got.Messages[1])
	}
	if got.Artifacts == nil {
		t.Fatal("artifacts = null, want array")
	}
	if len(got.Artifacts) != 2 {
		t.Fatalf("artifacts = %+v, want 2 chat artifacts", got.Artifacts)
	}
	if got.Artifacts[0].RecordId != second.RecordId || got.Artifacts[0].Filename != "second.html" || got.Artifacts[0].CreatedAt != 2000 {
		t.Fatalf("artifacts[0] = %+v, want newest second.html createdAt 2000", got.Artifacts[0])
	}
	if got.Artifacts[1].RecordId != first.RecordId || got.Artifacts[1].Filename != "first.html" || got.Artifacts[1].CreatedAt != 1000 {
		t.Fatalf("artifacts[1] = %+v, want oldest first.html createdAt 1000", got.Artifacts[1])
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	if strings.Contains(string(raw), "FIRST_BYTES") || strings.Contains(string(raw), "SECOND_BYTES") {
		t.Fatalf("response leaked artifact bytes: %s", raw)
	}

	seedAgentChatRow(t, db, "ses_empty")
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[],"cursor":{"previous":"","next":""}}`
	})
	empty, err := GetAgentChatMessages(rail, db, "ses_empty", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages empty: %v", err)
	}
	if empty.Artifacts == nil || len(empty.Artifacts) != 0 {
		t.Fatalf("empty artifacts = %#v, want non-nil empty array", empty.Artifacts)
	}
	emptyRaw, err := json.Marshal(empty)
	if err != nil {
		t.Fatalf("marshal empty response: %v", err)
	}
	if !strings.Contains(string(emptyRaw), `"artifacts":[]`) {
		t.Fatalf("empty response = %s, want artifacts empty array", emptyRaw)
	}
}
