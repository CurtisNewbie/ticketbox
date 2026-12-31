// Seam: web HTTP handlers — GET /ticket/agent-chats paging, normalization and validation, and
// GET /ticket/agent-chats/entry single-entry lookup over the miso gin router with temporary SQLite.
package web

import (
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
)

type listAgentChatsPagedData struct {
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
	Total int64                   `json:"total"`
	Chats []ticket.AgentChatEntry `json:"chats"`
}

type getAgentChatEntryData struct {
	Chat ticket.AgentChatEntry `json:"chat"`
}

func seedPagedWebAgentChat(t *testing.T, sessionId string, at time.Time) {
	t.Helper()
	if err := testDB.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: sessionId,
		Agent:     "opencode",
		CreatedAt: atom.WrapTime(at),
	}).Error; err != nil {
		t.Fatalf("seed Agent Chat %s: %v", sessionId, err)
	}
}

func TestListAgentChatsEndpointPagesNormalizesValidatesAndReturnsEmptyArray(t *testing.T) {
	prepare(t)
	engine := newRouter()
	t.Setenv("HOME", t.TempDir())
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})

	empty := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if empty.Error || empty.Data.Page != 1 || empty.Data.Size != 15 || empty.Data.Total != 0 || len(empty.Data.Chats) != 0 {
		t.Fatalf("empty list = %+v, want page 1 size 15 total 0 empty chats", empty)
	}

	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	for i, sessionId := range []string{"ses_page_1", "ses_page_2", "ses_page_3"} {
		seedPagedWebAgentChat(t, sessionId, base.Add(time.Duration(i)*time.Minute))
	}

	firstRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=2", "")
	first := decodeResp[listAgentChatsPagedData](t, firstRaw)
	if first.Error || first.Data.Page != 1 || first.Data.Size != 2 || first.Data.Total != 3 || len(first.Data.Chats) != 2 {
		t.Fatalf("page 1 = %+v, want page 1 size 2 total 3 with 2 chats", first)
	}
	if first.Data.Chats[0].SessionId != "ses_page_3" || first.Data.Chats[1].SessionId != "ses_page_2" {
		t.Fatalf("page 1 sessions = %+v, want newest detached first", first.Data.Chats)
	}
	second := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=2&size=2", ""))
	if second.Error || second.Data.Page != 2 || second.Data.Size != 2 || second.Data.Total != 3 || len(second.Data.Chats) != 1 ||
		second.Data.Chats[0].SessionId != "ses_page_1" {
		t.Fatalf("page 2 = %+v, want one remaining chat ses_page_1", second)
	}

	normalized := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=0&size=0", ""))
	if normalized.Error || normalized.Data.Page != 1 || normalized.Data.Size != 15 || normalized.Data.Total != 3 || len(normalized.Data.Chats) != 3 {
		t.Fatalf("normalized = %+v, want page 1 size 15 total 3", normalized)
	}
	maxSize := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=200", ""))
	if maxSize.Error || maxSize.Data.Size != 200 {
		t.Fatalf("max size = %+v, want size 200 accepted", maxSize)
	}

	outOfRangeRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=4&size=2", "")
	if !strings.Contains(outOfRangeRaw.Body.String(), `"chats":[]`) {
		t.Fatalf("out-of-range body = %s, want empty chats array", outOfRangeRaw.Body.String())
	}
	outOfRange := decodeResp[listAgentChatsPagedData](t, outOfRangeRaw)
	if outOfRange.Error || outOfRange.Data.Page != 4 || outOfRange.Data.Size != 2 || outOfRange.Data.Total != 3 || outOfRange.Data.Chats == nil || len(outOfRange.Data.Chats) != 0 {
		t.Fatalf("out-of-range = %+v, want page 4 size 2 total 3 empty non-nil chats", outOfRange)
	}

	cases := []struct {
		query   string
		message string
	}{
		{"?page=-1", "Page must not be negative"},
		{"?size=-1", "Size must not be negative"},
		{"?size=201", "Size must be at most 200"},
	}
	for _, c := range cases {
		resp := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats"+c.query, ""))
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed || resp.Msg != c.message {
			t.Fatalf("query %s response = %+v, want %s %q", c.query, resp, ticket.ErrCodeValidationFailed, c.message)
		}
	}
}

