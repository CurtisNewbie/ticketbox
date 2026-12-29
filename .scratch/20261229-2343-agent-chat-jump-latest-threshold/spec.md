**Status:** done

## Problem Statement

The previous-user-message arrow now appears only when the Agent Chat message list is scrolled at
least one viewport height above the bottom, but the `Jump to latest` pill still shows as soon as the
user scrolls any small amount away from the bottom. The user wants `Jump to latest` to use the same
one-viewport visibility threshold.

## Solution

Keep the `Jump to latest` pill hidden until the message list is scrolled at least one viewport
height above the bottom, then show it with its existing label and new-message count; hide it again
when the scroll depth falls below one viewport or returns to the bottom. New-message counting,
reset and follow-bottom rules stay as shipped.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user scrolled slightly away from the bottom (less than one viewport height), I
   want `Jump to latest` hidden, so that the pill does not appear for small scroll movements.
2. As an Agent Chat user scrolled at least one viewport height above the bottom, I want
   `Jump to latest` visible with its new-message count, so that I can return with one click.
3. As an Agent Chat user, I want new-message counting to keep its existing away-from-bottom rules:
   messages arriving while scrolled up increment the count, and the count shows once the pill is
   visible.
4. As an Agent Chat user, I want clicking the pill, returning to bottom and resizing to keep their
   current behaviour.

## Implementation Decisions

- Frontend-only JS/test change; no backend, API, storage, schema or config change.
- `syncAgentChatJumpState` keeps computing `atBottom` with the existing at-near-bottom check for
  `agentChatReconcileJumpCount` (count/reset rules unchanged).
- Compute `scrolledUp = !atBottom && container && TicketboxTicketLogic.agentChatScrolledUpOneViewport(container.scrollTop, container.scrollHeight, container.clientHeight)`.
- Pass `!scrolledUp` as the at-bottom/visibility input to `agentChatJumpPillState`, so the pill is
  visible only at or beyond one viewport height of scroll depth from the bottom.
- No change to `agentChatJumpPillState`, `agentChatReconcileJumpCount`, the prev-user button,
  jump click, markup, CSS, or questions/older-page scroll logic.
- Existing jump-pill harness fixtures whose lists were shorter than two viewports are adjusted so
  their scrolled-up cases sit at least one viewport height above bottom; a new case covers the
  hidden-within-one-viewport threshold and count accumulation appearing when crossing the threshold.

## Testing Decisions

- **Static wiring seam** in `scripts/frontend-test.js`: assert `syncAgentChatJumpState` computes the
  one-viewport predicate and feeds `!scrolledUp` to `agentChatJumpPillState`.
- **Fake-DOM harness seam**: assert pill hidden when scrolled slightly away from bottom (within one
  viewport), hidden at bottom, visible at/above one viewport scroll depth; new messages arriving in
  the hidden near-bottom zone still count and the count appears once the threshold is crossed;
  existing jump, reset, prepend, queued and resize cases keep passing with adjusted scroll depths.
- Existing pure logic tests stay unchanged.

## Required Skills

None — `AGENTS.md` requires `miso`; the lane adds `tdd` and `code-review`.

## Contracts

### Data

N/A

### Interfaces

| Interface | Contract |
|---|---|
| Pill visibility | Visible only when `agentChatScrolledUpOneViewport(scrollTop, scrollHeight, clientHeight)` is true (`scrollHeight - clientHeight - scrollTop >= clientHeight`) and the chat is open with messages; hidden otherwise. |
| Pill label/action | Unchanged (`Jump to latest` / `Jump to latest (N)`, instant scroll to bottom, follow-bottom true, count reset). |
| Count rules | Unchanged: reconciled against existing at-near-bottom condition; reset at bottom/open/close. |

### Config

N/A

## Invariants

- Pill visibility is hidden within less than one viewport height of scroll depth from the bottom.
- Count reconciliation, reset and follow-bottom behaviour stay unchanged.
- Click action, markup, CSS, prev-user button and scroll anchoring stay unchanged.
- No backend, API, storage, schema or config change.

## States and failure

Pill hidden at bottom and within one viewport height; visible at/above one viewport height. Missing
or non-finite geometry yields hidden. Empty/absent list hides and resets count as before.

## Boundaries

- **Browser DOM**: scroll geometry and pill visibility. No new request.
- **Backend**: no change.

## Acceptance Criteria

- [x] `Jump to latest` stays hidden when scrolled less than one viewport height from the bottom.
- [x] `Jump to latest` is visible at or above one viewport height scroll depth from the bottom, with
      its existing label and count.
- [x] Count accumulation, reset at bottom, resize, prepend, queued, click-jump and open-scroll
      behaviour stay unchanged.
- [x] Static wiring and harness tests pass; repository check script passes.

## Out of Scope

- Backend, API, storage, schema, config or generated docs.
- Changing pill markup, placement, style or label.
- Changing new-message count rules, follow-bottom behaviour or the prev-user button.

## Further Notes

Follow-up to shipped specs `20261229-1524-agent-chat-jump-latest` and
`20261229-2332-agent-chat-prev-user-scroll-depth`; both stay frozen and this change takes its own
record.
