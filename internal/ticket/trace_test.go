// Seam: ticket domain service — the rail's trace reaches the SQL statements against a real
// temporary SQLite database.
package ticket

import (
	"testing"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func TestTicketStatementsCarryTrace(t *testing.T) {
	db := newDBWithHomes(t, "h")

	var traceIds []string
	capture := func(d *gorm.DB) {
		trace := ""
		if ctx := d.Statement.Context; ctx != nil {
			trace, _ = ctx.Value(miso.XTraceId).(string)
		}
		traceIds = append(traceIds, trace)
	}
	for _, cb := range []struct {
		name string
		reg  func(string, func(*gorm.DB)) error
	}{
		{"create", db.Callback().Create().Before("gorm:create").Register},
		{"query", db.Callback().Query().Before("gorm:query").Register},
		{"update", db.Callback().Update().Before("gorm:update").Register},
	} {
		if err := cb.reg("test:capture_trace_"+cb.name, capture); err != nil {
			t.Fatalf("register %s callback: %v", cb.name, err)
		}
	}

	const traceId = "trace-under-test"
	rail := miso.EmptyRail().WithTraceId(traceId)

	created, err := Create(rail, db, CreateParam{Title: "t", Home: "h", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := List(rail, db, ListParam{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	if _, err := Update(rail, db, UpdateParam{RecordId: created.RecordId, Title: "t2", Home: "h", Description: "d"}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if len(traceIds) == 0 {
		t.Fatal("no SQL statement captured")
	}
	for i, id := range traceIds {
		if id != traceId {
			t.Fatalf("statement %d ran with trace %q, want %q", i, id, traceId)
		}
	}
}
