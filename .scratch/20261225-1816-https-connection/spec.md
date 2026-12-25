**Status:** done

## Problem Statement

The Ticket box serves both Local access (the macOS desktop app and local agent/curl API) and Remote access over plain HTTP. Anyone on the network path can read the Remote Session cookie and the ticket, comment and Agent Chat traffic, and can alter it in transit. The user wants all Ticket box access encrypted with HTTPS, on the single existing server listener and port. A generated self-signed certificate is acceptable: the certificate is not trusted, so browsers show a warning, but the conversation is encrypted. The desktop app and local agents must keep working over the HTTPS URL by accepting the untrusted generated certificate.

## Solution

The Ticket box keeps one HTTPS listener on its existing `server.host` and `server.port` (bundled config port 7788). On startup it loads a self-signed certificate and key from `~/.ticketbox`, generating both when either file is missing, and enables TLS on the existing miso listener. Remote candidates, the One-time Link QR and the Remote Session cookie all use HTTPS; the cookie gains the Secure attribute. The runtime Remote access switch still gates non-loopback requests: off returns 401, on runs the existing Remote Session authentication; loopback requests keep working without credentials. The desktop app opens the HTTPS URL and accepts the generated loopback certificate; local agents and curl use HTTPS with the untrusted certificate. The mismatching certificate warning remains the accepted browser experience. To supply TLS on the existing listener, miso gains optional TLS support, so the change spans two repository specs; miso lands first and Ticketbox pins that miso commit. ADR 0002 is rewritten in place for the all-HTTPS decision.

## Repos

- ticketbox — base `main`

## User Stories

1. As a remote phone user on the LAN, I want the Remote tab QR and link to open an HTTPS URL, so that my Remote Session cookie and app traffic are encrypted.
2. As the ticketbox owner, I want one HTTPS listener on the existing port for local and remote access, so that there is no extra port to configure or expose and no simultaneous HTTP listener.
3. As the ticketbox owner, I want the HTTPS listener to start automatically with the server, so that HTTPS works without a second command or manual TLS setup.
4. As the ticketbox owner, I want the self-signed certificate generated once and reused across restarts, so that I do not accept a new certificate on every run.
5. As a browser user, I want to proceed past the warning for the untrusted generated certificate, so that I can open the app without installing a CA.
6. As the desktop app user, I want the macOS app to open `https://127.0.0.1:7788` and accept the generated loopback certificate, so that the app keeps working without a certificate warning or a plain HTTP exception.
7. As a local agent or curl user, I want the HTTPS base URL and a documented way to accept the untrusted certificate, so that local automation keeps working.
8. As the ticketbox owner, I want the generated certificate to cover all current LAN IPv4 addresses, localhost, 127.0.0.1 and the host name, so that local and every auto-detected remote origin match the certificate.
9. As the ticketbox owner, I want a missing certificate or key file to be generated automatically, and an existing invalid or corrupt pair to fail startup clearly, so that broken TLS files are never silently overwritten.
10. As a security-conscious owner, I want Remote access to reject non-loopback HTTPS with 401 while the Remote access switch is off, so that the default-off guarantee stays intact.
11. As a security-conscious owner, I want the Remote Session cookie marked Secure, so that it is never sent over plain HTTP.
12. As a ticketbox owner with a configured remote base URL, I want my explicit `ticketbox.remote.base-url` value to keep being used as given, so that reverse-proxy or custom URL setups continue to work.
13. As a miso user, I want optional TLS on miso's existing web listener configured by `server.https.*` properties, so that any miso service can serve HTTPS without writing its own server.
14. As a miso user, I want miso to leave certificate generation to the application and only load PEM cert/key files, so that the framework stays generic.
15. As a developer, I want ADR 0002, the glossary wording, README, AGENTS.md and the ticketbox skill to describe the single-listener HTTPS decision, so that the repo records the current truth.

## Implementation Decisions

