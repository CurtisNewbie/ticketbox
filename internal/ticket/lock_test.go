// Seam: ticket domain service — concurrent writes on one record, and independence between records.
package ticket

import (
	"sync"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
)

func TestConcurrentTransitionsOnOneTicketApplyOnce(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	entry, err := Create(rail, db, CreateParam{Title: "Racy", Home: "ticketbox", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	const attempts = 8
	var wg sync.WaitGroup
	results := make(chan string, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Transition(rail, db, entry.RecordId, StatusReady, "")
			results <- errorCode(err)
		}()
	}
	wg.Wait()
	close(results)

	succeeded, rejected := 0, 0
	for code := range results {
		switch code {
		case "":
			succeeded++
		case ErrCodeInvalidTransition:
			rejected++
		default:
			t.Fatalf("unexpected transition result: %q", code)
		}
	}
	if succeeded != 1 || rejected != attempts-1 {
		t.Fatalf("transitions = %d succeeded / %d rejected, want 1 / %d", succeeded, rejected, attempts-1)
	}
}

func TestImageMutationsWaitForImageLifecycleLock(t *testing.T) {
	db := newDBWithHomes(t, "h")
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)
	updateImg := uploadDomainImage(t, rail, db, "update.png", imageTestPNG())
	createImg := uploadDomainImage(t, rail, db, "create.png", imageTestPNG())

	unlock := LockImageLifecycle()
	unlocked := false
	defer func() {
		if !unlocked {
			unlock()
		}
	}()
	updateDone := make(chan error, 1)
	go func() {
		_, err := Update(rail, db, UpdateParam{
			RecordId: seeded.RecordId, Title: "edited", Home: "h", Description: "d",
			ImageIds: []string{updateImg.RecordId},
		})
		updateDone <- err
	}()
	createDone := make(chan error, 1)
	go func() {
		_, err := Create(rail, db, CreateParam{
			Title: "created", Home: "h", Description: "d", Status: StatusDraft,
			ImageIds: []string{createImg.RecordId},
		})
		createDone <- err
	}()

	select {
	case err := <-updateDone:
		t.Fatalf("Update with images completed while image lifecycle lock held: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	select {
	case err := <-createDone:
		t.Fatalf("Create with images completed while image lifecycle lock held: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	unlock()
	unlocked = true
	for name, done := range map[string]chan error{"Update": updateDone, "Create": createDone} {
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("%s after unlock: %v", name, err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s did not finish after image lifecycle unlock", name)
		}
	}
}

func TestLockingOneTicketDoesNotBlockNonCollidingTicket(t *testing.T) {
	db := newDBWithHomes(t, "ticketbox")
	rail := miso.EmptyRail()
	held, err := Create(rail, db, CreateParam{Title: "Held", Home: "ticketbox", Description: "d", Status: StatusDraft})
	if err != nil {
		t.Fatalf("Create held: %v", err)
	}

	unlock := ticketLocks.Lock(held.RecordId)
	defer unlock()

	const maxAttempts = 100
	var other Entry
	for attempt := 0; attempt < maxAttempts; attempt++ {
		candidate, err := Create(rail, db, CreateParam{Title: "Other", Home: "ticketbox", Description: "d", Status: StatusDraft})
		if err != nil {
			t.Fatalf("Create other: %v", err)
		}
		unlockProbe, ok := ticketLocks.TimedLock(candidate.RecordId, 0)
		if !ok {
			continue
		}
		unlockProbe()
		other = candidate
		break
	}
	if other.RecordId == "" {
		t.Fatalf("no ticket in a different lock bucket after %d attempts", maxAttempts)
	}

	done := make(chan error, 1)
	go func() {
		_, err := Transition(rail, db, other.RecordId, StatusReady, "")
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("transition of another ticket: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a transition of another ticket waited on the held ticket's lock")
	}
}
