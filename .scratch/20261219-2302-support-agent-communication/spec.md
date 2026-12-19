**Status:** done

## Problem Statement

Ticketbox records an Agent Attachment for each spawned ticket and can focus the agent's tmux window, but the user cannot read or send messages to the attached agent without leaving ticketbox and looking at the tmux terminal. The user must also open a ticket and click Show Agent to find an attached agent, even though several tickets can share one agent session.

When an agent asks a question through the opencode question tool, the user has to answer it in the terminal. When the agent produces new output, ticketbox gives no signal that an attached agent has new unread activity. After a ticket finishes and its Agent Attachment clears, ticketbox forgets the agent session entirely.

## Solution

Ticketbox gains an Agent Chat for each unique opencode agent session. The Agents tab lists every Agent Chat, including detached ones, with its running/session status, how many tickets are currently attached to it, its linked tickets, and a single unread indicator. The user selects an Agent Chat from the Agents tab or from a Chat action in the ticket View dialog, reads the full text conversation, sends text messages, watches assistant responses stream in markdown, and answers or dismisses pending opencode question forms inline.

Agent Chat history comes from the opencode V2 HTTP API. Ticketbox keeps only the Agent Chat registry and its unread state: an Agent Chat stays listed after its Agent Attachment clears until the user removes it. Any assistant activity marks an Agent Chat unread while its chat is not being viewed; opening or viewing the chat clears the flag. Ticketbox listens to opencode events for live streaming, form changes, and activity, and falls back to fetching the current message and form snapshot when the chat is opened, refreshed, or opencode reconnects.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want an Agents tab that lists every known opencode agent session once, so that I can select an agent without opening a ticket and clicking Show Agent.
2. As a ticketbox user, I want the Agents tab to include both sessions recorded as an Agent Attachment and sessions identified by a followed ticket's `session=...` remark, so that every attached agent is reachable.
3. As a ticketbox user, I want each Agents tab entry to show how many tickets are currently attached to that agent and which tickets they are, so that I can notice agents that no longer serve any ticket.
4. As a ticketbox user, I want each Agents tab entry to show the agent's running state and session status (waiting, working, idle, error), so that I know what the agent is doing.
5. As a ticketbox user, I want an agent session that loses all attached tickets to stay in the Agents tab with zero attached tickets, so that I can return to its conversation later.
6. As a ticketbox user, I want a Remove action on detached agent entries that removes the Agent Chat from ticketbox without touching the opencode session, so that I can tidy the Agents tab.
7. As a ticketbox user, I want Remove to be refused while agent entries are attached to tickets, so that I cannot hide an in-use agent by mistake.
8. As a ticketbox user, I want a Chat action in the ticket View dialog's Agent Attachment block, alongside Show Agent, so that I can open the chat for that ticket's agent from the ticket.
9. As a ticketbox user, I want the chat panel to show the full text conversation for the session, including the original Spawn prompt and work done before this feature, so that I have context when I reply.
10. As a ticketbox user, I want assistant text rendered as Markdown and user text shown plainly, so that code, lists and formatting in agent answers are readable.
11. As a ticketbox user, I want reasoning and tool-call internals hidden from the chat, so that the conversation stays focused on messages.
12. As a ticketbox user, I want to load older messages when the conversation is longer than the first page, so that I can read earlier context.
13. As a ticketbox user, I want to type and send a text message to the agent with steer delivery, so that the agent receives it before its next model call even while it is working.
14. As a ticketbox user, I want assistant responses to stream into the chat live while they are generated, with Markdown finalized as the response completes.
15. As a ticketbox user, I want pending opencode question forms to appear inline in the chat, so that I can answer the agent's question tools without opening the terminal.
16. As a ticketbox user, I want every question form field type supported, including options, single/multi-select, free text, number, integer, boolean, conditional fields and external links, so that any question tool prompt is answerable.
17. As a ticketbox user, I want to submit a question form answer or dismiss the form, and see the card disappear once settled, so that the agent can continue.
18. As a ticketbox user, I want a single unread indicator on an agent entry, on its linked ticket rows and in the ticket View attachment block when the agent produces any activity while its chat is not visible, so that I notice new agent messages.
19. As a ticketbox user, I want agent unread indication kept separate from the existing unread Comments badge, so that I can tell the two kinds of new activity apart.
20. As a ticketbox user, I want agent unread activity marked read automatically while the agent's chat is selected and visible, and also cleared when I open or view the chat, so that the flag reflects what I have not seen.
21. As a ticketbox user, I want the Agent Chat to work whenever the opencode service is reachable, even if the attached agent's tmux process is not running, so that I can continue the conversation from the session API.
22. As a ticketbox user, I want chat errors shown clearly when the opencode service or session is unavailable, with a retry action, so that I know why history or sending is unavailable.
23. As a ticketbox user, I want the Agents tab and chat to update live when attachments, statuses, unread state or question forms change, so that I do not have to refresh manually.
24. As a ticketbox user, I want the Agents tab and chat panel to work on the narrow ticketbox layout as well as desktop, so that I can use them from a phone over Remote access.