- Single listener on existing port: Ticketbox enables miso's `server.https.enabled=true`, `server.https.cert-file` and `server.https.key-file` before web bootstrap. Miso serves HTTPS on the existing `server.host` and `server.port` (bundled 7788); there is no HTTPS port property, no second listener and no plain HTTP listener. `server.port` keeps working with `0` for tests/OS-selected ports, and `server.actual-port` reports the bound port.
- Miso supplies TLS on the existing server: miso loads the certificate/key pair once at bootstrap and serves TLS on its single listener instead of HTTP, with the same Gin engine, routes, middleware and graceful shutdown. Misconfigured TLS fails bootstrap clearly with no fallback to HTTP. Ticketbox owns certificate generation and the remote gate.
- Certificate files: fixed paths under `~/.ticketbox` named `remote-cert.pem` and `remote-key.pem`; no new config key. If either file is missing, generate a new self-signed ECDSA P-256 certificate/key pair with PEM encoding (private key mode 0600), valid for 10 years, with SANs for every current LAN IPv4 address discovered the same way remote origins discover them, plus `localhost`, `127.0.0.1` and the machine host name. If both files exist, load and pair-check them; an unreadable, unparsable or mismatched key/cert pair fails startup with a clear error and is never overwritten. Certificate SANs and expiry are not auto-rotated; regenerating means removing the files.
- Remote origins: auto-detected LAN candidates become `https://<LAN-IPv4>:<actual port>` using the bound `server.actual-port`. The explicit `ticketbox.remote.base-url` setting keeps its current normalization and is used as configured (http or https); it is not forced to HTTPS. One-time Links and QR codes encode the selected candidate URL unchanged, so auto links are HTTPS.
- Remote gate: there is one listener shared by loopback and remote clients; middleware identifies loopback by TCP peer as today. A loopback request needs no credentials and works over HTTPS. For a non-loopback request, while the Remote access switch is off return 401 exactly as today; while it is on run the existing Remote Session authentication, local-only route restrictions and same-origin checks. No HTTP-to-HTTPS redirect exists because no plain HTTP listener is served; a plain HTTP request to the TLS port receives Go's TLS server rejection.
- Remote Session cookie: set `Secure` on the cookie issued by the `/remote/connect` exchange and on the sign-out clearing cookie. HttpOnly, SameSite and path behavior stay unchanged. Origin check already accepts http and https origin schemes and matches host; keep that behavior. No changes to session TTL, revocation, one-time link TTL, or local-only route restrictions.
- Desktop app: `cmd/ticketbox-app` navigates to `https://127.0.0.1:<port>` (`MISO_SERVER_PORT` override preserved), its already-running and wait-ready probe uses an HTTP client that trusts the generated loopback certificate, and the WKWebView accepts the server trust challenge for the loopback host through a native navigation delegate so the app loads without a certificate warning. The error page shows the HTTPS URL. Backend start/stop, logging and window behavior stay unchanged.
- Open URL: `ticketbox.open-url` (default false) opens the HTTPS URL when enabled.
- Documentation: rewrite ADR 0002 in place to record the single HTTPS listener on the existing port, self-signed untrusted certificate, switch-off 401 and desktop/loopback trust. Update the glossary definitions of Local access and Remote access to state HTTPS transport and the single listener. Update README, AGENTS.md and `skills/ticketbox/SKILL.md` base URL and curl examples to `https://127.0.0.1:7788` with `-k` or `--cacert ~/.ticketbox/remote-cert.pem` note. Update the Ticket Image handler description's curl example and regenerate misoapi output. Do not hand-edit generated misoapi curl base examples beyond regeneration.
- Cross-repo ordering: miso's single-listener TLS spec is implemented and landed on miso main first. Ticketbox then updates its miso dependency to the resulting commit and pins it in `go.mod`; no `replace` directive to a local path is committed. During development a local workspace may be used but must not be committed.

## Testing Decisions

Good tests assert externally observable behavior: certificate files and parsed SANs, remote candidate/QR URLs, HTTP responses and Set-Cookie attributes, switch gating and desktop supervisor URL/probe TLS handling. They avoid testing private helper ordering.

Ticketbox seams (pre-agreed before implementation):

