# ticketbox

ticketbox — a local ticket box.

A ticket records an idea together with the approach already decided for working on it, so the idea
is not lost. Tickets are stored in a local SQLite database (`~/.ticketbox/ticketbox.db`). The bundled
config makes the server listen on `0.0.0.0:7788` over HTTPS with a generated self-signed certificate,
and the desktop app opens `https://127.0.0.1:7788`. Loopback requests need no credentials, and requests
from other devices get `401` until Remote access is turned on. An agent can read tickets, update them
and append comments on request.

The app manages saved Home Options that autocomplete the free-text Home field on Tickets, alongside
the Tickets and Deleted tabs.

Built with Go, [miso](https://github.com/curtisnewbie/miso) and an embedded JavaScript frontend.

## Desktop app

Build the desktop app into gitignored `bin/`. The script builds the desktop shell and the ticketbox
backend, then bundles both.

```
./scripts/build-app.sh
```

Install the desktop app into `/Applications` in one step. The installer builds the app with
`scripts/build-app.sh`, installs `Ticketbox.app` into `/Applications`, replaces an existing `Ticketbox.app`,
and prints the installed path. It does not launch the app.

```
./scripts/install.sh
```

Pass an existing destination directory to install somewhere else, such as a per-user Applications
folder. Create that folder first if needed.

```
mkdir -p ~/Applications
./scripts/install.sh ~/Applications
```

Launch the desktop app.

```
open bin/Ticketbox.app
```

`Ticketbox.app` is the desktop app and contains both the desktop shell and the ticketbox backend. You do not
start the backend separately. On launch the app checks `https://127.0.0.1:7788`. If ticketbox already
responds there, the app shows a local error page naming the URL and leaves the running backend
alone. If nothing responds, the app starts its bundled ticketbox, waits for the URL to respond, and loads
the UI. Closing the app stops the backend it started. The app accepts the generated self-signed loopback
certificate, so it loads without a certificate warning.

The backend writes its output to `~/.ticketbox/ticketbox.log`. The log rotates at 10 MiB per file, keeps at most
3 backups, and deletes backups older than 30 days. If the backend fails to start, the local error
page names that log file.

`Ticketbox.app` is built and ad-hoc signed for local use only. There is no Developer ID signing,
notarization, or DMG packaging.

## Remote access

The Remote access switch is in the Remote tab of the desktop app and is off by default. While it is
off, only loopback requests are accepted. Requests from other devices get `401`, every Remote Session
is revoked, and the active One-time Link is invalidated.

Turn the switch on to allow access from other devices on the same local network. The Remote tab then
shows a One-time Link as a QR code and a copyable URL. Opening the link on a phone within its
two-minute lifetime creates a 24-hour Remote Session, and the link stops working. Remote devices can
read and update tickets, while the Remote tab and session management stay local only. Remote Sessions
use a Secure, HttpOnly cookie and can be signed out on the remote device or revoked from the local Remote
tab. Turning the switch off revokes every Remote Session and clears the active One-time Link.

All access uses HTTPS on the single server port. The server generates a self-signed certificate and key
under `~/.ticketbox/remote-cert.pem` and `~/.ticketbox/remote-key.pem` on first startup and reuses them
across restarts. Browsers show a certificate warning because the certificate is not trusted; proceed past
the warning to encrypt the connection. Local agents and curl use `https://127.0.0.1:7788` and accept the
same certificate with `-k` or `--cacert ~/.ticketbox/remote-cert.pem`. Delete both files to regenerate the
certificate for the current LAN addresses. Remote candidates and One-time Links use `https://<LAN-IP>:7788`;
an explicit `ticketbox.remote.base-url` is used as configured. Do not expose the port to an untrusted
network unless a trusted TLS-terminating proxy or tunnel sits in front of it.

## Spawn

Spawn is a desktop app action that starts an agent on Ready tickets. It opens a new window in the
most recently active tmux session and launches opencode there, so it is meant for users who use
tmux and opencode routinely. Only `opencode` is supported as the Spawn agent for now.

Spawn requires tmux and opencode on `PATH`, a running tmux session, and an active Home Option with
an absolute path for every selected ticket's Home. ticketbox does not create tmux sessions.

Selecting Ready tickets in the Tickets tab shows the bulk Spawn actions. Spawn Batch starts one
agent session per Home among the selected tickets, with each Home's tickets worked together in the
listed order. Spawn Each starts one agent session per selected ticket. With one ticket selected,
only Spawn Each is shown. The View Ticket dialog's single Spawn still starts one session for that
ticket.

## Data

Tickets live in the SQLite database `~/.ticketbox/ticketbox.db`, the HTTPS certificate and key live at
`~/.ticketbox/remote-cert.pem` and `~/.ticketbox/remote-key.pem`, and the desktop app writes logs to
`~/.ticketbox/ticketbox.log`. The app does not migrate data from the legacy `dtc` paths: if the new
database does not exist, it starts a fresh one and never reads, creates, copies, or deletes
`~/.dtc/dtc.db`.

To keep existing tickets, stop the app. After reviewing and approving the text migration script
`scripts/rename-dtc-to-ticketbox.sql`, apply it to the legacy database with the `sqlite3` CLI
because the script uses the `.bail on` dot-command and runs in one transaction:

```
sqlite3 -bail ~/.dtc/dtc.db < scripts/rename-dtc-to-ticketbox.sql
```

Then move the migrated database to the new path manually before launching the renamed app:

```
mkdir -p ~/.ticketbox
mv ~/.dtc/dtc.db ~/.ticketbox/ticketbox.db
```

## Agent skill

`skills/ticketbox/SKILL.md` tells an agent how to work the box over HTTPS: list ready tickets, narrow
them to one repo, take a ticket into followed with a remark, then finish it into done or hand it back
to ready. It is not installed anywhere; it ships with the repo.
