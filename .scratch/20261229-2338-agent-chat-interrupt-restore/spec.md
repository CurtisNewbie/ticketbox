# Agent Chat Interrupt Restore

**Status:** done

## Problem Statement

Interrupting a running Agent Chat turn leaves the user's prompt and an alarming red `Step interrupted`
error bubble in the transcript. In the OpenCode TUI, interrupting before the assistant has produced
anything puts the user's prompt back into the composer and removes the turn as if it was never sent,
and the `Step interrupted` error is not shown. Ticketbox should behave the same way, with an armed
Escape interrupt matching the TUI's double-Escape interaction.

## Solution

Mirror the OpenCode TUI interrupt behaviour in Agent Chat:

- First Escape arms interrupt for 5 seconds and shows a muted `Esc again to interrupt` hint near the
  composer; a second Escape within the window (or a single Stop click) interrupts and uses the same
  restore path.
- When the TUI restore conditions hold — the composer is empty, there are no queued or pending
  prompts, the interrupt actually interrupted a running turn, and the last user message has no shell,
  compaction, synthetic, assistant tool or non-empty assistant text output after it — Ticketbox waits
  for the session to settle, stages a revert with files untouched, commits it immediately, and puts
  the user prompt's text and images back into the composer.
- Hide the `Step interrupted` assistant error for aborted steps like the TUI does, and remove the
  separate `Interrupted` transcript marker entirely because it would otherwise go stale after a
  restored turn and the TUI has no such marker.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want a first Escape while a turn is running to arm interrupt for 5 seconds,
   so that I do not accidentally stop a turn when I meant to dismiss something else.
2. As an Agent Chat user, I want a muted `Esc again to interrupt` hint near the composer while
   interrupt is armed, so that I know a second Escape will stop the turn.
3. As an Agent Chat user, I want a second Escape within 5 seconds to interrupt the running turn, so
   that I can stop work from the keyboard.
4. As an Agent Chat user, I want Escape after the 5-second window to arm interrupt again instead of
   interrupting, so that old Escape presses do not stop a later turn.
5. As an Agent Chat user, I want the armed hint to clear after the timeout, after an interrupt starts,
   after the chat leaves working status, when I switch or close the chat, or when I click Stop, so
   that stale hints never remain.
6. As an Agent Chat user, I want the Stop button to interrupt immediately with a single click and use
   the same restore path as the second Escape, so that mouse and keyboard behave consistently.
7. As an Agent Chat user, I want Escape to keep respecting other dialogs, menus and slash-command
   autocomplete precedence, so that arming interrupt never breaks overlay Escape behaviour.
8. As an Agent Chat user, I want Escape with an abort already pending, or when the chat is unavailable
   or not working, to be consumed without arming or interrupting, so that repeated presses do nothing
   unexpected.
9. As an Agent Chat user, when I interrupt before the assistant produced any text or tool output, I
   want my prompt's text and images put back into the composer, so that I can edit or resend it
   without retyping.
10. As an Agent Chat user, I want that interrupted turn removed from the transcript immediately and
    permanently, so that the chat reads as if the prompt was never sent.
11. As an Agent Chat user, I want the restored prompt to stay in my Draft and survive reload, reopening
    the chat and switching tabs, so that I do not lose it again.
12. As an Agent Chat user, I want the interrupted turn to stay removed after reload and later sends, so
    that it does not reappear once the session outcome changes.
13. As an Agent Chat user, I want workspace file changes made by the interrupted turn to remain
    untouched, so that restoring the prompt does not undo file edits.
14. As an Agent Chat user, when the assistant already produced text or tool output after my prompt, I
    want the interrupted turn left in the transcript and my prompt not restored, so that visible work
    is not discarded.
15. As an Agent Chat user, when shell, compaction or synthetic messages occurred after my last prompt,
    I want the turn left in the transcript and my prompt not restored, matching the TUI guard.
16. As an Agent Chat user, when I already typed or staged images in the composer, or queued/pending
    messages exist, I want the interrupted turn left in the transcript and no revert or composer
    overwrite, so that I do not lose draft content or queued work.
17. As an Agent Chat user, I want restored images staged as Agent Chat Images like `/undo` restores
    them, so that image-bearing prompts can be retried without re-uploading.
18. As an Agent Chat user, I want images that are no longer stored in OpenCode to be omitted without
    failing the restore, so that text still comes back.
