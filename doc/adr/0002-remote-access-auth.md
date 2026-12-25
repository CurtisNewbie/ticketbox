# All access uses HTTPS on the single existing server listener with one-time link sessions

The Ticket box keeps one web frontend for the macOS desktop app and phones. The server listens
once on the configured `server.host` and `server.port` (bundled config `0.0.0.0:7788`) and serves
HTTPS for all access. The HTTPS certificate is self-signed, generated on startup under
`~/.ticketbox` when missing, and persisted across restarts; it is not trusted by browsers, so they
show a certificate warning, but the conversation is encrypted. The macOS desktop app and local
agents accept the generated loopback certificate so local access keeps working without a warning
and without a second plain HTTP listener.

Local access is defined by the TCP peer: loopback requests need no credentials. A runtime Remote
access switch stored in SQLite and shown only in the local Remote tab gates every non-loopback
request: it defaults to off and rejects all remote traffic with 401 while loopback requests work.
Turning it on enables Remote access over HTTPS on the LAN. A Remote Session is created by a
two-minute single-use One-time Link rendered as an HTTPS QR code in the local Remote tab; remote
candidates and QR codes use `https://<LAN-IP>:<port>` on the same port. Remote Session cookies
carry the Secure attribute. Turning the switch off revokes all Remote Sessions and invalidates the
active One-time Link. There is no plain HTTP listener and no HTTP-to-HTTPS redirect; a plain HTTP
request to the TLS port receives the TLS server rejection.

Considered options: plain HTTP on the trusted LAN (rejected because Remote Session cookies and app
traffic are readable and alterable on the network path); an HTTP loopback listener plus a separate
HTTPS LAN listener on another port (rejected because the user wants TLS on the single existing
server rather than two listeners and a second port); a config-only `server.host` switch,
rejected because the packaged macOS app has no editable user config and would need a rebuild;
binding `127.0.0.1` by default with no LAN listener, rejected because then the runtime switch
cannot enable LAN access without a second listener or backend restart; username/password login,
rejected because local access must never prompt and a single-user box gains little from storing a
password; a persistent remote key in the QR URL, rejected because a long-lived secret sits in URL
history; trusting the generated certificate or installing a CA on every phone, rejected because it
adds manual setup on every device while the user accepts the warning; untrusted networks need a
TLS-terminating proxy or tunnel and stay out of scope.

Consequences: one port is open on the LAN and serves HTTPS for both local and remote clients; local
loopback access moves from `http://127.0.0.1:7788` to `https://127.0.0.1:7788`; the desktop app
and local agents must accept the untrusted generated certificate, while browsers show a warning
until the user proceeds; the generated certificate is retained across restarts and is not
auto-rotated, so LAN IP changes may require deleting the files to regenerate; while the switch is
off every non-loopback request gets 401; when on, anyone on the LAN gets 401 without a session; a
one-time link carries its credential for at most two minutes; sessions last a fixed 24 hours and
are stored hashed in SQLite so the local Remote tab can list and revoke them; remote sessions get
the full app except the local-only Remote tab and session management. No rate limiter is used on
the public `GET /remote/connect` exchange: exposure is LAN-only under this decision, the switch is
off by default, at most one active 256-bit random token exists with a two-minute TTL, and a failed
exchange is one constant-time in-memory hash compare with no database work and no guessable
password.
