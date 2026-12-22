# Spec: Keep the Remote Session cookie on top-level navigation

**Status:** done

## Problem Statement

A remote phone loses its Remote Session when the page is reopened or reloaded from outside the app
or after the device moves between networks: the page that is already open keeps working, but a
top-level navigation shows the bare HTTP 401 page. The server still holds the unexpired
`remote_session` row, so the request arriving at the server carries no session cookie.

The Remote Session cookie is issued with `SameSite=Strict`. A cross-site top-level GET navigation
— for example reopening the app from a QR scanner, another app, or a restored tab — therefore does
not send the cookie, and the remote gate rejects the HTML request with the empty 401. Same-site
fetches from the open page still send the cookie, which is why the open page keeps working.

The cookie also carries only `Max-Age`, with no `Expires`. Setting both makes the fixed 24-hour
session explicitly persistent for clients that persist cookies more reliably when an absolute
expiry is present.

## Solution

Issue and clear the Remote Session cookie with `SameSite=Lax` instead of `SameSite=Strict`, so
top-level GET navigations from another app or site carry the cookie while cross-site POST requests
still do not. Set `Expires` to the same fixed 24-hour expiry as `Max-Age`.

## Repos

- ticketbox — base `main`

## User Stories

1. As a remote phone user, I want a top-level navigation back to Ticketbox to carry my Remote
   Session cookie, so that reopening or reloading the page from outside the app does not show a
   401 white page.
2. As a remote phone user, I want my fixed 24-hour session to be explicitly persistent, so that
   browser restarts and network changes do not drop it early.
3. As a remote user, I want sign-out to clear the same cookie shape, so that signing out still ends
   access immediately.
4. As the ticket box owner, I want cross-site mutating requests to stay rejected, so that relaxing
   the cookie for top-level navigations does not weaken remote write protection.

## Implementation Decisions

- `GET /remote/connect` sets `ticketbox_remote_session` with `Path=/`, `HttpOnly`, no `Secure`,
  `SameSite=Lax`, `Max-Age=86400` and `Expires` at `now + 24h`.
- `POST /remote/session/sign-out` clears the same cookie with `SameSite=Lax`.
- All other remote gate rules stay unchanged: loopback is local access, non-loopback requests need
  a valid Remote Session, unauthenticated requests get an empty 401, mutating requests keep their
  same-origin check, and management endpoints stay loopback-only.
- The shipped remote-access spec stays as reviewed; this change records the corrected cookie shape.

## Contracts

### Data

N/A — no persisted data changes. The existing `remote_session` table and 24-hour fixed expiry are
unchanged.

### Interfaces

| Interface | Change | Failure behavior |
|---|---|---|
| `GET /remote/connect` | Valid exchange sets `ticketbox_remote_session` with `SameSite=Lax`, `Max-Age=86400` and `Expires` 24 hours after the injected server time | Invalid/expired/used token still returns empty 401 with no cookie |
| `POST /remote/session/sign-out` | Cleared cookie carries `SameSite=Lax` | Loopback sign-out remains a no-op with no cookie |

### Config

N/A — no config changes.

## Invariants

- A valid Remote Session cookie is accepted on any non-loopback request regardless of the peer IP.
- A cross-site top-level GET navigation carries the cookie; cross-site POST mutations remain
  rejected by the existing same-origin check.
- Cookie expiry matches the fixed 24-hour Remote Session expiry; activity never extends it.
- Sign-out still clears the cookie and revokes the session immediately.

## States and failure

- Cookie states remain: absent, valid, expired, revoked. An absent or invalid cookie on a
  non-loopback request returns the existing empty 401; the only change is the cookie attributes
  that decide when a browser sends it.
- Orchestration owner: the existing remote access middleware and session store; no new cache or
  goroutine.

## Boundaries

- No external system is involved; browser cookie policy is the boundary this change adapts to.
- The original loopback peer trust boundary is unchanged.

## Testing Decisions

- Seam 1 — Remote access HTTP seam in `internal/web/remote_test.go`: assert the exchange cookie
  and sign-out clearing cookie carry `SameSite=Lax`, `Max-Age=86400` and the expected `Expires`
  time.
- Seam 2 — browser verification: issue a link, open it in WebKit with a Remote Session, then
  perform a cross-site top-level navigation to `/static/index.htm`; it returns 200 instead of the
  strict-cookie 401, while a cross-site POST stays rejected.
- Prior art: existing cookie attribute assertions and injected `remoteNow` clock in
  `internal/web/remote_test.go`.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review of the change.

## Acceptance Criteria

- [x] The Remote Session cookie is set with `SameSite=Lax` and `Expires` 24 hours after creation,
      with `Max-Age=86400`, `Path=/`, `HttpOnly`, and no `Secure`.
- [x] The sign-out cookie clearing response carries the same `SameSite=Lax` attribute.
- [x] A cross-site top-level GET navigation to a remote page returns 200 while an open remote
      session is valid; cross-site POST requests stay forbidden by the same-origin gate.
- [x] Remote HTTP tests and `./scripts/check.sh` pass.

## Out of Scope

- Changing Remote Session TTL, storage, revocation, or loopback/remote classification.
- Adding a login page or changing the bare 401 response for unauthenticated requests.
- Changing One-time Link issue, expiry, or QR rendering.
