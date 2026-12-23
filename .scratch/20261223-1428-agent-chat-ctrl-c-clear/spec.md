**Status:** done

## Problem Statement

In the Agent Chat composer, pressing Ctrl+C does not clear what the user has typed or staged, so
clearing a long draft or a wrong message requires selecting and deleting the text manually and
removing attached images one by one.

## Solution

When the Agent Chat composer is focused, pressing Ctrl+C clears the composer: the text area
becomes empty (even when text is selected, preventing the copy), pending attached images are
removed along with any in-progress image uploads, and the command suggestion menu closes. Focus
stays in the composer and no message is sent. Only literal Control+C clears; Command+C and other
modifier combinations keep their existing browser behavior.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user with the composer focused, I want Ctrl+C to clear the composer text, so
   that I can quickly discard a draft without manually selecting and deleting it.
2. As an Agent Chat user with attached images in the composer, I want Ctrl+C to remove those
   images too, so that the composer returns to an empty state in one action.
3. As an Agent Chat user with an image upload in progress, I want Ctrl+C to cancel that pending
   upload and discard its staged state, so that no uploaded image reappears after clearing.
4. As an Agent Chat user with a command suggestion menu open, I want Ctrl+C to clear the composer
   and close the menu, so that the cleared composer does not keep a stale suggestion overlay.
5. As an Agent Chat user with text selected, I want Ctrl+C to clear the composer rather than copy
   the selection, so that the shortcut always performs its clear action in the composer.
6. As a macOS user, I want Command+C to remain a normal copy shortcut and not clear the composer,
   so that standard copy behavior is preserved.
7. As an Agent Chat user, I want Ctrl+C to keep focus in the composer and never send a message, so
   that clearing is safe and immediate.
8. As an Agent Chat user pressing Ctrl+C with other modifiers or during IME composition, I want no
   unintended clearing, so that editing and composition behavior stays undisturbed.
9. As an Agent Chat user with an empty composer, I want Ctrl+C to leave the composer empty, so that
   repeated presses stay harmless.
10. As an Agent Chat user, I want existing Enter send, Shift+Enter newline, image paste/drop,
    command autocomplete and send-in-flight behavior unchanged outside Ctrl+C, so that normal
    composing still works.
11. As a ticketbox maintainer, I want the key matching and clear behavior pinned by frontend logic
    and embedded-contract tests, so that later composer changes cannot regress it.
12. As a ticketbox maintainer, I want no backend, API, database or configuration changes, so that
    this remains an embedded frontend interaction change.

## Implementation Decisions

- Clear key matching lives in the shared frontend logic: a key event matches only when the key is
  `c` or `C`, the Control modifier is set, Meta, Alt and Shift modifiers are absent, and the event
  is not an IME composition event (including composition key code handling). Command+C, Shift+Ctrl+C,
  Alt+Ctrl+C, plain `c` and other keys do not match.
- The composer keydown handler evaluates the clear action before existing command-menu and
  send/newline handling. A match prevents the browser default action (so selected text is not
  copied), clears the composer, and returns without sending; when the key does not match, existing
  menu keyboard handling, Enter send, Shift+Enter newline, IME handling and modifier behavior stay
  unchanged.
- Clearing empties the composer text value regardless of selection, resets the command suggestion
  menu/overlay and ARIA expanded/active-descendant state for the now-empty value, and resets the
  Agent Chat image flow to no images. Resetting the image flow clears staged image previews, file
  input value and any pending upload queue/in-flight generation so late upload responses are
  ignored, then re-renders image controls and their disabled state.
- Focus stays in the composer after clearing. Clearing does not send a message, does not change
  the opened Agent Chat session, message history, context usage, footer, or existing error text
  beyond the normal image-control render path.
- The clear action applies only to the Agent Chat composer when it is focused and enabled; other
  textareas, inputs and global document shortcuts are untouched. No backend, API payload, database,
  schema or configuration changes are involved.

## Testing Decisions

- Good tests pin observable behavior at existing seams, not private helper internals.
- Seam 1 — shared frontend logic tests in the existing Node frontend test suite: key predicate
  matches Control+C/c without Meta/Alt/Shift and rejects Command+C, modified combinations, other
  keys, IME composition, and missing/null events.
- Seam 2 — embedded frontend VM/contract tests in the existing Node frontend test suite: drive the
  actual composer keydown wiring and verify Ctrl+C clears text and selected text with default
  prevented, clears staged images and cancels pending uploads, closes the command suggestion menu,
  keeps focus, and sends no request; verify Command+C and modified Ctrl combinations do not clear
  or prevent default; verify existing Enter/Shift+Enter/IME and autocomplete behavior remains
  intact.
- Tests start red before implementation and fail if the key matching or clear wiring is reverted.
- Prior art: existing Agent Chat composer key and command-autocomplete tests, Ctrl+J matching
  tests, and Agent Chat image-flow tests in the frontend test suite.
- Runs: the focused Node frontend test suite during implementation; `./scripts/check.sh` at the
  final gate. No browser automation is required.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Acceptance Criteria

- [x] With the Agent Chat composer focused, Control+C (key `c`/`C`, Ctrl set, Meta/Alt/Shift clear,
      not IME composition) clears the text area even when text is selected and prevents the default
      copy.
- [x] Ctrl+C clears staged images, cancels pending uploads and re-renders the empty image controls,
      and closes the command suggestion menu/ARIA state.
- [x] Ctrl+C keeps focus in the composer and never sends a message or changes the opened session,
      history, context usage or footer.
- [x] Command+C, Shift+Ctrl+C, Alt+Ctrl+C and plain `c` do not clear the composer; Ctrl+C outside
      the focused Agent Chat composer is unaffected.
- [x] Existing Enter send, Shift+Enter newline, IME composition, image paste/drop and command
      autocomplete behavior stay unchanged.
- [x] Frontend logic and embedded contract tests cover the behavior, fail before the change and pass
      after it; existing checks stay green.

## Out of Scope

- Adding Ctrl+C clearing to other inputs, textareas or dialogs.
- Changing Command+C copy behavior or adding a visible clear button or keyboard hint.
- Changing Agent Chat send, image upload, autocomplete, status, context usage or footer behavior.
- Backend, API, database, schema or configuration changes.
- Browser or visual automation beyond the agreed automated seams.

## Further Notes

Follow-up to shipped Agent Chat composer behavior (command autocomplete and image upload specs);
those shipped specs stay untouched and this change owns its own record.
