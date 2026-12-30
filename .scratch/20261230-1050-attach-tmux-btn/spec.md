**Status:** done

# Spec: Agent Chat terminal icon button for attach and focus

## Problem Statement

The Agent Chat dialog footer shows an `Attach` text button only while the chat is Not Running, to
revive its opencode session in a new tmux window. On the desktop version, once the tmux window
exists the button disappears, so the user cannot bring that tmux session back to the foreground
from the chat. The text button also takes more footer space than its action warrants next to the
other icon-only footer controls.

## Solution

Turn the Agent Chat footer Attach control into a small icon-only terminal button. On local/desktop
access the button stays visible while the chat is Running because clicking it again focuses the
chat's tmux window like Show Agent: it verifies the window, selects it for attached tmux clients
and brings the terminal app to the front, or opens macOS Terminal attached when no client is
connected. While the chat is Not Running the button keeps its existing revive behaviour. On Remote
Session access the button keeps today's visibility, showing only for a Not Running chat. Tooltip
and accessible label are `Attach` for revive and `Focus Terminal` for focus.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want the footer Attach control to be a small terminal icon button, so
   that the footer stays compact and the action is recognizable as tmux/terminal focused.
2. As a local or desktop Ticketbox user, I want the terminal button always visible in the Agent
   Chat footer, including while the chat is Running, so that I can return to the tmux session
   without opening the ticket.
3. As a local or desktop Ticketbox user, I want clicking the terminal button on a Running chat to
   select its tmux window for attached clients and activate the terminal app, matching Show Agent,
   so that the tmux session comes to the foreground.
4. As a local or desktop Ticketbox user with no tmux client attached, I want clicking the terminal
   button on a Running chat to open macOS Terminal attached to the chat's tmux window, so that I
   can see the running session.
5. As a Ticketbox user with a Not Running chat, I want clicking the terminal button to keep the
   existing revive behaviour, so that a detached opencode session starts in a new tmux window as
   before.
6. As a Remote Session user, I want the terminal button to remain visible only while the chat is
   Not Running, so that remote access keeps today's attach-only behaviour.
7. As a user, I want the tooltip and accessible label to read `Attach` when the button revives and
   `Focus Terminal` when it focuses, so that the icon's action is clear.
8. As a user, I want a pending attach or focus request to disable the button and block duplicate
   clicks, so that one click cannot send overlapping requests.
9. As a local user, I want clicking Focus Terminal on a chat whose tmux window has disappeared to
   show an error in the Agent Chat error row, mark the chat stopped and refresh it so the button
   becomes the Attach action, so that stale Running state is repaired in place.
10. As a user, I want Focus Terminal to work for Home-attached chats and for ticket-linked chats
    with Agent Spawn targets alike, so that every Running chat in the Agents list can be focused.
11. As a user, I want focus failures (tmux unavailable, terminal launch failure, unknown chat) to
    appear in the existing Agent Chat error row with retry available where applicable, so that I
    see why nothing happened.
12. As a user, I want chat status, Close Tmux, Remove, sending, unread, paging, sorting and ticket
    View behaviour unchanged, so that this change only reshapes the footer control and adds focus.

## Implementation Decisions

- **Icon control.** The Agent Chat dialog footer's `Attach` text button becomes an icon-only button
  using the same icon-button class as Add Images, Stop, Prototypes, Diff and Close, with a terminal
  prompt SVG icon (rounded rectangle containing a prompt chevron and cursor line). It carries no
  visible text; `aria-label` and `title` come from the pure frontend button-state helper.
- **Visibility and labels.** The pure frontend helper takes the chat and the local flag from the
  existing `/remote/status` state already tracked by the frontend (`local` true for local loopback
  access, including the desktop app; false for Remote Session access or when status is unavailable)
  plus the pending flag. Visible when the chat view exists and either it is not running or local is
  true. Disabled while pending. Action is `attach` when not running (local or remote) and `focus`
  when running and local; hidden when running and not local. Label is `Attach` for attach and
  `Focus Terminal` for focus, used for both `aria-label` and `title`.
