**Status:** done

## Problem Statement

The Agents tab orders Agent Chats by attached state first, then status priority, then the time
their Agent Chat row was created. Row creation time does not show which session was interacted
with most recently, so an old waiting or working session stays above one the agent just answered.
The user needs the Agents tab to put live status first and, within the same status, the most
recently interacted-with session first.

## Solution

The Agents tab keeps its server-side ordering and pagination but changes the order: status
priority first (`waiting`, `working`, `idle` or `error`, running with unknown status, not
running), with no attached-first grouping, then the session's most recent interaction time
descending, then session id ascending as a stable tie-break. The interaction time is the OpenCode
session's `time.updated`, read from the session list the enrichment already fetches; when that
session is absent from the list, has no update time, or OpenCode is unavailable, the Agent Chat
row's creation time is used instead. The list, pager, home filter and response shape stay as they
are.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want Agent Chats grouped by live status first, so that sessions needing
   my attention appear above working and finished sessions.
2. As a ticketbox user, I want waiting Agent Chats before working ones, working before idle or
   error, running-with-unknown-status before not running, so that the status ordering stays
   predictable.
3. As a ticketbox user, I want Agent Chats with the same status ordered by the most recent
   interaction first, so that the session the agent just worked on is at the top of its status
   group.
4. As a ticketbox user, I want attached and detached Agent Chats ordered by the same status and
   recency rules instead of attached chats always coming first, so that a recently active detached
   session is not buried below stale attached ones.
5. As a ticketbox user, I want equal status and equal interaction time ordered by session id, so
   that the order is stable across pages and refreshes.
6. As a ticketbox user, I want rows whose live session time is unavailable to fall back to their
   Agent Chat creation time, so that every row still has a deterministic position when OpenCode is
   unavailable or the session is missing from the session list.
7. As a ticketbox user, I want the home filter, total count, paging and page contents to keep
   working over the new order, so that paging stays consistent with the visible sort.
8. As a ticketbox user, I want the Agents tab to need no manual controls, because the server
   returns rows already in this order, so that the screen stays unchanged.
9. As an API consumer, I want the Agent Chat list response shape and failure codes unchanged, so
   that existing clients are unaffected.
10. As a ticketbox user, I want the single-entry Agent Chat lookup and Agent Chat status derivation
    to remain unchanged, so that opening a chat outside the loaded page still works.

## Implementation Decisions

- The Agents list order becomes, in order: status priority `waiting`, `working`, `idle` or
  `error`, running with unknown status, not running; then most recent interaction time descending;
  then `sessionId` ascending. The previous attached-first grouping is removed from the sort;
  attachment remains part of enrichment because running and status still depend on it.
- Interaction time is the OpenCode session's `time.updated` (milliseconds), decoded from the
  existing OpenCode session list response already fetched for session titles during Agent Chat
  enrichment. No per-row message requests and no status-polling cadence change are introduced.
- If an Agent Chat's session is missing from the OpenCode session list, its `time.updated` is
  absent or zero, or the OpenCode session list cannot be fetched, that row uses the Agent Chat
  row's `createdAt` as its interaction time.
- The interaction time is used only for server-side sorting. The Agent Chat entry response shape,
  fields and failure codes stay unchanged.
- Ordering remains server-side after observation, attachment resolution, enrichment and the home
  filter, and before total calculation and page slicing. The frontend keeps rendering the
  server's order without client-side sorting.
- No database schema change is made.

## Contracts

### Data

| Entity | Columns / fields | Cardinality and guarantees |
|---|---|---|
| Agent Chat row | Existing fields unchanged: record id, session id, agent, unread, created at | One row per session id; uniqueness stays enforced by the existing unique index. `createdAt` remains the fallback interaction time. No new columns or indexes. |
| OpenCode session summary | Existing `id`, `parentID`, `title`, `location.directory`; adds decoded `time.updated` (integer milliseconds, optional) | Read from the existing session list read; a session may be absent or have no update time, in which case the Agent Chat row's `createdAt` is used. |

Pinned data guarantee: an Agent Chat row exists at most once per `sessionId`; the list endpoint's
`total` counts unique Agent Chat rows after lazy observation, and attachments do not multiply rows.
The interaction time is read from OpenCode, not stored in ticketbox.

### Interfaces

| Interface | Request | Response | Failure codes |
|---|---|---|---|
| List Agent Chats | `GET /ticket/agent-chats`, query `page`, `size`, `home` unchanged | Unchanged `{page, size, total, chats}`; `chats` is ordered by the new rule | Unchanged: `VALIDATION_FAILED` for negative `page`, negative `size`, or `size > 200` |
| Get Agent Chat entry | `GET /ticket/agent-chats/entry?sessionId=<id>` | Unchanged shape and enrichment | Unchanged |
| OpenCode session list (read-only upstream) | Existing `GET /api/session?limit=100&order=desc` | Session summaries now also decode optional `time.updated` | Existing OpenCode-unavailable fallback behavior unchanged |

