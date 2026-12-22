# Spec: Hide the One-time Link QR code by default

**Status:** done

## Problem Statement

Opening the Remote tab renders the One-time Link QR code immediately, even when the user is not
trying to scan it. The QR image takes space and work on every tab open.

## Solution

The One-time Link QR code starts hidden. A "Show QR Code" button above the QR area unfolds the QR
image; while unfolded the button reads "Hide QR Code" and collapses it again. Nothing fetches the QR
image until the user unfolds it.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the Remote tab to open without the QR code rendered, so that I can
   read the One-time Link without seeing an unneeded QR image.
2. As a Ticketbox user, I want a "Show QR Code" button above the QR area, so that I can unfold the
   QR only when I intend to scan it.
3. As a Ticketbox user, I want the button to read "Hide QR Code" while the QR is unfolded, so that I
   can collapse it again.
4. As a Ticketbox user, I want the QR image request deferred until I unfold it, so that opening the
   tab does not generate a QR I never look at.
5. As a Ticketbox user, I want the QR to stay unfolded and follow the new One-time Link when the
   link refreshes, so that I never scan a stale QR.
6. As a Ticketbox user, I want the QR to return to hidden whenever I reopen or reload the Remote
   tab, so that each visit starts without it.

## Implementation Decisions

- The QR area is hidden by default on Remote tab load and reset. The unfold state is not persisted.
- A single toggle button sits directly above the QR area. Its labels are "Show QR Code" (hidden)
  and "Hide QR Code" (unfolded), Title Case per UI label convention.
- Issuing a One-time Link no longer fetches the QR image. The QR image is fetched only while
  unfolded: when the user clicks "Show QR Code", and again after a link issue/refresh that happens
  while unfolded. The link issue/refresh itself still runs unchanged while hidden.
- While the QR image request is in flight, the toggle button is disabled to prevent overlapping
  requests. A failed QR fetch reuses the existing Remote error message area and leaves the QR
  unfolded with its previous/empty content so the user can retry via the toggle.
- Leaving the Remote tab, disabling Remote access, or resetting tab state returns the QR to hidden
  and clears the QR content.
- The QR toggle only exists where the Remote panel is shown (Remote access enabled and viewable).
- Existing Remote tab async guards (tab sequence, abort controllers, pending flags) cover the QR
  fetch; a superseded fetch never renders after the tab is left or reset.

## Contracts

### Data

`N/A — not settled` — no persisted data; QR visibility is transient UI state reset on tab load.

### Interfaces

Existing `/remote/link` and `/remote/link/qr` endpoints are unchanged. The frontend stops calling
`/remote/link/qr` while the QR is hidden.

### Config

`N/A — not settled` — no new config.

## Invariants

- While the QR is hidden, no `/remote/link/qr` request is issued.
- While the QR is unfolded, the displayed QR corresponds to the current One-time Link: every
  successful link issue after unfolding refetches the QR.
- QR visibility never persists across tab open, reload, tab leave, or Remote reset.

## States and failure

- States: hidden (default) and unfolded. Transitions: Show toggles hidden → unfolded and fetches
  the QR; Hide toggles unfolded → hidden; reset/tab leave/link-removal returns either state to
  hidden.
- A link issue failure keeps existing retry behaviour and leaves visibility unchanged. A QR fetch
  failure shows the existing Remote error and leaves visibility unfolded, with the toggle available
  to retry.
- Orchestration owner: the Remote tab frontend owns visibility state and coordinates link issue
  and QR fetch ordering; no backend lock or cache is involved.

## Boundaries

`N/A — not settled` — no external system boundary changes.

## Testing Decisions

- Good tests verify observable behavior (markup contract and frontend fetch/DOM behavior), not
  private implementation details.
- Seam 1 — static markup contract in the existing frontend test suite: assert the toggle button
  exists above the QR area with the expected id, initial label, and `aria-expanded` state, and that
  the QR container starts hidden.
- Seam 2 — embedded frontend behavior in the existing VM harness pattern (fake DOM + stubbed
  `fetch`): assert no QR fetch while hidden, a QR fetch on unfold, hide without fetch, refetch on
  link refresh only while unfolded, and hidden reset on tab reset. Prior art: existing embedded
  function VM tests in the frontend test suite.
- Run `node --test scripts/frontend-test.js` and the repo check script for static checks.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.

## Acceptance Criteria

- [x] Remote tab opens with the QR hidden and no `/remote/link/qr` request while hidden.
- [x] A "Show QR Code" button sits above the QR area; clicking it unfolds and fetches the QR, and
      the button reads "Hide QR Code".
- [x] Clicking "Hide QR Code" collapses the QR and issues no QR fetch.
- [x] Link auto-refresh/refresh while unfolded refetches the QR and stays unfolded; while hidden it
      issues no QR fetch.
- [x] Leaving/reopening/reloading the Remote tab resets the QR to hidden.
- [x] QR fetch failure shows the existing Remote error and allows retrying via the toggle.
- [x] Frontend test suite and `./scripts/check.sh` pass.

## Out of Scope

- Changing the One-time Link issue/refresh mechanics or expiry.
- Persisting QR unfolded preference across sessions.
- Changes to Remote Sessions table or other tabs.

## Further Notes

- The "Show QR Code" button placement is directly above the QR image in the Remote panel.