- **Click handling.** Clicking the button dispatches by action: `attach` calls the existing
  `POST /ticket/agent-chats/tmux/attach` flow unchanged; `focus` calls a new per-chat show actions
  endpoint with `{sessionId}`. Both share one pending guard per open chat and refresh the open
  entry and Agents list after success; errors appear in the existing Agent Chat error row.
- **Per-chat show action.** Add `POST /ticket/agent-chats/show` taking `{sessionId}` and returning
  `{action}` with the same `tmux` / `terminal` values as the ticket Show Agent endpoint. The spawn
  domain owns orchestration: validate and load the Agent Chat (existing chat required), resolve the
  chat's tmux targets from Agent Spawn rows, the Home-attached Agent Chat target and checker tracked
  session state, verify at least one live target, then reuse the existing Show Agent focus
  behaviour (select the live window for the chat's tmux session, switch each attached client to
  that session, activate each client's terminal app; with no clients, open macOS Terminal
  attached to the window). The endpoint reuses the existing Show Agent failure codes
  (`VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_NOT_RUNNING`, `AGENT_SHOW_FAILED`) and no
  new lock or cache is added; the frontend pending guard covers duplicate requests, matching
  Attach.
- **Stale running repair.** When the chat show action finds no live tmux window for the chat, it
  marks the chat's Agent Spawn records and tracked session stopped (the existing chat-stopped state
  update used by Close Tmux, without clearing the Home target beyond what that update does), emits
  the Agent Chat change notification, and returns `AGENT_NOT_RUNNING`. The frontend shows that
  error in the dialog error row and refreshes the chat entry and Agents list so a refreshed entry
  reports Not Running and the button becomes `Attach`.
- **Retry.** The dialog's existing Retry button keeps its current handling: attach errors retry the
  current button action; after a stale focus error has refreshed the chat, retrying invokes the
  now-visible `Attach` action.
- **Scope.** The Discover Sessions row `Attach` button, the Ticket View `Show Agent` button, the
  Agent Chat entry JSON shape, and the existing attach endpoint contract stay unchanged. No
  schema, migration or configuration change.

## Contracts

### Data

No table, column, index, migration or Agent Chat entry JSON field changes. An Agent Chat is unique
per opencode session id (one row per session); Agent Spawn rows may be many per opencode session
over time. The show action reads those existing rows and changes only their stopped state when the
tmux window is missing; it creates no row and changes no ticket.

### Interfaces

| Interface | Contract |
|---|---|
| `POST /ticket/agent-chats/show` request | `{ "sessionId": string }` — blank rejected with `VALIDATION_FAILED` |
| `POST /ticket/agent-chats/show` response | `{ "action": "tmux" \| "terminal" }` — `tmux` when attached clients were switched, `terminal` when Terminal was opened |
| `POST /ticket/agent-chats/show` failures | `VALIDATION_FAILED` blank session id; `AGENT_CHAT_NOT_FOUND` unknown Agent Chat; `AGENT_NOT_RUNNING` no live tmux window (marks chat stopped and notifies changes); `AGENT_SHOW_FAILED` tmux or terminal command failure, missing terminal launcher |
| Agent Chat footer button | Icon-only button with `aria-label`/`title` `Attach` (Not Running) or `Focus Terminal` (Running, local); visible for Not Running chats on any access, and for Running chats only on local access; disabled while an attach or focus request is pending |
| Generated API documentation | New endpoint added by regenerating the misoapi artifacts in the same change |

### Config

N/A — no configuration key changes.

## Invariants

- The terminal button never appears for a Running chat when local access is false (Remote Session
  or unknown status).
- A focus request never creates, kills or re-points tmux windows, never starts opencode and never
  changes ticket status, ticket links or Agent Attachment rows.
- A click on a Running local chat only focuses the existing live tmux window; a missing window
  marks the chat stopped and refreshes the UI instead.
- The existing revive behaviour, attach endpoint, Discover Sessions Attach, Ticket View Show Agent,
  Agent Chat JSON shape and all other chat actions stay as shipped.
- At most one attach or focus request is in flight from the open chat's terminal button at a time.

## States and failure

