**Status:** done

## Problem Statement

The Agents tab lists every Agent Chat in one unpaged table. As sessions accumulate, the table
becomes hard to scan and every visit fetches and renders the full registry. The Tickets and Home
Options tabs already page through a server-side list with a pager, but the Agents tab has no
pagination controls. The Agents tab needs the same server-backed paging so the user sees one page
at a time and the list stays manageable.

## Solution

The Agents tab gains pagination matching the existing Tickets and Home Options tables: a Previous
/ Page X of Y · N agent chats / Next pager and a frontend page size of 10. The Agent Chat listing
endpoint accepts `page` and `size` and returns the current page together with the effective page,
size and total count. The server orders the full registry consistently across pages: attached
Agent Chats first, then by live status priority (more active first), then newest created first and
session id as the final tie-break. Refresh and live change events refetch the current page and
clamp to the last page when the list shrinks; entering the Agents tab starts at page 1 like the
other tabs. Opening an Agent Chat whose session is not on the loaded page still shows its status in
the chat header through a single-entry lookup.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the Agents tab to show one page of Agent Chats at a time, so that
   the list stays readable as the number of sessions grows.
2. As a ticketbox user, I want Previous and Next buttons plus a Page X of Y indicator on the
   Agents tab, so that I can move between pages without loading the whole registry.
3. As a ticketbox user, I want the pager to show the total Agent Chat count and disable Previous
   on the first page and Next on the last page, so that I know where I am and cannot navigate past
   the bounds.
4. As a ticketbox user, I want the Agents tab pagination to match the Tickets and Home Options
   tables in page size and pager wording, so that the screens behave consistently.
5. As a ticketbox user, I want Agent Chats attached to tickets to appear before detached ones, so
   that agents I am actively working with stay easiest to reach.
6. As a ticketbox user, I want Agent Chats ordered by live status priority with more active ones
   first, then newest created first and session id as a stable tie-break, so that the ordering is
   predictable across pages.
7. As a ticketbox user, I want clicking Refresh on the Agents tab to refetch the current page and
   its total, so that the visible rows are current without losing my place.
8. As a ticketbox user, I want agent change and attachment events to refresh the current Agents
   page, so that live updates keep the table accurate without jumping me back to page 1.
9. As a ticketbox user, I want entering the Agents tab to start on page 1, so that the tab opens
   from the top like the Tickets and Home Options tabs.
10. As a ticketbox user, I want removing an Agent Chat from the last page to move me back to the
    last page that still has rows, so that I never remain on an empty page after the list shrinks.
11. As a ticketbox user, I want previous/next navigation and refresh failures to behave like the
    other tabs, keeping background refresh errors quiet and manual refresh errors visible.
12. As a ticketbox user, I want opening an Agent Chat from a ticket View dialog or another source
    to show the correct status pill in the chat header even when that session is not on the loaded
    Agents page, so that pagination does not regress the chat dialog.
13. As a ticketbox user, I want the chat header status to keep updating when events arrive for the
    opened session while it is off-page, so that the chat dialog shows current running and status
    information.
14. As a ticketbox user, I want the chat header to omit the status pill when the opened session's
    Agent Chat entry cannot be found, so that the dialog degrades cleanly.
15. As an API consumer, I want the Agent Chat list endpoint to accept `page` and `size` with the
    same validation and defaults as the ticket list endpoint, so that paged consumers behave
    predictably.
16. As an API consumer, I want the Agent Chat list response to return the effective page and size
    together with the total count and the page's chats, so that the pager is driven by the server
    rather than a client-side slice.
17. As an API consumer, I want a single Agent Chat entry lookup by session id, so that the chat
    dialog can display status for a session outside the loaded page.
18. As a ticketbox user, I want the existing Agent Chat lifecycle, unread, removal, close-tmux and
    status behaviour to remain unchanged apart from ordering and paging, so that pagination does
    not alter what the Agents tab means.

## Implementation Decisions

- Ordering is decided server-side after existing Agent Chat enrichment, because status priority and
  attachment state depend on live attachment and checker data. The order is: attached Agent Chats
  (at least one attached ticket) first; then status priority `waiting`, `working`, `idle` or
  `error`, running with unknown status, then not running; then `createdAt` descending; then
  `sessionId` ascending.
