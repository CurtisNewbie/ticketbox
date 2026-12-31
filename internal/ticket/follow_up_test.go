// Seam: ticket domain service — Follow-Up Ticket creation, previous-ticket validation, Entry
// exposure, immutability across update/status/delete/restore, chains and single-ticket read against
// a real temporary SQLite database.
package ticket

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

const unknownTicketId = "20123456789ABCDEFGHJKMNPQR0"

func TestCreateFollowUpTicketStoresReferenceAndEntryExposesIDOnly(t *testing.T) {
	db := newDBWithHomes(t, "next-repo", "previous-repo", "repo")
	rail := miso.EmptyRail()

	previous, err := Create(rail, db, CreateParam{
		Title:       "Previous Secret Title",
		Home:        "previous-repo",
		Description: "previous secret description",
		Status:      StatusReady,
	})
	if err != nil {
		t.Fatalf("Create previous: %v", err)
	}
	followUp, err := Create(rail, db, CreateParam{
		Title:       "Next work",
		Home:        "next-repo",
		Description: "next description",
		Status:      StatusDraft,
		FollowUpOf:  "  " + previous.RecordId + "  ",
	})
	if err != nil {
		t.Fatalf("Create follow-up: %v", err)
	}
	if followUp.FollowUpOf != previous.RecordId {
		t.Fatalf("followUpOf = %q, want previous id %q", followUp.FollowUpOf, previous.RecordId)
	}

	plain, err := Create(rail, db, CreateParam{
		Title: "Plain", Home: "repo", Description: "plain", Status: StatusDraft,
	})
	if err != nil {
		t.Fatalf("Create plain: %v", err)
	}
	if plain.FollowUpOf != "" {
		t.Fatalf("plain followUpOf = %q, want empty", plain.FollowUpOf)
	}

	encoded, err := json.Marshal(followUp)
	if err != nil {
		t.Fatalf("marshal follow-up entry: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatalf("unmarshal follow-up entry: %v", err)
	}
	rawFollowUp, ok := payload["followUpOf"]
	if !ok {
		t.Fatalf("entry JSON missing followUpOf: %s", encoded)
	}
	if value, ok := rawFollowUp.(string); !ok || value != previous.RecordId {
		t.Fatalf("entry JSON followUpOf = %#v, want id string %q", rawFollowUp, previous.RecordId)
	}
	if strings.Contains(string(encoded), previous.Title) || strings.Contains(string(encoded), previous.Description) {
		t.Fatalf("entry JSON embeds previous ticket details: %s", encoded)
	}
	for _, key := range []string{"previous", "previousTicket", "followUpTicket", "linkedTicket"} {
		if _, ok := payload[key]; ok {
			t.Fatalf("entry JSON has linked ticket field %q: %s", key, encoded)
		}
	}

	encodedPlain, err := json.Marshal(plain)
	if err != nil {
		t.Fatalf("marshal plain entry: %v", err)
	}
	if !strings.Contains(string(encodedPlain), `"followUpOf":""`) {
		t.Fatalf("plain entry JSON missing empty followUpOf: %s", encodedPlain)
	}

	listed := findListEntry(t, rail, db, followUp.RecordId)
	if listed.FollowUpOf != previous.RecordId {
		t.Fatalf("listed followUpOf = %q, want %q", listed.FollowUpOf, previous.RecordId)
	}
	listedPlain := findListEntry(t, rail, db, plain.RecordId)
	if listedPlain.FollowUpOf != "" {
		t.Fatalf("listed plain followUpOf = %q, want empty", listedPlain.FollowUpOf)
	}
}

func TestCreateFollowUpTicketRejectsMissingDeletedAndInvalidPrevious(t *testing.T) {
	db := newDBWithHomes(t, "repo")
	rail := miso.EmptyRail()

	previous, err := Create(rail, db, CreateParam{
		Title: "Previous", Home: "repo", Description: "desc", Status: StatusReady,
	})
	if err != nil {
		t.Fatalf("Create previous: %v", err)
	}
	if _, err := Delete(rail, db, previous.RecordId); err != nil {
		t.Fatalf("Delete previous: %v", err)
	}

	cases := []struct {
		name       string
		followUpOf string
		wantInMsg  string
	}{
		{"missing previous", unknownTicketId, "not"},
		{"deleted previous", previous.RecordId, "deleted"},
		{"invalid previous id", "bad-id", "invalid"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Create(rail, db, CreateParam{
				Title: "Follow-up", Home: "repo", Description: "desc", Status: StatusDraft,
				FollowUpOf: c.followUpOf,
			})
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
			}
			if msg := errorMsg(err); !strings.Contains(strings.ToLower(msg), c.wantInMsg) {
				t.Fatalf("error message = %q, want it to mention %q", msg, c.wantInMsg)
			}
		})
	}

	res, err := List(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if int(res.Total) != 0 {
		t.Fatalf("live ticket total after failed creates = %d, want 0", res.Total)
	}
	deletedRes, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	if int(deletedRes.Total) != 1 {
		t.Fatalf("deleted ticket total after failed creates = %d, want only the previous ticket", deletedRes.Total)
	}

	blank, err := Create(rail, db, CreateParam{
		Title: "Blank reference", Home: "repo", Description: "desc", Status: StatusDraft,
		FollowUpOf: "   ",
	})
	if err != nil {
		t.Fatalf("Create with blank followUpOf: %v", err)
	}
	if blank.FollowUpOf != "" {
		t.Fatalf("blank followUpOf stored as %q, want empty", blank.FollowUpOf)
	}
}

