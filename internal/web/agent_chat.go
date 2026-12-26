package web

import (
	"encoding/json"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

type NewAgentChatReq struct {
	Home      string   `json:"home"`
	Text      string   `json:"text"`
	ImageIds  []string `json:"imageIds"`
	MessageId string   `json:"messageId"`
}

type ListAgentChatsReq struct {
	Page int    `json:"page" form:"page"`
	Size int    `json:"size" form:"size"`
	Home string `json:"home" form:"home"`
}

type ListAgentChatsRes struct {
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
	Total int64                   `json:"total"`
	Chats []ticket.AgentChatEntry `json:"chats"`
}

type ListUnknownAgentChatsRes struct {
	Sessions []spawn.UnknownAgentSession `json:"sessions"`
}

type AttachUnknownAgentChatReq struct {
	SessionId string `json:"sessionId"`
}

type GetAgentChatEntryReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
}

type GetAgentChatEntryRes struct {
	Chat ticket.AgentChatEntry `json:"chat"`
}

type GetAgentChatMessagesReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
	Cursor    string `json:"cursor" form:"cursor"`
}

type GetAgentChatDiffReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
}

type RemoveAgentChatReq struct {
	SessionId string `json:"sessionId"`
}

type CloseAgentChatTmuxReq struct {
	SessionId string `json:"sessionId"`
}

type AttachAgentChatTmuxReq struct {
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
	SessionId string   `json:"sessionId"`
	Text      string   `json:"text"`
	MessageId string   `json:"messageId"`
	ImageIds  []string `json:"imageIds"`
}

type SendAgentChatMessageRes struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
}

type CancelAgentChatMessageReq struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
}

type ListAgentChatCommandsReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
}

