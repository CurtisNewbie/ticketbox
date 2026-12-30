**Status:** done

## Problem Statement

On a narrow/mobile viewport the Agents tab lists every Agent Chat in one flat card list. Attached
chats — those linked to a Ticket or currently attached to their Home — are mixed with detached
leftovers, so the user has to scan past detached chats to find the relevant ones. The desktop
expanded Agent Chat split layout already separates Attached from Detached chats, but the narrow
Agents list does not carry that grouping.

## Solution

On the narrow Agents tab, group Agent Chats into two stacked, collapsible sections: Attached above
Detached. The grouping chrome follows the narrow Tickets tab's group pattern — a bordered group
container with a header carrying the coloured group badge, the chat count and a collapse chevron —
and each group header also carries a compact per-section pager. Inside each group the existing
labeled Agent Chat card content (Session, Home, Status, Tickets) renders as divided rows of the
group, with no inner card borders. Both groups page independently on the server using the existing
attached filter. Empty groups are hidden, and both sections are expanded by default with collapse
state kept in memory.

Validated prototype: variant A (Collapsible Groups) on branch `prototype-agents-mobile-layout`,
uploaded as Ticket Artifact `201MB16K04GHRSRKF4WS63HDFX4` (ticket comment).

## Repos

- ticketbox — base `main`

## User Stories

1. As a narrow-viewport Agents tab user, I want attached Agent Chats grouped above detached Agent
   Chats, so that I can find chats tied to Tickets or Homes without scanning detached leftovers.
2. As a narrow-viewport Agents tab user, I want each group labelled with an Attached or Detached
   badge and the group's chat count, so that I can tell the groups apart and see how many chats
   each holds.
3. As a narrow-viewport Agents tab user, I want to collapse and expand each group with a chevron,
   so that I can hide the chats I am not interested in while keeping the other group visible.
4. As a narrow-viewport Agents tab user, I want both groups expanded by default, so that opening
   the Agents tab shows all chats without an extra tap.
5. As an Agents tab user, I want the collapse state to persist in memory across re-renders within
   the session, so that a status refresh does not reopen a group I collapsed.
6. As a narrow-viewport Agents tab user, I want each group to page independently with its own
   compact pager, so that I can move through attached or detached chats without affecting the other
   group's page.
7. As a narrow-viewport Agents tab user, I want a group with zero matching chats to be hidden, so
   that the list only shows groups that have content.
8. As a narrow-viewport Agents tab user, I want the existing "No agent chats yet." empty state
   when both groups have no chats, so that the empty list still explains itself.
9. As a narrow-viewport Agents tab user, I want each chat row inside a group to keep its existing
   labels and controls — Session title, Worker badge, unread dot, Home, Status pill, clickable
   Ticket titles — so that grouping changes only the layout around the rows.
10. As a narrow-viewport Agents tab user, I want the long-press/context menu, row selection and
    opening a chat to keep working on grouped rows, so that no existing interaction is lost.
11. As a narrow-viewport Agents tab user, I want the grouped list to appear both when no chat is
    open and behind an open chat dialog, so that the list looks consistent while a chat is open.
12. As a narrow-viewport Agents tab user, I want opening and closing a chat, status and unread
    refreshes, and breakpoint changes to preserve the grouped list, so that the grouping survives
    normal Agents tab lifecycles.
13. As an Agents tab user, I want the existing narrow-group visual conventions — bordered section,
    sticky header, coloured badge, muted count, rotating chevron — so that the Agents tab matches
    the narrow Tickets tab.
14. As a desktop Agents tab user, I want the standalone Agents table to keep its single list and
    Attached column unchanged, so that desktop behaviour is not affected.
15. As an Agents tab user with a chat open on desktop, I want the expanded split layout's
    Attached/Detached sections to stay as shipped, so that the desktop expanded layout is not
    disturbed.
16. As a narrow-viewport Agents tab user, I want list and pager failures to show the existing error
    row and stale section responses to be ignored, so that a slow or failed request never renders
    stale group contents.