List ordering contract: status priority `waiting` > `working` > `idle`/`error` > running with
unknown status > not running; then interaction time descending; then `sessionId` ascending. Home
filtering applies before sorting and paging. Out-of-range pages still return an empty `chats`
array with the requested normalized `page`/`size` and current `total`.

### Config

| Key / constant | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|

No new configuration keys or limits are introduced; existing paging defaults and maximum stay
unchanged.

## Invariants

- Ordering is a total order over the filtered Agent Chat registry and stays consistent across
  adjacent pages when data does not change.
- The sort key after status is the session's `time.updated` where available, otherwise the Agent
  Chat row's `createdAt`; a row never loses its position for lack of a live timestamp.
- Attached state no longer affects sort position directly; it still affects running and status
  enrichment.
- Every list response contains only the rows of its normalized page; `total` reflects the full
  post-observation, post-home-filter registry.
- No Agent Chat row, ticket, link or OpenCode data is written for ordering. OpenCode is read-only
  and its unavailability keeps existing fallback naming, status and recency behavior.
- Existing Agent Chat lifecycle, unread, removal, close-tmux, pager and single-entry lookup
  behavior remain unchanged.

## States and Failure

- Agent Chat status values and their derivation are unchanged: `waiting`, `working`, `idle`,
  `error`, plus running-with-unknown-status and not-running ranking for ordering.
- When OpenCode is unavailable, sessions lack `time.updated`, or a session is missing from the
  session list, sorting proceeds with the Agent Chat row's `createdAt` for that row; the list
  request still succeeds.
- List validation failures, out-of-range page behavior, empty arrays and the single-entry lookup
  failure codes remain as today.
- Refresh, live events and page clamping remain owned by the existing frontend behavior; no new
  failure mode is added.

## Boundaries

- **OpenCode session API (read-only upstream)**: ticketbox reads the existing session list for
  titles and now `time.updated`. Ticketbox never writes to OpenCode. When OpenCode is unavailable
  the existing title fallback, status degradation and createdAt recency fallback apply.
- **SQLite ticketbox store**: existing Agent Chat rows and attachment tables are read and lazily
  observed through the existing domain layer. No schema migration, no new columns, no direct
  client access. Read freshness is the current committed database state plus live checker state.
- **Browser frontend**: continues to fetch a page and render `chats` in the order received, with
  no client-side sort or new persistence keys.
- **Orchestration ownership and order**: the Agent Chat domain service owns the sequence
  normalize/validate parameters → observe → resolve attachments → enrich (names, running, status,
  interaction time) → apply home filter → sort → count → slice. The web handler only passes values
  and calls the service once; the frontend owns page state, clamping and rendering. No new lock or
  cache is introduced; the existing per-session observation lock remains.

## Testing Decisions

- Tests verify external behavior through existing seams: the Agent Chat list contract through the
  spawn domain service and web HTTP handlers, and the OpenCode session list decoding through the
  existing fake OpenCode server seam. Tests must fail if ordering is reverted to attached-first or
  createdAt-only recency.
- Domain service seam: paged listing with a fake OpenCode session list covering status priority
  (waiting, working, idle/error tie, running-unknown, not running), recency from `time.updated`
  descending, fallback to row `createdAt` when a session is missing or has zero update time,
  session id tie-break, attached rows no longer sorted first, home filter before paging, and page
  slices and totals. Prior art: existing Agent Chat paging ordering tests and session status tests
  with a fake OpenCode server.
- Web handler seam: `GET /ticket/agent-chats` returns rows in the new order for given statuses and
  session update times while keeping response shape, paging validation and failure codes. Prior
  art: existing web Agent Chat paging and list tests.
- Frontend logic seam: existing agents list normalization and rendering preserve server order; add
  or update a check only if existing coverage does not assert that no client-side reordering
  happens.
- Shared tests are updated where they encoded attached-first ordering; unrelated Agent Chat tests
  stay unchanged.

## Required Skills

None — AGENTS.md already requires `miso` for this repo.

## Acceptance Criteria

- [x] The Agent Chat list orders rows by status priority waiting, working, idle/error, running
      with unknown status, not running, with no attached-first grouping, consistently across
      pages.
- [x] Within the same status, rows are ordered by OpenCode session `time.updated` descending, then
      `sessionId` ascending; missing/zero update time or an unavailable session list falls back to
      the Agent Chat row's `createdAt`.
- [x] The OpenCode session list decoding reads optional `time.updated` from the existing session
      list response; no per-row message calls, schema change or response field change is added.
- [x] Home filtering, pagination, totals, single-entry lookup and existing Agent Chat lifecycle and
      status behavior remain unchanged and green.
- [x] Go tests, frontend logic tests and repository checks pass.

## Out of Scope

- Per-row OpenCode message fetching or message-level "last agent message" timestamps.
- New local columns or SSE-based interaction timestamp tracking.
- Client-side sorting controls or sortable table headers on the Agents tab.
- Changes to status derivation, status polling cadence, pagination, home filter behavior or Agent
  Chat lifecycle.
- Schema changes or new Agent Chat response fields.

## Further Notes

The integration branch and spec are cut from `main` as a ticketless-spec change to shipped Agents
tab behavior. No `.scratch/issues/` tickets are created for this change.
