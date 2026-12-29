**Status:** done

## Problem Statement

A Ticketbox user cannot make a specific **Ready** **Ticket** jump ahead of older ones for its
**Home**'s **Worker**. The **Worker** always claims the oldest **Ready** **Ticket** matching its
**Home Option** name, so a ticket the user wants worked next waits behind every older **Ready**
**Ticket** for that Home.

## Solution

Add a binary **Prioritized** attribute to a **Ticket**. The user marks or unmarks it in the ticket
edit dialog while the ticket is editable (draft or ready), saves it with the ticket's normal Save,
and sees it as an icon marker in the ticket list and in the ticket View dialog wherever the ticket
is shown. The attribute stays on the ticket through status changes.

A **Worker** claims **Prioritized** **Ready** **Tickets** matching its **Home** before
non-prioritized ones. Within the **Prioritized** group the existing oldest-first order holds, and
within the remaining group the same oldest-first order holds. The **Worker** tab's next ticket
reflects the same order. **Spawn** and the ticket list page order do not change.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want to mark a **Ticket** **Prioritized** in its edit dialog, so that I can
   tell its **Home**'s **Worker** to work it before other **Ready** **Tickets**.
2. As a Ticketbox user, I want to unmark a **Prioritized** **Ticket** the same way, so that it
   returns to normal oldest-first order.
3. As a Ticketbox user, I want the **Prioritized** checkbox to be saved only when I click Save, so
   that it behaves like the other edit-dialog fields and I can review it before saving.
4. As a Ticketbox user, I want toggling **Prioritized** to count as an unsaved edit and appear in the
   edit diff review, so that leaving without saving does not silently change queue order.
5. As a Ticketbox user, I want my unsent **Prioritized** change restored with the other unsaved edit
   fields, so that reopening the dialog keeps what I typed.
6. As a Ticketbox user, I want the **Prioritized** checkbox disabled on followed, closed and done
   tickets, so that frozen and terminal tickets stay read-only like their other fields.
7. As a Ticketbox user, I want to see a **Prioritized** icon marker on **Prioritized** tickets in the
   ticket list, so that I can scan the list without opening tickets.
8. As a Ticketbox user, I want the same marker in the narrow mobile ticket list, so that the
   indicator does not depend on the table layout.
9. As a Ticketbox user, I want a **Prioritized** indicator in the View dialog when the ticket is
   **Prioritized**, so that the flag is visible without opening the edit dialog.
10. As a Ticketbox user, I want the marker to have a hover tooltip and accessible label, so that the
    icon's meaning is clear.
11. As a Ticketbox user, I want a ticket's **Prioritized** value to default to off, so that existing
    tickets keep their current order until I mark one.
12. As a Ticketbox user, I want **Prioritized** to persist through Ready → Followed → Done,
    Followed → Ready, Closed → Draft and Delete/Restore, so that the attribute is a durable ticket
    property.
13. As a Ticketbox user, I want a started **Worker** to claim a **Prioritized** **Ready** **Ticket**
    for its **Home** before any non-prioritized **Ready** **Ticket** for that **Home**, so that the
    ticket I marked is picked next.
14. As a Ticketbox user, I want several **Prioritized** **Ready** **Tickets** for one **Home** claimed
    oldest first, so that marking more than one does not change the order among them.
15. As a Ticketbox user, I want non-prioritized **Ready** **Tickets** still claimed oldest first after
    all **Prioritized** ones, so that normal order is preserved.
16. As a Ticketbox user, I want the **Worker**'s eligibility rules unchanged — matching **Home**
    case-insensitively, skipping deleted tickets, non-Ready tickets and tickets with a live Agent
    Attachment — so that **Prioritized** only changes ordering.
17. As a Ticketbox user, I want the **Workers** tab's next ticket to show the **Prioritized** ticket
    the **Worker** will claim next, so that the queue preview matches the **Worker**.
18. As a Ticketbox user, I want the **Workers** tab's queued count unchanged by **Prioritized**, so
    that it still counts all claimable **Ready** **Tickets** for the **Home**.
