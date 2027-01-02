**Status:** done

## Problem Statement

In the Edit Ticket dialog, changing Status (or clicking Ready) immediately opens a Change status
confirmation and sends the status move to the server as soon as it is confirmed, before the user
clicks Save. If the ticket has no text or image edits, the dialog then closes immediately. This
prevents combining a Status change with Title, Home, Description, Recurrence or Image edits in one
save, and a Followed/Done/Closed ticket's status move runs separately from Save even though the
user expects Save to be the single commit point in the dialog.

## Solution

Make Edit Ticket's Status select stage the chosen Status locally, just like the other fields:
picking a new Status (or clicking Ready, which stages Ready) sends no request and opens no popup.
Save is the single commit point for the dialog:

- A Status-only change (including on read-only Followed, Done or Closed tickets, where Save now
  appears once Status differs) goes straight to Save and shows the Change status confirmation
  (with the remark box for Followed and Done) when Save is clicked. Confirm sends the status move;
  Cancel keeps the staged Status unsaved and the dialog open.
- Field/image edits go through Review Changes as today. When Status also differs, Review Changes
  shows a Status line alongside the field diffs, and confirming Review Save runs the Change status
  confirmation, then updates the fields first and moves Status second, closing the dialog once
  both succeed.
- Staged Status is remembered in a browser-local draft (never sent to the server edit-draft
  backup), so closing the dialog without Save and reopening shows the Unsaved edit chip, whose
  Resume restores the staged Status and whose Discard clears it.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user editing a Ticket, I want picking a new Status in Edit Ticket not to contact
   the server immediately, so that I can review and commit it together with my other changes.
2. As a ticketbox user editing a Ticket, I want picking a new Status not to open a confirmation
   popup at selection time, so that changing the dropdown feels like editing a form field.
3. As a ticketbox user editing a Ticket, I want a changed Status to mark the dialog as having
   unsaved changes and show Save, so that I know Save will commit it.
4. As a ticketbox user viewing a read-only Ticket (Followed, Done or Closed), I want Save to appear
   when I pick a legal next Status even though the other fields are read-only and unchanged, so
   that I can commit a status move from Save there too.
5. As a ticketbox user with only a Status change staged, I want Save to skip Review Changes and
   open the Change status confirmation directly, so that a pure status move takes no detour
   through a field diff.
6. As a ticketbox user with a Followed or Done target staged, I want the Change status
   confirmation shown on Save to include the optional remark box as today, so that I can record
   the remark when the status move is committed.
7. As a ticketbox user confirming a staged Status move on Save, I want the existing Change status
   confirmation wording and optional remark behaviour preserved, so that moving Status still
   matches what I know.
8. As a ticketbox user cancelling the Change status confirmation on Save, I want no status or
   field request sent and my staged Status kept in the select, so that I can adjust and try again.
9. As a ticketbox user cancelling the Change status confirmation during Review Changes, I want
   to stay in Review Changes with my staged Status and field edits intact, so that I can either
   cancel review or confirm review again.
10. As a ticketbox user changing both fields/images and Status, I want Review Changes to show
    the Status change (old label to new label) together with the field diffs, so that I review
    everything that Save will send.
11. As a ticketbox user saving both field edits and a Status change, I want the field update sent
    before the status move, so that moving a Ticket to Followed, Done or Closed never freezes the
    Ticket before its field edits are saved.
12. As a ticketbox user whose combined field update succeeds but status move fails, I want the
    dialog to stay open showing the server error, with the saved fields as the new baseline and my
    target Status still staged when still legal, so that I do not re-post saved field edits and
    can retry the status move.
13. As a ticketbox user whose Status-only move fails on Save, I want the dialog to stay open
    showing the server error with my target Status still staged, so that I can retry without
    re-picking it.
14. As a ticketbox user whose field update fails in a combined save, I want no status move sent
    and my typed fields and staged Status kept in normal edit view with the error shown, so that
    no partial status change happens behind my back.
15. As a ticketbox user whose Save succeeds, I want the dialog to close and its local unsaved
    drafts (field draft and staged Status draft) cleared as today, so that reopening shows clean
    server state.
16. As a ticketbox user on a Draft Ticket, I want the footer Ready button to stage Ready in the
    Status select rather than moving immediately, so that Ready follows the same Save rule as
    the Status select.
