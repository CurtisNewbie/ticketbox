// Seam: Spawn domain service — session status checker cycle and Agent Chat list/entry enrichment
// against the fake OpenCode fixture discovered through HOME's service.json.
package spawn

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func newSubagentCountFixture(t *testing.T, title, sessionId string, configure func(f *fakeOpenCode)) (miso.Rail, *gorm.DB, *Checker, *fakeOpenCode) {
	t.Helper()
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, title)
	attachRunningFixture(t, rail, db, launcher, checker, sessionId, tk)
	oc.set(configure)
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	return rail, db, checker, oc
}

func assertEntryRunningSubagentCount(t *testing.T, label string, entry ticket.AgentChatEntry, want int) {
	t.Helper()
	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal %s entry: %v", label, err)
	}
	if want == 0 {
		if strings.Contains(string(raw), "runningSubagentCount") {
			t.Fatalf("%s entry JSON = %s, want runningSubagentCount omitted or zero", label, raw)
		}
		return
	}
	wantField := `"runningSubagentCount":` + strconv.Itoa(want)
	if !strings.Contains(string(raw), wantField) {
		t.Fatalf("%s entry JSON = %s, want %s", label, raw, wantField)
	}
}

func TestSubagentCountActiveDirectDescendantAppearsInEntryAndList(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Root", "ses_root", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root", Directory: "/dir-root"},
			{ID: "ses_child", HasParent: true, ParentID: "ses_root", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root", "ses_child"}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	assertEntryRunningSubagentCount(t, "entry", entry, 1)

	list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	listed := findAgentChatEntry(list.Chats, "ses_root")
	if listed == nil {
		t.Fatalf("list chats = %+v, missing ses_root", list.Chats)
	}
	assertEntryRunningSubagentCount(t, "list", *listed, 1)
}

func TestSubagentCountNestedActiveDescendantIsCounted(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Nested", "ses_root_nested", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_nested", Directory: "/dir-root"},
			{ID: "ses_child", HasParent: true, ParentID: "ses_root_nested", Directory: "/dir-root"},
			{ID: "ses_grandchild", HasParent: true, ParentID: "ses_child", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_nested", "ses_child", "ses_grandchild"}
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_nested")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	assertEntryRunningSubagentCount(t, "nested", entry, 2)
}

func TestSubagentCountExcludesWaitingIdleFailedFinishedAndCountsEachActiveOnce(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Mixed", "ses_root_mixed", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_mixed", Directory: "/dir-root"},
			{ID: "ses_wait", HasParent: true, ParentID: "ses_root_mixed", Directory: "/dir-root"},
			{ID: "ses_idle", HasParent: true, ParentID: "ses_root_mixed", Directory: "/dir-root"},
			{ID: "ses_failed", HasParent: true, ParentID: "ses_root_mixed", Outcome: "failed", Directory: "/dir-root"},
			{ID: "ses_finished", HasParent: true, ParentID: "ses_root_mixed", Directory: "/dir-root"},
			{ID: "ses_active_one", HasParent: true, ParentID: "ses_root_mixed", Directory: "/dir-root"},
			{ID: "ses_active_two", HasParent: true, ParentID: "ses_root_mixed", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_mixed", "ses_active_one", "ses_active_two"}
		f.formItems["/dir-root"] = []string{"ses_wait"}
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_mixed")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	assertEntryRunningSubagentCount(t, "mixed", entry, 2)
}

