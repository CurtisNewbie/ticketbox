**Status:** done

## Problem Statement

Watching an **Agent Chat** while its agent is working stalls and floods the phone or remote browser: the transcript can stay empty for several seconds, the status and usage stay stale, and scrolling is interrupted. Every agent step makes the chat fire fresh transcript and entry requests, so a long turn produces dozens of redundant requests, and the open transcript is discarded while responses race each other.

## Solution

Coalesce **Agent Chat** refresh notifications on the server per session, and let the client load the transcript and entry data at settled cadences instead of per event. The transcript updates by reconciling messages and tool parts in place, so unchanged content and the user's scroll position survive refreshes. The open chat's first load always applies, even while a turn is streaming events.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user checking an active **Agent Chat** on a phone, I want the transcript to appear promptly when I open the chat, so that I do not stare at an empty chat for several seconds.
2. As a Ticketbox user, I want one refresh notification per settled burst of agent activity, so that my client does not fetch the same transcript dozens of times during one turn.
3. As a Ticketbox user watching an active **Agent Chat**, I want more than one tool or step event in the same 200 ms window to produce at most one immediate and one trailing refresh, so that the final state is still shown.
4. As a Ticketbox user, I want streaming assistant text to keep appearing immediately, so that coalescing refreshes does not delay live output.
5. As a Ticketbox user, I want unread marking and **Question Form** / **Permission Request** arrival to stay immediate, so that prompts do not wait on the refresh cadence.
6. As a Ticketbox user with an **Agent Chat** open during a turn, I want at most one transcript request in flight, with one trailing reload after the burst, so that responses cannot starve or race each other.
7. As a Ticketbox user, I want the chat's first open load to apply even when refresh events arrive while it is loading, so that the transcript never remains empty because a newer refresh superseded it.
8. As a Ticketbox user, I want the chat header's status, usage and loaded skills to refresh at most once per second during activity, plus once more after the burst settles, so that expensive entry reads stop flooding the server while the final values still appear.
9. As a Ticketbox user, I want the entry to refresh immediately when I open the chat, when the page reconnects, and when the chat list changes, so that opening or returning to the chat shows current metadata.
10. As a Ticketbox user who has scrolled up to read earlier messages, I want a refresh to leave my viewport where it is, so that new output does not yank me to the bottom.
11. As a Ticketbox user already at the bottom of the transcript, I want the chat to keep following new output, so that live progress stays visible.
12. As a Ticketbox user on a touch device, I want a refresh not to replace messages I am reading, so that my scroll and momentum gestures are not cancelled.
13. As a Ticketbox user, I want the active assistant message to update its text and tool rows in place by message and part identity, so that large tool outputs already rendered are not rebuilt on every change.
14. As a Ticketbox user, I want unchanged transcript messages to stay untouched during a refresh, so that the chat does not flicker.
15. As a Ticketbox user, I want **Queued Message**, pending send, **Question Form**, settled form, **Permission Request**, **Compaction**, **Revert**, **Agent Chat Image**, **Agent Chat Response Image**, **Agent Chat Local File Preview**, **Loaded Skills**, **Prototype Hint**, older-message paging, unread and reconnect behavior to work as before, so that the fix changes only refresh loading.
16. As a Ticketbox user on remote access, I want fewer HTTP requests during a turn, so that the chat stays responsive over my home network and mobile browser.
17. As a Ticketbox user switching between **Agent Chats**, I want late responses for the previous chat to be ignored, so that one chat never renders into another.
18. As a Ticketbox user whose transcript request fails, I want the last rendered transcript to stay visible with the existing error and retry path, so that a transient failure does not blank the chat.
19. As a Ticketbox developer, I want server coalescing and client loading tested at their public seams, so that burst behavior and stale-response races stay covered.
20. As a Ticketbox developer, I want the fix verified in a real browser at mobile size, so that the phone stall and scroll interruption are confirmed gone.

## Implementation Decisions