An Agent Chat is Running or Not Running as derived today. On local access the terminal button is
always visible; its action is derived from running state at click time: Not Running attaches, and
Running focuses. On remote access, a Running chat hides the button and Not Running attaches. A
failed attach keeps its existing error and retry behaviour; a failed focus shows the error in the
dialog error row, and for `AGENT_NOT_RUNNING` refreshes the chat so it shows Not Running with the
Attach action. Tool or terminal failures leave chat state and tmux untouched. Pending state
disables the button until the request settles.

## Boundaries

- tmux: the show action reuses the existing Show Agent focus path, selecting the chat's live
  window for tmux clients or opening a terminal attached to it; it never creates or kills windows
  on focus.
- Terminal: macOS Terminal launch and client activation follow the existing Show Agent terminal
  launcher; other platforms are unchanged.
- opencode: the focus path makes no opencode API calls; only the existing revive path does what it
  does today.
- SQLite: existing Agent Chat, Agent Spawn and checker-tracked session rows are read; only the
  stopped-state update on missing windows writes, keyed by the unique session id and existing
  spawn record ids.
- Remote access: local/remote is read from the existing `/remote/status` response; the button
  state depends on its `local` flag and adds no new remote-access rule or gate.

## Testing Decisions

- Tests assert external behaviour through public seams, not private helpers.
- Backend seam: spawn domain show tests against the temporary SQLite database with the fake tmux
  launcher and fake terminal launcher, following the existing Show Agent and Agent Chat attach/close
  tests. Cases cover a Home-attached chat and a ticket-linked chat focusing the live window
  (select window, switch clients, activate terminal), opening Terminal when no clients are
  attached, blank/unknown chat failures, missing/dead window marking the chat stopped and returning
  `AGENT_NOT_RUNNING`, tmux/terminal failure mapping to `AGENT_SHOW_FAILED`, and no ticket or window
  mutation on focus.
- Web seam: the HTTP handler against the test router verifies the request/response shape and
  failure code propagation, following the existing Agent Chat attach endpoint tests.
- Frontend seam: the pure frontend logic exported by the embedded logic script, tested in the
  existing frontend test script, covering visibility for local vs remote Running/Not Running chats,
  action selection, dynamic labels, and disabled pending state; plus source/markup checks for the
  icon-only footer button and click wiring, following the existing Agent Chat view and attach-state
  tests.
- Frontend behaviour is also verified against the embedded page in a browser per the lane's
  frontend verification rules, covering local and remote rendering of the footer button and the
  error row on a failed focus.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] The Agent Chat footer Attach control is an icon-only terminal button with no visible text,
      `aria-label`/`title` `Attach` when Not Running and `Focus Terminal` when Running.
- [x] On local access the button is visible for both Not Running and Running chats; on Remote
      Session access it is visible only for Not Running chats; pending requests disable it.
- [x] Clicking when Not Running keeps the existing revive behaviour through the attach endpoint.
- [x] Clicking when Running and local calls `POST /ticket/agent-chats/show`, verifies the chat's
      tmux window, selects it for attached clients and activates the terminal app, or opens macOS
      Terminal attached when no client is attached.
- [x] `POST /ticket/agent-chats/show` returns the same `tmux`/`terminal` action shape and failure
      codes as Show Agent, works for Home-attached and ticket-linked chats, and changes no ticket
      status, link or window on focus.
- [x] A missing or dead window on focus marks the chat stopped, returns `AGENT_NOT_RUNNING`, shows
      the error in the Agent Chat error row and refreshes the chat to Not Running with the Attach
      action.
- [x] Discover Sessions Attach, Ticket View Show Agent, Agent Chat entry JSON shape, Close Tmux,
      Remove and other chat behaviour stay unchanged.
- [x] Backend spawn/web tests, frontend logic tests and the full check suite pass; generated
      misoapi artifacts are current.

## Out of Scope

- Changing the Discover Sessions row Attach button or the Ticket View Show Agent button.
- Changing the Agent Chat entry JSON payload, attach endpoint contract or close-tmux/remove
  behaviour.
- Non-macOS terminal integration or focusing from remote/phone clients.
- Schema, migration or configuration changes.

## Further Notes

No glossary term or ADR change is needed.
