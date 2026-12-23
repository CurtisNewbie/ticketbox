**Status:** done

## Problem Statement

Two Agent Chat display issues make messages and question forms harder to read:

1. Agent Chat messages show only the role label ("Assistant" or "User") with no message time, so the
   user cannot tell when a message was sent.
2. In a pending Question Form, the Submit and Dismiss buttons sit on the left side of the card
   instead of the right, where the form actions belong.

## Solution

Show each labeled Agent Chat message's time beside its role label: to the right of the Assistant
label and to the left of the User label (inward of the label), in small muted text. The time is a
fixed 24-hour clock in the browser's local timezone (`HH:mm`), with the full locale date and time
available as a hover tooltip. No time is shown when a message has no usable timestamp or no role
header.

Right-align the pending Question Form's Submit/Dismiss button group at all widths, keeping the
existing button order, gap, wrapping, and form behavior.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user reading Agent Chat, I want each labeled Assistant and User message to show its time, so that I know when the message was sent.
2. As a user scanning an Assistant message, I want the time immediately to the right of the Assistant label, so that it reads together with the role without covering the bubble.
3. As a user scanning a User message, I want the time immediately to the left of the User label, so that it sits inward beside the role and stays aligned with the right-aligned User label.
4. As a user reading the role header, I want the time in small, muted, normal-weight text, so that the role label remains the primary identification.
5. As a user comparing messages, I want the clock format to be a fixed 24-hour `HH:mm`, so that times are concise and consistent regardless of browser locale.
6. As a user checking an older message, I want hovering the time to show the full locale date and time, so that a clock-only time is unambiguous.
7. As a user watching a live streaming Assistant reply, I want no fabricated time shown before the message timestamp is available, so that the chat never displays a misleading time.
8. As a user reading tool-only messages, settled question cards, and Compaction cards, I want their existing display left unchanged with no role-label time, so that unrelated Agent Chat chrome stays as it is.
9. As a user reading Agent Chat on desktop or mobile, I want the existing role/bubble alignment, widths, wrapping, and scroll behavior preserved, so that the added time does not break the conversation layout.
10. As a user answering a pending Question Form, I want the Submit and Dismiss buttons aligned to the right of the card, so that the action row sits on the right as expected.
11. As a user answering a Question Form, I want the buttons to keep their Submit-then-Dismiss order and existing spacing, so that the current behavior and muscle memory stay intact.
12. As a user on a narrow or touch viewport, I want the Question Form actions right-aligned there too, so that the form footer behaves consistently across viewport sizes.
13. As a user with multiple pending Question Forms, I want every pending form's action row right-aligned consistently, so that each card reads the same way.

## Implementation Decisions

- Message time appears only on User and Assistant messages that render a role header and carry a
  usable positive finite timestamp (`createdAt`). Live streaming messages carrying a zero timestamp,
  tool-only messages without a role header, settled question cards, and Compaction cards show no
  time.
- Assistant role header reads left-to-right as label then time; User role header reads left-to-right
  as time then label, so each time sits inward beside its role label.
- Time text is 11px, normal weight, and uses the existing muted text color; it stays on the same
  row as the 12px bold role label with a small gap. Existing role/bubble alignment and narrow-screen
  rules stay unchanged.
- Clock text is fixed 24-hour `HH:mm` in the browser's local timezone, zero-padded to two digits.
  The tooltip uses the existing full locale date/time formatter.
- Add the clock-formatting/view decision to the shared embedded frontend logic as a pure helper so
  it is testable independently of the DOM; the embedded renderer uses it to decide whether and how
  to render the time element.
- Right-align the pending Question Form action group with flex justification on the existing action
  row at all widths. Keep `display: flex`, wrapping, the existing 8px gap, and Submit-then-Dismiss
  order.
- No backend, API payload, persistence, or config changes: the feature uses the existing Agent Chat
  message `createdAt` value already returned to the frontend.

## Contracts

### Data

No new tables, columns, JSON payload fields, or config keys. The existing Agent Chat message
history response already carries `createdAt` (epoch milliseconds, `int64`) and a unique message id
per chat; each message id identifies exactly one message, and `createdAt` is zero when a live
message has not yet been persisted with a timestamp.

### Interfaces

