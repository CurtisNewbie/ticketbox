# Spec: Homes tab mobile card layout

**Status:** done

## Problem Statement

On narrow mobile viewports the Homes tab still renders a wide fixed-column table that requires
horizontal scrolling. The user wants the Homes tab to use a mobile layout instead of the table.

## Solution

At the app's mobile breakpoint (matching the Agents tab), the Homes table turns into vertically
stacked cards: one card per home option, showing Name, Created At, Updated At and Copy/Edit/Delete
actions with field labels. Desktop keeps the existing table unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user on a phone, I want the Homes tab to show each home option as a stacked card,
   so that I can read it without horizontal scrolling.
2. As a Ticketbox user on a phone, I want each card to label Name, Created At, Updated At, and
   Actions, so that field values remain understandable without the table header.
3. As a Ticketbox user on a phone, I want Copy, Edit, and Delete actions on each card, so that Home
   Option management still works.
4. As a Ticketbox user on a phone, I want the empty state and filter/pager controls to remain
   usable, so that the tab behaves the same as on desktop.
5. As a Ticketbox user on desktop, I want the Homes table layout unchanged, so that wide viewports
   keep their table.

## Implementation Decisions

- Reuse the Agents table CSS-only stacked-card pattern: at the 48rem breakpoint the Homes table
  becomes a block, its header is hidden, rows stack as cards with borders/background, and data
  cells show their `data-label` before the value. Desktop rules are untouched.
- Each Home Option row sets cell `data-label` values for Name, Created At, Updated At, and Actions;
  the Actions cell keeps its Copy/Edit/Delete buttons with their gap. The actions label follows the
  other card field labels.
- The empty-state row keeps a single centered full-width `.empty` cell inside the mobile layout.
- Existing Homes filter toolbar mobile rules and paging behavior stay as they are.

## Contracts

### Data

`N/A — not settled` — no data model or API changes.

### Interfaces

`N/A — not settled` — no API changes; existing Home Option list/CRUD endpoints unchanged.

### Config

`N/A — not settled` — no config changes.

## Invariants

- At widths above 48rem, the Homes table keeps its current desktop columns and widths.
- At widths at or below 48rem, no horizontal table scrolling is needed for Home Option rows.
- The mobile card shows every desktop field and every row action.

## States and failure

`N/A — not settled` — layout-only change; loading/error/pending states and dialog flows are unchanged.

## Boundaries

`N/A — not settled` — no external system boundary changes.

## Testing Decisions

- Good tests verify the observable layout contract and rendered row structure, not private styling
  details.
- Seam 1 — static contract assertions in the existing frontend test suite following the Agents
  mobile card layout tests: narrow media-query rules for the Homes table (block card layout, hidden
  header, labeled cells, empty-state handling) and `data-label` assignments for Name, Created At,
  Updated At, Actions.
- Seam 2 — embedded `renderHomeOptionTable` VM harness using fake DOM: rows carry labeled cells for
  all four columns with Copy/Edit/Delete actions preserved, and the empty state still renders.
- Run `node --test scripts/frontend-test.js` and the repo check script.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.

## Acceptance Criteria

- [x] At 48rem and narrower, the Homes tab shows each Home Option as a stacked card with Name,
      Created At, Updated At, and labelled actions, no table header, and no horizontal table scroll.
- [x] At wider viewports the existing Homes table layout is unchanged.
- [x] Copy, Edit, and Delete work from the mobile cards, including pending disabled state.
- [x] Empty state renders cleanly in the mobile layout.
- [x] Frontend test suite and `./scripts/check.sh` pass.

## Out of Scope

- Changing Homes filter/search, paging, dialogs, or API behavior.
- Redesigning other tabs (Remote Sessions, etc.) for mobile.
- Changing desktop column widths or table minimum width.

## Further Notes

- Chat with the user settled: CSS stacked cards like Agents, same 48rem breakpoint, all fields and
  actions preserved.
