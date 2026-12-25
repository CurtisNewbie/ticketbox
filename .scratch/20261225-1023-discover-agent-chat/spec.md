# Spec: Discover and attach unknown opencode sessions

**Status:** done

## Problem Statement

opencode and tmux sessions can already be running when the user opens ticketbox, started outside
ticketbox in a terminal or another tmux window. The Agents page lists only opencode sessions that
have an Agent Chat row, so these sessions are invisible there. The user cannot see what is running
or bring an existing session into the Agent Chat page without manually recreating its state.

## Solution

The Agents tab toolbar gains a Discover button that opens a Discover dialog. The dialog lists the
Unknown Sessions the opencode service reports: root opencode sessions with no Agent Chat and not
referenced by ticketbox. Each row shows the opencode session title, session id, directory and
status, with an Attach button. Attaching creates one Agent Chat for that session: it binds the live
tmux window that already hosts the session, attaches chat-only when the session is active outside
tmux, or spawns a new tmux window in the most recently active tmux session when the session is idle.
The dialog closes on success and the Agents list refreshes, so the attached session appears as a
normal Agent Chat.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agents page user, I want a Discover button in the Agents tab toolbar, so that I can find
   opencode sessions that ticketbox does not show yet.
2. As an Agents page user, I want the Discover button to open a native dialog, so that discovery does
   not navigate away from the Agents page.
3. As an Agents page user, I want the dialog to list root opencode sessions that have no Agent Chat
   row and are not referenced by ticketbox, so that only genuinely unknown sessions appear.
4. As an Agents page user, I want subagent sessions excluded from the list, so that nested sessions
   do not clutter discovery.
5. As an Agents page user, I want sessions from every directory listed, so that I can find sessions
   started in any repository.
6. As an Agents page user, I want each row to show the opencode session title, session id, directory
   and status, so that I can identify the right session before attaching it.
7. As an Agents page user, I want an empty title to fall back to the session id, so that every row
   has a readable label.
8. As an Agents page user, I want discovery to show the 100 most recently updated opencode sessions
   that the opencode service reports, so that the list matches the service's supported listing.
9. As an Agents page user, I want each row's status to use the same Waiting, Working, Idle and Error
   labels as the Agents page, so that status language stays consistent.
10. As an Agents page user, I want the dialog to show a loading state, an empty state and an error
    state with a retry action, so that I always know what the dialog is doing.
11. As an Agents page user, I want the Discover dialog to close without changing anything, so that
    opening discovery has no side effects.
12. As an Agents page user, I want an Attach button on every row, so that I can attach a discovered
    session with one click.
13. As an Agents page user, I want Attach to bind the live tmux window that already hosts the
    session, so that ticketbox tracks the existing window instead of opening a second one.
14. As an Agents page user, I want Attach to create a chat-only Agent Chat when the session is active
    in opencode or already runs outside tmux, so that ticketbox does not start a duplicate opencode
    process for the same session.
15. As an Agents page user, I want Attach to spawn a new tmux window in the most recently active
    tmux session when the session is idle and has no tmux window, so that I can revive it from
    ticketbox.
16. As an Agents page user, I want a spawned window to use the session's opencode directory as its
    work directory and to run the existing prompt-less command for the session id, so that the
    session resumes in the right place with no new conversation.
17. As an Agents page user, I want the attached Agent Chat's Home to be the active Home Option whose
    absolute path exactly matches the session directory, otherwise the directory's basename, so that
    attached chats fit the existing Home display and filtering.
18. As an Agents page user, I want the spawned window to be named `<Home>-<short session id>`, so
    that its naming matches a new ticketless Agent Chat.
19. As an Agents page user, I want the attached Agent Chat to appear on the Agents page after the
    dialog closes and the list refreshes, so that I can open the conversation immediately.
20. As an Agents page user, I want a chat bound to an existing tmux window or spawned window to show
    as Running with its opencode status, and a chat-only attach to stay listed and be removable, so
    that each attach mode behaves like its corresponding Agent Chat.
21. As an Agents page user, I want Attach to reject a session that already has an Agent Chat, so that
    two chats can never exist for one opencode session.
22. As an Agents page user, I want Attach to show its error in the dialog and refresh the row list,
    so that stale rows disappear and I can pick another session.
23. As an Agents page user, I want every row's Attach button disabled while an attach request is
    pending, so that repeated clicks cannot start duplicate requests.
24. As an Agents page user, I want a failed Attach to leave no stray tmux window and no Agent Chat
    row behind, so that retrying starts from the same state.
