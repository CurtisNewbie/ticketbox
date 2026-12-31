// Seam: web HTTP handlers — followUpOf on ticket create, single-ticket read including deleted
// tickets, and new-ticket draft followUpOf persistence through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

const (
	webUnknownTicketId   = "20123456789ABCDEFGHJKMNPQR0"
	webLegacyDraftRecord = "20123456789ABCDEFGHJKMNPQR8"
)

func postCreateTicket(t *testing.T, engine *gin.Engine, title, home, description, status, followUpOf string) miso.GnResp[ticket.Entry] {
	t.Helper()
	activeHome := ensureWebHomeOption(t, home)
	body := fmt.Sprintf(`{"title":%q,"home":%q,"description":%q,"status":%q,"followUpOf":%q}`,
		title, activeHome, description, status, followUpOf)
	return decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
}

func getTicket(t *testing.T, engine *gin.Engine, id string) miso.GnResp[ticket.Entry] {
	t.Helper()
	return decodeResp[ticket.Entry](t, serve(t, engine, http.MethodGet, "/ticket/get?id="+id, ""))
}

func TestCreateTicketEndpointFollowUpReference(t *testing.T) {
	prepare(t)
	engine := newRouter()
	nextHome := ensureWebHomeOption(t, "next-repo")

	previous := postCreateTicket(t, engine, "Previous Secret Title", "previous-repo", "previous secret description", ticket.StatusReady, "")
	if previous.Error {
		t.Fatalf("create previous: %+v", previous)
	}

	rec := serve(t, engine, http.MethodPost, "/ticket/create", fmt.Sprintf(
		`{"title":"Follow-up","home":%q,"description":"follow-up desc","status":"draft","followUpOf":%q}`,
		nextHome, previous.Data.RecordId,
	))
	followUp := decodeResp[ticket.Entry](t, rec)
	if followUp.Error {
		t.Fatalf("create follow-up: %+v", followUp)
	}
	if followUp.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("followUpOf = %q, want %q", followUp.Data.FollowUpOf, previous.Data.RecordId)
	}
	raw := rec.Body.String()
	if !strings.Contains(raw, `"followUpOf":"`+previous.Data.RecordId+`"`) {
		t.Fatalf("create response missing followUpOf id string: %s", raw)
	}
	if strings.Contains(raw, "Previous Secret Title") || strings.Contains(raw, "previous secret description") {
		t.Fatalf("create response embeds previous ticket details: %s", raw)
	}

	plain := postCreateTicket(t, engine, "Plain", "repo", "plain desc", ticket.StatusDraft, "")
	if plain.Error {
		t.Fatalf("create plain: %+v", plain)
	}
	if plain.Data.FollowUpOf != "" {
		t.Fatalf("plain followUpOf = %q, want empty", plain.Data.FollowUpOf)
	}

	updated := postUpdate(t, engine, followUp.Data.RecordId, "Edited", nextHome, "edited")
	if updated.Error {
		t.Fatalf("update follow-up: %+v", updated)
	}
	if updated.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("updated followUpOf = %q, want %q", updated.Data.FollowUpOf, previous.Data.RecordId)
	}
	changeAttempt := serve(t, engine, http.MethodPost, "/ticket/update", fmt.Sprintf(
		`{"id":%q,"title":"Edited twice","home":%q,"description":"edited","followUpOf":%q}`,
		followUp.Data.RecordId, nextHome, webUnknownTicketId,
	))
	attemptResp := decodeResp[ticket.Entry](t, changeAttempt)
	if attemptResp.Error {
		t.Fatalf("update with followUpOf: %+v", attemptResp)
	}
	if attemptResp.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("update changed followUpOf to %q, want %q", attemptResp.Data.FollowUpOf, previous.Data.RecordId)
	}

	listed := listTicket(t, engine, followUp.Data.RecordId)
	if listed.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("listed followUpOf = %q, want %q", listed.FollowUpOf, previous.Data.RecordId)
	}
	moved := postStatus(t, engine, followUp.Data.RecordId, ticket.StatusReady)
	if moved.Error {
		t.Fatalf("status follow-up: %+v", moved)
	}
	if moved.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("status followUpOf = %q, want %q", moved.Data.FollowUpOf, previous.Data.RecordId)
	}
	deleted := postID(t, engine, "/ticket/delete", followUp.Data.RecordId)
	if deleted.Error {
		t.Fatalf("delete follow-up: %+v", deleted)
	}
	if deleted.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("deleted followUpOf = %q, want %q", deleted.Data.FollowUpOf, previous.Data.RecordId)
	}
	restored := postID(t, engine, "/ticket/restore", followUp.Data.RecordId)
	if restored.Error {
		t.Fatalf("restore follow-up: %+v", restored)
	}
	if restored.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("restored followUpOf = %q, want %q", restored.Data.FollowUpOf, previous.Data.RecordId)
	}
}

func TestCreateTicketEndpointFollowUpValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()

	previous := createTicket(t, engine, ticket.StatusReady)
	if resp := postID(t, engine, "/ticket/delete", previous.RecordId); resp.Error {
		t.Fatalf("delete previous: %+v", resp)
	}

	cases := []struct {
		name       string
		followUpOf string
	}{
		{"missing previous", webUnknownTicketId},
		{"deleted previous", previous.RecordId},
		{"invalid previous", "bad-id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := postCreateTicket(t, engine, "Follow-up", "repo", "desc", ticket.StatusDraft, c.followUpOf)
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
			}
		})
	}

	list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if list.Error || list.Data.Total != 0 {
		t.Fatalf("list after failed creates = %+v, want no tickets", list)
	}

	if resp := postID(t, engine, "/ticket/restore", previous.RecordId); resp.Error {
		t.Fatalf("restore previous: %+v", resp)
	}
	created := postCreateTicket(t, engine, "Follow-up", "repo", "desc", ticket.StatusDraft, previous.RecordId)
	if created.Error {
		t.Fatalf("create follow-up after restore: %+v", created)
	}
	if created.Data.FollowUpOf != previous.RecordId {
		t.Fatalf("followUpOf = %q, want %q", created.Data.FollowUpOf, previous.RecordId)
	}
}

func TestGetTicketEndpointReturnsLiveDeletedAndErrors(t *testing.T) {
	prepare(t)
	engine := newRouter()

	previous := postCreateTicket(t, engine, "Previous Secret Title", "previous-repo", "previous secret description", ticket.StatusReady, "")
	if previous.Error {
		t.Fatalf("create previous: %+v", previous)
	}
	followUp := postCreateTicket(t, engine, "Follow-up", "repo", "desc", ticket.StatusDraft, previous.Data.RecordId)
	if followUp.Error {
		t.Fatalf("create follow-up: %+v", followUp)
	}

	rec := serve(t, engine, http.MethodGet, "/ticket/get?id="+followUp.Data.RecordId, "")
	got := decodeResp[ticket.Entry](t, rec)
	if got.Error {
		t.Fatalf("get live: %+v", got)
	}
	if got.Data.RecordId != followUp.Data.RecordId || got.Data.FollowUpOf != previous.Data.RecordId ||
		got.Data.Restorable || !got.Data.Deletable {
		t.Fatalf("get live = %+v, want follow-up entry referencing %q", got.Data, previous.Data.RecordId)
	}
	if raw := rec.Body.String(); strings.Contains(raw, "Previous Secret Title") || strings.Contains(raw, "previous secret description") {
		t.Fatalf("get live response embeds previous ticket details: %s", raw)
	}

	if resp := postID(t, engine, "/ticket/delete", previous.Data.RecordId); resp.Error {
		t.Fatalf("delete previous: %+v", resp)
	}
	gotPrevious := getTicket(t, engine, previous.Data.RecordId)
	if gotPrevious.Error {
		t.Fatalf("get deleted previous: %+v", gotPrevious)
	}
	if !gotPrevious.Data.Restorable || gotPrevious.Data.Deletable || gotPrevious.Data.RecordId != previous.Data.RecordId {
		t.Fatalf("get deleted previous = %+v, want restorable previous entry", gotPrevious.Data)
	}
	gotFollowUp := getTicket(t, engine, followUp.Data.RecordId)
	if gotFollowUp.Error || gotFollowUp.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("get follow-up after previous delete = %+v, want kept reference", gotFollowUp)
	}

	if resp := postID(t, engine, "/ticket/delete", followUp.Data.RecordId); resp.Error {
		t.Fatalf("delete follow-up: %+v", resp)
	}
	deleted := getTicket(t, engine, followUp.Data.RecordId)
	if deleted.Error || !deleted.Data.Restorable || deleted.Data.FollowUpOf != previous.Data.RecordId {
		t.Fatalf("get deleted follow-up = %+v, want restorable entry keeping followUpOf", deleted)
	}

	missing := getTicket(t, engine, webUnknownTicketId)
	if !missing.Error || missing.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("get unknown = %+v, want %q", missing, ticket.ErrCodeTicketNotFound)
	}
	for _, path := range []string{"/ticket/get", "/ticket/get?id=", "/ticket/get?id=abc", "/ticket/get?id=999999"} {
		t.Run(path, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodGet, path, ""))
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
			}
		})
	}
}

