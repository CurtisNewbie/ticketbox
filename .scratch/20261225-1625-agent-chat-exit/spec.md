**Status:** done

## Problem Statement

An Agent Chat attached to a live tmux window can be closed only through the Agents row menu's Close
Tmux action. In the chat dialog, typing `exit` sends a message to the agent, and there is no
keyboard-compatible way to close the chat's tmux window and leave the dialog.

## Solution

When the opened Agent Chat has a closable tmux window, sending a message whose trimmed text is
`exit` (case-insensitive) with no staged images closes the tmux window instead of sending the
message, then closes the Agent Chat dialog. No confirmation is shown. Closing succeeds through the
existing close-tmux operation, so the tmux window closes and the dialog closes like the Close
button, returning to the underlying view (Agents page when opened from Agents).

When the Agent Chat has no closable tmux window, sending an Exit clears the composer and does
nothing else: nothing is sent and no close request is made. A send whose text is not Exit, or that
carries staged images, keeps the existing send behavior. If the close request fails, the dialog
stays open, the composer is cleared, and the close error appears in the dialog's error row.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user whose chat has a closable tmux window, I want sending `exit` to close the
   tmux window and leave the chat dialog, so that I can stop the attached agent from the composer
   without opening the row menu.
2. As an Agent Chat user, I want sending `exit` to not send a message to the agent, so that the
   agent never receives `exit` as a prompt and no bubble appears in history.
3. As an Agent Chat user, I want the trigger to be the trimmed text `exit` regardless of letter
   case, so that `exit` and ` EXIT ` behave the same.
4. As an Agent Chat user, I want sending `exit` to skip confirmation, so that closing the tmux
   window is a single send action.
5. As an Agent Chat user whose chat has no closable tmux window, I want sending `exit` to clear
   the composer and do nothing else, so that no message is sent and no close request fails.
6. As a Home New Chat user whose chat has not launched yet, I want sending `exit` to clear the
   draft composer without starting a session or tmux window, so that an Exit never launches work.
7. As an Agent Chat user, I want text that only contains `exit` with other words, or carries
   staged images, to still send as a normal message, so that only an exact Exit changes behavior.
8. As an Agent Chat user, I want slash forms and other exit words (`/exit`, `quit`, `:q`) to stay
   normal sends and Commands, so that this change covers only the Exit term.
9. As an Agent Chat user, I want `exit` to work for any Agent Chat that reports a closable tmux
   window (ticket-linked, Home-attached, or linked cleared), so that the action follows the same
   closable state as Close Tmux.
10. As an Agent Chat user, I want the existing close-tmux operation to run on Exit, so that tmux
    shutdown, Home detach, Agent Chat retention/removal and change notifications match Close Tmux.
11. As an Agent Chat user, I want a successful Exit to close the Agent Chat dialog like the Close
    button, returning to the underlying view, so that closing the dialog keeps its existing
    refresh and read behavior.
12. As a Ticket View user opening a chat from a ticket, I want a successful Exit to close only the
    Agent Chat dialog and return to the ticket View dialog, so that I do not lose my ticket
    context.
13. As an Agent Chat user, I want a failed close to keep the dialog open, clear the composer, and
    show the close error in the dialog error row, so that I see why nothing closed and can retry by
    sending `exit` again.
14. As an Agent Chat user, I want a pending Exit close to block duplicate sends and disable the
    composer, so that one chat cannot start two close requests.
15. As an Agent Chat user, I want stale close responses after switching or closing the chat to be
    ignored, so that another chat or dialog is never affected.
16. As an Agent Chat user, I want a close error cleared by the next send or reopen, so that an old
    failure does not stay on screen.
17. As an Agent Chat user, I want an Exit to create no optimistic pending bubble and no queued
    message, so that chat history stays unchanged.
18. As an Agent Chat user, I want composer key behavior (Enter send, Shift+Enter newline, Ctrl+C
    clear, IME composition), image handling, slash-command autocomplete, reply suggestions,
    queued-message cancel and question forms to stay unchanged, so that this change only adds
    Exit.
19. As an Agents row user, I want the row menu's Close Tmux action and its pending/confirmation
    behavior to stay unchanged, so that the row workflow is untouched.
20. As a ticketbox maintainer, I want no backend, API, storage, schema or configuration change, so
    that this remains a local frontend interaction over the existing close endpoint.
