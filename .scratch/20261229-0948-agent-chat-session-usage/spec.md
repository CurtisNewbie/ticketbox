**Status:** done

## Problem Statement

Agent Chat shows per-response stats (model, duration, tok/s, context usage, cache hit) and current
context usage, but no running total for the whole session. The desktop footer should show a compact
per-session usage total with the full breakdown in its tooltip, hidden on narrow/mobile layouts.

## Solution

On the Agent Chat entry response, add optional `sessionUsage` totals derived from the OpenCode
session message history: completed assistant responses with usage, output plus reasoning tokens,
input tokens, cache read/write tokens, total response duration. Add `sessionUsageError` for
transient OpenCode failures, classified like `contextUsageError`. The message history walk is shared
with `lastResponse` so one paginated pass produces both values. On desktop, append a compact
`Session <tokens> tok · <cache>% Cache · <duration>` group to the existing footer label with the
full breakdown in the tooltip; narrow/mobile keeps the existing context usage and last response
text only.

## Repos

- ticketbox — base `main`

## Implementation Decisions

- `ticket.AgentChatUsage` fields: `responses`, `outputTokens` (output + reasoning), `inputTokens`,
  `cacheReadTokens`, `cacheWriteTokens`, `durationMs`; all optional integers and omitted when zero.
  `AgentChatEntry` gains `sessionUsage` and `sessionUsageError` (both omitempty).
- A single paginated walk of `/api/session/<id>/message` accumulates usage from every completed
  assistant message (`time.completed > time.created`), summing non-negative token fields and
  response durations while recording the newest usable `lastResponse`. A message counts toward
  `responses` when it carries a `tokens` object. Cursor cycles stop the walk; a failed page returns
  `sessionUsage` absent, with `sessionUsageError` true only for transient statuses (network, 401,
  403, 408, 429, 5xx except 501), matching context usage. Definitive failures (404, malformed JSON,
  unsupported 501) leave both absent without an error flag. `lastResponse` keeps its existing
  meaning and failure behaviour.
- The list endpoint does not fetch session usage. No persistence, cache, migration or config key is
  added.
- Frontend pure logic normalizes session usage, computes total tokens (input + cache read/write +
  output), cache hit percentage (cache read shared by input + cache read/write), compact duration
  with the existing duration formatter, and formats token counts with the existing compact token
  formatter. Visible text is prefixed `Session ` and skips unavailable parts; responses-only usage
  falls back to `<n> response(s)`. Tooltip gives exact counts, responses, cache hit ratio with read
  and total input tokens, and total response time with exact seconds.
- The footer label hides the session group on narrow layouts and retains the previous session usage
  on a failed entry request or `sessionUsageError` unless a usable `sessionUsage` is present,
  mirroring `lastResponse` retention. Closing/resetting the chat clears it.

## Testing Decisions

- Backend seam: Agent Chat entry with fake OpenCode, covering aggregation across paged messages,
  skipping incomplete/user messages, missing/zero fields, transient vs definitive failures, cursor
  cycle, and list endpoint staying free of usage fetches.
- Frontend seams: pure `agentChatSessionUsageView` / `agentChatSessionUsageUpdate` and
  `agentChatFooterLabelView` tests, plus the fake-DOM footer harness for rendering, retention,
  narrow hiding and reset.
- `doc/api.md` and generated API registration are refreshed with `misoapi`; final gate is
  `./scripts/check.sh`.

## Required Skills

- `miso` — backend entry enrichment and OpenCode client conventions (required by `AGENTS.md` for
  every task in this repo).

## Acceptance Criteria

- [x] Agent Chat entry returns optional `sessionUsage` totals aggregated across all message pages,
      with `sessionUsageError` for transient message-fetch failures; list stays unchanged.
- [x] Desktop footer shows the compact session total after existing usage and last response stats
      with full breakdown tooltip; narrow/mobile hides it.
- [x] Missing/zero fields are omitted cleanly; failed or transient refreshes retain the last known
      session total.
- [x] `doc/api.md` is updated and `./scripts/check.sh` passes.

## Out of Scope

- Persisting or caching session totals, config keys, database changes.
- Per-model breakdown or models-seen list.
- Showing session totals on narrow/mobile or touch layouts.
- Changing context usage or last response behaviour.
