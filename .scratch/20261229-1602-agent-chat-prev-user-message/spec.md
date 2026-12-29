**Status:** done

## Problem Statement

Reading an earlier part of an Agent Chat conversation requires scrolling up through tool rows and
assistant responses by hand. Once at the bottom, there is no quick way to jump to the previous user
message and step back through the user's own prompts.

## Solution

Add a compact floating icon button on the right edge of the Agent Chat transcript that scrolls the
message list instantly to the nearest loaded user message above the current viewport. Repeated
clicks step to earlier user messages. The button is hidden when no user message sits above the
current viewport. It aligns with the existing `Jump to latest` pill: same overlay inside
`.agent-chat-transcript`, same pill surface, border, shadow, focus ring and mobile touch target.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want a small icon button on the right edge of the chat to jump up to the
   previous user message, so that I do not scroll past long assistant and tool output by hand.
2. As an Agent Chat user, I want repeated clicks to step to earlier user messages one at a time, so
   that I can walk back through my own prompts.
3. As an Agent Chat user, I want the button hidden when no loaded user message is above the current
   viewport, so that it does not offer a move that goes nowhere.
4. As an Agent Chat user, I want the button styled like the `Jump to latest` pill and sized for touch
   on mobile, so that the two transcript controls feel consistent.
5. As a mobile user, I want the button overlaid on the transcript without shifting message content,
   so that reading position stays stable when it appears or hides.
6. As a ticketbox maintainer, I want the scroll-target computation in pure frontend logic and the
   markup/wiring pinned by frontend tests, so that later chat changes cannot regress it.

## Implementation Decisions

- **Frontend-only change.** Embedded Agent Chat frontend only; no backend, API, storage, schema,
  config or generated doc changes.
- **Placement and style.** A real `button` element (`type="button"`, `hidden` by default) rendered
  inside `.agent-chat-transcript` beside `#agent-chat-jump`, absolutely positioned on the right edge
  and vertically centred in the transcript, overlaying the message area so content does not shift.
  It mirrors the jump pill's surface, border, border radius, shadow, hover, focus-visible outline
  and narrow-viewport touch height (44px). Icon-only with an accessible label and tooltip
  `Previous User Message`.
- **Target selection.** Consider only currently loaded rendered user message rows
  (`.agent-chat-message.user`). A user message qualifies when its top is strictly above the current
  scroll viewport top (1px tolerance). The target is the nearest qualifying user message above the
  viewport; its top relative to the message scroll content is the new `scrollTop`.
- **Scroll action.** Clicking sets the message container `scrollTop` to the target instantly (no
  smooth animation), matching the jump pill's instant scroll, then refreshes follow-bottom and
  button visibility. Follow-bottom stays false because the result is above the bottom unless the
  list cannot scroll.
- **Visibility.** Visible when a qualifying user message exists above the current viewport; hidden
  otherwise, on empty/absent list, and on chat close/reset. Recomputed on scroll, after renders, on
  resize and after a click, alongside the existing jump pill state sync.
- **Existing behaviour preserved.** `Jump to latest` pill visibility/count/jump, question-open
  scroll, older-page loading, restored scroll anchoring, follow-bottom and composer behaviour stay
  unchanged.

## Testing Decisions

- **Pure logic seam.** Extend `internal/static/static/ticket-logic.js` with a pure helper that,
  given current `scrollTop` and loaded user message tops, returns the previous user message scroll
  target or `null` when none qualifies; malformed inputs return `null`. Cover it in
  `scripts/frontend-test.js` (`node:test`).
- **Static contract seam.** Extend `scripts/frontend-test.js` to assert the button markup inside
  `.agent-chat-transcript`, accessible label/tooltip, right-edge overlay and jump-pill-matching
  style rules, mobile touch height, and wiring that computes targets, scrolls instantly and syncs
  visibility on scroll/render/click.
- **Existing tests updated where the transcript markup contract changes** (the jump pill markup
  check already pins the transcript children).
- **Fake-DOM harness.** Extend the embedded Agent Chat harness to verify the button shows when a
  user message is above the viewport, hides at the top / when none is above, and clicking steps
  upward through user messages.
- Prior art: jump pill pure logic and embedded Agent Chat harness tests in `scripts/frontend-test.js`.
- No new Go test seam; no backend changes.

## Required Skills

None — `AGENTS.md` already requires `miso` for every task in this repo; the lane adds `tdd` and
`code-review`.

## Contracts

### Data

N/A — no persisted data, table, column or payload shape changes.

### Interfaces

| Interface | Contract |
|---|---|
| Button visibility | Visible when at least one loaded user message top is strictly above the viewport top (1px tolerance); hidden otherwise, on empty/absent list and on chat close/reset. |
| Button action | Instant scroll setting message list `scrollTop` to the nearest qualifying user message top; follow-bottom and visibility recomputed afterwards. |
| Accessible name | `Previous User Message` (accessible label and tooltip). |

### Config

N/A — no configuration key is added or changed.

## Invariants

- Only currently loaded rendered user message rows are targets; older unloaded history is ignored.
- Clicking never scrolls down and never smooth-animates.
- Button visibility is a pure function of current scroll position and loaded user message tops.
- Existing jump pill, question-open scroll, anchoring, older-page load and follow-bottom behaviour
  stay unchanged.
- No backend, API, storage, schema or config contract changes.

## States and failure

The button has two states: hidden when no qualifying user message is above the viewport; visible
otherwise. Missing geometry or malformed offsets degrade to hidden, never an error. The chat
open/empty/loading/error states stay as shipped.

## Boundaries

- **Browser DOM**: message scroll geometry, transcript overlay layout and narrow-viewport touch
  sizing. No new network request.
- **Backend**: no boundary change.

## Acceptance Criteria

- [x] The button is overlaid on the right edge of the Agent Chat transcript, vertically centred,
      styled like the `Jump to latest` pill and sized 44px for touch on narrow viewports.
- [x] Clicking scrolls instantly so the nearest loaded user message above the viewport sits at the
      top of the message list; repeated clicks step to earlier user messages.
- [x] The button is hidden when no loaded user message is above the current viewport, on an empty
      chat, and after chat close/reset.
- [x] Moving the scroll position, re-rendering messages or resizing keeps button visibility in sync.
- [x] `Jump to latest`, question-open scroll, older-page load and scroll anchoring keep working.
- [x] Frontend pure logic and static/harness tests cover target selection, visibility, click
      scrolling and markup/style contracts.
- [x] The repository check script passes.

## Out of Scope

- Backend API, database, schema, config, generated documentation.
- Forward navigation to newer user messages.
- Loading older message pages from this button.
- Changing `Jump to latest` behaviour, message rendering, markdown, images, tool rows, question or
  permission cards, compaction markers.
- Smooth scrolling animation.

## Further Notes

This change touches behaviour covered by the shipped `agent-chat-jump-latest` spec; that spec stays
frozen and this change takes its own record. No glossary term or ADR is added.
