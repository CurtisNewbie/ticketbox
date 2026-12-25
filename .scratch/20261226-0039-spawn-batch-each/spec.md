**Status:** done

## Problem Statement

A ticketbox user can only spawn an agent on selected **Ready** **Tickets** that share one **Home**:
the Tickets table locks bulk selection to the first checked ticket's Home, disables checkboxes on
other-Home rows, and switches the Home filter on first check. One bulk button (`Spawn selected (N)`)
starts one tmux window and one opencode session for the whole batch, so tickets from different Homes
cannot be spawned together, and there is no way to start one session per ticket from the bulk bar.
The README also never states that **Spawn** supports only `opencode` and is meant for users who run
tmux and opencode routinely.

## Solution

Bulk selection no longer locks to one **Home**: every spawnable **Ready** **Ticket** row has an
enabled checkbox and checking a ticket does not change the Home filter. The bulk bar keeps the
Agent dropdown (only `opencode`) and replaces its single action with **Spawn Batch** and **Spawn
Each**. With two or more tickets selected both buttons show, labelled `Spawn Batch (N)` and
`Spawn Each (N)`; with one ticket selected **Spawn Batch** is hidden and only `Spawn Each (1)` shows.

**Spawn Batch** groups the selected tickets by **Home** (trimmed, case-insensitive) in first-seen
order and starts one tmux window and one opencode session per Home, each group worked together in
table order with its own Home Option's path and extra prompt. **Spawn Each** starts one tmux window
and one opencode session per selected ticket in table order, with the existing single-ticket prompt
and window name. Both actions issue the existing spawn request once per group or per ticket, stop
at the first failure and leave already-spawned sessions attached, and refresh the table on
completion. On success the selection clears, the Home filter resets to All homes and the table
refreshes; on failure the error shows in the bulk bar, the table refreshes, attached tickets drop
from the selection while unattempted eligible tickets stay checked, and the Home filter stays as
chosen. The View Ticket dialog's single **Spawn** stays unchanged.

The README documents the Spawn limitation: only `opencode` is supported for now, and Spawn is for
users who use tmux and opencode routinely, needing tmux and opencode on `PATH` and a running tmux
session.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want checkboxes on all Ready tickets regardless of Home, so that I can
   select tickets from different Homes in one selection.
2. As a ticketbox user, I want checking a ticket row not to change the Home filter, so that my
   filter choice stays mine.
3. As a ticketbox user, I want two bulk actions, Spawn Batch and Spawn Each, so that I can choose
   one session per Home or one session per ticket.
4. As a ticketbox user, I want to see `Spawn Batch (N)` and `Spawn Each (N)` when two or more
   tickets are selected, so that I know both actions will use the whole selection.
5. As a ticketbox user, I want Spawn Batch hidden when only one ticket is selected and only
   `Spawn Each (1)` shown, so that there is no ambiguous duplicate action.
6. As a ticketbox user, I want Spawn Batch to group selected tickets by Home in first-seen order and
   give each Home one session with its tickets in table order, so that tickets for the same Home
   still share one agent session.
7. As a ticketbox user, I want Spawn Each to start one session per selected ticket in table order,
   so that each ticket gets its own agent session.
8. As a ticketbox user, I want already-attached, non-ready and deleted tickets excluded from
   selection and bulk spawn, so that only spawnable tickets are submitted.
9. As a ticketbox user, I want bulk spawn controls disabled while spawning, so that repeated clicks
   do not start duplicate sessions.
10. As a ticketbox user, I want a failed request in the middle of a bulk action to stop the
    remaining spawns, keep earlier spawned sessions attached, and show the error, so that I know
    what happened and can retry the rest.
11. As a ticketbox user, I want the table refreshed after a failed bulk action with attached
    tickets unchecked and unattempted tickets still checked, so that I can retry the remaining
    tickets.
12. As a ticketbox user, I want a successful bulk action to clear the selection, reset the Home
    filter to All homes and refresh the table, so that the spawned tickets show their new Agent
    Attachments.
13. As a ticketbox user, I want the View Ticket dialog's single Spawn to behave as before, so that
    single-ticket spawning is unaffected.
14. As a ticketbox user, I want the README to state clearly that Spawn supports only opencode and
    is meant for users who use tmux and opencode routinely, so that I know the setup requirements
    before trying it.
15. As a ticketbox user, I want the GLOSSARY's Spawn terms to describe Spawn Batch and Spawn Each
    without the same-Home selection restriction, so that the project language matches the UI.

## Implementation Decisions