21. As a ticketbox maintainer, I want the matching rule and the dialog send/close wiring pinned by
    frontend tests, so that a later composer change cannot regress Exit.

## Implementation Decisions

- **Exit trigger**: a send is an Exit when its trimmed text equals `exit` case-insensitively and
  it carries no staged Agent Chat Images. Detection runs after the existing send gate and composer
  validation (pending uploads, image cap, empty draft) and before any optimistic pending bubble,
  payload or message request is built. Other text, `exit` with staged images, `/exit`, `quit`,
  `:q`, and any text with extra words keep the existing send path.
- **Closable state**: use the opened Agent Chat's existing closable-tmux state (the same source
  that drives Close Tmux visibility/enablement and the `canCloseTmux` entry field). Exit closes
  only when the chat reports a closable tmux window; a missing entry or a false closable state
  treats the chat as not attached.
- **Not attached**: an Exit on a not-attached chat clears the composer, clears command and
  completion UI, shows no error, makes no close request and sends no message. A Home New Chat draft
  that has not launched is not attached, so Exit clears its draft text and does not start a
  session or tmux window.
- **Close on attached**: an Exit on a closable chat clears the composer, marks the dialog's Exit
  close pending, shows no send error, and calls the existing close-tmux endpoint with the opened
  chat's session id. It creates no optimistic pending bubble and makes no message send request.
  The composer is disabled while the Exit close is pending and duplicate Exit or other sends are
  ignored; the row Close Tmux pending state stays independent.
- **Success**: on a successful close response, close the Agent Chat dialog through the existing
  dialog-close path (the same path the Close button uses), which returns to the underlying view and
  keeps existing read/refresh behavior. Do not force switching to the Agents tab.
- **Failure**: on a failed close response, keep the dialog open, clear the composer (already
  cleared before the request), clear the pending state, and show the error message using the
  existing close-tmux error mapping in the Agent Chat dialog's error row. No retry button is added;
  sending Exit again retries. The error clears on the next send or reopen.
- **Stale responses**: a close response that settles after the dialog closed or switched to another
  session is ignored.
- **No backend/API/storage change**: reuse the existing close-tmux endpoint and its failure
  mapping; no new endpoint, payload field, table, config key or documentation generation change.

## Testing Decisions

A good test checks observable behavior at an agreed seam and fails when the behavior reverts.

- **Pure frontend logic seam**: extend the existing node frontend logic suite with the Exit
  matching/outcome rule: trimmed case-insensitive `exit` with no images is Exit; other text,
  `exit` with images, `/exit`, `quit` and `:q` are not; a closable chat reports close, a
  non-closable or missing chat reports ignore (clear without request). Catches the rule but not the
  dialog wiring.
- **Embedded page DOM seam**: extend the existing inline-script fake-DOM harness for Agent Chat
  send/close: Exit on a closable chat clears the composer, calls the existing close endpoint, makes
  no message request, creates no pending bubble, and closes the dialog on success; close failure
  keeps the dialog open with cleared composer and error in the error row; a non-closable chat and
  an unlaunched Home New Chat draft clear the composer with no request or launch; non-Exit text and
  `exit` with images still send normally; a pending close blocks duplicate sends and stale
  responses are ignored; existing send, queued-message, cancel, autocomplete and dialog-close
  tests stay green. Catches DOM/fetch wiring; misses real browser rendering.
- **Backend**: no new Go test seam; the existing close-tmux endpoint tests keep covering server
  behavior.
- **Prior art**: existing Agent Chat send, dialog, Close Tmux and Home New Chat frontend logic and
  DOM-harness tests in the frontend test suite.
- **Browser check**: the DOM harness covers the interaction; a real browser check is optional
  unless the user asks for one, following frontend-verification.

These seams are proposed for confirmation before implementation.

## Contracts

### Data

N/A — no table, column, JSON payload, endpoint field or persisted state changes. Existing Agent
Chat entry fields (`sessionId`, `canCloseTmux`) are read, not changed.

### Interfaces

| Interface | Contract |
|---|---|
| Agent Chat composer send | Trimmed case-insensitive `exit` with no images and a closable chat: no message request, one existing close request. Same text without a closable chat: no message request, no close request, composer cleared. All other input: existing message/Command/first-message path unchanged. |
| Existing close-tmux endpoint | Request and response unchanged; called with the opened chat's session id. Failure codes/messages map to the Agent Chat error row; success keeps existing tmux close, Home detach, Agent Chat retention/removal and change notifications. |
| Agent Chat dialog error row | Shows the mapped close error on failure; keeps existing load/attach/send error behavior and retry visibility. |

