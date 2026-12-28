**Status:** done

## Problem Statement

A Ticketbox user must start agents on Ready Tickets by hand through Spawn, with a long-lived agent
session that grows across tickets and can carry stale context. There is no way to let a Home work
through its Ready Tickets one by one while the user is away, no dedicated worker prompt or way for a
session to say its turn is finished, and no view that groups the automatic workers and their
per-ticket sessions by Home.

The user also cannot tell at a glance which Home Options have a running automatic worker, which
ticket it is on, what is queued next, or review the sessions a worker ran for earlier tickets.

## Solution

Add a per-Home **Worker**: a deterministic Ticketbox component persisted in SQLite that the user
starts and stops per active Home Option. While started, a Worker claims the oldest Ready Ticket of
its Home one at a time, moves it from Ready to Followed with its new session id as the followed
remark, and starts a fresh opencode session and tmux window at the Home Option's path in a
dedicated per-Home tmux session. Each Ticket gets a dedicated worker prompt and its own **Worker
Session**, so no conversation memory crosses tickets.

A Worker Session finishes through a session finish API or when its Ticket leaves Followed. The
dispatcher drains the opencode turn until idle before closing tmux, keeps the Agent Chat readable
and linked to the Ticket, and picks the next Ready Ticket. Stop drains the current ticket; restart
resumes started Workers and reconciles live or dead sessions; a dead active session leaves its
Ticket Followed and stops that Home's Worker. There is no max-runtime timeout and no failure-attempt
cap.

Add a **Workers** tab after Agents that lists every active Home Option with its Worker state,
current ticket, queued count and next ticket, Start/Stop, and a blocked state when the Home Option
has no usable absolute path. Selecting a Worker shows its Worker Sessions grouped by Ticket with
the live session first and finished sessions after it; the selected session opens the existing
Agent Chat view as-is. Worker-created Agent Chats are marked in the Agents tab and stay visible
under the existing retention rules.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want a Worker for every active Home Option, so that I can start automatic
   work per Home without creating a separate configuration.
2. As a Ticketbox user, I want stale or deleted Home Options to have no Worker entry, so that the
   Workers list matches the Home Options I manage.
3. As a Ticketbox user, I want a Home Option without a usable absolute path to show as blocked and
   refuse Start, so that a Worker never launches in an unknown directory.
4. As a Ticketbox user, I want to Start a Home's Worker, so that it automatically picks up Ready
   Tickets for that Home.
5. As a Ticketbox user, I want to Stop a Home's Worker, so that no new Ticket is claimed while its
   current Worker Session is allowed to finish.
6. As a Ticketbox user, I want the Worker state while draining to stay running or waiting until the
   current Ticket ends and then become stopped, so that Stop never looks like it interrupted work.
7. As a Ticketbox user, I want Start and Stop to be idempotent, so that repeated clicks and two
   open clients do not create duplicate workers or sessions.
8. As a Ticketbox user, I want a started Worker to claim the oldest Ready Ticket whose Home matches
   its Home Option name case-insensitively, so that work is taken in a predictable order.
9. As a Ticketbox user, I want the Worker to skip a Ready Ticket that already has a live manual
   Agent Attachment, so that automatic and manual agents never work the same Ticket at once.
10. As a Ticketbox user, I want claiming a Ticket to be atomic with its move from Ready to Followed
    and its session remark, so that two Workers or a manual action cannot claim the same Ticket.
11. As a Ticketbox user, I want each Worker Session to start in a fresh opencode session and tmux
    window at the Home Option path, so that context does not leak from one Ticket to the next.
12. As a Ticketbox user, I want each Home's Worker to use a dedicated detached tmux session, so that
    automatic work does not depend on a user tmux session being open.
13. As a Spawn user, I want manual Spawn to ignore Worker tmux sessions, so that starting a Worker
    does not change where my manual Spawn opens.
14. As a Worker Session agent, I want a dedicated worker prompt with Ticketbox guidance, Worker
    lifecycle instructions, finish instructions and the Home Option extra prompt, so that I know
    my Ticket is already Followed and exactly when to finish.
15. As a Worker Session agent, I want the Worker to provide a finish API that validates my ticket
    and session, requires the ticket to be Done, and is idempotent, so that I release the Worker
    only after the ticket is finished.
16. As a Ticketbox user, I want the finish API to accept only Worker Sessions, so that a manual
    Agent Chat cannot release a Worker by accident.
