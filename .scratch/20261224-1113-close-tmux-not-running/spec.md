# Spec: Close Tmux menu for not-running Agent Chats

**Status:** done

## Problem Statement

An Agent Chat whose opencode session is still linked to a non-deleted Ticket can show Not Running
while its tmux window is still alive — for example when the session is Idle, or when its tracked
tmux window is still present but the session no longer counts as running. The Agents tab row then
shows no dropdown menu at all, because Close Tmux is hidden for every not-running row and Remove is
hidden while tickets are attached. The user can see the session and its attached Tickets but cannot
close the still-open tmux window from ticketbox.

## Solution

A not-running Agent Chat row that is attached to at least one non-deleted Ticket shows the row
dropdown menu when its tmux window is live, exposing an enabled Close Tmux action. The backend
reports Close Tmux as available for any chat with a resolvable live tmux window regardless of
running state, and the close endpoint accepts the close when at least one matching tmux window is
live. Running rows keep their existing behavior: Close Tmux stays visible and is disabled when no
closable tmux window can be resolved. Detached rows keep their Remove-only menu, and the Agent Chat
dialog is unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agents tab user, I want a not-running Agent Chat row that is attached to Tickets and still
   has a live tmux window to show the row dropdown menu, so that I can act on the row.
2. As an Agents tab user, I want Close Tmux enabled in that menu, so that I can close the lingering
   tmux window without leaving ticketbox.
3. As an Agents tab user, I want a not-running attached row whose tmux window is gone or
   unresolvable to show no dropdown menu, so that the menu never offers an action that cannot run.
4. As an Agents tab user, I want an Idle linked Agent Chat with a live tmux window to be closable,
   so that an idle session does not keep a tmux window open forever.
5. As an Agents tab user, I want any Not Running session whose tmux window resolves live to be
   closable, so that a lingering tmux window can be closed from its row.
6. As an Agents tab user, I want a running attached row to keep Close Tmux visible and disabled
   when no closable tmux window can be resolved, so that existing running-row behavior is
   unchanged.
7. As an Agents tab user, I want a detached not-running row to keep only its Remove action, so that
   this change does not add Close Tmux where no Tickets are attached.
8. As an Agents tab user, I want Close Tmux to keep asking for confirmation naming the displayed
   session name, so that an accidental close is preventable.
9. As an Agents tab user, I want a successful Close Tmux on a not-running row to keep its row while
   non-deleted Tickets remain attached and refresh the Agents list, so that the conversation stays
   linked to those Tickets.
10. As an Agents tab user, I want a failed Close Tmux (for example because the tmux window
    disappeared before the request) to show the existing error on the Agents tab and re-enable the
    action, so that I can retry or see why it failed.
11. As an Agents tab user, I want Closing to kill only the resolved tmux window and never the whole
    tmux session or other windows, so that other agents stay untouched.
12. As an Agents tab user, I want the Agent Chat list JSON shape to stay the same, so that existing
    consumers keep working without a payload migration.
13. As an Agents tab user, I want running, status pill, unread, sorting, paging, Home filtering and
    ticket attachment behavior to stay unchanged, so that this change only alters when Close Tmux
    is offered for not-running rows.
14. As an Agents tab user, I want a not-running row with a live tmux window but no attached Tickets
    to keep its Remove-only menu, so that detached chats remain unchanged.

## Implementation Decisions

- The Agent Chat list entry keeps its existing `canCloseTmux` field. Its meaning becomes: an
  attached session has at least one live resolved tmux window target, independent of whether the
  chat is running. Detached entries keep `canCloseTmux` false. It is true for running chats as
  before and also for not-running chats whose tracked session state, attached spawn records or
  remark state resolve a live tmux window target.
- Running derivation stays as shipped: Idle, unknown, dead-process and opencode-unavailable
  sessions still show Not Running with an empty pill; Working, Waiting and Error keep their existing
  running and pill behavior.
- The close endpoint no longer gates a linked cleared-attachment session on its derived running
  status. It gathers tmux targets from the session's spawn records and tracked session state, keeps
  only targets that match a live tmux window from the tmux window list, and rejects with the
  existing not-running failure when no live target remains.
- The row menu visibility rules become:
  - attached and running: Close Tmux visible, enabled only when `canCloseTmux` is true and no close
    is pending. This keeps the existing disabled-while-unclosable behavior.
  - attached and not running: menu appears with Close Tmux enabled only when `canCloseTmux` is true;
    when it is false, the menu does not appear.
  - detached: Remove-only menu as before, regardless of tmux window presence.
- The frontend view keeps exposing the server's `canCloseTmux` value without additionally requiring
  `running`; the menu state combines running, attached count and `canCloseTmux` to decide
  visibility and disabled state.