### Config

N/A — no configuration key is added or changed.

## Invariants

- An Exit never sends a message request and never creates a pending bubble, queued message or
  history entry.
- An Exit acts only when the opened chat reports a closable tmux window; a false or missing state
  sends nothing and closes nothing.
- A successful Exit closes the Agent Chat dialog; a failed Exit keeps it open and shows an error.
- Exit requires no confirmation.
- The composer is cleared for every Exit attempt, whether it closes, is ignored or fails.
- Other send paths, slash Commands, image handling, queued-message cancel, question forms and row
  Close Tmux behavior stay as shipped.
- No backend, API, storage, schema or configuration contract changes.

## States and failure

The dialog uses its existing composer and chat states plus an Exit-close pending state. Sending an
Exit is valid only when the composer is enabled by the existing send gate and validation. When the
chat is not closable, the composer clears and state returns to idle with no error. When closable,
the dialog enters close-pending, blocks further sends, calls the existing close endpoint, and
returns to idle on failure with the mapped error shown; on success it closes through the existing
dialog-close path. The server keeps its existing close orchestration and ordering: observe the
chat, resolve spawn/Home tmux targets, verify live windows, kill the resolved live window(s), and
persist Home detach or stopped state and linked/detached Agent Chat retention; any server failure
leaves UI state as in the failure path above. Stale responses after close or session switch are
ignored. Retry is sending Exit again. Partial success follows the existing close endpoint's
published semantics, not new behavior.

## Boundaries

- **tmux**: the frontend makes no tmux call; the existing close endpoint resolves and kills only
  live tmux window(s) for the chat and never kills a tmux session. Closing a Home-attached chat
  clears its target; a linked chat stays listed; a detached ticketless chat is removed, all as
  shipped. Precondition check uses the cached closable state; the endpoint re-validates live tmux
  windows and its failure surfaces in the dialog.
- **opencode**: an Exit sends no prompt or Command to opencode; the opencode session data stays
  untouched. Closing the tmux window ends the attached TUI process as the existing close action
  does.
- **SQLite**: no new write path; existing close persistence runs through the existing endpoint.
- **Orchestration and ordering**: the frontend owns the interaction order (gate/validate → detect
  Exit → read closable state → if not closable clear and stop → clear, mark pending → call existing
  endpoint → success close dialog / failure show mapped error and keep dialog). No backend lock,
  cache or new cross-system write is added; the existing close endpoint owns server ordering and
  state changes.

## Required Skills

None beyond the repo's `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] Sending trimmed case-insensitive `exit` with no images in an Agent Chat with a closable tmux
      window makes no message request, closes the tmux window through the existing close endpoint,
      and closes the Agent Chat dialog on success without confirmation.
- [x] A successful Exit closes only the Agent Chat dialog, returning to the underlying view, and
      creates no pending bubble, queued message or history entry.
- [x] Sending `exit` in a chat with no closable tmux window, including an unlaunched Home New Chat
      draft, clears the composer and makes no message, close or launch request.
- [x] Non-Exit text, `exit` with staged images, `/exit`, `quit` and `:q` keep existing send or
      Command behavior.
- [x] Close failure keeps the dialog open, clears the composer, shows the mapped close error in the
      Agent Chat error row and ignores stale responses; the error clears on the next send or
      reopen.
- [x] A pending Exit close disables the composer and blocks duplicate sends; the row Close Tmux
      behavior stays unchanged.
- [x] Frontend logic and DOM-harness tests cover Exit behavior and existing Agent Chat tests pass;
      no backend/API/schema/config or generated documentation change is needed.

## Out of Scope

- Confirmation dialogs for Exit.
- Intercepting `quit`, `:q`, `/exit` or any other text; changing slash Commands, OpenCode TUI exit
  behavior or command autocomplete.
- Backend endpoint, payload, database schema, config or API documentation changes.
- Changing row menu Close Tmux behavior or opencode session data.
- Auto-closing the dialog when a tmux window disappears externally.
- Switching tabs after Exit; dialog close returns to the underlying view.

## Further Notes

Ticket 201MAP46NKNFJNHT6YWF4394ZE3. This is a change to shipped Agent Chat behavior and gets its
own record directory; shipped Agent Chat specs stay untouched. The Glossary gains an **Exit** term.