17. As a narrow-viewport Agents tab user, I want the page to have no horizontal overflow and the
    group headers to fit the narrow viewport, so that the grouped list is usable on a phone.

## Implementation Decisions

- The narrow Agents list adopts the attached/detached section split that the desktop expanded Agent
  Chat layout already provides. The existing section definitions (`Attached` then `Detached`) and
  member meaning stay unchanged: attached chats are those linked to a Ticket or currently attached
  to their Home.
- Grouping applies whenever the narrow Agents list is shown: the standalone narrow Agents list and
  the narrow list behind an open Agent Chat dialog. The desktop standalone Agents table and the
  desktop expanded split layout remain as shipped.
- Each section fetches its own page from the existing Agent Chat list endpoint with the `attached`
  filter (`attached=true` for Attached, `attached=false` for Detached), page and size, plus the
  selected Home filter. Each section remembers its own page, size, total and last response.
- The per-section compact pager reuses the existing desktop split-section pager semantics: previous
  and next buttons, `‹ current / pages ›` label, accessible group/prev/next labels naming the group,
  disabled states for first/last page and while that section has a request pending. The paging
  label and total use the existing Agent Chat pager wording.
- A Home filter change or Reset refetches both sections from page 1 and discards in-flight
  responses from the prior request generation, matching the desktop split-section behaviour.
- The narrow group container and header reuse the narrow Tickets tab's group visual language:
  bordered rounded group box, sticky header with the group's coloured badge, muted count text,
  chevron rotating when collapsed, and rows separated by inner borders inside the box. The group
  header also hosts the compact pager. Attached uses the accent-blue group badge tone; Detached
  uses the neutral-gray group badge tone, matching the desktop split section badges.
- Group sections are expanded by default. Collapse state is kept in memory per group for the
  session (not persisted) and survives re-renders and breakpoint transfers within that session.
- Inside a group, chat entries keep the current narrow agent card content and CSS (Session title
  button with Worker badge and unread dot, Home, Status pill, Tickets links) arranged as divided
  rows of the group container rather than separate bordered cards. The narrow `Attached` card cell
  stays hidden because the group badge carries that information.
- A section with zero total is not rendered. When both sections have data and both totals are
  zero, or no section data is loaded yet, the narrow list shows the existing "No agent chats yet."
  empty state instead of empty group chrome. Loading, error display and stale-generation handling
  follow the existing Agents list error path.
- The narrow Agents list reuses the existing server-backed section loading and rendering path
  where practical, extended to render the narrow collapsible group presentation, and preserves the
  existing Agent Chat row interactions (click to open, long-press/context menu, keyboard context
  menu, ticket link buttons, selection state, unread/status updates).
- No backend, API, DTO, schema, config or `misoapi` change is required: the existing
  `GET /ticket/agent-chats` endpoint already filters by `attached`, reports the filtered total and
  rejects invalid `attached` values. The agent chat list response shape is unchanged.

## Contracts

### Data

N/A — no data or schema change. The existing Agent Chat list response shape is reused unchanged.
Each Agent Chat row is addressed by its single session id; the list endpoint returns many chats
per request and the filtered total for the group.

### Interfaces

N/A — no API change. Rendering consumes the existing `GET /ticket/agent-chats` response
(`page`, `size`, `total`, `chats[]`) with its existing `attached=true|false` filter and failure
codes (`VALIDATION_FAILED` for invalid paging or `attached` value).

### Config

N/A — no new configuration knob. Existing list page size and Home filter behaviour apply.

## Invariants

- Attached chats always render above Detached chats on the narrow Agents list.
- Group contents come only from the matching server-filtered response for that group; a chat never
  appears in the wrong group.
- A section's pager never pages another section.
- Desktop standalone Agents table and desktop expanded split layout behaviour stay unchanged.
- Every chat row keeps its existing interactions and accessible labels.

## States and failure

- Per group: no data loaded yet (no section rendered), loading with existing data (pager disabled
  while pending), loaded with total > 0 (rendered, expanded or collapsed per in-memory state),
  loaded with total = 0 (hidden), request failed (existing Agents error row shown, previous data
  retained as the current Agents list does).