## Implementation Decisions

- Agent Chat is a new domain concept: one row per opencode session id, created lazily when the backend observes the session as a current attachment (stored Agent Attachment or followed-remark fallback) and retained after the attachment clears. The Agent Chat is the user-facing conversation; the Agent Attachment stays the per-ticket record.
- The Agents tab lists one entry per unique Agent Chat session id, grouped across tickets that share a spawn, and shows running, session status/label, attached ticket ids/count and unread flag. Entries with attached tickets come first, newest observed first within each group, with session id as tiebreak.
- A detached Agent Chat is one with no currently attached non-deleted tickets. Remove is available only then and deletes only the ticketbox Agent Chat row; opencode sessions are never deleted from ticketbox.
- Agent Chat history is read from the opencode V2 HTTP API discovered through `~/.local/state/opencode/service.json` with Basic auth user `opencode`. Ticketbox never drives the TUI with tmux keystrokes or pane capture and stores no transcript table.
- Opencode access is discovered per operation so service restarts and config changes take effect without restarting ticketbox. Non-streaming chat JSON calls use a bounded request timeout; the event stream uses a long-lived client with reconnect and no total timeout.
- Message history shows only user and assistant text. Assistant message text parts are concatenated in content order with blank-line separation; reasoning and tool parts are omitted; assistant messages with no non-empty text are omitted. Messages are returned oldest first per page; older pages use the opaque opencode cursor.
- Assistant text renders as Markdown in the browser through a vendored Markdown renderer and HTML sanitizer embedded as local static files. User text stays plain with whitespace preserved. Links from rendered Markdown are safe (no script execution, safe new-tab behavior where links open).
- Sending a message calls opencode's session prompt API with `delivery: "steer"` and `resume: true`. Ticketbox sends no automatic retry and no idempotency id; a failed send returns an error and leaves the user's text in the composer. The chat composer sends with Enter, inserts a newline with Shift+Enter, ignores Enter while an IME composition is active, and disables sending while the chat is unavailable.
- A background event subscriber holds one authenticated connection to opencode's global event stream. It maps session events to the owning Agent Chat, including descendant sessions for question forms, reconnects after disconnect or stream overflow, and triggers a frontend refresh after reconnect. Opencode events are live-only and are not replayed.
- Live assistant text deltas for a root session are relayed to ticketbox SSE clients as deltas; text completion, execution changes, form changes and reconnect trigger a snapshot refresh. Ticketbox's existing ticket event stream carries the new events, preserving its local/remote session gate.
- Question forms come from the opencode form API for the root session and its descendant sessions in the same location. Pending forms are passed through with their fields and options intact. The frontend renders all field types: string fields with options or free text (`custom`), number, integer, boolean, multiselect, external links, plus conditional `when` rules where all conditions on a field must hold, unanswered referenced fields make the condition false, and multiselect equality means the selection includes the value. Inactive fields are not required and not answered; hidden fields follow opencode's hidden handling and are not ordinary interactive inputs; external fields render as links and submit no answer value; required fields are validated before submit.
- Submitting a form posts the answer map to the opencode form reply API for the form's owning session; dismissing posts a cancel for that form. Success removes the pending card and refreshes the snapshot.
- Unread is a single boolean per Agent Chat, not a count. Any assistant activity for the session (execution start, assistant text/reasoning/tool events, question form creation, permission request) sets it true; a checker-observed transition to working or waiting also sets it true. Only a false-to-true transition notifies clients. Marking read sets it false and notifies only on a true-to-false transition.
- The frontend marks the selected Agent Chat read when the chat opens, when activity arrives while the chat is selected and the document is visible, and when the document becomes visible with the chat selected. Unread state is stored on the server so it survives reloads and is shared across clients.
- Linked ticket rows and the ticket View attachment block receive the session's unread flag through the existing Agent Attachment projection and show a separate agent-activity badge, distinct from the unread Comments badge.
- The Agent Chat domain owns Agent Chat state writes and serializes them with a per-session keyed lock. Attachment observation/upsert takes the lock, computes current attached ticket ids, inserts the row if absent (preserving existing unread and created time), and releases; unread transitions take the lock and write the boolean; Remove takes the lock, rechecks attached tickets, rejects when attached, then deletes. Notifications go to SSE hubs only after the write completes and the lock is released. There is no in-process cache of Agent Chat rows.
- Chat snapshot, send and form operations run in the domain layer through the opencode client without holding the Agent Chat lock; they do not mutate transcript data in ticketbox. Ticketbox does not cache opencode messages or forms.
- The existing Agents tab UI uses the app's vanilla embedded static frontend style, native dialogs/responsive layout conventions and existing status presentation. The Agents tab sits beside Tickets, Deleted and Homes; Remote stays local-only. The chat panel reuses the existing status pill styles and responsive breakpoints.

