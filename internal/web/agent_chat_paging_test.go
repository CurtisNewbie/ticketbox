// Seam: web HTTP handlers — GET /ticket/agent-chats paging, normalization and validation, and
// GET /ticket/agent-chats/entry single-entry lookup over the miso gin router with temporary SQLite.
package web

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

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

	created := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create",
		`{"title":"Entry Ticket","home":"ticketbox","description":"d","status":"ready"}`))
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
		Id: created.Data.RecordId, Title: "Entry Ticket", Home: "ticketbox",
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