- Pagination is applied after observation, attachment resolution, enrichment and sorting, so the
  total and page slice reflect the complete current registry. Existing lazy observation still runs
  before counting and listing.
- The Agent Chat domain service owns observation, attachment resolution, enrichment, sorting, total
  calculation, page slicing and page/size validation and normalization. The web handler passes the
  request values and calls that service once. No new lock or cache is introduced; the existing
  per-session observation lock remains. The frontend sends the page and page size and renders the
  server's page and total; it never fetches the full list and slices it in the browser.
- The list endpoint accepts optional `page` and `size`. Behavior matches the ticket list through the
  shared list paging validation: page and size are non-negative integers; `page` 0 normalizes to 1;
  `size` 0 normalizes to 15; maximum size is 200; negative values and size above 200 are validation
  errors. The response carries the effective `page`, `size`, `total` and the page's `chats` array.
- The frontend requests page size 10 using the existing default list page size and adds a pager
  footer to the Agents view matching the Tickets and Home Options pager markup and wording.
  Previous and Next are disabled at the first and last page.
- Entering the Agents tab resets its page to 1. Refresh, SSE agent change events and attachment
  change events refetch the current page and total while preserving the page; quiet refreshes stay
  silent on failure and manual refreshes surface errors as they do today.
- If a response's total implies the current page is beyond the last page, the frontend clamps to the
  last page and refetches it. A total of zero resolves to page 1. Removal success refetches with the
  same clamping behavior.
- A single-entry Agent Chat lookup endpoint by `sessionId` returns one enriched entry with the same
  fields and enrichment as a list row. It applies the same lazy observation behavior as listing; if
  no row exists after observation it fails with `AGENT_CHAT_NOT_FOUND`; a missing or blank
  `sessionId` is a validation error.
- The chat dialog keeps an explicit opened-chat entry separate from the loaded Agents page so its
  header status works when the session is off-page. It fetches that entry on open when the session
  is absent from the current page, refreshes it on agent change events for the opened session and
  on attachment-change events while a chat is open, and updates or clears the header status from
  it. If the lookup reports not found, the header shows no status pill.
- No Agent Chat table schema change is made; ordering uses existing persisted fields and live
  enrichment state.

## Contracts

### Data

| Entity | Columns / fields | Cardinality and guarantees |
|---|---|---|
| Agent Chat row | Existing fields unchanged: record id, session id, agent, unread, created at | One row per session id; session id uniqueness is enforced by the existing unique index. No new columns or indexes. |
| Attachments | Derived from existing active spawns, followed remarks and non-deleted ticket links | One session may attach many tickets; attachment state is derived, not stored on the Agent Chat row. |

Pinned data guarantee: an Agent Chat row exists at most once per `sessionId`; the list endpoint's
`total` counts unique Agent Chat rows after lazy observation, and attachments do not multiply rows.
No data shape changes for tickets, links or status values.

### Interfaces

| Interface | Request | Response | Failure codes |
|---|---|---|---|
| List Agent Chats | `GET /ticket/agent-chats`, query `page` optional int, `size` optional int | `{page, size, total, chats}`; `page` and `size` are effective normalized values; `total` is the full count; `chats` is the current page's enriched entries and is `[]` when empty | `VALIDATION_FAILED` for negative `page`, negative `size`, or `size > 200` |
| Get Agent Chat entry | `GET /ticket/agent-chats/entry?sessionId=<id>` | `{chat: AgentChatEntry}` with the same enriched field set as a list row | `VALIDATION_FAILED` for missing/blank `sessionId`; `AGENT_CHAT_NOT_FOUND` when absent after observation |
| Frontend Agents list request | `GET /ticket/agent-chats?page=<page>&size=10` | Same list response; pager drives `page` from server response | Same as list endpoint |
| Frontend pager | Previous / Page X of Y · N agent chat(s) / Next | `Page X of Y \u00b7 N agent chats` with singular `agent chat` when total is 1 | None |

List ordering contract: attached first, then status priority `waiting` > `working` > `idle`/`error`
> running with unknown status > not running, then `createdAt` descending, then `sessionId`
ascending. A page beyond the last page returns an empty `chats` array with the requested normalized
`page`/`size` and the current `total`; the server does not silently clamp the requested page.