## Testing Decisions

- Prefer existing seams. Backend behavior is tested at the web API seam through the existing test router, temp SQLite and fake opencode HTTP/SSE server installed through a temporary HOME service file, plus existing fake launcher/checker seams; tests assert real HTTP envelopes, failure codes and SSE frames rather than internal calls.
- Domain behavior is tested at the exported Agent Chat domain seam against temp SQLite: one row per session id, upsert preserving unread/created time, detached retention, remove refusal while attached, remove success while detached, and unread transition notification only on actual changes.
- The opencode boundary seam is tested with a fake HTTP/SSE server: service discovery/auth, message pagination and text filtering, prompt delivery/steer payload, form reply/cancel paths, error status mapping, descendant session mapping, event relay and reconnect behavior.
- Frontend pure logic is tested through exported helpers in the existing UMD logic module with the existing Node test runner: message ordering/merge, streaming delta accumulation, cursor page merge, question-form answer building including field types and `when` rules, unread visibility/selection decisions, and markdown helper wiring where testable. Existing checks for embedded JS syntax, input attributes and status tones stay green.
- The browser UI is verified against isolated ticketbox data per the repo's frontend verification guidance at handover; node tests alone do not close visual behavior.
- New test files name their seam in the existing convention. Tests assert external behavior, not private helpers or SQL query text.

## Required Skills

None beyond AGENTS.md (`miso`).

## Acceptance Criteria

- [x] Agents tab lists one entry per unique opencode session from stored Agent Attachments and followed-remark fallback, showing running state, session status, attached ticket count/linked tickets and unread indicator.
- [x] Agent Chats persist in SQLite after their Agent Attachment clears, stay listed with zero attached tickets, and disappear from the Agents tab only after an allowed Remove action.
- [x] Remove is refused with a validation/domain error while a session has attached tickets and never deletes the opencode session.
- [x] Ticket View shows a Chat action beside Show Agent and opens the same Agent Chat; Agent Attachment projections expose the session id and unread flag.
- [x] Chat snapshot returns the full user/assistant text conversation from opencode, hides reasoning/tool internals, supports loading older pages, and maps service/session failures to distinct error codes.
- [x] Assistant messages render as sanitized Markdown, streaming text updates live, and Markdown is finalized when the response ends.
- [x] Sending a message delivers steer text to the opencode session and reports failures without losing the composer text.
- [x] Pending question forms from the session and its descendants render inline, support all field types and conditional logic, submit replies, dismiss via cancel, and refresh live.
- [x] Assistant activity sets the single unread flag while the chat is not visible, badges appear on the Agents tab, linked ticket rows and ticket View, and viewing the chat or keeping it visible clears the flag.
- [x] SSE updates refresh the Agents tab, linked ticket rows and open chat without manual reload; reconnect/reopen refreshes messages and forms.
- [x] Chat works while the opencode service is reachable even if the agent's tmux process is not running, and shows an offline error state with retry when the service or session is unavailable.
- [x] The existing ticket list, comments, Home Options, Remote access and Agent Summary behavior stay unchanged.
- [x] Backend, frontend logic and `./scripts/check.sh` checks pass, with new tests naming their seams.

