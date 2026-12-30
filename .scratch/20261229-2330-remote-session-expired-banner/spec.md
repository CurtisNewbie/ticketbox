# Spec: remote session expired banner

**Status:** done

## Problem Statement

A phone using Remote access drops abruptly into a full-screen signed-out notice when its Remote
Session expires or is revoked (the fixed 24-hour limit, the Remote access switch switched off, or
Revoke All). The notice hides the whole app and closes dialogs, so the user loses context mid-chat
or while typing, cannot see what happened, and has no Retry path after obtaining a new One-time
Link.

## Solution

Keep the app in place and show a persistent, non-blocking banner above the page and any open
dialog. Remote clients receive session expiry in the remote status response, so a warning banner
with a live countdown appears when ten minutes or less remain. On expiry, any 401, or the countdown
reaching zero, the banner switches to the expired message with Retry and Sign out actions. Retry
re-probes the Remote Session and resumes the current view in place once a new session cookie is
present. Sign out clears the cookie even when the session is already invalid and shows the existing
signed-out notice. Unsent Agent Chat, ticket-edit and new-ticket drafts stay in place and pending
debounced draft saves flush when auth is lost. Local loopback access never shows the banner and
never receives session expiry. Remote tab and Remote Session management stay local-only.

## Repos

- ticketbox — base `main`

## User Stories

1. As a remote phone user, I want my open page to stay in place when the Remote Session is lost, so
   that I do not lose the ticket, view or chat I was reading.
2. As a remote phone user, I want a persistent banner with the message "Remote session expired —
   ask desktop Ticketbox for a new One-time Link", so that I know why requests stopped working.
3. As a remote phone user, I want the banner to stay visible above open dialogs, including Agent
   Chat on a phone, so that I see it mid-chat instead of behind the dialog.
4. As a remote phone user, I want a warning banner with the remaining time when ten minutes or
   less remain in my Remote Session, so that I can get a new One-time Link before I am cut off.
5. As a remote phone user, I want the warning countdown to update every second, so that the
   remaining time is accurate.
6. As a remote phone user, I want the warning to switch to the expired banner when the countdown
   reaches zero, so that the state changes without waiting for a failed request.
7. As a remote phone user, I want the event stream closed when the session is expired, so that
   live updates stop failing in the background.
8. As a remote phone user, I want the Retry button to re-check the Remote Session without
   navigating, so that after my cookie is refreshed I can continue in the same view.
9. As a remote phone user, I want Retry to hide or update the banner, reopen the event stream and
   refresh the current tab or open view, so that the page becomes live again.
10. As a remote phone user, I want Retry to keep the banner when the session is still invalid, so
    that I can try again after scanning a new link.
11. As a remote phone user, I want Retry to disable while the probe is in flight, so that repeated
    taps do not send parallel probes.
12. As a remote phone user, I want Sign out to clear the Remote Session cookie even after my
    session expired or was revoked, so that the browser stops carrying a stale cookie.
13. As a remote phone user, I want Sign out from the banner to show the existing signed-out notice,
    so that an explicit sign-out has a clear end state.
14. As a remote phone user, I want unsent Agent Chat draft text preserved when auth is lost, so
    that I can retry and continue typing without losing my message.
15. As a remote phone user, I want unsent ticket-edit and new-ticket drafts preserved and pending
    debounced saves flushed when auth is lost, so that my in-progress edit is not lost.
16. As a remote phone user, I want a full page reload after a new One-time Link to restore existing
    stored drafts, so that Agent Chat and ticket-edit drafts survive the reconnect flow.
17. As a remote phone user, I want in-progress comment text to stay in its open dialog while the
    banner is shown, so that a short reconnection does not discard what I typed.
18. As a local desktop user, I want the remote banner never to appear on loopback access, so that
    the local app is unaffected.
19. As a local desktop user, I want remote status responses for local access to omit session
    expiry, so that loopback behaviour stays free of remote session state.
20. As a remote client, I want `/remote/status` to return `sessionExpiresAt` for my authenticated
    Remote Session, so that the frontend can warn before expiry.
21. As a security-conscious user, I want remote status to keep returning no session data for loopback
    requests, so that local behaviour is unchanged.
22. As a remote user, I want a 401 from any API request or event probe to trigger the expired
    banner instead of hiding the app, so that the failure is non-blocking.
23. As a remote user, I want the Remote tab and Remote Session management endpoints to remain
    loopback-only, so that remote sessions still cannot mint or revoke sessions.
