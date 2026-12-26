**Status:** done

## Problem Statement

On desktop, the Agent Chat footer shows the current context token usage and cache hit percentage, but
not which model produced the last response, how long that response took, or how fast it generated
tokens. To see those figures the user has to leave ticketbox and read the OpenCode TUI. The user
wants them appended to the same footer line, as in the ticket examples:
`243.9k / 1.0M · 100% Cache · deepseek-v4.1-flash-1214 · 1m 31s · 167.6 tok/s`.

## Solution

On desktop widths above the existing narrow breakpoint, append a trailing group to the Agent Chat
footer line for the last completed assistant response: its model id, its response duration, and its
output speed in tok/s. The figures are derived from OpenCode's assistant messages: model from the
message's model id, duration from the message's creation to completion, generated tokens from
output plus reasoning, and tok/s from generated tokens divided by the full response duration, shown
with one decimal place (`167.6 tok/s`). Duration uses compact units (`45s`, `1m 31s`, `1h 2m 5s`).

Each available figure is appended as ` · <value>` after the existing token/cache text; missing
figures are omitted rather than replaced with a placeholder. When context usage is unavailable but
response figures are available, the footer shows the trailing group alone. On narrow/mobile layouts
the trailing group is hidden and the footer keeps the existing token/cache text. While a new
response is streaming, the last completed response's figures stay shown until the new response
completes. The footer tooltip appends the same detail: model, response time, and output speed with
the exact generated token count and exact duration in seconds.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop Agent Chat user, I want to see the model id of the last completed assistant response
   at the end of the footer line, so that I know which model answered without opening OpenCode.
2. As a desktop Agent Chat user, I want to see the duration of the last completed assistant response
   in compact units (for example `1m 31s`), so that I know how long it took.
3. As a desktop Agent Chat user, I want to see the last completed assistant response's output speed
   as tok/s with one decimal place (for example `167.6 tok/s`), so that I can compare response
   speeds.
4. As a desktop Agent Chat user, I want the figures formatted exactly like the reference
   `deepseek-v4.1-flash-1214 · 1m 31s · 167.6 tok/s` and appended after `100% Cache` with ` · `
   separators, so that the footer reads as one line.
5. As a desktop Agent Chat user, I want tok/s computed from output plus reasoning tokens over the
   full response duration from message creation to completion, so that the speed reflects all
   generated tokens.
6. As a desktop Agent Chat user, I want the model shown as the raw model id (`model.id`), without
   the provider, so that it matches the OpenCode display.
7. As a desktop Agent Chat user, I want the footer tooltip to append `Model: ...`,
   `Response time: ...`, and `Output speed: ... (<N> output+reasoning tokens in <S>s)` after the
   existing context/cache tooltip text, so that the exact underlying numbers are available on hover
   or focus.
8. As a narrow/mobile Agent Chat user, I want the existing token/cache footer text to stay
   unchanged without the model, duration, or tok/s trailing group or its tooltip detail, so that the
   change is desktop-only.
9. As a user watching a new response stream, I want the last completed response's figures to stay
   shown until the new response completes, so that the footer does not blank during work.
10. As a user of an older OpenCode or an incomplete response, I want only the available figures
    shown and missing ones omitted, so that no placeholder or broken value appears.
11. As a user whose context usage is unavailable (for example an older OpenCode) while the last
    completed response still has model/time/tokens, I want the footer to show the response group
    alone on desktop, so that I still see model, duration, and speed.
12. As a user with a response whose generated token count is zero or whose duration is not positive,
    I want tok/s omitted while any still-valid model or duration part shows, so that no
    divide-by-zero or meaningless speed appears.
13. As a user whose Agent Chat entry refresh fails transiently, I want the last known context usage
    and response figures retained, consistent with the existing context usage retention.
14. As a user where neither context usage nor response figures are available, I want the footer
    label hidden as it is today.
