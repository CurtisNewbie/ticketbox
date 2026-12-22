# Spec: Load older Agent Chat messages on scroll up

**Status:** done

## Problem Statement

In Agent Chat, older messages are loaded by a "Load older messages" button above the message list.
The button and its row take vertical space in the dialog, especially on mobile, and require an
explicit tap instead of matching the natural scroll-up gesture users already use for chat history.

## Solution

Remove the "Load older messages" button and its row. When the user scrolls the Agent Chat message
list near the top and an older page exists, automatically load the next older page and keep the
user's reading position anchored to the message they were viewing.

If an older-page request fails, show the existing Agent Chat error row. Clearing the loading state
allows a later scroll near the top to try again. The existing Retry control keeps its present
behaviour.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want older messages to load automatically when I scroll up, so that I
   can read chat history without tapping a separate button.
2. As a mobile Agent Chat user, I want the "Load older messages" button and its row removed, so
   that the dialog gives more vertical space to the conversation and composer.
3. As an Agent Chat user, I want the message I was reading to stay in place when an older page
   loads, so that automatic loading does not jump the scroll position.
4. As an Agent Chat user, I want the load to trigger only when an older page exists and no load is
   already in progress, so that scrolling does not cause duplicate or unnecessary requests.
5. As an Agent Chat user, I want the newest messages to keep following the bottom as they do today,
   so that automatic history loading does not disturb live chat updates.
6. As an Agent Chat user, I want an older-page failure to show the existing error row and allow a
   later scroll to retry, so that a temporary failure does not permanently block history loading.
7. As a desktop Agent Chat user, I want the same scroll-to-load behaviour without other layout
   changes, so that desktop and mobile stay consistent.
8. As a developer, I want frontend contract tests to pin the removed button and the scroll-trigger
   guard, so that a regression fails the frontend check.

## Implementation Decisions

- The "Load older messages" button and its wrapper row are removed from the Agent Chat markup and
  any CSS used only by that row is removed.
- The Agent Chat message list listens for scrolling. When the list is near the top, an older page
  cursor is present, and no older-page load is in progress, it requests the next older page using
  the existing older-page loading path.
- "Near the top" uses a small pixel threshold (48px) so loading starts as the user approaches the
  oldest loaded message, without waiting until scrollTop reaches exactly zero.
- Older-page loading reuses the existing page merge, form merge, scroll-anchor capture and restore
  behaviour, preserving the visible message position.
- A load-in-progress guard prevents overlapping older-page requests. The guard clears when the
  request finishes, including on failure.
- On older-page failure, the existing Agent Chat error row is shown. The existing Retry control
  keeps its current latest-page reload behaviour; a later scroll near the top may retry the older
  page once loading is no longer in progress.
- Existing follow-bottom and newest-message behaviour are unchanged.
- The frontend owns this interaction rule at render time. No backend request, persisted state,
  cache, lock or cross-layer ordering is involved.

## Testing Decisions

- Good tests verify observable markup and behaviour at the existing embedded frontend test seam,
  not private implementation details.
- Seam 1: existing embedded frontend markup, CSS and scripted logic tests in the frontend test
  suite. Tests pin that the "Load older messages" button and row are absent, and that the
  scroll-to-load eligibility rule triggers only near the top with a cursor and no load in progress.
  Scripted frontend tests exercise the scroll-triggered loading path and the in-progress guard.
- Seam 2: a browser check on an isolated ticketbox instance verifies that scrolling up in a
  session with older messages loads an older page, preserves the reading position, and shows no
  "Load older messages" button at mobile and desktop widths. The browser check is used because
  rendered scrolling and layout cannot be proven from source text alone.
- Tests start red: new assertions fail against the current frontend before the change.
- Prior art: existing Agent Chat tests cover older-message visibility, scroll anchoring, follow
  bottom and message-list controls.
- Run `node --test scripts/frontend-test.js` and `./scripts/check.sh`.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Contracts

### Data

N/A — not settled: no persisted data, schema or API payload changes.

### Interfaces

N/A — not settled: the Agent Chat messages endpoint and its cursor contract stay unchanged.

### Config

N/A — not settled: no new config keys.

## Invariants

- The Agent Chat dialog has no "Load older messages" button or older-message row.
- Scrolling near the top of the message list loads older messages only when an older cursor exists
  and no older-page request is in progress.
- Loading an older page preserves the visible message position.
- Follow-bottom and newest-message rendering keep their existing behaviour.
- Older-page failures leave the loading guard cleared so a later scroll can retry.

## States and failure

- Older-page loading is an in-progress guard: idle, loading, then idle again on success or failure.
- On failure, the existing error row shows the error and the load is no longer in progress. A later
  scroll near the top retries; the existing Retry control keeps its current behaviour.

## Boundaries

N/A — not settled: no external system is read or written; the change stays inside the embedded
frontend interaction.

## Acceptance Criteria

- [x] The "Load older messages" button and its wrapper row are absent from Agent Chat.
- [x] Scrolling near the top of the Agent Chat message list loads an older page when a cursor
      exists and no load is already in progress.
- [x] The in-progress guard prevents duplicate older-page requests until the current request ends.
- [x] Loading an older page keeps the visible reading position anchored.
- [x] Follow-bottom and newest-message behaviour remain unchanged.
- [x] Older-page failure shows the existing error row and allows a later scroll to retry after the
      guard clears.
- [x] New frontend tests fail before the change and pass after it.
- [x] `node --test scripts/frontend-test.js` and `./scripts/check.sh` pass.
- [x] Browser check verifies scroll-up loading, preserved reading position and no older-message
      button at mobile and desktop widths.

## Out of Scope

- Changes to Agent Chat message paging size, backend endpoints, cursor format or data model.
- Changes to the Agent Chat error row or Retry control behaviour.
- Changes to Agent Chat composer, footer padding, dialog sizing or other dialogs.
- Changes to follow-bottom, live updates or message rendering.

## Further Notes

Follow-up to `.scratch/20261222-2005-mobile-footer-ui/spec.md` and
`.scratch/20261222-2214-agent-chat-footer-gap/spec.md`, which compacted the Agent Chat mobile
footer. Shipped specs stay untouched; the code is the truth for their covered behaviour.
