**Status:** done

## Problem Statement

The Agent Chat footer shows context usage and cache hit, the last response's model/duration/output
speed, and the session usage total, all derived from OpenCode. Every Agent Chat entry request fetches
the experimental context usage endpoint and walks the session's entire paginated message history,
even when nothing changed and even when several OpenCode events arrive for one response. On long
sessions the footer updates lag behind the session: a 3,261-message session took 86 message pages
(~630 ms of raw OpenCode requests, 1.84 s for the whole entry request in ticketbox) while a small
session took 2–3 pages (0.33 s). The user wants the footer stats cached and refreshed fast enough
that they track the session without repeated full history walks.

## Solution

Keep the OpenCode-derived footer stats in a process-local, per-session server cache in ticketbox.
An uncached session walks its message history once to build the session usage and last-response
stats. Later refreshes fetch the newest message page(s) and stop once they overlap already-cached
messages, so only new or changed messages are processed. Context usage is cached alongside the
message stats. Relevant OpenCode events and direct Agent Chat actions mark a session's cache stale;
the next entry request refreshes stale or older-than-30-seconds data incrementally. Cached values
are served when a refresh fails transiently, while an uncached failure keeps the existing error
behaviour. The entry API shape, the Agents list, footer formatting and the frontend remain
unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want the footer usage, cache hit, speed and session total to update
   quickly after a response, so that I can see the latest figures without reopening the chat.
2. As an Agent Chat user on a long session, I want refreshes to avoid re-reading the whole message
   history, so that footer updates stay fast when the session has thousands of messages.
3. As an Agent Chat user, I want repeated entry requests that are not stale to return the cached
   footer stats without calling OpenCode again, so that UI refreshes do not cause redundant work.
4. As an Agent Chat user, I want an OpenCode usage or step event to refresh the footer stats on the
   next entry load, so that live updates still follow OpenCode.
5. As an Agent Chat user, I want the cache to refresh after at most 30 seconds even if an OpenCode
   event was missed, so that the footer does not stay stale indefinitely after an event-stream
   interruption.
6. As an Agent Chat user, I want a new completed assistant response to update model, duration and
   output speed, so that the last-response figures match the newest completed response.
7. As an Agent Chat user, I want an incomplete assistant response that later completes to be
   accounted for once, not duplicated, so that session totals stay accurate during and after
   streaming.
8. As an Agent Chat user, I want a burst of more new messages than fit on one page to still produce
   accurate session totals, so that incremental refreshes do not miss messages.
9. As an Agent Chat user, I want session usage totals to remain correct across event-driven
   refreshes, so that the session token total never drifts upward or downward incorrectly.
10. As an Agent Chat user, I want context usage and cache hit refreshed with the same freshness
    policy, so that the whole footer reflects one consistent moment of the session.
11. As an Agent Chat user, I want the last known footer stats to stay visible when OpenCode fails
    transiently, so that a brief outage does not hide the figures I was already seeing.
12. As an Agent Chat user with no cached stats, I want a transient OpenCode failure to keep the
    existing error/retention behaviour, so that a first load failure does not invent zero values.
13. As an Agent Chat user, I want a definitive OpenCode failure to clear the affected cached stats,
    so that unsupported or missing sessions do not keep showing stale data.
14. As an Agent Chat user, I want opening a new uncached session to produce correct stats after one
    history walk, so that cached and uncached results agree.
15. As an Agent Chat user, I want the Agents list and existing Agent Chat entry fields unchanged, so
    that caching does not alter the API or other views.
16. As a developer, I want concurrent entry requests for one stale session to share one refresh, so
    that simultaneous UI calls do not multiply OpenCode work.
17. As a developer, I want the cache to be process-local and reset on restart with no database
    schema or config changes, so that the optimisation stays simple and reversible.

## Implementation Decisions

- Add a process-local cache owned by the backend Agent Chat domain layer. The web handler stays thin
  and only calls the domain entry function.
- Cache key: Agent Chat session id. Each cache entry stores the cached context usage, the cached
  last response, the cached session usage, per-message usage contributions keyed by OpenCode message
  id, per-component last successful refresh timestamps and stale flags (context usage and message
  stats), and the OpenCode endpoint identity used to fill it. A different OpenCode endpoint identity
  treats the cache as a miss.
- Cache only the OpenCode-derived footer data; ticket database enrichment, status, attachment and
  other Agent Chat entry fields continue to be resolved per request as today.
- A session cache entry is created only when an Agent Chat entry request refreshes that session.
  Events mark an existing entry stale but never create entries or call OpenCode. No explicit cache
  eviction is added; entries live for the process lifetime, like other process-local state.
