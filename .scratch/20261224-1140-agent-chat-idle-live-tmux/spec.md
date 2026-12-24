**Status:** done

## Problem Statement

An Agent Chat linked to a Done, returned-to-Ready or Closed Ticket keeps its row in the Agents tab
while its opencode process and tmux window are still alive, but when the derived opencode status is
Idle the row shows Not Running with no status pill. A user who has a finished Ticket whose agent is
still sitting at an idle prompt in a live tmux window cannot see from the Agents tab that the agent
is still there and idle, cannot see its existing status pill, and cannot tell it apart from a chat
whose process or tmux window is gone.

## Solution

A linked cleared-attachment Agent Chat shows the Idle pill and counts as running when the opencode
status derivation reports Idle and the session's tmux window is still live: a matched window exists
in tmux and its pane is not dead. The same row keeps its existing Close Tmux availability from its
resolved live tmux window. Idle without a live matched tmux window — a live process attached to a
tty only, a tmux window list failure, a dead matched pane or no process — stays Not Running with an
empty status pill, as do an unknown session and an unavailable or degraded opencode status source.
Working, Waiting and Error keep their existing running behaviour, including for a live tty-only
process. Unread marking, Agent Summary attachment counts, Ticket rows and detached Agent Chats keep
their current behaviour.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want an Agent Chat linked to a Done Ticket to show the Idle pill and
   running when its opencode session is idle and its tmux window is live, so that I can see the
   agent is still there at an idle prompt.
2. As a ticketbox user, I want an Agent Chat linked to a Ticket that returned to Ready to show Idle
   in the same case, so that cleared-attachment behaviour is the same for every cleared status.
3. As a ticketbox user, I want an Agent Chat linked to a Closed Ticket to show Idle in the same
   case, so that every cleared Ticket status behaves consistently.
4. As a ticketbox user, I want an idle session with a live process but no matched live tmux window
   to stay Not Running with an empty status pill, so that the Idle state only appears when tmux is
   attached.
5. As a ticketbox user, I want an idle session whose process exited, whose tmux window is gone, or
   whose matched pane is dead to stay Not Running with an empty status pill, so that stale agents do
   not look present.
6. As a ticketbox user, I want a session that opencode does not know, or a temporary opencode API
   failure, to stay Not Running with an empty status pill, so that an unknown state is never shown
   as Idle by mistake.
7. As a ticketbox user, I want Working, Waiting and Error on a linked cleared-attachment Agent Chat
   to keep their existing running behaviour, including when the process has no matched tmux window,
   so that this change adds only the Idle case.
8. As a ticketbox user, I want an idle linked cleared-attachment Agent Chat with a resolved live
   tmux window to keep Close Tmux enabled and able to close only that window, so that I can stop an
   idle agent from the Agents tab.
9. As a ticketbox user, I want Close Tmux to stay unavailable and rejected with
   `AGENT_NOT_RUNNING` when the idle session has no live tmux window target, so that nothing is
   killed without a live target.
10. As a ticketbox user, I want an idle linked cleared-attachment Agent Chat to never mark the chat
    unread and its unread state to stay unchanged through status transitions, so that Idle is not
    mistaken for new agent activity.
11. As a ticketbox user, I want the Agent Chat header and single-entry lookup to show the same Idle
    pill as the Agents list, so that every view of the chat agrees.
12. As a ticketbox user, I want the Agents list ordering to keep its existing status ranking rules,
    so that Idle entries sort with the existing Idle status rank.
13. As a ticketbox user, I want a detached Agent Chat with no linked non-deleted Tickets to stay Not
    Running even with a live process idle in a live tmux window, so that detached chats keep their
    contract.
14. As a ticketbox user, I want active Spawn and followed-remark Agent Attachments to keep their
    existing Idle, Running and Close Tmux behaviour, so that current attachments are unchanged.
15. As a ticketbox user, I want live Agents list and Agent Chat updates when an idle linked chat's
    running state, tmux window or status changes, so that I do not need to reload.
16. As a ticketbox maintainer, I want the Agent Summary Attached count and state counts to keep
    counting only current Agent Attachments, so that cleared Tickets do not reappear as attached
    agents.
17. As a ticketbox maintainer, I want Ticket rows and the Ticket View dialog to keep projecting only
    current Agent Attachments, so that cleared attachments stay cleared in ticket views.
18. As a ticketbox maintainer, I want the Agent Chat API payload shape, paging, Home filtering and
    frontend rendering rules to stay unchanged, so that only the backend status values change.

## Implementation Decisions

- The change extends the existing linked cleared-attachment Agent Chat running rule. A linked
  cleared-attachment Agent Chat counts as running when the session's opencode process is live, the
  derived opencode status is one of Working, Waiting, Error or Idle, and for Idle only a live
  matched tmux window exists.
