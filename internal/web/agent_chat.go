package web

import (
	"encoding/json"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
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

type ShowAgentChatReq struct {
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
	SessionId   string                      `json:"sessionId"`
	MessageId   string                      `json:"messageId"`
	MessageText string                      `json:"messageText,omitempty"`
	Restored    *spawn.AgentChatRestored    `json:"restored,omitempty"`
	ModelPicker *spawn.AgentChatModelPicker `json:"modelPicker,omitempty"`
}

type CancelAgentChatMessageReq struct {
	SessionId string `json:"sessionId"`
	MessageId string `json:"messageId"`
}

type AbortAgentChatReq struct {
	SessionId string `json:"sessionId"`
	Restore   bool   `json:"restore"`
}

type AbortAgentChatRes struct {
	SessionId   string                   `json:"sessionId"`
	Interrupted bool                     `json:"interrupted"`
	Restored    *spawn.AgentChatRestored `json:"restored,omitempty"`
}

type ListAgentChatCommandsReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
}

type ListAgentChatCommandsRes struct {
	SessionId string                   `json:"sessionId"`
	Commands  []spawn.AgentChatCommand `json:"commands"`
}

type SwitchAgentChatModelReq struct {
	SessionId  string `json:"sessionId"`
	ProviderId string `json:"providerId"`
	ModelId    string `json:"modelId"`
}

type SwitchAgentChatModelRes struct {
	SessionId  string `json:"sessionId"`
	ProviderId string `json:"providerId"`
	ModelId    string `json:"modelId"`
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

type ReplyAgentChatPermissionReq struct {
	SessionId string `json:"sessionId"`
	RequestId string `json:"requestId"`
	Decision  string `json:"decision"`
}

// misoapi-http: POST /ticket/agent-chats/new
// misoapi-desc: Start a ticketless Agent Chat for an active Home Option at its current absolute path and deliver its first message; validates the request and staged images, requires the OpenCode service, pre-creates the opencode session, creates the tmux window with no initial prompt or extra prompt, records the Agent Chat with the Home snapshot and tmux target, and delivers text, images or slash-command text as a normal prompt formatted as the builtin Ticketbox prompt, a blank line, the trimmed Home Option extra prompt and another blank line when the extra prompt is non-empty, then the first user text; returns messageText with the exact composed first prompt sent to opencode on every launch response; delivery failure after launch keeps the chat and reports messageErrorCode and messageError with an empty messageId and the composed messageText in a successful response
func NewAgentChat(inb *miso.Inbound, req NewAgentChatReq) (spawn.NewChatResult, error) {
	return spawn.NewChat(inb.Rail(), sqlite.GetDB(), spawn.NewChatParam{
		Home:      req.Home,
		Text:      req.Text,
		ImageIds:  req.ImageIds,
		MessageId: req.MessageId,
	}, spawnLauncher)
}

// misoapi-http: GET /ticket/agent-chats
// misoapi-desc: List Agent Chats, paged, with current attachments, cached agent status, and createdByWorker/workerState derived from Worker Session records (active, finish_requested, finished, or empty for non-worker sessions); optional attached filters to Attached (currently running or tmux-attached) or Detached chats after the Home filter and before paging; invalid attached returns VALIDATION_FAILED
// misoapi-query: attached: true for Attached Agent Chats, false for Detached Agent Chats; omit or empty for all; any other value returns VALIDATION_FAILED
func ListAgentChats(inb *miso.Inbound, req ListAgentChatsReq) (ListAgentChatsRes, error) {
	if err := spawnChecker.ReconcileHomeChats(inb.Rail(), sqlite.GetDB(), spawnLauncher); err != nil {
		return ListAgentChatsRes{}, err
	}
	res, err := spawn.ListAgentChatsPaged(inb.Rail(), sqlite.GetDB(), spawnChecker, spawn.AgentChatListParam{Page: req.Page, Size: req.Size, Home: req.Home, Attached: inb.Query("attached")})
	if err != nil {
		return ListAgentChatsRes{}, err
	}
	if err := applyAgentChatWorkerMetadata(inb.Rail(), sqlite.GetDB(), res.Chats); err != nil {
		return ListAgentChatsRes{}, err
	}
	return ListAgentChatsRes{Page: res.Page, Size: res.Size, Total: res.Total, Chats: res.Chats}, nil
}

func applyAgentChatWorkerMetadata(rail miso.Rail, db *gorm.DB, entries []ticket.AgentChatEntry) error {
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.SessionId)
	}
	states, err := worker.SessionStatesBySessionIds(rail, db, ids)
	if err != nil {
		return err
	}
	for i := range entries {
		if state, ok := states[entries[i].SessionId]; ok {
			entries[i].CreatedByWorker = true
			entries[i].WorkerState = state
		}
	}
	return nil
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
// misoapi-desc: Get one Agent Chat with current attachments, cached agent status, and createdByWorker/workerState derived from Worker Session records (active, finish_requested, finished, or empty for non-worker sessions)
func GetAgentChatEntry(inb *miso.Inbound, req GetAgentChatEntryReq) (GetAgentChatEntryRes, error) {
	if err := spawnChecker.ReconcileHomeChats(inb.Rail(), sqlite.GetDB(), spawnLauncher); err != nil {
		return GetAgentChatEntryRes{}, err
	}
	chat, err := spawn.GetAgentChatEntry(inb.Rail(), sqlite.GetDB(), spawnChecker, req.SessionId)
	if err != nil {
		return GetAgentChatEntryRes{}, err
	}
	entries := []ticket.AgentChatEntry{chat}
	if err := applyAgentChatWorkerMetadata(inb.Rail(), sqlite.GetDB(), entries); err != nil {
		return GetAgentChatEntryRes{}, err
	}
	return GetAgentChatEntryRes{Chat: entries[0]}, nil
}

