// Seam: Spawn domain service — paged Agent Chat listing Attached/Detached filter applied after
// the Home filter and before sorting and paging against temporary SQLite.
package spawn

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestListAgentChatsPagedFiltersLiveAttachedAndDetachedBeforePaging(t *testing.T) {
	rail, db, launcher, checker, _ := newSessionStatusFixture(t)
	base := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	tkLive := createPagingHomeTicket(t, rail, db, "Ticket Live", "ticketbox")
	tkStopped := createPagingHomeTicket(t, rail, db, "Ticket Stopped", "ticketbox")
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
	record("ses_ticket_live", tkLive.RecordId)
	record("ses_ticket_stopped", tkStopped.RecordId)
	seedPagingAgentChat(t, db, "ses_ticket_live", base.Add(time.Minute))
	seedPagingAgentChat(t, db, "ses_ticket_stopped", base.Add(2*time.Minute))
	seedPagingAgentChat(t, db, "ses_home", base.Add(3*time.Minute))
	seedPagingAgentChat(t, db, "ses_detached", base.Add(4*time.Minute))
	if err := ticket.SetHomeAgentChatTarget(rail, db, ticket.SetHomeAgentChatTargetParam{
		SessionId:      "ses_home",
		Home:           "ticketbox",
		TmuxSession:    "dev",
		TmuxWindowId:   "@home",
		TmuxWindowName: "home",
	}); err != nil {
		t.Fatalf("set home target: %v", err)
	}
	launcher.agentWindows = []AgentWindow{
		{Session: "dev", WindowId: "@ses_ticket_live", WindowName: "win-ses_ticket_live"},
		{Session: "dev", WindowId: "@home", WindowName: "home"},
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	collect := func(param AgentChatListParam) ([]string, int64) {
		t.Helper()
		got := make([]string, 0)
		var total int64
		for page := 1; page <= 5; page++ {
			param.Page = page
			res, err := ListAgentChatsPaged(rail, db, checker, param)
			if err != nil {
				t.Fatalf("list %+v page %d: %v", param, page, err)
			}
			if res.Chats == nil {
				t.Fatalf("list %+v page %d chats is nil", param, page)
			}
			if page == 1 {
				total = res.Total
			} else if res.Total != total {
				t.Fatalf("list %+v page %d total = %d, want %d", param, page, res.Total, total)
			}
			for _, chat := range res.Chats {
				got = append(got, chat.SessionId)
			}
		}
		return got, total
	}

	all, allTotal := collect(AgentChatListParam{Size: 2})
	if allTotal != 4 || len(all) != 4 {
		t.Fatalf("all = %v total %d, want 4 chats", all, allTotal)
	}
	attached, attachedTotal := collect(AgentChatListParam{Size: 1, Attached: "true"})
	if attachedTotal != 2 || !slices.Equal(attached, []string{"ses_home", "ses_ticket_live"}) {
		t.Fatalf("attached = %v total %d, want live home and running ticket chats", attached, attachedTotal)
	}
	firstPage, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 1, Attached: "true"})
	if err != nil {
		t.Fatalf("attached page 1: %v", err)
	}
	if firstPage.Total != 2 || len(firstPage.Chats) != 1 || firstPage.Chats[0].SessionId != "ses_home" {
		t.Fatalf("attached page 1 = %+v, want ses_home", firstPage)
	}
	secondPage, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 2, Size: 1, Attached: "true"})
	if err != nil {
		t.Fatalf("attached page 2: %v", err)
	}
	if secondPage.Total != 2 || len(secondPage.Chats) != 1 || secondPage.Chats[0].SessionId != "ses_ticket_live" {
		t.Fatalf("attached page 2 = %+v, want ses_ticket_live", secondPage)
	}
	detached, detachedTotal := collect(AgentChatListParam{Size: 10, Attached: "false"})
	if detachedTotal != 2 || !slices.Equal(detached, []string{"ses_detached", "ses_ticket_stopped"}) {
		t.Fatalf("detached = %v total %d, want stopped ticket chat and plain detached chat", detached, detachedTotal)
	}
	if attachedTotal+detachedTotal != allTotal {
		t.Fatalf("attached %d + detached %d != all %d", attachedTotal, detachedTotal, allTotal)
	}

	homeAttached, homeAttachedTotal := collect(AgentChatListParam{Size: 10, Home: "TicketBox", Attached: "true"})
	if homeAttachedTotal != 2 || !slices.Equal(homeAttached, []string{"ses_home", "ses_ticket_live"}) {
		t.Fatalf("home attached = %v total %d, want live home and ticketbox-linked chats", homeAttached, homeAttachedTotal)
	}
	homeDetached, homeDetachedTotal := collect(AgentChatListParam{Size: 10, Home: "TicketBox", Attached: "false"})
	if homeDetachedTotal != 1 || !slices.Equal(homeDetached, []string{"ses_ticket_stopped"}) {
		t.Fatalf("home detached = %v total %d, want stopped ticketbox ticket chat", homeDetached, homeDetachedTotal)
	}

	for _, raw := range []string{"yes", "1", "TRUE", "null", " true ", " "} {
		_, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10, Attached: raw})
		if err == nil || !strings.Contains(err.Error(), "Attached must be true or false") {
			t.Fatalf("attached %q err = %v, want validation error", raw, err)
		}
		if spawnErrorCode(err) != ErrCodeValidationFailed {
			t.Fatalf("attached %q code = %q, want %s", raw, spawnErrorCode(err), ErrCodeValidationFailed)
		}
	}
}
