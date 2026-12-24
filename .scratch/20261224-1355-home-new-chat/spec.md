**Status:** done

## Problem Statement

A ticketbox user can start an agent only by spawning a **Ready** **Ticket**, and an **Agent Chat** exists in the Agents tab only when at least one non-deleted **Ticket** is linked to its session. The user cannot start a conversation with an agent for a **Home** without first creating a ticket, and a session started outside ticket-driven **Spawn** would not be recorded, listed, filtered by **Home**, counted as attached, or manageable in the Agents tab.

## Solution

Each **Home Option** in the Homes tab gains a **New Chat** action when it has an absolute path. Clicking it pre-creates the opencode session for the generated id at that path through the OpenCode HTTP API when the service endpoint is available, starts a live opencode session in a new tmux window at that path with no initial prompt, records a ticketless **Agent Chat** with the Home Option's name as its Home snapshot, and opens the Agent Chat dialog ready for the user's first message, loading the empty dialog immediately without a prompt.

A ticketless Agent Chat is attached to its **Home** while its tmux window exists: the Agents tab shows its **Home**, counts it in **Agents Attached**, matches it in the Home filter and in the Attached column, and shows unread activity like other Agent Chats. Closing the tmux window or losing it detaches the chat; Remove is refused while attached and allowed once detached. Editing or deleting the Home Option never rewrites an existing chat's Home snapshot.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a New Chat action on each eligible Home Option row in the Homes tab, so that I can start an agent conversation for that Home without creating a ticket.
2. As a ticketbox user, I want the New Chat action hidden when the Home Option's absolute path field is empty, so that I am not offered an action that cannot launch.
3. As a ticketbox user, I want clicking New Chat to start opencode at the Home Option's absolute path in a new tmux window, so that the agent works in the right directory.
4. As a ticketbox user, I want the new session to start with no initial prompt and without the Home Option's Spawn extra prompt, so that the conversation starts empty for my first message.
5. As a ticketbox user, I want the Agent Chat dialog to open automatically after a new chat starts, so that I can type my first message immediately.
6. As a ticketbox user, I want repeated clicks on New Chat blocked while the request is in flight, so that one click never starts two sessions.
7. As a ticketbox user, I want each click to create a separate session, so that one Home can have several ticketless chats at once.
8. As a ticketbox user, I want the ticketless chat recorded in ticketbox, so that it stays listed in the Agents tab and can be reopened after the dialog closes or ticketbox restarts.
9. As a ticketbox user, I want the chat's Home shown in the Agents tab from its Home snapshot, so that I can tell which Home a ticketless chat belongs to.
10. As a ticketbox user, I want a fallback session name of `<Home>-<short suffix>`, so that multiple ticketless chats for one Home are distinguishable before opencode assigns a title.
11. As a ticketbox user, I want the ticketless chat counted as attached to its Home while its tmux window exists, so that it appears as an active attached agent rather than an orphan.
12. As a ticketbox user, I want the Attached column to show `Home` for a home-attached chat, so that I can tell how it is attached.
13. As a ticketbox user, I want the Agents Home filter to match a ticketless chat's Home snapshot case-insensitively, so that filtering by Home includes those chats.
14. As a ticketbox user, I want the Tickets tab `Agents Attached` summary to include a running home-attached chat, so that the attached-agent count reflects it.
15. As a ticketbox user, I want unread activity on a ticketless chat flagged and cleared like other Agent Chats, so that I notice new messages.
16. As a ticketbox user, I want Close Tmux to detach a ticketless chat, so that closing the session window lets me tidy up the Agents tab.
17. As a ticketbox user, I want a tmux window that disappears on its own to detach its chat, so that exited sessions do not stay attached forever.
18. As a ticketbox user, I want tmux being temporarily unavailable not to detach existing chats, so that a transient failure does not lose their attachment state.
19. As a ticketbox user, I want Remove refused while a chat is attached to its Home, and allowed after it detaches, so that I cannot remove an active session by mistake.
20. As a ticketbox user, I want removing a detached ticketless chat to delete only the ticketbox row and never the opencode session, so that the opencode session remains available in opencode.
21. As a ticketbox user, I want renaming or deleting a Home Option not to rewrite an existing chat's Home snapshot, so that past sessions keep the Home they were started for.
22. As a ticketbox user, I want clear errors when no tmux session, no opencode binary, or an invalid Home Option path prevents launch, with no half-created chat left behind, so that failures are safe to retry.
23. As a ticketbox user, I want the new endpoint and UI to work through the existing local and remote access gate, so that remote access needs no special handling.
24. As a ticketbox user, I want existing ticket Spawn, ticket-attached Agent Chats, tickets, comments and Home Options behavior unchanged, so that the new path does not disturb current work.
25. As a ticketbox user, I want the generated opencode session to exist before the Agent Chat dialog opens when the OpenCode service endpoint is available, so that the empty dialog loads immediately without waiting for a first prompt.

