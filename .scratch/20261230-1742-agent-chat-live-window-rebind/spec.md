**Status:** done

# Spec: Rebind and focus an Agent Chat's live tmux window

## Problem Statement

An Agent Chat can have its opencode process running in a live tmux window that is not recorded on
the chat row: the recorded target can be missing, cleared, or point at a window that now hosts the
wrong process. Focus (Show Agent Chat) resolves only recorded targets, and Attach refuses with
`AGENT_ALREADY_RUNNING` when a recorded target is live or a live `opencode --session <sessionId>`
process occupies a live tmux window without opening that window. The chat then reads Not Running
with an Attach action that errors instead of opening the window where the session is already live.

## Solution

Home-attached Agent Chat liveness rebinds the chat target to the live tmux window hosting its
opencode process when the recorded target is missing or stale, instead of detaching a live
session. Attach detects an existing live window for the chat — first the live window hosting the
chat's opencode process, otherwise a live recorded tmux target — binds the target when the process
window is not recorded, and focuses/opens that window through the existing Show Agent Chat path.
Attach creates a new tmux window only when no live window exists, and no longer returns
`AGENT_ALREADY_RUNNING`.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user, I want a Home-attached Agent Chat whose opencode process runs in another live tmux
   window to show Running and focus that window, so that Ticketbox does not hide a live session
   behind a stale or cleared target.
2. As a user, I want clicking Attach on a chat whose opencode process is already live in a tmux
   window to bind the chat target to that window and open/focus it, not show an error or spawn a
   duplicate window.
3. As a user, I want clicking Attach on a chat whose recorded tmux target is still live to open and
   focus that window instead of failing with `AGENT_ALREADY_RUNNING`.
4. As a user, I want a chat with no live tmux window to keep the existing revive behaviour: create
   a new tmux window, record the target and notify Agent Chat changes.
5. As a user, I want focus failures (tmux or terminal launch) to surface the existing
   `AGENT_SHOW_FAILED` error and leave the bound target intact so Retry focuses again instead of
   creating a duplicate window.
6. As a user, I want Close Tmux, Remove, Show Agent Chat, ticket Show Agent, Discover Sessions
   Attach, entry JSON shape and frontend behaviour to stay unchanged.

## Implementation Decisions

- **Home liveness rebind.** In the shared Home-attached liveness reconciliation (`Checker.Check`
  and `Checker.ReconcileHomeChats`), with tmux listing and non-empty process rows and pane details
  present: if the chat's opencode process resolves to a live tmux window, the chat is Running; when
  that window differs from the recorded `tmux_session` + `tmux_window_id`, update the chat target
  to the resolved window's session, window id and name through `SetHomeAgentChatTarget` with the
  chat's Home snapshot, keeping its change notification. A matching process in the recorded window
  writes nothing. With no matching live opencode process, existing detach rules stay: clear the
  target through `ClearHomeAgentChatTarget` and notify. Existing fallbacks stay: tmux listing
  failure preserves the previous verdict; process listing failure, empty process rows or a
  pane-less listing use window existence; dead windows are not matched.
- **Attach existing window resolution.** `AttachAgentChatTmux` takes the terminal launcher (the web
  handler passes the existing `spawnTerminal`). After loading the chat entry and spawn rows and
  listing live tmux windows for the chat's targets:
  1. If `opencode --session <sessionId>` is running and its process resolves to a live tmux window,
     select that window. Bind the chat to it: Home-attached chat rows use `SetHomeAgentChatTarget`
     with the row's Home; otherwise Agent Spawn rows for the session use
     `SetAgentSpawnTmuxTarget` when present. Refresh the checker when present and focus/open the
     window.
  2. Otherwise, if a recorded target is live, focus/open that target without rewriting it.
  3. Otherwise keep the existing revive flow: resolve the Home, create a new tmux window, record
     the target and notify.
  Focusing reuses `showTmuxTarget`: select the window for attached clients and activate their
  terminal apps, or open macOS Terminal attached when no client is connected. Process listing
  failure falls through to the recorded live target (or the new-window revive when none is live).
- **Attach errors.** `AGENT_ALREADY_RUNNING` is no longer returned by Attach; remove the unused
  error constant and helper when nothing else references them. Focus failures propagate the
  existing `AGENT_SHOW_FAILED` code; a nil terminal when focusing an existing live window returns
  `AGENT_SHOW_FAILED`. Listing failures keep their current mapping. Because the bound target stays
  recorded, Retry focuses the same window again.
- **Scope.** Only Home-attached liveness rebind, Agent Chat Attach existing-window detection/bind/
  focus, and their tests change. The HTTP attach request/response shape (`{ "sessionId": string }`)
  stays the same. No frontend, schema, migration, configuration or other endpoint changes; the
  shipped liveness and terminal-button specs stay untouched.

## Contracts

### Data

No table, column, index, migration or JSON field changes. A Home-attached chat rebind or Attach
bind updates the existing `agent_chat` tmux target fields (`tmux_session`, `tmux_window_id`,
`tmux_window_name`) while keeping `home`; ticket-linked chats bind through existing `agent_spawn`
tmux target fields.

### Interfaces

