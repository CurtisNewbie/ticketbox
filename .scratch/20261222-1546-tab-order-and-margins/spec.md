**Status:** done

## Problem Statement

The top tab strip places Deleted second, between Tickets and Homes, instead of at the end. On narrow screens the page width changes when the user switches tabs: Tickets and Deleted get compact 12px main padding, while Homes, Agents and Remote keep 24px, so the whole tab strip jumps vertically between tabs.

## Solution

Order the tabs Tickets, Agents, Homes, Remote, Deleted, so Deleted sits at the rightmost end. At narrow screen widths every tab uses the same 12px main padding, so the tab strip keeps the same top margin on every tab.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user, I want Deleted to be the last tab, so that rarely used deleted tickets sit at the far right of the tab strip.
2. As a user, I want the other tabs in order Tickets, Agents, Homes, Remote, so that active daily views lead the strip.
3. As a user, I want the tab strip to stay at the same vertical position when I switch tabs on a narrow window, so that the controls do not jump under my pointer.
4. As a user on a narrow window, I want every tab to keep the compact page padding, so that content is not squeezed differently by tab.

## Implementation Decisions

- The tab strip order is Tickets, Agents, Homes, Remote, Deleted. Remote keeps its existing visibility behaviour, including staying hidden when Remote access is unavailable.
- At narrow viewport widths (the existing 48rem breakpoint), the compact 12px main padding applies to every tab rather than only the ticket list views. The narrow list mode continues to control only ticket list rendering and its related list-specific rules.

## Testing Decisions

- Tests assert external behaviour through the existing static frontend test suite (`scripts/frontend-test.js`): the tab buttons appear in the decided order inside the top bar, and the narrow breakpoint sets main padding independently of the narrow list mode class.
- Each test is written first and observed failing before the change.

## Required Skills

None.

## Acceptance Criteria

- [x] Tab strip order is Tickets, Agents, Homes, Remote, Deleted.
- [x] Deleted is the rightmost tab when Remote is visible and when Remote is hidden.
- [x] At viewport widths up to 48rem, every tab renders with the same main padding and the tab strip does not shift vertically between tabs.
- [x] Existing frontend tests and checks pass.

## Out of Scope

- Changes to tab styling, labels, or tab content.
- Spacing changes at wide viewports.
- Other narrow-layout rules such as ticket list rendering.

## Further Notes

Covers ticketbox tickets `201MAEA9SJRZ8B1VQWE4XNPK5JM` (move Deleted tab to the rightmost end) and `201MAE4ZE1RAYSPC1R4068GFP84` (menubar top margin different).
