// Seam: Spawn domain service — Unknown Session discovery against temporary SQLite and an httptest
// fake opencode service discovered through HOME's service.json.
package spawn

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestListUnknownAgentSessionsFiltersKnownSubagentsAndPreservesOrderAndTitleFallback(t *testing.T) {
	rail, db, _, _, oc := newSessionStatusFixture(t)

	seedAgentChatRow(t, db, "ses_known_chat")

	attachTk := createSpawnFixtureTicket(t, rail, db, "Attached")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{attachTk.RecordId}, Agent: AgentOpencode, SessionId: "ses_known_attach",
		TmuxSession: "dev", TmuxWindowId: "@a", TmuxWindowName: "attached",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}

	linkTk := createSpawnFixtureTicket(t, rail, db, "Linked")
	if _, err := ticket.Transition(rail, db, linkTk.RecordId, ticket.StatusFollowed, "session=ses_known_link"); err != nil {
		t.Fatalf("follow linked ticket: %v", err)
	}
	if _, err := ticket.Transition(rail, db, linkTk.RecordId, ticket.StatusDone, "done"); err != nil {
		t.Fatalf("finish linked ticket: %v", err)
	}

	remarkTk := createSpawnFixtureTicket(t, rail, db, "Remark")
	if _, err := ticket.Transition(rail, db, remarkTk.RecordId, ticket.StatusFollowed, "session=ses_known_remark"); err != nil {
		t.Fatalf("follow remark ticket: %v", err)
	}

	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_known_chat", Title: "Known chat", Directory: "/dir/a"},
			{ID: "ses_unknown_newest", Title: "  Newest session  ", Directory: "/dir/a", Updated: 900},
			{ID: "ses_known_attach", Title: "Known attach", Directory: "/dir/a"},
			{ID: "ses_child", HasParent: true, ParentID: "ses_unknown_newest", Title: "Subagent", Directory: "/dir/a"},
			{ID: "ses_unknown_blank", Title: "   ", Directory: "/dir/b", Updated: 500},
			{ID: "ses_unknown_second", Title: "Second", Directory: "/dir/c", Updated: 300},
			{ID: "ses_known_link", Title: "Known link", Directory: "/dir/a"},
			{ID: "ses_known_remark", Title: "Known remark", Directory: "/dir/a"},
			{ID: "", Title: "Blank id", Directory: "/dir/a"},
		}
		f.active = nil
	})

	var chatsBefore, ticketsBefore, spawnsBefore, linksBefore int64
	for _, count := range []struct {
		table string
		out   *int64
	}{
		{ticket.TableAgentChat, &chatsBefore},
		{ticket.TableTicket, &ticketsBefore},
		{ticket.TableAgentSpawn, &spawnsBefore},
		{ticket.TableAgentChatTicketLink, &linksBefore},
	} {
		if err := db.Table(count.table).Count(count.out).Error; err != nil {
			t.Fatalf("count %s: %v", count.table, err)
		}
	}

	got, err := ListUnknownAgentSessions(rail, db)
	if err != nil {
		t.Fatalf("ListUnknownAgentSessions: %v", err)
	}

	type row struct {
		sessionId string
		title     string
		directory string
	}
	want := []row{
		{"ses_unknown_newest", "Newest session", "/dir/a"},
		{"ses_unknown_blank", "ses_unknown_blank", "/dir/b"},
		{"ses_unknown_second", "Second", "/dir/c"},
	}
	if len(got) != len(want) {
		t.Fatalf("sessions = %+v, want %d rows %+v", got, len(want), want)
	}
	for i, expected := range want {
		if got[i].SessionId != expected.sessionId || got[i].Title != expected.title || got[i].Directory != expected.directory {
			t.Fatalf("row %d = %+v, want %+v", i, got[i], expected)
		}
	}

	for _, count := range []struct {
		table  string
		before int64
	}{
		{ticket.TableAgentChat, chatsBefore},
		{ticket.TableTicket, ticketsBefore},
		{ticket.TableAgentSpawn, spawnsBefore},
		{ticket.TableAgentChatTicketLink, linksBefore},
	} {
		var after int64
		if err := db.Table(count.table).Count(&after).Error; err != nil {
			t.Fatalf("count %s after: %v", count.table, err)
		}
		if after != count.before {
			t.Fatalf("%s rows changed from %d to %d; discovery must not write", count.table, count.before, after)
		}
	}
	oc.mu.Lock()
	methods := make([]string, 0, len(oc.requests))
	sessionListQueries := make([]string, 0, 1)
	for _, request := range oc.requests {
		methods = append(methods, request.Method)
		if request.Path == "/api/session" {
			sessionListQueries = append(sessionListQueries, request.Query)
		}
	}
	oc.mu.Unlock()
	for _, method := range methods {
		if method != http.MethodGet {
			t.Fatalf("opencode requests = %+v, want only GET", methods)
		}
	}
	if len(sessionListQueries) != 1 || sessionListQueries[0] != "limit=100&order=desc" {
		t.Fatalf("session list queries = %+v, want one limit=100&order=desc request", sessionListQueries)
	}
}

