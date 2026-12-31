// Seam: web HTTP handlers — POST /ticket/agent/session/release contract through the miso gin router
// with temporary SQLite.
package web

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/gin-gonic/gin"
)

type releaseAgentSessionData struct {
	SessionId string `json:"sessionId"`
	TicketId  string `json:"ticketId"`
}

func postReleaseSession(t *testing.T, engine *gin.Engine, sessionId string) miso.GnResp[releaseAgentSessionData] {
	t.Helper()
	body := fmt.Sprintf(`{"sessionId":%q}`, sessionId)
	return decodeResp[releaseAgentSessionData](t, serve(t, engine, http.MethodPost, "/ticket/agent/session/release", body))
}

func TestAgentSessionReleaseEndpointReleasesWorkerSessionAndMapErrors(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	opt := createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, tk.RecordId, ticket.StatusFollowed, "session=ses_release_web"); resp.Error {
		t.Fatalf("follow ticket: %+v", resp)
	}
	if err := testDB.Create(&ticket.AgentChat{
		RecordId:  "rec_release_web",
		SessionId: "ses_release_web",
		Agent:     "opencode",
		CreatedAt: atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed Agent Chat: %v", err)
	}
	if err := testDB.Create(&worker.WorkerSession{
		RecordId:     "rec_release_web_session",
		SessionId:    "ses_release_web",
		HomeOptionId: opt.ID,
		Home:         "ticketbox",
		TicketId:     tk.RecordId,
		State:        worker.SessionStateActive,
		StartedAt:    atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed Worker Session: %v", err)
	}

	entry := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_release_web", ""))
	if entry.Error || len(entry.Data.Chat.AttachedTickets) != 1 || entry.Data.Chat.AttachedTickets[0].Status != ticket.StatusFollowed {
		t.Fatalf("Agent Chat entry before release = %+v, want attached ticket status followed", entry)
	}

	if resp := postReleaseSession(t, engine, "   "); !resp.Error || resp.ErrorCode != worker.ErrCodeValidationFailed {
		t.Fatalf("release blank = %+v, want %s", resp, worker.ErrCodeValidationFailed)
	}
	if resp := postReleaseSession(t, engine, "ses_unknown_release_web"); !resp.Error || resp.ErrorCode != worker.ErrCodeAgentSessionNotWorker {
		t.Fatalf("release unknown = %+v, want %s", resp, worker.ErrCodeAgentSessionNotWorker)
	}
	if err := testDB.Create(&worker.WorkerSession{
		RecordId:     "rec_release_missing_ticket",
		SessionId:    "ses_release_missing_ticket",
		HomeOptionId: opt.ID,
		Home:         "ticketbox",
		TicketId:     "missingticketid",
		State:        worker.SessionStateActive,
		StartedAt:    atom.Now(),
	}).Error; err != nil {
		t.Fatalf("seed missing-ticket Worker Session: %v", err)
	}
	if resp := postReleaseSession(t, engine, "ses_release_missing_ticket"); !resp.Error || resp.ErrorCode != worker.ErrCodeTicketNotFound {
		t.Fatalf("release missing ticket = %+v, want %s", resp, worker.ErrCodeTicketNotFound)
	}

	released := postReleaseSession(t, engine, "ses_release_web")
	if released.Error || released.Data.SessionId != "ses_release_web" || released.Data.TicketId != tk.RecordId {
		t.Fatalf("release = %+v, want session ses_release_web ticket %s", released, tk.RecordId)
	}
	after := getTicketWeb(t, engine, tk.RecordId)
	if after.Status != ticket.StatusReady || after.AgentChatSessionId != "" {
		t.Fatalf("ticket after release = %+v, want ready without chat link", after)
	}
	var session worker.WorkerSession
	if err := testDB.Where("session_id = ?", "ses_release_web").First(&session).Error; err != nil {
		t.Fatalf("load Worker Session: %v", err)
	}
	if session.State != worker.SessionStateFinished || session.FinishReason == nil || *session.FinishReason != "Released by user" {
		t.Fatalf("Worker Session after release = %+v, want finished with release reason", session)
	}
	var chatRows int64
	if err := testDB.Table(ticket.TableAgentChat).Where("session_id = ?", "ses_release_web").Count(&chatRows).Error; err != nil {
		t.Fatalf("count Agent Chat rows: %v", err)
	}
	if chatRows != 1 {
		t.Fatalf("Agent Chat rows after release = %d, want retained", chatRows)
	}
}
