**Status:** done

## Problem Statement

When the user sends a message in **Agent Chat** while the opencode agent is working, the message waits in the opencode session inbox as a **Queued Message**. Today the user can see it marked `QUEUED` in the transcript but cannot cancel it: the only way it disappears is after opencode delivers it to the agent (or outside ticketbox). A message sent by mistake — wrong text, wrong agent context, or no longer wanted — cannot be withdrawn while it is still queued, so the agent may still act on it.

## Solution

Each confirmed **Queued Message** in **Agent Chat** carries a visible `Cancel` button. Clicking it immediately cancels that message in the opencode session without a confirmation dialog. If the message was still queued, it disappears from the transcript after refresh and the user's text returns to the composer so it can be edited or resent. If the message was already delivered (or is no longer queued) by the time cancel runs, nothing is cancelled, the composer is unchanged and the transcript simply refreshes with no error. Images sent with a cancelled message are not restored; image placeholder tokens are removed from the restored text, and an image-only message restores nothing.

Only confirmed queued messages — entries opencode reports in its session inbox — can be cancelled. Optimistic pending bubbles shown before opencode confirms the send stay non-cancelable until reconciled. Cancelling does not create a confirmation dialog, an exception to the general UI rule that every state change is confirmed; the user chose immediate cancel because a queued message is easily resent if cancelled by mistake.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want a visible `Cancel` button on a confirmed **Queued Message**, so that I can withdraw a message sent by mistake while it is still queued.
2. As an Agent Chat user, I want the cancel action to take effect immediately without a confirmation dialog, so that withdrawing a queued message is a single click.
3. As an Agent Chat user, I want a cancelled **Queued Message** to disappear from the transcript after refresh, so that the transcript reflects what opencode will deliver.
4. As an Agent Chat user, I want the text of a cancelled **Queued Message** returned to the composer, so that I can edit the message and send it again.
5. As an Agent Chat user, I want an empty composer filled with the cancelled text, so that the common case needs no extra paste.
6. As an Agent Chat user, I want an existing unsent composer draft preserved and the cancelled text appended after it on a new line, so that cancelling a message never destroys what I had already typed.
7. As an Agent Chat user, I want `[imageN]` placeholder tokens removed from the restored text, so that the composer does not refer to images ticketbox cannot restore.
8. As an Agent Chat user, I want an image-only **Queued Message** to restore no text, so that the label `Images sent` never appears as composer text.
9. As an Agent Chat user, I want cancelling a message that was already delivered to cancel nothing and show no error, so that a delivery race feels like the message simply won the race.
10. As an Agent Chat user, I want the transcript to refresh after a cancel attempt that found the message no longer queued, so that the delivered message appears normally.
11. As an Agent Chat user, I want cancelling an already-delivered message to leave my composer draft untouched, so that no stale text is inserted after delivery.
12. As an Agent Chat user, I want the `Cancel` button only on confirmed **Queued Messages**, not on optimistic pending sends, so that I only cancel messages opencode has actually queued.
13. As an Agent Chat user, I want the `Cancel` button to disappear once a message is delivered or cancelled, so that I cannot act on a message that is no longer queued.
14. As an Agent Chat user, I want the `Cancel` button disabled while a cancel request is in flight, so that repeated clicks cannot send duplicate requests or interleave composer restores.
15. As an Agent Chat user, I want a cancel request error shown in the Agent Chat error row, so that I know cancellation failed and my queued message remains queued.
16. As an Agent Chat user, I want a failed cancel request not to change my composer, so that no text is restored unless the message was actually cancelled.
17. As an Agent Chat user, I want switching chats or closing the chat while a cancel request is in flight to ignore its result, so that no text lands in another chat's composer.
18. As an Agent Chat user, I want existing queued message display, optimistic pending sends, ordering, `QUEUED` badge and history paging to keep working unchanged, so that the cancel feature does not disturb queued-message behaviour.
19. As an Agent Chat user, I want opencode's `session.inbox.cancelled` event to keep refreshing the chat as it does today, so that another view's cancellation updates my transcript promptly.
20. As an Agent Chat user, I want cancelling a queued message while its chat has pending **Question Forms** to restore the text into the hidden composer so it is available once the composer returns, so that no cancellation is lost.
21. As a ticketbox developer, I want the cancel endpoint to verify the message was still in the opencode inbox before deleting and check recent message history after, so that a delivery racing the cancel is reported as not cancelled.
22. As a ticketbox developer, I want cancel failures to map to existing error codes and error handling, so that the UI shows the same failure pattern as other opencode-backed Agent Chat actions.
23. As a ticketbox developer, I want no database schema or configuration change, so that the backlog remains opencode's alone.

