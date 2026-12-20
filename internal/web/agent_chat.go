package web

import (
	"encoding/json"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

type ListAgentChatsRes struct {
	Chats []ticket.AgentChatEntry `json:"chats"`
}

type GetAgentChatMessagesReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
	Cursor    string `json:"cursor" form:"cursor"`
}

type RemoveAgentChatReq struct {
	SessionId string `json:"sessionId"`
}

type CloseAgentChatTmuxReq struct {
	SessionId string `json:"sessionId"`
}

type RemoveAgentChatRes struct {
	SessionId string `json:"sessionId"`
}

type MarkAgentChatReadReq struct {
	SessionId string `json:"sessionId"`
}

type MarkAgentChatReadRes struct {
	SessionId string `json:"sessionId"`
	Unread    bool   `json:"unread"`
}

type SendAgentChatMessageReq struct {
	SessionId string `json:"sessionId"`
	Text      string `json:"text"`
}

type SendAgentChatMessageRes struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
}

type ReplyAgentChatFormReq struct {
	SessionId string          `json:"sessionId"`
	FormId    string          `json:"formId"`
	Answer    json.RawMessage `json:"answer"`
}

type DismissAgentChatFormReq struct {
	SessionId string `json:"sessionId"`
	FormId    string `json:"formId"`
}

// misoapi-http: GET /ticket/agent-chats
// misoapi-desc: List Agent Chats with current attachments and cached agent status
func ListAgentChats(inb *miso.Inbound) (ListAgentChatsRes, error) {
	chats, err := spawn.ListAgentChats(inb.Rail(), sqlite.GetDB(), spawnChecker)
	if err != nil {
		return ListAgentChatsRes{}, err
	}
	return ListAgentChatsRes{Chats: chats}, nil
}

// misoapi-http: GET /ticket/agent-chats/messages
// misoapi-desc: Get Agent Chat text message history from the opencode session API
func GetAgentChatMessages(inb *miso.Inbound, req GetAgentChatMessagesReq) (spawn.AgentChatMessages, error) {
	return spawn.GetAgentChatMessages(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Cursor)
}

// misoapi-http: POST /ticket/agent-chats/messages
// misoapi-desc: Send a text message to an Agent Chat's opencode session with steer delivery
func SendAgentChatMessage(inb *miso.Inbound, req SendAgentChatMessageReq) (SendAgentChatMessageRes, error) {
	res, err := spawn.SendAgentChatMessage(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Text)
	if err != nil {
		return SendAgentChatMessageRes{}, err
	}
	return SendAgentChatMessageRes{SessionId: res.SessionId, MessageId: res.MessageId}, nil
}

// misoapi-http: POST /ticket/agent-chats/forms/reply
// misoapi-desc: Reply to a pending opencode question form for its owning session
func ReplyAgentChatForm(inb *miso.Inbound, req ReplyAgentChatFormReq) (spawn.AgentChatFormResult, error) {
	var answer map[string]any
	if len(req.Answer) > 0 {
		if err := json.Unmarshal(req.Answer, &answer); err != nil {
			return spawn.AgentChatFormResult{}, errs.NewErrfCode(spawn.ErrCodeValidationFailed, "A valid answer map is required")
		}
	}
	return spawn.ReplyAgentChatForm(inb.Rail(), req.SessionId, req.FormId, answer)
}

// misoapi-http: POST /ticket/agent-chats/forms/dismiss
// misoapi-desc: Dismiss a pending opencode question form by cancelling it
func DismissAgentChatForm(inb *miso.Inbound, req DismissAgentChatFormReq) (spawn.AgentChatFormResult, error) {
	return spawn.DismissAgentChatForm(inb.Rail(), req.SessionId, req.FormId)
}

// misoapi-http: POST /ticket/agent-chats/read
// misoapi-desc: Mark an Agent Chat read and clear its unread activity flag
func MarkAgentChatRead(inb *miso.Inbound, req MarkAgentChatReadReq) (MarkAgentChatReadRes, error) {
	res, err := ticket.MarkAgentChatRead(inb.Rail(), sqlite.GetDB(), req.SessionId)
	if err != nil {
		return MarkAgentChatReadRes{}, err
	}
	return MarkAgentChatReadRes{SessionId: res.SessionId, Unread: res.Unread}, nil
}

// misoapi-http: POST /ticket/agent-chats/remove
// misoapi-desc: Remove a detached Agent Chat row without touching the opencode session
func RemoveAgentChat(inb *miso.Inbound, req RemoveAgentChatReq) (RemoveAgentChatRes, error) {
	res, err := ticket.RemoveAgentChat(inb.Rail(), sqlite.GetDB(), req.SessionId)
	if err != nil {
		return RemoveAgentChatRes{}, err
	}
	return RemoveAgentChatRes{SessionId: res.SessionId}, nil
}

// misoapi-http: POST /ticket/agent-chats/tmux/close
// misoapi-desc: Close an Agent Chat's opencode tmux window
func CloseAgentChatTmux(inb *miso.Inbound, req CloseAgentChatTmuxReq) (spawn.CloseAgentChatTmuxResult, error) {
	return spawn.CloseAgentChatTmux(inb.Rail(), sqlite.GetDB(), req.SessionId, spawnLauncher, spawnChecker)
}
