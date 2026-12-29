**Status:** done

## Problem Statement

Agent Chat supports `/compact` and the opencode session's registered Commands, but a user cannot undo
the latest turn the way the OpenCode TUI can. Typing `/undo` or `/redo` is routed to OpenCode's
command API, which has no such registered command, and fails with `AGENT_COMMAND_NOT_FOUND`. The
latest user prompt and the agent's reply stay in the transcript, and the agent's file changes stay in
the working tree, with no way to reverse them from Ticketbox.

## Solution

Add two Ticketbox-local **Commands** to Agent Chat: `/undo` and `/redo`, roughly consistent with the
OpenCode TUI's undo/redo behaviour.

`/undo` stops a running turn, then reverts the latest user message before any active revert boundary
and restores file changes made after it. Reverted messages are hidden from the transcript and a
revert card appears at the boundary instead, showing how many messages were reverted, the reverted
files with addition/deletion counts, and a Restore button. The reverted user message's text and
images are put back into the composer for editing or resending.

`/redo` moves an active revert boundary forward to the next user message, or clears the revert when
no later user message exists, restoring messages and file changes accordingly. The revert card's
Restore button asks for confirmation and runs the same redo action. `/undo` and `/redo` appear in
slash-command autocomplete, add no message to the transcript, and are silent no-ops when there is
nothing to undo or redo.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want to type `/undo` to revert my latest prompt and the agent's response,
   so that I can back out a turn without leaving Ticketbox.
2. As an Agent Chat user, I want `/undo` to restore the file changes made after the reverted prompt,
   so that the working tree matches the state before that turn.
3. As an Agent Chat user, I want `/undo` to abort a running turn before reverting it, so that I do not
   have to stop the turn manually first.
4. As an Agent Chat user, I want the reverted prompt's text put back into the composer, so that I can
   edit and resend it without retyping.
5. As an Agent Chat user, I want the reverted prompt's images put back into the composer as staged
   Agent Chat Images, so that image-bearing prompts can be retried without re-uploading.
6. As an Agent Chat user, I want reverted messages hidden from the transcript, so that the chat reads
   as if the reverted turns did not happen.
7. As an Agent Chat user, I want a revert card at the boundary showing how many messages were
   reverted, so that I can see that an undo is active and where it landed.
8. As an Agent Chat user, I want the revert card to list the reverted files with addition and deletion
   counts, so that I can review what file changes the undo restored.
9. As an Agent Chat user, I want a Restore button on the revert card that asks for confirmation, so
   that I do not restore messages and files accidentally.
10. As an Agent Chat user, I want to type `/redo` to move the revert boundary forward to the next user
    message or clear it when none exists, so that I can step redo like the OpenCode TUI.
11. As an Agent Chat user, I want `/undo` to stack with an active revert by moving the boundary one
    user turn earlier, so that I can undo several turns in a row.
12. As an Agent Chat user, I want `/redo` to move the boundary to the next user message when one
    exists after it, so that redo restores one undone turn at a time.
13. As an Agent Chat user, I want `/redo` to clear the revert and restore all messages and original
    file changes when no later user message exists, so that the last redo fully restores the session.
14. As an Agent Chat user, I want sending `/undo` or `/redo` to add no message to the transcript,
    matching the OpenCode TUI, so that the transcript only contains prompts, replies and cards.
15. As an Agent Chat user, I want `/undo` with no user message and `/redo` with no active revert to
    succeed as a silent no-op, so that repeated or misplaced commands do not show errors.
16. As an Agent Chat user, I want `/undo` and `/redo` to appear in slash-command autocomplete
    alongside `/compact` and OpenCode's registered commands, so that they are discoverable by typing
    `/`.
17. As an Agent Chat user, I want `/undo` and `/redo` sent with staged images to remain ordinary
    prompt sends, so that existing image-bearing message behaviour is unchanged.
18. As an Agent Chat user, I want `/undo` with arguments to keep the existing OpenCode command routing
    and error behaviour, so that the local command only handles the bare `/undo` command.
19. As an Agent Chat user, I want the revert state, card and hidden transcript to survive reload and
    reopening the chat, so that undo is not lost on refresh.
20. As an Agent Chat user, I want the revert card to render unchanged after loading older history,
    so that paging the transcript keeps the boundary correct.
