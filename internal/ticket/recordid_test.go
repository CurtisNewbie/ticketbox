// Seam: ticket domain service — the application-generated record id a ticket carries as its public
// handle, against a real temporary SQLite database.
package ticket

import (
	"testing"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const recordIdLen = 27

func createOne(t *testing.T, db *gorm.DB, rail miso.Rail) Entry {
	t.Helper()
	entry, err := Create(rail, db, CreateParam{Title: "t", Home: "h", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return entry
}

func TestCreatedTicketCarriesA27CharacterRecordId(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	entry := createOne(t, db, rail)
	if len(entry.RecordId) != recordIdLen {
		t.Fatalf("id = %q, %d characters, want %d", entry.RecordId, len(entry.RecordId), recordIdLen)
	}
}

func TestCreatedTicketsCarryDistinctRecordIds(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	seen := make(map[string]bool)
	for i := 0; i < 3; i++ {
		entry := createOne(t, db, rail)
		if seen[entry.RecordId] {
			t.Fatalf("create #%d repeated id %q", i, entry.RecordId)
		}
		seen[entry.RecordId] = true
	}
}

func TestRecordIdSurvivesUpdateStatusDeleteAndRestore(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	created := createOne(t, db, rail)
	id := created.RecordId

	updated, err := Update(rail, db, UpdateParam{RecordId: id, Title: "edited", Home: "h", Description: "d"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.RecordId != id {
		t.Fatalf("updated id = %q, want %q", updated.RecordId, id)
	}

	moved, err := Transition(rail, db, id, StatusReady, "")
	if err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if moved.RecordId != id {
		t.Fatalf("transitioned id = %q, want %q", moved.RecordId, id)
	}

	deleted, err := Delete(rail, db, id)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if deleted.RecordId != id {
		t.Fatalf("deleted id = %q, want %q", deleted.RecordId, id)
	}

	restored, err := Restore(rail, db, id)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored.RecordId != id {
		t.Fatalf("restored id = %q, want %q", restored.RecordId, id)
	}

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(res.Tickets) != 1 || res.Tickets[0].RecordId != id {
		t.Fatalf("listed tickets = %+v, want only id %q", res.Tickets, id)
	}
	if res.Tickets[0].Title != "edited" {
		t.Fatalf("listed title = %q, want %q", res.Tickets[0].Title, "edited")
	}
}

func TestUnknownRecordIdIsNotFound(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()

	if _, err := Transition(rail, db, "nosuchticket", StatusReady, ""); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("Transition unknown id err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
	if _, err := Update(rail, db, UpdateParam{RecordId: "nosuchticket", Title: "t", Home: "h", Description: "d"}); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("Update unknown id err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
	if _, err := Delete(rail, db, "nosuchticket"); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("Delete unknown id err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
	if _, err := Restore(rail, db, "nosuchticket"); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("Restore unknown id err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
}
