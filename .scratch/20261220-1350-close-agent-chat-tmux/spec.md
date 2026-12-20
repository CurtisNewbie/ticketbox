**Status:** done

## Problem Statement

The user can read and message an attached opencode agent from its Agent Chat, but cannot stop the
agent from ticketbox. When an agent is done or stuck, the user has to leave ticketbox and find its
tmux window to close it. Spawn places each agent in a window inside an existing tmux session, so
there is no separate tmux session per agent.

## Solution

The Agent Chat dialog header gains a `Close Tmux` button for running Agent Chats. It asks for
confirmation naming the Agent Chat session, then kills only the agent's tmux window — never the
whole tmux session or other windows. The button is disabled when the agent is running but its tmux
window cannot be resolved (for example, only the opencode process and TTY are known). Closing keeps
the Agent Chat row and its ticket attachments when tickets are attached; when no tickets are
attached it removes the Agent Chat row. After a successful close the dialog closes and the Agents
list refreshes.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a `Close Tmux` button in the Agent Chat dialog header when the agent is running, so that I can stop the agent without leaving ticketbox.
2. As a ticketbox user, I want the button hidden when the agent is not running, so that I do not try to close an already-stopped agent.
3. As a ticketbox user, I want the button visible but disabled when the agent is running without a resolvable tmux window, so that I know tmux close is unavailable instead of seeing a misleading action.
4. As a ticketbox user, I want a confirmation dialog titled `Close Tmux Window` that names the Agent Chat session, so that I can cancel an accidental close.
5. As a ticketbox user, I want the confirmation to be destructive-styled with a `Close Tmux` action, so that stopping an agent is deliberate.
6. As a ticketbox user, I want closing to kill only the agent's tmux window, so that my other tmux windows and the tmux session stay open.
7. As a ticketbox user, I want closing to work for Agent Chats attached through Spawn and for Agent Chats attached through followed remarks when a tmux window is known, so that both attachment paths are covered.
8. As a ticketbox user, I want the Agent Chat dialog to close after a successful close, so that I return to the Agents list or ticket View without a stale dialog.
9. As a ticketbox user, I want the Agents list and ticket rows to refresh to Not Running after closing, so that the UI does not keep showing a running agent.
10. As a ticketbox user, I want the Agent Chat row kept when tickets remain attached, so that I retain the conversation after stopping its agent.
11. As a ticketbox user, I want a detached Agent Chat row removed when its agent is closed, so that closed unused chats do not stay in the Agents list.
12. As a ticketbox user, I want a failed close to keep the dialog open and show the error, so that I can retry or cancel.
13. As a ticketbox user, I want the close action protected by the existing local/remote access rules, so that remote and local access behave consistently with the rest of ticketbox.
14. As a ticketbox user, I want closing an already-stopped or vanished window to report that the agent is not running instead of silently succeeding, so that the state remains truthful.
15. As a ticketbox user, I want the Agent Chat button pending state while the close request runs, so that I do not submit duplicate close requests.
16. As a ticketbox user, I want opening an Agent Chat from the ticket View to know its running and closable state, so that the header controls work even before visiting the Agents tab.
17. As a ticketbox user, I want existing Agent Chat messages, forms, unread, Remove and Spawn behaviour to keep working, so that this feature layers on without regressions.

## Implementation Decisions

- The action closes the agent's tmux **window**, not its tmux session. A session may hold other windows; closing must never call kill-session.
- The button lives in the Agent Chat dialog header and is labelled `Close Tmux`. The existing `Close` footer button still dismisses the dialog.
- Visibility: the button is shown when the opened Agent Chat entry is running and hidden otherwise. Disabled state: the button is disabled while a close request is pending or when the Agent Chat entry reports no closable tmux window.
- Confirmation uses the existing confirmation dialog: title `Close Tmux Window`, message `Close the tmux window for Agent Chat "<sessionId>"? The agent stops.`, destructive confirmation action `Close Tmux`.
- On success: always close the Agent Chat dialog and refresh the Agents list. Server change events refresh ticket rows and the open ticket View attachment as with other agent state changes.
- On failure: keep the dialog open, re-enable the button and show the error in the Agent Chat error row.
- Target resolution: a session's tmux window targets come from stored Agent Spawn records for the session and from the checker's remark state for the session. Only live tmux windows whose session and window id match a resolved target are killed; duplicate targets are deduplicated. When no live target exists the request fails as not running and kills nothing.
- After killing the windows, the checker's cached running state for the session is updated to stopped before the response returns, and change notifications are emitted for attached tickets and the Agent Chat.
- If the Agent Chat has attached non-deleted tickets, the row and its unread flag remain. If it has no attached tickets after the close, the Agent Chat row is removed just like Remove Agent Chat.
- The API layer stays thin: it validates the request and delegates the operation to the spawn domain; the spawn domain resolves targets, invokes tmux, updates checker state and coordinates Agent Chat removal. No new cache, lock or schema change is introduced.
- Opening an Agent Chat ensures the Agent Chat list data driving the dialog header status and Close Tmux state is refreshed, so the control works when the chat opens from the ticket View before the Agents tab was ever visited.

## Contracts

### Data

No new tables, columns or configuration keys. Existing Agent Chat rows, Agent Attachment/Spawn rows
and checker state are read as they are.

Agent Chat list entry adds one field:

| Field | Type | Nullability | Default | Meaning |
|---|---|---|---|---|
| `sessionId` | string | required | — | unique opencode session id (existing) |
| `running` | boolean | required | `false` | cached live running state (existing) |
| `canCloseTmux` | boolean | required | `false` | true only when `running` is true and a tmux window target is known for the session |

Cardinality: `agent_chat.session_id` is unique, so there is at most one Agent Chat row per opencode
session id. A session may have any number of attached non-deleted tickets and one or more stored
Agent Spawn records from shared Spawn; tmux targets are deduplicated by tmux session and window id.

