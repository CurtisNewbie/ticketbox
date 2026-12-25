**Status:** done

## Problem Statement

On the Homes tab, each Home Option entry shows Copy, Edit and Delete as large inline buttons
beside New Chat. These actions are used rarely, but their size makes every entry bulky, takes
space from the card or row, and crowds narrow cards.

## Solution

Move Copy, Edit and Delete out of the inline action row into one small horizontal three-dot icon
button at the top-right of each Home Option entry, revealed on hover and keyboard focus and
always visible on touch devices with no hover. Clicking the trigger opens a menu with the three
text actions, with Delete marked as destructive. New Chat stays visible as before, and every
existing action keeps its current behaviour.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user viewing the Homes tab, I want Copy, Edit and Delete out of the inline action row, so
   each Home Option entry takes less space and is easier to scan.
2. As a desktop user, I want the Home Option Actions trigger at the top-right of each Home Option
   row, so I find it in the same place on every entry.
3. As a narrow-screen user, I want the Home Option Actions trigger at the top-right of each
   stacked Home Option card, so it does not crowd the card's fields.
4. As a mouse user, I want the trigger to appear when I hover a Home Option entry, so it stays
   out of the way until I need it.
5. As a keyboard user, I want the trigger reachable by Tab and visible when focused, so I can open
   the actions without a mouse.
6. As a touch or no-hover device user, I want the trigger always visible, so I can tap it without
   relying on hover.
7. As a user, I want clicking the trigger to open a menu with Copy, Edit and Delete, so I can pick
   an action from one compact control.
8. As a user, I want Delete styled as destructive in the menu, so I recognise it as the dangerous
   action.
9. As a user, I want the menu anchored near the trigger and kept on-screen, so it is readable and
   usable at any viewport without clipping.
10. As a user, I want the menu to close after I choose an item, click outside, press Escape, scroll,
    switch tabs, or when the Home Option list re-renders, so stale menus do not linger.
11. As a keyboard user, I want focus to return to the trigger when the menu closes via Escape, so I
    keep my place.
12. As a user, I want only one Home Option Actions menu open at a time, so menus do not overlap or
    confuse.
13. As a user, I want Copy to keep opening the Add Home dialog prefilled with the existing Copy
    prefill (name blank, absolute path and extra prompt copied), exactly as before.
14. As a user, I want Edit to keep opening the Edit Home Option dialog, exactly as before.
15. As a user, I want Delete to keep asking for confirmation and then deleting the Home Option,
    exactly as before.
16. As a user, I want New Chat to stay a normal visible action button with the same visibility,
    disabled state and behaviour as before.
17. As a user, I want Home Option actions disabled while work is pending, so I cannot
    double-submit or act on a stale entry.
18. As a user, I want the empty Homes tab to keep showing "No home options yet." with no action
    trigger, so the empty state is unchanged.
19. As a screen reader user, I want the trigger and menu to have accessible names and roles, so the
    actions are discoverable and announced.
20. As a desktop user, I want the Actions column and table width to fit New Chat and the trigger
    without clipping at wide and minimum viewports.
21. As a user, I want the other Homes tab controls and other tabs to remain unchanged, so this
    change stays limited to Home Option actions.

## Implementation Decisions

- Scope: the Homes tab only, covering Home Option entries in both the desktop table row and the
  narrow stacked-card layout. Both layouts use the same action menu.
- Trigger: a 16px horizontal three-dot icon button, matching the existing comment-actions icon
  button look (muted icon, hover colour, focus-visible outline). Accessible name and title
  `Home Option Actions`; the inline SVG icon is decorative (`aria-hidden`, `focusable="false"`).
  Trigger exposes `aria-haspopup="menu"` and `aria-expanded`.
- Placement: top-right of each Home Option entry. On desktop it sits at the right side of the
  Actions area with space reserved so it does not overlap New Chat or other content; on narrow
  cards it sits at the card's top-right with padding reserved so it does not collide with the
  Name or other fields. Update the Home Option table Actions column width and minimum table width
  for the changed action controls.
- Visibility: on hover-capable devices the trigger is hidden via opacity and pointer-events until
  the entry is hovered, the entry has focus within, or the menu is open; it must remain keyboard
  focusable (never removed with display or visibility). On no-hover or coarse-pointer devices the
  trigger is always visible. Hovering alone does not open the menu; a click or activation opens it.
- Menu: reuse the existing context-menu visual and interaction pattern — a fixed-position
  body-level menu, surface/border/radius/shadow, viewport-clamped near the trigger, `role="menu"`
  with accessible label `Home Option Actions`. Items are button menu items with the exact text
  `Copy`, `Edit`, `Delete`; Delete uses the destructive/danger style. Focus moves to the first
  enabled item on open. Escape closes and returns focus to the trigger. Selecting an item closes
  the menu before the action runs (before opening a dialog or confirmation). Outside click, scroll,
  tab switch, and list re-render also close the menu. Only one menu can be open at a time.
- Pending state: while an action is pending, close any open menu and disable the trigger and menu
  items, matching the existing row-action gating; per-row New Chat pending continues to disable
  only that row's New Chat button.