19. As an Agent Chat user, I want the red `Step interrupted` error bubble hidden for aborted assistant
    steps, so that an interrupted turn no longer looks like a scary failure.
20. As an Agent Chat user, I want other assistant error bubbles unchanged, so that real failures remain
    visible.
21. As an Agent Chat user, I want the separate `Interrupted` transcript marker removed entirely, so
    that no stale marker appears after a restored turn or non-restored interrupt.
22. As an Agent Chat user, I want the restored prompt to use the same raw user-message text that `/undo`
    restores, so that restored content matches existing undo behaviour.
23. As a remote or desktop Ticketbox user, I want the same interrupt, arm, restore and error
    suppression behaviour through the existing HTTPS API and embedded frontend, so that remote chats
    work like local ones.
24. As an API consumer, I want the abort endpoint to accept an optional restore request and return an
    optional restored prompt with unbound Ticket Images, so that restoring is driven by one request
    while keeping the existing response fields unchanged.
25. As an API consumer, I want the messages endpoint to stop returning `Step interrupted` as an
    assistant error while keeping its existing `interrupted` boolean and other fields unchanged, so
    that existing clients stay compatible.
26. As a ticketbox developer, I want the backend to own the interrupt, wait, message inspection,
    revert stage/commit and image-copy ordering, so that the TUI guard cannot drift between clients.
27. As a ticketbox developer, I want the frontend to decide only the composer/queue restore
    precondition and apply the returned restored prompt, so that backend stays the source of truth for
    session state.
28. As a ticketbox developer, I want Go and frontend tests through existing seams to pin the restore
    guard, revert payload, error suppression, double-Escape arming, hint and composer restoration, so
    that later changes cannot regress them.
29. As a ticketbox maintainer, I want no database, migration or configuration change, so that this
    feature adds no persistent state.

## Implementation Decisions

- **Opencode TUI reference.** The behaviour mirrors installed OpenCode v2.6.4 TUI interrupt: arm on
  first Escape for 5 seconds, run restore only when composer text is empty and no pending prompts
  exist, require `interrupted=true`, wait for the root session to stop, find the last user message,
  require no shell/compaction/synthetic message and no assistant content part of type `tool` or
  non-empty text after it, copy the user prompt's text and files/images to the composer, stage a
  revert with `files:false`, then commit the revert immediately with no revert card and no redo stack.
- **Double-Escape and Stop.** Escape is handled only when Agent Chat is topmost and the chat status is
  working, abort is not pending and the chat is not unavailable. The first qualifying Escape consumes
  the key, arms interrupt for 5 seconds and shows the muted `Esc again to interrupt` hint near the
  composer. A second qualifying Escape within the window consumes the key, clears arming and runs the
  same abort flow as clicking Stop. Stop always interrupts immediately with one click and clears any
  armed state. Arming clears after 5 seconds, when abort starts, when the chat status leaves working,
  when the opened chat changes or closes, or when Stop is clicked. Escape precedence for other dialogs,
  menus, confirmations and command autocomplete stays as it is today.
- **Restore precondition at the frontend.** The frontend asks for restore by sending `restore: true`
  on the abort request only when the trimmed composer text is empty, no staged Agent Chat Images or
  pending image uploads exist, and there are no queued or pending messages in the chat state. Otherwise
  it omits `restore` or sends false, keeping the existing interrupt-only behaviour.
- **Backend restore orchestration.** The spawn domain owns the whole sequence and the web handler only
  decodes the request, calls it and returns the result. After the existing root-then-descendants
  interrupt succeeds with `interrupted=true` and `restore` is requested, the backend waits for the root
  session to stop using OpenCode's experimental session wait endpoint with a bounded 30-second
  timeout, reads all raw OpenCode messages for the root session, finds the last `user` message and
  applies the TUI guard. If no user message exists or the guard fails, no revert and no restored
  prompt are returned. When the guard passes, the backend copies the user message's image attachments
  into unbound Ticket Images (at most the per-message image cap, omitting undecodable or no longer
  stored images), stages an OpenCode revert at that user message with `files:false`, and immediately
  commits that revert. The revert files flag must not change the existing `/undo` staging call, which
  keeps restoring file changes.
