# Frontend verification

How to exercise an embedded frontend diff in a browser against isolated data.

## Isolated process

- Pick free ports for the backend, browser proxy, and any fake opencode service. Concurrent runs share
  the machine, so 17788 can already be taken.
- Build first (`go build -o <tmp>/ticketbox .`), create `<tmp>/tmux`, then run
  `HOME=<tmp> MISO_SERVER_PORT=<free-port> MISO_TICKETBOX_OPEN_URL=false TMUX_TMPDIR=<tmp>/tmux <tmp>/ticketbox`.
  The SQLite file is `<tmp>/.ticketbox/ticketbox.db`. For tmux commands, run
  `unset TMUX TMUX_PANE; export TMUX_TMPDIR=<tmp>/tmux` in the shell that creates and cleans up
  sessions; when opencode runs inside tmux, its shell inherits `TMUX` and tmux prefers `TMUX` over
  `TMUX_TMPDIR`, so the commands would otherwise hit the user's real tmux server.
- Seed tickets, comments, Home Options, and other API-owned rows over
  `curl -sk https://127.0.0.1:<free-port>/...`.
- When done, stop the backend, proxy, and fake opencode process, kill any tmux session you created
  with `tmux kill-session -t <name>` in a shell where `unset TMUX TMUX_PANE; export TMUX_TMPDIR=<tmp>/tmux` ran
  (never `tmux kill-server` on the shared server), close your browser tab, and delete `<tmp>`.

## Self-signed HTTPS in browse

The backend always serves HTTPS with a generated self-signed certificate, so `browse` navigation fails
with `ERR_CERT_AUTHORITY_INVALID`. Run a small local HTTP-to-HTTPS proxy with `rejectUnauthorized:
false` and open its HTTP URL in the browser; keep the same origin for frontend and API requests. A
minimal Node proxy:

```js
const http = require('node:http');
const https = require('node:https');
const backendPort = Number(process.env.BACKEND_PORT);
const proxyPort = Number(process.env.PROXY_PORT);
http.createServer((req, res) => {
  const upstream = https.request({
    host: '127.0.0.1', port: backendPort, method: req.method, path: req.url,
    headers: { ...req.headers, host: '127.0.0.1:' + backendPort },
    rejectUnauthorized: false,
  }, (upRes) => {
    res.writeHead(upRes.statusCode || 502, upRes.headers);
    upRes.pipe(res);
  });
  upstream.on('error', (err) => {
    if (!res.headersSent) res.writeHead(502, { 'Content-Type': 'text/plain' });
    res.end(String(err));
  });
  req.pipe(upstream);
}).listen(proxyPort, '127.0.0.1');
```

Use `browse` `emulate` for a desktop viewport and a narrow `390x844` mobile viewport; check
`document.documentElement.scrollWidth === window.innerWidth` for horizontal overflow.

## Agent Chat states

A browser check of drafts, Stop, Question Forms, or Permission Requests needs opencode responses and
a seeded row:

- Write `<tmp>/.local/state/opencode/service.json` with `{"url":"http://127.0.0.1:<fake-port>","password":"<secret>"}`;
  requests use Basic auth `opencode:<secret>`.
- The fake opencode server needs `GET /api/info` (`{}`), `GET /api/session` (`{data:[...]}` with `id`,
  `parentID`, `title`, `location.directory`, `time.updated`), `GET /api/session/{id}`, `GET
  /api/session/active` (`{data:{<id>:{}}}`), `GET /api/form?location[directory]=...`, `GET
  /api/permission/request?location[directory]=...`, `GET /api/command`, `GET
  /api/session/{id}/message`, `GET /api/session/{id}/inbox`, `POST /api/session/{id}/interrupt?resume=true`
  (`{interrupted:boolean}`), `POST /api/session/{id}/permission/{requestId}/reply` (`204`), and a
  persistent `GET /api/event` SSE stream. A `404` for `GET
  /api/experimental/session/{id}/context/usage` is normal.
- Insert `agent_chat` rows into `<tmp>/.ticketbox/ticketbox.db`: `record_id` (27 chars), `session_id`,
  `agent='opencode'`, `unread`, `home`, `tmux_session`, `tmux_window_id`, `tmux_window_name`,
  `created_at`. After `unset TMUX TMUX_PANE`, create `<tmp>/tmux`, export `TMUX_TMPDIR=<tmp>/tmux` and
  create a real tmux window in that isolated server (`tmux new-session -d -s <name> -n <window> 'sleep 600'`) and put
  its session/window id in the row, so the checker marks the chat `homeAttached`/`running` and
  exposes `sessionStatus`. Wait ~3 seconds for a checker cycle.
- Create Home Options with `POST /home-option/create` `{"name":"...","absolutePath":"<existing-dir>"}`.
- Status rules: an active session with no pending form/permission is `working`; a pending form or
  permission is `waiting` (even if active); otherwise `idle`. Interrupt removes the active entry;
  permission reply removes the request.

## Checks

- Drafts: type text, switch chats/Homes and reload; assert localStorage keys
  `ticketbox.agent-chat-draft.session.<sessionId>` and `ticketbox.agent-chat-draft.home.<home>` hold
  `{text, imageIds, images}`, restore into the right composer without leaking, and clear when empty.
- Stop: visible only while `working` on desktop and narrow layouts, disabled while the abort request
  is in flight, hidden after status returns `idle`, transcript and composer text preserved.
- Permissions: card pager `current / total`, message/action title, Action/Resource/Command/Description
  fields, all three actions disabled in flight with a pending label, card removed after reply,
  composer restored when no request remains.
