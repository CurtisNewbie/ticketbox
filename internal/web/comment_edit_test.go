// Seam: web HTTP handlers — /ticket/comment/update and /ticket/comment/delete through the miso gin
// router.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

func postCommentUpdate(t *testing.T, engine *gin.Engine, body map[string]any) miso.GnResp[ticket.Comment] {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal update body: %v", err)
	}
	return decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment/update", string(raw)))
}

func postCommentDelete(t *testing.T, engine *gin.Engine, body map[string]any) miso.GnResp[deleteCommentRes] {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal delete body: %v", err)
	}
	return decodeResp[deleteCommentRes](t, serve(t, engine, http.MethodPost, "/ticket/comment/delete", string(raw)))
}

type deleteCommentRes struct {
	RecordId           string `json:"id"`
	CommentCount       int    `json:"commentCount"`
	UnreadCommentCount int    `json:"unreadCommentCount"`
}

func TestCommentUpdateEndpointEditsCommentKeepingSourceAndTime(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)

	agentComment := postComment(t, engine, created.RecordId, "agent note")
	if agentComment.Error {
		t.Fatalf("agent comment: %+v", agentComment)
	}
	userResp := decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment",
		fmt.Sprintf(`{"id":%q,"content":"user note","source":"user"}`, created.RecordId)))
	if userResp.Error {
		t.Fatalf("user comment: %+v", userResp)
	}
	rawBefore := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	if strings.Contains(rawBefore.Body.String(), `"editedAt"`) {
		t.Fatalf("comments before edit = %s, want no editedAt", rawBefore.Body.String())
	}

	time.Sleep(5 * time.Millisecond)
	before := time.Now().UnixMilli()
	updated := postCommentUpdate(t, engine, map[string]any{
		"id":        created.RecordId,
		"commentId": agentComment.Data.Id,
		"content":   "  edited agent note  ",
	})
	after := time.Now().UnixMilli()
	if updated.Error {
		t.Fatalf("update: %+v", updated)
	}
	if updated.Data.Id != agentComment.Data.Id {
		t.Fatalf("id = %q, want %q", updated.Data.Id, agentComment.Data.Id)
	}
	if updated.Data.Content != "edited agent note" {
		t.Fatalf("content = %q, want trimmed", updated.Data.Content)
	}
	if updated.Data.Source != ticket.CommentSourceAgent {
		t.Fatalf("source = %q, want preserved %q", updated.Data.Source, ticket.CommentSourceAgent)
	}
	if updated.Data.Time.UnixMilli() != agentComment.Data.Time.UnixMilli() {
		t.Fatalf("time = %v, want preserved %v", updated.Data.Time, agentComment.Data.Time)
	}
	if updated.Data.EditedAt == nil {
		t.Fatal("editedAt = nil, want edit time")
	}
	if updated.Data.EditedAt.UnixMilli() < before || updated.Data.EditedAt.UnixMilli() > after {
		t.Fatalf("editedAt = %d, want between %d and %d", updated.Data.EditedAt.UnixMilli(), before, after)
	}

	userUpdated := postCommentUpdate(t, engine, map[string]any{
		"id":        created.RecordId,
		"commentId": userResp.Data.Id,
		"content":   "edited user note",
	})
	if userUpdated.Error {
		t.Fatalf("update user comment: %+v", userUpdated)
	}
	if userUpdated.Data.Source != ticket.CommentSourceUser || userUpdated.Data.Content != "edited user note" {
		t.Fatalf("user updated = %+v, want preserved user source and edited content", userUpdated.Data)
	}

	got := getComments(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments: %+v", got)
	}
	if len(got.Data.Comments) != 2 {
		t.Fatalf("comments = %+v, want two in original order", got.Data.Comments)
	}
	if got.Data.Comments[0].Id != userResp.Data.Id || got.Data.Comments[0].Content != "edited user note" ||
		got.Data.Comments[0].EditedAt == nil || got.Data.Comments[0].EditedAt.UnixMilli() != userUpdated.Data.EditedAt.UnixMilli() {
		t.Fatalf("newest comment = %+v, want edited user comment", got.Data.Comments[0])
	}
	if got.Data.Comments[1].Id != agentComment.Data.Id || got.Data.Comments[1].Content != "edited agent note" ||
		got.Data.Comments[1].EditedAt == nil || got.Data.Comments[1].EditedAt.UnixMilli() != updated.Data.EditedAt.UnixMilli() {
		t.Fatalf("older comment = %+v, want edited agent comment", got.Data.Comments[1])
	}
	rawAfter := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	if !strings.Contains(rawAfter.Body.String(), `"editedAt"`) {
		t.Fatalf("comments after edit = %s, want editedAt present", rawAfter.Body.String())
	}
}

