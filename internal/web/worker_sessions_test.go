// Seam: web HTTP handlers — GET /ticket/workers/sessions contract fields, ordering, paging,
// validation and failure codes, and GET /ticket/agent-chats worker metadata and retention over the
// miso gin router with temporary SQLite.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"github.com/gin-gonic/gin"
)

type workerSessionsData struct {
	Page     int                 `json:"page"`
	Size     int                 `json:"size"`
	Total    int64               `json:"total"`
	Sessions []workerSessionData `json:"sessions"`
}

type workerSessionData struct {
	SessionId         string           `json:"sessionId"`
	HomeOptionId      string           `json:"homeOptionId"`
	Home              string           `json:"home"`
	Ticket            workerTicketData `json:"ticket"`
	State             string           `json:"state"`
	FinishReason      string           `json:"finishReason"`
	StartedAt         atom.Time        `json:"startedAt"`
	FinishRequestedAt *atom.Time       `json:"finishRequestedAt"`
	FinishedAt        *atom.Time       `json:"finishedAt"`
}

type workerTicketData struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Status  string `json:"status"`
	Deleted bool   `json:"deleted"`
}

func TestWorkerSessionsEndpointValidationAndHomeOptionNotFound(t *testing.T) {
	prepare(t)
	engine := newRouter()
	opt := createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	deletedOpt := createSpawnHomeOption(t, engine, "Deleted", t.TempDir(), "")
	if resp := postHomeOptionDelete(t, engine, deletedOpt.ID); resp.Error {
		t.Fatalf("delete Home Option: %+v", resp)
	}

	cases := []struct {
		name  string
		query string
		code  string
	}{
		{"missing id", "", worker.ErrCodeValidationFailed},
		{"blank id", "?homeOptionId=%20%20", worker.ErrCodeValidationFailed},
		{"negative page", "?homeOptionId=" + opt.ID + "&page=-1", worker.ErrCodeValidationFailed},
		{"negative size", "?homeOptionId=" + opt.ID + "&size=-1", worker.ErrCodeValidationFailed},
		{"size above max", "?homeOptionId=" + opt.ID + "&size=201", worker.ErrCodeValidationFailed},
		{"unknown id", "?homeOptionId=nosuchid", worker.ErrCodeHomeOptionNotFound},
		{"deleted Home Option", "?homeOptionId=" + deletedOpt.ID, worker.ErrCodeHomeOptionNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[workerSessionsData](t, serve(t, engine, http.MethodGet, "/ticket/workers/sessions"+c.query, ""))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("GET /ticket/workers/sessions%s = %+v, want %s", c.query, resp, c.code)
			}
		})
	}
	normalized := decodeResp[workerSessionsData](t, serve(t, engine, http.MethodGet,
		fmt.Sprintf("/ticket/workers/sessions?homeOptionId=%s&page=0&size=0", opt.ID), ""))
	if normalized.Error || normalized.Data.Page != 1 || normalized.Data.Size != 15 || normalized.Data.Sessions == nil || len(normalized.Data.Sessions) != 0 {
		t.Fatalf("normalized empty list = %+v, want page 1 size 15 non-nil empty sessions", normalized)
	}
}

func createTitledTicket(t *testing.T, engine *gin.Engine, title, home string) ticket.Entry {
	t.Helper()
	activeHome := ensureWebHomeOption(t, home)
	body, err := json.Marshal(map[string]string{
		"title": title, "home": activeHome, "description": "d", "status": ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("marshal ticket: %v", err)
	}
	resp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodPost, "/ticket/create", string(body)))
	if resp.Error {
		t.Fatalf("create ticket %q: %+v", title, resp)
	}
	return resp.Data
}

