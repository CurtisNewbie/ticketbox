// Seam: web HTTP handlers — comment artifactIds, comments artifacts/maxArtifacts and
// comment artifact validation/delete through the miso gin router.
package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type commentsArtifactsData struct {
	Comments     []ticket.Comment `json:"comments"`
	MaxImages    int              `json:"maxImages"`
	MaxArtifacts int              `json:"maxArtifacts"`
}

func postCommentWithArtifacts(t *testing.T, engine *gin.Engine, body map[string]any) miso.GnResp[ticket.Comment] {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal comment body: %v", err)
	}
	return decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment", string(raw)))
}

func getCommentsWithArtifacts(t *testing.T, engine *gin.Engine, id string) miso.GnResp[commentsArtifactsData] {
	t.Helper()
	return decodeResp[commentsArtifactsData](t, serve(t, engine, http.MethodGet, "/ticket/comments?id="+id, ""))
}

func requireArtifactsEqual(t *testing.T, label string, got, want []ticket.TicketArtifact) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s artifacts = null, want array", label)
	}
	if len(got) != len(want) {
		t.Fatalf("%s artifacts = %+v, want %+v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s artifacts[%d] = %+v, want %+v", label, i, got[i], want[i])
		}
	}
}

func TestCommentEndpointBindsArtifactsListsMetadataAndReportsMaxArtifacts(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	a := uploadTestArtifact(t, engine, "a.html", testArtifactHTML("a"))
	c := uploadTestArtifact(t, engine, "c.html", testArtifactHTML("c"))

	resp := postCommentWithArtifacts(t, engine, map[string]any{
		"id":          created.RecordId,
		"content":     "   ",
		"source":      "user",
		"artifactIds": []string{c.RecordId, a.RecordId},
	})
	if resp.Error {
		t.Fatalf("comment with artifacts: %+v", resp)
	}
	if resp.Data.Content != "" || resp.Data.Source != ticket.CommentSourceUser {
		t.Fatalf("created comment = %+v, want trimmed empty content and user source", resp.Data)
	}
	requireArtifactsEqual(t, "created comment", resp.Data.Artifacts, []ticket.TicketArtifact{c, a})

	textOnly := postCommentWithArtifacts(t, engine, map[string]any{
		"id":      created.RecordId,
		"content": "text only",
	})
	if textOnly.Error {
		t.Fatalf("text-only comment: %+v", textOnly)
	}
	requireArtifactsEqual(t, "text-only comment", textOnly.Data.Artifacts, nil)

	got := getCommentsWithArtifacts(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments: %+v", got)
	}
	if got.Data.MaxImages != 20 || got.Data.MaxArtifacts != 20 {
		t.Fatalf("comments caps = maxImages %d maxArtifacts %d, want 20 and 20", got.Data.MaxImages, got.Data.MaxArtifacts)
	}
	if len(got.Data.Comments) != 2 {
		t.Fatalf("comments = %+v, want two", got.Data.Comments)
	}
	if got.Data.Comments[0].Content != "text only" {
		t.Fatalf("newest comment = %+v, want text only", got.Data.Comments[0])
	}
	requireArtifactsEqual(t, "text-only comment list", got.Data.Comments[0].Artifacts, nil)
	if got.Data.Comments[1].Id != resp.Data.Id {
		t.Fatalf("older comment id = %q, want %q", got.Data.Comments[1].Id, resp.Data.Id)
	}
	requireArtifactsEqual(t, "artifact comment list", got.Data.Comments[1].Artifacts, []ticket.TicketArtifact{c, a})

	raw := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	if !strings.Contains(raw.Body.String(), `"artifacts":[]`) {
		t.Fatalf("comments body = %s, want text-only comment artifacts to be []", raw.Body.String())
	}
	if !strings.Contains(raw.Body.String(), `"artifacts":[{`) {
		t.Fatalf("comments body = %s, want artifact comment artifacts array", raw.Body.String())
	}
	if !strings.Contains(raw.Body.String(), `"maxArtifacts":20`) {
		t.Fatalf("comments body = %s, want maxArtifacts 20", raw.Body.String())
	}

	requireArtifactsEqual(t, "ticket entry", listTicket(t, engine, created.RecordId).Artifacts, nil)
}