15. As a developer, I want the last-response derivation tested at the Agent Chat entry seam with a
    fake OpenCode, and the formatting and visibility tested as pure frontend logic plus the existing
    fake-DOM footer harness, so that behaviour is covered without testing internals.
16. As a user opening an Agent Chat, I want the entry request to still succeed when the OpenCode
    message fetch fails, so that a missing speed figure never breaks the chat view.

## Implementation Decisions

- The trailing figures come from the newest completed assistant message of the OpenCode session's
  message history. An assistant message counts as completed when it carries `time.completed` and
  `time.completed > time.created`. Messages without completion are skipped; while a new response is
  streaming, the search returns the previous completed assistant message, which keeps its figures
  shown. The search walks message history newest to oldest across pages until a completed assistant
  message is found or the history ends, skipping non-assistant messages.
- Derived fields from that message: model id is `model.id` (raw model id, no provider id);
  duration is `time.completed - time.created` in milliseconds; generated tokens are
  `tokens.output + tokens.reasoning`. The fields are optional and independently omitted when
  unusable: model id when empty, duration unless positive, generated tokens unless positive.
- The Agent Chat entry response gains an optional `lastResponse` object carrying only the usable
  fields (`modelId`, `durationMs`, `outputTokens`); the whole object is absent when no field is
  usable. The list endpoint does not fetch or carry `lastResponse`. Context usage fields and
  `contextUsageError` keep their existing meaning.
- The OpenCode message fetch for `lastResponse` is an added read during entry enrichment. Its
  failure, or an unavailable/invalid message endpoint, leaves `lastResponse` absent and does not
  fail the entry or set `contextUsageError`. No `lastResponse`-specific error flag is added.
- Formatting and composition live in pure frontend logic:
  - Model part: `modelId`.
  - Duration part: whole seconds rounded to the nearest second, minimum `1s` for a positive
    duration; compact units with no zero-padding: `45s`, `2m`, `1m 31s`, `1h 2m`, `1h 2m 5s`
    (zero-valued smaller units omitted).
  - Speed part: `outputTokens / (durationMs / 1000)` formatted with exactly one decimal followed by
    a space and `tok/s` (`167.6 tok/s`). Requires positive `outputTokens` and positive `durationMs`;
    otherwise the speed part is omitted.
  - Visible text: existing token/cache text, then each available response part in order model,
    duration, speed, each prefixed by ` · `. The label is visible when either the token/cache view
    or the response group has content.
  - Tooltip: existing context/cache tooltip text (when present), then each available detail in
    order `Model: <modelId>`, `Response time: <formatted duration>`,
    `Output speed: <speed> tok/s (<exact generated tokens> output+reasoning tokens in <seconds>s)`,
    joined with ` · `. Exact generated tokens use comma grouping; seconds show one decimal
    (for example `91.1s`). When context usage is absent, the tooltip is the response detail alone.
- Desktop-only: the trailing group's visible parts and their tooltip detail appear only above the
  existing narrow breakpoint (desktop split layout); at narrow width (`max-width: 48rem`) the
  label shows the existing token/cache text and tooltip unchanged. Layout switches re-render the
  label.
- Retention: a failed entry request retains the last known context usage and response figures,
  as context usage already does. A successful entry response carrying `contextUsageError`
  (transient OpenCode failure) and no usable `lastResponse` also retains the last known response
  figures, matching context usage retention; a usable `lastResponse` in that response replaces
  the previous figures. A successful entry response without `contextUsageError` and without
  `lastResponse` clears the response group. `contextUsageError` keeps its existing meaning.
- No persistence: `lastResponse` is derived per entry request from OpenCode; no database column,
  table, migration, server cache, lock, or config key is added.
- Orchestration ownership: the backend entry enrichment owns fetching context usage and
  `lastResponse` and assembling the entry, with no lock, cache, or write ordering to manage. The
  frontend owns pure formatting, layout-dependent composition, and retention.