- **Restored prompt shape.** The abort response adds an optional `restored` object with `text` (the
  target user message's raw prompt text, same as `/undo`) and `images` (ordered unbound Ticket Image
  metadata, non-null array when restored). It is omitted when restore was not requested or the guard
  failed. The frontend replaces the empty composer text with `restored.text`, stages restored images
  through the existing Agent Chat Image staging flow, saves the Draft and refreshes normally. Images
  uploaded before a failed revert stage/commit stay unbound for the existing unbound-image sweep.
- **No revert card.** Because the restore revert is committed immediately, the existing revert state
  is cleared and the revert card never appears for an interrupt restore. `/undo` and `/redo` behaviour
  is unchanged.
- **Step interrupted error suppression.** The messages mapping suppresses the assistant message error
  when the OpenCode error message is `Step interrupted` (the aborted-step error), returning no error
  text for that message. Other assistant errors keep their existing text and error bubble rendering.
- **Interrupted marker removal.** Remove the separate `Interrupted` transcript marker and its frontend
  placement/visibility logic and styling. The messages response keeps its existing non-null
  `interrupted` boolean for API compatibility, but the frontend no longer renders a marker from it.
- **Transcript authoritative after restore.** After a successful abort with or without restore, the
  frontend keeps its existing load of chat entry, chat list and messages so the transcript reflects
  OpenCode's post-revert state. Restored composer content is applied to the chat the abort targeted
  only while that chat remains open.

## Contracts

### Data

No Ticketbox table, column, index, default or migration changes. Restored images are ordinary unbound
Ticket Images owned by no ticket or comment, one row per restored image (zero to the per-message image
cap, twenty), and follow the existing unbound-image retention sweep when unused. Per abort request the
restore targets zero or one last user message and touches zero or one OpenCode revert boundary; the
OpenCode session revert state holds at most one active boundary and is cleared by the commit.

### Interfaces

`POST /ticket/agent-chats/messages/abort` request adds one optional field; existing fields unchanged.

| Field | Type | Default | Notes |
|---|---|---|---|
| `sessionId` | string | required | Existing trimmed session id validation |
| `restore` | boolean | false | Optional; frontend sends true only when its restore precondition holds |

`POST /ticket/agent-chats/messages/abort` response adds one optional field; existing fields unchanged.

| Field | Type | Notes |
|---|---|---|
| `sessionId` | string | Existing echoed or requested trimmed session id |
| `interrupted` | boolean | Existing result; true when any session in the chat tree was interrupted |
| `restored` | object or omitted | Present only when restore was requested, a turn was actually interrupted, and the TUI guard passed |
| `restored.text` | string | Raw prompt text from the last user message; may be empty for image-only prompts |
| `restored.images` | array | Ordered Ticket Image metadata `{id, filename, contentType, size, url}`; non-null, possibly empty |

Error codes for abort stay as today: blank session id returns `VALIDATION_FAILED`, unknown Agent Chat
returns `AGENT_CHAT_NOT_FOUND`, OpenCode unreachable or auth failure returns
`AGENT_SERVICE_UNAVAILABLE`, and OpenCode interrupt/session lookup or any restore step failure
(wait, message read, revert stage, revert commit) returns `AGENT_CHAT_FAILED`. The existing session
location failure mapping is not changed for abort.

`GET /ticket/agent-chats/messages` keeps all existing fields, including non-null `interrupted`, but an
assistant message whose OpenCode error message is exactly `Step interrupted` carries no error text
(empty or omitted as existing empty-error handling does). Other assistant errors unchanged.

OpenCode endpoints consumed by abort restore:

| Operation | Request | Response |
|---|---|---|
| Interrupt | Existing `POST /api/session/{id}/interrupt?resume=true` | `{interrupted: boolean}` existing |
| Wait for idle | `POST /api/experimental/session/{id}/wait` | 204 when stopped; auth required |
| Message list | Existing paginated session message reads | Raw messages with type and assistant content parts |
| Revert stage | `POST /api/session/{id}/revert/stage` with `{messageID, files: false}` | Revert state with message id and files |
| Revert commit | Existing `POST /api/session/{id}/revert/commit` | 204 |

Frontend DOM contract:

| Element | Contract |
|---|---|
| Armed hint | Muted composer hint with exact text `Esc again to interrupt`; visible only while interrupt is armed |
| Stop button | Existing icon button; single click always interrupts immediately; title/aria unchanged `Stop (Esc)` |
| Interrupted marker | Removed; no transcript marker rendered for interrupted outcome |
| Step interrupted error | Not rendered because backend omits aborted-step error text |

