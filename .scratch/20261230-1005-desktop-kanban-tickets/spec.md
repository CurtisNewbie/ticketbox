**Status:** done

## Problem Statement

On desktop, the Tickets tab shows one flat, paged table. When many Ready tickets stack up, Draft tickets are pushed out of sight and the single pager is not useful for finding them. The narrow layout already groups tickets by status, but desktop cannot show the same status overview.

## Solution

On desktop (viewport at or above the existing 48rem narrow breakpoint), the Tickets tab replaces its table with a five-column kanban board. Columns appear side by side in the order Ready, Followed, Draft, Done, Closed. Each column shows the status pill and server total in its header, a vertically scrolling card list for that status, and its own Prev / Page X of Y / Next pager. Search, Home, Status filter and Reset stay above the board; the Status filter limits which status columns are shown. Cards carry the existing ticket row information, selection checkbox, bulk Spawn bar and row actions. The narrow grouped list and the Deleted tab stay unchanged. Status changes remain in the existing View and Edit controls; the board has no drag-and-drop.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want the Tickets tab to show one column per status so that I can see Draft tickets even when Ready has many tickets.
2. As a desktop user, I want the columns ordered Ready, Followed, Draft, Done, Closed so that the most active work comes first and Draft stays visible.
3. As a desktop user, I want each status column to show its total ticket count so that I know how many tickets exist beyond the visible page.
4. As a desktop user, I want each status column to have its own Prev / Page X of Y / Next pager so that I can browse one status without changing the others.
5. As a desktop user, I want each column's card list to scroll within the column so that the board stays on one screen while a status holds many tickets.
6. As a desktop user, I want each column header to show the status pill and count on a clean neutral column surface with no colored top strip so that status color is readable without visual clutter.
7. As a desktop user, I want every status column, including an empty one, to stay visible so that the board layout does not jump when a status has no matching tickets.
8. As a desktop user, I want the existing search, Home and Reset filters to apply to every visible column so that the board narrows consistently and each column resets to page 1 when a filter changes.
9. As a desktop user, I want the Status filter to hide non-matching columns so that I can focus on a subset of statuses, and Reset to restore all status columns.
10. As a desktop user, I want the global refresh action and automatic refresh to reload every visible column at its current page so that the board shows current data.
11. As a desktop user, I want a ticket card to show its checkbox, title, prioritized marker, unread comment badge, agent status indicator, home chip, updated time and existing actions so that no desktop table information is lost.
12. As a desktop user, I want clicking a card (outside its controls) to open the existing ticket View dialog so that ticket inspection works as before.
13. As a desktop user, I want ticket selection to persist across columns and pages and the bulk Spawn bar to keep working so that cross-page multi-ticket spawn is not regressed.
14. As a desktop user, I want edit, status change, delete and spawn actions to refresh the board columns so that moved or changed tickets appear in their new columns and counts.
15. As a desktop user, I want a failed column request to show the existing page error without discarding other columns' rendered content so that a transient failure does not blank the board.
16. As a desktop user, I want stale responses from a previous filter or refresh to be discarded so that the board never shows results for an outdated query.
17. As a narrow-viewport user, I want the Tickets tab to keep the existing grouped collapsible list so that mobile behaviour is unchanged.
18. As a user on the Deleted tab, I want the existing table and narrow list to stay unchanged so that restore and deleted-ticket browsing are not affected.
19. As a desktop user, I want resizing across the narrow breakpoint to switch between the board and the narrow list and load only the active view's data so that each mode behaves as expected.
20. As a maintainer, I want no backend API, database schema or configuration change so that the board reuses the existing ticket list contract and status metadata.

## Implementation Decisions