- **Server coalescing is per session at the refresh fan-out.** All per-session **Agent Chat** refresh notifications go through a leading-plus-trailing 200 ms coalescer: the first refresh for a session is emitted immediately; further refresh notifications for that session within 200 ms are collapsed, and one trailing refresh is emitted when the window ends after the newest event. Each session keeps independent coalescer state; sessions never share a window.
- **Coalescing timing is fixed, not configuration.** The 200 ms window is a fixed in-process constant; no new configuration key is added.
- **Bare refresh payload unchanged.** The server keeps emitting the existing `refresh` event payload with only its session identity and type. No new field marks why a refresh fired, and clients fetch entry on a time throttle rather than an event flag.
- **Immediate paths bypass the coalescer.** Streaming assistant text deltas, unread marking, and the reconnect refresh of every known chat keep their existing behavior; only the per-session refresh notification is coalesced. A reconnect's per-chat refresh notifications still pass through the coalescer.
- **Client transcript loading is single-flight with a trailing reload.** An open **Agent Chat** has at most one transcript fetch in flight. A refresh that arrives while the fetch is in flight marks the session dirty; when the in-flight fetch settles, one trailing fetch runs if dirty. Multiple events during a burst produce at most one trailing fetch.
- **The open/reset load is never discarded by a later refresh.** Opening an **Agent Chat** starts a reset load that clears and then fills the transcript. Refresh events arriving during that load do not supersede or drop it; the reset load applies, then a trailing reload runs if refresh activity was missed. Only responses for the currently opened chat may mutate the transcript or entry state; responses for a closed or switched-away chat are ignored.
- **Entry loading is throttled separately.** Status, usage and loaded-skill entry data is fetched immediately on open, page reconnect and chat-list changes, and from refresh activity at most once per 1000 ms with a trailing fetch at the end of the window so the settled status is always loaded. Entry loads are single-flight: a newer request during one in flight marks a trailing fetch instead of starting another.
- **Transcript updates reconcile incrementally.** Messages are keyed by message id and tool parts by part id. A refresh reuses the existing node for an unchanged message, replaces a changed non-active message only as needed, and patches the active assistant message's text and tool parts by part id in place. Adding, removing, reordering or changing tool status updates only the affected parts. When a refreshed payload matches the current state, the transcript DOM is not touched.
- **Scroll and gesture behavior is preserved.** A refresh or older-page merge keeps the user's scroll anchor when the user is scrolled up and does not auto-snap to the bottom; following the bottom happens only when the user was already at the bottom. Because unchanged nodes are not replaced, an in-progress touch scroll keeps running. The existing jump-to-latest and previous-user controls keep their behavior.
- **Orchestration ownership and order.** The server's OpenCode event subscriber owns per-session refresh coalescing and invokes the existing refresh fan-out. The SSE event hub and web server stay delivery-only. The frontend owns the per-open-chat fetch scheduler (single-flight, dirty/trailing, entry throttle) and the transcript reconciler. Order on the server: OpenCode event → root session resolution → coalescer (leading emit or schedule trailing) → SSE hub. Order on the client: SSE refresh → immediately mark read where the existing rule says so → schedule transcript fetch and entry fetch → apply response for the still-open session → reconcile DOM and scroll. There is no lock or cache to add: the server coalescer keeps at most one pending timer and dirty flag per session in memory; the client keeps scheduler state per open chat in page memory.
- **No protocol or schema change.** Existing transcript and entry endpoints, SSE event names and payload fields, failure codes and database schema stay unchanged.
- **Existing Agent Chat behavior is preserved.** Delta streaming, **Queued Message**, pending sends, pending and settled **Question Forms**, **Permission Request**, **Compaction**, **Revert**, images, local file previews, **Loaded Skills**, **Prototype Hint**, older-message paging, unread counts and reconnect refresh keep their current observable behavior.

## Contracts

### Data

No database schema change. **Agent Chat** transcript entries are addressed by message id, unique within one **Agent Chat** (one message per id), and each tool part is addressed by part id, unique within its message (one part per id). The DOM keying relies on that one-to-one identity.

