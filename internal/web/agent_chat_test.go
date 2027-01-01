// Seam: web HTTP handlers — GET /ticket/agent-chats, POST /ticket/agent-chats/remove,
// Agent Attachment sessionId/unread projection and agent-chats-changed SSE over the miso gin router.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

type listAgentChatsData struct {
	Chats []ticket.AgentChatEntry `json:"chats"`
}

type removeAgentChatData struct {
	SessionId string `json:"sessionId"`
}

func TestAgentChatsEndpointReturnsEmptyArrayAndListsAttachedAndDetached(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	rawEmpty := serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")
	if !strings.Contains(rawEmpty.Body.String(), `"chats":[]`) {
		t.Fatalf("empty list body = %s, want chats empty array", rawEmpty.Body.String())
	}
	empty := decodeResp[listAgentChatsData](t, rawEmpty)
	if empty.Error || len(empty.Data.Chats) != 0 {
		t.Fatalf("empty list = %+v, want no chats", empty)
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	remarkTk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, remarkTk.RecordId, ticket.StatusFollowed, "session=ses_remark_web"); resp.Error {
		t.Fatalf("remark followed: %+v", resp)
	}
	deletedTk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, deletedTk.RecordId, ticket.StatusFollowed, "session=ses_deleted_web"); resp.Error {
		t.Fatalf("deleted remark followed: %+v", resp)
	}
	if resp := postID(t, engine, "/ticket/delete", deletedTk.RecordId); resp.Error {
		t.Fatalf("delete remark ticket: %+v", resp)
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat"}}
		f.active = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats: %+v", resp)
	}
	if len(resp.Data.Chats) != 2 {
		t.Fatalf("chats = %+v, want stored and remark sessions", resp.Data.Chats)
	}
	stored := findAgentChat(resp.Data.Chats, sessionId)
	if stored == nil {
		t.Fatalf("chats = %+v, missing %s", resp.Data.Chats, sessionId)
	}
	if stored.Agent != "opencode" || stored.Unread {
		t.Fatalf("stored chat = %+v, want opencode unread false after working transition", stored)
	}
	if len(stored.AttachedTicketIds) != 1 || stored.AttachedTicketIds[0] != tk.RecordId {
		t.Fatalf("stored attachedTicketIds = %v, want [%s]", stored.AttachedTicketIds, tk.RecordId)
	}
	if !stored.Running || stored.SessionStatus != "working" || stored.SessionStatusLabel != "Working" {
		t.Fatalf("stored status = running %v status %q label %q, want working", stored.Running, stored.SessionStatus, stored.SessionStatusLabel)
	}
	if stored.CreatedAt.IsZero() {
		t.Fatal("stored createdAt is zero")
	}
	remark := findAgentChat(resp.Data.Chats, "ses_remark_web")
	if remark == nil {
		t.Fatalf("chats = %+v, missing ses_remark_web", resp.Data.Chats)
	}
	if len(remark.AttachedTicketIds) != 1 || remark.AttachedTicketIds[0] != remarkTk.RecordId {
		t.Fatalf("remark attachedTicketIds = %v, want [%s]", remark.AttachedTicketIds, remarkTk.RecordId)
	}
	if remark.Agent != "opencode" || remark.Running || remark.SessionStatus != "" || remark.SessionStatusLabel != "" {
		t.Fatalf("remark chat = %+v, want opencode, not running, empty status", remark)
	}
	if findAgentChat(resp.Data.Chats, "ses_deleted_web") != nil {
		t.Fatalf("chats = %+v, deleted ticket session must not be listed", resp.Data.Chats)
	}
	if resp.Data.Chats[0].SessionId != sessionId {
		t.Fatalf("first chat = %+v, want working stored chat first", resp.Data.Chats[0])
	}

	oc.set(func(f *webFakeOpenCode) {
		f.formItems["/dir-agent-chat"] = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus waiting: %v", err)
	}
	waitingResp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if waitingResp.Error {
		t.Fatalf("GET /ticket/agent-chats waiting: %+v", waitingResp)
	}
	waiting := findAgentChat(waitingResp.Data.Chats, sessionId)
	if waiting == nil || waiting.SessionStatus != "waiting" || waiting.SessionStatusLabel != "Waiting" {
		t.Fatalf("waiting chat = %+v, want status waiting label Waiting", waiting)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.formItems["/dir-agent-chat"] = nil
	})

	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("stored followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("stored done: %+v", resp)
	}
	linked := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if linked.Error {
		t.Fatalf("GET /ticket/agent-chats after done: %+v", linked)
	}
	linkedChat := findAgentChat(linked.Data.Chats, sessionId)
	if linkedChat == nil || linkedChat.AttachedTicketIds == nil || len(linkedChat.AttachedTicketIds) != 1 || linkedChat.AttachedTicketIds[0] != tk.RecordId {
		t.Fatalf("linked done chat = %+v, want attached to %s", linkedChat, tk.RecordId)
	}
	if resp := postID(t, engine, "/ticket/delete", tk.RecordId); resp.Error {
		t.Fatalf("delete done ticket: %+v", resp)
	}
	base := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	if err := testDB.Model(&ticket.AgentChat{}).Where("session_id = ?", sessionId).Update("created_at", atom.WrapTime(base.Add(time.Minute))).Error; err != nil {
		t.Fatalf("set stored created_at: %v", err)
	}
	if err := testDB.Model(&ticket.AgentChat{}).Where("session_id = ?", "ses_remark_web").Update("created_at", atom.WrapTime(base)).Error; err != nil {
		t.Fatalf("set remark created_at: %v", err)
	}
	after := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if after.Error {
		t.Fatalf("GET /ticket/agent-chats after delete: %+v", after)
	}
	detached := findAgentChat(after.Data.Chats, sessionId)
	if detached == nil {
		t.Fatalf("chats after delete = %+v, detached row must remain", after.Data.Chats)
	}
	if detached.AttachedTicketIds == nil || len(detached.AttachedTicketIds) != 0 {
		t.Fatalf("detached attachedTicketIds = %#v, want empty array", detached.AttachedTicketIds)
	}
	if detached.Running || detached.SessionStatus != "" || detached.SessionStatusLabel != "" {
		t.Fatalf("detached status = %+v, want not running and empty status", detached)
	}
	if len(after.Data.Chats) != 2 || after.Data.Chats[0].SessionId != sessionId {
		t.Fatalf("ordered chats after delete = %+v, want newer detached chat first", after.Data.Chats)
	}
	if raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""); !strings.Contains(raw.Body.String(), `"attachedTicketIds":[]`) {
		t.Fatalf("body = %s, want empty attachedTicketIds array", raw.Body.String())
	}
}