17. As a Ticketbox user, I want a finish request to wait until the opencode turn becomes idle and
    then close the tmux window, so that the agent can complete its final response without being
    killed mid-turn.
18. As a Ticketbox user, I want a Worker Session that finishes while its Ticket stays Followed to
    keep the Ticket's Agent Chat link and Agent Attachment, so that I can still review the chat
    while awaiting my decision.
19. As a Ticketbox user, I want the Worker to react immediately when its current Ticket moves to
    Done, Ready or Closed or is deleted without a finish request, so that a forgotten finish call
    never blocks the queue.
20. As a Ticketbox user, I want a Worker Session whose tmux window or opencode session dies
    unexpectedly to leave the Ticket Followed, add a failure comment and stop that Home's Worker,
    so that failures are visible and are not retried forever behind my back.
21. As a Ticketbox user, I want a question form or permission request to keep the Worker Session
    alive and pause its progress until I answer, so that unattended work asks for help instead of
    guessing.
22. As a Ticketbox user, I want Stop pressed while waiting on a question or permission to wait for
    my answer and for the current Ticket to end, so that no in-flight answer is cut off.
23. As a Ticketbox user, I want the Worker start state persisted and started Workers resumed after a
    backend restart, so that reopening the app restores automatic work.
24. As a Ticketbox user, I want restart reconcile to resume live Worker Sessions and apply the dead
    session policy to dead ones, so that stale state never blocks the queue.
25. As a Ticketbox user, I want no max-runtime timeout and no failure-attempt cap, so that a Worker
    Session behaves like a normal agent session and is not killed on a timer.
26. As a Ticketbox user, I want deleting a Home Option blocked while its Worker is started or has an
    unfinished Worker Session, so that an active Worker never loses its Home.
27. As a Ticketbox user, I want a Workers tab after Agents listing every active Home Option with
    Home name, state, current ticket, queued count and next ticket, Start/Stop, and blocked state,
    so that I can manage all Home workers in one place.
28. As a desktop user, I want the Workers tab to show the list and the selected Worker panel side by
    side, so that I can switch between workers and inspect sessions quickly.
29. As a mobile user, I want the Workers tab usable as a list and focused Worker panel, so that I
    can start, stop and review Workers from a narrow screen.
30. As a Ticketbox user, I want a Worker's sessions grouped by Ticket with the live/current session
    first and finished sessions with ticket title, status and time after it, so that I can see the
    per-ticket session boundaries.
31. As a Ticketbox user, I want the live Worker Session to open with full Agent Chat parity, so that
    messages, images, question forms, permission cards, commands, Stop, diff, branch diff, tmux
    attach/close and read/unread work as in Agents.
32. As a Ticketbox user, I want a finished Worker Session to open in the same Agent Chat view as-is,
    so that I can review any session without a separate read-only interface.
33. As a Ticketbox user, I want Worker-created Agent Chats marked in the Agents tab and kept visible
    with Worker Sessions under existing retention rules, so that history remains discoverable and
    opencode session data is not pruned.
34. As a Ticketbox user, I want no new filter control in the Agents tab, so that the existing Agents
    browsing experience stays unchanged apart from the Worker marker.
35. As a remote Ticketbox user, I want Worker endpoints and the Workers tab to follow the existing
    local/remote access rules, so that remote access stays consistent.
36. As a Ticketbox maintainer, I want the new APIs documented and tested, so that the feature is
    verifiable and its contract is discoverable.

## Implementation Decisions

- **Vocabulary.** The per-Home component is a **Worker** and one ticket run is a **Worker Session**.
  New UI, code, docs and glossary use Worker and Worker Session; "Bot" and "Auto Agent" are not
  used. The new top-level tab is **Workers**, placed after Agents.
- **Worker entries and eligibility.** Every active Home Option has one Worker entry. A Worker whose
  Home Option has no usable absolute path is `blocked` and cannot start. Tickets match a Home
  Option by case-insensitive folded Home name, the same rule as Spawn. Only tickets whose Status is
  Ready, not deleted, and without a live Agent Attachment are claimable. The Worker picks the oldest
  claimable ticket by created time ascending, then record id.
- **One ticket at a time.** Each Home Worker claims at most one ticket at a time. No parallelism or
  worktree handling is added in this feature.