| Interface | Contract |
|---|---|
| `Checker.Check` / `Checker.ReconcileHomeChats` | Home-attached chat with a matching live opencode process in a live window is Running; a different resolved window updates the chat target and notifies; no matching process follows the existing clear-target detach |
| `POST /ticket/agent-chats/tmux/attach` | Same request/response JSON shape; when a live window exists (process-resolved preferred, else recorded live target), bind if needed and focus/open it; otherwise create a new window as before; no `AGENT_ALREADY_RUNNING` |
| Attach focus failures | Existing `AGENT_SHOW_FAILED` (tmux/terminal failure, nil terminal); listing failures keep current codes; target bound before a focus failure remains recorded |
| `ShowAgentChat` / `POST /ticket/agent-chats/show` | Unchanged; focuses recorded live targets |

### Config

N/A — no configuration key changes.

## Invariants

- A Home-attached live chat whose opencode process runs in a live window never loses its target;
  its recorded target matches that window after reconciliation.
- A Home-attached chat with a live recorded window and no matching opencode process still detaches.
- Attach never creates a duplicate tmux window while a recorded target is live or the chat's
  opencode process occupies a live window.
- Attach focus never kills or creates a window; it only selects/switches clients or opens Terminal
  attached to the existing window.
- A missing process window or matching process failure never causes a false detach.
- No change to non-Home spawn liveness, ticket view Show Agent, Discover Sessions Attach, Close
  Tmux, Remove, entry JSON, frontend or schema.

## States and failure

Reconciliation lists tmux windows and processes; when both lists and pane details are available a
Home-attached chat is Running only while its opencode process resolves to a live window, updating
the chat target when that window moved, and detaching when no matching process exists. If tmux
listing fails, the previous verdict stays; process listing failure, empty rows or missing pane
details fall back to window existence. Attach resolves a live opencode process window first,
binds and focuses it; with no process window it focuses a live recorded target; with no live
window it creates a new tmux window. Focus errors return `AGENT_SHOW_FAILED` and the bound target
stays for Retry.

## Boundaries

- tmux: read-only listings plus existing select/switch commands for focus; Attach creates a new
  window only when no live window exists. No window is killed by this change.
- opencode: no API calls; liveness and Attach read local process rows only.
- SQLite: existing Agent Chat and Agent Spawn rows; writes only target fields and existing
  stopped-state updates.
- Terminal: existing `showTmuxTarget` launcher behaviour only.
- Frontend: unchanged; consumes existing attach success/error and refreshed entry/list Running
  state.

## Testing Decisions

- Tests assert observable behaviour through the public domain seams, not private helpers.
- Spawn domain seam (temporary SQLite, fake tmux launcher, fake terminal launcher, fake processes):
  Home liveness rebinds a stale recorded target to the live process window (via both `Checker.Check`
  and `ReconcileHomeChats`) with notification and Home snapshot kept; missing process still detaches;
  Attach with a live opencode process window binds target and focuses/opens it without creating a
  window; Attach with a live recorded target focuses it; Attach with no live window still creates a
  new window; focus failure returns `AGENT_SHOW_FAILED` and keeps target; ticket-linked spawn chat
  binds spawn target; process listing failure falls back to live recorded target or new window.
- Web seam (HTTP router over temporary SQLite with fake launcher/terminal): attach on live recorded
  window and live process window succeeds and focuses instead of `AGENT_ALREADY_RUNNING`; attach
  without live window keeps existing spawn behaviour; response shape unchanged.
- Existing spawn and web tests are updated only where the old `AGENT_ALREADY_RUNNING` rejection or
  detach-on-different-window verdict is replaced by the new bind/focus behaviour.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] Home-attached Agent Chat liveness rebinds the chat target to the live tmux window hosting its
      opencode process when the recorded target is missing or stale, in both the periodic checker
      and `ReconcileHomeChats`, keeping the Home snapshot and notifying Agent Chat changes.
- [x] Home-attached liveness still detaches when no matching live opencode process exists, and
      preserves the existing failure/empty-process/pane-less fallbacks.
- [x] Attach with a live opencode process window binds the chat or spawn target to that window and
      focuses/opens it, creating no new tmux window and returning no `AGENT_ALREADY_RUNNING`.
- [x] Attach with a live recorded target focuses/opens that window, creating no new tmux window.
- [x] Attach with no live tmux window keeps the existing new-window revive flow and notification.
- [x] Focus failures return `AGENT_SHOW_FAILED`, keep the bound target and let Retry focus again.
- [x] `ShowAgentChat`, Close Tmux, Remove, ticket Show Agent, Discover Sessions Attach, entry JSON
      shape, frontend and schema stay unchanged.
- [x] Spawn and web tests cover the cases above and the full check suite passes.

## Out of Scope

- Opening/focusing a terminal automatically from the periodic checker.
- Changing `POST /ticket/agent-chats/show`, entry JSON, frontend logic or API docs shape.
- Changing Discover Sessions Attach or ticket View Show Agent.
- Schema, migration or configuration changes.
- Killing tmux windows from liveness or Attach checks.

## Further Notes

No glossary term or ADR change is needed.