21. As an Agent Chat user, I want message-derived UI such as suggested replies, previous-user
    navigation, jump/latest and the interrupted marker to ignore reverted messages, so that hidden
    turns do not drive the visible chat.
22. As an Agent Chat user, I want sending a new prompt, `/compact` or another Command while a revert
    is active to commit the revert first, so that new activity starts after the boundary instead of
    being hidden under it.
23. As an Agent Chat user, I want a failed `/undo` or `/redo` to show the existing send error row
    and keep the composer text, so that error handling and retry match other Commands.
24. As an Agent Chat user, I want a failed prompt restoration after a successful undo not to lose the
    revert, so that the transcript and file changes stay consistent.
25. As a remote ticketbox user, I want `/undo` and `/redo` available through the existing Agent Chat
    send endpoint, so that remote sessions work like the local app.
26. As a ticketbox developer, I want the backend to use OpenCode's V2 session revert and message APIs
    with the existing service discovery and Basic auth, so that the OpenCode password never reaches
    the browser.
27. As a ticketbox developer, I want the Agent Chat messages response to carry the session revert
    state and file summary, so that the frontend renders the card from one request without extra
    OpenCode calls.
28. As a ticketbox developer, I want the command list, send routing, revert API calls and message
    response covered by Go tests through the existing HTTP and fake OpenCode seams, so that the
    contract stays pinned.
29. As a ticketbox developer, I want revert visibility, card data, composer restoration and the
    Restore confirmation covered by the existing frontend logic and embedded-script tests, so that a
    later chat change cannot regress undo/redo.
30. As a ticketbox maintainer, I want no database schema, migration or configuration change, so that
    undo/redo remains backed by OpenCode session state and unbound Ticket Images only.

## Implementation Decisions

- **Command names and routing.** The local Commands are `undo` and `redo`. Only text-only messages
  with a leading `/undo` or `/redo` and no arguments are handled locally; trailing whitespace is
  trimmed by existing send validation. A Command carrying Agent Chat Images stays a plain prompt
  send, and a Command with arguments keeps the existing OpenCode command routing. Both commands are
  added to the merged Agent Chat command list returned to the frontend, alongside `compact`, with
  local definitions winning name deduplication and the list staying sorted case-insensitively.
- **OpenCode API surface.** Ticketbox uses the installed OpenCode V2 API with existing service-file
  discovery, Basic auth username `opencode`, existing request timeout and existing location-recovery
  wrapper. It reads the session with `GET /api/session/{sessionID}` to obtain the optional revert
  state, reads session messages through the existing paginated `/api/session/{sessionID}/message`
  flow, stages a revert with `POST /api/session/{sessionID}/revert/stage` carrying
  `{messageID}` (file restore enabled by default), clears a revert with
  `DELETE /api/session/{sessionID}/revert`, commits a revert with
  `POST /api/session/{sessionID}/revert/commit`, and interrupts a busy session through the existing
  interrupt path. The stage response's revert state is returned with `messageID`, optional `partID`,
  optional `snapshot`, and optional `files`.
- **Undo boundary selection.** Without an active revert, `/undo` selects the newest user message in
  the session's OpenCode messages. With an active revert boundary, `/undo` selects the newest user
  message that appears before the boundary, matching TUI stacking. Ticketbox-owned local Command
  messages (for example `/compact`) are not OpenCode user messages and are never chosen as undo
  targets. When no user message qualifies, `/undo` is a silent no-op.
- **Undo execution order.** The backend validates and observes the Agent Chat, reads the session
  state and messages, selects the target user message, interrupts active session execution when the
  session is active, copies the target message's image attachments into unbound Ticket Images
  (decoded from OpenCode file parts, at most the per-message image cap), stages the revert, and
  returns the restored prompt. If the target has no images, no Ticket Images are created. If the
  stage call fails after copies were created, the unbound images are left to the existing unbound
  Ticket Image retention sweep; the undo fails with the existing agent send error handling.
- **Undo response.** A successful `/undo` that reverts a turn returns the existing send response
  fields plus an optional `restored` object with `text` (the target user message's raw prompt text,
  which may be empty for an image-only message) and `images` (non-null ordered array of unbound
  Ticket Image metadata in the existing Ticket Image shape). Silent no-op `/undo` and `/redo` omit
  `restored` and return only the session identity. `restored` is absent for every other Command or
  prompt send.