- **Atomic claim.** Claiming generates a new opencode session id and, inside the existing per-ticket
  transition lock, rechecks the ticket is claimable and moves it Ready → Followed with followed
  remark `session=<session id>`, inserts the Worker Session as active, and sets the ticket's Agent
  Chat link. Only after this claim commits does the Worker create the tmux window and opencode
  session. A launch failure is treated as an unexpected session death (failure comment, session
  finished, ticket stays Followed, Home Worker stopped).
- **Fresh session per ticket.** Each Worker Session starts a fresh opencode session id and a tmux
  window using the existing Spawn launcher path and window command, at the current Home Option
  absolute path, with the dedicated worker prompt. Existing Agent Attachment and Agent Chat records
  link the session to its ticket so the Ticket Chat button, unread state, status checker, tmux
  attach/close, diff, branch diff and retention behave as for a normal spawned agent.
- **Dedicated tmux session.** Each Home Option uses one dedicated detached tmux session whose name
  uses the reserved prefix `ticketbox-worker-`, is sanitized for tmux and includes a short stable
  Home Option id suffix to avoid collisions. It is created when the first window needs it, reused
  across that Home's tickets, and killed once empty after the Worker stops. Manual Spawn ignores all
  tmux sessions with that reserved prefix; when only Worker sessions exist, manual Spawn returns the
  existing no-tmux-session error.
- **Worker prompt.** The Worker uses a dedicated prompt separate from the Spawn prompt. It is the
  builtin Ticketbox prompt, then the Worker instructions below, then the trimmed Home Option extra
  prompt when non-empty. No curated Home memory note is added. The prompt text is contract:
  ```
  This session is initiated by Ticketbox. Follow the ticketbox skill to manage the session conversation. When you create or use a worktree, or modify another repository, report its directory to Ticketbox with the ticketbox skill so Branch diff can include it.
  You are the Ticketbox Worker for Home "<home>". Work on ticket <ticket id> (<ticket title>). The ticket is already Followed with followed remark session=<session id>; do not move it to Followed.
  Load the ticketbox skill. Read the ticket description and its comments newest first, then implement, test and verify the ticket in the Home Option path.
  Rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode).
  Commit the verified change on its branch and append a concise handover comment to the ticket. Keep the ticket Followed and stop this turn without calling finish; the Worker keeps the session while the ticket stays Followed and waits for the user's review.
  Only after the code is merged and the user explicitly agrees that the task is done, move the ticket to done with the required remark and call POST /ticket/agent/session/finish with {"id":"<ticket id>","sessionId":"<session id>","reason":"<short reason>"} so the Worker releases this session. Do not move the ticket to done or call finish earlier. Never move a completed ticket back to ready; hand it back to ready only when the user agrees the task is not done (for example wrong, unclear, blocked or already solved), and confirm with the user first. If the ticket leaves Followed, stop without calling finish; the Worker closes the session when the ticket leaves Followed. Do not call finish while still working, and do not change the ticket status only to finish.
  After finish, the Worker waits for this turn to become idle and then closes the tmux window; the Agent Chat remains viewable.
  <Home Option extra prompt, when non-empty>
  ```
- **Finish API.** `POST /ticket/agent/session/finish` accepts a ticket record id, a Worker Session
  id and an optional reason. It does not change ticket status. It validates the ticket and that the
  session belongs to that ticket's Worker Session; non-worker sessions are rejected. For an active
  matching session the ticket must have status Done; otherwise the call fails with
  `WORKER_TICKET_NOT_DONE` and a message hinting to merge the code and get the user's agreement that
  the task is done before moving the ticket to Done, leaving persisted state unchanged. The first
  valid call on an active session moves it to finish_requested
  and records the trimmed reason; a call on an already finish_requested or finished matching
  session is an idempotent success and changes nothing. The dispatcher then waits until opencode
  reports the session turn idle or errored (or loses the session) and closes the tmux window; there
  is no drain timeout. If the ticket stays Followed, the Agent Chat link and Agent Attachment
  remain until the ticket leaves Followed.
- **Fallback on ticket transition.** The Worker subscribes to ticket changes. When the current
  ticket moves from Followed to Ready or Closed, or is deleted, the Worker marks the Worker Session
  finished and closes its tmux window immediately, then claims the next ticket if still started.
  When the ticket moves to Done while the session is active with no finish request, the Worker does
  the same immediately; when the ticket is Done and the session is finish_requested, the Worker
  drains the opencode turn until idle or errored (or the session is lost) before closing the tmux
  window and finishing the session, then claims the next ticket if still started.
