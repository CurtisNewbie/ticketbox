**Status:** done

## Problem Statement

Tickets and Agents each carry their own native "All homes" Home filter select. On Tickets the select
sits in the filter row beside search and Status; on Agents the select occupies an entire row above
the list with only its reset icon beside it. Both selects are always rendered, even when there are
zero or one Home Options and nothing to filter, so they consume vertical and horizontal space on both
tabs for a filter that is only useful sometimes.

## Solution

Replace both Home selects with one compact Home menu control in the main header action cluster. The
control appears only when at least two active Home Options exist and only on the list tabs it affects
(Tickets, Deleted, Agents). With no Home selected it is a quiet ghost home icon; with a Home selected
it becomes an accent-tinted pill showing the Home name and a chevron.

Clicking the control opens a menu anchored below it listing "All homes" followed by every active Home
Option in server order, with a check mark on the selected one. Selecting a Home filters both Tickets
(including Deleted) and Agents through one shared selection; selecting "All homes" clears it. The
Tickets filter row loses its Home select, and the standalone Agents filter row disappears completely.
This adopts the validated prototype variant A (Header Home Menu) without the prototype's per-Home
ticket counts.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user on Tickets or Deleted, I want the Home filter moved out of the filter row
   into the header, so that search, Status, Reset and New Ticket get the row's space.
2. As a ticketbox user on Agents, I want the standalone Home filter row gone, so that the list starts
   directly under the tabs.
3. As a ticketbox user, I want one Home control instead of two selects, so that the header and tabs
   do not show two copies of the same filter.
4. As a ticketbox user, I want the Home control hidden when there are zero or one active Home
   Options, so that I never see a Home filter that cannot narrow anything.
5. As a ticketbox user, I want the Home control hidden on tabs it does not filter (Homes, Workers,
   Remote), so that it only appears where selecting a Home changes the list.
6. As a ticketbox user, I want the Home control to be a quiet home icon when All homes is active, so
   that the header stays calm in the common case.
7. As a ticketbox user, I want a selected Home shown as an accent-tinted pill with the Home name and
   a chevron, so that I can tell at a glance that the lists are filtered.
8. As a ticketbox user, I want clicking the Home control to open a menu headed "Filter by home" with
   "All homes" and every active Home Option in server order, so that I can pick or clear the filter.
9. As a ticketbox user, I want a check mark and accent row on the currently selected menu item, so
   that I can see which Home is active.
10. As a ticketbox user, I want the Home menu to show no ticket counts, so that the change stays
    frontend-only and reuses the existing Home Option list request.
11. As a ticketbox user, I want the Home selection shared between Tickets, Deleted and Agents, so
    that one scope carries across the list tabs I switch between.
12. As a ticketbox user on Tickets, I want choosing a Home to refresh the first ticket list page with
    the Spawn Selection cleared, so that existing filter-change behavior is kept.
13. As a ticketbox user on Agents, I want choosing a Home to reset Agents paging and split pages and
    reload the list, so that existing Agents filter behavior is kept.
14. As a ticketbox user on Tickets, I want Reset to clear the shared Home filter together with the
    keyword and Status filters, so that Reset clears every filter and the header control returns to
    its icon state.
15. As a ticketbox user, I want the ticket search placeholder to switch between
    "Search title, home, description" and "Search title, description" based on the shared Home
    filter, so that search semantics stay clear.
16. As a ticketbox user, I want the Agents reset icon gone with its filter row, so that clearing the
    shared Home filter has one clear place in the header.
17. As a ticketbox user, I want clicking outside the menu, clicking the Home control again, selecting
    an item, or pressing Escape to close the menu, so that it never gets in the way.
18. As a keyboard user, I want the Home control and its menu items reachable and operable with Tab,
    Enter and Space, Escape to close the menu and return focus to the Home control, and visible focus
    rings on both, so that the filter is usable without a mouse.
19. As a ticketbox user, I want the menu to close and focus management to stay predictable, with
    `aria-haspopup="menu"`, `aria-expanded` on the control, and a menu with radio-style items marked
    checked for the selection, so that assistive technology reports the same state.
20. As a phone user, I want the Home control and its active pill to fit in the narrow header on one
    row without horizontal page overflow, with the Home name truncated, so that the header still
    works at 390px.
21. As a dark-theme user, I want the control, active pill, menu, hover and focus states to use the
    existing theme variables, so that both themes read correctly.
22. As a ticketbox user, I want a Home selection whose Home Option was deleted to reconcile back to
    All homes and refresh the affected list, and the control to hide if fewer than two active Home
    Options remain, so that stale selections never stick.
23. As a ticketbox user, I want View Spawn and bulk Spawn to keep resetting the Home filter to All
    homes after success and refreshing as before, so that spawned Tickets stay visible.
24. As a ticketbox maintainer, I want the new menu/visibility logic in pure shared frontend logic and
    its markup and CSS contracts pinned in the existing Node frontend tests, so that regressions are
    caught without a browser.
