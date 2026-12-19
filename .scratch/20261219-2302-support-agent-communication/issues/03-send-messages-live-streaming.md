# 03: Send messages and live streaming

**What to build:** The chat composer sends trimmed text messages to the Agent Chat's opencode session with steer delivery and resume, reports send failures while keeping the typed text, and displays live assistant text as it streams. A background ticketbox subscriber holds one authenticated opencode event stream, reconnects after failures, relays root-session assistant text deltas and snapshot refresh signals over the existing ticket event stream, and refreshes clients after reconnect. Assistant Markdown updates live and finalizes when the response completes.

**Blocked by:** 02

**Repo:** ticketbox

**Status:** done

- [x] `POST /ticket/agent-chats/messages` validates the chat and text, sends the opencode prompt with `delivery: steer` and `resume: true`, returns the admitted message id, and maps service/session/send failures to the spec codes without automatic retry.
- [x] The composer sends on Enter, inserts a newline on Shift+Enter, respects IME composition, disables while unavailable or sending, and keeps the text when a send fails.
- [x] The background opencode event subscriber discovers the service, authenticates, reconnects with bounded backoff after disconnect or overflow, and tolerates opencode being unavailable at startup.
- [x] Ticketbox SSE relays `agent-chat` events: live root-session text deltas as `delta` and snapshot/form refresh signals as `refresh`, preserving the existing local/remote session gate.
- [x] Open chat appends streamed assistant text live with Markdown rendering, finalizes on response end, refreshes the snapshot after completion/execution changes/reconnect, and ignores events for other sessions.
- [x] Backend API/event-subscriber tests using fake opencode HTTP/SSE and ticketbox SSE, frontend logic tests and `./scripts/check.sh` pass.
