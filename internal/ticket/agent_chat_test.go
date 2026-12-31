// Seam: exported Agent Chat domain service — registry upsert, lifecycle, attachment fallback,
// remove rules and unread preservation against a real temporary SQLite database.
package ticket

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestAgentChatRegistryUpsertsUniqueSessionsAndKeepsDetachedRows(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	stored := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{stored.RecordId}, "ses_stored", "@1", "window")
	remark := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, remark.RecordId, StatusFollowed, "session=ses_remark"); err != nil {
		t.Fatalf("Transition remark: %v", err)
	}
	remarkShared := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, remarkShared.RecordId, StatusFollowed, "session=ses_remark"); err != nil {
		t.Fatalf("Transition shared remark: %v", err)
	}
	deleted := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, deleted.RecordId, StatusFollowed, "session=ses_deleted"); err != nil {
		t.Fatalf("Transition deleted: %v", err)
	}
	if _, err := Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	if len(chats) != 2 {
		t.Fatalf("chats = %+v, want 2 unique sessions", chats)
	}
	bySession := make(map[string]AgentChatEntry, len(chats))
	for _, chat := range chats {
		bySession[chat.SessionId] = chat
	}
	storedChat, ok := bySession["ses_stored"]
	if !ok {
		t.Fatalf("chats = %+v, missing ses_stored", chats)
	}
	if storedChat.Agent != "opencode" || storedChat.Unread || storedChat.CreatedAt.IsZero() {
		t.Fatalf("stored chat = %+v, want backend defaults", storedChat)
	}
	if !slices.Equal(storedChat.AttachedTicketIds, []string{stored.RecordId}) {
		t.Fatalf("stored attachedTicketIds = %v, want [%s]", storedChat.AttachedTicketIds, stored.RecordId)
	}
	remarkChat, ok := bySession["ses_remark"]
	if !ok {
		t.Fatalf("chats = %+v, missing ses_remark", chats)
	}
	if !slices.Equal(remarkChat.AttachedTicketIds, []string{remark.RecordId, remarkShared.RecordId}) {
		t.Fatalf("remark attachedTicketIds = %v, want both shared tickets", remarkChat.AttachedTicketIds)
	}
	if _, ok := bySession["ses_deleted"]; ok {
		t.Fatalf("chats = %+v, deleted ticket session must not be registered", chats)
	}

	if _, err := Transition(rail, db, stored.RecordId, StatusFollowed, ""); err != nil {
		t.Fatalf("Transition stored followed: %v", err)
	}
	if _, err := Transition(rail, db, stored.RecordId, StatusDone, "done"); err != nil {
		t.Fatalf("Transition stored done: %v", err)
	}
	again, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats after clear: %v", err)
	}
	var linked *AgentChatEntry
	for i := range again {
		if again[i].SessionId == "ses_stored" {
			linked = &again[i]
		}
	}
	if linked == nil || !slices.Equal(linked.AttachedTicketIds, []string{stored.RecordId}) {
		t.Fatalf("link retained after done = %+v, want attached to %s", linked, stored.RecordId)
	}
	if _, err := Delete(rail, db, stored.RecordId); err != nil {
		t.Fatalf("Delete stored: %v", err)
	}
	again, err = ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats after delete: %v", err)
	}
	var detached *AgentChatEntry
	for i := range again {
		if again[i].SessionId == "ses_stored" {
			detached = &again[i]
		}
	}
	if detached == nil {
		t.Fatalf("chats after delete = %+v, detached ses_stored row must remain", again)
	}
	if detached.AttachedTicketIds == nil || len(detached.AttachedTicketIds) != 0 {
		t.Fatalf("detached attachedTicketIds = %#v, want empty non-nil slice", detached.AttachedTicketIds)
	}
}

