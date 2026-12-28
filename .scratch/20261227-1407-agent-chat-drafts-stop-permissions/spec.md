# Agent Chat Drafts, Stop, Permission Requests

**Status:** done

## Problem Statement

Agent Chat loses work and leaves the agent stuck in three everyday situations.

When the user types a message or stages images in an Agent Chat and switches to another chat,
closes the chat, or refreshes the page, the composer is empty when they return. A ticketless New
Chat draft for a Home is lost the same way.

While an opencode agent is working, there is no control in Agent Chat to stop the running turn.
The user must attach to the tmux window or wait for the agent to finish.

When the opencode agent asks for permission to perform an action, the Agent Chat session shows as
waiting but has no card or answer action for the Permission Request. The agent stalls until the
user attaches to tmux and answers there.

## Solution

Persist unsent Agent Chat composer content in browser localStorage: text and staged Agent Chat
Images per opencode session, and per Home for a ticketless New Chat draft. Restore the draft when
that chat or Home reopens, drop staged images the server no longer has, and clear the draft on
successful send, exit, or empty composer.

Add a Stop control to Agent Chat and a backend abort endpoint that calls opencode's session
interrupt for the chat's active session tree without closing tmux, cancelling Queued Messages, or
clearing the composer.

Expose pending Permission Requests with the Agent Chat messages, show them as cards in Agent Chat
with Allow once, Always and Deny actions, and proxy the answer to opencode's permission reply
endpoint. Pending Permission Requests keep the chat waiting, mark it unread on arrival like a
Question Form, and hide the composer until answered.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want the text I typed in one chat to be restored when I switch to it
   again, so that navigating between chats does not lose my message.
2. As an Agent Chat user, I want my staged Agent Chat Images restored with the draft, in the same
   order, so that I do not have to upload them again.
3. As an Agent Chat user, I want closing the chat dialog or refreshing the browser to keep my
   unsent draft, so that an accidental close or reload does not lose it.
4. As an Agent Chat user, I want a ticketless New Chat draft remembered per Home, so that starting
   a new chat for the same Home later restores what I had typed.
5. As an Agent Chat user, I want switching between New Chat Homes to keep each Home's draft
   separate, so that one Home's text never appears in another Home.
6. As an Agent Chat user, I want one session's draft never to appear in another session or in the
   New Chat composer, so that messages are never sent to the wrong chat.
7. As an Agent Chat user, I want a successful send or exit to clear the draft, so that an old
   message does not come back after I already sent it.
8. As an Agent Chat user, I want clearing the composer text and removing all staged images to
   clear the draft, so that an emptied composer leaves nothing to restore.
9. As an Agent Chat user, I want a failed send to keep my text and staged images in the draft, so
   that I can retry without retyping.
10. As an Agent Chat user, I want a restored draft to drop any staged image the server no longer
    has, while keeping its text and other images, so that an expired upload does not fail the
    draft.
11. As an Agent Chat user, I want image placeholders in a restored draft to stay aligned after a
    missing image is dropped, so that `[imageN]` tokens still name the remaining images.
12. As an Agent Chat user, I want drafts to stay local to my browser and device, so that desktop
    and phone keep their own unsent text.
13. As an Agent Chat user, I want slash-command autocomplete, question-form gating, queued sends,
    and send/edit behavior unchanged, so that draft persistence does not disturb existing input.
14. As an Agent Chat user, I want a Stop button in the composer while the chat is working on both
    desktop and mobile, so that I can abort the running turn from Agent Chat.
15. As an Agent Chat user, I want Stop hidden when the chat is not working, so that the control is
    not offered when it cannot act.
16. As an Agent Chat user, I want Stop to abort the running turn and return the chat to idle while
    keeping the transcript, so that I can read what happened and continue the same session.
17. As an Agent Chat user, I want Stop to abort active Subagents of the chat, so that the whole
    chat returns to idle instead of staying working.
18. As an Agent Chat user, I want Stop to leave queued messages queued and my composer untouched,
    so that stopping the current turn does not cancel or erase work I queued for next.