- The desktop Tickets tab renders the board when the existing narrow media query does not match; at narrow width the existing single-list grouped narrow view is used, and the Deleted tab keeps its existing table and narrow list in both modes.
- The board renders the status columns present in the server's `statuses` metadata. Known statuses render in the fixed display order Ready, Followed, Draft, Done, Closed, and any other status present in metadata renders after them in metadata order; when metadata is empty or invalid (initial load or failed first load), the five known statuses render as raw-value fallback shells. Labels come from the metadata with the raw status value as fallback; color tones use the existing app status mapping (`statusTone`), because the server status metadata carries no tone. When metadata introduces a status not fetched on the current load, the board starts one follow-up load for the new visible status set.
- Each visible status column owns its own page state (default page 1, fixed existing page size 10) and fetches its own page from the existing `GET /ticket/list` with `status` set to that column's status plus the current `q` and `home` filters. Concurrent per-column requests feed independent column states; one column's page change does not affect another column's page.
- Each column header shows the status pill and the server total from that column's response. The column has a subtle neutral border and surface; status color appears only in the header pill. There is no colored top accent border on the column (user feedback on the prototype).
- Each column renders its card list in a fixed-height vertically scrollable area with the pager at the bottom. Prev is disabled on page 1; Next is disabled on the last page; the page info reads `Page X of Y` (with at least one page when total is 0). If a refreshed total shrinks below the current page, the column clamps to the new last page and refetches it.
- Columns render even when their filtered total is 0, showing count 0, an empty message, and disabled pager buttons.
- Cards use the existing ticket row actions and indicators: selection checkbox through the existing spawn selection logic, title with prioritized marker, unread comment badge and agent status indicator, home chip, updated time, and existing row actions. Clicking the card outside buttons, inputs or labels opens the existing View dialog; Edit and other actions keep their existing handlers.
- Selection stays keyed by ticket id across columns, pages, filters and refreshes, and the existing bulk Spawn bar labels and batch/each requests are unchanged. Existing refresh/reconcile behaviour updates selected entries from the union of visible column tickets.
- Search and Home filter changes reset every visible column to page 1. Status filter selection limits the board to columns whose status is selected; an empty selection means all statuses. Changing the status filter resets visible column pages to 1 and only visible columns fetch. Reset clears search, home and status filters, restores all columns at page 1, and refetches.
- The global Refresh action and existing automatic refresh reload every visible column at its current page with current filters. Existing post-mutation refreshes (edit save, status change, delete, spawn, home filter reset) reload the board the same way; when the existing home-filter reset converts the refresh to page 1, every visible column resets to page 1.
- Every board load starts a new request generation keyed to the active tab, mode, filters and refresh trigger. Responses from an older generation, or for a column that is no longer visible, are discarded. Switching between board, narrow list and other tabs stops or discards board work for the inactive mode.
- Existing narrow-mode loading stays a single `/ticket/list` request rendered through the existing grouped narrow list; the desktop board's per-column fetching is used only on the Tickets tab in desktop mode.
- Failure uses the existing page-error mechanism: a non-quiet board refresh shows the failed request's message once through the page error; a quiet refresh suppresses it. A failed column keeps its last rendered tickets, total and pager while other columns may still update; a successful refresh clears the page error. There is no new retry loop beyond existing refresh and auto-refresh triggers.
- The frontend lists and status metadata remain server-owned; the board adds only layout state (per-column pages, visible columns, request generations). No new backend endpoint, payload field, schema, or config key is introduced.

## Testing Decisions

- Tests assert user-observable behaviour through existing public seams; no new test framework is added.
- Test seams, proposed for confirmation with the user:
  1. Existing Node frontend logic seam in the ticket logic module: pure exports cover board column order and visibility from the Status filter, per-column list query URL shape (`status`, `page`, fixed size, `q`, `home`), per-column page bounds and clamp from total, section/column state reset on filter changes, and generation/stale-response decisions where expressed as pure logic. These catch wrong status ordering, hidden columns, wrong page constants, lost filter values and stale-response updates.
  2. Existing embedded-frontend contract seam in the frontend test script: DOM/markup contract checks confirm the board container and card controls exist, desktop board/narrow list mode switch is wired, narrow list and Deleted tab paths are preserved, and column styling has no colored top accent border. These catch missing ids/markup drift and accidental removal of existing controls; they do not prove pixel layout.
  3. Existing repository check script: build, Go tests, embedded script syntax, embedded input attributes, status tone contrast, and existing frontend tests must pass; confirms no backend or generated API drift.
  4. Browser verification against an isolated backend at a desktop viewport and a 390x844 narrow viewport, using the repository's documented isolated-process procedure, if the user confirms opening a browser: check five columns in order with server totals, independent per-column paging, Status filter hiding columns, search/home/reset pagination reset, card open View, selection and bulk bar, narrow grouped list unchanged, Deleted tab unchanged, and no horizontal page overflow. This catches layout and interaction defects the Node contracts cannot see.