type ListAgentChatCommandsRes struct {
	SessionId string                   `json:"sessionId"`
	Commands  []spawn.AgentChatCommand `json:"commands"`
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

// misoapi-http: POST /ticket/agent-chats/new
// misoapi-desc: Start a ticketless Agent Chat for an active Home Option at its current absolute path and deliver its first message; validates the request and staged images, requires the OpenCode service, pre-creates the opencode session, creates the tmux window with no initial prompt or extra prompt, records the Agent Chat with the Home snapshot and tmux target, and delivers text, images or a slash command with existing send semantics; delivery failure after launch keeps the chat and reports messageErrorCode and messageError in a successful response
func NewAgentChat(inb *miso.Inbound, req NewAgentChatReq) (spawn.NewChatResult, error) {
	return spawn.NewChat(inb.Rail(), sqlite.GetDB(), spawn.NewChatParam{
		Home:      req.Home,
		Text:      req.Text,
		ImageIds:  req.ImageIds,
		MessageId: req.MessageId,
	}, spawnLauncher)
}

// misoapi-http: GET /ticket/agent-chats
// misoapi-desc: List Agent Chats, paged, with current attachments and cached agent status
func ListAgentChats(inb *miso.Inbound, req ListAgentChatsReq) (ListAgentChatsRes, error) {
	if err := spawnChecker.ReconcileHomeChats(inb.Rail(), sqlite.GetDB(), spawnLauncher); err != nil {
		return ListAgentChatsRes{}, err
	}
	res, err := spawn.ListAgentChatsPaged(inb.Rail(), sqlite.GetDB(), spawnChecker, spawn.AgentChatListParam{Page: req.Page, Size: req.Size, Home: req.Home})
	if err != nil {
		return ListAgentChatsRes{}, err
	}
	return ListAgentChatsRes{Page: res.Page, Size: res.Size, Total: res.Total, Chats: res.Chats}, nil
}

// misoapi-http: GET /ticket/agent-chats/unknown
// misoapi-desc: List root opencode sessions with no Agent Chat and not referenced by ticketbox, with best-effort session status
func ListUnknownAgentChats(inb *miso.Inbound) (ListUnknownAgentChatsRes, error) {
	sessions, err := spawn.ListUnknownAgentSessions(inb.Rail(), sqlite.GetDB())
	if err != nil {
		return ListUnknownAgentChatsRes{}, err
	}
	if sessions == nil {
		sessions = make([]spawn.UnknownAgentSession, 0)
	}
	return ListUnknownAgentChatsRes{Sessions: sessions}, nil
}

// misoapi-http: POST /ticket/agent-chats/unknown/attach
// misoapi-desc: Attach an Unknown Session as a new Agent Chat by binding its live tmux window, attaching chat-only, or spawning one tmux window
func AttachUnknownAgentChat(inb *miso.Inbound, req AttachUnknownAgentChatReq) (spawn.AttachUnknownAgentSessionResult, error) {
	return spawn.AttachUnknownAgentSession(inb.Rail(), sqlite.GetDB(), req.SessionId, spawnLauncher)
}

// misoapi-http: GET /ticket/agent-chats/entry
// misoapi-desc: Get one Agent Chat with current attachments and cached agent status
func GetAgentChatEntry(inb *miso.Inbound, req GetAgentChatEntryReq) (GetAgentChatEntryRes, error) {
	if err := spawnChecker.ReconcileHomeChats(inb.Rail(), sqlite.GetDB(), spawnLauncher); err != nil {
		return GetAgentChatEntryRes{}, err
	}
	chat, err := spawn.GetAgentChatEntry(inb.Rail(), sqlite.GetDB(), spawnChecker, req.SessionId)
	if err != nil {
		return GetAgentChatEntryRes{}, err
	}
	return GetAgentChatEntryRes{Chat: chat}, nil
}

// misoapi-http: GET /ticket/agent-chats/messages
// misoapi-desc: Get Agent Chat message history from the opencode session API, including maxImages (the per-message image cap), Images sent placeholders for empty-text user messages that carried Agent Chat Images, and ordered images[] preview metadata {id, filename, contentType, size, url} on user, queued and assistant messages with relative url to GET /ticket/agent-chats/image; assistant messages extract Agent Chat Response Images from workspace file links and tool-result file entries, remove accepted links from displayed text, compaction messages carry empty images[], and message files and image bytes are never returned
func GetAgentChatMessages(inb *miso.Inbound, req GetAgentChatMessagesReq) (spawn.AgentChatMessages, error) {
	return spawn.GetAgentChatMessages(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Cursor)
}

// misoapi-http: GET /ticket/agent-chats/diff
// misoapi-desc: Get the whole-session opencode diff for an Agent Chat since its newest location switch, with bounded context and a non-null files array; validates the session id, requires a known Agent Chat and the OpenCode service, maps failures to existing Agent Chat error codes, and never returns the OpenCode password
func GetAgentChatDiff(inb *miso.Inbound, req GetAgentChatDiffReq) (spawn.AgentChatDiff, error) {
	return spawn.GetAgentChatDiff(inb.Rail(), sqlite.GetDB(), req.SessionId)
}

// misoapi-http: GET /ticket/agent-chats/image
// misoapi-desc: Download one Agent Chat Image or Agent Chat Response Image's raw bytes with its image Content-Type, Content-Length and inline Content-Disposition filename; failures use the standard JSON envelope. Use the relative url returned in each message's images[] metadata.
// misoapi-query: sessionId: Agent Chat session id
// misoapi-query: messageId: opencode user or assistant message id, or queued inbox item id
// misoapi-query: index: non-negative 0-based previewable image index for that message
// misoapi-query: cursor: opencode message page cursor the message was listed from; omit for the latest page
// misoapi-query: queued: true when the message is a queued inbox item; omit, empty or false for a sent message; any other value returns VALIDATION_FAILED
// misoapi-raw
func DownloadAgentChatImage(inb *miso.Inbound) {
	indexRaw := inb.Query("index")
	messageId := strings.TrimSpace(inb.Query("messageId"))
	img, err := spawn.GetAgentChatImage(inb.Rail(), sqlite.GetDB(), spawn.AgentChatImageParam{
		SessionId: inb.Query("sessionId"),
		MessageId: inb.Query("messageId"),
		Index:     indexRaw,
		Cursor:    inb.Query("cursor"),
		Queued:    inb.Query("queued"),
	})
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	if err := writeImageDownload(inb, img.Filename, img.ContentType, img.Data); err != nil {
		inb.Rail().Warnf("Failed to write Agent Chat Image %s[%s]: %v", messageId, strings.TrimSpace(indexRaw), err)
	}
}

// misoapi-http: POST /ticket/agent-chats/messages
// misoapi-desc: Send a message to an Agent Chat's opencode session with steer delivery; optional ordered imageIds (at most 20) send unbound Ticket Images as Agent Chat Images with the prompt as a normal steer prompt even when text starts with /, deleting staged image rows after success; text may be empty only when imageIds is non-empty; text-only input keeps Command and Compaction behavior; optional messageId (starting with msg_) sets the client message id for normal prompt sends and is ignored by Command and Compaction sends
func SendAgentChatMessage(inb *miso.Inbound, req SendAgentChatMessageReq) (SendAgentChatMessageRes, error) {
	res, err := spawn.SendAgentChatMessage(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Text, req.MessageId, req.ImageIds)
	if err != nil {
		return SendAgentChatMessageRes{}, err
	}
	return SendAgentChatMessageRes{SessionId: res.SessionId, MessageId: res.MessageId}, nil
}

// misoapi-http: POST /ticket/agent-chats/messages/cancel
// misoapi-desc: Cancel a still-queued user message in an Agent Chat's opencode inbox, returning cancelled true with its payload text only when the item was still queued and is absent from recent history; returns cancelled false with no error when it is no longer queued
func CancelAgentChatMessage(inb *miso.Inbound, req CancelAgentChatMessageReq) (spawn.AgentChatCancelResult, error) {
	return spawn.CancelAgentChatMessage(inb.Rail(), sqlite.GetDB(), req.SessionId, req.MessageId)
}

// misoapi-http: GET /ticket/agent-chats/commands
// misoapi-desc: List Commands executable by an Agent Chat, merging local compact with OpenCode commands
func ListAgentChatCommands(inb *miso.Inbound, req ListAgentChatCommandsReq) (ListAgentChatCommandsRes, error) {
	res, err := spawn.ListAgentChatCommands(inb.Rail(), sqlite.GetDB(), req.SessionId)
	if err != nil {
		return ListAgentChatCommandsRes{}, err
	}
	return ListAgentChatCommandsRes{SessionId: res.SessionId, Commands: res.Commands}, nil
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
	if err := spawnChecker.ReconcileHomeChats(inb.Rail(), sqlite.GetDB(), spawnLauncher); err != nil {
		return RemoveAgentChatRes{}, err
	}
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

// misoapi-http: POST /ticket/agent-chats/tmux/attach
// misoapi-desc: Attach a Not Running Agent Chat to a new tmux window in the most recently active tmux session using its existing opencode session without an initial prompt
func AttachAgentChatTmux(inb *miso.Inbound, req AttachAgentChatTmuxReq) (spawn.AttachAgentChatTmuxResult, error) {
	return spawn.AttachAgentChatTmux(inb.Rail(), sqlite.GetDB(), req.SessionId, spawnLauncher, spawnChecker)
}
