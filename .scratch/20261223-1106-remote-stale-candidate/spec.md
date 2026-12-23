**Status:** done

## Problem Statement

When the computer's LAN IP address changes (for example after switching Wi-Fi), the local Remote tab
keeps its previously selected origin candidate. The next automatic One-time Link refresh sends the
stale origin to the server, which rejects it with `VALIDATION_FAILED` (`baseUrl must be one of the
candidate origins`). The Remote tab then shows that error and keeps retrying with the same stale
selection instead of moving to a current candidate, even though valid candidates exist.

## Solution

When issuing a One-time Link fails because the selected origin is no longer a valid candidate, the
Remote tab refreshes the Remote status, replaces its candidate list and selection with the current
ones, and automatically retries issuing the link once. When a current candidate is still available,
the link, QR and shown URL switch to it with no error shown. When no candidate exists or the status
refresh fails, the existing error is shown and normal retry behavior continues.

## Repos

- ticketbox — base `main`

## User Stories

1. As a local Ticketbox user, I want the Remote tab to recover automatically after my machine's LAN
   IP address changes, so that the One-time Link keeps working without manually reopening the tab.
2. As a local Ticketbox user, I want the candidate selector to show the current IP address after
   recovery, so that the displayed address matches the issued One-time Link.
3. As a local Ticketbox user, I want the One-time Link and QR code to be reissued with a valid
   candidate automatically, so that the error is replaced by a working link.
4. As a local Ticketbox user, I want the error to still show when no candidate exists or status
   cannot be refreshed, so that a real lack of LAN addresses is not hidden.
5. As a local Ticketbox user, I want my currently selected candidate kept when it is still valid
   after a refresh, so that recovery only changes selection when necessary.
6. As a local Ticketbox user, I want automatic recovery to retry only once per failed issue, so that
   a persistent server rejection does not cause an endless immediate request loop.
7. As a maintainer, I want the server's `POST /remote/link` validation contract unchanged, so that
   direct API callers still get `VALIDATION_FAILED` for an unknown baseUrl.
8. As a maintainer, I want the rest of the Remote tab behavior unchanged, so that enabling/disabling
   Remote access, sessions, QR toggle and Remote Session auth keep working.

## Implementation Decisions

- Recovery lives in the web frontend Remote tab flow; the backend `POST /remote/link` endpoint keeps
  returning `VALIDATION_FAILED` (`baseUrl must be one of the candidate origins`) when a supplied
  `baseUrl` is not in the current candidate list, and keeps its existing behavior otherwise.
- Trigger recovery when the link-issue request fails with error code `VALIDATION_FAILED` (attribute
  the error by its server `errorCode`, not by matching the human-readable message).
- On that failure, the frontend fetches `GET /remote/status` and updates the stored Remote status,
  view state and candidate selector. Candidate selection follows the existing rule: keep the current
  selected candidate when it is still in the refreshed candidate list, otherwise choose the first
  refreshed candidate (`candidates[0]`); an empty list yields no selection.
- After a successful refresh, if the Remote tab is still active and Remote access is still enabled
  with at least one candidate, the frontend automatically issues the One-time Link once more with
  the refreshed selection. No validation error is left displayed when the automatic retry succeeds.
- Automatic refresh-and-retry is allowed at most once per link issue attempt. If the retried link
  issue fails again, or if the status refresh fails or returns no usable candidate, the existing
  error message is shown and the existing retry timer scheduling continues; no tight immediate retry
  loop is added.
- Only the issue attempt that hit the validation failure recovers; stale responses from an older
  sequence/tab or aborted request are ignored as today. Recovery uses the same active-tab checks,
  pending/in-flight guards, abort controllers and QR visibility handling as the normal link flow.
- No new UI text, controls or API fields are added; the existing error area, candidate selector,
  One-time Link URL field and QR behavior are reused.
- No backend Go handler, API contract, config, database schema or desktop app code changes.

## Contracts

### Data

None — no database tables, rows or payload shapes change.

### Interfaces

| Call | Behavior |
|---|---|
| `GET /remote/status` | Existing response `{local, remoteListening, baseUrl, candidates}`; re-fetched by the Remote tab on link validation failure to update candidates and selection. Response shape unchanged. |
| `POST /remote/link` | Existing request `{baseUrl?}` and response `{url, expiresAt}`; still returns `VALIDATION_FAILED` for a stale/unknown `baseUrl`. The frontend treats that code as the recovery trigger. |

### Config

None — no application config keys change.

## Invariants

