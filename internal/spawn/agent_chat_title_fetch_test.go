// Seam: Spawn domain service — Agent Chat list and entry enrichment resolve OpenCode session
// titles from the session list and single-session read, persist them on the Agent Chat row, and
// keep existing fallbacks against temporary SQLite and the fake OpenCode service.
package spawn

import (
	"fmt"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func seedTitleAgentChat(t *testing.T, db *gorm.DB, sessionId, sessionTitle, tmuxWindowName string) {
	t.Helper()
	if err := db.Create(&ticket.AgentChat{
		RecordId:       idutil.New(),
		SessionId:      sessionId,
		Agent:          AgentOpencode,
		SessionTitle:   sessionTitle,
		TmuxWindowName: tmuxWindowName,
		CreatedAt:      atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed Agent Chat %s: %v", sessionId, err)
	}
}

func requireAgentChatSessionName(t *testing.T, entries []ticket.AgentChatEntry, sessionId, want string) {
	t.Helper()
	entry := findAgentChatEntry(entries, sessionId)
	if entry == nil || entry.SessionName != want {
		t.Fatalf("entry %s = %+v, want sessionName %q", sessionId, entry, want)
	}
}

func TestListAgentChatsFetchesMissingSessionTitleAndPersistsIt(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_old_missing", time.Now())
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_recent", Title: "Recent", Directory: "/work"}}
		f.singleSessions["ses_old_missing"] = fakeOpenCodeSession{
			ID: "ses_old_missing", Title: "  Old Missing Title  ", Directory: "/work",
		}
	})

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_old_missing", "Old Missing Title")

	t.Setenv("HOME", t.TempDir())
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats with OpenCode unavailable: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_old_missing", "Old Missing Title")
}

func TestListAgentChatsFetchesBlankListedSessionTitleIndividually(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_blank_title", time.Now())
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_blank_title", Title: "   ", Directory: "/work"}}
		f.singleSessions["ses_blank_title"] = fakeOpenCodeSession{
			ID: "ses_blank_title", Title: "Recovered Blank Title", Directory: "/work",
		}
	})

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_blank_title", "Recovered Blank Title")
}

func TestListAgentChatsFreshListTitleReplacesStoredTitle(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedTitleAgentChat(t, db, "ses_rename_list", "Old Stored Title", "")
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_rename_list", Title: "Fresh Listed Title", Directory: "/work"}}
	})

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_rename_list", "Fresh Listed Title")

	t.Setenv("HOME", t.TempDir())
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats with OpenCode unavailable: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_rename_list", "Fresh Listed Title")
}

func TestListAgentChatsRefetchesMissingSessionTitleWithoutCachingAndUpdatesStoredTitle(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedTitleAgentChat(t, db, "ses_refetch", "Old Stored Title", "")
	oc.set(func(f *fakeOpenCode) {
		f.singleSessions["ses_refetch"] = fakeOpenCodeSession{ID: "ses_refetch", Title: "Fresh Title V1", Directory: "/work"}
	})

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("first ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_refetch", "Fresh Title V1")

	oc.set(func(f *fakeOpenCode) {
		f.singleSessions["ses_refetch"] = fakeOpenCodeSession{ID: "ses_refetch", Title: "Fresh Title V2", Directory: "/work"}
	})
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("second ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_refetch", "Fresh Title V2")

	t.Setenv("HOME", t.TempDir())
	entries, err = ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats with OpenCode unavailable: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_refetch", "Fresh Title V2")
}

func TestListAgentChatsIgnoresMismatchedSingleSessionTitle(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedTitleAgentChat(t, db, "ses_mismatch", "Stored Title", "")
	oc.set(func(f *fakeOpenCode) {
		f.singleSessions["ses_mismatch"] = fakeOpenCodeSession{ID: "ses_other", Title: "Wrong Title", Directory: "/work"}
	})

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_mismatch", "Stored Title")
}

func TestListAgentChatsResolvesTitleForRowWithWhitespaceSessionId(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	const rawSessionId = " ses_trim_title "
	seedTitleAgentChat(t, db, rawSessionId, "", "")
	oc.set(func(f *fakeOpenCode) {
		f.singleSessions["ses_trim_title"] = fakeOpenCodeSession{
			ID: "ses_trim_title", Title: "Trimmed Row Title", Directory: "/work",
		}
	})

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, rawSessionId, "Trimmed Row Title")
}

func TestListAgentChatsPrefersStoredTitleOverTmuxWindow(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)
	seedTitleAgentChat(t, db, "ses_stored_over_tmux", "Stored Title", "win-stored")

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_stored_over_tmux", "Stored Title")
}

func TestListAgentChatsFailedSingleTitleFetchKeepsStoredTitleAndFallback(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)
	seedTitleAgentChat(t, db, "ses_fail_stored", "Stored Title", "")
	seedTitleAgentChat(t, db, "ses_fail_tmux", "", "win-fallback")
	seedTitleAgentChat(t, db, "ses_fail_id", "", "")

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_fail_stored", "Stored Title")
	requireAgentChatSessionName(t, entries, "ses_fail_tmux", "win-fallback")
	requireAgentChatSessionName(t, entries, "ses_fail_id", "ses_fail_id")
}

