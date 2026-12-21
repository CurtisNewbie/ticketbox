// Seam: web HTTP handlers — /ticket/comment imageIds, /ticket/comments image metadata and
// /ticket/image downloads for comment images through the miso gin router.
package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type commentImageData struct {
	Id      string          `json:"id"`
	Content string          `json:"content"`
	Source  string          `json:"source"`
	Images  []imageMetaResp `json:"images"`
}

func postCommentWithImages(t *testing.T, engine *gin.Engine, body map[string]any) miso.GnResp[commentImageData] {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal comment body: %v", err)
	}
	return decodeResp[commentImageData](t, serve(t, engine, http.MethodPost, "/ticket/comment", string(raw)))
}

type commentsImagesData struct {
	Comments []struct {
		Id      string          `json:"id"`
		Content string          `json:"content"`
		Source  string          `json:"source"`
		Images  []imageMetaResp `json:"images"`
	} `json:"comments"`
}

func getCommentsWithImages(t *testing.T, engine *gin.Engine, id string) miso.GnResp[commentsImagesData] {
	t.Helper()
	return decodeResp[commentsImagesData](t, serve(t, engine, http.MethodGet, "/ticket/comments?id="+id, ""))
}

func TestCommentEndpointBindsImagesAndListsOrderedMetadataWithDownloadUrls(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	first := uploadTestImage(t, engine, "first.png", testPNG())
	second := uploadTestImage(t, engine, "second.jpg", testJPEG())

	resp := postCommentWithImages(t, engine, map[string]any{
		"id":       created.RecordId,
		"content":  "   ",
		"source":   "user",
		"imageIds": []string{second.Id, first.Id},
	})
	if resp.Error {
		t.Fatalf("comment with images: %+v", resp)
	}
	if resp.Data.Content != "" || resp.Data.Source != ticket.CommentSourceUser {
		t.Fatalf("created comment = %+v, want trimmed empty content and user source", resp.Data)
	}
	want := []imageMetaResp{second, first}
	requireImagesEqual(t, "created comment", resp.Data.Images, want)

	textOnly := postCommentWithImages(t, engine, map[string]any{
		"id":      created.RecordId,
		"content": "text only",
	})
	if textOnly.Error {
		t.Fatalf("text-only comment: %+v", textOnly)
	}
	requireImagesEqual(t, "text-only comment", textOnly.Data.Images, []imageMetaResp{})

	got := getCommentsWithImages(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments: %+v", got)
	}
	if len(got.Data.Comments) != 2 {
		t.Fatalf("comments = %+v, want two", got.Data.Comments)
	}
	if got.Data.Comments[0].Content != "text only" {
		t.Fatalf("newest comment = %+v, want text only", got.Data.Comments[0])
	}
	requireImagesEqual(t, "text-only comment list", got.Data.Comments[0].Images, []imageMetaResp{})
	if got.Data.Comments[1].Id != resp.Data.Id {
		t.Fatalf("older comment id = %q, want %q", got.Data.Comments[1].Id, resp.Data.Id)
	}
	requireImagesEqual(t, "image comment list", got.Data.Comments[1].Images, want)

	raw := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	if !strings.Contains(raw.Body.String(), `"images":[]`) {
		t.Fatalf("comments body = %s, want text-only comment images to be []", raw.Body.String())
	}

	requireImagesEqual(t, "ticket entry", listTicketEntry(t, engine, created.RecordId).Images, []imageMetaResp{})

	for _, wantImg := range []struct {
		img  imageMetaResp
		data []byte
	}{
		{second, testJPEG()},
		{first, testPNG()},
	} {
		rec := serve(t, engine, http.MethodGet, wantImg.img.Url, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("download %s status = %d, want 200; body=%s", wantImg.img.Id, rec.Code, rec.Body.String())
		}
		if !bytes.Equal(rec.Body.Bytes(), wantImg.data) {
			t.Fatalf("download %s bytes = %q, want exact uploaded bytes", wantImg.img.Id, rec.Body.Bytes())
		}
	}
}