19. As an Agent Chat user, I want cancelling a Queued Message to stay a separate action, so that
    Stop never deletes an inbox item.
20. As an Agent Chat user, I want Stop disabled while its request is in flight, so that repeated
    clicks do not send duplicate aborts.
21. As an Agent Chat user, I want stopping an already idle chat to succeed without an error, so
    that a race between the button and the turn finishing is harmless.
22. As an Agent Chat user, I want Stop failures shown through the existing chat error UI, so that a
    failed abort leaves my chat and input intact.
23. As an Agent Chat user, I want permission requests from the agent shown as a card in Agent Chat
    on both desktop and mobile, so that I can answer without attaching to tmux.
24. As an Agent Chat user, I want the permission card to show what the agent asks to do, including
    its message, action, resources, and command or description when present, so that I can decide
    safely.
25. As an Agent Chat user, I want multiple pending Permission Requests shown one card at a time with
    Previous/Next navigation, so that answering them stays manageable.
26. As an Agent Chat user, I want Allow once, Always and Deny actions on the permission card so
    that I can answer with the decision opencode expects.
27. As an Agent Chat user, I want all permission actions disabled while a reply is in flight, so
    that repeated clicks do not send duplicate answers.
28. As an Agent Chat user, I want a permission card to clear after its answer, with the composer
    restored when no question or permission remains pending, so that the chat returns to normal.
29. As an Agent Chat user, I want pending Permission Requests to keep the chat waiting and mark the
    chat unread when they arrive, like Question Forms, so that I notice an agent that needs me.
30. As an Agent Chat user, I want opening the chat to clear unread as usual while the chat stays
    waiting until I answer the Permission Request, so that unread and waiting match existing
    Question Form behavior.
31. As an Agent Chat user, I want the composer hidden while a Permission Request is pending, so
    that input behavior matches pending Question Forms.
32. As an Agent Chat user, I want permission replies to show errors like Question Forms and to clear
    a card whose request is already gone, so that stale pending state does not trap me.
33. As an Agent Chat user, I want pending Question Forms and Permission Requests to coexist without
    changing form behavior or losing scroll position, so that the chat remains stable when both
    occur.
34. As an Agent Chat user, I want permission requests owned by Subagents in the chat's session tree
    shown in the same chat, so that a waiting Subagent can be answered from Agent Chat.
35. As an API consumer, I want documented abort and permission reply endpoints with stable request
    and response shapes, so that clients can drive the controls and see updated pending state.
36. As an Agent Chat user, I want opencode being unavailable during Stop or permission answer to
    show a clear error without changing my draft or queue, so that I can retry when it recovers.

## Implementation Decisions

### Agent Chat Draft

- Drafts are client-side only. The server stores no draft and has no endpoint for drafts.
- Two localStorage key families hold one draft each, overwritten on every composer change:
  - `ticketbox.agent-chat-draft.session.<sessionId>` for an Agent Chat session.
  - `ticketbox.agent-chat-draft.home.<home>` for a ticketless New Chat, where `<home>` is the
    trimmed Home Option name the draft is for.
- The stored value is JSON `{text, imageIds, images}`: the exact composer text, the ordered staged
  image ids, and the staged image metadata `{id, filename, contentType, size, url}` in the same
  order. Restoring uses `imageIds` as the order and falls back to `{id, url}` metadata for an id
  without stored metadata, mirroring the existing unsaved-edit draft helpers.
- Save triggers: any composer text change, staged image add/remove, placeholder insertion/removal,
  or restore cleanup. A malformed stored value is discarded. A storage failure is ignored without
  breaking typing or sending.
- A draft is removed when trimmed text is empty and no staged images remain. It is also removed on
  a successful send (normal Agent Chat message and ticketless New Chat first message) and on the
  `exit` action that closes the tmux window and leaves the chat. A failed send keeps the draft and
  restores the composer. A New Chat that creates a session but fails delivery clears the Home
  draft and saves the retained text/images under the new session's draft key.
