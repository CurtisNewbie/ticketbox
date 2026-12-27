// Seam: ticket domain service — comment artifact binding, validation atomicity, update
// detachment, delete cleanup and ownership isolation against a real temporary SQLite database
// and temporary artifact directory.
package ticket

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

func TestAppendCommentBindsOrderedArtifactsAndAllowsEmptyContent(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	a := uploadDomainArtifact(t, rail, db, "a.html", artifactTestHTML("a"))
	b := uploadDomainArtifact(t, rail, db, "b.html", artifactTestHTML("b"))
	c := uploadDomainArtifact(t, rail, db, "c.html", artifactTestHTML("c"))

	created, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId:    seeded.RecordId,
		Content:     "   ",
		Source:      CommentSourceUser,
		ArtifactIds: []string{c.RecordId, a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}
	if created.Content != "" {
		t.Fatalf("content = %q, want empty after trim", created.Content)
	}
	want := []TicketArtifact{c, a, b}
	assertArtifactOrder(t, "created comment", created.Artifacts, want)

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("comments = %+v, want one", comments)
	}
	assertArtifactOrder(t, "listed comment", comments[0].Artifacts, want)
	raw, err := json.Marshal(comments[0])
	if err != nil {
		t.Fatalf("marshal comment: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal comment: %v", err)
	}
	artifacts, ok := fields["artifacts"].([]any)
	if !ok || len(artifacts) != 3 {
		t.Fatalf("json artifacts = %v, want three artifact objects", fields["artifacts"])
	}
	first, _ := artifacts[0].(map[string]any)
	if first["id"] != c.RecordId || first["filename"] != c.Filename || first["contentType"] != c.ContentType ||
		first["size"] != float64(c.Size) || first["url"] != c.Url {
		t.Fatalf("first json artifact = %v, want metadata for %+v", first, c)
	}

	assertArtifactOrder(t, "ticket entry", ticketThroughList(t, rail, db, seeded.RecordId).Artifacts, nil)

	plain, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId: seeded.RecordId,
		Content:  "plain",
		Source:   CommentSourceUser,
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages plain: %v", err)
	}
	if plain.Artifacts == nil {
		t.Fatal("plain comment artifacts = nil, want empty array")
	}
	assertArtifactOrder(t, "plain comment", plain.Artifacts, nil)
	comments, err = ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments with plain: %v", err)
	}
	assertArtifactOrder(t, "listed plain comment", comments[0].Artifacts, nil)
	rawPlain, err := json.Marshal(comments[0])
	if err != nil {
		t.Fatalf("marshal plain comment: %v", err)
	}
	var plainFields map[string]any
	if err := json.Unmarshal(rawPlain, &plainFields); err != nil {
		t.Fatalf("unmarshal plain comment: %v", err)
	}
	if _, ok := plainFields["artifacts"].([]any); !ok {
		t.Fatalf("plain json artifacts = %v, want empty array", plainFields["artifacts"])
	}
}