- Existing Go tests remain the backend contract check; the feature makes no backend behaviour change, so no new Go behaviour tests are required unless implementation touches shared helpers.

## Required Skills

None — `AGENTS.md` requires `miso`, which covers the repo's Go and web conventions.

## Acceptance Criteria

- [x] At desktop width (48rem and above), the Tickets tab renders the server status columns in order Ready, Followed, Draft, Done, Closed (extra metadata statuses after them; five fallback shells when metadata is empty); at narrow width the existing grouped narrow list remains and the Deleted tab is unchanged.
- [x] Each visible column shows the status pill and server total in its header, a vertically scrolling card list, and its own Prev / Page X of Y / Next pager using page size 10; an empty column remains visible with count 0 and disabled pager.
- [x] Column headers use neutral column borders/surfaces with status color only in the status pill and no colored top accent border.
- [x] Each column fetches its own `/ticket/list` page for its status with the current search and home filters; one column changing page does not change another column.
- [x] Search and Home changes reset all visible columns to page 1; Status filter hides non-matching columns and resets visible columns to page 1; Reset clears filters and restores all columns at page 1.
- [x] Global Refresh and automatic refresh reload visible columns at their current pages with current filters, and post-mutation refreshes keep columns current; shrinking totals clamp the current page and refetch.
- [x] Cards show the existing ticket row indicators and actions; clicking a card opens the View dialog; selection persists across columns, pages and filters and the bulk Spawn bar works as before.
- [x] Stale responses from superseded filters/modes/refreshes are discarded; a failed column keeps its last rendered data and the existing page error is shown or suppressed according to the quiet-refresh rule.
- [x] Narrow-mode list fetching and rendering, the Deleted tab, ticket view/edit/dialog flows, and existing filters/status metadata behaviour are not regressed.
- [x] `./scripts/check.sh` passes, including frontend logic tests and embedded frontend contract checks, and the spec is closed out.

## Out of Scope

- Drag-and-drop status changes between columns.
- Changes to the narrow mobile layout, the Deleted tab, or any other tab.
- Backend API, database schema, SQLite query, or configuration changes, including a per-status counts endpoint.
- Persisting column widths, column visibility, scroll positions, or filters across reloads.
- Collapsible columns or collapsed Done/Closed default state.
- Changing ticket ordering within a status or adding client-side sorting.
- New ticket fields, badges, status values, or labels beyond what the server metadata provides.
- Uploading prototypes from the Ticketbox UI or changing Ticket Artifact behaviour.

## Further Notes

- Prototype verdict: Variant A (Horizontal Columns) chosen from the 3-variant prototype on throwaway branch `prototype-desktop-kanban-tickets`, latest commit `f004dea`; the prototype HTML artifact is attached to ticket `201MB29EA7M0KY32FSJGATFEYXA`. The user asked to remove the colored top accent border on columns; the chosen design keeps status color only in the header pill. The prototype code stays off this feature branch and is referenced for context only.
- The existing `statuses` metadata order is Draft, Ready, Followed, Done, Closed; the board's display order is an explicit UI decision (Ready first).
- Base branch `main` was passed by the user; the integration worktree was cut from `main` at `6beaa7f`.

## Contracts

### Data

No new table, column, index, or payload field. Existing ticket records are unique by record id; each ticket has exactly one status from the server status table. Status columns are disjoint partitions of the filtered ticket set: a ticket appears in exactly one column. `GET /ticket/list` returns one page plus one total for the requested filter set; when called with one `status` value its `total` and `tickets` describe that status under the same `q` and `home` filters, and its `statuses` array carries the full server status metadata (unique status values with label/action metadata). The card list of a column holds at most the fixed page size (10) tickets from one response page, ordered as returned by the server.

Client board state is keyed by status value: one entry per visible status holding its page number (>= 1, default 1), last response total (>= 0), last rendered tickets, and request identity. Selection state remains keyed by ticket record id (unique per ticket), independent of which column/page currently renders it. No board layout state is persisted across reloads.

