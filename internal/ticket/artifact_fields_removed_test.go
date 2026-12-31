// Seam: ticket domain service — ticket and comment responses omit artifact fields across create,
// get, list, update, status transition, delete, restore and comment flows.
package ticket

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func assertNoArtifactJSONFields(t *testing.T, label string, value any) {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %s: %v", label, err)
	}
	if strings.Contains(string(raw), `"artifacts"`) {
		t.Fatalf("%s JSON = %s, want no artifact fields", label, raw)
	}
}

func TestTicketAndCommentResponsesOmitArtifactFields(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	created, err := Create(rail, db, CreateParam{Title: "t", Home: "h", Description: "d", Status: StatusReady})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertNoArtifactJSONFields(t, "Create", created)

	got, err := Get(rail, db, created.RecordId)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertNoArtifactJSONFields(t, "Get", got)

	updated, err := Update(rail, db, UpdateParam{RecordId: created.RecordId, Title: "t2", Home: "h", Description: "d"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertNoArtifactJSONFields(t, "Update", updated)

	comment, err := AppendComment(rail, db, created.RecordId, "first")
	if err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	assertNoArtifactJSONFields(t, "AppendComment", comment)

	updatedComment, err := UpdateComment(rail, db, UpdateCommentParam{RecordId: created.RecordId, CommentId: comment.Id, Content: "edited"})
	if err != nil {
		t.Fatalf("UpdateComment: %v", err)
	}
	assertNoArtifactJSONFields(t, "UpdateComment", updatedComment)

	comments, err := ListComments(rail, db, created.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("ListComments = %+v, want one", comments)
	}
	assertNoArtifactJSONFields(t, "ListComments", comments[0])

	transitioned, err := Transition(rail, db, created.RecordId, StatusFollowed, "")
	if err != nil {
		t.Fatalf("Transition: %v", err)
	}
	assertNoArtifactJSONFields(t, "Transition", transitioned)

	listed, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(listed.Tickets) != 1 {
		t.Fatalf("List = %+v, want one", listed.Tickets)
	}
	assertNoArtifactJSONFields(t, "List", listed.Tickets[0])

	deleted, err := Delete(rail, db, created.RecordId)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	assertNoArtifactJSONFields(t, "Delete", deleted)

	restored, err := Restore(rail, db, created.RecordId)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	assertNoArtifactJSONFields(t, "Restore", restored)
}