17. As a ticketbox user who staged Ready (or another non-draft Status), I want the footer Ready
    button hidden once the staged Status is no longer draft, so that Ready is not a dead control.
18. As a ticketbox user with unsaved field/image edits and unchanged Status, I want Show Diff and
    Review Changes to behave as today, so that text and image review is not regressed by the
    Status change.
19. As a ticketbox user with only a Status change staged, I want the Show Diff toggle to stay
    hidden, so that no field diff toggle appears for a change the live diff pane does not show.
20. As a ticketbox user who closes Edit Ticket without clicking Save while a Status change is
    staged, I want that staged Status remembered in this browser so that reopening the Ticket
    offers it again, so that an accidental close does not lose my intended Status change.
21. As a ticketbox user reopening Edit Ticket with a remembered staged Status, I want the Status
    select to start at the server's current Status and an Unsaved edit chip to appear (including
    on read-only tickets), so that nothing is silently pre-staged before I choose Resume.
22. As a ticketbox user clicking Resume on that Unsaved edit chip, I want the staged Status
    applied to the Status select (and stored field edits applied when a field draft also exists),
    so that Resume restores everything remembered for this Ticket.
23. As a ticketbox user with only a staged Status draft, I want Resume to leave the dialog's
    current field inputs untouched, so that Resume never blanks or overwrites field values that
    were not part of a field draft.
24. As a ticketbox user clicking Discard on a staged Status draft, I want the staged Status draft
    cleared and the Status select returned to the Ticket's current Status, without any call to
    the server edit-draft endpoint when there is no field draft, so that Discard never touches
    unrelated server drafts.
25. As a ticketbox user whose Ticket changed Status elsewhere so a remembered staged Status is no
    longer a legal next Status (or already equals the current Status), I want the stale staged
    Status draft dropped and ignored, so that Save never offers an illegal transition.
26. As a ticketbox user clicking Save or Ready repeatedly while a status confirmation or request
    is in flight, I want the action controls guarded and disabled, so that duplicate status or
    field requests are never sent.
27. As a ticketbox user using New Ticket or View Ticket, I want those dialogs unchanged, so that
    this change stays scoped to Edit Ticket.

## Implementation Decisions

- Scope is the embedded frontend Edit Ticket flow only. Go code, HTTP API handlers/DTOs, database
  schema, configuration, `misoapi` output and New Ticket / View Ticket behaviour are unchanged.
- Status selection no longer calls the immediate status-change path. The existing immediate
  status-change handler shared by Status select change and Ready click is retired (no callers
  remain) and removed, along with the pure `statusChangeOutcome` helper whose close/stay-on-
  immediate-status-change contract it implemented. Its unit tests are replaced by tests of the
  deferred save flow.