func TestNewTicketEditEndpointsFollowUpOf(t *testing.T) {
	db := prepare(t)
	engine := newRouter()

	previous := createTicket(t, engine, ticket.StatusReady)
	if resp := postID(t, engine, "/ticket/delete", previous.RecordId); resp.Error {
		t.Fatalf("delete previous: %+v", resp)
	}
	saveBody := fmt.Sprintf(
		`{"recordId":"%s","title":"Follow-up idea","home":"ticketbox","description":"desc","status":"draft","editedAt":100,"followUpOf":%q}`,
		newEditRecord1, "  "+previous.RecordId+"  ",
	)
	saved := decodeResp[editdraft.NewTicketEditEntry](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", saveBody))
	if saved.Error {
		t.Fatalf("save draft with deleted followUpOf: %+v", saved)
	}
	if saved.Data.FollowUpOf != previous.RecordId {
		t.Fatalf("saved followUpOf = %q, want trimmed %q", saved.Data.FollowUpOf, previous.RecordId)
	}
	rawSave := serve(t, engine, http.MethodPost, "/edit-draft/new/save", fmt.Sprintf(
		`{"recordId":"%s","title":"Follow-up idea 2","home":"ticketbox","description":"desc","status":"draft","editedAt":101,"followUpOf":%q}`,
		newEditRecord2, webUnknownTicketId,
	))
	if resp := decodeResp[editdraft.NewTicketEditEntry](t, rawSave); resp.Error {
		t.Fatalf("save draft with unknown followUpOf: %+v", resp)
	}

	list := getNewTicketEditList(t, engine)
	if list.Error {
		t.Fatalf("list drafts: %+v", list)
	}
	found := map[string]string{}
	for _, edit := range list.Data.Edits {
		found[edit.RecordId] = edit.FollowUpOf
	}
	if found[newEditRecord1] != previous.RecordId {
		t.Fatalf("listed follow-up draft followUpOf = %q, want %q", found[newEditRecord1], previous.RecordId)
	}
	if found[newEditRecord2] != webUnknownTicketId {
		t.Fatalf("listed unknown-reference draft followUpOf = %q, want %q", found[newEditRecord2], webUnknownTicketId)
	}

	if err := db.Exec(
		`INSERT INTO `+editdraft.TableNewTicketEdit+` (record_id, payload, edited_at) VALUES (?, ?, ?)`,
		webLegacyDraftRecord,
		`{"title":"Legacy","home":"ticketbox","description":"desc","status":"draft","imageIds":[]}`,
		1,
	).Error; err != nil {
		t.Fatalf("insert legacy draft: %v", err)
	}
	legacyList := getNewTicketEditList(t, engine)
	if legacyList.Error {
		t.Fatalf("list legacy drafts: %+v", legacyList)
	}
	legacyFound := false
	for _, edit := range legacyList.Data.Edits {
		if edit.RecordId == webLegacyDraftRecord {
			legacyFound = true
			if edit.Title != "Legacy" || edit.FollowUpOf != "" {
				t.Fatalf("legacy draft = %+v, want Legacy with empty followUpOf", edit)
			}
		}
	}
	if !legacyFound {
		t.Fatal("legacy draft missing from list")
	}

	invalid := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", fmt.Sprintf(
		`{"recordId":"%s","title":"  ","home":"ticketbox","description":"desc","status":"draft","editedAt":200,"followUpOf":%q}`,
		newEditRecord3, previous.RecordId,
	)))
	if !invalid.Error || invalid.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank draft with followUpOf = %+v, want %q", invalid, ticket.ErrCodeValidationFailed)
	}
}

