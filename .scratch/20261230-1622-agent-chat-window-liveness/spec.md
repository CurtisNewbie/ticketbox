**Status:** done

# Spec: Agent Chat home-attached liveness checks the chat process

## Problem Statement

A Home-attached Agent Chat records the tmux session and window id Ticketbox attached it to, and
the checker derives Running only from whether that window id still exists in tmux. When the user
closes the chat's process or window themselves, the recorded tmux window can outlive it: the
window stays open with a shell or another opencode session in it, or the tmux server restarted and
reused the id. Ticketbox then still reports the chat Attached and Running and offers Focus
Terminal for a chat that no longer runs. Separately, closing the last tmux window stops the tmux
server, and the resulting `list-panes` error is treated as a failed listing that preserves the
old Running state.

## Solution

Home-attached Agent Chat liveness requires both: the recorded tmux window exists, and a live
opencode process running `--session <sessionId>` for that chat occupies a pane of that window.
Otherwise the chat's tmux target is cleared and the Agent Chat change notification fires, so the
chat reads Not Running and the footer offers Attach instead of Focus Terminal. When process
listing is unavailable or returns no process rows, liveness keeps the existing window-existence
verdict so a transient failure never detaches a live chat. tmux reporting no server or no
sessions is treated as an empty window list instead of a listing failure.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user, I want Ticketbox to stop reporting a Home-attached Agent Chat Running once its
   opencode process and pane are gone, even if the tmux window still exists with a shell or a
   different session, so that the Agents list and Agent Chat footer show the truth.
2. As a user, I want a Home-attached chat whose recorded window now hosts a different opencode
   session to detach, so that Focus Terminal never selects an unrelated session's window.
3. As a user, I want closing the last tmux window, which stops the tmux server, to detach
   Home-attached chats instead of leaving them Running forever.
4. As a user, I want a transient process-listing or tmux-listing failure to keep the current
   Running state rather than falsely detaching a live chat.
5. As a user, I want non-Home Agent Chats, ticket attachments, Agent Spawn rows, Show Agent,
   Attach, Close Tmux and Discover Sessions behaviour to stay unchanged.

## Implementation Decisions

- **Liveness rule.** For every Home-attached Agent Chat row (`home`, `tmux_session`,
  `tmux_window_id` all set), Running is true only when the recorded `session` + `window_id` pair is
  present in the tmux window listing and the chat's opencode process (`ProcessRunsOpencode` with
  the chat's session id, matched to a live window pane by the existing process/window matching
  helper) resolves to that recorded window. When the window listing carries pane details, a match
  to a different window counts as missing.
