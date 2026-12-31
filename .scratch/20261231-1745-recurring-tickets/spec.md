**Status:** done

## Problem Statement

Some work in the **Ticket box** repeats on a schedule — dependency updates, backup checks, weekly
reviews. Today the user retypes such a **Ticket** every time. The user wants one ticket to act as a
recurring template: configure it once with a preset repeat and the next time window, and the
**Ticket box** spawns a fresh **Ready** ticket from it each time the window arrives, whether or not
the previous spawned ticket was done.

## Solution

A **Ticket** can have a **Recurrence**: a preset (daily, weekly or monthly) and the next
**Recurrence Window** (start and end time). Such a ticket is a **Recurring Ticket** and works like a
scheduling job: in draft it is a configuration state and does not schedule; when followed its
**Recurrence** is active and the scheduler spawns a new **Ready** ticket at the right moment; closed
or deleted it is stopped. Each spawned ticket is a normal ticket with the template's content and
images, no recurrence of its own and no link back to the template. A window already created is
skipped by advancing the schedule; the scheduler catches up without flooding.

The create and edit dialogs expose the recurrence preset and the next **Recurrence Window**;
recurring tickets show their schedule and next window in the UI.

## Repos

- ticketbox — base `main` (recorded from the checkout branch `main` named by the Worker prompt)

## User Stories

1. As a ticket author, I want to create a **Recurring Ticket** with a daily, weekly or monthly
   **Recurrence** and a **Recurrence Window**, so that I configure a repeating chore once.
2. As a ticket author, I want creating a **Recurring Ticket** to force its **Status** to draft, so
   that a configured schedule is never active before I activate it.
3. As a ticket author, I want to edit a draft **Recurring Ticket**'s title, home, description, images,
   **Recurrence** and **Recurrence Window**, so that I can adjust the template before activating it.
4. As a ticket author, I want to clear the **Recurrence** of a draft ticket, so that it becomes an
   ordinary draft **Ticket** again.
5. As a ticket author, I want to activate a draft **Recurring Ticket** by moving it to followed, so
   that the scheduler starts spawning tickets for its **Recurrence Window**s.
6. As a ticket author, I want a followed **Recurring Ticket** to be frozen, so that an active
   schedule cannot drift under me; I move it back to draft to edit it.
7. As a ticket author, I want to close a **Recurring Ticket** to stop it, and reopen it to draft to
   edit it again, so that stopping and resuming are explicit.
8. As a ticket author, I want a **Recurring Ticket** never to enter ready or done, so that it is
   only ever a template and the **Worker** never picks it up as work.
9. As a ticket author, I want deleting a **Recurring Ticket** to stop it, and restoring it to return
   it to draft, so that delete also stops scheduling.
10. As a ticket author, I want a followed **Recurring Ticket** to spawn a **Ready** ticket with the
    same title, home, description and **Ticket Images** when the current time is inside its
    **Recurrence Window**, so that the spawned ticket needs no retyping.
11. As a ticket author, I want the spawned ticket to be an ordinary **Ticket** — no **Recurrence**,
    no **Previous Ticket**, not prioritized, no comments — so that it behaves like any other ready
    ticket and does not itself recur.
12. As a ticket author, I want each **Recurrence Window** to spawn at most one ticket and the
    schedule to advance by the preset period after spawning, so that repeated scheduler runs do not
    duplicate tickets.
13. As a ticket author, I want a window that ended without spawning (the app was down, or the
    template was not followed) to be skipped, advancing the schedule to the first window whose end
    is not before now, so that downtime never floods the box with old occurrences.
14. As a ticket author, I want the scheduler to run at startup and periodically while the app runs,
    so that due windows spawn without a separate timer daemon.
15. As a ticket author, I want monthly schedules on the 29th–31st to clamp to the last day of a
    short month and return to the anchor day later, so that the schedule does not drift.
16. As a ticket author, I want draft, followed, closed and deleted **Recurring Tickets** to show
    their state and next **Recurrence Window** in the list, view and edit UI, so that I can see
    whether a schedule is active, stopped or waiting.
