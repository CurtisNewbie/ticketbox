# Agent Chat Interrupt Polish

**Status:** done

## Problem Statement

After using Stop in Agent Chat, the interrupt affordance is hard to notice and discover. The Stop
button looks like an ordinary muted icon button, the title does not mention the keyboard shortcut,
pressing Escape closes the Agent Chat dialog instead of interrupting, and an interrupted turn
leaves no visible hint in the transcript that it was interrupted.

## Solution

Make the Stop button red and label its title/aria `Stop (Esc)`. While Agent Chat is open, capture
Escape so it never closes the chat: while working it triggers Stop, and when idle or waiting it does
nothing. Expose whether the root session outcome is `interrupted` with the Agent Chat messages and
render a visible `Interrupted` marker after the interrupted turn, persisted from opencode so it
survives reloads until the next run changes the outcome.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want the Stop button to look destructive in red, so that I notice it as
   the interrupt control rather than a neutral action.
2. As an Agent Chat user, I want the Stop button title and aria-label to read `Stop (Esc)`, so that
   I can discover the keyboard interrupt.
3. As an Agent Chat user, I want Escape to interrupt the running turn while Agent Chat is open, so
   that I can stop work without reaching for the mouse.
4. As an Agent Chat user, I want Escape to never close the Agent Chat dialog or split panel, so that
   a stop attempt does not lose my place in the conversation.
5. As an Agent Chat user, I want Escape to do nothing when the chat is idle, waiting, unavailable, or
   a ticketless New Chat draft, so that only a running turn is interrupted.
6. As an Agent Chat user, I want Escape while an abort is already in flight to do nothing, so that
   repeated presses do not send duplicate interrupts.
7. As an Agent Chat user, I want other dialogs, menus, and the slash-command autocomplete to keep
   their existing Escape behavior, so that the Agent Chat change does not break overlay precedence.
8. As an Agent Chat user, I want Stop failures through Escape to use the existing chat error row and
   keep the dialog open, so that failed interrupts are handled like the Stop button.
9. As an Agent Chat user, I want a clear `Interrupted` marker after the last assistant message of a
   stopped turn, so that I can see where the turn was interrupted.
10. As an Agent Chat user, I want the marker after the last message when an interrupted turn has no
    assistant message yet, so that stopping before any reply still leaves a hint.
11. As an Agent Chat user, I want the `Interrupted` marker to persist after reload while opencode
    reports the root session outcome as interrupted, so that the hint is not only a transient browser
    effect.
12. As an Agent Chat user, I want the marker hidden when no messages exist or while the chat is
    actively working or waiting, so that stale or premature hints do not appear.
13. As an Agent Chat user, I want the red Stop button, Escape interrupt, and `Interrupted` marker on
    desktop and narrow layouts, so that both control surfaces behave the same.
14. As an Agent Chat user, I want queued messages, drafts, transcript content, and status behavior
    otherwise unchanged, so that this polish does not disturb existing Agent Chat behavior.
15. As an API consumer, I want the Agent Chat messages response to expose the root session's
    interrupted state as a documented boolean, so that clients can render the same hint.

## Implementation Decisions

- Add an `interrupted` boolean to the Agent Chat messages response. It is true only when the root
  session's opencode `outcome` is `interrupted`; empty, `succeeded`, `failed`, and descendant
  outcomes produce false. It is read live with the existing session tree root lookup; no Ticketbox
  storage, cache, lock, or schema change is added. Every page of messages (including cursor pages)
  returns the current root outcome state.
- The frontend stores `interrupted` from the messages response and renders a standalone transcript
  marker whose text is exactly `Interrupted`, visually distinct from chat bubbles (muted separator
  treatment, not a user/assistant bubble). The marker is inserted after the last assistant message
  in the merged message list, or after the last message when there is no assistant message; no
  marker is rendered when there are no messages. The marker renders before queued message rows.
- The marker is hidden while the chat's session status is `working` or `waiting`, so a stale
  interrupted outcome cannot appear during the next run or while a question/permission is pending.
  It is visible when the payload reports interrupted and the chat is otherwise shown (idle,
  error, or no active status).
- The Stop button keeps its icon-only bordered composer action-row placement, visibility only while
  working, and disabled in-flight behavior. It uses the danger red styling in light and dark themes
  and its title and aria-label are both `Stop (Esc)`.
