# Spec: Attach a Not Running Agent Chat to a new tmux window

**Status:** done

## Problem Statement

An Agent Chat shown on the Agents page can be Not Running because its tmux window was closed while
the opencode session itself still exists. The user can open the chat and read its history, but
cannot bring the session back into tmux from ticketbox. The Agent Chat dialog footer only offers Add
Images and Close, so reviving the session means leaving ticketbox and starting opencode by hand.

## Solution

A Not Running Agent Chat shows an Attach button in the Agent Chat dialog footer. Clicking Attach
spawns a new tmux window in the most recently active tmux session for the chat's existing opencode
session, running `opencode --session <id>` in the Home Option's absolute path, with no initial
prompt. The window is named `<Home>-<short session id>` like a new ticketless chat. The dialog stays
open and refreshes in place; the chat becomes Running once the existing checker observes the new
window. Running chats do not show the button. Attach changes no ticket status or ticket link. For a
ticket-linked chat with an active Agent Spawn record, it re-points that record's tmux target to the
revived window so the existing checker reports the chat Running and Close Tmux and Show Agent use
the new window.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agents page user, I want a Not Running Agent Chat to show an Attach button in its dialog
   footer, so that I can revive the session from ticketbox.
2. As an Agents page user, I want a Running Agent Chat to hide the Attach button, so that the footer
   only offers actions that apply.
3. As an Agents page user, I want clicking Attach to spawn a new tmux window for the chat's existing
   opencode session without creating a new opencode session, so that my conversation history stays
   intact.
4. As an Agents page user, I want the new tmux window to use the same newest-tmux-session target and
   naming as a ticketless Agent Chat, so that the revived session behaves like the others.
5. As an Agents page user, I want a Home-attached chat to attach at its Home Option's absolute path,
   so that the agent starts in the intended repository.
6. As an Agents page user, I want a ticket-linked chat to resolve its Home from its first attached
   ticket when it has no chat Home of its own, so that ticket-linked Not Running chats are
   attachable too.
7. As an Agents page user, I want every Not Running chat on the Agents page to offer Attach
   regardless of whether it is linked to tickets or only to a Home, so that all stale sessions can
   be revived.
8. As an Agents page user, I want Attach to spawn only a tmux window, leave ticket status and
   ticket links untouched, and only re-point active Agent Spawn tmux targets to the revived window,
   so that spawned chats show Running with no ticket workflow side effects.
9. As an Agents page user, I want a successful Attach to keep the dialog open and refresh the chat
   entry and Agents list so the status changes from Not Running to Running, so that the result is
   visible immediately.
10. As an Agents page user, I want Attach to fire directly without a confirmation dialog, so that
    reviving a session is a single click.
11. As an Agents page user, I want an Attach failure such as a missing Home Option path, tmux
    unavailable or window creation failure to appear in the dialog error row, so that I see why
    nothing happened and can retry.
12. As an Agents page user, I want repeated clicks while an Attach is pending to be blocked, so that
    one chat cannot spawn duplicate windows.
13. As an Agents page user, I want a failed Attach to leave no stray tmux window or row update
    behind, so that retrying starts from the same state.
14. As an Agents page user, I want an Attach request for a chat that already has a live tmux window
    to be rejected without spawning another window, so that concurrent requests stay safe.
15. As an Agents page user, I want running, status pills, unread, sorting, paging, Home filtering,
    Close Tmux, Remove and ticket attachment behavior to stay unchanged, so that this change only
    adds the revive action.

## Implementation Decisions

- The Agent Chat dialog footer gains an Attach button placed with the existing footer actions. It is
  visible only when the chat is not running and is disabled while an attach request is pending. The
  button label is `Attach` in Title Case.
- Clicking Attach sends the attach request directly, with no confirmation dialog.
- The Agent Chat entry payload is unchanged. No new field is added; visibility comes from the
  existing `running` value.
- A new endpoint, `POST /ticket/agent-chats/tmux/attach`, takes `{sessionId}` and returns
  `{sessionId}`. It reuses the spawn domain's Home launch planning and tmux resolution, not the new
  chat session creation path.
- Attach resolves the Home as follows: use the Agent Chat's own Home when non-empty; otherwise use
  the Home of the first attached ticket in the entry's attached-ticket order. The Home is resolved
  to an active Home Option by its existing name lookup, and its absolute path is validated like a
  Home Option launch.
- Attach resolves binaries and the target tmux session like Spawn and New Chat: it requires tmux and
  opencode to be resolvable and picks the most recently active tmux session. It creates one new
  window named `<Home>-<short session id>` using the same short-id naming as a new ticketless chat,
  in the Home Option's absolute path, running the existing opencode session with the same
  prompt-less command and environment as a ticketless chat. The session id is reused unchanged.