- **Unexpected session death.** If an active Worker Session's tmux window or opencode session dies
  while the ticket is still Followed and no finish was requested and no ticket transition occurred,
  the Worker appends a concise failure comment to the ticket, marks the session finished, keeps the
  ticket Followed, and stops that Home's Worker. No automatic retry happens; the user may move the
  ticket back to Ready and Start the Worker again. If the session is lost while finish_requested,
  it is treated as drained and the Worker continues.
- **No runtime limits.** There is no max-runtime watchdog and no failure-attempt limit. A running or
  waiting session is kept until finish, ticket transition, Stop drain completion, or unexpected
  death.
- **Stop and waiting.** Stopping a Worker persists started=false, lets the current Worker Session
  continue, and claims no new ticket. While the current session is active the displayed state stays
  running or waiting and draining is indicated separately; after it ends the state becomes stopped.
  A session waiting on a Question Form or Permission Request is not interrupted by Stop; it waits
  for the user's answer and then finishes under normal rules.
- **Restart reconcile.** Persist the Worker started flag per Home Option. On backend startup,
  reconnect to unfinished Worker Sessions: a live tmux window/session resumes tracking with its
  persisted state (active or finish_requested); a dead active session applies the unexpected
  session death policy; a dead finish_requested session becomes finished and the Worker continues
  if started; a Worker with started=false that was draining keeps tracking the current session to
  completion and then stops without claiming. Workers with started=true and no unfinished session
  begin claiming.
- **Home Option changes.** Deleting a Home Option is refused with a worker-active failure when its
  Worker is started or has an unfinished Worker Session; the Home Option and Worker stay unchanged.
  A stopped Worker with only finished Worker Sessions lets deletion proceed as before. A rename
  changes ticket matching for future claims; existing Worker Session history keeps its Home name
  snapshot.
- **Queued work.** The Worker list shows the count of claimable Ready tickets for that Home and the
  next ticket's id and title. A ticket with a live Agent Attachment is not counted as claimable.
- **Workers tab UI.** Add a Workers top-level tab after Agents. The list shows every active Home
  Option with name, state (running, waiting, idle, stopped; idle is started with no current session,
  running/waiting is an active session not waiting/waiting on question or permission, stopped is not
  started with no active session), current ticket, queued count and next ticket, Start/Stop and a
  blocked state with reason when the Home Option has no usable absolute path. Start is disabled for
  blocked or draining Workers; Stop is disabled while draining. The Blocked pill and reason stay
  separate and the reason truncates with an ellipsis. Desktop uses a list and selected Worker panel
  with a close button at the bottom right of the panel; mobile uses the narrow list and focused
  panel pattern used by Agents. Worker state changes arrive through the existing event stream so
  open tabs refresh.
- **Worker session history panel.** Selecting a Worker shows its Worker Sessions grouped by ticket,
  live/current first, then finished sessions with ticket title, ticket status, started/finished time
  and finished indicator. The list is read-only: no Agent Chat is embedded in the Workers tab and
  selecting a session does not open chat. Agent Chats are viewed in the Agents tab, where
  worker-created sessions show the Worker marker.
- **Agents tab marker and retention.** Existing Agent Chat entries gain worker metadata and show a
  worker-created marker; no new filter control is added in the Agents tab. Worker-created Agent
  Chats stay listed under existing retention and remove rules. The Worker never deletes Agent Chat
  rows or opencode session data, and finished sessions stay viewable in both Agents and Workers.
- **Documentation and API generation.** New endpoints carry misoapi annotations and the generated
  API documentation is regenerated in the same change.

## Contracts

### Data

**Worker state** (one row per Home Option at most; a missing row means not started):

| Column | Type | Rule |
|---|---|---|
| `home_option_id` | string | primary key, references Home Option record id; one row per Home Option |
| `started` | boolean | not null, default false; user's Start/Stop intent persisted across restart |
| `created_at`, `updated_at` | timestamp | audit columns |

**Worker Session** (many per Home Option and many per Ticket over time; one per opencode session):

| Column | Type | Rule |
|---|---|---|
| `record_id` | string | primary key |
| `session_id` | string | unique, not null; one Worker Session per opencode session |
| `home_option_id` | string | not null, indexed; Home Option that owns the session |
| `home` | string | not null; Home Option name snapshot at session start |
| `ticket_id` | string | not null, indexed; ticket the session works |
| `state` | string | not null, one of `active`, `finish_requested`, `finished`; default `active` |
| `finish_reason` | string | nullable; trimmed caller reason from the first finish call |
| `started_at` | timestamp | not null |
| `finish_requested_at` | timestamp | nullable; set when finish is first requested |
| `finished_at` | timestamp | nullable; set when terminal `finished` |