// misoapi-http: GET /ticket/agent-chats/messages
// misoapi-desc: Get Agent Chat message history from the opencode session API, including always-present revert null or {messageId, files:[{file, additions, deletions}]} from the opencode session revert state with a non-null files array in returned order, maxImages (the per-message image cap), Images sent placeholders for empty-text user messages that carried Agent Chat Images, and ordered images[] preview metadata {id, filename, contentType, size, url} on user, queued and assistant messages with relative url to GET /ticket/agent-chats/image; assistant messages extract Agent Chat Response Images from workspace file links and tool-result file entries, remove accepted links from displayed text, compaction messages carry empty images[], message files and image bytes are never returned, assistant messages extract accepted Agent Chat Local File Preview markdown links to regular markdown or HTML files inside the opencode session workspace into always-present localFiles[] {id, filename, contentType, size, relative url to GET /ticket/agent-chats/file, href} capped at 20 per message for Local access and authenticated Remote Session requests while keeping the accepted markdown links visible, other messages carry empty localFiles[], includes non-null pendingPermissions from the opencode location-filtered permission request list filtered in opencode order to the root session and same-directory descendants, and includes non-null interrupted derived live from the root opencode session outcome (true only when the root outcome is interrupted); assistant messages carry error with the OpenCode failure message when a turn failed
func GetAgentChatMessages(inb *miso.Inbound, req GetAgentChatMessagesReq) (spawn.AgentChatMessages, error) {
	return spawn.GetAgentChatMessages(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Cursor)
}

// misoapi-http: GET /ticket/agent-chats/diff
// misoapi-desc: Get the whole-session opencode diff for an Agent Chat since its newest location switch, with bounded context and a non-null files array; validates the session id, requires a known Agent Chat and the OpenCode service, maps failures to existing Agent Chat error codes, and never returns the OpenCode password
func GetAgentChatDiff(inb *miso.Inbound, req GetAgentChatDiffReq) (spawn.AgentChatDiff, error) {
	return spawn.GetAgentChatDiff(inb.Rail(), sqlite.GetDB(), req.SessionId)
}

type ListAgentChatDiffRepositoriesReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
}

type ListAgentChatDiffRepositoriesRes struct {
	Repositories []spawn.AgentChatBranchRepository `json:"repositories"`
}

// misoapi-http: GET /ticket/agent-chats/diff/repositories
// misoapi-desc: List Git repositories associated with an Agent Chat with their local branches; returns the Current Repository first, resolved from the active Home Option of the Agent Chat Home snapshot or attached ticket Homes, or from the OpenCode session location directory when no Home resolves to Git, then reported repositories ordered by first report time then directory and deduplicated by repository, with non-null repositories and branches arrays of local branches sorted ascending and each repository's checked-out local currentBranch (empty when detached); validates the session id, maps unknown chats to AGENT_CHAT_NOT_FOUND, maps git failures to AGENT_CHAT_FAILED, omits invalid, disappeared, or unresolvable fallback repositories, and calls OpenCode only for the session location fallback
func ListAgentChatDiffRepositories(inb *miso.Inbound, req ListAgentChatDiffRepositoriesReq) (ListAgentChatDiffRepositoriesRes, error) {
	res, err := spawn.ListAgentChatRepositories(inb.Rail(), sqlite.GetDB(), req.SessionId)
	if err != nil {
		return ListAgentChatDiffRepositoriesRes{}, err
	}
	return ListAgentChatDiffRepositoriesRes{Repositories: res.Repositories}, nil
}

type GetAgentChatBranchDiffReq struct {
	SessionId string `json:"sessionId" form:"sessionId"`
	Directory string `json:"directory" form:"directory"`
	Base      string `json:"base" form:"base"`
	Target    string `json:"target" form:"target"`
}

// misoapi-http: GET /ticket/agent-chats/diff/branch
// misoapi-desc: Get the committed branch diff for one repository associated with an Agent Chat, accepting the Current Repository resolved from Home Options or the OpenCode session location fallback as well as reported repositories, comparing an explicit local Base branch directly with a Target branch in base..target order so swapping Base and Target reverses the diff, with no renames, 12 context lines and a non-null files array in the normal diff file shape with worktree-root-relative paths and existing status labels; validates the session id, associated repository and local branches, returns an empty file list when Base equals Target, excludes working-tree, untracked, remote and tag changes, maps invalid input and unassociated repositories or branches to VALIDATION_FAILED, maps unknown chats to AGENT_CHAT_NOT_FOUND, maps git failures to AGENT_CHAT_FAILED, and calls OpenCode only for the session location fallback when no Home resolves to Git
func GetAgentChatBranchDiff(inb *miso.Inbound, req GetAgentChatBranchDiffReq) (spawn.AgentChatDiff, error) {
	return spawn.GetAgentChatBranchDiff(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Directory, req.Base, req.Target)
}

type ReportAgentChatRepositoriesReq struct {
	SessionId   string   `json:"sessionId"`
	Directories []string `json:"directories"`
}

type ReportAgentChatRepositoriesRes struct {
	SessionId    string                      `json:"sessionId"`
	Repositories []spawn.AgentChatRepository `json:"repositories"`
}

// misoapi-http: POST /ticket/agent-chats/repositories
// misoapi-desc: Report worktree or repository directories for a root Agent Chat; validates all directories before writing, resolves linked worktrees and subdirectories to canonical Git repository roots, deduplicates by Git repository, stores additive idempotent rows, returns repositories ordered by canonical directory ascending in a non-null array, and never calls OpenCode
func ReportAgentChatRepositories(inb *miso.Inbound, req ReportAgentChatRepositoriesReq) (ReportAgentChatRepositoriesRes, error) {
	res, err := spawn.ReportAgentChatRepositories(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Directories)
	if err != nil {
		return ReportAgentChatRepositoriesRes{}, err
	}
	return ReportAgentChatRepositoriesRes{SessionId: res.SessionId, Repositories: res.Repositories}, nil
}