### Config

N/A — no new configuration keys, defaults or domains. The restore wait timeout is a fixed 30-second
bounded wait, not a user knob.

## Invariants

- Restoring a prompt happens only after the interrupt reported `interrupted=true` and every TUI guard
  condition holds; any failed guard leaves OpenCode messages and local transcript unchanged.
- Restore never restores or discards workspace files: the revert stage uses `files:false`; `/undo`
  file-restoring behaviour stays unchanged.
- A restored prompt is applied only when the composer was empty by the frontend precondition, so it
  cannot overwrite typed text, staged images or queued/pending prompts.
- A successful restore leaves no revert boundary active and no revert card; the reverted user message
  and its trailing assistant messages are permanently gone from OpenCode and stay gone on reload and
  later sends.
- Step interrupted assistant errors are absent from the messages response; other errors remain.
- No `Interrupted` transcript marker exists in any chat state.
- Escape arming never closes Agent Chat, never interrupts on the first press, never re-arms during a
  pending abort, and respects other topmost overlays.
- Remote and desktop clients use the same API and rendering rules.

## States and failure

- **Escape states.** Topmost Agent Chat + working + not pending + available + not armed → first
  Escape consumes and arms for 5s with hint; armed within 5s → second Escape consumes, clears arming
  and starts abort; armed window expired → Escape behaves as a fresh first press; working with abort
  pending or unavailable → Escape consumed, no arm and no request; non-working → Escape consumed, no
  arm and no request; other overlay topmost or handled Escape → existing overlay behaviour.
- **Abort request states.** No restore requested → existing interrupt response, no wait/message/revert
  calls; restore requested but interrupt reports false → existing response with no restored; restore
  requested and interrupted true → wait, message inspection and guard; guard fails → response with
  `interrupted=true` and no restored; guard passes → image copy, stage `files:false`, commit, response
  with restored.
- **Restore failures.** Interrupt failure keeps existing error mapping. Wait timeout, message read
  failure, revert stage failure or revert commit failure returns `AGENT_CHAT_FAILED`; images already
  copied stay unbound for the retention sweep. The interrupt itself is not undone. A retry after an
  already-stopped session reports `interrupted=false` and does not restore, matching the TUI.
- **Frontend failure.** Abort errors keep using the existing chat error row and keep the dialog open;
  composer and queued content stay as they were when the abort failed or restore was not returned.
  Missing or undecodable OpenCode images are simply omitted from restored images; text still returns.
- **Reload and later sends.** After a committed interrupt revert, reload reads OpenCode with the
  message gone and revert null; later sends commit no hidden revert because it is already committed.
  Out of the 5-second window, an armed state never survives reload.

## Boundaries

- **Ticketbox owns** the abort request/response contract, restore orchestration and ordering, Ticket
  Image copies, TUI guard implementation, abort error mapping, Step interrupted error suppression,
  Escape arming/hint, Stop handling, composer restoration and marker removal. No persistent Ticketbox
  state is written beyond unbound Ticket Images, and no lock or cache is added beyond the existing
  image lifecycle lock during image upload.
- **OpenCode owns** session execution, interrupt, wait, raw messages, revert stage/commit and session
  outcome. Ticketbox reads/writes each through the existing authenticated local service endpoint with
  the existing service discovery and timeout conventions; files restore is explicitly disabled.
  When OpenCode is down or rejects auth, abort keeps returning `AGENT_SERVICE_UNAVAILABLE`; when a
  restore step fails while OpenCode is reachable, abort returns `AGENT_CHAT_FAILED` and leaves the
  session interrupted.
- **Workspace files** are owned by the working tree, not by interrupt restore; `files:false` keeps
  them untouched.

## Testing Decisions

- Tests assert external behaviour at existing public seams only: HTTP request/response shape and
  OpenCode request sequence through the fake OpenCode service and temporary SQLite, pure frontend
  logic helpers in the shared logic module, and embedded script/DOM behaviour in the existing
  frontend test harness. They must not assert private helper names or implementation details and must
  fail if the behaviour is reverted.
