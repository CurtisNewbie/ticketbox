**Status:** done

## Problem Statement

Clicking **New Chat** on a **Home Option** in the Homes tab currently creates an opencode session, a tmux window and a ticketless **Agent Chat** row immediately, before the user has written anything. A click that the user abandons, or a dialog closed without sending, leaves behind a live tmux window and an **Agent Chat** entry in the Agents tab. The user asked that a new agent chat started from the home page create no tmux session or other launch state until the first message is sent.

## Solution

Clicking **New Chat** on an eligible **Home Option** opens an empty **Agent Chat** draft dialog for that **Home** with nothing created on the backend. The draft exists only in the dialog: closing it or opening another chat discards it silently, and it never appears in the Agents tab.

Sending the first message — text, an image message, or a slash command — issues one backend request carrying the **Home** name and the message. The server resolves the active **Home Option** by name at that moment, validates its current absolute path and the message, requires the OpenCode service endpoint, pre-creates the opencode session, creates the tmux window at the **Home** path with no initial prompt or extra prompt, records the ticketless **Agent Chat** with the **Home** snapshot and tmux target, and delivers the message with the existing send semantics. The **Home Option** extra prompt is never sent.

Any failure before the launch completes creates no opencode session, tmux window or **Agent Chat** row; the dialog stays in draft with the typed message and staged images kept and the existing error shown, so retry sends the first-message request again. If the launch succeeds but message delivery fails, the launched **Agent Chat** and tmux window are kept: the dialog switches to that chat, keeps the typed message and staged images, and shows the delivery error so the user can resend. Once launched, the chat is a normal home-attached ticketless **Agent Chat**: it is listed in the Agents tab with its **Home** snapshot, counts in **Agents Attached**, matches the Home filter, can be read, messaged, closed and removed like the existing ticketless chats.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want clicking New Chat on a Home Option to open an empty Agent Chat draft for that Home, so that I can write my first message without creating anything yet.
2. As a ticketbox user, I want the draft dialog's composer enabled immediately and focused, so that I can type and send my first message right away.
3. As a ticketbox user, I want New Chat visible only on Home Options with a non-empty trimmed absolute path, so that I am not offered a launch that has no directory to work in.
4. As a ticketbox user, I want clicking New Chat to create no opencode session, no tmux window and no Agent Chat row, so that an abandoned draft leaves no agents, windows or rows behind.
5. As a ticketbox user, I want closing an empty draft or opening another Agent Chat to discard it silently, so that drafts do not clutter the Agents tab or require confirmation.
6. As a ticketbox user, I want clicking New Chat again while a draft is open to replace it with a fresh empty draft, so that each click gives me a clean start.
7. As a ticketbox user, I want my first message to launch the chat and be delivered in one request, so that there is no half-created chat and no extra click to start the agent.
8. As a ticketbox user, I want the first message to resolve the active Home Option by name and its current path at send time, so that a renamed, deleted or edited Home Option is handled consistently with the rest of the app.
9. As a ticketbox user, I want an invalid, missing, edited or deleted Home Option to fail clearly at send time with the existing Spawn error, keeping my draft and message for retry, so that nothing is created for a bad Home.
10. As a ticketbox user, I want the first message to require the OpenCode service endpoint, so that a chat is not created when its messages could not be delivered.
11. As a ticketbox user, I want the first message to start the tmux window at the Home Option's absolute path with the generated session id and no initial prompt, so that the agent works in the right directory.
12. As a ticketbox user, I want the Home Option's Spawn extra prompt never sent with the first message, so that ticketless chats keep their current prompt semantics.
13. As a ticketbox user, I want plain text, image messages and slash commands to work as the first message using the same send semantics as later messages, so that I can start a chat with either text, an image, or a command.
14. As a ticketbox user, I want the first message to keep the client message id, image attachment rules and 20-image cap of normal Agent Chat messages, so that message history and image handling stay consistent.
15. As a ticketbox user, I want a validation failure (blank message, malformed message id, unknown or attached image, too many images) to show the existing error and keep my draft and message, so that I can fix it and retry without anything being created.
16. As a ticketbox user, I want any launch failure (no tmux session, tmux or opencode binary missing, OpenCode service unavailable, session create failure, tmux window failure, Agent Chat row write failure) to create nothing, show the existing error and keep my typed message and staged images, so that retry is safe.
17. As a ticketbox user, I want a first message whose launch succeeds but whose prompt delivery fails to keep the launched chat and tmux window and switch the dialog to that chat with the error and my typed message and images preserved, so that I can resend without retyping.
18. As a ticketbox user, I want staged Agent Chat Images deleted only after the first message delivers successfully, so that a failed launch or failed delivery leaves them available for retry.
19. As a ticketbox user, I want the dialog to switch to the opened Agent Chat and the Agents list to refresh after a successful first message, so that I can continue the conversation immediately.
20. As a ticketbox user, I want the launched chat to show its Home snapshot, count as home-attached while its tmux window exists, match the Home filter, show unread activity and allow Close Tmux and Remove by the existing rules, so that it behaves like the existing ticketless home chat.
21. As a ticketbox user, I want the first-message endpoint to work through the existing local and remote access gate, so that remote access needs no special handling.
22. As a ticketbox user, I want existing ticket Spawn, ticket-attached Agent Chats, Discover, Attach, Close Tmux, Remove, Home filter, Agents Attached summary and unread behavior unchanged, so that this change does not disturb current work.