- Confirmation text, the close request payload, error surfacing, pending guards and the post-close
  refresh stay as shipped.
- No schema, migration, config key or JSON field is added or renamed.

## Contracts

### Data

No table, column, index or migration changes. The Agent Chat list entry JSON shape is unchanged;
`canCloseTmux` keeps its boolean type and gains the broadened meaning above.

Uniqueness and cardinality stay as stored: one Agent Chat per opencode session, at most one current
Agent Attachment per Ticket, and a session may have many spawn records over time. Close target
collection deduplicates tmux targets by tmux session and window id, so one close kills each
resolved window once even when several spawn or tracked records name it.

### Interfaces

| Interface | Change |
|---|---|
| Agent Chat list read | Each attached entry's `canCloseTmux` is true when at least one live tmux window target resolves for the session, regardless of running state. Detached entries keep `canCloseTmux` false. Failure behavior on opencode metadata fetch is unchanged. |
| Close Agent Chat tmux | Accepts the session when at least one resolved tmux target from spawn records or tracked session state matches a live tmux window, including linked cleared-attachment sessions that are not running. Failure codes and messages stay as shipped. |
| Row dropdown menu | Attached not-running rows show Close Tmux when the entry reports `canCloseTmux`; attached running rows keep visible-possibly-disabled; detached rows keep Remove. |

### Config

N/A — no configuration key changes.

## Invariants

- Close Tmux never kills a whole tmux session or any window other than the resolved targets.
- A not-running attached row with no live resolvable tmux window never offers Close Tmux.
- A running attached row keeps Close Tmux visible and disabled when no tmux window can be closed.
- Running derivation, status pills, `Agent Attachment` clearing and Ticket linking rules are
  unchanged.
- Closing a chat linked to non-deleted Tickets keeps the Agent Chat row; closing a detached chat
  removes it.
- No API payload field, schema or config key is renamed or added.

## States and failure

A chat may be Running or Not Running independently of whether it has a live tmux window. Closability
is the presence of a live resolved tmux window. When close is requested and no live target remains,
the existing not-running failure is returned and nothing is killed. When killing or state update
fails, the existing close-failed failure is returned and the Agents tab shows the error. Pending
close disables the action until the request settles.

## Boundaries

- tmux: the launcher lists live windows and kills resolved windows; ticketbox is the only writer of
  killed windows and never touches the tmux session itself. If tmux is unavailable or listing fails,
  existing close failure behavior applies.
- opencode: session metadata and status are read best-effort as before; a missing or unavailable
  opencode service does not fail listing and does not affect tmux target resolution for close.
- The checker refreshes tracked session and tmux window state on its existing interval; UI values
  may lag behind tmux by one refresh and the close endpoint re-validates live windows at request
  time.

## Testing Decisions

- Tests assert external behavior through public seams, not private helpers.
- Backend seam: Agent Chat listing and Close Agent Chat tmux against the temporary SQLite database
  with the fake tmux launcher and fake opencode service, following the existing linked
  cleared-attachment tests. Cases cover a not-running linked chat with a live resolved tmux window
  reporting `canCloseTmux`, closing it while keeping the row, a not-running chat with no live window
  reporting false and rejecting close, and running/tty-only behavior staying unchanged.
- Frontend seam: the pure frontend logic exported by the embedded logic script, tested in the
  existing frontend test script. Cases cover `canCloseTmux` exposure without a running requirement,
  menu visibility/enabled state for running, not-running attached with and without closable tmux,
  and detached rows.
- Prior art: linked cleared-attachment and closed-chat close tests in the spawn package; Agent Chat
  view, close-state and row-menu tests in the frontend test script.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] A not-running attached Agent Chat with a live resolved tmux window shows the row menu with an
      enabled Close Tmux action.
- [x] A not-running attached Agent Chat with no live resolved tmux window shows no row menu.
- [x] The close endpoint closes a not-running linked Agent Chat when a live resolved tmux window
      exists and rejects when none remains.
- [x] Running attached rows keep Close Tmux visible, disabled when unclosable.
- [x] Detached rows keep their Remove-only menu.
- [x] Closing kills only resolved live tmux windows and keeps rows with attached non-deleted
      Tickets.
- [x] Backend spawn tests and frontend logic tests pass.

## Out of Scope

- Changing running or session-status derivation, pills, unread dots, sorting or paging.
- Adding a Close Tmux control to the Agent Chat dialog or a new always-visible row action column.
- Changing Remove behavior or adding Close Tmux for detached chats, or changing detached entry
  `canCloseTmux` values.
- Resolving a tmux window after an opencode process exited and no tracked tmux target remains.
- Changing the tmux session, spawn, Ticket status or Agent Attachment lifecycle.
- Schema, migration, config or API payload shape changes.
