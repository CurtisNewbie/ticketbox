**Status:** done

## Problem Statement

Opening an Agent Chat or switching back to one is slow when the session has stored `/compact`
Command messages. Every message-history read walks the session's entire OpenCode message page
chain from newest to oldest and maps every message on every page, so a long session with old
`/compact` messages takes over a second per open or live refresh. The user sees the chat load
slowly and reload completely fresh each time they switch sessions.

## Solution

Keep the existing Agent Chat transcript and `/compact` Command placement exactly as it is, but
stop reading the whole OpenCode page chain on every message-history request. A read fetches the
requested page, checks only the anchored messages that matter for placing local Commands, and
fetches the preceding page boundary only when a Command without a live anchor needs it. Only the
requested page's message content is mapped; older pages are no longer fetched or mapped.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want opening a chat with old `/compact` Commands to load at the same
   speed as a chat without them, so that switching sessions does not feel slow.
2. As an Agent Chat user, I want live refreshes of a chat with `/compact` Commands to stay fast, so
   that streaming updates do not stall.
3. As an Agent Chat user, I want every accepted `/compact` Command to keep appearing in its exact
   place after reload, reopen and paging, so that no transcript behavior changes.
4. As an Agent Chat user, I want a `/compact` anchored after a message on the requested page to
   appear after that anchor, in send order, so that the command-then-compaction ordering stays
   intact.
5. As an Agent Chat user, I want a `/compact` whose anchor is on another page to appear only on
   that page, so that each command appears exactly once across a full scroll traversal.
6. As an Agent Chat user, I want a `/compact` whose anchor message no longer exists to keep its
   time-based page placement, so that old commands do not disappear or duplicate.
7. As an Agent Chat user on an older page, I want a missing-anchor command placed using the same
   page-boundary rule as before, so that gap timestamps keep landing on the older page.
8. As an Agent Chat user, I want a chat with no `/compact` Commands to keep its existing single-page
   read, so that ordinary chats are unaffected.
9. As an Agent Chat user, I want a failed anchor check to fail the message request with the existing
   error behavior rather than silently misplace a command, so that placement never drifts silently.
10. As a ticketbox developer, I want the messages API response shape, cursors and failure codes
    unchanged, so that the frontend and tests keep working without changes.
11. As a ticketbox developer, I want the read to stay stateless with no new cache or database
    table, so that no invalidation or lifecycle complexity is added.
12. As a ticketbox developer, I want the OpenCode page reads to stay read-only and owned by the
    Agent Chat message read path, so that the boundary with OpenCode remains clear.
13. As a ticketbox developer, I want tests at the existing web and domain seams to prove older
    pages are not fetched when not needed and placement is unchanged, so that performance
    regressions are caught.

## Implementation Decisions

- Scope is the Agent Chat message-history read path only. The HTTP API, response fields, cursor
  format and frontend behavior do not change.
- The read no longer walks the OpenCode message page chain whenever the session has local Command
  rows. It fetches the requested page directly (the newest page for an empty cursor, an older page
  for a non-empty cursor) as it does today, and does not fetch or map other pages except as needed
  below.
- Only the requested page's raw messages are mapped into Agent Chat messages, settled forms and
  tool parts, including image decoding. Messages on other pages are never mapped.
- Placing local Command rows for the requested page works per Command:
  - If the Command's anchor message id is present in the requested page's raw entries, the Command
    belongs to the requested page and is inserted after that anchor entry in send order, using the
    existing visible-position rule. No OpenCode lookup is made for that anchor.
  - If the Command has a non-empty anchor message id that is not present on the requested page,
    the read checks that single OpenCode message by id. A successful response means the anchor
    still exists on another page, so the Command does not belong to the requested page. A
    not-found response with the OpenCode message-not-found tag means the anchor no longer exists,
    so the Command falls back to time placement. Any other failure fails the message request with
    the existing error mapping and location recovery. Repeated anchor ids within one request share
    one lookup.
  - If the Command has an empty anchor id, it uses time placement directly.
- Time placement decides whether a Command belongs to the requested page using the requested
  page's own raw oldest timestamp, the next-page cursor and, only when the requested page is older
  than the newest page, the previous page's oldest raw timestamp:
  - The newest page (empty request cursor) owns a Command when the page has no older page, or when
    the Command's local creation time is greater than or equal to the page's oldest raw timestamp.
  - An older requested page that is the last page owns a Command when the Command's local creation
    time is older than the newer page's oldest raw timestamp.
  - An older requested page that is not the last page owns a Command when the Command's local
    creation time is greater than or equal to the requested page's oldest raw timestamp and older
    than the newer page's oldest raw timestamp.
  - The previous (newer) page is fetched through the requested page's previous cursor at most once
    per request, and only when at least one Command needs that boundary. Its failure uses the
    existing page-read failure mapping.
- Ordered multi-Command placement for the requested page, duplicate Command handling and command id
  stability are unchanged.
- Orchestration ownership stays in the Agent Chat domain read path: fetch the requested page, load
  local Commands, resolve anchor membership and any previous-page boundary, merge Commands into
  the requested page, then return. The read remains stateless, takes no lock, writes no database
  rows and introduces no cache.
- The existing `/compact` send, storage, removal and frontend flows are unchanged.

## Testing Decisions