## Implementation Decisions

- The Homes tab **New Chat** action still renders only when the Home Option's trimmed absolute path is non-empty, and is disabled while a Home Option edit/add/delete is pending as today. Clicking New Chat no longer calls the backend: it opens a fresh empty Agent Chat draft dialog for that Home's name, replacing any open draft. No per-row New Chat request-pending state remains.
- The draft dialog is client-only state for one Home name. It opens with the Home name in the dialog header, an empty message area, no running/session status, no Attach action and an enabled composer; it loads no messages, commands or entry and does not mark a chat read or refresh the Agents list. Closing the draft, opening any other **Agent Chat**, or clicking New Chat again discards the draft silently. A draft never appears in the Agents tab.
- The first send from a draft uses the existing composer checks (blank text with no images, image upload in flight) and builds one first-message request. Because a draft makes no backend call to read the server's maxImages, the server rejects an over-cap image list during the first-message call with VALIDATION_FAILED and the draft, typed text and staged images are kept. While the request is in flight the composer is blocked from a second send. On a plain prompt the existing optimistic pending user bubble is shown; on failure the pending bubble is removed and the typed text and staged images are kept in the composer with the error shown. On any launch or delivery failure the draft's typed text and staged images are preserved.
- The existing `POST /ticket/agent-chats/new` endpoint is replaced in contract by the first-message launch request: its request now carries Home and the first message fields, and its response carries the launch result plus the delivered message id or delivery error. There is no compatibility behavior for a Home-only request; the embedded UI is the only caller. The API documentation is regenerated with the changed handler description and DTOs in the same change.
- Request validation happens before any launch side effect: blank Home, blank text with no images, a messageId not starting with `msg_`, or image ids that are blank, duplicated, over 20, unknown, or already attached all return the existing validation or image errors and create nothing. Image ids are loaded as staged unbound **Ticket Images** under the existing image lifecycle lock; they are deleted only after the first message delivers successfully, and stay unbound on every failure.
- The spawn domain owns the first-message launch orchestration; the ticket **Agent Chat** domain continues to own Agent Chat rows and attachment state. Order: validate request and staged images; resolve the active **Home Option** by case-insensitive name and validate its current absolute path; resolve tmux and opencode binaries and the most recently active tmux session; generate the session id and the `<Home>-<last 8 characters of session id>` window name; require and read the OpenCode service endpoint from the existing service discovery; pre-create the opencode session for the generated id at the Home path through the OpenCode HTTP API; create the tmux window with the generated session id and no prompt; create the ticketless **Agent Chat** row with the Home snapshot and recorded tmux target under the existing per-session keyed lock; then deliver the first message using the existing send semantics (images → prompt with files; text-only leading `/` → Compaction or Command; otherwise prompt with the client message id, steer delivery and resume). No new domain cache is introduced and no cross-system lock is taken beyond the per-session row lock and image lifecycle lock.
- Cleanup matches the existing New Chat launch: OpenCode session create failure or any earlier validation/resolution failure creates no tmux window or row; tmux window creation failure after session pre-create best-effort deletes that opencode session; row write failure after window creation kills the created window and best-effort deletes the opencode session, logging cleanup failures without masking the launch error; no row or window is created on any launch failure. Unlike the previous New Chat behavior, a missing or invalid OpenCode service discovery is `AGENT_SERVICE_UNAVAILABLE` and creates nothing, because the first message requires the service to deliver the prompt.
- If launch succeeds and message delivery fails, nothing is rolled back: the opencode session, tmux window and Agent Chat row stay, staged images stay unbound, and the endpoint returns a successful envelope carrying the launch result with non-empty delivery error code and message fields. The dialog then switches to the opened Agent Chat for the returned session id, preserves the typed text and staged images in its composer, and shows the delivery error so the user can resend with the normal send action. If delivery succeeds, the dialog switches to the opened Agent Chat and the Agents list refreshes as for an existing chat.
- After launch, the chat is an ordinary ticketless home-attached **Agent Chat** with its Home snapshot and tmux target. Existing Agents tab rendering, Home filter, **Agents Attached** summary, unread, Close Tmux, Remove, Attach (once detached), and message/command/form/read endpoints stay unchanged and work through the existing row.
- The first-message delivery reuses the existing Agent Chat send behavior, error codes and timeout; no new failure codes are added. No new database columns or tables are added; the existing `home` snapshot and tmux target columns on the Agent Chat row are written as today.