func TestGetTicketEndpointMatchesListAgentAttachment(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)

	spawned := setUpSpawnedAgent(t, engine, launcher)
	listEntry := findListEntryWeb(t, engine, "/ticket/list", spawned.RecordId)
	if listEntry.AgentAttachment == nil || !listEntry.AgentAttachment.Running {
		t.Fatalf("list attachment = %+v, want running stored attachment", listEntry.AgentAttachment)
	}
	got := getTicket(t, engine, spawned.RecordId)
	if got.Error {
		t.Fatalf("get spawned: %+v", got)
	}
	if !reflect.DeepEqual(got.Data.AgentAttachment, listEntry.AgentAttachment) {
		t.Fatalf("get attachment = %+v, want list attachment %+v", got.Data.AgentAttachment, listEntry.AgentAttachment)
	}
	if got.Data.AgentChatSessionId != listEntry.AgentChatSessionId {
		t.Fatalf("get agentChatSessionId = %q, want list %q", got.Data.AgentChatSessionId, listEntry.AgentChatSessionId)
	}
	sessionId := listEntry.AgentAttachment.SessionId
	if sessionId == "" {
		t.Fatal("list attachment has no sessionId")
	}
	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error {
		t.Fatalf("list agent chats: %+v", resp)
	}
	if err := testDB.Model(&ticket.AgentChat{}).Where("session_id = ?", sessionId).Update("unread", true).Error; err != nil {
		t.Fatalf("mark unread: %v", err)
	}
	listUnread := findListEntryWeb(t, engine, "/ticket/list", spawned.RecordId)
	gotUnread := getTicket(t, engine, spawned.RecordId)
	if gotUnread.Error {
		t.Fatalf("get spawned unread: %+v", gotUnread)
	}
	if !reflect.DeepEqual(gotUnread.Data.AgentAttachment, listUnread.AgentAttachment) ||
		gotUnread.Data.AgentAttachment == nil || !gotUnread.Data.AgentAttachment.Unread {
		t.Fatalf("get unread attachment = %+v, want list %+v with unread true", gotUnread.Data.AgentAttachment, listUnread.AgentAttachment)
	}

	remark := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, remark.RecordId, ticket.StatusFollowed, "took it session=ses_get_remark"); resp.Error {
		t.Fatalf("followed with remark: %+v", resp)
	}
	listRemark := findListEntryWeb(t, engine, "/ticket/list", remark.RecordId)
	if listRemark.AgentAttachment == nil || listRemark.AgentAttachment.SessionId != "ses_get_remark" {
		t.Fatalf("list remark attachment = %+v, want fallback ses_get_remark", listRemark.AgentAttachment)
	}
	gotRemark := getTicket(t, engine, remark.RecordId)
	if gotRemark.Error {
		t.Fatalf("get remark: %+v", gotRemark)
	}
	if !reflect.DeepEqual(gotRemark.Data.AgentAttachment, listRemark.AgentAttachment) {
		t.Fatalf("get remark attachment = %+v, want list %+v", gotRemark.Data.AgentAttachment, listRemark.AgentAttachment)
	}
	if gotRemark.Data.AgentChatSessionId != listRemark.AgentChatSessionId {
		t.Fatalf("get remark agentChatSessionId = %q, want list %q", gotRemark.Data.AgentChatSessionId, listRemark.AgentChatSessionId)
	}

	if del := postID(t, engine, "/ticket/delete", spawned.RecordId); del.Error {
		t.Fatalf("delete spawned: %+v", del)
	}
	listDeleted := findListEntryWeb(t, engine, "/ticket/deleted", spawned.RecordId)
	gotDeleted := getTicket(t, engine, spawned.RecordId)
	if gotDeleted.Error || !gotDeleted.Data.Restorable {
		t.Fatalf("get deleted = %+v, want restorable entry", gotDeleted)
	}
	if !reflect.DeepEqual(gotDeleted.Data.AgentAttachment, listDeleted.AgentAttachment) {
		t.Fatalf("get deleted attachment = %+v, want list %+v", gotDeleted.Data.AgentAttachment, listDeleted.AgentAttachment)
	}
	if gotDeleted.Data.AgentChatSessionId != listDeleted.AgentChatSessionId {
		t.Fatalf("get deleted agentChatSessionId = %q, want list %q", gotDeleted.Data.AgentChatSessionId, listDeleted.AgentChatSessionId)
	}
}