func TestFollowUpReferenceSurvivesUpdateStatusDeleteRestoreAndAllowsManyAndChains(t *testing.T) {
	db := newDBWithHomes(t, "repo", "repo2")
	rail := miso.EmptyRail()

	previous, err := Create(rail, db, CreateParam{
		Title: "Root", Home: "repo", Description: "desc", Status: StatusReady,
	})
	if err != nil {
		t.Fatalf("Create previous: %v", err)
	}
	first, err := Create(rail, db, CreateParam{
		Title: "First", Home: "repo", Description: "desc", Status: StatusDraft, FollowUpOf: previous.RecordId,
	})
	if err != nil {
		t.Fatalf("Create first follow-up: %v", err)
	}
	second, err := Create(rail, db, CreateParam{
		Title: "Second", Home: "repo", Description: "desc", Status: StatusDraft, FollowUpOf: previous.RecordId,
	})
	if err != nil {
		t.Fatalf("Create second follow-up: %v", err)
	}
	chain, err := Create(rail, db, CreateParam{
		Title: "Chain", Home: "repo", Description: "desc", Status: StatusDraft, FollowUpOf: first.RecordId,
	})
	if err != nil {
		t.Fatalf("Create chained follow-up: %v", err)
	}
	if first.FollowUpOf != previous.RecordId || second.FollowUpOf != previous.RecordId || chain.FollowUpOf != first.RecordId {
		t.Fatalf("followUpOf values = %q/%q/%q, want %q/%q/%q",
			first.FollowUpOf, second.FollowUpOf, chain.FollowUpOf,
			previous.RecordId, previous.RecordId, first.RecordId)
	}

	updated, err := Update(rail, db, UpdateParam{
		RecordId: first.RecordId, Title: "First edited", Home: "repo2", Description: "edited",
	})
	if err != nil {
		t.Fatalf("Update follow-up: %v", err)
	}
	if updated.FollowUpOf != previous.RecordId {
		t.Fatalf("updated followUpOf = %q, want %q", updated.FollowUpOf, previous.RecordId)
	}

	moved, err := Transition(rail, db, first.RecordId, StatusReady, "")
	if err != nil {
		t.Fatalf("Transition follow-up: %v", err)
	}
	if moved.FollowUpOf != previous.RecordId {
		t.Fatalf("transitioned followUpOf = %q, want %q", moved.FollowUpOf, previous.RecordId)
	}

	deletedPrevious, err := Delete(rail, db, previous.RecordId)
	if err != nil {
		t.Fatalf("Delete referenced previous: %v", err)
	}
	if deletedPrevious.FollowUpOf != "" {
		t.Fatalf("deleted previous followUpOf = %q, want empty", deletedPrevious.FollowUpOf)
	}
	for id, want := range map[string]string{
		first.RecordId:  previous.RecordId,
		second.RecordId: previous.RecordId,
		chain.RecordId:  first.RecordId,
	} {
		if entry := findListEntry(t, rail, db, id); entry.FollowUpOf != want {
			t.Fatalf("ticket %s followUpOf after previous delete = %q, want %q", id, entry.FollowUpOf, want)
		}
	}

	deletedFirst, err := Delete(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Delete follow-up: %v", err)
	}
	if deletedFirst.FollowUpOf != previous.RecordId {
		t.Fatalf("deleted follow-up followUpOf = %q, want %q", deletedFirst.FollowUpOf, previous.RecordId)
	}
	deletedRes, err := ListDeleted(rail, db, ListParam{})
	if err != nil {
		t.Fatalf("ListDeleted: %v", err)
	}
	foundDeleted := false
	for _, entry := range deletedRes.Tickets {
		if entry.RecordId == first.RecordId {
			foundDeleted = true
			if entry.FollowUpOf != previous.RecordId {
				t.Fatalf("listed deleted followUpOf = %q, want %q", entry.FollowUpOf, previous.RecordId)
			}
		}
	}
	if !foundDeleted {
		t.Fatal("deleted follow-up not found in deleted list")
	}

	restored, err := Restore(rail, db, first.RecordId)
	if err != nil {
		t.Fatalf("Restore follow-up: %v", err)
	}
	if restored.FollowUpOf != previous.RecordId {
		t.Fatalf("restored followUpOf = %q, want %q", restored.FollowUpOf, previous.RecordId)
	}
	if _, err := Restore(rail, db, previous.RecordId); err != nil {
		t.Fatalf("Restore previous: %v", err)
	}
	if entry := findListEntry(t, rail, db, chain.RecordId); entry.FollowUpOf != first.RecordId {
		t.Fatalf("chain followUpOf after restore = %q, want %q", entry.FollowUpOf, first.RecordId)
	}
}

