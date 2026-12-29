// Seam: Ticket Artifact domain service — Agent Chat attachment on upload, chat artifact listing
// and Agent Chat removal cleanup against a temporary SQLite database and artifact directory.
package ticket

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestUploadArtifactAttachesResolvableAgentChatAndNotifiesRefreshWithoutTicketBinding(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_chat", "@1", "window")

	events, cancel := SubscribeAgentChatEvents()
	defer cancel()

	artifact, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename:  "proto.html",
		Data:      artifactTestHTML("chat"),
		SessionId: "  ses_chat  ",
	})
	if err != nil {
		t.Fatalf("UploadArtifact with sessionId: %v", err)
	}

	var row struct {
		TicketRecordId     *string `gorm:"column:ticket_record_id"`
		CommentRecordId    *string `gorm:"column:comment_record_id"`
		AgentChatSessionId *string `gorm:"column:agent_chat_session_id"`
	}
	if err := db.Table(TableTicketArtifact).
		Select("ticket_record_id, comment_record_id, agent_chat_session_id").
		Where("record_id = ?", artifact.RecordId).
		Scan(&row).Error; err != nil {
		t.Fatalf("load artifact row: %v", err)
	}
	if row.AgentChatSessionId == nil || *row.AgentChatSessionId != "ses_chat" {
		t.Fatalf("agentChatSessionId = %v, want ses_chat", row.AgentChatSessionId)
	}
	if row.TicketRecordId != nil || row.CommentRecordId != nil {
		t.Fatalf("artifact owners = ticket %v comment %v, want chat-only upload unbound to ticket/comment", row.TicketRecordId, row.CommentRecordId)
	}
	if chat, found, err := FindAgentChatRow(rail, db, "ses_chat"); err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v, want observed chat row", chat, found, err)
	}
	entry, err := Get(rail, db, tk.RecordId)
	if err != nil {
		t.Fatalf("Get ticket: %v", err)
	}
	assertArtifactOrder(t, "attached ticket", entry.Artifacts, nil)

	select {
	case event := <-events:
		if event.SessionId != "ses_chat" || event.Type != AgentChatEventRefresh {
			t.Fatalf("event = %+v, want refresh for ses_chat", event)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Agent Chat refresh event")
	}
}

func TestUploadArtifactWithUnresolvableAgentChatLeavesItUnbound(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, sessionId := range []string{"ses_unknown", "   ", ""} {
		artifact, err := UploadArtifact(rail, db, UploadArtifactParam{
			Filename:  "unbound.html",
			Data:      artifactTestHTML("unbound"),
			SessionId: sessionId,
		})
		if err != nil {
			t.Fatalf("UploadArtifact sessionId %q: %v", sessionId, err)
		}
		var row struct {
			TicketRecordId     *string `gorm:"column:ticket_record_id"`
			CommentRecordId    *string `gorm:"column:comment_record_id"`
			AgentChatSessionId *string `gorm:"column:agent_chat_session_id"`
		}
		if err := db.Table(TableTicketArtifact).
			Select("ticket_record_id, comment_record_id, agent_chat_session_id").
			Where("record_id = ?", artifact.RecordId).
			Scan(&row).Error; err != nil {
			t.Fatalf("load artifact row: %v", err)
		}
		if row.AgentChatSessionId != nil || row.TicketRecordId != nil || row.CommentRecordId != nil {
			t.Fatalf("sessionId %q left artifact attached: %+v", sessionId, row)
		}
		if _, err := os.Stat(filepath.Join(ArtifactDir(), artifact.RecordId)); err != nil {
			t.Fatalf("sessionId %q artifact file: %v", sessionId, err)
		}
	}
	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if len(chats) != 0 {
		t.Fatalf("chats = %+v, want no observed chat rows for unknown sessions", chats)
	}
}

