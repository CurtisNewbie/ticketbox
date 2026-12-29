**Status:** done

## Problem Statement

The previous-user-message arrow stays visible on desktop because hovering the Agent Chat transcript
reveals it, so it appears all the time while the pointer is over the chat. The user wants it present
only after scrolling up at least one viewport height from the bottom of the message list.

## Solution

Reveal the previous-user-message button based on scroll depth, not hover: show it only when the
message list is scrolled at least one viewport height away from the bottom (and an earlier loaded
user message sits above the viewport). Hide it at/near the bottom and whenever the scroll depth is
less than one viewport height, on both desktop and touch devices.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop Agent Chat user, I want the arrow hidden while I am at the bottom or within one
   viewport height of it, even when my pointer is over the chat, so that it never blocks messages
   during normal reading.
2. As an Agent Chat user scrolled up at least one viewport height, I want the arrow visible (when a
   qualifying earlier user message exists above), so that I can click it to jump to the previous
   user message.
3. As a touch-device user, I want the same scroll-depth rule instead of the jump-pill visibility
   rule, so that desktop and touch behave consistently.
4. As a keyboard user, I want focus-visible to still reveal the button.

## Implementation Decisions

- Frontend-only CSS/JS/test change; no backend, API, storage, schema or config change.
- New pure exported helper `agentChatScrolledUpOneViewport(scrollTop, scrollHeight, clientHeight)`
  in `ticket-logic.js`: true when all three are finite numbers, `clientHeight > 0`, and the distance
  from the bottom `scrollHeight - clientHeight - scrollTop` is greater than or equal to
  `clientHeight`; otherwise false.
- `syncAgentChatPrevUserButton` computes the helper result and sets `data-scrolled-up="true"` or
  `"false"` on the button alongside its existing `hidden` attribute (hidden when no qualifying
  earlier loaded user message is above the viewport).
- Remove the `data-scrolled-up` write from `renderAgentChatJumpPill`; jump-pill rendering returns to
  its previous responsibility.
- CSS reveals the button when `data-scrolled-up="true"` on all devices (no hover/media-condition
  reveal); base rule stays `opacity: 0; pointer-events: none`; `:focus-visible` still reveals for
  keyboard focus. Button surface, hover background, focus outline and narrow touch size stay
  unchanged.
- Click action, target selection, hidden-state semantics and visibility sync hooks stay unchanged.

## Testing Decisions

- **Pure logic seam**: test `agentChatScrolledUpOneViewport` at threshold (distance exactly one
  viewport true, just below false), top of long list true, no overflow false, malformed/zero
  viewport inputs false.
- **Static CSS/wiring contract seam**: assert no hover/media reveal selector hides/shows the button,
  `[data-scrolled-up="true"]` reveals it, focus-visible reveals it, `syncAgentChatPrevUserButton`
  calls the helper and sets the attribute, and `renderAgentChatJumpPill` no longer sets it.
- **Fake-DOM harness seam**: assertions that attribute is `false` at bottom, `false` when scrolled
  less than one viewport height, `true` when scrolled at least one viewport height, and `false` on
  empty/reset.
- Existing tests updated only where the attribute owner/markup contract changes.

## Required Skills

None — `AGENTS.md` requires `miso`; the lane adds `tdd` and `code-review`.

## Contracts

### Data

N/A

### Interfaces

| Interface | Contract |
|---|---|
| Scroll-depth predicate | `agentChatScrolledUpOneViewport(scrollTop, scrollHeight, clientHeight)` true iff finite, `clientHeight > 0`, and `scrollHeight - clientHeight - scrollTop >= clientHeight`. |
| Reveal | Button visually visible only when `data-scrolled-up="true"` and not `hidden`, or on `:focus-visible`. |
| Hidden attribute | Unchanged: no qualifying earlier loaded user message above viewport → hidden. |
| Click action | Unchanged: instant scroll to nearest qualifying user message above viewport. |

### Config

N/A

## Invariants

- Hover alone never reveals the button.
- Reveal threshold is one message-list viewport height of scroll distance from the bottom.
- `Jump to latest` rendering/behaviour is unchanged.
- Click, target selection, sync and touch sizing stay unchanged.
- No backend, API, storage, schema or config change.

## States and failure

Button `hidden` when no qualifying earlier user message is above; otherwise visible iff scrolled at
least one viewport height from bottom (or keyboard focus-visible). Missing/non-finite geometry
degrades to hidden, never an error.

## Boundaries

- **Browser DOM**: scroll geometry, attribute-driven CSS visibility. No new request.
- **Backend**: no change.

## Acceptance Criteria

- [x] The arrow is hidden near the bottom (within one viewport height) on desktop and touch, even
      when hovered.
- [x] The arrow is visible when scrolled at least one viewport height from the bottom and a
      qualifying earlier loaded user message exists above the viewport.
- [x] Focus-visible still reveals the button.
- [x] Jump pill, click action, target selection, hidden state and sync behaviour stay unchanged.
- [x] Pure logic, static contract and harness tests pass; repository check script passes.

## Out of Scope

- Backend, API, storage, schema, config or generated docs.
- Changing button placement, icon, size or click action.
- Changing `Jump to latest` or other controls.

## Further Notes

Follow-up to shipped specs `20261229-1602-agent-chat-prev-user-message`,
`20261229-1634-agent-chat-prev-user-hover` and `20261229-2008-agent-chat-prev-user-touch`; they stay
frozen and this change takes its own record.
