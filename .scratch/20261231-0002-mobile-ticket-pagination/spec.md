**Status:** done

## Problem Statement

Virtual scroll made the mobile/narrow Tickets grouped list and the Deleted views one continuous stacked scroll: on a phone the user scrolls the whole page through every status group instead of paging through one list like the Agents tab. The user does not want the one-status-at-a-time alternatives either. The desktop Tickets board columns work well with scroll loading and should stay as they are.

## Solution

Restore Prev / Page X of Y / Next pagination for the shared ticket list that serves the narrow Tickets grouped list, the Deleted desktop table and the Deleted narrow list, matching the pager footer and 10-per-page behaviour of the Agents tab. The shared `#ticket-pager` footer returns in the Tickets view, visible on narrow Tickets and both Deleted views and hidden on the desktop Tickets board. Narrow Tickets and Deleted views no longer mount bottom sentinels, scroll observers or a "Loading…" row. Desktop Tickets board columns keep their independent scroll loading, loading row and extent-preserving refresh.

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile user, I want the Tickets grouped list to page with Previous / Page X of Y / Next like the Agents tab, so that I move through tickets page by page instead of scrolling one long stacked page.
2. As a user on the Deleted tab, I want both the desktop table and the narrow list to use the same Previous / Page X of Y / Next pager, so that Deleted tickets page like the Agents tab.
3. As a desktop user, I want the Tickets board columns to keep their independent scroll loading, loading row and no pager, so that the board is unchanged by this change.
4. As a user, I want the pager footer hidden on the desktop Tickets board and visible on narrow Tickets and both Deleted views, so that no empty or duplicate pager shows.
5. As a user, I want Previous disabled on page 1 and Next disabled on the last page, and the pager text to show `Page X of Y · N ticket(s)`, so that paging state is clear.
6. As a user, I want search, Home, Status, Reset and tab switches to restart the paged list at page 1, and the Refresh button, ticket-event refresh and post-mutation refreshes to reload the current page, so that paging stays consistent with the Agents tab.
7. As a user, I want a failed page load to keep the rendered tickets and show the existing page error while respecting quiet-refresh suppression, so that a transient failure does not blank the list.
8. As a user, I want stale responses from an older page, filter or tab to be discarded, so that the list never shows an outdated page.
9. As a user, I want clicking Previous/Next to request that page once with size 10, so that paging does not fire duplicate or scroll-triggered requests.
10. As a user, I want crossing the narrow↔desktop breakpoint on the Deleted tab to keep the current page and re-render it in the other view, and on Tickets to keep the existing board/narrow behaviour (board loads its first batches; leaving the board returns to page 1), so that breakpoint changes are predictable.
11. As a user, I want selection and bulk Spawn to keep working on the paged list and the scroll-loaded board, so that no selection behaviour regresses.
12. As a maintainer, I want no backend API, schema or config change and no change to the board scroll engine or other tabs' pagers, so that this is a frontend-only restoration.

## Implementation Decisions