- Restoring a session draft happens when that Agent Chat opens; restoring a New Chat draft happens
  when the New Chat composer opens for that Home. Switching chats or Homes loads only the target's
  draft and never copies another draft into it. Explicit restored composer content from a send
  failure remains authoritative and is saved under the target key.
- Restored staged images are validated against the server before sending is allowed, by requesting
  each image through the existing Ticket Image download endpoint. Only a missing-image response
  (404 / `TICKET_IMAGE_NOT_FOUND`) drops an image; an unreachable server or other failure keeps
  it. Validation blocks sending while in flight like an in-flight upload.
- Each dropped image's placeholder token is removed from restored text with the existing
  placeholder-removal behavior, renumbering later `[imageN]` tokens so remaining images keep their
  positions. Missing images are processed in original order. The cleaned text, ids and metadata
  are written back to the draft.
- Existing slash-command autocomplete, question-form gating, queued sends, Cancel Queued Message,
  Ctrl+C clearing, and send/edit behavior are unchanged; clearing the composer by any existing
  path leaves an empty draft because the empty-draft rule removes it.

### Stop

- New endpoint `POST /ticket/agent-chats/messages/abort` with request `{sessionId}` and response
  `{sessionId, interrupted}`.
- The endpoint validates that `sessionId` is a known Agent Chat, reads the opencode service
  endpoint, determines the chat's session tree and active sessions from opencode, and calls
  opencode's session interrupt with `resume=false` for the root session when active and then for
  each active descendant session in the chat tree. When no session in the tree is active it makes
  no interrupt call and returns `interrupted=false`.
- `interrupted` is true when any interrupt call reports it interrupted a running execution. An
  interrupt returning `interrupted=false` for a race is not an error. If a call fails, the endpoint
  returns the mapped error; retrying is safe because interrupt is idempotent.
- Stop never closes the tmux window, never removes the Agent Chat or session, never cancels or
  modifies Queued Messages or other inbox items, and never changes the composer. Queued Messages
  remain queued and do not auto-run after Stop; the next message continues the same session.
- UI: an icon-only bordered Stop button in the Agent Chat composer action row, with a `Stop` title
  and aria-label and the existing inline SVG icon treatment. It is visible only while the chat's
  session status is `working`, on desktop and mobile layouts. It is disabled while the abort request
  is in flight. On success the entry and messages refresh so status returns idle and the transcript
  stays; on failure the existing chat error row shows the error and the control is re-enabled.

### Permission Requests

- Pending Permission Requests are fetched live from opencode's location-filtered permission request
  list for the root session's location directory, then filtered to the root session and its
  descendants in that same directory, mirroring pending Question Forms. They are included in the
  Agent Chat messages response as `pendingPermissions`, a non-null array in opencode order, empty
  when none.
- Each pending permission exposes `id`, `sessionId`, `action`, `resources` (non-null array), `save`
  (non-null array), `metadata`, `source` and `message`, mapped from opencode's request fields.
  Only live pending requests are represented; answered requests are not kept as history.
- New endpoint `POST /ticket/agent-chats/permissions/reply` with request
  `{sessionId, requestId, decision}` where decision is one of `once`, `always`, `reject`. It
  validates the input and known Agent Chat, confirms the request is pending in that chat's tree,
  calls opencode's session permission reply endpoint with `{"decision": decision}` and no message,
  then fetches and returns the updated pending list in `{sessionId, requestId, pendingPermissions}`.
- `once` maps to the UI label Allow once, `always` maps to Always, and `reject` maps to Deny. All
  three actions are always shown, including when opencode reports no `save` rules; opencode decides
  what Always saves.
- Permission arrival/completion events mark the root Agent Chat unread on `permission.asked` and
  refresh it on `permission.replied`, mirroring `form.created`/`form.replied`. Opening the chat
  clears unread as usual. A pending Permission Request keeps the session status `waiting` until
  answered, as session status already counts permission requests.
