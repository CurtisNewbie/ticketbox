**Status:** done

## Problem Statement

A user selecting **Ready** **Tickets** for **Spawn Batch** or **Spawn Each** loses the selection
when moving to another page of the ticket list, because the selection is trimmed to the tickets on
the page being rendered. Working across a paged list therefore forces the user to spawn page by
page, even though the spawn actions already support tickets from multiple **Homes**.

## Solution

Keep the **Spawn Selection** across page changes, manual refreshes, and auto-refresh, so the user
can tick tickets on several pages and run **Spawn Batch** or **Spawn Each** on all of them from
the existing bulk bar. Clear the selection when the active search, status, or **Home** filter
changes, when the user switches tabs, when the user clears it, or after a successful spawn.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want checked tickets to stay checked after I move to the next or previous
   page, so that I can build one spawn selection across a paged list.
2. As a ticketbox user, I want returning to a page to show its previously checked tickets as
   checked, so that I can see and adjust the selection while paging.
3. As a ticketbox user, I want the bulk bar counts to include selected tickets from every page, so
   that **Spawn Batch** groups all selected tickets by **Home** and **Spawn Each** starts one
   session per selected ticket regardless of page.
4. As a ticketbox user, I want manual refresh and auto-refresh to keep my selection, so that
   background updates do not discard work in progress.
5. As a ticketbox user, I want changing the search, status, or **Home** filter, resetting filters,
   or switching tabs to clear the selection, so that hidden or out-of-scope tickets are not spawned.
6. As a ticketbox user, I want a selected ticket that has become ineligible for spawn (no longer
   **Ready**, deleted/restorable, or already carrying an **Agent Attachment**) to drop out when its
   page refreshes, so that the bulk selection reflects current eligibility where it is observed.
7. As a ticketbox user, I want to clear the whole selection with the existing Clear control, and
   have a successful spawn clear it, so that the next selection starts clean.
8. As a ticketbox user, I want a failed spawn to keep the selection and show the server error, so
   that I can retry or adjust the selection.

## Implementation Decisions

- The selection becomes an ordered list of selected ticket snapshots instead of ticket ids limited
  to the current page. Each snapshot carries the ticket id, **Home**, status, restorable flag, and
  **Agent Attachment** needed by the existing spawn-eligibility check, **Home** grouping, and spawn
  request builders.
- Snapshots are kept in the order the tickets were selected. Removing a ticket removes its snapshot;
  selecting it again appends it at the end. Reconciliation never reorders surviving entries.
- Rendering the list reconciles the selection against only the tickets in the fetched page: a
  selected ticket present in the page has its snapshot refreshed from the page row, and is dropped if
  it is no longer eligible for spawn; selected entries for tickets not on the rendered page stay
  unchanged.
- Row checkboxes check whether the ticket id is in the selection, independent of what page was
  previously rendered. Checking adds the row's snapshot; unchecking removes it.
- Bulk **Spawn Selection** state, **Spawn Batch** grouping, and **Spawn Each** requests are built
  from the selected snapshots, not from the current page's ticket list. Existing grouping rules
  (case-insensitive trimmed **Home**, first-seen **Home** order) and the existing spawn payload shape
  stay unchanged.
- The selection clears when the active ticket filter changes (search keyword applied, status filter,
  **Home** filter, or filter reset), when the user switches tabs, when the existing Clear control is
  used, and after a successful spawn. Page navigation, page size changes, manual refresh, and
  auto-refresh do not clear it.
- A spawn failure keeps the selection and follows the existing error and refresh behavior.
- This is a frontend-only change: no backend endpoint, payload, or stored data changes.
- The UI stays on the existing bulk bar; its total counts reflect all selected entries.

## Testing Decisions

- Test observable selection behavior through the existing pure frontend logic seam loaded by the
  Node frontend test runner, and existing static frontend wiring assertions where the page wires
  those helpers. Tests should assert selection snapshots, reconciliation, clearing rules, and spawn
  request/grouping results, not private storage details.
- Cases to cover: selection persists when paging data replaces the visible page; selecting on
  multiple pages and returning shows checked rows; reconciliation updates a selected row's snapshot
  and drops a now-ineligible visible selected ticket while keeping off-page selections; selection
  order is selection order and survives reconciliation; **Spawn Batch** groups selected snapshots
  across pages by trimmed case-insensitive **Home**; **Spawn Each** emits one request per selected
  snapshot; Clear empties the selection; filter/tab changes clear it; page navigation/refresh keep
  it; successful spawn clears it and failed spawn keeps it; duplicate ticket ids cannot create
  duplicate entries.
- Prior art: existing pure spawn selection, spawn grouping, and bulk-state tests in the Node
  frontend test suite, plus its static markup/wiring assertions for the list page.
- Seams: existing exported frontend logic functions for spawn selection/grouping/bulk state and the
  Node frontend test suite. No backend test hinges on this change.

## Required Skills

- `miso` — per repo `AGENTS.md`; no backend change is expected, load before touching or verifying
  the repo.
- `tdd` and `code-review` — required by the dev-flow lane.

## Acceptance Criteria

- [x] Moving between pages keeps previously checked tickets selected, and returning to their page
      shows them checked.
- [x] The bulk bar counts, **Spawn Batch** requests, and **Spawn Each** requests include selected
      tickets from every page, grouped by trimmed case-insensitive **Home**.
- [x] Manual refresh and auto-refresh keep off-page selections and reconcile visible selected rows.
- [x] A visible selected ticket that becomes ineligible is dropped on refresh; off-page selections
      remain until visited.
- [x] Search/status/**Home** filter changes, filter reset, tab switch, Clear, and successful spawn
      clear the selection; a failed spawn keeps it and shows the error.
- [x] No backend API or stored data changes; existing spawn payload and error behavior remain.
- [x] Frontend test suite and repository check pass.

## Out of Scope

- A select-all control across filtered pages or server-side selection.
- Revalidating off-page selected tickets against the server before spawn.
- Changing backend spawn endpoints, payloads, or grouping rules.
- Changing the ticket list paging API or page size behavior.
- Spawning from the View dialog selection behavior, including clearing the **Spawn Selection** when
  a single-ticket **Spawn** resets the **Home** filter.

## Further Notes

A selected ticket can change state elsewhere while off-page; its snapshot stays until its page is
refreshed again or the server rejects it during spawn. Partial spawn failure keeps the existing
best-effort request behavior.