## Implementation Decisions

- The Homes tab Home Option row actions gain a `New Chat` button beside Copy, Edit and Delete. It renders only when the Home Option's trimmed absolute path is non-empty. While its request is in flight the triggering action is disabled so repeated clicks cannot start duplicate sessions. Success opens the existing Agent Chat dialog for the returned session id and refreshes the Agents list; failure shows the server error using the existing error display.
- Add `POST /ticket/agent-chats/new` with request `{home}` naming an active Home Option. The agent is always opencode. It reuses the existing Spawn path checks: active Home Option found by case-insensitive name match, absolute path present, path absolute and an existing directory; tmux and opencode binaries resolved; the most recently active existing tmux session selected; launch rejected when no tmux session exists.
- Launching pre-creates the opencode session for the generated session id at the Home Option's absolute path with `POST /api/session` when the OpenCode service endpoint from the existing service discovery is available. The response data id must match the generated id. When the service endpoint is not configured, session pre-create is skipped and the launch keeps its previous behavior. When the endpoint is configured, an unreachable service or rejected authentication returns `AGENT_SERVICE_UNAVAILABLE`, and a non-200 status, decode failure or missing or mismatched response id returns `SPAWN_FAILED`; either failure creates no tmux window or Agent Chat row.
- Launching creates a new tmux window at the Home Option's absolute path with the generated session id and no initial prompt. The Home Option's extra prompt is not sent. The tmux window name is `<Home>-<last 8 characters of the session id>`.
- Launch orchestration is owned by the spawn domain; Agent Chat rows and attachment state are owned by the ticket Agent Chat domain. The order is: validate request and Home Option path, resolve binaries, pick tmux session, pre-create the OpenCode session when its endpoint is available, create the tmux window, then create the Agent Chat row with the Home snapshot and recorded tmux target under the per-session keyed lock. If tmux window creation fails after the OpenCode session was created, best-effort `DELETE /api/session/<id>` (logging any cleanup failure) and return the error. If the row write fails, kill the created tmux window and best-effort delete the created OpenCode session (logging any cleanup failure) and return an error; no row is written. No row or window is created on any validation, resolution or OpenCode session create failure; when no OpenCode endpoint is configured no cleanup call is made.
- The Agent Chat row gains a Home snapshot and tmux target fields; existing ticket-driven rows keep them empty. A session has at most one row and at most one recorded tmux target; a Home may have any number of ticketless chats, and window names are not unique.
- A ticketless Agent Chat is home-attached while its Home snapshot is non-empty and its recorded tmux window exists. The checker/read path reconciles the target against tmux windows: when a successful window listing omits the target, the target is cleared and the chat detaches. When tmux cannot be listed, the recorded target, attachment state and last known running/closeable state stay unchanged. Close Tmux clears the ticketless chat's recorded target, killing its window if it is still listed. Detaching keeps the Agent Chat row and its Home snapshot listed until removed.
- Agent Chat entries gain `home` (the Home snapshot, empty when none) and `homeAttached` (true only while home-attached). The Home column shows the Home snapshot plus any attached ticket homes, deduplicated, joined with `, `. The fallback session name uses the recorded tmux window name until an opencode session title exists. Existing ticket attachment fields stay ticket-only.
- Attachment display and gates combine ticket attachment and home attachment: the Attached column shows the ticket count when tickets are attached and `Home` when home-attached, joined with `, `; Remove is visible only when both are absent; Remove is refused while either attachment exists. The Agents tab Home filter matches the chat's Home snapshot or attached ticket homes case-insensitively. The Agents Attached summary counts ticket-attached and home-attached chats through the same known-running-status calculation. Unread works through the existing Agent Chat row.
- Home Option rename or delete never rewrites existing chats' Home snapshots, and existing chats stay listed and usable. Only a new launch needs an active Home Option matching the requested Home name with a valid path. The Agents Home filter continues to draw options from active Home Options as today.
- No new domain cache is introduced. Attachment state is read from the Agent Chat row, recorded tmux target, and the checker's existing in-memory tmux snapshot, which also tracks home-attached chat liveness; HTTP list, entry, remove and agent-summary reads reconcile home-chat liveness against a fresh tmux window listing before using that snapshot. Remove takes the per-session keyed lock, rechecks attachments and deletes the row and its command messages; notifications are sent after the write and lock release, matching the existing Agent Chat domain order.
- No new configuration keys are added. The feature reuses existing Home Option path validation, tmux/opencode resolution and Spawn failure codes. No prototype was requested.