25. As an Agents page user, I want an unavailable opencode service to fail discovery and attach with
    an explicit error, so that I know why no sessions can be found.
26. As an Agents page user, I want existing Agents page rows, status, unread, sorting, paging, Home
    filtering, Close Tmux, Remove, Spawn, New Chat and ticket links to stay unchanged, so that this
    change only adds discovery and attaching.

## Implementation Decisions

- **Unknown Session** is a root opencode session (`parentID` empty) returned by the opencode session
  list that has no Agent Chat row and is not referenced by ticketbox's current known-session set
  (current Agent Attachments, ticket chat links and followed-remark agent sessions). Discovery
  filters the opencode list against those sets; it does not create, observe or modify any session,
  ticket or Agent Chat row.
- The opencode session list is the existing single request for at most the 100 most recently updated
  sessions (`limit=100`, `order=desc`). Discovery preserves that order and adds no pagination or
  larger-limit probing.
- Discovery never requires a directory to match a Home Option and lists sessions from every
  directory.
- Row status reuses the same opencode-derived status rules as the Agents page: pending question
  forms or permissions in the session's descendant subtree give Waiting, an active session or
  subagent in the subtree gives Working, a failed session outcome gives Error, otherwise Idle. Status
  derivation is best-effort: a failure reading the active-session list still returns the sessions
  with an empty status and status label, while a failure reading pending forms or permissions for
  one directory skips that directory's waiting check and other statuses still derive, matching the
  Agents page rules.
- The Agents tab toolbar gains a `Discover` button in Title Case. It opens a native dialog titled
  `Discover Sessions` in the existing dialog style, with a Close button. Opening the dialog starts
  a fresh discovery request; the dialog shows a loading state, an empty state when no unknown
  sessions exist, and an error state with Retry when discovery fails.
- Each discovered row shows the opencode title (falling back to the session id when blank), the
  session id, the directory and the status label, with one `Attach` button in Title Case. The
  dialog allows one Attach request at a time: while one is pending, every row's Attach button is
  disabled.
- The Home for an attached Agent Chat is resolved from the opencode session directory: trim and
  clean the directory; if it exactly equals an active Home Option's absolute path, use that Home
  Option's name; otherwise if the directory is non-empty, use the directory's basename; otherwise
  leave Home empty.
- Attach selects one of three modes from the session's current state:
  - **Bind**: a live tmux window whose pane hosts the opencode process for the session id (matched
    by the existing process-to-tmux-window matching). The new Agent Chat records that window's tmux
    session, window id and window name; no tmux window is created.
  - **Chat-only**: no live tmux window hosts the session, and the session is active in opencode or
    an opencode process for the session exists outside tmux. The new Agent Chat records Home with
    empty tmux target columns; no tmux window is created. It behaves like a normal ticketless chat
    with no tmux target: listed until removed, not Running, removable through the existing Remove
    action, and the existing Agent Chat dialog Attach button remains available.
  - **Spawn**: no live tmux window hosts the session, no opencode process runs the session and the
    session is not active. Attach resolves tmux and opencode binaries and the most recently active
    tmux session like the existing Home launch, validates the session directory as an absolute
    existing directory, and creates one new tmux window named `<Home>-<short session id>` with the
    session directory as work directory, running the existing prompt-less command for the session
    id with no new opencode session. The new Agent Chat records Home and the new tmux target.
- In every mode the Agent Chat row carries the resolved Home. No ticket link, Agent Attachment,
  Agent Spawn record or ticket status is created or changed.
- Attach rejects a session that already has an Agent Chat row, including one created concurrently;
  the Agent Chat unique session id constraint is the final guard. No cross-request lock is added
  beyond the existing keyed Agent Chat row creation lock: duplicate checks happen before side
  effects, and if row persistence fails after spawning a window the created window is killed before
  the error returns.
- On success Attach notifies Agent Chat change subscribers. The frontend closes the Discover dialog
  and refreshes the Agents list; the existing list reconciliation marks a bound or spawned window
  chat Running. On Attach failure the frontend shows the error in the dialog's error area and
  reloads the discovery list, keeping the dialog open.
- Frontend dialog state and row display logic live in the existing pure embedded logic module and
  are exported for the frontend tests, following the Agent Chat list and attach-state helpers.
- New endpoints are registered through misoapi and its generated artifacts and API documentation are
  regenerated in the same change.

## Contracts

### Data

No table, column, index, migration, config key or existing Agent Chat entry JSON field changes.

