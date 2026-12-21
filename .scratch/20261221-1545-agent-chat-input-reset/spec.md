**Status:** done

## Problem Statement

The Agent Chat dialog uses one shared message composer. Opening another Agent Chat from the Agents
tab or from a ticket's View dialog replaces the chat state but leaves the unsent text in the
composer. Text typed for one session stays visible in the next session's chat, and pressing Enter
can send that text to the wrong agent session. Closing and reopening an Agent Chat also brings the
old text back.

## Solution

Every valid Agent Chat open starts with an empty message composer. Opening a different session,
reopening the same session, or opening a chat from the Agents tab or ticket View dialog clears any
unsent text before the dialog is shown. Blank session ids remain no-ops. Sending behavior within one
session stays unchanged: a successful send clears the composer, and a failed send keeps the text.
No per-session unsent composer text is kept; switching chats discards unsent text.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want switching to another Agent Chat to start with an empty message
   composer, so that text typed for one session is not left in another session's chat.
2. As a ticketbox user, I want pressing Enter in a newly opened Agent Chat to send only text I typed
   for that session, so that an earlier session's unsent text is never sent to the wrong agent.
3. As a ticketbox user, I want closing and reopening an Agent Chat to start with an empty composer,
   so that stale text does not reappear later.
4. As a ticketbox user, I want Agent Chat opened from the Agents tab and from a ticket View dialog
   to clear the composer the same way, so that both entry points behave consistently.
5. As a ticketbox user, I want a failed send to keep my text in the same session's composer, so that
   I can retry without retyping.
6. As a ticketbox user, I want the composer cleared before the chat dialog becomes visible, so that
   the previous session's text never flashes in the new session.
7. As a ticketbox user, I want opening an Agent Chat with an empty session id to do nothing, so that
   invalid opens do not disturb the current composer.
8. As a ticketbox user, I want switching chats while a send is still in flight to leave the new
   session's composer untouched by the old send outcome, so that stale responses cannot restore old
   text.
9. As a ticketbox user, I want Agent Chat to keep working without new server endpoints or stored
   unsent text, so that switching remains local to the UI.

## Implementation Decisions

- The Agent Chat message composer is one ephemeral textarea shared by every Agent Chat session; it
  is not persisted locally or on the server and has no per-session map of unsent composer text.
- Opening an Agent Chat with a trimmed, non-empty session id clears the composer to empty before the
  chat dialog is shown and before fresh chat state is rendered. Clearing happens for every valid
  open, whether from the Agents tab, from a ticket View dialog, or by reopening the same session.
- Opening an Agent Chat with a blank or whitespace-only session id remains a no-op: the dialog,
  current session, chat state and composer value stay unchanged.
- Send behavior stays as specified by the shipped Agent Chat behavior: send reads trimmed composer
  text, success clears the composer, and failure keeps the text in the same session's composer.
- Existing session/state identity guards around asynchronous send and history responses remain the
  authority for stale results; clearing on open does not need extra server coordination, and a late
  result from an earlier session must not restore text into the newly opened session.
- Clearing occurs only on a valid Agent Chat open; the dialog close path does not keep a separate
  memory of unsent composer text, and hidden composer text after close is cleared by the next valid
  open.
- No new pure frontend logic helper is required for the clear itself; the behavior lives in the
  Agent Chat open operation and is tested by executing that operation against a minimal fake DOM.

## Contracts

### Data

N/A — no persisted data changes. The composer is ephemeral frontend DOM state; no storage, unsent
composer text record, API payload or database shape is added or changed. Cardinality: each browser
page holds one shared composer value; no backend key addresses it.

### Interfaces

| Interface | Request | Response | Failure codes |
|---|---|---|---|
| Agent Chat open | trimmed session id string from the Agents tab row/session action or ticket View Chat action | valid non-empty id opens the Agent Chat dialog with the composer empty before the dialog is shown | empty/whitespace id is a client no-op; no server call and no composer change |
| Agent Chat composer send | existing message text and open session id | unchanged: text sent to the open session; success clears composer; failure keeps text for that session | existing Agent Chat send error handling unchanged |

### Config

| Key | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|
| None | — | — | — | — | No new configuration keys, limits or feature flags are introduced. |

## Invariants

- Every valid Agent Chat open starts with an empty message composer, regardless of the previously
  open session, whether the dialog was closed, or whether the same session is reopened.