func TestCommentUpdateEndpointErrorsAndStatuses(t *testing.T) {
	prepare(t)
	engine := newRouter()
	live := createTicket(t, engine, ticket.StatusReady)
	comment := postComment(t, engine, live.RecordId, "note")
	if comment.Error {
		t.Fatalf("comment: %+v", comment)
	}

	cases := []struct {
		name string
		body map[string]any
		code string
	}{
		{"blank id", map[string]any{"id": " ", "commentId": comment.Data.Id, "content": "x"}, ticket.ErrCodeValidationFailed},
		{"blank commentId", map[string]any{"id": live.RecordId, "commentId": " ", "content": "x"}, ticket.ErrCodeValidationFailed},
		{"empty content", map[string]any{"id": live.RecordId, "commentId": comment.Data.Id, "content": "  "}, ticket.ErrCodeValidationFailed},
		{"unknown ticket", map[string]any{"id": "424242", "commentId": comment.Data.Id, "content": "x"}, ticket.ErrCodeTicketNotFound},
		{"unknown comment", map[string]any{"id": live.RecordId, "commentId": "424242", "content": "x"}, ticket.ErrCodeCommentNotFound},
		{"unknown image", map[string]any{"id": live.RecordId, "commentId": comment.Data.Id, "content": "x", "imageIds": []string{"20123456789ABCDEFGHJKMNPQR0"}}, ticket.ErrCodeTicketImageNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := postCommentUpdate(t, engine, c.body)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", resp, c.code)
			}
			got := getComments(t, engine, live.RecordId)
			if got.Error || len(got.Data.Comments) != 1 || got.Data.Comments[0].Id != comment.Data.Id ||
				got.Data.Comments[0].Content != "note" || got.Data.Comments[0].EditedAt != nil {
				t.Fatalf("comments after %s = %+v, want unchanged", c.name, got.Data.Comments)
			}
		})
	}

	deleted := createTicket(t, engine, ticket.StatusDraft)
	deletedComment := postComment(t, engine, deleted.RecordId, "keep")
	if deletedComment.Error {
		t.Fatalf("deleted ticket comment: %+v", deletedComment)
	}
	if resp := postID(t, engine, "/ticket/delete", deleted.RecordId); resp.Error {
		t.Fatalf("delete ticket: %+v", resp)
	}
	if resp := postCommentUpdate(t, engine, map[string]any{"id": deleted.RecordId, "commentId": deletedComment.Data.Id, "content": "x"}); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("deleted ticket update = %+v, want %s", resp, ticket.ErrCodeTicketReadOnly)
	}
	gotDeleted := getComments(t, engine, deleted.RecordId)
	if gotDeleted.Error || len(gotDeleted.Data.Comments) != 1 || gotDeleted.Data.Comments[0].Content != "keep" {
		t.Fatalf("deleted ticket comments = %+v, want unchanged and readable", gotDeleted)
	}

	for _, status := range []string{ticket.StatusDraft, ticket.StatusReady, ticket.StatusFollowed, ticket.StatusDone, ticket.StatusClosed} {
		t.Run("status "+status, func(t *testing.T) {
			tk := createTicketInStatus(t, engine, status)
			posted := postComment(t, engine, tk.RecordId, "before")
			if posted.Error {
				t.Fatalf("comment: %+v", posted)
			}
			statusImg := uploadTestImage(t, engine, status+".png", testPNG())
			updated := postCommentUpdate(t, engine, map[string]any{
				"id": tk.RecordId, "commentId": posted.Data.Id, "content": "after " + status, "imageIds": []string{statusImg.Id},
			})
			if updated.Error {
				t.Fatalf("update in %s: %+v", status, updated)
			}
			if updated.Data.Content != "after "+status || updated.Data.EditedAt == nil {
				t.Fatalf("updated in %s = %+v, want edited content and editedAt", status, updated.Data)
			}
			requireImagesEqual(t, "update images in "+status, imagesOfUpdate(updated.Data.Images), []imageMetaResp{statusImg})
		})
	}
}

