**Status:** done

## Problem Statement

On an Agent Chat card in the Agents list, the attached ticket names in the Tickets field are plain text. When the user sees a ticket name there and wants to inspect that ticket, they must manually switch to the Tickets tab (or Deleted tab), clear filters, find the ticket and open its View dialog.

## Solution

Each attached ticket name in the Tickets field of an Agent Chat card is a clickable link-style button. Clicking one fetches that ticket, switches to the appropriate tab — Tickets for an active ticket, Deleted for a deleted ticket — and opens the ticket's View dialog. Clicking a ticket name does not open the Agent Chat row.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user viewing Agent Chats, I want each attached ticket name on an Agent Chat card to be clickable, so that I can jump straight to that ticket.
2. As a ticketbox user, I want clicking a ticket name to leave the Agents tab and open the ticket's View dialog, so that I do not have to search for the ticket myself.
3. As a ticketbox user, I want a deleted attached ticket to open in the Deleted tab, so that the View dialog shows its deleted-ticket state with the appropriate tab selected.
4. As a ticketbox user, I want several attached tickets on one Agent Chat card to each be separately clickable while keeping their comma-separated display order.
5. As a ticketbox user, I want clicking a ticket name not to open the Agent Chat row underneath it, so that the click has one clear outcome.
6. As a ticketbox user, I want a failed ticket fetch to show an error on the Agents list without switching tabs, so that I can retry.
7. As a keyboard or assistive-technology user, I want ticket names to be real buttons with accessible labels and focus behavior, so that they are reachable without a pointer.

## Implementation Decisions

- Scope is the Tickets field on Agent Chat cards only, covering both the regular Agents table/card layout and the Attached/Detached split sections that reuse the same Agent Chat row rendering. Worker panel ticket headings and Workers Current/Next cells stay unchanged.
- The logic view for an Agent Chat exposes its attached tickets as ordered items carrying ticket id and display title, in the same order as attached ticket ids, alongside the existing joined title string for tooltip/backward compatibility. Invalid or blank titles are handled the same way as today's joined text.
- Each ticket item renders as a link-style button inside the Tickets cell, separated by `, ` text so the visual output stays comma-separated. Full joined titles remain the cell tooltip.
- Clicking a ticket button stops propagation so the row click handler does not open the Agent Chat, fetches the ticket through the existing ticket get endpoint, then switches to the tab chosen from the ticket's deleted state (`restorable` true means Deleted, otherwise Tickets), then opens the existing View dialog with the fetched ticket.
- Tab switch happens before opening the View dialog so the list tab matches the ticket being viewed while the dialog loads its comments and attachment data.
- Closing a View dialog opened from an Agent Chat ticket link returns to the Agents tab; closing a View dialog opened elsewhere keeps its current tab.
- If the ticket fetch fails, the error is shown on the Agents list error area and no tab switch or View dialog occurs.

## Contracts

### Data

No schema change. Agent Chat rows already carry ordered `attachedTickets` entries `{id, title, home}`; the ticket id is the handle used to fetch the full ticket. One Agent Chat may carry many attached tickets; each is a separate link. The ticket get endpoint returns one ticket per id, including `restorable`.

### Interfaces

Uses the existing ticket get endpoint keyed by the attached ticket id and the existing tab and View dialog behavior; no new endpoint, request field or failure code. Ticket fetch failures surface through the existing Agents list error display.

### Config

N/A — no new configuration.

## Invariants

- Existing click behavior on the Agent Chat row and its Session button is unchanged.
- Ticket order and comma-separated appearance in the Tickets cell are unchanged.
- The View dialog receives the complete fetched ticket entry, so deleted tickets open with their deleted state.
- A deleted ticket opens the Deleted tab; every other ticket opens the Tickets tab regardless of its status.

## States and failure

Fetching the ticket is the first step. On success, switch tab then open View. Closing that View returns to the Agents tab. On failure, stay on the Agents tab and show the error on the Agents list.

## Boundaries

Read-only reads from the existing ticket API; no writes, locks or caches. The Agents list and the Tickets/Deleted list each load their own data when their tab becomes active.

## Testing Decisions

- Test external behavior through existing frontend seams:
  - `ticket-logic.js` pure view mapping via `scripts/frontend-test.js` for ordered ticket link items, titles, multiple tickets, missing/blank titles and non-deleted/deleted destination tab selection.
  - Embedded `index.htm` row rendering and click handler via `scripts/frontend-test.js`, following the existing pattern of extracting embedded functions and running them against fake DOM/elements: renders one button per attached ticket in order, click stops propagation, fetches the ticket, switches to Tickets or Deleted, opens View with fetched ticket, closing returns to Agents, and fetch failure shows error without navigating.
- Prior art: existing agentchat view and embedded Agents row tests in `scripts/frontend-test.js`.
- Browser verification of the embedded frontend against isolated data per the repo's frontend verification doc.

## Required Skills

None — AGENTS.md already requires `miso` for this repo.

## Acceptance Criteria

- [x] Each attached ticket title in an Agent Chat card's Tickets field is a clickable link-style button, in attached order, comma-separated.
- [x] Clicking a ticket button stops row propagation, fetches `/ticket/get?id=<id>`, switches to Tickets tab (or Deleted tab when the ticket is deleted), and opens the View dialog for that ticket.
- [x] Closing the View dialog opened from an Agent Chat ticket link returns to the Agents tab.
- [x] Multiple attached tickets are each clickable.
- [x] Fetch failure shows an error on the Agents list and stays on the Agents tab.
- [x] Existing Agent Chat row, Session button, Tickets field text tooltip and tab behavior are preserved.
- [x] Frontend logic tests, embedded behavior tests and browser verification pass.

## Out of Scope

Worker panel ticket headings, Workers Current/Next cells, ticket status filter changes, and any backend API or schema change.

## Further Notes

None.