func TestCreateHomeAndAttachedAgentChatTrimDefaultsAndRejectDuplicatesConsistently(t *testing.T) {
	db := newDBWithHomes(t, "Home", "Other")
	rail := miso.EmptyRail()

	if err := CreateHomeAgentChat(rail, db, CreateHomeAgentChatParam{
		SessionId: "  ses_shared_create  ", Agent: "  ", Home: "  Home  ",
	}); err != nil {
		t.Fatalf("CreateHomeAgentChat: %v", err)
	}
	row, found, err := FindAgentChatRow(rail, db, "ses_shared_create")
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow = %+v found=%v err=%v", row, found, err)
	}
	if row.SessionId != "ses_shared_create" || row.Agent != defaultAgentChatAgent || row.Home != "Home" {
		t.Fatalf("row = %+v, want trimmed session, default agent %q and trimmed home", row, defaultAgentChatAgent)
	}

	if err := CreateHomeAgentChat(rail, db, CreateHomeAgentChatParam{
		SessionId: "ses_shared_create", Agent: "opencode", Home: "Other",
	}); errorCode(err) != ErrCodeAgentChatExists {
		t.Fatalf("duplicate CreateHomeAgentChat err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatExists)
	}
	if err := CreateAttachedAgentChat(rail, db, CreateHomeAgentChatParam{
		SessionId: "  ses_shared_create  ", Agent: "", Home: "",
	}); errorCode(err) != ErrCodeAgentChatExists {
		t.Fatalf("duplicate CreateAttachedAgentChat err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatExists)
	}
	if err := CreateAttachedAgentChat(rail, db, CreateHomeAgentChatParam{
		SessionId: "  ses_attached_only  ", Agent: "", Home: "",
	}); err != nil {
		t.Fatalf("CreateAttachedAgentChat: %v", err)
	}
	attached, found, err := FindAgentChatRow(rail, db, "ses_attached_only")
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow attached = %+v found=%v err=%v", attached, found, err)
	}
	if attached.SessionId != "ses_attached_only" || attached.Agent != defaultAgentChatAgent || attached.Home != "" {
		t.Fatalf("attached row = %+v, want trimmed session, default agent and empty home", attached)
	}
	var count int64
	if err := db.Table(TableAgentChat).Count(&count).Error; err != nil {
		t.Fatalf("count agent_chat: %v", err)
	}
	if count != 2 {
		t.Fatalf("agent_chat rows = %d, want 2", count)
	}
}

func TestListAgentChatsPreservesUnreadAndCreatedAtOnRepeatObservation(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_alpha", "@1", "window")

	first, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats first: %v", err)
	}
	if len(first) != 1 || first[0].SessionId != "ses_alpha" {
		t.Fatalf("first chats = %+v, want ses_alpha", first)
	}
	createdAt := first[0].CreatedAt
	if err := db.Model(&AgentChat{}).Where("session_id = ?", "ses_alpha").Update("unread", true).Error; err != nil {
		t.Fatalf("mark unread: %v", err)
	}
	time.Sleep(5 * time.Millisecond)

	second, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats second: %v", err)
	}
	if len(second) != 1 {
		t.Fatalf("second chats = %+v, want one row", second)
	}
	if !second[0].Unread {
		t.Fatalf("second unread = false, want preserved true")
	}
	if !second[0].CreatedAt.Equal(createdAt.Time) {
		t.Fatalf("second createdAt = %v, want preserved %v", second[0].CreatedAt, createdAt)
	}
}

