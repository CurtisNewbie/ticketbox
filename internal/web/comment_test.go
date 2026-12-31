// Seam: web HTTP handlers — /ticket/comment and /ticket/comments through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

func postComment(t *testing.T, engine *gin.Engine, id, content string) miso.GnResp[ticket.Comment] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"content":%q}`, id, content)
	return decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment", body))
}

func TestCommentEndpointAppendsAndReturnsCreatedComment(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)

	resp := postComment(t, engine, created.RecordId, "  agent note  ")
	if resp.Error {
		t.Fatalf("comment: %+v", resp)
	}
	if resp.Data.Content != "agent note" {
		t.Fatalf("content = %q, want trimmed %q", resp.Data.Content, "agent note")
	}
	if resp.Data.Time.IsZero() {
		t.Fatal("comment time is zero, want server time")
	}
}

func TestCommentEndpointSourceDefaultsToAgentAcceptsUserAndRejectsInvalid(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)

	agentResp := postComment(t, engine, created.RecordId, "agent note")
	if agentResp.Error {
		t.Fatalf("default comment: %+v", agentResp)
	}
	if agentResp.Data.Source != ticket.CommentSourceAgent {
		t.Fatalf("default source = %q, want %q", agentResp.Data.Source, ticket.CommentSourceAgent)
	}
	if agentResp.Data.Id == "" {
		t.Fatal("default comment id is empty")
	}

	userBody := fmt.Sprintf(`{"id":%q,"content":"user note","source":"user"}`, created.RecordId)
	userResp := decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment", userBody))
	if userResp.Error {
		t.Fatalf("user comment: %+v", userResp)
	}
	if userResp.Data.Source != ticket.CommentSourceUser {
		t.Fatalf("user source = %q, want %q", userResp.Data.Source, ticket.CommentSourceUser)
	}
	if userResp.Data.Id == "" || userResp.Data.Id == agentResp.Data.Id {
		t.Fatalf("user comment id = %q, want non-empty id distinct from %q", userResp.Data.Id, agentResp.Data.Id)
	}

	invalidBody := fmt.Sprintf(`{"id":%q,"content":"bad source","source":"bot"}`, created.RecordId)
	invalid := decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment", invalidBody))
	if !invalid.Error || invalid.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("invalid source response = %+v, want %q", invalid, ticket.ErrCodeValidationFailed)
	}

	got := getComments(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments: %+v", got)
	}
	if len(got.Data.Comments) != 2 {
		t.Fatalf("comments = %+v, want two", got.Data.Comments)
	}
	if got.Data.Comments[0].Content != "user note" || got.Data.Comments[0].Source != ticket.CommentSourceUser || got.Data.Comments[0].Id != userResp.Data.Id {
		t.Fatalf("newest comment = %+v, want user note with id %q source user", got.Data.Comments[0], userResp.Data.Id)
	}
	if got.Data.Comments[1].Content != "agent note" || got.Data.Comments[1].Source != ticket.CommentSourceAgent || got.Data.Comments[1].Id != agentResp.Data.Id {
		t.Fatalf("older comment = %+v, want agent note with id %q source agent", got.Data.Comments[1], agentResp.Data.Id)
	}
}

type commentsRespData struct {
	Comments  []ticket.Comment `json:"comments"`
	MaxImages int              `json:"maxImages"`
}

func getComments(t *testing.T, engine *gin.Engine, id string) miso.GnResp[commentsRespData] {
	t.Helper()
	return decodeResp[commentsRespData](t, serve(t, engine, http.MethodGet, "/ticket/comments?id="+id, ""))
}

func TestListCommentsEndpointReturnsNewestFirstAndEmptyArray(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	empty := getComments(t, engine, created.RecordId)
	if empty.Error {
		t.Fatalf("comments: %+v", empty)
	}
	if empty.Data.Comments == nil || len(empty.Data.Comments) != 0 {
		t.Fatalf("empty comments = %+v, want empty array", empty.Data.Comments)
	}
	if empty.Data.MaxImages != 20 {
		t.Fatalf("empty comments maxImages = %d, want 20", empty.Data.MaxImages)
	}
	raw := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	if !strings.Contains(raw.Body.String(), `"comments":[]`) {
		t.Fatalf("empty comments body = %s, want empty array", raw.Body.String())
	}

	for _, content := range []string{"first", "second"} {
		if resp := postComment(t, engine, created.RecordId, content); resp.Error {
			t.Fatalf("post comment %q: %+v", content, resp)
		}
	}
	got := getComments(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments: %+v", got)
	}
	want := []string{"second", "first"}
	if len(got.Data.Comments) != len(want) {
		t.Fatalf("comments = %+v, want %v", got.Data.Comments, want)
	}
	for i, content := range want {
		if got.Data.Comments[i].Content != content {
			t.Fatalf("comments[%d] = %q, want %q (newest first)", i, got.Data.Comments[i].Content, content)
		}
		if got.Data.Comments[i].Time.IsZero() {
			t.Fatalf("comments[%d] time is zero", i)
		}
	}
}

func TestCommentEndpointErrorCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	live := createTicket(t, engine, ticket.StatusReady)

	if resp := postComment(t, engine, "999999", "   "); resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank content on unknown id errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
	}
	if resp := postComment(t, engine, "999999", "note"); resp.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown id errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketNotFound)
	}

	deleted := createTicket(t, engine, ticket.StatusDraft)
	if resp := postID(t, engine, "/ticket/delete", deleted.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	if resp := postComment(t, engine, deleted.RecordId, "note"); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("deleted ticket errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}

	if resp := postComment(t, engine, live.RecordId, "  ok  "); resp.Error {
		t.Fatalf("live comment: %+v", resp)
	}
}

func TestListCommentsEndpointAllowsDeletedAndRejectsMissingOrUnknownId(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	if resp := postComment(t, engine, created.RecordId, "before delete"); resp.Error {
		t.Fatalf("comment: %+v", resp)
	}
	if resp := postID(t, engine, "/ticket/delete", created.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}

	got := getComments(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments for deleted ticket: %+v", got)
	}
	if len(got.Data.Comments) != 1 || got.Data.Comments[0].Content != "before delete" {
		t.Fatalf("comments = %+v, want comment before delete", got.Data.Comments)
	}

	cases := []struct {
		query string
		code  string
	}{
		{"?id=999999", ticket.ErrCodeTicketNotFound},
		{"?id=", ticket.ErrCodeValidationFailed},
		{"?id=%20%20", ticket.ErrCodeValidationFailed},
		{"", ticket.ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run("query "+c.query, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/comments"+c.query, ""))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %q", resp, c.code)
			}
		})
	}
}

func TestCommentResponsesIncludeSourceLabelAndListMaxImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)

	agentRec := serve(t, engine, http.MethodPost, "/ticket/comment", fmt.Sprintf(`{"id":%q,"content":"agent note"}`, created.RecordId))
	agentResp := decodeResp[ticket.Comment](t, agentRec)
	if agentResp.Error {
		t.Fatalf("agent comment: %+v", agentResp)
	}
	if !strings.Contains(agentRec.Body.String(), `"sourceLabel":"Agent"`) {
		t.Fatalf("agent comment body = %s, want sourceLabel Agent", agentRec.Body.String())
	}

	userRec := serve(t, engine, http.MethodPost, "/ticket/comment", fmt.Sprintf(`{"id":%q,"content":"user note","source":"user"}`, created.RecordId))
	userResp := decodeResp[ticket.Comment](t, userRec)
	if userResp.Error {
		t.Fatalf("user comment: %+v", userResp)
	}
	if !strings.Contains(userRec.Body.String(), `"sourceLabel":"User"`) {
		t.Fatalf("user comment body = %s, want sourceLabel User", userRec.Body.String())
	}

	updateRec := serve(t, engine, http.MethodPost, "/ticket/comment/update", fmt.Sprintf(`{"id":%q,"commentId":%q,"content":"edited user note"}`, created.RecordId, userResp.Data.Id))
	updateResp := decodeResp[ticket.Comment](t, updateRec)
	if updateResp.Error {
		t.Fatalf("update comment: %+v", updateResp)
	}
	if !strings.Contains(updateRec.Body.String(), `"sourceLabel":"User"`) || updateResp.Data.Source != ticket.CommentSourceUser {
		t.Fatalf("update comment body = %s, want preserved source user and sourceLabel User", updateRec.Body.String())
	}

	listRec := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	got := decodeResp[commentsRespData](t, listRec)
	if got.Error {
		t.Fatalf("comments: %+v", got)
	}
	if got.Data.MaxImages != 20 {
		t.Fatalf("maxImages = %d, want 20", got.Data.MaxImages)
	}
	if len(got.Data.Comments) != 2 {
		t.Fatalf("comments = %+v, want two", got.Data.Comments)
	}
	if !strings.Contains(listRec.Body.String(), `"sourceLabel":"User"`) || !strings.Contains(listRec.Body.String(), `"sourceLabel":"Agent"`) {
		t.Fatalf("comments body = %s, want sourceLabel User and Agent", listRec.Body.String())
	}
}

func TestTicketEntryResponsesOmitCommentsAndSearchIgnoresThem(t *testing.T) {
	prepare(t)
	engine := newRouter()

	checkEntry := func(name, method, path, body string) {
		t.Helper()
		rec := serve(t, engine, method, path, body)
		resp := decodeResp[any](t, rec)
		if resp.Error {
			t.Fatalf("%s: %+v", name, resp)
		}
		if strings.Contains(rec.Body.String(), `"comments"`) {
			t.Fatalf("%s body = %s, want no comments field", name, rec.Body.String())
		}
	}

	home := ensureWebHomeOption(t, "ticketbox")
	createRec := serve(t, engine, http.MethodPost, "/ticket/create", fmt.Sprintf(`{"title":"Alpha","home":%q,"description":"d","status":"draft"}`, home))
	createResp := decodeResp[ticket.Entry](t, createRec)
	if createResp.Error {
		t.Fatalf("create: %+v", createResp)
	}
	if strings.Contains(createRec.Body.String(), `"comments"`) {
		t.Fatalf("create body = %s, want no comments field", createRec.Body.String())
	}
	id := createResp.Data.RecordId
	if resp := postComment(t, engine, id, "uniquecommentword"); resp.Error {
		t.Fatalf("comment: %+v", resp)
	}

	checkEntry("list", http.MethodGet, "/ticket/list", "")
	checkEntry("update", http.MethodPost, "/ticket/update", fmt.Sprintf(`{"id":%q,"title":"Beta","home":%q,"description":"d"}`, id, home))
	checkEntry("status", http.MethodPost, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"ready","remark":""}`, id))
	checkEntry("delete", http.MethodPost, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, id))
	checkEntry("deleted list", http.MethodGet, "/ticket/deleted", "")
	checkEntry("restore", http.MethodPost, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, id))

	search := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list?q=uniquecommentword", ""))
	if search.Error {
		t.Fatalf("search: %+v", search)
	}
	if search.Data.Total != 0 || len(search.Data.Tickets) != 0 {
		t.Fatalf("search matched comment content = %+v, want none", search.Data)
	}
}