## Out of Scope

- Answering opencode permission prompts (allow once/always/reject).
- Starting, spawning or creating new opencode sessions from the Agents tab.
- Deleting or editing opencode sessions, messages or transcripts from ticketbox.
- Displaying reasoning, tool calls, tool results, file/agent/skill attachments or token/cost details in chat.
- Displaying subagent transcript messages in the root chat; only their pending question forms are surfaced.
- Generic agents other than opencode.
- Filtering an Agent Chat conversation by linked ticket; one session has one shared conversation.
- Remote access changes or new configuration knobs.

## Further Notes

The Agents tab entry's attached ticket count is the current non-deleted ticket set, so a value of zero makes an agent that no longer serves tickets visible at a glance. The existing Show Agent action stays unchanged. Removing a detached Agent Chat is local to ticketbox; the opencode session remains available in opencode.

## Contracts

### Data

Agent Chat table `agent_chat`:

| Column | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `record_id` | string (27) | no | none | primary key, generated id |
| `session_id` | string | no | none | unique index; opencode session id (`ses_...`) |
| `agent` | string | no | `opencode` | agent name stored on the chat |
| `unread` | boolean | no | `false` | single unread activity flag |
| `created_at` | timestamp (ms) | no | now | first time ticketbox observed the session |

Cardinality: `session_id` is unique, so the store holds at most one `agent_chat` row per opencode session id and any number of rows overall. A session may be attached to any number of non-deleted tickets (shared spawn or multiple remark tickets); a ticket has at most one current attachment session. No transcript or form table is stored locally; opencode owns message and form storage.

Agent Attachment projection (existing ticket list, attachment endpoint and chat entry points) adds:

| Field | Type | Meaning |
|---|---|---|
| `sessionId` | string | the attached opencode session id |
| `unread` | boolean | the Agent Chat row's unread flag, false when no row exists |

### Interfaces

All endpoints use the existing miso JSON envelope with `errorCode`, `msg`, `error`, `data` under the existing local/remote access gate.

**List Agent Chats** — `GET /ticket/agent-chats`

Response `data`:

| Field | Type | Notes |
|---|---|---|
| `chats` | array | all Agent Chat rows (attached and detached), never empty-null |

Each entry:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | unique opencode session id |
| `agent` | string | agent name |
| `unread` | boolean | single unread flag |
| `attachedTicketIds` | string[] | unique non-deleted ticket ids currently attached; empty array when detached |
| `running` | boolean | cached attached-agent running state; false when detached or unknown |
| `sessionStatus` | string | `waiting`, `working`, `idle`, `error`, or empty when unknown |
| `sessionStatusLabel` | string | matching label, or empty |
| `createdAt` | number (ms) | Agent Chat creation time |

The list operation discovers current attachments and upserts their rows before returning; it does not require opencode to be reachable and uses the existing checker caches for running and status. Order attached entries first, then `createdAt` descending, then `sessionId`.

**Remove Agent Chat** — `POST /ticket/agent-chats/remove`

Request `{sessionId}`. Success response `data {sessionId}`. Failure codes: `VALIDATION_FAILED` for missing/blank `sessionId`; `AGENT_CHAT_NOT_FOUND` when no row exists; `AGENT_CHAT_ATTACHED` when any non-deleted ticket is currently attached.

**Get Agent Chat snapshot** — `GET /ticket/agent-chats/messages?sessionId=<id>&cursor=<opaque>`

Query: `sessionId` required; `cursor` optional opaque opencode message-list cursor from a previous `nextCursor`.

Success response `data`:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | root Agent Chat session id |
| `messages` | array | page of text messages, oldest first |
| `nextCursor` | string or null | opaque cursor for the next older page, null when exhausted |
| `pendingForms` | array | pending question forms for the session and its descendants; empty array when none |

Message:

| Field | Type | Notes |
|---|---|---|
| `id` | string | opencode message id |
| `role` | string | `user` or `assistant` |
| `text` | string | user prompt text, or assistant text parts joined in content order with blank lines |
| `createdAt` | number (ms) | message creation time |

Pending form:

| Field | Type | Notes |
|---|---|---|
| `id` | string | opencode form id (`frm_...`) |
| `sessionId` | string | owning session id (may be a descendant session) |
| `title` | string | form title |
| `metadata` | object or null | opencode metadata passed through |
| `fields` | array | opencode form fields passed through with `key`, `type`, `title`, `description`, `required`, `hidden`, `when`, `options`, `custom`, `format`, bounds, defaults and `url` where present |

Failure codes: `VALIDATION_FAILED` for missing/blank `sessionId`; `AGENT_CHAT_NOT_FOUND`; `AGENT_SERVICE_UNAVAILABLE`; `AGENT_SESSION_NOT_FOUND`; `AGENT_CHAT_FAILED` for other upstream failures.

**Send message** — `POST /ticket/agent-chats/messages`

Request:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | Agent Chat root session id |
| `text` | string | trimmed non-empty user text |

Success response `data {sessionId, messageId}` where `messageId` is the opencode admitted user message id. Failure codes: `VALIDATION_FAILED`; `AGENT_CHAT_NOT_FOUND`; `AGENT_SERVICE_UNAVAILABLE`; `AGENT_SESSION_NOT_FOUND`; `AGENT_SEND_FAILED`.

**Mark Agent Chat read** — `POST /ticket/agent-chats/read`

Request `{sessionId}`. Success response `data {sessionId, unread: false}`. Failure codes: `VALIDATION_FAILED`; `AGENT_CHAT_NOT_FOUND`.

**Reply to question form** — `POST /ticket/agent-chats/forms/reply`

Request:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | the form's owning session id from `pendingForms` |
| `formId` | string | opencode form id |
| `answer` | object | keyed by field key; values are string, number, boolean or string[] |

Success response `data {sessionId, formId}`. Failure codes: `VALIDATION_FAILED`; `AGENT_SERVICE_UNAVAILABLE`; `AGENT_FORM_INVALID` (opencode 400); `AGENT_FORM_NOT_FOUND` (404); `AGENT_FORM_SETTLED` (409); `AGENT_FORM_FAILED`.

**Dismiss question form** — `POST /ticket/agent-chats/forms/dismiss`

Request `{sessionId, formId}`. Success response `data {sessionId, formId}`. Failure codes: same as reply except no invalid answer path (`VALIDATION_FAILED`, `AGENT_SERVICE_UNAVAILABLE`, `AGENT_FORM_NOT_FOUND`, `AGENT_FORM_SETTLED`, `AGENT_FORM_FAILED`).

**Ticket events SSE** — existing `GET /ticket/events` adds two event types, each with `data:` JSON:

- `agent-chats-changed`: `{sessionIds: string[]}`. Sent when Agent Chat rows are created, removed, unread flags change, attachment sets change, or cached running/session status changes for a listed Agent Chat.
- `agent-chat`: `{sessionId: string, type: "delta", assistantMessageId: string, ordinal: number, delta: string}` for live root-session assistant text deltas; `{sessionId: string, type: "refresh"}` when the chat snapshot or pending forms may have changed (text completion, execution start/end/failure/interruption, form create/reply/cancel, subscriber reconnect).
- Existing `agent-attachments-changed` continues to carry `{ticketIds: string[]}` and is also sent for attached tickets when their session's unread flag changes so ticket rows and the View dialog update.

### Config

No new configuration keys. Agent Chat uses the existing opencode service discovery file `~/.local/state/opencode/service.json` (`url`, `password`), rewrites wildcard/missing hosts to `127.0.0.1`, defaults to `http`, applies Basic auth username `opencode`, and discovers endpoints per operation. Non-streaming chat JSON requests use the existing bounded opencode request timeout; the event stream uses no total timeout and reconnects with bounded backoff.

## Invariants

- At most one `agent_chat` row exists per opencode session id; all writes that observe or remove a session enforce this under the per-session lock and the unique index.
- Every currently attached session (stored Agent Attachment or followed-remark fallback, excluding deleted tickets) is upserted into `agent_chat` without changing an existing row's `unread` or `created_at`.
- An Agent Chat row is never deleted when its attachment clears or when its last ticket is deleted; only an explicit Remove on a detached row deletes it.
- A detached Agent Chat has an empty `attachedTicketIds`; an attached Agent Chat has at least one unique non-deleted ticket id.
- `unread` changes only false → true on assistant activity and true → false on mark-read/visible chat; notifications are emitted only when the value changes.
- Ticketbox never writes opencode transcript storage, never calls tmux for chat content, and never exposes reasoning or tool internals through its chat API.
- Chat snapshot and form operations never use a ticketbox transcript cache; opencode is the source of truth.
- Every JSON endpoint preserves the existing error envelope and existing local/remote access gate; missing or blank required fields return `VALIDATION_FAILED`.