## Testing Decisions

Good tests assert observable behaviour at public boundaries: the entry response shape derived from
fake OpenCode responses, the footer text/tooltip/visibility rendered from entry data, and the CSS
narrow/desktop contract. Tests do not assert private helper internals or mock internal
collaborators.

Seams:

1. Agent Chat entry seam (`GetAgentChatEntry` / entry endpoint with fake OpenCode) — catches
   selection of the newest completed assistant message, skipping incomplete messages, paging older
   pages, summing output and reasoning tokens, omitting unusable fields, absent `lastResponse` on
   message-fetch failure without failing the entry or setting `contextUsageError`, and the list
   endpoint staying unchanged. Misses real OpenCode schema drift beyond the fixtures.
2. Frontend pure view logic plus the existing fake-DOM footer rendering harness and CSS/narrow
   contract — catches formatting (model, compact duration, one-decimal tok/s), joined text order,
   partial availability, response-group-only display when context usage is absent, tooltip detail
   wording, retention on failed entry load, and narrow vs desktop visibility. Misses real browser
   pixel layout beyond the media query contract.

Prior art: existing Agent Chat context usage entry tests with a fake OpenCode and existing Node
frontend tests for pure view logic and the fake-DOM footer with a CSS tone contract; final gate is
the repo check script.

## Required Skills

- `miso` — backend entry enrichment and OpenCode client conventions (already required by
  `AGENTS.md` for every task in this repo).

## Acceptance Criteria

- [x] The Agent Chat entry response carries optional `lastResponse` (`modelId`, `durationMs`,
  `outputTokens` as usable) derived from the newest completed assistant message; absent when none
  or when the message fetch fails; the list endpoint carries none.
- [x] Desktop footer shows the trailing group after the token/cache text in order model, duration,
  speed, separated by ` · `, for example
  `243.9k / 1.0M · 100% Cache · deepseek-v4.1-flash-1214 · 1m 31s · 167.6 tok/s`.
- [x] Duration uses compact units with rounded seconds; tok/s uses output+reasoning tokens over
  full response duration with one decimal and unit `tok/s`.
- [x] Missing figures are omitted; a non-positive duration or zero generated tokens omits tok/s
  while valid parts still show; no placeholders appear.
- [x] While a response streams, the last completed response's figures show; they update when the
  new response completes.
- [x] When context usage is unavailable but response figures exist, desktop shows the trailing
  group alone; when neither exists the footer label stays hidden.
- [x] Narrow/mobile layout shows the existing token/cache text and tooltip without the trailing
  group or its tooltip detail; desktop layout shows them.
- [x] Tooltip appends model, response time, and output speed detail with exact token count and
  duration seconds after the existing context/cache tooltip when present.
- [x] A failed entry refresh retains last known context usage and response figures.
- [x] No database schema, migration, cache, lock, or config change is added.
- [x] The repo check script passes as the final gate.

## Out of Scope

- Showing model, duration, or tok/s on narrow/mobile layouts.
- Per-message speed or timing badges in the message list.
- Live streaming tok/s, session-cumulative speed, or total session duration.
- Provider name, display name, or model variant in the footer or tooltip.
- A settings toggle or config key for the feature.
- Backend persistence, database changes, caching, or list-endpoint enrichment.
- Changing existing context usage, cache percentage, or session status behaviour.
- Modifying OpenCode data or its history.

## Further Notes

OpenCode's context usage endpoint exposes token and cache figures but no duration or speed.
Assistant messages from the session message endpoint carry `model` (`id`, `providerID`, optional
`variant`), `time` (`created`, optional `completed`), and `tokens` (`output`, `reasoning`, and
others). Ticket examples: the existing line `243.9k / 1.0M · 100% Cache` and the reference trailing
group `· deepseek-v4.1-flash-1214 · 1m 31s · 167.6 tok/s`.