24. As a remote user, I want cross-origin sign-out attempts rejected, so that another origin cannot
    clear or revoke my session.
25. As a remote user whose Remote access switch was turned off, I want Sign out from the banner to
    clear my cookie, so that a later status check does not keep carrying stale credentials.
26. As a developer, I want handler tests for status expiry exposure and sign-out without a valid
    session, so that the backend contract is pinned.
27. As a developer, I want frontend logic tests for banner transitions, expiry warning and
    countdown state, so that the state machine is pinned.
28. As a developer, I want browser verification at phone and desktop viewports, so that the banner
    layering, draft preservation and local-no-banner rules are checked in the real page.

## Implementation Decisions

- Remote status response gains an optional `sessionExpiresAt` field. It carries the
  authenticated Remote Session's fixed expiry in epoch milliseconds for remote requests, and is
  omitted for Local access.
- Remote status remains authenticated: an unauthenticated remote request still receives HTTP 401
  from the auth gate; the frontend treats that 401 as remote auth loss.
- The frontend replaces the full-screen auth-loss transition with a persistent banner state
  machine. Loopback/local access never enters a banner state: a status response with
  `local: true` disables remote banner handling, and local requests cannot receive the remote auth
  gate's 401.
- Banner copy is fixed:
  - Expired: `Remote session expired — ask desktop Ticketbox for a new One-time Link`
  - Warning: `Remote session expires in M:SS — ask desktop Ticketbox for a new One-time Link`
- Warning threshold is ten minutes of remaining Remote Session lifetime, from the session's fixed
  expiry. The countdown updates once per second and uses the existing minutes-and-seconds format.
  Zero or less remaining, or any auth 401, switches to the expired state.
- The banner is a fixed top-of-viewport bar with a z-index above the header and above open
  dialogs. It does not block the app content below it. It stretches to narrow viewports and wraps
  its message instead of overflowing.
- Banner actions are Retry and Sign out. Retry probes the status endpoint with caching disabled and
  an in-flight guard. On a valid authenticated status it clears or updates the banner from the
  returned expiry, reopens the event stream and refreshes the current tab/view in place without
  navigating. If the status returns 401, Retry stays on the banner; a network error keeps the
  banner and re-enables Retry.
- Any 401 from an API request or the event-stream error probe transitions to the expired banner
  rather than hiding the app or closing dialogs. The event stream is closed on the expired state
  and reopened only after a successful Retry or existing navigation reconnect.
- The banner transition never hides the app container, never closes open dialogs and never clears
  form fields or stored drafts. Pending debounced ticket-edit and new-ticket draft saves are
  flushed when auth loss is detected; Agent Chat draft saving continues as today. Comment input
  text survives while its dialog stays open; persisting comment text across a full reload is not
  added.
- Explicit Sign out from the banner still hides app content and shows the existing signed-out
  notice with the existing message. Before that, it calls the sign-out endpoint so the server
  clears the cookie. The signed-out notice remains the only full-screen auth screen.
- The sign-out endpoint is reachable by a non-loopback `POST` without a valid Remote Session,
  provided the request passes the same-origin check (absent `Origin` or matching `Host`). It
  revokes the presenter's session when the cookie names a valid session, clears the cookie in all
  cases, and remains a loopback no-op that sets no cookie. This exception also applies while the
  Remote access switch is off so a stale cookie can be cleared. Cross-origin requests with a
  mismatching or malformed `Origin` still receive `ORIGIN_NOT_ALLOWED`.
- The only non-loopback requests accepted without a valid Remote Session are the existing
  `GET /remote/connect` link exchange and this same-origin sign-out cookie clear. All other
  unauthenticated remote requests keep the bare HTTP 401 response.
- The frontend owns banner transitions and DOM application; the backend owns authentication,
  session expiry and cookie clearing. No server-side cache is added; session validation stays
  uncached against SQLite.
- The shipped remote-access spec stays frozen; this change has its own record.

## Contracts

### Data

No table or column changes. The existing `remote_session` table is the source of expiry:

| Concept | Store shape | Cardinality / guarantee |
|---|---|---|
| Remote Session token | `remote_session.token_hash` unique | A cookie token maps to at most one Remote Session row; an unknown token maps to none |
| Remote Session expiry | `remote_session.expires_at` epoch ms, fixed at creation + 24h | One expiry per session row; activity never changes it |
| Banner state | Frontend memory only | One banner state per page; not persisted |
| Drafts | Existing browser localStorage and server edit-draft storage | Unchanged ownership and persistence rules |

