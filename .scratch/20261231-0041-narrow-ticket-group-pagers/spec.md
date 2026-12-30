**Status:** done

## Problem Statement

Mobile/narrow Tickets and Deleted lists currently share one pager footer for the whole list: a page is 10 tickets across all statuses, so status groups are split across pages and every group is numbered by the shared page. The mobile Agents tab does it differently: each group header carries a compact `< 1 / N >` pager and loads its own pages for its own filter. The user wants mobile Tickets and Deleted lists to use that per-group pager model instead of the shared footer.

## Solution

On narrow layouts, the Tickets grouped list and the Deleted grouped list render one section per visible status; each status section loads its own paged tickets (`status=<status>`, size 10), shows its total count, and carries a compact `< 1 / N >` pager in its group header matching the narrow Agents group pager. Zero-total status groups are hidden; if no group has tickets the existing empty message shows. The shared footer pager is hidden on narrow layouts and remains on the desktop Deleted table. Desktop Tickets board columns keep scroll loading, and desktop Agents/Workers/Homes pagers are unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile user, I want each status group in the narrow Tickets list to show its own compact `< 1 / N >` pager in the header like the narrow Agents tab, so that I page within one status instead of through a mixed status list.
2. As a mobile user, I want each group's header count to show that status's total ticket count and its rows to show that status's current page of 10 tickets.
3. As a mobile Deleted user, I want the narrow Deleted list to page per status group the same way, so that deleted tickets match Tickets behaviour.
4. As a mobile user, I want zero-total status groups hidden and the existing empty message shown when every visible status has zero tickets, so that the list stays compact.
5. As a mobile user, I want Previous/Next in a group pager disabled on the first/last page and while that group is loading, and extra clicks ignored, so that paging fires one request per group at a time.
6. As a mobile user, I want collapsing/expanding a status group to keep working and keep its collapsed state across re-renders, so that the group chrome stays usable.
7. As a mobile user, I want the shared footer `Previous · Page X of Y · Next` hidden on narrow Tickets and narrow Deleted lists, so that only the per-group header pagers show.
8. As a desktop user, I want the desktop Deleted table to keep the shared footer pager and the desktop Tickets board to keep scroll-loading columns, so that desktop is unchanged.
9. As a user, I want search, Home, Status and Reset filters to reset every narrow group to page 1 and reload, and to hide groups whose status is filtered out, so that filters apply consistently.
10. As a user, I want Refresh, ticket events and post-mutation refreshes to reload the current page of each visible group, while stale responses from an older filter, group page, tab or layout mode are discarded.
11. As a user, I want a failed group page load to keep that group's previously rendered tickets and show the existing page error under the quiet-refresh rule, so that one failure does not blank the list.
12. As a user, I want selection and bulk Spawn to keep working across the loaded pages of all visible narrow groups, so that no selection behaviour regresses.
13. As a user, I want crossing the narrow↔desktop breakpoint to load the newly shown view at page 1 (desktop board/table or narrow group pages), so that neither view shows stale pages.
14. As a maintainer, I want no backend API, schema or config change and no change to desktop board scroll loading or other tabs, so that this is a narrow frontend-only change.

## Implementation Decisions