func TestCommentUpdateEndpointArtifactIdsPreserveReplaceClearAndDetach(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	a := uploadTestArtifact(t, engine, "a.html", testArtifactHTML("a"))
	b := uploadTestArtifact(t, engine, "b.html", testArtifactHTML("b"))
	c := uploadTestArtifact(t, engine, "c.html", testArtifactHTML("c"))
	comment := postCommentWithArtifacts(t, engine, map[string]any{
		"id":          created.RecordId,
		"content":     "original",
		"source":      "user",
		"artifactIds": []string{a.RecordId, b.RecordId},
	})
	if comment.Error {
		t.Fatalf("comment with artifacts: %+v", comment)
	}

	uiEdit := postCommentUpdate(t, engine, map[string]any{
		"id":        created.RecordId,
		"commentId": comment.Data.Id,
		"content":   "edited text",
		"imageIds":  []string{},
	})
	if uiEdit.Error {
		t.Fatalf("update omitted artifactIds: %+v", uiEdit)
	}
	if uiEdit.Data.Content != "edited text" || uiEdit.Data.EditedAt == nil {
		t.Fatalf("updated comment = %+v, want edited content and editedAt", uiEdit.Data)
	}
	requireArtifactsEqual(t, "omitted artifactIds", uiEdit.Data.Artifacts, []ticket.TicketArtifact{a, b})

	nullArtifacts := postCommentUpdate(t, engine, map[string]any{
		"id":          created.RecordId,
		"commentId":   comment.Data.Id,
		"content":     "edited text null",
		"artifactIds": nil,
	})
	if nullArtifacts.Error {
		t.Fatalf("update null artifactIds: %+v", nullArtifacts)
	}
	requireArtifactsEqual(t, "null artifactIds", nullArtifacts.Data.Artifacts, []ticket.TicketArtifact{a, b})

	replaced := postCommentUpdate(t, engine, map[string]any{
		"id":          created.RecordId,
		"commentId":   comment.Data.Id,
		"content":     "reordered",
		"artifactIds": []string{b.RecordId, c.RecordId, a.RecordId},
	})
	if replaced.Error {
		t.Fatalf("update replacement list: %+v", replaced)
	}
	requireArtifactsEqual(t, "replacement list", replaced.Data.Artifacts, []ticket.TicketArtifact{b, c, a})

	cleared := postCommentUpdate(t, engine, map[string]any{
		"id":          created.RecordId,
		"commentId":   comment.Data.Id,
		"content":     "no artifacts",
		"artifactIds": []string{},
	})
	if cleared.Error {
		t.Fatalf("update clear artifacts: %+v", cleared)
	}
	requireArtifactsEqual(t, "clear artifacts", cleared.Data.Artifacts, nil)
	got := getCommentsWithArtifacts(t, engine, created.RecordId)
	if got.Error || len(got.Data.Comments) != 1 {
		t.Fatalf("comments after clear = %+v, want one", got)
	}
	requireArtifactsEqual(t, "listed cleared artifacts", got.Data.Comments[0].Artifacts, nil)
	for _, artifact := range []ticket.TicketArtifact{a, b, c} {
		if rec := serve(t, engine, http.MethodGet, artifact.Url, ""); rec.Code != http.StatusOK {
			t.Fatalf("detached artifact %s download status = %d, want 200 until unbound sweep", artifact.RecordId, rec.Code)
		}
	}

	rejected := postCommentUpdate(t, engine, map[string]any{
		"id":          created.RecordId,
		"commentId":   comment.Data.Id,
		"content":     "   ",
		"artifactIds": []string{},
	})
	if !rejected.Error || rejected.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("empty content clearing artifacts = %+v, want %s", rejected, ticket.ErrCodeValidationFailed)
	}

	fresh := uploadTestArtifact(t, engine, "fresh.html", testArtifactHTML("fresh"))
	artifactOnly := postCommentUpdate(t, engine, map[string]any{
		"id":          created.RecordId,
		"commentId":   comment.Data.Id,
		"content":     "   ",
		"artifactIds": []string{fresh.RecordId},
	})
	if artifactOnly.Error {
		t.Fatalf("artifact-only update: %+v", artifactOnly)
	}
	if artifactOnly.Data.Content != "" {
		t.Fatalf("artifact-only content = %q, want empty", artifactOnly.Data.Content)
	}
	requireArtifactsEqual(t, "artifact-only update", artifactOnly.Data.Artifacts, []ticket.TicketArtifact{fresh})

	if resp := postCommentUpdate(t, engine, map[string]any{
		"id": created.RecordId, "commentId": comment.Data.Id, "content": "x", "artifactIds": []string{"20123456789ABCDEFGHJKMNPQR0"},
	}); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketArtifactNotFound {
		t.Fatalf("unknown artifact response = %+v, want %s", resp, ticket.ErrCodeTicketArtifactNotFound)
	}
}