Cardinality and uniqueness: `worker_state` has at most one row per Home Option id; `worker_session`
has exactly one row per opencode session id and may have many rows per Home Option and per Ticket.
At most one unfinished (`active` or `finish_requested`) Worker Session may exist per Home Option and
at most one per Ticket; this is enforced in code under the per-Home Worker serialization and the
per-ticket transition lock because SQLite partial uniqueness is not used. Existing `agent_chat`,
`agent_spawn`, `agent_chat_ticket_link` and `ticket` rows are reused; no ticket schema change.

### Interfaces

All new HTTP endpoints follow the existing Ticketbox envelope and local/remote access gate.

**`POST /ticket/agent/session/finish`**

Request:

| Field | Type | Rule |
|---|---|---|
| `id` | string | required ticket record id; blank is `VALIDATION_FAILED` |
| `sessionId` | string | required Worker Session id; blank is `VALIDATION_FAILED` |
| `reason` | string | optional; trimmed before storing |

Response data: `{id, sessionId, state}` where `state` is `finish_requested` or `finished`.
Failure codes: `VALIDATION_FAILED` for blank fields; `TICKET_NOT_FOUND` for an unknown or deleted
ticket; `AGENT_SESSION_NOT_WORKER` when the session id is not a Worker Session; `WORKER_SESSION_MISMATCH`
when the session id is a Worker Session of a different ticket; `WORKER_TICKET_NOT_DONE` when the
matching session is active and the ticket status is not Done, with a hint message to merge and
finish the ticket first. A matching already finish_requested or finished session returns success
unchanged (idempotent).

**`GET /ticket/workers`**

Paging follows the existing list paging defaults, limits and `VALIDATION_FAILED` rules. Returns all
active Home Options in Home Option list order, each Worker entry:

| Field | Type | Rule |
|---|---|---|
| `homeOptionId` | string | Home Option record id |
| `home` | string | Home Option name |
| `state` | string | `running`, `waiting`, `idle` or `stopped` |
| `started` | boolean | persisted Start intent |
| `draining` | boolean | true when started=false and an unfinished Worker Session exists |
| `blocked` | boolean | true when the Home Option has no usable absolute path |
| `blockedReason` | string | empty unless blocked; human-readable reason |
| `currentTicket` | object or null | `{id, title, status}` of the current unfinished Worker Session's ticket, else null |
| `queuedCount` | integer | count of claimable Ready tickets matching this Home |
| `nextTicket` | object or null | `{id, title}` of the oldest claimable Ready ticket, else null |

Failure codes: `VALIDATION_FAILED` for invalid paging.

**`POST /ticket/workers/start`**

Request `{homeOptionId}` required. Success returns the Worker entry. Starting an already started
Worker is idempotent. Failure codes: `VALIDATION_FAILED` for blank id; `HOME_OPTION_NOT_FOUND` for
an unknown or deleted Home Option; `WORKER_HOME_PATH_MISSING` for a blocked Home Option;
`WORKER_DRAINING` while a stopped Worker is still draining its current session.

**`POST /ticket/workers/stop`**

Request `{homeOptionId}` required. Sets started=false; stopping an already stopped or idle Worker
is idempotent and returns the Worker entry. Failure codes: `VALIDATION_FAILED` for blank id;
`HOME_OPTION_NOT_FOUND` for an unknown or deleted Home Option.

**`GET /ticket/workers/sessions`**

Query `homeOptionId` required plus existing paging query. Returns the Home Option's Worker Sessions
newest first by started time then record id, each entry:

| Field | Type | Rule |
|---|---|---|
| `sessionId` | string | Worker Session id |
| `homeOptionId` | string | owning Home Option id |
| `home` | string | Home name snapshot |
| `ticket` | object | `{id, title, status, deleted}` joined from the ticket row |
| `state` | string | `active`, `finish_requested` or `finished` |
| `finishReason` | string | empty when none |
| `startedAt`, `finishRequestedAt`, `finishedAt` | timestamp or null | session times |

Failure codes: `VALIDATION_FAILED` for blank id or invalid paging; `HOME_OPTION_NOT_FOUND` for an
unknown or deleted Home Option.

**Existing endpoints extended**