func TestListAgentChatsEndpointFiltersByHomeBeforePagingAndPreservesValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	t.Setenv("HOME", t.TempDir())
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})

	portalHome := ensureWebHomeOption(t, "portal")
	ticketboxExtraHome := ensureWebHomeOption(t, "ticketbox-extra")
	tkHome := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	tkMultiHome := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	tkPortal := createSpawnTicket(t, engine, portalHome, ticket.StatusReady)
	tkPartial := createSpawnTicket(t, engine, ticketboxExtraHome, ticket.StatusReady)
	record := func(sessionId string, ticketIds ...string) {
		t.Helper()
		if err := ticket.RecordAgentAttachments(miso.EmptyRail(), testDB, ticket.RecordAgentAttachmentsParam{
			TicketIds:      ticketIds,
			Agent:          "opencode",
			SessionId:      sessionId,
			TmuxSession:    "dev",
			TmuxWindowId:   "@" + sessionId,
			TmuxWindowName: "win-" + sessionId,
		}); err != nil {
			t.Fatalf("record attachment %s: %v", sessionId, err)
		}
	}
	record("ses_home", tkHome.RecordId)
	record("ses_multi", tkPortal.RecordId, tkMultiHome.RecordId)
	record("ses_partial", tkPartial.RecordId)

	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	seedPagedWebAgentChat(t, "ses_home", base)
	seedPagedWebAgentChat(t, "ses_multi", base.Add(time.Minute))
	seedPagedWebAgentChat(t, "ses_partial", base.Add(2*time.Minute))
	seedPagedWebAgentChat(t, "ses_detached", base.Add(3*time.Minute))

	first := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=1&home=%20TicketBox%20", ""))
	if first.Error || first.Data.Page != 1 || first.Data.Size != 1 || first.Data.Total != 2 || len(first.Data.Chats) != 1 ||
		first.Data.Chats[0].SessionId != "ses_multi" {
		t.Fatalf("filtered page 1 = %+v, want total 2 with ses_multi", first)
	}
	second := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=2&size=1&home=TicketBox", ""))
	if second.Error || second.Data.Page != 2 || second.Data.Size != 1 || second.Data.Total != 2 || len(second.Data.Chats) != 1 ||
		second.Data.Chats[0].SessionId != "ses_home" {
		t.Fatalf("filtered page 2 = %+v, want total 2 with ses_home", second)
	}

	portal := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?home=portal", ""))
	if portal.Error || portal.Data.Total != 1 || len(portal.Data.Chats) != 1 || portal.Data.Chats[0].SessionId != "ses_multi" {
		t.Fatalf("portal filter = %+v, want only ses_multi matched once", portal)
	}

	blank := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?home=%20%20", ""))
	if blank.Error || blank.Data.Total != 4 || len(blank.Data.Chats) != 4 {
		t.Fatalf("blank home = %+v, want unfiltered total 4", blank)
	}

	missingRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats?home=missing", "")
	if !strings.Contains(missingRaw.Body.String(), `"chats":[]`) {
		t.Fatalf("missing home body = %s, want empty chats array", missingRaw.Body.String())
	}
	missing := decodeResp[listAgentChatsPagedData](t, missingRaw)
	if missing.Error || missing.Data.Total != 0 || missing.Data.Chats == nil || len(missing.Data.Chats) != 0 {
		t.Fatalf("missing home = %+v, want total 0 empty non-nil chats", missing)
	}

	invalid := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?home=ticketbox&size=-1", ""))
	if !invalid.Error || invalid.ErrorCode != ticket.ErrCodeValidationFailed || invalid.Msg != "Size must not be negative" {
		t.Fatalf("invalid paging with home = %+v, want size validation error", invalid)
	}
}