17. As a ticket author, I want the create and edit dialogs to keep recurrence fields in unsaved
    edits, so that a half-written recurring template survives dialog close and reload.
18. As an API client, I want the recurrence fields on create, update, edit-draft and ticket entries,
    so that the UI and other clients configure and read schedules over the existing API.
19. As an API client, I want the API to reject invalid recurrence values, invalid windows, recurring
    tickets with non-draft create status and illegal status moves, so that bad schedules never
    reach the scheduler.

## Implementation Decisions

- A **Ticket** gains an optional **Recurrence**: preset `daily`, `weekly` or `monthly` (empty means
  ordinary ticket) and a **Recurrence Window** `{start, end}` stored as epoch milliseconds. No custom
  cron, no cron expressions.
- **Recurring Ticket** states are draft, followed and closed (plus the deleted flag). Enforced
  transition graph:
  - draft → followed (activate), draft → closed
  - followed → draft (pause/edit), followed → closed (stop)
  - closed → draft
  - ready and done are refused for a recurring template; a transition to a target outside the
    template's allowed next statuses fails with `INVALID_TRANSITION` (closed keeps the existing
    read-only behaviour for moves other than reopening to draft).
  - Deleting stops scheduling; restoring a deleted **Recurring Ticket** always returns it to draft.
  - `nextStatuses` on ticket entries reflects the template graph for recurring tickets.
- **Recurrence** and **Recurrence Window** are editable only on draft tickets. Create with a
  recurrence requires draft **Status**. Update of a non-draft ticket that tries to change recurrence
  fields fails with `TICKET_READ_ONLY`. Followed templates are frozen by the existing followed
  rule; closed tickets are read-only.
- Validation: preset one of `daily`, `weekly`, `monthly` or empty; when the preset is set both
  window bounds must be present and `end > start`; when the preset is empty the window is cleared.
  Invalid input fails with `VALIDATION_FAILED`.
- Window advancement: advance by one preset period from the stored window. Daily adds 1 day,
  weekly adds 7 days, monthly adds 1 month clamped to the last day of the target month while
  remembering the anchor day-of-month (e.g., Jan 31 → Feb 28 → Mar 31). Window duration is preserved
  when the start is clamped. The anchor day is stored on the **Recurring Ticket** and is not part
  of the public ticket entry contract.
- Scheduler algorithm (owner: ticket domain; called by a miso cron job every minute and once after
  server bootstrap): select non-deleted followed tickets with a recurrence whose window start is not
  in the future; for each, under the existing per-ticket lock in a transaction re-read the ticket,
  confirm it is still followed, not deleted and recurring; loop advancing the window by the preset
  period while `window.end < now` (skipping ended windows); if `now` is inside `[start, end]`
  spawn one **Ready** ticket from the template and then advance the window one period; persist the
  resulting window; notify ticket changed when a ticket was spawned. A window spawns at most once.
- Spawned ticket: new record id; status `ready`; copies title, home, description and **Ticket
  Images**; `recurrence` empty with zero window/anchor; `followUpOf` empty; not prioritized; no
  comments. Images are cloned as new **Ticket Image** rows owned by the new ticket, copying bytes,
  filename, content type, size and position, under the existing image lifecycle locking discipline
  used by ticket creation.
- Scheduler cadence is fixed (every minute) with a post-bootstrap run; no new configuration key.
- Create/update ticket API, edit-draft API and ticket entries carry
  `recurrence`, `recurrenceWindowStart` and `recurrenceWindowEnd`; edit drafts for new and existing
  tickets persist them. `doc/api.md` and generated registration are regenerated in the same change.