### Config

| Key / constant | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|
| Frontend list page size | constant | positive integer | 10 | Frontend logic | Agent list requests send this as `size`; shared with existing list tables |
| Agent list `size` default | request normalization | 0 normalizes to 15 | 15 | Agent list service (shared paging helper) | Applied when request omits `size` or sends 0 |
| Agent list `size` maximum | request validation | 1..200 | 200 | Agent list service (shared paging helper) | Values above 200 fail validation |
| Agent list `page` default | request normalization | negative invalid; 0 normalizes to 1 | 1 | Agent list service (shared paging helper) | Applied when request omits `page` or sends 0 |

No new configuration keys are introduced. These values mirror the existing ticket listing rules.

## Invariants

- Every list response contains only the rows of its normalized page; `total` is independent of
  `page` and reflects the full post-observation registry.
- Ordering is a total order over the registry and stays consistent across adjacent pages when data
  does not change.
- Lazy observation of attached sessions runs before counting and pagination; a request's own
  observation is reflected in its response total and lines.
- The frontend never renders an out-of-range page after a successful refresh or removal; it clamps
  to the last page and refetches.
- The frontend never fetches the full Agent Chat list to page locally.
- An opened Agent Chat's header status uses the loaded page entry when present and the single-entry
  lookup when absent; a not-found result removes the status pill without breaking the chat dialog.
- Existing Agent Chat lifecycle, removal rules, close-tmux rules, unread state and status
  degradation when opencode is unavailable remain unchanged.
- Refresh failures during quiet background refreshes remain silent; manual refresh and explicit
  interactions still surface errors.

## States and Failure

- Valid list requests normalize `page` and `size` and always return the wrapper with an array
  `chats`; an empty registry returns `total: 0`, `page: 1` (or normalized request page), `size` and
  `chats: []`.
- Invalid list requests return `VALIDATION_FAILED` with the existing ticket-list wording semantics:
  negative page, negative size, and size above 200.
- Single-entry lookup validates `sessionId`, observes as listing does, and returns
  `AGENT_CHAT_NOT_FOUND` when no row is present. `VALIDATION_FAILED` covers missing or blank ids.
- A list response whose `page` is beyond the last page is valid server behavior (empty page); the
  frontend is responsible for detecting it from `total` and `size`, clamping to the last page
  (minimum 1) and refetching. Zero total resolves to page 1.
- SSE agent change and attachment events while on the Agents tab refetch the current page; if rows
  disappeared and the page is now out of range, the same clamp-and-refetch applies. Removing an
  attached-less row uses the same post-removal refetch and clamp path.
- Single-entry lookup failure for the opened chat degrades by omitting the header status pill; it
  does not close the dialog or clear messages. Other chat dialog errors keep their existing
  behavior.
- Opencode unavailability keeps existing fallback naming and empty status behavior; the ordering
  then ranks entries without known status by the running-with-unknown-status bucket or the not
  running bucket according to their enriched running state.

## Boundaries

- **OpenCode session API (read-only upstream)**: existing session title and session status reads
  supply enrichment used by names and status priority. Ticketbox does not write to OpenCode; when
  OpenCode is unavailable, existing fallbacks apply and ordering uses the remaining enriched state.
- **SQLite ticketbox store**: existing Agent Chat rows and ticket/attachment tables are read and
  observed through the existing domain layer; no schema migration and no direct client-side access.
  Observation writes follow the existing per-session lock and lazy-create order before the listing
  reads, counts, sorts and slices. Read freshness is the current committed database state plus live
  checker state.
- **Browser frontend**: reads the list page and single-entry responses over the existing HTTP API;
  sends paging parameters and renders the server total. No new persistence keys are added. Existing
  SSE event streams drive refresh triggers.
- **Orchestration ownership and order**: the Agent Chat domain service owns the sequence
  normalize/validate parameters → observe → resolve attachments → enrich (names, running, status) →
  sort → count → slice; the web handler only passes values and calls the service once; the frontend
  owns page state, clamping and rendering. No new cache or lock is added.

## Testing Decisions