func TestListAgentChatsOrdersNewestThenSessionIdWithoutAttachedFirst(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	sessions := []string{"ses_a", "ses_b", "ses_c", "ses_d"}
	tickets := make(map[string]Entry, len(sessions))
	for i, sessionId := range sessions {
		tk := seedTicket(t, db, StatusReady)
		recordAttachment(t, rail, db, []string{tk.RecordId}, sessionId, fmt.Sprintf("@%d", i+1), "window")
		tickets[sessionId] = tk
	}
	if _, err := ListAgentChats(rail, db); err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	for _, sessionId := range []string{"ses_a", "ses_b"} {
		tk := tickets[sessionId]
		if _, err := Delete(rail, db, tk.RecordId); err != nil {
			t.Fatalf("Delete %s: %v", sessionId, err)
		}
	}
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	createdAt := map[string]time.Time{
		"ses_a": base.Add(2 * time.Minute),
		"ses_b": base.Add(2 * time.Minute),
		"ses_c": base.Add(time.Minute),
		"ses_d": base.Add(3 * time.Minute),
	}
	for sessionId, at := range createdAt {
		if err := db.Model(&AgentChat{}).Where("session_id = ?", sessionId).Update("created_at", atom.WrapTime(at)).Error; err != nil {
			t.Fatalf("set created_at %s: %v", sessionId, err)
		}
	}
	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats ordered: %v", err)
	}
	got := make([]string, 0, len(chats))
	for _, chat := range chats {
		got = append(got, chat.SessionId)
	}
	want := []string{"ses_d", "ses_a", "ses_b", "ses_c"}
	if !slices.Equal(got, want) {
		t.Fatalf("ordered sessions = %v, want %v", got, want)
	}
}

func TestRemoveAgentChatValidationNotFoundAttachedAndDetached(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	if _, err := RemoveAgentChat(rail, db, "  "); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank remove err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	if _, err := RemoveAgentChat(rail, db, "ses_unknown"); errorCode(err) != ErrCodeAgentChatNotFound {
		t.Fatalf("unknown remove err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatNotFound)
	}

	attached := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{attached.RecordId}, "ses_attached", "@1", "window")
	remark := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, remark.RecordId, StatusFollowed, "session=ses_remark"); err != nil {
		t.Fatalf("Transition remark: %v", err)
	}
	if _, err := ListAgentChats(rail, db); err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}

	if _, err := RemoveAgentChat(rail, db, "ses_attached"); errorCode(err) != ErrCodeAgentChatAttached {
		t.Fatalf("attached remove err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatAttached)
	}
	if _, err := RemoveAgentChat(rail, db, "ses_remark"); errorCode(err) != ErrCodeAgentChatAttached {
		t.Fatalf("remark attached remove err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatAttached)
	}

	if _, err := Delete(rail, db, attached.RecordId); err != nil {
		t.Fatalf("Delete stored ticket: %v", err)
	}
	if _, err := Transition(rail, db, remark.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition remark ready: %v", err)
	}
	removed, err := RemoveAgentChat(rail, db, "ses_attached")
	if err != nil {
		t.Fatalf("detached remove: %v", err)
	}
	if removed.SessionId != "ses_attached" {
		t.Fatalf("removed sessionId = %q, want ses_attached", removed.SessionId)
	}
	if _, err := RemoveAgentChat(rail, db, "ses_remark"); errorCode(err) != ErrCodeAgentChatAttached {
		t.Fatalf("remark link retained after ready err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatAttached)
	}
	if _, err := Delete(rail, db, remark.RecordId); err != nil {
		t.Fatalf("Delete remark ticket: %v", err)
	}
	if _, err := RemoveAgentChat(rail, db, "ses_remark"); err != nil {
		t.Fatalf("detached remark remove: %v", err)
	}
	if _, err := RemoveAgentChat(rail, db, "ses_attached"); errorCode(err) != ErrCodeAgentChatNotFound {
		t.Fatalf("second remove err = %v (code %q), want %q", err, errorCode(err), ErrCodeAgentChatNotFound)
	}

	chats, err := ListAgentChats(rail, db)
	if err != nil {
		t.Fatalf("ListAgentChats after remove: %v", err)
	}
	if len(chats) != 0 {
		t.Fatalf("chats after remove = %+v, want none", chats)
	}
	if _, err := FindRemarkAgentSession(rail, db, remark.RecordId); err != nil {
		t.Fatalf("remark ticket still expected to exist: %v", err)
	}
}