- Maximum age is 30 seconds, a code constant with no config key. A component is fresh when its own
  stale flag is false and its last successful refresh is at most 30 seconds old. When all components
  are fresh, the entry serves context usage, last response and session usage without any OpenCode
  request.
- Cache refresh runs synchronously inside the entry request; there is no background refresher and
  no stale-while-revalidate response. On a cache miss or stale/expired component, the entry request
  refreshes only the needed component(s) and returns the refreshed values; a component that is still
  fresh is served from cache without an OpenCode request.
- Per-session refresh is single-flight: concurrent entry requests for the same session wait for one
  in-flight refresh and then return its result. Different sessions refresh independently. The cache
  map and entry state are protected by a mutex; the domain layer performs the check, refresh,
  update and return ordering. The OpenCode event subscriber only marks sessions stale.
- Stale triggers: every OpenCode event path that already triggers an Agent Chat refresh/change
  notification marks the root Agent Chat's footer cache stale before notifying the UI, including
  usage, step, tool, text-ended and execution events. Direct Agent Chat actions that change the
  session history or usage (send, abort, and command/compact execution) also mark the session
  stale. Marking stale never fetches OpenCode.
- Context usage refresh keeps the existing endpoint request and classification. Success replaces
  the cached context usage; definitive unavailability clears it and returns no context usage or
  error flag; transient failure returns the cached context usage when present without setting
  `contextUsageError`, otherwise behaves as today (`contextUsageError` true and no usage).
- Message-history refresh is incremental. On the first uncached walk, visit every page and build a
  per-message contribution map plus the aggregate session usage and the newest usable last
  response. On later refreshes, start from the newest page; process completed assistant messages,
  replacing the stored contribution when a known message id changes (for example completing) and
  adding new ids. Stop walking older pages once a page overlaps message ids that were already in the
  cache before this refresh; if the walk reaches the end without any overlap, rebuild the snapshot
  from that walk. Messages without an OpenCode id do not count as overlap and force a full-history
  rebuild without cross-refresh merging so they still count once. Sums are derived from the
  per-message contributions so replaced or removed messages cannot double-count.
- Last response on incremental refresh is the newest usable completed assistant message found while
  walking from the newest page. When newly fetched pages contain no usable completed assistant
  message, the cached last response is retained so it stays shown while a response streams.
- Cache update rules for component completion and failure: a successful refresh replaces that
  cached component and records its successful refresh time; a definitive failure clears that cached
  component, returns no value and no error flag, and records the completed refresh; a transient
  failure returns cached values for that component when present without an error flag, and without
  cached values keeps the existing partial/error result, without advancing that component's refresh
  time so the next entry retries it. A cursor cycle aborts the message refresh without replacing the
  message snapshot or advancing the message refresh time; cached message stats are returned when
  present, otherwise the existing cycle result is returned. A successful refresh of one component
  does not prevent an unsuccessful other component from retrying on the next entry, and does not
  make the already-fresh other component refetch.
- On a cache miss, the uncached full-history walk runs once; after it, refreshes use the incremental
  path. The full walk remains bounded by the existing per-request timeout and cursor-cycle guard.
- No API response fields, error codes, footer formatting, frontend logic or Agents list behaviour
  change. `doc/api.md` needs no change unless the generated API description changes.
- No new config keys, database tables/columns, migrations, persistence or new dependencies.

## Contracts

### Data

- Cache is process-local memory only; no stored table or column changes. Ticket database rows keep
  their existing cardinality: one Agent Chat row per unique session id, so cache entries address one
  session each.
- Cached per-message contribution shape: message id plus response count (1 when the message carries
  tokens), output+reasoning tokens, input tokens, cache read tokens, cache write tokens, and response
  duration in milliseconds, matching the existing session-usage aggregation rules.
- Cached context usage and last response keep the existing entry JSON shapes and optional/omitted
  field rules.
- Cache entry freshness metadata: per-component stale flag and last successful refresh timestamp,
  plus endpoint identity. A cache entry may hold context usage independently of message stats and
  message stats independently of context usage, so one component can fail without discarding or
  invalidating the other.

### Interfaces

- `GET /ticket/agent-chats/entry` response shape and error behaviour stay unchanged: optional
  `contextUsage`/`contextUsageError`, `lastResponse`, `sessionUsage`/`sessionUsageError` with the
  same omission rules.
- Outbound OpenCode HTTP remains the existing context usage endpoint and paginated session message
  endpoint with the same auth, timeout, query parameters and failure classification.
- Agent Chat list endpoint stays free of footer-stat fetches.
- No public API, config, or schema contract is added.

### Config

- No new config key. Maximum cache age is fixed at 30 seconds in code.

## Invariants

- The Agents list never fetches or carries footer stats.
- Footer-stat fetches never fail the Agent Chat entry request.
- A cache hit within the freshness window makes no OpenCode request for that session.
- A refresh never double-counts a message whose id is already cached; contributions are replaced by
  message id.
