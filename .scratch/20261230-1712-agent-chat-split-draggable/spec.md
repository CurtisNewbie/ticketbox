**Status:** done

## Problem Statement

On desktop, the Agents tab split view uses a fixed 22rem left session list and a fixed 12px gap
before the Agent Chat panel. When a session name, status or attached ticket is long, or when the
conversation needs more reading width, the user cannot adjust the two panes and must live with the
fixed split.

## Solution

Make the desktop Agents tab split draggable: a visible vertical separator handle sits in the gap
between the left session list and the right Agent Chat panel. Dragging it with pointer or touch
resizes the left panel live, clamped so the left panel stays at least 16rem wide and the right
panel stays at least 20rem wide. The chosen width persists across reloads and app restarts in the
browser's local storage. The handle is focusable and keyboard-operable with Left and Right arrows,
and double-clicking it resets the left panel to the default 22rem. Narrow/mobile layouts and the
Workers tab split stay unchanged.

## Repos

- ticketbox — base `ticket-XFMV4KW0`

Branch recorded from the current ticket worktree (`ticket-XFMV4KW0`); there is no separate
integration branch for this ticket.

## User Stories

1. As a desktop user, I want a visible vertical separator handle between the Agents session list and
   the Agent Chat panel, so that I can tell the split is adjustable and where to grab it.
2. As a desktop user, I want to drag the separator with the mouse or touch, so that I can give more
   room to a long session list or to the conversation as needed.
3. As a desktop user, I want the left panel to stop shrinking at 16rem and the right panel to stop
   shrinking at 20rem, so that neither pane becomes unusable or overflows.
4. As a desktop user, I want the width to update live while dragging, so that I can see the final
   layout before releasing.
5. As a desktop user, I want the dragged width remembered after reload and app restart, so that I do
   not have to resize the split every time.
6. As a desktop user, I want a stored width that is larger than the current window allows to be
   clamped without losing my preferred width, so that the layout stays inside the viewport and
   returns to my width when the window grows again.
7. As a desktop user, I want the separator to be focusable and resizable with Left and Right arrow
   keys, so that I can adjust the split without a pointer.
8. As a desktop user, I want double-clicking the separator to reset the split to the default 22rem
   left panel, so that I can recover the default layout in one action.
9. As a desktop user, I want the separator to appear only while the desktop Agents split view is
   shown, so that the full-width Agents table is unchanged.
10. As a narrow or mobile user, I want no separator and no layout change at or below the 48rem
    narrow breakpoint, so that stacked cards and the full-screen Agent Chat dialog behave as today.
11. As a desktop user, I want the Workers tab split to stay at its current fixed width, so that this
    change is limited to the Agents tab.
12. As a desktop user, I want resizing across the desktop/narrow breakpoint to keep the selected
    session and restore the clamped split width when returning to desktop, so that no conversation
    is lost.

## Implementation Decisions

- Scope is the desktop Agents tab split only, at widths above the existing 48.0625rem breakpoint.
  The Workers tab split keeps its fixed 22rem list column.
- Default left panel width is 22rem, the minimum left panel width is 16rem and the minimum right
  panel width is 20rem. The 12px split gap is preserved as the separator's own column, so the split
  shows no extra layout shift compared with the fixed gap it replaces.
- The maximum left width at any moment is the current split container width minus the 12px gap and
  the 20rem right minimum, never below the 16rem left minimum when the container allows it.
- The split width is a CSS custom property driving the desktop Agents split grid template columns:
  the stored/preferred left width is clamped at apply time to the current bounds. The preferred
  width is kept in memory; shrinking the window clamps the rendered width without overwriting the
  preferred width, so growing the window restores it up to the preferred width.
- The handle is a `role="separator"` element with `aria-orientation="vertical"`, an accessible label
  in Title Case (for example "Resize Agent Chat Split"), `tabindex="0"`, and `aria-valuemin`,
  `aria-valuemax` and `aria-valuenow` reflecting the current left width in pixels. It uses a
  col-resize cursor and `touch-action: none` so pointer dragging works on touch devices.
- Pointer drag uses pointer events with pointer capture on the handle: pressing captures the
  pointer, moving updates the width live, releasing ends the drag and persists the width. Focus and
  keyboard resize remain on the handle.
- Left Arrow decreases and Right Arrow increases the left panel width by 16px, clamped to the
  current bounds, and persists immediately.
- Double-clicking the handle resets the preferred width to 22rem, applies it, and removes the stored
  key.
- Persistence uses browser local storage through the existing safe storage helpers under the key
  `ticketbox.agents-split-width`. The stored value is a numeric pixel width string; missing,
  non-numeric, non-finite or non-positive values fall back to the 22rem default. Storage read/write
  failures degrade silently with a console warning, as existing storage helpers do.
- The handle is hidden when the desktop split view is not active (including the full-width Agents
  table) and at or below the narrow breakpoint; on returning to the desktop split it renders the
  clamped preferred width.
- Existing Agent Chat behaviour, selection state, breakpoint transfer, read/unread logic and all
  other tabs remain unchanged.
- This is a frontend-only change. No API, database schema, config, server code, lock or cache
  changes.

## Testing Decisions

- Test external behaviour rather than implementation details: the width clamping rules, keyboard
  step, reset, stored-width parsing and persistence key handling are pure functions in the shared
  frontend logic module with unit tests in the existing frontend test suite; the DOM harness in the
  same suite covers the separator element, ARIA attributes, pointer/keyboard/double-click handlers
  and local storage writes; CSS/markup contract checks assert the desktop split uses the width
  variable and the separator column, and stays inside the desktop media block.
- Prior art: the existing pure-logic tests in the frontend test suite for split/presentation and
  escape handling, the DOM harness tests for the Agents split, and the desktop split CSS contract
  checks.
- Agreed test seams: pure width logic in the shared frontend logic module, and the existing frontend
  DOM harness plus CSS contract checks for markup/wiring. A real-browser check is not planned unless
  the user asks for one.
- TDD applies: write the failing tests first at these seams, then implement.

## Required Skills

None — AGENTS.md already requires `miso` for every task in this repo; the dev-flow lane drives
`tdd` and `code-review`.

## Acceptance Criteria

- [x] Desktop Agents split shows a visible vertical separator between the session list and Agent Chat
      panel while the split view is active.
- [x] Dragging the separator with pointer or touch resizes the left panel live and clamps it to a
      minimum of 16rem and leaves at least 20rem for the right panel.
- [x] The chosen width persists in `ticketbox.agents-split-width` and is restored after reload.
- [x] Invalid or too-large stored widths fall back or clamp correctly without losing the preferred
      width across window resizes.
- [x] The separator is focusable with `role="separator"`, vertical orientation, accessible name and
      value attributes; Left/Right arrows resize by 16px; double-click resets to 22rem and clears the
      stored key.
- [x] No separator and no layout change at or below 48rem; Workers split unchanged; full-width
      Agents table unchanged.
- [x] Frontend tests covering the logic, DOM harness and CSS contract pass, along with the repo
      check script.

## Out of Scope

- Workers tab split resizing.
- Narrow/mobile split resizing or any change to the full-screen Agent Chat dialog.
- Resizing individual cards, transcript width or composer height.
- Backend, API, config or database changes.

## Further Notes

- This changes shipped behaviour from the desktop Agent Chat split record, which fixed the left
  panel at about 22rem with no resize handle; that spec stays as reviewed.
