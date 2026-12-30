**Status:** done

## Problem Statement

From the Homes tab, a Home Option row offers a single primary row action labelled `New Chat`, and a Home Option may be saved without an absolute path. The user wants the row to start a new Ticket for that Home directly, wants the label shortened to `Chat`, and wants every Home Option to carry a usable absolute path from now on, accepting a `~/...` shorthand while rejecting unsafe path segments.

## Solution

Each Homes table row shows `Chat` (unchanged behaviour, only when the Home Option has an absolute path) followed by `Ticket` (shown for every Home Option). `Ticket` switches to the Tickets tab, keeps the current ticket filters, and opens a fresh New Ticket dialog with Home prefilled to the Home Option name and focus on Title.

Saving a Home Option (create or update) requires an absolute path. A path starting with `~/` is expanded against the server user's home directory. Paths must not contain a `..` segment or a segment starting with `-`. The expanded, cleaned path is stored. No filesystem existence check is added. Existing Home Options without a path stay listed, keep working for `Ticket` and become editable only after a valid path is supplied.

## Repos

- ticketbox — base `main` (base named in the worker prompt; branch recorded: `main`)

## User Stories

1. As a user on the Homes tab, I want the row action labelled `Chat`, so that the label is short and clear.
2. As a user on the Homes tab, I want a `Ticket` button beside `Chat` on every Home Option row, so that I can start a Ticket for that Home without leaving the Homes tab by hand.
3. As a user clicking `Ticket`, I want to land on the Tickets tab with a fresh New Ticket dialog open, so that I can type the ticket content immediately.
4. As a user clicking `Ticket`, I want the dialog's Home field prefilled with the Home Option name and focus on Title, so that I do not retype the Home or tab past it.
5. As a user with a New Ticket draft or unsaved edit in progress, I want `Ticket` to behave like the New Ticket button and start a fresh dialog, so that the outcome is predictable.
6. As a user with ticket filters or a search active, I want `Ticket` to keep them, so that my list state is not disturbed.
7. As a user on a Home Option with an absolute path, I want `Chat` to keep working exactly as before.
8. As a user on a Home Option without an absolute path, I want `Chat` hidden and `Ticket` shown, so that I never see an action that cannot start an Agent Chat.
9. As a user editing a Home Option, I want both buttons disabled while the edit is pending, so that I cannot fire a row action against a half-saved Home Option.
10. As a user adding a Home Option, I want Absolute Path required, so that new Home Options are always usable for Chat, Worker and Spawn.
11. As a user editing a Home Option, I want Absolute Path required on save, so that an existing pathless Home Option gains a path before it can be changed.
12. As a user entering `~/repo`, I want the path accepted and stored expanded to my home directory, so that I can use the same shorthand I use in a shell.
13. As a user entering an empty, relative, `..`-segment or leading-hyphen segment path, I want the save rejected with a clear validation error, so that invalid paths never reach storage.
14. As a user with hyphenated directory names such as `ticketbox-worker-7J83R7QZ`, I want the path accepted, so that legitimate absolute paths are not blocked.
15. As a user listing Home Options after creating or updating with `~/...`, I want to see the expanded absolute path, so that what is stored and used is unambiguous.
16. As a user with existing pathless Home Options, I want them still listed and their Ticket action working, so that this change does not break existing data.

## Implementation Decisions

- Homes row actions: existing `New Chat` button text becomes `Chat`. A new `Ticket` button sits after it, before the Home Option Actions trigger. Both use the existing compact Home Option row-button sizing and are disabled while Home Option editing is pending.
- `Chat` remains visible only when the Home Option absolute path, trimmed, is non-empty. `Ticket` is visible for every Home Option regardless of path.
- `Ticket` click: close any open Home Option menu, switch to the Tickets tab without changing filters/search/status selection, then open a fresh New Ticket dialog (same fresh reset as the New Ticket button, including discarding an unsaved new-ticket edit), set Home to the Home Option name, and focus Title.
- Home Option absolute path validation, shared by create and update:
  - Trim surrounding whitespace.
  - Empty is invalid.
  - A leading `~` is accepted only as `~` alone or `~/...`; expand it against the server user's home directory.
  - After expansion, the path must be absolute.
  - Reject any raw path segment equal to `..` before cleaning.
  - Reject any path segment starting with `-` (hyphens inside a segment remain allowed).
  - Clean the resulting absolute path and store it.
  - No filesystem existence or directory check is added; existing Worker/Spawn checks stay as they are.
- Validation failures on Home Option create and update return the existing validation failure code (`VALIDATION_FAILED`) and change nothing.
- The Home Option form marks the Absolute Path field required, updates its placeholder/hint to show the required path and `~/...` support, and displays the server validation error in the existing form error area.
- No database schema change: `home_option.absolute_path` keeps its current shape, and existing rows are not migrated or rejected on read.

## Contracts

### Data

`home_option` table, existing columns unchanged:

| Column | Type | Nullability / default | Notes |
|---|---|---|---|
| `record_id` | text primary key | not null | one row per Home Option |
| `name` | text | not null | trimmed, active names unique case-folded in code |
| `name_folded` | text | not null, default `''` | case-folded name used for uniqueness and search |
| `absolute_path` | text | not null, default `''` | stores trimmed, tilde-expanded, cleaned absolute path; existing rows may be empty |
| `extra_prompt` | text | not null, default `''` | unchanged |
| `max_workers` | integer | not null, default `1` | unchanged |
| `deleted` | boolean | not null, default false | soft delete unchanged |