func TestAgentChatsEndpointIncludesWorkerMetadataForAllStates(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	t.Setenv("HOME", t.TempDir())

	type chatMetadata struct {
		SessionId       string `json:"sessionId"`
		CreatedByWorker bool   `json:"createdByWorker"`
		WorkerState     string `json:"workerState"`
	}
	type chatsResponse struct {
		Chats []chatMetadata `json:"chats"`
	}
	findChat := func(chats []chatMetadata, sessionId string) *chatMetadata {
		for i := range chats {
			if chats[i].SessionId == sessionId {
				return &chats[i]
			}
		}
		return nil
	}

	now := atom.Now()
	states := []struct {
		sessionId string
		state     string
	}{
		{"ses_worker_active", worker.SessionStateActive},
		{"ses_worker_finish_requested", worker.SessionStateFinishRequested},
		{"ses_worker_finished", worker.SessionStateFinished},
	}
	for i, item := range states {
		if err := testDB.Create(&ticket.AgentChat{
			RecordId:  idutil.New(),
			SessionId: item.sessionId,
			Agent:     "opencode",
			CreatedAt: now,
		}).Error; err != nil {
			t.Fatalf("seed Agent Chat %s: %v", item.sessionId, err)
		}
		if err := testDB.Create(&worker.WorkerSession{
			RecordId:     idutil.New(),
			SessionId:    item.sessionId,
			HomeOptionId: "opt_worker_metadata",
			Home:         "ticketbox",
			TicketId:     fmt.Sprintf("tk_worker_metadata_%d", i),
			State:        item.state,
			StartedAt:    now,
		}).Error; err != nil {
			t.Fatalf("seed Worker Session %s: %v", item.sessionId, err)
		}
	}
	if err := testDB.Create(&ticket.AgentChat{
		RecordId:  idutil.New(),
		SessionId: "ses_manual_chat",
		Agent:     "opencode",
		CreatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed manual Agent Chat: %v", err)
	}

	resp := decodeResp[chatsResponse](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?size=50", ""))
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", resp)
	}
	if len(resp.Data.Chats) != 4 {
		t.Fatalf("chats = %+v, want 4 sessions", resp.Data.Chats)
	}
	manual := findChat(resp.Data.Chats, "ses_manual_chat")
	if manual == nil || manual.CreatedByWorker || manual.WorkerState != "" {
		t.Fatalf("manual chat = %+v, want createdByWorker false and empty workerState", manual)
	}
	for _, item := range states {
		chat := findChat(resp.Data.Chats, item.sessionId)
		if chat == nil || !chat.CreatedByWorker || chat.WorkerState != item.state {
			t.Fatalf("worker chat %s = %+v, want createdByWorker true and workerState %q", item.sessionId, chat, item.state)
		}
	}
	entryResp := decodeResp[struct {
		Chat chatMetadata `json:"chat"`
	}](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_worker_active", ""))
	if entryResp.Error || !entryResp.Data.Chat.CreatedByWorker || entryResp.Data.Chat.WorkerState != worker.SessionStateActive {
		t.Fatalf("entry = %+v, want active worker metadata", entryResp)
	}
}

func TestFinishedWorkerSessionAgentChatStaysListedAndUsesExistingRemoveRules(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	launcher.windowId = "@w1"
	checker := withSpawnAgentRig(t, launcher, &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	workDir := t.TempDir()
	opt := createSpawnHomeOption(t, engine, "ticketbox", workDir, "")
	tk := createTitledTicket(t, engine, "Worker ticket", "ticketbox")
	if resp := postWorkerAction(t, engine, "/ticket/workers/start", opt.ID); resp.Error {
		t.Fatalf("start Worker: %+v", resp)
	}
	claimed := getTicketWeb(t, engine, tk.RecordId)
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	if sessionId == "" {
		t.Fatalf("claimed remark = %q, want session id", claimed.FollowedRemark)
	}

	chatState := func(label string) *ticket.AgentChatEntry {
		t.Helper()
		resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats?size=50", ""))
		if resp.Error {
			t.Fatalf("GET /ticket/agent-chats %s: %+v", label, resp)
		}
		return findAgentChat(resp.Data.Chats, sessionId)
	}
	active := chatState("active")
	if active == nil || !active.CreatedByWorker || active.WorkerState != worker.SessionStateActive {
		t.Fatalf("active chat = %+v, want worker active", active)
	}

	if done := postStatusRemark(t, engine, tk.RecordId, ticket.StatusDone, "merged"); done.Error {
		t.Fatalf("move ticket to done: %+v", done)
	}
	if resp := postFinishSession(t, engine, tk.RecordId, sessionId, "handover"); resp.Error || resp.Data.State != worker.SessionStateFinishRequested {
		t.Fatalf("finish: %+v", resp)
	}
	if chat := chatState("finish_requested"); chat == nil || !chat.CreatedByWorker || chat.WorkerState != worker.SessionStateFinishRequested {
		t.Fatalf("finish_requested chat = %+v, want worker finish_requested", chat)
	}
	if resp := postWorkerAction(t, engine, "/ticket/workers/stop", opt.ID); resp.Error || !resp.Data.Draining {
		t.Fatalf("stop draining: %+v", resp)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-worker-chat"}}
		f.active = nil
	})
	if err := checker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	if err := checker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("check session status: %v", err)
	}
	launcher.agentWindows = nil
	if err := workerService.Reconcile(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("worker reconcile: %v", err)
	}

	finished := chatState("finished")
	if finished == nil || !finished.CreatedByWorker || finished.WorkerState != worker.SessionStateFinished {
		t.Fatalf("finished chat = %+v, want worker finished still listed", finished)
	}
	if len(finished.AttachedTicketIds) != 1 || finished.AttachedTicketIds[0] != tk.RecordId {
		t.Fatalf("finished chat attachments = %+v, want ticket %s retained", finished.AttachedTicketIds, tk.RecordId)
	}
	if resp := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove", fmt.Sprintf(`{"sessionId":%q}`, sessionId))); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("remove attached finished chat = %+v, want %s", resp, ticket.ErrCodeAgentChatAttached)
	}

	doneChat := chatState("done ticket")
	if doneChat == nil || !doneChat.CreatedByWorker || doneChat.WorkerState != worker.SessionStateFinished {
		t.Fatalf("done ticket chat = %+v, want worker finished still listed", doneChat)
	}
	if resp := postID(t, engine, "/ticket/delete", tk.RecordId); resp.Error {
		t.Fatalf("delete ticket: %+v", resp)
	}
	deletedChat := chatState("deleted ticket")
	if deletedChat == nil || !deletedChat.CreatedByWorker || deletedChat.WorkerState != worker.SessionStateFinished {
		t.Fatalf("deleted ticket chat = %+v, want worker finished still listed", deletedChat)
	}
	if len(deletedChat.AttachedTicketIds) != 0 {
		t.Fatalf("deleted ticket chat attachments = %+v, want detached", deletedChat.AttachedTicketIds)
	}
	beforeRemove := oc.requestCount()
	if resp := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove", fmt.Sprintf(`{"sessionId":%q}`, sessionId))); resp.Error {
		t.Fatalf("remove detached finished chat: %+v", resp)
	}
	if after := oc.requestCount(); after != beforeRemove {
		t.Fatalf("opencode requests after remove = %d, want unchanged %d", after, beforeRemove)
	}
	if chatState("removed") != nil {
		t.Fatalf("chat %s still listed after remove", sessionId)
	}
	var sessionRows int64
	if err := testDB.Table(worker.TableWorkerSession).Where("session_id = ?", sessionId).Count(&sessionRows).Error; err != nil {
		t.Fatalf("count worker sessions: %v", err)
	}
	if sessionRows != 1 {
		t.Fatalf("worker_session rows = %d, want history row kept", sessionRows)
	}
}