- Cached values are only replaced on a successful refresh, or cleared on a definitive failure;
  transient failure never destroys usable cached stats.
- Cache state is per session and does not affect another session's values or refresh timing.

## States and failure

- Fresh cache: return cached context usage, last response and session usage; no OpenCode calls.
- Stale or older-than-30s component: refresh only that component synchronously; update its cache and
  refresh time on success or definitive completion; return refreshed values.
- Uncached session: perform the full history walk once for message stats and fetch context usage;
  populate cache on success.
- Transient OpenCode failure with cached component: return cached component without its error flag;
  its refresh time does not advance, so the next entry retries that component only.
- Transient OpenCode failure without cached component: keep existing partial result and error flag
  behaviour for that component on this and subsequent entries until it succeeds.
- Definitive OpenCode failure (for example 404/405/501 or malformed response): clear that cached
  component and return absent without error flag.
- Cursor cycle: abort message refresh without replacing cached message snapshot; return cached
  message stats if present, otherwise the existing cursor-cycle result.
- Cache lifetime: process-local; restart clears all entries. No DB cleanup or migration exists.

## Boundaries

- OpenCode remains the sole source of truth for context usage and message history. ticketbox only
  reads OpenCode endpoints and never writes OpenCode state.
- OpenCode event stream is the freshness signal; ticketbox marks cache stale on events and on
  direct Agent Chat mutations, then reads OpenCode lazily on the next entry request. If events are
  missed or OpenCode is unreachable, the 30-second age check bounds staleness and existing
  failure/degradation rules apply.
- Frontend remains a consumer of the unchanged entry response; it retains its existing retention
  and reset behaviour.

## Testing Decisions

Good tests assert observable entry-response behaviour and outbound OpenCode request patterns at
existing boundaries, not private cache internals.

Seams to confirm with the user:

1. Existing Agent Chat entry seam with the fake OpenCode HTTP server: first request walks all pages
   and returns correct context usage, last response and session usage; a second entry inside 30
   seconds makes no OpenCode calls; after stale marking it fetches only the newest page(s) until a
   known message overlap; new messages, a streaming message completing, and a multi-page burst
   update totals without double counting; transient failure serves cached values without error flag,
   uncached transient failure reports the existing error, a partial failure retries only the failed
   component on the next entry, definitive failure clears the cached component; concurrent entry
   requests perform one refresh.
2. Existing OpenCode event subscriber seam with the fake SSE stream: relevant events mark the root
   Agent Chat footer cache stale so the next entry refreshes; marking stale does not call OpenCode
   by itself.
3. Injectable clock seam in the backend cache for the 30-second max-age test, avoiding sleeps.

Prior art: existing Agent Chat context usage, last-response and session-usage entry tests with the
fake OpenCode server; existing event subscriber tests with the fake SSE stream; final gate is
`./scripts/check.sh`.

## Required Skills

- `miso` — backend domain/cache wiring, OpenCode client and testing conventions (already required
  by `AGENTS.md` for every task in this repo).

## Acceptance Criteria

- [x] Agent Chat entry returns context usage, last response and session usage from a per-session
      in-memory cache; a fresh entry within 30 seconds and no stale event makes no OpenCode calls.
- [x] Chat OpenCode events and direct send/abort/command actions mark the session cache stale; the
      next entry refreshes incrementally, fetching newest message pages only until cached overlap.
- [x] First uncached session still walks all pages once and matches the same footer values as the
      incremental path, including new messages, a completed assistant response and multi-page bursts
      without double counting.
- [x] Cache refreshes on the 30-second max-age fallback, and concurrent entry requests coalesce to
      one refresh per session.
- [x] Transient OpenCode failures serve cached component values without error flags; uncached
      failures keep existing error behaviour; definitive failures clear cached components.
- [x] Entry API shape, Agents list behaviour, footer formatting and frontend stay unchanged; new
      backend tests cover the seams above and `./scripts/check.sh` passes.

## Out of Scope

- Persisting footer stats in SQLite or surviving backend restart.
- New config keys, background refresh jobs, browser-side caching changes, or proactive pre-warming of
  sessions.
- Changing footer text, tooltip wording, layout, narrow behaviour or last-response/session-usage
  formulas.
- Fetching footer stats in the Agents list.
- Detecting edits or deletions of messages on older history pages beyond the no-overlap rebuild and
  completion updates described above.

## Further Notes

- Measured on the local machine before implementation: entry requests took 0.33 s for a
  27-response session (2 message pages) and 1.84 s for a 3,261-response session (86 message pages);
  raw OpenCode message requests for the large session took ~630 ms across 86 pages, while the
  context usage endpoint took ~10–30 ms.
