**Status:** done

## Problem Statement

Ticket lists still use Prev / Page X of Y / Next pagination: each desktop board column has its own pager, and the narrow Tickets grouped list and the Deleted table share one pager footer. The user does not want pagination; they want the next tickets to load when scrolling to the bottom, and they worry about fetching too frequently or wasting work while scrolling.

## Solution

Every ticket list loads more tickets as the user scrolls near its bottom. The desktop board columns, the narrow Tickets grouped list, and the Deleted tab's desktop table and narrow list all drop their Prev/Next pager and append the next batch of 10 tickets when the bottom comes into range. A subtle "Loading…" row shows only while the next batch is being fetched; once all tickets are loaded the list simply ends. All loaded tickets stay in the DOM, duplicates are skipped by ticket id, and at most one batch request is in flight per list. A refresh (Refresh button, ticket event, post-mutation reload) refetches the extent already loaded in one request where possible, so scroll depth is kept with fresh data. Other tabs keep their existing pagination.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want each board status column to load its next 10 tickets when I scroll near the bottom, so that I can browse a long status without clicking Next.
2. As a desktop user, I want no Prev/Next buttons or "Page X of Y" footer in board columns, so that the list ends naturally.
3. As a desktop user, I want a subtle "Loading…" row at the bottom of a column while the next batch is being fetched, so that I know more tickets are coming.
4. As a desktop user, I want the loading row to disappear once all tickets are loaded and nothing else rendered after the last ticket, so that the end of the list is clear without extra labels.
5. As a desktop user, I want each board column to scroll-load independently, so that scrolling Ready does not fetch Draft, Done, or other columns.
6. As a user on a narrow viewport, I want the grouped Tickets list to load its next 10 tickets when I scroll near the bottom of the page, so that mobile browsing needs no pager.
7. As a user on the Deleted tab, I want both the desktop table and the narrow list to load the next 10 deleted tickets on scroll, so that deleted tickets are browsed the same way.
8. As a user, I want a failed next-batch request to keep the tickets already loaded and show the existing page error, so that a transient failure does not blank the list.
9. As a user, I want no tight retry loop on a failed next-batch request, so that the backend is not hammered while I sit at the bottom; the next scroll attempt or refresh retries.
10. As a user, I want scrolling near the bottom to trigger only one request at a time per list, so that fast or repeated scrolling does not fire duplicate fetches.
11. As a user, I want no request fired once all tickets are loaded, so that reaching the end does nothing.
12. As a user, I want a scroll-loaded list to skip a ticket id already loaded, so that a ticket whose updated time changed between batches never appears twice.
13. As a user, I want the Refresh button, automatic ticket-event refresh and post-mutation refresh to keep the tickets I already loaded instead of snapping back to the first 10, so that my scroll depth survives refreshes.
14. As a user, I want a refresh to refetch the loaded extent in as few requests as possible, so that refreshing a list with 30 tickets loaded is one request, not three.
15. As a user, I want changing search, Home or Status filters, pressing Reset, switching tab, or crossing the narrow breakpoint to restart the list from the first 10 tickets, so that old pages never bleed into a new filter.
16. As a user, I want a shrunk total during refresh to clamp the loaded extent, so that the list never claims more tickets than the server has.
17. As a user, I want stale batch responses from a previous filter, refresh generation, tab or layout mode to be discarded, so that the list never shows results for an outdated query.
18. As a user, I want ticket selection and the bulk Spawn bar to keep working across scroll-loaded batches, so that multi-ticket spawn is not regressed.
19. As a user, I want the Homes, Agents and Workers tabs to keep their existing pagers, so that only ticket lists change.
20. As a maintainer, I want no backend API, schema or config change, so that scroll loading reuses the existing paged ticket list endpoints.

## Implementation Decisions

