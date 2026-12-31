// Seam: Spawn domain service — paged Agent Chat listing ordering, total, slicing, out-of-range
// pages, lazy observation and single-entry lookup against temporary SQLite with fake tmux and
// OpenCode fakes.
package spawn

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func createPagingHomeTicket(t *testing.T, rail miso.Rail, db *gorm.DB, title, home string) ticket.Entry {
	t.Helper()
	created, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: title, Home: home, Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create ticket %s/%s: %v", title, home, err)
	}
	return created
}

func TestListAgentChatsPagedFiltersByAttachedTicketHomeBeforePaging(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	tkCase := createPagingHomeTicket(t, rail, db, "Case", "TicketBox")
	tkPortal := createPagingHomeTicket(t, rail, db, "Portal", "portal")
	tkPortalOnly := createPagingHomeTicket(t, rail, db, "Portal Only", "portal")
	tkTicketbox := createPagingHomeTicket(t, rail, db, "Ticketbox", "ticketbox")
	tkPartial := createPagingHomeTicket(t, rail, db, "Partial", "ticketbox-extra")
	tkOther := createPagingHomeTicket(t, rail, db, "Other", "other")

	record := func(sessionId string, ticketIds ...string) {
		t.Helper()
		if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
			TicketIds:      ticketIds,
			Agent:          AgentOpencode,
			SessionId:      sessionId,
			TmuxSession:    "dev",
			TmuxWindowId:   "@" + sessionId,
			TmuxWindowName: "win-" + sessionId,
		}); err != nil {
			t.Fatalf("record attachment %s: %v", sessionId, err)
		}
	}
	record("ses_multi", tkCase.RecordId, tkPortal.RecordId)
	record("ses_case", tkTicketbox.RecordId)
	record("ses_portal", tkPortalOnly.RecordId)
	record("ses_partial", tkPartial.RecordId)
	record("ses_other", tkOther.RecordId)

	sessions := []string{"ses_multi", "ses_case", "ses_portal", "ses_partial", "ses_other", "ses_detached"}
	for i, sessionId := range sessions {
		seedPagingAgentChat(t, db, sessionId, base.Add(time.Duration(i)*time.Minute))
	}

	collect := func(home string, size int) ([]string, int64) {
		t.Helper()
		got := make([]string, 0)
		var total int64
		for page := 1; page <= len(sessions)+1; page++ {
			res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: page, Size: size, Home: home})
			if err != nil {
				t.Fatalf("home %q page %d: %v", home, page, err)
			}
			if res.Chats == nil {
				t.Fatalf("home %q page %d chats is nil, want non-nil slice", home, page)
			}
			if page == 1 {
				total = res.Total
			} else if res.Total != total {
				t.Fatalf("home %q page %d total = %d, want %d", home, page, res.Total, total)
			}
			for _, chat := range res.Chats {
				got = append(got, chat.SessionId)
			}
			if len(res.Chats) < size {
				if page*size-size >= int(total) {
					break
				}
			}
		}
		return got, total
	}

	got, total := collect("  TICKETBOX  ", 1)
	slices.Sort(got)
	if total != 2 || !slices.Equal(got, []string{"ses_case", "ses_multi"}) {
		t.Fatalf("TicketBox filter = total %d sessions %v, want total 2 [ses_case ses_multi]", total, got)
	}

	got, total = collect("PORTAL", 10)
	slices.Sort(got)
	if total != 2 || !slices.Equal(got, []string{"ses_multi", "ses_portal"}) {
		t.Fatalf("PORTAL filter = total %d sessions %v, want total 2 [ses_multi ses_portal]", total, got)
	}

	for _, home := range []string{"", "   "} {
		res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 20, Home: home})
		if err != nil {
			t.Fatalf("blank home %q: %v", home, err)
		}
		if res.Total != 6 || len(res.Chats) != 6 {
			t.Fatalf("blank home %q = total %d chats %d, want unfiltered total 6", home, res.Total, len(res.Chats))
		}
	}

	matched, total := collect("ticket", 10)
	if total != 0 || len(matched) != 0 {
		t.Fatalf("partial home filter = total %d sessions %v, want total 0 empty", total, matched)
	}
	empty, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10, Home: "missing"})
	if err != nil {
		t.Fatalf("missing home: %v", err)
	}
	if empty.Total != 0 || empty.Chats == nil || len(empty.Chats) != 0 {
		t.Fatalf("missing home = total %d chats %v, want total 0 empty non-nil chats", empty.Total, empty.Chats)
	}
}