- A live matched tmux window means the checker matched the live opencode process to a tmux window
  whose pane is not dead and recorded that window's tmux session and window id for the session. A
  live process with no matched tmux window (tty-only process, tmux window list failure, or no match)
  does not satisfy the Idle condition.
- Explicit Idle is required. An unknown session absent from the opencode session list, an unavailable
  or failed opencode status query, a failed pending-input query without an active status, a stopped
  process and a dead matched pane all stay Not Running with empty status fields, matching today's
  degradation behaviour.
- Working, Waiting and Error keep today's rule: a live opencode process is enough, with or without
  a matched tmux window. Their statuses, labels and running values do not change.
- The existing `canCloseTmux` rule from a resolved live tmux window and the existing Close Tmux
  target resolution and failure codes stay unchanged. An idle linked cleared-attachment Agent Chat
  with a live window reports running with Idle and keeps a closable live window; one without a live
  target stays non-closable and keeps rejecting Close with `AGENT_NOT_RUNNING`.
- No new persisted data, column, configuration key, API field, cache or frontend logic is added.
  The Agents list, Agent Chat header and single-entry lookup already render `running`,
  `sessionStatus` and `sessionStatusLabel` from the Agent Chat entry, so only backend values change.
- Active Spawn or followed-remark Agent Attachments still take precedence over the linked
  cleared-attachment state for the same session, and detached Agent Chats remain excluded from the
  linked cleared-attachment behaviour.
- Unread transitions and Agent Chat change notifications keep their existing mechanisms: Idle does
  not mark a chat unread, and running, tmux-window and status changes keep emitting the existing
  Agent Chat change notifications.
- The checker owns process and tmux-window detection under its existing detection lock and replaces
  the tracked session cache; the session-status check derives opencode status after that detection
  and applies statuses through the existing cache; Agent Chat list and get enrichment reads the
  cached state and derived status; Close resolves targets from stored spawn records plus cached
  tracked state before listing and killing live tmux windows. This change follows that order and
  introduces no new lock or cache ordering.
- The Agent Summary counts, Ticket projection and Agents list ordering rules stay as they are; an
  Idle linked cleared-attachment entry takes the existing Idle status rank automatically.

## Testing Decisions

- Tests verify observable behaviour through existing public seams: Agent Chat entries, checker
  state and events, Close Tmux results, and HTTP payload values. They do not assert internal
  helpers or implementation details.
- Seam 1: the existing web HTTP handler seam for the Agents list, Agent Chat single-entry lookup and
  Close Tmux endpoints through the router with fake tmux and opencode services. It pins the
  user-facing payload values (`running`, `sessionStatus`, `sessionStatusLabel`, `canCloseTmux`) and
  the close flow for a linked cleared-attachment Agent Chat with Idle and a live matched tmux
  window.
- Seam 2: the existing spawn domain seam over temporary SQLite with the fake tmux launcher and fake
  opencode service: checker detection and session-status check plus Agent Chat list/get. It pins the
  full scenario matrix — Idle with a live matched window across Done, Ready and Closed; Idle
  tty-only and tmux window list failure; dead process and dead matched pane; unknown session and
  opencode API failure; unchanged Working, Waiting and Error; detached chat unchanged; active
  attachment precedence; unread unchanged; change notifications; summary and ticket projection
  unchanged; close rejection without a live target.
- Existing tests that assert Idle linked cleared-attachment chats are Not Running stay for the
  cases without a live matched tmux window and are updated where a live matched window now makes the
  chat running with the Idle pill.
- Tests start red at the agreed seams before the implementation change, following the existing
  linked cleared-attachment test patterns.
- Verification runs the repository's Go test suite and the full project check script; no frontend
  verification is needed because no frontend changes are expected.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop at the agreed seams.
- `code-review` — review loop.

## Acceptance Criteria

- [x] A linked cleared-attachment Agent Chat with derived opencode status Idle and a live matched
      tmux window reports running with `sessionStatus` Idle and label Idle.
- [x] The same behaviour holds for Done, returned-to-Ready and Closed linked Tickets.
- [x] Idle with a live process but no live matched tmux window stays Not Running with empty status
      fields and no close target.
- [x] Dead process, dead matched pane, unknown session and unavailable or degraded opencode status
      stay Not Running with empty status fields.
- [x] Working, Waiting and Error keep their existing running and status behaviour, including for a
      live tty-only process.
- [x] Close Tmux works for the Idle linked cleared-attachment chat from its resolved live tmux
      window and still rejects `AGENT_NOT_RUNNING` when no live target exists.
- [x] Idle does not mark the chat unread, and running, tmux-window and status changes keep emitting
      existing Agent Chat change notifications.
- [x] Detached Agent Chats, active Spawn and followed-remark Agent Attachments, Agent Summary counts,
      Ticket rows, Agent Chat payload shape, paging, Home filtering and frontend rendering stay
      unchanged.