- UI: pending Permission Requests render as permission cards adjacent to pending Question Form
  cards, using the same card styling and one-card pager pattern. One request is active at a time
  with Previous/Next and a `current / total` counter when there is more than one. Card header title
  is the request `message` when non-empty, otherwise `action`. The card shows Action, each
  Resource, and Command and Description when present as non-empty strings in `metadata`; other
  metadata fields, `save` rules and `source` are not displayed. The active card has Allow once,
  Always and Deny actions; all three are disabled while that request's reply is in flight and the
  clicked action shows a pending label.
- On reply success the returned `pendingPermissions` replaces the pending list, the answered card
  and its pending/error state clear, the pager adjusts to a remaining request when needed, the
  composer reappears when no form or permission is pending, and scroll position is preserved. On
  reply failure the card shows an inline error using the existing form error mapping and the
  actions re-enable; a not-found reply triggers a messages reload so an already-answered card
  clears.
- Pending Permission Requests count with pending Question Forms for hiding the composer and for
  auto-scroll on opening the chat. Existing Question Form rendering, paging, answering and
  dismissing behavior stays unchanged.

## Contracts

### Data

Browser localStorage drafts (client-owned; no server table or database migration):

| Key | Value | Cardinality | Notes |
|---|---|---|---|
| `ticketbox.agent-chat-draft.session.<sessionId>` | JSON `{text: string, imageIds: string[], images: {id, filename, contentType, size, url}[]}` | One value per Agent Chat session id | Overwritten on composer change; removed when empty or sent/exited |
| `ticketbox.agent-chat-draft.home.<home>` | Same JSON value | One value per trimmed Home Option name | Overwritten on composer change; removed when empty or sent |

Within a stored value, `imageIds` is the authoritative order and contains unique ids; `images`
carries matching metadata in that order, with `{id, url}` fallback metadata for an id without a
stored entry. Malformed JSON is removed; key writes are not coordinated with the server. One live
draft value exists per key, so a draft update always replaces the key's single value.

Pending Permission Requests are not stored in Ticketbox's database: one pending request exists per
opencode request id in opencode's live pending list; the Agent Chat messages response returns the
subset belonging to that chat's session tree as a non-null array. The existing Agent Chat unread
flag is a single boolean per Agent Chat, unchanged in shape. No Agent Chat table column or index
changes.

### Interfaces

`GET /ticket/agent-chats/messages` adds `pendingPermissions` to its existing response. All existing
response fields and errors are unchanged.

| Field | Type | Notes |
|---|---|---|
| `pendingPermissions` | object[] | Non-null; empty when none; opencode order filtered to the root session and descendants in the root location directory |
| `pendingPermissions[].id` | string | opencode Permission Request id |
| `pendingPermissions[].sessionId` | string | Owning opencode session id in the chat tree |
| `pendingPermissions[].action` | string | Requested action |
| `pendingPermissions[].resources` | string[] | Non-null; resource patterns/commands/paths |
| `pendingPermissions[].save` | string[] | Non-null; empty when opencode sends none |
| `pendingPermissions[].metadata` | object or null | opencode metadata, including command/description when present |
| `pendingPermissions[].source` | object or null | opencode permission source fields |
| `pendingPermissions[].message` | string | opencode message, empty when absent |

`POST /ticket/agent-chats/messages/abort`

| Field | Type | Required | Notes |
|---|---|---|---|
| `sessionId` | string | yes | Trimmed; must name a known Agent Chat |

Response: `{sessionId: string, interrupted: boolean}`. `interrupted` is true when any active session
in the chat tree was interrupted; false with success when nothing was running. Errors:
`VALIDATION_FAILED` (blank session id), `AGENT_CHAT_NOT_FOUND`, `AGENT_SERVICE_UNAVAILABLE`
(opencode unreachable or auth rejected), `AGENT_CHAT_FAILED` (opencode session lookup, interrupt
non-success or decode failure).

`POST /ticket/agent-chats/permissions/reply`

| Field | Type | Required | Notes |
|---|---|---|---|
| `sessionId` | string | yes | Trimmed; root Agent Chat session id, must be a known Agent Chat |
| `requestId` | string | yes | Trimmed; must be pending in that chat's tree |
| `decision` | string | yes | One of `once`, `always`, `reject` |