func TestGetAgentChatEntryFetchesMissingSessionTitleAndPersistsIt(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedTitleAgentChat(t, db, "ses_entry_missing", "", "")
	oc.set(func(f *fakeOpenCode) {
		f.singleSessions["ses_entry_missing"] = fakeOpenCodeSession{
			ID: "ses_entry_missing", Title: "Entry Fetched Title", Directory: "/work",
		}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_entry_missing")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.SessionName != "Entry Fetched Title" {
		t.Fatalf("sessionName = %q, want fetched entry title", entry.SessionName)
	}

	t.Setenv("HOME", t.TempDir())
	entry, err = GetAgentChatEntry(rail, db, checker, "ses_entry_missing")
	if err != nil {
		t.Fatalf("GetAgentChatEntry with OpenCode unavailable: %v", err)
	}
	if entry.SessionName != "Entry Fetched Title" {
		t.Fatalf("stored sessionName = %q, want persisted entry title", entry.SessionName)
	}
}

func TestListAgentChatsTitleWriteFailureDoesNotFailRequest(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedTitleAgentChat(t, db, "ses_write_fail", "Old Stored Title", "")
	if err := db.Exec(`CREATE TRIGGER fail_agent_chat_session_title_update
		BEFORE UPDATE ON agent_chat
		WHEN NEW.session_title <> OLD.session_title
		BEGIN SELECT RAISE(ABORT, 'session title write failed'); END;`).Error; err != nil {
		t.Fatalf("create title update trigger: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_write_fail", Title: "Fresh Title", Directory: "/work"}}
	})

	entries, err := ListAgentChats(rail, db, checker)
	if err != nil {
		t.Fatalf("ListAgentChats with title write failure: %v", err)
	}
	requireAgentChatSessionName(t, entries, "ses_write_fail", "Fresh Title")
	row, found, err := ticket.FindAgentChatRow(rail, db, "ses_write_fail")
	if err != nil {
		t.Fatalf("FindAgentChatRow: %v", err)
	}
	if !found || row.SessionTitle != "Old Stored Title" {
		t.Fatalf("stored title = %q found=%v, want unchanged old title after write failure", row.SessionTitle, found)
	}
}

func TestListAgentChatsTitleFetchDoesNotCreateAgentChatRows(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_only_row", time.Now())
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_unrelated", Title: "Unrelated", Directory: "/work"}}
		f.singleSessions["ses_only_row"] = fakeOpenCodeSession{ID: "ses_only_row", Title: "Only Row Title", Directory: "/work"}
	})

	if _, err := ListAgentChats(rail, db, checker); err != nil {
		t.Fatalf("ListAgentChats: %v", err)
	}
	var count int64
	if err := db.Model(&ticket.AgentChat{}).Count(&count).Error; err != nil {
		t.Fatalf("count Agent Chats: %v", err)
	}
	if count != 1 {
		t.Fatalf("Agent Chat rows = %d, want 1 without title-fetch row creation", count)
	}
}

func TestListAgentChatsFetchesMissingSessionTitlesConcurrentlyAndBounded(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	const count = agentChatTitleFetchConcurrency + 4
	gate := make(chan struct{})
	started := make(chan string, count)
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_recent", Title: "Recent", Directory: "/work"}}
		f.singleGate = gate
		f.singleStarted = started
		for i := 0; i < count; i++ {
			id := fmt.Sprintf("ses_old_%02d", i)
			f.singleSessions[id] = fakeOpenCodeSession{ID: id, Title: fmt.Sprintf("Title %02d", i), Directory: "/work"}
		}
	})
	for i := 0; i < count; i++ {
		seedPagingAgentChat(t, db, fmt.Sprintf("ses_old_%02d", i), time.Now())
	}

	type listResult struct {
		entries []ticket.AgentChatEntry
		err     error
	}
	done := make(chan listResult, 1)
	go func() {
		entries, err := ListAgentChats(rail, db, checker)
		done <- listResult{entries: entries, err: err}
	}()

	want := agentChatTitleFetchConcurrency
	if count < want {
		want = count
	}
	observed := 0
	deadline := time.After(5 * time.Second)
	for observed < want {
		select {
		case <-started:
			observed++
		case <-deadline:
			close(gate)
			t.Fatalf("timed out waiting for %d missing-title fetches, observed %d", want, observed)
		}
	}
	for settle := true; settle; {
		select {
		case <-started:
			observed++
		case <-time.After(200 * time.Millisecond):
			settle = false
		}
	}
	close(gate)
	res := <-done
	if res.err != nil {
		t.Fatalf("ListAgentChats: %v", res.err)
	}
	if observed < 2 {
		t.Fatalf("concurrent missing-title fetches = %d, want at least 2", observed)
	}
	if observed > agentChatTitleFetchConcurrency {
		t.Fatalf("concurrent missing-title fetches = %d, want at most %d", observed, agentChatTitleFetchConcurrency)
	}
}