func seedPagingAgentChat(t *testing.T, db *gorm.DB, sessionId string, at time.Time) {
	t.Helper()
	if err := db.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: sessionId,
		Agent:     AgentOpencode,
		CreatedAt: atom.WrapTime(at),
	}).Error; err != nil {
		t.Fatalf("seed Agent Chat %s: %v", sessionId, err)
	}
}

func TestListAgentChatsPagedOrdersByStatusThenCreatedAtAndSessionIdAndSlicesPages(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	attached := []struct {
		sessionId string
		created   time.Time
		running   bool
	}{
		{"ses_wait", base.Add(1 * time.Minute), true},
		{"ses_work", base.Add(2 * time.Minute), true},
		{"ses_idle_new", base.Add(3 * time.Minute), true},
		{"ses_idle_old", base.Add(4 * time.Minute), true},
		{"ses_err", base.Add(5 * time.Minute), true},
		{"ses_unknown", base.Add(6 * time.Minute), true},
		{"ses_stopped", base.Add(7 * time.Minute), false},
	}
	for i, item := range attached {
		tk := createSpawnFixtureTicket(t, rail, db, "Ticket "+item.sessionId)
		windowId := fmt.Sprintf("@%d", i+1)
		if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
			TicketIds:      []string{tk.RecordId},
			Agent:          AgentOpencode,
			SessionId:      item.sessionId,
			TmuxSession:    "dev",
			TmuxWindowId:   windowId,
			TmuxWindowName: "win-" + item.sessionId,
		}); err != nil {
			t.Fatalf("record attachment %s: %v", item.sessionId, err)
		}
		if item.running {
			launcher.agentWindows = append(launcher.agentWindows, AgentWindow{
				Session: "dev", WindowId: windowId, WindowName: "win-" + item.sessionId,
			})
		}
		seedPagingAgentChat(t, db, item.sessionId, item.created)
	}
	detached := []struct {
		sessionId string
		created   time.Time
	}{
		{"ses_detached_b", base.Add(2 * time.Minute)},
		{"ses_detached_a", base.Add(2 * time.Minute)},
		{"ses_detached_new", base.Add(3 * time.Minute)},
		{"ses_detached_zero", base.Add(2 * time.Minute)},
	}
	for _, item := range detached {
		seedPagingAgentChat(t, db, item.sessionId, item.created)
	}

	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_wait", Directory: "/dir", Updated: base.Add(1 * time.Minute).UnixMilli()},
			{ID: "ses_work", Directory: "/dir", Updated: base.Add(2 * time.Minute).UnixMilli()},
			{ID: "ses_idle_new", Directory: "/dir", Updated: base.Add(50 * time.Minute).UnixMilli()},
			{ID: "ses_idle_old", Directory: "/dir", Updated: base.Add(40 * time.Minute).UnixMilli()},
			{ID: "ses_err", Outcome: "failed", Directory: "/dir", Updated: base.Add(45 * time.Minute).UnixMilli()},
			{ID: "ses_stopped", Directory: "/dir", Updated: base.Add(20 * time.Minute).UnixMilli()},
			{ID: "ses_detached_b", Directory: "/dir", Updated: base.Add(25 * time.Minute).UnixMilli()},
			{ID: "ses_detached_a", Directory: "/dir", Updated: base.Add(25 * time.Minute).UnixMilli()},
			{ID: "ses_detached_zero", Directory: "/dir"},
		}
		f.active = []string{"ses_work"}
		f.formItems["/dir"] = []string{"ses_wait"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	want := []string{
		"ses_wait", "ses_work", "ses_err", "ses_idle_old", "ses_idle_new",
		"ses_unknown", "ses_stopped", "ses_detached_new", "ses_detached_a", "ses_detached_b",
		"ses_detached_zero",
	}
	pages := []struct {
		page    int
		size    int
		wantIds []string
	}{
		{1, 4, want[:4]},
		{2, 4, want[4:8]},
		{3, 4, want[8:]},
		{4, 4, []string{}},
	}
	for _, c := range pages {
		res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: c.page, Size: c.size})
		if err != nil {
			t.Fatalf("page %d: %v", c.page, err)
		}
		if res.Page != c.page || res.Size != c.size || res.Total != int64(len(want)) {
			t.Fatalf("page %d result = page %d size %d total %d, want page %d size %d total %d",
				c.page, res.Page, res.Size, res.Total, c.page, c.size, len(want))
		}
		if res.Chats == nil {
			t.Fatalf("page %d chats is nil, want non-nil slice", c.page)
		}
		got := make([]string, 0, len(res.Chats))
		for _, chat := range res.Chats {
			got = append(got, chat.SessionId)
		}
		if !slices.Equal(got, c.wantIds) {
			t.Fatalf("page %d sessions = %v, want %v", c.page, got, c.wantIds)
		}
	}

	first, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if first.Chats[0].SessionStatus != SessionStatusWaiting || first.Chats[0].SessionStatusLabel != "Waiting" {
		t.Fatalf("first entry status = %q/%q, want waiting/Waiting", first.Chats[0].SessionStatus, first.Chats[0].SessionStatusLabel)
	}
	unknown := findAgentChatEntry(first.Chats, "ses_unknown")
	if unknown == nil || !unknown.Running || unknown.SessionStatus != "" || len(unknown.AttachedTicketIds) == 0 {
		t.Fatalf("ses_unknown entry = %+v, want attached running with empty status", unknown)
	}
}

