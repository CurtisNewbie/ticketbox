**Status:** done

## Problem Statement

When the top tab strip overflows horizontally, the browser shows a scrollbar along the tab strip. On platforms that always show scrollbars, this draws a visible bar under the tabs; the user wants it not visible.

## Solution

Hide the tab strip's scrollbar visually while keeping horizontal scrolling so every tab stays reachable when it does not fit.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user, I do not want a visible scrollbar under the top tab strip.
2. As a user on a narrow window, I still want to scroll the tab strip horizontally to reach every tab.

## Implementation Decisions

- The tab strip keeps horizontal overflow scrolling and non-wrapping layout, but its scrollbar is hidden using standard `scrollbar-width: none` and WebKit `::-webkit-scrollbar` display none rules.

## Testing Decisions

- Extend the existing static frontend test seam (`scripts/frontend-test.js`) to assert the tab strip hides its scrollbar while retaining `overflow-x: auto` and non-wrapping layout. Write the test first and observe it fail.

## Required Skills

None.

## Acceptance Criteria

- [x] The tab strip shows no visible scrollbar.
- [x] The tab strip still scrolls horizontally when tabs overflow, and does not wrap.
- [x] Existing frontend tests and checks pass.

## Out of Scope

- Changing tab order, labels, spacing, or scroll behaviour.
- Other scrollbars in the page.
