// Seam: editdraft domain service — new-ticket unsaved edits round-trip followUpOf, tolerate old
// payloads without it, keep draft eligibility unchanged and accept unknown/deleted references
// against a real temporary SQLite database.
package editdraft

import (
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestSaveNewTicketEditRoundTripsFollowUpOf(t *testing.T) {
	db, rail := newDB(t)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"
	const previousId = "20123456789ABCDEFGHJKMNPQR1"

	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    recordId,
		Title:       "Follow-up idea",
		Home:        "ticketbox",
		Description: "desc",
		Status:      ticket.StatusDraft,
		EditedAt:    10,
		FollowUpOf:  "  " + previousId + "  ",
	})
	if err != nil {
		t.Fatalf("SaveNewTicketEdit: %v", err)
	}
	if entry.FollowUpOf != previousId {
		t.Fatalf("saved followUpOf = %q, want trimmed %q", entry.FollowUpOf, previousId)
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("ListNewTicketEdits: %v", err)
	}
	if len(edits) != 1 || edits[0].FollowUpOf != previousId {
		t.Fatalf("listed edits = %+v, want followUpOf %q", edits, previousId)
	}

	updated, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    recordId,
		Title:       "Follow-up idea edited",
		Home:        "ticketbox",
		Description: "desc",
		Status:      ticket.StatusReady,
		EditedAt:    20,
		FollowUpOf:  previousId,
	})
	if err != nil {
		t.Fatalf("update SaveNewTicketEdit: %v", err)
	}
	if updated.FollowUpOf != previousId {
		t.Fatalf("updated followUpOf = %q, want %q", updated.FollowUpOf, previousId)
	}

	cleared, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    recordId,
		Title:       "Normal ticket",
		Home:        "ticketbox",
		Description: "desc",
		Status:      ticket.StatusReady,
		EditedAt:    30,
	})
	if err != nil {
		t.Fatalf("clear SaveNewTicketEdit: %v", err)
	}
	if cleared.FollowUpOf != "" {
		t.Fatalf("cleared followUpOf = %q, want empty", cleared.FollowUpOf)
	}
}

func TestListNewTicketEditsReadsLegacyPayloadWithoutFollowUpOf(t *testing.T) {
	db, rail := newDB(t)
	legacy := newTicketEdit{
		RecordId: "20123456789ABCDEFGHJKMNPQR0",
		Payload:  `{"title":"Legacy","home":"ticketbox","description":"desc","status":"draft","imageIds":[]}`,
		EditedAt: 1,
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	edits, err := ListNewTicketEdits(rail, db)
	if err != nil {
		t.Fatalf("ListNewTicketEdits: %v", err)
	}
	if len(edits) != 1 || edits[0].Title != "Legacy" || edits[0].FollowUpOf != "" {
		t.Fatalf("legacy edits = %+v, want Legacy with empty followUpOf", edits)
	}
}

func TestSaveNewTicketEditFollowUpOfDoesNotChangeEligibility(t *testing.T) {
	db, rail := newDB(t)
	const previousId = "20123456789ABCDEFGHJKMNPQR1"

	if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    "20123456789ABCDEFGHJKMNPQR0",
		Title:       "   ",
		Home:        "ticketbox",
		Description: "desc",
		Status:      ticket.StatusDraft,
		EditedAt:    1,
		FollowUpOf:  previousId,
	}); errorCode(err) != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank title with followUpOf err = %v (code %q), want %q", err, errorCode(err), ticket.ErrCodeValidationFailed)
	}

	img := uploadEditImage(t, rail, db, "followup.png")
	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    "20123456789ABCDEFGHJKMNPQR2",
		Title:       "",
		Home:        "",
		Description: "",
		Status:      ticket.StatusDraft,
		EditedAt:    2,
		ImageIds:    []string{img.RecordId},
		FollowUpOf:  previousId,
	})
	if err != nil {
		t.Fatalf("image-only with followUpOf: %v", err)
	}
	if entry.FollowUpOf != previousId || len(entry.Images) != 1 || entry.Images[0] != img {
		t.Fatalf("image-only entry = %+v, want image and followUpOf %q", entry, previousId)
	}
}

func TestSaveNewTicketEditAcceptsUnknownFollowUpOf(t *testing.T) {
	db, rail := newDB(t)
	const unknownPrevious = "20123456789ABCDEFGHJKMNPQR9"

	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId:    "20123456789ABCDEFGHJKMNPQR0",
		Title:       "Follow-up draft",
		Home:        "ticketbox",
		Description: "desc",
		Status:      ticket.StatusDraft,
		EditedAt:    1,
		FollowUpOf:  unknownPrevious,
	})
	if err != nil {
		t.Fatalf("SaveNewTicketEdit with unknown previous: %v", err)
	}
	if entry.FollowUpOf != unknownPrevious {
		t.Fatalf("followUpOf = %q, want %q", entry.FollowUpOf, unknownPrevious)
	}
}
