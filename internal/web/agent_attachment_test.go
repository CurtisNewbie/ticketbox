// Seam: web HTTP handlers — Agent Attachment list projection, Show Agent endpoint, SSE
// agent-attachments-changed event and Spawn failure handling over the miso gin router.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type ticketAttachmentData struct {
	AgentAttachment *ticket.AgentAttachment `json:"agentAttachment"`
}

type fakeTerminal struct {
	calls         []string
	err           error
	activateCalls []string
	activateErr   error
}

func (f *fakeTerminal) OpenTerminal(tmuxPath, session, windowId string) error {
	f.calls = append(f.calls, tmuxPath, session, windowId)
	return f.err
}

func (f *fakeTerminal) ActivateClient(clientTty string) error {
	f.activateCalls = append(f.activateCalls, clientTty)
	return f.activateErr
}

func withSpawnAgentRig(t *testing.T, launcher spawn.Launcher, terminal spawn.TerminalLauncher) *spawn.Checker {
	t.Helper()
	prevLauncher := spawnLauncher
	prevTerminal := spawnTerminal
	prevChecker := spawnChecker
	prevWorkerService := workerService
	checker := spawn.NewChecker()
	spawnLauncher = launcher
	spawnTerminal = terminal
	spawnChecker = checker
	workerService = worker.NewDynamicService(
		func() spawn.Launcher { return spawnLauncher },
		func(sessionId string) string {
			if spawnChecker == nil {
				return ""
			}
			return spawnChecker.SessionStatus(sessionId)
		},
		worker.WithOpenCodeSessionProbe(spawn.ProbeOpenCodeSession),
		worker.WithOpenCodeSessionCreate(func(miso.Rail, string, string) error { return nil }),
		worker.WithOpenCodeSessionPrompt(func(miso.Rail, string, string) error { return nil }),
		worker.WithOpenCodeSessionDelete(func(miso.Rail, string) {}),
	)
	t.Cleanup(func() {
		spawnLauncher = prevLauncher
		spawnTerminal = prevTerminal
		spawnChecker = prevChecker
		workerService = prevWorkerService
	})
	return checker
}

func setUpSpawnedAgent(t *testing.T, engine *gin.Engine, launcher *fakeLauncher) ticket.Entry {
	t.Helper()
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@7"
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	resp := spawnResult(t, engine, tk.RecordId)
	if resp.Error {
		t.Fatalf("spawn: %+v", resp)
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check after spawn: %v", err)
	}
	return tk
}

func TestTicketAttachmentEndpointReturnsAttachmentOrNull(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	attached := setUpSpawnedAgent(t, engine, launcher)
	plain := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)

	for _, path := range []string{"/ticket/attachment", "/ticket/attachment?id=%20%20"} {
		resp := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, path, ""))
		if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
			t.Fatalf("GET %s response = %+v, want %s", path, resp, ticket.ErrCodeValidationFailed)
		}
	}
	unknown := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id=nosuch", ""))
	if !unknown.Error || unknown.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown id response = %+v, want %s", unknown, ticket.ErrCodeTicketNotFound)
	}

	plainRaw := serve(t, engine, http.MethodGet, "/ticket/attachment?id="+plain.RecordId, "")
	if !strings.Contains(plainRaw.Body.String(), `"agentAttachment":null`) {
		t.Fatalf("plain attachment body = %s, want agentAttachment null", plainRaw.Body.String())
	}
	plainResp := decodeResp[ticketAttachmentData](t, plainRaw)
	if plainResp.Error || plainResp.Data.AgentAttachment != nil {
		t.Fatalf("plain attachment response = %+v, want null", plainResp)
	}

	attachedResp := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+attached.RecordId, ""))
	if attachedResp.Error || attachedResp.Data.AgentAttachment == nil {
		t.Fatalf("attached response = %+v, want attachment", attachedResp)
	}
	got := attachedResp.Data.AgentAttachment
	if got.Agent != "opencode" || got.TmuxSession != "dev" || got.TmuxWindow != "ticketbox-t" || !got.Running {
		t.Fatalf("agentAttachment = %+v, want recorded fields with running true", got)
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t", Dead: true}}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	stoppedResp := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+attached.RecordId, ""))
	if stoppedResp.Error || stoppedResp.Data.AgentAttachment == nil || stoppedResp.Data.AgentAttachment.Running {
		t.Fatalf("stopped response = %+v, want attachment with running false", stoppedResp)
	}

	if resp := postStatus(t, engine, attached.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("ready to followed: %+v", resp)
	}
	if resp := postStatus(t, engine, attached.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("followed to done: %+v", resp)
	}
	clearedResp := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+attached.RecordId, ""))
	if clearedResp.Error || clearedResp.Data.AgentAttachment != nil {
		t.Fatalf("cleared response = %+v, want null", clearedResp)
	}
}

