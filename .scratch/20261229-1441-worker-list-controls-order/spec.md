**Status:** done

## Problem Statement

In the Workers tab, the left Workers list shows a Start and a Stop button in every row. These controls duplicate the selected Worker panel and crowd the list. A running Worker can also sit below stopped Workers or on a later page because the list follows Home Option order, so the user must hunt for the Worker that needs attention.

## Solution

Remove Start and Stop controls from the left Workers list; keep them only in the selected Worker panel. Order Workers with state `running` first across all active Home Options before paging, while every non-running Worker keeps the existing Home Option list order.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the left Workers list to show no Start or Stop buttons, so that I can scan and select a Worker without duplicated controls crowding each row.
2. As a Ticketbox user, I want Start and Stop actions on the selected Worker panel to stay available and unchanged, so that I can still start and stop a Worker after selecting it.
3. As a Ticketbox user, I want a running Worker ordered first in the Workers list, so that the Worker currently working is immediately visible when I open the tab.
4. As a Ticketbox user, I want a running Worker to appear on the first page regardless of how many Home Options exist, so that paging does not hide it.
5. As a Ticketbox user, I want multiple running Workers to keep the existing Home Option order among themselves, so that the order remains stable and predictable.
6. As a Ticketbox user, I want waiting, idle and stopped Workers to keep the existing Home Option order, so that only the requested running-first rule changes.
7. As a Ticketbox user, I want the Workers pager and Worker Sessions panel to keep working against the same paged Worker list, so that paging and selection continue to behave as before.
8. As a Ticketbox user on a narrow screen, I want the Workers list to stay usable without row actions and the selected Worker panel to keep its Start and Stop controls, so that the focused Worker flow still works.

## Implementation Decisions

- The Workers list removes its Actions column from the table header and from every rendered list row. No Start or Stop button appears in the list in desktop split mode, narrow card mode or list mode.
- The selected Worker panel keeps its existing Start and Stop controls, pending labels and disabled states, and confirmation dialogs. Worker start/stop API behavior is unchanged.
- The Workers table column widths and minimum width are recalculated for the remaining six columns so the list fills its container without clipped cells at wide and minimum viewport widths.
- Worker list ordering is owned by the Worker domain list operation, not the frontend. The list reads all active Home Options in Home Option list order, builds their Worker entries, stable-sorts entries with state `running` first, then applies the requested page and size. Existing Home Option order is preserved among running Workers and among all non-running Workers.
- `GET /ticket/workers` keeps its response fields, paging defaults and failure behavior. Only its ordering contract changes: entries with state `running` come first, then the remaining entries in Home Option list order.
- The frontend renders the Worker entries in the order returned by the API and does not re-sort them.

## Contracts

### Data

No schema or stored-data change. Each active Home Option has at most one Worker entry in the Worker list; entries are not persisted and are built per request. Paging totals still count active Home Options.

### Interfaces

`GET /ticket/workers` returns the existing `{page, size, total, workers}` shape. Each Worker entry keeps all existing fields and failure codes. Ordering is `running` entries first, then all other entries in Home Option list order; the page slice is taken after that ordering.

### Config

N/A — no configuration change.

## Invariants

- A Worker entry with state `running` never appears after an entry with any other state within the ordered list.
- Two running Workers, or two non-running Workers, keep their relative Home Option list order.
- Paging is applied to the running-first ordered list, so `page`, `size`, `total` and the returned slice agree with that order.
- The selected Worker panel remains the only place in the Workers tab where Start and Stop actions exist.
- Existing Worker states, lifecycle, start/stop validation and Worker Sessions behavior stay unchanged.

## States and failure

Worker states remain `running`, `waiting`, `idle` and `stopped`. Ordering changes placement only, not state labels, transitions or failure codes. Invalid paging still returns `VALIDATION_FAILED`.

## Boundaries

There is no external system boundary. Ordering is computed in the Worker domain from database state and applied before the response is returned; no cache or lock is involved.

## Testing Decisions

Tests assert observable behavior through existing seams rather than internal implementation details.

- Worker domain List seam: a Worker list test with multiple active Home Options verifies that a running Worker comes before older/newer non-running Workers, multiple running Workers keep Home Option order, non-running Workers keep Home Option order, and paging returns the running-first slice with the correct total. It uses the existing temporary SQLite Worker list test setup; it catches ordering and paging regressions but not frontend rendering.
- Web HTTP Worker list seam: a handler test verifies `GET /ticket/workers` returns the running entry first and keeps existing paging fields and failure behavior; it catches response-level ordering drift but not visual layout.
- Embedded Workers tab frontend seam: the existing Workers tab harness test verifies the list header and rendered rows have no Actions cell or Start/Stop buttons, row cell positions reflect the six remaining columns, and the selected Worker panel still renders Start and Stop controls and runs a confirmed action. It catches markup/render regressions but not pixel layout.

## Required Skills

- `miso` — Worker domain and web handler changes.
- `tdd` — red-to-green tests at the agreed seams.
- `code-review` — Standards and Spec review before handover.

## Acceptance Criteria

- [x] The left Workers list has no Actions column and no Start or Stop buttons in any layout.
- [x] The selected Worker panel still shows Start and Stop and confirms start/stop actions.
- [x] Running Workers are ordered first by `GET /ticket/workers` before paging; non-running Workers keep Home Option order; running Workers keep Home Option order among themselves.
- [x] Workers list columns fill the table without clipped cells at wide and minimum viewport widths.
- [x] Existing Worker list paging, Worker Sessions panel and start/stop behavior remain unchanged.
- [x] Worker domain, web handler and embedded frontend tests pass, and `./scripts/check.sh` passes.

## Out of Scope

- Changing Worker lifecycle, start/stop semantics, session finish behavior or Worker Sessions display.
- Reordering waiting, idle or stopped Workers relative to each other.
- Changing other tabs or the Agent Chat view.

## Further Notes

This is a change to shipped Workers tab behavior, recorded in its own directory unless the user keeps it under a shipped spec.