- Scope of "ticket lists": the desktop Tickets board status columns, the narrow Tickets grouped list, and both the desktop table and narrow list of the Deleted tab. Homes, Agents, Workers, Agent Chat and dialog pagers are unchanged.
- Infinite append, not windowed virtualization: every loaded ticket stays in the DOM with its existing markup, interactions, selection checkbox and row actions. No ticket recycling.
- Batch size stays the existing fixed page size 10. The first load of a list is page 1 size 10, as today. Each scroll load requests the next page with size 10.
- Scroll trigger uses a bottom sentinel per list observed by an intersection observer with a 200px prefetch margin (the column's ticket list scroll container as root for board columns; the viewport for the narrow Tickets list and Deleted views). When the sentinel is within range, the list has more, no request is in flight, and no failed-batch block is set, the list fetches its next batch. No polling, no timers, no per-ticket observers.
- The sentinel/observer handles lists whose first batch does not fill the viewport: if the sentinel is still within range after a batch appends, the next batch may load sequentially until the viewport is filled or all tickets are loaded. Still at most one request in flight per list.
- A list stops requesting when its loaded ticket count reaches `total` or a returned batch is empty. There is no extra "all loaded" marker after the last ticket.
- Appending a batch merges tickets in server order and skips any ticket id already in the loaded list. Existing entries keep their earlier position; only unseen ids append.
- Loading row: while a scroll-triggered next-batch request is in flight, the list shows a "Loading…" row at its bottom (a board column ticket list item, a narrow-list element, or a full-width table row for the Deleted desktop table). The row disappears when the request settles. Initial/reset loads and refresh reloads keep their existing loading presentation.
- Pager removal: board columns no longer render a footer pager; the shared ticket pager footer is removed from the Tickets and Deleted views, along with its Prev/Next handlers and page-info rendering. Other tabs' pagers remain.
- Refresh reloads the loaded extent. Each visible list/column records its loaded ticket count. A full refresh refreshes the same extent: when the loaded count is at most the server maximum page size (200), one request with `page=1&size=<loadedCount>` covers it; when larger, sequential requests with `size=200` cover pages 1..ceil(loadedCount/200), trimming the last chunk to the loaded count. The result replaces the loaded tickets in server order with the dedupe rule applied, updates `total`, and clamps the loaded extent when the total shrank. The first page's loaded count is at least the batch size only through the initial batch; an untouched list refreshes with its current batch extent (10).
- Refresh entry points keep their existing triggers and signature: Refresh button, ticket-event automatic refresh, open refresh, filter/home reconciliation refresh, and post-mutation refreshes (edit save, status change, delete, restore, spawn). Post-mutation calls that pass the current page now mean "reload loaded extent" for ticket lists; a reset call with page 1 from a filter/reset/tab/mode switch means "restart at first batch".
- Reset triggers restart a list at the first batch (page 1 size 10) and clear its loaded tickets: search/Home/Status filter changes, Reset, tab switch away and back, narrow↔desktop breakpoint change, and hidden→visible board column changes. Board column scroll positions reset to the top on these reset triggers; refresh preserves the existing board column scroll-position restore behavior. Narrow and Deleted views keep the document scroll position on refresh and let the browser reset it when content is replaced on reset.
- Board columns keep their independent state, request generations and per-column tokens. Scroll loads use the same generation/token staleness rules as other column requests; a response from an older generation, hidden column or superseded token is discarded. Narrow Tickets and Deleted views keep their single-list sequence staleness rule.
- Refresh, reset, tab/mode switch, or re-render invalidates any in-flight next-batch request for that list so its response never appends stale rows; observers for removed lists are disconnected.
- Next-batch failure: keep the already loaded tickets and total, clear pending, and surface the message through the existing page-error mechanism as a non-quiet failure (quiet-refresh suppression stays for refresh only). Set a failed-batch block so the visible sentinel does not trigger an automatic retry loop; clear it on the next sentinel re-entry/scroll attempt or any refresh/reset, which may retry. A successful refresh clears the page error as today.
- Refresh/reset failure keeps the existing behavior: last rendered tickets stay, the page error follows the quiet-refresh rule, and a failed column does not discard other columns' rendered content.
- Selection and bulk Spawn: selection remains keyed by ticket id across scroll-loaded batches and columns; reconciliation and bulk spawn labels/requests are unchanged.
- No backend request parameter, response field, endpoint, schema or config change. Frontend fixed defaults: batch size 10; refresh chunk size 200 (server maximum); prefetch distance 200px.

## Testing Decisions

- Tests assert user-observable behaviour through existing seams; no new test framework is added.
- Test seams, proposed for confirmation with the user:
  1. Existing Node frontend logic seam in the ticket logic module: pure exports cover batch append with duplicate-id skipping and order preservation; next-batch decision from loaded count, total, pending and failed-batch block; refresh reload request plan from loaded count (single request up to 200, chunked size-200 pages beyond, trimming, clamping when total shrinks); reset state and extent bookkeeping; and board/list URL shape for next-page and reload requests. These catch wrong extent math, duplicate appends, over-fetching, wrong reload chunking and stuck loops.
  2. Existing embedded-frontend contract seam in the frontend test script: DOM/markup checks confirm the ticket pager footers and Prev/Next handlers are gone from ticket views, loading rows exist, sentinels/intersection observers are wired for board columns, narrow Tickets and Deleted lists, refresh reloads loaded extent, reset triggers restart at first batch, stale responses are discarded, and other tabs' pagers remain.
  3. Existing repository check script (`./scripts/check.sh`): build, Go tests, embedded JS syntax, embedded input attributes, status tone contrast and all frontend tests must pass; confirms no backend or generated API drift.
  4. Browser verification against an isolated backend at desktop width and a 390x844 narrow viewport, following the repository's documented isolated-process procedure: seed more than 10 tickets per status and deleted tickets; verify no pager in ticket lists, initial 10 tickets, scroll loads next batches near bottom with one Loading… row, independent column loading, no requests after the end, refresh keeps loaded extent, filters/reset return to first batch, narrow Tickets and Deleted table/list scroll loading, other tabs' pagers unchanged, selection/bulk Spawn across batches, and no horizontal page overflow. Also observe network requests to confirm no duplicate in-flight fetches and no fetch far from the bottom.
- Existing Go tests remain the backend contract check; the feature makes no backend behavior change, so no new Go behaviour tests are required.

## Required Skills

None — `AGENTS.md` requires `miso`, which covers the repo's Go and web conventions.

## Acceptance Criteria

- [x] Desktop Tickets board columns, narrow Tickets grouped list, and Deleted desktop table and narrow list have no Prev/Next buttons, page info or pager footer.
- [x] Each ticket list loads the first batch of 10 tickets as today and appends the next 10 when its bottom sentinel comes within 200px of the visible area, with at most one request in flight per list and no request once all tickets are loaded.
- [x] Appended batches preserve server order and skip ticket ids already loaded; the loaded ticket count never exceeds the server total.
- [x] A "Loading…" row appears at the bottom of a list only while a scroll-triggered next batch is in flight and disappears when it settles; nothing is rendered after the last ticket.
- [x] A failed next-batch request keeps loaded tickets, shows the existing page error, blocks automatic retry until the next scroll attempt or refresh, and a later successful refresh clears the error.
- [x] Refresh button, ticket-event refresh, open refresh and post-mutation refreshes reload the loaded extent: one request with `page=1&size=<loadedCount>` up to 200 loaded tickets, sequential size-200 pages beyond, trimmed to the loaded extent, with extent clamped when total shrinks.
- [x] Filter/search/Home/Status changes, Reset, tab switch and narrow↔desktop mode change restart ticket lists at the first batch; board column scroll resets on restart while refresh preserves scroll.
- [x] Stale next-batch or refresh responses from an older filter, generation, token, tab or mode are discarded; observers for removed lists are disconnected.
- [x] Selection and bulk Spawn keep working across scroll-loaded batches; Homes, Agents and Workers pagers and all non-ticket list behaviour are unchanged.
- [x] No backend API, payload, schema or config change; `./scripts/check.sh` passes, including frontend logic tests and embedded frontend contract checks, and the spec is closed out.

## Out of Scope

- Backend changes: cursor/keyset pagination, new endpoints, query changes, larger maximum page size or new payload fields.
- Windowed DOM rendering/virtualization that recycles ticket nodes.
- Scroll loading on Homes, Agents, Workers, Agent Chat sections or dialog pagers.
- Persisting scroll positions, loaded pages or filters across reloads.
- Changing ticket ordering within a status, adding client-side sorting, drag-and-drop status changes, or end-of-list markers.
- Changing the batch size constant or prefetch distance per layout.

## Further Notes

- User answers from the grill: record path ticketless spec; scroll scope all ticket lists; infinite append with all loaded tickets in DOM; refresh reloads loaded extent; 10 per fetch with near-bottom prefetch (about 200px); loading row only while fetching.
- Base branch `main` was passed by the user; the ticket worktree sits on branch `ticket-X5WP9KY3` cut from `main` at `f57f577`.
- The earlier desktop kanban board spec stays frozen; this spec changes its column pager and list loading behaviour only.

## Contracts

### Data

No database table, column, index, payload field or config change. Existing ticket records are unique by record id; a filtered ticket list has no duplicate record ids. The existing list endpoints return one page of tickets plus one `total` for the filtered set. The client keeps per-list state only: loaded tickets (deduped by id, in server order), loaded count/extent (0..total), total, pending flag, failed-batch block flag and request generation/token. No client state persists across reloads.

### Interfaces

The only interfaces are the existing `GET /ticket/list` and `GET /ticket/deleted` paged endpoints. No new endpoint or field.

| Field | Role for scroll loading |
|---|---|
| `page` | Batch page number for scroll loads; 1 for first load and reload |
| `size` | Fixed batch size 10 for first/next loads; reload uses loaded count up to 200 or size 200 per chunk |
| `status` | One status value per board column; omitted for the shared narrow/Deleted list |
| `q`, `home` | Current filters, omitted when blank |
| `tickets` | Appended or reloaded rows |
| `total` | Drives the end-of-list decision, header count and extent clamp |
| `page`, `size` | Effective response paging echoed as today |
| `statuses`, `maxTitleLen`, `maxHomeLen` | Existing metadata handling unchanged |

Failure codes and envelopes are unchanged; page errors and remote-session expiry reuse the existing handling.

### Config

No new configuration keys. Fixed frontend decisions: batch size 10 (existing default list page size); refresh chunk size 200 (server maximum page size); prefetch distance 200px; loading row text `Loading…`; nothing rendered after the last ticket; board column order and default filters unchanged; no new labels or controls.

## Invariants

- Scroll loading applies only to ticket lists: desktop board columns, narrow Tickets grouped list, and Deleted desktop table and narrow list. All other pagers are untouched.
- Ticket lists have no Prev/Next controls, page info or pager footer.
- Loaded tickets stay in server order with duplicate ticket ids skipped (first occurrence wins); loaded count never exceeds `total`.
- At most one batch request is in flight per list; no request fires when the list is complete, inactive, hidden, or blocked after a failed batch.
- A "Loading…" row is shown only while a scroll-triggered next batch is in flight; no end marker is rendered.
- Refresh reloads the current loaded extent and keeps scroll depth; reset triggers restart at the first batch.
- Responses from an older filter, generation, token, tab or mode never modify the list.
- Ticket selection and bulk Spawn behaviour is identical to before across loaded batches.
- No backend contract change: requests are the existing idempotent paged GETs and ordering is server-owned.

## States and failure

Per-list states: initial first load (existing presentation), loaded-complete (`loadedCount >= total` or empty batch returned), loaded-with-more (sentinel can trigger an idle load), loading-next (request in flight, "Loading…" row shown), and failed-next (loaded tickets kept, page error shown, blocked until next scroll attempt or refresh/reset). Board-level and narrow/Deleted reset triggers return the list to initial first load; tab/mode switches stop and discard in-flight work for the inactive view. Refresh failure keeps the last rendered tickets/extent and follows the existing quiet-refresh page-error rule; a failed column keeps its rendered tickets while other columns update. No additional retry loop exists beyond the user's next scroll/refresh attempt.

## Boundaries

- Ticketbox backend (`GET /ticket/list`, `GET /ticket/deleted`): read-only source for tickets, totals, status metadata and limits. Scroll loading only issues idempotent GET requests; ordering and total are server-owned. Client batches are independent requests, so a mutation between batches can shift offsets; the client dedupes by ticket id and relies on the next refresh to reconcile skipped rows. When the backend is down or returns an error, the failure rules above apply.
- Narrow Tickets list and Deleted views keep their own single-list request state; the desktop board keeps per-column state; neither shares request generations across views. Observers and listeners are detached with their DOM.