- Backend spawn seam: abort with restore true after a successful interrupt calls wait, reads
  messages, stages revert with `files:false`, commits, returns restored text and unbound image
  metadata; guard failures (no user message, shell/compaction/synthetic after last user, assistant
  tool or non-empty text, interrupt false) perform no revert and return no restored; composer
  precondition is frontend-driven so backend trusts restore flag; missing/undecodable images omitted;
  wait/revert failures map to `AGENT_CHAT_FAILED` and service/auth failures to
  `AGENT_SERVICE_UNAVAILABLE`; existing abort without restore and existing `/undo`/`/redo` requests
  are unchanged.
- Backend messages seam: assistant message with OpenCode error message `Step interrupted` has no
  error; other assistant errors still appear; `interrupted` field and cursor pages unchanged.
- Backend web seam: abort endpoint JSON accepts optional restore and includes optional restored with
  non-null images; generated API doc and registration stay in sync.
- Frontend logic seam: double-Escape action decisions (first arm, second within window, expired
  window, pending/unavailable/non-working, handled escapes), armed hint state/expiry, abort payload
  restore precondition (empty composer and no images/queue/pending sends versus non-empty), abort
  outcome parsing of `restored` with image cap, and absence of interrupted marker helper. Existing
  Escape and abort tests update to the new double-press contract.
- Embedded frontend harness: first Escape shows `Esc again to interrupt` without interrupting; second
  Escape or Stop interrupts and sends restore only with empty composer/no queue; hint clears on
  timeout/status change/close/Stop; restored text and staged images fill composer and Draft survives
  reload; transcript has no `Step interrupted` error or `Interrupted` marker; guard failure leaves
  transcript and composer unchanged.
- Final gate is the repo's existing check script, covering Go tests, frontend Node tests, embedded
  script syntax, input attributes, status tone contrast, generated API/doc drift and pre-commit hook.

## Required Skills

None — `AGENTS.md` already requires `miso` at the start of every ticketbox task; the lane adds
`tdd` and `code-review`.

## Acceptance Criteria

- [x] First Escape while Agent Chat is topmost and working arms interrupt for 5 seconds, shows the
      muted `Esc again to interrupt` hint and does not interrupt or close the chat.
- [x] Second Escape within 5 seconds interrupts; Escape after expiry arms again; Stop interrupts
      immediately with one click and clears arming.
- [x] Armed hint and state clear on timeout, abort start, status leaving working, chat change/close
      and Stop click.
- [x] Escape respects existing other-overlay, pending-abort, unavailable and non-working rules.
- [x] Abort request supports optional `restore`; response includes optional `restored` with raw text
      and non-null ordered unbound Ticket Image metadata.
- [x] Backend restore waits for root idle, applies the TUI guard and, only when it passes, stages a
      revert with `files:false`, commits it immediately and returns restored without a revert card.
- [x] Restore guard requires interrupt true, a last user message, no shell/compaction/synthetic
      after it and no assistant tool or non-empty text after it.
- [x] Frontend requests restore only when composer text and staged images are empty and no queued or
      pending messages exist; otherwise interrupt leaves transcript and composer untouched.
- [x] Restored text and images fill the composer and save the Draft; missing images are omitted.
- [x] Workspace files remain untouched by interrupt restore; `/undo` and `/redo` unchanged.
- [x] Assistant `Step interrupted` errors are omitted from messages and not rendered; other errors
      remain.
- [x] `Interrupted` transcript marker is removed; messages `interrupted` boolean stays for
      compatibility.
- [x] Go and frontend tests cover backend restore guard/ordering/failures, messages error
      suppression, double-Escape and hint, restore precondition and composer restoration; full check
      script passes.

## Out of Scope

- Adding composer undo/redo history for restored prompts or redo after interrupt restore.
- Changing `/undo`, `/redo`, revert card, queued prompt, slash-command or compaction behaviour.
- Restoring workspace file changes on interrupt.
- Changing OpenCode's interrupt or revert APIs, or adding Ticketbox persistence, schema or config.
- Removing the messages response `interrupted` field.
- Redesigning Stop button styling, placement or labels beyond the existing control.

## Further Notes

- Reference behaviour verified from local OpenCode v2.6.4 TUI source: armed 5s double-Escape,
  composer-empty and no-pending guard, interrupt with resume true, wait for idle, last user message
  guard against shell/compaction/synthetic and assistant tool/non-empty text, prompt/file restore,
  revert stage `files:false` then commit, non-redoable composer restore, and suppression of assistant
  error message `Step interrupted`.
