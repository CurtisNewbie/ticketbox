**Status:** done

## Problem Statement

The Agent Chat header shows how many tokens the current context uses, but not how much of the latest
request's input came from the prompt cache. The user cannot see the cache hit percentage next to the
token usage, though OpenCode already reports it.

## Solution

Show a cache hit percentage next to the context token usage in the Agent Chat header, e.g.
`60.7k / 1.0M · 98% Cache`. The percentage is computed from the latest request's cache statistics
returned by the existing OpenCode context usage endpoint. When cache statistics are unavailable, the
header shows only the token usage as before.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user watching an Agent Chat, I want to see the cache hit percentage next to the context
   token usage, so that I know how much of the latest request's input was served from cache.
2. As a user, I want the cache figure computed from the latest request's cache statistics, so that
   it matches what the agent's runtime reports for the current turn.
3. As a user, I want the label to read `98% Cache` inline after the token usage, so that the header
   stays compact and the meaning is clear.
4. As a user, I want a tooltip that shows the cache hit percentage and the underlying token counts,
   so that I can inspect the numbers behind the percentage.
5. As a user opening an Agent Chat served by an older OpenCode that reports no cache statistics, I
   want the header to show only the token usage without a placeholder, so that the display stays
   clean.
6. As a user when the cache denominator is zero or the context usage request fails transiently, I
   want the cache percentage hidden (or the last known value retained on transient failure), so that
   no misleading number appears.
7. As a user, I want the context usage warning/danger tone and existing token usage display
   unchanged, so that this change only adds the cache figure.
8. As a developer, I want the Agent Chat list endpoint to stay free of the potentially unavailable
   context usage fetch, so that list performance is unchanged.
9. As a developer, I want the cache percentage derivation tested at the existing context usage
   seams, so that parsing and formatting regressions are caught.

## Implementation Decisions

- Reuse the existing per-Agent-Chat context usage fetch from OpenCode's experimental context usage
  endpoint; no new OpenCode request is added. The Agent Chat list stays unchanged and does not fetch
  context usage.
- Parse the endpoint's `cache.last` object (`input`, `cacheRead`, `cacheWrite`) into the existing
  context usage object returned on the Agent Chat entry. `cache.session` is not used.
- Cache fields are optional: when `cache` or `cache.last` is absent, or `input + cacheRead +
  cacheWrite` is not positive, or any count is negative, the entry carries no cache fields and the
  context usage object still carries its used/limit tokens.
- Cache hit percentage is `cacheRead / (input + cacheRead + cacheWrite)`, rounded to the nearest
  integer percent, computed in the frontend from the counts on the context usage object.
- Header text appends ` · <N>% Cache` to the existing `<used> / <limit>` text when cache data is
  present. `Cache` starts with an uppercase C.
- The header tooltip keeps the existing `Context usage: ...` text and appends the cache detail,
  e.g. `Cache hit: 98% (57,344 read of 58,374 input tokens)`.
- When cache data is missing, the header shows the existing token usage text alone with the existing
  tooltip.
- Existing tone classification (by absolute used tokens) and the retain-on-transient-failure /
  clear-on-definitive-unavailability update behaviour stay as they are; cache fields travel with the
  context usage object and follow the same lifetime.
- Orchestration: the spawn domain enriches the Agent Chat entry by reading OpenCode; the web layer
  passes the entry through. No lock, cache, write, or invalidation is added. The database schema is
  unchanged.

## Contracts

### Data

No database change. The Agent Chat entry JSON `contextUsage` object gains optional fields; all are
absent (not zero) when cache data is unavailable.

| Field | Type | Nullability / default | Meaning |
|---|---|---|---|
| `usedTokens` | integer | existing required positive | Existing estimated context tokens |
| `limitTokens` | integer | existing required positive | Existing context window limit |
| `inputTokens` | integer | optional, absent when cache unavailable | Latest request's uncached input tokens (`cache.last.input`) |
| `cacheReadTokens` | integer | optional, absent when cache unavailable | Latest request's tokens read from cache (`cache.last.cacheRead`) |
| `cacheWriteTokens` | integer | optional, absent when cache unavailable | Latest request's tokens written to cache (`cache.last.cacheWrite`) |