- Backend validation of `baseUrl` against current candidates stays strict; the server never silently
  substitutes a different candidate for an explicitly supplied unknown `baseUrl`.
- The selected candidate shown in the selector is always one of the latest fetched candidates after
  recovery.
- At most one automatic status-refresh plus link retry happens per failed link issue attempt; the
  existing pending and abort guards prevent duplicate concurrent link requests.
- Recovery preserves all existing Remote tab behavior: local-only visibility, enable/disable
  confirmation, session listing/revocation, QR toggle, auto-refresh before expiry, and Remote
  Session authentication/event handling.
- No backend, config or database contract changes.

## States and failure

- Normal link issue: unchanged — success stores the link and renders URL/QR; failure shows error and
  schedules the existing retry delay.
- Stale candidate failure: link issue gets `VALIDATION_FAILED` → refresh `GET /remote/status`.
  - Refresh yields enabled remote access with at least one candidate → update view/selector, retry
    link once automatically; success clears the error and shows the new link.
  - Refresh yields no candidates, or Remote access is not enabled/listening, or refresh fails → show
    the existing error and schedule the existing retry delay; no further immediate retry.
  - Automatic retry also fails → show that error and schedule the existing retry delay; no second
    automatic refresh in the same attempt.
- Any older/aborted attempt's response is ignored per the existing sequence check.

## Boundaries

No external system, network peer or new process is involved; the local Remote tab continues to call
its local Ticketbox HTTP endpoints (`/remote/status`, `/remote/link`, `/remote/link/qr`). No cache,
lock, persistence or schema changes are introduced.

## Testing Decisions

- Tests verify observable frontend behavior at existing seams, not private implementation details.
- Proposed seams:
  1. Existing frontend logic seam (`scripts/frontend-test.js` pure `ticket-logic.js` tests): tests
     for any extracted decision helper such as selecting the refreshed candidate or deciding whether
     to recover; catches incorrect candidate selection and recovery decision rules.
  2. Existing embedded Remote tab harness seam (`scripts/frontend-test.js` running `index.htm` Remote
     code with stubbed fetch): simulate a link issue whose first `POST /remote/link` returns
     `VALIDATION_FAILED`, then `GET /remote/status` returns new candidates, and assert the selector
     updates, the retry uses the new `baseUrl`, the error is cleared, and the link renders; also
     simulate no-candidates / refresh-failure / repeated-failure paths and assert the error shows and
     no immediate retry loop occurs. Catches wiring, loop and error-display bugs; misses real browser
     rendering.
  3. Existing backend remote tests (`internal/web/remote_test.go`) stay green unchanged, confirming
     strict `VALIDATION_FAILED` behavior.
  4. Full repository check (`scripts/check.sh`) verifies frontend tests, Go tests and the app seams.
- TDD runs red-first at seam 1/2 before implementation; prior art is the existing Remote tab harness
  and logic tests in `scripts/frontend-test.js`.

## Required Skills

None — `AGENTS.md` already requires `miso` for every ticketbox task.

## Acceptance Criteria

- [x] When `POST /remote/link` fails with `VALIDATION_FAILED` for a stale selected baseUrl, the Remote tab refreshes `/remote/status`, updates the candidate selector to a valid candidate, and automatically retries the link once with the new baseUrl.
- [x] When recovery succeeds, the One-time Link URL and QR show the new candidate, the error is cleared, and no validation error remains displayed.
- [x] When the refresh finds no candidates, Remote access is not enabled/listening, or the refresh itself fails, the existing error is shown and the existing retry delay continues without an immediate retry loop.
- [x] A failed automatic retry shows the error and does not trigger another automatic refresh in the same attempt.
- [x] The backend `POST /remote/link` still returns `VALIDATION_FAILED` for an unknown baseUrl and existing remote tests remain unchanged and passing.
- [x] Frontend tests cover successful recovery and no-candidate/refresh-failure paths; `scripts/check.sh` passes with no backend, config, schema or desktop app changes.

## Out of Scope

- Backend automatic fallback for unknown baseUrl values.
- Periodic background polling or push notification of IP/candidate changes before a link issue.
- Removing or redesigning the Remote tab candidate selector.
- Changing Remote access enable/disable, One-time Link expiry, QR rendering, Remote Session auth or
  revocation behavior.

## Further Notes

- Grilling decisions confirmed by the user: frontend auto-refresh and retry (backend validation stays
  strict), and recovery triggers on validation error rather than refreshing status before every link
  issue.
- Shipped spec `.scratch/20261219-1657-remote-access/spec.md` stays frozen; this change has its own
  record.