- Attach does not call the opencode API to create, verify or delete a session. If the session no
  longer exists or opencode exits, the window closes and the existing checker reports the chat as
  Not Running.
- For a Home-attached chat (one with a non-empty Home), after creating the window the tmux session,
  window id and window name are written back onto the Agent Chat row so Home attachment tracking
  resumes. For a ticket-linked chat with no Home, the Agent Chat row is not modified. When that
  session has Agent Spawn records, Attach re-points those records to the new tmux session, window id
  and window name so the existing checker reports the chat and attached tickets Running and Close
  Tmux and Show Agent resolve the revived window; ticket statuses and ticket links are unchanged.
  When the session has no Agent Spawn records, the existing checker detects the new opencode process
  and tmux window.
- On success the server notifies Agent Chat change subscribers. The dialog refreshes the chat entry
  and the Agents list in place and remains open.
- Orchestration lives in the spawn domain: validate and load an existing Agent Chat entry without
  observing or creating a row, reject a chat with a live resolved tmux window, resolve Home and
  launch tools, create the window, then persist the Home chat target or re-point Agent Spawn
  targets. Live-window rejection covers recorded targets and a live opencode process for the session
  attached to a live tmux window, not only cached recorded targets. For a ticket-linked chat with no
  Home, the checker runs once synchronously after window creation and target persistence
  (best-effort) so the refreshed entry shows Running immediately. If persistence fails after window
  creation, the created window is killed before the error is returned. No cross-request lock is
  added, matching New Chat and Spawn; the frontend pending guard plus the live-window rejection cover
  duplicate requests.
- Frontend button state is exposed through the existing pure frontend logic module and its exports,
  following the Close Tmux state helpers.

## Contracts

### Data

No table, column, index, migration, config key or Agent Chat entry JSON field changes.

| Row | Cardinality | Attach effect |
|---|---|---|
| Agent Chat | One row per opencode session id (unique); one opencode session has at most one Agent Chat | For a Home-attached chat, rewrites `home`, `tmux_session`, `tmux_window_id`, `tmux_window_name` target columns on the existing row only (Home stays; tmux target is set). For a ticket-linked chat with empty Home, the row is unchanged. |
| Agent Spawn | Many rows per opencode session over time | For a ticket-linked chat with empty Home and Agent Spawn rows for the session, those rows have `tmux_session`, `tmux_window_id` and `tmux_window_name` re-pointed to the new window; Attach creates no spawn record. |
| Ticket Agent Attachment / link | At most one current Agent Attachment per ticket and one chat link per ticket; a ticket links to its latest chat | Agent Attachment follows its Agent Spawn record's tmux target; ticket status and chat link are unchanged by Attach. |

Uniqueness is enforced by the existing unique session id on Agent Chat; Attach reads and updates at
most one Agent Chat row by that unique key. Agent Spawn rows are matched by the session's spawn
records for that unique opencode session id.

### Interfaces

| Interface | Contract |
|---|---|
| `POST /ticket/agent-chats/tmux/attach` request | `{ "sessionId": string }` — blank rejected with `VALIDATION_FAILED` |
| Response | `{ "sessionId": string }` on success |
| Failure codes | `VALIDATION_FAILED` blank session id; `AGENT_CHAT_NOT_FOUND` unknown chat; `AGENT_ALREADY_RUNNING` chat already has a live resolved tmux window; `SPAWN_HOME_NOT_FOUND` no active Home Option matches the resolved Home; `SPAWN_PATH_MISSING` / `SPAWN_PATH_INVALID` Home Option has no usable absolute directory; `SPAWN_TMUX_UNAVAILABLE` / `SPAWN_OPENCODE_UNAVAILABLE` tool resolution or tmux execution failed; `SPAWN_NO_TMUX_SESSION` no tmux session exists; `SPAWN_FAILED` window creation, non-tool tmux window listing, or persistence failed |
| Agent Chat dialog footer | `Attach` button visible only when `running` is false; disabled while an attach request is pending; error text shown in the dialog's existing inline error row with Retry |
| Generated API documentation | Endpoint added by regenerating the misoapi artifacts in the same change |

### Config

N/A — no configuration key changes.

## Invariants

- Attach never creates a new opencode session, never kills a tmux session or any window other than a
  window it created for rollback, and never changes ticket status, ticket links, Agent Spawn
  identity or ticket rows. For a ticket-linked chat with Agent Spawn records, Attach changes only
  those records' tmux target to the revived window.
- A chat with a live resolved tmux window is never given a second window by Attach.
- A failed Attach leaves no new tmux window and no tmux-target change on the Agent Chat row or Agent
  Spawn rows.
