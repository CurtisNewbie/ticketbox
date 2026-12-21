**Status:** done

## Problem Statement

The ticket View dialog has no way to create a follow-up ticket. When work on a ticket produces
another ticket, the user has to open a normal New Ticket dialog and manually copy the previous
ticket's Home or remember which earlier ticket this work follows. The created ticket and agents
reading it through the API have no record of which ticket it follows up. The user wants a
Follow-Up button in the ticket View dialog that opens the new ticket dialog with the previous
ticket referenced, and wants the new ticket to carry that reference so the user and agents can see
it is a follow-up of a specific previous ticket.

## Solution

Every non-deleted ticket's View dialog gets a Follow-Up button. Pressing it opens the new ticket
dialog with Home prefilled from the previous ticket and a fixed, read-only reference showing the
previous ticket; Title, Status, Description and images keep normal new-ticket defaults. Creating
the ticket stores the previous ticket's record id on the new ticket as its `followUpOf` reference
and closes both dialogs, returning to the refreshed list. A follow-up ticket's own View dialog shows
a reference row that opens the previous ticket's View, replacing the current view; if the previous
ticket is deleted, the reference stays visible with its link disabled. Ticket API responses expose
only the `followUpOf` id, never the linked ticket's details, so an agent fetching a ticket sees
which ticket it follows without receiving a copy of the previous ticket. Unsaved new-ticket drafts
retain the reference.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a Follow-Up button in the ticket View dialog, so that I can create
   a follow-up without manually copying context.
2. As a ticketbox user, I want the Follow-Up button on every non-deleted ticket regardless of
   status, so that I can follow up on any ticket I can view.
3. As a ticketbox user, I want the button hidden for deleted tickets, so that I cannot create
   follow-ups from read-only deleted records.
4. As a ticketbox user, I want the new ticket dialog opened by Follow-Up to prefill Home from the
   previous ticket, so that the follow-up starts in the same place.
5. As a ticketbox user, I want the new ticket dialog to show a fixed read-only reference to the
   previous ticket, so that I can confirm which ticket this follow-up belongs to.
6. As a ticketbox user, I want Title, Status, Description and images in the Follow-Up dialog to keep
   normal new-ticket defaults, so that the flow behaves like New Ticket plus the reference.
7. As a ticketbox user, I want the previous-ticket reference to be fixed in that dialog session, so
   that closing and using New Ticket still creates a normal ticket without a reference.
8. As a ticketbox user, I want creating a follow-up to save the previous ticket id on the new
   ticket, so that the relation persists after creation.
9. As a ticketbox user, I want a follow-up ticket's View dialog to show a Follow-Up Of row linking
   to the previous ticket, so that I can navigate the chain of work.
10. As a ticketbox user, I want clicking the previous-ticket link to open that ticket's View in
    place, so that I can read the earlier ticket without losing my way through extra back stacks.
11. As a ticketbox user, I want the reference kept but its link disabled when the previous ticket
    is deleted, so that deletion does not erase the history and no broken navigation is offered.
12. As a ticketbox user, I want deleting a ticket that has follow-ups to remain allowed, so that
    deletion rules do not change for this feature.
13. As a ticketbox user, I want restoring a deleted previous ticket to make the link usable again
    on the next View open, so that the reference reflects current ticket state.
14. As a ticketbox user, I want multiple follow-ups and follow-up chains to be allowed, so that
    several later tickets and chained work can reference the same or earlier tickets.
15. As a ticketbox user, I want an unsaved new-ticket draft opened from Follow-Up to retain the
    previous-ticket reference when restored, so that draft recovery does not silently drop the
    relation.
16. As a ticketbox user, I want saved follow-up creation to close both the new-ticket and View
    dialogs and return to the refreshed list page 1, so that the new ticket is visible immediately.
17. As a ticketbox user, I want a failed follow-up create to keep the dialog open and show its
    error, so that I can correct the input without losing it.
18. As an agent fetching tickets, I want each ticket to expose `followUpOf` containing the previous
    ticket's id when it is a follow-up, so that I know which ticket it follows.
19. As an agent fetching tickets, I want the previous ticket's details absent from the follow-up
    ticket payload, so that the response stays a ticket record with only the reference id.
20. As a ticketbox user, I want the new ticket dialog to show the previous ticket's identity in its
    reference row, and the View dialog to show it as a link or disabled reference row, so that the
    relation is readable without opening the previous ticket first.

## Implementation Decisions

- A Ticket stores its previous ticket reference in one new nullable-free string column
  `follow_up_of` holding the previous ticket's record id, or empty when the ticket is not a
  follow-up. The field is set only at creation; ticket update never changes it. There is no
  uniqueness constraint: many tickets may reference one previous ticket, and chains are allowed.
