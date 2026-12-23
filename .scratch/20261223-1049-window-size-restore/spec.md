**Status:** done

## Problem Statement

The Ticketbox desktop app opens its single window at a fixed 1200×800 size on every launch. When
the user resizes the window, that size is not remembered, so the next launch resets the window and
the user has to resize it again.

## Solution

Record the desktop app window's size when the app closes or quits, and recover that size on the
next launch instead of always opening at 1200×800. The size is stored locally in the user's
Ticketbox data directory, stores only width and height (not screen position), and falls back to the
default 1200×800 when no stored size exists or the stored size is malformed or does not fit the
current screen.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox desktop user, I want the app to reopen with the window size I last used, so that
   I do not need to resize it on every launch.
2. As a Ticketbox desktop user, I want the app to start at 1200×800 when there is no saved size or
   the saved size is unusable, so that the window always opens usable.
3. As a Ticketbox desktop user, I want a saved size that is larger than my current screen to fall
   back to the default instead of opening an off-screen or oversized window.
4. As a Ticketbox desktop user, I want corrupt or partially written size data to be ignored safely,
   so that the app still starts normally.
5. As a Ticketbox desktop user, I want the size recorded when I quit or close the window, so that
   changes I made to the window size are kept for the next launch.
6. As a Ticketbox desktop user, I want the window to remain centered/placed by macOS, so that
   changing monitors or display arrangements does not put the window off-screen.
7. As a maintainer, I want the size persistence to stay local to the desktop app, so that the
   backend API, SQLite database and web UI stay untouched.
8. As a maintainer, I want the persistence logic covered by tests without opening a real window,
   so that fallback and validation behavior stay reliable.

## Implementation Decisions

- Persisted state is the single desktop app window's frame width and height only; window position,
  zoom/maximized and fullscreen state are not stored or restored.
- The stored size is the macOS window frame size that the desktop app's window sizing call applies
  and centers, in whole pixels/points. On launch the saved size is passed to the same initial
  window sizing path used today (with the default window hint), so macOS centers the window.
- Storage is one JSON file in the Ticketbox data directory under the user's home:
  `~/.ticketbox/window.json`, shaped `{"width": <int>, "height": <int>}`. The app creates the data
  directory if needed and replaces the file atomically (write temporary file in the same directory,
  then rename) with user-only write permissions.
- The size is saved only when the app exits or its window closes, never while the user is merely
  resizing. The desktop app keeps the latest observed window frame size in memory during the run and
  writes it once after the window/run loop ends, so both closing the window and quitting the app
  record the latest size.
- Restore validation: a saved size is usable only when the file is readable, valid JSON, both
  dimensions are integers of at least 200, and both are no larger than the current visible screen
  frame reported by macOS. Missing, unreadable, malformed, undersized or oversized values fall back
  to 1200×800.
- If saving fails (directory/file permission or I/O error), the failure is logged and the app exits
  normally; a failed save never blocks quitting or crashes the app.
- The implementation remains inside the desktop app; the embedded web page, backend server, SQLite
  database, config and API are not changed.
- The desktop app is macOS-only and already links AppKit; reading/observing the native window frame
  and visible screen frame uses the existing native AppKit bridge style, while all JSON, path and
  validation logic stays in pure Go functions.

## Contracts

### Data

| Store | Shape | Cardinality |
|---|---|---|
| `~/.ticketbox/window.json` | JSON object `{"width": int, "height": int}` | At most one row/file; the whole object is one value, a new valid save replaces it atomically |

No database tables, columns or API payloads change.

### Interfaces

| Operation | Input | Success | Failure behavior |
|---|---|---|---|
| Load window size | user home data path + current visible screen width/height | returns stored width/height | any read/parse/validation failure returns 1200×800 |
| Save window size | data path + observed frame width/height | atomically writes the JSON file | logs the error and continues app exit |

The desktop app does not expose any new HTTP endpoint, CLI flag or config key.

### Config

None — no application config keys change. The file location is derived from the user's home
directory and the existing Ticketbox data directory convention.

## Invariants

- Only the desktop app window's width and height are persisted; no position or window-mode state is
  written.
- The app writes the size only after the window/run loop ends, not on every resize event.
- The saved file is either the previous valid contents or a complete valid new JSON object, never a
  partial write.
- An unusable saved size always yields the default 1200×800 launch size; the app never fails to
  launch because of this file.
- The backend, embedded frontend, config and database behavior remain unchanged.

## States and failure

- On launch: no file → default 1200×800; corrupt/unreadable/out-of-range file → default 1200×800;
  valid file → saved width/height.
- During run: resizing updates only the in-memory latest size.
- On exit/window close: valid observed size → atomic save; save error → log and exit normally; no
  observed valid size → write nothing.
- No retry loop is added for save failures; the next launch falls back to the default if the file is
  absent or unusable.

## Boundaries

Local filesystem only: the desktop app is the sole writer and reader of `~/.ticketbox/window.json`;
the backend server, database and web UI never read or write it. No external service, network access,
cache or lock changes are introduced.

## Testing Decisions

- Tests verify observable behavior at public seams, not internal helper details.
- Proposed seams:
  1. Desktop-app persistence seam — pure Go unit tests in the desktop app package using temporary
     home/data directories: round-trip save then load, missing file fallback, malformed JSON
     fallback, non-positive/undersized/oversized-for-current-screen fallback, default returned on
     unreadable path, atomic replacement, and save-write-failure returning an error without panic.
     Catches validation/fallback mistakes and lost round-trips; misses real macOS window frame
     observation.
  2. Existing app build seam (`scripts/build-app-test.sh`): builds the native AppKit/cgo desktop app
     into the signed bundle, catching compile/link errors in the native window-size bridge.
  3. Isolated manual verification (not an automated test): launch the built desktop app against an
     isolated HOME and port, resize the window, quit or close it, verify `window.json` contains the
     new size and a relaunch opens with that size; remove or corrupt the file and verify 1200×800.
- Prior art: existing desktop app unit tests (supervisor/menu tests) and the app build/install shell
  assertions.

## Required Skills

None — `AGENTS.md` already requires `miso` for every ticketbox task.

## Acceptance Criteria

- [x] Resizing the desktop app window and quitting/closing the app writes the latest width and height to `~/.ticketbox/window.json` as valid JSON.
- [x] Relaunching the desktop app opens with the saved window size instead of 1200×800 when the saved size is valid and fits the current visible screen.
- [x] Missing, corrupt, unreadable, undersized or oversized saved sizes fall back to 1200×800 without failing launch.
- [x] Saved size is not written during resize events, only when the app exits or its window closes; a save failure is logged and does not block exit.
- [x] Window position and zoom/fullscreen state are not persisted.
- [x] Unit tests cover save/load round-trip and all fallback cases; the existing build/install/check seams pass with no backend, API, config or frontend changes.

## Out of Scope

- Restoring window position across launches or multiple monitors.
- Persisting zoom/maximized or fullscreen state.
- Multiple app windows, tabs, or per-URL window sizes.
- Any change to the Ticketbox backend server, SQLite database, web UI or config.

## Further Notes

- Grilling decisions confirmed by the user: window size only, save on close/quit only, fallback to
  default 1200×800 when the stored size is missing, malformed or does not fit the current screen.
- Existing shipped specs stay frozen; this change has its own record.
