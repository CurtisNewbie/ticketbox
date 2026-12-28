# 02: Interrupt Agent Chat response

**What to build:** A Stop control in the Agent Chat composer and an abort endpoint that stops the
running opencode turn of the chat's root session and active descendants without closing tmux,
cancelling Queued Messages, or clearing the composer. While working on desktop or mobile the user
sees the Stop icon; it disables during the request. Success keeps the transcript, returns status to
idle, leaves queued messages waiting and lets the next message continue the same session. Failures
use the existing chat error UI. Stopping an idle chat succeeds with `interrupted=false`.

**Blocked by:** 01 (Persist unsent Agent Chat drafts).

**Repo:** ticketbox

**Status:** done

- [x] `POST /ticket/agent-chats/messages/abort` takes `{sessionId}`, validates a known Agent Chat,
      interrupts active root and active descendants with `resume=false`, returns
      `{sessionId, interrupted}`, returns success `interrupted=false` with no interface call when
      nothing is active, and maps `VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`,
      `AGENT_SERVICE_UNAVAILABLE`, `AGENT_CHAT_FAILED`.
- [x] Stop never closes tmux, removes the chat/session, clears the composer, or cancels/modifies
      Queued Messages or other inbox items; Cancel Queued Message stays separate; queued messages do
      not auto-run after Stop.
- [x] UI shows an icon-only bordered Stop button with title/aria-label `Stop` in the composer action
      row only while session status is `working` on desktop and mobile; disabled in flight; success
      refreshes entry/messages so status returns idle with transcript intact; failure re-enables and
      shows the existing chat error row.
- [x] Backend fake-opencode tests cover active tree interrupt order/`resume=false`, idle false,
      queued inbox untouched, errors; frontend logic/markup tests cover visibility, disabled state,
      and controls; `doc/api.md` regenerated with the endpoint.