## Testing Decisions

- Tests verify external behavior through public seams, not private helpers or query text, and each new or updated test file names its seam in the existing convention.
- Domain seam: the spawn first-message launch operation and the ticket Agent Chat row/attachment operations against temporary SQLite and existing fake launcher, checker and OpenCode service fixtures. Covers request and image validation, required OpenCode service endpoint, Home lookup at send time, launch order and cleanup on each pre-row failure, row recording with Home snapshot and tmux target, first-message delivery for text, images and slash commands with message id handling, image deletion only after successful delivery, and partial delivery failure keeping the launched row/window with unbound images. Existing ticketless-chat lifecycle tests that created chats through the old New Chat operation are updated to use the first-message operation or a direct row fixture where launch is irrelevant.
- HTTP seam: `POST /ticket/agent-chats/new` through the existing miso test router, shared test database and spawn rig with the fake OpenCode service. Covers the JSON envelope, request/response fields, all launch failure codes, the partial-success response fields, and that the created chat is listed and behaves through existing Agent Chat endpoints.
- Frontend seam: pure view/state helpers exported from the existing UMD frontend logic module and exercised by the existing Node test runner. Covers New Chat visibility and disabled state without request-pending, draft state and composer enablement, first-message payload construction, launch-failure and delivery-failure draft transitions, and draft discard/replace. Existing embedded JS syntax, input attribute, status-tone and Node checks stay green; the browser UI is verified against isolated ticketbox data at handover per frontend verification guidance.
- The full test suite and `./scripts/check.sh` run in the integration worktree before the squash.

## Required Skills

