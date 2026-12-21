**Status:** done

## Problem Statement

Every comment row in the ticket detail view shows its Edit and Delete buttons all the time. The
buttons repeat on every comment, add visual clutter to the comments panel, and make the comments
harder to scan. The user wants the row to stay clean until they act on it.

## Solution

Each comment row shows a three-dot icon only when the row is hovered or focused, and always on
devices without hover (touch). Clicking the icon reveals the existing Edit and Delete buttons
inline for that comment. The icon stays as a toggle while the actions are open. Only one comment's
actions are open at a time; clicking the icon again, clicking outside, or pressing Escape closes
them. Edit and Delete keep their current behaviour, including the edit form, delete confirmation,
and read-only treatment on deleted tickets.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user, I want the Edit and Delete buttons hidden while a comment is idle, so that the
   comments panel is clean and easy to scan.
2. As a user, I want a three-dot icon to appear when I hover a comment row, so that I know actions
   are available for that comment.
3. As a user, I want the icon to appear with a single tap on touch devices, so that I can act on
   comments without a hover pointer.
4. As a user, I want clicking the three-dot icon to reveal Edit and Delete inline in that comment
   row, so that I do not leave the comments panel or lose my place.
5. As a user, I want the Edit button to open the existing comment edit form, so that I can edit
   the comment text and images as before.
6. As a user, I want the Delete button to open the existing confirmation dialog, so that a
   destructive action is still confirmed.
7. As a user, I want only one comment's actions open at a time, so that the panel does not fill
   with open action groups.
8. As a user, I want clicking another comment's three-dot icon to close the previously open
   actions, so that the newly chosen comment is the only one showing buttons.
9. As a user, I want clicking the open row's three-dot icon again to close its actions, so that I
   can dismiss the buttons without clicking elsewhere.
10. As a user, I want clicking outside the open actions or pressing Escape to close them, so that
    I can return to the clean view quickly.
11. As a user, I want an open comment's actions to stay open when my pointer leaves the row, so
    that the buttons do not vanish while I move toward them.
12. As a keyboard user, I want the three-dot icon reachable and operable with keyboard focus, so
    that I can reveal actions without a pointer.
13. As a keyboard user, I want a visible focus outline on the icon and buttons, so that I can see
    where focus is.
14. As a user, I want the three-dot icon hidden while a comment is in edit mode, so that the edit
    form and its Cancel and Save controls are not competing with row actions.
15. As a user, I want returning from edit mode or a refreshed comment list to start with actions
    closed, so that stale action groups do not linger.
16. As a user, I want deleted tickets to keep their comments read-only with no three-dot icon or
    Edit and Delete buttons, so that deleted tickets remain unchanged.
17. As a user, I want pending comment requests to keep disabling conflicting controls, so that
    double submit remains impossible.
18. As a user, I want the three-dot icon and revealed buttons to keep spacing and layout on narrow
    windows, so that the comment header does not collapse into one block.
19. As a user, I want the Edit and Delete buttons to keep their existing text and styling, so that
    the visible actions and their confirmation behaviour match the rest of the app.
20. As a developer, I want the change confined to the embedded frontend with no API or storage
    changes, so that clients and agents are unaffected.

## Implementation Decisions

- UI-only change to the embedded frontend: comment editing, deletion, source badges, images,
  counts, and API contracts stay as they are.
- The reveal control is an icon-only native button containing an inline horizontal three-dot SVG
  icon (`aria-hidden`). The button carries the accessible name and tooltip `Comment Actions`, and
  reflects whether its actions are open.
- The icon sits in the comment's meta header, replacing the always-present Edit and Delete buttons
  at rest.
- Clicking the icon opens that comment's actions. While open, the icon remains visible as a toggle
  and the existing `Edit` and `Delete` buttons appear inline beside it, with the existing gap
  between buttons. Clicking the icon again closes them.
- Edit and Delete keep their existing button styling: Edit is the neutral button, Delete uses the
  destructive style.
- Only one comment row can be open at a time in the ticket view. The open state is an ephemeral
  browser state, tracked by the comment's id; it is not persisted and resets when the comment list
  reloads, another ticket view opens, edit mode starts, or the dialog closes.
- Dismissal: clicking the open row's icon, clicking outside the open action group, or pressing
  Escape closes the actions. Escape closes the open actions when the view dialog is showing them;
  it must not interfere with the existing edit form or delete confirmation dialog. When focus is
  inside the open actions and Escape closes them, focus returns to the row's reveal icon.
- Hover reveal: on hover-capable pointers, the icon is hidden at rest and becomes visible when the
  whole comment row is hovered or when focus is inside the row. On devices without hover, the icon
  is always visible. The open row keeps its icon and actions visible regardless of hover state.
- While a comment is in edit mode, the row shows the edit form and no reveal icon or action buttons,
  matching the current hiding rule. After cancel or successful save, the row returns to idle with
  actions closed.
- Deleted tickets still render comments without any icon or action buttons.
- Existing pending guards remain: controls that conflict with a pending comment mutation stay
  disabled, and the reveal icon follows the same disabled sync while a comment mutation is pending.
- Clicking Delete opens the existing confirmation dialog; cancelling confirmation leaves the
  comment's actions open; a failed delete leaves the actions available to retry; a successful
  delete reloads the comment list and resets open state.
- The icon reuses the app's existing icon-button treatment (muted stroke icon, hover color,
  focus-visible outline, accessible name and native tooltip) rather than introducing a new visual
  style.
- No changes to ticket description actions, ticket list row actions, Home Options, or other
  surfaces.

## Contracts

### Data