func TestCommentEndpointArtifactValidationErrorsUseEnvelope(t *testing.T) {
	prepare(t)
	engine := newRouter()
	live := createTicket(t, engine, ticket.StatusReady)
	other := createTicket(t, engine, ticket.StatusReady)
	okArtifact := uploadTestArtifact(t, engine, "ok.html", testArtifactHTML("ok"))
	fresh := uploadTestArtifact(t, engine, "fresh.html", testArtifactHTML("fresh"))
	foreignDesc := uploadTestArtifact(t, engine, "desc.html", testArtifactHTML("desc"))
	foreignOwner := createTicketWithArtifacts(t, engine, "draft", []string{foreignDesc.RecordId})
	if foreignOwner.Error {
		t.Fatalf("foreign owner create: %+v", foreignOwner)
	}
	foreignCommentArtifact := uploadTestArtifact(t, engine, "comment.html", testArtifactHTML("comment"))
	otherComment := postCommentWithArtifacts(t, engine, map[string]any{
		"id":          other.RecordId,
		"content":     "other",
		"artifactIds": []string{foreignCommentArtifact.RecordId},
	})
	if otherComment.Error {
		t.Fatalf("other comment: %+v", otherComment)
	}
	baseline := postCommentWithArtifacts(t, engine, map[string]any{
		"id":          live.RecordId,
		"content":     "owner",
		"artifactIds": []string{okArtifact.RecordId},
	})
	if baseline.Error {
		t.Fatalf("baseline comment: %+v", baseline)
	}
	tooMany := make([]string, 0, ticket.MaxTicketArtifacts+1)
	for i := 0; i < ticket.MaxTicketArtifacts+1; i++ {
		tooMany = append(tooMany, uploadTestArtifact(t, engine, "many.html", testArtifactHTML("many")).RecordId)
	}

	cases := []struct {
		name string
		body map[string]any
		code string
		msg  string
	}{
		{"unknown", map[string]any{"id": live.RecordId, "content": "x", "artifactIds": []string{"20123456789ABCDEFGHJKMNPQR0"}}, ticket.ErrCodeTicketArtifactNotFound, ""},
		{"attached to description", map[string]any{"id": live.RecordId, "content": "x", "artifactIds": []string{foreignDesc.RecordId}}, ticket.ErrCodeValidationFailed, "is already attached"},
		{"attached to another comment", map[string]any{"id": live.RecordId, "content": "x", "artifactIds": []string{foreignCommentArtifact.RecordId}}, ticket.ErrCodeValidationFailed, "is already attached"},
		{"duplicate", map[string]any{"id": live.RecordId, "content": "x", "artifactIds": []string{fresh.RecordId, fresh.RecordId}}, ticket.ErrCodeValidationFailed, ""},
		{"blank id", map[string]any{"id": live.RecordId, "content": "x", "artifactIds": []string{" "}}, ticket.ErrCodeValidationFailed, ""},
		{"over limit", map[string]any{"id": live.RecordId, "content": "x", "artifactIds": tooMany}, ticket.ErrCodeValidationFailed, ""},
		{"empty comment", map[string]any{"id": live.RecordId, "content": "  "}, ticket.ErrCodeValidationFailed, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := postCommentWithArtifacts(t, engine, c.body)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", resp, c.code)
			}
			if c.msg != "" && !strings.Contains(resp.Msg, c.msg) {
				t.Fatalf("response msg = %q, want it to mention %q", resp.Msg, c.msg)
			}
			got := getCommentsWithArtifacts(t, engine, live.RecordId)
			if got.Error {
				t.Fatalf("comments after %s: %+v", c.name, got)
			}
			if len(got.Data.Comments) != 1 || got.Data.Comments[0].Id != baseline.Data.Id {
				t.Fatalf("comments after %s = %+v, want baseline comment unchanged", c.name, got.Data.Comments)
			}
			requireArtifactsEqual(t, "baseline artifacts after "+c.name, got.Data.Comments[0].Artifacts, []ticket.TicketArtifact{okArtifact})
		})
	}

	for _, c := range []struct {
		name string
		body map[string]any
		code string
	}{
		{"update unknown", map[string]any{"id": live.RecordId, "commentId": baseline.Data.Id, "content": "x", "artifactIds": []string{"20123456789ABCDEFGHJKMNPQR0"}}, ticket.ErrCodeTicketArtifactNotFound},
		{"update attached", map[string]any{"id": live.RecordId, "commentId": baseline.Data.Id, "content": "x", "artifactIds": []string{foreignDesc.RecordId}}, ticket.ErrCodeValidationFailed},
		{"update duplicate", map[string]any{"id": live.RecordId, "commentId": baseline.Data.Id, "content": "x", "artifactIds": []string{fresh.RecordId, fresh.RecordId}}, ticket.ErrCodeValidationFailed},
		{"update blank", map[string]any{"id": live.RecordId, "commentId": baseline.Data.Id, "content": "x", "artifactIds": []string{" "}}, ticket.ErrCodeValidationFailed},
		{"update over limit", map[string]any{"id": live.RecordId, "commentId": baseline.Data.Id, "content": "x", "artifactIds": tooMany}, ticket.ErrCodeValidationFailed},
	} {
		t.Run(c.name, func(t *testing.T) {
			resp := postCommentUpdate(t, engine, c.body)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want %s", resp, c.code)
			}
			got := getCommentsWithArtifacts(t, engine, live.RecordId)
			if got.Error || len(got.Data.Comments) != 1 {
				t.Fatalf("comments after %s: %+v", c.name, got)
			}
			requireArtifactsEqual(t, "baseline artifacts after "+c.name, got.Data.Comments[0].Artifacts, []ticket.TicketArtifact{okArtifact})
		})
	}

	retry := postCommentWithArtifacts(t, engine, map[string]any{
		"id":          live.RecordId,
		"content":     "retry",
		"artifactIds": []string{fresh.RecordId},
	})
	if retry.Error {
		t.Fatalf("fresh artifact should remain unbound after failed comments: %+v", retry)
	}
	requireArtifactsEqual(t, "retry artifacts", retry.Data.Artifacts, []ticket.TicketArtifact{fresh})

	steal := serve(t, engine, http.MethodPost, "/ticket/update", mustJSON(t, map[string]any{
		"id":          live.RecordId,
		"title":       "edited",
		"home":        "ticketbox",
		"description": "d",
		"artifactIds": []string{okArtifact.RecordId},
	}))
	stealResp := decodeResp[ticket.Entry](t, steal)
	if !stealResp.Error || stealResp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("ticket update claiming comment artifact = %+v, want %s", stealResp, ticket.ErrCodeValidationFailed)
	}
	requireArtifactsEqual(t, "ticket entry after rejected steal", listTicket(t, engine, live.RecordId).Artifacts, nil)
	got := getCommentsWithArtifacts(t, engine, live.RecordId)
	if got.Error || len(got.Data.Comments) != 2 {
		t.Fatalf("comments after rejected steal = %+v, want two", got)
	}
	requireArtifactsEqual(t, "owner artifacts after rejected steal", got.Data.Comments[1].Artifacts, []ticket.TicketArtifact{okArtifact})
}

