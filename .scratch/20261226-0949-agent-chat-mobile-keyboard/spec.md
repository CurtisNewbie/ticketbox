**Status:** done

## Problem Statement

On a mobile device, sending a message from the Agent Chat composer with Return leaves the
composer focused, so the software keyboard stays open over the chat after the message is sent. The
user has to dismiss the keyboard by hand to see the conversation.

## Solution

On a touch or mobile device, sending a message through the Agent Chat composer closes the software
keyboard by removing focus from the composer after the send succeeds. The chat history becomes
visible without a manual keyboard dismissal.

On a desktop device nothing changes: Return still sends and the composer keeps focus for the next
message. When a send does not go through (validation failure, ignored input, failed request), the
composer keeps focus on every device so the user can correct and retry.

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile Agent Chat user, I want pressing Return to send my message and close the keyboard,
   so that I can see the sent message and the replies without dismissing the keyboard myself.
2. As a mobile Agent Chat user, I want the keyboard to close only after the send succeeds, so that
   a rejected or failed message leaves the composer focused for a retry.
3. As a mobile Agent Chat user, I want the same keyboard dismissal after the other composer sends
   (reply suggestion buttons and the first message that starts a new chat), so that every send
   path closes the keyboard.
4. As a mobile Agent Chat user, I want a failed reply suggestion send or a failed first message to
   keep the composer focused, so that I can see and fix the error.
5. As a desktop Agent Chat user, I want Return and the other sends to keep focus in the composer,
   so that I can keep typing the next message.
6. As a desktop Agent Chat user, I want Shift+Enter, Ctrl/CMD/Alt+Enter and IME composition key
   behavior unchanged, so that only touch-device sends dismiss the keyboard.
7. As a mobile Agent Chat user, I want dismissal to only blur the composer, never to move focus to
   another control, so that no other input opens or receives accidental keystrokes.
8. As a mobile Agent Chat user, I want nothing else in the chat to change — bubble rendering,
   pending/queued messages, images, commands, question forms, scroll behavior, `/exit` — so that
   this change only dismisses the keyboard.
9. As a mobile Home New Chat user, I want the first message to start the chat and dismiss the
   keyboard, so that the new session opens with the chat history visible.
10. As a ticketbox maintainer, I want the device-decision rule and the composer wiring covered by
    frontend tests, so that a later composer change cannot regress keyboard dismissal.

## Implementation Decisions

- **Touch device detection**: keyboard dismissal applies only when the device reports a touch/mobile
  input: a coarse pointer media query matches, or touch support is reported (`navigator.maxTouchPoints`
  > 0). When neither is available or true, the device is treated as desktop and focus stays in the
  composer. Viewport width and the mobile layout breakpoint do not decide it; a narrow desktop window
  keeps focus, a wide touch device dismisses.
- **Decision helper**: the device/dismiss decision lives in a pure exported frontend logic helper
  that takes the device facts (coarse-pointer match and max touch points) and returns whether the
  keyboard should be dismissed. The embedded page reads the browser facts and calls the helper; the
  helper itself touches no DOM.
- **Dismissal timing**: after a send succeeds, the composer textarea is blurred when the helper says
  to dismiss and the textarea is still the active element. Blurring is the only action: focus is not
  moved to any other control.
- **Send paths covered**: Enter-to-send in the composer, suggestion-button sends, and the
  first-message send that starts a Home New Chat draft. All three dismiss after success on a touch
  device.
- **Failure and no-send paths**: validation errors, pending image uploads, the input-disabled gate,
  a failed message request, a failed draft start and an ignored `/exit` keep the composer focused on
  every device. `/exit` that closes the tmux window closes the dialog as shipped; it does not blur.
  A multi-step suggestion dismisses only after all its steps succeed; a failure at any step keeps
  focus.
- **Unchanged behavior**: Enter/Shift+Enter/Ctrl/CMD/Alt/IME key mapping, command autocomplete,
  suggestion chip behavior, staged image handling, pending/queued messages, question forms, scroll
  and `/exit` behavior stay as shipped. Opening a Home New Chat draft still focuses the composer as
  shipped; opening an existing chat keeps its existing focus behavior.
- **No backend/API/storage change**: this is a local frontend interaction only; no endpoint,
  payload, table, config key or generated documentation changes.

## Testing Decisions

A good test checks observable behavior at an agreed seam and fails when the behavior reverts.

- **Pure frontend logic seam**: add unit tests for the device/dismiss helper in the existing node
  frontend logic suite — coarse pointer or touch points dismiss; no match or missing facts do not;
  the helper returns a pure decision and calls no DOM.