func TestAppendCommentArtifactValidationFailuresAreAtomic(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	target := seedTicket(t, db, StatusReady)
	other := seedTicket(t, db, StatusReady)

	kept := uploadDomainArtifact(t, rail, db, "kept.html", artifactTestHTML("kept"))
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId:    target.RecordId,
		Content:     "owner",
		Source:      CommentSourceAgent,
		ArtifactIds: []string{kept.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages owner: %v", err)
	}
	fresh := uploadDomainArtifact(t, rail, db, "fresh.html", artifactTestHTML("fresh"))

	foreignDesc := uploadDomainArtifact(t, rail, db, "desc.html", artifactTestHTML("desc"))
	if _, err := Create(rail, db, CreateParam{
		Title: "desc owner", Home: "h", Description: "d", Status: StatusDraft,
		ArtifactIds: []string{foreignDesc.RecordId},
	}); err != nil {
		t.Fatalf("Create desc owner: %v", err)
	}
	foreignComment := uploadDomainArtifact(t, rail, db, "comment.html", artifactTestHTML("comment"))
	if _, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId:    other.RecordId,
		Content:     "other",
		ArtifactIds: []string{foreignComment.RecordId},
	}); err != nil {
		t.Fatalf("AppendCommentWithImages other: %v", err)
	}
	tooMany := make([]string, 0, MaxTicketArtifacts+1)
	for i := 0; i < MaxTicketArtifacts+1; i++ {
		tooMany = append(tooMany, uploadDomainArtifact(t, rail, db, "many.html", artifactTestHTML("many")).RecordId)
	}

	baselineComments, err := ListComments(rail, db, target.RecordId)
	if err != nil {
		t.Fatalf("ListComments baseline: %v", err)
	}
	baselineEntry := ticketThroughList(t, rail, db, target.RecordId)

	cases := []struct {
		name        string
		content     string
		artifactIds []string
		code        string
		msgSub      string
	}{
		{"unknown", "note", []string{"20123456789ABCDEFGHJKMNPQR0"}, ErrCodeTicketArtifactNotFound, ""},
		{"attached to description", "note", []string{foreignDesc.RecordId}, ErrCodeValidationFailed, "is already attached"},
		{"attached to another comment", "note", []string{foreignComment.RecordId}, ErrCodeValidationFailed, "is already attached"},
		{"duplicate", "note", []string{fresh.RecordId, fresh.RecordId}, ErrCodeValidationFailed, ""},
		{"blank id", "note", []string{"   "}, ErrCodeValidationFailed, ""},
		{"over limit", "note", tooMany, ErrCodeValidationFailed, ""},
		{"empty comment without artifacts", "   ", nil, ErrCodeValidationFailed, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := AppendCommentWithImages(rail, db, AppendCommentParam{
				RecordId:    target.RecordId,
				Content:     c.content,
				Source:      CommentSourceUser,
				ArtifactIds: c.artifactIds,
			})
			if code := errorCode(err); code != c.code {
				t.Fatalf("AppendCommentWithImages %s err = %v (code %q), want %q", c.name, err, code, c.code)
			}
			if c.msgSub != "" && !strings.Contains(errorMsg(err), c.msgSub) {
				t.Fatalf("AppendCommentWithImages %s msg = %q, want it to mention %q", c.name, errorMsg(err), c.msgSub)
			}
			assertCommentArtifactStateUnchanged(t, rail, db, target.RecordId, baselineComments, baselineEntry)
		})
	}

	got, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId:    target.RecordId,
		Content:     "after failures",
		ArtifactIds: []string{fresh.RecordId},
	})
	if err != nil {
		t.Fatalf("fresh artifact should remain unbound after failed appends: %v", err)
	}
	assertArtifactOrder(t, "fresh after failures", got.Artifacts, []TicketArtifact{fresh})

	if _, err := Update(rail, db, UpdateParam{
		RecordId: target.RecordId, Title: "t", Home: "h", Description: "d",
		ArtifactIds: []string{kept.RecordId},
	}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("Update claiming comment artifact err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	assertArtifactOrder(t, "ticket artifacts after rejected update", ticketThroughList(t, rail, db, target.RecordId).Artifacts, nil)
	comments, err := ListComments(rail, db, target.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	var ownerComment Comment
	for _, comment := range comments {
		if comment.Content == "owner" {
			ownerComment = comment
		}
	}
	assertArtifactOrder(t, "comment artifacts after rejected update", ownerComment.Artifacts, []TicketArtifact{kept})
}

func TestUpdateCommentArtifactIdsKeepReplaceClearAndDetachForSweep(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	a := uploadDomainArtifact(t, rail, db, "a.html", artifactTestHTML("a"))
	b := uploadDomainArtifact(t, rail, db, "b.html", artifactTestHTML("b"))
	c := uploadDomainArtifact(t, rail, db, "c.html", artifactTestHTML("c"))
	created, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId:    seeded.RecordId,
		Content:     "original",
		Source:      CommentSourceUser,
		ArtifactIds: []string{a.RecordId, b.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages: %v", err)
	}

	kept, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:  seeded.RecordId,
		CommentId: created.Id,
		Content:   "text only change",
	})
	if err != nil {
		t.Fatalf("UpdateComment omitted artifactIds: %v", err)
	}
	assertArtifactOrder(t, "omitted artifactIds", kept.Artifacts, []TicketArtifact{a, b})

	replaced, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:    seeded.RecordId,
		CommentId:   created.Id,
		Content:     "reordered",
		ArtifactIds: []string{b.RecordId, c.RecordId, a.RecordId},
	})
	if err != nil {
		t.Fatalf("UpdateComment replacement list: %v", err)
	}
	assertArtifactOrder(t, "replacement list", replaced.Artifacts, []TicketArtifact{b, c, a})
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	assertArtifactOrder(t, "listed replacement artifacts", comments[0].Artifacts, []TicketArtifact{b, c, a})

	idempotent, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:    seeded.RecordId,
		CommentId:   created.Id,
		Content:     "same order",
		ArtifactIds: []string{b.RecordId, c.RecordId, a.RecordId},
	})
	if err != nil {
		t.Fatalf("UpdateComment idempotent list: %v", err)
	}
	assertArtifactOrder(t, "idempotent list", idempotent.Artifacts, []TicketArtifact{b, c, a})

	cleared, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:    seeded.RecordId,
		CommentId:   created.Id,
		Content:     "no artifacts left",
		ArtifactIds: []string{},
	})
	if err != nil {
		t.Fatalf("UpdateComment clear artifacts: %v", err)
	}
	if cleared.Artifacts == nil || len(cleared.Artifacts) != 0 {
		t.Fatalf("cleared artifacts = %#v, want empty slice", cleared.Artifacts)
	}
	comments, err = ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments after clear: %v", err)
	}
	if comments[0].Artifacts == nil || len(comments[0].Artifacts) != 0 {
		t.Fatalf("listed cleared artifacts = %#v, want empty slice", comments[0].Artifacts)
	}
	for _, artifact := range []TicketArtifact{a, b, c} {
		if _, err := DownloadArtifact(rail, db, artifact.RecordId); err != nil {
			t.Fatalf("detached artifact %s should remain downloadable until swept: %v", artifact.RecordId, err)
		}
		path := filepath.Join(ArtifactDir(), artifact.RecordId)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("detached artifact %s file should remain until swept: %v", artifact.RecordId, err)
		}
	}
	cutoff := atom.Now().Add(time.Hour).UnixMilli()
	removed, err := DeleteUnboundArtifactsBeforeTx(rail, db, cutoff)
	if err != nil {
		t.Fatalf("DeleteUnboundArtifactsBeforeTx: %v", err)
	}
	removedSet := make(map[string]struct{}, len(removed))
	for _, id := range removed {
		removedSet[id] = struct{}{}
	}
	for _, artifact := range []TicketArtifact{a, b, c} {
		if _, ok := removedSet[artifact.RecordId]; !ok {
			t.Fatalf("detached artifact %s not returned by unbound sweep: %v", artifact.RecordId, removed)
		}
	}
	RemoveArtifactFiles(rail, removed)
	for _, artifact := range []TicketArtifact{a, b, c} {
		if _, err := DownloadArtifact(rail, db, artifact.RecordId); errorCode(err) != ErrCodeTicketArtifactNotFound {
			t.Fatalf("swept artifact %s err = %v (code %q), want %q", artifact.RecordId, err, errorCode(err), ErrCodeTicketArtifactNotFound)
		}
		path := filepath.Join(ArtifactDir(), artifact.RecordId)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("swept artifact %s file stat err = %v, want not exist", artifact.RecordId, err)
		}
	}

	fresh := uploadDomainArtifact(t, rail, db, "fresh.html", artifactTestHTML("fresh"))
	artifactOnly, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:    seeded.RecordId,
		CommentId:   created.Id,
		Content:     "   ",
		ArtifactIds: []string{fresh.RecordId},
	})
	if err != nil {
		t.Fatalf("artifact-only update should be valid: %v", err)
	}
	if artifactOnly.Content != "" {
		t.Fatalf("artifact-only content = %q, want empty", artifactOnly.Content)
	}
	assertArtifactOrder(t, "artifact-only update", artifactOnly.Artifacts, []TicketArtifact{fresh})

	if _, err := UpdateComment(rail, db, UpdateCommentParam{
		RecordId:    seeded.RecordId,
		CommentId:   created.Id,
		Content:     "   ",
		ArtifactIds: []string{},
	}); errorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("empty content clearing artifacts err = %v (code %q), want %q", err, errorCode(err), ErrCodeValidationFailed)
	}
	comments, err = ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments after rejected clear: %v", err)
	}
	assertArtifactOrder(t, "comment artifacts after rejected empty clear", comments[0].Artifacts, []TicketArtifact{fresh})
}