func TestRemoveAgentChatEndpointFailureCodesAndDetachedRemoval(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")

	postRemove := func(sessionId string) miso.GnResp[removeAgentChatData] {
		t.Helper()
		before := oc.requestCount()
		resp := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
			fmt.Sprintf(`{"sessionId":%q}`, sessionId)))
		if after := oc.requestCount(); after != before {
			t.Fatalf("opencode requests after remove %q = %d, want unchanged %d", sessionId, after, before)
		}
		return resp
	}

	if resp := postRemove("  "); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank remove = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := postRemove("ses_missing"); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("missing remove = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error || len(resp.Data.Chats) != 1 {
		t.Fatalf("list after registration = %+v, want one chat", resp)
	}
	if resp := postRemove(sessionId); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("attached remove = %+v, want %s", resp, ticket.ErrCodeAgentChatAttached)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if resp := postRemove(sessionId); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatAttached {
		t.Fatalf("linked done remove = %+v, want %s", resp, ticket.ErrCodeAgentChatAttached)
	}
	if resp := postID(t, engine, "/ticket/delete", tk.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	ok := postRemove(sessionId)
	if ok.Error || ok.Data.SessionId != sessionId {
		t.Fatalf("detached remove = %+v, want success sessionId", ok)
	}
	if resp := postRemove(sessionId); !resp.Error || resp.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("second remove = %+v, want %s", resp, ticket.ErrCodeAgentChatNotFound)
	}
	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error || len(list.Data.Chats) != 0 {
		t.Fatalf("list after remove = %+v, want empty chats", list)
	}
}

func (f *webFakeOpenCode) requestCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests
}

