**Status:** done

## Problem Statement

When an agent marks its Ticket Done while its opencode session is still working, the Agent Chat in
the Agents tab changes from Working to Not Running. The Ticket's Agent Attachment clears on Done,
and the Agents tab derives running state only from current Agent Attachments and followed-remark
state, so a still-running opencode session linked to the Done Ticket loses its running state,
session status, Close Tmux action and unread activity updates. The user cannot tell from the Agents
tab that the agent is still running, waiting for input or errored.

## Solution

The Agents tab keeps showing a linked Agent Chat as running while its opencode session is live and
its opencode status is Working, Waiting or Error, even after the Ticket's Agent Attachment clears by
moving to Done, back to Ready or to Closed. The backend checker also tracks opencode processes for
sessions linked to non-deleted Tickets that have no current Agent Attachment, using the same
process and tmux-window detection and opencode status derivation already used for followed-remark
Agent Attachments. The Agents tab shows the matching status pill, exposes Close Tmux through the
resolved tmux window and continues unread updates on Working or Waiting transitions. Idle, unknown,
dead-process and opencode-unavailable sessions show Not Running with an empty pill, and detached
Agent Chats keep their existing Not Running behavior.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want an Agent Chat linked to a Done Ticket to keep showing Working while
   its opencode session is still working, so that I know the agent has not stopped.
2. As a ticketbox user, I want a Done Ticket's Agent Chat to show Waiting while the session has a
   pending question form or permission request, so that I can answer it from the Agents tab.
3. As a ticketbox user, I want a Done Ticket's Agent Chat to show Error while the opencode session
   has failed and its process is alive, so that I can see the failure from the Agents tab.
4. As a ticketbox user, I want an Agent Chat linked to a Ticket that returned to Ready or moved to
   Closed to keep live running and status behavior while its session runs, so that clearing the
   attachment through any status change is consistent.
5. As a ticketbox user, I want the linked Agent Chat to show Not Running with an empty pill once
   the opencode process exits, its tmux pane dies, or its status becomes idle or unknown, so that
   stale sessions do not look active.
6. As a ticketbox user, I want a detached Agent Chat with no linked non-deleted Tickets to stay Not
   Running with an empty pill even if its opencode process is alive, so that the Agent Chat contract
   for detached chats stays unchanged.
7. As a ticketbox user, I want Close Tmux to appear for a still-running linked Agent Chat and kill
   only its resolved live tmux window, so that I can stop a Done Ticket's running agent from
   ticketbox.
8. As a ticketbox user, I want Close Tmux to stay visible but disabled when the linked session's
   process is alive without a resolvable tmux window, so that a tty-only running agent is not
   misleadingly closable.
9. As a ticketbox user, I want Closing to keep the linked Agent Chat row while non-deleted Tickets
   remain linked, and to remove it only when no linked non-deleted Tickets remain, so that I keep
   the conversation attached to Done Tickets.
10. As a ticketbox user, I want a transition to Working or Waiting on a linked Agent Chat to mark it
    unread as it does for attached chats, so that new agent activity is noticed the same way.
11. As a ticketbox user, I want the Agents list to refresh live when a linked Agent Chat's running
    state or session status changes, so that I do not have to reload.
12. As a ticketbox user, I want Agent Chats with active Spawn or followed-remark Agent Attachments to
    keep their existing running, Idle pill, unread and Close Tmux behavior, so that this change adds
    cleared-attachment coverage without altering current attachments.
13. As a ticketbox user, I want the Agents Attached summary and ticket rows to keep counting only
    current Agent Attachments, so that Done Tickets do not reappear as attached agents.
14. As a ticketbox user, I want the Ticket View dialog for a Done Ticket to stay unchanged with no
    Agent Attachment block, so that cleared attachments remain cleared.
15. As a ticketbox maintainer, I want the Agents list sorting, paging, Home filtering and API
    payload shape to stay unchanged while the statuses change, so that existing behavior is
    preserved.
16. As a ticketbox maintainer, I want the domain and HTTP handler seams to pin the linked
    cleared-attachment running, status, unread and close behavior, so that later Agent Chat changes
    cannot regress it.

## Implementation Decisions

- The change extends the existing Agent Chat enrichment and checker mechanisms; it adds no new
  Agent Chat concept, table, column, configuration key, API field or frontend logic. The Agents tab
  already renders `running`, `sessionStatus`, `sessionStatusLabel` and `canCloseTmux` from the Agent
  Chat list entry, so only backend values change.