- **Redo execution.** When no revert is active, `/redo` is a silent no-op without reading session
  messages. When a revert boundary exists, the backend finds the earliest user message after the
  boundary in session order. If one exists, `/redo` stages the revert at that message (files
  restored per OpenCode stage behavior); if none exists, `/redo` clears the revert, restoring the
  original file snapshot. If the boundary message is absent from the fetched session messages,
  `/redo` fails with the agent send failure code instead of clearing the revert. `/redo` never
  restores prompt text or images into the composer.
- **Commit before new activity.** Before delivering a prompt, `/compact`, or any other OpenCode
  Command while the session has an active revert, the backend commits the staged revert so reverted
  messages are permanently removed and the revert state clears before the new activity is delivered.
  A commit failure fails the send before the new activity is delivered. `/undo` and `/redo` do not
  commit.
- **Messages response contract.** Agent Chat history gains a top-level `revert` field, always
  present: `null` when no revert is active, otherwise an object with `messageId` and a non-null
  `files` array. Each file entry carries `file`, `additions` and `deletions` in OpenCode's order with
  OpenCode's values; patch text, status and snapshot identifiers are not sent to the browser.
- **Transcript rendering.** The frontend keeps the revert state from the messages response. Messages
  at and after the revert boundary in merged transcript order are hidden, and a revert card is
  placed after the last visible message. The card shows the count of hidden user-role messages
  followed by `message reverted` or `messages reverted`, the text `/redo to restore`, and each
  reverted file as its path with `+additions` when positive and `-deletions` when positive. A Restore
  button on the card asks with title `Confirm Redo` and message `Are you sure you want to restore the
  reverted messages?` before sending `/redo`. The card and hidden region survive reload, reopen and
  older-page loading. Suggested replies, previous-user navigation, jump/latest state and the
  interrupted marker operate on visible messages only; the interrupted marker is hidden while a
  revert is active because the interrupted latest turn lies after the boundary.
- **Composer restoration.** On a successful `/undo` whose send response carries `restored`, the
  frontend replaces the composer text with `restored.text`, stages `restored.images` as Agent Chat
  Images through the existing staged-image flow (including the existing image cap), saves the Agent
  Chat Draft, and leaves the composer ready to edit or send. Without `restored`, the existing send
  success behavior clears the composer and staged images. On send failure, existing error handling
  keeps the typed Command in the composer and shows the send error row. Images are restored as new
  unbound Ticket Images; original prompt attachments that are not images are not restored.
- **Failure mapping.** Blank session id and malformed input keep the existing send validation codes.
  Unknown Agent Chat keeps `AGENT_CHAT_NOT_FOUND`. Missing service file, network failure or OpenCode
  401 keeps `AGENT_SERVICE_UNAVAILABLE`. OpenCode 404 session/location errors keep the existing
  session/location not-found mapping and location-recovery behavior. OpenCode stage `MessageNotFound`
  404, stage/clear/commit 409 busy, other non-success statuses, malformed responses and decode
  failures map to the existing agent send failure code. An active revert boundary message absent
  from the fetched session messages also maps to the agent send failure code. A failed `/undo`
  leaves no local transcript message; a failed prompt restoration after stage success still returns
  the successful undo.
- **Glossary.** The glossary updates **Command** to cover the local `/undo` and `/redo` Revert
  commands and adds a **Revert** term for the OpenCode session revert boundary, its hidden messages
  and its revert card. No ADR is needed.

## Testing Decisions

- Good tests assert external behaviour at existing seams: HTTP request/response contracts through
  the ticketbox web handler with the fake OpenCode HTTP service and temporary SQLite, pure frontend
  logic functions in the shared Node logic module, and embedded frontend DOM behaviour in the
  existing Node harness. They must not assert private helper names or implementation details, and
  must fail if the behaviour is reverted.
- Backend tests extend the existing fake OpenCode server pattern to cover: command list containing
  `compact`, `redo` and `undo`; `/undo` selecting the newest user message, stacking before an active
  boundary, interrupting an active session, staging without `files:false`, copying image attachments
  into unbound Ticket Images and returning `restored`; silent no-op when no user message exists;
  `/redo` staging at the next user message and clearing when none exists; silent no-op with no
  active revert; commit-before-send for normal prompts, `/compact` and other commands; image-bearing
  `/undo` staying a plain prompt send; args keeping command routing; failure mapping for service,
  session/location, message-not-found, busy and decode failures; and the messages response `revert`
  field for active and inactive sessions.
