// Seam: web HTTP handlers — lazy Agent Chat row creation for attached sessions before any Agents
// tab list call through the miso gin router with temporary SQLite and fake opencode via service.json.
package web

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestAgentChatMessagesAndSendLazilyObserveAttachedSessionsBeforeList(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-msg"}}
	msgTicket, msgSession := spawnOneForSession(t, engine, launcher, "@7")
	launcher.agentWindows = append(launcher.agentWindows, spawn.AgentWindow{Session: "dev", WindowId: "@8", WindowName: "ticketbox-send"})
	sendTicket, sendSession := spawnOneForSession(t, engine, launcher, "@8")
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: msgSession, Directory: "/dir/lazy"},
			{ID: sendSession, Directory: "/dir/lazy"},
		}
		f.messagePages[msgSession] = map[string]string{
			"": `{"data":[{"id":"msg_lazy","time":{"created":10},"type":"user","text":"hello before list"}],"cursor":{"next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId="+msgSession, "")
	messages := decodeResp[agentChatMessagesData](t, raw)
	if messages.Error {
		t.Fatalf("GET messages before list: %+v", messages)
	}
	if messages.Data.SessionId != msgSession || len(messages.Data.Messages) != 1 || messages.Data.Messages[0].ID != "msg_lazy" {
		t.Fatalf("messages = %+v, want msg_lazy for %s", messages.Data, msgSession)
	}

	send := decodeResp[agentChatSendData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		fmt.Sprintf(`{"sessionId":%q,"text":" hello "}`, sendSession)))
	if send.Error {
		t.Fatalf("POST send before list: %+v", send)
	}
	if send.Data.SessionId != sendSession || send.Data.MessageId != "msg_web_admitted" {
		t.Fatalf("send = %+v, want %s/msg_web_admitted", send.Data, sendSession)
	}

	list := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", ""))
	if list.Error {
		t.Fatalf("GET list after lazy creates: %+v", list)
	}
	if len(list.Data.Chats) != 2 {
		t.Fatalf("chats = %+v, want one row per session without duplicates", list.Data.Chats)
	}
	msgChat := findAgentChat(list.Data.Chats, msgSession)
	sendChat := findAgentChat(list.Data.Chats, sendSession)
	if msgChat == nil || len(msgChat.AttachedTicketIds) != 1 || msgChat.AttachedTicketIds[0] != msgTicket.RecordId {
		t.Fatalf("msg chat = %+v, want attached to %s", msgChat, msgTicket.RecordId)
	}
	if sendChat == nil || len(sendChat.AttachedTicketIds) != 1 || sendChat.AttachedTicketIds[0] != sendTicket.RecordId {
		t.Fatalf("send chat = %+v, want attached to %s", sendChat, sendTicket.RecordId)
	}
}

func TestAgentChatRemovedDetachedSessionIsNotFoundWithoutRecreation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	remarkTicket := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	if resp := postStatusRemark(t, engine, remarkTicket.RecordId, ticket.StatusFollowed, "session=ses_lazy_removed"); resp.Error {
		t.Fatalf("followed remark: %+v", resp)
	}
	if resp := decodeResp[listAgentChatsData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats", "")); resp.Error {
		t.Fatalf("initial list: %+v", resp)
	}
	if resp := postStatus(t, engine, remarkTicket.RecordId, ticket.StatusReady); resp.Error {
		t.Fatalf("detach remark: %+v", resp)
	}
	if resp := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove",
		`{"sessionId":"ses_lazy_removed"}`)); resp.Error {
		t.Fatalf("remove detached chat: %+v", resp)
	}

	msgs := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/messages?sessionId=ses_lazy_removed", ""))
	if !msgs.Error || msgs.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("removed messages = %+v, want %s", msgs, ticket.ErrCodeAgentChatNotFound)
	}
	send := decodeResp[any](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/messages",
		`{"sessionId":"ses_lazy_removed","text":"hi"}`))
	if !send.Error || send.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("removed send = %+v, want %s", send, ticket.ErrCodeAgentChatNotFound)
	}
}