- Escape handling extends the existing topmost-overlay Escape dispatch. When Agent Chat is the
  topmost open view (modal dialog or split panel) and no other dialog/menu/autocomplete has consumed
  Escape, Escape is always consumed and never closes Agent Chat: if the chat status is `working`,
  it invokes the same abort action as clicking Stop (respecting the in-flight guard); otherwise it
  is a no-op. The Agent Chat dialog prevents its native cancel event from closing it. Existing Escape
  handling for other dialogs, menus, confirmations, comment actions, and slash-command autocomplete
  is unchanged; closing via Close button, backdrop, or existing navigation still works.
- Stop success/failure refresh, error mapping, queued messages, drafts, and transcript behavior stay
  unchanged; Escape uses the same abort path and error row.

## Contracts

### Data

No Ticketbox table, column, index, default, or database migration changes. The cardinality of the
new state is one live boolean per Agent Chat messages request, derived from the one opencode root
session outcome (`interrupted | succeeded | failed`); it is not stored in Ticketbox.

### Interfaces

`GET /ticket/agent-chats/messages` adds one field to the existing response; all existing fields and
errors are unchanged.

| Field | Type | Notes |
|---|---|---|
| `interrupted` | boolean | Non-null; true only when the root opencode session outcome is `interrupted`; current value on every cursor page |

Upstream opencode session detail/list contracts consumed:

| Operation | Request | Response |
|---|---|---|
| Root session detail | Existing session tree root lookup | Session info carrying `outcome` (`interrupted`, `succeeded`, `failed`, or empty) |
| Session list | Existing session list lookup used by the session tree | Descendant outcomes are ignored for the marker |

Frontend DOM contract:

| Element | Contract |
|---|---|
| Stop button | Existing composer action-row icon button; danger red styling; title and aria-label `Stop (Esc)`; visible only while working, disabled while abort is pending |
| Interrupted marker | Transcript element with class `agent-chat-interrupted-marker`, text exactly `Interrupted`, rendered after the target message, `role="status"` |

### Config

N/A — no new configuration keys, defaults, or domains. Existing opencode endpoint discovery, timeout,
auth, and HTTPS/Remote gating apply unchanged.

## Invariants

- `interrupted` is true only for the root session outcome `interrupted`; descendant outcomes never
  set it, and the field is always present as a boolean.
- Escape never closes Agent Chat, in dialog or split presentation; while working it triggers the
  same abort request as Stop, and otherwise it changes nothing.
- Escape respects existing overlay precedence: a topmost other dialog/menu/command list consumes
  Escape first, and the Agent Chat handler only acts when Agent Chat would otherwise be the target.
- Escape while abort is in flight does not issue a duplicate request; Stop errors still surface in
  the existing chat error row.
- The Stop button remains visible only while working and disabled in flight; its red styling and
  `Stop (Esc)` labels do not alter working status detection.
- The `Interrupted` marker never appears without messages, appears at most once, follows the last
  assistant message (falling back to last message), is hidden while working or waiting, and does not
  reorder or replace existing transcript entries, queued messages, drafts, or forms.
- The marker and Stop behavior are identical on desktop and narrow layouts.

## States and failure

- Marker states: absent (no messages, interrupted false, or chat working/waiting), visible (root
  outcome `interrupted` and chat not working/waiting). Reload re-reads opencode root outcome; if
  the outcome changes to `succeeded`/`failed`/empty the marker disappears. Messages failures keep
  the existing messages GET error behavior.
- Escape states: topmost Agent Chat + working + not pending → abort request starts, Stop disabled
  through refresh; topmost Agent Chat + working + abort pending → consumed, no request; topmost
  Agent Chat + any non-working status → consumed, no request, chat stays open; other overlay
  topmost → existing Escape behavior unchanged. Abort failure shows the existing chat error row and
  leaves the dialog open; retry with Escape is allowed once the request settles.
- Stop button states keep existing visibility/disabled rules; styling and labels change only.
- Unavailable opencode during messages GET keeps existing `AGENT_SERVICE_UNAVAILABLE` behavior; no
  new failure code is introduced.

## Boundaries

- Ticketbox owns the messages response field, the Agent Chat UI, Escape/overlay handling, Stop
  button styling/labels, and the transcript marker. No writes to opencode are added beyond the
  existing abort endpoint; no Ticketbox database change.