- Ticket Entry JSON adds `followUpOf` as a string carrying only the previous ticket's record id
  (empty when none). No previous-ticket title, status, description or other linked ticket details
  are added to ticket list, deleted list, create, update or status responses; agents see only the
  reference id.
- Ticket creation accepts an optional `followUpOf` id. When non-empty, the previous ticket must
  exist and be non-deleted at creation time; otherwise creation fails validation. New ticket fields
  and images keep their existing validation. A failed validation leaves the stored data unchanged.
- A single-ticket read endpoint by record id returns the ticket Entry, including deleted tickets so
  the UI can display the reference and know when to disable its link. A missing id fails with the
  existing ticket-not-found error; a blank/invalid id fails validation.
- The ticket View dialog adds a Follow-Up button labelled `Follow-Up`. It is visible on every
  non-deleted ticket and hidden for deleted tickets; it respects the View dialog's pending action
  disabling state when applicable. Pressing it opens the existing new-ticket dialog above the View
  dialog in the dialog stack.
- The Follow-Up new-ticket dialog resets the form to normal new-ticket defaults, prefills Home from
  the previous ticket, sets Status to the normal default new-ticket status, leaves Title,
  Description and images empty, and shows a fixed read-only `Follow-Up Of` row with the previous
  ticket's record id and title. The reference cannot be changed or cleared inside the dialog;
  cancelling or reopening New Ticket starts a normal ticket with no reference. Home and the other
  editable fields remain editable.
- Submitting the Follow-Up dialog sends `followUpOf` to ticket creation. On success it closes both
  the new-ticket dialog and the underlying View dialog and refreshes the list to page 1, matching
  normal creation success. On failure the dialog stays open with the server error and the form
  values preserved.
- New-ticket unsaved drafts (both local storage and the server draft endpoints) add an optional
  `followUpOf` string to the saved payload/entry. Missing `followUpOf` in old drafts is treated as
  empty. Draft eligibility rules do not change (title or image still required). Restoring a draft
  restores its `followUpOf` and shows the same fixed read-only reference row after resolving the
  previous ticket; a draft does not reject a since-deleted or unknown previous ticket when saving.
- A follow-up ticket's View dialog adds a `Follow-Up Of` row when `followUpOf` is non-empty. It
  resolves the previous ticket through the single-ticket read endpoint. When the previous ticket is
  non-deleted, the row shows its record id and title as a link/button that opens the previous
  ticket's View dialog, replacing the current View dialog (no back stack). When the previous ticket
  is deleted, the row keeps the reference visible with its link disabled. If the previous ticket
  cannot be resolved, the row shows the stored id with the link disabled. Restoring a deleted
  previous ticket makes the link usable on the next View open.
- Deletion of a ticket that has follow-ups is allowed and does not clear any follow-up's
  `followUpOf`; no cascade or referential constraint is added. No new lock or cache is introduced;
  creation keeps the existing ticket lock/transaction and validates the previous ticket before
  insert. The ticket domain owns validation/storage; the new-ticket draft domain owns draft
  payload round-tripping; web handlers stay thin; the frontend owns dialog state, reference display,
  link resolution and post-create dialog closing.
- Domain language adds Follow-Up Ticket and Previous Ticket terms to the glossary; Follow-Up Ticket
  and Previous Ticket are distinct from the Followed status. No ADR is recorded.

## Contracts

### Data

| Entity | Field | Shape and guarantees |
|---|---|---|
| Ticket table | `follow_up_of` | String, not null, default empty; stores one previous Ticket record id or empty. No index/uniqueness constraint; many Tickets may reference one previous Ticket; chains allowed; immutable after creation. Existing rows get the default empty value via AutoMigrate. |
| Ticket Entry JSON | `followUpOf` | String, empty when not a follow-up, otherwise the previous Ticket's record id. No linked-ticket details are embedded. Present on all Entry responses (list, deleted, create, update, status, restore, single-ticket read). |
| New-ticket draft payload/entry | `followUpOf` | Optional string, trimmed, empty when absent; stored in the draft JSON payload and returned by draft list/read; does not verify existence at draft save; old drafts without the field read as empty. |

Pinned data guarantee: a Ticket row holds at most one `followUpOf` id; the relation is many-to-one
from follow-up tickets to a previous ticket (one previous target per follow-up ticket, many
follow-up tickets per previous ticket). No linked ticket rows are copied into the follow-up.

### Interfaces