Refresh coalescer state is in memory per **Agent Chat** session: one pending trailing timer and one dirty flag at most. It is not persisted; a process restart drops a pending refresh, and the existing open/reconnect refresh loads the state again.

### Interfaces

The SSE `agent-chat` event keeps its current field-by-field contract:

| Field | Type | Required | Rule |
|---|---|---|---|
| `sessionId` | string | yes | trimmed non-empty root **Agent Chat** session id |
| `type` | string | yes | `refresh` or `delta` |
| `assistantMessageId` | string | delta only | trimmed non-empty assistant message id |
| `ordinal` | number | delta only | non-negative integer |
| `delta` | string | delta only | text chunk |

A `refresh` carries only `sessionId` and `type`; any delta field on a refresh still rejects the event. The existing transcript and entry HTTP endpoints, their fields, and their existing failure codes stay unchanged. No endpoint is added.

### Config

No new configuration key. The timing decisions are fixed owners:

| Timing | Owner | Value | Effect of changing |
|---|---|---|---|
| Refresh coalesce window | server per-session coalescer | 200 ms leading + trailing | shorter sends more refreshes; longer delays settled refresh |
| Entry refresh throttle | frontend per-open-chat scheduler | 1000 ms trailing | shorter sends more entry reads; longer delays status/usage freshness |

## Invariants

- One transcript fetch is in flight per open **Agent Chat**; refresh activity during it records one trailing reload, never a parallel fetch.
- The reset load started by opening a chat is never superseded by a refresh-triggered load and applies if the chat is still open.
- Only responses for the currently opened **Agent Chat** mutate transcript or entry state.
- For a session, refresh notifications emit one leading event immediately and at most one trailing event per 200 ms window after the newest event; different sessions never share a window.
- Unread marking and streaming deltas are not delayed by refresh coalescing.
- Refresh-driven entry fetches occur at most once per 1000 ms, and a trailing fetch still runs after the burst; open, reconnect and chat-list changes fetch immediately.
- An unchanged transcript message node is not replaced; the active assistant message's text and tool parts update by message and part id in place.
- A refresh or older-page merge preserves the user's scroll anchor while scrolled up and never auto-snaps to the bottom; bottom-follow applies only when already at the bottom.
- The refresh SSE payload and all HTTP endpoint contracts stay unchanged.

## States and failure

- **Server coalescer:** no failure state. A pending trailing refresh fires on a timer; if the process stops first, the pending refresh is lost and the next open/reconnect reload recovers. A full subscriber channel still drops the event as the existing hub does.
- **Transcript load per open chat:** idle, loading (one fetch in flight), dirty pending (trailing reload owed), error. A failed transcript fetch keeps the last rendered transcript, shows the existing error row and retry action; retry uses the same single-flight path. Switching or closing the chat discards its pending scheduler state and ignores late responses.
- **Entry load per open chat:** idle and throttled-pending timer, plus single-flight in-flight state. A failed entry fetch keeps the existing failure handling and does not blank the transcript. The trailing timer guarantees a settled entry read after activity stops.
- **Retry boundary:** only the client retries through its existing error/retry path; the server coalescer does not retry.

## Boundaries

- **OpenCode event stream (read-only upstream):** the ticket box's event subscriber reads the stream, writes nothing to OpenCode, and keeps existing reconnect and backoff behavior. Frames arrive in order per connection; the coalescer runs after root **Agent Chat** resolution and preserves per-session order.
- **SSE fan-out to browser clients:** the server writes `agent-chat` events; delivery is ephemeral and best-effort with the existing hub buffers. Coalescing reduces event count; per-session order is preserved; delta order is unchanged. With no client connected, events are dropped as today.
- **OpenCode session/message API (read-only):** transcript and entry fetches are reads with no writes and are idempotent; there is no idempotency key because no write occurs. When OpenCode is down, existing failure codes and error row apply, the last transcript stays visible, and the existing reconnect/open reload fetches current state again.

