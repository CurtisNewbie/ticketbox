**Status:** done

## Problem Statement

On the desktop Tickets tab, the kanban board stops well above the bottom of the window. A large empty band sits below the columns, so the board does not use the available vertical space.

## Solution

The desktop kanban board stretches to fill the remaining viewport height down to the page's normal bottom padding. Each column grows with the board and its card list takes the remaining height and scrolls internally. The board keeps its bottom edge at the same page padding as the rest of the app, with no empty band below it. On windows too short to fit the card list's minimum height, the page scrolls instead of squeezing the list further.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want the Tickets board to fill the remaining window height so that no empty band sits under the columns.
2. As a desktop user, I want the columns to stretch to the board's bottom so that their bottom edges and pagers line up with the page padding.
3. As a desktop user, I want each column's card list to keep scrolling inside its column so that many tickets stay usable without making the page scroll.
4. As a desktop user, I want the board to resize correctly when bars above it appear or disappear, such as the agent summary or the bulk spawn bar, so that the bottom edge still meets the viewport without a gap or overflow.
5. As a desktop user, I want the card list to keep a minimum usable height on short windows so that the layout degrades to page scrolling instead of collapsing.
6. As a narrow-viewport user, I want the grouped narrow ticket list and the Deleted tab to stay unchanged so that mobile behaviour is not affected.
7. As a desktop user, I want other tabs (Agents, Workers, Homes, Remote, Deleted) to keep their existing scrolling and spacing so that the change stays scoped to the Tickets board.
8. As a maintainer, I want no fixed viewport-height subtraction so that the layout does not drift when bars above the board change height.

## Implementation Decisions

- The desktop Tickets board fills the remaining height of the main content area: the main content becomes a full-viewport-height column while the board is visible, the Tickets view and board expand to take the remaining space, and the board's single row stretches its columns.
- The fixed viewport-height subtraction on the column card list is removed; the card list fills the remainder of its column and keeps its internal vertical scrolling.
- The card list keeps its existing minimum height so short windows scroll the page rather than shrinking the list below a usable size.
- The existing page padding remains at the bottom; the board ends at that padding with no extra band.
- The change is scoped to the desktop Tickets board mode. The narrow grouped list, the Deleted tab, and other tabs keep their current layout.
- Layout is owned by CSS only; no board state, data fetching, or JavaScript behaviour changes.
- No backend API, database schema, or configuration changes.

## Testing Decisions

- A good test checks the observable layout contract, not pixel primitives: the board mode layout chain expands to fill the viewport height, the card list has no fixed viewport-height subtraction, and the list stays scrollable with its minimum height.
- Seam (confirmed with the user): the existing embedded-frontend CSS contract test in the Node frontend test script, which reads the embedded page and asserts the board layout rules; the existing fixed-height assertion is replaced with checks for the viewport-filling chain and removed fixed height.
- Existing repository checks confirm embedded script syntax, input attributes, status tone contrast and existing frontend tests still pass.
- Browser verification (confirmed with the user): against an isolated backend at a desktop viewport, confirm the board reaches the bottom page padding with no empty band, columns stretch, and card lists scroll.

## Required Skills

None — `AGENTS.md` requires `miso`, which covers the repo's Go and web conventions.

## Acceptance Criteria

- [x] At desktop width, the Tickets board fills the remaining viewport height and ends at the page bottom padding with no empty band below it.
- [x] Board columns stretch to the board bottom and their pagers sit at the bottom of each column.
- [x] Column card lists scroll internally and keep a minimum usable height on short windows.
- [x] Showing or hiding bars above the board (agent summary, bulk spawn bar) leaves no bottom gap and no overflow.
- [x] Narrow ticket list, Deleted tab, and all other tabs are unchanged.
- [x] The embedded frontend contract test asserts the viewport-filling layout chain and no fixed viewport-height subtraction, and `./scripts/check.sh` passes.

## Out of Scope

- Backend API, database schema, or configuration changes.
- Narrow/mobile layout changes.
- Changes to other tabs or dialogs.
- Changing card content, ordering, paging, or column widths.
- Any JavaScript behaviour change beyond what the existing show/hide toggles already provide.

## Further Notes

- Base branch `main` was passed by the user for the ticket worktree.
- Browser verification uses the repository's isolated backend procedure and the user's browser.

## Contracts

### Data

N/A — no data shape or persisted state changes. Cardinality of addressed keys is unaffected.

### Interfaces

N/A — no API or message changes.

### Config

N/A — no configuration keys added or changed.

## Invariants

- The desktop Tickets board always reaches the page's bottom padding, regardless of the height of the bars above it.
- Each column's card list scrolls internally and does not push the page when window height is sufficient.
- The narrow grouped ticket list, the Deleted tab, and all other tabs retain their existing layout.

## States and failure

N/A — CSS layout only; no state machine, failure codes, retries, or degradation paths. Layout ownership sits in the embedded stylesheet; there are no locks or caches.

## Boundaries

N/A — no external systems are read or written.
