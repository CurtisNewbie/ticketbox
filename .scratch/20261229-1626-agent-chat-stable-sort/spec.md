**Status:** done

## Problem Statement

The Agents tab sorts Agent Chats within a status group by the OpenCode session's most recent
interaction time. That time changes during ordinary work and message activity, so rows move while
the user is looking at the list. The user wants the order to stay stable.

## Solution

Keep the existing status grouping (`waiting`, `working`, `idle` or `error`, running with unknown
status, not running) and stop using OpenCode interaction time for ordering. Within the same status
group, order rows by the Agent Chat row's creation time descending, then session id ascending as a
stable tie-break. OpenCode remains read for session titles and status enrichment but its
`time.updated` no longer affects Agent Chat list order.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want Agent Chats within the same status to keep their positions while
   session activity changes, so that the list does not jump around.
2. As a ticketbox user, I want waiting, working, idle or error, running with unknown status and not
   running chats grouped in the existing order, so that the status grouping stays predictable.
3. As a ticketbox user, I want chats in the same status ordered by Agent Chat creation time
   descending, so that newer chats appear first within their group.
4. As a ticketbox user, I want equal creation times ordered by session id ascending, so that the
   order is deterministic across pages and refreshes.
5. As a ticketbox user, I want attached and detached Agent Chats ordered by the same rules, so
   that attachment state does not move rows by itself.
6. As a ticketbox user, I want home and attached filters, paging and totals to keep working over
   the stable order, so that pages remain consistent.
7. As an API consumer, I want the Agent Chat list response shape and failure codes unchanged, so
   that existing clients are unaffected.
8. As a ticketbox maintainer, I want OpenCode session data to stop driving list order, so that an
   OpenCode outage or update-time change cannot reorder the list.

## Implementation Decisions

- Agent Chat list ordering becomes status rank first (`waiting`, `working`, `idle` or `error`,
  running with unknown status, not running), then Agent Chat row `createdAt` descending, then
  `sessionId` ascending.
- OpenCode session `time.updated` is no longer read or used for Agent Chat ordering; session
  metadata enrichment keeps reading ids and titles for names and status.
- Ordering remains server-side after observation, enrichment and filters, before total calculation
  and page slicing. The frontend continues rendering the server order without client-side sorting.
- Existing Agent Chat status derivation, attached grouping, home filter, paging, response shape
  and no-schema-change behaviour stay as they are.
- OpenCode session summary no longer keeps an unused decoded update timestamp.

## Testing Decisions

- Existing seams are used: the spawn domain service paged listing against temporary SQLite with
  fake tmux and OpenCode servers, and the web handler `GET /ticket/agent-chats` ordering.
- Tests pin status rank, created-time descending, session-id tie-break, ignored OpenCode update
  time, home filter before paging, page slices and totals. They must fail if ordering reverts to
  OpenCode update-time recency.
- Prior art: existing Agent Chat paging and sort-order tests in the spawn and web packages.
- No frontend change or new frontend seam is needed: the frontend already renders the server order.

## Required Skills

None — `AGENTS.md` already requires `miso` for every task in this repo; the lane adds `tdd` and
`code-review`.

## Contracts

### Data

| Entity | Columns / fields | Cardinality and guarantees |
|---|---|---|
| Agent Chat row | Existing fields unchanged: record id, session id, agent, unread, created at | One row per session id; existing unique index. `createdAt` is the sort timestamp. No new columns or indexes. |
| OpenCode session summary | Existing `id`, `parentID`, `title`, `location.directory`, outcome | Read-only upstream metadata for titles and status; no update timestamp is consumed for ordering. |

Pinned data guarantee: an Agent Chat row exists at most once per `sessionId`; the list `total`
counts unique non-deleted Agent Chat rows after lazy observation and filters, and attachments do
not multiply rows.

### Interfaces