### Interfaces

**List Agent Chats** — existing `GET /ticket/agent-chats` entries gain `canCloseTmux` as above.
Failure codes unchanged.

**Close Agent Chat tmux window** — new `POST /ticket/agent-chats/tmux/close`

Request:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | required non-blank Agent Chat session id |

Success response `data`:

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | trimmed session id whose tmux window(s) were closed |

Failure codes:

| Code | When |
|---|---|
| `VALIDATION_FAILED` | missing/blank `sessionId` |
| `AGENT_CHAT_NOT_FOUND` | no Agent Chat row and no current attachment for the session |
| `AGENT_NOT_RUNNING` | Agent Chat exists but no live tmux window target resolves for it (including tty-only agent processes) |
| `AGENT_CLOSE_FAILED` | tmux cannot be resolved, listed or the kill-window call fails, or post-close persistence fails |

The endpoint uses the existing miso JSON envelope and local/remote access gate. Generated API
documentation and registration must be refreshed with the handler change.

### Config

No new configuration keys.

## Invariants

- Closing an Agent Chat never kills the tmux session or any tmux window other than the resolved agent window(s).
- A failed or rejected close leaves the Agent Chat row, attachments and ticket status unchanged.
- Killing is attempted only for live resolved window targets; a stale stored window id that is no longer live is not killed.
- A successful close leaves attached tickets and their Agent Attachments in place; only a chat with no attached tickets is removed.
- The Agent Chat dialog closes only after a successful close response.

## States and Failure

- Agent Chat lifecycle and unread rules are unchanged. Close is an action on an existing chat, not a new status.
- A close request runs once: pending state disables the button and duplicate clicks do nothing.
- If tmux fails, the response is an error, the dialog stays open and the Agents list keeps its previous state until a later refresh confirms the truth.
- If the tmux window is already gone, the close request returns not running and does not modify the chat row; the next list/checker refresh shows Not Running.
- Post-close removal of a detached chat is subject to the same safety rule as Remove Agent Chat: never remove a chat with attached tickets.
- No automatic retry of tmux kill; the user retries explicitly after seeing the error.

## Boundaries

- tmux: ticketbox invokes tmux through the existing Launcher abstraction (resolve binary, list
  windows, kill-window). tmux owns window lifecycle; ticketbox owns Agent Chat and attachment rows.
  If tmux is unavailable or the target is gone, closing fails without side effects on ticketbox rows.
- opencode: ticketbox does not call opencode HTTP to close the agent; killing the tmux window ends
  the process. A closed agent becomes Not Running on the next checker pass and its session status
  is unavailable.
- Ticketbox event stream: successful close emits existing `agent-attachments-changed` and
  `agent-chats-changed` signals so other open views refresh; no new event type.
- Ordering: resolve live targets → kill each window → update checker cached running state →
  remove detached Agent Chat row if applicable → emit change notifications → return response.

## Testing Decisions

- Good tests assert observable behaviour at seams: HTTP payloads/error codes, tmux launcher calls,
  persisted Agent Chat rows, checker-visible running state and pure frontend view logic. They do not
  assert private helper shapes.
- Seam 1 — spawn domain close operation against temporary SQLite, fake tmux launcher and checker:
  covers killing only the resolved agent window(s), not killing other windows, tty-only/no-window
  rejection, detached row removal versus attached row retention, checker state update and failure
  codes. Prior art: existing spawn agent attachment and Agent Chat lazy tests.
- Seam 2 — web handler seam through the miso gin router with temporary SQLite and fake tmux/checker:
  covers request validation, success envelope, error envelopes and endpoint registration. Prior
  art: existing web Agent Chat tests.
- Seam 3 — pure frontend logic in the frontend test suite: covers Close Tmux visibility/disabled
  state from entry fields, confirm wording, API URL/payload and source wiring for header button,
  pending guard, success close/refresh and error display. Prior art: existing Agent Chat frontend
  logic tests.
- Full repository check suite must pass.

## Required Skills

None — `AGENTS.md` already requires `miso`; implementation also loads `tdd`.

## Acceptance Criteria

- [x] `GET /ticket/agent-chats` entries include `canCloseTmux`, true only for running chats with a known tmux window target.
- [x] `POST /ticket/agent-chats/tmux/close` validates `sessionId`, maps missing/not-running/tmux failures to the specified codes, and returns `{sessionId}` on success.
- [x] Closing resolves live tmux windows from Spawn records and checker remark state, kills only those windows via kill-window, never kills the tmux session or other windows, and rejects tty-only/vanished targets.
- [x] After a successful close, cached running state is updated and change notifications fire; attached chats stay with attachments and unread intact; detached chats are removed.
- [x] Agent Chat dialog header shows `Close Tmux` only for running chats, disables it when not closable, confirms with `Close Tmux Window` naming the session, shows pending state, closes the dialog and refreshes the Agents list on success, and shows the error while keeping the dialog open on failure.
- [x] Opening an Agent Chat refreshes list state so the header status and Close Tmux control work from ticket View before the Agents tab is opened.
- [x] Generated API registration and documentation are updated; `./scripts/check.sh` passes.

## Out of Scope

- Killing the tmux session or closing the user's terminal.
- Stopping a detached Agent Chat that no longer appears running.
- Changing Agent Attachment clearing rules or ticket status on close.
- Closing agents from Agents tab rows or the ticket View attachment block.

## Further Notes

- The user chose `Close Tmux` as the button label, session-only confirmation wording, and always
  closing the Agent Chat dialog after success.
- Ticketbox Spawn creates agent tmux windows in an existing tmux session, so "close tmux session"
  was clarified to mean the agent's tmux window.
