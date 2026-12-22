# Spec: Compact Agent Chat mobile input and Close gap

**Status:** done

## Problem Statement

On a mobile device, the Agent Chat dialog still has a large gap between the message input and the
Close button. The previous change reduced the footer's bottom spacing, but the dialog body keeps its
full 16px bottom padding, so the input sits about 26px above Close at 320px width.

## Solution

On narrow screens, reduce the Agent Chat dialog body bottom padding from 16px to 8px. The footer
top padding stays 6px, so the gap between the message input and the Close button shrinks from about
26px to about 18px at 320px width.

The message input, Close button size, composer sizing, footer bottom padding and every other dialog
keep their current layout. Desktop Agent Chat stays unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile user of Agent Chat, I want the message input closer to the Close button, so that the
   bottom of the dialog feels compact.
2. As a mobile user of Agent Chat, I want the Close button to stay visually separated from the input
   by a consistent gap, so that the control remains easy to identify and tap.
3. As a mobile user of Agent Chat, I want the safe-area bottom inset and 6px footer bottom padding
   preserved, so that Close stays clear of the device home indicator.
4. As a mobile user of Agent Chat, I want the input box, Close button size and composer padding
   unchanged, so that only the excess gap is removed.
5. As a desktop user of Agent Chat, I want the dialog spacing to remain unchanged, so that the
   compact spacing applies only to narrow screens.
6. As a mobile user of Create Ticket, View Ticket and Edit Ticket, I want their dialog body and
   footer padding unchanged, so that the change stays limited to Agent Chat.
7. As a mobile user of Agent Chat, I want the message list to keep its scrolling and bottom-pinning
   behaviour, so that the padding change does not disturb chat reading.
8. As a developer, I want existing contract tests to pin the narrow Agent Chat body and footer
   spacing, so that a regression fails the frontend check.

## Implementation Decisions

- The change applies only under the existing narrow-screen breakpoint `max-width: 48rem` to the
  Agent Chat dialog body.
- Narrow Agent Chat dialog body bottom padding changes from 16px to 8px. Top and horizontal body
  padding, including side safe-area insets, stay unchanged.
- Footer top padding stays 6px and footer bottom padding stays 6px plus the safe-area bottom inset.
  The message input, composer, Close button and all other dialogs remain unchanged.
- Desktop Agent Chat keeps the existing shared dialog body padding of 16px.
- The frontend owns this presentation rule and applies it at render time. No backend request,
  persisted state, cache, lock or cross-layer ordering is involved.

## Testing Decisions

- Good tests verify observable layout contracts at the existing embedded frontend test seam, not
  private implementation details.
- Seam 1: existing embedded frontend markup and CSS contract tests in the frontend test suite. A new
  narrow Agent Chat assertion pins the 8px body bottom padding and unchanged other body and desktop
  padding, while the existing narrow footer test keeps pinning the 6px footer padding.
- Seam 2: a browser check on an isolated ticketbox instance at 320px and 375px phone widths
  verifies the rendered input-to-Close gap is smaller than before, the footer remains compact, and
  desktop layout is unchanged. The browser check is used because rendered spacing cannot be proven
  from CSS text alone.
- Tests start red: the new contract assertion fails against the current frontend before the change.
- Prior art: existing frontend tests cover narrow Agent Chat dialog body, composer and footer
  layout and safe-area padding.
- Run `node --test scripts/frontend-test.js` and `./scripts/check.sh`.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Contracts

### Data

N/A — not settled: no persisted data, schema or API payload changes.

### Interfaces

N/A — not settled: no HTTP endpoints, payloads or control ids change.

### Config

N/A — not settled: no new config keys.

## Invariants

- On narrow screens, Agent Chat dialog body bottom padding is 8px.
- Narrow Agent Chat footer vertical padding stays 6px, with the safe-area bottom inset added to the
  bottom padding.
- Agent Chat composer, message input and Close button sizing are unchanged.
- Desktop Agent Chat and all other dialogs keep their existing body and footer padding.

## States and failure

N/A — not settled: no state transitions, persistence or failure paths change.

## Boundaries

N/A — not settled: no external system is read or written; the change stays inside the embedded
frontend layout.

## Acceptance Criteria

- [x] On narrow screens, Agent Chat dialog body bottom padding is 8px while other body padding and
      side safe-area insets stay unchanged.
- [x] Narrow Agent Chat footer top padding stays 6px and bottom padding stays 6px plus the safe-area
      bottom inset.
- [x] Agent Chat input, composer and Close button sizing remain unchanged.
- [x] Desktop Agent Chat and all other dialog padding remain unchanged.
- [x] New frontend contract test fails before the change and passes after it.
- [x] `node --test scripts/frontend-test.js` and `./scripts/check.sh` pass.
- [x] Browser check at 320px and 375px verifies the reduced input-to-Close gap and unchanged desktop
      layout.

## Out of Scope

- Further changes to footer bottom padding, safe-area insets or other dialog padding.
- Changes to Agent Chat message list, message width, scrolling or unread behaviour.
- Changes to View Ticket mobile footer layout.
- Backend, API, database or config changes.

## Further Notes

Follow-up to `.scratch/20261222-2005-mobile-footer-ui/spec.md`, which set the narrow Agent Chat
footer padding to 6px and left the dialog body bottom padding unchanged.