25. As a ticketbox maintainer, I want browser verification on desktop and 390px narrow viewports
    against isolated data, so that the freed space, the menu interaction and the absence of
    horizontal overflow are verified in the real page.

## Implementation Decisions

- Adopt prototype variant A (Header Home Menu). The prototype source stays on throwaway branch
  `prototype-all-homes-dropdown` at commit `6db79af`; only the validated design decisions land.
- The prototype's per-Home ticket counts are not adopted. No backend, API, schema or configuration
  change: the menu lists `All homes` followed by the active Home Option names from the existing Home
  Option list request (first page of 200), in server order.
- One shared in-memory Home filter value replaces the two separate per-tab select values. It starts
  empty (`All homes`) on page load, matching the current non-persisted selects; no storage
  persistence is added.
- Control visibility is a function of the active Home Option count and the active tab: visible only
  when there are at least two active Home Options and the tab is Tickets, Deleted or Agents. The
  control is hidden on Homes, Workers and Remote tabs; a selected Home persists while hidden and
  applies again when returning to a list tab.
- Control placement: first button in the main header action cluster, before Refresh, Theme, Discover
  and Sign Out. It uses the shipped ghost header icon button styling (borderless 32px square, 8px
  radius, 16px icon, muted icon colour, surface-alt hover, pressed tint, 2px accent focus ring).
- Closed control states:
  - No Home selected: icon-only home glyph, muted, `aria-label` and `title` both `Filter by home`.
  - Home selected: auto-width accent-tinted pill (`accent-bg` background, `accent-text` colour,
    hover `accent-bg-soft`) holding the home icon, the Home name truncated with ellipsis (max 6.5rem
    desktop, 4rem narrow; pill max 7.5rem narrow), and a downward chevron; `aria-label` and `title`
    both `Home: <name>`.
- Menu: anchored below the control, right-aligned to it, about 14rem wide, capped to the viewport;
  surface background, border, 8px radius, overlay shadow. A muted uppercase micro-heading reads
  `Filter by home`. Items are `All homes` then each active Home Option name verbatim; no counts. The
  selected item shows the accent background, bold text and a check mark; other items show a hover
  wash. Items are single-select radio-style menu items with `aria-checked`.
- Menu open/close: clicking the control toggles the menu and sets `aria-expanded`; opening moves
  focus to the selected item (or `All homes`); selecting an item applies it and closes the menu;
  clicking outside, pressing Escape, or clicking the control again closes it; Escape returns focus to
  the control. Choosing the already-selected item only closes the menu.
- Applying a Home selection updates the shared state and the control, then:
  - On Tickets or Deleted: updates the search placeholder and Tickets Reset visibility, clears the
    Spawn Selection on filter change, and refreshes the ticket list at page 1.
  - On Agents: resets the Agents page and split pages and reloads Agent Chats.
  - Choosing a Home while the menu is open from Tickets or Agents follows the same per-tab refresh.
- Removing the per-tab selects: the Tickets filter row keeps search, Status, Reset and New Ticket;
  the Agents filter row with its select and reset icon is removed along with its narrow-mode and
  split-layout rules; the header control replaces both.
- Home Option reconciliation: when the Home Option list reloads, a selected Home that is no longer
  among the active options becomes `All homes`; the control and placeholder update; when the value
  changed, the affected list refreshes with the existing behavior. If fewer than two active Home
  Options remain, the control is hidden.
- Existing Home filter reset paths (Tickets Reset, View Spawn success, bulk Spawn success) clear the
  shared value through the same update path, so the header control returns to its icon state and the
  list refreshes as before.
- Copy: menu heading `Filter by home`; first item `All homes`; Home Option item text is the Home
  Option name verbatim; button labels as named above. Existing ticket search placeholder strings and
  Reset label stay unchanged.
- No new CSS variables are required: the control uses existing surface, border, shadow, accent and
  action tokens in light and dark themes.

## Testing Decisions

- Seam: pure frontend logic exported by the shared frontend logic module and tested in the Node
  frontend test file. Add pure helpers for the new rules (Home control visibility from option count
  and tab, closed-control label/state from the selected Home, menu options with selected flags, and
  selection reconciliation) and cover them with table-style assertions; keep existing Home Option
  list parsing and reconcile tests.
- Seam: embedded frontend markup and CSS contracts in the same Node test file. Assert the header
  action cluster order includes the Home control before Refresh; the two selects and the Agents
  filter row are gone; the menu markup and control state attributes exist; the CSS token rules and
  narrow caps exist; the Tickets Reset, filter-change refresh, Agents refresh, placeholder and
  reconcile wiring match the shared state; update or remove old assertions that pin the removed
  selects and Agents filter row; keep existing bulk Spawn selection clearing expectations.
- Seam: embedded script syntax and existing static checks in the repo check script (inline script
  parse, status tone contrast, input attributes, Node frontend tests).