- Candidate sessions are sessions linked through the Agent Chat ticket link to at least one
  non-deleted Ticket whose Agent Attachment has cleared, with no current Spawn or followed-remark
  Agent Attachment for that session. Cleared statuses are Done, Ready (returned from Followed) and
  Closed. Detached Agent Chats with no linked non-deleted Tickets are excluded and keep Not Running
  with an empty status pill.
- The checker extends its existing process-tracked session handling (used today for followed-remark
  Agent Attachments) to these linked cleared-attachment sessions. It finds an opencode process for
  the session id from the launcher process list and resolves a tmux window through the process pid
  or tty. A found process counts as live unless its matched tmux window pane is dead; a process with
  no matched tmux window is still running but has no tmux close target. No process, a process-list
  failure or a dead matched pane counts as not running.
- A linked cleared-attachment Agent Chat reports `running: true` only when its opencode process is
  live and the derived opencode session status is Working, Waiting or Error. Idle, unknown,
  degraded opencode API responses, a stopped process or API unavailability report `running: false`
  with empty `sessionStatus` and `sessionStatusLabel` and `canCloseTmux: false`.
- OpenCode session status for these linked sessions is derived through the existing opencode API
  derivation: the session and its descendant tree, pending question forms or permission requests
  as Waiting, active sessions as Working, failed outcome as Error, otherwise Idle. Clearing the
  running flag for Idle keeps the historical failed outcome from appearing as running without a
  live process.
- When the derived status is Working, Waiting or Error and the process is live, the entry carries
  the matching `sessionStatus` and `sessionStatusLabel` values already used by attached chats.
  Active Spawn and followed-remark Agent Attachments keep their existing behavior, including showing
  Idle while their process is live.
- `canCloseTmux` for a running linked session is true only when the checker has a resolved tmux
  session and window id target for the session. Close Tmux resolves targets from stored Spawn
  records and checker-tracked session state, so a cleared-attachment linked session with a live
  process, a Working, Waiting or Error status and a resolved live tmux window can be closed. A
  linked cleared-attachment session that is not running (Idle, unknown or degraded status) is
  rejected with `AGENT_NOT_RUNNING` and kills nothing, matching its hidden/disabled Close Tmux
  state; a running session with no live target reports the same failure, while tmux resolve,
  window-list or kill failures keep the existing `AGENT_CLOSE_FAILED` failure code.
- A successful Close kills only the resolved live tmux window targets, updates the checker's cached
  stopped state, keeps the Agent Chat row while non-deleted tickets remain linked, removes it when
  detached, emits the existing Agent Chat and attachment change notifications, and returns the
  existing success shape.
- A checker-observed transition to Working or Waiting for a linked cleared-attachment Agent Chat
  marks it unread through the existing unread transition path. Error and Idle do not mark unread.
  Status or running changes emit the existing agent-chats-changed notification for the session.
- Agent Chat list ordering, paging, Home filtering, session name resolution, attached ticket
  details and the Agent Summary counts keep their existing rules. The summary continues to count
  only current Agent Attachments, and ticket rows and Ticket View continue to project only current
  Agent Attachments.
- Orphan Spawn cleanup, Agent Attachment clearing rules, Agent Chat link lifetime and all Ticket
  transitions stay unchanged.

## Contracts

### Data

No schema change. Existing stores and cardinality:

| Store | Key / uniqueness | Cardinality |
|---|---|---|
| Agent Chat | one row per opencode session id, unique `session_id` | at most one Agent Chat per session id |
| Agent Chat ticket link | one row per Ticket id, primary key `ticket_id` | one link per Ticket to its latest Agent Chat; one session may have many linked Tickets |
| Agent Attachment store | one Spawn record referenced by each Ticket's `agent_spawn_id`; shared Spawn may cover several Tickets | one current Agent Attachment per Ticket; zero or more Tickets per Spawn record |
| Checker running and session status state | in-memory map keyed by session id and Spawn id | derived, never persisted; reset on restart |

The linked cleared-attachment status is derived at runtime from opencode and tmux and is not
persisted. A session linked to both a cleared-attachment Ticket and an active Agent Attachment uses
the active attachment lifecycle; the new cleared-attachment rule applies only when the session has
no active Spawn or followed-remark Agent Attachment.

### Interfaces