19. As a Ticketbox user, I want **Spawn** selection and order unchanged by **Prioritized**, so that
    manual spawn keeps its existing behavior.
20. As a Ticketbox user, I want the ticket list page order unchanged by **Prioritized**, so that the
    marker alone does not reorder rows in the list.
21. As an API user, I want ticket responses to include the boolean `prioritized` field, so that I can
    read a ticket's **Prioritized** state.
22. As an API user, I want `/ticket/update` to accept `prioritized`, so that the flag is set through
    the existing ticket edit contract.
23. As an API user, I want an update that omits `prioritized` to preserve the existing value, so that
    older API clients do not clear the flag.
24. As an API user, I want creating a ticket to keep defaulting **Prioritized** to off, so that the
    create contract is unchanged.
25. As an API user, I want updating `prioritized` on a non-editable ticket to return
    `TICKET_READ_ONLY` like other ticket edits, so that frozen-ticket rules stay consistent.

## Implementation Decisions

- **Ticket model and schema**: the **Ticket** gains a boolean `prioritized` field, not null with
  default false, persisted in the existing ticket table through GORM AutoMigrate. No index is added
  for it; the **Worker** ordering applies to the small per-Home Ready set already selected for claim
  eligibility.
- **Ticket API**: the ticket `Entry` DTO gains `prioritized` (boolean). The ticket update request
  gains an optional `prioritized` boolean: present sets the value, omitted preserves it. The create
  request does not accept `prioritized`; created tickets default to false. The update still requires
  the ticket to be editable (draft or ready) and returns the existing `TICKET_READ_ONLY` otherwise.
  Regenerate the misoapi registration and API doc in the same change.
- **Ticket edit flow**: the existing ticket update path writes `prioritized` in the same update
  operation as title, home and description, updating `updated_at` as existing edits do.
- **Worker ordering**: the single **Worker** eligible-ticket selection (used for claiming, the
  **Workers** tab next ticket and queued count) sorts by **Prioritized** descending first, then
  existing created-at ascending and record-id ascending. **Home** matching, deleted/non-Ready
  filtering and live Agent Attachment skipping stay unchanged. The atomic claim transaction stays
  unchanged; only the order in which eligible tickets are offered to it changes.
- **Edit dialog**: add a **Prioritized** checkbox to the edit dialog carrying the ticket's value and
  disabled when the ticket is not editable. It is part of the edit field baseline, unsaved-edit
  tracking, edit diff review and saved update payload like title/home/description.
- **View dialog**: show a **Prioritized** row when the ticket is **Prioritized**, hidden otherwise.
- **List marker**: show an icon marker beside the ticket title in table rows and narrow rows when
  the ticket is **Prioritized**, with a hover tooltip and accessible label reading `Prioritized`.
  No new table column and no table width change.

## Contracts

### Data

| Table / field | Type | Null | Default | Key / uniqueness |
|---|---|---|---|---|
| `ticket.prioritized` | boolean | not null | `false` | none |

Each ticket record holds one `prioritized` value (binary, not unique). Existing rows migrate to
false.

### Interfaces

| Interface | Change |
|---|---|
| Ticket list / get / create / status / update / delete / restore responses | `Entry` adds `prioritized: boolean` |
| `POST /ticket/update` request | adds optional `prioritized: boolean`; omitted preserves current value; present sets it |
| `POST /ticket/create` request | unchanged; new tickets have `prioritized: false` |

Failure codes: updating a non-editable ticket keeps returning `TICKET_READ_ONLY`; unknown or invalid
route input keeps existing `TICKET_NOT_FOUND` / `VALIDATION_FAILED`. No new failure codes.

### Config

N/A — no config key is added.

## Invariants

- A **Worker** always offers **Prioritized** eligible **Ready** **Tickets** before non-prioritized
  ones; oldest-first order within each group is stable.
- **Prioritized** changes only **Worker** claim ordering and what is displayed; **Spawn**, ticket
  list ordering and ticket eligibility are unchanged.