- `GET /ticket/agent-chats` entries add `createdByWorker` boolean and `workerState` string
  (`active`, `finish_requested`, `finished`, or empty for non-worker sessions). No new Agents tab
  filter control is added.
- `POST /home-option/delete` (existing Home Option delete) returns `HOME_OPTION_WORKER_ACTIVE` and
  changes nothing when the target Home Option's Worker is started or has an unfinished Worker
  Session.
- `POST /ticket/spawn` and Spawn Batch/Each ignore tmux sessions whose name starts with the reserved
  `ticketbox-worker-` prefix; when no other tmux session exists, they keep returning the existing
  `SPAWN_NO_TMUX_SESSION` error.
- Event stream adds a `workers-changed` event for Worker start/stop and state changes; existing
  ticket, agent-attachment and agent-chat events continue to refresh relevant views.

### Config

None — no new configuration keys. There is no max runtime, no failure cap and no drain timeout;
tmux/opencode check intervals reuse the existing checker intervals.

## Invariants

- A Worker never changes a ticket's status except its own atomic Ready → Followed claim.
- The finish API never changes ticket status; only the Worker Session agent moves the ticket to
  Done, Ready or Closed.
- The finish API accepts an active Worker Session only when its ticket is Done; a ticket still
  Followed awaiting review must not call finish and is closed by the ticket-transition fallback.
- A Worker claims only Ready, non-deleted tickets whose Home matches an active Home Option name
  case-insensitively and that have no live Agent Attachment; claim ordering is oldest created first,
  then record id.
- At most one Worker Session is unfinished per Home Option and per Ticket; claim rechecks under the
  per-ticket transition lock so concurrent user or Worker actions cannot double-claim.
- Every Worker Session has a unique opencode session id; its Agent Chat marker is derived from the
  Worker Session record.
- A Worker never deletes Agent Chat rows or opencode session data; finished sessions remain
  viewable.
- Manual Spawn never uses a `ticketbox-worker-` tmux session, and a Worker never uses or changes a
  user tmux session.
- Stop never interrupts an active or waiting Worker Session; it only prevents new claims.
- An unexpected active-session death never auto-retries; it leaves the ticket Followed and stops
  that Home's Worker.
- Finished while the ticket stays Followed keeps the Agent Chat link and Agent Attachment; existing
  status transitions clear the attachment as before.
- Home Option deletion never removes a started Worker or unfinished Worker Session.
- Worker prompt wording and the finish API validation rules are contracts; changing them is a
  contract change.

## States and failure

**Worker display state** (derived from persisted `started`, unfinished Worker Session and live
session status):

| Condition | State |
|---|---|
| started=false, no unfinished Worker Session | stopped |
| started=true, no unfinished Worker Session | idle |
| unfinished Worker Session exists and waiting on a Question Form or Permission Request | waiting |
| unfinished Worker Session exists otherwise | running |

`draining` is true when started=false and an unfinished Worker Session exists; displayed state
stays running/waiting until that session finishes, then becomes stopped. A blocked Home Option is
stopped, cannot start and reports its reason. A Worker Session whose opencode status is temporarily
unavailable while its tmux window is live is not dead; it stays running until liveness or status is
known.

**Worker Session transitions**:

- claim: create `active`.
- finish API on active with ticket Done: `active` → `finish_requested` with reason.
- finish API on active with ticket not Done: `WORKER_TICKET_NOT_DONE` with hint to merge the code
  and get the user's agreement that the task is done before moving the ticket to Done, no state
  change.
- finish API on `finish_requested` or `finished`, or on a non-matching ticket: error/idempotent as
  specified above, no state change.
- turn reaches idle/error while `finish_requested`: close tmux window, `finish_requested` →
  `finished`.
- session lost while `finish_requested`: close tmux if present, `finish_requested` → `finished`,
  continue with next ticket if started.
- current ticket moves to Ready or Closed, or is deleted while `active` or `finish_requested`:
  close tmux immediately, → `finished`, continue if started.
- current ticket moves to Done while `active` (no finish request): close tmux immediately,
  → `finished`, continue if started.
- current ticket is Done while `finish_requested`: wait for turn idle/error (or session lost), then
  close tmux, → `finished`, continue if started.
- active session lost unexpectedly while ticket remains Followed: append failure comment, close any
  leftover tmux window, → `finished`, leave ticket Followed, started=false for that Home.
- launch failure during claim: same as unexpected active session loss (comment, `finished`, ticket
  stays Followed, Worker stopped).
