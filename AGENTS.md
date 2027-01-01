# ticketbox

ticketbox — a local ticket box. It stores, views and lists tickets: one ticket records an
idea together with the approach already decided for working on it, so the idea is not lost. Later an
agent, on the user's request, connects to the box, reads tickets and updates them when the work is
finished.

Stack:

- Go 1.26.5 + [miso](https://github.com/curtisnewbie/miso) `v0.4.25-0.20261225164009-372c2252b161` — web server, config, SQLite.
- JavaScript frontend, embedded in the binary and served by miso at `/static` (`internal/static`), shown by the macOS desktop app.
- SQLite, file `~/.ticketbox/ticketbox.db`, created on startup.

The app's tickets live in its SQLite database. They are not this repo's workflow tickets: specs and
implementation tickets for changing ticketbox itself stay in `.scratch/` (see the agent skills below).

## Layout

```
main.go                 // miso.BootstrapServer, nothing else
cmd/ticketbox-app/      // native macOS desktop app; owns the bundled ticketbox backend lifecycle
scripts/build-app.sh    // builds bin/ticketbox, bin/ticketbox-app, ad-hoc-signed bin/Ticketbox.app with bundled ticketbox
scripts/install.sh      // builds Ticketbox.app and installs it into /Applications or an existing destination directory
conf.yml                // miso config, embedded into the binary; a conf.yml in cwd still overrides it
internal/server/        // bootstrap wiring, callbacks, version
internal/config/        // props and defaults; sqlite path
internal/paging/        // shared list paging validation, limits and defaults
internal/ticket/        // ticket model, queries, transitions
internal/homeoption/    // Home Option model, queries and CRUD
internal/remote/        // Remote access: One-time Links, QR origins, Remote Session storage and revocation
internal/web/           // handlers and misoapi-generated registration
internal/static/        // embedded frontend shown by the desktop app
doc/agents/             // workflow docs
```

## Build and run

```
go build ./...
go test ./...
./scripts/check.sh      # build, test, build-app and install checks, misoapi drift, embedded JS syntax, embedded input attributes, status tone contrast and logic tests; also the pre-commit hook, so run it directly only for the final gate
go install .            # installs backend ~/go/bin/ticketbox; restart running ticketbox to load embedded frontend
go run .                # backend only: https://127.0.0.1:7788, frontend at /static
./scripts/build-app.sh  # builds bin/ticketbox, bin/ticketbox-app, ad-hoc-signed bin/Ticketbox.app with bundled ticketbox
open bin/Ticketbox.app  # desktop app; starts bundled ticketbox and stops it on close
```

Go 1.26.5 is installed at `/Users/photon/sdk/go1.26.5/bin`. When `go` is not on `PATH`, prefix
commands — including commits, whose hook runs `./scripts/check.sh` — with
`PATH="/Users/photon/sdk/go1.26.5/bin:$PATH"`.

The commit hook runs `./scripts/check.sh` on every commit. Per-ticket and WIP commits on a feature
branch may pass `git commit --no-verify`; the final integration and squash commits must run the hook
and pass.

A change to the Agent Attachment liveness checker (`internal/spawn/checker.go`) also drives the
`internal/web` fixtures, so its lane runs `go test ./...` and not only the touched packages.

`Ticketbox.app` is the desktop app. On launch it starts its bundled ticketbox backend, which writes output to
`~/.ticketbox/ticketbox.log` with rotation (10 MiB per file, at most 3 backups, backups older than 30 days
deleted), and closing the app stops that backend. If `https://127.0.0.1:7788` already responds, the
app shows a local error page naming the URL instead of starting a second backend. The app uses
`MISO_SERVER_PORT` (default `7788`) for the backend URL and passes the environment to the backend.

To run the desktop app against isolated data, build it with `./scripts/build-app.sh`, then run
`HOME=<tmp> MISO_SERVER_PORT=<free-port> bin/Ticketbox.app/Contents/MacOS/ticketbox-app`. Pick a free
port (17788 is only an example) because concurrent runs share the machine. The separate port avoids a
clash with the installed app on `7788`, and the SQLite file and log stay under `<tmp>/.ticketbox/`.

After merging a change into `main`, install the new build and restart the desktop app so the user can
review it: stop Ticketbox with
`kill -TERM $(pgrep -f '^/Applications/Ticketbox.app/Contents/MacOS/ticketbox-app$')` and wait for the
`ticketbox-app` and bundled `ticketbox` processes to exit (`osascript` quit does not stop the app, and
macOS reopens a still-running instance instead of loading the installed build), run
`./scripts/install.sh`, then `open /Applications/Ticketbox.app`.

To check the embedded frontend in a browser against isolated data, build first (`go build -o <tmp>/ticketbox .`; `go run .`
with an overridden `HOME` tries to download the Go toolchain there), create `<tmp>/tmux`, then run
`HOME=<tmp> MISO_SERVER_PORT=<free-port> MISO_TICKETBOX_OPEN_URL=false TMUX_TMPDIR=<tmp>/tmux <tmp>/ticketbox`; its SQLite file is
`<tmp>/.ticketbox/ticketbox.db`. Seed tickets, comments and Home Options over the HTTPS API. For Agent
Chat states, self-signed HTTPS in the browser, or a fake opencode service, see
`doc/agents/frontend-verification.md`.

## Database

SQLite at `~/.ticketbox/ticketbox.db`, connected by the miso sqlite middleware; `internal/config` resolves the
path and creates `~/.ticketbox` before the component bootstraps. The schema is defined by the GORM model
structs and applied by `AutoMigrate` on startup — there is no separate DDL snapshot to maintain.

## Required skills

- `miso` — load at the start of every task in this repo, before reading code, designing, or making changes; it covers the framework's bootstrap, web, database, error, cron and testing conventions.

## Agent skills

### Issue tracker

Feature tickets and specs live as markdown under `.scratch/`. See `doc/agents/issue-tracker.md`.

### Triage labels

The five default triage labels, one string per role. See `doc/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `doc/adr/` at the repo root. See `doc/agents/domain.md`.

### Code review

Read before writing and when reviewing code. See `doc/agents/code-review.md`.

### Ticket box

An agent picks up, follows and finishes the app's tickets over the HTTPS API. See
`skills/ticketbox/SKILL.md`.