## Implementation Decisions

- Add one Agent Chat domain operation and one HTTP endpoint that cancel a queued opencode inbox message by session id and message id. The operation is owned by the spawn/Agent Chat domain layer and follows the existing opencode-backed Agent Chat request pattern (observe the Agent Chat session, read the opencode endpoint, call opencode, map errors to existing coded errors). The HTTP handler stays a thin decode-and-call wrapper.
- The cancel operation runs these steps in order: validate input; confirm the Agent Chat exists; read the opencode session inbox; find the item with the requested message id; if absent, return `cancelled: false` without calling opencode delete; if present, capture its payload text; send opencode's `DELETE /api/session/{sessionID}/inbox/{inboxID}`; then read the latest opencode message page and look for the message id; if present in history, return `cancelled: false` and empty text; otherwise return `cancelled: true` and the captured payload text.
- No lock, cache or local persistence is involved. opencode is the sole owner of queued state; ticketbox reads inbox and message history and issues the delete through its backend.
- The opencode inbox read failure aborts the cancel before any delete and returns the existing opencode service failure. An unexpected delete failure returns an error and restores nothing. If the post-delete history check fails, log a warning and return `cancelled: true` with the captured text, because the pre-check already confirmed the item was queued at cancel time.
- opencode's delete is a no-op returning success for an unavailable/already delivered item, so ticketbox never trusts the delete status alone to decide `cancelled`; the pre-check and post-check decide it.
- The response carries `sessionId`, `messageId`, `cancelled` and `text`. `text` is the raw opencode inbox payload text captured before deletion when `cancelled` is `true`; it is empty when `cancelled` is `false`. Placeholder stripping is a frontend display concern, using the existing placeholder-stripping helper.
- Render a `Cancel` button inside each confirmed **Queued Message** bubble. Optimistic pending sends are tagged as pending so the renderer omits the button for them. Delivered messages and pending **Question Forms** render unchanged.
- Clicking `Cancel` calls the cancel endpoint immediately with no confirmation dialog, disables cancel controls for that Agent Chat while the request is in flight, and ignores the response if the chat was closed or switched while pending.
- On `cancelled: true`, restore text to the composer first, then refresh the Agent Chat transcript. Restoring strips `[imageN]` tokens; if the remaining text is empty (image-only or only placeholders), the composer is left unchanged. If the composer is empty, set it to the restored text; otherwise keep the existing draft and append a newline followed by the restored text. Composer images and other composer state are untouched.
- On `cancelled: false`, change nothing in the composer, refresh the Agent Chat transcript and show no error.
- On an error response, show the server's message in the existing Agent Chat error row, do not restore text, and leave the queued message until a later refresh reports it gone.
- No confirmation dialog is added for this action by explicit user decision; all other existing confirm/no-confirm patterns stay as they are.
- Existing queued-message refresh, `session.inbox.cancelled` event handling, deduplication and history paging remain unchanged; after cancel the frontend refreshes through the existing Agent Chat load path rather than patching queue state locally.
- No database schema, migration, configuration key or background job is added. Ticketbox still never edits the opencode inbox except this explicit user-initiated cancel.

## Testing Decisions

Good tests verify observable behaviour at public seams: HTTP request/response contracts for the cancel endpoint, and user-visible Agent Chat logic/DOM behaviour for the button, composer restore, silent no-op and error display. They must not assert private helpers or internal call ordering beyond what the external contract requires.

Pre-agreed seams:

1. **Ticketbox HTTP API seam** — `POST /ticket/agent-chats/messages/cancel` against the web test router with a fake opencode service that records requests. Covers: input validation and `msg_` prefix rule; unknown Agent Chat; still-queued item returning `cancelled: true` with payload text and issuing `DELETE /api/session/{id}/inbox/{messageId}`; item already absent returning `cancelled: false` with no delete; delivery race where the inbox still lists the item but history now contains it returning `cancelled: false`; image-only item returning empty text; opencode inbox/delete/history failure mapping; existing error codes for service unavailable, session not found, invalid id and unexpected status. Prior art: existing web Agent Chat message and form tests with the fake opencode service.
2. **Frontend logic seam** — pure Agent Chat logic tested in Node (restore composition with empty/non-empty composer, placeholder stripping, image-only empty restore, tagging confirmed queued vs pending sends for cancelability). Prior art: existing queued-message and pending-send logic tests.
3. **Frontend Agent Chat DOM harness seam** — the existing embedded-function harness renders queued bubbles: `Cancel` appears only on confirmed queued messages and not on optimistic pending sends or normal history; clicking sends the cancel request once and disables controls while pending; `cancelled: true` restores composer text and refreshes; `cancelled: false` leaves composer unchanged, refreshes and shows no error; error shows the Agent Chat error row and leaves composer unchanged; stale response after chat switch is ignored. Prior art: existing Agent Chat message-render harness tests.

A browser check is not required unless the DOM harness cannot settle button placement or layout; existing DOM harnesses cover this change.

## Required Skills

- `miso` — required by the repo's `AGENTS.md`; load before backend handler/domain code and tests.

## Acceptance Criteria

- [x] Confirmed **Queued Message** bubbles in Agent Chat show a visible `Cancel` button; optimistic pending sends and delivered messages show none.
- [x] Clicking `Cancel` sends one cancel request immediately with no confirmation dialog and disables cancel controls while it is in flight.
- [x] A message still queued in opencode is cancelled; its bubble disappears after refresh; no error is shown.
- [x] Cancelled text returns to the composer: empty composer is filled, non-empty composer keeps its draft and appends the restored text on a new line, placeholders are stripped, image-only restores nothing.
- [x] A message already delivered or absent is not cancelled, composer is unchanged, transcript refreshes and no error is shown.
- [x] Cancel errors show in the Agent Chat error row and leave composer and queued state unchanged.
- [x] A response arriving after the chat was switched or closed is ignored.
- [x] The cancel endpoint exposes `sessionId`, `messageId`, `cancelled`, `text`; validates blank session/message id and non-`msg_` message id; maps opencode failures to existing error codes; verifies inbox before delete and history after.
- [x] No database schema, config key, or background job changes.
- [x] Existing queued display, pending sends, history paging and inbox event refresh remain unchanged; Go and frontend tests pass, and the final gate passes `./scripts/check.sh`.

## Out of Scope

- Cancelling optimistic pending sends before opencode confirms the inbox item.
- Cancelling non-user inbox items, promoting or reordering inbox items, or changing inbox delivery mode.
- Restoring cancelled Agent Chat Images.
- A confirmation dialog for cancel.
- Database tables, migrations, configuration keys, or background jobs.
- Changing Agent Chat list rows, unread counts, session status, or the shipped queued-message display contract beyond adding cancelability.

## Further Notes

- The shipped queued-message spec (`.scratch/20261225-0017-agent-chat-queued-message/spec.md`) is frozen and declares the inbox read-only. This change gets its own record and deliberately narrows that constraint for the user-initiated cancel action only.
- Installed opencode v2.6.4 provides `DELETE /api/session/{sessionID}/inbox/{inboxID}` with 204 success, including a no-op 204 for an unavailable/already delivered item; it also provides `session.inbox.cancelled` events already handled by ticketbox's event subscriber.
- Ticketbox never stores queued messages or their images; queued display and cancel semantics come from opencode state on each load.

## Contracts

### Data

No database tables or columns change. Ticketbox stores no queued-message rows.

Cancel request body:

| Field | Type | Required | Notes |
|---|---|---|---|
| `sessionId` | string | yes | Trimmed; blank is `VALIDATION_FAILED`; must name an existing Agent Chat session |
| `messageId` | string | yes | Trimmed; blank or not starting with `msg_` is `VALIDATION_FAILED`; identifies one opencode inbox item |

