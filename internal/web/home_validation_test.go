// Seam: web HTTP handlers — /ticket/create and /ticket/update Home validation through the miso
// gin router.
package web

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/gin-gonic/gin"
)

func deleteWebHomeOption(t *testing.T, engine *gin.Engine, name string) {
	t.Helper()
	resp := postHomeOptionCreate(t, engine, name)
	if resp.Error {
		t.Fatalf("create home option %q: %+v", name, resp)
	}
	if resp := postHomeOptionDelete(t, engine, resp.Data.ID); resp.Error {
		t.Fatalf("delete home option %q: %+v", name, resp)
	}
}

func TestCreateTicketEndpointRejectsInvalidHome(t *testing.T) {
	prepare(t)
	engine := newRouter()
	ensureWebHomeOption(t, "CaseHome")
	deleteWebHomeOption(t, engine, "DeletedHome")

	cases := map[string]string{
		"unknown":   "GhostHome",
		"wrongcase": "casehome",
		"deleted":   "DeletedHome",
	}
	for name, home := range cases {
		t.Run(name, func(t *testing.T) {
			body := fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":"draft"}`, home)
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/create", body))
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
			}
			list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
			if list.Error || len(list.Data.Tickets) != 0 {
				t.Fatalf("tickets after rejected create = %+v, want none", list)
			}
		})
	}
}

func TestUpdateTicketEndpointRejectsInvalidChangedHomeAndKeepsStaleUnchanged(t *testing.T) {
	prepare(t)
	engine := newRouter()
	ensureWebHomeOption(t, "ticketbox")
	ensureWebHomeOption(t, "CaseHome")
	deleteWebHomeOption(t, engine, "DeletedHome")
	created := createTicket(t, engine, ticket.StatusDraft)

	cases := map[string]string{
		"unknown":   "GhostHome",
		"wrongcase": "casehome",
		"deleted":   "DeletedHome",
	}
	for name, home := range cases {
		t.Run(name, func(t *testing.T) {
			body := fmt.Sprintf(`{"id":%q,"title":"edited","home":%q,"description":"d"}`, created.RecordId, home)
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/update", body))
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
			}
			got := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodGet, "/ticket/get?id="+created.RecordId, ""))
			if got.Error || got.Data.Title != created.Title || got.Data.Home != created.Home {
				t.Fatalf("ticket after rejected update = %+v, want title and home unchanged", got)
			}
		})
	}

	setWebTicketHome(t, created.RecordId, "LegacyHome")
	stale := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/update",
		fmt.Sprintf(`{"id":%q,"title":"edited","home":"LegacyHome","description":"d"}`, created.RecordId)))
	if stale.Error || stale.Data.Home != "LegacyHome" || stale.Data.Title != "edited" {
		t.Fatalf("unchanged stale home update = %+v, want edited title and stale home", stale)
	}

	changed := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/update",
		fmt.Sprintf(`{"id":%q,"title":"edited","home":"ticketbox","description":"d"}`, created.RecordId)))
	if changed.Error || changed.Data.Home != "ticketbox" {
		t.Fatalf("changed to active home update = %+v, want ticketbox", changed)
	}
}

func TestUpdateTicketEndpointKeepsReadOnlyFailureBeforeHomeValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	ensureWebHomeOption(t, "ticketbox")
	created := createTicket(t, engine, ticket.StatusReady)
	if resp := postStatus(t, engine, created.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("follow: %+v", resp)
	}
	body := fmt.Sprintf(`{"id":%q,"title":"edited","home":"GhostHome","description":"d"}`, created.RecordId)
	resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/update", body))
	if !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeTicketReadOnly)
	}
}