func TestListUnknownAgentSessionsDerivesStatusesAndDegradesToEmptyOnStatusReadFailure(t *testing.T) {
	rail, db, _, _, oc := newSessionStatusFixture(t)
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_wait", Title: "Waiting", Directory: "/dir-wait"},
			{ID: "ses_wait_child", HasParent: true, ParentID: "ses_wait", Directory: "/dir-wait"},
			{ID: "ses_work", Title: "Working", Outcome: "failed", Directory: "/dir-work"},
			{ID: "ses_work_child", HasParent: true, ParentID: "ses_work", Directory: "/dir-work"},
			{ID: "ses_perm", Title: "Permission", Directory: "/dir-perm"},
			{ID: "ses_err", Title: "Error", Outcome: "failed", Directory: "/dir-err"},
			{ID: "ses_idle", Title: "Idle", Directory: "/dir-idle"},
		}
		f.active = []string{"ses_wait", "ses_work_child"}
		f.formItems["/dir-wait"] = []string{"ses_wait_child"}
		f.permissionItems["/dir-perm"] = []string{"ses_perm"}
	})

	got, err := ListUnknownAgentSessions(rail, db)
	if err != nil {
		t.Fatalf("ListUnknownAgentSessions: %v", err)
	}
	want := []struct {
		sessionId string
		status    string
		label     string
	}{
		{"ses_wait", SessionStatusWaiting, "Waiting"},
		{"ses_work", SessionStatusWorking, "Working"},
		{"ses_perm", SessionStatusWaiting, "Waiting"},
		{"ses_err", SessionStatusError, "Error"},
		{"ses_idle", SessionStatusIdle, "Idle"},
	}
	if len(got) != len(want) {
		t.Fatalf("sessions = %+v, want %d rows", got, len(want))
	}
	for i, expected := range want {
		if got[i].SessionId != expected.sessionId || got[i].Status != expected.status || got[i].StatusLabel != expected.label {
			t.Fatalf("row %d = %+v, want session %s status %q/%q", i, got[i], expected.sessionId, expected.status, expected.label)
		}
	}

	for _, failure := range []struct {
		name        string
		breakStatus func(*fakeOpenCode)
		want        []struct {
			sessionId string
			status    string
			label     string
		}
	}{
		{
			name: "active sessions fail",
			breakStatus: func(f *fakeOpenCode) {
				f.activeStatus = http.StatusInternalServerError
				f.formStatus = map[string]int{}
				f.permissionStatus = map[string]int{}
			},
			want: []struct {
				sessionId string
				status    string
				label     string
			}{
				{"ses_wait", "", ""},
				{"ses_work", "", ""},
				{"ses_perm", "", ""},
				{"ses_err", "", ""},
				{"ses_idle", "", ""},
			},
		},
		{
			name: "forms fail only degrade their directory",
			breakStatus: func(f *fakeOpenCode) {
				f.activeStatus = 0
				f.formStatus = map[string]int{"/dir-wait": http.StatusInternalServerError}
				f.permissionStatus = map[string]int{}
			},
			want: []struct {
				sessionId string
				status    string
				label     string
			}{
				{"ses_wait", SessionStatusWorking, "Working"},
				{"ses_work", SessionStatusWorking, "Working"},
				{"ses_perm", SessionStatusWaiting, "Waiting"},
				{"ses_err", SessionStatusError, "Error"},
				{"ses_idle", SessionStatusIdle, "Idle"},
			},
		},
		{
			name: "permissions fail only degrade their directory",
			breakStatus: func(f *fakeOpenCode) {
				f.activeStatus = 0
				f.formStatus = map[string]int{}
				f.permissionStatus = map[string]int{"/dir-perm": http.StatusInternalServerError}
			},
			want: []struct {
				sessionId string
				status    string
				label     string
			}{
				{"ses_wait", SessionStatusWaiting, "Waiting"},
				{"ses_work", SessionStatusWorking, "Working"},
				{"ses_perm", SessionStatusIdle, "Idle"},
				{"ses_err", SessionStatusError, "Error"},
				{"ses_idle", SessionStatusIdle, "Idle"},
			},
		},
	} {
		t.Run(failure.name, func(t *testing.T) {
			oc.set(failure.breakStatus)
			got, err := ListUnknownAgentSessions(rail, db)
			if err != nil {
				t.Fatalf("ListUnknownAgentSessions: %v", err)
			}
			if len(got) != len(failure.want) {
				t.Fatalf("sessions = %+v, want %d rows", got, len(failure.want))
			}
			for i, expected := range failure.want {
				if got[i].SessionId != expected.sessionId || got[i].Status != expected.status || got[i].StatusLabel != expected.label {
					t.Fatalf("row %d = %+v, want session %s status %q/%q", i, got[i], expected.sessionId, expected.status, expected.label)
				}
			}
		})
	}
}