| Interface | Request | Response | Failure codes |
|---|---|---|---|
| List Agent Chats | `GET /ticket/agent-chats`, query `page`, `size`, `home`, `attached` unchanged | Unchanged `{page, size, total, chats}`; `chats` is ordered by the new rule | Unchanged: `VALIDATION_FAILED` for invalid paging or `attached` |
| Get Agent Chat entry | `GET /ticket/agent-chats/entry?sessionId=<id>` | Unchanged shape and enrichment | Unchanged |
| OpenCode session list (read-only upstream) | Existing `GET /api/session?limit=100&order=desc` | Titles and status metadata only; update time not used for ordering | Existing OpenCode-unavailable degradation unchanged |

List ordering contract: status rank `waiting` > `working` > `idle` or `error` > running with
unknown status > not running; then Agent Chat row `createdAt` descending; then `sessionId`
ascending. Home and attached filtering apply before sorting and paging. Out-of-range pages return
an empty `chats` array with normalized `page`/`size` and current `total`.

### Config

N/A — no configuration key, default or limit changes.

## Invariants

- Ordering is a total order over the filtered Agent Chat registry and stays consistent across
  adjacent pages when Agent Chat rows do not change.
- OpenCode session update time never changes the list order.
- Within the same status, newly created Agent Chats sort before older ones; equal creation times
  break by session id ascending.
- Attached state affects running and status enrichment, not sort position directly.
- Every list response contains only the rows of its normalized page; `total` reflects the full
  post-observation, post-filter registry.
- No Agent Chat row, ticket, link or OpenCode data is written for ordering.
- Existing Agent Chat lifecycle, unread, removal, close-tmux, pager and single-entry lookup
  behaviour remain unchanged.

## States and failure

- Agent Chat status values and their derivation are unchanged: `waiting`, `working`, `idle`,
  `error`, running with unknown status, and not running.
- When OpenCode is unavailable or a session is missing from the session list, ordering is
  unaffected because it uses the Agent Chat row `createdAt`; list responses still succeed with
  existing title/status degradation.
- List validation failures, out-of-range page behaviour, empty arrays and single-entry lookup
  failure codes remain as today.
- Refresh, live events and page clamping remain owned by the existing frontend behaviour.

## Boundaries

- **OpenCode session API (read-only upstream)**: ticketbox reads the session list for titles and
  status enrichment only; it never writes to OpenCode. Ordering does not depend on OpenCode
  availability or response timing.
- **SQLite ticketbox store**: existing Agent Chat and attachment rows are read and lazily observed
  through the existing domain layer. No schema migration, new columns or direct client access.
- **Browser frontend**: fetches a page and renders `chats` in the order received, with no
  client-side sort or new persistence keys.
- **Orchestration ownership and order**: the Agent Chat domain service owns normalize/validate
  parameters → observe → resolve attachments → enrich names/status → apply home and attached
  filters → sort → count → slice. The web handler passes values and calls the service once; no new
  lock or cache is introduced, and the existing per-session observation lock stays.

## Acceptance Criteria

- [x] Agent Chat list rows are ordered by status rank, then Agent Chat `createdAt` descending,
      then `sessionId` ascending, consistently across pages.
- [x] OpenCode session `time.updated` no longer affects Agent Chat list order, including when
      OpenCode update times change or OpenCode is unavailable.
- [x] Home and attached filters, paging, totals, single-entry lookup and existing lifecycle and
      status behaviour remain unchanged and green.
- [x] Domain and web tests cover the new ordering and fail if it reverts to update-time recency.
- [x] Go tests and repository checks pass.

## Out of Scope

- Changing status rank order or status derivation.
- Client-side sorting controls, sortable headers, drag ordering or sticky row freezing.
- Changing home or attached filters, pagination, home option or ticket list ordering.
- Schema changes or new Agent Chat response fields.

## Further Notes

This change touches behaviour covered by the shipped `20261224-1019-agents-session-sort-order`
spec; that spec stays frozen and this change takes its own record. No `.scratch/issues/` tickets
are created for this change.
