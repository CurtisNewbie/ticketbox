**Status:** done

## Problem Statement

In the macOS desktop app, clicking an Add Images button does nothing; no file chooser opens. The
same control works in mobile Chrome. Every image file input in the desktop app is affected.

## Solution

The desktop app installs and retains its own native file-picker delegate on its embedded web view
when the window is created, so clicking a file input opens the macOS open panel and selected files
reach the web page. All file inputs in the desktop app work; mobile browsers and the web UI are
unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a macOS desktop user, I want the Agent Chat Add Images button to open the macOS file chooser,
   so that I can attach images from disk.
2. As a macOS desktop user, I want ticket description and comment Add Images buttons to open the
   file chooser, so that image attachment works throughout the desktop app.
3. As a macOS desktop user, I want the open panel to allow selecting multiple files when the input
   allows it, so that I can attach several images at once.
4. As a macOS desktop user, I want cancelling the open panel to return nothing and close cleanly, so
   that staging and existing images stay unchanged.
5. As a macOS desktop user, I want selected images to be passed back to the page, so that the
   existing upload and thumbnail flow runs.
6. As a mobile Chrome user, I want the existing file picker behavior unchanged, so that the desktop
   fix does not regress mobile.
7. As a maintainer, I want a regression test proving the desktop web view keeps a file-picker
   delegate that implements the open-panel callback, so that the weak-delegate regression cannot
   return silently.

## Implementation Decisions

- The desktop app keeps a retained native file-picker delegate for the process lifetime and sets it
  as the embedded web view's UI delegate after the web view is created, before navigation.
- The delegate implements the WebKit open-panel callback: it shows an NSOpenPanel that chooses
  files, honors the input's multiple-selection and directory-selection flags, and calls the
  completion handler with the selected URLs on OK or nil on cancel.
- The shared web view setup is a single function used by the desktop app startup and by the
  regression test probe.
- The JS and HTTP layers stay unchanged; the existing hidden file input click flow keeps working.
- No dependency is forked or replaced; the workaround stays in the desktop app's own native code.

## Testing Decisions

- A child-process Go test in the desktop app package runs on the main thread, creates the app's real
  web view, runs the shared file-picker setup, and asserts the web view's UI delegate is non-nil
  after the autorelease pool drains and responds to the open-panel callback selector. Reverting the
  setup or letting the delegate deallocate fails the test.
- Pre-fix observation: a standalone main-thread probe against the unmodified web view reported
  `uidel_nil=1`, matching the diagnosed weak-delegate cause.
- Prior art is the existing pure Go desktop app tests; the child-process test is needed because
  AppKit/WebKit requires the main thread.
- The full suite stays green, including `cmd/ticketbox-app` tests and app build checks.

## Contracts

### Data

N/A — no stored data changes.

### Interfaces

N/A — no HTTP or message contract changes. The desktop app uses the existing WebKit UI delegate
open-panel callback.

### Config

N/A — no configuration key changes.

## Invariants

- The embedded desktop web view always has a non-nil UI delegate once startup setup has run.
- The delegate remains retained for the process lifetime.
- Mobile and browser behavior is unchanged.

## States and failure

Open panel returns selected URLs on OK and nil on cancel; cancel leaves image state unchanged. No
other state machine or failure path changes.

## Boundaries

macOS WebKit/AppKit owns the file chooser UI inside the desktop app; the ticketbox backend and web
page are unchanged. The web view runs on the main thread at startup; the delegate is installed on
that main-thread path before navigation.

## Required Skills

None — `AGENTS.md` requires `miso` for this repo.

## Acceptance Criteria

- [x] In the macOS desktop app, clicking an Add Images button opens the macOS open panel.
- [x] Choosing one or more images passes the selected files to the page and the existing upload flow runs.
- [x] Cancelling the panel closes it and leaves image state unchanged.
- [x] Multiple-selection follows the input's multiple flag.
- [x] The desktop web view retains its file-picker delegate after the autorelease pool drains.
- [x] The regression test fails if the file-picker setup is removed or the delegate is not retained.
- [x] Full suite stays green.

## Out of Scope

- Changes to the Agent Chat or ticket image upload flow.
- Changes to mobile or browser file picking.
- Forking or replacing the webview dependency.
- Any server, API or data change.

## Further Notes

Diagnosed cause: the third-party webview library assigns an autoreleased UI delegate object and the
WebKit web view holds that property weakly, so the delegate is gone by the time a file input asks to
open the panel.