- Frontend logic tests cover: messages response parsing of `revert`; computing visible messages,
  hidden user-message count, revert file rows and boundary placement; no-op and failure restore
  states; composer restoration result handling with and without `restored`; command list parsing;
  and card/restore labels. Embedded harness tests cover: rendering the revert card with count and
  file counts, hiding reverted messages, suggested replies ignoring hidden messages, Restore button
  confirmation and `/redo` send, `/undo` success restoring text and staged images into the composer,
  silent no-op behavior, reload/reopen from a messages response with revert, and paging older
  history with an active revert.
- Run the repo's existing check script as the final gate; it covers Go tests, frontend Node tests,
  embedded frontend syntax, input attributes, status tone contrast, generated API/doc drift and the
  pre-commit hook.

## Required Skills

None — `AGENTS.md` already requires `miso` at the start of every ticketbox task; the lane adds
`tdd` and `code-review`.

## Acceptance Criteria

- [x] `/undo` and `/redo` appear in Agent Chat Command autocomplete alongside `/compact` and
      OpenCode's registered commands.
- [x] A text-only bare `/undo` aborts an active session, stages a revert at the latest qualifying
      user message (stacking before an active boundary), restores its file changes, and returns the
      reverted prompt's text and image metadata without adding a transcript message.
- [x] Reverted messages are hidden from the Agent Chat transcript and a revert card appears at the
      boundary with the reverted message count, reverted file paths with addition/deletion counts,
      `/redo to restore` text, and a Restore button that confirms `Confirm Redo` before running
      `/redo`.
- [x] A successful `/undo` restores the reverted prompt's text and images into the composer; an
      image-only prompt restores as staged images with empty text.
- [x] `/redo` moves an active revert boundary to the next user message or clears the revert when no
      later user message exists; `/undo` and `/redo` are silent no-ops when there is nothing to do.
- [x] Sending a prompt, `/compact` or another Command while a revert is active commits the revert
      before delivering; `/undo` and `/redo` with images or arguments keep existing routing.
- [x] The Agent Chat messages response includes a non-null `revert` object with `messageId` and
      `files` entries (`file`, `additions`, `deletions`) while a revert is active and `null`
      otherwise, surviving reload and older-page loading.
- [x] Message-derived chat UI (suggested replies, previous-user navigation, jump/latest,
      interrupted marker) ignores reverted messages.
- [x] Backend and frontend tests cover the above and fail if reverted; `./scripts/check.sh` passes;
      no database schema, configuration or ADR changes are added.

## Out of Scope

- `/unrevert`, `/abort`, or interactive message-level revert selection dialogs.
- Reverting across an OpenCode location switch beyond OpenCode's own behavior.
- Restoring non-image prompt attachments or OpenCode part-level (`partID`) reverts.
- Rendering reverted messages dimmed or struck through; they stay hidden.
- Per-file diff previews inside the revert card; only paths and addition/deletion counts are shown.
- Changes to `/compact`, other Commands, Agent Chat Diff, or Ticketbox Ticket lifecycle.
- Changes to OpenCode itself or version-gating beyond the V2 API responses.

## Further Notes

- Ticket `201MB09D8ZSKSDTSTYX2QKJFVQY` is titled `support /revert`; the user clarified it was a typo
  for `/undo` (with `/redo` to restore/move the revert boundary), matching the OpenCode TUI.
- Verified against local OpenCode `2.6.4` V2 API: `GET /api/session/{sessionID}` exposes
  `Session.Info.revert` with `messageID`, optional `partID`, optional `snapshot` and optional
  `files` (`FileDiff.Info` entries with `file`, `patch`, `additions`, `deletions`, `status`);
  `POST /api/session/{sessionID}/revert/stage` returns the staged revert; `DELETE
  /api/session/{sessionID}/revert` clears it; `POST /api/session/{sessionID}/revert/commit` commits
  it. Stage, clear and commit can return 409 `SessionBusyError` and 404
  `SessionNotFoundError`/`LocationNotFoundError`; stage can also return 404 `MessageNotFoundError`.
