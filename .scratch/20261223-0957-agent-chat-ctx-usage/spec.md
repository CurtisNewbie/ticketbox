**Status:** done

## Problem Statement

Agent Chat shows whether the opencode session is running, but not how much of the model's context
window it has consumed. The user cannot tell from the dialog whether the session is near its
context limit before sending more messages.

## Solution

Show the opencode session's context usage in the Agent Chat footer, formatted compactly as
`used / limit` (for example `172.7k / 1.0M`), with the exact token counts and percentage in a
tooltip. The footer places context usage on the left and keeps the Add Images and Close buttons
grouped on the right. Usage comes from opencode's context usage endpoint, refreshes as opencode
reports usage and step events, hides when no usage exists or the endpoint/session is unavailable,
and keeps the last shown value across a transient opencode failure until the dialog closes.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user viewing an Agent Chat, I want to see the session's context usage in the dialog footer, so that I can judge how much of the model context is in use.
2. As a user viewing an Agent Chat, I want the usage formatted compactly as `used / limit`, so that it fits beside the dialog actions without dominating the footer.
3. As a user hovering or focusing the usage text, I want the exact token counts and percentage, so that I can read the precise value behind the compact display.
4. As a user, I want the usage on the left side of the footer with Add Images and Close grouped on the right, so that the footer reads as status on the left and actions on the right.
5. As a user watching an agent work, I want usage to update as opencode reports steps and usage, so that the displayed context consumption follows the session without reopening the dialog.
6. As a user opening a session with no usage yet, I want the usage indicator hidden until there is a positive value, so that the footer does not show a meaningless zero or placeholder.
7. As a user with an old or unsupported opencode session, I want the indicator hidden when the endpoint or session is unavailable, so that stale or unsupported data is not shown as current.
8. As a user on a session whose opencode service is temporarily unreachable, I want the last displayed value to remain while the dialog stays open, so that a brief failure does not make the footer flicker; closing and reopening resets that state.
9. As a user on a desktop or mobile layout, I want the footer arrangement and existing dialog controls to keep working, so that the new indicator does not break narrow layout or button spacing.
10. As a user of the Agents list, I want other Agent Chat views unchanged, so that listing chats does not make extra opencode calls or change their existing fields.

## Implementation Decisions

- Usage is shown only for the opened Agent Chat entry. The entry fetch path fetches opencode usage for that one session; the paged Agent Chat list does not fetch usage and keeps its existing fields.
- Use opencode's experimental context usage source: request the session context usage with the minimal payload (`topItems=1`, `includeText=false`), reading `estimatedTotal` as used tokens and `window.limit` as the context limit. Treat other fields as unused.
- Fetch and parse happen in the backend domain/enrichment path with the existing opencode service discovery, Basic auth, and request timeout conventions. The handler stays thin and returns the enriched entry.
- Add optional `contextUsage` (`usedTokens`, `limitTokens`) and optional `contextUsageError` fields to the Agent Chat entry response. `contextUsage` is present only when a positive used count and positive limit are available. `contextUsageError` is true only for a transient fetch failure.
- Classification: a successful response with positive used tokens and positive limit yields `contextUsage`. A 404/405/501 response, malformed/unsupported response, missing limit, or zero used count yields definitive unavailability (no `contextUsage`, no error flag). Network failure, timeout, missing service discovery, auth failure, 408 request timeout, 429 rate limit, or 5xx yields a transient error (`contextUsageError: true`, no `contextUsage`).
- Opening Agent Chat always fetches the entry so usage is available even when the chat is already in the list. The frontend keeps a per-open-dialog usage value: a present `contextUsage` replaces and displays it; a transient error (including an entry request failure) keeps the last value if one exists; definitive unavailability clears and hides it; opening or closing the dialog resets it.
- Refresh usage when opencode reports step or usage events for the root Agent Chat, and when the open entry is already reloaded by existing Agent Chat change/attachment events. No polling timer is added.
- Format displayed tokens compactly with lowercase `k` and `M`, one decimal place for k/M values (for example `172.7k / 1.0M`); values below 1000 are shown as integers. The tooltip and accessible label show exact grouped token counts and one-decimal percentage, for example `Context usage: 172,738 / 1,000,000 tokens (17.3%)`.
- Footer layout: the usage indicator sits on the left; Add Images and Close stay grouped on the right with their existing gap, using the existing footer flex layout and safe-area padding on narrow screens. The indicator is hidden with the existing hidden attribute when there is no value and does not shift or crowd the buttons when visible.

## Testing Decisions

- Good tests pin external behavior at existing boundaries: the opencode HTTP boundary (request path/query/auth and response classification), the ticketbox entry response shape, opencode event subscriber reactions, and the embedded frontend logic/markup contracts. Avoid testing private helper internals.
- Backend tests extend the existing fake opencode HTTP test seam used for Agent Chat and session status: success parsing, positive-value requirement, 404/unsupported definitive unavailability, transient timeout/5xx error classification, and entry response enrichment without failing the entry request. Event subscriber tests extend the existing fake SSE stream to verify step/usage events trigger an Agent Chat refresh for the root chat.
- Frontend tests extend the existing embedded frontend test suite in `scripts/frontend-test.js`: token formatter cases (raw, k, M, tooltip text), context usage view visibility, footer markup/CSS placement (left status, right action group, hidden when absent), and retaining/clearing/resetting the displayed value across entry loads.
- No browser automation; the agreed seam is Go boundary tests plus frontend contract/logic tests.