func TestAgentAttachmentProjectionIncludesSessionIdAndUnread(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")

	rawList := serve(t, engine, http.MethodGet, "/ticket/list", "")
	list := decodeResp[ListTicketRes](t, rawList)
	if list.Error {
		t.Fatalf("list: %+v", list)
	}
	var got *ticket.AgentAttachment
	for _, entry := range list.Data.Tickets {
		if entry.RecordId == tk.RecordId {
			got = entry.AgentAttachment
		}
	}
	if got == nil {
		t.Fatal("list agentAttachment = nil")
	}
	if got.SessionId != sessionId || got.Unread {
		t.Fatalf("list projection sessionId=%q unread=%v, want %q false before row exists", got.SessionId, got.Unread, sessionId)
	}
	if got.Agent != "opencode" || got.TmuxSession != "dev" || got.TmuxWindow != "ticketbox-t" {
		t.Fatalf("list projection changed existing fields: %+v", got)
	}
	attachmentResp := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, ""))
	if attachmentResp.Error || attachmentResp.Data.AgentAttachment == nil {
		t.Fatalf("attachment response = %+v, want attachment", attachmentResp)
	}
	if attachmentResp.Data.AgentAttachment.SessionId != sessionId || attachmentResp.Data.AgentAttachment.Unread {
		t.Fatalf("attachment projection = %+v, want sessionId %s unread false", attachmentResp.Data.AgentAttachment, sessionId)
	}

	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error {
		t.Fatalf("list agent chats: %+v", resp)
	}
	if err := testDB.Model(&ticket.AgentChat{}).Where("session_id = ?", sessionId).Update("unread", true).Error; err != nil {
		t.Fatalf("mark unread: %v", err)
	}
	rawList = serve(t, engine, http.MethodGet, "/ticket/list", "")
	if !strings.Contains(rawList.Body.String(), `"sessionId":"`+sessionId+`"`) || !strings.Contains(rawList.Body.String(), `"unread":true`) {
		t.Fatalf("list body = %s, want sessionId and unread true", rawList.Body.String())
	}
	list = decodeResp[ListTicketRes](t, rawList)
	for _, entry := range list.Data.Tickets {
		if entry.RecordId == tk.RecordId {
			got = entry.AgentAttachment
		}
	}
	if got == nil || !got.Unread || got.SessionId != sessionId {
		t.Fatalf("list projection after unread = %+v, want sessionId %s unread true", got, sessionId)
	}
	attachmentResp = decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, ""))
	if attachmentResp.Error || attachmentResp.Data.AgentAttachment == nil || !attachmentResp.Data.AgentAttachment.Unread {
		t.Fatalf("attachment projection after unread = %+v, want unread true", attachmentResp)
	}
}

func TestTicketEventsEmitsAgentChatsChanged(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error {
		t.Fatalf("list agent chats: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if resp := postID(t, engine, "/ticket/delete", tk.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)

	postExpectOK(t, srv.URL, "/ticket/agent-chats/remove", fmt.Sprintf(`{"sessionId":%q}`, sessionId))
	expectAgentChatsChanged(t, sub, []string{sessionId})
}

func TestTicketEventsEmitsAgentChatsChangedOnAttachmentAndStatusChange(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	remarkTk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)
	postExpectOK(t, srv.URL, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"followed","remark":"session=ses_event_chat"}`, remarkTk.RecordId))
	expectAgentChatsChanged(t, sub, []string{"ses_event_chat"})
	sub.close()

	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-agent-chat-event"}}
		f.active = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus working: %v", err)
	}
	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error {
		t.Fatalf("list agent chats: %+v", resp)
	}
	sub = openTicketEvents(t, srv.URL)
	oc.set(func(f *webFakeOpenCode) {
		f.active = nil
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Outcome: "failed", Directory: "/dir-agent-chat-event"}}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus error: %v", err)
	}
	expectAgentChatsChanged(t, sub, []string{sessionId})
	sub.close()

	sub = openTicketEvents(t, srv.URL)
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t", Dead: true}}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check stopped: %v", err)
	}
	expectAgentChatsChanged(t, sub, []string{sessionId})
	sub.close()

	sub = openTicketEvents(t, srv.URL)
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	expectAgentChatsChanged(t, sub, []string{sessionId})
}

func findAgentChat(chats []ticket.AgentChatEntry, sessionId string) *ticket.AgentChatEntry {
	for i := range chats {
		if chats[i].SessionId == sessionId {
			return &chats[i]
		}
	}
	return nil
}

func expectAgentChatsChanged(t *testing.T, sub *ticketSubscriber, wantIds []string) {
	t.Helper()
	const wantEvent = ticket.EventAgentChatsChanged
	timeout := time.After(2 * time.Second)
	event := ""
	data := ""
	for {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatal("SSE stream closed before agent-chats-changed event")
			}
			switch {
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			case line == "" && data != "":
				if event == wantEvent {
					var payload ticket.AgentChatsChanged
					if err := json.Unmarshal([]byte(data), &payload); err != nil {
						t.Fatalf("decode agent-chats-changed data %q: %v", data, err)
					}
					if len(payload.SessionIds) != len(wantIds) {
						t.Fatalf("agent-chats-changed sessionIds = %v, want %v", payload.SessionIds, wantIds)
					}
					for i := range wantIds {
						if payload.SessionIds[i] != wantIds[i] {
							t.Fatalf("agent-chats-changed sessionIds = %v, want %v", payload.SessionIds, wantIds)
						}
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