- UI: create dialog adds a Recurrence control (None, Daily, Weekly, Monthly) with window start and
  end datetime inputs; choosing a preset forces **Status** to draft and disables status choice.
  Edit dialog on a draft adds the same controls and sends them with the save; selecting a preset
  defaults an empty window to start = now, end = now + 1 hour, editable. Followed and closed
  templates show recurrence read-only. Lists/cards and the View dialog show a recurring indicator
  and the next **Recurrence Window** (or stopped state for draft/closed). Unsaved edit persistence
  (local and server drafts) keeps recurrence fields.
- Schema changes use GORM AutoMigrate on the ticket model, following the existing schema ADR; no
  DDL snapshot.

## Contracts

### Data

`ticket` table gains:

| Column | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `recurrence` | text | no | `''` | `''`, `daily`, `weekly`, `monthly`; `''` means ordinary ticket |
| `recurrence_window_start` | integer (epoch ms) | no | `0` | next **Recurrence Window** start |
| `recurrence_window_end` | integer (epoch ms) | no | `0` | next **Recurrence Window** end |
| `recurrence_anchor_day` | integer | no | `0` | monthly anchor day 1–31; 0 for non-monthly |

Cardinality: one row per ticket (`record_id` primary key); a template may spawn many tickets over
time, each a new row with no foreign key to the template; one template owns many cloned
`ticket_image` rows, each owned by exactly one ticket.

`ticket_edit` and `new_ticket_edit` JSON payloads add `recurrence`, `recurrenceWindowStart`,
`recurrenceWindowEnd`; one draft row per ticket (existing uniqueness), one per new draft id.

### Interfaces

`Entry` adds `recurrence` (string), `recurrenceWindowStart` (int64), `recurrenceWindowEnd` (int64);
`nextStatuses` follows the template graph for recurring tickets. `recurrenceAnchorDay` is not
exposed.

`POST /ticket/create` request adds `recurrence`, `recurrenceWindowStart`, `recurrenceWindowEnd`.
Failure codes: `VALIDATION_FAILED` for bad preset, missing/invalid window or recurrence with
non-draft status.

`POST /ticket/update` request adds the same fields. Failure codes: `VALIDATION_FAILED` for bad
preset/window; `TICKET_READ_ONLY` when changing recurrence fields on a non-draft ticket, and the
existing read-only rules.

`POST /ticket/status`: template moves per the graph; `INVALID_TRANSITION` for disallowed target;
closed keeps `TICKET_READ_ONLY` for targets other than draft.

`POST /ticket/restore`: restoring a recurring template sets status `draft`.

`POST /edit-draft/new/save`, `POST /edit-draft/ticket/save` and their entries carry the three
recurrence fields; new-ticket draft validation mirrors create (recurrence requires draft status);
existing-ticket draft validation mirrors update (draft only).

### Config

None. Scheduler cron interval is fixed at every 1 minute with a post-bootstrap run.

## Invariants

- A recurring ticket is always in draft, followed or closed (or deleted with one of those statuses).
- Recurrence non-empty implies window start > 0 and window end > window start and anchor day in
  1–31 (monthly) or 0 (non-monthly); recurrence empty implies all three are zero.
- Draft, closed and deleted recurring tickets never spawn tickets. Only followed, non-deleted
  recurring tickets schedule.
- One **Recurrence Window** spawns at most one ticket; after a spawn the stored window lies strictly
  after the spawned window.
- A spawned ticket never carries a recurrence or a **Previous Ticket**.
- Template fields are editable only in draft; followed and closed fields are frozen.
- Scheduler runs are idempotent per window: concurrent or repeated runs never spawn twice for the
  same window.
- Monthly window advancement preserves the anchor day across short months.

## States and failure

Recurring template transitions:

```
draft ──► followed ──► closed
  │           │          │
  └──► closed ┘          │
  ▲                      │
  └──────────────────────┘
```

- draft → followed, draft → closed, followed → draft, followed → closed, closed → draft; all other
  targets refused (`INVALID_TRANSITION`, or existing closed read-only rule).