| Record | Cardinality | Effect |
|---|---|---|
| Agent Chat | One row per opencode session id (unique); one opencode session has at most one Agent Chat | Attach creates exactly one new row when none exists, with `home` set to the resolved Home; tmux session, window id and window name set for Bind and Spawn and empty for Chat-only. Attach never updates an existing row; a duplicate is rejected. |
| Unknown Session list | Derived per request from opencode, never stored | Each listed item is one root opencode session with no Agent Chat and not in ticketbox's current known-session set. |
| Agent Attachment / Agent Spawn / ticket chat link | Existing cardinality unchanged | Attach creates none and modifies none. |

Uniqueness is enforced by the existing unique session id on Agent Chat. The opencode session list is
a read-only upstream: ticketbox never writes or deletes opencode sessions for discovery or attach.
Attach of a session that the opencode service reports as root and present is the only path that
creates an Agent Chat without an existing Home Option launch, Spawn or observe link.

### Interfaces

| Interface | Contract |
|---|---|
| `GET /ticket/agent-chats/unknown` response | `{ "sessions": [ { "sessionId": string, "title": string, "directory": string, "status": string, "statusLabel": string } ] }`; `sessions` is always an array and is empty when none exist; sorted by the opencode list order (most recently updated first); `title` is the trimmed opencode title falling back to `sessionId`; `directory` is the opencode session location directory; `status` is `waiting`, `working`, `idle` or `error`, or empty when best-effort status derivation is unavailable; `statusLabel` is the matching Agents page label (`Waiting`, `Working`, `Idle`, `Error`) or empty |
| `GET /ticket/agent-chats/unknown` failures | `AGENT_SERVICE_UNAVAILABLE` when the opencode service file is missing, invalid or the session list request fails; `SPAWN_FAILED` on a database read failure |
| `POST /ticket/agent-chats/unknown/attach` request | `{ "sessionId": string }` — blank rejected with `VALIDATION_FAILED` |
| `POST /ticket/agent-chats/unknown/attach` response | `{ "sessionId": string }` on success |
| `POST /ticket/agent-chats/unknown/attach` failures | `VALIDATION_FAILED` blank session id; `AGENT_CHAT_EXISTS` an Agent Chat already exists for the session; `AGENT_SERVICE_UNAVAILABLE` opencode service unavailable or session list request fails; `AGENT_SESSION_NOT_FOUND` session not present as a root session in the opencode list; `SPAWN_PATH_INVALID` session directory empty, not absolute or not an existing directory when a window must be spawned; `SPAWN_TMUX_UNAVAILABLE` / `SPAWN_OPENCODE_UNAVAILABLE` tool resolution or tmux execution fails; `SPAWN_NO_TMUX_SESSION` no tmux session exists when spawning; `SPAWN_FAILED` window creation, tmux window listing for bind detection, or persistence fails |
| Discover dialog | Toolbar button `Discover`; dialog title `Discover Sessions`; Close button; loading, empty, error-with-Retry states; each row shows title, session id, directory, status label and `Attach`; every row's Attach is disabled while an attach request is pending |
| Generated API documentation | Both endpoints added by regenerating the misoapi artifacts in the same change |

### Config

N/A — no configuration key changes.

## Invariants

- Discovery makes no writes: no Agent Chat row, no tmux window and no opencode session is created,
  modified or removed by listing Unknown Sessions.
- Attach creates at most one Agent Chat per opencode session id and never updates or replaces an
  existing Agent Chat.
- Attach never creates a new opencode session, never kills a tmux session or a foreign window, and
  never creates more than one tmux window; the only window it may kill is the window it created for
  rollback.
- Attach changes no ticket, ticket link, Agent Attachment or Agent Spawn record.
- Bind and Spawn produce a Home-attached Agent Chat that the existing Agents list reconciliation
  reports Running while its recorded tmux window is live; Chat-only produces a chat with empty tmux
  target that stays listed and removable.
- The existing Agent Chat entry JSON shape, Agents page columns, status labels, unread, sorting,
  paging, Home filtering and Agent Chat actions stay unchanged.
- Unknown Session filtering excludes subagents, any session with an Agent Chat row, and any session
  in ticketbox's current known-session set.

## States and failure

Discovery reads the opencode endpoint and session list first; an unavailable service fails the
whole request with `AGENT_SERVICE_UNAVAILABLE`, while active-session, form and permission reads
degrade to empty status on the returned rows. Attach is ordered: validate session id, reject an
existing Agent Chat, read the opencode endpoint and session list, reject a missing or non-root
session, resolve Home, snapshot tmux windows and processes and active state, choose Bind, Chat-only
or Spawn, create the window only in Spawn and validate its directory first, then create the Agent
Chat row. A process listing failure during mode selection is logged and tolerated, matching the
existing Attach behavior, so the session may take the Spawn path; a tmux window listing failure maps
to the tmux failure codes above. A persistence failure after spawning rolls back by killing the
created window. On failure the frontend keeps the dialog open, shows the error and reloads the
unknown list; on success it closes the dialog and refreshes the Agents list. A retry starts from the
current state.