- Test observable behavior at the existing seams, not private helper structure:
  - Web HTTP handler tests exercise `GET /ticket/agent-chats/messages` with the fake OpenCode HTTP
    service and temporary SQLite database, asserting returned messages and the upstream OpenCode
    requests made.
  - Domain tests extend the existing fake OpenCode message-history tests for placement across
    pages and cursors.
- Good tests assert returned message order, membership and upstream request behavior, not internal
  function calls.
- Cases to cover:
  - A session with many older OpenCode pages and a Command anchored on the newest page: the read
    returns the same messages as before and does not fetch any older page.
  - A Command anchored on another page: a single-message anchor lookup shows it exists elsewhere,
    so it is absent from the requested page and present once on its own page.
  - A Command whose anchor lookup returns message-not-found: it falls back to time placement on
    the newest, a middle, and the last page, including the gap rule.
  - A non-not-found anchor lookup failure returns the existing error code.
  - The previous page boundary is fetched only for an older requested page with a missing-anchor
    Command, and a failure of that fetch returns the existing error code.
  - Duplicate anchors in one session make one anchor lookup per request.
  - A session with no local Commands keeps the single-page read and unchanged response.
  - Only the requested page's message content is decoded/mapped (e.g. image payloads on older
    pages are not decoded and do not fail or appear).
- Final gate: the repository check script covering Go tests and frontend checks.

## Required Skills

None — `AGENTS.md` already requires `miso` for every task in this repo; the lane adds `tdd` and
`code-review`.

## Acceptance Criteria

- [x] A session with local `/compact` Command rows and many older OpenCode message pages returns
      the newest page without fetching or mapping older pages when Command anchors resolve on the
      requested page.
- [x] Anchor-present Commands appear after their anchor in send order exactly as before.
- [x] Anchor-on-another-page Commands are excluded from the requested page via a single-message
      anchor check and appear exactly once on their own page.
- [x] Missing-anchor Commands keep the existing time-based placement on newest, middle, last and
      gap boundaries.
- [x] Non-404 anchor check failures and previous-page fetch failures return the existing error
      codes with location recovery intact.
- [x] Sessions without local Commands keep the existing single-page read and response.
- [x] The messages API response shape, cursors and failure codes are unchanged.
- [x] The repository check script passes.

## Out of Scope

- Frontend per-session message caching or rendering changes.
- Caching message history across requests or storing assigned pages in the database.
- Schema changes.
- Changing Command placement semantics, ordering, duplicate rules or the local `/compact` storage
  lifecycle.
- OpenCode API changes or message-history optimizations unrelated to the local Command page-chain
  walk.

## Further Notes

- Measured before the change: a session with two `/compact` rows, 3050 messages and 61 OpenCode
  pages took about 1.24s per message-history read; sessions without `/compact` rows took about
  0.04s. Sessions with command rows correlated with page count and read time.
- The shipped agent-chat-compact-command-echo spec remains frozen and stays as reviewed; this spec
  covers the read-path mechanism change.

## Contracts

### Data

No table, column or index changes. The existing local Command table is unchanged: each row is one
accepted `/compact` Command; a session holds many rows; `after_message_id` may repeat across rows;
uniqueness remains on `record_id` only. The message-history read writes no rows.

### Interfaces

`GET /ticket/agent-chats/messages` — request query parameters (`sessionId`, optional `cursor`) and
response fields (`sessionId`, `maxImages`, `artifacts`, `messages`, `queuedMessages`, `nextCursor`,
`pendingForms`, `pendingPermissions`, `settledForms`) are unchanged. Failure codes and their
mappings are unchanged, including session-not-found, location-not-found recovery, agent service
unavailable and agent chat failed.

Upstream OpenCode reads used by the message-history read: the requested message page read is
unchanged; the single-message read is used only to test whether an anchor still exists; the
previous-page message read is used only to obtain the previous page's oldest raw timestamp when a
missing-anchor Command needs a boundary. All remain Basic-authenticated read-only GET requests.

### Config

N/A — not settled.

## Invariants

- Every accepted `/compact` Command appears exactly once across a full cursor traversal, in the
  same position and order as before this change.
- A Command anchored to a message on the requested page is always placed after that anchor; anchor
  placement takes precedence over time placement.
- An anchor check returning a live message means the Command belongs to another page, never the
  requested page.
- A requested-page response does not depend on the number or size of older pages beyond the
  requested page, its needed anchor checks and at most one previous-page boundary read.
- Only the requested page's message content is mapped; older pages contribute only identifiers and
  timestamps when required.
- No new cache, lock, database write or table is introduced by the read.

## States and failure

The message-history read is stateless; there is no state machine or transition, and no cleanup or
partial write to manage. A 404 response with the OpenCode message-not-found tag on an anchor check
is the only anchor-check result interpreted as "anchor gone" (time placement). Any other anchor
check error, previous-page boundary error or requested-page read error fails the request with the
existing message-history error mapping and existing location recovery, matching the current
whole-chain read's failure behavior. When OpenCode is unavailable, the existing agent service
unavailable behavior applies.

## Boundaries

OpenCode owns session messages, page cursors and the single-message lookup; ticketbox reads them
read-only and never writes. Ticketbox owns the local `/compact` Command rows and decides their
placement. Ordering guarantee across the two systems: anchor message existence and page presence
first, local creation time as fallback under the page-boundary rules above. There is no cache, no
retry beyond existing location recovery, and no idempotency key for the read.