- **Embedded page fake-DOM seam**: extend the existing inline-script fake-DOM Agent Chat harness —
  with touch device facts, a successful Enter send blurs the composer; with desktop facts it keeps
  focus; a validation failure and a server send failure keep focus on both; a successful suggestion
  send and successful draft first-message send blur on touch; a failed suggestion or draft keeps
  focus; blur never focuses another control; existing Agent Chat send, key, command, image and exit
  tests stay green.
- **Static checks**: the embedded JavaScript syntax check in the repo check script covers the page
  and logic files.
- **Prior art**: existing Agent Chat composer logic tests and embedded fake-DOM harness tests in the
  frontend test suite.
- **Browser check**: the DOM harness covers focus/blur wiring. A real mobile browser check is
  offered only if the user asks, following frontend verification.

These seams were agreed before implementation.

## Contracts

### Data

N/A — no table, column, JSON payload or persisted state changes. The device facts read are browser
runtime values, not stored data.

### Interfaces

| Interface | Contract |
|---|---|
| Agent Chat composer send (touch device) | On a successful Enter send, suggestion send or Home New Chat first-message send, the composer textarea is blurred if focused; on failure or no-send the composer is not blurred. |
| Agent Chat composer send (desktop) | Unchanged: successful sends keep the composer focused. |
| Keyboard/command handling | Return send, Shift+Enter newline, Ctrl/CMD/Alt/Return ignore, IME composition ignore, command autocomplete selection, `/exit` and Ctrl+C stay unchanged. |
| Device detection | Coarse pointer match or touch points > 0 selects touch device; otherwise desktop. No viewport or layout-breakpoint check. |

### Config

N/A — no configuration key is added or changed.

## Invariants

- Keyboard dismissal happens only on touch/mobile devices; desktop behavior is unchanged.
- Composer blur happens only after a send succeeds; any failed or ignored send keeps focus.
- Dismissal only blurs the composer and never moves focus to another control.
- All composer send paths (Enter, suggestions, first-message draft) follow the same rule.
- Opening a chat or draft keeps its existing composer focus.
- No backend, API, storage, schema or configuration contract changes.

## States and failure

The composer uses its existing enabled, sending, error and focus states. A send transitions through
the existing gate and validation; only the successful completion of a send transitions the
composer from focused to blurred on a touch device. A failed request keeps the text, shows the
existing error and leaves the composer focused. A send that starts a new chat from a draft
dismisses the keyboard when the new chat opens and the message is delivered without error; a
failed draft start or a delivery error keeps the composer focused with the existing error. No retry or state machine changes are added; stale send
responses after switching or closing the chat stay ignored as shipped.

## Boundaries

- **Browser / device**: the only external boundary is the browser's pointer and touch capability
  facts and the composer element's focus/blur API. Missing capability APIs degrade to desktop (no
  dismissal), never to an error.
- **Backend**: no boundary change. Existing message, suggestion and draft-start endpoints keep their
  payloads, responses and failure codes; the frontend makes no new request to dismiss the keyboard.
- **Orchestration and ordering**: the embedded page owns the interaction order (existing gate and
  validation → send request → on success clear composer and state, then blur if touch device and
  composer still focused). No lock, cache or server-side ordering is involved.

## Required Skills

None beyond the repo's `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] On a touch/mobile device, a successful Enter send in the Agent Chat composer blurs the
      composer so the software keyboard closes.
- [x] On a touch/mobile device, a successful suggestion-button send and a successful Home New Chat
      first-message send also blur the composer.
- [x] On a desktop device, successful sends keep focus in the composer and existing key handling is
      unchanged.
- [x] Validation failures, ignored input, failed requests, failed draft starts and `/exit` keep the
      composer focused on every device.
- [x] Dismissal only blurs the composer; no other control receives focus.
- [x] Frontend logic and embedded fake-DOM tests cover the device decision and all send paths, and
      existing Agent Chat tests and static checks pass.
- [x] No backend, API, schema, config or generated documentation change is needed.

## Out of Scope

- Closing the keyboard on desktop or from any dialog other than Agent Chat.
- Changing the mobile layout breakpoint, composer size, input attributes or virtual-keyboard
  viewport handling.
- Changing Enter/Shift+Enter, autocomplete, image, queued-message, question-form, scroll or `/exit`
  behavior.
- Backend endpoint, payload, database schema, config or API documentation changes.
- Automated real-device/browser keyboard tests.

## Further Notes

Ticket 201MAR00BK0RBFAZF8X5EKWMDSW. This is a change to shipped Agent Chat behavior and gets its
own record directory; shipped Agent Chat specs stay untouched. No glossary term or ADR is added.