func TestCommentDeleteEndpointRemovesArtifactsAndFilesKeepingOthers(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	ticketArtifact := uploadTestArtifact(t, engine, "ticket.html", testArtifactHTML("ticket"))
	if resp := serve(t, engine, http.MethodPost, "/ticket/update", mustJSON(t, map[string]any{
		"id": created.RecordId, "title": "edited", "home": "ticketbox", "description": "d",
		"artifactIds": []string{ticketArtifact.RecordId},
	})); decodeResp[ticket.Entry](t, resp).Error {
		t.Fatalf("bind ticket artifact: %s", resp.Body.String())
	}
	killedArtifact := uploadTestArtifact(t, engine, "killed.html", testArtifactHTML("killed"))
	keptArtifact := uploadTestArtifact(t, engine, "kept.html", testArtifactHTML("kept"))
	killed := postCommentWithArtifacts(t, engine, map[string]any{
		"id":          created.RecordId,
		"content":     "delete me",
		"artifactIds": []string{killedArtifact.RecordId},
	})
	if killed.Error {
		t.Fatalf("killed comment: %+v", killed)
	}
	kept := postCommentWithArtifacts(t, engine, map[string]any{
		"id":          created.RecordId,
		"content":     "keep me",
		"artifactIds": []string{keptArtifact.RecordId},
	})
	if kept.Error {
		t.Fatalf("kept comment: %+v", kept)
	}

	resp := postCommentDelete(t, engine, map[string]any{"id": created.RecordId, "commentId": killed.Data.Id})
	if resp.Error {
		t.Fatalf("delete comment: %+v", resp)
	}
	got := getCommentsWithArtifacts(t, engine, created.RecordId)
	if got.Error || len(got.Data.Comments) != 1 || got.Data.Comments[0].Id != kept.Data.Id {
		t.Fatalf("comments after delete = %+v, want only kept comment", got)
	}
	requireArtifactsEqual(t, "kept comment artifacts", got.Data.Comments[0].Artifacts, []ticket.TicketArtifact{keptArtifact})
	deletedDownload := decodeResp[any](t, serve(t, engine, http.MethodGet, killedArtifact.Url, ""))
	if !deletedDownload.Error || deletedDownload.ErrorCode != ticket.ErrCodeTicketArtifactNotFound {
		t.Fatalf("deleted comment artifact download = %+v, want %s", deletedDownload, ticket.ErrCodeTicketArtifactNotFound)
	}
	if _, err := os.Stat(filepath.Join(ticket.ArtifactDir(), killedArtifact.RecordId)); !os.IsNotExist(err) {
		t.Fatalf("deleted comment artifact file stat err = %v, want not exist", err)
	}
	for _, keptMeta := range []ticket.TicketArtifact{keptArtifact, ticketArtifact} {
		rec := serve(t, engine, http.MethodGet, keptMeta.Url, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("artifact %s download status = %d, want 200", keptMeta.RecordId, rec.Code)
		}
	}
	requireArtifactsEqual(t, "ticket entry artifacts after comment delete", listTicket(t, engine, created.RecordId).Artifacts, []ticket.TicketArtifact{ticketArtifact})
}

func createTicketWithArtifacts(t *testing.T, engine *gin.Engine, status string, artifactIds []string) miso.GnResp[ticket.Entry] {
	t.Helper()
	body := map[string]any{
		"title":       "ticket " + status,
		"home":        "ticketbox",
		"description": "d",
		"status":      status,
		"artifactIds": artifactIds,
	}
	return decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", mustJSON(t, body)))
}

func mustJSON(t *testing.T, body map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	return string(raw)
}