func TestListAgentChatsPagedNormalizesDefaultPagingAndRejectsInvalidPageSize(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)

	res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{})
	if err != nil {
		t.Fatalf("default list: %v", err)
	}
	if res.Page != 1 || res.Size != 15 || res.Total != 0 || res.Chats == nil || len(res.Chats) != 0 {
		t.Fatalf("defaults = page %d size %d total %d chats %v, want page 1 size 15 total 0 empty non-nil chats",
			res.Page, res.Size, res.Total, res.Chats)
	}

	maxSize, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 200})
	if err != nil {
		t.Fatalf("max size list: %v", err)
	}
	if maxSize.Page != 1 || maxSize.Size != 200 {
		t.Fatalf("max size = page %d size %d, want page 1 size 200", maxSize.Page, maxSize.Size)
	}

	cases := []struct {
		name  string
		param AgentChatListParam
		msg   string
	}{
		{"negative page", AgentChatListParam{Page: -1}, "Page must not be negative"},
		{"negative size", AgentChatListParam{Size: -1}, "Size must not be negative"},
		{"size over max", AgentChatListParam{Page: 1, Size: 201}, "Size must be at most 200"},
	}
	for _, c := range cases {
		_, err := ListAgentChatsPaged(rail, db, checker, c.param)
		if spawnErrorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("%s err = %v (code %q), want %q", c.name, err, spawnErrorCode(err), ErrCodeValidationFailed)
		}
		if msg := spawnErrorMessage(t, err); msg != c.msg {
			t.Fatalf("%s message = %q, want %q", c.name, msg, c.msg)
		}
	}
}

func TestListAgentChatsPagedHugePageReturnsEmptyWithoutOffsetOverflow(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	seedPagingAgentChat(t, db, "ses_huge_a", base)
	seedPagingAgentChat(t, db, "ses_huge_b", base.Add(time.Minute))

	for _, page := range []int{4611686018427387904, math.MaxInt} {
		res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: page, Size: 10})
		if err != nil {
			t.Fatalf("page %d: %v", page, err)
		}
		if res.Page != page || res.Size != 10 || res.Total != 2 {
			t.Fatalf("page %d result = page %d size %d total %d, want page %d size 10 total 2",
				page, res.Page, res.Size, res.Total, page)
		}
		if res.Chats == nil || len(res.Chats) != 0 {
			t.Fatalf("page %d chats = %#v, want empty non-nil chats", page, res.Chats)
		}
	}
}