No new or changed API endpoint or payload shape. `GET /ticket/agent-chats` and its paged/list
entry fields keep their names and types, with these value semantics for a linked
cleared-attachment Agent Chat:

| Field | Value |
|---|---|
| `running` | true only when the session's opencode process is live and derived status is Working, Waiting or Error |
| `sessionStatus` | matching derived status (`working`, `waiting`, `error`) when `running` is true; empty otherwise |
| `sessionStatusLabel` | matching `Working`, `Waiting` or `Error` when `running` is true; empty otherwise |
| `canCloseTmux` | true only when `running` is true and a tmux session and window id target is resolved |
| `attachedTicketIds` | unchanged: non-deleted linked Tickets including Done, Ready and Closed |

Other list entry fields, response envelope, paging and failure codes are unchanged. `GET
/ticket/agent-chats/entry` returns the same enriched fields for one session.

`POST /ticket/agent-chats/tmux/close` keeps its request, success response and failure codes. For a
linked cleared-attachment session it closes the checker-tracked tmux window target only when the
linked running rule holds (live process and Working, Waiting or Error status) and a live target
exists; otherwise it reports `AGENT_NOT_RUNNING` and kills nothing.

### Config

N/A — no new or changed configuration keys. Fixed checker intervals remain owned by the existing
checker.

## Invariants

- A detached Agent Chat (no linked non-deleted Tickets) always reports `running: false`, empty
  session status and label, and `canCloseTmux: false`.
- A linked cleared-attachment Agent Chat never reports `running: true` without a live opencode
  process and a derived status of Working, Waiting or Error.
- An entry with `running: false` always has empty `sessionStatus`, empty `sessionStatusLabel` and
  `canCloseTmux: false`.
- An entry with `canCloseTmux: true` always has `running: true` and a resolved tmux target.
- Active Spawn and followed-remark Agent Attachments keep their existing running and Idle-status
  behavior.
- Agent Summary counts and Ticket Agent Attachment projections continue to reflect only current
  Agent Attachments; Done Tickets do not become attached agents.
- Closing a linked chat never kills the tmux session or any window other than the resolved live
  agent windows, and never removes an Agent Chat that still has linked non-deleted Tickets.
- No failure, degraded opencode response or missing tmux target changes stored Ticket, link or
  Agent Chat rows except for the existing successful close removal of a detached chat.

## States and Failure

- Linked cleared-attachment status is derived each checker pass: process tracked → opencode status
  derived; live process and Working/Waiting/Error → running with pill; otherwise Not Running with
  empty pill. Changes update the checker cache and notify Agent Chat subscribers.
- Process-list failure treats the session as stopped; tmux-window list failure leaves no live tmux
  target; opencode service, session or active-session lookup failures degrade status to unknown, so
  the linked cleared-attachment chat reports Not Running with an empty pill. A pending form or
  permission request lookup failure follows the existing status derivation degradation: the
  directory is treated as having no pending input, so an active session still derives Working and
  otherwise Idle, making the linked chat report Working with its pill or Not Running with empty
  status accordingly. Recovery on a later pass restores running and status.
- A Working or Waiting transition marks the Agent Chat unread once; an Error or Idle result does
  not. Read and unread transitions keep the existing single-flag behavior.
- Close resolves targets and lists tmux windows, returning the existing `AGENT_CLOSE_FAILED` on a
  tmux resolve, list or kill failure and `AGENT_NOT_RUNNING` when no live target or linked running
  rule applies. It transitions a running linked chat to stopped only after killing resolved live
  windows; a failed or rejected close leaves the row, links and checker state unchanged. A
  successful close keeps the row when linked tickets remain and removes it only when detached.
- Restarting ticketbox clears in-memory checker state and recomputes it on the next checker pass;
  no stored state becomes inconsistent.

## Boundaries

- tmux: ticketbox reads windows and panes through its launcher to resolve process liveness and close
  targets, and writes only by killing resolved agent windows on explicit close. tmux owns window and
  pane lifecycle; when tmux or process listing fails, linked cleared-attachment sessions degrade to
  stopped or lose their close target.
- opencode service: ticketbox reads session list, active session map, pending forms, pending
  permission requests and failure outcome through the existing authenticated service discovery.
  opencode owns session and status truth; when it is unreachable or unauthenticated, linked
  cleared-attachment sessions report Not Running with empty status. Ticketbox never writes session
  state here.