- Existing behaviour: Copy still opens the Add Home dialog with the current Copy prefill, Edit
  still opens the Edit Home Option dialog, Delete still confirms with the existing danger
  confirmation and deletes. New Chat stays a visible inline button with its existing visibility
  rule (`absolutePath` non-empty), pending behaviour and launch flow.
- Empty state: unchanged; no trigger or menu is rendered for the empty row.
- Accessibility: trigger and menu items show the repository's focus-visible outline; labels use
  the displayed Title Case wording above; Home Option vocabulary follows the glossary.
- No backend API, schema or configuration changes.

## Testing Decisions

- A good test verifies user-observable Homes tab behaviour through existing frontend seams:
  which controls each Home Option renders, their labels and accessibility attributes, the menu
  open/close lifecycle, action wiring, pending disablement and the empty state. It avoids testing
  private implementation details beyond the static HTML/CSS contracts the repository already
  asserts.
- Modules covered: the embedded Homes tab frontend — Home Option entry rendering and action
  wiring, action-menu state/behaviour, and the static markup/CSS contract for hover, focus, touch,
  placement and table sizing — plus any pure frontend logic helper introduced for menu state.
- Seams:
  1. Rendered entry actions seam: the existing Node test harness renders Home Option entries in a
     fake DOM and checks controls, labels, attributes, supplied data labels, pending disabling and
     the empty state. Catches missing trigger, leftover inline Copy/Edit/Delete buttons and
     pending/empty regressions; misses real hover/focus rendering and viewport geometry.
  2. Menu lifecycle seam: fake-DOM/VM tests activate the trigger, inspect the menu items, and
     assert single-open behaviour, close-on-item/outside-click/Escape/scroll/tab-switch/re-render,
     focus restoration, close-before-action and pending close. Catches state and wiring
     regressions; misses real browser focus rendering and menu positioning.
  3. Static CSS/markup contract seam: existing structural assertions over embedded markup and CSS
     verify the hover/focus/no-hover reveal rules, top-right placement, danger styling, table
     width/actions sizing, accessible label and decorative icon. Catches regressions in the static
     contract; misses rendered pixel geometry.
- Prior art: existing frontend tests for comment hover actions, the agent row context menu, and
  Home Option table/card rendering including narrow stacked cards.
- A real browser check is not the default; ask the user before opening one if pixel geometry
  cannot be settled otherwise. Run the relevant Node frontend tests and static checks during
  implementation, with the full repository gate run in the integration worktree before merge.
- These seams are proposed for confirmation before implementation starts.

## Required Skills

None — AGENTS.md already covers the repository's required skills.

## Acceptance Criteria

- [x] Each non-empty Home Option entry on the Homes tab shows New Chat (when applicable) as a
      visible inline button and no longer shows inline Copy, Edit or Delete buttons.
- [x] Each non-empty Home Option entry has a small horizontal three-dot `Home Option Actions`
      trigger at its top-right on both desktop rows and narrow cards.
- [x] On hover-capable devices the trigger appears on entry hover and keyboard focus-within; on
      no-hover/touch devices it is always visible.
- [x] Clicking the trigger opens a menu with text items `Copy`, `Edit`, `Delete` and Delete styled
      destructively; hover alone does not open it.
- [x] The menu closes on selecting an item, outside click, Escape, scroll, tab switch and list
      re-render; only one menu is open at a time; Escape returns focus to the trigger.
- [x] Copy, Edit and Delete keep their existing behaviour and dialogs/confirmations; selecting an
      item closes the menu before the dialog/confirmation opens.
- [x] New Chat keeps its existing visibility, pending behaviour and launch flow.
- [x] Pending Home Option work closes any open menu and disables the trigger and menu actions
      consistently with existing row actions.
- [x] Empty state text and layout remain unchanged, with no trigger.
- [x] Trigger and menu items are keyboard reachable with focus-visible styling and accessible
      names/roles; the icon is decorative.
- [x] Desktop Actions column and table minimum width accommodate New Chat and the trigger without
      clipping at wide and minimum viewports.
- [x] No changes to other Homes tab controls, other tabs, or backend API/schema/config.
- [x] Relevant frontend tests and repo checks pass.

## Out of Scope

- Changing Copy, Edit or Delete semantics, dialog contents or confirmation behaviour.
- Changing New Chat layout or behaviour beyond keeping it visible as today.
- Other tabs, other Home Option controls (search, reset, add, paging, filters), or Home Option
  backend APIs, database schema or configuration.
- Adding new keyboard shortcuts or touch gestures beyond the trigger click/tap behaviour.

## Further Notes

- Source ticket: ticketbox ticket `201MANDJDZ5G8RY59NB738V37RC` (homes page btn layout).
- Ticketless spec: no implementation tickets are created; the acceptance criteria are the review
  and close-out checklist.
- No data shapes, interfaces, configuration or external boundaries change, so the technical half
  of the spec template is not applicable.
- No new glossary term or ADR is required.