## States and failure

Agent Chat row states: attached (non-empty `attachedTicketIds`), detached (empty `attachedTicketIds`), removed (row absent). Attachment changes move attached ↔ detached; Remove moves detached → removed only. Unread states: `false` and `true`; assistant activity moves false → true, read/visible chat moves true → false; repeated signals in the same state are no-ops without notifications.

Failure mapping:

| Condition | Code |
|---|---|
| Missing/blank sessionId, text, formId or invalid request shape | `VALIDATION_FAILED` |
| Session is not a ticketbox Agent Chat row (or was removed) | `AGENT_CHAT_NOT_FOUND` |
| Remove requested while attached to any non-deleted ticket | `AGENT_CHAT_ATTACHED` |
| Opencode service file missing/invalid, connection refused/timeout, opencode 401, or unreachable stream | `AGENT_SERVICE_UNAVAILABLE` |
| Opencode returns 404 for the session | `AGENT_SESSION_NOT_FOUND` |
| Opencode prompt call fails for another reason | `AGENT_SEND_FAILED` |
| Opencode form reply rejects an invalid answer (400) | `AGENT_FORM_INVALID` |
| Opencode form/session not found (404) | `AGENT_FORM_NOT_FOUND` |
| Opencode form already answered/cancelled (409) | `AGENT_FORM_SETTLED` |
| Opencode form reply/cancel fails for another reason | `AGENT_FORM_FAILED` |
| Unexpected upstream response for snapshot or other chat operation | `AGENT_CHAT_FAILED` |

Degradation: Agents tab listing works without opencode (cached running/status, empty status unknown). Chat panel, send and form operations show an offline error state with retry while the opencode service is unavailable; previously displayed messages may remain visible but sending is disabled. An opencode session removed upstream produces session-unavailable errors while the Agent Chat row remains until removed. Event stream loss is recovered by reconnect plus snapshot refresh; events missed while disconnected are not replayed (history and pending forms are restored from snapshot; an unread activity missed during a total outage is not backfilled). Form/reply calls are not retried automatically; the user can retry after an error.

## Boundaries

Opencode V2 HTTP API is the external system and source of truth for transcript, pending forms and streaming events.

| Operation | Opencode boundary | Direction | Idempotency / order |
|---|---|---|---|
| Discover service | read `service.json` (`url`, `password`), Basic auth user `opencode` | read | per operation; service restart reflected without ticketbox restart |
| Read messages | `GET /api/session/{sessionID}/message` with opaque cursor, oldest-first view built from newest page | read | no writes; cursor opaque; page converted to chronological before returning |
| Read forms | `GET /api/session/{id}/form` and `GET /api/form?location[directory]=<dir>` filtered to root and descendant sessions | read | no writes; pending state only |
| Send message | `POST /api/session/{sessionID}/prompt` with `text`, `delivery: steer`, `resume: true` | write to opencode inbox | one call per user send; no automatic retry or idempotency key; response means queued, not completed |
| Reply form | `POST /api/session/{sessionID}/form/{formID}/reply` with `{answer}` | write to opencode | one call per submit; no retry; 204 success |
| Dismiss form | `DELETE /api/session/{sessionID}/form/{formID}` | write to opencode | one call per dismiss; no retry; 204 success |
| Session tree | `GET /api/session/{sessionID}` and session list to map `parentID` and `location.directory` | read | map descendant form events to the root Agent Chat |
| Live events | `GET /api/event` authenticated SSE, filtered client-side by `data.sessionID` | read | live-only, no replay; one subscriber per ticketbox backend; reconnect with bounded backoff, refresh clients after reconnect |

Ticketbox writes `agent_chat` only; opencode writes transcript/form state. Ticketbox reads opencode state and never modifies opencode storage directly. When opencode is down, ticketbox keeps registry state and serves Agents tab listing; opencode-backed chat operations return the mapped service/session error and do not fabricate history or form state.