| Interface | Request | Response | Failure codes |
|---|---|---|---|
| Create Ticket | `POST /ticket/create`; existing fields plus optional `followUpOf` string | Created Entry including `followUpOf`; linked ticket details absent | Existing validation codes plus `VALIDATION_FAILED` when non-empty `followUpOf` does not name an existing non-deleted ticket |
| Get Ticket | `GET /ticket/get?id=<recordId>` | Entry for a non-deleted or deleted ticket (deleted shows `restorable: true`) | `VALIDATION_FAILED` for missing/invalid id; `TICKET_NOT_FOUND` for unknown id |
| List / Deleted / Update / Status / Restore Ticket | existing contracts | Entry responses include `followUpOf` string only | Existing codes unchanged |
| Save/List/Get New-Ticket Draft | existing draft endpoints; save request and entries add optional `followUpOf` string | Entries include `followUpOf` (empty when absent); restore returns stored value | Existing draft validation codes unchanged |
| View dialog Follow-Up control | Existing ticket View dialog | Button `Follow-Up` visible on non-deleted tickets, hidden on deleted; opens new-ticket dialog with `Follow-Up Of` reference row | None client-side; create failures use create endpoint error |
| New-ticket dialog reference row | Existing new-ticket dialog when opened from Follow-Up or restored draft with `followUpOf` | Read-only `Follow-Up Of` row showing previous ticket id/title; hidden for normal new tickets | Not-found previous in restored draft shows id with no crash; link not part of dialog |
| Follow-up View reference row | Existing ticket View dialog when `followUpOf` non-empty | `Follow-Up Of` row; link opens previous View replacing current when previous non-deleted; disabled when previous deleted or unresolved | Previous lookup failure degrades to id + disabled link; no dialog failure |

### Config

| Key | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|
| None | — | — | — | — | No new config keys, limits or flags are introduced. Existing title, home and image limits apply unchanged. |

## Invariants

- Ticket JSON exposes `followUpOf` as an id string only; no response embeds the previous ticket's
  title, description, status, images or other details.
- `followUpOf` is immutable after creation; no update, status change, delete or restore modifies it.
- A follow-up may be created only against an existing non-deleted previous ticket; once created it
  survives the previous ticket's deletion.
- Multiple follow-ups per ticket and chained follow-ups are always allowed; no uniqueness check
  rejects them.
- Normal New Ticket and non-follow-up restored drafts have an empty `followUpOf` and no
  `Follow-Up Of` row.
- The Follow-Up dialog reference cannot be cleared or changed in-dialog; closing it leaves the
  underlying View dialog intact until a successful create closes both.
- A follow-up ticket's View link never opens a deleted previous ticket; the reference remains
  visible with the link disabled.
- Unsaved new-ticket draft save/restore preserves `followUpOf` exactly like the other draft fields;
  old drafts without it remain valid and read as empty.
- Existing ticket creation, update, status, image, comment and Agent Chat behavior remains
  unchanged apart from the new field and endpoint.

## States and Failure

- Creating a follow-up with a missing or deleted previous id returns `VALIDATION_FAILED` and writes
  no ticket; the dialog shows the error and keeps edits.
- Reading a missing ticket id returns `TICKET_NOT_FOUND`; an invalid/missing id returns
  `VALIDATION_FAILED`. A deleted ticket is returned with its deleted/restorable state so the UI can
  disable the link.
- Deleting a previous ticket succeeds; follow-up rows keep their `followUpOf` string. Their View
  reference row resolves the deleted ticket and disables the link. Restoring it allows the link on
  the next View open.
- Saving an unsaved draft with an unknown or since-deleted `followUpOf` succeeds; restoring shows
  the stored id with the link/reference degraded rather than failing draft restore.
- On successful create from the Follow-Up dialog both dialogs close and the list refreshes to page
  1; on failure both remain open with the new-ticket dialog showing its error.
- Cancelling/backdrop/Escape on the Follow-Up dialog closes only the new-ticket dialog and returns
  to the underlying View; existing pending-dialog guards keep their behavior.

## Boundaries

- **SQLite ticket store**: existing Ticket table gains one column through GORM AutoMigrate; no
  separate DDL snapshot. Ticket domain reads the previous ticket and inserts the follow-up under
  existing ticket locking/transaction order; no foreign key or cascade is added. No cache is
  involved.
- **New-ticket draft store**: existing JSON payload column adds `followUpOf`; old payloads without
  it decode as empty. Draft save does not read the ticket table for validation; create is the
  authoritative validation point for previous-ticket existence/non-deletion.
- **Agent/API consumers**: ticket list/deleted/create/update/status/restore responses expose only
  `followUpOf`; agents read the reference id and never receive linked ticket details. The new
  single-ticket read endpoint is the only way the UI resolves the previous ticket for display.