func TestTicketListIncludesAgentAttachmentOrNull(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)

	attachedTicket := setUpSpawnedAgent(t, engine, launcher)
	plain := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	rawPlain := serve(t, engine, http.MethodGet, "/ticket/list", "")
	if !strings.Contains(rawPlain.Body.String(), `"agentAttachment":null`) {
		t.Fatalf("list body = %s, want agentAttachment null field", rawPlain.Body.String())
	}
	listPlain := decodeResp[ListTicketRes](t, rawPlain)
	if listPlain.Error {
		t.Fatalf("list plain: %+v", listPlain)
	}
	for _, entry := range listPlain.Data.Tickets {
		if entry.RecordId == plain.RecordId && entry.AgentAttachment != nil {
			t.Fatalf("plain ticket attachment = %+v, want nil", entry.AgentAttachment)
		}
	}

	list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	if list.Error {
		t.Fatalf("list attached: %+v", list)
	}
	var got *ticket.AgentAttachment
	for _, entry := range list.Data.Tickets {
		if entry.RecordId == attachedTicket.RecordId {
			got = entry.AgentAttachment
		}
	}
	if got == nil {
		t.Fatal("spawned ticket agentAttachment = nil, want object")
	}
	if got.Agent != "opencode" || got.TmuxSession != "dev" || got.TmuxWindow != "ticketbox-t" || !got.Running {
		t.Fatalf("agentAttachment = %+v, want recorded fields with running true", got)
	}
}

func TestShowAgentEndpointActionsAndErrorCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	attached := setUpSpawnedAgent(t, engine, launcher)
	plain := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)

	postShow := func(id string) miso.GnResp[spawn.ShowResult] {
		t.Helper()
		return decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/show", fmt.Sprintf(`{"id":%q}`, id)))
	}

	if resp := postShow("  "); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank id response = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := postShow("nosuch"); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown id response = %+v, want %s", resp, ticket.ErrCodeTicketNotFound)
	}
	if resp := postShow(plain.RecordId); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentNotAttached {
		t.Fatalf("not attached response = %+v, want %s", resp, spawn.ErrCodeAgentNotAttached)
	}

	launcher.clients = []string{"/dev/ttys001"}
	resp := postShow(attached.RecordId)
	if resp.Error || resp.Data.Action != spawn.ActionTmux {
		t.Fatalf("tmux show response = %+v, want action tmux", resp)
	}
	if !slices.Equal(launcher.selectCalls, []string{"/fake/bin/tmux", "dev", "@7"}) {
		t.Fatalf("select calls = %v, want tmux select of stored window", launcher.selectCalls)
	}
	if !slices.Equal(launcher.switchCalls, []string{"/fake/bin/tmux", "/dev/ttys001", "dev"}) {
		t.Fatalf("switch calls = %v, want tmux switch of attached client to session", launcher.switchCalls)
	}
	if !slices.Equal(terminal.activateCalls, []string{"/dev/ttys001"}) {
		t.Fatalf("activate calls = %v, want terminal app activation for attached client", terminal.activateCalls)
	}

	launcher.clients = nil
	terminal.calls = nil
	terminal.activateCalls = nil
	resp = postShow(attached.RecordId)
	if resp.Error || resp.Data.Action != spawn.ActionTerminal {
		t.Fatalf("terminal show response = %+v, want action terminal", resp)
	}
	if !slices.Equal(terminal.calls, []string{"/fake/bin/tmux", "dev", "@7"}) {
		t.Fatalf("terminal calls = %v, want open Terminal on stored session and window", terminal.calls)
	}
	if len(terminal.activateCalls) != 0 {
		t.Fatalf("activate calls = %v, want none on no-client Terminal path", terminal.activateCalls)
	}

	launcher.clients = []string{"/dev/ttys001"}
	launcher.selectErr = fmt.Errorf("select boom")
	if resp := postShow(attached.RecordId); !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentShowFailed {
		t.Fatalf("command failure response = %+v, want %s", resp, spawn.ErrCodeAgentShowFailed)
	}
}