None beyond `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] Homes tab Home Option rows show New Chat only when the trimmed absolute path is non-empty; clicking it opens a fresh empty draft dialog for that Home with the composer enabled immediately, replacing any open draft, and creates no backend call, opencode session, tmux window or Agent Chat row.
- [x] Closing the draft, opening another Agent Chat, or clicking New Chat again discards the draft silently; a draft never appears in the Agents tab and no pending state remains on the Homes rows.
- [x] Sending any first message (text, image message, or slash command) issues one first-message request; the server validates the request and staged images, resolves the active Home Option by name and current path, requires the OpenCode service endpoint, pre-creates the opencode session, creates the tmux window at the Home path with no initial prompt and no extra prompt, records the ticketless Agent Chat with the Home snapshot and tmux target, and delivers the message with the existing send semantics and client message id rules.
- [x] Request, image, Home Option, path, tmux, opencode binary, OpenCode service, session create, tmux window and row-write failures create no opencode session, tmux window or Agent Chat row (with the existing best-effort cleanup), return the existing failure codes, and leave the draft, typed text and staged images intact with the error shown for retry.
- [x] If launch succeeds but message delivery fails, the launched opencode session, tmux window and Agent Chat row stay, staged images stay unbound, and the response carries the launch result with non-empty delivery error code and message; the dialog switches to the opened chat with typed text, staged images and error preserved so the user can resend.
- [x] On successful first-message delivery, staged images are deleted, the dialog switches to the opened Agent Chat, the Agents list refreshes, and the chat behaves as an existing home-attached ticketless chat (Home snapshot, Agents Attached, Home filter, unread, Close Tmux, Remove, Attach when detached).
- [x] A renamed, deleted or edited Home Option between opening the draft and sending is resolved at send time: edited path is used, renamed/deleted fails with SPAWN_HOME_NOT_FOUND, and nothing is created on failure.
- [x] Existing ticket Spawn, ticket-attached Agent Chats, Discover, Attach, Close Tmux, Remove, Agents summary and unread behavior stay unchanged; the endpoint works through the existing local and remote access gate, and the generated API documentation is updated.
- [x] Backend domain/HTTP tests, frontend logic tests and `./scripts/check.sh` pass, with test files naming their seams.

## Out of Scope

- Keeping the old immediate-launch New Chat behavior or supporting Home-only requests to the first-message endpoint.
- Creating a backend record, opencode session or tmux window before the first message is sent.
- Launching a chat without a configured and reachable OpenCode service endpoint.
- Sending the Home Option extra prompt or an initial prompt when the tmux window launches.
- Changing ticket Spawn, Discover, Attach, Close Tmux, Remove, Agent summary, Home filter, unread, or existing ticket-attached Agent Chat behavior.
- Support for agents other than opencode, new configuration keys, Home Option edit/delete changes, Remote access changes, or new database columns.
- Changing the Home Option extra prompt behavior for Spawn.

## Further Notes

The Home Option is resolved by name at send time rather than snapshotted on click. The draft holds only the Home name; once the launched Agent Chat row exists, its Home snapshot behaves like any other ticketless chat, and later Home Option renames or deletes never rewrite it. The opencode service endpoint is now required before launch so that the first message cannot leave an orphaned launched chat behind when no delivery path exists; an error after launch is still possible and leaves the launched chat in place for retry.

## Contracts

### Data

No new tables, columns or indexes. The existing `agent_chat` table keeps its cardinality: `session_id` is unique, so at most one row exists per opencode session; a Home may have many ticketless rows; a row holds at most one recorded tmux target through its existing target columns. A first-message launch writes the same row shape as the previous New Chat launch: `home` is the trimmed Home Option name snapshot, and the three tmux target columns hold the session name, window id and window name `<Home>-<last 8 characters of session id>`; `agent` is `opencode`, `unread` is false, and `created_at` is set at row creation. A draft is never stored as a row.

### Interfaces

All endpoints use the existing miso JSON envelope with `errorCode`, `msg`, `error`, `data` under the existing local/remote access gate.

**New Agent Chat with First Message** — `POST /ticket/agent-chats/new`

This replaces the previous Home-only New Chat contract. The agent is always opencode.

Request:

| Field | Type | Notes |
|---|---|---|
| `home` | string | required trimmed non-empty active Home Option name, matched case-insensitively |
| `text` | string | trimmed; may be empty only when `imageIds` is non-empty |
| `imageIds` | string[] | optional ordered unbound Ticket Image ids, at most 20, no blank or duplicate ids; sent as Agent Chat Images |
| `messageId` | string | optional client message id; when non-empty must start with `msg_`; used for normal prompt sends and ignored by Command and Compaction sends |

Success response `data`:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | generated opencode session id (`ses_...`) |
| `agent` | string | `opencode` |
| `home` | string | Home Option name snapshot |
| `tmuxSession` | string | tmux session containing the new window |
| `windowName` | string | `<Home>-<last 8 characters of sessionId>` |
| `messageId` | string | server message id from delivery; empty when delivery failed or a Command send returns no id |
| `messageErrorCode` | string | empty when the first message delivered; existing send failure code when launch succeeded but delivery failed |
| `messageError` | string | empty when the first message delivered; human-readable delivery error when failed |

Failure codes before launch (existing codes, nothing created): `VALIDATION_FAILED` for blank `home`, blank `text` with no `imageIds`, blank or duplicate `imageIds`, more than 20 images, an already-attached image, or a `messageId` not starting with `msg_`; `TICKET_IMAGE_NOT_FOUND` for an unknown image id; `SPAWN_HOME_NOT_FOUND` when no active Home Option matches; `SPAWN_PATH_MISSING` when the option path is blank; `SPAWN_PATH_INVALID` when the path is not absolute, missing or not a directory; `SPAWN_TMUX_UNAVAILABLE` when tmux cannot be resolved or executed; `SPAWN_OPENCODE_UNAVAILABLE` when opencode cannot be resolved; `SPAWN_NO_TMUX_SESSION` when no tmux session exists; `AGENT_SERVICE_UNAVAILABLE` when the OpenCode service endpoint is not configured, unreachable or rejects authentication during session pre-create; `SPAWN_FAILED` for OpenCode session create failure (non-200 status, bad response or missing/mismatched id), tmux window creation failure after session creation, row-write failure after window creation, or an unexpected Home Option lookup or persistence failure.

Delivery failure after a successful launch is not an envelope error: the call returns a successful envelope with the launch fields and non-empty `messageErrorCode` and `messageError`. `messageErrorCode` uses the existing send failure codes (`AGENT_SERVICE_UNAVAILABLE`, `AGENT_SESSION_NOT_FOUND`, `AGENT_SEND_FAILED`, `AGENT_COMMAND_NOT_FOUND`).

**Other Agent Chat endpoints** — unchanged: after a successful launch the created chat is returned by the existing list/entry endpoints with `home` and `homeAttached`, and existing messages, commands, forms, read, remove, close-tmux, attach and agent-summary endpoints work on it by its session id.

**UI contract** — the Homes tab New Chat button contract stays visible only when the trimmed absolute path is non-empty; it no longer makes a request or keeps a request-pending disabled state. The Agent Chat dialog shows a draft state for a Home name: header Home name, empty body, disabled-free composer enabled immediately, no Attach action, no session/status pill; first send transitions to the opened Agent Chat on launch success (with or without delivery error) and stays in draft on launch failure. Draft replacement/close discards silently.

### Config

No new configuration keys. The feature reuses the existing Home Option absolute path, tmux/opencode binary resolution, most-recently-active tmux session choice, OpenCode service discovery and existing Spawn/Agent send failure codes. Unlike the previous New Chat launch, the OpenCode service endpoint is required for the first-message launch and is not skipped when missing.

## Invariants

- A draft exists only in the UI; no `agent_chat` row, opencode session or tmux window exists until a first-message launch reaches that step.
- A successful first-message launch creates exactly one opencode session, one tmux window and one `agent_chat` row with the Home snapshot and recorded tmux target; at most one `agent_chat` row exists per session id, enforced by the unique index and per-session keyed lock.
- Any validation, image, Home, path, tool, tmux session, OpenCode service or pre-row launch failure creates no row and no window; session create/window failures clean up the session as existing New Chat does; row-write failure kills the created window and cleans up the session.
- The Home Option extra prompt and any initial prompt are never sent by the first-message launch; only the user's first message is delivered.
- Staged Agent Chat Images stay unbound and are deleted only after the first message delivers successfully; every failure keeps them available for retry.
- A launch succeeded but delivery failed leaves the launched session/window/row in place and reports the delivery error in the successful response; the dialog switches to that chat and the user can resend with the normal send action.
- After launch, the chat's Home snapshot, home attachment while its tmux window exists, Home filter match, summary count, unread flag, Close Tmux, Remove refusal/allowance and Attach rules stay exactly as the existing ticketless home chat.
- Existing ticket Spawn and ticket-attached Agent Chat attachment, unread and removal semantics stay unchanged.

## States and failure

Draft state (client only, no server record): clicking New Chat on an eligible Home Option creates a draft for that Home; clicking New Chat again replaces it; closing the dialog or opening another chat discards it. A draft sends a first message → server launch → on launch failure stays draft (nothing created, message/images kept, error shown); on launch success transitions to an opened Agent Chat attached to Home (delivered message) or an opened Agent Chat with a delivery error (message not delivered, chat/window kept, typed text/images kept for retry). Once launched the chat follows the existing ticketless chat lifecycle: absent → attached to Home → (Close Tmux or missing window listing) detached → (Remove) removed.

Failure behavior:

| Condition | Result |
|---|---|
| Blank `home` | `VALIDATION_FAILED`, no launch, draft kept |
| Blank `text` with no `imageIds`, bad `messageId`, bad/too many/attached `imageIds` | `VALIDATION_FAILED`, no launch, draft kept |
| Unknown image id | `TICKET_IMAGE_NOT_FOUND`, no launch, draft kept |
| No active Home Option matches (including renamed/deleted after click) | `SPAWN_HOME_NOT_FOUND`, no launch, draft kept |
| Home Option path blank / relative / missing / not a directory | `SPAWN_PATH_MISSING` or `SPAWN_PATH_INVALID`, no launch, draft kept |
| tmux unavailable or no tmux session | `SPAWN_TMUX_UNAVAILABLE` or `SPAWN_NO_TMUX_SESSION`, no launch, draft kept |
| opencode binary unavailable | `SPAWN_OPENCODE_UNAVAILABLE`, no launch, draft kept |
| OpenCode service endpoint not configured or invalid service discovery | `AGENT_SERVICE_UNAVAILABLE`, no launch, draft kept |
| OpenCode service unreachable or rejects authentication during session pre-create | `AGENT_SERVICE_UNAVAILABLE`, no launch, draft kept |
| OpenCode session create returns non-200, invalid response or missing/mismatched id | `SPAWN_FAILED`, no launch, draft kept |
| tmux window creation fails after OpenCode session created | best-effort delete that OpenCode session (logging any delete failure), `SPAWN_FAILED`, no row, draft kept |
| Agent Chat row write fails after window creation | kill the created window and best-effort delete the created OpenCode session (logging any cleanup failure), `SPAWN_FAILED`, no row, draft kept |
| Home Option lookup or persistence fails unexpectedly | `SPAWN_FAILED`, no launch, draft kept |
| Launch succeeds, message delivery fails | keep session, window and row; successful response with launch fields and non-empty `messageErrorCode`/`messageError`; staged images stay unbound; dialog opens the chat with typed text/images and error shown; user resends normally |
| Launch and delivery succeed | delete staged images; successful response with `messageId` and empty error fields; dialog opens the chat and Agents list refreshes |
| Existing chat lifecycle failures (Close Tmux, Remove, messages, forms, unread) | unchanged from existing behavior |

## Boundaries

- **tmux**: ticketbox writes new windows and kills windows, and reads session/window listings. The launch uses the most recently active existing tmux session and fails when none exists; no tmux window is created before the first message. Window creation has no idempotency key; one first-message request creates one window and one session, and duplicate sends are blocked at the UI while the request is in flight. Liveness reconciliation after launch stays as existing behavior: a failed tmux listing preserves attachment state, a successful listing without the window detaches.
- **opencode**: ticketbox requires the configured OpenCode service endpoint before launch, pre-creates the opencode session for the generated id at the Home directory, then spawns the opencode binary for the generated session id with no prompt, and delivers the first message through the existing opencode HTTP boundary. ticketbox never writes opencode transcript storage. If the service endpoint is missing or session create fails, no window or row is created; if delivery fails after launch, the session/window/row stay and the error is returned as partial-success response. Once a chat exists, opencode being down affects messages/forms through existing errors while the Agent Chat row and tmux attachment state remain.
- **Home Options**: read-only lookup by active name and current path at first-message send time; the chat stores a Home name snapshot only when the row is created. Renames and deletes are not propagated; a draft opened for a renamed/deleted option fails at send and creates nothing. No cross-system lock is taken; the per-session Agent Chat lock serializes row writes and Remove, and the existing image lifecycle lock protects staged image load/delete.
- **Ticket Images**: the first message may reference up to 20 staged unbound Ticket Images, loaded under the existing image lifecycle lock and deleted only after successful delivery; failed launches and failed deliveries leave them unbound for retry. No image bytes are stored in the Agent Chat.