Cancel response body:

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | string | always | The requested trimmed session id |
| `messageId` | string | always | The requested trimmed message id |
| `cancelled` | boolean | always | `true` only when the item was still in the opencode inbox before delete and absent from recent message history after delete |
| `text` | string | always | Raw opencode inbox payload text captured before delete when `cancelled` is `true`; empty string otherwise |

Opencode inbox item fields used: `id` (message id), `type` (only `user` items count as **Queued Message**s), `payload.text` (restorable text), `payload.files` (presence only, for image-only handling).

Cardinality guarantee: opencode holds at most one inbox item per `(sessionId, messageId)` and at most one delivered message per `(sessionId, messageId)`; ticketbox holds none locally and never needs duplicate handling beyond finding that single item.

### Interfaces

`POST /ticket/agent-chats/messages/cancel` — requires an existing Agent Chat session and proxies cancellation of one still-queued opencode user inbox item.

Failure codes:

| Condition | Code |
|---|---|
| blank `sessionId`/`messageId`, non-`msg_` `messageId`, malformed request | `VALIDATION_FAILED` |
| Agent Chat session not found locally | `AGENT_CHAT_NOT_FOUND` |
| opencode service unreachable, auth rejected, or inbox read fails | `AGENT_SERVICE_UNAVAILABLE` |
| opencode session not found (404) | `AGENT_SESSION_NOT_FOUND` |
| opencode returns an unexpected failure status for delete/history | `AGENT_CHAT_FAILED` |

Opencode boundary calls used by the backend: `GET /api/session/{sessionID}/inbox` (read), `DELETE /api/session/{sessionID}/inbox/{inboxID}` (cancel), `GET /api/session/{sessionID}/message` latest page (verify delivery). These are read/cancel-only calls owned by the backend; no other ticketbox layer calls them.

### Config

N/A — no new configuration keys; existing opencode endpoint resolution, auth and request timeout are reused.

## Invariants

- opencode is the sole source of truth for queued and delivered state; ticketbox creates no local queued-message record.
- Only confirmed queued user messages can be cancelled; delivered messages never change and optimistic pending sends are never offered cancel.
- A cancel response with `cancelled: false` never changes the composer.
- Restored composer text never destroys an existing draft.
- Ticketbox never strips or reconstructs image data; only text returns to the composer.
- Existing queued-message ordering, deduplication with history, and `QUEUED` badge rendering stay unchanged.

## States and failure

A **Queued Message** is `queued` while present in the opencode inbox's user items and not in message history; `delivered` once in message history; `cancelled` once removed from the inbox without appearing in history. Delivered and cancelled are terminal for that message.

Cancel request outcome:

1. Item absent from inbox before delete → `cancelled: false`, no delete sent.
2. Item present before delete, absent from history after delete → `cancelled: true`, restore text, refresh.
3. Item present before delete, present in history after delete (delivery raced the cancel) → `cancelled: false`, no restore, refresh silently.
4. Validation, session-not-found, service/auth/inbox-read/delete errors → error response, UI error row, no restore.
5. Post-delete history check error → warning logged, treated as `cancelled: true` with captured text.

There is no retry of cancel requests. The opencode delete is idempotent (no-op success when unavailable), and the pre-check prevents deleting an item that was not queued in ticketbox's view. UI degradation matches other Agent Chat actions: failures appear in the existing Agent Chat error row; a successful write refreshes Agent Chat from the server.

## Boundaries

- **opencode session API** — owned externally; ticketbox reads inbox and recent message history and issues one delete per user cancel request. Ordering guarantee: inbox read and text capture happen before delete; history verification happens after delete. No idempotency key beyond `messageId`; opencode treats an unavailable delete as a no-op. When opencode is down, ticketbox returns the existing service/session failure codes and the UI keeps the queued message with an error shown.
- **Agent Chat transcript** — ticketbox frontend reads the backend messages API and backend cancel response; it never calls opencode directly. Cancellation also emits opencode's existing `session.inbox.cancelled` event, which ticketbox's existing subscriber uses to refresh the chat; the direct response refresh and event refresh are both safe and idempotent.