func TestShowAgentEndpointActivatesMultipleClientsAndMapsActivationFailure(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	attached := setUpSpawnedAgent(t, engine, launcher)

	postShow := func() miso.GnResp[spawn.ShowResult] {
		t.Helper()
		return decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/show",
			fmt.Sprintf(`{"id":%q}`, attached.RecordId)))
	}

	launcher.clients = []string{"/dev/ttys001", "/dev/ttys002"}
	resp := postShow()
	if resp.Error || resp.Data.Action != spawn.ActionTmux {
		t.Fatalf("multi-client show response = %+v, want action tmux", resp)
	}
	if !slices.Equal(terminal.activateCalls, []string{"/dev/ttys001", "/dev/ttys002"}) {
		t.Fatalf("activate calls = %v, want both attached clients activated", terminal.activateCalls)
	}

	terminal.activateCalls = nil
	terminal.activateErr = fmt.Errorf("activate boom")
	resp = postShow()
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentShowFailed {
		t.Fatalf("activation failure response = %+v, want %s", resp, spawn.ErrCodeAgentShowFailed)
	}
}

func TestShowAgentEndpointRejectsNotRunningAndMissingWindowFlipsState(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	attached := setUpSpawnedAgent(t, engine, launcher)

	launcher.agentWindows = nil
	resp := decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/show",
		fmt.Sprintf(`{"id":%q}`, attached.RecordId)))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentNotRunning {
		t.Fatalf("missing window response = %+v, want %s", resp, spawn.ErrCodeAgentNotRunning)
	}
	list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	for _, entry := range list.Data.Tickets {
		if entry.RecordId == attached.RecordId && entry.AgentAttachment != nil && entry.AgentAttachment.Running {
			t.Fatalf("attachment running = true after missing window, want false")
		}
	}
	resp = decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/show",
		fmt.Sprintf(`{"id":%q}`, attached.RecordId)))
	if !resp.Error || resp.ErrorCode != spawn.ErrCodeAgentNotRunning {
		t.Fatalf("not running response = %+v, want %s", resp, spawn.ErrCodeAgentNotRunning)
	}
}

func TestSpawnFailureLeavesNoAgentAttachment(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowErr = fmt.Errorf("window failed")
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)

	if resp := spawnResult(t, engine, tk.RecordId); !resp.Error {
		t.Fatalf("spawn with window failure = %+v, want error", resp)
	}
	list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
	for _, entry := range list.Data.Tickets {
		if entry.RecordId == tk.RecordId && entry.AgentAttachment != nil {
			t.Fatalf("attachment after failed spawn = %+v, want nil", entry.AgentAttachment)
		}
	}
}

func expectAgentAttachmentsChanged(t *testing.T, sub *ticketSubscriber, wantIds []string) {
	t.Helper()
	const wantEvent = ticket.EventAgentAttachmentsChanged
	timeout := time.After(2 * time.Second)
	event := ""
	data := ""
	for {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatal("SSE stream closed before agent-attachments-changed event")
			}
			switch {
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			case line == "" && data != "":
				if event == wantEvent {
					var payload ticket.AgentAttachmentsChanged
					if err := json.Unmarshal([]byte(data), &payload); err != nil {
						t.Fatalf("decode agent-attachments-changed data %q: %v", data, err)
					}
					if !slices.Equal(payload.TicketIds, wantIds) {
						t.Fatalf("agent-attachments-changed ticketIds = %v, want %v", payload.TicketIds, wantIds)
					}
					return
				}
				event = ""
				data = ""
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s event", wantEvent)
		}
	}
}

func TestTicketEventsEmitsAgentAttachmentsChangedOnSpawnAndClear(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.windowId = "@7"
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	srv := newTicketServer(t)

	sub := openTicketEvents(t, srv.URL)
	postExpectOK(t, srv.URL, "/ticket/spawn", fmt.Sprintf(`{"id":%q,"agent":"opencode"}`, tk.RecordId))
	expectAgentAttachmentsChanged(t, sub, []string{tk.RecordId})
	sub.close()

	postExpectOK(t, srv.URL, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"followed"}`, tk.RecordId))
	sub = openTicketEvents(t, srv.URL)
	postExpectOK(t, srv.URL, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"done"}`, tk.RecordId))
	expectAgentAttachmentsChanged(t, sub, []string{tk.RecordId})
}

func TestTicketEventsEmitsAgentAttachmentsChangedOnRunningStateChange(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	attached := setUpSpawnedAgent(t, engine, launcher)
	srv := newTicketServer(t)

	sub := openTicketEvents(t, srv.URL)
	launcher.agentWindows = nil
	rail := miso.EmptyRail()
	if err := spawnChecker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	expectAgentAttachmentsChanged(t, sub, []string{attached.RecordId})
}