func TestSubagentCountExcludesActiveDescendantsWaitingOnFormOrPermission(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Waiting active", "ses_root_waiting", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_waiting", Directory: "/dir-root"},
			{ID: "ses_active_only", HasParent: true, ParentID: "ses_root_waiting", Directory: "/dir-root"},
			{ID: "ses_wait_form", HasParent: true, ParentID: "ses_root_waiting", Directory: "/dir-root"},
			{ID: "ses_wait_perm", HasParent: true, ParentID: "ses_root_waiting", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_waiting", "ses_active_only", "ses_wait_form", "ses_wait_perm"}
		f.formItems["/dir-root"] = []string{"ses_wait_form"}
		f.permissionItems["/dir-root"] = []string{"ses_wait_perm"}
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_waiting")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	assertEntryRunningSubagentCount(t, "waiting active", entry, 1)
	if entry.SessionStatus != SessionStatusWaiting || entry.SessionStatusLabel != "Waiting" {
		t.Fatalf("entry status = %q/%q, want waiting/Waiting precedence", entry.SessionStatus, entry.SessionStatusLabel)
	}
}

func TestSubagentCountChangeNotifiesAgentChatChangedWithUnchangedStatus(t *testing.T) {
	rail, db, checker, oc := newSubagentCountFixture(t, "Notify", "ses_root_notify", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_notify", Directory: "/dir-root"},
			{ID: "ses_child", HasParent: true, ParentID: "ses_root_notify", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_notify"}
	})

	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()
	expectChanged := func(label string) {
		t.Helper()
		select {
		case ids := <-changes:
			found := false
			for _, id := range ids {
				if id == "ses_root_notify" {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s changed ids = %v, want ses_root_notify", label, ids)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: timed out waiting for ses_root_notify agent-chats-changed", label)
		}
	}
	expectNoChanged := func(label string) {
		t.Helper()
		select {
		case ids := <-changes:
			t.Fatalf("%s unexpected changed ids = %v", label, ids)
		case <-time.After(150 * time.Millisecond):
		}
	}

	oc.set(func(f *fakeOpenCode) { f.active = []string{"ses_root_notify", "ses_child"} })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("started child CheckSessionStatus: %v", err)
	}
	expectChanged("child became active")

	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("repeat CheckSessionStatus: %v", err)
	}
	expectNoChanged("same count repeat")

	oc.set(func(f *fakeOpenCode) { f.active = []string{"ses_root_notify"} })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("child stopped CheckSessionStatus: %v", err)
	}
	expectChanged("child stopped")
}

func TestSubagentCountRunningRootAloneHasNoCount(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Root alone", "ses_root_alone", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_root_alone", Directory: "/dir-root"}}
		f.active = []string{"ses_root_alone"}
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_alone")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.RunningSubagentCount != 0 {
		t.Fatalf("root alone entry count = %d, want 0", entry.RunningSubagentCount)
	}
	assertEntryRunningSubagentCount(t, "root alone entry", entry, 0)
	list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	listed := findAgentChatEntry(list.Chats, "ses_root_alone")
	if listed == nil {
		t.Fatalf("list chats = %+v, missing ses_root_alone", list.Chats)
	}
	assertEntryRunningSubagentCount(t, "root alone list", *listed, 0)
}

func TestSubagentCountUnavailableOnMissingDataAndActiveRequestFailure(t *testing.T) {
	cases := []struct {
		name    string
		breakFn func(f *fakeOpenCode)
	}{
		{
			name:    "session list missing data",
			breakFn: func(f *fakeOpenCode) { f.sessionsNoData = true },
		},
		{
			name:    "active sessions missing data",
			breakFn: func(f *fakeOpenCode) { f.activeNoData = true },
		},
		{
			name:    "active sessions request failure",
			breakFn: func(f *fakeOpenCode) { f.activeStatus = 500 },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, checker, oc := newSubagentCountFixture(t, "Unavailable", "ses_root_unavailable", func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{
					{ID: "ses_root_unavailable", Directory: "/dir-root"},
					{ID: "ses_child", HasParent: true, ParentID: "ses_root_unavailable", Directory: "/dir-root"},
				}
				f.active = []string{"ses_root_unavailable", "ses_child"}
			})
			baseline, err := GetAgentChatEntry(rail, db, checker, "ses_root_unavailable")
			if err != nil || baseline.RunningSubagentCount != 1 {
				t.Fatalf("baseline entry count = %d, err=%v; want 1", baseline.RunningSubagentCount, err)
			}

			oc.set(func(f *fakeOpenCode) { c.breakFn(f) })
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("unavailable CheckSessionStatus: %v", err)
			}
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_unavailable")
			if err != nil {
				t.Fatalf("unavailable GetAgentChatEntry: %v", err)
			}
			if entry.RunningSubagentCount != 0 {
				t.Fatalf("unavailable entry count = %d, want 0", entry.RunningSubagentCount)
			}
			assertEntryRunningSubagentCount(t, "unavailable entry", entry, 0)
			list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
			if err != nil {
				t.Fatalf("unavailable ListAgentChatsPaged: %v", err)
			}
			listed := findAgentChatEntry(list.Chats, "ses_root_unavailable")
			if listed == nil {
				t.Fatalf("list chats = %+v, missing ses_root_unavailable", list.Chats)
			}
			assertEntryRunningSubagentCount(t, "unavailable list", *listed, 0)
		})
	}
}