Cardinality: one context usage object per Agent Chat entry response; no persisted rows.

### Interfaces

`GET /ticket/agent-chats/entry` — the `contextUsage` object inside `chat` gains the optional fields
above. Existing consumers that omit them keep working. The context usage object is still absent
when OpenCode returns a definitive unavailable response, and `contextUsageError` still marks a
transient failure. `GET /ticket/agent-chats` (paged list) carries no context usage fields.

### Config

None — no new configuration key. The existing OpenCode experimental context usage endpoint path and
query parameters are unchanged.

## Invariants

- The Agent Chat list response never contains context usage or cache fields and never triggers the
  context usage request.
- A cache percentage is never shown without a positive denominator `input + cacheRead + cacheWrite`.
- The cache figure is derived from `cache.last` only; `cache.session` never contributes.
- Existing context usage text, tone thresholds and error handling are unchanged.

## States and Failure

- OpenCode endpoint unavailable, unsupported, or returning non-positive used/limit tokens: existing
  definitive handling — no context usage, no cache fields, no error flag.
- Transient failure (connection error, 401/403, 408, 429, 5xx except 501): existing
  `contextUsageError` handling — the frontend retains the last rendered context usage including its
  cache figure.
- Cache object absent or all-zero/negative stats while used/limit are valid: context usage is shown
  without cache fields and without the cache suffix.
- Zero-percent cache hit with a positive denominator: show `0% Cache`.

## Boundaries

- OpenCode experimental context usage endpoint: ticketbox only reads it (authenticated GET, existing
  query parameters `topItems=1`, `includeText=false`). ticketbox writes nothing there. Ordering and
  freshness are whatever the latest response returns; the endpoint is fetched per Agent Chat entry
  view. When OpenCode is down, ticketbox degrades as described in States and Failure.

## Testing Decisions

Good tests assert observable behaviour: parsed context usage values from a fake OpenCode response,
the JSON shape of the entry response, and the view text/tooltip produced from a usage object. They
do not assert internal helper call sequencing or implementation details.

- Go spawn seam: existing context usage fetch tests (fake OpenCode HTTP endpoint) cover parsing
  `cache.last`, and the absence/zero/negative cases leaving cache fields empty.
- Go web seam: existing Agent Chat entry endpoint tests cover the new JSON fields on the entry, list
  exclusion, and unchanged transient/definitive failure classification.
- Frontend seam: existing frontend tests for the context usage view cover inline ` · 98% Cache`
  formatting, tooltip cache line, rounding, missing cache fields, zero percent, and unchanged tone,
  plus the DOM render test for header text and title.

## Required Skills

None — `AGENTS.md` covers the repo (miso required).

## Acceptance Criteria

- [x] Agent Chat entry `contextUsage` carries `inputTokens`, `cacheReadTokens`, `cacheWriteTokens`
      parsed from OpenCode `cache.last` when present and valid.
- [x] Missing, zero-denominator, or negative cache stats leave cache fields absent while context
      usage still displays.
- [x] Agent Chat header shows `60.7k / 1.0M · 98% Cache` style text when cache data is present and
      the existing token usage text alone otherwise.
- [x] Header tooltip includes the cache hit percentage and read/input token counts.
- [x] Existing tone thresholds, transient retention, definitive clearing, and list endpoint
      behaviour are unchanged.
- [x] `./scripts/check.sh` passes.

## Out of Scope

- Session-cumulative cache hit percentage (`cache.session`).
- Cache hit percentage in the Agent Chat list, Agents table, or other screens.
- Changes to OpenCode or its context usage endpoint.
- Configurable cache thresholds or colors.
- Displaying cache miss counts or cache-write metrics separately.

## Further Notes

Derived from ticket `201MANGKFAHB2NFE19N0N8J10VY` (agent chat cache hit percentage). The ticket's
screenshot shows `98% cache`; the user asked for the label capitalized as `Cache`.