func createTicketInStatus(t *testing.T, engine *gin.Engine, status string) ticket.Entry {
	t.Helper()
	switch status {
	case ticket.StatusDraft, ticket.StatusReady:
		return createTicket(t, engine, status)
	case ticket.StatusClosed:
		created := createTicket(t, engine, ticket.StatusDraft)
		if resp := postStatus(t, engine, created.RecordId, ticket.StatusClosed); resp.Error {
			t.Fatalf("move to closed: %+v", resp)
		}
		return created
	case ticket.StatusFollowed:
		created := createTicket(t, engine, ticket.StatusReady)
		if resp := postStatus(t, engine, created.RecordId, ticket.StatusFollowed); resp.Error {
			t.Fatalf("move to followed: %+v", resp)
		}
		return created
	case ticket.StatusDone:
		created := createTicket(t, engine, ticket.StatusReady)
		if resp := postStatus(t, engine, created.RecordId, ticket.StatusFollowed); resp.Error {
			t.Fatalf("move to followed: %+v", resp)
		}
		if resp := postStatus(t, engine, created.RecordId, ticket.StatusDone); resp.Error {
			t.Fatalf("move to done: %+v", resp)
		}
		return created
	}
	t.Fatalf("unknown status %q", status)
	return ticket.Entry{}
}

func TestCommentUpdateEndpointImageIdsReplacementSemantics(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	a := uploadTestImage(t, engine, "a.png", testPNG())
	b := uploadTestImage(t, engine, "b.jpg", testJPEG())
	c := uploadTestImage(t, engine, "c.gif", testGIF())
	comment := postCommentWithImages(t, engine, map[string]any{
		"id":       created.RecordId,
		"content":  "original",
		"source":   "user",
		"imageIds": []string{a.Id, b.Id},
	})
	if comment.Error {
		t.Fatalf("comment with images: %+v", comment)
	}

	omitted := postCommentUpdate(t, engine, map[string]any{
		"id":        created.RecordId,
		"commentId": comment.Data.Id,
		"content":   "text change",
	})
	if omitted.Error {
		t.Fatalf("update omitted imageIds: %+v", omitted)
	}
	requireImagesEqual(t, "omitted imageIds", imagesOfUpdate(omitted.Data.Images), []imageMetaResp{a, b})

	nullIds := postCommentUpdate(t, engine, map[string]any{
		"id":        created.RecordId,
		"commentId": comment.Data.Id,
		"content":   "text change null",
		"imageIds":  nil,
	})
	if nullIds.Error {
		t.Fatalf("update null imageIds: %+v", nullIds)
	}
	requireImagesEqual(t, "null imageIds", imagesOfUpdate(nullIds.Data.Images), []imageMetaResp{a, b})

	replaced := postCommentUpdate(t, engine, map[string]any{
		"id":        created.RecordId,
		"commentId": comment.Data.Id,
		"content":   "reordered",
		"imageIds":  []string{b.Id, c.Id, a.Id},
	})
	if replaced.Error {
		t.Fatalf("update replacement list: %+v", replaced)
	}
	requireImagesEqual(t, "replacement list", imagesOfUpdate(replaced.Data.Images), []imageMetaResp{b, c, a})

	cleared := postCommentUpdate(t, engine, map[string]any{
		"id":        created.RecordId,
		"commentId": comment.Data.Id,
		"content":   "no images",
		"imageIds":  []string{},
	})
	if cleared.Error {
		t.Fatalf("update clear images: %+v", cleared)
	}
	requireImagesEqual(t, "clear images", imagesOfUpdate(cleared.Data.Images), []imageMetaResp{})
	got := getCommentsWithImages(t, engine, created.RecordId)
	if got.Error || len(got.Data.Comments) != 1 {
		t.Fatalf("comments after clear = %+v, want one", got)
	}
	requireImagesEqual(t, "listed cleared images", got.Data.Comments[0].Images, []imageMetaResp{})
	raw := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	if !strings.Contains(raw.Body.String(), `"images":[]`) {
		t.Fatalf("comments body = %s, want empty images array", raw.Body.String())
	}
	if rec := serve(t, engine, http.MethodGet, a.Url, ""); rec.Code != http.StatusOK {
		t.Fatalf("detached image download status = %d, want 200 until unbound sweep", rec.Code)
	}

	fresh := uploadTestImage(t, engine, "fresh.png", testPNG())
	foreign := uploadTestImage(t, engine, "foreign.png", testPNG())
	if resp := createTicketWithImages(t, engine, "draft", []string{foreign.Id}); resp.Error {
		t.Fatalf("create foreign owner: %+v", resp)
	}
	if resp := postCommentUpdate(t, engine, map[string]any{
		"id": created.RecordId, "commentId": comment.Data.Id, "content": "x", "imageIds": []string{"20123456789ABCDEFGHJKMNPQR0"},
	}); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketImageNotFound {
		t.Fatalf("unknown image response = %+v, want %s", resp, ticket.ErrCodeTicketImageNotFound)
	}
	if resp := postCommentUpdate(t, engine, map[string]any{
		"id": created.RecordId, "commentId": comment.Data.Id, "content": "x", "imageIds": []string{foreign.Id},
	}); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("foreign image response = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	retry := postCommentUpdate(t, engine, map[string]any{
		"id": created.RecordId, "commentId": comment.Data.Id, "content": "retry", "imageIds": []string{fresh.Id},
	})
	if retry.Error {
		t.Fatalf("fresh image should remain unbound after failures: %+v", retry)
	}
	requireImagesEqual(t, "retry images", imagesOfUpdate(retry.Data.Images), []imageMetaResp{fresh})
}