func TestListChatArtifactsReturnsThatChatArtifactsNewestFirstWithUploadTime(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	if err := CreateHomeAgentChat(rail, db, CreateHomeAgentChatParam{
		SessionId: "ses_list", Agent: "opencode", Home: "h",
	}); err != nil {
		t.Fatalf("CreateHomeAgentChat: %v", err)
	}
	if err := CreateHomeAgentChat(rail, db, CreateHomeAgentChatParam{
		SessionId: "ses_other", Agent: "opencode", Home: "h",
	}); err != nil {
		t.Fatalf("CreateHomeAgentChat other: %v", err)
	}

	a, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "a.html", Data: artifactTestHTML("a"), SessionId: "ses_list"})
	if err != nil {
		t.Fatalf("upload a: %v", err)
	}
	b, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "b.png", Data: imageTestPNG(), SessionId: "ses_list"})
	if err != nil {
		t.Fatalf("upload b: %v", err)
	}
	c, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "c.html", Data: artifactTestHTML("c"), SessionId: "ses_list"})
	if err != nil {
		t.Fatalf("upload c: %v", err)
	}
	other, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "other.html", Data: artifactTestHTML("other"), SessionId: "ses_other"})
	if err != nil {
		t.Fatalf("upload other: %v", err)
	}
	tieFirst, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "tie1.html", Data: artifactTestHTML("tie1"), SessionId: "ses_list"})
	if err != nil {
		t.Fatalf("upload tie1: %v", err)
	}
	tieSecond, err := UploadArtifact(rail, db, UploadArtifactParam{Filename: "tie2.html", Data: artifactTestHTML("tie2"), SessionId: "ses_list"})
	if err != nil {
		t.Fatalf("upload tie2: %v", err)
	}
	if tieSecond.RecordId <= tieFirst.RecordId {
		t.Fatalf("record id order = %q then %q, want increasing ids for tie break", tieFirst.RecordId, tieSecond.RecordId)
	}

	times := map[string]int64{
		a.RecordId:         3000,
		b.RecordId:         1000,
		c.RecordId:         2000,
		other.RecordId:     4000,
		tieFirst.RecordId:  2500,
		tieSecond.RecordId: 2500,
	}
	for id, millis := range times {
		if err := db.Table(TableTicketArtifact).
			Where("record_id = ?", id).
			Update("created_at", atom.WrapTime(time.UnixMilli(millis))).Error; err != nil {
			t.Fatalf("set created_at for %s: %v", id, err)
		}
	}

	got, err := ListChatArtifacts(rail, db, "  ses_list  ")
	if err != nil {
		t.Fatalf("ListChatArtifacts: %v", err)
	}
	want := []struct {
		id          string
		filename    string
		contentType string
		millis      int64
	}{
		{a.RecordId, "a.html", ArtifactContentType, 3000},
		{tieSecond.RecordId, "tie2.html", ArtifactContentType, 2500},
		{tieFirst.RecordId, "tie1.html", ArtifactContentType, 2500},
		{c.RecordId, "c.html", ArtifactContentType, 2000},
		{b.RecordId, "b.png", ImageTypePNG, 1000},
	}
	if got == nil {
		t.Fatal("ListChatArtifacts returned nil, want empty slice or ordered artifacts")
	}
	if len(got) != len(want) {
		t.Fatalf("artifacts = %+v, want %d ordered entries", got, len(want))
	}
	for i, entry := range want {
		artifact := got[i]
		if artifact.RecordId != entry.id || artifact.Filename != entry.filename ||
			artifact.ContentType != entry.contentType || artifact.Url != "/ticket/artifact?id="+entry.id ||
			artifact.CreatedAt != entry.millis {
			t.Fatalf("artifacts[%d] = %+v, want id %s filename %s contentType %s createdAt %d", i, artifact, entry.id, entry.filename, entry.contentType, entry.millis)
		}
	}

	empty, err := ListChatArtifacts(rail, db, "ses_missing")
	if err != nil {
		t.Fatalf("ListChatArtifacts empty: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty listing = %#v, want non-nil empty array", empty)
	}
}