Response: `{sessionId: string, requestId: string, pendingPermissions: object[]}` with the updated
non-null pending list and the same item shape as messages. Errors: `VALIDATION_FAILED` (blank
session/request or invalid decision), `AGENT_CHAT_NOT_FOUND`, `AGENT_PERMISSION_NOT_FOUND` (request
absent from the chat's pending list or opencode reports 404), `AGENT_PERMISSION_INVALID` (opencode
reports 400), `AGENT_PERMISSION_FAILED` (other opencode failure), `AGENT_SERVICE_UNAVAILABLE`
(opencode unreachable or auth rejected).

Upstream opencode v2.6.4 contracts consumed (basic auth from the existing service endpoint):

| Operation | Request | Response |
|---|---|---|
| List pending permissions | `GET /api/permission/request?location[directory]=<root directory>` | `{location, data: Permission.Request[]}` |
| Reply to permission | `POST /api/session/{sessionID}/permission/{requestID}/reply` body `{"decision":"once"\|"always"\|"reject"}` | 204 no content; 400 invalid, 404 not found |
| Interrupt session | `POST /api/session/{sessionID}/interrupt?resume=false` | `{interrupted: boolean}` |
| Session tree and activity | Existing session list/detail and active-session lookups | Session ids, parent ids, location directories, active id map |
| Permission events | `permission.asked` data `{id, sessionID, ...}`; `permission.replied` data `{sessionID, requestID, reply}` | Event stream |

### Config

N/A — no new configuration keys, defaults or domains. Draft storage uses the browser's
localStorage; opencode endpoint discovery, timeout and auth reuse existing configuration.

## Invariants

- Drafts are browser-local only, keyed exactly to one session id or one Home Option name; they
  never leak across sessions/Homes, never reach the server, and never change send payloads except
  through the user's own composer content.
- Saving a draft never blocks typing or sending; only empty text plus no images, a successful send,
  or the exit action removes it; a failed send retains it.
- Restoring a draft never fails because an image disappeared: only a proven missing image is
  dropped, its placeholder token is removed and later tokens renumbered, and the cleaned value is
  saved back; text and other images remain.
- Stop aborts only the running opencode turn of the chat's root and active descendants with
  `resume=false`; it never closes tmux, removes the chat/session, clears the composer, or cancels,
  deletes or auto-runs Queued Messages.
- Stop is idempotent: when nothing in the chat tree is active, the endpoint succeeds with
  `interrupted=false` and the UI treats it as success.
- Cancel Queued Message remains the only action that deletes an inbox item and restores its text;
  Stop never touches inbox items.
- Pending Permission Requests are live opencode data filtered to the root session and descendants
  in the root location directory; requests owned by other chats or other locations never appear.
- A pending form or Permission Request hides the composer; the composer returns only when both
  lists are empty; existing Question Form behavior, paging and scroll preservation remain intact.
- Permission reply decisions map one-to-one: Allow once = `once`, Always = `always`, Deny =
  `reject`; all three actions remain visible even when `save` is empty; opencode owns save-rule
  semantics.
- A pending Permission Request keeps the session status `waiting` until answered; `permission.asked`
  marks the root Agent Chat unread and `permission.replied` refreshes it; opening the chat clears
  unread as usual.
- The pending permission card shows only the documented fields (message/action, resources, command
  and description); other metadata, save rules and source are not displayed.

## States and failure

- Draft states: absent, saved, restore-validating, restored and cleared. Saving happens on every
  composer/image change; clearing removes the key. Restore validation treats each GET of an image
  as pending: 404/`TICKET_IMAGE_NOT_FOUND` drops that image and cleans tokens; network/5xx keeps it.
  Sending is blocked while validation runs like an in-flight upload. LocalStorage read/write errors
  are swallowed and leave the live composer usable.
- Stop states: hidden unless session status is `working`; visible and enabled; in-flight (disabled,
  abort POST pending); success (refresh entry/messages, status becomes idle, transcript preserved,
  control hides when status is no longer working); failure (re-enabled, error shown in the existing
  chat error row, transcript/input/queue unchanged). Partial failure after the root was interrupted
  returns an error; retry is safe because interrupt is idempotent and already-idle sessions report
  `interrupted=false`.
