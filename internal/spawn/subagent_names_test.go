package spawn

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestSubagentNamesIncludeRunningChildrenTitlesInEntryAndList(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Names", "ses_root_names", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_names", Title: "Root Chat", Directory: "/dir-root"},
			{ID: "ses_child_one", HasParent: true, ParentID: "ses_root_names", Title: "  Explore  ", Directory: "/dir-root"},
			{ID: "ses_child_two", HasParent: true, ParentID: "ses_root_names", Title: "Review code", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_names", "ses_child_one", "ses_child_two"}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_names")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.RunningSubagentCount != 2 {
		t.Fatalf("entry count = %d, want 2", entry.RunningSubagentCount)
	}
	want := []string{"Explore", "Review code"}
	if !slices.Equal(entry.RunningSubagentNames, want) {
		t.Fatalf("entry names = %v, want %v", entry.RunningSubagentNames, want)
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal entry: %v", err)
	}
	if !strings.Contains(string(raw), `"runningSubagentNames":["Explore","Review code"]`) {
		t.Fatalf("entry JSON = %s, want runningSubagentNames", raw)
	}

	list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	listed := findAgentChatEntry(list.Chats, "ses_root_names")
	if listed == nil {
		t.Fatalf("list chats = %+v, missing ses_root_names", list.Chats)
	}
	if !slices.Equal(listed.RunningSubagentNames, want) {
		t.Fatalf("list names = %v, want %v", listed.RunningSubagentNames, want)
	}
}

func TestSubagentNamesFilterChildrenAndIncludeNestedTitles(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Filter names", "ses_root_filter", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_filter", Title: "Root", Directory: "/dir-root"},
			{ID: "ses_child_nested", HasParent: true, ParentID: "ses_root_filter", Title: "Parent", Directory: "/dir-root"},
			{ID: "ses_grandchild", HasParent: true, ParentID: "ses_child_nested", Title: "  Grandchild  ", Directory: "/dir-root"},
			{ID: "ses_wait", HasParent: true, ParentID: "ses_root_filter", Title: "Waiting", Directory: "/dir-root"},
			{ID: "ses_idle", HasParent: true, ParentID: "ses_root_filter", Title: "Idle", Directory: "/dir-root"},
			{ID: "ses_failed", HasParent: true, ParentID: "ses_root_filter", Outcome: "failed", Title: "Failed", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_filter", "ses_child_nested", "ses_grandchild", "ses_wait"}
		f.formItems["/dir-root"] = []string{"ses_wait"}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_filter")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.RunningSubagentCount != 2 {
		t.Fatalf("entry count = %d, want 2", entry.RunningSubagentCount)
	}
	want := []string{"Parent", "Grandchild"}
	if !slices.Equal(entry.RunningSubagentNames, want) {
		t.Fatalf("entry names = %v, want %v", entry.RunningSubagentNames, want)
	}
}

func TestSubagentNamesOmitMissingTitlesWhileCountStillIncludesChild(t *testing.T) {
	rail, db, checker, _ := newSubagentCountFixture(t, "Missing title", "ses_root_missing_title", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_missing_title", Title: "Root", Directory: "/dir-root"},
			{ID: "ses_named", HasParent: true, ParentID: "ses_root_missing_title", Title: "  Named  ", Directory: "/dir-root"},
			{ID: "ses_untitled", HasParent: true, ParentID: "ses_root_missing_title", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_missing_title", "ses_named", "ses_untitled"}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_missing_title")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.RunningSubagentCount != 2 {
		t.Fatalf("entry count = %d, want 2", entry.RunningSubagentCount)
	}
	want := []string{"Named"}
	if !slices.Equal(entry.RunningSubagentNames, want) {
		t.Fatalf("entry names = %v, want %v", entry.RunningSubagentNames, want)
	}
}

func TestSubagentNamesChangeNotifiesWithUnchangedCountAndStatus(t *testing.T) {
	rail, db, checker, oc := newSubagentCountFixture(t, "Title change", "ses_root_title_change", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_title_change", Title: "Root", Directory: "/dir-root"},
			{ID: "ses_child", HasParent: true, ParentID: "ses_root_title_change", Title: "First title", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_title_change", "ses_child"}
	})

	changes, unsubscribe := ticket.SubscribeAgentChatChanges()
	defer unsubscribe()
	expectChanged := func(label string) {
		t.Helper()
		select {
		case ids := <-changes:
			if !slices.Contains(ids, "ses_root_title_change") {
				t.Fatalf("%s changed ids = %v, want ses_root_title_change", label, ids)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: timed out waiting for title change notification", label)
		}
	}

	oc.set(func(f *fakeOpenCode) {
		f.sessions[1].Title = "Second title"
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	expectChanged("title changed")
}

func TestSubagentNamesUnavailableClearWithCount(t *testing.T) {
	rail, db, checker, oc := newSubagentCountFixture(t, "Names unavailable", "ses_root_names_unavailable", func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_root_names_unavailable", Title: "Root", Directory: "/dir-root"},
			{ID: "ses_child", HasParent: true, ParentID: "ses_root_names_unavailable", Title: "Child", Directory: "/dir-root"},
		}
		f.active = []string{"ses_root_names_unavailable", "ses_child"}
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_root_names_unavailable")
	if err != nil || len(entry.RunningSubagentNames) != 1 {
		t.Fatalf("baseline entry names = %v, err=%v; want 1 name", entry.RunningSubagentNames, err)
	}

	oc.set(func(f *fakeOpenCode) { f.sessionsStatus = 500 })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	entry, err = GetAgentChatEntry(rail, db, checker, "ses_root_names_unavailable")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.RunningSubagentCount != 0 || len(entry.RunningSubagentNames) != 0 {
		t.Fatalf("unavailable entry count/names = %d/%v, want 0/none", entry.RunningSubagentCount, entry.RunningSubagentNames)
	}
}