func TestDeleteCommentRemovesArtifactsAndFilesKeepingOthers(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	ticketArtifact := uploadDomainArtifact(t, rail, db, "ticket.html", artifactTestHTML("ticket"))
	if _, err := Update(rail, db, UpdateParam{
		RecordId: seeded.RecordId, Title: seeded.Title, Home: seeded.Home, Description: seeded.Description,
		ArtifactIds: []string{ticketArtifact.RecordId},
	}); err != nil {
		t.Fatalf("Update ticket artifact: %v", err)
	}
	killedArtifact := uploadDomainArtifact(t, rail, db, "killed.html", artifactTestHTML("killed"))
	keptArtifact := uploadDomainArtifact(t, rail, db, "kept.html", artifactTestHTML("kept"))
	killed, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId:    seeded.RecordId,
		Content:     "delete me",
		Source:      CommentSourceUser,
		ArtifactIds: []string{killedArtifact.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages killed: %v", err)
	}
	kept, err := AppendCommentWithImages(rail, db, AppendCommentParam{
		RecordId:    seeded.RecordId,
		Content:     "keep me",
		Source:      CommentSourceAgent,
		ArtifactIds: []string{keptArtifact.RecordId},
	})
	if err != nil {
		t.Fatalf("AppendCommentWithImages kept: %v", err)
	}

	result, err := DeleteComment(rail, db, DeleteCommentParam{RecordId: seeded.RecordId, CommentId: killed.Id})
	if err != nil {
		t.Fatalf("DeleteComment: %v", err)
	}
	if result.RecordId != seeded.RecordId || result.CommentCount != 1 || result.UnreadCommentCount != 1 {
		t.Fatalf("result = %+v, want id %q commentCount 1 unreadCommentCount 1", result, seeded.RecordId)
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Id != kept.Id {
		t.Fatalf("comments after delete = %+v, want only %q", comments, kept.Id)
	}
	assertArtifactOrder(t, "kept comment artifacts", comments[0].Artifacts, []TicketArtifact{keptArtifact})
	if _, err := DownloadArtifact(rail, db, killedArtifact.RecordId); errorCode(err) != ErrCodeTicketArtifactNotFound {
		t.Fatalf("deleted comment artifact err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketArtifactNotFound)
	}
	if _, err := os.Stat(filepath.Join(ArtifactDir(), killedArtifact.RecordId)); !os.IsNotExist(err) {
		t.Fatalf("deleted comment artifact file stat err = %v, want not exist", err)
	}
	for _, keptMeta := range []TicketArtifact{keptArtifact, ticketArtifact} {
		if _, err := DownloadArtifact(rail, db, keptMeta.RecordId); err != nil {
			t.Fatalf("artifact %s should remain downloadable: %v", keptMeta.RecordId, err)
		}
		if _, err := os.Stat(filepath.Join(ArtifactDir(), keptMeta.RecordId)); err != nil {
			t.Fatalf("artifact %s file should remain: %v", keptMeta.RecordId, err)
		}
	}
	assertArtifactOrder(t, "ticket artifacts after comment delete", ticketThroughList(t, rail, db, seeded.RecordId).Artifacts, []TicketArtifact{ticketArtifact})
}

func assertCommentArtifactStateUnchanged(t *testing.T, rail miso.Rail, db *gorm.DB, ticketId string, baselineComments []Comment, baselineEntry Entry) {
	t.Helper()
	comments, err := ListComments(rail, db, ticketId)
	if err != nil {
		t.Fatalf("ListComments after failure: %v", err)
	}
	if len(comments) != len(baselineComments) {
		t.Fatalf("comments after failure = %+v, want unchanged %+v", comments, baselineComments)
	}
	for i := range baselineComments {
		if comments[i].Id != baselineComments[i].Id || comments[i].Content != baselineComments[i].Content {
			t.Fatalf("comments[%d] after failure = %+v, want unchanged %+v", i, comments[i], baselineComments[i])
		}
		assertArtifactOrder(t, "comment artifacts after failure", comments[i].Artifacts, baselineComments[i].Artifacts)
	}
	entry := ticketThroughList(t, rail, db, ticketId)
	if entry.UnreadCommentCount != baselineEntry.UnreadCommentCount {
		t.Fatalf("unreadCommentCount after failure = %d, want unchanged %d", entry.UnreadCommentCount, baselineEntry.UnreadCommentCount)
	}
	assertArtifactOrder(t, "ticket artifacts after failure", entry.Artifacts, baselineEntry.Artifacts)
}