- Unsent text from session A is never visible in session B and is never sent to session B.
- A failed send in the currently open session preserves that session's text; a successful send
  clears it.
- Stale asynchronous send outcomes or history responses from an earlier session never restore text
  into the newly opened session's composer.
- A blank or whitespace-only session id open changes neither the dialog nor the composer.
- No Agent Chat server API, opencode call, database shape or stored unsent composer text changes.

## States and Failure

- Valid open from session A with unsent text to session B: composer becomes empty before the dialog
  shows; B loads normally and any send uses only newly typed text.
- Valid reopen of session A after close: composer becomes empty; stale text from before close does
  not return.
- Blank/whitespace session id: no dialog open, no state or composer change.
- Send failure while session A remains open: text stays for retry, existing error remains shown.
- Send failure/success resolving after switching to session B: existing async guards discard the
  stale result for A; B's composer stays as the user left it.
- History load failure for B after open: composer remains empty and B's existing unavailable/retry
  behavior is unchanged.

## Boundaries

- **Frontend Agent Chat dialog**: owns the shared composer and its reset on every valid open, before
  showing the dialog; owns discard of unsent text on session switch.
- **Agent opencode integration**: unchanged. No read/write ordering, lock or cache exists for the
  composer; ticketbox sends only the text present when the user submits, as before.
- **Server API and storage**: unchanged. No endpoint, payload, schema or unsent composer text
  handling is added; a failed send still reports through the existing send path.

## Testing Decisions

- Tests verify observable composer behavior, not private implementation details: opening a valid
  Agent Chat leaves the composer empty before the dialog shows, while a failed send in the same
  session still preserves text.
- Seam: a Node test in the existing frontend test suite extracts the real Agent Chat open operation
  from the embedded frontend and executes it in a VM context with minimal fake DOM and stubbed
  dialog/render/load calls. The fake composer starts with unsent text; the test asserts opening a
  valid session clears it before `showDialog` is called, reopening the same session clears it,
  blank/whitespace session ids leave the composer and dialog unchanged, and stale async outcomes
  after a switch do not touch the new composer. This catches the exact bug path in the embedded
  script without a browser; it does not verify browser rendering, focus or CSS, which are out of
  scope. Prior art: the existing Node frontend tests and embedded markup structural checks.
- The regression test must fail red before the fix (already reproduced with a throwaway harness:
  opening session B after typing in session A left the unsent text in the composer) and must fail
  again if clearing on open is reverted.
- Existing Go tests, frontend logic tests, embedded JS syntax, input-attribute and status-tone
  checks, and repository checks continue to pass; no backend test seam is added because no backend
  behavior changes.

## Required Skills

None — AGENTS.md already requires `miso` for this repo; this change is frontend-only.

## Acceptance Criteria

- [x] Opening any valid Agent Chat from the Agents tab or ticket View Chat clears the message
      composer before the Agent Chat dialog is shown.
- [x] Unsent text typed in session A does not remain visible or get sent when switching to session
      B through any Agent Chat entry point.
- [x] Closing and reopening the same or another Agent Chat starts with an empty composer.
- [x] Opening an Agent Chat with a blank or whitespace-only session id is a no-op and leaves the
      composer and dialog unchanged.
- [x] A failed send in the same session still keeps composer text; a successful send still clears
      it; stale async results after switching do not restore old text.
- [x] A frontend regression test executes the real Agent Chat open operation with a fake composer
      and fails if the open-time clearing is reverted.
- [x] Existing Go tests, frontend tests and repository checks pass; no backend, API, schema or
      stored unsent composer text change is introduced.

## Out of Scope

- Per-session unsent composer text or remembering unsent text per Agent Chat.
- Adding attachments, images, drag/drop, auto-grow or a send button to the Agent Chat composer.
- Changing send semantics, retry behavior, history loading, unread handling, form rendering or the
  shipped Agent Chat server endpoints.
- A separate composer-clearing action on dialog close beyond the next valid open.
- Browser visual/focus verification or changes to Agent Chat layout.

## Further Notes

The shipped Agent Chat spec is frozen and remains unchanged; this change gets its own ticketless
spec in the feature lane. Diagnosis: `openAgentChat` resets Agent Chat state and sequences but did
not touch the shared composer value. The mini repro used in diagnosis executed the real embedded
`openAgentChat` function with a fake composer holding unsent text; after opening a second session
the composer still held the first session's text, confirming the bug before the fix.
