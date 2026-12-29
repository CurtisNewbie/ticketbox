**Status:** done

## Problem Statement

The Agent Chat footer shows the compact session total with a redundant `tok` suffix
(`Session 109.0k tok`), and the last-response output speed uses a long `tok/s` unit
(`5.6 tok/s`). The user wants the visible footer copy tightened to `Session 109.0k` and
`5.6 t/s`.

## Solution

Remove the ` tok` suffix from the visible session-total footer label and change the visible
last-response speed unit from `tok/s` to `t/s`. Tooltip text, backend data, API shapes and all other
footer behaviour stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want the session total to read `Session 109.0k` without a trailing
   `tok`, so that the compact footer label is shorter and cleaner.
2. As an Agent Chat user, I want the last-response speed to read `5.6 t/s`, so that the footer uses
   a shorter speed unit.
3. As an Agent Chat user, I want the footer tooltip wording unchanged, so that exact token and
   speed details remain as before.
4. As an Agent Chat user, I want session fallback labels (`Session 2 responses`, `Session 45s`) and
   dashboard/narrow layouts unchanged apart from the removed `tok` and shortened speed unit, so
   that no other footer behaviour changes.

## Implementation Decisions

- In the visible session-usage footer label, `Session <compact total> tok` becomes
  `Session <compact total>`. Responses-only and duration-only session labels stay unchanged.
- In the visible last-response speed part, `<speed> tok/s` becomes `<speed> t/s`. The speed formula
  and formatting (`5.6` one decimal) stay unchanged.
- Tooltips remain unchanged: output speed tooltip keeps `tok/s` and session usage tooltip keeps
  `tokens`.
- No backend, API, schema, config or frontend layout change. The existing narrow/desktop visibility
  rules stay unchanged.

## Contracts

### Data

- No data shape or persistence change.

### Interfaces

- Visible Agent Chat footer text only:
  - session total group: `Session 109.0k` (previously `Session 109.0k tok`);
  - last-response speed: `5.6 t/s` (previously `5.6 tok/s`).
- Tooltip/accessibility strings and API payloads are unchanged.

### Config

- No config key.

## Invariants

- Footer speed still uses generated output+reasoning tokens over duration.
- Session total still sums input, cache read/write and output+reasoning tokens.
- Tooltips still show exact token counts and `tok/s` wording.

## States and failure

- N/A — pure visible-label wording change; existing unavailable/partial/zero handling is unchanged.

## Boundaries

- Frontend-only change; backend and OpenCode data sources remain unchanged.

## Testing Decisions

Good tests assert the visible footer strings and tooltip strings through the existing frontend pure
logic tests and embedded footer harness.

Seam: existing frontend pure logic tests in `scripts/frontend-test.js` (and existing fake-DOM footer
harness if it asserts visible text), covering session total label, session fallback labels,
last-response speed label, and unchanged tooltips; final gate is `./scripts/check.sh`.

## Required Skills

- `miso` — repo-required for every ticketbox task (backend unchanged, conventions still apply).

## Acceptance Criteria

- [x] Visible Agent Chat session total label omits `tok`: `Session 109.0k`.
- [x] Visible last-response speed uses `t/s`: `5.6 t/s`.
- [x] Tooltip text, API shape, backend and layout/narrow behaviour are unchanged.
- [x] Frontend tests cover the updated labels and `./scripts/check.sh` passes.

## Out of Scope

- Changing tooltip units or wording.
- Backend/API/schema/config changes.
- Changing speed/session calculations or formatting precision.

## Further Notes

- Follow-up to the shipped `agent-chat-session-usage` and `agent-chat-tok-s` footer specs, whose
  shipped spec text stays frozen.