- **Fallback.** If the tmux window listing fails, the previous liveness verdict is preserved as
  today. If process listing fails or returns no rows, liveness falls back to window existence
  alone (today's behaviour), preserving the previous verdict on failure. When process rows exist
  and no matching opencode process occupies the recorded window, the target is cleared.
- **Missing process.** A chat whose recorded window exists but has no matching opencode process is
  detached through the existing clear-target path (`ClearHomeAgentChatTarget`), which keeps the
  Home snapshot, clears the tmux target fields and notifies Agent Chat changes. The checker's
  in-memory Home chat state marks it not running.
- **Shared reconciliation.** Both the periodic checker tick and `ReconcileHomeChats` (called by the
  Agents list, entry and summary handlers) apply the same liveness rule, reusing one tmux and
  process snapshot per call. No new cache, column, migration or configuration key is added.
- **tmux no server.** `ListWindows` treats tmux "no server running" / "no sessions" failures as a
  successful empty window list; all other errors and corrupted output keep their current
  classification and failure codes.
- **Scope.** Only Home-attached Agent Chat liveness and `ListWindows` empty-server handling change.
  Ticket-attached Agent Spawn liveness, remark and linked-cleared chats, Show Agent, Show Agent
  Chat, Attach, Close Tmux, Remove, the Agent Chat entry JSON shape and the frontend stay as
  shipped.

## Contracts

### Data

No table, column, index, migration or JSON field changes. The existing Home-attached target fields
on `agent_chat` are read; a chat found not running has `tmux_session`, `tmux_window_id` and
`tmux_window_name` cleared while `home` stays as the snapshot.

### Interfaces

| Interface | Contract |
|---|---|
| `Launcher.ListWindows` | Returns an empty non-nil window list and nil error when tmux reports no server or no sessions; other failures and parse errors unchanged |
| Home-attached Agent Chat running state | True only while the recorded `session` + `window_id` exists and that window's panes host an opencode process for the chat's session id; false otherwise; preserved on listing/process failure |
| Agent Chat change notification | Fires when a Home-attached chat is detached by the liveness check, same as existing close-tmux detach |
| Agent Chat entry / list / summary | Read the same reconciled Home-attached state; no payload shape change |

### Config

N/A — no configuration key changes.

## Invariants

- A Home-attached chat whose recorded window is missing, or whose recorded window no longer hosts
  its opencode process, is detached and reports Not Running with `homeAttached` false.
- A live Home-attached chat whose recorded window hosts its opencode process stays attached and
  Running.
- A tmux listing failure, a process listing failure, or an empty process listing never detaches a
  chat whose window is still listed.
- A different live opencode session in the recorded window never makes the chat Running.
- No change to non-Home chats, ticket attachments, Spawn rows, windows, tickets or frontend
  behaviour.

## States and failure

A Home-attached chat has a recorded tmux target and an in-memory Home running flag. Each checker
tick and each reconcile call lists tmux windows and processes; with both available, a chat is
running only when the recorded window is listed and the process match resolves to it. A missing
window or missing process clears the target and notifies. If tmux listing fails the previous
verdict is kept; if process listing fails or is empty, the window-existence verdict is used. The
entry and list projections then render Not Running and the local footer offers Attach.

## Boundaries

- tmux: read-only window listing; the only write is clearing the Agent Chat's recorded target
  through the existing helper. No window is killed, created or selected.
- opencode: no API calls; liveness reads local process rows only.
- SQLite: reads Agent Chat rows; writes only the tmux target clear on the Agent Chat row.
- Frontend: unchanged; it consumes the existing entry/list Running state and change events.

## Testing Decisions

- Tests assert observable liveness behaviour through the public domain seams, not private helpers.
- Spawn domain seam (temporary SQLite, fake tmux launcher, fake processes): a Home-attached chat
  with live window and matching opencode process in that window stays Running; with a live window
  but no matching process it detaches and notifies; with a different opencode session in the
  window it detaches; with the matching process in another window it detaches; with window listing
  failure it keeps Running; with process listing failure it keeps Running; with empty process rows
  it keeps the window-existence verdict; `ReconcileHomeChats` applies the same rule.
- Launcher seam (fake tmux executable): `ListWindows` returns empty non-nil/nil for no-server and
  no-sessions output; malformed output and other failures keep current errors.
- Existing spawn and web tests that seed Home-attached chats remain valid under the fallback when
  they provide no process rows; tests that provide process rows cover the new matches.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] A Home-attached Agent Chat is Running only while its recorded tmux window exists and that
      window's panes host an opencode process for the chat's session id.
- [x] A Home-attached chat whose window exists without its opencode process (shell only or another
      opencode session) is detached, notified and reported Not Running / not Home-attached.
- [x] A matching opencode process in a different window does not keep the recorded target Running.
- [x] tmux window listing failure, process listing failure or empty process rows preserve the
      current Running verdict (no false detach).
- [x] tmux "no server running" / "no sessions" is treated as an empty window list, so closing the
      last tmux window detaches Home-attached chats.
- [x] Both the periodic checker and `ReconcileHomeChats` apply the same liveness rule.
- [x] Non-Home chats, Agent Spawn liveness, Show Agent, Show Agent Chat, Attach, Close Tmux,
      Remove, entry JSON shape and frontend stay unchanged.
- [x] Spawn and launcher tests cover the cases above and the full check suite passes.

## Out of Scope

- Changing ticket-attached Agent Spawn liveness, remark or linked-cleared chat liveness.
- Changing the Agent Chat frontend, entry JSON shape or API surface.
- Schema, migration or configuration changes.
- Killing or creating tmux windows from liveness checks.

## Further Notes

No glossary term or ADR change is needed.