- Permission card states: no pending permission (no card), pending list (one active card with
  pager when multiple), reply in flight (all three actions disabled for that request), answered
  (card removed, state replaced from response list, composer restored when no forms/permissions),
  failed (inline card error, actions re-enabled), stale/not-found (messages reload clears it).
  Pager index stays on the same request when still pending, otherwise clamps to a remaining
  request. SSE refresh or a messages reload replaces the list and preserves scroll; an empty
  response list is shown as empty, not retroactively cached.
- Upstream failures follow the existing Question Form mechanism: unreachable/auth to opencode maps
  to `AGENT_SERVICE_UNAVAILABLE`, a permission reply 400 to `AGENT_PERMISSION_INVALID`, 404 or an
  absent pending request to `AGENT_PERMISSION_NOT_FOUND`, other non-success to
  `AGENT_PERMISSION_FAILED`; messages retrieval fails like pending forms when the list cannot be
  read, while location-not-found degrades to an empty list. After a reply succeeds, the updated
  list fetch is best effort: if that refresh fails, the response still succeeds with the pre-reply
  list minus the answered id, and the next SSE or messages refresh corrects any remaining list.
  A reply failure after the upstream accepted it is resolved by the not-found reload path.

## Boundaries

- OpenCode owns pending permission request identity/lifecycle, permission evaluation and save
  semantics for Always, the session interrupt behavior (`resume=false` leaves pending inbox items
  untouched), session tree/active data, and event emission. Ticketbox reads permissions and session
  activity, validates the Agent Chat and request ownership, proxies replies and interrupts, maps
  errors, and owns all UI and draft state.
- Ordering for Stop: validate known Agent Chat, read opencode endpoint, read the chat session tree
  and active session set, interrupt the active root first then each active descendant, stop on the
  first failure and return its mapped error; success returns true if any call reported an
  interruption. No cache or status snapshot is used for this decision, and no lock is taken.
- Ordering for permission reply: validate input and known Agent Chat, read the chat's pending list
  and confirm the request belongs to it, post the reply decision to opencode, fetch the updated
  pending list, and return it. No database write, cache or lock is involved. The frontend updates
  its list from the response and also refreshes on SSE.
- Draft storage is written and read only by the browser; the server never sees drafts. Image
  existence is checked through the existing Ticket Image download endpoint: only 404 /
  `TICKET_IMAGE_NOT_FOUND` proves absence and drops a saved image; any other failure keeps it.
- When opencode is down, messages GET fails with its existing error (like forms), Stop and
  permission reply return `AGENT_SERVICE_UNAVAILABLE`, and the UI surfaces errors without mutating
  drafts, queue, transcript or composer.
- Existing HTTPS and Remote access gate covers all new endpoints unchanged.

## Testing Decisions

- Tests verify behavior through public interfaces and existing seams, not private helpers or
  side-channel database checks away from the interface under test. Expected values come from the
  spec and known fixtures.
- Backend seams: the domain functions for aborting an Agent Chat, replying to a permission
  request, and listing pending permissions in the messages response, tested against a fake
  opencode HTTP server through the existing Agent Chat test pattern; plus web handler/registration
  tests for the new endpoints and messages payload. Tests cover: interrupt called for root and
  active descendants with `resume=false`, idle returning `interrupted=false` with no interrupt
  call, unknown chat and unavailable opencode errors, queued inbox left untouched, pending
  permission filtering to the session tree and location, reply decision mapping and updated list
  return, and pending permissions causing a waiting session status.
- Frontend seams: pure logic exported from the existing frontend logic module for draft keying and
  payload, save/restore/clear decisions, missing-image placeholder cleanup and renumbering, draft
  home isolation, Stop visibility/disabled state, permission view/pager/decision payload/error
  mapping, and composer gating; plus the existing frontend markup contract tests for the Stop
  button attributes/icons and permission card structure. Tests cover save/restore/clear, missing
  image fallback, no cross-session/Homes leak, send failure retention, Stop states and permission
  card paging/actions/error states.
