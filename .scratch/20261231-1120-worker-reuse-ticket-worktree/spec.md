**Status:** done

## Problem Statement

A Ticketbox user with a Home Option configured for `maxWorkers` greater than 1 can hit three
linked failures when a Worker Session fails to start or stalls:

- Worker launch starts the OpenCode CLI with `--prompt`, which under OpenCode 2.7.0 creates the
  session with the `build` agent and the free `opencode/big-pickle` model instead of the default
  `orchestrator` agent and configured model used by Ticketbox Agent Chats. The turn fails with a
  provider quota error and the session ends immediately.
- The failed launch leaves the ticket's deterministic sibling worktree and `ticket-<shortId>`
  branch on disk. The next Worker claim rejects any existing path or branch, so the Worker cannot
  spawn a working chat for that ticket and the ticket stays Followed with a dead Agent Chat linked.
- There is no recovery action for a stuck Worker Session or failed launch: the user cannot force
  release one Worker Session, move its ticket back to Ready, unlink the dead Agent Chat, or resume
  Worker claims without manual API/database/Git surgery.

## Solution

Worker launch creates the OpenCode session and sends the Worker prompt through the same OpenCode
HTTP path as Ticketbox New Chat, so it uses the normal default agent/model instead of CLI
defaults. Ticket worktree preparation reuses a matching existing worktree or branch instead of
failing. The Agent Chat row context menu gains **Release Worker & Reset Ticket**, which force
finishes that Worker Session, closes its target, keeps its Agent Chat, moves its Followed ticket to
Ready, clears the dead Agent Chat link, keeps the worktree, and auto-starts its Home Worker so it
can claim again.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want a Worker-launched OpenCode session to use the same default agent and
   model as a Ticketbox New Chat, so that Worker sessions do not fall back to the free CLI model
   and fail.
2. As a Ticketbox user, I want the Worker prompt delivered through the OpenCode HTTP API, so that
   Worker launch behavior follows the same session creation and prompt path as New Chat.
3. As a Ticketbox user, I want OpenCode session creation or prompt failure to use the existing
   launch-failure policy, so that failed Worker launches remain visible and do not partially start.
4. As a Ticketbox user, I want a Worker to reuse a ticket's existing sibling worktree when it is a
   valid Git worktree of the same Home repository on the expected `ticket-<shortId>` branch, so
   that a ticket with an existing worktree can be worked again.
5. As a Ticketbox user, I want a Worker to reuse an existing local `ticket-<shortId>` branch when
   the expected worktree path is absent, so that work already committed on that branch is not lost
   or blocked by a branch-exists error.
6. As a Ticketbox user, I want reused worktrees and branches to keep their commits and working
   tree state, so that earlier work is preserved for review and continuation.
7. As a Ticketbox user, I want an existing path that is not a Git worktree of the Home repository
   on the expected branch to still fail through the launch-failure policy, so a foreign directory
   or wrong branch is never overwritten or used.
8. As a Ticketbox user, I want an expected branch checked out in another worktree to still fail
   through the launch-failure policy, so two checkouts never share a branch.
9. As a Ticketbox user, I want `maxWorkers == 1` launch behavior unchanged, so single-worker Homes
   keep using the Home Option path directly.
10. As a Ticketbox user, I want a right-click **Release Worker & Reset Ticket** action on Worker
    Agent Chat rows, so that I can recover from a stuck Worker Session or failed launch without
    manual API, database or Git operations.
11. As a Ticketbox user, I want Release to force-finish the selected Worker Session even when its
    ticket is not Done, so that a stuck active or finish-requested session cannot block the Home
    Worker.
12. As a Ticketbox user, I want Release to close the released session's tmux target/window and
    stop tracking it, so that the released Worker no longer runs or occupies a slot.
13. As a Ticketbox user, I want Release to move its Followed ticket back to Ready and clear the
    Agent Chat ticket link, so that the ticket can be worked again and a dead Agent Chat can be
    removed.
14. As a Ticketbox user, I want Release to keep the Agent Chat transcript in the Detached list, so
    that history stays viewable and deletion remains a separate explicit choice.