- `finished` is terminal for a Worker Session; historical rows stay.

**Restart**: started Workers resume; unfinished sessions reconnect when live; dead active sessions
apply the unexpected-death policy; dead `finish_requested` sessions finish; drained stopped Workers
stop after their current session; started Workers with no active session claim the next ticket.

**Failure codes**: `VALIDATION_FAILED`, `TICKET_NOT_FOUND`, `AGENT_SESSION_NOT_WORKER`,
`WORKER_SESSION_MISMATCH`, `WORKER_TICKET_NOT_DONE`, `HOME_OPTION_NOT_FOUND`,
`WORKER_HOME_PATH_MISSING`, `WORKER_DRAINING`, `HOME_OPTION_WORKER_ACTIVE`, and existing
Spawn/Agent Chat codes remain unchanged. Failed requests leave persisted state unchanged, except an
explicit finish call on a matching active Done-ticket session which transitions once.

## Boundaries

- **tmux**: the Worker owns dedicated `ticketbox-worker-` sessions and their ticket windows; the
  existing launcher creates/attaches/closes them. Manual Spawn reads tmux sessions but excludes the
  reserved Worker prefix. Closing a Worker tmux window leaves the Agent Chat row and opencode
  session intact. If tmux is unavailable when launching, the launch failure policy applies.
- **opencode**: the Worker creates fresh sessions through the existing Spawn launcher path; the
  existing checker and OpenCode status endpoints determine liveness, waiting and idle states.
  Temporary OpenCode status unavailability does not kill a live session; tmux/opencode loss
  triggers the dead-session policy. Worker Sessions otherwise read/write opencode through the
  existing Agent Chat endpoints without changes to their behavior.
- **Ticketbox ticket lifecycle**: the Worker reads tickets and claims only through the ticket domain
  lock and transition path; it subscribes to ticket change notifications for fallback. Users and
  agents keep owning ticket status moves; the Worker does not race them because claim rechecks
  inside the lock.
- **Home Options**: Home Option writes remain owned by Home Options; the Worker reads current name
  and absolute path for future claims/launches and blocks deletion while started or active. Renames
  affect future matching; Worker Session history keeps its home name snapshot.
- **Agent Chat and retention**: existing Agent Chat storage and retention rules own chats and
  listings. Worker metadata is additive; the Worker never prunes opencode session data. Removing a
  detached worker chat follows existing Agent Chat remove rules only.
- **Frontend event stream**: Worker endpoints and the existing event stream drive Workers tab
  refresh; no new auth model is introduced.

## Testing Decisions

Good tests verify observable behavior at public seams: they do not mock internal collaborators,
prefer the highest seam, and use independent expected values from this spec (ordering, states,
prompt text, payload fields, errors), not values recomputed the same way as the code. Existing
patterns in the repo for fake tmux/launcher and OpenCode status and for frontend logic plus static
DOM/VM harness tests are prior art.

Proposed seams:

1. **Worker domain/service seam** — public Worker operations against temporary SQLite with fake
   tmux launcher, fake OpenCode session status, and fake ticket transitions. Covers eligibility,
   oldest-first ordering, attached-ticket skip, atomic claim, dedicated tmux naming, prompt text,
   finish idempotency, drain to idle, transition fallback, dead-session policy, Stop drain, restart
   reconcile, Home Option delete block and Spawn exclusion. Catches lifecycle and persistence bugs;
   misses real tmux/opencode integration, which stays in existing checker/launcher coverage.
2. **HTTP API seam** — handler/test-env tests for the finish API, worker list/start/stop/sessions
   endpoints, Home Option delete error, Agent Chat entry worker metadata and paging validation.
   Catches contract, error-code and route/annotation drift; misses internal dispatch timing.
3. **Frontend seam** — pure logic tests for worker state/list view, queue display, session grouping
   by ticket, blocked/draining controls and Agent Chat marker, plus the existing embedded markup/VM
   harness tests for the Workers tab, responsive layout, read-only session list, close button,
   Start/Stop requests, event refresh and marker rendering. Catches UI mapping and wiring regressions; misses
   real browser rendering, which existing frontend verification covers when needed.

The full suite and repository checks run in the integration worktree before handover.

## Required Skills

- `miso` — handler annotations, generated API documentation, GORM `AutoMigrate`, `dbquery`,
  error codes, shutdown hooks and existing checker/event wiring.
- `tdd` and `code-review` — the build loop and review gate.

## Acceptance Criteria