## Required Skills

- `miso` — repo-required skill for all ticketbox work; backend changes touch spawn, ticket and web layers.

## Acceptance Criteria

- [x] Opening any Agent Chat displays context usage on the left of the footer, with Add Images and Close grouped on the right, formatted like `172.7k / 1.0M`.
- [x] Hovering/focusing the usage shows exact grouped token counts and percentage, for example `Context usage: 172,738 / 1,000,000 tokens (17.3%)`.
- [x] Usage refreshes when opencode reports step/usage events for the open session, without polling; opening a chat always fetches its entry.
- [x] Zero usage, missing/unsupported endpoint or session, and malformed responses hide and clear the indicator; transient failures retain the last value while the dialog stays open and hide when there was none; closing the dialog resets it.
- [x] The Agent Chat entry response carries the optional context usage fields; the paged list does not fetch usage; opencode failures never fail the entry request.
- [x] Go boundary tests and frontend contract/logic tests cover the behavior and pass; existing Agent Chat tests stay green.

## Out of Scope

- Showing context usage in the Agents list, Agent Chat header, or ticket views.
- Exposing message-level token or cost data in the message history response.
- Showing the compaction trigger or a usage progress bar.
- Persisting or caching usage across dialog opens.
- Changing opencode request timeout values or adding polling.
- Browser or gesture automation.

## Further Notes

- opencode's context usage endpoint is marked experimental and may change without compatibility guarantees; it returns `estimatedTotal` and a `window.limit` for the session model, which is why the backend classifies malformed responses as unavailable instead of failing the Agent Chat entry.
- Local sample: `estimatedTotal` about 172.7k against a `window.limit` of 1.0M. The ticket example's `968k` is illustrative; the limit shown is the model's reported context limit.

## Contracts

### Data

- No stored database columns change; usage is computed per entry request and is not persisted.
- One Agent Chat row exists per session id (unique session id), so the entry fetch resolves exactly one session's usage. No lock or cache is involved.
- Response payload additions on `GET /ticket/agent-chats/entry`:

| Field | Type | Presence | Meaning |
|---|---|---|---|
| `contextUsage` | object or absent | optional | Present only when positive used tokens and limit were fetched from opencode |
| `contextUsage.usedTokens` | integer > 0 | within `contextUsage` | opencode `estimatedTotal` |
| `contextUsage.limitTokens` | integer > 0 | within `contextUsage` | opencode `window.limit` |
| `contextUsageError` | boolean | optional; true only on transient failure | Signals frontend to retain its previous displayed value |

- Paged Agent Chat list entries do not fetch or include context usage fields.

### Interfaces

- Outbound opencode HTTP: `GET /api/experimental/session/{sessionId}/context/usage?topItems=1&includeText=false`, using the existing opencode service discovery and Basic auth. Only the success envelope's `data.estimatedTotal` and `data.window.limit` are consumed.
- Inbound ticketbox entry response: additive fields in the table above; existing fields, error codes, and status behavior are unchanged. A usage fetch failure never fails the entry request.

### Config

N/A — no new configuration keys; existing opencode request timeout and service discovery apply.

## Invariants

- The Agents list never makes per-row opencode context usage calls.
- A usage fetch failure never turns an existing Agent Chat entry request into an error.
- The indicator displays only positive used and limit values; it is hidden otherwise.
- Exact token counts are formatted only in the tooltip/accessible label; the footer text stays compact.
- The dialog footer keeps usage on the left and the Add Images and Close buttons grouped on the right, on desktop and narrow layouts.

## States and Failure

- Fetch success with positive used and positive limit: `contextUsage` set; frontend displays it and replaces any previous value.
- Zero used tokens, missing/invalid limit, malformed response, or opencode 404/405/501: definitive unavailable; no `contextUsage`/no error flag; frontend clears and hides.
- Network failure, timeout, missing opencode discovery/auth, 408 request timeout, 429 rate limit, or 5xx: transient error; `contextUsageError: true`; frontend retains the last displayed value while the dialog is open, or stays hidden if none. Entry-request failure is also transient for the displayed value.
- Dialog open/close: displayed usage state resets; opening always fetches the entry.
- Refresh: opencode step/usage events for the root Agent Chat reload the open entry; existing Agent Chat change/attachment reloads also refresh usage. No polling timer.

## Boundaries

- opencode owns context usage and the model context limit; ticketbox only reads the experimental endpoint and never writes opencode state. Failure or absence degrades by hiding usage (or retaining the last value on transient failure) without blocking Agent Chat reads or messages.
- ticketbox reads opencode through the existing local service discovery file and Basic auth with its existing bounded timeout; responses are decoded defensively and treated as unavailable when their shape cannot be used.
- No cache or lock; ordering is one entry fetch per request, and event-driven reloads reuse the existing Agent Chat SSE/event subscriber path.
