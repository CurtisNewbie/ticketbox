**Status:** done

## Problem Statement

After the Home Option actions moved into the top-right hover menu, Delete still sits beside Copy and
Edit in that quick menu. Delete is a destructive, rarely used action and belongs with editing the
Home Option rather than beside everyday actions.

## Solution

Rename the quick menu to everyday actions only: Copy and Edit. Move Delete into the Edit Home
dialog footer as a left-aligned danger button shown only when editing an existing Home Option. Keep
the existing delete confirmation; cancelling it returns to the Edit dialog with fields intact, and
confirming deletes the Home Option, closes the Edit dialog and refreshes the Homes list and Home
filter options.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user opening the top-right Home Option Actions menu, I want to see only Copy and Edit, so
   the destructive action is not next to everyday actions.
2. As a user editing a Home Option, I want a Delete button in the Edit Home dialog, so deletion is
   found where the Home Option is managed.
3. As a user adding or copying a Home Option, I want no Delete button in the Add Home dialog, so I
   cannot try to delete a Home Option that does not exist yet.
4. As a user, I want Delete styled as a destructive danger action, so I recognise its consequence.
5. As a user, I want Delete placed on the left of the Edit dialog footer with Cancel and Save on the
   right, so it stays separated from the safe actions and the footer keeps consistent spacing.
6. As a user, I want clicking Delete to open the existing Home Option delete confirmation, so I
   cannot delete by a single accidental click.
7. As a user, I want cancelling that confirmation to return to the Edit Home dialog with my
   entered fields intact, so I can continue editing or dismiss the dialog normally.
8. As a user, I want confirming deletion to delete the Home Option, close the Edit dialog and
   refresh the Homes list, so no stale deleted entry or dialog remains.
9. As a user, I want a failed delete to show the existing error and keep the Edit dialog open, so I
   can retry or correct the issue.
10. As a user, I want Delete, Cancel and Save disabled while a Home Option action is pending, so I
    cannot double-submit or act on stale state.
11. As a user, I want the Edit dialog to stay protected from closing while its action is pending,
    matching existing dialog behaviour.
12. As a keyboard user, I want Delete reachable in the Edit dialog with the repository's
    focus-visible outline, so I can delete without a mouse.
13. As a screen reader user, I want the Delete button to have the clear accessible label `Delete`,
    so its action is announced.
14. As a user, I want Copy and Edit in the top-right menu to keep their current behaviour and
    order, so nothing else changes.
15. As a user, I want the top-right trigger reveal, menu lifecycle, single-open rule, Escape focus
    restoration and touch visibility unchanged, so the previous improvement still works.
16. As a user, I want New Chat to stay visible and behave as before, so the Home Option row or card
    keeps its primary action.
17. As a user, I want the empty Homes state and all other Homes controls unchanged, so this
    change stays limited to Delete's placement.
18. As a user, I want the Home filter options to refresh after deletion, so the renamed/deleted
    Home Option does not linger in autocomplete.
19. As a user, I want the Add/Copy dialog footer to keep Cancel and Add/Save only, so its flow
    stays unchanged.
20. As a user, I want no backend, API, schema or configuration changes, so existing Home Option
    data and deletion behaviour remain compatible.

## Implementation Decisions

- Scope: Homes tab Home Option entries and the Home Option Add/Edit dialog only.
- Top-right Home Option Actions menu: render only `Copy` and `Edit`, in that order. Remove `Delete`
  from this menu. Trigger icon, reveal on hover/focus, touch visibility, menu positioning, keyboard
  behaviour, single-open rule, close triggers and focus restoration stay as they are.
- Edit Home dialog footer: add a `Delete` button with destructive/danger styling on the left side of
  the footer, with Cancel and Save on the right, preserving the dialog footer's existing gap and
  alignment conventions. The button is a non-submit button, has the accessible label `Delete`, and
  shows the repository's focus-visible outline.
- Delete visibility: show the Edit dialog Delete button only when editing an existing Home Option.
  Hide it in Add Home and Copy-prefilled Add Home modes; the Add/Copy footer stays Cancel + Add/Save
  only.
- Delete flow: activating the Edit dialog Delete button runs the existing Home Option delete
  confirmation for the edited entry. Cancelling the confirmation closes only the confirmation and
  returns to the Edit Home dialog with the user's entered field values intact. Confirming deletes
  the Home Option through the existing delete operation, closes the Edit Home dialog on success,
  and refreshes the Home Option list and Home filter options. On failure, the existing error
  presentation is used and the Edit dialog remains open.