For every key an interface addresses, the store holds at most one matching row: status resolves
the presenting cookie to one session row or none, and sign-out revokes at most the one session row
named by the presenting cookie.

### Interfaces

`GET /remote/status`:

| Direction | Field | Type | Notes |
|---|---|---|---|
| Response | `local` | boolean | Existing; true for loopback |
| Response | `remoteListening` | boolean | Existing |
| Response | `enabled` | boolean | Existing |
| Response | `baseUrl` | string | Existing |
| Response | `candidates` | array of strings | Existing |
| Response | `sessionExpiresAt` | integer | New; epoch ms of the authenticated Remote Session; omitted/absent for Local access |

Failure codes remain the existing ones: bare HTTP 401 for unauthenticated remote requests, normal
JSON error envelope for existing failures.

`POST /remote/session/sign-out`:

| Direction | Field | Type | Notes |
|---|---|---|---|
| Request | body | object | `{}` as today |
| Response | data | object | `{}` |
| Cookie effect | `ticketbox_remote_session` | cleared | Set-Cookie with Max-Age<=0, Path=/, HttpOnly, Secure, SameSite=Lax for non-loopback; no Set-Cookie for loopback |

Behaviour: loopback remains a no-op success; non-loopback same-origin calls are accepted with or
without a valid session, revoke a valid session named by the cookie if present, and always clear
the cookie; non-loopback cross-origin calls fail with HTTP 403 `ORIGIN_NOT_ALLOWED`. No new error
codes.

Rate-limit verdict: no rate limiter is added for the unauthenticated same-origin sign-out path,
matching the existing LAN-only Remote access decision. The path is reachable only on the LAN,
requires same-origin for browsers, acts only on the caller's own cookie, exposes no data, and an
unknown token is one indexed hash lookup with no guessable secret. The existing `GET /remote/connect`
exchange keeps its recorded no-limiter verdict.

Frontend banner events and states:

| Event | From | Result |
|---|---|---|
| Status `local: true` | any | No banner, remote banner handling disabled |
| Status `local: false`, expiry > 10 min | active/warning/expired | Active, no banner |
| Status `local: false`, 0 < expiry <= 10 min | active/warning/expired | Warning banner with countdown |
| Tick where remaining <= 0 | warning/active | Expired banner, close event stream |
| Request 401 or event-probe 401 | active/warning/expired | Expired banner, close event stream, keep app and dialogs |
| Retry status 200 | expired/warning | Active or warning from returned expiry; reopen events, refresh current view |
| Retry status 401 or network error | expired/warning | Stay on the current banner; re-enable Retry |
| Sign out success | warning/expired/active | Hide app, show existing signed-out notice, close events |
| Sign out failure | warning/expired | Stay on banner, re-enable button, report error |

### Config

No new configuration keys. The ten-minute warning threshold and one-second countdown tick are
frontend constants. Remote Session fixed 24-hour lifetime, one-time link two-minute lifetime and
the Remote access switch are unchanged.

## Invariants

- Local loopback requests never trigger the remote banner and never receive `sessionExpiresAt`.
- An auth 401 on a remote page never hides the app, never closes dialogs and never clears inputs
  or stored drafts.
- Only explicit Sign out shows the full-screen signed-out notice.
- Remote Session expiry remains fixed at creation plus 24 hours; activity never extends it.
- Remote management endpoints listed as local-only stay loopback-only with `LOCAL_ONLY`.
- Non-loopback unauthenticated access remains HTTP 401 empty except for the One-time Link exchange
  and same-origin sign-out cookie clearing.
- The banner never overflows horizontally at narrow phone widths and stays above open dialogs.
- Session validation remains uncached; no new server-side cache is introduced.

## States and failure

Frontend Remote Session UI states: `active` (no banner) → `warning` (ten minutes or less remain,
live countdown) → `expired` (zero remaining or auth 401) → `signed-out` (explicit Sign out).
`warning` and `expired` return to `active` or `warning` after a successful Retry that finds a
valid session; `signed-out` is terminal for the page. An auth 401 from `warning` or `expired` keeps
`expired`. A failed Retry or sign-out request leaves the current banner state and re-enables the
action; the app remains in place.

Backend sign-out states: loopback → no-op; non-loopback same-origin with valid cookie → revoke
session, clear cookie; non-loopback same-origin without valid/expired cookie → no revoke needed,
clear cookie; non-loopback cross-origin → 403 `ORIGIN_NOT_ALLOWED`; remote access disabled →
same-origin sign-out still clears cookie.