### Interfaces

The only backend interface used by the board is the existing `GET /ticket/list`:

| Field | Role on the board |
|---|---|
| `page` | Per-column page number, starting at 1 |
| `size` | Existing fixed page size 10 |
| `status` | One status value for the column being fetched |
| `q` | Current search box text, omitted when blank |
| `home` | Current Home filter, omitted when all homes |

| Response field | Role on the board |
|---|---|
| `tickets` | Cards rendered in that status column for the page |
| `total` | Column header count and pager page count source |
| `page` | Effective page returned, stored in column state |
| `size` | Effective page size |
| `statuses` | Server status metadata for column order/extra statuses and labels |
| `maxTitleLen`, `maxHomeLen` | Existing input limits applied as before |

Failure codes and response envelopes are unchanged: the existing validation and auth/remote-session failures surface through the existing page-error mechanism. No new endpoint, query parameter, response field, status transition, or failure code is added.

### Config

No new configuration keys. Fixed UI decisions: board column order Ready, Followed, Draft, Done, Closed before any extra server statuses; page size fixed to the existing default 10; desktop mode uses the existing narrow breakpoint (48rem) inverted; default per-column page 1; default filters empty (search blank, Home all homes, Status filter empty meaning all columns); selection default empty. Status labels are owned by server status metadata; the board does not add a local value-to-label map beyond raw-value fallback. Status color tones use the existing app `statusTone` mapping.

## Invariants

- The board exists only on the Tickets tab in desktop mode; narrow mode and the Deleted tab keep their existing list behaviour.
- Status columns come from server metadata: present known statuses appear in order Ready, Followed, Draft, Done, Closed with extra metadata statuses after them, unless the Status filter narrows visible columns; selected statuses hide all other columns, and an empty selection shows all columns. With empty metadata, the five known statuses appear as fallback shells.
- Each visible column's total is the server total for its status and current filters, never the current page's ticket count.
- Every visible column's page number is bounded by 1 and its page count from total and fixed page size; filters and Reset return visible columns to page 1.
- No colored top accent border on board columns; status color is carried by the header status pill.
- Card content, row actions, View dialog opening and bulk Spawn selection behaviour match the existing Tickets tab rows; selection persists across columns, pages and filters.
- A response may only update column state if it belongs to the current request generation, active mode and visible status; superseded responses are ignored.
- Ticket status changes are not applied optimistically; columns change only from server responses.
- Status labels come from server metadata with raw fallback and color tones use the existing app mapping; a new server status is not silently hidden.

## States and failure

Client states per column: idle/rendered, loading, empty (total 0), paged (page 1..N with Prev/Next disabled at bounds), and error (keeps last rendered tickets/total/pager). Board level: desktop tickets board active, narrow tickets list active, Deleted tab (existing), other tabs (existing). Mode/tab/filter changes invalidate the previous request generation and start the active view's load.

Failure behaviour extends the existing page-error mechanism: a non-quiet refresh failure displays the existing page error with the failed request's message; a quiet refresh suppresses it; a later successful full board refresh clears it. A failed column keeps its previous rendered data while other columns may update; there is no partial-column stale overwrite and no additional retry loop. A successful per-column page load does not clear a page error raised by a failed full board load. If all columns fail on first load, the board shows the empty column shells with the page error. Remote-session expiry behaviour stays the existing app-wide handling. A ticket status change moves the ticket to another column only after the refresh response returns; a column whose total shrinks clamps to the last page and refetches that page.

## Boundaries

- Ticketbox backend (`GET /ticket/list`): read-only source for all board ticket data, totals, status metadata and input limits. The board never writes; ticket mutations (edit, status change, delete, spawn) continue through the existing UI actions and endpoints, after which the board refreshes. Requests are idempotent reads; ordering within a column is the server's list order and is never re-sorted on the client. Freshness is request-time; only the last rendered column state is cached in memory. When the backend is down or returns an error, the failure rule above applies.
- Narrow mobile view and Deleted tab: existing read paths remain the consumers of their own list requests; the board does not share or hijack their request state.