- Tests verify external behavior through existing highest seams: the Agent Chat list contract
  (ordering, total, paging, validation, single-entry lookup) through the spawn domain service and
  web HTTP handlers, and pure frontend paging behavior through the exported frontend logic module.
- Domain service seam: paged listing and single-entry lookup against temporary SQLite with fake
  launcher, checker and opencode, covering validation/normalization, ordering by attachment, status
  priority, created time and session id, page slices, total, out-of-range and huge pages, lazy
  observation and single-entry enrichment/not-found. Prior art: existing spawn Agent Chat row-info,
  link and status tests.
- Web handler seam: GET `/ticket/agent-chats` returns `page/size/total/chats`, validates negative
  page, negative size and size above 200, normalizes page 0 and size 0, returns empty arrays,
  handles huge out-of-range pages, and GET `/ticket/agent-chats/entry` validates/returns/not-founds
  through the miso gin router with temporary SQLite. Prior art: existing web Agent Chat tests.
- Frontend logic seam: exported pure functions for the Agents list URL builder (page and size),
  response normalization (page/size/total/chats), pager labels and bounds, pending-state button
  disabling, last-page clamp calculation, page loading with clamp-and-refetch using an injected
  fetcher, and opened-chat status lookup source; tests in the existing frontend logic suite, plus
  markup/behavior checks for the Agents pager, pending navigation guard, refresh/event wiring and
  chat header status fallback. Prior art: existing home option list URL/data tests and frontend
  structural tests.
- Tests must fail when the behavior is reverted: paging tests assert a second page returns
  different rows and a total, ordering tests distinguish attached/status/created/session rules,
  clamp tests exercise an out-of-range page and refetch URL, huge-page tests exercise overflow
  safety, pager navigation tests exercise duplicate-click blocking, and header status tests open
  an off-page session.

## Required Skills

None — AGENTS.md already requires `miso` for this repo.

## Acceptance Criteria

- [x] The Agent Chat list endpoint accepts optional `page` and `size`, normalizes `page` 0 to 1 and
      `size` 0 to 15, rejects negative values and `size > 200` with `VALIDATION_FAILED`, and returns
      `{page, size, total, chats}` with an empty array when there are no rows.
- [x] The server orders Agent Chats by attached first, then status priority waiting, working,
      idle/error, running with unknown status, not running, then createdAt descending, then
      sessionId ascending, consistently across pages.
- [x] The server returns only the current page slice while reporting the full total, and returns an
      empty page for out-of-range pages.
- [x] The single-entry lookup endpoint returns one enriched Agent Chat by `sessionId`, validates a
      missing/blank id, and returns `AGENT_CHAT_NOT_FOUND` when absent after lazy observation.
- [x] The Agents tab shows a Previous / Page X of Y · N agent chats (singular for one) / Next
      pager matching the existing tables, requests page size 10, disables pager buttons at bounds,
      and resets to page 1 when entering the tab.
- [x] Refresh, SSE agent-change events and attachment-change events refetch the current Agents page
      and total; quiet failures stay silent and manual failures remain visible.
- [x] Removing an Agent Chat or otherwise shrinking the list clamps an out-of-range current page to
      the last page and refetches it; zero total resolves to page 1.
- [x] Opening an Agent Chat whose session is not on the loaded page shows the correct header status
      through the single-entry lookup, updates on events for the opened session, and omits the
      status pill when the entry is not found.
- [x] Existing Agent Chat lifecycle, unread, removal, close-tmux, status-degradation and chat
      message behavior remain green in the existing tests.
- [x] Go tests, frontend logic tests and repository checks pass; no Agent Chat schema change is
      introduced.

## Out of Scope

- A page-size selector or user-configurable page size on the Agents tab.
- Search, filters, sorting controls or grouping on the Agents tab.
- Behavior changes to pagination on other tabs (the shared paging helper preserves existing behavior).
- Changes to Agent Chat lifecycle, unread semantics, removal rules, close-tmux rules, OpenCode
  session polling or status derivation.
- Schema changes or new Agent Chat columns.
- Remote/mobile-specific pagination layout changes beyond the responsive behavior of the existing
  pager pattern.

## Further Notes

The integration branch and spec are cut from `main`. The feature build follows the existing
ticketless-spec small-change path: no `.scratch/issues/` tickets are created for this change.