15. As a Ticketbox user, I want Release to keep the ticket worktree and branch, so that worktree
    reuse preserves any existing work and the Worker never deletes review state.
16. As a Ticketbox user, I want Release to keep other Worker Sessions running and auto-start the
    Home Worker, so that releasing one stuck Worker resumes claiming for that Home instead of
    leaving the whole Home stopped.
17. As a Ticketbox user, I want Release to work for a finished Worker Session whose ticket is still
    Followed with a dead chat link, so that the failed-launch recovery case is covered.
18. As a Ticketbox user, I want the Worker list, Worker Session list and Agent Chat state to refresh
    after Release, so that released capacity and reset ticket state are visible immediately.
19. As a Ticketbox user, I want Release to still refuse unknown session ids and blank input with
    existing error codes, so that API misuse changes nothing.
20. As a Ticketbox user, I want the existing Stop action to remain Home-wide draining, so that
    recovery does not silently change Stop semantics.

## Implementation Decisions

- Worker launch no longer passes `--prompt` to the OpenCode CLI. It creates the OpenCode session via
  the OpenCode HTTP API with the session id and working directory, starts the tmux window with the
  attach-only OpenCode command, and sends the Worker prompt through the OpenCode prompt API. The
  Worker prompt text is unchanged.
- Prompt delivery happens through spawn package functions shared in behavior with New Chat, not a
  second HTTP client. A session-create or prompt failure returns a launch error and runs the
  existing launch-failure policy; any created session/window is cleaned up as far as the existing
  launch-failure path allows.
- Worktree preparation keeps the same path and branch derivation. Existing matching worktree
  (same Git common directory, worktree root, checked-out `ticket-<shortId>` branch) is reused
  without reset, fast-forward, switch or clean. Missing path with existing branch adds a worktree
  on that branch. Missing path and branch creates branch from Home `HEAD` as before.
- Existing path that is not the matching worktree fails with an error naming the path; existing
  branch checked out elsewhere or Git failure uses the existing launch-failure policy.
- New API `POST /ticket/agent/session/release` with `sessionId` releases one Worker Session. It
  force-finishes `active` or `finish_requested` Worker Sessions, closes their tmux target, moves
  their Followed ticket to Ready, clears the agent chat ticket link, keeps the Agent Chat and
  worktree, and sets the Home Worker `started=true` without applying the draining rejection.
  Already finished Worker Sessions still run the ticket/link/start repair. Unknown/blank input uses
  existing validation/non-worker error codes. It returns the released session id and ticket id.
- Release runs under the existing per-Home Worker lock and uses existing Worker Session, tmux target
  and ticket transition mechanisms; it does not delete worktrees, branches or Agent Chats.
- Agent Chat attached ticket details include ticket `status` so the UI can show Release only for
  Worker chats with a Followed attached ticket.
- The Agent Chat row context menu gains **Release Worker & Reset Ticket** with a confirmation
  dialog stating force release, ticket reset to Ready, chat kept and Worker auto-start.
- The shipped multi-worker spec stays as reviewed; this is a new record for the changed behavior.

## Contracts

### Data

Agent Chat attached ticket entries gain a `status` string field. Existing ticket, Worker Session,
Worker State and Agent Attachment table shapes stay unchanged. Ticket worktree path and
`ticket-<shortId>` branch map one-to-one to the ticket record id; no new persisted key is added.

### Interfaces

New `POST /ticket/agent/session/release` request `{sessionId}` returns `{sessionId, ticketId}`.
Failure codes: `VALIDATION_FAILED` for blank session id; `AGENT_SESSION_NOT_WORKER` when the
session is not a Worker Session; `TICKET_NOT_FOUND` if the linked ticket is missing/deleted when
reset is needed. Existing Agent Chat list/entry responses add `status` to each attached ticket.
Worker launch uses OpenCode `/api/session`, tmux attach-only command and OpenCode session `/prompt`.

### Config

No config change. Home Option `maxWorkers` semantics stay: `1` uses Home path directly; greater
than 1 uses sibling ticket worktree and branch.

## Invariants

- The Worker never deletes, moves, resets, fast-forwards, switches or cleans an existing worktree or
  branch automatically.