No HTTP API or message contract changes. The embedded frontend renderer consumes the existing
normalized message view (`role`, `text`, `createdAt`, attached settled forms) and the pending form
view; a new pure helper returns the clock text for a timestamp (or an empty value when the
timestamp is missing/invalid). No failure codes change.

### Config

N/A — no configuration keys are added or changed.

## Invariants

- A role header's time is shown if and only if the message renders a role header and its
  timestamp is a finite number greater than zero.
- Assistant role header order is label then time; User role header order is time then label.
- Existing message role/bubble alignment and narrow-screen alignment rules are not overridden.
- The Question Form action group keeps Submit before Dismiss, its 8px gap, and wrapping behavior,
  and is right-aligned at every viewport width.

## States and failure

- Message with valid positive timestamp → time text shown with full-date/time tooltip.
- Message with missing, non-numeric, non-finite, zero, or negative timestamp → no time element
  shown; no fallback date is fabricated.
- Live streaming message before timestamp persistence → behaves as zero timestamp and shows no
  time; when later snapshots include the timestamp, the rendered message shows time on re-render.
- Tool-only message, settled form card, and Compaction card → no time.
- Question Form in pending, submitting, dismissing, error, or disabled state → action group stays
  right-aligned with the same button order and disabled behavior; no state change.

## Boundaries

Agent Chat message history is read from the existing opencode-backed service through the existing
backend endpoint; this change writes nothing to that system and adds no cross-system ordering,
idempotency, or retry logic. Rendering is owned by the embedded frontend and requires no lock or
cache; the helper only formats an already-received timestamp, and no new boundary failure mode is
introduced.

## Testing Decisions

Good tests verify observable behavior at existing seams rather than implementation structure:
what time text is produced for a timestamp, whether/when the renderer shows a time element with
the expected placement and tooltip, and the rendered layout rules. Both seams already exist in this
repo's frontend test suite.

1. **Pure shared frontend logic seam** — exported formatting/view helpers, tested with Node's test
   runner. Covers fixed 24-hour `HH:mm` formatting in local time, zero-padding, and empty output
   for missing/non-finite/non-positive timestamps. Prior art: existing `formatTime` /
   `formatShortTime` and Agent Chat logic tests.
2. **Embedded page markup, DOM, and style seam** — existing embedded-page tests that extract and
   execute frontend functions in a fake-DOM harness and assert rendered markup/CSS. Covers role
   header time element presence, Assistant label-then-time / User time-then-label order, tooltip
   from the full locale formatter, no time for zero timestamp/tool-only/Compaction cards, 11px
   muted normal styling, right-aligned action group at all widths with gap and order preserved, and
   unchanged narrow-screen alignment. Prior art: existing Agent Chat layout and question form tests.

The user confirms these seams as part of spec approval before implementation starts.

## Required Skills

- miso — per `AGENTS.md`, required at the start of every task in this repo.

## Acceptance Criteria

- [x] Labeled Assistant messages show a time immediately to the right of the "Assistant" label.
- [x] Labeled User messages show a time immediately to the left of the "User" label.
- [x] Time text is fixed 24-hour `HH:mm` in the browser's local timezone, zero-padded, styled 11px, normal weight, muted color.
- [x] Hovering the time shows the full locale date and time tooltip.
- [x] Messages with missing/non-finite/non-positive timestamps show no time; live streaming messages with zero timestamp show no time.
- [x] Tool-only messages, settled question cards, and Compaction cards show no time.
- [x] Assistant/User role and bubble alignment, widths, wrapping, and narrow-screen behavior are unchanged.
- [x] Pending Question Form Submit/Dismiss actions are right-aligned at all widths, with Submit before Dismiss, 8px gap, and wrapping preserved.
- [x] Frontend tests cover the clock formatting helper and the rendered time/action layout; full suite passes.

## Out of Scope

- Showing dates instead of clock-only text for older messages (full date/time is tooltip-only).
- Adding time to Compaction cards, settled question cards, or tool-only messages.
- Changing the Question Form button order, labels, confirmation behavior, validation, or request
  handling.
- Any backend, API, schema, or configuration change.
- Any change to other action rows or UI surfaces.

## Further Notes

Covers ticketbox tickets `201MAGS1S8A3KSJ101J9TRX617F` ("agent chat display msg time") and
`201MAGRBWY3KWK641X3E09Q0X3G` ("question tool buttons moved to the right").