func TestCommentDeleteEndpointRemovesCommentAndReturnsCounts(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	img := uploadTestImage(t, engine, "gone.png", testPNG())
	killed := postCommentWithImages(t, engine, map[string]any{
		"id":       created.RecordId,
		"content":  "delete me",
		"imageIds": []string{img.Id},
	})
	if killed.Error {
		t.Fatalf("killed comment: %+v", killed)
	}
	kept := postCommentWithImages(t, engine, map[string]any{
		"id":      created.RecordId,
		"content": "keep me",
	})
	if kept.Error {
		t.Fatalf("kept comment: %+v", kept)
	}

	resp := postCommentDelete(t, engine, map[string]any{"id": created.RecordId, "commentId": killed.Data.Id})
	if resp.Error {
		t.Fatalf("delete comment: %+v", resp)
	}
	if resp.Data.RecordId != created.RecordId || resp.Data.CommentCount != 1 || resp.Data.UnreadCommentCount != 1 {
		t.Fatalf("delete response = %+v, want id %q commentCount 1 unreadCommentCount 1", resp.Data, created.RecordId)
	}
	got := getCommentsWithImages(t, engine, created.RecordId)
	if got.Error || len(got.Data.Comments) != 1 || got.Data.Comments[0].Id != kept.Data.Id {
		t.Fatalf("comments after delete = %+v, want only kept comment", got)
	}
	if rec := serve(t, engine, http.MethodGet, img.Url, ""); !strings.Contains(rec.Body.String(), ticket.ErrCodeTicketImageNotFound) {
		t.Fatalf("deleted comment image download = status %d body %s, want %s", rec.Code, rec.Body.String(), ticket.ErrCodeTicketImageNotFound)
	}
	if entry := listTicket(t, engine, created.RecordId); entry.UnreadCommentCount != 1 {
		t.Fatalf("listed unreadCommentCount = %d, want 1", entry.UnreadCommentCount)
	}

	errorsCases := []struct {
		name string
		body map[string]any
		code string
	}{
		{"blank id", map[string]any{"id": " ", "commentId": kept.Data.Id}, ticket.ErrCodeValidationFailed},
		{"blank commentId", map[string]any{"id": created.RecordId, "commentId": " "}, ticket.ErrCodeValidationFailed},
		{"unknown ticket", map[string]any{"id": "424242", "commentId": kept.Data.Id}, ticket.ErrCodeTicketNotFound},
		{"unknown comment", map[string]any{"id": created.RecordId, "commentId": "424242"}, ticket.ErrCodeCommentNotFound},
	}
	for _, c := range errorsCases {
		t.Run(c.name, func(t *testing.T) {
			resp := postCommentDelete(t, engine, c.body)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", resp, c.code)
			}
			got := getCommentsWithImages(t, engine, created.RecordId)
			if got.Error || len(got.Data.Comments) != 1 || got.Data.Comments[0].Id != kept.Data.Id {
				t.Fatalf("comments after %s = %+v, want unchanged", c.name, got)
			}
		})
	}

	deleted := createTicket(t, engine, ticket.StatusDraft)
	deletedComment := postComment(t, engine, deleted.RecordId, "stay")
	if deletedComment.Error {
		t.Fatalf("deleted ticket comment: %+v", deletedComment)
	}
	if resp := postID(t, engine, "/ticket/delete", deleted.RecordId); resp.Error {
		t.Fatalf("delete ticket: %+v", resp)
	}
	if resp := postCommentDelete(t, engine, map[string]any{"id": deleted.RecordId, "commentId": deletedComment.Data.Id}); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("deleted ticket delete = %+v, want %s", resp, ticket.ErrCodeTicketReadOnly)
	}
	gotDeleted := getComments(t, engine, deleted.RecordId)
	if gotDeleted.Error || len(gotDeleted.Data.Comments) != 1 || gotDeleted.Data.Comments[0].Id != deletedComment.Data.Id {
		t.Fatalf("deleted ticket comments = %+v, want unchanged and readable", gotDeleted)
	}

	for _, status := range []string{ticket.StatusDraft, ticket.StatusReady, ticket.StatusFollowed, ticket.StatusDone, ticket.StatusClosed} {
		t.Run("status "+status, func(t *testing.T) {
			tk := createTicketInStatus(t, engine, status)
			posted := postComment(t, engine, tk.RecordId, "before")
			if posted.Error {
				t.Fatalf("comment: %+v", posted)
			}
			result := postCommentDelete(t, engine, map[string]any{"id": tk.RecordId, "commentId": posted.Data.Id})
			if result.Error {
				t.Fatalf("delete in %s: %+v", status, result)
			}
			if result.Data.CommentCount != 0 || result.Data.UnreadCommentCount != 0 {
				t.Fatalf("delete in %s = %+v, want 0/0", status, result.Data)
			}
		})
	}
}