func TestRemoveAgentChatArtifactDeletesChatOnlyAndDetachesTicketAndCommentArtifacts(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	for _, sessionId := range []string{"ses_remove", "ses_other"} {
		if err := CreateHomeAgentChat(rail, db, CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: "opencode", Home: "h",
		}); err != nil {
			t.Fatalf("CreateHomeAgentChat %s: %v", sessionId, err)
		}
	}

	chatOnly, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "chat.html", Data: artifactTestHTML("chat"), SessionId: "ses_remove",
	})
	if err != nil {
		t.Fatalf("upload chat-only: %v", err)
	}
	sibling, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "sibling.html", Data: artifactTestHTML("sibling"), SessionId: "ses_remove",
	})
	if err != nil {
		t.Fatalf("upload sibling: %v", err)
	}
	ticketBound, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "ticket.html", Data: artifactTestHTML("ticket"), SessionId: "ses_remove",
	})
	if err != nil {
		t.Fatalf("upload ticket-bound: %v", err)
	}
	entry, err := Create(rail, db, CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: StatusReady,
		ArtifactIds: []string{ticketBound.RecordId},
	})
	if err != nil {
		t.Fatalf("Create ticket: %v", err)
	}
	commentBound, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "comment.html", Data: artifactTestHTML("comment"), SessionId: "ses_remove",
	})
	if err != nil {
		t.Fatalf("upload comment-bound: %v", err)
	}
	commentId := "20123456789ABCDEFGHJKMNPQR2"
	if err := db.Table(TableTicketArtifact).Where("record_id = ?", commentBound.RecordId).
		Updates(map[string]any{"comment_record_id": commentId, "position": 0}).Error; err != nil {
		t.Fatalf("attach comment artifact: %v", err)
	}
	otherChat, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "other.html", Data: artifactTestHTML("other"), SessionId: "ses_other",
	})
	if err != nil {
		t.Fatalf("upload other chat artifact: %v", err)
	}
	oldUpdatedAt := atom.WrapTime(time.UnixMilli(1000))
	for _, shared := range []TicketArtifact{ticketBound, commentBound} {
		if err := db.Table(TableTicketArtifact).Where("record_id = ?", shared.RecordId).
			Update("updated_at", oldUpdatedAt).Error; err != nil {
			t.Fatalf("set old updated_at for %s: %v", shared.Filename, err)
		}
	}

	events, cancel := SubscribeAgentChatEvents()
	defer cancel()

	res, err := RemoveAgentChatArtifact(rail, db, "  ses_remove  ", "  "+chatOnly.RecordId+"  ")
	if err != nil {
		t.Fatalf("RemoveAgentChatArtifact: %v", err)
	}
	if res.SessionId != "ses_remove" || res.ArtifactId != chatOnly.RecordId {
		t.Fatalf("result = %+v, want trimmed sessionId and artifactId", res)
	}
	if _, err := DownloadArtifact(rail, db, ticketBound.RecordId); err != nil {
		t.Fatalf("ticket-bound artifact must stay while chat-only is removed: %v", err)
	}
	select {
	case event := <-events:
		if event.SessionId != "ses_remove" || event.Type != AgentChatEventRefresh {
			t.Fatalf("event = %+v, want refresh for ses_remove", event)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Agent Chat refresh event")
	}

	if _, err := DownloadArtifact(rail, db, chatOnly.RecordId); errorCode(err) != ErrCodeTicketArtifactNotFound {
		t.Fatalf("chat-only artifact download err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketArtifactNotFound)
	}
	if _, err := os.Stat(filepath.Join(ArtifactDir(), chatOnly.RecordId)); !os.IsNotExist(err) {
		t.Fatalf("chat-only artifact file stat err = %v, want not exist", err)
	}

	for _, shared := range []TicketArtifact{ticketBound, commentBound} {
		res, err := RemoveAgentChatArtifact(rail, db, "ses_remove", shared.RecordId)
		if err != nil {
			t.Fatalf("RemoveAgentChatArtifact %s: %v", shared.Filename, err)
		}
		if res.SessionId != "ses_remove" || res.ArtifactId != shared.RecordId {
			t.Fatalf("result = %+v, want shared id %s", res, shared.RecordId)
		}
		select {
		case event := <-events:
			if event.SessionId != "ses_remove" || event.Type != AgentChatEventRefresh {
				t.Fatalf("event = %+v, want refresh for ses_remove", event)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for Agent Chat refresh event")
		}
	}

	for _, kept := range []TicketArtifact{ticketBound, commentBound, sibling, otherChat} {
		if _, err := DownloadArtifact(rail, db, kept.RecordId); err != nil {
			t.Fatalf("kept artifact %s download: %v", kept.Filename, err)
		}
		if _, err := os.Stat(filepath.Join(ArtifactDir(), kept.RecordId)); err != nil {
			t.Fatalf("kept artifact %s file: %v", kept.Filename, err)
		}
	}
	for _, kept := range []TicketArtifact{ticketBound, commentBound} {
		var row struct {
			TicketRecordId     *string   `gorm:"column:ticket_record_id"`
			CommentRecordId    *string   `gorm:"column:comment_record_id"`
			AgentChatSessionId *string   `gorm:"column:agent_chat_session_id"`
			UpdatedAt          atom.Time `gorm:"column:updated_at"`
		}
		if err := db.Table(TableTicketArtifact).
			Select("ticket_record_id, comment_record_id, agent_chat_session_id, updated_at").
			Where("record_id = ?", kept.RecordId).
			Scan(&row).Error; err != nil {
			t.Fatalf("load kept artifact row: %v", err)
		}
		if row.AgentChatSessionId != nil {
			t.Fatalf("kept artifact %s agentChatSessionId = %q, want cleared", kept.Filename, *row.AgentChatSessionId)
		}
		if !row.UpdatedAt.Time.After(time.UnixMilli(1000)) {
			t.Fatalf("kept artifact %s updated_at = %v, want updated after detach", kept.Filename, row.UpdatedAt)
		}
		if kept.RecordId == ticketBound.RecordId && row.TicketRecordId == nil {
			t.Fatalf("ticket-bound artifact lost ticket owner: %+v", row)
		}
		if kept.RecordId == commentBound.RecordId && row.CommentRecordId == nil {
			t.Fatalf("comment-bound artifact lost comment owner: %+v", row)
		}
	}
	gotEntry, err := Get(rail, db, entry.RecordId)
	if err != nil {
		t.Fatalf("Get ticket: %v", err)
	}
	if len(gotEntry.Artifacts) != 1 || gotEntry.Artifacts[0].RecordId != ticketBound.RecordId {
		t.Fatalf("ticket artifacts = %+v, want kept ticket-bound artifact", gotEntry.Artifacts)
	}
	chatArtifacts, err := ListChatArtifacts(rail, db, "ses_remove")
	if err != nil {
		t.Fatalf("ListChatArtifacts after remove: %v", err)
	}
	if len(chatArtifacts) != 1 || chatArtifacts[0].RecordId != sibling.RecordId {
		t.Fatalf("chat artifacts after remove = %+v, want only sibling %s", chatArtifacts, sibling.RecordId)
	}
	otherArtifacts, err := ListChatArtifacts(rail, db, "ses_other")
	if err != nil {
		t.Fatalf("ListChatArtifacts other chat: %v", err)
	}
	if len(otherArtifacts) != 1 || otherArtifacts[0].RecordId != otherChat.RecordId {
		t.Fatalf("other chat artifacts = %+v, want unchanged other artifact", otherArtifacts)
	}
}

func TestRemoveAgentChatArtifactRejectsInvalidRequestsWithoutChanges(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	for _, sessionId := range []string{"ses_known", "ses_other"} {
		if err := CreateHomeAgentChat(rail, db, CreateHomeAgentChatParam{
			SessionId: sessionId, Agent: "opencode", Home: "h",
		}); err != nil {
			t.Fatalf("CreateHomeAgentChat %s: %v", sessionId, err)
		}
	}
	known, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "known.html", Data: artifactTestHTML("known"), SessionId: "ses_known",
	})
	if err != nil {
		t.Fatalf("upload known: %v", err)
	}
	other, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "other.html", Data: artifactTestHTML("other"), SessionId: "ses_other",
	})
	if err != nil {
		t.Fatalf("upload other: %v", err)
	}
	unbound, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "unbound.html", Data: artifactTestHTML("unbound"),
	})
	if err != nil {
		t.Fatalf("upload unbound: %v", err)
	}

	events, cancel := SubscribeAgentChatEvents()
	defer cancel()

	cases := []struct {
		name       string
		sessionId  string
		artifactId string
		wantCode   string
	}{
		{"blank session", "  ", known.RecordId, ErrCodeValidationFailed},
		{"blank artifact", "ses_known", "  ", ErrCodeValidationFailed},
		{"unknown chat", "ses_missing", known.RecordId, ErrCodeAgentChatNotFound},
		{"unknown artifact", "ses_known", "art_missing", ErrCodeTicketArtifactNotFound},
		{"other chat artifact", "ses_known", other.RecordId, ErrCodeValidationFailed},
		{"unbound artifact", "ses_known", unbound.RecordId, ErrCodeValidationFailed},
	}
	for _, tc := range cases {
		_, err := RemoveAgentChatArtifact(rail, db, tc.sessionId, tc.artifactId)
		if errorCode(err) != tc.wantCode {
			t.Fatalf("%s err = %v (code %q), want %q", tc.name, err, errorCode(err), tc.wantCode)
		}
	}

	for _, kept := range []TicketArtifact{known, other, unbound} {
		if _, err := DownloadArtifact(rail, db, kept.RecordId); err != nil {
			t.Fatalf("artifact %s download after rejected removals: %v", kept.Filename, err)
		}
		if _, err := os.Stat(filepath.Join(ArtifactDir(), kept.RecordId)); err != nil {
			t.Fatalf("artifact %s file after rejected removals: %v", kept.Filename, err)
		}
	}
	knownArtifacts, err := ListChatArtifacts(rail, db, "ses_known")
	if err != nil {
		t.Fatalf("ListChatArtifacts known: %v", err)
	}
	if len(knownArtifacts) != 1 || knownArtifacts[0].RecordId != known.RecordId {
		t.Fatalf("known chat artifacts = %+v, want unchanged known artifact", knownArtifacts)
	}
	otherArtifacts, err := ListChatArtifacts(rail, db, "ses_other")
	if err != nil {
		t.Fatalf("ListChatArtifacts other: %v", err)
	}
	if len(otherArtifacts) != 1 || otherArtifacts[0].RecordId != other.RecordId {
		t.Fatalf("other chat artifacts = %+v, want unchanged other artifact", otherArtifacts)
	}
	select {
	case event := <-events:
		t.Fatalf("rejected removal emitted event %+v, want none", event)
	default:
	}
}