- Deleted flag stops any state; restore always yields draft.
- No partial success on validation: invalid create/update/status leaves ticket unchanged.
- Scheduler: per-ticket work is one transaction under the existing ticket lock; a spawn and window
  advance commit together or not at all. A stored invalid recurrence is skipped with a warning and
  no spawn; a database error aborts that ticket's transaction and is logged by the cron job without
  stopping other tickets.

## Boundaries

Single process and SQLite file; no external system. Scheduler writes ticket and cloned image rows;
API and UI read them through the existing endpoints. Ordering: ticket lock → transaction → spawn
ticket and cloned images → update template window → commit; then notify ticket changed. No new
cache or external read.

## Testing Decisions

Good tests assert observable behaviour through public seams: validation and failure codes, stored
fields, transition legality, spawned ticket fields and images, window advancement (including
monthly clamp and skipped windows), scheduler registration, and UI markup/wiring.

Seams (pre-agreed with the user before implementation):

1. Ticket domain tests (Go, existing ticket package test patterns with test DB and injected time):
   create/update validation, template transition graph, restore-to-draft, window advance
   (daily/weekly/monthly clamp, skip missed), scheduler spawn with injected `now`, cloned images,
   idempotency across repeated runs.
2. Web handler tests (existing web test patterns): create/update/status/restore requests with
   recurrence fields, entry fields and `nextStatuses`, failure codes, edit-draft payloads.
3. Server bootstrap test (existing server test seam injecting schedule/post-bootstrap): scheduler
   cron job registered every minute and run once after bootstrap.
4. Frontend tests (`node --test scripts/frontend-test.js` patterns): recurrence helper logic in
   `ticket-logic.js`, create/edit/view/list markup and payload wiring, status forcing/locking,
   unsaved-edit round trip.
5. Final gate: `scripts/check.sh` (build, tests, misoapi drift, embedded JS syntax, input
   attributes, status tone contrast, frontend tests).

## Required Skills

The repo `AGENTS.md` already requires the `miso` skill and covers Go, frontend, API docs and
verification conventions; implementers also load `tdd` and follow the repo's code review rules.

## Acceptance Criteria

- [x] Ticket entries and API responses carry `recurrence`, `recurrenceWindowStart`,
      `recurrenceWindowEnd`; schema migrates via AutoMigrate.
- [x] Creating a ticket with a recurrence forces `VALIDATION_FAILED` unless status is draft; invalid
      presets and windows fail with `VALIDATION_FAILED`.
- [x] Updating recurrence fields works on draft tickets only; clearing the preset clears the window
      and turns the ticket into an ordinary draft; non-draft recurrence change fails with
      `TICKET_READ_ONLY`.
- [x] Recurring template status graph is enforced (draft/followed/closed plus deleted); ready/done
      refused; `nextStatuses` reflects it; restoring a deleted recurring ticket returns it to draft.
- [x] The scheduler runs at startup and every minute, selects only followed non-deleted recurring
      templates, spawns at most one ticket per window inside `[start, end]`, and advances the window.
- [x] Spawned tickets are ready, copy title/home/description/images, and have empty recurrence,
      zero window, empty `followUpOf`, not prioritized and no comments.
- [x] Ended or missed windows are skipped and the window advances to the first window whose end is
      not before now; monthly advancement clamps to month end and returns to the anchor day.
- [x] Create and edit dialogs expose recurrence preset and window fields; choosing a preset forces
      draft status; unsaved edit drafts preserve recurrence fields.
- [x] Lists/cards and View dialog show recurring indicator and next window or stopped state.
- [x] `doc/api.md` and generated registration are updated; `scripts/check.sh` passes; the embedded
      UI flow is verified against an isolated backend.

## Out of Scope

- Custom cron expressions or other schedule formats.
- Per-ticket timezone selection (windows use the server's local time).
- Catch-up spawning for ended windows (missed windows are skipped).
- Linking spawned tickets to the template via **Previous Ticket** or copying comments.
- Editing a followed or closed template's recurrence without returning to draft.
- Special list filtering or a separate templates view for recurring tickets.
- Notifications for spawned tickets beyond the existing ticket-changed refresh.
