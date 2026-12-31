**Status:** done

## Problem Statement

When the user presses Escape or any other key that the page does not use, the desktop app plays the
macOS alert beep, as if an unknown key was pressed. The previous fix only consumed Escape in the
page, and pressing other unhandled keys — and Escape in uncovered contexts — still beeps. The user
wants the app to handle these key events and mute the alert.

## Solution

Add a native guard in the macOS desktop app that silences the system alert when a key event reaches
the OS unhandled, for every unhandled key. Keys the page already handles, text input, IME
composition, scrolling, and menu shortcuts keep working exactly as before. The existing page-level
Escape handling stays unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop app user, I want pressing Escape to make no macOS alert beep in every context, so
   that using the keyboard does not produce an alarm sound.
2. As a desktop app user, I want pressing other unhandled keys (letters on the page body, arrows,
   function keys, and similar) to make no alert beep, so that no keystroke produces the system sound.
3. As a desktop app user, I want typing in text fields and text areas to keep working normally, so
   that muting the alert does not affect input.
4. As a desktop app user, I want IME composition and text input methods to keep working normally,
   so that non-Latin input is unaffected.
5. As a desktop app user, I want menu shortcuts (for example copy, paste, quit, close) to keep
   working, so that muting the alert does not block commands.
6. As a desktop app user, I want page keyboard behavior (typing shortcuts, Escape closing dialogs and
   menus, scrolling with keys, tab navigation) to keep working, so that the guard only removes the
   beep and changes nothing else.
7. As a desktop app user, I want the guard to apply to the app window regardless of where keyboard
   focus is inside it, so that the beep is muted consistently.
8. As a developer, I want the guard installed when the app window is created and to be safe to
   install more than once, so that setup mistakes do not break the window.
9. As a developer, I want the guard to preserve the existing window delegate and web view wiring, so
   that close behavior, file picker, and certificate trust keep working.

## Implementation Decisions

- The guard is native macOS AppKit code in the desktop app, not a page-level blanket key handler:
  page JavaScript cannot cancel arbitrary unhandled keys without breaking typing, scrolling, or
  browser defaults.
- The guard applies to the app's window only. Its behavior is selected per window by a marker on
  that window, while the `keyDown:` and `noResponderFor:` hooks are installed once on `NSWindow`:
  marked windows swallow `keyDown:` without calling super (the window only receives a `keyDown:` that
  already fell through the web view and the responder chain) and treat `noResponderFor:` for
  `keyDown:` as a no-op, while unmarked windows keep the original behavior. Per-window class
  replacement is avoided because AppKit already puts the window in an internal KVO notifying subclass
  and replacing that class breaks KVO teardown.
- Menu key equivalents, web view input, IME composition, and page key handlers run before the
  window's responder tail and are not intercepted.
- The guard is installed together with the other desktop app hooks when the app window is created.
  Installing it again on an already guarded window is a no-op and leaves the window delegate, content
  view, and other existing hooks intact.

## Contracts

### Data

N/A — no stored data changes.

### Interfaces

No HTTP API or message changes. An internal desktop app hook installs the guard on a window. It is
not part of a public contract.

### Config

N/A — no configuration keys change.

## Invariants

- A key event that reaches the window's responder tail unhandled does not trigger the system alert
  beep.
- Key events handled by menu key equivalents, the web view, IME, or the page keep their existing
  behavior.
- The guarded window keeps its content view, its window delegate, and its other installed hooks.
- Installing the guard repeatedly leaves the window in the same guarded state.

## States and failure

Window guard states: unguarded (unmarked window) and guarded (window marked for the guard). The
transition is one-way and idempotent. No failure codes; an install on a missing window does nothing.

## Boundaries

N/A — no external systems, network boundaries, or persistence changes. The native AppKit responder
chain is the only system boundary and is in-process.

## Testing Decisions

- The user manually verifies the change in the desktop app: no alert beep for Escape and other
  unhandled keys, and typing and shortcuts still work.
- No automated probe test is added for the guard; the user will test the app directly.
- Build the desktop app and run the project build and existing test suite after the change.

## Required Skills

- `miso` — per repository instructions, before reading code or making changes.

## Acceptance Criteria

- [x] Pressing Escape in the desktop app produces no macOS alert beep.
- [x] Pressing other unhandled keys in the desktop app produces no macOS alert beep.
- [x] Existing page Escape behavior, menu shortcuts, text input, IME, and page keyboard behavior
      keep working.
- [x] The window delegate, web view content view, and existing hooks remain intact after the guard
      is installed.
- [x] Installing the guard more than once leaves the window guarded and unchanged.
- [x] `./scripts/check.sh` passes and the successful check evidence is recorded.
- [x] Manual desktop verification confirms no beep for Escape and other unhandled keys.

## Out of Scope

- Changing the page-level Escape handling unless verification shows it is needed.
- Muting other system sounds (for example errors or notifications).
- Changing menu shortcuts, key bindings, or text input behavior.
- Global system-wide key sound changes outside the ticketbox app window.

## Further Notes

This is a ticketless-spec small change under the feature lane. It changes behavior covered by the
shipped spec `20261219-1354-table-dialog-keys`, which explicitly placed non-Escape key beeps out of
scope; the shipped spec stays frozen and this record lives in its own directory.