func TestListAgentChatsEndpointFiltersAttachedAfterHomeBeforePagingAndRejectsInvalidValues(t *testing.T) {
	prepare(t)
	engine := newRouter()
	t.Setenv("HOME", t.TempDir())
	launcher := newFakeLauncher()
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})

	portalHome := ensureWebHomeOption(t, "portal")
	tkHome := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	tkHomeStopped := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	tkPortal := createSpawnTicket(t, engine, portalHome, ticket.StatusReady)
	record := func(sessionId string, ticketIds ...string) {
		t.Helper()
		if err := ticket.RecordAgentAttachments(miso.EmptyRail(), testDB, ticket.RecordAgentAttachmentsParam{
			TicketIds:      ticketIds,
			Agent:          "opencode",
			SessionId:      sessionId,
			TmuxSession:    "dev",
			TmuxWindowId:   "@" + sessionId,
			TmuxWindowName: "win-" + sessionId,
		}); err != nil {
			t.Fatalf("record attachment %s: %v", sessionId, err)
		}
	}
	record("ses_live_home", tkHome.RecordId)
	record("ses_live_portal", tkPortal.RecordId)
	record("ses_stopped_home", tkHomeStopped.RecordId)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	seedPagedWebAgentChat(t, "ses_stopped_home", base)
	seedPagedWebAgentChat(t, "ses_live_home", base.Add(2*time.Minute))
	seedPagedWebAgentChat(t, "ses_live_portal", base.Add(3*time.Minute))
	seedPagedWebAgentChat(t, "ses_detached", base.Add(4*time.Minute))
	launcher.agentWindows = []spawn.AgentWindow{
		{Session: "dev", WindowId: "@ses_live_home", WindowName: "win-ses_live_home"},
		{Session: "dev", WindowId: "@ses_live_portal", WindowName: "win-ses_live_portal"},
	}
	if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	attached := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=10&attached=true", ""))
	if attached.Error || attached.Data.Total != 2 || len(attached.Data.Chats) != 2 ||
		attached.Data.Chats[0].SessionId != "ses_live_portal" || attached.Data.Chats[1].SessionId != "ses_live_home" {
		t.Fatalf("attached = %+v, want newest live ticket-linked chats", attached)
	}
	paged := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=2&size=1&attached=true", ""))
	if paged.Error || paged.Data.Total != 2 || len(paged.Data.Chats) != 1 || paged.Data.Chats[0].SessionId != "ses_live_home" {
		t.Fatalf("attached page 2 = %+v, want total 2 with ses_live_home", paged)
	}
	detached := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=10&attached=false", ""))
	if detached.Error || detached.Data.Total != 2 || len(detached.Data.Chats) != 2 ||
		detached.Data.Chats[0].SessionId != "ses_detached" || detached.Data.Chats[1].SessionId != "ses_stopped_home" {
		t.Fatalf("detached = %+v, want stopped ticket chat and plain detached chat", detached)
	}
	combined := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?home=ticketbox&attached=true", ""))
	if combined.Error || combined.Data.Total != 1 || len(combined.Data.Chats) != 1 || combined.Data.Chats[0].SessionId != "ses_live_home" {
		t.Fatalf("home ticketbox attached = %+v, want ses_live_home", combined)
	}
	combinedDetached := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?home=ticketbox&attached=false", ""))
	if combinedDetached.Error || combinedDetached.Data.Total != 1 || len(combinedDetached.Data.Chats) != 1 ||
		combinedDetached.Data.Chats[0].SessionId != "ses_stopped_home" {
		t.Fatalf("home ticketbox detached = %+v, want ses_stopped_home", combinedDetached)
	}

	for _, raw := range []string{"yes", "1", "TRUE", "%20true%20x", "%20true%20", "%20"} {
		resp := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?attached="+raw, ""))
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed || resp.Msg != "Attached must be true or false" {
			t.Fatalf("attached %q response = %+v, want %s %q", raw, resp, ticket.ErrCodeValidationFailed, "Attached must be true or false")
		}
	}
}