func TestListAgentChatsPagedObservesAttachedSessionsBeforeTotalAndSlice(t *testing.T) {
	rail, db, launcher, checker, _ := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Lazy paged")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{tk.RecordId},
		Agent:          AgentOpencode,
		SessionId:      "ses_lazy_page",
		TmuxSession:    "dev",
		TmuxWindowId:   "@1",
		TmuxWindowName: "win-lazy-page",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	launcher.agentWindows = append(launcher.agentWindows, AgentWindow{
		Session: "dev", WindowId: "@1", WindowName: "win-lazy-page",
	})
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	seedPagingAgentChat(t, db, "ses_detached_page", time.Date(2026, 12, 19, 11, 0, 0, 0, time.UTC))

	res, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 1})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	if res.Total != 2 {
		t.Fatalf("total = %d, want 2 after lazy observation", res.Total)
	}
	if len(res.Chats) != 1 || res.Chats[0].SessionId != "ses_lazy_page" {
		t.Fatalf("page 1 chats = %+v, want lazily observed attached ses_lazy_page", res.Chats)
	}
	second, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 2, Size: 1})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged second page: %v", err)
	}
	if len(second.Chats) != 1 || second.Chats[0].SessionId != "ses_detached_page" {
		t.Fatalf("page 2 chats = %+v, want ses_detached_page", second.Chats)
	}
}

func TestGetAgentChatEntryObservesAndEnrichesEntryAndReportsNotFound(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Entry ticket")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{tk.RecordId},
		Agent:          AgentOpencode,
		SessionId:      "ses_entry_lazy",
		TmuxSession:    "dev",
		TmuxWindowId:   "@9",
		TmuxWindowName: "win-entry",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	launcher.agentWindows = append(launcher.agentWindows, AgentWindow{
		Session: "dev", WindowId: "@9", WindowName: "win-entry",
	})
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_entry_lazy", Title: "  Entry Title  ", Directory: "/entry-dir"}}
		f.formItems["/entry-dir"] = []string{"ses_entry_lazy"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	seedPagingAgentChat(t, db, "ses_entry_detached", time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))

	entry, err := GetAgentChatEntry(rail, db, checker, " ses_entry_lazy ")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.SessionId != "ses_entry_lazy" || entry.SessionName != "Entry Title" {
		t.Fatalf("entry = %+v, want session ses_entry_lazy named Entry Title", entry)
	}
	if !entry.Running || entry.SessionStatus != SessionStatusWaiting || entry.SessionStatusLabel != "Waiting" {
		t.Fatalf("entry status = running %v %q/%q, want waiting", entry.Running, entry.SessionStatus, entry.SessionStatusLabel)
	}
	if !slices.Equal(entry.AttachedTicketIds, []string{tk.RecordId}) || len(entry.AttachedTickets) != 1 ||
		entry.AttachedTickets[0] != (ticket.AgentChatAttachedTicket{Id: tk.RecordId, Title: "Entry ticket", Home: "ticketbox", Status: ticket.StatusReady}) {
		t.Fatalf("entry tickets = %v %+v, want attached ticket details", entry.AttachedTicketIds, entry.AttachedTickets)
	}

	detached, err := GetAgentChatEntry(rail, db, checker, "ses_entry_detached")
	if err != nil {
		t.Fatalf("GetAgentChatEntry detached: %v", err)
	}
	if detached.SessionId != "ses_entry_detached" || detached.AttachedTickets == nil || len(detached.AttachedTickets) != 0 {
		t.Fatalf("detached entry = %+v, want empty non-nil attachedTickets", detached)
	}

	if _, err := GetAgentChatEntry(rail, db, checker, "ses_missing"); spawnErrorCode(err) != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("missing entry err = %v (code %q), want %q", err, spawnErrorCode(err), ticket.ErrCodeAgentChatNotFound)
	}
	if _, err := GetAgentChatEntry(rail, db, checker, "  "); spawnErrorCode(err) != ErrCodeValidationFailed {
		t.Fatalf("blank entry err = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeValidationFailed)
	}
}
