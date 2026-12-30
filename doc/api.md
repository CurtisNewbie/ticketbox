# API Endpoints

## Contents

- [POST /ticket/agent-chats/new](#post-ticketagent-chatsnew)
- [GET /ticket/agent-chats](#get-ticketagent-chats)
- [GET /ticket/agent-chats/unknown](#get-ticketagent-chatsunknown)
- [POST /ticket/agent-chats/unknown/attach](#post-ticketagent-chatsunknownattach)
- [GET /ticket/agent-chats/entry](#get-ticketagent-chatsentry)
- [GET /ticket/agent-chats/messages](#get-ticketagent-chatsmessages)
- [GET /ticket/agent-chats/diff](#get-ticketagent-chatsdiff)
- [GET /ticket/agent-chats/diff/repositories](#get-ticketagent-chatsdiffrepositories)
- [GET /ticket/agent-chats/diff/branch](#get-ticketagent-chatsdiffbranch)
- [POST /ticket/agent-chats/repositories](#post-ticketagent-chatsrepositories)
- [GET /ticket/agent-chats/image](#get-ticketagent-chatsimage)
- [GET /ticket/agent-chats/file](#get-ticketagent-chatsfile)
- [POST /ticket/agent-chats/messages](#post-ticketagent-chatsmessages)
- [POST /ticket/agent-chats/messages/cancel](#post-ticketagent-chatsmessagescancel)
- [POST /ticket/agent-chats/messages/abort](#post-ticketagent-chatsmessagesabort)
- [GET /ticket/agent-chats/commands](#get-ticketagent-chatscommands)
- [POST /ticket/agent-chats/forms/reply](#post-ticketagent-chatsformsreply)
- [POST /ticket/agent-chats/forms/dismiss](#post-ticketagent-chatsformsdismiss)
- [POST /ticket/agent-chats/permissions/reply](#post-ticketagent-chatspermissionsreply)
- [POST /ticket/agent-chats/read](#post-ticketagent-chatsread)
- [POST /ticket/agent-chats/remove](#post-ticketagent-chatsremove)
- [POST /ticket/agent-chats/tmux/close](#post-ticketagent-chatstmuxclose)
- [POST /ticket/agent-chats/tmux/attach](#post-ticketagent-chatstmuxattach)
- [POST /ticket/agent-chats/show](#post-ticketagent-chatsshow)
- [POST /ticket/artifact](#post-ticketartifact)
- [POST /ticket/agent-chats/artifacts/remove](#post-ticketagent-chatsartifactsremove)
- [GET /ticket/artifact](#get-ticketartifact)
- [POST /edit-draft/ticket/save](#post-edit-draftticketsave)
- [GET /edit-draft/ticket](#get-edit-draftticket)
- [POST /edit-draft/ticket/discard](#post-edit-draftticketdiscard)
- [GET /edit-draft/ticket/list](#get-edit-draftticketlist)
- [POST /edit-draft/new/save](#post-edit-draftnewsave)
- [GET /edit-draft/new/list](#get-edit-draftnewlist)
- [POST /edit-draft/new/discard](#post-edit-draftnewdiscard)
- [GET /home-option/list](#get-home-optionlist)
- [POST /home-option/create](#post-home-optioncreate)
- [POST /home-option/update](#post-home-optionupdate)
- [POST /home-option/delete](#post-home-optiondelete)
- [POST /ticket/image](#post-ticketimage)
- [GET /ticket/image](#get-ticketimage)
- [GET /remote/status](#get-remotestatus)
- [POST /remote/enabled](#post-remoteenabled)
- [POST /remote/link](#post-remotelink)
- [GET /remote/link/qr](#get-remotelinkqr)
- [GET /remote/connect](#get-remoteconnect)
- [GET /remote/sessions](#get-remotesessions)
- [POST /remote/sessions/revoke](#post-remotesessionsrevoke)
- [POST /remote/sessions/revoke-all](#post-remotesessionsrevoke-all)
- [POST /remote/session/sign-out](#post-remotesessionsign-out)
- [POST /ticket/spawn](#post-ticketspawn)
- [POST /ticket/agent/show](#post-ticketagentshow)
- [GET /ticket/agent-summary](#get-ticketagent-summary)
- [GET /ticket/events](#get-ticketevents)
- [POST /ticket/create](#post-ticketcreate)
- [GET /ticket/get](#get-ticketget)
- [POST /ticket/status](#post-ticketstatus)
- [POST /ticket/update](#post-ticketupdate)
- [POST /ticket/comment](#post-ticketcomment)
- [POST /ticket/comment/update](#post-ticketcommentupdate)
- [POST /ticket/comment/delete](#post-ticketcommentdelete)
- [GET /ticket/comments](#get-ticketcomments)
- [POST /ticket/comments/read](#post-ticketcommentsread)
- [GET /ticket/attachment](#get-ticketattachment)
- [GET /ticket/list](#get-ticketlist)
- [GET /ticket/deleted](#get-ticketdeleted)
- [POST /ticket/delete](#post-ticketdelete)
- [POST /ticket/restore](#post-ticketrestore)
- [GET /ticket/workers](#get-ticketworkers)
- [GET /ticket/workers/sessions](#get-ticketworkerssessions)
- [POST /ticket/workers/start](#post-ticketworkersstart)
- [POST /ticket/workers/stop](#post-ticketworkersstop)
- [POST /ticket/agent/session/finish](#post-ticketagentsessionfinish)

## POST /ticket/agent-chats/new

- Description: Start a ticketless Agent Chat for an active Home Option at its current absolute path and deliver its first message; validates the request and staged images, requires the OpenCode service, pre-creates the opencode session, creates the tmux window with no initial prompt or extra prompt, records the Agent Chat with the Home snapshot and tmux target, and delivers text, images or slash-command text as a normal prompt formatted as the builtin Ticketbox prompt, a blank line, the trimmed Home Option extra prompt and another blank line when the extra prompt is non-empty, then the first user text; delivery failure after launch keeps the chat and reports messageErrorCode and messageError in a successful response
- JSON Request:
    - "home": (string) 
    - "text": (string) 
    - "imageIds": ([]string) 
    - "messageId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (NewChatResult) response data
      - "sessionId": (string) 
      - "agent": (string) 
      - "home": (string) 
      - "tmuxSession": (string) 
      - "windowName": (string) 
      - "messageId": (string) 
      - "messageErrorCode": (string) 
      - "messageError": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/new' \
    -H 'Content-Type: application/json' \
    -d '{"home":"","imageIds":[],"messageId":"","text":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type NewAgentChatReq struct {
  	Home string `json:"home"`
  	Text string `json:"text"`
  	ImageIds []string `json:"imageIds"`
  	MessageId string `json:"messageId"`
  }

  type NewChatResult struct {
  	SessionId string `json:"sessionId"`
  	Agent string `json:"agent"`
  	Home string `json:"home"`
  	TmuxSession string `json:"tmuxSession"`
  	WindowName string `json:"windowName"`
  	MessageId string `json:"messageId"`
  	MessageErrorCode string `json:"messageErrorCode"`
  	MessageError string `json:"messageError"`
  }

  // Start a ticketless Agent Chat for an active Home Option at its current absolute path and deliver its first message; validates the request and staged images, requires the OpenCode service, pre-creates the opencode session, creates the tmux window with no initial prompt or extra prompt, records the Agent Chat with the Home snapshot and tmux target, and delivers text, images or slash-command text as a normal prompt formatted as the builtin Ticketbox prompt, a blank line, the trimmed Home Option extra prompt and another blank line when the extra prompt is non-empty, then the first user text; delivery failure after launch keeps the chat and reports messageErrorCode and messageError in a successful response
  func NewAgentChat(rail miso.Rail, req NewAgentChatReq) (NewChatResult, error) {
  	var res miso.GnResp[NewChatResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/new", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat NewChatResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface NewAgentChatReq {
    home?: string;
    text?: string;
    imageIds?: string[];
    messageId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: NewChatResult;
  }

  export interface NewChatResult {
    sessionId?: string;
    agent?: string;
    home?: string;
    tmuxSession?: string;
    windowName?: string;
    messageId?: string;
    messageErrorCode?: string;
    messageError?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  newAgentChat() {
    let req: NewAgentChatReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/new`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: NewChatResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats

- Description: List Agent Chats, paged, with current attachments, cached agent status, and createdByWorker/workerState derived from Worker Session records (active, finish_requested, finished, or empty for non-worker sessions); optional attached filters to Attached (currently running or tmux-attached) or Detached chats after the Home filter and before paging; invalid attached returns VALIDATION_FAILED
- Query Parameter:
  - "attached": true for Attached Agent Chats, false for Detached Agent Chats; omit or empty for all; any other value returns VALIDATION_FAILED
  - "page": 
  - "size": 
  - "home": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListAgentChatsRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "chats": ([]ticket.AgentChatEntry) 
        - "sessionId": (string) 
        - "sessionName": (string) 
        - "agent": (string) 
        - "home": (string) 
        - "homeAttached": (bool) 
        - "unread": (bool) 
        - "attachedTicketIds": ([]string) 
        - "attachedTickets": ([]ticket.AgentChatAttachedTicket) 
          - "id": (string) 
          - "title": (string) 
          - "home": (string) 
        - "createdByWorker": (bool) 
        - "workerState": (string) 
        - "running": (bool) 
        - "canCloseTmux": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "runningSubagentCount": (int) 
        - "runningSubagentNames": ([]string) 
        - "contextUsage": (*ticket.AgentChatContextUsage) 
          - "usedTokens": (int64) 
          - "limitTokens": (int64) 
          - "inputTokens": (*int64) 
          - "cacheReadTokens": (*int64) 
          - "cacheWriteTokens": (*int64) 
        - "contextUsageError": (bool) 
        - "lastResponse": (*ticket.AgentChatLastResponse) 
          - "modelId": (string) 
          - "durationMs": (int64) 
          - "outputTokens": (int64) 
        - "sessionUsage": (*ticket.AgentChatUsage) 
          - "responses": (int64) 
          - "outputTokens": (int64) 
          - "inputTokens": (int64) 
          - "cacheReadTokens": (int64) 
          - "cacheWriteTokens": (int64) 
          - "durationMs": (int64) 
        - "sessionUsageError": (bool) 
        - "createdAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats?attached=&page=&size=&home='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListAgentChatsRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	Chats []AgentChatEntry `json:"chats"`
  }

  type AgentChatEntry struct {
  	SessionId string `json:"sessionId"`
  	SessionName string `json:"sessionName"`
  	Agent string `json:"agent"`
  	Home string `json:"home"`
  	HomeAttached bool `json:"homeAttached"`
  	Unread bool `json:"unread"`
  	AttachedTicketIds []string `json:"attachedTicketIds"`
  	AttachedTickets []AgentChatAttachedTicket `json:"attachedTickets"`
  	CreatedByWorker bool `json:"createdByWorker"`
  	WorkerState string `json:"workerState"`
  	Running bool `json:"running"`
  	CanCloseTmux bool `json:"canCloseTmux"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	RunningSubagentCount int `json:"runningSubagentCount,omitempty"`
  	RunningSubagentNames []string `json:"runningSubagentNames,omitempty"`
  	ContextUsage *AgentChatContextUsage `json:"contextUsage,omitempty"`
  	ContextUsageError bool `json:"contextUsageError,omitempty"`
  	LastResponse *AgentChatLastResponse `json:"lastResponse,omitempty"`
  	SessionUsage *AgentChatUsage `json:"sessionUsage,omitempty"`
  	SessionUsageError bool `json:"sessionUsageError,omitempty"`
  	CreatedAt atom.Time `json:"createdAt"`
  }

  type AgentChatAttachedTicket struct {
  	Id string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  }

  type AgentChatContextUsage struct {
  	UsedTokens int64 `json:"usedTokens"`
  	LimitTokens int64 `json:"limitTokens"`
  	InputTokens *int64 `json:"inputTokens,omitempty"`
  	CacheReadTokens *int64 `json:"cacheReadTokens,omitempty"`
  	CacheWriteTokens *int64 `json:"cacheWriteTokens,omitempty"`
  }

  type AgentChatLastResponse struct {
  	ModelId string `json:"modelId,omitempty"`
  	DurationMs int64 `json:"durationMs,omitempty"`
  	OutputTokens int64 `json:"outputTokens,omitempty"`
  }

  type AgentChatUsage struct {
  	Responses int64 `json:"responses,omitempty"`
  	OutputTokens int64 `json:"outputTokens,omitempty"`
  	InputTokens int64 `json:"inputTokens,omitempty"`
  	CacheReadTokens int64 `json:"cacheReadTokens,omitempty"`
  	CacheWriteTokens int64 `json:"cacheWriteTokens,omitempty"`
  	DurationMs int64 `json:"durationMs,omitempty"`
  }

  // List Agent Chats, paged, with current attachments, cached agent status, and createdByWorker/workerState derived from Worker Session records (active, finish_requested, finished, or empty for non-worker sessions); optional attached filters to Attached (currently running or tmux-attached) or Detached chats after the Home filter and before paging; invalid attached returns VALIDATION_FAILED
  func ListAgentChats(rail miso.Rail, attached string, page string, size string, home string) (ListAgentChatsRes, error) {
  	var res miso.GnResp[ListAgentChatsRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats", "ticketbox").
  		AddQuery("attached", attached).
  		AddQuery("page", page).
  		AddQuery("size", size).
  		AddQuery("home", home).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListAgentChatsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListAgentChatsRes;
  }

  export interface ListAgentChatsRes {
    page?: number;
    size?: number;
    total?: number;
    chats?: AgentChatEntry[];
  }

  export interface AgentChatEntry {
    sessionId?: string;
    sessionName?: string;
    agent?: string;
    home?: string;
    homeAttached?: boolean;
    unread?: boolean;
    attachedTicketIds?: string[];
    attachedTickets?: AgentChatAttachedTicket[];
    createdByWorker?: boolean;
    workerState?: string;
    running?: boolean;
    canCloseTmux?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    runningSubagentCount?: number;
    runningSubagentNames?: string[];
    contextUsage?: AgentChatContextUsage;
    contextUsageError?: boolean;
    lastResponse?: AgentChatLastResponse;
    sessionUsage?: AgentChatUsage;
    sessionUsageError?: boolean;
    createdAt?: number;
  }

  export interface AgentChatAttachedTicket {
    id?: string;
    title?: string;
    home?: string;
  }

  export interface AgentChatContextUsage {
    usedTokens?: number;
    limitTokens?: number;
    inputTokens?: number;
    cacheReadTokens?: number;
    cacheWriteTokens?: number;
  }

  export interface AgentChatLastResponse {
    modelId?: string;
    durationMs?: number;
    outputTokens?: number;
  }

  export interface AgentChatUsage {
    responses?: number;
    outputTokens?: number;
    inputTokens?: number;
    cacheReadTokens?: number;
    cacheWriteTokens?: number;
    durationMs?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listAgentChats() {
    let attached: any | null = null;
    let page: any | null = null;
    let size: any | null = null;
    let home: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats?attached=${attached}&page=${page}&size=${size}&home=${home}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListAgentChatsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/unknown

- Description: List root opencode sessions with no Agent Chat and not referenced by ticketbox, with best-effort session status
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListUnknownAgentChatsRes) response data
      - "sessions": ([]spawn.UnknownAgentSession) 
        - "sessionId": (string) 
        - "title": (string) 
        - "directory": (string) 
        - "status": (string) 
        - "statusLabel": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/unknown'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListUnknownAgentChatsRes struct {
  	Sessions []UnknownAgentSession `json:"sessions"`
  }

  type UnknownAgentSession struct {
  	SessionId string `json:"sessionId"`
  	Title string `json:"title"`
  	Directory string `json:"directory"`
  	Status string `json:"status"`
  	StatusLabel string `json:"statusLabel"`
  }

  // List root opencode sessions with no Agent Chat and not referenced by ticketbox, with best-effort session status
  func ListUnknownAgentChats(rail miso.Rail) (ListUnknownAgentChatsRes, error) {
  	var res miso.GnResp[ListUnknownAgentChatsRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/unknown", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListUnknownAgentChatsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListUnknownAgentChatsRes;
  }

  export interface ListUnknownAgentChatsRes {
    sessions?: UnknownAgentSession[];
  }

  export interface UnknownAgentSession {
    sessionId?: string;
    title?: string;
    directory?: string;
    status?: string;
    statusLabel?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listUnknownAgentChats() {
    this.http.get<any>(`/ticketbox/ticket/agent-chats/unknown`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListUnknownAgentChatsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/unknown/attach

- Description: Attach an Unknown Session as a new Agent Chat by binding its live tmux window, attaching chat-only, or spawning one tmux window
- JSON Request:
    - "sessionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AttachUnknownAgentSessionResult) response data
      - "sessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/unknown/attach' \
    -H 'Content-Type: application/json' \
    -d '{"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type AttachUnknownAgentChatReq struct {
  	SessionId string `json:"sessionId"`
  }

  type AttachUnknownAgentSessionResult struct {
  	SessionId string `json:"sessionId"`
  }

  // Attach an Unknown Session as a new Agent Chat by binding its live tmux window, attaching chat-only, or spawning one tmux window
  func AttachUnknownAgentChat(rail miso.Rail, req AttachUnknownAgentChatReq) (AttachUnknownAgentSessionResult, error) {
  	var res miso.GnResp[AttachUnknownAgentSessionResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/unknown/attach", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat AttachUnknownAgentSessionResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface AttachUnknownAgentChatReq {
    sessionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AttachUnknownAgentSessionResult;
  }

  export interface AttachUnknownAgentSessionResult {
    sessionId?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  attachUnknownAgentChat() {
    let req: AttachUnknownAgentChatReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/unknown/attach`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AttachUnknownAgentSessionResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/entry

- Description: Get one Agent Chat with current attachments, cached agent status, and createdByWorker/workerState derived from Worker Session records (active, finish_requested, finished, or empty for non-worker sessions)
- Query Parameter:
  - "sessionId": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (GetAgentChatEntryRes) response data
      - "chat": (AgentChatEntry) 
        - "sessionId": (string) 
        - "sessionName": (string) 
        - "agent": (string) 
        - "home": (string) 
        - "homeAttached": (bool) 
        - "unread": (bool) 
        - "attachedTicketIds": ([]string) 
        - "attachedTickets": ([]ticket.AgentChatAttachedTicket) 
          - "id": (string) 
          - "title": (string) 
          - "home": (string) 
        - "createdByWorker": (bool) 
        - "workerState": (string) 
        - "running": (bool) 
        - "canCloseTmux": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "runningSubagentCount": (int) 
        - "runningSubagentNames": ([]string) 
        - "contextUsage": (*ticket.AgentChatContextUsage) 
          - "usedTokens": (int64) 
          - "limitTokens": (int64) 
          - "inputTokens": (*int64) 
          - "cacheReadTokens": (*int64) 
          - "cacheWriteTokens": (*int64) 
        - "contextUsageError": (bool) 
        - "lastResponse": (*ticket.AgentChatLastResponse) 
          - "modelId": (string) 
          - "durationMs": (int64) 
          - "outputTokens": (int64) 
        - "sessionUsage": (*ticket.AgentChatUsage) 
          - "responses": (int64) 
          - "outputTokens": (int64) 
          - "inputTokens": (int64) 
          - "cacheReadTokens": (int64) 
          - "cacheWriteTokens": (int64) 
          - "durationMs": (int64) 
        - "sessionUsageError": (bool) 
        - "createdAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/entry?sessionId='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type GetAgentChatEntryRes struct {
  	Chat AgentChatEntry `json:"chat"`
  }

  type AgentChatEntry struct {
  	SessionId string `json:"sessionId"`
  	SessionName string `json:"sessionName"`
  	Agent string `json:"agent"`
  	Home string `json:"home"`
  	HomeAttached bool `json:"homeAttached"`
  	Unread bool `json:"unread"`
  	AttachedTicketIds []string `json:"attachedTicketIds"`
  	AttachedTickets []AgentChatAttachedTicket `json:"attachedTickets"`
  	CreatedByWorker bool `json:"createdByWorker"`
  	WorkerState string `json:"workerState"`
  	Running bool `json:"running"`
  	CanCloseTmux bool `json:"canCloseTmux"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	RunningSubagentCount int `json:"runningSubagentCount,omitempty"`
  	RunningSubagentNames []string `json:"runningSubagentNames,omitempty"`
  	ContextUsage *AgentChatContextUsage `json:"contextUsage,omitempty"`
  	ContextUsageError bool `json:"contextUsageError,omitempty"`
  	LastResponse *AgentChatLastResponse `json:"lastResponse,omitempty"`
  	SessionUsage *AgentChatUsage `json:"sessionUsage,omitempty"`
  	SessionUsageError bool `json:"sessionUsageError,omitempty"`
  	CreatedAt atom.Time `json:"createdAt"`
  }

  type AgentChatAttachedTicket struct {
  	Id string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  }

  type AgentChatContextUsage struct {
  	UsedTokens int64 `json:"usedTokens"`
  	LimitTokens int64 `json:"limitTokens"`
  	InputTokens *int64 `json:"inputTokens,omitempty"`
  	CacheReadTokens *int64 `json:"cacheReadTokens,omitempty"`
  	CacheWriteTokens *int64 `json:"cacheWriteTokens,omitempty"`
  }

  type AgentChatLastResponse struct {
  	ModelId string `json:"modelId,omitempty"`
  	DurationMs int64 `json:"durationMs,omitempty"`
  	OutputTokens int64 `json:"outputTokens,omitempty"`
  }

  type AgentChatUsage struct {
  	Responses int64 `json:"responses,omitempty"`
  	OutputTokens int64 `json:"outputTokens,omitempty"`
  	InputTokens int64 `json:"inputTokens,omitempty"`
  	CacheReadTokens int64 `json:"cacheReadTokens,omitempty"`
  	CacheWriteTokens int64 `json:"cacheWriteTokens,omitempty"`
  	DurationMs int64 `json:"durationMs,omitempty"`
  }

  // Get one Agent Chat with current attachments, cached agent status, and createdByWorker/workerState derived from Worker Session records (active, finish_requested, finished, or empty for non-worker sessions)
  func GetAgentChatEntry(rail miso.Rail, sessionId string) (GetAgentChatEntryRes, error) {
  	var res miso.GnResp[GetAgentChatEntryRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/entry", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat GetAgentChatEntryRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: GetAgentChatEntryRes;
  }

  export interface GetAgentChatEntryRes {
    chat?: AgentChatEntry;
  }

  export interface AgentChatEntry {
    sessionId?: string;
    sessionName?: string;
    agent?: string;
    home?: string;
    homeAttached?: boolean;
    unread?: boolean;
    attachedTicketIds?: string[];
    attachedTickets?: AgentChatAttachedTicket[];
    createdByWorker?: boolean;
    workerState?: string;
    running?: boolean;
    canCloseTmux?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    runningSubagentCount?: number;
    runningSubagentNames?: string[];
    contextUsage?: AgentChatContextUsage;
    contextUsageError?: boolean;
    lastResponse?: AgentChatLastResponse;
    sessionUsage?: AgentChatUsage;
    sessionUsageError?: boolean;
    createdAt?: number;
  }

  export interface AgentChatAttachedTicket {
    id?: string;
    title?: string;
    home?: string;
  }

  export interface AgentChatContextUsage {
    usedTokens?: number;
    limitTokens?: number;
    inputTokens?: number;
    cacheReadTokens?: number;
    cacheWriteTokens?: number;
  }

  export interface AgentChatLastResponse {
    modelId?: string;
    durationMs?: number;
    outputTokens?: number;
  }

  export interface AgentChatUsage {
    responses?: number;
    outputTokens?: number;
    inputTokens?: number;
    cacheReadTokens?: number;
    cacheWriteTokens?: number;
    durationMs?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getAgentChatEntry() {
    let sessionId: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/entry?sessionId=${sessionId}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: GetAgentChatEntryRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/messages

- Description: Get Agent Chat message history from the opencode session API, including always-present revert null or {messageId, files:[{file, additions, deletions}]} from the opencode session revert state with a non-null files array in returned order, maxImages (the per-message image cap), top-level artifacts[] listing the chat's Ticket Artifacts newest first by creation time descending then record id descending with id, filename, contentType, size, relative url to GET /ticket/artifact and createdAt upload time, never bytes and never null, Images sent placeholders for empty-text user messages that carried Agent Chat Images, and ordered images[] preview metadata {id, filename, contentType, size, url} on user, queued and assistant messages with relative url to GET /ticket/agent-chats/image; assistant messages extract Agent Chat Response Images from workspace file links and tool-result file entries, remove accepted links from displayed text, compaction messages carry empty images[], artifacts are chat-level only so assistant response text is not parsed for artifact references and artifact URLs stay ordinary text, message files and image bytes are never returned, assistant messages in Local access extract accepted Agent Chat Local File Preview markdown links to regular markdown or HTML files inside the opencode session workspace into always-present localFiles[] {id, filename, contentType, size, relative url to GET /ticket/agent-chats/file, href} capped at 20 per message while keeping the accepted markdown links visible, remote requests carry empty localFiles[] and ordinary links, other messages carry empty localFiles[], includes non-null pendingPermissions from the opencode location-filtered permission request list filtered in opencode order to the root session and same-directory descendants, and includes non-null interrupted derived live from the root opencode session outcome (true only when the root outcome is interrupted); assistant messages carry error with the OpenCode failure message when a turn failed
- Query Parameter:
  - "sessionId": 
  - "cursor": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentChatMessages) response data
      - "sessionId": (string) 
      - "interrupted": (bool) 
      - "maxImages": (int) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
      - "messages": ([]spawn.AgentChatMessage) 
        - "id": (string) 
        - "role": (string) 
        - "text": (string) 
        - "createdAt": (int64) 
        - "images": ([]spawn.AgentChatImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
        - "localFiles": ([]spawn.AgentChatLocalFile) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
          - "href": (string) 
        - "parts": ([]spawn.AgentChatPart) 
          - "type": (string) 
          - "text": (string) 
          - "id": (string) 
          - "name": (string) 
          - "status": (string) 
          - "statusLabel": (string) 
          - "input": (map[string]any) 
          - "output": (string) 
          - "error": (string) 
          - "truncated": (bool) 
          - "createdAt": (int64) 
        - "error": (string) 
      - "queuedMessages": ([]spawn.AgentChatMessage) 
      - "nextCursor": (*string) 
      - "pendingForms": ([]spawn.AgentChatPendingForm) 
        - "id": (string) 
        - "sessionId": (string) 
        - "title": (string) 
        - "metadata": (map[string]any) 
        - "fields": ([]map[string]any) 
      - "pendingPermissions": ([]spawn.AgentChatPendingPermission) 
        - "id": (string) 
        - "sessionId": (string) 
        - "action": (string) 
        - "resources": ([]string) 
        - "save": ([]string) 
        - "metadata": (map[string]any) 
        - "source": (map[string]any) 
        - "message": (string) 
      - "settledForms": ([]spawn.AgentChatSettledForm) 
        - "id": (string) 
        - "messageId": (string) 
        - "createdAt": (int64) 
        - "status": (string) 
        - "statusLabel": (string) 
        - "questions": ([]spawn.AgentChatSettledQuestion) 
          - "title": (string) 
          - "prompt": (string) 
          - "answers": ([]string) 
      - "revert": (*spawn.AgentChatRevert) 
        - "messageId": (string) 
        - "files": ([]spawn.AgentChatRevertFile) 
          - "file": (string) 
          - "additions": (int) 
          - "deletions": (int) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/messages?sessionId=&cursor='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type AgentChatMessages struct {
  	SessionId string `json:"sessionId"`
  	Interrupted bool `json:"interrupted"`
  	MaxImages int `json:"maxImages"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	Messages []AgentChatMessage `json:"messages"`
  	QueuedMessages []AgentChatMessage `json:"queuedMessages"`
  	NextCursor *string `json:"nextCursor"`
  	PendingForms []AgentChatPendingForm `json:"pendingForms"`
  	PendingPermissions []AgentChatPendingPermission `json:"pendingPermissions"`
  	SettledForms []AgentChatSettledForm `json:"settledForms"`
  	Revert *AgentChatRevert `json:"revert"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentChatMessage struct {
  	ID string `json:"id"`
  	Role string `json:"role"`
  	Text string `json:"text"`
  	CreatedAt int64 `json:"createdAt"`
  	Images []AgentChatImage `json:"images"`
  	LocalFiles []AgentChatLocalFile `json:"localFiles"`
  	Parts []AgentChatPart `json:"parts,omitempty"`
  	Error string `json:"error,omitempty"`
  }

  type AgentChatPendingForm struct {
  	ID string `json:"id"`
  	SessionId string `json:"sessionId"`
  	Title string `json:"title"`
  	Metadata map[string]any `json:"metadata"`
  	Fields []map[string]any `json:"fields"`
  }

  type AgentChatPendingPermission struct {
  	ID string `json:"id"`
  	SessionId string `json:"sessionId"`
  	Action string `json:"action"`
  	Resources []string `json:"resources"`
  	Save []string `json:"save"`
  	Metadata map[string]any `json:"metadata"`
  	Source map[string]any `json:"source"`
  	Message string `json:"message"`
  }

  type AgentChatSettledForm struct {
  	ID string `json:"id"`
  	MessageId string `json:"messageId"`
  	CreatedAt int64 `json:"createdAt"`
  	Status string `json:"status"`
  	StatusLabel string `json:"statusLabel"`
  	Questions []AgentChatSettledQuestion `json:"questions"`
  }

  type AgentChatRevert struct {
  	MessageId string `json:"messageId"`
  	Files []AgentChatRevertFile `json:"files"`
  }

  type AgentChatImage struct {
  	ID string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type AgentChatLocalFile struct {
  	ID string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	Href string `json:"href"`
  }

  type AgentChatPart struct {
  	Type string `json:"type"`
  	Text string `json:"text"`
  	ID string `json:"id"`
  	Name string `json:"name"`
  	Status string `json:"status"`
  	StatusLabel string `json:"statusLabel"`
  	Input map[string]any `json:"input"`
  	Output string `json:"output"`
  	Error string `json:"error"`
  	Truncated bool `json:"truncated"`
  	CreatedAt int64 `json:"createdAt"`
  }

  type AgentChatSettledQuestion struct {
  	Title string `json:"title"`
  	Prompt string `json:"prompt"`
  	Answers []string `json:"answers"`
  }

  type AgentChatRevertFile struct {
  	File string `json:"file"`
  	Additions int `json:"additions"`
  	Deletions int `json:"deletions"`
  }

  // Get Agent Chat message history from the opencode session API, including always-present revert null or {messageId, files:[{file, additions, deletions}]} from the opencode session revert state with a non-null files array in returned order, maxImages (the per-message image cap), top-level artifacts[] listing the chat's Ticket Artifacts newest first by creation time descending then record id descending with id, filename, contentType, size, relative url to GET /ticket/artifact and createdAt upload time, never bytes and never null, Images sent placeholders for empty-text user messages that carried Agent Chat Images, and ordered images[] preview metadata {id, filename, contentType, size, url} on user, queued and assistant messages with relative url to GET /ticket/agent-chats/image; assistant messages extract Agent Chat Response Images from workspace file links and tool-result file entries, remove accepted links from displayed text, compaction messages carry empty images[], artifacts are chat-level only so assistant response text is not parsed for artifact references and artifact URLs stay ordinary text, message files and image bytes are never returned, assistant messages in Local access extract accepted Agent Chat Local File Preview markdown links to regular markdown or HTML files inside the opencode session workspace into always-present localFiles[] {id, filename, contentType, size, relative url to GET /ticket/agent-chats/file, href} capped at 20 per message while keeping the accepted markdown links visible, remote requests carry empty localFiles[] and ordinary links, other messages carry empty localFiles[], includes non-null pendingPermissions from the opencode location-filtered permission request list filtered in opencode order to the root session and same-directory descendants, and includes non-null interrupted derived live from the root opencode session outcome (true only when the root outcome is interrupted); assistant messages carry error with the OpenCode failure message when a turn failed
  func GetAgentChatMessages(rail miso.Rail, sessionId string, cursor string) (AgentChatMessages, error) {
  	var res miso.GnResp[AgentChatMessages]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/messages", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		AddQuery("cursor", cursor).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat AgentChatMessages
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentChatMessages;
  }

  export interface AgentChatMessages {
    sessionId?: string;
    interrupted?: boolean;
    maxImages?: number;
    artifacts?: TicketArtifact[];
    messages?: AgentChatMessage[];
    queuedMessages?: AgentChatMessage[];
    nextCursor?: string;
    pendingForms?: AgentChatPendingForm[];
    pendingPermissions?: AgentChatPendingPermission[];
    settledForms?: AgentChatSettledForm[];
    revert?: AgentChatRevert;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentChatMessage {
    id?: string;
    role?: string;
    text?: string;
    createdAt?: number;
    images?: AgentChatImage[];
    localFiles?: AgentChatLocalFile[];
    parts?: AgentChatPart[];
    error?: string;
  }

  export interface AgentChatPendingForm {
    id?: string;
    sessionId?: string;
    title?: string;
    metadata?: Map<string,any>;
    fields?: map[string]any[];
  }

  export interface AgentChatPendingPermission {
    id?: string;
    sessionId?: string;
    action?: string;
    resources?: string[];
    save?: string[];
    metadata?: Map<string,any>;
    source?: Map<string,any>;
    message?: string;
  }

  export interface AgentChatSettledForm {
    id?: string;
    messageId?: string;
    createdAt?: number;
    status?: string;
    statusLabel?: string;
    questions?: AgentChatSettledQuestion[];
  }

  export interface AgentChatRevert {
    messageId?: string;
    files?: AgentChatRevertFile[];
  }

  export interface AgentChatImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface AgentChatLocalFile {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    href?: string;
  }

  export interface AgentChatPart {
    type?: string;
    text?: string;
    id?: string;
    name?: string;
    status?: string;
    statusLabel?: string;
    input?: Map<string,any>;
    output?: string;
    error?: string;
    truncated?: boolean;
    createdAt?: number;
  }

  export interface AgentChatSettledQuestion {
    title?: string;
    prompt?: string;
    answers?: string[];
  }

  export interface AgentChatRevertFile {
    file?: string;
    additions?: number;
    deletions?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getAgentChatMessages() {
    let sessionId: any | null = null;
    let cursor: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/messages?sessionId=${sessionId}&cursor=${cursor}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentChatMessages = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/diff

- Description: Get the whole-session opencode diff for an Agent Chat since its newest location switch, with bounded context and a non-null files array; validates the session id, requires a known Agent Chat and the OpenCode service, maps failures to existing Agent Chat error codes, and never returns the OpenCode password
- Query Parameter:
  - "sessionId": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentChatDiff) response data
      - "files": ([]spawn.AgentChatDiffFile) 
        - "file": (string) 
        - "patch": (string) 
        - "additions": (int) 
        - "deletions": (int) 
        - "status": (string) 
        - "statusLabel": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/diff?sessionId='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type AgentChatDiff struct {
  	Files []AgentChatDiffFile `json:"files"`
  }

  type AgentChatDiffFile struct {
  	File string `json:"file"`
  	Patch string `json:"patch"`
  	Additions int `json:"additions"`
  	Deletions int `json:"deletions"`
  	Status string `json:"status"`
  	StatusLabel string `json:"statusLabel"`
  }

  // Get the whole-session opencode diff for an Agent Chat since its newest location switch, with bounded context and a non-null files array; validates the session id, requires a known Agent Chat and the OpenCode service, maps failures to existing Agent Chat error codes, and never returns the OpenCode password
  func GetAgentChatDiff(rail miso.Rail, sessionId string) (AgentChatDiff, error) {
  	var res miso.GnResp[AgentChatDiff]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/diff", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat AgentChatDiff
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentChatDiff;
  }

  export interface AgentChatDiff {
    files?: AgentChatDiffFile[];
  }

  export interface AgentChatDiffFile {
    file?: string;
    patch?: string;
    additions?: number;
    deletions?: number;
    status?: string;
    statusLabel?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getAgentChatDiff() {
    let sessionId: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/diff?sessionId=${sessionId}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentChatDiff = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/diff/repositories

- Description: List Git repositories associated with an Agent Chat with their local branches; returns the Current Repository first, resolved from the active Home Option of the Agent Chat Home snapshot or attached ticket Homes, or from the OpenCode session location directory when no Home resolves to Git, then reported repositories ordered by first report time then directory and deduplicated by repository, with non-null repositories and branches arrays of local branches sorted ascending and each repository's checked-out local currentBranch (empty when detached); validates the session id, maps unknown chats to AGENT_CHAT_NOT_FOUND, maps git failures to AGENT_CHAT_FAILED, omits invalid, disappeared, or unresolvable fallback repositories, and calls OpenCode only for the session location fallback
- Query Parameter:
  - "sessionId": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListAgentChatDiffRepositoriesRes) response data
      - "repositories": ([]spawn.AgentChatBranchRepository) 
        - "directory": (string) 
        - "name": (string) 
        - "currentBranch": (string) 
        - "branches": ([]string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/diff/repositories?sessionId='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListAgentChatDiffRepositoriesRes struct {
  	Repositories []AgentChatBranchRepository `json:"repositories"`
  }

  type AgentChatBranchRepository struct {
  	Directory string `json:"directory"`
  	Name string `json:"name"`
  	CurrentBranch string `json:"currentBranch"`
  	Branches []string `json:"branches"`
  }

  // List Git repositories associated with an Agent Chat with their local branches; returns the Current Repository first, resolved from the active Home Option of the Agent Chat Home snapshot or attached ticket Homes, or from the OpenCode session location directory when no Home resolves to Git, then reported repositories ordered by first report time then directory and deduplicated by repository, with non-null repositories and branches arrays of local branches sorted ascending and each repository's checked-out local currentBranch (empty when detached); validates the session id, maps unknown chats to AGENT_CHAT_NOT_FOUND, maps git failures to AGENT_CHAT_FAILED, omits invalid, disappeared, or unresolvable fallback repositories, and calls OpenCode only for the session location fallback
  func ListAgentChatDiffRepositories(rail miso.Rail, sessionId string) (ListAgentChatDiffRepositoriesRes, error) {
  	var res miso.GnResp[ListAgentChatDiffRepositoriesRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/diff/repositories", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListAgentChatDiffRepositoriesRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListAgentChatDiffRepositoriesRes;
  }

  export interface ListAgentChatDiffRepositoriesRes {
    repositories?: AgentChatBranchRepository[];
  }

  export interface AgentChatBranchRepository {
    directory?: string;
    name?: string;
    currentBranch?: string;
    branches?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listAgentChatDiffRepositories() {
    let sessionId: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/diff/repositories?sessionId=${sessionId}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListAgentChatDiffRepositoriesRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/diff/branch

- Description: Get the committed branch diff for one repository associated with an Agent Chat, accepting the Current Repository resolved from Home Options or the OpenCode session location fallback as well as reported repositories, comparing an explicit local Base branch directly with a Target branch in base..target order so swapping Base and Target reverses the diff, with no renames, 12 context lines and a non-null files array in the normal diff file shape with worktree-root-relative paths and existing status labels; validates the session id, associated repository and local branches, returns an empty file list when Base equals Target, excludes working-tree, untracked, remote and tag changes, maps invalid input and unassociated repositories or branches to VALIDATION_FAILED, maps unknown chats to AGENT_CHAT_NOT_FOUND, maps git failures to AGENT_CHAT_FAILED, and calls OpenCode only for the session location fallback when no Home resolves to Git
- Query Parameter:
  - "sessionId": 
  - "directory": 
  - "base": 
  - "target": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentChatDiff) response data
      - "files": ([]spawn.AgentChatDiffFile) 
        - "file": (string) 
        - "patch": (string) 
        - "additions": (int) 
        - "deletions": (int) 
        - "status": (string) 
        - "statusLabel": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/diff/branch?sessionId=&directory=&base=&target='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type AgentChatDiff struct {
  	Files []AgentChatDiffFile `json:"files"`
  }

  type AgentChatDiffFile struct {
  	File string `json:"file"`
  	Patch string `json:"patch"`
  	Additions int `json:"additions"`
  	Deletions int `json:"deletions"`
  	Status string `json:"status"`
  	StatusLabel string `json:"statusLabel"`
  }

  // Get the committed branch diff for one repository associated with an Agent Chat, accepting the Current Repository resolved from Home Options or the OpenCode session location fallback as well as reported repositories, comparing an explicit local Base branch directly with a Target branch in base..target order so swapping Base and Target reverses the diff, with no renames, 12 context lines and a non-null files array in the normal diff file shape with worktree-root-relative paths and existing status labels; validates the session id, associated repository and local branches, returns an empty file list when Base equals Target, excludes working-tree, untracked, remote and tag changes, maps invalid input and unassociated repositories or branches to VALIDATION_FAILED, maps unknown chats to AGENT_CHAT_NOT_FOUND, maps git failures to AGENT_CHAT_FAILED, and calls OpenCode only for the session location fallback when no Home resolves to Git
  func GetAgentChatBranchDiff(rail miso.Rail, sessionId string, directory string, base string, target string) (AgentChatDiff, error) {
  	var res miso.GnResp[AgentChatDiff]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/diff/branch", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		AddQuery("directory", directory).
  		AddQuery("base", base).
  		AddQuery("target", target).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat AgentChatDiff
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentChatDiff;
  }

  export interface AgentChatDiff {
    files?: AgentChatDiffFile[];
  }

  export interface AgentChatDiffFile {
    file?: string;
    patch?: string;
    additions?: number;
    deletions?: number;
    status?: string;
    statusLabel?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getAgentChatBranchDiff() {
    let sessionId: any | null = null;
    let directory: any | null = null;
    let base: any | null = null;
    let target: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/diff/branch?sessionId=${sessionId}&directory=${directory}&base=${base}&target=${target}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentChatDiff = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/repositories

- Description: Report worktree or repository directories for a root Agent Chat; validates all directories before writing, resolves linked worktrees and subdirectories to canonical Git repository roots, deduplicates by Git repository, stores additive idempotent rows, returns repositories ordered by canonical directory ascending in a non-null array, and never calls OpenCode
- JSON Request:
    - "sessionId": (string) 
    - "directories": ([]string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ReportAgentChatRepositoriesRes) response data
      - "sessionId": (string) 
      - "repositories": ([]spawn.AgentChatRepository) 
        - "directory": (string) 
        - "name": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/repositories' \
    -H 'Content-Type: application/json' \
    -d '{"directories":[],"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ReportAgentChatRepositoriesReq struct {
  	SessionId string `json:"sessionId"`
  	Directories []string `json:"directories"`
  }

  type ReportAgentChatRepositoriesRes struct {
  	SessionId string `json:"sessionId"`
  	Repositories []AgentChatRepository `json:"repositories"`
  }

  type AgentChatRepository struct {
  	Directory string `json:"directory"`
  	Name string `json:"name"`
  }

  // Report worktree or repository directories for a root Agent Chat; validates all directories before writing, resolves linked worktrees and subdirectories to canonical Git repository roots, deduplicates by Git repository, stores additive idempotent rows, returns repositories ordered by canonical directory ascending in a non-null array, and never calls OpenCode
  func ReportAgentChatRepositories(rail miso.Rail, req ReportAgentChatRepositoriesReq) (ReportAgentChatRepositoriesRes, error) {
  	var res miso.GnResp[ReportAgentChatRepositoriesRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/repositories", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat ReportAgentChatRepositoriesRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface ReportAgentChatRepositoriesReq {
    sessionId?: string;
    directories?: string[];
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ReportAgentChatRepositoriesRes;
  }

  export interface ReportAgentChatRepositoriesRes {
    sessionId?: string;
    repositories?: AgentChatRepository[];
  }

  export interface AgentChatRepository {
    directory?: string;
    name?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  reportAgentChatRepositories() {
    let req: ReportAgentChatRepositoriesReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/repositories`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ReportAgentChatRepositoriesRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/image

- Description: Download one Agent Chat Image or Agent Chat Response Image's raw bytes with its image Content-Type, Content-Length and inline Content-Disposition filename; failures use the standard JSON envelope. Use the relative url returned in each message's images[] metadata.
- Query Parameter:
  - "sessionId": Agent Chat session id
  - "messageId": opencode user or assistant message id, or queued inbox item id
  - "index": non-negative 0-based previewable image index for that message
  - "cursor": accepted for compatibility and ignored; message lookup resolves by messageId
  - "queued": true when the message is a queued inbox item; omit, empty or false for a sent message; any other value returns VALIDATION_FAILED
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/image?sessionId=&messageId=&index=&cursor=&queued='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Download one Agent Chat Image or Agent Chat Response Image's raw bytes with its image Content-Type, Content-Length and inline Content-Disposition filename; failures use the standard JSON envelope. Use the relative url returned in each message's images[] metadata.
  func DownloadAgentChatImage(rail miso.Rail, sessionId string, messageId string, index string, cursor string, queued string) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/image", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		AddQuery("messageId", messageId).
  		AddQuery("index", index).
  		AddQuery("cursor", cursor).
  		AddQuery("queued", queued).
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  downloadAgentChatImage() {
    let sessionId: any | null = null;
    let messageId: any | null = null;
    let index: any | null = null;
    let cursor: any | null = null;
    let queued: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/image?sessionId=${sessionId}&messageId=${messageId}&index=${index}&cursor=${cursor}&queued=${queued}`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/file

- Description: Download one Agent Chat Local File Preview's current raw bytes from a regular markdown or HTML file inside the opencode session workspace with Content-Type text/markdown; charset=utf-8 or text/html; charset=utf-8, Content-Length, inline Content-Disposition filename, X-Content-Type-Options nosniff and Referrer-Policy no-referrer; HTML responses carry the exact Ticket Artifact sandbox Content-Security-Policy on every response including direct navigation; Local access only, rejecting non-loopback peers with 403 LOCAL_ONLY even with a Remote Session cookie and remote access disabled with 401; failures use the standard JSON envelope with VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_CHAT_FILE_NOT_FOUND, AGENT_SERVICE_UNAVAILABLE, AGENT_SESSION_NOT_FOUND, AGENT_SESSION_LOCATION_NOT_FOUND or AGENT_CHAT_FAILED. Use the relative url returned in each assistant message's localFiles[] metadata.
- Query Parameter:
  - "sessionId": Agent Chat session id
  - "messageId": opencode assistant message id
  - "index": non-negative 0-based accepted local file index for that message
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/file?sessionId=&messageId=&index='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Download one Agent Chat Local File Preview's current raw bytes from a regular markdown or HTML file inside the opencode session workspace with Content-Type text/markdown; charset=utf-8 or text/html; charset=utf-8, Content-Length, inline Content-Disposition filename, X-Content-Type-Options nosniff and Referrer-Policy no-referrer; HTML responses carry the exact Ticket Artifact sandbox Content-Security-Policy on every response including direct navigation; Local access only, rejecting non-loopback peers with 403 LOCAL_ONLY even with a Remote Session cookie and remote access disabled with 401; failures use the standard JSON envelope with VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_CHAT_FILE_NOT_FOUND, AGENT_SERVICE_UNAVAILABLE, AGENT_SESSION_NOT_FOUND, AGENT_SESSION_LOCATION_NOT_FOUND or AGENT_CHAT_FAILED. Use the relative url returned in each assistant message's localFiles[] metadata.
  func DownloadAgentChatFile(rail miso.Rail, sessionId string, messageId string, index string) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/file", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		AddQuery("messageId", messageId).
  		AddQuery("index", index).
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  downloadAgentChatFile() {
    let sessionId: any | null = null;
    let messageId: any | null = null;
    let index: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/file?sessionId=${sessionId}&messageId=${messageId}&index=${index}`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/messages

- Description: Send a message to an Agent Chat's opencode session with steer delivery; optional ordered imageIds (at most 20) send unbound Ticket Images as Agent Chat Images with the prompt as a normal steer prompt even when text starts with /, deleting staged image rows after success; text may be empty only when imageIds is non-empty; text-only input keeps Command and Compaction behavior, with bare text-only /undo and /redo handled as local Revert commands returning {sessionId} plus optional restored {text, images} for a reverting /undo and no restored for a silent no-op, /redo or other sends; an active opencode revert is committed before delivering a prompt, /compact or another Command; optional messageId (starting with msg_) sets the client message id for normal prompt sends and is ignored by Command and Compaction sends
- JSON Request:
    - "sessionId": (string) 
    - "text": (string) 
    - "messageId": (string) 
    - "imageIds": ([]string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (SendAgentChatMessageRes) response data
      - "sessionId": (string) 
      - "messageId": (string) 
      - "restored": (*spawn.AgentChatRestored) 
        - "text": (string) 
        - "images": ([]ticket.TicketImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/messages' \
    -H 'Content-Type: application/json' \
    -d '{"imageIds":[],"messageId":"","sessionId":"","text":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type SendAgentChatMessageReq struct {
  	SessionId string `json:"sessionId"`
  	Text string `json:"text"`
  	MessageId string `json:"messageId"`
  	ImageIds []string `json:"imageIds"`
  }

  type SendAgentChatMessageRes struct {
  	SessionId string `json:"sessionId"`
  	MessageId string `json:"messageId"`
  	Restored *AgentChatRestored `json:"restored,omitempty"`
  }

  type AgentChatRestored struct {
  	Text string `json:"text"`
  	Images []TicketImage `json:"images"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // Send a message to an Agent Chat's opencode session with steer delivery; optional ordered imageIds (at most 20) send unbound Ticket Images as Agent Chat Images with the prompt as a normal steer prompt even when text starts with /, deleting staged image rows after success; text may be empty only when imageIds is non-empty; text-only input keeps Command and Compaction behavior, with bare text-only /undo and /redo handled as local Revert commands returning {sessionId} plus optional restored {text, images} for a reverting /undo and no restored for a silent no-op, /redo or other sends; an active opencode revert is committed before delivering a prompt, /compact or another Command; optional messageId (starting with msg_) sets the client message id for normal prompt sends and is ignored by Command and Compaction sends
  func SendAgentChatMessage(rail miso.Rail, req SendAgentChatMessageReq) (SendAgentChatMessageRes, error) {
  	var res miso.GnResp[SendAgentChatMessageRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/messages", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat SendAgentChatMessageRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface SendAgentChatMessageReq {
    sessionId?: string;
    text?: string;
    messageId?: string;
    imageIds?: string[];
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: SendAgentChatMessageRes;
  }

  export interface SendAgentChatMessageRes {
    sessionId?: string;
    messageId?: string;
    restored?: AgentChatRestored;
  }

  export interface AgentChatRestored {
    text?: string;
    images?: TicketImage[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  sendAgentChatMessage() {
    let req: SendAgentChatMessageReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/messages`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: SendAgentChatMessageRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/messages/cancel

- Description: Cancel a still-queued user message in an Agent Chat's opencode inbox, returning cancelled true with its payload text only when the item was still queued and is absent from recent history; returns cancelled false with no error when it is no longer queued
- JSON Request:
    - "sessionId": (string) 
    - "messageId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentChatCancelResult) response data
      - "sessionId": (string) 
      - "messageId": (string) 
      - "cancelled": (bool) 
      - "text": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/messages/cancel' \
    -H 'Content-Type: application/json' \
    -d '{"messageId":"","sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CancelAgentChatMessageReq struct {
  	SessionId string `json:"sessionId"`
  	MessageId string `json:"messageId"`
  }

  type AgentChatCancelResult struct {
  	SessionId string `json:"sessionId"`
  	MessageId string `json:"messageId"`
  	Cancelled bool `json:"cancelled"`
  	Text string `json:"text"`
  }

  // Cancel a still-queued user message in an Agent Chat's opencode inbox, returning cancelled true with its payload text only when the item was still queued and is absent from recent history; returns cancelled false with no error when it is no longer queued
  func CancelAgentChatMessage(rail miso.Rail, req CancelAgentChatMessageReq) (AgentChatCancelResult, error) {
  	var res miso.GnResp[AgentChatCancelResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/messages/cancel", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat AgentChatCancelResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CancelAgentChatMessageReq {
    sessionId?: string;
    messageId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentChatCancelResult;
  }

  export interface AgentChatCancelResult {
    sessionId?: string;
    messageId?: string;
    cancelled?: boolean;
    text?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  cancelAgentChatMessage() {
    let req: CancelAgentChatMessageReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/messages/cancel`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentChatCancelResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/messages/abort

- Description: Interrupt the active opencode turn of an Agent Chat, calling opencode session interrupt with resume=true for the active root session first and then each active descendant in the chat session tree; optional restore true after an interrupt reports interrupted=true waits up to 30 seconds for the root session to stop, reads all raw root session messages, finds the last user message, and applies the TUI guard rejecting any shell, compaction or synthetic message and any tool part or non-empty text part after it, copies that prompt's raw text and image attachments into unbound Ticket Images at most maxImages omitting missing or undecodable images, stages an opencode revert with files=false and commits it immediately leaving workspace files untouched and no revert card, and returns optional restored {text, images} with non-null ordered images otherwise omits restored; validates the trimmed sessionId and known Agent Chat, returns {sessionId, interrupted} with success interrupted=false and no interrupt call when nothing in the tree is active, maps any restore step failure while opencode is reachable to AGENT_CHAT_FAILED and unreachable or auth failure to AGENT_SERVICE_UNAVAILABLE, stops on the first failure with VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_SERVICE_UNAVAILABLE or AGENT_CHAT_FAILED, and never closes tmux, removes the chat or session, touches Queued Messages or calls the inbox
- JSON Request:
    - "sessionId": (string) 
    - "restore": (bool) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AbortAgentChatRes) response data
      - "sessionId": (string) 
      - "interrupted": (bool) 
      - "restored": (*spawn.AgentChatRestored) 
        - "text": (string) 
        - "images": ([]ticket.TicketImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/messages/abort' \
    -H 'Content-Type: application/json' \
    -d '{"restore":false,"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type AbortAgentChatReq struct {
  	SessionId string `json:"sessionId"`
  	Restore bool `json:"restore"`
  }

  type AbortAgentChatRes struct {
  	SessionId string `json:"sessionId"`
  	Interrupted bool `json:"interrupted"`
  	Restored *AgentChatRestored `json:"restored,omitempty"`
  }

  type AgentChatRestored struct {
  	Text string `json:"text"`
  	Images []TicketImage `json:"images"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // Interrupt the active opencode turn of an Agent Chat, calling opencode session interrupt with resume=true for the active root session first and then each active descendant in the chat session tree; optional restore true after an interrupt reports interrupted=true waits up to 30 seconds for the root session to stop, reads all raw root session messages, finds the last user message, and applies the TUI guard rejecting any shell, compaction or synthetic message and any tool part or non-empty text part after it, copies that prompt's raw text and image attachments into unbound Ticket Images at most maxImages omitting missing or undecodable images, stages an opencode revert with files=false and commits it immediately leaving workspace files untouched and no revert card, and returns optional restored {text, images} with non-null ordered images otherwise omits restored; validates the trimmed sessionId and known Agent Chat, returns {sessionId, interrupted} with success interrupted=false and no interrupt call when nothing in the tree is active, maps any restore step failure while opencode is reachable to AGENT_CHAT_FAILED and unreachable or auth failure to AGENT_SERVICE_UNAVAILABLE, stops on the first failure with VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_SERVICE_UNAVAILABLE or AGENT_CHAT_FAILED, and never closes tmux, removes the chat or session, touches Queued Messages or calls the inbox
  func AbortAgentChat(rail miso.Rail, req AbortAgentChatReq) (AbortAgentChatRes, error) {
  	var res miso.GnResp[AbortAgentChatRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/messages/abort", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat AbortAgentChatRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface AbortAgentChatReq {
    sessionId?: string;
    restore?: boolean;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AbortAgentChatRes;
  }

  export interface AbortAgentChatRes {
    sessionId?: string;
    interrupted?: boolean;
    restored?: AgentChatRestored;
  }

  export interface AgentChatRestored {
    text?: string;
    images?: TicketImage[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  abortAgentChat() {
    let req: AbortAgentChatReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/messages/abort`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AbortAgentChatRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-chats/commands

- Description: List Commands executable by an Agent Chat, merging local compact, redo and undo Revert commands with OpenCode commands, local definitions winning name deduplication and sorted case-insensitively by name
- Query Parameter:
  - "sessionId": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListAgentChatCommandsRes) response data
      - "sessionId": (string) 
      - "commands": ([]spawn.AgentChatCommand) 
        - "name": (string) 
        - "description": (*string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-chats/commands?sessionId='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListAgentChatCommandsRes struct {
  	SessionId string `json:"sessionId"`
  	Commands []AgentChatCommand `json:"commands"`
  }

  type AgentChatCommand struct {
  	Name string `json:"name"`
  	Description *string `json:"description,omitempty"`
  }

  // List Commands executable by an Agent Chat, merging local compact, redo and undo Revert commands with OpenCode commands, local definitions winning name deduplication and sorted case-insensitively by name
  func ListAgentChatCommands(rail miso.Rail, sessionId string) (ListAgentChatCommandsRes, error) {
  	var res miso.GnResp[ListAgentChatCommandsRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/commands", "ticketbox").
  		AddQuery("sessionId", sessionId).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListAgentChatCommandsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListAgentChatCommandsRes;
  }

  export interface ListAgentChatCommandsRes {
    sessionId?: string;
    commands?: AgentChatCommand[];
  }

  export interface AgentChatCommand {
    name?: string;
    description?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listAgentChatCommands() {
    let sessionId: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/agent-chats/commands?sessionId=${sessionId}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListAgentChatCommandsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/forms/reply

- Description: Reply to a pending opencode question form for its owning session
- JSON Request:
    - "sessionId": (string) 
    - "formId": (string) 
    - "answer": (RawMessage) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentChatFormResult) response data
      - "sessionId": (string) 
      - "formId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/forms/reply' \
    -H 'Content-Type: application/json' \
    -d '{"answer":null,"formId":"","sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ReplyAgentChatFormReq struct {
  	SessionId string `json:"sessionId"`
  	FormId string `json:"formId"`
  	Answer RawMessage `json:"answer"`
  }

  type AgentChatFormResult struct {
  	SessionId string `json:"sessionId"`
  	FormId string `json:"formId"`
  }

  // Reply to a pending opencode question form for its owning session
  func ReplyAgentChatForm(rail miso.Rail, req ReplyAgentChatFormReq) (AgentChatFormResult, error) {
  	var res miso.GnResp[AgentChatFormResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/forms/reply", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat AgentChatFormResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface ReplyAgentChatFormReq {
    sessionId?: string;
    formId?: string;
    answer?: RawMessage;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentChatFormResult;
  }

  export interface AgentChatFormResult {
    sessionId?: string;
    formId?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  replyAgentChatForm() {
    let req: ReplyAgentChatFormReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/forms/reply`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentChatFormResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/forms/dismiss

- Description: Dismiss a pending opencode question form by cancelling it
- JSON Request:
    - "sessionId": (string) 
    - "formId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentChatFormResult) response data
      - "sessionId": (string) 
      - "formId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/forms/dismiss' \
    -H 'Content-Type: application/json' \
    -d '{"formId":"","sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type DismissAgentChatFormReq struct {
  	SessionId string `json:"sessionId"`
  	FormId string `json:"formId"`
  }

  type AgentChatFormResult struct {
  	SessionId string `json:"sessionId"`
  	FormId string `json:"formId"`
  }

  // Dismiss a pending opencode question form by cancelling it
  func DismissAgentChatForm(rail miso.Rail, req DismissAgentChatFormReq) (AgentChatFormResult, error) {
  	var res miso.GnResp[AgentChatFormResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/forms/dismiss", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat AgentChatFormResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface DismissAgentChatFormReq {
    sessionId?: string;
    formId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentChatFormResult;
  }

  export interface AgentChatFormResult {
    sessionId?: string;
    formId?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  dismissAgentChatForm() {
    let req: DismissAgentChatFormReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/forms/dismiss`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentChatFormResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/permissions/reply

- Description: Reply to a pending opencode Permission Request owned by an Agent Chat session tree; validates trimmed sessionId, requestId and decision (once, always or reject), requires a known Agent Chat and a request pending in that chat's session tree, proxies the decision to opencode's session permission reply endpoint with no message, and returns {sessionId, requestId, pendingPermissions} with the updated non-null pending list from opencode (best-effort: when the refresh fails the response still succeeds with the pre-reply list minus the answered request); maps failures to VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_PERMISSION_NOT_FOUND, AGENT_PERMISSION_INVALID, AGENT_PERMISSION_FAILED or AGENT_SERVICE_UNAVAILABLE
- JSON Request:
    - "sessionId": (string) 
    - "requestId": (string) 
    - "decision": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentChatPermissionReplyResult) response data
      - "sessionId": (string) 
      - "requestId": (string) 
      - "pendingPermissions": ([]spawn.AgentChatPendingPermission) 
        - "id": (string) 
        - "sessionId": (string) 
        - "action": (string) 
        - "resources": ([]string) 
        - "save": ([]string) 
        - "metadata": (map[string]any) 
        - "source": (map[string]any) 
        - "message": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/permissions/reply' \
    -H 'Content-Type: application/json' \
    -d '{"decision":"","requestId":"","sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ReplyAgentChatPermissionReq struct {
  	SessionId string `json:"sessionId"`
  	RequestId string `json:"requestId"`
  	Decision string `json:"decision"`
  }

  type AgentChatPermissionReplyResult struct {
  	SessionId string `json:"sessionId"`
  	RequestId string `json:"requestId"`
  	PendingPermissions []AgentChatPendingPermission `json:"pendingPermissions"`
  }

  type AgentChatPendingPermission struct {
  	ID string `json:"id"`
  	SessionId string `json:"sessionId"`
  	Action string `json:"action"`
  	Resources []string `json:"resources"`
  	Save []string `json:"save"`
  	Metadata map[string]any `json:"metadata"`
  	Source map[string]any `json:"source"`
  	Message string `json:"message"`
  }

  // Reply to a pending opencode Permission Request owned by an Agent Chat session tree; validates trimmed sessionId, requestId and decision (once, always or reject), requires a known Agent Chat and a request pending in that chat's session tree, proxies the decision to opencode's session permission reply endpoint with no message, and returns {sessionId, requestId, pendingPermissions} with the updated non-null pending list from opencode (best-effort: when the refresh fails the response still succeeds with the pre-reply list minus the answered request); maps failures to VALIDATION_FAILED, AGENT_CHAT_NOT_FOUND, AGENT_PERMISSION_NOT_FOUND, AGENT_PERMISSION_INVALID, AGENT_PERMISSION_FAILED or AGENT_SERVICE_UNAVAILABLE
  func ReplyAgentChatPermission(rail miso.Rail, req ReplyAgentChatPermissionReq) (AgentChatPermissionReplyResult, error) {
  	var res miso.GnResp[AgentChatPermissionReplyResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/permissions/reply", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat AgentChatPermissionReplyResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface ReplyAgentChatPermissionReq {
    sessionId?: string;
    requestId?: string;
    decision?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentChatPermissionReplyResult;
  }

  export interface AgentChatPermissionReplyResult {
    sessionId?: string;
    requestId?: string;
    pendingPermissions?: AgentChatPendingPermission[];
  }

  export interface AgentChatPendingPermission {
    id?: string;
    sessionId?: string;
    action?: string;
    resources?: string[];
    save?: string[];
    metadata?: Map<string,any>;
    source?: Map<string,any>;
    message?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  replyAgentChatPermission() {
    let req: ReplyAgentChatPermissionReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/permissions/reply`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentChatPermissionReplyResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/read

- Description: Mark an Agent Chat read and clear its unread activity flag
- JSON Request:
    - "sessionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (MarkAgentChatReadRes) response data
      - "sessionId": (string) 
      - "unread": (bool) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/read' \
    -H 'Content-Type: application/json' \
    -d '{"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type MarkAgentChatReadReq struct {
  	SessionId string `json:"sessionId"`
  }

  type MarkAgentChatReadRes struct {
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Mark an Agent Chat read and clear its unread activity flag
  func MarkAgentChatRead(rail miso.Rail, req MarkAgentChatReadReq) (MarkAgentChatReadRes, error) {
  	var res miso.GnResp[MarkAgentChatReadRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/read", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat MarkAgentChatReadRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface MarkAgentChatReadReq {
    sessionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: MarkAgentChatReadRes;
  }

  export interface MarkAgentChatReadRes {
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  markAgentChatRead() {
    let req: MarkAgentChatReadReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/read`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: MarkAgentChatReadRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/remove

- Description: Remove a detached Agent Chat row without touching the opencode session; deletes Ticket Artifacts attached only to that chat with their files and clears the chat session id on artifacts still bound to a ticket or comment while keeping their rows and files
- JSON Request:
    - "sessionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (RemoveAgentChatRes) response data
      - "sessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/remove' \
    -H 'Content-Type: application/json' \
    -d '{"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type RemoveAgentChatReq struct {
  	SessionId string `json:"sessionId"`
  }

  type RemoveAgentChatRes struct {
  	SessionId string `json:"sessionId"`
  }

  // Remove a detached Agent Chat row without touching the opencode session; deletes Ticket Artifacts attached only to that chat with their files and clears the chat session id on artifacts still bound to a ticket or comment while keeping their rows and files
  func RemoveAgentChat(rail miso.Rail, req RemoveAgentChatReq) (RemoveAgentChatRes, error) {
  	var res miso.GnResp[RemoveAgentChatRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/remove", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat RemoveAgentChatRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface RemoveAgentChatReq {
    sessionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: RemoveAgentChatRes;
  }

  export interface RemoveAgentChatRes {
    sessionId?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  removeAgentChat() {
    let req: RemoveAgentChatReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/remove`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: RemoveAgentChatRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/tmux/close

- Description: Close an Agent Chat's opencode tmux window
- JSON Request:
    - "sessionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (CloseAgentChatTmuxResult) response data
      - "sessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/tmux/close' \
    -H 'Content-Type: application/json' \
    -d '{"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CloseAgentChatTmuxReq struct {
  	SessionId string `json:"sessionId"`
  }

  type CloseAgentChatTmuxResult struct {
  	SessionId string `json:"sessionId"`
  }

  // Close an Agent Chat's opencode tmux window
  func CloseAgentChatTmux(rail miso.Rail, req CloseAgentChatTmuxReq) (CloseAgentChatTmuxResult, error) {
  	var res miso.GnResp[CloseAgentChatTmuxResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/tmux/close", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat CloseAgentChatTmuxResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CloseAgentChatTmuxReq {
    sessionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: CloseAgentChatTmuxResult;
  }

  export interface CloseAgentChatTmuxResult {
    sessionId?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  closeAgentChatTmux() {
    let req: CloseAgentChatTmuxReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/tmux/close`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: CloseAgentChatTmuxResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/tmux/attach

- Description: Attach a Not Running Agent Chat to a new tmux window in the most recently active tmux session using its existing opencode session without an initial prompt
- JSON Request:
    - "sessionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AttachAgentChatTmuxResult) response data
      - "sessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/tmux/attach' \
    -H 'Content-Type: application/json' \
    -d '{"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type AttachAgentChatTmuxReq struct {
  	SessionId string `json:"sessionId"`
  }

  type AttachAgentChatTmuxResult struct {
  	SessionId string `json:"sessionId"`
  }

  // Attach a Not Running Agent Chat to a new tmux window in the most recently active tmux session using its existing opencode session without an initial prompt
  func AttachAgentChatTmux(rail miso.Rail, req AttachAgentChatTmuxReq) (AttachAgentChatTmuxResult, error) {
  	var res miso.GnResp[AttachAgentChatTmuxResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/tmux/attach", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat AttachAgentChatTmuxResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface AttachAgentChatTmuxReq {
    sessionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AttachAgentChatTmuxResult;
  }

  export interface AttachAgentChatTmuxResult {
    sessionId?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  attachAgentChatTmux() {
    let req: AttachAgentChatTmuxReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/tmux/attach`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AttachAgentChatTmuxResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/show

- Description: Focus an existing Agent Chat's live tmux window for attached tmux clients and activate their terminal apps, or open macOS Terminal attached when no client is attached; validates the session id and existing Agent Chat, marks the chat stopped and returns AGENT_NOT_RUNNING when no live window exists, and maps tmux or terminal failures to AGENT_SHOW_FAILED
- JSON Request:
    - "sessionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ShowResult) response data
      - "action": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/show' \
    -H 'Content-Type: application/json' \
    -d '{"sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ShowAgentChatReq struct {
  	SessionId string `json:"sessionId"`
  }

  type ShowResult struct {
  	Action string `json:"action"`
  }

  // Focus an existing Agent Chat's live tmux window for attached tmux clients and activate their terminal apps, or open macOS Terminal attached when no client is attached; validates the session id and existing Agent Chat, marks the chat stopped and returns AGENT_NOT_RUNNING when no live window exists, and maps tmux or terminal failures to AGENT_SHOW_FAILED
  func ShowAgentChat(rail miso.Rail, req ShowAgentChatReq) (ShowResult, error) {
  	var res miso.GnResp[ShowResult]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/show", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat ShowResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface ShowAgentChatReq {
    sessionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ShowResult;
  }

  export interface ShowResult {
    action?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  showAgentChat() {
    let req: ShowAgentChatReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/show`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ShowResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/artifact

- Description: Upload a Ticket Artifact as multipart/form-data with one file part (self-contained HTML or a raster image: PNG, JPEG, GIF or WebP, up to 10 MiB); the type is detected from bytes with no trust in filename or client MIME type, and unsupported types fail validation; optional sessionId names the Agent Chat session (for example $OPENCODE_SESSION_ID), attaches the artifact to that chat and triggers its refresh when the session resolves to an Agent Chat, and an unknown or unresolvable session leaves the artifact unbound without failing the upload; uploads never bind to a ticket or comment; returns immutable Ticket Artifact metadata {id, filename, contentType, size, url} in the standard JSON envelope; bind it later through artifactIds
- Multipart Form:
  - "file": Ticket Artifact HTML or image file
- JSON Response:
    - "id": (string) 
    - "filename": (string) 
    - "contentType": (string) 
    - "size": (int64) 
    - "url": (string) 
    - "createdAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/artifact' \
    -F 'file=@<path>'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  // Upload a Ticket Artifact as multipart/form-data with one file part (self-contained HTML or a raster image: PNG, JPEG, GIF or WebP, up to 10 MiB); the type is detected from bytes with no trust in filename or client MIME type, and unsupported types fail validation; optional sessionId names the Agent Chat session (for example $OPENCODE_SESSION_ID), attaches the artifact to that chat and triggers its refresh when the session resolves to an Agent Chat, and an unknown or unresolvable session leaves the artifact unbound without failing the upload; uploads never bind to a ticket or comment; returns immutable Ticket Artifact metadata {id, filename, contentType, size, url} in the standard JSON envelope; bind it later through artifactIds
  func UploadTicketArtifact(rail miso.Rail) (TicketArtifact, error) {
  	var res miso.GnResp[TicketArtifact]
  	err := miso.NewDynClient(rail, "/ticket/artifact", "ticketbox").
  		Post(nil).
  		Json(&res)
  	if err != nil {
  		var dat TicketArtifact
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  uploadTicketArtifact() {
    this.http.post<TicketArtifact>(`/ticketbox/ticket/artifact`, null)
      .subscribe({
        next: (resp) => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent-chats/artifacts/remove

- Description: Remove one Ticket Artifact from an Agent Chat as the user-side prototype removal; trims sessionId and artifactId, requires a known Agent Chat and a Ticket Artifact linked to that chat, deletes the artifact row and file when the artifact has no Ticket or Comment owner, clears only the Agent Chat link and keeps the row and file when a Ticket or Comment still owns it, notifies the Agent Chat refresh on success, and returns {sessionId, artifactId}; blank fields or an artifact not linked to the named chat return VALIDATION_FAILED, an unknown chat returns AGENT_CHAT_NOT_FOUND and an unknown artifact returns TICKET_ARTIFACT_NOT_FOUND
- JSON Request:
    - "sessionId": (string) 
    - "artifactId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (RemoveAgentChatArtifactRes) response data
      - "sessionId": (string) 
      - "artifactId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent-chats/artifacts/remove' \
    -H 'Content-Type: application/json' \
    -d '{"artifactId":"","sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type RemoveAgentChatArtifactReq struct {
  	SessionId string `json:"sessionId"`
  	ArtifactId string `json:"artifactId"`
  }

  type RemoveAgentChatArtifactRes struct {
  	SessionId string `json:"sessionId"`
  	ArtifactId string `json:"artifactId"`
  }

  // Remove one Ticket Artifact from an Agent Chat as the user-side prototype removal; trims sessionId and artifactId, requires a known Agent Chat and a Ticket Artifact linked to that chat, deletes the artifact row and file when the artifact has no Ticket or Comment owner, clears only the Agent Chat link and keeps the row and file when a Ticket or Comment still owns it, notifies the Agent Chat refresh on success, and returns {sessionId, artifactId}; blank fields or an artifact not linked to the named chat return VALIDATION_FAILED, an unknown chat returns AGENT_CHAT_NOT_FOUND and an unknown artifact returns TICKET_ARTIFACT_NOT_FOUND
  func RemoveAgentChatArtifact(rail miso.Rail, req RemoveAgentChatArtifactReq) (RemoveAgentChatArtifactRes, error) {
  	var res miso.GnResp[RemoveAgentChatArtifactRes]
  	err := miso.NewDynClient(rail, "/ticket/agent-chats/artifacts/remove", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat RemoveAgentChatArtifactRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface RemoveAgentChatArtifactReq {
    sessionId?: string;
    artifactId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: RemoveAgentChatArtifactRes;
  }

  export interface RemoveAgentChatArtifactRes {
    sessionId?: string;
    artifactId?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  removeAgentChatArtifact() {
    let req: RemoveAgentChatArtifactReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent-chats/artifacts/remove`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: RemoveAgentChatArtifactRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/artifact

- Description: Download a Ticket Artifact's exact uploaded bytes with its stored Content-Type (text/html; charset=utf-8 for HTML, or image/png, image/jpeg, image/gif or image/webp for images), Content-Length, an inline Content-Disposition carrying the sanitized filename, X-Content-Type-Options nosniff and Referrer-Policy no-referrer; HTML responses additionally carry the sandbox Content-Security-Policy that isolates previews and direct navigation, while image responses omit it; failures use the standard JSON envelope. Every Ticket entry lists description artifacts[] ordered by position, each with relative url /ticket/artifact?id=<id>. An agent downloads each artifact by resolving its url against the box base URL, e.g. curl -sk 'https://127.0.0.1:7788/ticket/artifact?id=<id>' -o <tmp>/<filename>.
- Query Parameter:
  - "id": Ticket Artifact id
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/artifact?id='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Download a Ticket Artifact's exact uploaded bytes with its stored Content-Type (text/html; charset=utf-8 for HTML, or image/png, image/jpeg, image/gif or image/webp for images), Content-Length, an inline Content-Disposition carrying the sanitized filename, X-Content-Type-Options nosniff and Referrer-Policy no-referrer; HTML responses additionally carry the sandbox Content-Security-Policy that isolates previews and direct navigation, while image responses omit it; failures use the standard JSON envelope. Every Ticket entry lists description artifacts[] ordered by position, each with relative url /ticket/artifact?id=<id>. An agent downloads each artifact by resolving its url against the box base URL, e.g. curl -sk 'https://127.0.0.1:7788/ticket/artifact?id=<id>' -o <tmp>/<filename>.
  func DownloadTicketArtifact(rail miso.Rail, id string) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/ticket/artifact", "ticketbox").
  		AddQuery("id", id).
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  downloadTicketArtifact() {
    let id: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/artifact?id=${id}`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /edit-draft/ticket/save

- Description: Save an existing ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
    - "ticketId": (string) 
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
    - "prioritized": (bool) 
    - "editedAt": (int64) 
    - "imageIds": ([]string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (TicketEditEntry) response data
      - "recordId": (string) 
      - "ticketId": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "prioritized": (bool) 
      - "editedAt": (int64) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/ticket/save' \
    -H 'Content-Type: application/json' \
    -d '{"description":"","editedAt":0,"home":"","imageIds":[],"prioritized":false,"recordId":"","ticketId":"","title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type SaveTicketEditReq struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Prioritized bool `json:"prioritized"`
  	EditedAt int64 `json:"editedAt"`
  	ImageIds []string `json:"imageIds"`
  }

  type TicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Prioritized bool `json:"prioritized"`
  	EditedAt int64 `json:"editedAt"`
  	Images []TicketImage `json:"images"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // Save an existing ticket's unsaved edit
  func SaveTicketEdit(rail miso.Rail, req SaveTicketEditReq) (TicketEditEntry, error) {
  	var res miso.GnResp[TicketEditEntry]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket/save", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat TicketEditEntry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface SaveTicketEditReq {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    prioritized?: boolean;
    editedAt?: number;
    imageIds?: string[];
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: TicketEditEntry;
  }

  export interface TicketEditEntry {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    prioritized?: boolean;
    editedAt?: number;
    images?: TicketImage[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  saveTicketEdit() {
    let req: SaveTicketEditReq | null = null;
    this.http.post<any>(`/ticketbox/edit-draft/ticket/save`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: TicketEditEntry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /edit-draft/ticket

- Description: Get an existing ticket's unsaved edit
- Query Parameter:
  - "ticketId": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (*editdraft.TicketEditEntry) response data
      - "recordId": (string) 
      - "ticketId": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "prioritized": (bool) 
      - "editedAt": (int64) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/edit-draft/ticket?ticketId='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Prioritized bool `json:"prioritized"`
  	EditedAt int64 `json:"editedAt"`
  	Images []TicketImage `json:"images"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // Get an existing ticket's unsaved edit
  func GetTicketEdit(rail miso.Rail, ticketId string) (*TicketEditEntry, error) {
  	var res miso.GnResp[*TicketEditEntry]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket", "ticketbox").
  		AddQuery("ticketId", ticketId).
  		Get().
  		Json(&res)
  	if err != nil {
  		return nil, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: TicketEditEntry;
  }

  export interface TicketEditEntry {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    prioritized?: boolean;
    editedAt?: number;
    images?: TicketImage[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getTicketEdit() {
    let ticketId: any | null = null;
    this.http.get<any>(`/ticketbox/edit-draft/ticket?ticketId=${ticketId}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: TicketEditEntry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /edit-draft/ticket/discard

- Description: Discard an existing ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/ticket/discard' \
    -H 'Content-Type: application/json' \
    -d '{"recordId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type DiscardTicketEditReq struct {
  	RecordId string `json:"recordId"`
  }

  type EmptyRes struct {
  }

  // Discard an existing ticket's unsaved edit
  func DiscardTicketEdit(rail miso.Rail, req DiscardTicketEditReq) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket/discard", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface DiscardTicketEditReq {
    recordId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  discardTicketEdit() {
    let req: DiscardTicketEditReq | null = null;
    this.http.post<any>(`/ticketbox/edit-draft/ticket/discard`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /edit-draft/ticket/list

- Description: List existing ticket unsaved edits
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketEditsRes) response data
      - "edits": ([]editdraft.TicketEditEntry) 
        - "recordId": (string) 
        - "ticketId": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "prioritized": (bool) 
        - "editedAt": (int64) 
        - "images": ([]ticket.TicketImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/edit-draft/ticket/list'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketEditsRes struct {
  	Edits []TicketEditEntry `json:"edits"`
  }

  type TicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Prioritized bool `json:"prioritized"`
  	EditedAt int64 `json:"editedAt"`
  	Images []TicketImage `json:"images"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // List existing ticket unsaved edits
  func ListTicketEdits(rail miso.Rail) (ListTicketEditsRes, error) {
  	var res miso.GnResp[ListTicketEditsRes]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket/list", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketEditsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketEditsRes;
  }

  export interface ListTicketEditsRes {
    edits?: TicketEditEntry[];
  }

  export interface TicketEditEntry {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    prioritized?: boolean;
    editedAt?: number;
    images?: TicketImage[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listTicketEdits() {
    this.http.get<any>(`/ticketbox/edit-draft/ticket/list`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketEditsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /edit-draft/new/save

- Description: Save a new ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
    - "status": (string) 
    - "editedAt": (int64) 
    - "imageIds": ([]string) 
    - "followUpOf": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (NewTicketEditEntry) response data
      - "recordId": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "followUpOf": (string) 
      - "editedAt": (int64) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/new/save' \
    -H 'Content-Type: application/json' \
    -d '{"description":"","editedAt":0,"followUpOf":"","home":"","imageIds":[],"recordId":"","status":"","title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type SaveNewTicketEditReq struct {
  	RecordId string `json:"recordId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	EditedAt int64 `json:"editedAt"`
  	ImageIds []string `json:"imageIds"`
  	FollowUpOf string `json:"followUpOf"`
  }

  type NewTicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowUpOf string `json:"followUpOf"`
  	EditedAt int64 `json:"editedAt"`
  	Images []TicketImage `json:"images"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // Save a new ticket's unsaved edit
  func SaveNewTicketEdit(rail miso.Rail, req SaveNewTicketEditReq) (NewTicketEditEntry, error) {
  	var res miso.GnResp[NewTicketEditEntry]
  	err := miso.NewDynClient(rail, "/edit-draft/new/save", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat NewTicketEditEntry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface SaveNewTicketEditReq {
    recordId?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    editedAt?: number;
    imageIds?: string[];
    followUpOf?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: NewTicketEditEntry;
  }

  export interface NewTicketEditEntry {
    recordId?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followUpOf?: string;
    editedAt?: number;
    images?: TicketImage[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  saveNewTicketEdit() {
    let req: SaveNewTicketEditReq | null = null;
    this.http.post<any>(`/ticketbox/edit-draft/new/save`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: NewTicketEditEntry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /edit-draft/new/list

- Description: List new ticket unsaved edits
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListNewTicketEditsRes) response data
      - "edits": ([]editdraft.NewTicketEditEntry) 
        - "recordId": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "status": (string) 
        - "followUpOf": (string) 
        - "editedAt": (int64) 
        - "images": ([]ticket.TicketImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/edit-draft/new/list'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListNewTicketEditsRes struct {
  	Edits []NewTicketEditEntry `json:"edits"`
  }

  type NewTicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowUpOf string `json:"followUpOf"`
  	EditedAt int64 `json:"editedAt"`
  	Images []TicketImage `json:"images"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // List new ticket unsaved edits
  func ListNewTicketEdits(rail miso.Rail) (ListNewTicketEditsRes, error) {
  	var res miso.GnResp[ListNewTicketEditsRes]
  	err := miso.NewDynClient(rail, "/edit-draft/new/list", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListNewTicketEditsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListNewTicketEditsRes;
  }

  export interface ListNewTicketEditsRes {
    edits?: NewTicketEditEntry[];
  }

  export interface NewTicketEditEntry {
    recordId?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followUpOf?: string;
    editedAt?: number;
    images?: TicketImage[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listNewTicketEdits() {
    this.http.get<any>(`/ticketbox/edit-draft/new/list`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListNewTicketEditsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /edit-draft/new/discard

- Description: Discard a new ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/new/discard' \
    -H 'Content-Type: application/json' \
    -d '{"recordId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type DiscardNewTicketEditReq struct {
  	RecordId string `json:"recordId"`
  }

  type EmptyRes struct {
  }

  // Discard a new ticket's unsaved edit
  func DiscardNewTicketEdit(rail miso.Rail, req DiscardNewTicketEditReq) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/edit-draft/new/discard", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface DiscardNewTicketEditReq {
    recordId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  discardNewTicketEdit() {
    let req: DiscardNewTicketEditReq | null = null;
    this.http.post<any>(`/ticketbox/edit-draft/new/discard`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /home-option/list

- Description: List active Home Options, paged and searched
- Query Parameter:
  - "page": 
  - "size": 
  - "q": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListHomeOptionRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "maxNameLen": (int) 
      - "homeOptions": ([]homeoption.Entry) 
        - "id": (string) 
        - "name": (string) 
        - "absolutePath": (string) 
        - "extraPrompt": (string) 
        - "maxWorkers": (int) 
        - "createdAt": (int64) 
        - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/home-option/list?page=&size=&q='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListHomeOptionRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	MaxNameLen int `json:"maxNameLen"`
  	HomeOptions []Entry `json:"homeOptions"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	AbsolutePath string `json:"absolutePath"`
  	ExtraPrompt string `json:"extraPrompt"`
  	MaxWorkers int `json:"maxWorkers"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // List active Home Options, paged and searched
  func ListHomeOptions(rail miso.Rail, page string, size string, q string) (ListHomeOptionRes, error) {
  	var res miso.GnResp[ListHomeOptionRes]
  	err := miso.NewDynClient(rail, "/home-option/list", "ticketbox").
  		AddQuery("page", page).
  		AddQuery("size", size).
  		AddQuery("q", q).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListHomeOptionRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListHomeOptionRes;
  }

  export interface ListHomeOptionRes {
    page?: number;
    size?: number;
    total?: number;
    maxNameLen?: number;
    homeOptions?: Entry[];
  }

  export interface Entry {
    id?: string;
    name?: string;
    absolutePath?: string;
    extraPrompt?: string;
    maxWorkers?: number;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listHomeOptions() {
    let page: any | null = null;
    let size: any | null = null;
    let q: any | null = null;
    this.http.get<any>(`/ticketbox/home-option/list?page=${page}&size=${size}&q=${q}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListHomeOptionRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /home-option/create

- Description: Create a Home Option; maxWorkers is optional and defaults to 1 when omitted or null, otherwise it must be an integer from 1 to 10
- JSON Request:
    - "name": (string) 
    - "absolutePath": (string) 
    - "extraPrompt": (string) 
    - "maxWorkers": (*int) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "name": (string) 
      - "absolutePath": (string) 
      - "extraPrompt": (string) 
      - "maxWorkers": (int) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/home-option/create' \
    -H 'Content-Type: application/json' \
    -d '{"absolutePath":"","extraPrompt":"","maxWorkers":0,"name":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CreateHomeOptionReq struct {
  	Name string `json:"name"`
  	AbsolutePath string `json:"absolutePath"`
  	ExtraPrompt string `json:"extraPrompt"`
  	MaxWorkers *int `json:"maxWorkers"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	AbsolutePath string `json:"absolutePath"`
  	ExtraPrompt string `json:"extraPrompt"`
  	MaxWorkers int `json:"maxWorkers"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // Create a Home Option; maxWorkers is optional and defaults to 1 when omitted or null, otherwise it must be an integer from 1 to 10
  func CreateHomeOption(rail miso.Rail, req CreateHomeOptionReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/home-option/create", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CreateHomeOptionReq {
    name?: string;
    absolutePath?: string;
    extraPrompt?: string;
    maxWorkers?: number;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    name?: string;
    absolutePath?: string;
    extraPrompt?: string;
    maxWorkers?: number;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  createHomeOption() {
    let req: CreateHomeOptionReq | null = null;
    this.http.post<any>(`/ticketbox/home-option/create`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /home-option/update

- Description: Update an active Home Option; maxWorkers is optional and preserves the current value when omitted or null, otherwise it must be an integer from 1 to 10
- JSON Request:
    - "id": (string) 
    - "name": (string) 
    - "absolutePath": (string) 
    - "extraPrompt": (string) 
    - "maxWorkers": (*int) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "name": (string) 
      - "absolutePath": (string) 
      - "extraPrompt": (string) 
      - "maxWorkers": (int) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/home-option/update' \
    -H 'Content-Type: application/json' \
    -d '{"absolutePath":"","extraPrompt":"","id":"","maxWorkers":0,"name":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type UpdateHomeOptionReq struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	AbsolutePath string `json:"absolutePath"`
  	ExtraPrompt string `json:"extraPrompt"`
  	MaxWorkers *int `json:"maxWorkers"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	AbsolutePath string `json:"absolutePath"`
  	ExtraPrompt string `json:"extraPrompt"`
  	MaxWorkers int `json:"maxWorkers"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // Update an active Home Option; maxWorkers is optional and preserves the current value when omitted or null, otherwise it must be an integer from 1 to 10
  func UpdateHomeOption(rail miso.Rail, req UpdateHomeOptionReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/home-option/update", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface UpdateHomeOptionReq {
    id?: string;
    name?: string;
    absolutePath?: string;
    extraPrompt?: string;
    maxWorkers?: number;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    name?: string;
    absolutePath?: string;
    extraPrompt?: string;
    maxWorkers?: number;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  updateHomeOption() {
    let req: UpdateHomeOptionReq | null = null;
    this.http.post<any>(`/ticketbox/home-option/update`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /home-option/delete

- Description: Delete a Home Option; fails with HOME_OPTION_WORKER_ACTIVE and changes nothing when the target Home Option's Worker is started or has an unfinished Worker Session
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "name": (string) 
      - "absolutePath": (string) 
      - "extraPrompt": (string) 
      - "maxWorkers": (int) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/home-option/delete' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type HomeOptionIDReq struct {
  	RecordId string `json:"id"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	AbsolutePath string `json:"absolutePath"`
  	ExtraPrompt string `json:"extraPrompt"`
  	MaxWorkers int `json:"maxWorkers"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // Delete a Home Option; fails with HOME_OPTION_WORKER_ACTIVE and changes nothing when the target Home Option's Worker is started or has an unfinished Worker Session
  func DeleteHomeOption(rail miso.Rail, req HomeOptionIDReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/home-option/delete", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface HomeOptionIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    name?: string;
    absolutePath?: string;
    extraPrompt?: string;
    maxWorkers?: number;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  deleteHomeOption() {
    let req: HomeOptionIDReq | null = null;
    this.http.post<any>(`/ticketbox/home-option/delete`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/image

- Description: Upload a Ticket Image as multipart/form-data with one file part (PNG, JPEG, GIF or WebP up to 10 MiB); returns unbound Ticket Image metadata {id, filename, contentType, size, url} in the standard JSON envelope; bind it later through a ticket's imageIds or a comment's imageIds
- Multipart Form:
  - "file": Ticket Image file
- JSON Response:
    - "id": (string) 
    - "filename": (string) 
    - "contentType": (string) 
    - "size": (int64) 
    - "url": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/image' \
    -F 'file=@<path>'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  // Upload a Ticket Image as multipart/form-data with one file part (PNG, JPEG, GIF or WebP up to 10 MiB); returns unbound Ticket Image metadata {id, filename, contentType, size, url} in the standard JSON envelope; bind it later through a ticket's imageIds or a comment's imageIds
  func UploadTicketImage(rail miso.Rail) (TicketImage, error) {
  	var res miso.GnResp[TicketImage]
  	err := miso.NewDynClient(rail, "/ticket/image", "ticketbox").
  		Post(nil).
  		Json(&res)
  	if err != nil {
  		var dat TicketImage
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  uploadTicketImage() {
    this.http.post<TicketImage>(`/ticketbox/ticket/image`, null)
      .subscribe({
        next: (resp) => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/image

- Description: Download a Ticket Image's raw bytes with its stored Content-Type, Content-Length and inline Content-Disposition; failures use the standard JSON envelope. Every Ticket entry lists description images[] and every comment lists its images[] ordered by position, each with relative url /ticket/image?id=<id>; comment images are excluded from the ticket description images[] but download through the same endpoint. An agent downloads each image by resolving its url against the box base URL and curling it into a temporary folder, e.g. curl -sk 'https://127.0.0.1:7788/ticket/image?id=<id>' -o <tmp>/<filename>.
- Query Parameter:
  - "id": Ticket Image id
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/image?id='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Download a Ticket Image's raw bytes with its stored Content-Type, Content-Length and inline Content-Disposition; failures use the standard JSON envelope. Every Ticket entry lists description images[] and every comment lists its images[] ordered by position, each with relative url /ticket/image?id=<id>; comment images are excluded from the ticket description images[] but download through the same endpoint. An agent downloads each image by resolving its url against the box base URL and curling it into a temporary folder, e.g. curl -sk 'https://127.0.0.1:7788/ticket/image?id=<id>' -o <tmp>/<filename>.
  func DownloadTicketImage(rail miso.Rail, id string) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/ticket/image", "ticketbox").
  		AddQuery("id", id).
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  downloadTicketImage() {
    let id: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/image?id=${id}`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /remote/status

- Description: Describe local or remote access status and One-time Link origin candidates
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (RemoteStatusRes) response data
      - "local": (bool) 
      - "remoteListening": (bool) 
      - "enabled": (bool) 
      - "baseUrl": (string) 
      - "candidates": ([]string) 
      - "sessionExpiresAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/remote/status'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type RemoteStatusRes struct {
  	Local bool `json:"local"`
  	RemoteListening bool `json:"remoteListening"`
  	Enabled bool `json:"enabled"`
  	BaseUrl string `json:"baseUrl"`
  	Candidates []string `json:"candidates"`
  	SessionExpiresAt int64 `json:"sessionExpiresAt,omitempty"`
  }

  // Describe local or remote access status and One-time Link origin candidates
  func RemoteStatus(rail miso.Rail) (RemoteStatusRes, error) {
  	var res miso.GnResp[RemoteStatusRes]
  	err := miso.NewDynClient(rail, "/remote/status", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat RemoteStatusRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: RemoteStatusRes;
  }

  export interface RemoteStatusRes {
    local?: boolean;
    remoteListening?: boolean;
    enabled?: boolean;
    baseUrl?: string;
    candidates?: string[];
    sessionExpiresAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteStatus() {
    this.http.get<any>(`/ticketbox/remote/status`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: RemoteStatusRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /remote/enabled

- Description: Enable or disable Remote access (loopback only)
- JSON Request:
    - "enabled": (bool) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/remote/enabled' \
    -H 'Content-Type: application/json' \
    -d '{"enabled":false}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type RemoteEnabledReq struct {
  	Enabled bool `json:"enabled"`
  }

  type EmptyRes struct {
  }

  // Enable or disable Remote access (loopback only)
  func RemoteSetEnabled(rail miso.Rail, req RemoteEnabledReq) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/remote/enabled", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface RemoteEnabledReq {
    enabled?: boolean;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteSetEnabled() {
    let req: RemoteEnabledReq | null = null;
    this.http.post<any>(`/ticketbox/remote/enabled`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /remote/link

- Description: Issue a two-minute single-use One-time Link from a chosen origin candidate
- JSON Request:
    - "baseUrl": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (RemoteLinkRes) response data
      - "url": (string) 
      - "expiresAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/remote/link' \
    -H 'Content-Type: application/json' \
    -d '{"baseUrl":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type RemoteLinkReq struct {
  	BaseUrl string `json:"baseUrl"`
  }

  type RemoteLinkRes struct {
  	URL string `json:"url"`
  	ExpiresAt int64 `json:"expiresAt"`
  }

  // Issue a two-minute single-use One-time Link from a chosen origin candidate
  func RemoteLink(rail miso.Rail, req RemoteLinkReq) (RemoteLinkRes, error) {
  	var res miso.GnResp[RemoteLinkRes]
  	err := miso.NewDynClient(rail, "/remote/link", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat RemoteLinkRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface RemoteLinkReq {
    baseUrl?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: RemoteLinkRes;
  }

  export interface RemoteLinkRes {
    url?: string;
    expiresAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteLink() {
    let req: RemoteLinkReq | null = null;
    this.http.post<any>(`/ticketbox/remote/link`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: RemoteLinkRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /remote/link/qr

- Description: Render the current active One-time Link as an SVG QR code
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/remote/link/qr'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Render the current active One-time Link as an SVG QR code
  func RemoteLinkQR(rail miso.Rail) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/remote/link/qr", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteLinkQR() {
    this.http.get<any>(`/ticketbox/remote/link/qr`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /remote/connect

- Description: Exchange a One-time Link token for a Remote Session cookie and redirect to the web page
- Query Parameter:
  - "token": One-time Link token
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/remote/connect?token='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Exchange a One-time Link token for a Remote Session cookie and redirect to the web page
  func RemoteConnect(rail miso.Rail, token string) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/remote/connect", "ticketbox").
  		AddQuery("token", token).
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteConnect() {
    let token: any | null = null;
    this.http.get<any>(`/ticketbox/remote/connect?token=${token}`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /remote/sessions

- Description: List unexpired Remote Sessions newest first
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (RemoteSessionsRes) response data
      - "sessions": ([]web.RemoteSessionRes) 
        - "id": (string) 
        - "createdAt": (int64) 
        - "lastSeenAt": (int64) 
        - "userAgent": (string) 
        - "remoteAddr": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/remote/sessions'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type RemoteSessionsRes struct {
  	Sessions []RemoteSessionRes `json:"sessions"`
  }

  type RemoteSessionRes struct {
  	ID string `json:"id"`
  	CreatedAt int64 `json:"createdAt"`
  	LastSeenAt int64 `json:"lastSeenAt"`
  	UserAgent string `json:"userAgent"`
  	RemoteAddr string `json:"remoteAddr"`
  }

  // List unexpired Remote Sessions newest first
  func RemoteSessions(rail miso.Rail) (RemoteSessionsRes, error) {
  	var res miso.GnResp[RemoteSessionsRes]
  	err := miso.NewDynClient(rail, "/remote/sessions", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat RemoteSessionsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: RemoteSessionsRes;
  }

  export interface RemoteSessionsRes {
    sessions?: RemoteSessionRes[];
  }

  export interface RemoteSessionRes {
    id?: string;
    createdAt?: number;
    lastSeenAt?: number;
    userAgent?: string;
    remoteAddr?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteSessions() {
    this.http.get<any>(`/ticketbox/remote/sessions`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: RemoteSessionsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /remote/sessions/revoke

- Description: Revoke one Remote Session by id
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/remote/sessions/revoke' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type RemoteSessionRevokeReq struct {
  	ID string `json:"id"`
  }

  type EmptyRes struct {
  }

  // Revoke one Remote Session by id
  func RemoteRevokeSession(rail miso.Rail, req RemoteSessionRevokeReq) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/remote/sessions/revoke", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface RemoteSessionRevokeReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteRevokeSession() {
    let req: RemoteSessionRevokeReq | null = null;
    this.http.post<any>(`/ticketbox/remote/sessions/revoke`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /remote/sessions/revoke-all

- Description: Revoke every Remote Session
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/remote/sessions/revoke-all'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type EmptyRes struct {
  }

  // Revoke every Remote Session
  func RemoteRevokeAllSessions(rail miso.Rail) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/remote/sessions/revoke-all", "ticketbox").
  		Post(nil).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteRevokeAllSessions() {
    this.http.post<any>(`/ticketbox/remote/sessions/revoke-all`, null)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /remote/session/sign-out

- Description: Sign out the current Remote Session and clear its cookie
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/remote/session/sign-out'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type EmptyRes struct {
  }

  // Sign out the current Remote Session and clear its cookie
  func RemoteSignOut(rail miso.Rail) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/remote/session/sign-out", "ticketbox").
  		Post(nil).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  remoteSignOut() {
    this.http.post<any>(`/ticketbox/remote/session/sign-out`, null)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/spawn

- Description: Spawn an agent on one or more ready tickets
- JSON Request:
    - "id": (string) 
    - "ticketIds": ([]string) 
    - "agent": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Result) response data
      - "ticketIds": ([]string) 
      - "agent": (string) 
      - "sessionId": (string) 
      - "tmuxSession": (string) 
      - "windowName": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/spawn' \
    -H 'Content-Type: application/json' \
    -d '{"agent":"","id":"","ticketIds":[]}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type SpawnTicketReq struct {
  	RecordId string `json:"id"`
  	TicketIds []string `json:"ticketIds"`
  	Agent string `json:"agent"`
  }

  type Result struct {
  	TicketIds []string `json:"ticketIds"`
  	Agent string `json:"agent"`
  	SessionId string `json:"sessionId"`
  	TmuxSession string `json:"tmuxSession"`
  	WindowName string `json:"windowName"`
  }

  // Spawn an agent on one or more ready tickets
  func SpawnTicket(rail miso.Rail, req SpawnTicketReq) (Result, error) {
  	var res miso.GnResp[Result]
  	err := miso.NewDynClient(rail, "/ticket/spawn", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Result
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface SpawnTicketReq {
    id?: string;
    ticketIds?: string[];
    agent?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Result;
  }

  export interface Result {
    ticketIds?: string[];
    agent?: string;
    sessionId?: string;
    tmuxSession?: string;
    windowName?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  spawnTicket() {
    let req: SpawnTicketReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/spawn`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Result = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent/show

- Description: Display the attached agent's tmux window
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ShowResult) response data
      - "action": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent/show' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketIDReq struct {
  	RecordId string `json:"id"`
  }

  type ShowResult struct {
  	Action string `json:"action"`
  }

  // Display the attached agent's tmux window
  func ShowAgentTicket(rail miso.Rail, req TicketIDReq) (ShowResult, error) {
  	var res miso.GnResp[ShowResult]
  	err := miso.NewDynClient(rail, "/ticket/agent/show", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat ShowResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ShowResult;
  }

  export interface ShowResult {
    action?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  showAgentTicket() {
    let req: TicketIDReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent/show`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ShowResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/agent-summary

- Description: Summarize attached agents by session status across the ticket box
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (AgentSummary) response data
      - "attached": (int) 
      - "states": ([]spawn.AgentSummaryState) 
        - "value": (string) 
        - "label": (string) 
        - "count": (int) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/agent-summary'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type AgentSummary struct {
  	Attached int `json:"attached"`
  	States []AgentSummaryState `json:"states"`
  }

  type AgentSummaryState struct {
  	Value string `json:"value"`
  	Label string `json:"label"`
  	Count int `json:"count"`
  }

  // Summarize attached agents by session status across the ticket box
  func GetAgentSummary(rail miso.Rail) (AgentSummary, error) {
  	var res miso.GnResp[AgentSummary]
  	err := miso.NewDynClient(rail, "/ticket/agent-summary", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat AgentSummary
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: AgentSummary;
  }

  export interface AgentSummary {
    attached?: number;
    states?: AgentSummaryState[];
  }

  export interface AgentSummaryState {
    value?: string;
    label?: string;
    count?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getAgentSummary() {
    this.http.get<any>(`/ticketbox/ticket/agent-summary`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: AgentSummary = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/events

- Description: Stream Ticket change signals
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/events'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Stream Ticket change signals
  func TicketEvents(rail miso.Rail) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/ticket/events", "ticketbox").
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  ticketEvents() {
    this.http.get<any>(`/ticketbox/ticket/events`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/create

- Description: Create a ticket in draft or ready; optional followUpOf names an existing non-deleted Previous Ticket record id; optional artifactIds binds ordered unbound Ticket Artifacts (at most 20)
- JSON Request:
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
    - "status": (string) 
    - "imageIds": ([]string) 
    - "artifactIds": ([]string) 
    - "followUpOf": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "prioritized": (bool) 
      - "followUpOf": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
      - "unreadCommentCount": (int) 
      - "agentAttachment": (*ticket.AgentAttachment) 
        - "agent": (string) 
        - "tmuxSession": (string) 
        - "tmuxWindow": (string) 
        - "running": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "sessionId": (string) 
        - "unread": (bool) 
      - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/create' \
    -H 'Content-Type: application/json' \
    -d '{"artifactIds":[],"description":"","followUpOf":"","home":"","imageIds":[],"status":"","title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CreateTicketReq struct {
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	ImageIds []string `json:"imageIds"`
  	ArtifactIds []string `json:"artifactIds"`
  	FollowUpOf string `json:"followUpOf"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Create a ticket in draft or ready; optional followUpOf names an existing non-deleted Previous Ticket record id; optional artifactIds binds ordered unbound Ticket Artifacts (at most 20)
  func CreateTicket(rail miso.Rail, req CreateTicketReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/create", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CreateTicketReq {
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    imageIds?: string[];
    artifactIds?: string[];
    followUpOf?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  createTicket() {
    let req: CreateTicketReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/create`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/get

- Description: Fetch one ticket Entry by record id, including deleted tickets with restorable true
- Query Parameter:
  - "id": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "prioritized": (bool) 
      - "followUpOf": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
      - "unreadCommentCount": (int) 
      - "agentAttachment": (*ticket.AgentAttachment) 
        - "agent": (string) 
        - "tmuxSession": (string) 
        - "tmuxWindow": (string) 
        - "running": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "sessionId": (string) 
        - "unread": (bool) 
      - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/get?id='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Fetch one ticket Entry by record id, including deleted tickets with restorable true
  func GetTicket(rail miso.Rail, id string) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/get", "ticketbox").
  		AddQuery("id", id).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getTicket() {
    let id: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/get?id=${id}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/status

- Description: Move a ticket to another status
- JSON Request:
    - "id": (string) 
    - "status": (string) 
    - "remark": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "prioritized": (bool) 
      - "followUpOf": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
      - "unreadCommentCount": (int) 
      - "agentAttachment": (*ticket.AgentAttachment) 
        - "agent": (string) 
        - "tmuxSession": (string) 
        - "tmuxWindow": (string) 
        - "running": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "sessionId": (string) 
        - "unread": (bool) 
      - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/status' \
    -H 'Content-Type: application/json' \
    -d '{"id":"","remark":"","status":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type StatusTicketReq struct {
  	RecordId string `json:"id"`
  	Status string `json:"status"`
  	Remark string `json:"remark"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Move a ticket to another status
  func StatusTicket(rail miso.Rail, req StatusTicketReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/status", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface StatusTicketReq {
    id?: string;
    status?: string;
    remark?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  statusTicket() {
    let req: StatusTicketReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/status`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/update

- Description: Edit a ticket title, home, description and prioritized flag (omitted preserves it); omitted or null imageIds keeps attached Ticket Images, [] removes all, a list replaces the ordered set; omitted or null artifactIds keeps attached Ticket Artifacts, [] removes all, a list replaces the ordered set
- JSON Request:
    - "id": (string) 
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
    - "prioritized": (*bool) 
    - "imageIds": ([]string) 
    - "artifactIds": ([]string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "prioritized": (bool) 
      - "followUpOf": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
      - "unreadCommentCount": (int) 
      - "agentAttachment": (*ticket.AgentAttachment) 
        - "agent": (string) 
        - "tmuxSession": (string) 
        - "tmuxWindow": (string) 
        - "running": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "sessionId": (string) 
        - "unread": (bool) 
      - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/update' \
    -H 'Content-Type: application/json' \
    -d '{"artifactIds":[],"description":"","home":"","id":"","imageIds":[],"prioritized":false,"title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type UpdateTicketReq struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Prioritized *bool `json:"prioritized"`
  	ImageIds []string `json:"imageIds"`
  	ArtifactIds []string `json:"artifactIds"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Edit a ticket title, home, description and prioritized flag (omitted preserves it); omitted or null imageIds keeps attached Ticket Images, [] removes all, a list replaces the ordered set; omitted or null artifactIds keeps attached Ticket Artifacts, [] removes all, a list replaces the ordered set
  func UpdateTicket(rail miso.Rail, req UpdateTicketReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/update", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface UpdateTicketReq {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    prioritized?: boolean;
    imageIds?: string[];
    artifactIds?: string[];
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  updateTicket() {
    let req: UpdateTicketReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/update`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/comment

- Description: Append a comment to a ticket; optional source is agent (default) or user; optional imageIds binds ordered unbound Ticket Images and optional artifactIds binds ordered unbound Ticket Artifacts (at most 20 each); content may be empty only when imageIds or artifactIds is non-empty; response includes the created comment with sourceLabel and ordered images[] and artifacts[] metadata
- JSON Request:
    - "id": (string) 
    - "content": (string) 
    - "source": (string) 
    - "imageIds": ([]string) 
    - "artifactIds": ([]string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Comment) response data
      - "id": (string) 
      - "content": (string) 
      - "time": (int64) 
      - "source": (string) 
      - "sourceLabel": (string) 
      - "editedAt": (*int64) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/comment' \
    -H 'Content-Type: application/json' \
    -d '{"artifactIds":[],"content":"","id":"","imageIds":[],"source":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CommentTicketReq struct {
  	RecordId string `json:"id"`
  	Content string `json:"content"`
  	Source string `json:"source"`
  	ImageIds []string `json:"imageIds"`
  	ArtifactIds []string `json:"artifactIds"`
  }

  type Comment struct {
  	Id string `json:"id"`
  	Content string `json:"content"`
  	Time atom.Time `json:"time"`
  	Source string `json:"source"`
  	SourceLabel string `json:"sourceLabel"`
  	EditedAt *atom.Time `json:"editedAt,omitempty"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  // Append a comment to a ticket; optional source is agent (default) or user; optional imageIds binds ordered unbound Ticket Images and optional artifactIds binds ordered unbound Ticket Artifacts (at most 20 each); content may be empty only when imageIds or artifactIds is non-empty; response includes the created comment with sourceLabel and ordered images[] and artifacts[] metadata
  func CommentTicket(rail miso.Rail, req CommentTicketReq) (Comment, error) {
  	var res miso.GnResp[Comment]
  	err := miso.NewDynClient(rail, "/ticket/comment", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Comment
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CommentTicketReq {
    id?: string;
    content?: string;
    source?: string;
    imageIds?: string[];
    artifactIds?: string[];
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Comment;
  }

  export interface Comment {
    id?: string;
    content?: string;
    time?: number;
    source?: string;
    sourceLabel?: string;
    editedAt?: number;
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  commentTicket() {
    let req: CommentTicketReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/comment`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Comment = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/comment/update

- Description: Edit a comment's content, images and artifacts; imageIds omitted or null keeps attached comment Ticket Images, [] removes all, a list replaces the ordered set; artifactIds omitted or null keeps attached comment Ticket Artifacts, [] detaches them leaving rows and files unbound for the unbound sweep, a list replaces the ordered set; keeps source, sourceLabel and original time and sets editedAt to server now; resulting empty content with no images and no artifacts is rejected
- JSON Request:
    - "id": (string) 
    - "commentId": (string) 
    - "content": (string) 
    - "imageIds": ([]string) 
    - "artifactIds": ([]string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Comment) response data
      - "id": (string) 
      - "content": (string) 
      - "time": (int64) 
      - "source": (string) 
      - "sourceLabel": (string) 
      - "editedAt": (*int64) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/comment/update' \
    -H 'Content-Type: application/json' \
    -d '{"artifactIds":[],"commentId":"","content":"","id":"","imageIds":[]}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type UpdateCommentReq struct {
  	RecordId string `json:"id"`
  	CommentId string `json:"commentId"`
  	Content string `json:"content"`
  	ImageIds []string `json:"imageIds"`
  	ArtifactIds []string `json:"artifactIds"`
  }

  type Comment struct {
  	Id string `json:"id"`
  	Content string `json:"content"`
  	Time atom.Time `json:"time"`
  	Source string `json:"source"`
  	SourceLabel string `json:"sourceLabel"`
  	EditedAt *atom.Time `json:"editedAt,omitempty"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  // Edit a comment's content, images and artifacts; imageIds omitted or null keeps attached comment Ticket Images, [] removes all, a list replaces the ordered set; artifactIds omitted or null keeps attached comment Ticket Artifacts, [] detaches them leaving rows and files unbound for the unbound sweep, a list replaces the ordered set; keeps source, sourceLabel and original time and sets editedAt to server now; resulting empty content with no images and no artifacts is rejected
  func UpdateComment(rail miso.Rail, req UpdateCommentReq) (Comment, error) {
  	var res miso.GnResp[Comment]
  	err := miso.NewDynClient(rail, "/ticket/comment/update", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Comment
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface UpdateCommentReq {
    id?: string;
    commentId?: string;
    content?: string;
    imageIds?: string[];
    artifactIds?: string[];
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Comment;
  }

  export interface Comment {
    id?: string;
    content?: string;
    time?: number;
    source?: string;
    sourceLabel?: string;
    editedAt?: number;
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  updateComment() {
    let req: UpdateCommentReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/comment/update`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Comment = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/comment/delete

- Description: Permanently delete a comment and its images and artifacts; returns id, commentCount and unreadCommentCount
- JSON Request:
    - "id": (string) 
    - "commentId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (DeleteCommentRes) response data
      - "id": (string) 
      - "commentCount": (int) 
      - "unreadCommentCount": (int) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/comment/delete' \
    -H 'Content-Type: application/json' \
    -d '{"commentId":"","id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type DeleteCommentReq struct {
  	RecordId string `json:"id"`
  	CommentId string `json:"commentId"`
  }

  type DeleteCommentRes struct {
  	RecordId string `json:"id"`
  	CommentCount int `json:"commentCount"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  }

  // Permanently delete a comment and its images and artifacts; returns id, commentCount and unreadCommentCount
  func DeleteComment(rail miso.Rail, req DeleteCommentReq) (DeleteCommentRes, error) {
  	var res miso.GnResp[DeleteCommentRes]
  	err := miso.NewDynClient(rail, "/ticket/comment/delete", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat DeleteCommentRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface DeleteCommentReq {
    id?: string;
    commentId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: DeleteCommentRes;
  }

  export interface DeleteCommentRes {
    id?: string;
    commentCount?: number;
    unreadCommentCount?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  deleteComment() {
    let req: DeleteCommentReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/comment/delete`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: DeleteCommentRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/comments

- Description: List a ticket's comments, newest first, with the per-comment image and artifact caps in maxImages and maxArtifacts; each comment includes id, content, time, source, sourceLabel, optional editedAt and ordered images[] and artifacts[] metadata {id, filename, contentType, size, url} with [] when none; editedAt is omitted until the comment is edited; comment images download through GET /ticket/image?id=<imageId> and comment artifacts through GET /ticket/artifact?id=<artifactId>
- Query Parameter:
  - "id": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketCommentsRes) response data
      - "comments": ([]ticket.Comment) 
        - "id": (string) 
        - "content": (string) 
        - "time": (int64) 
        - "source": (string) 
        - "sourceLabel": (string) 
        - "editedAt": (*int64) 
        - "images": ([]ticket.TicketImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
        - "artifacts": ([]ticket.TicketArtifact) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
          - "createdAt": (int64) 
      - "maxImages": (int) 
      - "maxArtifacts": (int) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/comments?id='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketCommentsRes struct {
  	Comments []Comment `json:"comments"`
  	MaxImages int `json:"maxImages"`
  	MaxArtifacts int `json:"maxArtifacts"`
  }

  type Comment struct {
  	Id string `json:"id"`
  	Content string `json:"content"`
  	Time atom.Time `json:"time"`
  	Source string `json:"source"`
  	SourceLabel string `json:"sourceLabel"`
  	EditedAt *atom.Time `json:"editedAt,omitempty"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  // List a ticket's comments, newest first, with the per-comment image and artifact caps in maxImages and maxArtifacts; each comment includes id, content, time, source, sourceLabel, optional editedAt and ordered images[] and artifacts[] metadata {id, filename, contentType, size, url} with [] when none; editedAt is omitted until the comment is edited; comment images download through GET /ticket/image?id=<imageId> and comment artifacts through GET /ticket/artifact?id=<artifactId>
  func ListTicketComments(rail miso.Rail, id string) (ListTicketCommentsRes, error) {
  	var res miso.GnResp[ListTicketCommentsRes]
  	err := miso.NewDynClient(rail, "/ticket/comments", "ticketbox").
  		AddQuery("id", id).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketCommentsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketCommentsRes;
  }

  export interface ListTicketCommentsRes {
    comments?: Comment[];
    maxImages?: number;
    maxArtifacts?: number;
  }

  export interface Comment {
    id?: string;
    content?: string;
    time?: number;
    source?: string;
    sourceLabel?: string;
    editedAt?: number;
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listTicketComments() {
    let id: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/comments?id=${id}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketCommentsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/comments/read

- Description: Mark a ticket's comments read
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (MarkCommentsReadRes) response data
      - "id": (string) 
      - "unreadCommentCount": (int) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/comments/read' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketIDReq struct {
  	RecordId string `json:"id"`
  }

  type MarkCommentsReadRes struct {
  	RecordId string `json:"id"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  }

  // Mark a ticket's comments read
  func MarkCommentsRead(rail miso.Rail, req TicketIDReq) (MarkCommentsReadRes, error) {
  	var res miso.GnResp[MarkCommentsReadRes]
  	err := miso.NewDynClient(rail, "/ticket/comments/read", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat MarkCommentsReadRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: MarkCommentsReadRes;
  }

  export interface MarkCommentsReadRes {
    id?: string;
    unreadCommentCount?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  markCommentsRead() {
    let req: TicketIDReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/comments/read`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: MarkCommentsReadRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/attachment

- Description: Fetch a ticket's current Agent Attachment
- Query Parameter:
  - "id": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (TicketAttachmentRes) response data
      - "agentAttachment": (*ticket.AgentAttachment) 
        - "agent": (string) 
        - "tmuxSession": (string) 
        - "tmuxWindow": (string) 
        - "running": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "sessionId": (string) 
        - "unread": (bool) 
      - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/attachment?id='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketAttachmentRes struct {
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Fetch a ticket's current Agent Attachment
  func GetTicketAttachment(rail miso.Rail, id string) (TicketAttachmentRes, error) {
  	var res miso.GnResp[TicketAttachmentRes]
  	err := miso.NewDynClient(rail, "/ticket/attachment", "ticketbox").
  		AddQuery("id", id).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat TicketAttachmentRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: TicketAttachmentRes;
  }

  export interface TicketAttachmentRes {
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getTicketAttachment() {
    let id: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/attachment?id=${id}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: TicketAttachmentRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/list

- Description: List tickets, paged and filtered
- Query Parameter:
  - "page": 
  - "size": 
  - "q": 
  - "home": 
  - "status": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "statuses": ([]ticket.Status) 
        - "value": (string) 
        - "label": (string) 
        - "creatable": (bool) 
        - "remark": (bool) 
        - "default": (bool) 
      - "maxTitleLen": (int) 
      - "maxHomeLen": (int) 
      - "tickets": ([]ticket.Entry) 
        - "id": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "status": (string) 
        - "prioritized": (bool) 
        - "followUpOf": (string) 
        - "followedRemark": (string) 
        - "doneRemark": (string) 
        - "createdAt": (int64) 
        - "updatedAt": (int64) 
        - "editable": (bool) 
        - "deletable": (bool) 
        - "restorable": (bool) 
        - "nextStatuses": ([]string) 
        - "images": ([]ticket.TicketImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
        - "artifacts": ([]ticket.TicketArtifact) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
          - "createdAt": (int64) 
        - "unreadCommentCount": (int) 
        - "agentAttachment": (*ticket.AgentAttachment) 
          - "agent": (string) 
          - "tmuxSession": (string) 
          - "tmuxWindow": (string) 
          - "running": (bool) 
          - "sessionStatus": (string) 
          - "sessionStatusLabel": (string) 
          - "sessionId": (string) 
          - "unread": (bool) 
        - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/list?page=&size=&q=&home=&status='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	Statuses []Status `json:"statuses"`
  	MaxTitleLen int `json:"maxTitleLen"`
  	MaxHomeLen int `json:"maxHomeLen"`
  	Tickets []Entry `json:"tickets"`
  }

  type Status struct {
  	Value string `json:"value"`
  	Label string `json:"label"`
  	Creatable bool `json:"creatable"`
  	Remark bool `json:"remark"`
  	Default bool `json:"default"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // List tickets, paged and filtered
  func ListTickets(rail miso.Rail, page string, size string, q string, home string, status string) (ListTicketRes, error) {
  	var res miso.GnResp[ListTicketRes]
  	err := miso.NewDynClient(rail, "/ticket/list", "ticketbox").
  		AddQuery("page", page).
  		AddQuery("size", size).
  		AddQuery("q", q).
  		AddQuery("home", home).
  		AddQuery("status", status).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketRes;
  }

  export interface ListTicketRes {
    page?: number;
    size?: number;
    total?: number;
    statuses?: Status[];
    maxTitleLen?: number;
    maxHomeLen?: number;
    tickets?: Entry[];
  }

  export interface Status {
    value?: string;
    label?: string;
    creatable?: boolean;
    remark?: boolean;
    default?: boolean;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listTickets() {
    let page: any | null = null;
    let size: any | null = null;
    let q: any | null = null;
    let home: any | null = null;
    let status: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/list?page=${page}&size=${size}&q=${q}&home=${home}&status=${status}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/deleted

- Description: List deleted tickets, paged and filtered
- Query Parameter:
  - "page": 
  - "size": 
  - "q": 
  - "home": 
  - "status": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "statuses": ([]ticket.Status) 
        - "value": (string) 
        - "label": (string) 
        - "creatable": (bool) 
        - "remark": (bool) 
        - "default": (bool) 
      - "maxTitleLen": (int) 
      - "maxHomeLen": (int) 
      - "tickets": ([]ticket.Entry) 
        - "id": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "status": (string) 
        - "prioritized": (bool) 
        - "followUpOf": (string) 
        - "followedRemark": (string) 
        - "doneRemark": (string) 
        - "createdAt": (int64) 
        - "updatedAt": (int64) 
        - "editable": (bool) 
        - "deletable": (bool) 
        - "restorable": (bool) 
        - "nextStatuses": ([]string) 
        - "images": ([]ticket.TicketImage) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
        - "artifacts": ([]ticket.TicketArtifact) 
          - "id": (string) 
          - "filename": (string) 
          - "contentType": (string) 
          - "size": (int64) 
          - "url": (string) 
          - "createdAt": (int64) 
        - "unreadCommentCount": (int) 
        - "agentAttachment": (*ticket.AgentAttachment) 
          - "agent": (string) 
          - "tmuxSession": (string) 
          - "tmuxWindow": (string) 
          - "running": (bool) 
          - "sessionStatus": (string) 
          - "sessionStatusLabel": (string) 
          - "sessionId": (string) 
          - "unread": (bool) 
        - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/deleted?page=&size=&q=&home=&status='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	Statuses []Status `json:"statuses"`
  	MaxTitleLen int `json:"maxTitleLen"`
  	MaxHomeLen int `json:"maxHomeLen"`
  	Tickets []Entry `json:"tickets"`
  }

  type Status struct {
  	Value string `json:"value"`
  	Label string `json:"label"`
  	Creatable bool `json:"creatable"`
  	Remark bool `json:"remark"`
  	Default bool `json:"default"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // List deleted tickets, paged and filtered
  func ListDeletedTickets(rail miso.Rail, page string, size string, q string, home string, status string) (ListTicketRes, error) {
  	var res miso.GnResp[ListTicketRes]
  	err := miso.NewDynClient(rail, "/ticket/deleted", "ticketbox").
  		AddQuery("page", page).
  		AddQuery("size", size).
  		AddQuery("q", q).
  		AddQuery("home", home).
  		AddQuery("status", status).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketRes;
  }

  export interface ListTicketRes {
    page?: number;
    size?: number;
    total?: number;
    statuses?: Status[];
    maxTitleLen?: number;
    maxHomeLen?: number;
    tickets?: Entry[];
  }

  export interface Status {
    value?: string;
    label?: string;
    creatable?: boolean;
    remark?: boolean;
    default?: boolean;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listDeletedTickets() {
    let page: any | null = null;
    let size: any | null = null;
    let q: any | null = null;
    let home: any | null = null;
    let status: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/deleted?page=${page}&size=${size}&q=${q}&home=${home}&status=${status}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/delete

- Description: Delete a ticket
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "prioritized": (bool) 
      - "followUpOf": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
      - "unreadCommentCount": (int) 
      - "agentAttachment": (*ticket.AgentAttachment) 
        - "agent": (string) 
        - "tmuxSession": (string) 
        - "tmuxWindow": (string) 
        - "running": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "sessionId": (string) 
        - "unread": (bool) 
      - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/delete' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketIDReq struct {
  	RecordId string `json:"id"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Delete a ticket
  func DeleteTicket(rail miso.Rail, req TicketIDReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/delete", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  deleteTicket() {
    let req: TicketIDReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/delete`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/restore

- Description: Restore a deleted ticket
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "prioritized": (bool) 
      - "followUpOf": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
      - "images": ([]ticket.TicketImage) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
      - "artifacts": ([]ticket.TicketArtifact) 
        - "id": (string) 
        - "filename": (string) 
        - "contentType": (string) 
        - "size": (int64) 
        - "url": (string) 
        - "createdAt": (int64) 
      - "unreadCommentCount": (int) 
      - "agentAttachment": (*ticket.AgentAttachment) 
        - "agent": (string) 
        - "tmuxSession": (string) 
        - "tmuxWindow": (string) 
        - "running": (bool) 
        - "sessionStatus": (string) 
        - "sessionStatusLabel": (string) 
        - "sessionId": (string) 
        - "unread": (bool) 
      - "agentChatSessionId": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/restore' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketIDReq struct {
  	RecordId string `json:"id"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	Prioritized bool `json:"prioritized"`
  	FollowUpOf string `json:"followUpOf"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  	Images []TicketImage `json:"images"`
  	Artifacts []TicketArtifact `json:"artifacts"`
  	UnreadCommentCount int `json:"unreadCommentCount"`
  	AgentAttachment *AgentAttachment `json:"agentAttachment"`
  	AgentChatSessionId string `json:"agentChatSessionId"`
  }

  type TicketImage struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  }

  type TicketArtifact struct {
  	RecordId string `json:"id"`
  	Filename string `json:"filename"`
  	ContentType string `json:"contentType"`
  	Size int64 `json:"size"`
  	Url string `json:"url"`
  	CreatedAt int64 `json:"createdAt,omitempty"`
  }

  type AgentAttachment struct {
  	Agent string `json:"agent"`
  	TmuxSession string `json:"tmuxSession"`
  	TmuxWindow string `json:"tmuxWindow"`
  	Running bool `json:"running"`
  	SessionStatus string `json:"sessionStatus"`
  	SessionStatusLabel string `json:"sessionStatusLabel"`
  	SessionId string `json:"sessionId"`
  	Unread bool `json:"unread"`
  }

  // Restore a deleted ticket
  func RestoreTicket(rail miso.Rail, req TicketIDReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/restore", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    prioritized?: boolean;
    followUpOf?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
    images?: TicketImage[];
    artifacts?: TicketArtifact[];
    unreadCommentCount?: number;
    agentAttachment?: AgentAttachment;
    agentChatSessionId?: string;
  }

  export interface TicketImage {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
  }

  export interface TicketArtifact {
    id?: string;
    filename?: string;
    contentType?: string;
    size?: number;
    url?: string;
    createdAt?: number;
  }

  export interface AgentAttachment {
    agent?: string;
    tmuxSession?: string;
    tmuxWindow?: string;
    running?: boolean;
    sessionStatus?: string;
    sessionStatusLabel?: string;
    sessionId?: string;
    unread?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  restoreTicket() {
    let req: TicketIDReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/restore`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/workers

- Description: List Workers for active Home Options with non-stopped Workers (running, waiting, idle) first and stopped Workers last, each group in Home Option list order, before paging, with existing list paging defaults and limits; each entry carries state (waiting if any unfinished Worker Session waits, otherwise running if any unfinished session exists, otherwise stopped when stopped or blocked, otherwise idle), persisted started intent, draining (started=false with activeCount greater than 0), blocked and blockedReason for a Home Option without a usable absolute path or, when maxWorkers is greater than 1, without a Git worktree root path, maxWorkers, activeCount, currentTickets as a non-null array of {id,title,status} ordered oldest unfinished session first by startedAt then record id, queuedCount of claimable Ready tickets matching the Home name case-insensitively without a live Agent Attachment, and nextTicket {id,title} or null; invalid paging returns VALIDATION_FAILED
- Query Parameter:
  - "page": 
  - "size": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListWorkersRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "workers": ([]worker.Entry) 
        - "homeOptionId": (string) 
        - "home": (string) 
        - "state": (string) 
        - "started": (bool) 
        - "draining": (bool) 
        - "blocked": (bool) 
        - "blockedReason": (string) 
        - "maxWorkers": (int) 
        - "activeCount": (int) 
        - "currentTickets": ([]worker.CurrentTicket) 
          - "id": (string) 
          - "title": (string) 
          - "status": (string) 
        - "queuedCount": (int) 
        - "nextTicket": (*worker.NextTicket) 
          - "id": (string) 
          - "title": (string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/workers?page=&size='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListWorkersRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	Workers []Entry `json:"workers"`
  }

  type Entry struct {
  	HomeOptionId string `json:"homeOptionId"`
  	Home string `json:"home"`
  	State string `json:"state"`
  	Started bool `json:"started"`
  	Draining bool `json:"draining"`
  	Blocked bool `json:"blocked"`
  	BlockedReason string `json:"blockedReason"`
  	MaxWorkers int `json:"maxWorkers"`
  	ActiveCount int `json:"activeCount"`
  	CurrentTickets []CurrentTicket `json:"currentTickets"`
  	QueuedCount int `json:"queuedCount"`
  	NextTicket *NextTicket `json:"nextTicket"`
  }

  type CurrentTicket struct {
  	ID string `json:"id"`
  	Title string `json:"title"`
  	Status string `json:"status"`
  }

  type NextTicket struct {
  	ID string `json:"id"`
  	Title string `json:"title"`
  }

  // List Workers for active Home Options with non-stopped Workers (running, waiting, idle) first and stopped Workers last, each group in Home Option list order, before paging, with existing list paging defaults and limits; each entry carries state (waiting if any unfinished Worker Session waits, otherwise running if any unfinished session exists, otherwise stopped when stopped or blocked, otherwise idle), persisted started intent, draining (started=false with activeCount greater than 0), blocked and blockedReason for a Home Option without a usable absolute path or, when maxWorkers is greater than 1, without a Git worktree root path, maxWorkers, activeCount, currentTickets as a non-null array of {id,title,status} ordered oldest unfinished session first by startedAt then record id, queuedCount of claimable Ready tickets matching the Home name case-insensitively without a live Agent Attachment, and nextTicket {id,title} or null; invalid paging returns VALIDATION_FAILED
  func ListWorkers(rail miso.Rail, page string, size string) (ListWorkersRes, error) {
  	var res miso.GnResp[ListWorkersRes]
  	err := miso.NewDynClient(rail, "/ticket/workers", "ticketbox").
  		AddQuery("page", page).
  		AddQuery("size", size).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListWorkersRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListWorkersRes;
  }

  export interface ListWorkersRes {
    page?: number;
    size?: number;
    total?: number;
    workers?: Entry[];
  }

  export interface Entry {
    homeOptionId?: string;
    home?: string;
    state?: string;
    started?: boolean;
    draining?: boolean;
    blocked?: boolean;
    blockedReason?: string;
    maxWorkers?: number;
    activeCount?: number;
    currentTickets?: CurrentTicket[];
    queuedCount?: number;
    nextTicket?: NextTicket;
  }

  export interface CurrentTicket {
    id?: string;
    title?: string;
    status?: string;
  }

  export interface NextTicket {
    id?: string;
    title?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listWorkers() {
    let page: any | null = null;
    let size: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/workers?page=${page}&size=${size}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListWorkersRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/workers/sessions

- Description: List a Home Option's Worker Sessions newest first by started time then record id with existing list paging defaults and limits; each entry carries sessionId, homeOptionId, home name snapshot, ticket {id,title,status,deleted} joined from the ticket row including deleted tickets, state (active, finish_requested or finished), finishReason (empty when none), startedAt, finishRequestedAt and finishedAt; returns VALIDATION_FAILED for blank homeOptionId or invalid paging and HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option
- Query Parameter:
  - "homeOptionId": 
  - "page": 
  - "size": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListWorkerSessionsRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "sessions": ([]worker.SessionEntry) 
        - "sessionId": (string) 
        - "homeOptionId": (string) 
        - "home": (string) 
        - "ticket": (SessionTicket) 
          - "id": (string) 
          - "title": (string) 
          - "status": (string) 
          - "deleted": (bool) 
        - "state": (string) 
        - "finishReason": (string) 
        - "startedAt": (int64) 
        - "finishRequestedAt": (*int64) 
        - "finishedAt": (*int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/workers/sessions?homeOptionId=&page=&size='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListWorkerSessionsRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	Sessions []SessionEntry `json:"sessions"`
  }

  type SessionEntry struct {
  	SessionId string `json:"sessionId"`
  	HomeOptionId string `json:"homeOptionId"`
  	Home string `json:"home"`
  	Ticket SessionTicket `json:"ticket"`
  	State string `json:"state"`
  	FinishReason string `json:"finishReason"`
  	StartedAt atom.Time `json:"startedAt"`
  	FinishRequestedAt *atom.Time `json:"finishRequestedAt"`
  	FinishedAt *atom.Time `json:"finishedAt"`
  }

  type SessionTicket struct {
  	ID string `json:"id"`
  	Title string `json:"title"`
  	Status string `json:"status"`
  	Deleted bool `json:"deleted"`
  }

  // List a Home Option's Worker Sessions newest first by started time then record id with existing list paging defaults and limits; each entry carries sessionId, homeOptionId, home name snapshot, ticket {id,title,status,deleted} joined from the ticket row including deleted tickets, state (active, finish_requested or finished), finishReason (empty when none), startedAt, finishRequestedAt and finishedAt; returns VALIDATION_FAILED for blank homeOptionId or invalid paging and HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option
  func ListWorkerSessions(rail miso.Rail, homeOptionId string, page string, size string) (ListWorkerSessionsRes, error) {
  	var res miso.GnResp[ListWorkerSessionsRes]
  	err := miso.NewDynClient(rail, "/ticket/workers/sessions", "ticketbox").
  		AddQuery("homeOptionId", homeOptionId).
  		AddQuery("page", page).
  		AddQuery("size", size).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListWorkerSessionsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListWorkerSessionsRes;
  }

  export interface ListWorkerSessionsRes {
    page?: number;
    size?: number;
    total?: number;
    sessions?: SessionEntry[];
  }

  export interface SessionEntry {
    sessionId?: string;
    homeOptionId?: string;
    home?: string;
    ticket?: SessionTicket;
    state?: string;
    finishReason?: string;
    startedAt?: number;
    finishRequestedAt?: number;
    finishedAt?: number;
  }

  export interface SessionTicket {
    id?: string;
    title?: string;
    status?: string;
    deleted?: boolean;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listWorkerSessions() {
    let homeOptionId: any | null = null;
    let page: any | null = null;
    let size: any | null = null;
    this.http.get<any>(`/ticketbox/ticket/workers/sessions?homeOptionId=${homeOptionId}&page=${page}&size=${size}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListWorkerSessionsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/workers/start

- Description: Start a Home Option's Worker; persists started=true and claims Ready tickets into free Worker Session slots up to its maxWorkers; idempotent when already started and fills remaining free slots; returns the Worker entry; failure codes VALIDATION_FAILED for blank id, HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option, WORKER_HOME_PATH_MISSING for a Home Option without a usable absolute path, WORKER_HOME_NOT_GIT for a Home Option with maxWorkers greater than 1 whose path is not a Git repository root, and WORKER_DRAINING while a stopped Worker still drains its unfinished Worker Sessions
- JSON Request:
    - "homeOptionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "homeOptionId": (string) 
      - "home": (string) 
      - "state": (string) 
      - "started": (bool) 
      - "draining": (bool) 
      - "blocked": (bool) 
      - "blockedReason": (string) 
      - "maxWorkers": (int) 
      - "activeCount": (int) 
      - "currentTickets": ([]worker.CurrentTicket) 
        - "id": (string) 
        - "title": (string) 
        - "status": (string) 
      - "queuedCount": (int) 
      - "nextTicket": (*worker.NextTicket) 
        - "id": (string) 
        - "title": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/workers/start' \
    -H 'Content-Type: application/json' \
    -d '{"homeOptionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type WorkerHomeOptionReq struct {
  	HomeOptionId string `json:"homeOptionId"`
  }

  type Entry struct {
  	HomeOptionId string `json:"homeOptionId"`
  	Home string `json:"home"`
  	State string `json:"state"`
  	Started bool `json:"started"`
  	Draining bool `json:"draining"`
  	Blocked bool `json:"blocked"`
  	BlockedReason string `json:"blockedReason"`
  	MaxWorkers int `json:"maxWorkers"`
  	ActiveCount int `json:"activeCount"`
  	CurrentTickets []CurrentTicket `json:"currentTickets"`
  	QueuedCount int `json:"queuedCount"`
  	NextTicket *NextTicket `json:"nextTicket"`
  }

  type CurrentTicket struct {
  	ID string `json:"id"`
  	Title string `json:"title"`
  	Status string `json:"status"`
  }

  type NextTicket struct {
  	ID string `json:"id"`
  	Title string `json:"title"`
  }

  // Start a Home Option's Worker; persists started=true and claims Ready tickets into free Worker Session slots up to its maxWorkers; idempotent when already started and fills remaining free slots; returns the Worker entry; failure codes VALIDATION_FAILED for blank id, HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option, WORKER_HOME_PATH_MISSING for a Home Option without a usable absolute path, WORKER_HOME_NOT_GIT for a Home Option with maxWorkers greater than 1 whose path is not a Git repository root, and WORKER_DRAINING while a stopped Worker still drains its unfinished Worker Sessions
  func StartWorker(rail miso.Rail, req WorkerHomeOptionReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/workers/start", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface WorkerHomeOptionReq {
    homeOptionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    homeOptionId?: string;
    home?: string;
    state?: string;
    started?: boolean;
    draining?: boolean;
    blocked?: boolean;
    blockedReason?: string;
    maxWorkers?: number;
    activeCount?: number;
    currentTickets?: CurrentTicket[];
    queuedCount?: number;
    nextTicket?: NextTicket;
  }

  export interface CurrentTicket {
    id?: string;
    title?: string;
    status?: string;
  }

  export interface NextTicket {
    id?: string;
    title?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  startWorker() {
    let req: WorkerHomeOptionReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/workers/start`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/workers/stop

- Description: Stop a Home Option's Worker; persists started=false, claims no new tickets and lets all active Worker Sessions continue draining; idempotent when already stopped or idle; returns the Worker entry; failure codes VALIDATION_FAILED for blank id and HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option
- JSON Request:
    - "homeOptionId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "homeOptionId": (string) 
      - "home": (string) 
      - "state": (string) 
      - "started": (bool) 
      - "draining": (bool) 
      - "blocked": (bool) 
      - "blockedReason": (string) 
      - "maxWorkers": (int) 
      - "activeCount": (int) 
      - "currentTickets": ([]worker.CurrentTicket) 
        - "id": (string) 
        - "title": (string) 
        - "status": (string) 
      - "queuedCount": (int) 
      - "nextTicket": (*worker.NextTicket) 
        - "id": (string) 
        - "title": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/workers/stop' \
    -H 'Content-Type: application/json' \
    -d '{"homeOptionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type WorkerHomeOptionReq struct {
  	HomeOptionId string `json:"homeOptionId"`
  }

  type Entry struct {
  	HomeOptionId string `json:"homeOptionId"`
  	Home string `json:"home"`
  	State string `json:"state"`
  	Started bool `json:"started"`
  	Draining bool `json:"draining"`
  	Blocked bool `json:"blocked"`
  	BlockedReason string `json:"blockedReason"`
  	MaxWorkers int `json:"maxWorkers"`
  	ActiveCount int `json:"activeCount"`
  	CurrentTickets []CurrentTicket `json:"currentTickets"`
  	QueuedCount int `json:"queuedCount"`
  	NextTicket *NextTicket `json:"nextTicket"`
  }

  type CurrentTicket struct {
  	ID string `json:"id"`
  	Title string `json:"title"`
  	Status string `json:"status"`
  }

  type NextTicket struct {
  	ID string `json:"id"`
  	Title string `json:"title"`
  }

  // Stop a Home Option's Worker; persists started=false, claims no new tickets and lets all active Worker Sessions continue draining; idempotent when already stopped or idle; returns the Worker entry; failure codes VALIDATION_FAILED for blank id and HOME_OPTION_NOT_FOUND for an unknown or deleted Home Option
  func StopWorker(rail miso.Rail, req WorkerHomeOptionReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/workers/stop", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface WorkerHomeOptionReq {
    homeOptionId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    homeOptionId?: string;
    home?: string;
    state?: string;
    started?: boolean;
    draining?: boolean;
    blocked?: boolean;
    blockedReason?: string;
    maxWorkers?: number;
    activeCount?: number;
    currentTickets?: CurrentTicket[];
    queuedCount?: number;
    nextTicket?: NextTicket;
  }

  export interface CurrentTicket {
    id?: string;
    title?: string;
    status?: string;
  }

  export interface NextTicket {
    id?: string;
    title?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  stopWorker() {
    let req: WorkerHomeOptionReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/workers/stop`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/agent/session/finish

- Description: Request finish for a Worker Session without changing ticket status; validates a non-deleted ticket and matching Worker Session, rejects non-worker sessions with AGENT_SESSION_NOT_WORKER and Worker Sessions of another ticket with WORKER_SESSION_MISMATCH, rejects blank fields with VALIDATION_FAILED and unknown or deleted tickets with TICKET_NOT_FOUND, requires the ticket to be Done for an active session and otherwise fails with WORKER_TICKET_NOT_DONE and a merge-and-user-agreement hint without changing state, moves an active Done-ticket session to finish_requested with trimmed reason, returns success unchanged for an already finish_requested or finished matching session, and responds {id, sessionId, state}
- JSON Request:
    - "id": (string) 
    - "sessionId": (string) 
    - "reason": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (FinishResult) response data
      - "id": (string) 
      - "sessionId": (string) 
      - "state": (string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/agent/session/finish' \
    -H 'Content-Type: application/json' \
    -d '{"id":"","reason":"","sessionId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type FinishAgentSessionReq struct {
  	RecordId string `json:"id"`
  	SessionId string `json:"sessionId"`
  	Reason string `json:"reason"`
  }

  type FinishResult struct {
  	TicketId string `json:"id"`
  	SessionId string `json:"sessionId"`
  	State string `json:"state"`
  }

  // Request finish for a Worker Session without changing ticket status; validates a non-deleted ticket and matching Worker Session, rejects non-worker sessions with AGENT_SESSION_NOT_WORKER and Worker Sessions of another ticket with WORKER_SESSION_MISMATCH, rejects blank fields with VALIDATION_FAILED and unknown or deleted tickets with TICKET_NOT_FOUND, requires the ticket to be Done for an active session and otherwise fails with WORKER_TICKET_NOT_DONE and a merge-and-user-agreement hint without changing state, moves an active Done-ticket session to finish_requested with trimmed reason, returns success unchanged for an already finish_requested or finished matching session, and responds {id, sessionId, state}
  func FinishAgentSession(rail miso.Rail, req FinishAgentSessionReq) (FinishResult, error) {
  	var res miso.GnResp[FinishResult]
  	err := miso.NewDynClient(rail, "/ticket/agent/session/finish", "ticketbox").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat FinishResult
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface FinishAgentSessionReq {
    id?: string;
    sessionId?: string;
    reason?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: FinishResult;
  }

  export interface FinishResult {
    id?: string;
    sessionId?: string;
    state?: string;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  finishAgentSession() {
    let req: FinishAgentSessionReq | null = null;
    this.http.post<any>(`/ticketbox/ticket/agent/session/finish`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: FinishResult = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```