func TestListAgentChatsEndpointOrdersByStatusThenCreatedAtWithoutAttachedFirst(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	attach := func(sessionId string, running bool, createdAt time.Time) {
		t.Helper()
		tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
		if err := ticket.RecordAgentAttachments(miso.EmptyRail(), testDB, ticket.RecordAgentAttachmentsParam{
			TicketIds:      []string{tk.RecordId},
			Agent:          "opencode",
			SessionId:      sessionId,
			TmuxSession:    "dev",
			TmuxWindowId:   "@" + sessionId,
			TmuxWindowName: "win-" + sessionId,
		}); err != nil {
			t.Fatalf("record attachment %s: %v", sessionId, err)
		}
		if running {
			launcher.agentWindows = append(launcher.agentWindows, spawn.AgentWindow{
				Session: "dev", WindowId: "@" + sessionId, WindowName: "win-" + sessionId,
			})
		}
		seedPagedWebAgentChat(t, sessionId, createdAt)
	}
	attach("ses_wait_page", true, base)
	attach("ses_work_page", true, base.Add(time.Minute))
	attach("ses_idle_old", true, base.Add(2*time.Minute))
	attach("ses_idle_new", true, base.Add(3*time.Minute))
	attach("ses_err_page", true, base.Add(4*time.Minute))
	attach("ses_unknown_page", true, base.Add(5*time.Minute))
	attach("ses_stopped_page", false, base.Add(20*time.Minute))
	seedPagedWebAgentChat(t, "ses_detached_page", base.Add(6*time.Minute))

	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_wait_page", Directory: "/dir-wait", Updated: base.Add(time.Minute).UnixMilli()},
			{ID: "ses_work_page", Directory: "/dir-work", Updated: base.Add(2 * time.Minute).UnixMilli()},
			{ID: "ses_idle_new", Directory: "/dir-idle", Updated: base.Add(50 * time.Minute).UnixMilli()},
			{ID: "ses_idle_old", Directory: "/dir-idle", Updated: base.Add(40 * time.Minute).UnixMilli()},
			{ID: "ses_err_page", Outcome: "failed", Directory: "/dir-err", Updated: base.Add(45 * time.Minute).UnixMilli()},
			{ID: "ses_stopped_page", Directory: "/dir-stopped", Updated: base.Add(7 * time.Minute).UnixMilli()},
			{ID: "ses_detached_page", Directory: "/dir-detached", Updated: base.Add(10 * time.Minute).UnixMilli()},
		}
		f.active = []string{"ses_work_page"}
		f.formItems["/dir-wait"] = []string{"ses_wait_page"}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	want := []string{
		"ses_wait_page", "ses_work_page", "ses_err_page", "ses_idle_new",
		"ses_idle_old", "ses_unknown_page", "ses_stopped_page", "ses_detached_page",
	}
	pages := []struct {
		page    int
		size    int
		wantIds []string
	}{
		{1, 3, want[:3]},
		{2, 3, want[3:6]},
		{3, 3, want[6:]},
	}
	for _, c := range pages {
		resp := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet,
			fmt.Sprintf("/ticket/agent-chats?page=%d&size=%d", c.page, c.size), ""))
		if resp.Error || resp.Data.Page != c.page || resp.Data.Size != c.size || resp.Data.Total != int64(len(want)) {
			t.Fatalf("page %d = %+v, want page %d size %d total %d", c.page, resp, c.page, c.size, len(want))
		}
		got := make([]string, 0, len(resp.Data.Chats))
		for _, chat := range resp.Data.Chats {
			got = append(got, chat.SessionId)
		}
		if !slices.Equal(got, c.wantIds) {
			t.Fatalf("page %d sessions = %v, want %v", c.page, got, c.wantIds)
		}
	}

	first := decodeResp[listAgentChatsPagedData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=3", ""))
	if first.Data.Chats[0].SessionStatus != spawn.SessionStatusWaiting || first.Data.Chats[0].SessionStatusLabel != "Waiting" {
		t.Fatalf("first chat status = %q/%q, want waiting/Waiting", first.Data.Chats[0].SessionStatus, first.Data.Chats[0].SessionStatusLabel)
	}
}