- Certificate ensure seam in the remote domain: call the ensure/load function against a temp directory with injectable LAN addresses and host name. Assert it generates both files with expected SANs, key file permissions, and self-signed certificate; a second call returns the same serial/material without rewriting files; corrupt or mismatched existing files return an error. Parse the PEM certificate to assert the SAN set rather than reading code internals.
- Config preparation seam in the config package with a temp home directory and miso prop overrides: assert `~/.ticketbox` files are generated and miso's `server.https.*` props are set to enabled and both file paths; corrupt/mismatched existing cert files return an error. Prior art: existing config prop/sqlite tests.
- Remote origin/status/link/QR seam through the existing `internal/remote` functions and the existing `internal/web/remote_test.go` router helpers: candidates use `https://<ip>:<actual port>`; configured base URL stays as given; status returns HTTPS candidate; issuing a link and requesting its QR produce an HTTPS URL. Prior art: existing remote handler tests.
- Gate/cookie seam through the existing router test helpers: switch off non-loopback returns 401; switch on non-loopback follows existing session allow/401 behavior; loopback HTTPS-style requests work without credentials with switch off; connect and sign-out set `Secure` on the remote cookie (and existing tests asserting non-Secure update). No redirect behavior is tested because there is no HTTP listener. Prior art: existing remote auth/middleware tests.
- Desktop app seam in `cmd/ticketbox-app` supervisor tests: default URL is `https://127.0.0.1:7788` and `MISO_SERVER_PORT` override yields `https://127.0.0.1:<port>`; probe and wait-ready succeed against a TLS test server with a self-signed certificate. The native WKWebView trust delegate is platform glue; verify it compiles and the app builds via `./scripts/build-app.sh` (and smoke-launch if feasible).
- A real TLS listener is not re-tested in Ticketbox; miso's spec owns listener tests. Ticketbox still runs its full test suite and the repo check script after wiring the dependency.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repo (and `tdd`/`code-review` for the lane).

## Acceptance Criteria

- [x] With default config the server serves HTTPS on the existing port 7788 with the generated self-signed certificate; no plain HTTP listener or separate HTTPS port exists.
- [x] Missing certificate or key files are generated under `~/.ticketbox` on startup with SANs covering current LAN IPv4s, localhost, 127.0.0.1 and host name; existing valid files are reused; invalid/mismatched files fail startup clearly without overwrite.
- [x] Remote candidates, One-time Link and QR use `https://<LAN-IP>:7788`; an explicit `ticketbox.remote.base-url` remains as configured.
- [x] While the Remote access switch is off, non-loopback requests return 401; loopback requests work over HTTPS without credentials.
- [x] While the Remote access switch is on, non-loopback HTTPS requests use the existing Remote Session gate; plain HTTP receives TLS rejection.
- [x] Remote Session connect and sign-out cookies carry Secure, HttpOnly, SameSite and path behavior as before except Secure.
- [x] Desktop app navigates to `https://127.0.0.1:7788`, probes and waits ready with the untrusted loopback certificate, and the WKWebView loads without a certificate error; error page shows the HTTPS URL.
- [x] Local agent/curl documentation and the ticketbox skill use the HTTPS base URL and document accepting the untrusted certificate.
- [x] Ticketbox `go.mod` pins the landed miso commit containing single-listener TLS; no local-path replace is committed.
- [x] ADR 0002 is rewritten in place, glossary definitions are updated, and README, AGENTS.md, skill docs and generated API handler text describe HTTPS access.
- [x] Ticketbox full test suite and repo checks pass in the integration worktree.

## Out of Scope

Trusted certificate authorities, ACME/Let's Encrypt, installing the generated certificate into macOS or phone trust stores, automatic SAN/expiry rotation, certificate management UI, HSTS, client certificate authentication, TLS cipher/version tuning, running HTTP and HTTPS listeners at the same time, HTTP-to-HTTPS redirect, exposing remote access beyond the LAN, and generating certificates in miso.

## Further Notes

The miso side is specified separately in the miso repository (optional TLS on the existing web listener). It must land first so Ticketbox can pin a real miso commit. The untrusted browser warning is accepted by the user; encryption, not certificate trust, is the goal. Browsers show the warning; the desktop app accepts the generated loopback certificate.