- Existing embedded JavaScript syntax checks, static attribute/tone checks, Go tests, and misoapi
  doc drift checks in the repo verification script remain the final gate. `doc/api.md` is
  regenerated with the new endpoints and messages field.
- Further verification should exercise the frontend diff in a browser against isolated data per
  the dev-flow frontend verification guidance, covering desktop and narrow layouts.

## Required Skills

- `miso` — backend web handlers, domain layer, OpenCode client conventions and generated API.
- `tdd` — red-before-green implementation loop at the confirmed seams.
- `code-review` — repository code review rules, read before writing and reviewing.

## Acceptance Criteria

- [x] Unsent Agent Chat composer text and staged images persist per session in localStorage,
      restore when the chat reopens, and do not leak across sessions or ticketless New Chat Homes.
- [x] Ticketless New Chat drafts persist per Home name and restore when that Home's New Chat
      opens.
- [x] Drafts clear on successful send, on the exit action, and when the composer becomes empty;
      failed sends keep the draft and composer content.
- [x] Restoring a draft drops only images the server no longer has, keeps text and remaining
      images, removes and renumbers placeholder tokens, and rewrites the cleaned draft; sending is
      blocked while restore validation runs.
- [x] Agent Chat shows an icon-only Stop button in the composer only while working on desktop and
      mobile; it is disabled in flight and surfaced errors use the existing chat error UI.
- [x] `POST /ticket/agent-chats/messages/abort` interrupts the root and active descendant sessions
      with `resume=false`, returns `interrupted=false` with success when idle, maps unknown chat and
      opencode failures, and leaves tmux, input, and Queued Messages untouched.
- [x] After Stop, transcript stays, status returns idle, and the next message continues the same
      session; Cancel Queued Message remains independent.
- [x] Agent Chat messages include `pendingPermissions` from opencode, filtered to the chat's
      session tree and location, with the full request fields; waiting status counts them until
      answered.
- [x] `POST /ticket/agent-chats/permissions/reply` maps once/always/reject to opencode's permission
      reply, validates the chat and pending request, maps failures like forms, and returns the
      updated pending list.
- [x] Permission requests render as pager cards showing message/action/resources/command and
      Allow once / Always / Deny; actions disable in flight, answer clears the card and restores
      the composer, errors show inline or clear stale cards, and Question Form behavior and scroll
      are preserved.
- [x] `permission.asked` marks the root Agent Chat unread, `permission.replied` refreshes it, and
      opening the chat clears unread as usual.
- [x] Backend and frontend tests cover all behaviors above, including fake opencode and missing
      image fallback; `doc/api.md` matches generated registration and the repo verification script
      passes.

## Out of Scope

- Server-side draft storage, cross-device draft sync, or draft migration between browsers.
- Persisting question-form answers, slash-command input history, or other Agent Chat UI state.
- Changing opencode's interrupt, inbox, permission evaluation, or permission save semantics.
- Adding a Deny feedback message field, permission history/settled cards, or permission management
  outside Agent Chat.
- Cancelling queued messages from Stop, or changing the existing Cancel Queued Message behavior.
- Answering permission requests outside the Agent Chat UI or API.

## Further Notes

- Ticketbox tickets worked in this run, in order: 201MATTJJ29AM0YXE3MWY784781 (drafts),
  201MATSC4RT7Q5ZC7XE86W7NEBQ (Stop), 201MATSC4RAKAZ0DS12Q7C2JDFN (Permission Requests).
- The opencode v2.6.4 API was verified against its live OpenAPI document: permission list
  `GET /api/permission/request?location[directory]` returns `{location, data: Permission.Request[]}`;
  permission reply `POST /api/session/{sessionID}/permission/{requestID}/reply` takes
  `{decision: "once"|"always"|"reject", message?}` and returns 204; session interrupt
  `POST /api/session/{sessionID}/interrupt?resume=true|false` returns `{interrupted}`. Event
  schemas carry `permission.asked` with top-level `sessionID` and `permission.replied` with
  `sessionID`, `requestID` and `reply`.
