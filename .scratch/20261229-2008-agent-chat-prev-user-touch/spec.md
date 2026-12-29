**Status:** done

## Problem Statement

On touch devices (Chrome on phone/tablet), tap emulates `:hover` and leaves it stuck on the
`agent-chat-transcript`, so the previous-user-message button stays visible over chat messages all the
time even though the hover-only rule hides it on desktop.

## Solution

Keep the hover/focus reveal on hover-capable devices only, and on touch devices show the button only
while the message list is scrolled away from the bottom (the same condition that shows
`Jump to latest`). At the bottom the button stays hidden. Keyboard focus-visible still reveals it on
every device, and the existing `hidden` state for no earlier user message above stays unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a touch-device Agent Chat user, I want the previous-user-message button hidden at the bottom of
   the chat, so that it does not cover messages.
2. As a touch-device Agent Chat user scrolled away from the bottom, I want the button visible while
   reading earlier messages (matching `Jump to latest`), so that I can jump to a previous user
   message in one tap.
3. As a desktop user, I want hover/focus-only reveal to stay as shipped, so that the button stays
   hidden unless hovered or focused.
4. As a keyboard user, I want focus-visible to reveal the button on any device.

## Implementation Decisions

- Frontend-only CSS/JS/test change; no backend, API, storage, schema or config change.
- Base `.agent-chat-prev-user` stays `opacity: 0; pointer-events: none`.
- Hover reveal (`.agent-chat-transcript:hover .agent-chat-prev-user`) moves inside
  `@media (hover: hover) and (pointer: fine)`.
- `:focus-visible` reveal applies on all devices.
- `renderAgentChatJumpPill` sets `data-scrolled-up="true"` or `"false"` on the prev-user button from
  the jump pill's `visible` state (scrolled away from bottom), before any pill lookup guard.
- Under `@media (hover: none)`, `.agent-chat-prev-user[data-scrolled-up="true"]` reveals the
  button (`opacity: 1; pointer-events: auto`). The `hidden` attribute from
  `syncAgentChatPrevUserButton` still hides it when no qualifying user message is above.
- Touch sizing, position, click action and sync hooks stay unchanged.

## Testing Decisions

- **Static CSS contract seam** in `scripts/frontend-test.js`: assert hover reveal is under
  `@media (hover: hover) and (pointer: fine)`, focus-visible reveal is universal, and `@media (hover: none)` reveals the
  scrolled-up class.
- **Static wiring / harness seam**: assert `renderAgentChatJumpPill` sets `data-scrolled-up` from
  `view.visible`; check the attribute is `true` when scrolled up and `false` at bottom.
- Existing pure logic and harness tests stay unchanged.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane adds `tdd` and `code-review`.

## Contracts

### Data

N/A

### Interfaces

| Interface | Contract |
|---|---|
| Hover-capable device | Hidden unless transcript hovered or button focus-visible (as shipped). |
| Touch device (`hover: none`) | Hidden at bottom; visible while scrolled away from bottom and a qualifying earlier user message exists; focus-visible also reveals. |
| Hidden attribute | Unchanged: no qualifying earlier loaded user message above viewport → hidden. |

### Config

N/A

## Invariants

- No CSS selector reveals hover on touch devices.
- `Jump to latest` visibility state drives the touch reveal attribute.
- Click, target selection, sync and hidden-state behaviour stay unchanged.
- No backend, API, storage, schema or config change.

## States and failure

Same applicable/hidden geometry states; visual reveal depends on media capability: hover-capable uses
transcript hover/focus; hover-none uses scrolled-away class/focus. Missing geometry/classList degrades
safely without error.

## Boundaries

- **Browser DOM**: CSS media queries, button class toggle, scroll geometry. No new request.
- **Backend**: no change.

## Acceptance Criteria

- [x] Hover reveal applies only under `@media (hover: hover) and (pointer: fine)`; focus-visible reveal applies everywhere.
- [x] On `hover: none` devices the button is hidden at bottom and revealed while scrolled away from
      the bottom when a qualifying earlier user message exists.
- [x] Desktop hover-only behaviour and click/scroll/sync behaviour stay unchanged.
- [x] Static CSS/wiring tests and the frontend suite pass.
- [x] The repository check script passes.

## Out of Scope

- Backend, API, storage, schema, config or generated docs.
- Changing button placement, icon, size, click action or `Jump to latest`.
- Touch tap-toggle reveal.

## Further Notes

Follow-up to the shipped `20261229-1634-agent-chat-prev-user-hover` and
`20261229-1602-agent-chat-prev-user-message` specs; both stay frozen and this change takes its own
record.