## Boundaries

- **opencode**: read-only through the existing service endpoint file and HTTP API (session list,
  active sessions, question forms, permission requests); no session creation or deletion. A missing
  or unreachable service fails discovery and attach with `AGENT_SERVICE_UNAVAILABLE`; status details
  of otherwise listed sessions degrade to empty. Session metadata and status are fresh per request,
  not cached across requests.
- **tmux**: ticketbox reads windows and processes to find a hosting window, creates at most one new
  window in the most recently active tmux session when spawning, and never creates or kills a tmux
  session. If tmux is unavailable or has no session during Spawn, the existing spawn failure codes
  apply.
- **SQLite**: the Agent Chat row is the sole record of a session being visible in ticketbox; its
  unique session id is the final duplicate guard. The existing checker/Agents list reconciliation
  refreshes Running from the live tmux window target on the existing interval and on list requests.

## Testing Decisions

- Tests assert external behavior through public seams, not private helpers.
- **Spawn domain seam** (existing highest backend seam): the unknown-session listing and attach
  operations against a temporary SQLite database with the fake tmux launcher and fake opencode HTTP
  fixture, following the existing Agent Chat list, new-chat and attach tests. Cases cover filtering
  (subagent, existing Agent Chat, ticket-linked/remark session excluded; all directories included;
  newest order and empty title fallback); status derivation and degraded status; Attach Bind to an
  existing live window recording its target, Chat-only for active or externally running sessions,
  Spawn for idle sessions with directory, command, window name and target; Home resolution exact
  Home Option path and basename fallback; duplicate rejection; missing/non-root session; directory
  and tool failures; process-listing failure tolerance; and rollback of a created window on row
  persistence failure.
- **Web seam**: both HTTP endpoints through the test router verify request/response shapes and
  failure-code propagation, following the existing Agent Chat endpoint tests.
- **Frontend logic seam**: pure helpers exported by the embedded logic module tested in the existing
  frontend test script, covering unknown-session row display and fallback, status label mapping and
  Attach pending state, following the existing Agent Chat view and attach-state tests.
- **Frontend behavior**: verified against the embedded page in a browser per the lane's frontend
  verification rules.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] The Agents tab toolbar shows a `Discover` button that opens the `Discover Sessions` dialog.
- [x] The dialog lists Unknown Sessions from every directory, excluding subagents, sessions with an
      Agent Chat and sessions in ticketbox's current known-session set, each showing title (id
      fallback), session id, directory and status label, with loading, empty and error-with-Retry
      states.
- [x] `GET /ticket/agent-chats/unknown` returns the contract payload and failure codes above, with
      best-effort status derivation and the 100 most recently updated opencode session cap.
- [x] Each row has an `Attach` button, all disabled while one attach request is pending; `POST
      /ticket/agent-chats/unknown/attach` binds an existing tmux-hosted session, attaches chat-only
      when active or running outside tmux, and spawns one tmux window for an idle session, with the
      Home resolution, window naming and failure codes above.
- [x] Duplicate attach is rejected with `AGENT_CHAT_EXISTS`, a failed attach leaves no stray window
      or row, and a successful attach closes the dialog and refreshes the Agents list with the new
      Agent Chat visible.
- [x] A bound or spawned Agent Chat shows Running with its opencode status on the Agents page; a
      chat-only Agent Chat stays listed and removable without touching tmux.
- [x] Backend spawn/web tests, frontend logic tests and the embedded-page structural checks pass;
      the full check runs green.

## Out of Scope

- Pagination or fetching beyond opencode's 100-session list response.
- Discovering tmux windows that do not map to an opencode session, or sessions from other agents
  besides opencode.
- After attach, allowing chat-only sessions to adopt a tmux window automatically or changing the
  existing Not Running Attach flow.
- Changing opencode session creation, Spawn, New Chat, Close Tmux, Remove, ticket lifecycle, Agent
  Attachment or ticket chat links.
- Refreshing the Discover dialog automatically while it is open or adding multi-select batch attach.
- Schema, migration, configuration or Agent Chat entry payload changes.

## Further Notes

A GLOSSARY.md term is added: **Unknown Session**. No ADR is needed.