// misoapi-http: GET /ticket/agent-chats/image
// misoapi-desc: Download one Agent Chat Image or Agent Chat Response Image's raw bytes with its image Content-Type, Content-Length and inline Content-Disposition filename; failures use the standard JSON envelope. Use the relative url returned in each message's images[] metadata.
// misoapi-query: sessionId: Agent Chat session id
// misoapi-query: messageId: opencode user or assistant message id, or queued inbox item id
// misoapi-query: index: non-negative 0-based previewable image index for that message
// misoapi-query: cursor: accepted for compatibility and ignored; message lookup resolves by messageId
// misoapi-query: queued: true when the message is a queued inbox item; omit, empty or false for a sent message; any other value returns VALIDATION_FAILED
// misoapi-raw
func DownloadAgentChatImage(inb *miso.Inbound) {
	indexRaw := inb.Query("index")
	messageId := strings.TrimSpace(inb.Query("messageId"))
	img, err := spawn.GetAgentChatImage(inb.Rail(), sqlite.GetDB(), spawn.AgentChatImageParam{
		SessionId: inb.Query("sessionId"),
		MessageId: inb.Query("messageId"),
		Index:     indexRaw,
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

// misoapi-http: GET /ticket/agent-chats/file
// misoapi-desc: Download one Agent Chat Local File Preview's current raw bytes from a regular markdown or HTML file inside the opencode session workspace with Content-Type text/markdown; charset=utf-8 or text/html; charset=utf-8, Content-Length, inline Content-Disposition filename, X-Content-Type-Options nosniff and Referrer-Policy no-referrer; HTML responses carry the sandbox Content-Security-Policy on every response including direct navigation; available to Local access and authenticated Remote Session requests, while non-loopback requests without a valid Remote Session or with Remote access disabled return 401 before the handler; failures use the standard JSON envelope with VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_CHAT_FILE_NOT_FOUND, AGENT_SERVICE_UNAVAILABLE, AGENT_SESSION_NOT_FOUND, AGENT_SESSION_LOCATION_NOT_FOUND or AGENT_CHAT_FAILED. Use the relative url returned in each assistant message's localFiles[] metadata.
// misoapi-query: sessionId: Agent Chat session id
// misoapi-query: messageId: opencode assistant message id
// misoapi-query: index: non-negative 0-based accepted local file index for that message
// misoapi-raw
func DownloadAgentChatFile(inb *miso.Inbound) {
	indexRaw := inb.Query("index")
	messageId := strings.TrimSpace(inb.Query("messageId"))
	file, err := spawn.GetAgentChatFile(inb.Rail(), sqlite.GetDB(), spawn.AgentChatFileParam{
		SessionId: inb.Query("sessionId"),
		MessageId: messageId,
		Index:     indexRaw,
	})
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	if err := writeAgentChatLocalFileDownload(inb, file.Filename, file.ContentType, file.Data); err != nil {
		inb.Rail().Warnf("Failed to write Agent Chat Local File %s[%s]: %v", messageId, strings.TrimSpace(indexRaw), err)
	}
}

// misoapi-http: POST /ticket/agent-chats/messages
// misoapi-desc: Send a message to an Agent Chat's opencode session with steer delivery; optional ordered imageIds (at most 20) send unbound Ticket Images as Agent Chat Images with the prompt as a normal steer prompt even when text starts with /, deleting staged image rows after success; text may be empty only when imageIds is non-empty; normal prompt sends return messageText with the exact prompt text sent to opencode including any appended Prototype Hint or Suggestion line, while Command, Compaction, /models, /undo and /redo sends omit messageText; text-only input keeps Command and Compaction behavior, with bare text-only /undo and /redo handled as local Revert commands returning {sessionId} plus optional restored {text, images} for a reverting /undo and no restored for a silent no-op, /redo or other sends, and text-only /models returning optional modelPicker {query, current?, models} from the opencode model and provider catalogs filtered to non-deprecated non-opencode -nano models ordered opencode first then by provider name while leaving messages, prompts, commands and active revert untouched; an active opencode revert is committed before delivering a prompt, /compact or another Command; optional messageId (starting with msg_) sets the client message id for normal prompt sends and is ignored by Command, Compaction and /models sends
func SendAgentChatMessage(inb *miso.Inbound, req SendAgentChatMessageReq) (SendAgentChatMessageRes, error) {
	res, err := spawn.SendAgentChatMessage(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Text, req.MessageId, req.ImageIds)
	if err != nil {
		return SendAgentChatMessageRes{}, err
	}
	return SendAgentChatMessageRes{SessionId: res.SessionId, MessageId: res.MessageId, MessageText: res.MessageText, Restored: res.Restored, ModelPicker: res.ModelPicker}, nil
}

// misoapi-http: POST /ticket/agent-chats/messages/cancel
// misoapi-desc: Cancel a still-queued user message in an Agent Chat's opencode inbox, returning cancelled true with its payload text only when the item was still queued and is absent from recent history; returns cancelled false with no error when it is no longer queued
func CancelAgentChatMessage(inb *miso.Inbound, req CancelAgentChatMessageReq) (spawn.AgentChatCancelResult, error) {
	return spawn.CancelAgentChatMessage(inb.Rail(), sqlite.GetDB(), req.SessionId, req.MessageId)
}

// misoapi-http: POST /ticket/agent-chats/messages/abort
// misoapi-desc: Interrupt the active opencode turn of an Agent Chat, calling opencode session interrupt with resume=true for the active root session first and then each active descendant in the chat session tree; optional restore true after an interrupt reports interrupted=true waits up to 30 seconds for the root session to stop, reads all raw root session messages, finds the last user message, and applies the TUI guard rejecting any shell, compaction or synthetic message and any tool part or non-empty text part after it, copies that prompt's raw text and image attachments into unbound Ticket Images at most maxImages omitting missing or undecodable images, stages an opencode revert with files=false and commits it immediately leaving workspace files untouched and no revert card, and returns optional restored {text, images} with non-null ordered images otherwise omits restored; validates the trimmed sessionId and known Agent Chat, returns {sessionId, interrupted} with success interrupted=false and no interrupt call when nothing in the tree is active, maps any restore step failure while opencode is reachable to AGENT_CHAT_FAILED and unreachable or auth failure to AGENT_SERVICE_UNAVAILABLE, stops on the first failure with VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_SERVICE_UNAVAILABLE or AGENT_CHAT_FAILED, and never closes tmux, removes the chat or session, touches Queued Messages or calls the inbox
func AbortAgentChat(inb *miso.Inbound, req AbortAgentChatReq) (AbortAgentChatRes, error) {
	res, err := spawn.AbortAgentChat(inb.Rail(), sqlite.GetDB(), req.SessionId, req.Restore)
	if err != nil {
		return AbortAgentChatRes{}, err
	}
	return AbortAgentChatRes{SessionId: res.SessionId, Interrupted: res.Interrupted, Restored: res.Restored}, nil
}

// misoapi-http: GET /ticket/agent-chats/commands
// misoapi-desc: List Commands executable by an Agent Chat, merging local compact, models, redo and undo Revert commands with OpenCode commands, local definitions winning name deduplication and sorted case-insensitively by name
func ListAgentChatCommands(inb *miso.Inbound, req ListAgentChatCommandsReq) (ListAgentChatCommandsRes, error) {
	res, err := spawn.ListAgentChatCommands(inb.Rail(), sqlite.GetDB(), req.SessionId)
	if err != nil {
		return ListAgentChatCommandsRes{}, err
	}
	return ListAgentChatCommandsRes{SessionId: res.SessionId, Commands: res.Commands}, nil
}

// misoapi-http: POST /ticket/agent-chats/model
// misoapi-desc: Switch an Agent Chat opencode session model to the selected model ref with no variant; validates trimmed sessionId, providerId and modelId, requires a known Agent Chat and the OpenCode service, forwards {model:{id,providerID}} to opencode's session model-switch route, returns {sessionId, providerId, modelId} trimmed, stores nothing, and maps failures to VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_SERVICE_UNAVAILABLE, AGENT_SESSION_NOT_FOUND or AGENT_CHAT_FAILED
func SwitchAgentChatModel(inb *miso.Inbound, req SwitchAgentChatModelReq) (SwitchAgentChatModelRes, error) {
	res, err := spawn.SwitchAgentChatModel(inb.Rail(), sqlite.GetDB(), req.SessionId, req.ProviderId, req.ModelId)
	if err != nil {
		return SwitchAgentChatModelRes{}, err
	}
	return SwitchAgentChatModelRes{SessionId: res.SessionId, ProviderId: res.ProviderId, ModelId: res.ModelId}, nil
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
	return spawn.ReplyAgentChatForm(inb.Rail(), sqlite.GetDB(), req.SessionId, req.FormId, answer)
}

// misoapi-http: POST /ticket/agent-chats/forms/dismiss
// misoapi-desc: Dismiss a pending opencode question form by cancelling it
func DismissAgentChatForm(inb *miso.Inbound, req DismissAgentChatFormReq) (spawn.AgentChatFormResult, error) {
	return spawn.DismissAgentChatForm(inb.Rail(), req.SessionId, req.FormId)
}

// misoapi-http: POST /ticket/agent-chats/permissions/reply
// misoapi-desc: Reply to a pending opencode Permission Request owned by an Agent Chat session tree; validates trimmed sessionId, requestId and decision (once, always or reject), requires a known Agent Chat and a request pending in that chat's session tree, proxies the decision to opencode's session permission reply endpoint with no message, and returns {sessionId, requestId, pendingPermissions} with the updated non-null pending list from opencode (best-effort: when the refresh fails the response still succeeds with the pre-reply list minus the answered request); maps failures to VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_PERMISSION_NOT_FOUND, AGENT_PERMISSION_INVALID, AGENT_PERMISSION_FAILED or AGENT_SERVICE_UNAVAILABLE
func ReplyAgentChatPermission(inb *miso.Inbound, req ReplyAgentChatPermissionReq) (spawn.AgentChatPermissionReplyResult, error) {
	return spawn.ReplyAgentChatPermission(inb.Rail(), sqlite.GetDB(), req.SessionId, req.RequestId, req.Decision)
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
// misoapi-desc: Attach an Agent Chat, binding and focusing an existing live tmux window (opencode process window or recorded live target) or creating a new tmux window in the most recently active tmux session using its existing opencode session without an initial prompt
func AttachAgentChatTmux(inb *miso.Inbound, req AttachAgentChatTmuxReq) (spawn.AttachAgentChatTmuxResult, error) {
	return spawn.AttachAgentChatTmux(inb.Rail(), sqlite.GetDB(), req.SessionId, spawnLauncher, spawnTerminal, spawnChecker)
}

// misoapi-http: POST /ticket/agent-chats/show
// misoapi-desc: Focus an existing Agent Chat's live tmux window for attached tmux clients and activate their terminal apps, or open macOS Terminal attached when no client is attached; validates the session id and existing Agent Chat, marks the chat stopped and returns AGENT_NOT_RUNNING when no live window exists, and maps tmux or terminal failures to AGENT_SHOW_FAILED
func ShowAgentChat(inb *miso.Inbound, req ShowAgentChatReq) (spawn.ShowResult, error) {
	return spawn.ShowAgentChat(inb.Rail(), sqlite.GetDB(), req.SessionId, spawnLauncher, spawnTerminal, spawnChecker)
}