func TestSubagentCountDegradesAndClearsWhenOpenCodeUnavailable(t *testing.T) {
	rail, db, checker, oc := newSubagentCountFixture(t, "Degrade", "ses_root_degrade", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_degrade", Directory: "/dir-root"},
			{ID: "ses_child", HasParent: true, ParentID: "ses_root_degrade", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_degrade", "ses_child"}
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_degrade")
	if err != nil || entry.RunningSubagentCount != 1 {
		t.Fatalf("baseline entry count = %d, err=%v; want 1", entry.RunningSubagentCount, err)
	}

	oc.set(func(f *fakeOpenCode) { f.sessionsStatus = 500 })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("degraded CheckSessionStatus: %v", err)
	}
	entry, err = GetAgentChatEntry(rail, db, checker, "ses_root_degrade")
	if err != nil {
		t.Fatalf("degraded GetAgentChatEntry: %v", err)
	}
	if entry.RunningSubagentCount != 0 {
		t.Fatalf("degraded entry count = %d, want 0", entry.RunningSubagentCount)
	}
	list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("degraded ListAgentChatsPaged: %v", err)
	}
	listed := findAgentChatEntry(list.Chats, "ses_root_degrade")
	if listed == nil {
		t.Fatalf("list chats = %+v, missing ses_root_degrade", list.Chats)
	}
	assertEntryRunningSubagentCount(t, "degraded list", *listed, 0)
}

func TestSubagentCountNotShownForNonRunningChatAndListMakesNoExtraRequests(t *testing.T) {
	rail, db, checker, oc := newSubagentCountFixture(t, "Running count", "ses_running_count", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_running_count", Title: "Running count", Directory: "/dir-root"},
			{ID: "ses_running_child", HasParent: true, ParentID: "ses_running_count", Title: "Running child", Directory: "/dir-root"},
			{ID: "ses_detached_count", Title: "Detached count", Directory: "/dir-root"},
			{ID: "ses_detached_two", Title: "Detached two", Directory: "/dir-root"},
		}
		f.active = []string{"ses_running_count", "ses_running_child"}
	})
	seedPagingAgentChat(t, db, "ses_detached_count", time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC))
	seedPagingAgentChat(t, db, "ses_detached_two", time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC))
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_detached_count")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	assertEntryRunningSubagentCount(t, "detached entry", entry, 0)

	oc.resetRequests()
	list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	if len(list.Chats) != 3 {
		t.Fatalf("list chats = %d, want 3", len(list.Chats))
	}
	for _, chat := range list.Chats {
		want := 0
		if chat.SessionId == "ses_running_count" {
			want = 1
		}
		assertEntryRunningSubagentCount(t, "list "+chat.SessionId, chat, want)
	}
	paths := oc.requestPaths()
	for _, path := range paths {
		if path != "/api/session" {
			t.Fatalf("list request paths = %v, want only session metadata request", paths)
		}
	}
	if len(paths) > 1 {
		t.Fatalf("list request paths = %v, want at most one metadata request regardless of row count", paths)
	}
}