- Frontend owns bulk orchestration. The backend spawn endpoint and its contract stay unchanged:
  each request still carries a non-empty `ticketIds` list for one Home and `agent`, and the backend
  still rejects mixed Homes in one request. Spawn Batch sends one request per Home group; Spawn
  Each sends one request per ticket.
- Selection state: selection no longer tracks a Home lock. `pruneSpawnSelection` keeps eligible
  selected ids in loaded-table order (unique); eligibility stays Ready, not deleted, no Agent
  Attachment. `spawnRowSelection` never disables an eligible checkbox for its Home (pending state
  is handled by the checkbox's disabled/pending guard). The Home-to-filter mapping used by the
  auto-switch is removed.
- Checkbox toggle no longer calls the Home-filter switch; the Home filter value stays whatever the
  user chose.
- Bulk bar markup keeps the Agent select and replaces the single button with two buttons in order
  Spawn Batch then Spawn Each. Label rules: `Spawn Batch (N)` and `Spawn Each (N)` for N >= 2;
  for N == 1 Spawn Batch is hidden and Spawn Each reads `Spawn Each (1)`; for N == 0 the bar is
  hidden. Buttons and Agent select are disabled while a bulk spawn is pending.
- Spawn Batch grouping: group selected tickets by trimmed, case-insensitive Home; group order is
  the first occurrence in selection/table order; tickets inside each group stay in selection/table
  order. Each group uses the existing spawn payload `{ticketIds: groupIds, agent}`. Requests run
  sequentially in group order.
- Spawn Each plan: one request per selected ticket in selection/table order with
  `{ticketIds: [ticketId], agent}`, run sequentially. A single-ticket Spawn Batch group therefore
  uses the backend's existing single-ticket prompt and window name.
- Success of all requests: clear the selection, reset the Home filter to All homes, refresh the
  table from the server, clear pending.
- Partial failure: on the first failed request, stop and send no remaining requests; sessions
  already created stay attached; clear pending; show the failing request's error text in the bulk
  bar (existing spawn error message fallback); refresh the table from the server and prune the
  selection against the refreshed rows so attached tickets drop and unattempted eligible tickets
  remain checked; leave the Home filter unchanged.
- View Ticket dialog single Spawn stays as it is (same payload, pending guard, success behavior).
- README gains a Spawn section documenting the limitation: only `opencode` is supported as the
  Spawn agent for now; Spawn opens a window in the most recently active tmux session and launches
  opencode, so it is for users who use tmux and opencode routinely, requires tmux and opencode on
  `PATH`, a running tmux session, and an active Home Option with an absolute path for every
  selected ticket's Home; mention Spawn Batch starts one session per Home and Spawn Each one per
  ticket.
- GLOSSARY: update the Spawn entry to drop the shared-Home restriction and describe Spawn Batch
  and Spawn Each, adding Spawn Batch and Spawn Each as terms.

## Testing Decisions

Good tests verify external behaviour through public seams, not private helpers or implementation
shape. The backend spawn endpoint is unchanged, so existing backend tests stay as they are and no
new backend seam is added.

Agreed seams:

- Frontend logic seam — exported pure functions of `ticket-logic.js`, tested with `node --test`
  through `scripts/frontend-test.js`. Covers selection pruning without a Home lock, row selection
  with no other-Home disabled state, bulk button labels/visibility for 0, 1 and 2+ selected,
  Spawn Batch grouping (first-seen Home order, table order within Home) and Spawn Each request
  order, and the sequential runner stopping on failure while keeping completed steps. This seam
  catches grouping, order, eligibility, label and failure behaviour; it does not cover browser
  layout or DOM events.
- Embedded UI wiring seam — existing regex assertions against the embedded frontend in
  `scripts/frontend-test.js`, matching the current spawn wiring tests. Covers two-button markup,
  Spawn Batch hidden at one selection, no checkbox Home-disabled state, pending disable, success
  reset-to-All refresh, and partial-failure refresh/prune; it does not cover visual layout.
- Full gate: `./scripts/check.sh` (Go build/test, embedded JS syntax, frontend logic tests, checks).

No browser check is required by default; if a real browser check of the new buttons is wanted at
handover, the user confirms first.

## Required Skills

None beyond AGENTS.md (`miso`).

## Acceptance Criteria

- [x] All spawnable Ready ticket rows show enabled checkboxes regardless of Home; checking a row
      does not change the Home filter; selection keeps loaded-table order and drops ineligible ids.
- [x] Bulk bar shows the Agent dropdown (opencode only) and, for 2+ selected tickets,
      `Spawn Batch (N)` and `Spawn Each (N)`; for 1 selected ticket only `Spawn Each (1)` is shown;
      for 0 the bar is hidden.
- [x] Spawn Batch groups selected tickets by trimmed case-insensitive Home in first-seen order and
      tickets in table order, and sends one existing spawn request per Home group sequentially.
- [x] Spawn Each sends one existing spawn request per selected ticket in table order sequentially.
- [x] While a bulk spawn is pending, Agent select and visible buttons are disabled and repeated
      clicks do not submit.
- [x] On mid-way failure, no remaining requests are sent, already-spawned sessions stay attached,
      the error shows in the bulk bar, the table refreshes, attached tickets drop from the
      selection, unattempted eligible tickets stay selected, and the Home filter is unchanged.
- [x] On success, the selection clears, the Home filter resets to All homes, and the table
      refreshes from the server.
- [x] View Ticket dialog single Spawn behaves unchanged.
- [x] README documents the opencode-only and tmux+opencode-routine limitation and requirements.
- [x] GLOSSARY describes Spawn, Spawn Batch and Spawn Each without the same-Home selection
      restriction.
- [x] `./scripts/check.sh` passes.

## Out of Scope

- Backend spawn API, validation or multi-session handling changes.
- Supporting agents other than `opencode`.
- Creating tmux sessions or changing window/session prompts.
- Persisting selection across Home filter changes or table pages.
- Changing the shipped spec `20261217-1524-multi-ticket-spawn`; it stays frozen.

## Further Notes

The shipped spec `20261217-1524-multi-ticket-spawn` established the single-Home bulk selection and
the single batch spawn button this change replaces. The Agent dropdown keeps `opencode` as its only
option, matching the ticket's "only support opencode" limitation.

## Contracts

### Data

No schema, model or migration change. The frontend sends the existing spawn request payload
`{ticketIds: string[], agent: string}` once per Spawn Batch Home group or once per Spawn Each
ticket, in deterministic order with unique ids. Ticket rows are read for id, Home, Status and Agent
Attachment presence; grouping uses trimmed, case-insensitive Home equality.

### Interfaces

`POST /ticket/spawn` is unchanged: request fields `id` (legacy single id), `ticketIds`, `agent`;
one Home per request; response `Result` with `ticketIds`, `agent`, `sessionId`, `tmuxSession`,
`windowName`. Failure codes remain as today (`VALIDATION_FAILED`, `SPAWN_AGENT_UNSUPPORTED`,
`SPAWN_AGENT_ATTACHED`, `TICKET_NOT_FOUND`, `TICKET_NOT_READY`, `SPAWN_MIXED_HOMES`,
`SPAWN_HOME_NOT_FOUND`, `SPAWN_PATH_MISSING`, `SPAWN_PATH_INVALID`, `SPAWN_TMUX_UNAVAILABLE`,
`SPAWN_OPENCODE_UNAVAILABLE`, `SPAWN_NO_TMUX_SESSION`, `SPAWN_FAILED`). The bulk bar displays the
failing response's message with the existing spawn error fallback.

### Config

N/A — no configuration change.

## Invariants

- Every spawn request sent by the frontend contains tickets that share one Home (trimmed,
  case-insensitive).
- Selected ids are unique, eligible (Ready, not deleted, no Agent Attachment), and kept in
  loaded-table order.
- Spawn Batch group order is first-seen Home order; ticket order inside each group and Spawn Each
  order are loaded-table order.
- The View Ticket dialog single Spawn and the backend spawn contract stay unchanged.
- Only one bulk spawn runs at a time.

## States and failure

- Bulk pending: Agent select and visible bulk buttons are disabled; toggling checkboxes is
  disabled; no second bulk spawn starts until the current one settles.
- Success: selection cleared, Home filter reset to All homes, table refreshed from the server.
- Partial failure: the first failed request stops the sequence; no rollback of sessions already
  created; pending clears; the error message shows in the bulk bar; the table refreshes and the
  selection is pruned against refreshed rows (attached drop, unattempted eligible stay); the Home
  filter is not reset.
- Eligibility toggles when a row gains an Agent Attachment or stops being Ready; pruning removes
  ineligible selected ids on each render.

## Boundaries

- Backend spawn owns Home Option lookup, path validation, tmux/opencode resolution, window
  creation and Agent Attachment recording; the frontend only groups tickets and sends sequential
  requests. There is no cache or lock on the frontend beyond the pending flag.
- tmux and opencode are host tools; no tmux session is created by ticketbox, and only `opencode`
  is accepted. The README states these requirements.
- Home Option data comes from the backend per request; the frontend reads each ticket's Home only
  for grouping.