- OpenCode owns the root session `outcome` values and their update timing. The outcome is read live
  on each messages request; no cache or snapshot is used. If opencode is down, messages GET follows
  its existing failure path.
- Escape ordering is owned by the existing topmost-dialog/menu dispatch in the frontend; Agent Chat
  adds its handling only at the point where it would otherwise close the chat.
- Abort ordering, locking, error mapping, and queued-message behavior are unchanged from the shipped
  Stop feature.

## Testing Decisions

- Tests verify behavior through public interfaces and existing seams, not private helpers or
  side-channel database checks. Expected values come from the spec and known fixtures.
- Backend domain seam: Agent Chat messages against the existing fake opencode HTTP server and
  temporary SQLite — `interrupted` true for root outcome `interrupted`, false for empty/succeeded/
  failed and descendant-only interrupted outcomes, same value on cursor pages, existing messages
  fields/errors unchanged, and existing session tree behavior preserved.
- Backend web seam: messages endpoint JSON includes non-null boolean `interrupted`; generated API doc
  and registration stay in sync.
- Frontend logic seam: exported pure helpers in the existing frontend logic module and the existing
  frontend test module — messages data parsing of `interrupted`, marker placement/visibility rules,
  Escape action decisions for modal dialog and split panel (working, idle, waiting, abort pending,
  topmost other overlay, command autocomplete), Stop button state with red styling/labels.
- Frontend markup/DOM seam: existing embedded markup contract tests over the page — danger styling
  on Stop, title/aria `Stop (Esc)`, marker class/text/role, dialog cancel prevention and Escape
  wiring; existing embedded harness tests where available.
- Final gate: `./scripts/check.sh` (Go tests, build/install checks, misoapi drift, embedded JS/static
  checks, frontend tests) and browser verification against isolated data per
  `doc/agents/frontend-verification.md` on desktop and narrow layouts, including Escape interrupt,
  Escape idle no-close, red Stop button, and `Interrupted` marker persistence across reload.

## Required Skills

- `miso` — backend web handler/domain conventions and generated API.
- `tdd` — red-before-green implementation at the confirmed seams.
- `code-review` — repository review rules before writing and reviewing.

## Acceptance Criteria

- [x] `GET /ticket/agent-chats/messages` includes non-null boolean `interrupted`, true only when the
      root opencode session outcome is `interrupted`, on every page, with existing response fields
      and failures unchanged.
- [x] The Agent Chat transcript shows one standalone `Interrupted` marker after the last assistant
      message of an interrupted turn (or last message if no assistant message), hidden without
      messages and while working or waiting, and persisted across reload from opencode outcome.
- [x] The Stop button uses red danger styling and has title and aria-label `Stop (Esc)`, keeping
      icon-only composer placement, working-only visibility, and disabled in-flight state on desktop
      and narrow layouts.
- [x] Escape in Agent Chat never closes the dialog or split panel; while working (and not pending)
      it triggers the same abort as Stop, otherwise it does nothing, with existing errors shown in
      the chat error row.
- [x] Existing Escape behavior for other dialogs, menus, confirmations, and slash-command
      autocomplete remains unchanged; Close button and backdrop close still work.
- [x] Drafts, queued messages, forms, permissions, Stop endpoint behavior, and existing transcript
      layout are unchanged.
- [x] Backend domain/web tests, frontend logic/markup tests, `doc/api.md` generation, `./scripts/check.sh`,
      and desktop/narrow browser verification all pass.

## Out of Scope

- Changing abort endpoint semantics, interrupt ordering, queued-message handling, or Stop error codes.
- Persisting per-message interrupted flags beyond opencode's root session outcome.
- Changing Escape behavior outside Agent Chat or adding keyboard shortcuts for other Agent Chat actions.
- Changing the Stop icon glyph, button placement, or non-Agent-Chat danger styling.
- Server-side UI state, schema changes, or config keys.

## Further Notes

- Ticketless spec: no tickets; the acceptance criteria are the close-out checklist.
- This is a follow-up to the shipped Agent Chat drafts, Stop, and Permission Requests feature.
- Source feedback: Stop should be red, title/aria should hint Escape, Escape should interrupt instead
  of closing the chat, and an interrupted turn needs an `Interrupted` hint.