- Collapse state is in-memory only; there is no persistence and no server state.
- No new retry boundary: refresh, filter change and pagination trigger the existing list reload
  path.

## Boundaries

N/A — frontend-only change with no external system writes, no cache and no lock. Orchestration is
the frontend's existing Agents list loader: it issues the two section requests in parallel, checks
request generations before applying responses, then renders sections and updates the opened chat
state from the merged list.

## Testing Decisions

- Tests verify observable behaviour through the existing frontend test harness rather than
  internal helper names: narrow viewport renders Attached and Detached groups in order; group
  headers show badge, count and pager; collapse toggles row visibility and `aria-expanded` and
  survives re-render; each group requests its own `attached=true|false` page and paging one group
  does not change the other; empty groups hide and both-empty shows the empty state; rows keep
  Worker badge, unread dot, status pill, ticket links, open/context-menu handlers; desktop
  standalone table and desktop split sections remain unchanged.
- CSS rules are asserted in the existing frontend style tests: narrow group container/header,
  divided rows without inner card borders, pager placement and narrow no-overflow constraints.
- Prior art: the existing desktop split-section tests and narrow Tickets group/CSS tests in the
  frontend test script, plus the isolated-browser verification procedure for narrow and desktop
  viewports.
- Implementation follows TDD at these seams; final gate is the full `./scripts/check.sh` suite in
  the worktree, plus browser verification at a narrow viewport (no horizontal overflow) and a
  desktop viewport (standalone table and split sections unchanged).

## Required Skills

- `miso` — required by AGENTS.md at task start; no backend change is expected.
- `tdd` and `code-review` — required by dev-flow for implementation and review.

## Acceptance Criteria

- [x] Narrow Agents tab renders a collapsible Attached group above a collapsible Detached group,
      styled like the narrow Tickets groups: bordered group container, sticky header with coloured
      badge, muted chat count and rotating chevron.
- [x] Both groups are expanded by default; clicking a group header toggles its rows and
      `aria-expanded`, and the collapse state is remembered in memory across re-renders.
- [x] Each group pages independently through the existing Agent Chat list endpoint with
      `attached=true` / `attached=false`; its header pager shows the correct page/pages label and
      previous/next disabled states and never pages the other group.
- [x] A group with zero total is hidden; when both groups are empty the existing "No agent chats
      yet." empty state is shown.
- [x] Chat rows inside a group keep existing narrow card content and actions — Session title,
      Worker badge, unread dot, Home, Status pill, Ticket links, long-press/context menu, row
      selection and open chat — as divided rows without inner card borders.
- [x] Grouped narrow list is shown both standalone and behind an open chat dialog, and survives
      status/unread refresh, opening/closing a chat and breakpoint changes.
- [x] Desktop standalone Agents table (single list, Attached column) and desktop expanded split
      layout Attached/Detached sections are unchanged.
- [x] Stale responses are ignored and list errors use the existing Agents error row.
- [x] Frontend tests, CSS checks, `./scripts/check.sh`, and isolated-browser verification at narrow
      and desktop viewports pass; narrow viewport has no horizontal overflow.

## Out of Scope

- Backend, API, DTO, schema, config or `misoapi` changes.
- Splitting the desktop standalone Agents table.
- Changing the desktop expanded split layout's Attached/Detached sections.
- Changing the Attached/Detached definition or chat removal eligibility.
- Making the Home filter/search controls visible on narrow viewports.
- New chat actions, sorting options or global search.
- Merging the prototype branch or prototype code into main.

## Further Notes

The previous shipped spec `.scratch/20261229-1447-attached-detached-chats/spec.md` explicitly left
the narrow Agents list unchanged; it stays frozen as reviewed and this change has its own record.
Prototype: variant A (Collapsible Groups) on branch `prototype-agents-mobile-layout`, worktree
`../ticketbox-prototype-agents-mobile-layout`, uploaded as Ticket Artifact
`201MB16K04GHRSRKF4WS63HDFX4` on the ticket comment.
