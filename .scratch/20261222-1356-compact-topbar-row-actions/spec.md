**Status:** done

## Problem Statement

The Agents list is hard to scan: each row carries large Close Tmux and Remove buttons in an Actions
column on desktop and an Actions row on narrow cards, though those actions are rare. The Tickets
toolbar carries a text Refresh button in its filter row, taking horizontal space that the compact
top bar could hold next to the theme toggle.

## Solution

Make the Agents row actions compact by moving Close Tmux and Remove into a context menu opened by
right-click, touch long-press, or the keyboard context-menu key, and remove the Actions column and
narrow-card Actions row.

Move the Refresh button from the per-tab filter rows into the top bar as an icon-only button
immediately left of the theme toggle. It refreshes the active tab (Tickets, Deleted, Homes, or
Agents) and is hidden on the Remote tab, where the existing refresh controls stay.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user scanning the Agents list, I want rows to show only their data, so that the list is
   compact and easy to scan.
2. As a desktop user, I want to right-click an Agent row to open a menu with Close Tmux and Remove,
   so that I can reach those actions without a dedicated Actions column.
3. As a touch user, I want to long-press an Agent row to open the same menu, so that the compact
   layout works on mobile too.
4. As a keyboard user, I want the context-menu key or Shift+F10 on an Agent row to open the same
   menu, so that the actions remain reachable without a pointer.
5. As a user opening the menu on a running Agent Chat with attached tickets, I want Close Tmux
   listed, so that I can stop its tmux window after confirming.
6. As a user opening the menu on a detached Agent Chat, I want Remove listed, so that I can remove
   its Agent Chat record after confirming.
7. As a user opening the menu on a row with neither action available, I want no menu to open, so
   that nothing empty interrupts the row click.
8. As a user whose action is in flight, I want the menu action disabled, so that repeated triggers
   cannot send duplicate requests.
9. As a user clicking an Agent row outside the menu trigger, I want its Agent Chat to open as
   before, so that the primary row action is unchanged.
10. As a user on any tab, I want the top bar to hold an icon-only Refresh button left of the theme
    toggle, so that refresh shares one consistent place.
11. As a user on the Tickets or Deleted tab, I want the header Refresh icon to refresh the current
    page with the current filters, so that it behaves like the old filter-row button.
12. As a user on the Homes tab, I want the header Refresh icon to refresh Home Options, so that the
    old Homes refresh button is no longer needed.
13. As a user on the Agents tab, I want the header Refresh icon to refresh Agent Chats, so that the
    old Agents refresh button is no longer needed.
14. As a user on the Remote tab, I want the header Refresh icon hidden and the Remote link and
    Remote Sessions refresh controls kept, so that remote reissue and session refresh behavior is
    unchanged.
15. As a user on mobile, I want the top bar to stay on one row with the new icon, so that tabs and
    actions do not wrap.
16. As a user, I want the header Refresh icon labelled and titled "Refresh", so that its purpose is
    clear to pointer, screen reader and keyboard users.

## Implementation Decisions

- The Agents table loses its Actions column; the narrow card layout loses its Actions row. Remaining
  columns rebalance and the table's minimum width shrinks so the table fits without clipping.
- The Agents row context menu opens on `contextmenu` (desktop right-click and keyboard Menu
  key/Shift+F10) and on touch long-press. Long-press suppresses the following row click so it does
  not also open the Agent Chat. The browser's native context menu is prevented only when the custom
  menu opens.
- Menu items shown depend on the row: Close Tmux when the Agent Chat is running with attached
  tickets, Remove when it has no attached tickets. Each item is disabled while its request is
  pending or the action cannot run. When neither item applies, no menu opens.
- Existing confirmations, endpoints, error display in the Agents error row, pending guards and
  post-action refreshes are preserved for both actions.
- The menu closes on outside click, Escape, scroll, tab switch or list re-render. Menu items keep
  the destructive styling of the actions they replace.
- The top bar gains an icon-only Refresh button immediately left of the theme toggle, before the
  theme toggle and Sign Out, using the same 16px stroke icon sizing and square padding as the theme
  toggle, with `aria-label` and `title` set to "Refresh".
- The header Refresh button triggers the active tab's existing refresh operation: Tickets and
  Deleted refresh the ticket list, Homes refreshes Home Options, Agents refreshes Agent Chats. On
  the Remote tab it is hidden.
- The Refresh buttons in the Tickets, Homes and Agents filter rows are removed. The Agents filter
  row had only Refresh, so it disappears. Reset buttons stay. The Remote panel's link Refresh and
  the Remote Sessions toolbar Refresh stay.
- Existing narrow-screen behavior stays: the top bar remains a single row with a scrolling tab
  strip and the icon buttons at the right.

## Testing Decisions

- A good test verifies observable behavior through the frontend logic seam and embedded markup, not
  internal DOM class names or CSS values.
- Seam 1 (automated, existing pure-logic seam in the embedded ticket-logic module): a helper
  returns the Agent row menu items for a chat view and pending flags (which actions are present and
  whether each is disabled), and a helper returns whether the header Refresh icon is visible for the
  active tab. Prior art: existing Agents close-tmux state and tab-refresh eligibility tests.
- Seam 2 (automated, existing embedded-frontend assertions and sandbox harnesses in the frontend
  test script): header Refresh icon markup, icon-only content, label/title and placement left of the
  theme toggle; removal of the Agents Actions column, narrow Actions row and the three filter-row
  Refresh buttons; row context-menu wiring calls the existing Close Tmux and Remove handlers;
  Agents table column count and empty-state colspan updated. Existing assertions for the old Actions
  column, row buttons and top-bar buttons are updated alongside.
- Layout and gesture verification (context menu position, long-press suppression, table and top-bar
  fit at desktop and phone widths) needs a browser or an agreed manual check; no browser is opened
  without user confirmation.
- Full gate: `./scripts/check.sh`.

## Required Skills

None — `AGENTS.md` covers the repo.

## Acceptance Criteria

- [x] The Agents table Actions column and the narrow-card Actions row are gone; Close Tmux and
      Remove are not visible as row buttons.
- [x] Right-click, touch long-press, and keyboard context-menu trigger open a row menu containing
      only the applicable actions; no menu opens when neither applies; pending actions are disabled.
- [x] Row click still opens the Agent Chat when the menu is not invoked; long-press does not open
      the chat.
- [x] Close Tmux and Remove keep their existing confirmation dialogs, error display, pending guards
      and post-action refreshes from the menu.
- [x] Agents table columns and minimum width are rebalanced for the removed Actions column without
      clipping or horizontal overflow.
- [x] The top bar shows an icon-only Refresh button left of the theme toggle, labelled and titled
      "Refresh", and remains one row on desktop and narrow widths.
- [x] The header Refresh icon refreshes the active tab's data on Tickets, Deleted, Homes and Agents,
      and is hidden on the Remote tab.
- [x] The Tickets, Homes and Agents filter-row Refresh buttons are removed; Reset stays; the Remote
      panel Refresh and Remote Sessions Refresh remain.
- [x] `./scripts/check.sh` passes.

## Out of Scope

- Context menus for Home Options, Remote Sessions, or ticket row actions; those buttons stay.
- Changes to the Remote tab's One-time Link or Remote Sessions refresh behavior.
- Changes to Close Tmux or Remove server behavior, confirmation text, or visibility rules.

## Further Notes

- Ticket box references: `201MAE4T38TX3124M4P04DP00R5` (compact Close Tmux / Remove layout) and
  `201MAE45N3G7JD2EJKAHGCTZY1P` (Refresh icon beside theme toggle).
