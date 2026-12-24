// Seam: Spawn domain service — Agent Chat list ordering by status priority, OpenCode session
// time.updated recency, Agent Chat createdAt fallback and session id tie-break against temporary
// SQLite and a fake OpenCode session list.
package spawn

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func recordSortOrderAttachment(t *testing.T, rail miso.Rail, db *gorm.DB, tk ticket.Entry, sessionId string) {
	t.Helper()
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{tk.RecordId},
		Agent:          AgentOpencode,
		SessionId:      sessionId,
		TmuxSession:    "dev",
		TmuxWindowId:   "@" + sessionId,
		TmuxWindowName: "win-" + sessionId,
	}); err != nil {
		t.Fatalf("record attachment %s: %v", sessionId, err)
	}
}

func TestListAgentChatsPagedOrdersDetachedNewerChatBeforeStaleAttachedChat(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	tk := createSpawnFixtureTicket(t, rail, db, "Attached stale")
	recordSortOrderAttachment(t, rail, db, tk, "ses_attached_stale")
	seedPagingAgentChat(t, db, "ses_attached_stale", base)
	seedPagingAgentChat(t, db, "ses_detached_newer", base.Add(time.Minute))

	res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	got := make([]string, 0, len(res.Chats))
	for _, chat := range res.Chats {
		got = append(got, chat.SessionId)
	}
	want := []string{"ses_detached_newer", "ses_attached_stale"}
	if !slices.Equal(got, want) {
		t.Fatalf("sessions = %v, want %v", got, want)
	}
}

func TestListAgentChatsPagedAppliesHomeFilterBeforeOrderingAndPaging(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	recordHomeChat := func(sessionId, home string) {
		t.Helper()
		tk := createPagingHomeTicket(t, rail, db, "Ticket "+sessionId, home)
		recordSortOrderAttachment(t, rail, db, tk, sessionId)
	}
	recordHomeChat("ses_home_old", "ticketbox")
	recordHomeChat("ses_home_new", "ticketbox")
	recordHomeChat("ses_portal", "portal")
	seedPagingAgentChat(t, db, "ses_home_old", base)
	seedPagingAgentChat(t, db, "ses_home_new", base.Add(10*time.Minute))
	seedPagingAgentChat(t, db, "ses_portal", base.Add(5*time.Minute))
	seedPagingAgentChat(t, db, "ses_detached", base.Add(40*time.Minute))
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_home_old", Directory: "/dir", Updated: base.Add(20 * time.Minute).UnixMilli()},
			{ID: "ses_home_new", Directory: "/dir", Updated: base.Add(10 * time.Minute).UnixMilli()},
			{ID: "ses_portal", Directory: "/dir", Updated: base.Add(30 * time.Minute).UnixMilli()},
			{ID: "ses_detached", Directory: "/dir", Updated: base.Add(40 * time.Minute).UnixMilli()},
		}
	})

	first, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 1, Home: "TicketBox"})
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if first.Page != 1 || first.Size != 1 || first.Total != 2 || len(first.Chats) != 1 ||
		first.Chats[0].SessionId != "ses_home_old" {
		t.Fatalf("page 1 = page %d size %d total %d chats %+v, want total 2 with ses_home_old", first.Page, first.Size, first.Total, first.Chats)
	}
	second, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 2, Size: 1, Home: "TicketBox"})
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if second.Page != 2 || second.Total != 2 || len(second.Chats) != 1 || second.Chats[0].SessionId != "ses_home_new" {
		t.Fatalf("page 2 = page %d total %d chats %+v, want total 2 with ses_home_new", second.Page, second.Total, second.Chats)
	}
}

func TestListAgentChatsPagedFallsBackToCreatedAtWhenOpenCodeUnavailable(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	tk := createSpawnFixtureTicket(t, rail, db, "Unavailable attached")
	recordSortOrderAttachment(t, rail, db, tk, "ses_attached_unavail")
	seedPagingAgentChat(t, db, "ses_attached_unavail", base)
	seedPagingAgentChat(t, db, "ses_detached_unavail", base.Add(time.Minute))
	oc.set(func(f *fakeOpenCode) {
		f.sessionsStatus = http.StatusInternalServerError
	})

	res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged with OpenCode unavailable: %v", err)
	}
	got := make([]string, 0, len(res.Chats))
	for _, chat := range res.Chats {
		got = append(got, chat.SessionId)
	}
	want := []string{"ses_detached_unavail", "ses_attached_unavail"}
	if res.Total != 2 || !slices.Equal(got, want) {
		t.Fatalf("total %d sessions = %v, want total 2 %v", res.Total, got, want)
	}
}
