// Seam: web HTTP handlers — GET /ticket/workers, POST /ticket/workers/start, POST /ticket/workers/stop,
// POST /ticket/agent/session/finish, Home Option delete guard, Spawn no-tmux error with reserved
// Worker sessions and workers-changed SSE event through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type workerListData struct {
	Page    int            `json:"page"`
	Size    int            `json:"size"`
	Total   int64          `json:"total"`
	Workers []worker.Entry `json:"workers"`
}

func getWorkers(t *testing.T, engine *gin.Engine, query string) miso.GnResp[workerListData] {
	t.Helper()
	return decodeResp[workerListData](t, serve(t, engine, http.MethodGet, "/ticket/workers"+query, ""))
}

func postWorkerAction(t *testing.T, engine *gin.Engine, path, homeOptionId string) miso.GnResp[worker.Entry] {
	t.Helper()
	body := fmt.Sprintf(`{"homeOptionId":%q}`, homeOptionId)
	return decodeResp[worker.Entry](t, serve(t, engine, http.MethodPost, path, body))
}

func postFinishSession(t *testing.T, engine *gin.Engine, ticketId, sessionId, reason string) miso.GnResp[worker.FinishResult] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"sessionId":%q,"reason":%q}`, ticketId, sessionId, reason)
	return decodeResp[worker.FinishResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/session/finish", body))
}

func TestWorkerEndpointsListStartStopValidationAndDraining(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	workDir := t.TempDir()
	usable := createSpawnHomeOption(t, engine, "ticketbox", workDir, "")
	blocked := createSpawnHomeOption(t, engine, "blocked", "", "")
	if blocked.ID == "" || usable.ID == "" {
		t.Fatal("home options not created")
	}

	list := getWorkers(t, engine, "")
	if list.Error {
		t.Fatalf("GET /ticket/workers: %+v", list)
	}
	if list.Data.Page != 1 || list.Data.Size != 15 || list.Data.Total != 2 || len(list.Data.Workers) != 2 {
		t.Fatalf("workers list = %+v, want page 1/15 total 2", list.Data)
	}
	if list.Data.Workers[0].HomeOptionId != blocked.ID || !list.Data.Workers[0].Blocked || list.Data.Workers[0].State != worker.StateStopped || list.Data.Workers[0].BlockedReason == "" {
		t.Fatalf("blocked worker = %+v, want newest blocked stopped with reason", list.Data.Workers[0])
	}
	if list.Data.Workers[1].HomeOptionId != usable.ID || list.Data.Workers[1].Blocked || list.Data.Workers[1].State != worker.StateStopped {
		t.Fatalf("usable worker = %+v, want usable stopped", list.Data.Workers[1])
	}
	for _, query := range []string{"?size=201", "?size=-1", "?page=-1"} {
		resp := getWorkers(t, engine, query)
		if !resp.Error || resp.ErrorCode != homeoption.ErrCodeValidationFailed {
			t.Fatalf("GET /ticket/workers%s = %+v, want %s", query, resp, homeoption.ErrCodeValidationFailed)
		}
	}

	if resp := postWorkerAction(t, engine, "/ticket/workers/start", "   "); !resp.Error || resp.ErrorCode != worker.ErrCodeValidationFailed {
		t.Fatalf("start blank = %+v, want %s", resp, worker.ErrCodeValidationFailed)
	}
	if resp := postWorkerAction(t, engine, "/ticket/workers/start", "nosuchid"); !resp.Error || resp.ErrorCode != worker.ErrCodeHomeOptionNotFound {
		t.Fatalf("start unknown = %+v, want %s", resp, worker.ErrCodeHomeOptionNotFound)
	}
	if resp := postWorkerAction(t, engine, "/ticket/workers/stop", "nosuchid"); !resp.Error || resp.ErrorCode != worker.ErrCodeHomeOptionNotFound {
		t.Fatalf("stop unknown = %+v, want %s", resp, worker.ErrCodeHomeOptionNotFound)
	}
	if resp := postWorkerAction(t, engine, "/ticket/workers/start", blocked.ID); !resp.Error || resp.ErrorCode != worker.ErrCodeWorkerHomePathMissing {
		t.Fatalf("start blocked = %+v, want %s", resp, worker.ErrCodeWorkerHomePathMissing)
	}
	started := postWorkerAction(t, engine, "/ticket/workers/start", usable.ID)
	if started.Error || !started.Data.Started || started.Data.State != worker.StateIdle || started.Data.HomeOptionId != usable.ID {
		t.Fatalf("start usable = %+v, want started idle", started)
	}
	again := postWorkerAction(t, engine, "/ticket/workers/start", usable.ID)
	if again.Error || !again.Data.Started || again.Data.State != worker.StateIdle {
		t.Fatalf("second start = %+v, want idempotent started idle", again)
	}
	idleList := getWorkers(t, engine, "?size=1")
	if idleList.Error || idleList.Data.Total != 2 || len(idleList.Data.Workers) != 1 || idleList.Data.Workers[0].HomeOptionId != usable.ID || idleList.Data.Workers[0].State != worker.StateIdle {
		t.Fatalf("idle list page 1 = %+v, want idle usable before stopped blocked", idleList)
	}

	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if err := workerService.Reconcile(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("reconcile claim: %v", err)
	}
	list = getWorkers(t, engine, "?size=1")
	if list.Error || list.Data.Total != 2 || len(list.Data.Workers) != 1 || list.Data.Workers[0].HomeOptionId != usable.ID || list.Data.Workers[0].State != worker.StateRunning {
		t.Fatalf("list page 1 = %+v, want running usable first", list)
	}
	pageTwo := getWorkers(t, engine, "?page=2&size=1")
	if pageTwo.Error || len(pageTwo.Data.Workers) != 1 || pageTwo.Data.Workers[0].HomeOptionId != blocked.ID || pageTwo.Data.Workers[0].State != worker.StateStopped {
		t.Fatalf("list page 2 = %+v, want blocked stopped second", pageTwo)
	}
	all := getWorkers(t, engine, "?size=10")
	if all.Error || len(all.Data.Workers) != 2 || all.Data.Workers[0].HomeOptionId != usable.ID || all.Data.Workers[1].HomeOptionId != blocked.ID {
		t.Fatalf("all workers = %+v, want running usable first then blocked", all)
	}
	running := all.Data.Workers[0]
	if running.State != worker.StateRunning || len(running.CurrentTickets) != 1 || running.CurrentTickets[0].ID != tk.RecordId || running.QueuedCount != 0 {
		t.Fatalf("worker with claimed ticket = %+v, want running with current ticket", running)
	}
	if running.MaxWorkers != 1 || running.ActiveCount != 1 {
		t.Fatalf("worker counts = %+v, want maxWorkers 1 activeCount 1", running)
	}
	raw := serve(t, engine, http.MethodGet, "/ticket/workers?size=10", "")
	if strings.Contains(raw.Body.String(), `"currentTicket":`) || !strings.Contains(raw.Body.String(), `"currentTickets":[`) {
		t.Fatalf("workers body = %s, want currentTickets array and no currentTicket", raw.Body.String())
	}

	stopped := postWorkerAction(t, engine, "/ticket/workers/stop", usable.ID)
	if stopped.Error || stopped.Data.Started || !stopped.Data.Draining || stopped.Data.State != worker.StateRunning || len(stopped.Data.CurrentTickets) != 1 || stopped.Data.CurrentTickets[0].ID != tk.RecordId {
		t.Fatalf("stop draining = %+v, want draining running on ticket", stopped)
	}
	if stopped.Data.MaxWorkers != 1 || stopped.Data.ActiveCount != 1 {
		t.Fatalf("stopped draining counts = %+v, want maxWorkers 1 activeCount 1", stopped.Data)
	}
	if resp := postWorkerAction(t, engine, "/ticket/workers/start", usable.ID); !resp.Error || resp.ErrorCode != worker.ErrCodeWorkerDraining {
		t.Fatalf("start draining = %+v, want %s", resp, worker.ErrCodeWorkerDraining)
	}
	stoppedAgain := postWorkerAction(t, engine, "/ticket/workers/stop", usable.ID)
	if stoppedAgain.Error || stoppedAgain.Data.Started || !stoppedAgain.Data.Draining {
		t.Fatalf("second stop = %+v, want idempotent draining", stoppedAgain)
	}
}

func TestWorkerFinishEndpointValidationIdempotencyAndNoStatusChange(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	launcher.windowId = "@w1"
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	first := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	second := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postWorkerAction(t, engine, "/ticket/workers/start", listHomeOptionId(t, engine, "ticketbox")); resp.Error {
		t.Fatalf("start: %+v", resp)
	}
	list := getWorkers(t, engine, "?size=10")
	if list.Error || len(list.Data.Workers) != 1 || len(list.Data.Workers[0].CurrentTickets) != 1 || list.Data.Workers[0].CurrentTickets[0].ID != first.RecordId {
		t.Fatalf("workers after claim = %+v", list)
	}
	claimed := getTicketWeb(t, engine, first.RecordId)
	sessionId := ticket.RemarkSessionId(claimed.FollowedRemark)
	if sessionId == "" {
		t.Fatalf("claimed remark = %q, want session id", claimed.FollowedRemark)
	}

	cases := []struct {
		name string
		body string
		code string
	}{
		{"blank ticket", `{"id":"  ","sessionId":"ses_x"}`, worker.ErrCodeValidationFailed},
		{"blank session", fmt.Sprintf(`{"id":%q,"sessionId":" "}`, first.RecordId), worker.ErrCodeValidationFailed},
		{"unknown ticket", fmt.Sprintf(`{"id":"nosuchid","sessionId":%q}`, sessionId), worker.ErrCodeTicketNotFound},
		{"non worker", fmt.Sprintf(`{"id":%q,"sessionId":"ses_manual"}`, first.RecordId), worker.ErrCodeAgentSessionNotWorker},
		{"mismatch", fmt.Sprintf(`{"id":%q,"sessionId":%q}`, second.RecordId, sessionId), worker.ErrCodeWorkerSessionMismatch},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[worker.FinishResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/session/finish", c.body))
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("finish = %+v, want %s", resp, c.code)
			}
		})
	}
	notDone := postFinishSession(t, engine, first.RecordId, sessionId, "  turn complete  ")
	if notDone.ErrorCode != worker.ErrCodeWorkerTicketNotDone || !strings.Contains(notDone.Msg, "merge the code") || !strings.Contains(notDone.Msg, "user's agreement") || !strings.Contains(notDone.Msg, "Done") {
		t.Fatalf("finish before Done = %+v, want %s with merge-and-user-agreement Done hint", notDone, worker.ErrCodeWorkerTicketNotDone)
	}
	if done := postStatusRemark(t, engine, first.RecordId, ticket.StatusDone, "merged"); done.Error {
		t.Fatalf("move ticket to done: %+v", done)
	}
	ok := postFinishSession(t, engine, first.RecordId, sessionId, "  turn complete  ")
	if ok.Error || ok.Data.TicketId != first.RecordId || ok.Data.SessionId != sessionId || ok.Data.State != worker.SessionStateFinishRequested {
		t.Fatalf("finish = %+v, want finish_requested", ok)
	}
	again := postFinishSession(t, engine, first.RecordId, sessionId, "ignored")
	if again.Error || again.Data.State != worker.SessionStateFinishRequested {
		t.Fatalf("second finish = %+v, want idempotent finish_requested", again)
	}
	after := getTicketWeb(t, engine, first.RecordId)
	if after.Status != ticket.StatusDone || after.FollowedRemark != claimed.FollowedRemark || after.AgentChatSessionId != sessionId {
		t.Fatalf("ticket after finish = %+v, want unchanged done with link", after)
	}
}

func getTicketWeb(t *testing.T, engine *gin.Engine, id string) ticket.Entry {
	t.Helper()
	resp := decodeResp[ticket.Entry](t, serve(t, engine, http.MethodGet, "/ticket/get?id="+id, ""))
	if resp.Error {
		t.Fatalf("GET /ticket/get?id=%s: %+v", id, resp)
	}
	return resp.Data
}

func listHomeOptionId(t *testing.T, engine *gin.Engine, name string) string {
	t.Helper()
	list := getHomeOptionList(t, engine, "?size=50")
	if list.Error {
		t.Fatalf("home option list: %+v", list)
	}
	for _, opt := range list.Data.HomeOptions {
		if opt.Name == name {
			return opt.ID
		}
	}
	t.Fatalf("home option %q not found", name)
	return ""
}

func TestWorkerStartRejectsConcurrentNonGitHome(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	nonGit := t.TempDir()
	created := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create",
		fmt.Sprintf(`{"name":"concurrent","absolutePath":%q,"maxWorkers":2}`, nonGit)))
	if created.Error || created.Data.ID == "" {
		t.Fatalf("create concurrent Home Option = %+v", created)
	}
	list := getWorkers(t, engine, "")
	if list.Error || len(list.Data.Workers) != 1 {
		t.Fatalf("GET /ticket/workers = %+v", list)
	}
	w := list.Data.Workers[0]
	if !w.Blocked || !strings.Contains(w.BlockedReason, "not a Git repository root") || w.State != worker.StateStopped || w.Started {
		t.Fatalf("concurrent non-Git worker = %+v, want blocked stopped with not Git repository root reason", w)
	}
	resp := postWorkerAction(t, engine, "/ticket/workers/start", created.Data.ID)
	if !resp.Error || resp.ErrorCode != worker.ErrCodeWorkerHomeNotGit {
		t.Fatalf("start concurrent non-Git = %+v, want %s", resp, worker.ErrCodeWorkerHomeNotGit)
	}
	missing := decodeResp[homeOptionEntryData](t, serve(t, engine, http.MethodPost, "/home-option/create",
		`{"name":"concurrent-missing","absolutePath":"","maxWorkers":2}`))
	if missing.Error || missing.Data.ID == "" {
		t.Fatalf("create missing concurrent Home Option = %+v", missing)
	}
	missingResp := postWorkerAction(t, engine, "/ticket/workers/start", missing.Data.ID)
	if !missingResp.Error || missingResp.ErrorCode != worker.ErrCodeWorkerHomePathMissing {
		t.Fatalf("start consecutive missing path = %+v, want %s", missingResp, worker.ErrCodeWorkerHomePathMissing)
	}
}

func TestHomeOptionDeleteEndpointBlockedByActiveWorker(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	opt := createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	if resp := postWorkerAction(t, engine, "/ticket/workers/start", opt.ID); resp.Error {
		t.Fatalf("start: %+v", resp)
	}
	deleted := postHomeOptionDelete(t, engine, opt.ID)
	if !deleted.Error || deleted.ErrorCode != worker.ErrCodeHomeOptionWorkerActive {
		t.Fatalf("delete while started = %+v, want %s", deleted, worker.ErrCodeHomeOptionWorkerActive)
	}
	if list := getHomeOptionList(t, engine, ""); list.Error || list.Data.Total != 1 {
		t.Fatalf("home options after blocked delete = %+v, want still listed", list)
	}
	if resp := postWorkerAction(t, engine, "/ticket/workers/stop", opt.ID); resp.Error {
		t.Fatalf("stop: %+v", resp)
	}
	if resp := postHomeOptionDelete(t, engine, opt.ID); resp.Error {
		t.Fatalf("delete after stopped idle worker = %+v, want success", resp)
	}
	if list := getHomeOptionList(t, engine, ""); list.Error || list.Data.Total != 0 {
		t.Fatalf("home options after delete = %+v, want empty", list)
	}
}

func TestSpawnEndpointIgnoresReservedWorkerSessions(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	launcher.sessions = []spawn.Session{{Name: spawn.WorkerTmuxSessionPrefix + "ticketbox-12345678", Activity: 10}}
	resp := spawnBody(t, engine, tk.RecordId)
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeNoTmuxSession {
		t.Fatalf("spawn with only Worker session = %+v, want %s", resp, spawn.ErrCodeNoTmuxSession)
	}
	launcher.sessions = append(launcher.sessions, spawn.Session{Name: "user-dev", Activity: 1})
	ok := spawnResult(t, engine, tk.RecordId)
	if ok.Error || ok.Data.TmuxSession != "user-dev" {
		t.Fatalf("spawn with user session = %+v, want user-dev", ok)
	}
}

func expectWorkersChanged(t *testing.T, sub *ticketSubscriber) {
	t.Helper()
	timeout := time.After(2 * time.Second)
	event := ""
	for {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatal("SSE stream closed before workers-changed event")
			}
			switch {
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case line == "" && event != "":
				if event != ticket.EventWorkersChanged {
					event = ""
					continue
				}
				return
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s event", ticket.EventWorkersChanged)
		}
	}
}

func TestTicketEventsEmitWorkersChangedOnStartAndStop(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	withSpawnAgentRig(t, launcher, &fakeTerminal{})
	opt := createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)

	postExpectOK(t, srv.URL, "/ticket/workers/start", fmt.Sprintf(`{"homeOptionId":%q}`, opt.ID))
	expectWorkersChanged(t, sub)
	postExpectOK(t, srv.URL, "/ticket/workers/stop", fmt.Sprintf(`{"homeOptionId":%q}`, opt.ID))
	expectWorkersChanged(t, sub)
	sub.close()
}

func TestTicketEventsEmitWorkersChangedOnHomeOptionChanges(t *testing.T) {
	prepare(t)
	engine := newRouter()
	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)

	postExpectOK(t, srv.URL, "/home-option/create", `{"name":"ticketbox","absolutePath":"/tmp"}`)
	expectWorkersChanged(t, sub)
	opt := listHomeOptionId(t, engine, "ticketbox")
	postExpectOK(t, srv.URL, "/home-option/update", fmt.Sprintf(`{"id":%q,"name":"renamed"}`, opt))
	expectWorkersChanged(t, sub)
	postExpectOK(t, srv.URL, "/home-option/delete", fmt.Sprintf(`{"id":%q}`, opt))
	expectWorkersChanged(t, sub)
	sub.close()
}