- A non-editable ticket (followed, closed, done) never changes its **Prioritized** value through the
  ticket update API.
- A ticket's **Prioritized** value persists across status transitions and delete/restore until edited.
- New and existing tickets default to not **Prioritized**.

## States and failure

No new ticket state. **Prioritized** is editable only while the ticket status is draft or ready and
is preserved by every status transition. Status changes and delete/restore never reset it. **Worker**
claim eligibility and failure behavior (missing path, launch failure, live attachment skip) are
unchanged; ordering alone changes. Updating `prioritized` on a followed, closed or done ticket fails
with the existing `TICKET_READ_ONLY` and writes nothing.

## Boundaries

- **SQLite**: the ticket domain owns the read/write update of `prioritized` inside the existing
  ticket update; the worker domain reads Ready tickets and applies the ordering in memory. No cache
  or distributed boundary is involved.
- **Worker claim**: the worker domain computes eligible tickets in **Prioritized**-first oldest-first
  order, used consistently for claiming, next-ticket preview and queued count; the existing atomic
  claim transaction remains the single writer of the Ready → Followed move.

## Testing Decisions

Good tests verify observable behavior through public interfaces: API responses and persisted ticket
state, **Worker** domain claim/selection outcomes, and pure frontend logic plus rendered markup
contracts. Tests should fail if **Prioritized** ordering is reverted.

Seams:

- **HTTP API seam** (ticket web endpoint tests): create defaults `prioritized` false; update sets and
  clears `prioritized`; update omitting it preserves it; responses expose it; non-editable update
  returns `TICKET_READ_ONLY`.
- **Worker domain seam** (worker claim tests): **Prioritized** Ready ticket older/newer ordering
  beats older non-prioritized; within-group oldest-first; case-insensitive Home, skipped deleted,
  non-Ready, attached and other-Home tickets unchanged; next-ticket and queued count match claim
  order; transitions preserve **Prioritized**.
- **Frontend logic seam** (frontend test script): edit field baseline/diff includes **Prioritized**;
  save payload carries it; marker visibility and edit checkbox disabled state follow ticket state;
  narrow row and view dialog behavior.
- Prior art: existing ticket endpoint tests, worker claim/ordering tests, and `ticket-logic.js`
  frontend tests.

Frontend diff also needs the repo's frontend verification check when the UI is run.

## Required Skills

None — AGENTS.md already requires `miso`.

## Acceptance Criteria

- [x] Ticket model stores `prioritized` boolean default false; existing tickets and newly created
      tickets are not prioritized.
- [x] Ticket entry responses include `prioritized`; `/ticket/update` sets it when provided and
      preserves it when omitted.
- [x] Update of `prioritized` on followed, closed or done tickets returns `TICKET_READ_ONLY` and
      changes nothing.
- [x] Edit dialog has a **Prioritized** checkbox, disabled when the ticket is not editable, saved
      with Save, included in unsaved edit restore and diff review.
- [x] Ticket list table rows, narrow rows and View dialog show the **Prioritized** marker when true,
      with tooltip and accessible label; no marker when false.
- [x] A started **Worker** claims a **Prioritized** Ready ticket for its Home before non-prioritized
      Ready tickets, oldest first within each group, with existing Home matching and skip rules.
- [x] Workers tab next ticket reflects **Prioritized** order; queued count is unchanged.
- [x] Spawn selection/order and ticket list page order are unchanged by **Prioritized**.
- [x] misoapi registration and API doc are regenerated and `./scripts/check.sh` passes.

## Out of Scope

- Multiple priority levels, ordering among prioritized tickets beyond oldest-first, priority as a
  filter or sort column, and drag ordering.
- Spawn queue ordering or ticket list ordering changes.
- A **Prioritized** control in the create ticket dialog.
- Automatic clearing on Done or Closed.
- Changes to Worker claiming eligibility, locking, failure handling or session lifecycle.

## Further Notes

The shipped `home-workers` spec stays untouched; this change has its own record.