- Browser verification follows the repository's frontend verification guide against isolated data on
  a free port: seed at least three Home Options and tickets on different Homes; verify desktop and
  390px narrow viewports; verify the control is hidden with 0-1 Home Options and on Homes/Workers/
  Remote; verify the menu, selection, shared scope across Tickets, Deleted and Agents, Reset,
  placeholder, Agents reset row removal, and `document.documentElement.scrollWidth ===
  window.innerWidth` on narrow; check both themes.
- A test must fail when reverted: assert observable markup, CSS, pure logic outputs and wiring, not
  implementation trivia.

## Required Skills

None — `AGENTS.md` covers this repo (requires `miso`).

## Acceptance Criteria

- [ ] Both per-tab Home selects and the standalone Agents filter row are gone; one Home menu control
      sits first in the main header action cluster.
- [ ] The Home control is shown only on Tickets, Deleted and Agents with at least two active Home
      Options; it is hidden with zero or one Home Options and on Homes, Workers and Remote.
- [ ] Closed control shows an icon-only ghost home button with `Filter by home` label when All homes
      is active, and an accent pill with the Home name, chevron and `Home: <name>` label when a Home
      is selected.
- [ ] The menu opens below the control with heading `Filter by home`, `All homes` plus active Home
      Options in server order, no counts, and a check on the selected item.
- [ ] Selecting a Home updates the shared selection on Tickets, Deleted and Agents; choosing a Home
      on Tickets or Deleted refreshes page 1 with Spawn Selection cleared; on Agents it resets paging
      and split pages and reloads the list.
- [ ] Selecting `All homes` clears the filter; Tickets Reset clears the shared Home filter; the Home
      search placeholder follows the shared selection; Spawn success paths still reset the Home
      filter.
- [ ] Menu closes on selection, control re-click, outside click or Escape; Escape returns focus to
      the control; keyboard Tab/Enter/Space works; aria-expanded/aria-checked state is correct.
- [ ] Deleting the selected Home Option reconciles the selection to All homes, refreshes the affected
      list, and hides the control when fewer than two active Home Options remain.
- [ ] Desktop and 390px narrow layouts show the control, active pill and menu without page
      horizontal overflow in light and dark themes.
- [ ] Pure frontend logic and markup/CSS contract tests cover the new behavior; `./scripts/check.sh`
      passes.
- [ ] Browser verification against isolated data confirms the interactions and layouts above.

## Out of Scope

- Per-Home ticket counts in the menu or any backend/API/schema/config change.
- Persisting the Home filter across page reloads or per-user preferences.
- Changing Home Option CRUD, the Homes tab, Search semantics, Status filter, Spawn behavior, or the
  Home Option autocomplete in the Ticket dialog.
- Restyling the header action cluster, tabs, table or board beyond removing the old Home filter
  markup and its narrow/Agents CSS.
- Prototype variants B (Inline Home Chips) and C (Expandable Filter Bar).

## Further Notes

- Prototype: variant A (Header Home Menu) chosen by the user. Source on throwaway branch
  `prototype-all-homes-dropdown` at commit `6db79af`; it is a design reference only and does not
  land. The prototype's per-Home ticket counts were explicitly dropped.
- User decisions from the grill: Home selection shared across Tickets and Agents; Home control shown
  only with at least two Home Options.

## Contracts

### Data

No stored data change. The Home filter value is frontend in-memory state only, one value shared by
Tickets, Deleted and Agents, defaulting to empty (`All homes`) on page load.

### Interfaces

Existing `GET /home-option/list` read only; no new or changed endpoint. The Home menu consumes the
existing active Home Option list request (first page of 200) already used to fill the Home filter
options; failures keep the previous option list and do not block the list views. No client request
fires per menu interaction.

### Config

No configuration keys added or changed.

## Invariants

- One Home filter value exists for Tickets, Deleted and Agents; changing it from any visible list tab
  updates the shared value and the affected list.
- The Home control is visible only when at least two active Home Options exist and the active tab is
  Tickets, Deleted or Agents.
- The Home selection is always either empty (`All homes`) or an active Home Option name; a selection
  not in the latest option list is reconciled to empty.
- The Home menu lists `All homes` first, then active Home Option names in the server order returned
  by the Home Option list.
- No new request is added for the Home menu, and no Home counts are computed or shown.

## States and failure

- Home filter value: empty (`All homes`) or one active Home Option name. Selection changes apply
  immediately; the menu has open and closed states with focus moving into the selected item on open
  and back to the control on Escape.
- If the Home Option list request fails at load, the previous options (initially only `All homes`)
  stay; the control hides when fewer than two active options are available. List loading and filters
  keep working with the last known selection.
- Reconciliation after a Home Option list reload clears a vanished selection and refreshes the
  affected list as today.

## Boundaries

- Reads the existing Home Option list endpoint; writes nothing to the ticket box. No cross-system
  write, idempotency key or cache is involved; the option list is fetched at the same points as
  today.