func TestCommentEndpointRejectsInvalidImageIdsAtomically(t *testing.T) {
	prepare(t)
	engine := newRouter()
	live := createTicket(t, engine, ticket.StatusReady)
	okImg := uploadTestImage(t, engine, "ok.png", testPNG())
	fresh := uploadTestImage(t, engine, "fresh.png", testPNG())
	foreign := uploadTestImage(t, engine, "foreign.png", testPNG())
	owner := createTicketWithImages(t, engine, "draft", []string{foreign.Id})
	if owner.Error {
		t.Fatalf("owner create: %+v", owner)
	}
	baseline := postCommentWithImages(t, engine, map[string]any{
		"id":       live.RecordId,
		"content":  "owner",
		"imageIds": []string{okImg.Id},
	})
	if baseline.Error {
		t.Fatalf("baseline comment: %+v", baseline)
	}

	cases := []struct {
		name string
		body map[string]any
		code string
	}{
		{"unknown", map[string]any{"id": live.RecordId, "content": "x", "imageIds": []string{"20123456789ABCDEFGHJKMNPQR0"}}, "TICKET_IMAGE_NOT_FOUND"},
		{"attached", map[string]any{"id": live.RecordId, "content": "x", "imageIds": []string{foreign.Id}}, "VALIDATION_FAILED"},
		{"duplicate", map[string]any{"id": live.RecordId, "content": "x", "imageIds": []string{fresh.Id, fresh.Id}}, "VALIDATION_FAILED"},
		{"blank id", map[string]any{"id": live.RecordId, "content": "x", "imageIds": []string{" "}}, "VALIDATION_FAILED"},
		{"over limit", map[string]any{"id": live.RecordId, "content": "x", "imageIds": overLimitImageIds()}, "VALIDATION_FAILED"},
		{"empty comment", map[string]any{"id": live.RecordId, "content": "  "}, "VALIDATION_FAILED"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := postCommentWithImages(t, engine, c.body)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", resp, c.code)
			}
			got := getCommentsWithImages(t, engine, live.RecordId)
			if got.Error {
				t.Fatalf("comments after %s: %+v", c.name, got)
			}
			if len(got.Data.Comments) != 1 || got.Data.Comments[0].Id != baseline.Data.Id {
				t.Fatalf("comments after %s = %+v, want baseline comment unchanged", c.name, got.Data.Comments)
			}
			requireImagesEqual(t, "baseline images after "+c.name, got.Data.Comments[0].Images, []imageMetaResp{okImg})
		})
	}

	retry := postCommentWithImages(t, engine, map[string]any{
		"id":       live.RecordId,
		"content":  "retry",
		"imageIds": []string{fresh.Id},
	})
	if retry.Error {
		t.Fatalf("fresh image should remain unbound after failed comments: %+v", retry)
	}
	requireImagesEqual(t, "retry", retry.Data.Images, []imageMetaResp{fresh})
}

func TestCommentImagesSurviveTicketDeleteRestoreAndBlockTicketImageSteal(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)
	img := uploadTestImage(t, engine, "comment.png", testPNG())
	comment := postCommentWithImages(t, engine, map[string]any{
		"id":       created.RecordId,
		"content":  "with image",
		"imageIds": []string{img.Id},
	})
	if comment.Error {
		t.Fatalf("comment: %+v", comment)
	}

	steal := postUpdateImageIds(t, engine, created.RecordId, []string{img.Id})
	if !steal.Error || steal.ErrorCode != "VALIDATION_FAILED" {
		t.Fatalf("update with comment image = %+v, want VALIDATION_FAILED", steal)
	}
	requireImagesEqual(t, "ticket images after rejected steal", listTicketEntry(t, engine, created.RecordId).Images, []imageMetaResp{})

	if resp := postID(t, engine, "/ticket/delete", created.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	got := getCommentsWithImages(t, engine, created.RecordId)
	if got.Error || len(got.Data.Comments) != 1 {
		t.Fatalf("comments after delete = %+v, want one", got)
	}
	requireImagesEqual(t, "deleted ticket comment images", got.Data.Comments[0].Images, []imageMetaResp{img})
	if rec := serve(t, engine, http.MethodGet, img.Url, ""); rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), testPNG()) {
		t.Fatalf("download deleted ticket comment image = status %d body %q, want exact bytes", rec.Code, rec.Body.Bytes())
	}

	readOnly := postCommentWithImages(t, engine, map[string]any{
		"id":       created.RecordId,
		"content":  "blocked",
		"imageIds": []string{uploadTestImage(t, engine, "blocked.png", testPNG()).Id},
	})
	if !readOnly.Error || readOnly.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("comment on deleted ticket = %+v, want %s", readOnly, ticket.ErrCodeTicketReadOnly)
	}

	if resp := postID(t, engine, "/ticket/restore", created.RecordId); resp.Error {
		t.Fatalf("restore: %+v", resp)
	}
	got = getCommentsWithImages(t, engine, created.RecordId)
	if got.Error || len(got.Data.Comments) != 1 {
		t.Fatalf("comments after restore = %+v, want one", got)
	}
	requireImagesEqual(t, "restored ticket comment images", got.Data.Comments[0].Images, []imageMetaResp{img})
	requireImagesEqual(t, "restored ticket description images", listTicketEntry(t, engine, created.RecordId).Images, []imageMetaResp{})
}