- OpenCode TUI consistency reference: TUI `/undo` aborts a running session, picks the last user
  message before any revert boundary, calls revert, hides messages from the boundary onward, shows a
  card with `<n> message reverted`, `/redo to restore` and file counts, and restores the prompt text
  and files; TUI `/redo` moves the boundary to the next later user message or clears the revert
  (`unrevert`). Ticketbox adapts this to its V2 API and composer image staging.
- Prior art: Agent Chat `/compact` Command echo and autocomplete specs, Agent Chat Diff's V2
  OpenCode client and fake-server tests, and Agent Chat image handling.

## Contracts

### Data

No SQLite table, column, index or migration changes. Ticketbox stores no undo/redo state locally;
the active revert is read from OpenCode on each messages request. Local Command messages are not
written for `/undo` or `/redo`; `/compact` Command messages keep their existing storage and
placement.

Cardinality: one OpenCode session has at most one active revert state (`null` or one object);
a revert state has one `messageId` and many file entries (possibly zero, normalized to an array);
restored prompt images create one unbound Ticket Image row per image per successful undo (up to the
existing 20-image per-message cap), each swept by the existing unbound-image retention rule if not
staged, sent or discarded.

Messages response `data` additions:

| Field | Type | Presence | Rule |
|---|---|---|---|
| `revert` | object or null | always | `null` when OpenCode session has no active revert; otherwise the revert summary |
| `revert.messageId` | string | when `revert` non-null | OpenCode user message id that is the revert boundary |
| `revert.files` | array | when `revert` non-null | Always non-null; OpenCode revert files in returned order; `[]` when OpenCode omits files |

`revert.files[]` entry:

| Field | Type | Presence | Rule |
|---|---|---|---|
| `file` | string | always | Worktree-root-relative path as returned by OpenCode |
| `additions` | integer | always | Non-negative addition count |
| `deletions` | integer | always | Non-negative deletion count |

Send response `data` addition for a reverting `/undo`:

| Field | Type | Presence | Rule |
|---|---|---|---|
| `restored` | object | only when `/undo` reverted a turn | Absent for no-op `/undo`, `/redo`, prompts and other Commands |
| `restored.text` | string | when `restored` present | Target user message's raw prompt text; may be empty for an image-only message |
| `restored.images` | array | when `restored` present | Always non-null; unbound Ticket Image metadata (`id`, `filename`, `contentType`, `size`, `url`) in message order, at most 20 |

### Interfaces

Agent Chat send (`POST /ticket/agent-chats/messages`) keeps its request shape, existence checks,
image handling and response envelope. Text-only bare `/undo` and `/redo` route to the local
handling; image-bearing or argument-bearing messages keep existing routing. `/undo` returns
`{sessionId}` plus `restored` when it reverted a user message, or `{sessionId}` for a silent no-op;
`/redo` returns `{sessionId}`.

Agent Chat command list (`GET /ticket/agent-chats/commands`) always includes local `compact`, `redo`
and `undo` entries (local definitions win name deduplication), merged with OpenCode's registered
commands and sorted case-insensitively by name.

Agent Chat messages (`GET /ticket/agent-chats/messages`) gains the always-present `revert` field
above; existing fields are unchanged.

OpenCode calls, with existing service discovery, Basic auth and request timeout:
- `GET /api/session/{sessionID}` to read `data.revert` and session identity/location.
- `GET /api/session/{sessionID}/message` (paginated as needed) to select user-message boundaries and
  read the reverted prompt's text and files.
- `POST /api/session/{sessionID}/revert/stage` with JSON `{messageID}` and no `files` field (default
  file restore) for undo and redo staging; expects 200 with `{data: revert}`.
- `DELETE /api/session/{sessionID}/revert` to clear a revert; expects 204.
- `POST /api/session/{sessionID}/revert/commit` to commit a revert before new activity; expects 204.
- Existing interrupt path to stop a running Agent Chat turn before undo.

Failure codes:

| Code | Condition |
|---|---|
| `VALIDATION_FAILED` | Blank or malformed session id/message input handled by existing send validation |
| `AGENT_CHAT_NOT_FOUND` | Session is not a known/observed Agent Chat |
| `AGENT_SERVICE_UNAVAILABLE` | OpenCode `service.json` missing/invalid, connection fails, or OpenCode returns 401 |
| `AGENT_SESSION_NOT_FOUND` | OpenCode returns 404 `SessionNotFoundError` |
| `AGENT_SESSION_LOCATION_NOT_FOUND` | OpenCode returns 404 `LocationNotFoundError` (existing location recovery still applies) |
| `AGENT_SEND_FAILED` | OpenCode revert stage/clear/commit returns 404 `MessageNotFoundError`, 409 busy, other non-success status, malformed response or decode failure; also prompt/interrupt/commit failure before new activity |