## Testing Decisions

- Tests assert observable behavior at public seams, not private helpers: event output on the subscriber's event channel, scheduled fetches and DOM outcomes at the page harness seam. A test should fail if the coalescing, single-flight, open-load-preservation, incremental-patch or scroll-preservation behavior is removed.
- **Seam 1 — server refresh coalescing:** the OpenCode event subscriber's Agent Chat event output, fed by the existing fake OpenCode event stream harness. Catches: refresh per lifecycle event, missing trailing refresh, cross-session window sharing, delayed delta/unread. Misses: real network timing and SSE client behavior.
- **Seam 2 — frontend fetch scheduling:** the page's `agent-chat` SSE handler with injected request/timer functions and a fake DOM, following the existing embedded-function harness style. Catches: multiple in-flight transcript fetches, stale-response starvation, open load dropped, entry fetched per refresh, fetches for a switched-away session. Misses: browser layout and real touch input.
- **Seam 3 — transcript reconcile and scroll:** the message render seam with a DOM harness, following the existing Agent Chat render/scroll test harnesses. Catches: unchanged message nodes replaced, tool part nodes rebuilt, scroll anchor lost on refresh, bottom-follow when scrolled up, older-page merge losing position. Misses: real iOS gesture behavior.
- **Seam 4 — real-browser verification:** the repo's documented frontend verification flow with an isolated server and fake OpenCode event stream, mobile viewport, opening an active **Agent Chat** during an event burst and checking transcript appearance, bounded request count and scroll. Catches browser-specific layout, touch and request behavior.
- **Prior art:** existing subscriber tests with the fake OpenCode event stream; existing frontend logic tests for Agent Chat event handling and scroll; the repo's documented frontend verification harness.

## Required Skills

None — `AGENTS.md` already requires `miso` for every task in this repo.

## Acceptance Criteria

- [x] A burst of OpenCode tool, step and lifecycle events for one **Agent Chat** produces at most one immediate and one trailing refresh per 200 ms window, with no per-event refresh.
- [x] Refresh notifications for different sessions coalesce independently.
- [x] Streaming assistant text deltas, unread marking and reconnect behavior stay immediate and unchanged.
- [x] The refresh SSE payload keeps its existing fields; no event or endpoint contract changes.
- [x] Opening an **Agent Chat** during an active turn applies the reset load even while refresh events arrive, and a trailing reload runs when refresh activity was missed.
- [x] At most one transcript fetch is in flight per open **Agent Chat**; a burst collapses to at most one trailing fetch.
- [x] Refresh activity fetches entry data at most once per 1000 ms, with a trailing fetch after the burst, and immediately on open, reconnect and chat-list changes.
- [x] Responses for a closed or switched-away **Agent Chat** never mutate the transcript or entry.
- [x] A refresh leaves unchanged message nodes and their tool parts in place; the active assistant message's text and tool parts patch by message and part id in place.
- [x] A refresh while scrolled up keeps the scroll anchor and does not snap to the bottom; follow-bottom applies only when already at the bottom.
- [x] Existing **Agent Chat** behaviors listed in Implementation Decisions remain covered by the existing tests.
- [x] The full repo check suite passes and the real-browser mobile verification confirms no multi-second empty chat, bounded request count and working scroll.

## Out of Scope

- Changing the `delta` event pipeline, the SSE hub implementation, or reconnect/backoff timing.
- Adding new configuration keys, endpoints, SSE fields or database schema changes.
- Redesigning the **Agent Chat** layout, transcript UI or pagination.
- Virtualizing the transcript or caching messages on the server.
- Desktop notification or push delivery changes.

## Further Notes

Evidence from the reported phone stall: the server log for the remote session showed 76 requests in 8 seconds for one **Agent Chat** (35 transcript fetches, 37 entry fetches, plus one older-page fetch) while the agent turn ran about 7 seconds, with bursts of several transcript/entry pairs within 10 ms. The chat was opened at 11:24:17.4 and requests stopped at 11:24:25.4.