- Pending state: while a Home Option action is pending, the Edit dialog Delete button joins Cancel,
  Save and the Add button as disabled controls; the existing pending guard around confirmation and
  the delete request remains. The dialog's existing pending cancel/close blocking behaviour is
  preserved.
- Unchanged: Copy and Edit behaviour, New Chat visibility and pending behaviour, empty state,
  trigger and menu lifecycle, Add/Copy dialog contents, and all other Homes tab and other-tab
  controls.
- No backend API, schema or configuration changes.

## Testing Decisions

- A good test verifies user-observable Homes tab and dialog behaviour through the existing
  frontend seams: which menu items exist, which controls the dialog renders in each mode, the
  Delete confirmation/cancel/confirm flow and pending states. It avoids testing private
  implementation details beyond the static markup/CSS contracts the repository already asserts.
- Modules covered: embedded Homes tab frontend — Home Option action menu rendering, Home Option
  Add/Edit dialog rendering and Delete flow, and static markup/CSS contracts for the footer button
  and danger styling — plus any pure frontend logic helper introduced for dialog mode state.
- Seams:
  1. Home Option Actions menu seam: fake-DOM rendering tests verify the menu contains only `Copy`
     and `Edit` and that trigger/menu lifecycle behaviour stays intact. Catches leftover `Delete`
     menu item and menu regressions; misses rendered pixel layout.
  2. Edit dialog mode/footer seam: fake-DOM and markup tests render Edit, Add and Copy modes and
     verify Delete appears only in Edit mode with danger styling, correct footer placement and
     pending disablement. Catches wrong-mode visibility, missing pending guard and layout-contract
     regressions; misses actual rendered spacing.
  3. Delete flow seam: fake-DOM/VM tests invoke Delete from the Edit dialog, verify the existing
     confirmation opens, Cancel returns to the Edit dialog with field values intact, Confirm deletes
     the entry, closes the Edit dialog and refreshes the list/filter options, and failure keeps the
     dialog open with the error shown. Catches wiring, dialog lifecycle and refresh regressions;
     misses real focus rendering.
  4. Static CSS/markup contract seam: existing structural assertions verify the footer control
     placement/gap conventions, danger class, trigger/menu contracts and unchanged Add/Copy footer.
     Catches static contract drift.
- Prior art: existing frontend tests for Home Option action menu, Home Option Add/Edit dialog,
  confirmation dialog flows and Home Option table/card rendering.
- A real browser check is not the default; ask the user before opening one if rendered spacing
  cannot be settled otherwise. Run the relevant Node frontend tests and static checks during
  implementation, with the full repository gate run in the integration worktree before merge.
- These seams are proposed for confirmation before implementation starts.

## Required Skills

None — AGENTS.md already covers the repository's required skills.

## Acceptance Criteria

- [x] The top-right Home Option Actions menu shows only `Copy` and `Edit`; Delete is no longer in
      that menu.
- [x] The Edit Home dialog footer shows a left-aligned `Delete` danger button for existing Home
      Options only; Add Home and Copy-prefilled Add Home show no Delete button.
- [x] Dialog footer spacing/alignment preserves the repository's button-gap convention.
- [x] Activating Delete opens the existing delete confirmation; cancelling returns to the Edit Home
      dialog with entered fields intact.
- [x] Confirming delete deletes the Home Option, closes the Edit Home dialog and refreshes the Home
      Option list and Home filter options; failure shows the existing error and keeps the dialog
      open.
- [x] Delete, Cancel and Save and the Add control are disabled while a Home Option action is
      pending, and existing dialog pending-close protection remains.
- [x] Delete is keyboard reachable with focus-visible styling and accessible label `Delete`.
- [x] Trigger reveal, menu lifecycle, Copy/Edit behaviour, New Chat, empty state and Add/Copy
      dialog behaviour remain unchanged.
- [x] No backend API, schema or configuration changes.
- [x] Relevant frontend tests and repo checks pass.

## Out of Scope

- Changing Delete semantics, confirmation wording or backend deletion behaviour.
- Keeping Delete in the top-right hover menu.
- Changing the top-right trigger/menu reveal or positioning behaviour, New Chat, empty state, or
  other Homes/other-tab controls.
- Backend API, schema or configuration changes.

## Further Notes

- Follow-up to the shipped `homes-page-actions` change on `main`; ticketless spec with no
  implementation tickets and no ticketbox ticket.
- No data shapes, interfaces, configuration or external boundaries change, so the technical half
  of the spec template is not applicable.
- No new glossary term or ADR is required.