- [x] Every active Home Option appears as a Worker; a Home Option without a usable absolute path is
      blocked and Start fails with `WORKER_HOME_PATH_MISSING`.
- [x] Start and Stop are idempotent, persisted across restart, and Stop drains the current Worker
      Session without claiming a new one until it ends; the displayed state stays running/waiting
      while draining and becomes stopped after.
- [x] A started Worker claims the oldest claimable Ready ticket for its Home, matching the Home
      Option name case-insensitively, skipping Ready tickets with a live Agent Attachment, and
      moves it Ready → Followed with remark `session=<session id>` atomically.
- [x] Each claim launches a fresh opencode session and tmux window at the Home Option path in the
      dedicated per-Home tmux session with the exact worker prompt plus the Home Option extra
      prompt, and records the Worker Session and existing Agent Attachment/Agent Chat link.
- [x] Manual Spawn ignores `ticketbox-worker-` tmux sessions and preserves the existing no-tmux
      error when none other exists.
- [x] `POST /ticket/agent/session/finish` changes no ticket status, accepts only matching Worker
      Sessions for an active session whose ticket is Done (otherwise `WORKER_TICKET_NOT_DONE` with a
      merge-and-user-agreement hint), is idempotent, waits for the turn to become idle with no timeout, then
      closes tmux; a session finishing while the ticket stays Followed keeps its Agent Chat link and
      Agent Attachment.
- [x] A ticket moving to Done, Ready or Closed (or being deleted) closes its current Worker Session
      tmux immediately and lets the Worker claim the next ticket; an unexpectedly dead active
      session adds a failure comment, leaves the ticket Followed and stops that Home's Worker.
- [x] A Question Form or Permission Request keeps the session alive; Stop waits for the user answer;
      there is no max-runtime timeout and no failure-attempt cap.
- [x] Restart resumes started Workers, reconnects live unfinished sessions, applies dead-session
      policy to dead ones and prevents new claims for draining stopped Workers.
- [x] Home Option deletion fails with `HOME_OPTION_WORKER_ACTIVE` while its Worker is started or has
      an unfinished Worker Session; a stopped Worker with only finished sessions allows deletion.
- [x] Workers tab sits after Agents, lists active Home Options with state, current ticket, queued
      count, next ticket, blocked state and Start/Stop controls, and works on desktop and mobile.
- [x] Selecting a Worker shows Worker Sessions grouped by ticket with live/current first and
      finished sessions with title/status/time as a read-only list; no Agent Chat is embedded in
      the Workers tab, and the panel has a close button at the bottom right.
- [x] Worker-created Agent Chats are marked in Agents without adding a filter control; finished
      Worker Sessions stay visible in Agents and Workers, and no Agent Chat row or opencode session
      data is deleted by the Worker.
- [x] New APIs are documented in the generated API documentation, tests cover the agreed seams, and
      repository checks pass.

## Out of Scope

- Parallel workers, multiple workers per Home, worktree creation or parallel ticket handling.
- A curated per-Home memory note or carrying transcripts across Worker Sessions.
- Max runtime, idle timeout, failure-attempt caps or automatic retry of unexpected dead sessions.
- Preempting or replacing manually attached Ready tickets.
- New Agents tab filter controls or Worker search/paging UI beyond the listed endpoints.
- Retention pruning policy, opencode session data deletion or chat history cleanup.
- Agents other than opencode.
- A headless service; the desktop app lifecycle remains the documented backend lifetime, so the app
  must stay open for Workers to run.

## Further Notes

- The original ticket wording called this feature a Bot and described finished sessions as
  read-only. During grilling the user chose **Worker / Worker Session / Workers tab** and confirmed
  that finished Worker Sessions open in the existing Agent Chat view as-is with the same controls; no
  separate read-only mode is added.
- The backend stops when the desktop app closes. Workers are persisted and reconciled on the next
  start, but continuous automatic work needs the app kept open or a future headless service; this
  lifecycle limitation is documented.
- At User Handover review the user required `POST /ticket/agent/session/finish` on an active session
  to require the ticket status Done and to return `WORKER_TICKET_NOT_DONE` with a hint message to
  merge and finish the ticket first; the earlier awaiting-review finish path is removed.
- A later Worker guard requires the Worker to keep the ticket Followed and stop after its handover
  comment: it must not move the ticket to done or call finish until the code is merged and the user
  explicitly agrees the task is done, and must not move a completed ticket back to ready.
