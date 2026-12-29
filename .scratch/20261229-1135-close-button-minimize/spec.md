**Status:** done

## Problem Statement

Closing the Ticketbox desktop app window with the red close button quits the app and stops its
bundled backend. A Ticketbox user who clicks the close button to get the window out of the way
loses the running backend and must reopen the app to restore it. The app also has no macOS app menu
Quit item and no Window menu, so there is no visible menu path to quit it deliberately.

## Solution

The red close button minimizes the Ticketbox window to the Dock instead of quitting the app. The app
and its bundled backend keep running, and clicking the window's Dock thumbnail restores the window.

The macOS menu bar gets a Ticketbox app menu with Quit Ticketbox (Cmd+Q), which terminates the app
and stops its bundled backend as termination does today. A Window menu adds Close (Cmd+W), which
also minimizes the window, plus Minimize (Cmd+M) and Zoom. The existing Edit menu stays unchanged.

Closing the window of the local error page follows the same minimize rule. All termination paths
(Quit menu, Cmd+Q, system termination and signals) keep their current behavior: save window size,
stop the bundled backend and exit.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox desktop app user, I want the red close button to minimize the window to the Dock
   so that the window gets out of the way without quitting the app.
2. As a Ticketbox desktop app user, I want the app and its bundled backend to keep running while the
   window is minimized so that Ticketbox stays available.
3. As a Ticketbox desktop app user, I want clicking the minimized window's Dock thumbnail to restore
   the window so that I can return to where I was.
4. As a Ticketbox desktop app user, I want a Ticketbox app menu in the macOS menu bar with Quit
   Ticketbox (Cmd+Q) so that I can quit the app deliberately.
5. As a Ticketbox desktop app user, I want Quit Ticketbox to stop the bundled backend and exit so
   that quitting cleans up the backend as it does today.
6. As a Ticketbox desktop app user, I want a Window menu with Close (Cmd+W) that minimizes the
   window so that the keyboard shortcut matches the close button.
7. As a Ticketbox desktop app user, I want Window menu Minimize (Cmd+M) and Zoom items so that the
   standard window actions are available from the menu bar.
8. As a Ticketbox desktop app user, I want the Edit menu unchanged so that copy, paste and undo keep
   working as before.
9. As a Ticketbox desktop app user, I want closing the error-page window to minimize it too so that
   window close behaves the same in every app state.
10. As a Ticketbox desktop app user, I want system termination and signals to still save window
    size, stop the bundled backend and exit so that lifecycle cleanup is not lost.
11. As a Ticketbox desktop app user, I want menu items to use standard macOS selectors and key
    equivalents so that they behave like normal macOS app menus.

## Implementation Decisions

- **Window close request**: the native window delegate intercepts a close request on the main
  window, refuses the native close, and miniaturizes the window instead. The app does not terminate
  and the bundled backend is not stopped. This applies to the normal window and the local error-page
  window alike. Restoring a minimized window needs no custom reopen handler; macOS restores it from
  the Dock thumbnail natively.
- **Close policy seam**: a pure Go close-request policy owns the decision: a window close request
  invokes a supplied miniaturize callback once and returns that the native close must not proceed.
  Native AppKit wiring calls this policy from the window delegate; the policy holds no AppKit
  dependency.
- **Menu bar structure**: the main menu has three top-level menus in order: app menu titled
  `Ticketbox`, existing `Edit`, and `Window`.
- **App menu**: contains one item, `Quit Ticketbox`, selector `terminate:`, key equivalent `q` with
  the Command modifier. Quit runs the existing termination path, which saves window size, stops the
  bundled backend and exits.
- **Window menu**: contains `Close` (selector for minimizing the window, key equivalent `w`, Command
  modifier), `Minimize` (selector `performMiniaturize:`, key equivalent `m`, Command modifier), and
  `Zoom` (selector `performZoom:`, no key equivalent). Close uses the same minimize behavior as the
  red close button. Standard AppKit selectors are used for Minimize, Zoom and Quit.
- **Edit menu**: unchanged from its current standard items and shortcuts.
- **Termination**: the existing termination hook, window-size exit save and supervisor stop stay the
  only cleanup path; minimizing the window triggers none of them.