- Scope: narrow Tickets grouped list and narrow Deleted grouped list only. Desktop Tickets board scroll loading, desktop Deleted table footer pagination, Agents/Workers/Homes/Agent Chat pagers and dialogs stay unchanged.
- Reuse the narrow Agents group chrome and pager styling: section `narrow-group` with a header holding a `.narrow-group-toggle` button (status pill, total count `N ticket(s)`, chevron) and a compact pager `.agent-split-section-pager` (buttons `.agent-split-pager-button` with `\u2039` / `\u203a`, info `.agent-split-pager-info` showing `X / N`); header click outside the pager toggles collapse; `collapsedNarrowGroups[status]` keeps collapse state.
- Add a pure `ticketGroupPager(label, page, size, total)` helper in `ticket-logic.js` returning `{page, pages, label, description, prevDisabled, nextDisabled, groupLabel, prevAriaLabel, prevTitle, nextAriaLabel, nextTitle}` for Tickets: `label` = `X / N`, `description` = `Page X of N · M ticket(s)`, aria/titles naming `<label> Tickets`; guards non-positive size.
- Narrow group state: per-status `{ page, size, total, tickets, pending, loaded }` in a `narrowState` map, generation `narrowSeq`, per-status tokens `narrowTokens[status]`; visible statuses come from `ticketBoardColumns(state.statuses, selectedStatuses())`.
- Narrow group URL: `ticketListUrl(state.tab, page, state.size, q, [status], homeFilter)` so Tickets groups hit `/ticket/list` and Deleted groups hit `/ticket/deleted` with the current filters and `size` 10.
- Initial/narrow load, filter reset and breakpoint entry: snapshot and clear narrow group state, set every visible group page 1, request page 1 for every visible status in parallel, update metadata from the first successful response (statuses, maxTitleLen, maxHomeLen) and follow up for newly discovered visible statuses that have no group state yet (only those statuses are requested). A total reset failure restores the snapshotted groups and re-renders them with the page error.
- Group pager click: request only that status's target page with a per-status pending guard and token; apply replaces that group's tickets/page/total; previous page stays rendered while loading and on failure; at most one request in flight per group; the pager passes the group's stored `size`.
- Refresh button/events/post-mutation: reload each visible group's current page (quiet rules preserved). In narrow group view `state.page` is always the marker `2`, so existing `refresh(state.page)` means reload current pages without clearing groups even when every group is on page 1; `refresh(1)` from filter/reset triggers clears and resets every group to page 1. `refresh(page, quiet)` dispatches: desktop Tickets board → board refresh; narrow Tickets/Deleted → narrow group refresh; desktop Deleted table → shared page list.
- Shared desktop list (`loadList`/`renderList`/`renderPager`/`#ticket-pager`) remains for the desktop Deleted table. `applyNarrowLayout()` sets `#ticket-pager.hidden = board || narrow`.
- Render narrow list from group states: show groups with `loaded && total > 0` in visible status order; hide zero-total/unloaded groups; show existing empty message (`No tickets yet.` / `No deleted tickets.`) when no group is visible. Combine loaded group tickets into `currentTickets`, reconcile `spawnSelection`, render bulk spawn bar and sync open view attachment; narrow row checkbox/actions keep working.
- Tab switch (`stopTicketBoard`) increments `narrowSeq` along with `boardSeq`/`listSeq` so in-flight narrow group responses are discarded. Tickets breakpoint uses existing `handleTicketBoardModeChange` (board load vs narrow group reset via `refresh(1)`); Deleted breakpoint gets its own handler that resets narrow groups on entering narrow and loads desktop list page 1 on entering desktop.
- Error handling: log each failed group with `console.warn`, keep its rendered tickets, clear pending, show first error via `page-error` under `refreshErrorVisible(quiet)`, clear error on a successful full/reset load. No backend request parameter, response field, endpoint, schema or config change.

## Testing Decisions

- Tests assert user-observable behaviour through existing seams; no new test framework.
- Test seams, proposed for confirmation with the user:
  1. Existing Node frontend logic seam (`ticket-logic.js`): `ticketGroupPager` bounds/labels/aria/size guard; existing board scroll helper tests stay.
  2. Existing embedded-frontend contract seam (`scripts/frontend-test.js`): narrow group markup/classes pager wiring, per-status API URL and parallel group loading, group pager single-flight and stale token/generation discard, zero-total hiding/empty state, collapse/expand keeping state, refresh current pages vs filter reset, footer hidden on narrow, desktop Deleted footer unchanged, board untouched; VM tests for group loader/apply/pager and tab/breakpoint invalidation.
  3. Existing repository check script (`./scripts/check.sh`): build, Go tests, embedded JS syntax, embedded input attributes, status tone contrast and all frontend tests pass.
  4. Browser verification against an isolated backend at 390x844 and desktop: seed >10 tickets per status and deleted tickets; verify narrow Tickets groups each show `< 1 / N >` in header with total counts, Next/Previous page that group only, other groups unchanged, zero-total groups hidden, empty message when all zero, collapse state, filter/search resets groups to page 1, Refresh keeps each group's page, narrow Deleted same, footer hidden narrow, desktop Deleted table footer paging unchanged, desktop board columns still scroll-load, no horizontal overflow, no console errors.