- **Frontend**: owns dialog stack state for the View + Follow-Up new-ticket dialog, reference row
  rendering, Home prefill, draft `followUpOf` local/server sync, previous-ticket lookup on View
  open, replacing the current View on link click, and closing both dialogs on create success.
- **Orchestration ownership and order**: ticket domain validates inputs and previous ticket then
  creates the Ticket and returns its Entry; draft domain stores/returns payload; web handlers only
  decode/forward; frontend owns dialog/session state and lookup flow. No new lock or cache.

## Testing Decisions

- Tests verify external behavior at the highest existing seams: ticket domain create/entry/read
  contracts, new-ticket draft persistence, web HTTP handlers, and frontend logic/markup behavior.
- Ticket domain seam: create with/without `followUpOf`, reject missing/deleted previous, expose
  `followUpOf` on Entry/list and not linked details, reject/ignore changes through update, preserve
  on delete/restore, chain/multiple references; prior art existing ticket create/status tests.
- Web handler seam: `POST /ticket/create` with `followUpOf` success/validation, `GET /ticket/get`
  non-deleted/deleted/missing/invalid, Entry JSON field presence and absence of linked details,
  draft save/list returning `followUpOf` and old-draft compatibility; prior art existing ticket and
  newticketedit endpoint tests.
- Frontend logic/markup seam: Follow-Up button visibility on non-deleted vs deleted tickets,
  prefill Home + normal defaults + fixed read-only reference, dialog stack/cancel behavior,
  `followUpOf` included in create payload and local/server unsaved draft payload, draft restore
  retaining reference, View `Follow-Up Of` row resolving previous via single-ticket read, link
  replacing current View when non-deleted, disabled link when deleted/unresolved, and successful
  create closing both dialogs and refreshing page 1; prior art existing frontend dialog, draft and
  view-button tests.
- Tests must fail when behavior is reverted: create/validation tests distinguish missing/deleted
  previous, entry tests assert id-only field, draft round-trip tests assert `followUpOf`, and
  frontend tests assert the Follow-Up dialog reference/prefill/close and View link states.

## Required Skills

None — AGENTS.md already requires `miso` for this repo.

## Acceptance Criteria

- [x] Ticket storage, Entry JSON and all ticket fetch responses expose `followUpOf` as the previous
      ticket id string (empty when none) with no linked ticket details anywhere.
- [x] Create accepts optional `followUpOf`, validates the previous ticket exists and is non-deleted,
      rejects invalid references with `VALIDATION_FAILED`, and stores the reference immutably.
- [x] Multiple follow-ups per ticket and follow-up chains are allowed; update cannot change
      `followUpOf`; deletion of a referenced previous ticket succeeds and keeps references intact.
- [x] Single-ticket read by id returns non-deleted or deleted Entries, returns `TICKET_NOT_FOUND`
      for unknown ids and validation failure for blank/invalid ids.
- [x] New-ticket drafts save, list and restore optional `followUpOf`, old drafts without it remain
      valid, and draft eligibility is unchanged.
- [x] All non-deleted ticket View dialogs show a `Follow-Up` button; deleted tickets hide it.
- [x] Follow-Up opens the new-ticket dialog above View with Home prefilled from the previous
      ticket, normal Title/Status/Description/images defaults, and a fixed read-only `Follow-Up Of`
      reference; cancelling returns to View and normal New Ticket has no reference.
- [x] Successful follow-up create sends `followUpOf`, closes both dialogs and refreshes list page 1;
      failed create keeps both dialogs open and shows the error.
- [x] A follow-up ticket's View dialog shows `Follow-Up Of` resolved through the single-ticket read;
      clicking opens the previous View replacing current when non-deleted, and the link is disabled
      with the reference still visible when deleted or unresolved.
- [x] Restoring a deleted previous ticket makes the link usable on the next View open; restoring a
      draft with a since-deleted reference degrades cleanly.
- [x] Glossary includes Follow-Up Ticket and Previous Ticket; Go tests, frontend tests and
      repository checks pass.

## Out of Scope

- Listing a ticket's follow-up tickets inside the previous ticket's View dialog.
- Editing, clearing or changing `followUpOf` after creation.
- Selecting or changing the previous ticket from the new-ticket dialog.
- Blocking deletion of tickets that have follow-ups or adding cascades/constraints.
- Follow-up creation from deleted tickets or from table-row quick actions.
- Multi-ticket spawn/batch behavior, search/filtering by follow-up, or cloning previous title,
  description or images.
- Migrating or rewriting old local/server drafts beyond tolerating a missing `followUpOf` field.

## Further Notes

The integration branch and spec are cut from `main`. This feature follows the ticketless-spec
small-change path: no `.scratch/issues/` tickets are created. The glossary records Follow-Up Ticket
and Previous Ticket; no ADR is needed.