- Cardinality: one row per `record_id`; at most one active row per folded name; multiple active rows may share an absolute path (no uniqueness enforcement exists for path).
- No migration runs for this change.

### Interfaces

`POST /home-option/create` and `POST /home-option/update` request fields unchanged:

| Field | Type | Rule |
|---|---|---|
| `name` | string | required, trimmed, <= 512, active uniqueness unchanged |
| `absolutePath` | string | required on both create and update; trimmed; `~/...` expanded; must be absolute after expansion; no `..` segment; no segment starting with `-`; cleaned before storage |
| `extraPrompt` | string | optional, trimmed, unchanged |
| `maxWorkers` | integer or null | optional, 1–10, unchanged |
| `id` | string | required on update, unchanged |

Failure codes: `VALIDATION_FAILED` for invalid `name`, `absolutePath`, or `maxWorkers`; existing `HOME_OPTION_NOT_FOUND` unchanged. Success returns the existing Home Option entry carrying the stored expanded `absolutePath`.

`GET /home-option/list` response unchanged; entries carry the stored expanded `absolutePath`.

### Config

N/A — no new configuration.

## Invariants

- `Chat` is never shown for a Home Option whose stored absolute path is empty or whitespace.
- `Ticket` is shown for every Home Option row.
- A Home Option create or update never persists an empty, relative, `..`-containing or leading-hyphen-segment absolute path.
- A stored Home Option absolute path is always absolute, cleaned, with `~` expanded.
- Existing pathless Home Options remain listable and usable for `Ticket`; they fail validation only when saved.
- `Ticket` never changes ticket list filters, search, or status selection.
- Hyphens inside a path segment (for example `ticketbox-worker-7J83R7QZ`) remain valid.

## States and failure

- Home Option path validation runs in the Home Option domain layer before the existing write lock, conflict check and persistence; a validation failure writes nothing and returns `VALIDATION_FAILED`.
- Existing write orchestration is preserved: validate inputs, acquire the Home Option write lock, load the row on update, check active name conflict, write, update the in-memory row, release lock. No cache is added or invalidated.
- Home Option edit pending keeps the row `Chat` and `Ticket` buttons disabled through render and sync paths.
- No degradation or retry behaviour changes; no filesystem check is performed.

## Testing Decisions

- Tests assert external behaviour at existing seams:
  - Go domain seam: Home Option create and update with valid absolute paths, `~/...` expansion to the server home directory, trimming and cleaning, and rejection of empty, relative, `..` segment, leading `-` segment, and bare `~user` forms; valid hyphenated segments remain accepted; rejected calls persist nothing.
  - Go HTTP seam: `/home-option/create` and `/home-option/update` return `VALIDATION_FAILED` for invalid paths and return the expanded stored path on success; existing endpoints unchanged otherwise.
  - Frontend logic seam (`ticket-logic.js` exported helpers): Chat visibility/disabled state, Ticket visibility/disabled state for pathless and pathed entries and pending state.
  - Embedded frontend behaviour seam (`index.htm` sandboxed function tests in `scripts/frontend-test.js`): Homes actions cell renders `Chat` then `Ticket` with correct classes/disabled state; `Ticket` switches to Tickets tab, preserves filters, opens a fresh New Ticket dialog with Home prefilled and Title focused; Home Option form requires the Absolute Path field.
- Prior art: existing Home Option domain tests, web handler tests, frontend logic tests and embedded Homes tab tests.
- Browser verification against an isolated backend per the repo's frontend verification guide: desktop and narrow viewports, Homes buttons, Ticket prefill and dialog focus, required path validation and `~/...` save.

## Required Skills

- `miso` — Go handlers, domain validation, error codes and tests.
- `tdd` — red/green cycles at the confirmed seams.
- `code-review` — two-axis review before handover.
- `dev-flow` — ticketless spec path, commit, review and handover.

## Acceptance Criteria

- [x] Homes row shows `Chat` only for Home Options with a non-empty absolute path, and `Ticket` for every Home Option, in that order before the actions trigger.
- [x] Both row buttons are compact and disabled while Home Option edits are pending.
- [x] `Ticket` switches to Tickets tab, keeps filters/search/status, opens a fresh New Ticket dialog with Home set to the Home Option name and Title focused.
- [x] Home Option create and update require a valid absolute path; `~/...` expands to the server home directory and the stored value is expanded and cleaned.
- [x] Paths with `..` segments, leading-hyphen segments, empty, relative, or unsupported tilde forms are rejected with `VALIDATION_FAILED` and nothing is written.
- [x] Hyphenated directory names remain valid.
- [x] Existing pathless Home Options stay listed, show `Ticket` only, and cannot be saved until a valid path is supplied.
- [x] Home Option form marks Absolute Path required and displays server validation errors.
- [x] Automated Go and frontend tests pass, and the browser check passes on desktop and narrow viewports.

## Out of Scope

- Filesystem existence or Git repository checks for Home Option paths.
- Validating or constraining the New Ticket dialog Home field beyond its current behavior.
- Rejecting or migrating existing stored paths that were saved under the previous rules.
- Changing the Home Option Actions menu items (Copy, Edit, Delete), Worker behavior, Spawn, or Agent Chat draft behavior.

## Further Notes

- The new record lives in its own `.scratch` directory; the shipped Home New Chat specs stay frozen.