### Config

N/A — no new configuration key, default or knob. Existing OpenCode service discovery, Basic auth,
request timeout and Agent Chat image limits are reused.

## Invariants

- The OpenCode password never appears in any Ticketbox API response or frontend payload.
- One OpenCode session has at most one active revert boundary; Ticketbox does not persist a separate
  revert copy.
- `/undo` and `/redo` add no transcript message and write no local Command record.
- Reverted messages (at and after the boundary) are never rendered in the transcript or used by
  message-derived UI; the revert card renders at the end of the visible prefix.
- A successful `/undo` with a target user message restores file changes and returns both prompt text
  (possibly empty) and all restorable staged images (up to the image cap).
- A silent no-op `/undo` or `/redo` changes no OpenCode state, no Ticket Image rows and no composer
  values (other than clearing the sent Command text through normal send success behavior).
- Existing Agent Chat send, command, message, image and autocomplete behavior stays unchanged except
  for the additions above.
- No database schema, migration or configuration change is introduced.

## States and failure

Agent Chat revert view states: no revert (`revert: null`, messages render normally); active revert
(card at boundary, reverted messages hidden, composer independent); stale/absent boundary in loaded
page (messages after boundary hidden until boundary page loads; no card until boundary is visible or
a fallback boundary summary renders without message count). Restore confirmation states: idle,
confirming (`Confirm Redo`), sending redo (composer controls follow existing sending lock), error
shown in existing send error row.

Backend `/undo` flow: validate and observe Agent Chat → read OpenCode endpoint → within existing
location recovery read session and messages → select boundary → if none, return no-op → interrupt
when session active → copy target images into unbound Ticket Images → stage revert → return send
result with restored prompt. Stage failure after image copies leaves the unbound images to the
existing sweep. Revert state is read from OpenCode for the messages response.

Backend `/redo` flow: validate/observe → read endpoint → within location recovery read session and
messages → if no active revert, return no-op → select earliest user message after boundary → stage
at it if one exists, else clear revert → return session identity.

Backend send-before-activity flow: validate/observe → read endpoint → within location recovery if
session has active revert and the message is not bare `/undo`/`/redo`, commit revert (failure fails
the send before delivery) → then deliver the prompt, compact or command exactly as today.

Retry boundary: a failed `/undo` or `/redo` leaves the OpenCode state unchanged when the failure is
before stage/clear; when stage itself fails partially the unbound image copies are abandoned for the
sweep. The frontend keeps the typed Command in the composer on failure and shows the existing send
error message.

## Boundaries

- **OpenCode session and message API**: Ticketbox reads session revert state and messages, stages,
  clears and commits reverts, and interrupts active sessions through OpenCode V2 routes using
  service-file discovery and Basic auth. OpenCode owns revert boundaries, snapshots, file changes,
  message ordering, message ids and file lists; Ticketbox never writes to OpenCode message rows
  directly. Stage/clear/commit are not idempotent across concurrent session activity; the existing
  location-recovery wrapper and busy/404/401 mapping apply. When OpenCode is down, Ticketbox returns
  the existing service-unavailable or send-failure codes.
- **OpenCode message ordering**: User-message boundary selection follows OpenCode's returned message
  order; local Ticketbox Command records are excluded from boundary selection and are hidden with the
  reverted region when their merged position is at or after the boundary.
- **Ticketbox Agent Chat storage**: Ticketbox writes no revert state; it only reads existing Agent
  Chat observation and message/command storage. Restored image copies create unbound Ticket Image
  rows through the existing Ticket Image lifecycle and are cleaned by the existing unbound sweep if
  never staged, sent or discarded.
- **Browser**: The backend returns the normalized revert summary and restored prompt metadata; the
  browser owns transcript filtering, card rendering, confirmation, composer restoration, draft
  persistence and error display. No OpenCode password or endpoint reaches the browser.
- **Remote access**: `/undo` and `/redo` ride the existing Agent Chat send and messages endpoints,
  so existing local/remote access rules apply unchanged; no new local-only exclusion is added.
