// Seam: Agent Chat repository storage — AddAgentChatRepositories, ListAgentChatRepos and removal with
// the owning Agent Chat against a real temporary SQLite database.
package ticket

import (
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func TestRemoveAgentChatDeletesReportedRepositories(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	for _, sessionId := range []string{"ses_remove_repo", "ses_keep_repo"} {
		if err := CreateAttachedAgentChat(rail, db, CreateHomeAgentChatParam{SessionId: sessionId}); err != nil {
			t.Fatalf("create Agent Chat %s: %v", sessionId, err)
		}
	}
	if _, err := AddAgentChatRepositories(rail, db, "ses_remove_repo", []string{"/repo/alpha", "/repo/beta"}); err != nil {
		t.Fatalf("add remove repo rows: %v", err)
	}
	if _, err := AddAgentChatRepositories(rail, db, "ses_keep_repo", []string{"/repo/keep"}); err != nil {
		t.Fatalf("add keep repo rows: %v", err)
	}

	if _, err := RemoveAgentChat(rail, db, "ses_remove_repo"); err != nil {
		t.Fatalf("RemoveAgentChat: %v", err)
	}
	removedRows, err := ListAgentChatRepos(rail, db, "ses_remove_repo")
	if err != nil {
		t.Fatalf("ListAgentChatRepos removed: %v", err)
	}
	if len(removedRows) != 0 {
		t.Fatalf("removed rows = %+v, want deleted with Agent Chat", removedRows)
	}
	keptRows, err := ListAgentChatRepos(rail, db, "ses_keep_repo")
	if err != nil {
		t.Fatalf("ListAgentChatRepos kept: %v", err)
	}
	if len(keptRows) != 1 || keptRows[0].Directory != "/repo/keep" {
		t.Fatalf("kept rows = %+v, want other session's repository kept", keptRows)
	}
}