- Field dirty state and staged Status dirty state are tracked separately:
  - Field dirty state keeps its current meaning (Title, Home, Description, Prioritized,
    Recurrence or staged images differ from the opened Ticket's saved baseline), computed from
    the form fields and images only.
  - Staged Status is the current value of the Edit Status select. It is dirty when it differs
    from the opened Ticket's `status`. Select options continue to be built from
    `[status].concat(nextStatuses)` so any differing value is a server-declared legal target.
- The pure save-button and save-action decisions are extended for staged Status:
  - Save button is visible outside Review Changes when there is field dirty state on an editable
    Ticket OR staged Status is dirty (regardless of `editable`). It is hidden in Review Changes
    (Review Changes uses its own Review Save button) and disabled while image uploads are
    pending or a save/action is in flight.
  - Save action decision: returns `ignore` when a save/action is pending; outside review returns
    `review` when field dirty state applies to an editable Ticket, else `save` when staged Status
    is dirty, else `noop`; inside review returns `save`.
  - Header Unsaved badge shows when field dirty state applies (editable Ticket) or staged Status
    is dirty.
  - Show Diff toggle and live diff pane keep their existing field/image-only rule; staged Status
    alone never shows Show Diff and does not render a Status row in the live diff pane.
- Status select change (via the Status select's own `change` listener, replacing its current
  immediate status-change call, while the Edit form's `input` listener keeps ignoring it) and
  Ready click share one staging routine:
  - Ready click sets the Status select value to `ready` and runs the same staging update; it
    opens no confirm dialog and sends no request.
  - The staging update refreshes Save visibility/disabled state, header Unsaved badge, Show Diff
    availability (for field changes) and Ready button visibility, and writes or clears the
    browser-local staged Status draft immediately (no debounce needed for this small write).
  - Ready button visibility passes the staged Status (select value) into the existing
    `readyButtonVisible` rule, so Ready shows only for an editable draft whose staged Status is
    `draft` and whose `nextStatuses` offers `ready` outside review; once staged Status is anything
    other than `draft`, Ready hides.
  - Staging Status does not schedule or dirty the field/image edit-draft autosave timer and does
    not mark field dirty state.
- Save execution order and orchestration owner: the Edit dialog's Save flow in the embedded page
  owns orchestration (client-side only; no server lock, transaction or cache is added — each
  HTTP write remains its own server transaction as today). Order:
  1. Guard against re-entry when a save or view action is already pending; honour existing
     image-upload pending and (for field saves on editable Tickets) Home pick and Recurrence
     validation checks.
  2. Decide by pure save action:
     - `noop` / `ignore`: return without side effects.
     - `review`: enter Review Changes as today. When staged Status is dirty, render a Status line
       showing `<current statusLabel> → <target statusLabel>` (labels resolved through the
       server's status label mapping as today) above the field diff sections in the review pane;
       omit it when staged Status is not dirty. Return without sending requests; Review Save
       re-enters Save from the review state.
     - `save`: run the commit sequence below.
  3. Commit sequence:
     - When staged Status is dirty, first await the existing Change status confirmation with
       `title` `Change status`, button label `Change`, non-danger styling, and remark field shown
       iff `targetTakesRemark(target)` (unchanged server-driven remark flag). Message text stays
       verbatim today's two strings:
       - remark target: `Change the status of "<ticket title>" to <label>? Add a remark, or leave it empty.`
       - other target: `Change the status of "<ticket title>" to <label>?`
       Set the in-flight guard before awaiting the confirmation so controls stay disabled and
       Escape on Edit cannot dismiss the dialog mid-flow.
       On Cancel (or confirm dialog close resolving false): release the in-flight guard, send no
       requests, keep staged Status selected and stored draft intact, keep Review Changes on if
       the flow started from Review Save, and return.
     - When confirmed (or when `!statusDirty` field-only save), run writes in order:
       a. Field update first, only when `openedTicket.editable` and field dirty state is true:
          POST `/ticket/update` with today's exact payload keys and transformations
          (`wrapDescription`, staged `imageIds`, Home committed value, Prioritized, Recurrence
          fields). On failure: leave Review Changes, release in-flight guard, show the error in
          Edit's error line, keep typed field values and staged Status select value untouched, do
          NOT call `/ticket/status`, return.
       b. Status move second, only when staged Status is dirty and was confirmed: POST
          `/ticket/status` with `{ id, status: target, remark }` (`remark` read from the confirm
          remark textarea for remark targets after Confirm, otherwise empty string).
     - On full success (status-only, field-only, or both): use the last successful response
       entry as the refreshed Ticket; clear diff/review state, refresh the list as today,
       discard stored field draft (including its existing server deletion) and stored staged
       Status draft for this Ticket, and close Edit dialog.
- Failure and partial success of `/ticket/status`:
  - Status-only failure (no field write ran): stay in normal edit view with dialog open, keep the
    target selected if still in `openedTicket.nextStatuses` (otherwise select server `status`
    and clear stored staged Status draft), persist stored staged Status draft to match, refresh
    Save/Ready/Unsaved UI, and show the error in Edit's error line. Release in-flight guard so
    Save is enabled again for retry.
  - Failure after `/ticket/update` succeeded: refresh list and discard the stored field draft
    (the fields are already saved on the server, so the local/server field draft is stale);
    re-render Edit from the returned field-update entry (resetting field/image baselines and
    inputs to the saved values so line-wrapping or image normalization does not leave phantom
    field dirty state) while leaving Review Changes; then if `target` is in the updated entry's
    `nextStatuses`, set Status select back to `target` and persist its staged Status draft,
    else leave select on updated `status` and clear staged Status draft; refresh Save/Ready/
    Unsaved UI and show the status error in Edit's error line. Release in-flight guard.
- In-flight guard: use the existing view-action pending setter (which already disables Status
  select, Delete, Ready, Edit Close, View Close/Spawn and row buttons, and feeds
  `dialogBlocksCancel` for `edit-dialog`) together with `ticketSavePending` for Save and Review
  Save disabling, also disabling Review Cancel and the form controls while requests run, and
  restoring them in `finally` (re-running Save visibility/disabled sync so visibility, not just
  disabled state, matches post-request dirty state).
- Edit Ticket form submit (`#t-edit-form`) and Review Save click keep routing into the same Save
  function. Remove the early return that rejects non-editable tickets unconditionally: a
  non-editable Ticket is allowed to run Save when staged Status is dirty (field write step is
  skipped for it). Field-only Home/Recurrence validation only applies when field write step will
  run. Native `required` constraint validation on disabled read-only inputs does not block form
  submit.
- Browser-local staged Status draft (separate from synced field edit drafts so server draft sync
  never overwrites or uploads it):
  - Stored in `window.localStorage` under its own key prefix `ticketbox.ticket-status-edit.` plus
    the Ticket's record id (`ticket.id`), one entry per Ticket record id, never sent to or merged
    from `/edit-draft/*`.
  - Value JSON fields: `ticketId` (string, Ticket record id), `status` (string target Status
    value), `editedAt` (number, epoch ms). Overwritten on new staged Status change; removed when
    select returns to `openedTicket.status`.
  - Validated on read against `openedTicket`: dropped from storage and treated as absent when
    unparsable, wrong shape/types, `ticketId` mismatch, `status === ticket.status`, or `status`
    not in `ticket.nextStatuses`.
  - `openEdit` does not auto-apply staged Status: select starts at server `ticket.status`.
    `renderTicketEditChip` shows the existing Unsaved edit chip when either an editable field
    draft exists (today's rule) or a valid staged Status draft exists for `openedTicket` (works
    for read-only tickets too). Chip age uses the newest `editedAt` among the present drafts;
    the chip's "Saved locally, not backed up" indicator is shown when field draft `dirty` is
    true or a staged Status draft is present (staged Status is never backed up to the server).
  - `resumeTicketEdit`: applies stored field draft to field inputs/images only when a field
    draft exists; applies stored staged Status draft to Status select when valid; refreshes
    Save, Unsaved badge, Show Diff, Ready and chip UI. Never blanks fields on a status-only draft.
  - `discardTicketEdit`: when a field draft exists, keeps today's confirm dialog and server/local
    field-draft deletion, and also clears stored staged Status draft; when only a staged Status
    draft exists, clears stored staged Status draft immediately with no confirm dialog and no
    `/edit-draft/*` request (mirroring today's no-local-field-draft branch). Both branches reset
    dialog fields (field reset extended to reset Status select to `openedTicket.status` and
    refresh Save/Unsaved/Ready/Diff UI).
  - `discardTicketEditForTicket` (already called on Save success, Delete success and Restore
    success) also removes the stored staged Status draft for that Ticket.
  - Existing synced field edit-draft storage (`ticketbox.ticket-edit.` prefix), server
    `/edit-draft/*` payloads and `EnsureEditable` sync rules are untouched.

## Contracts

### Data

No database table, column or server-stored payload changes. One browser `localStorage` entry per
Ticket record id is added:

| Key pattern | Value field | Type | Nullability / default | Rule and cardinality |
|---|---|---|---|---|
| `ticketbox.ticket-status-edit.<ticketRecordId>` | (whole value) | JSON object string | absent when no staged Status draft | At most **one** stored staged Status draft per Ticket record id; uniqueness enforced by keying on `ticket.id`. Never uploaded to `/edit-draft/*`. |
| same | `ticketId` | string | required; mismatch drops entry | Equals `ticket.id` (Ticket record id). |
| same | `status` | string | required; not equal to current `status` and in `nextStatuses`, else entry dropped | Target Status value (`ready`, `followed`, `done`, `closed`, `draft` as offered by `nextStatuses`). |
| same | `editedAt` | number | required (epoch ms) | Drives chip age. |

Existing field edit-draft localStorage entries (`ticketbox.ticket-edit.<recordId>`) and their
server payload keep their exact current shapes — `status` is deliberately NOT added to them.

### Interfaces

No new or changed HTTP endpoints, request DTOs, response DTOs or failure codes. Edit Save composes
existing endpoints in order:

| Endpoint | When called during Edit Save | Request body | Failure codes surfaced today (unchanged handling via `requestData` error message) |
|---|---|---|---|
| `POST /ticket/update` | Only when `openedTicket.editable` and field dirty state is true, before `/ticket/status` | Unchanged: `id`, `title`, `home`, `description` (`wrapDescription`), `imageIds`, `prioritized`, `recurrence`, `recurrenceWeekday`, `recurrenceMonthDay`, `recurrenceStartTime`, `recurrenceEndTime` | `VALIDATION_FAILED`, `TICKET_READ_ONLY`, `TICKET_NOT_FOUND` (and existing image/Home validation codes returned by backend) |
| `POST /ticket/status` | Only when staged Status is dirty and user confirmed Change status dialog | `{ id: ticket.id, status: target, remark }` — `remark` non-empty only from confirm box when `targetTakesRemark(target)` | `INVALID_TRANSITION`, `TICKET_READ_ONLY`, `TICKET_NOT_FOUND`, `VALIDATION_FAILED` |

`remark` is optional for `followed` and `done` (empty string allowed by backend `Transition`),
matching today's confirm box wording.

### Config

N/A — no configuration key changes.

## Invariants

- Selecting a value in Edit Status select or clicking Ready never calls `/ticket/status` and never
  opens a dialog or toast; only Save (after Change status confirmation when Status changed) calls
  `/ticket/status`.
- When both `/ticket/update` and `/ticket/status` are needed in one Save, `/ticket/update` is sent
  and must succeed before `/ticket/status` is sent. A failed `/ticket/update` never sends
  `/ticket/status`.
- Non-editable Tickets (`editable === false`) never send `/ticket/update` from Edit Save.
- Cancel of the Change status confirmation sends zero write requests (`/ticket/update` and
  `/ticket/status` both skipped) and leaves staged Status dirty and open in the dialog.
- Save and Ready and Status select and Edit Close and Delete controls are guarded against
  concurrent activation while a confirmation or save request is in flight.
- Staged Status drafts live only in browser `localStorage` under `ticketbox.ticket-status-edit.`;
  `/edit-draft/*` requests and payloads never carry staged Status, and server draft merges never
  overwrite or delete a staged Status draft.
- Status draft Resume never mutates field inputs/images when no field draft exists; status-only
  Discard never calls `/edit-draft/*`.
- Live Show Diff toggle and diff pane content stay field/image-only; Review Changes includes the
  Status line iff staged Status differs from `openedTicket.status`.
- New Ticket dialog Status handling and View Ticket dialog stay unchanged; backend Go code,
  schema, config and `misoapi` output stay unchanged.

## States and failure

Edit dialog Save states (derived from existing state, not a new stored state machine):

- Clean (`!fieldDirty && !statusDirty`, outside review): Save hidden; form submit is noop.
- Field/image dirty only (`fieldDirty && !statusDirty` on editable Ticket): Save shown; Save enters
  Review Changes (existing field/image diffs, no Status line); Review Save sends `/ticket/update`
  only and closes dialog on success, leaving dialog open with error on failure — unchanged.
- Status dirty only (`statusDirty && !fieldDirty` or read-only Ticket): Save shown, Show Diff
  hidden; Save opens Change status confirm. Cancel → stay in current view (normal edit), select
  keeps staged Status, no requests. Confirm → send `/ticket/status` only; success → clear drafts,
  refresh list, close dialog; failure → stay open with error and staged target kept when legal.
- Both dirty (editable Ticket): Save shown; Save enters Review Changes with Status line plus field
  diffs. Review Save opens Change status confirm. Cancel → stay in Review Changes, no requests,
  both field and staged Status edits kept. Confirm → `/ticket/update` then `/ticket/status`:
  - both succeed → clear drafts, refresh list, close dialog;
  - `/ticket/update` fails → return to normal edit view, no `/ticket/status`, typed fields and
    staged select value kept, error shown;
  - `/ticket/update` succeeds and `/ticket/status` fails → list refreshed, field baseline reset
    to saved entry, Review Changes exited, dialog stays open with error, target Status re-selected
    if still legal in `nextStatuses` (else server status and draft dropped).

Terminal dialog exits on Save are only full success (dialog closes, drafts cleared). Pending state
disables controls and blocks Escape dismissal via existing `dialogBlocksCancel`. No retries are
scheduled automatically; retry is user clicking Save again.

## Boundaries

- **Ticket box backend HTTP API**: frontend only consumes existing `POST /ticket/update` and
  `POST /ticket/status`. Each call is an independent server transaction; there is no cross-call
  server transaction or rollback, which is why `/ticket/update` runs first and partial failure
  keeps the dialog open with updated baseline and visible error. Idempotency/retry boundary:
  automatic retries are not performed; user-initiated retry after partial failure only re-sends
  still-dirty parts (`/ticket/status` only when field baseline already matches).
- **Server edit-draft endpoints (`/edit-draft/*`)**: unchanged owner and contract. Frontend field
  drafts continue to read/write them as today. Staged Status drafts never cross this boundary
  (browser `localStorage` only), so server `EnsureEditable` rejection of read-only drafts never
  blocks staged Status persistence and server draft merges never clobber it.
- **Browser `localStorage`**: frontend writes, reads and deletes keys under the new
  `ticketbox.ticket-status-edit.` prefix synchronously with `try/catch` error logging consistent
  with existing `storageGet`/`storageSet`/`storageRemove` helpers (quota/unavailable storage
  degrades to in-dialog staged Status only, never throwing into Save or select handlers).
- **Ticket lifecycle changes by agents or other tabs**: `nextStatuses` and `status` from the last
  loaded/rendered Ticket entry govern option list and stored draft validity; stale stored staged
  Status is dropped on read when no longer a legal next Status or already current.

## Testing Decisions

Tests verify observable behaviour through public seams, not private variable names. No Go tests
are needed because no Go code or API contract changes. Prior art is the existing Node frontend
suite's pure `TicketboxTicketLogic` tests and its VM harness tests that extract embedded page
functions (like `openEdit`, form input handlers and confirm-driven actions) with mocked DOM
nodes, `localStorage`, `requestData`/`fetch` and `askConfirm`, plus static markup assertions and
the repository's final gate script.

Pre-agreed test seams (confirmed with user at lane choice):

- **Pure ticket UI logic (`TicketboxTicketLogic`)**: updated `saveButtonVisible` and `saveAction`
  rules across editable vs read-only, field dirty vs status dirty combinations, review on/off and
  pending on/off; removal of `statusChangeOutcome` (its old tests removed). Also pure staged
  Status draft validation / save-plan helpers if introduced in `ticket-logic.js` (preferred home
  for testable pure decisions such as status-change request plan / partial-failure next select
  value and legality check), keeping pure branching out of DOM glue where practical.
- **Embedded Edit dialog VM/DOM harness in the existing Node frontend test suite**: extracting
  embedded functions (or evaluating the inline script with stub DOM, as existing harness tests
  do) to assert observable behavior:
  - Status select change (`change` event on `t-status-select`) and Ready click send no
    `/ticket/status` or `/ticket/update` requests and open no confirm dialog; both show Save,
    update Unsaved badge, persist staged Status draft and hide Ready when staged Status is not
    `draft`.
  - Status-only Save on Draft/Ready skips Review Changes and opens Change status confirm; on
    Followed/Done it opens Change status confirm with remark box (`confirm-remark-field`
    unhidden); plain target hides remark box; Confirm sends only `/ticket/status` with
    `{ id, status, remark }` and closes dialog on success.
  - Cancel on Change status confirm sends zero requests, keeps dialog open with staged Status
    still in select and draft stored (and stays in Review Changes when entered via Review Save).
  - Combined field + status change enters Review Changes with Status line and field diffs;
    Review Save + confirm sends `/ticket/update` before `/ticket/status` (assert call order and
    payloads) and closes on full success with local status draft and field draft removed.
  - `/ticket/update` failure sends no `/ticket/status` and keeps dialog open with typed fields and
    staged select value; `/ticket/status` failure (status-only and post-update) keeps dialog open
    with error, updates field baseline after partial update, and keeps or drops staged target per
    `nextStatuses` legality.
  - Read-only Ticket (e.g. `followed` with `nextStatuses` `['done','ready','draft','closed']` and
    `editable: false`): staging Status shows Save and hides it when reverted; Save skips
    `/ticket/update` and only sends `/ticket/status`; controls disabled during pending confirm/
    request; double-submit guarded.
  - Browser-local staged Status draft: written on staging, removed on reverting select to server
    status, survives simulated close/reopen without auto-selecting on open, shows chip on
    read-only and editable tickets, Resume restores select without touching fields when no field
    draft exists, Discard clears staged draft and resets select without `/edit-draft/*` requests
    for status-only draft, stale draft for now-illegal target or equal-to-current status dropped,
    and server draft sync (`storeServerTicketEdit`/`mergeTicketEditForOpen`) does not clobber it.
  - Existing field-only save/review/diff/unsaved-chip tests updated where their assertions pinned
    Save visibility or `saveButtonVisible`/`saveAction` signatures; all unrelated tests unchanged.
- **Repository gate**: `node --test scripts/frontend-test.js` during focused loops, and
  `./scripts/check.sh` (build, Go tests, build/install checks, embedded JS syntax, status tones,
  input attributes and full frontend suite) once before commit/handover. No misoapi drift change
  expected.

Browser verification: Node VM/DOM harness plus logic tests settle the flow, payloads, ordering,
confirm dialog and draft behavior. A real browser check (isolated backend + `browse` skill per
repo `doc/agents/frontend-verification.md`) is optional and only run with user's confirmation.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repository. Workflow skills `tdd`
and `code-review` are owned by the dev-flow lane.

## Acceptance Criteria

- [x] Changing Edit Status select or clicking Ready sends no request and opens no popup; it only
      stages the target Status locally.
- [x] Ready button stages `ready` into Status select and is hidden once staged Status is not
      `draft`; staged Status never makes Ready appear when `nextStatuses` lacks `ready` or Ticket
      is not editable.
- [x] Save appears whenever staged Status differs from server `status`, including on read-only
      Followed/Done/Closed tickets, and header Unsaved badge shows for staged Status too.
- [x] Status-only Save skips Review Changes and Show Diff, opens Change status confirm (with
      remark box only for remark-taking targets, exact existing message strings), sends only
      `/ticket/status` on Confirm and closes dialog on success.
- [x] Cancel on Change status confirm sends no requests, keeps dialog open with staged Status
      unsaved, and stays in Review Changes if entered from Review Save.
- [x] Combined field + status change shows Review Changes with a Status line (`old label → new
      label`) and field diffs; confirming Review Save and Change status sends `/ticket/update`
      before `/ticket/status` and closes on full success.
- [x] `/ticket/update` failure never sends `/ticket/status` and keeps typed fields and staged
      Status in normal edit view with error; `/ticket/status` failure keeps dialog open with
      error, preserves saved field baseline (after partial update) and re-selects staged target
      when still in `nextStatuses`.
- [x] Staged Status persists in browser-only `localStorage` (`ticketbox.ticket-status-edit.`
      prefix), never touches `/edit-draft/*`, does not auto-select on reopen, shows Unsaved edit
      chip (including on read-only tickets), Resume restores it without touching fields when no
      field draft exists, Discard clears it without server draft calls when no field draft
      exists, and stale entries are dropped.
- [x] In-flight pending state disables Status select, Save/Review Save, Ready, Close/Review
      Cancel and Delete and blocks duplicate submissions; storage errors never break select or
      Save handlers.
- [x] Immediate status-change path and `statusChangeOutcome` (plus its obsolete tests) removed;
      no dead references remain.
- [x] New Ticket Status flow, View Ticket, backend Go code, API DTOs, schema, config and `misoapi`
      output unchanged.
- [x] `node --test scripts/frontend-test.js` and `./scripts/check.sh` pass.

## Out of Scope

- Any Go backend, API contract, database schema, `misoapi` or configuration change.
- Combining `/ticket/update` and `/ticket/status` into one backend endpoint or server transaction.
- Syncing staged Status drafts across browsers or through `/edit-draft/*` server backup.
- Changing New Ticket Status dropdown or create flow, View Ticket dialog, table/board actions or
  Worker spawn/claim transitions.
- Adding Status rows to the live Show Diff pane, or drag-and-drop status moves on the board.
- Automatic rollback of a succeeded `/ticket/update` when a subsequent `/ticket/status` fails.

## Further Notes

Shipped specs covering the previous immediate Edit Status behaviour (such as the View/Edit UI
revisions and table Ready/status-close specs) remain frozen; this change lives in its own record.
In this Ticketbox Worker session, implementation commits on branch `ticket-8MD9HARY` in the
Worker worktree (cut from `main` tip), per the Worker's explicit branch instructions, rather than
a separate `-integration` branch/worktree.
