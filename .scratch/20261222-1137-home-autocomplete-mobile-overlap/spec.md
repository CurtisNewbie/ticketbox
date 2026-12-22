**Status:** done

## Problem Statement

On an iPhone, the Home autocomplete suggestions on New Ticket and Edit Ticket paint underneath
the form fields that follow the Home input. On New Ticket the suggestion text collides with the
Title label and the Title input outline shows through the suggestion box, so the dropdown reads as
a broken overlap instead of a clean list. On desktop and in the Ticketbox app the dropdown paints
above the following fields and covers them cleanly.

## Solution

Lift the Home autocomplete field into its own stacking context above the form fields that follow
it, so its suggestion dropdown paints on top of the following fields — the Title label and input
on New Ticket, and the Description label and textarea on Edit Ticket — on every browser, including
iOS WebKit browsers. The dropdown stays an overlay below the Home input, matching the desktop and
Ticketbox app appearance. Autocomplete behaviour and desktop layout stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As an iPhone user creating a Ticket, I want the Home suggestion dropdown to paint above the
   Title field, so that the Title label and input never show through the suggestions.
2. As an iPhone user editing a Ticket, I want the Home suggestion dropdown to paint above the
   Description field that follows it, so that editing a Ticket's Home has the same clean dropdown
   as creating one.
3. As an iPhone user, I want the suggestion box to keep its opaque background, border and shadow
   while covering the following fields, so that the dropdown is readable and clearly separated
   from the form beneath it.
4. As an iPhone user, I want the dropdown to remain directly below the Home input overlay style,
   so that opening suggestions does not shift the form fields that follow it.
5. As a desktop user, I want the Home autocomplete dropdown to look and behave as it does today,
   so that the mobile fix changes nothing on a wide screen.
6. As a Ticketbox app user, I want the Home autocomplete dropdown to keep covering the following
   fields cleanly, so that the desktop app is not regressed.
7. As a user, I want typing, the hint, loading, empty results, failures, keyboard selection and
   click selection to keep working as they do now, so that only the paint order changes.
8. As a maintainer, I want a frontend check that pins the Home autocomplete field above the
   following fields, so that a later style change cannot reintroduce the mobile overlap.

## Implementation Decisions

- The Home autocomplete field on New Ticket and Edit Ticket establishes a stacking context by
  positioning the field label and giving it a positive z-index above later form fields; the
  suggestion dropdown keeps its overlay positioning below the Home input.
- The fix is a presentation-only change in the embedded frontend; no HTML structure, JavaScript
  behaviour, API, storage or configuration changes are needed.
- Both Ticket form dialogs (New Ticket and Edit Ticket) receive the same treatment.
- Desktop-width layout and the Ticketbox app keep their current appearance; no separate mobile
  layout path or in-flow dropdown is added.

## Contracts

### Data

N/A — no stored data, schema or payload changes.

### Interfaces

N/A — no API, message or endpoint changes. Presentation CSS only.

### Config

N/A — no config key is added or changed.

## Invariants

- On New Ticket and Edit Ticket, the Home suggestion dropdown paints above the form fields that
  follow the Home field whenever it is visible — the Title label and input on New Ticket, and the
  Description label and textarea on Edit Ticket; no following form field or its text shows through
  the dropdown.
- The suggestion dropdown keeps its opaque surface, border and shadow.
- Opening or closing suggestions does not move the following form fields; the dropdown overlays
  them as before.
- Autocomplete loading, debounce, stale-response handling, hint, empty, failure, keyboard and
  click selection behaviour stays unchanged.
- Desktop and Ticketbox app layout stay unchanged.

## States and failure

N/A — no state transition, failure path or payload changes.

## Boundaries

Browser-only presentation and layout. No external system, no server change.

## Testing Decisions

- No logic change is proposed, so no new pure-logic tests are added.
- Extend the existing frontend test seam (Node tests that assert exported ticket logic and the
  embedded page's wiring and styles) to pin that the Home autocomplete field forms a stacking
  context above the following form fields and that the dropdown is opaque and overlays them.
  Reverting the fix must fail the test.
- Browser verification: check New Ticket and Edit Ticket at 390px viewport in Chrome and WKWebView
  that the dropdown covers the following form field cleanly and the layout does not shift; desktop
  layout stays unchanged.
- iPhone verification: the user confirms on iPhone after the build is installed that the
  dropdown covers the following form field cleanly in both Ticket forms.
- Keep the full repository check suite green.

## Required Skills

None — `AGENTS.md` covers the repo.

## Acceptance Criteria

- [x] On New Ticket and Edit Ticket, the Home suggestion dropdown paints above the form fields
      that follow the Home input at mobile and desktop widths, in Chrome and iOS WebKit.
- [x] The suggestion dropdown keeps its opaque background, border and shadow and still overlays
      the fields below the Home input without shifting the layout.
- [x] Autocomplete loading, hint, empty, failure, keyboard and click selection behave unchanged.
- [x] Desktop and Ticketbox app layout remain unchanged.
- [x] A frontend test asserts the Home autocomplete stacking fix and fails when reverted.
- [ ] Full check suite passes and the user confirms the iPhone layout.

## Out of Scope

Changing autocomplete search, debounce, selection, hint or error behaviour; changing the Home
Option API or storage; changing other dialogs or fields; switching the dropdown to an in-flow
layout; changes to the native desktop app.

## Further Notes

Chrome at a 390px mobile viewport and a macOS WKWebView at 390px both paint the dropdown above
the following field today; the reported overlap is specific to iOS WebKit browsers (Chrome and
Safari on iPhone share WebKit). The reported screenshot shows the whole suggestion layer painted
beneath the later form field (Title on New Ticket), consistent with the Home field's nested
z-index not escaping its field in iOS compositing.