Event stream behaviour: closed on transition to `expired` or `signed-out`; reopened on successful
Retry or normal page load; remains open during `warning`.

## Boundaries

Frontend ↔ backend HTTP over the existing HTTPS listener. The backend is the authentication and
expiry authority; the frontend consumes `/remote/status` and maps 401/auth events to banner state.
The Remote tab on desktop remains the local owner of One-time Link issuance and session
revocation; remote clients only consume their own session cookie and status. Drafts stay owned by
the frontend's existing localStorage and server edit-draft mechanisms. No external system is
contacted; no idempotency key or ordering guarantee changes.

Orchestration ownership: the remote domain owns session validation, expiry and revocation against
SQLite; the auth gate authenticates a request, then the status handler reads the authenticated
session from the request context. Sign-out runs for non-loopback same-origin requests without gate
authentication, revokes by the cookie token when present, then sets the clearing cookie. The
frontend state machine owns banner transitions in shared frontend logic, and the page applies the
resulting DOM changes. No lock or cache is added in either layer.

## Testing Decisions

- Tests verify observable behaviour at seams, not private helpers or implementation details.
- Backend seam: HTTP handler tests in the existing remote test suite cover `/remote/status`
  returning `sessionExpiresAt` for an authenticated remote session, omitting it for loopback,
  `/remote/session/sign-out` clearing the cookie without a valid/expired session, sign-out while
  Remote access is disabled, cross-origin rejection, and loopback no-cookie behaviour. This seam
  catches contract and auth-gate regressions; it does not catch banner rendering.
- Frontend logic seam: pure remote auth/banner/expiry functions in the shared frontend logic
  module, tested by the existing Node frontend logic suite, cover status local suppression,
  ten-minute warning threshold, countdown formatting/updates, expiry at zero, 401 transitions,
  Retry success/failure, sign-out notice state, and keeping app/dialog visibility on 401. This
  seam catches state-machine regressions; it does not catch real DOM layering or timing.
- Browser seam: isolated backend with the existing HTTPS verification proxy and a real remote
  session at phone (`390x844`) and desktop viewports: banner visible above Agent Chat dialog,
  unsent draft preserved on 401, Retry after a new session resumes in place, Sign out clears the
  cookie and shows the signed-out notice, and local desktop shows no banner.
- Prior art: existing remote handler tests, existing remote frontend logic tests in
  `scripts/frontend-test.js`, and the browser verification procedure in
  `doc/agents/frontend-verification.md`.

## Required Skills

- `miso` — Go handler and framework conventions required by `AGENTS.md`.
- `tdd` — implementation runs red → green at the confirmed seams.
- `code-review` — review gate before handover.

## Acceptance Criteria

- [x] `/remote/status` returns `sessionExpiresAt` for an authenticated remote session and omits it
      for loopback access.
- [x] A remote page that receives a 401 shows the fixed expired banner above the app and open
      dialogs, keeps app content and unsent drafts, and does not show the full-screen signed-out
      notice.
- [x] An authenticated remote session with ten minutes or less remaining shows the warning banner
      with a live countdown; at zero or on 401 it switches to the expired banner and closes the
      event stream.
- [x] Retry re-probes without navigating; a valid cookie hides or updates the banner, reopens the
      event stream and refreshes the current tab/view; an invalid cookie keeps the banner.
- [x] Sign out clears the HttpOnly cookie even for an expired/revoked session or disabled Remote
      access, and then shows the existing signed-out notice.
- [x] Pending debounced ticket-edit and new-ticket draft saves flush on auth loss; Agent Chat,
      ticket-edit and new-ticket drafts survive the banner and reload.
- [x] Local desktop/loopback access never shows the banner.
- [x] Remote management endpoints remain local-only and cross-origin sign-out is rejected.
- [x] Handler tests, frontend logic tests, browser verification and the repository check suite
      pass.

## Out of Scope

- Persisting comment composer text across a full page reload.
- Restoring the exact prior view/dialog after a same-tab `/remote/connect` redirect.
- Extending or sliding the 24-hour Remote Session lifetime, or warning earlier than ten minutes.
- Changing the One-time Link issuance flow or the local Remote tab.
- New push notifications or server-sent expiry events.
- Changing the local desktop app's WebView behaviour.

## Further Notes

The shipped local-and-remote-access spec is frozen; this record lives in its own dated directory.
The existing signed-out notice and its message remain for explicit Sign out. The sign-out auth-gate
exception is restricted to same-origin cookie clearing and exposes no application data.
