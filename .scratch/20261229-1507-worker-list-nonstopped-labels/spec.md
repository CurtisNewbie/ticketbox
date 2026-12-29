**Status:** done

## Problem Statement

The Workers list orders only running Workers first, so a stopped Worker can appear above an idle or waiting Worker. In the narrow split-list cards, the labels "Current Ticket" and "Next Ticket" wrap and make the card layout look cramped.

## Solution

Order every non-stopped Worker (running, waiting and idle) before stopped Workers, keeping Home Option order within the non-stopped group and within the stopped group. Rename the Worker labels "Current Ticket" and "Next Ticket" to "Current" and "Next" in the Workers list, list cards and selected Worker panel.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want non-stopped Workers ordered before stopped Workers, so that idle and waiting Workers are visible before Workers that are not running.
2. As a Ticketbox user, I want running, waiting and idle Workers to keep Home Option order among themselves, so that the order stays stable.
3. As a Ticketbox user, I want stopped Workers to keep Home Option order among themselves, so that only stopped Workers move after the non-stopped group.
4. As a Ticketbox user, I want the card labels Current and Next instead of Current Ticket and Next Ticket, so that labels fit on one line in the narrow Workers list.
5. As a Ticketbox user, I want the table header, card labels and selected Worker panel to use the same short labels, so that the screen names each field once.

## Implementation Decisions

- The Worker domain list operation stable-sorts non-stopped entries before stopped entries, then applies paging. Non-stopped states are running, waiting and idle; stopped is the only state placed after them.
- `GET /ticket/workers` keeps its response shape, paging validation and failure codes; only the ordering contract changes.
- Worker display labels change from Current Ticket to Current and from Next Ticket to Next in the list table header, list card labels and selected Worker panel detail labels.
- Existing list widths, card CSS and Worker actions stay unchanged.

## Contracts

### Data

No schema or stored-data change.

### Interfaces

`GET /ticket/workers` returns the existing shape. Ordering is non-stopped entries first in Home Option order, then stopped entries in Home Option order, with paging applied after ordering.

### Config

N/A — no configuration change.

## Invariants

- No stopped Worker appears before a running, waiting or idle Worker.
- Home Option order is preserved within the non-stopped group and within the stopped group.
- Paging agrees with the ordered list.
- The labels are Current and Next in the Workers list header, cards and selected Worker panel.

## States and failure

Worker states and lifecycle stay unchanged. Invalid paging still returns `VALIDATION_FAILED`.

## Boundaries

No external system boundary; ordering happens in the Worker domain before paging.

## Testing Decisions

- Worker domain List seam: update the existing Worker list ordering test to cover running, waiting and idle before stopped, preserving Home Option order in each group and paging across the boundary.
- Web HTTP Worker list seam: assert `GET /ticket/workers` returns non-stopped entries before stopped entries and paging stays consistent.
- Embedded Workers tab frontend seam: assert table header, card labels and panel labels show Current and Next and run the existing layout checks.

## Required Skills

- `miso` — Worker domain and web handler changes.
- `tdd` — red-to-green updates at the agreed seams.
- `code-review` — Standards and Spec review before handover.

## Acceptance Criteria

- [x] Running, waiting and idle Workers order before stopped Workers; each group keeps Home Option order.
- [x] `GET /ticket/workers` applies the new order before paging and keeps paging fields and failures.
- [x] Workers table header, list card labels and selected Worker panel labels use Current and Next.
- [x] Worker domain, web handler and embedded frontend tests pass, and `./scripts/check.sh` passes.

## Out of Scope

- Changing card CSS, table widths or Worker actions.
- Changing Worker lifecycle, start/stop semantics or Worker Sessions display.