func TestGetTicketReturnsNonDeletedAndDeletedEntriesAndValidatesID(t *testing.T) {
	db := newDBWithHomes(t, "repo", "repo2")
	rail := miso.EmptyRail()

	previous, err := Create(rail, db, CreateParam{
		Title: "Previous", Home: "repo", Description: "desc", Status: StatusReady,
	})
	if err != nil {
		t.Fatalf("Create previous: %v", err)
	}
	followUp, err := Create(rail, db, CreateParam{
		Title: "Follow-up", Home: "repo2", Description: "desc2", Status: StatusDraft,
		FollowUpOf: previous.RecordId,
	})
	if err != nil {
		t.Fatalf("Create follow-up: %v", err)
	}

	got, err := Get(rail, db, "  "+followUp.RecordId+"  ")
	if err != nil {
		t.Fatalf("Get non-deleted: %v", err)
	}
	if got.RecordId != followUp.RecordId || got.Title != "Follow-up" || got.Home != "repo2" ||
		got.Description != "desc2" || got.FollowUpOf != previous.RecordId {
		t.Fatalf("Get non-deleted = %+v, want follow-up entry with previous id", got)
	}
	if got.Restorable || !got.Deletable {
		t.Fatalf("Get non-deleted flags = restorable %v deletable %v, want false/true", got.Restorable, got.Deletable)
	}

	if _, err := Delete(rail, db, followUp.RecordId); err != nil {
		t.Fatalf("Delete follow-up: %v", err)
	}
	deleted, err := Get(rail, db, followUp.RecordId)
	if err != nil {
		t.Fatalf("Get deleted: %v", err)
	}
	if deleted.RecordId != followUp.RecordId || !deleted.Restorable || deleted.Deletable ||
		deleted.FollowUpOf != previous.RecordId {
		t.Fatalf("Get deleted = %+v, want restorable entry keeping followUpOf %q", deleted, previous.RecordId)
	}
	encoded, err := json.Marshal(deleted)
	if err != nil {
		t.Fatalf("marshal deleted entry: %v", err)
	}
	if strings.Contains(string(encoded), previous.Title) {
		t.Fatalf("Get deleted JSON embeds previous ticket details: %s", encoded)
	}

	if _, err := Get(rail, db, unknownTicketId); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("Get unknown err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
	for _, invalid := range []string{"", "   ", "abc", "999999", "20123456789abcdefghjkmnpqr0"} {
		if _, err := Get(rail, db, invalid); errorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("Get id %q err = %v (code %q), want %q", invalid, err, errorCode(err), ErrCodeValidationFailed)
		}
	}
}