No stored data changes. The open comment actions state holds at most one comment id, or none, in
the browser's page memory; it is never sent to the server and resets on any comment list reload.

### Interfaces

No HTTP API changes and no new request or response fields. The existing comment edit and delete
endpoints, payloads, confirmation dialog, and error handling are unchanged. The reveal control is
a native button with accessible name and tooltip `Comment Actions`, an inline decorative SVG icon,
and an expanded state that reflects whether that row's Edit and Delete buttons are shown. The
visible action buttons keep the labels `Edit` and `Delete`.

### Config

N/A — no configuration keys are added or changed.

## Invariants

- Every comment on a non-deleted ticket can still be edited and deleted from the UI through the
  existing flows; reveal adds no new permission or status rule.
- At most one comment row per ticket view shows its Edit and Delete buttons at a time.
- Keyboard and touch users can always reach the reveal control; hiding the icon for hover-capable
  pointers never removes it from the focus order or from no-hover devices.
- Comment edit, delete, confirmation, pending, unread, image, and source behaviour remains
  unchanged.
- No backend, API documentation, or agent workflow contract changes.

## States and failure

Each comment row on a non-deleted ticket is in one of these UI states:

- **Idle** — the three-dot icon is the row's only action control. On hover-capable pointers it is
  hidden until the row is hovered or focus enters the row; on no-hover devices it is always
  visible.
- **Open** — the icon is shown in its active state and the Edit and Delete buttons are shown inline
  beside it. Opening another row moves the previous row to Idle.
- **Editing** — the existing edit form replaces the comment content and hides the icon and action
  buttons. Cancel, save, or a failed save follow the existing edit-form rules.

Transitions:

- Idle → Open: click or keyboard activation of the row's three-dot icon. A previous Open row moves
  to Idle in the same transition.
- Open → Idle: click or keyboard activation of the same icon, click outside the open action group,
  Escape, comment list reload, opening another ticket view, or the view dialog closing.
- Open → Editing: activate Edit. Editing → Idle on cancel or successful save.
- Open → delete confirmation: activate Delete. Cancelling confirmation stays Open. Confirming
  deletes through the existing flow; success reloads comments and resets to Idle without actions
  open, and failure leaves the actions open for retry.
- No new failure mode is introduced; existing comment errors keep their current display.

## Boundaries

N/A — no external systems are touched.

## Testing Decisions

- Tests check behaviour and the rendered UI contract, not private implementation details. Existing
  frontend tests that assert the old always-visible action block are updated to the new contract;
  the frontend test harness remains the automated seam for markup, styling, and scripted
  interaction wiring.
- The frontend test file is the primary automated seam: it checks the reveal icon markup and
  accessible attributes, hover/focus/touch visibility rules, open-state toggle behaviour
  (single-open, second click, outside click, Escape), edit-mode and deleted-ticket hiding, pending
  disable sync, and that the existing Edit and Delete flows are wired through the icon.
- A browser verification seam checks the actual rendered behaviour against isolated data: hover
  reveals the icon, click shows Edit/Delete, second click/outside click/Escape closes, only one
  row stays open, keyboard focus and activation work, touch/no-hover shows the icon, edit and
  delete flows still work, deleted tickets stay read-only, and narrow widths keep spacing.
- No Go backend tests are added because the backend is unchanged. The repo's full check script
  remains the final gate.

## Required Skills

- `miso` — required by the repo's AGENTS.md for every ticketbox task.
- `tdd`, `code-review` — the workflow's mandatory implementation and review loop.

## Acceptance Criteria

- [x] On hover-capable pointers, a non-deleted comment row shows only a three-dot icon when
      hovered or focused, hidden at rest; on no-hover devices the icon is always visible.
- [x] Clicking the icon reveals that row's `Edit` and `Delete` buttons inline while keeping the
      icon as a toggle, with consistent button spacing and existing button styling.
- [x] Only one comment's actions are open at a time; opening another closes the first.
- [x] Clicking the same icon again, clicking outside the open actions, or pressing Escape closes
      the actions; Escape returns focus to the icon when focus was in the actions.
- [x] Open actions stay visible when the pointer leaves the row.
- [x] Edit mode hides the icon and action buttons; cancel or successful save returns the row to
      idle with actions closed.
- [x] Edit and Delete keep existing behaviour: edit form, delete confirmation, pending disable and
      double-submit guards, refetch after success, and unchanged error handling.
- [x] Deleted tickets remain read-only with no reveal icon or action buttons.
- [x] The reveal control is a native button with accessible name and tooltip `Comment Actions`,
      an inline decorative SVG icon, expanded state, and visible keyboard focus styling.
- [x] Existing comment tests are updated to the new contract and new frontend tests pass.
- [x] Browser verification against isolated data passes for hover, click, single-open,
      outside/Escape dismissal, keyboard, touch/no-hover, edit, delete, deleted-ticket read-only,
      and narrow-width layout.
- [x] Full repo check passes; no backend, API, or agent-contract changes are included.
- [x] Spec is marked done and committed at close-out.

## Out of Scope

- Any backend, API, database, or agent workflow changes.
- Changes to comment editing fields, comment images, source badges, unread counts, or comment
  ordering.
- Making the Edit/Delete buttons permanently visible again, or adding a different menu pattern.
- Action menus on ticket list rows, ticket descriptions, Home Options, or other screens.
- Native desktop shell changes; the desktop app only needs to pick up the rebuilt embedded frontend
  when installed.

## Further Notes

This changes behaviour covered by a shipped spec, so it has its own record. The path is a
ticketless spec: no implementation tickets are created; acceptance criteria above are the review
checklist.