- Ticket and Agent Chat stores: the spawn domain checker owns orchestration. Under its existing
  check serialization it snapshots process and opencode state, updates in-memory checker caches
  under the checker lock, releases the lock, then emits notifications. Agent Chat enrichment reads
  the cached state and stored links without locking or writing. Close resolves targets, kills live
  windows, updates checker cache state, then optionally removes a detached Agent Chat row before
  emitting notifications and returning the response. No new cache or lock is introduced.
- Event stream: existing agent-chats-changed and attachment-change signals carry status/running
  changes; no new event type or payload field.

## Testing Decisions

- Tests assert observable behavior at public seams, never private helper shape or SQL text. Use
  existing fixtures and fakes: temporary SQLite, fake tmux launcher with windows and process list,
  and fake opencode HTTP service discovered through a temporary HOME service file.
- Seam A — Spawn domain service seam: `ListAgentChats`, `ListAgentChatsPaged`, `GetAgentChat`,
  `CloseAgentChatTmux`, `Checker.Check` and `Checker.CheckSessionStatus`. Covers linked
  Done/Ready/Closed chats reporting running and status for Working/Waiting/Error, Not Running and
  empty pill for Idle/unknown/dead process/API failure, detached exclusion, tty-only running with
  `canCloseTmux` false, close target resolution and stopped state, unread on Working/Waiting
  transitions, and unchanged active Spawn/followed-remark behavior. Prior art: existing Agent Chat
  link, session status, checker unread and close tests.
- Seam B — Web HTTP handler seam: `GET /ticket/agent-chats` and `POST /ticket/agent-chats/tmux/close`
  through the existing test router and spawn rig. Covers API-visible running/status/canCloseTmux
  values for a Done-linked chat, successful close and failure code. Prior art: existing web Agent
  Chat and close handler tests.
- No frontend test or frontend diff is expected because the UI already renders these entry fields;
  full check suite still runs.

## Required Skills

None beyond `AGENTS.md` (`miso`); implementation also loads `tdd` per the workflow.

## Acceptance Criteria

- [x] A linked Agent Chat whose Ticket moved to Done, returned to Ready or moved to Closed reports
      running true with the matching Working, Waiting or Error pill when its opencode process is
      live and the derived status matches; Idle, unknown, dead process or opencode service,
      session or active-session lookup failure reports Not Running with empty status and label;
      pending form or permission lookup failure degrades as existing status derivation describes.
- [x] Detached Agent Chats keep Not Running with empty status and label even while a process is
      alive.
- [x] A live tty-only process without a resolved tmux window reports running true with
      `canCloseTmux: false`; a resolved live tmux target reports `canCloseTmux: true`.
- [x] `POST /ticket/agent-chats/tmux/close` closes only the resolved live tmux window for a linked
      cleared-attachment chat that reports running true, updates cached state, keeps linked rows,
      removes only detached rows, and reports `AGENT_NOT_RUNNING` for a missing or dead target or a
      linked chat that is not running.
- [x] Working and Waiting transitions on linked cleared-attachment chats mark them unread; Error and
      Idle do not.
- [x] Active Spawn and followed-remark Agent Chat behavior, Agent Summary counts, Ticket View,
      ticket rows, sorting, paging, Home filtering and API payload shape stay unchanged.
- [x] Domain and web handler seam tests pass and `./scripts/check.sh` is green.

## Out of Scope

- Changing Agent Attachment clearing rules, Agent Chat link lifetime or orphan Spawn cleanup.
- Showing Agent Attachment state in the Ticket View or ticket rows for cleared attachments.
- Making detached Agent Chats report running or closable.
- Treating a live idle process as running for cleared-attachment chats.
- Adding or changing API fields, endpoints, configuration keys, schema tables or columns.
- Frontend layout, labels or rendering changes beyond backend-provided entry values.
- Killing tmux sessions or non-agent windows, or stopping agents from outside Close Tmux.
- Respawning, recreating or deleting opencode sessions.

## Further Notes

This changes the Agent Chat behavior covered by the shipped Agent Chat spec: `running` was defined
as cached attached-agent running state, false when detached or unknown. Here, linked
cleared-attachment chats derive live running and status from a live opencode process plus derived
opencode status, while active attachments and detached chats keep their existing rules. No glossary
term or ADR is added; the existing Agent Attachment, Agent Chat and Agent Chat link definitions
stay as they are.