- Scope: the shared non-board ticket list only — narrow Tickets grouped list, Deleted desktop table and Deleted narrow list. Desktop Tickets board columns keep scroll loading unchanged.
- Restore the shared pager footer markup in `#tickets-view` after `#narrow-ticket-list`: `<footer id="ticket-pager" class="pager">` with `#prev` (`Previous`), `#page-info`, `#next` (`Next`), using the existing `.pager` CSS shared with the Agents, Workers and Homes tabs.
- `applyNarrowLayout()` sets `byId('ticket-pager').hidden = board` so the footer is hidden only on the desktop Tickets board and visible everywhere the shared list shows (narrow Tickets, Deleted desktop table, Deleted narrow list).
- Restore `renderPager()` reading `state.page`, `state.size`, `state.total` and writing `Page X of Y · N ticket(s)` to `#page-info`, disabling `#prev` on page 1 and `#next` on the last page.
- Restore `#prev`/`#next` click handlers: Previous refreshes `state.page - 1` when `state.page > 1`; Next refreshes `state.page + 1`.
- Restore page-based shared list loading: `loadList(page)` issues one `GET /ticket/list` or `GET /ticket/deleted` request with `page` and `size` 10 (existing URL builder), guarded by `listSeq`; `renderList(data)` stores the response `page`, `size`, `total` and metadata, renders the returned tickets, reconciles selection and calls `renderPager()`. Refresh keeps the current page; filter/search/Home/Status/Reset/tab/mode resets call `refresh(1)` as today.
- Remove scroll loading from the shared list: no bottom sentinel, "Loading…" row, IntersectionObserver, window scroll retry listener or per-list pagination state (`tickets`, `pending`, `loadingMore`, `blocked`, `complete`, `nextPage`) for narrow Tickets, Deleted table or Deleted narrow list. Remove `loadMoreList`, `ticketListCanLoadMore`, `setLoadedListTickets`, `bindTableScrollPaging`, `bindNarrowScrollPaging`, table loading/sentinel row helpers and the table loading-row CSS.
- Keep the board's scroll helpers and shared primitives untouched: board column state/loading row/sentinel, `bindScrollPaging`, `retryBlockedScroll`, `sentinelInRange`, `fetchTicketPlan`, board `fetchBoardColumnPlan`/`fetchBoardColumnPage`, and the board scroll logic helpers (`ticketListAppend`, `ticketScrollNextPage`, `ticketScrollComplete`, `ticketScrollCanLoad`, `ticketScrollClampExtent`, `ticketScrollReloadPlan`, `SCROLL_*` constants) stay as they are. Remove `ticketScrollPageCount`, which only the removed list extent code used.
- Pager requests are single-flight like the Agents tab: one in-flight page request at a time, Previous/Next disabled while it is pending, extra pager clicks ignored, and the pager guards a non-positive `state.size`.
- Remove `handleNarrowListModeChange`; crossing the narrow↔desktop breakpoint on Deleted re-renders the current page in the other view without a reload, matching pre-virtual-scroll behaviour. Tickets breakpoint behaviour stays as today (`handleTicketBoardModeChange`).
- No backend, schema, config, API or route change. Page size stays 10.

## Testing Decisions

- Tests assert user-observable behaviour through existing seams; no new test framework.
- Test seams, proposed for confirmation with the user:
  1. Existing Node frontend logic seam (`ticket-logic.js`): no new pure helpers expected; existing board scroll helper tests stay. Extends only if a pure helper is needed.
  2. Existing embedded-frontend contract seam in `scripts/frontend-test.js`: markup/CSS/VM checks confirm the `#ticket-pager` footer markup and `.pager` usage exist, `applyNarrowLayout` hides it only on the board, `renderPager` text/disabled rules and `#prev`/`#next` handlers exist, `loadList`/`renderList` are page-based with `renderPager`, narrow Tickets/Deleted views no longer render sentinels/loading rows or bind scroll paging, `handleNarrowListModeChange` and list scroll state/functions are gone, and board column scroll loading contract tests remain passing.
  3. Existing repository check script (`./scripts/check.sh`): build, Go tests, embedded JS syntax, embedded input attributes, status tone contrast and all frontend tests pass.
  4. Browser verification against an isolated backend at desktop width and 390x844 narrow viewport: seed more than 10 tickets per status and deleted tickets; verify narrow Tickets shows Previous / Page X of Y / Next with 10 rows per page, Next advances to page 2 and disables on the last page, Previous returns, filters/search reset to page 1, Refresh keeps the current page; Deleted desktop table and narrow list page the same way; desktop Tickets board still scroll-loads its columns with loading row and no pager; other tab pagers unchanged; no horizontal overflow; no console errors.
- Existing Go tests remain the backend contract check; no backend change, so no new Go behaviour tests.

## Required Skills

None beyond `miso`, required by `AGENTS.md`.

## Acceptance Criteria