func TestRemoveAgentChatDeletesChatOnlyArtifactsAndDetachesTicketAndCommentArtifacts(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	if err := CreateHomeAgentChat(rail, db, CreateHomeAgentChatParam{
		SessionId: "ses_remove", Agent: "opencode", Home: "h",
	}); err != nil {
		t.Fatalf("CreateHomeAgentChat: %v", err)
	}

	chatOnly, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "chat.html", Data: artifactTestHTML("chat"), SessionId: "ses_remove",
	})
	if err != nil {
		t.Fatalf("upload chat-only: %v", err)
	}
	ticketBound, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "ticket.html", Data: artifactTestHTML("ticket"), SessionId: "ses_remove",
	})
	if err != nil {
		t.Fatalf("upload ticket-bound: %v", err)
	}
	entry, err := Create(rail, db, CreateParam{
		Title: "owner", Home: "h", Description: "d", Status: StatusReady,
		ArtifactIds: []string{ticketBound.RecordId},
	})
	if err != nil {
		t.Fatalf("Create ticket: %v", err)
	}
	commentBound, err := UploadArtifact(rail, db, UploadArtifactParam{
		Filename: "comment.html", Data: artifactTestHTML("comment"), SessionId: "ses_remove",
	})
	if err != nil {
		t.Fatalf("upload comment-bound: %v", err)
	}
	commentId := "20123456789ABCDEFGHJKMNPQR2"
	if err := db.Table(TableTicketArtifact).Where("record_id = ?", commentBound.RecordId).
		Updates(map[string]any{"comment_record_id": commentId, "position": 0}).Error; err != nil {
		t.Fatalf("attach comment artifact: %v", err)
	}

	if _, err := RemoveAgentChat(rail, db, "ses_remove"); err != nil {
		t.Fatalf("RemoveAgentChat: %v", err)
	}

	if _, err := DownloadArtifact(rail, db, chatOnly.RecordId); errorCode(err) != ErrCodeTicketArtifactNotFound {
		t.Fatalf("chat-only artifact download err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketArtifactNotFound)
	}
	if _, err := os.Stat(filepath.Join(ArtifactDir(), chatOnly.RecordId)); !os.IsNotExist(err) {
		t.Fatalf("chat-only artifact file stat err = %v, want not exist", err)
	}

	for _, kept := range []TicketArtifact{ticketBound, commentBound} {
		if _, err := DownloadArtifact(rail, db, kept.RecordId); err != nil {
			t.Fatalf("kept artifact %s download: %v", kept.Filename, err)
		}
		if _, err := os.Stat(filepath.Join(ArtifactDir(), kept.RecordId)); err != nil {
			t.Fatalf("kept artifact %s file: %v", kept.Filename, err)
		}
		var row struct {
			TicketRecordId     *string `gorm:"column:ticket_record_id"`
			CommentRecordId    *string `gorm:"column:comment_record_id"`
			AgentChatSessionId *string `gorm:"column:agent_chat_session_id"`
		}
		if err := db.Table(TableTicketArtifact).
			Select("ticket_record_id, comment_record_id, agent_chat_session_id").
			Where("record_id = ?", kept.RecordId).
			Scan(&row).Error; err != nil {
			t.Fatalf("load kept artifact row: %v", err)
		}
		if row.AgentChatSessionId != nil {
			t.Fatalf("kept artifact %s agentChatSessionId = %q, want cleared", kept.Filename, *row.AgentChatSessionId)
		}
		if kept.RecordId == ticketBound.RecordId && row.TicketRecordId == nil {
			t.Fatalf("ticket-bound artifact lost ticket owner: %+v", row)
		}
		if kept.RecordId == commentBound.RecordId && row.CommentRecordId == nil {
			t.Fatalf("comment-bound artifact lost comment owner: %+v", row)
		}
	}
	gotEntry, err := Get(rail, db, entry.RecordId)
	if err != nil {
		t.Fatalf("Get ticket: %v", err)
	}
	if len(gotEntry.Artifacts) != 1 || gotEntry.Artifacts[0].RecordId != ticketBound.RecordId {
		t.Fatalf("ticket artifacts = %+v, want kept ticket-bound artifact", gotEntry.Artifacts)
	}
	chatArtifacts, err := ListChatArtifacts(rail, db, "ses_remove")
	if err != nil {
		t.Fatalf("ListChatArtifacts after remove: %v", err)
	}
	if len(chatArtifacts) != 0 {
		t.Fatalf("chat artifacts after remove = %+v, want none", chatArtifacts)
	}
}