## Contracts

### Data

N/A — no persisted data is added or changed.

### Interfaces

| Menu | Item | Selector / behavior | Key | Modifiers |
|---|---|---|---|---|
| Ticketbox (app) | Quit Ticketbox | `terminate:` | `q` | Command |
| Window | Close | window close policy: minimize | `w` | Command |
| Window | Minimize | `performMiniaturize:` | `m` | Command |
| Window | Zoom | `performZoom:` | none | none |

Window close request contract: a close request miniaturizes the window and does not close or
terminate it. Failure codes: N/A — no API or failure codes change.

### Config

N/A — no config key is added.

## Invariants

- A window close request (red close button or Window menu Close / Cmd+W) never terminates the app
  and never stops the bundled backend.
- Every termination path (Quit Ticketbox, Cmd+Q, system termination, SIGTERM/SIGINT) still saves
  window size, stops the bundled backend and exits.
- The main menu bar always has the app menu, Edit menu and Window menu in that order, and the Edit
  menu keeps its existing items.
- Minimizing leaves the app and its backend running.

## States and failure

The window is either visible or minimized; a minimized window stays open in the app and is restored
from its Dock thumbnail. A close request moves a visible window to minimized and leaves a minimized
window minimized. Termination moves the app out of any window state to exit and stops the backend.
No new failure state is introduced; existing termination cleanup behavior is unchanged.

## Boundaries

- **AppKit window and menu layer**: owns the window delegate close interception and the menu bar
  construction; it calls the pure Go close policy and existing termination hook. No other system is
  involved.
- **Backend supervisor**: unchanged; it is stopped only on termination, never on window minimize.

## Testing Decisions

Good tests verify observable behavior: the close policy outcome and menu definitions as contracts,
and native AppKit wiring by building and launching the app. Tests should fail if the close button
quits the app again or menu items are dropped or changed.

Seams:

- **Desktop app menu contract** (existing pure Go menu item definitions seam, like the Edit menu
  test): app menu title and Quit item, Window menu Close/Minimize/Zoom items in order, with exact
  titles, selectors, key equivalents and modifier masks; Edit menu unchanged.
- **Window close policy seam** (pure Go close policy): a close request invokes the miniaturize
  callback exactly once and returns "do not close"; termination policy is not invoked.
- **Native app verification**: build and launch the desktop app, then verify the red close button
  and Window menu Close/Cmd+W minimize the window, the app stays in the Dock with the backend still
  running, the Dock thumbnail restores the window, and Quit Ticketbox / Cmd+Q terminates the app and
  stops the bundled backend. Error-page window close also minimizes.
- Prior art: existing desktop app menu test and window size tests.

## Required Skills

None — AGENTS.md already requires `miso`.

## Acceptance Criteria

- [x] The red close button minimizes the Ticketbox window to the Dock; the app and bundled backend
      keep running.
- [x] Clicking the minimized window's Dock thumbnail restores the window.
- [x] The main menu bar has Ticketbox, Edit and Window menus in that order; the Edit menu is
      unchanged.
- [x] The Ticketbox app menu has Quit Ticketbox (Cmd+Q), which terminates the app and stops the
      bundled backend.
- [x] The Window menu has Close (Cmd+W) minimizing the window, Minimize (Cmd+M), and Zoom.
- [x] The error-page window close button also minimizes instead of quitting.
- [x] Termination paths still save window size, stop the bundled backend and exit.
- [x] Menu contract and close policy tests pass, native behavior is verified, and
      `./scripts/check.sh` passes.

## Out of Scope

- Hiding the app with the red close button or orderOut, and a Dock-icon reopen handler.
- App menu items other than Quit (About, Hide, Hide Others, Show All, Preferences).
- Changes to the Edit menu, toolbar, full-screen behavior or multiple windows.
- Changes to the backend supervisor lifecycle or log handling.
- Non-macOS platforms.

## Further Notes

This changes the shipped desktop-app behavior ("closing the window quits the app"). The shipped
desktop-app spec stays untouched; this change has its own record.