- Existing Go tests remain the backend contract check; no backend change, so no new Go behaviour tests.

## Required Skills

None beyond `miso`, required by `AGENTS.md`.

## Acceptance Criteria

- [x] Narrow Tickets and Deleted grouped lists render one section per visible status with a compact `< 1 / N >` pager in the group header styled like narrow Agents groups; no shared footer pager shows on narrow layouts.
- [x] Each group loads its own `status=<status>` page with size 10, shows its status total count, and Prev/Next enable/disable by that group's page bounds and pending state; extra pager clicks are ignored.
- [x] Zero-total groups are hidden; the existing empty message shows when no visible group has tickets; collapse/expand works and persists across re-renders.
- [x] Search, Home, Status and Reset reset all visible groups to page 1; Refresh, ticket events and post-mutation refreshes reload each group's current page; stale responses from an older filter, group page, tab or layout mode are discarded.
- [x] Failed group loads keep the group's rendered tickets and follow the quiet-refresh page-error rule; a successful full load clears the error.
- [x] Selection and bulk Spawn keep working across loaded narrow groups.
- [x] Desktop Tickets board scroll loading and desktop Deleted table footer pagination are unchanged, and narrow↔desktop breakpoint changes load the newly shown view at page 1.
- [x] No backend API, schema or config change; `./scripts/check.sh` passes, browser verification at desktop and 390x844 passes, and the spec is closed out.

## Out of Scope

- Desktop board columns, desktop Deleted table, Agents/Workers/Homes/Agent Chat or dialog pagers.
- Per-status pagination on desktop Tickets/Deleted views outside the board columns.
- Backend changes, page-size changes, cursor pagination, persisted page/collapse state.
- One-status-at-a-time mobile tabs/chips/swipe layouts.
- Scroll loading on narrow Ticket/Deleted lists.

## Further Notes

- Follows `.scratch/20261231-0002-mobile-ticket-pagination/spec.md` (shared footer pager restored on narrow Tickets/Deleted); user then pointed at the narrow Agents group pager screenshot and confirmed per-group compact pagers for mobile Tickets/Deleted.
- Reference UI: narrow Agents groups (`renderNarrowAgentGroup`, `agentSectionPagerNode`, `agentChatSectionPager`, `.agent-split-section-pager` CSS).

## Contracts

### Data

No backend change. Client per-status narrow state only: `{page, size, total, tickets, pending, loaded}`, generation and per-status tokens. No persistence.

### Interfaces

Existing `GET /ticket/list` and `GET /ticket/deleted` with `page`, `size` (10), `status` (one status per narrow group), `q`, `home`. Response fields `tickets`, `total`, `page`, `size`, `statuses`, `maxTitleLen`, `maxHomeLen`.

Failure codes and envelopes unchanged.

### Config

No new config keys. Fixed frontend decisions: narrow group page size 10; compact pager text `X / N`; `\u2039` / `\u203a` arrow buttons; narrow footer hidden; desktop Deleted footer text `Page X of Y · N ticket(s)`.

## Invariants

- Narrow Tickets/Deleted lists show only per-group compact header pagers; footer hidden.
- Each narrow group queries only its own status with current filters and size 10; count comes from group server total.
- At most one in-flight request per narrow group; stale generations/tokens discarded.
- Desktop board scroll loading, desktop Deleted table footer paging and all other tab pagers unchanged.
- Selection and bulk Spawn work across loaded narrow groups.
- No backend contract change.

## States and failure

Narrow group states: unloaded, loading page (previous rows kept, pager disabled), loaded page (`page`, `total`, rows, pager), empty (total 0, hidden group, empty message when none visible), failed page (rows kept, pager re-enabled, page error under quiet rule), failed reset (snapshotted groups restored, page error under quiet rule). Filters reset all groups; refresh reloads current pages without clearing groups.

## Boundaries

- Ticketbox backend: read-only paged source per status; ordering/total server-owned.
- Narrow group engine separate from desktop board column state and desktop shared list state; each view loads its own on breakpoint entry.