- Running derivation, Not Running status, Close Tmux, Remove, unread, sorting, paging and Home
  filtering stay as shipped.
- The Agent Chat entry JSON shape stays unchanged.

## States and failure

An Agent Chat is either Running or Not Running as derived today. Attach is offered for every Not
Running chat and rejected when the chat already has a live resolved tmux window. On success the
window is created, the Home target is persisted when the chat has a Home or Agent Spawn targets are
re-pointed when the session has Agent Spawn records, and the checker marks the chat Running on its
synchronous check or next poll. On failure no partial state remains: validation, Home, tool,
session and window failures happen before any persistence, and a persistence failure rolls back the
created window. The dialog shows the failure in its inline error row; the button returns to enabled
so the user can retry. A retry after a failure starts from the same state. Process listing failures
during live-window rejection are logged and tolerated like the existing checker.

## Boundaries

- tmux: ticketbox creates one new window in the most recently active tmux session and never creates
  or kills a tmux session. If tmux is unavailable or has no session, existing spawn failures apply.
- opencode: Attach launches the opencode binary against the existing session id and makes no
  opencode HTTP call. Session metadata and status remain best-effort reads as before; an unavailable
  opencode service does not change Attach behavior beyond the existing binary resolution failure.
- SQLite: the Agent Chat row is the source of Home-attached tmux targets and Agent Spawn rows are
  the source of spawned ticket attachment tmux targets; the checker refreshes tracked session and
  tmux window state on its existing interval, so a revived chat may show Not Running until the
  synchronous check or next check completes.

## Testing Decisions

- Tests assert external behavior through public seams, not private helpers.
- Backend seam: the spawn domain's attach operation against the temporary SQLite database with the
  fake tmux launcher and fake opencode seam, following the existing new-chat, spawn and
  close-tmux tests. Cases cover a Home chat attaching into the newest tmux session with the expected
  window name, work directory, command and recorded target; a ticket-linked chat resolving the
  first attached ticket's Home, re-pointing its active Agent Spawn record to the new window,
  becoming Running after the synchronous check and rejecting an immediate second Attach while its
  live process and window exist, while ticket status and ticket link stay unchanged; rejection when
  a live window or live opencode process window already exists; unknown sessions and attachment-only
  sessions leaving no new Agent Chat row; missing Home Option/path and tool failures; process listing
  failure tolerated; window creation failure; and rollback of the created window when the Agent Chat
  or Agent Spawn target write fails.
- Web seam: the HTTP handler against the test router and spawn rig verifies the request/response
  shape and that failure codes propagate, following the existing agent chat endpoint tests.
- Frontend seam: the pure frontend logic exported by the embedded logic script, tested in the
  existing frontend test script, covering Attach visibility for Running versus Not Running chats and
  the disabled pending state, following the existing Agent Chat view and Close Tmux state tests.
- Frontend behavior is also verified against the embedded page in a browser per the lane's frontend
  verification rules.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] A Not Running Agent Chat shows an Attach button in the Agent Chat dialog footer; a Running
      chat does not.
- [x] Clicking Attach directly spawns one tmux window in the most recently active tmux session for
      the existing opencode session, named `<Home>-<short session id>`, at the resolved Home
      Option's absolute path, with no initial prompt.
- [x] Home resolution uses the chat's own Home when present, otherwise the first attached ticket's
      Home, and fails with the existing spawn Home errors when no usable Home Option path exists.
- [x] The Agent Chat entry JSON shape is unchanged and the attach endpoint contract and failure
      codes match this spec.
- [x] A successful Attach keeps the dialog open, refreshes the entry and Agents list, persists the
      Home chat tmux target or re-points Agent Spawn tmux targets, keeps ticket statuses and links
      unchanged, and shows the chat Running.
- [x] A failed Attach leaves no stray window and no tmux-target change on the Agent Chat row or
      Agent Spawn rows, shows its error in the dialog error row, and can be retried; a live-window
      chat is rejected without spawning.
- [x] Pending Attach disables the button and prevents duplicate requests.
- [x] Backend spawn/web tests and frontend logic tests pass.

## Out of Scope

- Changing running or session-status derivation, status pills, unread dots, sorting or paging.
- Adding Attach to the Agents row context menu, Agents page footer or ticket View dialog.
- Changing Close Tmux, Remove, Spawn, New Chat or ticket lifecycle behavior beyond Agent Spawn tmux
  targets following a revived window.
- Creating a new opencode session, checking whether the opencode session exists before launch, or
  recovering a tmux target after tmux itself is unavailable.
- Schema, migration, configuration or Agent Chat entry payload changes.

## Further Notes

No glossary term or ADR change is needed.
