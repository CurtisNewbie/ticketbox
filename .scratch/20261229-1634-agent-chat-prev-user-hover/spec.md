**Status:** done

## Problem Statement

The Agent Chat previous-user-message button is visible whenever an earlier loaded user message sits
above the viewport. At the bottom of a normal conversation that is almost always true, so the button
stays overlaid on the right edge of the transcript and blocks the user's chat messages.

## Solution

Keep the button's applicability rule (an earlier loaded user message above the viewport) but reveal
it visually only while the pointer hovers the Agent Chat transcript, the pointer is over the button,
or the button has keyboard focus. Otherwise the button is invisible and does not intercept pointer
events, so it never blocks chat messages.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want the previous-user-message button hidden while I am not hovering the
   chat, so that it never blocks or overlaps my messages.
2. As an Agent Chat user, I want the button to appear when I hover the transcript or button, so that
   I can still click it to jump to the previous user message.
3. As a keyboard user, I want the button to appear when it receives keyboard focus, so that it
   stays discoverable and operable without a pointer.
4. As a user, I want all click, target-selection, visibility-sync and `Jump to latest` behaviour
   unchanged.

## Implementation Decisions

- Frontend-only CSS/markup/test change; no backend, API, storage, schema or config change.
- `syncAgentChatPrevUserButton` keeps setting the `hidden` attribute from whether a qualifying
  loaded user message exists above the viewport.
- CSS hides the applicable button by default with `opacity: 0` and `pointer-events: none`; the
  transcript hover (`.agent-chat-transcript:hover .agent-chat-prev-user`), button hover and
  button `:focus-visible` reveal it with `opacity: 1` and `pointer-events: auto`.
- Button placement, styling, touch sizing, scroll behaviour and visibility sync stay unchanged.
- Narrow viewport touch sizing stays as shipped; tapping the transcript emulates hover on touch
  browsers and reveals the button.

## Testing Decisions

- **Static CSS contract seam** in `scripts/frontend-test.js`: assert the button base rule hides it
  (`opacity: 0`, `pointer-events: none`) and the transcript/button hover and focus-visible rules
  reveal it (`opacity: 1`, `pointer-events: auto`).
- Existing pure logic, markup, wiring and fake-DOM harness tests keep covering target selection,
  hidden state, click stepping and synchronization.
- No new Go seam.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane adds `tdd` and `code-review`.

## Contracts

### Data

N/A

### Interfaces

| Interface | Contract |
|---|---|
| Hidden state | `hidden` set when no loaded user message sits above the viewport (unchanged). |
| Visual reveal | Invisible and pointer-transparent unless transcript is hovered, button is hovered, or button has focus-visible. |
| Click action | Unchanged: instant scroll to nearest qualifying user message above viewport. |

### Config

N/A

## Invariants

- The button never intercepts pointer events while not hovered/focused.
- Click, target selection, visibility sync, `Jump to latest` and scroll anchoring stay unchanged.
- No backend, API, storage, schema or config changes.

## States and failure

Three visual states: `hidden` when no target exists; applicable but invisible/pointer-transparent
when not hovered/focused; revealed on transcript/button hover or keyboard focus. Missing geometry
still degrades to hidden.

## Boundaries

- **Browser DOM**: transcript hover/focus styling and message scroll geometry. No new request.
- **Backend**: no change.

## Acceptance Criteria

- [x] The button is invisible and does not intercept pointer events unless the transcript or button
      is hovered or the button has keyboard focus.
- [x] Hovering the transcript/button or focusing the button reveals it in its existing right-edge
      position and style.
- [x] Target selection, instant scroll, hidden state and sync behaviour stay unchanged.
- [x] Static CSS contract tests and the existing frontend tests pass.
- [x] The repository check script passes.

## Out of Scope

- Backend, API, storage, schema, config or generated docs.
- Changing button placement, icon, size, click action or `Jump to latest`.
- Adding hover-only state to any other control.

## Further Notes

Follow-up to the shipped `20261229-1602-agent-chat-prev-user-message` spec; that spec stays frozen
and this change takes its own record.