func TestListAgentChatsEndpointHugePageReturnsEmptyWithoutOverflowPanic(t *testing.T) {
	prepare(t)
	engine := newRouter()
	t.Setenv("HOME", t.TempDir())
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})

	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	seedPagedWebAgentChat(t, "ses_huge_1", base)
	seedPagedWebAgentChat(t, "ses_huge_2", base.Add(time.Minute))

	for _, page := range []int{4611686018427387904, math.MaxInt} {
		raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats?page="+strconv.Itoa(page)+"&size=10", "")
		if !strings.Contains(raw.Body.String(), `"chats":[]`) {
			t.Fatalf("page %d body = %s, want empty chats array", page, raw.Body.String())
		}
		resp := decodeResp[listAgentChatsPagedData](t, raw)
		if resp.Error || resp.Data.Page != page || resp.Data.Size != 10 || resp.Data.Total != 2 ||
			resp.Data.Chats == nil || len(resp.Data.Chats) != 0 {
			t.Fatalf("page %d = %+v, want page %d size 10 total 2 empty non-nil chats", page, resp, page)
		}
	}
}

func TestGetAgentChatEntryEndpointReturnsEnrichedEntryValidatesAndNotFound(t *testing.T) {
	prepare(t)
	engine := newRouter()
	t.Setenv("HOME", t.TempDir())
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})

	home := ensureWebHomeOption(t, "ticketbox")
	created := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create",
		fmt.Sprintf(`{"title":"Entry Ticket","home":%q,"description":"d","status":"ready"}`, home)))
	if created.Error {
		t.Fatalf("create ticket: %+v", created)
	}
	if err := ticket.RecordAgentAttachments(miso.EmptyRail(), testDB, ticket.RecordAgentAttachmentsParam{
		TicketIds:      []string{created.Data.RecordId},
		Agent:          "opencode",
		SessionId:      "ses_entry_lazy",
		TmuxSession:    "dev",
		TmuxWindowId:   "@entry",
		TmuxWindowName: "entry-window",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	seedPagedWebAgentChat(t, "ses_entry_detached", time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC))

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_entry_lazy", "")
	resp := decodeResp[getAgentChatEntryData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v", resp)
	}
	chat := resp.Data.Chat
	if chat.SessionId != "ses_entry_lazy" || len(chat.AttachedTicketIds) != 1 || chat.AttachedTicketIds[0] != created.Data.RecordId {
		t.Fatalf("entry = %+v, want attached ticket id", chat)
	}
	if len(chat.AttachedTickets) != 1 || chat.AttachedTickets[0] != (ticket.AgentChatAttachedTicket{
		Id: created.Data.RecordId, Title: "Entry Ticket", Home: "ticketbox", Status: ticket.StatusReady,
	}) {
		t.Fatalf("attachedTickets = %+v, want ticket details", chat.AttachedTickets)
	}

	detached := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_entry_detached", ""))
	if detached.Error || detached.Data.Chat.SessionId != "ses_entry_detached" || detached.Data.Chat.AttachedTickets == nil ||
		len(detached.Data.Chat.AttachedTickets) != 0 {
		t.Fatalf("detached entry = %+v, want detached chat with empty attachedTickets", detached)
	}

	for _, path := range []string{
		"/ticket/agent-chats/entry",
		"/ticket/agent-chats/entry?sessionId=%20%20",
	} {
		blank := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, path, ""))
		if !blank.Error || blank.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("%s response = %+v, want %s", path, blank, ticket.ErrCodeValidationFailed)
		}
	}
	missing := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet,
		fmt.Sprintf("/ticket/agent-chats/entry?sessionId=%s", "ses_entry_missing"), ""))
	if !missing.Error || missing.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("missing entry = %+v, want %s", missing, ticket.ErrCodeAgentChatNotFound)
	}
}