func TestAutoMigrateAddsFollowUpOfToExistingRows(t *testing.T) {
	db, err := sqlite.NewConn(filepath.Join(t.TempDir(), "legacy.db"), false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	legacy := `CREATE TABLE ticket (
		record_id text(27) PRIMARY KEY,
		title text NOT NULL,
		home text NOT NULL,
		description text NOT NULL DEFAULT '',
		status text NOT NULL,
		followed_remark text NOT NULL DEFAULT '',
		done_remark text NOT NULL DEFAULT '',
		trace_id text(32) NOT NULL DEFAULT '',
		created_at datetime,
		created_by text(255) NOT NULL DEFAULT '',
		updated_at datetime,
		updated_by text(255) NOT NULL DEFAULT '',
		deleted numeric NOT NULL DEFAULT 0,
		comments json NOT NULL DEFAULT '[]',
		comment_count integer,
		last_read_comment_count integer,
		agent_spawn_id text(27)
	)`
	if err := db.Exec(legacy).Error; err != nil {
		t.Fatalf("create legacy table: %v", err)
	}
	const legacyId = "201M9SR9ZX1ACCWSRVHM6RW6PY0"
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status, comment_count, last_read_comment_count) VALUES (?, 'old', 'h', 'd', 'ready', 0, 0)`, legacyId).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	rows, err := db.Table("ticket").Limit(1).Rows()
	if err != nil {
		t.Fatalf("prime cached ticket statement: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close primed ticket rows: %v", err)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate legacy table: %v", err)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatalf("second migrate legacy table: %v", err)
	}
	if err := homeoption.AutoMigrate(db); err != nil {
		t.Fatalf("migrate home options: %v", err)
	}
	seedHomeOption(t, db, "repo")
	var followUpOf string
	if err := db.Raw(`SELECT follow_up_of FROM ticket WHERE record_id = ?`, legacyId).Scan(&followUpOf).Error; err != nil {
		t.Fatalf("select legacy follow_up_of: %v", err)
	}
	if followUpOf != "" {
		t.Fatalf("legacy follow_up_of = %q, want empty", followUpOf)
	}
	rail := miso.EmptyRail()
	stored := findListEntry(t, rail, db, legacyId)
	if stored.FollowUpOf != "" {
		t.Fatalf("listed legacy followUpOf = %q, want empty", stored.FollowUpOf)
	}
	followUp, err := Create(rail, db, CreateParam{
		Title: "Follow-up", Home: "repo", Description: "desc", Status: StatusDraft, FollowUpOf: legacyId,
	})
	if err != nil {
		t.Fatalf("create follow-up of legacy ticket: %v", err)
	}
	if followUp.FollowUpOf != legacyId {
		t.Fatalf("followUpOf = %q, want legacy id %q", followUp.FollowUpOf, legacyId)
	}
}