func TestTicketEventsDeliversOnCommentUpdateAndDeleteOnlyWhenSuccessful(t *testing.T) {
	prepare(t)
	srv := newTicketServer(t)
	seeded := createTicketViaHTTP(t, srv.URL, ticket.StatusReady)
	status, raw := postHTTP(t, srv.URL, "/ticket/comment", fmt.Sprintf(`{"id":%q,"content":"note"}`, seeded.RecordId))
	if status != http.StatusOK {
		t.Fatalf("POST /ticket/comment status = %d body %q", status, string(raw))
	}
	var created miso.GnResp[ticket.Comment]
	if err := json.Unmarshal(raw, &created); err != nil || created.Error {
		t.Fatalf("decode comment response %q: %v %+v", string(raw), err, created)
	}
	sub := openTicketEvents(t, srv.URL)
	postExpectError(t, srv.URL, "/ticket/comment/update", fmt.Sprintf(`{"id":%q,"commentId":"424242","content":"x"}`, seeded.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/comment/update", fmt.Sprintf(`{"id":%q,"commentId":%q,"content":"edited"}`, seeded.RecordId, created.Data.Id))
	expectTicketsChanged(t, sub)

	postExpectError(t, srv.URL, "/ticket/comment/delete", fmt.Sprintf(`{"id":%q,"commentId":"424242"}`, seeded.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/comment/delete", fmt.Sprintf(`{"id":%q,"commentId":%q}`, seeded.RecordId, created.Data.Id))
	expectTicketsChanged(t, sub)
}

func imagesOfUpdate(images []ticket.TicketImage) []imageMetaResp {
	result := make([]imageMetaResp, 0, len(images))
	for _, image := range images {
		result = append(result, imageMetaResp{Id: image.RecordId, Filename: image.Filename, ContentType: image.ContentType, Size: image.Size, Url: image.Url})
	}
	return result
}