## Testing Decisions

- Tests verify external behavior through public seams, not private helpers or query text, and each new test file names its seam in the existing convention.
- Domain seam: the spawn launch operation and the ticket Agent Chat list/entry/close/remove operations, against temporary SQLite and existing fake launcher/checker fixtures. Covers Home Option path validation, OpenCode session pre-create, failure mapping and cleanup, no-prompt window launch, window name suffix, row recording and stored target fields, window kill on row-write failure, attachment derivation and detach on close or missing window, tmux-unavailable retention, Remove refusal and removal, and snapshot retention after Home Option edits.
- HTTP seam: the new endpoint plus existing Agent Chat list/entry/close/remove/summary handlers through the existing miso test router, shared test DB and spawn rig. Covers the JSON envelope, request/response fields, failure codes, `home`/`homeAttached` projection, Home filter, summary count and Remove rules.
- Frontend seam: pure view helpers exported from the existing UMD frontend logic module and exercised by the existing Node test runner, covering Agents row Home/Attached/Remove visibility and Homes row New Chat visibility/pending state. Existing embedded JS syntax, input attribute and status-tone checks stay green; the browser UI is verified against isolated ticketbox data at handover per frontend verification guidance.

## Required Skills

None beyond `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] Homes tab Home Option rows show New Chat only when the option's trimmed absolute path is non-empty; clicking it disables the action until the request settles, starts a session at that path, opens the returned session's Agent Chat dialog, and refreshes the Agents list.
- [x] `POST /ticket/agent-chats/new` validates the Home name and path, pre-creates the opencode session for the generated id at the Home path when the OpenCode service endpoint is available, starts opencode in a new tmux window with the Home Option path, no initial prompt and no extra prompt, records a ticketless Agent Chat with the Home snapshot and tmux target, and returns the contract response.
- [x] New Chat launch failures create no Agent Chat row or tmux window, delete a pre-created OpenCode session when window creation or row write fails (logging a cleanup failure without masking the launch error), return the existing Spawn failure codes, and keep the previous launch behavior when no OpenCode endpoint is configured.
- [x] Ticketless chats are listed in the Agents tab with their Home snapshot and `<Home>-<last 8 characters of session id>` fallback name, work through the existing Agent Chat messages/read/commands APIs, and can be created multiple times for one Home.
- [x] A ticketless chat is home-attached only while its tmux window exists; Close Tmux or a successful tmux listing that lacks the window detaches it, while tmux being unavailable preserves the attachment; detached rows stay listed with their Home snapshot.
- [x] The Agents tab shows `Home` in the Attached column for home-attached chats, matches the chat's Home in the Home filter case-insensitively, includes a running home-attached chat in `Agents Attached`, and shows unread activity for it.
- [x] Remove is refused with `AGENT_CHAT_ATTACHED` while attached to a Home or ticket and succeeds once detached, deleting only the ticketbox row and command messages while leaving the opencode session.
- [x] Renaming or deleting a Home Option leaves existing chats' Home snapshots unchanged; existing ticket Spawn and ticket-attached Agent Chat behavior stay unchanged.
- [x] Backend domain/HTTP tests, frontend logic tests and `./scripts/check.sh` pass, with test files naming their seams.

## Out of Scope

- Sending an initial prompt or the Home Option extra prompt when starting a new chat.
- Support for agents other than opencode.
- Attaching an existing detached ticketless chat to a new ticket, or moving a chat between Homes.
- Renaming, editing or deleting opencode sessions from ticketbox.
- Changing ticket Spawn, ticket lifecycle, Agent Attachment clearing or ticket Home semantics.
- Propagating Home Option edits or deletes to existing chats or tickets.
- Starting a ticketless chat without tmux or without a live opencode session.
- Prototype UI variants, new configuration keys and Remote access changes.

## Further Notes

A ticketless chat's Home is a snapshot of the Home Option name at launch, matching how a ticket keeps a free-text Home. After detach it remains a normal listed Agent Chat with its Home snapshot and can be removed; starting another chat for the same Home requires an active Home Option with a valid path. The existing Home Option extra prompt stays Spawn-only.

## Contracts

### Data

Agent Chat table `agent_chat` gains columns:

| Column | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `home` | string (text) | no | `''` | trimmed Home Option name snapshot for a ticketless chat; empty for other chats |
| `tmux_session` | string (text) | no | `''` | tmux session name of the recorded window; empty when no target |
| `tmux_window_id` | string (text) | no | `''` | tmux window id of the recorded window; empty when no target |
| `tmux_window_name` | string (text) | no | `''` | tmux window name `<Home>-<last 8 characters of session id>`; empty when no target |

Existing columns stay unchanged: `record_id` primary key, `session_id` unique index, `agent` default `opencode`, `unread` default false, `created_at` required.

Cardinality: `session_id` is unique, so at most one `agent_chat` row exists per opencode session. A Home may have many ticketless `agent_chat` rows; `home` is not unique. A row holds at most one recorded tmux target through its target columns, with no target history; detaching clears the three target columns and keeps `home`. No new table or index is added; the Home filter matches in memory like the existing ticket-home filter.

Agent Chat entry JSON adds:

| Field | Type | Meaning |
|---|---|---|
| `home` | string | trimmed Home snapshot; empty when the chat has none |
| `homeAttached` | boolean | true only while `home` is non-empty and the recorded tmux window exists |

`attachedTicketIds` and `attachedTickets` remain ticket-only. Detached ticketless chats keep `home` and report `homeAttached: false`.

### Interfaces

All endpoints use the existing miso JSON envelope with `errorCode`, `msg`, `error`, `data` under the existing local/remote access gate.

**New Agent Chat** — `POST /ticket/agent-chats/new`

Request:

| Field | Type | Notes |
|---|---|---|
| `home` | string | trimmed non-empty active Home Option name, matched case-insensitively |

Success response `data`:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | generated opencode session id (`ses_...`) |
| `agent` | string | `opencode` |
| `home` | string | Home Option name snapshot |
| `tmuxSession` | string | tmux session containing the new window |
| `windowName` | string | `<Home>-<last 8 characters of sessionId>` |

Failure codes (existing Spawn codes): `VALIDATION_FAILED` for blank `home`; `SPAWN_HOME_NOT_FOUND` when no active Home Option matches; `SPAWN_PATH_MISSING` when the option path is blank; `SPAWN_PATH_INVALID` when the path is not absolute, missing or not a directory; `SPAWN_TMUX_UNAVAILABLE` when tmux cannot be resolved or executed; `SPAWN_OPENCODE_UNAVAILABLE` when opencode cannot be resolved; `SPAWN_NO_TMUX_SESSION` when no tmux session exists; `AGENT_SERVICE_UNAVAILABLE` when the configured OpenCode service is unreachable or rejects authentication during session pre-create; `SPAWN_FAILED` for OpenCode session create failure (non-200 status, bad response or missing/mismatched id), tmux window creation failure, row-write failure after window creation, or an unexpected Home Option lookup or persistence failure.

**List Agent Chats** — existing `GET /ticket/agent-chats` response entries add `home` and `homeAttached`; the `home` filter query matches a chat when its `home` snapshot equals the filter case-insensitively or one of its attached tickets' homes matches. Existing fields, paging and ordering stay unchanged.

**Get Agent Chat entry** — existing `GET /ticket/agent-chats/entry` response entry adds `home` and `homeAttached`.

**Remove Agent Chat** — existing `POST /ticket/agent-chats/remove`: `AGENT_CHAT_ATTACHED` now applies to a live home attachment as well as attached tickets; a detached ticketless chat removes successfully with `{sessionId}`.

**Close Agent Chat tmux** — existing `POST /ticket/agent-chats/tmux/close`: on success, a ticketless chat's recorded tmux target is cleared so it is detached; existing ticket-chat behavior and failure codes stay unchanged.

**Agent summary** — existing `GET /ticket/agent-summary` includes home-attached chats in the same attached-running-status calculation as ticket-attached chats.

**Messages, commands, read, forms** — existing Agent Chat endpoints work for a ticketless chat once its row exists; no new failure codes.

### Config

No new configuration keys. New Chat reuses the existing Home Option absolute path, tmux/opencode binary resolution and existing Spawn error codes. Home Option edits are not propagated to existing chats.

## Invariants

- At most one `agent_chat` row exists per opencode session id, enforced by the unique index and the per-session keyed lock; a Home may have any number of ticketless chats and window names need not be unique.
- A ticketless chat has a non-empty Home snapshot from launch through detach and removal; Home Option rename/delete never changes it.
- `homeAttached` is true only when `home` is non-empty and the recorded tmux window exists; detaching clears the recorded tmux target and keeps the row and `home`.
- A ticketless chat can be reached in the Agents tab, Home filter, unread flow and Agent Chat message endpoints only because its row exists; row existence never requires a ticket attachment.
- Launch never leaves a row without a created window: failure before window creation writes no row, and row-write failure kills the created window.
- Remove is refused while either ticket attachment or live home attachment exists; removing a detached chat deletes only its ticketbox row and command messages, never the opencode session.
- Existing ticket Spawn and ticket-attached Agent Chat attachment, unread and removal semantics stay unchanged.

## States and failure

Ticketless Agent Chat states: absent → (successful launch) attached to Home (home snapshot + recorded live tmux target) → (Close Tmux or successful window listing missing the target) detached (home kept, target cleared) → (Remove) removed. A chat may also have ticket attachment through existing paths; both attachment kinds combine for display and Remove refusal.

Failure behavior:

| Condition | Result |
|---|---|
| Blank `home` | `VALIDATION_FAILED`, no window or row |
| No active Home Option matches | `SPAWN_HOME_NOT_FOUND`, no window or row |
| Home Option path blank / relative / missing / not a directory | `SPAWN_PATH_MISSING` or `SPAWN_PATH_INVALID`, no window or row |
| tmux unavailable or no tmux session | `SPAWN_TMUX_UNAVAILABLE` or `SPAWN_NO_TMUX_SESSION`, no window or row |
| opencode binary unavailable | `SPAWN_OPENCODE_UNAVAILABLE`, no window or row |
| OpenCode service endpoint not configured (missing or invalid service discovery) | skip OpenCode session pre-create, launch as before, no cleanup call |
| OpenCode service unreachable or rejects authentication during session pre-create | `AGENT_SERVICE_UNAVAILABLE`, no window or row |
| OpenCode session create returns non-200, invalid response or missing/mismatched id | `SPAWN_FAILED`, no window or row |
| tmux window creation fails after OpenCode session created | best-effort delete that OpenCode session (logging any delete failure), return `SPAWN_FAILED`, no row |
| Agent Chat row write fails after window creation | kill the created window and best-effort delete the created OpenCode session (logging any cleanup failure), return `SPAWN_FAILED`, no row |
| Home Option lookup or persistence fails unexpectedly | `SPAWN_FAILED`, no window or row |
| tmux listing fails during reconciliation | keep recorded target, attachment state and last known running/closeable state unchanged |
| tmux listing succeeds without the recorded window | clear target, chat detaches |
| Close Tmux on a ticketless chat with a recorded target succeeds | kill the window if still listed, clear target, detach; row and Home snapshot stay listed; success even when the window is already gone |
| Close Tmux on a ticketless chat with no recorded or live target | existing `AGENT_NOT_RUNNING`, row unchanged |
| Remove while attached to Home or ticket | `AGENT_CHAT_ATTACHED`, row unchanged |
| Remove on a detached ticketless chat | delete row and command messages, return `{sessionId}` |

## Boundaries

- **tmux**: ticketbox writes new windows and kills windows, and reads session/window listings. The launch uses the most recently active existing tmux session and fails when none exists. Window creation has no idempotency key; each request creates one window and one session, and duplicate clicks are prevented at the UI while the request is in flight. Liveness reconciliation clears a home target only after a successful window listing omits it; a failed tmux listing is treated as unavailable and preserves attachment state.
- **opencode**: ticketbox pre-creates the opencode session for the generated id at the Home directory through the existing service discovery when available, then spawns the opencode binary for the generated session id with no prompt and later uses the existing opencode HTTP/SSE boundary for messages, commands, forms and unread events; ticketbox never writes opencode transcript storage. If the configured service cannot create the session at launch, no window or row is created; when no service endpoint is configured, launch proceeds without pre-create. Once a chat exists, opencode being down affects message/form operations through existing errors while the Agent Chat row and tmux attachment state remain.
- **Home Options**: read-only lookup by active name and path at launch; the chat stores a Home name snapshot. Renames and deletes are not propagated; new launches need an active option with a valid path. No cross-system lock is taken; the per-session Agent Chat lock serializes row writes and Remove.