- A ticket worktree used by a launched session is always a worktree root of the Home Option Git
  repository on the expected ticket branch.
- Release never deletes an Agent Chat, worktree or branch.
- Release keeps other Worker Sessions running and resumes the Home Worker by setting `started=true`.
- Existing Stop remains Home-wide draining.
- `maxWorkers == 1` launch behavior is unchanged except the shared Worker prompt/session launch
  path; path handling has no worktree.

## States and failure

Worker Session states stay `active`, `finish_requested`, `finished`. Release maps active or
finish_requested to finished, leaves finished unchanged, clears the ticket link and moves a
Followed ticket to Ready in the same operation outcome. Invalid worktree preparation or OpenCode
launch failure keeps the existing launch-failure policy: failure comment, session finished, ticket
Followed, Worker stopped, no automatic retry.

## Boundaries

Local Git CLI and the local OpenCode HTTP service are the external boundaries. The Worker performs
no network fetch/pull; OpenCode session creation and prompt use the existing local authenticated
service. Repeated worktree preparation for a matching worktree is idempotent. Worker worktree
preparation and launch stay under the per-Home Worker lock, after the claim transaction commits,
with no cache to invalidate.

## Testing Decisions

Tests verify observable behavior through public seams using existing prior art:

- Worker domain/service seam (temp SQLite, fake tmux launcher, fake OpenCode status/probe/prompt
  hooks, real temp Git repos): prompt sent through HTTP hook with attach-only window command and no
  prompt env; worktree reuse, branch reuse, invalid path/wrong branch/checked-out branch failure,
  single-worker unchanged; Release force-finish, target close, ticket Ready, link cleared, Agent Chat
  kept, worktree kept, Worker auto-start even while draining, finished-session repair, errors.
- Spawn seam (existing fake OpenCode HTTP tests): session create plus prompt delivery success and
  failure cleanup.
- Ticket domain seam (existing SQLite tests): clearing Agent Chat link on release and attached
  ticket status in Agent Chat entries.
- HTTP seam (existing web tests): release request validation, response, error mapping and generated
  API documentation.
- Frontend logic/node tests: `agentRowMenu` Release visibility/disabled, confirm text, Release
  action wiring; Agent Chat view reads attached ticket status.
- Full `./scripts/check.sh` and browser verification for the Agent Chat context menu recovery flow.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill; implementation uses TDD and code-review.

## Acceptance Criteria

- [x] Worker-launched OpenCode session uses the same default agent/model path as New Chat; no CLI
      `--prompt`.
- [x] Existing matching ticket worktree on `ticket-<shortId>` is reused and launched there.
- [x] Existing expected branch without a worktree adds a worktree on that branch and launches.
- [x] Invalid existing path, wrong branch and checked-out-elsewhere branch still use launch-failure
      policy; worktree/branches are never deleted/reset.
- [x] Release menu item appears for Worker Agent Chats with a Followed ticket and confirms before
      running.
- [x] Release force-finishes stuck Worker Session, closes target, moves ticket to Ready, clears
      Agent Chat link, keeps Agent Chat/worktree, keeps other sessions, and auto-starts Worker.
- [x] Release repair works for a finished Worker Session with a stuck Followed ticket/link.
- [x] HTTP endpoint, generated API docs, ticket/agent-chat status field and frontend tests are
      complete.
- [x] Full `./scripts/check.sh` and browser verification pass in the integration worktree.

## Out of Scope

- Deleting, pruning, moving or renaming ticket worktrees or branches.
- Cleaning uncommitted changes or resetting/merging an existing worktree.
- Switching an existing worktree to another branch.
- Deleting Agent Chats from Release.
- Changing Stop from Home-wide draining to per-session stop.
- Concurrent Worker Sessions working the same ticket.

## Further Notes

- The failed launch came from OpenCode 2.7.0 CLI `--prompt` creating a `build`/`opencode/big-pickle`
  session that hit the free usage limit; Ticketbox New Chat's HTTP path uses
  `orchestrator`/configured default model.
- The user needed manual worktree deletion, ticket reset and SQLite link deletion to recover the
  failed-launch case; this spec replaces that with Release and worktree reuse.