func TestListUnknownAgentSessionsMapsServiceAndDatabaseFailures(t *testing.T) {
	t.Run("missing service file", func(t *testing.T) {
		rail, db, _, _ := newAgentSpawnFixture(t)
		t.Setenv("HOME", t.TempDir())
		if _, err := ListUnknownAgentSessions(rail, db); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("invalid service file", func(t *testing.T) {
		rail, db, _, _ := newAgentSpawnFixture(t)
		home := t.TempDir()
		t.Setenv("HOME", home)
		path := filepath.Join(home, ".local", "state", "opencode", "service.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir service dir: %v", err)
		}
		if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
			t.Fatalf("write invalid service file: %v", err)
		}
		if _, err := ListUnknownAgentSessions(rail, db); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("session list request failure", func(t *testing.T) {
		rail, db, _, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) { f.sessionsStatus = http.StatusInternalServerError })
		if _, err := ListUnknownAgentSessions(rail, db); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("session list auth rejected", func(t *testing.T) {
		rail, db, _, _, oc := newSessionStatusFixture(t)
		writeServiceFile(t, os.Getenv("HOME"), oc.server.URL, "wrong-password")
		if _, err := ListUnknownAgentSessions(rail, db); spawnErrorCode(err) != ErrCodeAgentServiceUnavailable {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeAgentServiceUnavailable)
		}
	})

	t.Run("database read failure", func(t *testing.T) {
		rail, db, _, _, oc := newSessionStatusFixture(t)
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: "ses_unknown", Title: "Unknown", Directory: "/dir"}}
		})
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatalf("underlying sql db: %v", err)
		}
		if err := sqlDB.Close(); err != nil {
			t.Fatalf("close sql db: %v", err)
		}
		if _, err := ListUnknownAgentSessions(rail, db); spawnErrorCode(err) != ErrCodeFailed {
			t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeFailed)
		}
	})
}