- [x] Narrow Tickets grouped list, Deleted desktop table and Deleted narrow list show a Previous / Page X of Y / Next pager footer styled like the Agents tab; the desktop Tickets board shows no pager.
- [x] Page size is 10; Previous is disabled on page 1, Next is disabled on the last page, and page info reads `Page X of Y · N ticket(s)`.
- [x] Previous/Next load that page once; search, Home, Status, Reset and tab switches restart at page 1; Refresh, ticket events and post-mutation refreshes reload the current page.
- [x] Narrow Tickets and Deleted views render no bottom sentinel, "Loading…" row or scroll observers; list scroll state/functions and the table loading row are removed.
- [x] Desktop Tickets board columns keep independent scroll loading, loading row, no pager and extent-preserving refresh.
- [x] Narrow↔desktop breakpoint changes keep the current Deleted page; Tickets breakpoint behaviour is unchanged.
- [x] Stale list responses are discarded; failed page loads keep rendered tickets and follow the existing quiet-refresh page-error rule; selection and bulk Spawn still work.
- [x] No backend API, schema or config change; `./scripts/check.sh` passes, browser verification at desktop and 390x844 passes, and the spec is closed out.

## Out of Scope

- Changing desktop Tickets board column scroll loading or its loading row.
- Changing Agents, Workers, Homes, Agent Chat or dialog pagers.
- Restoring the board column pager or page buttons.
- One-status-at-a-time mobile tabs/chips or swipe panels (rejected prototypes).
- Backend changes, page-size changes, cursor pagination, or persisted page state.

## Further Notes

- Follows the shipped virtual-scroll change (`.scratch/20261230-1801-virtual-scroll/spec.md`), keeping board columns and restoring pagination for the narrow Tickets and Deleted list views only.
- User rejected three one-status-at-a-time mobile prototypes and asked to switch back to pagination like the Agents tab.
- Rejected prototype branch `prototype-mobile-status-tabs` and standalone prototype file were removed.

## Contracts

### Data

No database table, column, index, payload field or config change. Existing list endpoints return one page of tickets plus `total`. Client state restored to page-based `state.page`, `state.size`, `state.total` for the shared list; board columns keep their independent scroll state.

### Interfaces

Only existing `GET /ticket/list` and `GET /ticket/deleted` paged endpoints with `page`, `size` (10), `status`, `q`, `home`. Response `tickets`, `total`, `page`, `size`, `statuses`, `maxTitleLen`, `maxHomeLen` consumed as before.

Failure codes and envelopes are unchanged; quiet-refresh and page-error handling reused.

### Config

No new configuration keys. Restored fixed frontend decisions: page size 10; pager text `Page X of Y · N ticket(s)`; buttons `Previous` / `Next`; footer id `ticket-pager`, ids `prev`, `page-info`, `next`; board scroll constants and loading row text unchanged.

## Invariants

- Desktop Tickets board columns keep scroll loading and never show a pager.
- Narrow Tickets grouped list, Deleted desktop table and Deleted narrow list use the shared page-based list and pager.
- Shared list requests carry the current page and size 10; previous/next bounds are respected.
- Shared list refresh reloads the current page; search/Home/Status/Reset/tab switches reset to page 1.
- Responses from an older page/filter/tab are discarded via `listSeq`.
- Selection and bulk Spawn behaviour is unchanged across shared-list pages and board columns.
- No backend contract change.

## States and failure

Shared list states: page loaded (`state.page`, `state.total`, pager rendered), page loading (one request in flight per list sequence), failed page load (rendered tickets kept, page error shown unless quiet refresh). Tab switches invalidate in-flight shared list loads. Board columns keep their existing states and failure handling.

## Boundaries

- Ticketbox backend (`GET /ticket/list`, `GET /ticket/deleted`): read-only paged source; ordering and total are server-owned.
- Board scroll engine and shared scroll helpers stay wired to board columns only; narrow Tickets and Deleted views use no scroll observers.