func TestWorkerSessionsEndpointReturnsContractFieldsNewestFirstAndDeletedTicketHistory(t *testing.T) {
	prepare(t)
	engine := newRouter()
	opt := createSpawnHomeOption(t, engine, "Ticketbox", t.TempDir(), "")
	active := createTitledTicket(t, engine, "Active ticket", "Ticketbox")
	if resp := postStatusRemark(t, engine, active.RecordId, ticket.StatusFollowed, "session=ses_active"); resp.Error {
		t.Fatalf("follow active ticket: %+v", resp)
	}
	finished := createTitledTicket(t, engine, "Finished ticket", "Ticketbox")
	if resp := postStatus(t, engine, finished.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("close finished ticket: %+v", resp)
	}
	deleted := createTitledTicket(t, engine, "Deleted ticket", "Ticketbox")
	if resp := postID(t, engine, "/ticket/delete", deleted.RecordId); resp.Error {
		t.Fatalf("delete ticket: %+v", resp)
	}

	base := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	reasonOld := "turn done"
	reasonNew := "review"
	finishRequestedOld := atom.WrapTime(base.Add(1 * time.Minute))
	finishedAtOld := atom.WrapTime(base.Add(2 * time.Minute))
	finishRequestedNew := atom.WrapTime(base.Add(5 * time.Minute))
	rows := []worker.WorkerSession{
		{
			RecordId: "rec_sessions_old", SessionId: "ses_old", HomeOptionId: opt.ID, Home: "Snapshot Home",
			TicketId: finished.RecordId, State: worker.SessionStateFinished, FinishReason: &reasonOld,
			StartedAt: atom.WrapTime(base), FinishRequestedAt: &finishRequestedOld, FinishedAt: &finishedAtOld,
		},
		{
			RecordId: "rec_sessions_mid", SessionId: "ses_mid", HomeOptionId: opt.ID, Home: "Snapshot Home",
			TicketId: active.RecordId, State: worker.SessionStateActive, StartedAt: atom.WrapTime(base.Add(3 * time.Minute)),
		},
		{
			RecordId: "rec_sessions_new", SessionId: "ses_new", HomeOptionId: opt.ID, Home: "Snapshot Home",
			TicketId: deleted.RecordId, State: worker.SessionStateFinishRequested, FinishReason: &reasonNew,
			StartedAt: atom.WrapTime(base.Add(4 * time.Minute)), FinishRequestedAt: &finishRequestedNew,
		},
	}
	for i := range rows {
		if err := testDB.Create(&rows[i]).Error; err != nil {
			t.Fatalf("seed Worker Session %s: %v", rows[i].SessionId, err)
		}
	}

	raw := serve(t, engine, http.MethodGet, "/ticket/workers/sessions?homeOptionId="+opt.ID+"&size=10", "")
	body := raw.Body.String()
	for _, want := range []string{`"finishedAt":null`, `"finishRequestedAt":null`, `"finishReason":""`, `"deleted":true`} {
		if !strings.Contains(body, want) {
			t.Fatalf("body = %s, want %s", body, want)
		}
	}
	resp := decodeResp[workerSessionsData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/workers/sessions: %+v", resp)
	}
	if resp.Data.Page != 1 || resp.Data.Size != 10 || resp.Data.Total != 3 || len(resp.Data.Sessions) != 3 {
		t.Fatalf("response = %+v, want page 1 size 10 total 3 sessions", resp.Data)
	}
	newest := resp.Data.Sessions[0]
	if newest.SessionId != "ses_new" || newest.HomeOptionId != opt.ID || newest.Home != "Snapshot Home" ||
		newest.State != worker.SessionStateFinishRequested || newest.FinishReason != "review" ||
		newest.StartedAt.UnixMilli() != base.Add(4*time.Minute).UnixMilli() ||
		newest.FinishRequestedAt == nil || newest.FinishRequestedAt.UnixMilli() != base.Add(5*time.Minute).UnixMilli() ||
		newest.FinishedAt != nil {
		t.Fatalf("newest session = %+v, want deleted-ticket finish_requested with reason and times", newest)
	}
	if newest.Ticket != (workerTicketData{ID: deleted.RecordId, Title: "Deleted ticket", Status: ticket.StatusReady, Deleted: true}) {
		t.Fatalf("newest ticket = %+v, want deleted ticket history row", newest.Ticket)
	}
	middle := resp.Data.Sessions[1]
	if middle.SessionId != "ses_mid" || middle.State != worker.SessionStateActive || middle.FinishReason != "" ||
		middle.FinishRequestedAt != nil || middle.FinishedAt != nil ||
		middle.Ticket != (workerTicketData{ID: active.RecordId, Title: "Active ticket", Status: ticket.StatusFollowed, Deleted: false}) {
		t.Fatalf("middle session = %+v, want active ticket followed with nil finish times", middle)
	}
	oldest := resp.Data.Sessions[2]
	if oldest.SessionId != "ses_old" || oldest.State != worker.SessionStateFinished || oldest.FinishReason != "turn done" ||
		oldest.FinishRequestedAt == nil || oldest.FinishRequestedAt.UnixMilli() != base.Add(1*time.Minute).UnixMilli() ||
		oldest.FinishedAt == nil || oldest.FinishedAt.UnixMilli() != base.Add(2*time.Minute).UnixMilli() ||
		oldest.Ticket != (workerTicketData{ID: finished.RecordId, Title: "Finished ticket", Status: ticket.StatusClosed, Deleted: false}) {
		t.Fatalf("oldest session = %+v, want finished ticket closed with finish times", oldest)
	}

	firstPage := decodeResp[workerSessionsData](t, serve(t, engine, http.MethodGet, "/ticket/workers/sessions?homeOptionId="+opt.ID+"&page=1&size=2", ""))
	if firstPage.Error || firstPage.Data.Total != 3 || len(firstPage.Data.Sessions) != 2 ||
		firstPage.Data.Sessions[0].SessionId != "ses_new" || firstPage.Data.Sessions[1].SessionId != "ses_mid" {
		t.Fatalf("first page = %+v, want newest two sessions", firstPage)
	}
	secondPage := decodeResp[workerSessionsData](t, serve(t, engine, http.MethodGet, "/ticket/workers/sessions?homeOptionId="+opt.ID+"&page=2&size=2", ""))
	if secondPage.Error || secondPage.Data.Total != 3 || len(secondPage.Data.Sessions) != 1 || secondPage.Data.Sessions[0].SessionId != "ses_old" {
		t.Fatalf("second page = %+v, want oldest session only", secondPage)
	}
	outOfRangeRaw := serve(t, engine, http.MethodGet, "/ticket/workers/sessions?homeOptionId="+opt.ID+"&page=5&size=2", "")
	if !strings.Contains(outOfRangeRaw.Body.String(), `"sessions":[]`) {
		t.Fatalf("out-of-range body = %s, want empty sessions array", outOfRangeRaw.Body.String())
	}
	outOfRange := decodeResp[workerSessionsData](t, outOfRangeRaw)
	if outOfRange.Error || outOfRange.Data.Total != 3 || outOfRange.Data.Sessions == nil || len(outOfRange.Data.Sessions) != 0 {
		t.Fatalf("out-of-range = %+v, want non-nil empty sessions", outOfRange)
	}
}