- [x] The new and updated web and domain tests pass, the Go test suite passes and the full project
      check script passes.

## Out of Scope

- Detecting whether a tmux client is attached to a tmux session or window; "tmux is attached" here
  means the agent's tmux window is live, regardless of attached tmux clients.
- Changing the Idle behaviour of active Spawn or followed-remark Agent Attachments.
- Showing Idle or running for unknown or degraded opencode status, or for idle sessions with no
  matched live tmux window.
- Frontend markup, CSS, frontend logic, API payload shape, configuration, schema or persistence
  changes.
- Changing Agent Summary attachment counting, Ticket row or Ticket View projection, or Agent Chat
  sorting rules.

## Further Notes

- This changes behaviour covered by the shipped agent-chat-running-after-done spec; this spec and
  its directory are the record for the change, and the shipped spec stays untouched.
- None.

## Contracts

### Data

No table, column, index, uniqueness or payload-shape change. Existing cardinality holds: an Agent
Chat row is keyed by one opencode session id (one row per session), a Ticket links to at most one
latest Agent Chat, and an Agent Chat can be linked to many Tickets. A Ticket counts as attached to
the Agent Chat while the Ticket is non-deleted and still holds that link; clearing an Agent
Attachment does not clear the link. Existing Agent Chat entry fields change values only:

| Field | Contract for a linked cleared-attachment Agent Chat |
|---|---|
| `running` | `true` for Working, Waiting, Error with a live process; `true` for Idle when a live matched tmux window exists; otherwise `false` |
| `sessionStatus` | `working`, `waiting`, `error` or `idle` in the running cases above; empty otherwise |
| `sessionStatusLabel` | `Working`, `Waiting`, `Error` or `Idle` matching `sessionStatus`; empty otherwise |
| `canCloseTmux` | `true` only when a resolved live tmux window target exists, independently of the status value |

### Interfaces

The existing Agents list and Agent Chat lookup responses keep their fields and types; only the
values of `running`, `sessionStatus`, `sessionStatusLabel` and `canCloseTmux` change per the table
above. Close Tmux keeps its existing success shape and failure codes: `AGENT_NOT_RUNNING` when no
live tmux window target exists, `AGENT_CLOSE_FAILED` for tmux resolve, window list or kill
failures, and validation errors for a blank session id.

### Config

N/A — not settled: no configuration key, default or environment setting changes.

## Invariants

- Only linked cleared-attachment Agent Chats gain the Idle running state; active Spawn attachments,
  followed-remark attachments and detached Agent Chats keep their behaviour.
- Idle requires both an explicit derived status of Idle and a live matched tmux window; a live
  process alone is not enough for Idle.
- Working, Waiting and Error still require a live process and do not require a matched tmux window.
- Idle never marks an Agent Chat unread.
- Agent Summary Attached counts and Ticket row/View projections continue to include only current
  Agent Attachments.
- An Agent Chat entry's running and status values come from the existing checker cache and opencode
  derivation; no handler recomputes process, tmux or opencode state.

## States and failure

| Linked cleared-attachment case | Running | Status pill | Can close |
|---|---|---|---|
| Derived Idle + live process + live matched tmux window | `true` | Idle | per live resolved target |
| Derived Idle + live process, no matched tmux window (tty-only or tmux list failure) | `false` | empty | false |
| Derived Idle + dead process, or matched pane dead | `false` | empty | false |
| Unknown session, opencode API failure, degraded status source | `false` | empty | per live resolved target |
| Derived Working, Waiting or Error + live process (with or without matched window) | `true` | matching pill | per live resolved target |
| No linked non-deleted Ticket (detached) | unchanged Not Running | empty | unchanged |

- Process-list failure, tmux resolve or window-list failure, and opencode request failures keep the
  existing degradation behaviour: unknown state stays Not Running with empty status; a live process
  with no resolved window has no close target.
- Close Tmux resolves targets from stored spawn records plus cached tracked session state, lists
  live windows, kills only live resolved targets, marks the session stopped, keeps a linked row
  while non-deleted Tickets remain, removes a detached row, and returns the existing success shape.
  Rejection without a live target changes nothing.
- The checker owns detection and notification: it replaces the tracked session cache, compares
  running, ticket ids and tmux target changes, and emits the existing Agent Chat change
  notifications; no new retry boundary or partial-success path is added.

## Boundaries

- tmux is read through the existing process-window matching (live windows and panes) and written
  only by the existing Close Tmux kill of resolved live window targets; tmux failures degrade to no
  live window as today.
- The opencode service is read-only through its existing session list, active session and pending
  form/permission request endpoints, with the existing timeouts and failure degradation; ticketbox
  writes nothing to opencode.
- Agent Chat and Ticket state live in the existing local store with no cross-system write or new
  ordering guarantee. Detection and status-cache ownership and ordering are described under
  Implementation Decisions; there is no new lock or cache.
