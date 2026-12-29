**Status:** ready-for-agent

## Problem Statement

A Ticketbox user can start only one Worker per Home Option. While that Worker Session is
running, waiting on a question or permission request, or waiting for the user to review a
handover, every other Ready Ticket for the Home stays queued even when the user prepared several
tickets for parallel work. The user wants to configure how many Ticketbox Workers a Home Option
may run at once, without workers colliding in the same checkout.

## Solution

Add a per-Home Option `maxWorkers` setting, from 1 to 10 and defaulting to 1. While started, a
Home's Worker keeps up to `maxWorkers` unfinished Worker Sessions, claiming Ready tickets into free
slots in the existing priority and oldest-first order. Start and Stop remain per Home Option: Stop
stops new claims and drains all active Worker Sessions.

When `maxWorkers` is greater than 1, the Home Option path must be a Git worktree root and every
Worker Session runs in its own sibling worktree and branch, created by the Worker when it claims
the ticket. When `maxWorkers` is 1, Worker Sessions keep starting at the Home Option path with the
existing prompt.

The Workers tab shows active sessions against the configured limit and lists every current
ticket; the existing Worker Session list already shows every live and finished session.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want to set a maximum number of Workers per Home Option, so that I can
   run independent tickets in parallel without opening another Home.
2. As a Ticketbox user, I want `maxWorkers` to default to 1, so that existing Home Options keep
   their current single-Worker behavior after upgrade.
3. As a Ticketbox user, I want `maxWorkers` validated between 1 and 10, so that a typo cannot
   start an unbounded number of sessions.
4. As a Ticketbox user, I want to edit `maxWorkers` from the Home Option dialog, so that I do not
   need to call the API.
5. As a Ticketbox user, I want the Home Option API to expose and accept `maxWorkers`, so that
   scripts and the UI share one setting.
6. As a Ticketbox user, I want an API update that omits `maxWorkers` to preserve the current
   value, so that existing clients keep working.
7. As a Ticketbox user, I want a started Worker to claim Ready tickets until it has
   `maxWorkers` unfinished Worker Sessions, so that available slots fill automatically.
8. As a Ticketbox user, I want free slots filled in the existing Prioritized-then-oldest order, so
   that parallel work preserves my ticket priority.
9. As a Ticketbox user, I want raising `maxWorkers` on a started Worker to fill the new free
   slots, so that I can add capacity without restarting the Worker.
10. As a Ticketbox user, I want lowering `maxWorkers` to leave active Worker Sessions running and
    stop new claims until the unfinished count is below the new limit, so that configuration
    changes never kill in-flight work.
11. As a Ticketbox user, I want Stop to let all active Worker Sessions finish draining and claim
    no new tickets, so that stopping a multi-worker Home is graceful.
12. As a Ticketbox user, I want a draining multi-worker Home to stay running or waiting until every
    active Worker Session ends, so that Stop never looks like it killed work.
13. As a Ticketbox user, I want Start to remain idempotent and refuse a still-draining Worker, so
    that repeated clicks and clients cannot duplicate sessions.
14. As a Ticketbox user, I want each Ticket to have at most one unfinished Worker Session across
    all slots, so that the same ticket is never worked twice.
15. As a Ticketbox user, I want each active Worker Session to keep its own fresh opencode session,
    tmux window and Worker Session history row, so that context does not leak between tickets.
16. As a Ticketbox user, I want `maxWorkers` greater than 1 to require a Git worktree root path,
    so that concurrent workers do not edit one checkout by accident.
17. As a Ticketbox user, I want a Home Option with `maxWorkers` greater than 1 and a non-Git path
    to show as blocked and refuse Start with a coded error, so that the reason is visible.
18. As a Ticketbox user, I want `maxWorkers` 1 to keep using the Home Option path exactly as before,
    so that non-Git Home Options and single-worker workflows still work.
19. As a Ticketbox user, I want each ticket under `maxWorkers` greater than 1 to get a sibling
    worktree and branch named from the ticket id, so that parallel sessions have isolated
    checkouts and branches.
20. As a Ticketbox user, I want Worker worktrees created from the Home Option path's current HEAD,
    so that no network fetch or branch switch changes the base unexpectedly.
21. As a Ticketbox user, I want the Worker Session prompt to name its ticket worktree and branch,
    so that the agent works in the right checkout and reports it for Branch diff.
22. As a Ticketbox user, I want worktree creation failure to use the existing launch-failure
    policy, so that a failed claim is visible and does not retry forever.
23. As a Ticketbox user, I want Worker never to delete worktrees or branches automatically, so that
    my review and merge flow stays in my control.
24. As a Ticketbox user, I want the Workers list and panel to show `activeCount/maxWorkers`, so that
    I can see how many slots are in use.
25. As a Ticketbox user, I want the Workers list and panel to show every current ticket with the
    first ticket followed by `+N more`, so that parallel work is visible without opening each chat.
26. As a Ticketbox user, I want a multi-worker Home to show `waiting` when any active Worker Session
    waits on a question or permission request and `running` otherwise, so that attention-needed
    work is visible.
27. As a Ticketbox user, I want the Start and Stop confirmations to describe multi-session
    behavior, so that parallel active sessions are not cut off by surprise.
28. As a Ticketbox user, I want ticket transitions, Finish, dead-session policy and restart
    reconcile to apply per Worker Session, so that one ticket's end never corrupts another slot.
29. As a Ticketbox user, I want an unexpected active-session death to stop new claims for that
    Home while other active sessions continue draining, so that one failure is not hidden and
    other in-flight tickets are not killed.
30. As a Ticketbox user, I want restart reconcile to resume every live unfinished Worker Session
    and fill free slots only when the Worker is still started, so that reopening the app restores
    configured capacity.
31. As a Ticketbox user, I want deleting a Home Option still blocked while any Worker Session is
    unfinished or the Worker is started, so that parallel sessions cannot be orphaned.

## Implementation Decisions

- **Home Option setting.** `home_option` gains `max_workers` (`int`, not null, default `1`).
  Existing rows migrate to 1. Valid integers are 1 through 10; anything else returns
  `VALIDATION_FAILED` and leaves persisted data unchanged.
- **Optional API fields.** Home Option create accepts optional `maxWorkers`: omitted defaults to 1;
  present must be 1..10. Home Option update accepts optional `maxWorkers`: omitted preserves the
  current value; present must be 1..10. Home Option responses always include `maxWorkers`.
- **Home Option dialog.** The Add/Edit Home dialog gains a number field labeled `Max Workers`
  (`min=1`, `max=10`, `step=1`, default 1). Edit prefill, copy prefill, unchanged-form check and
  request payload include the value.
- **One Home Worker, multiple slots.** `worker_state` stays one row per Home Option with `started`.
  Worker slots are derived from unfinished (`active` or `finish_requested`) Worker Session rows.
  There is no per-slot Worker row or new table.
- **Capacity invariant.** A Home Option may have at most `maxWorkers` unfinished Worker Sessions,
  enforced in Worker domain code under the existing per-Home lock and rechecked under the existing
  ticket claim lock. A Ticket still has at most one unfinished Worker Session.
- **Scatter workers across sessions.** `advanceHomeLocked` processes every unfinished Worker
  Session for the Home, not only one. When started, not blocked, and the unfinished count is below
  `maxWorkers`, it claims the next claimable Ready tickets in existing order (Prioritized first,
  then oldest created) until the slots are full or no candidate remains.
- **Start/Stop/config changes.** Start fills available slots and is idempotent; Start while a
  stopped Worker still has an unfinished session stays `WORKER_DRAINING`. Stop sets `started=false`,
  claims nothing new, and lets every active Worker Session drain. Raising `maxWorkers` wakes the
  Worker and fills new slots; lowering it never ends sessions and only limits future claims.
- **Worker entry API contract.** The Worker entry replaces `currentTicket` with `currentTickets`
  (non-null array ordered oldest unfinished session first by `startedAt`, then record id, each
  `{id, title, status}`) and adds `maxWorkers` and `activeCount`. Existing fields remain.
  `state` is `waiting` if any unfinished session waits on a question or permission request,
  otherwise `running` if any unfinished session exists, otherwise `stopped` when stopped or blocked,
  otherwise `idle`. `draining` is true when `started=false` and `activeCount > 0`. `queuedCount`
  and `nextTicket` keep their existing queue meaning.
- **Workers tab presentation.** The State cell and Worker panel State show the existing state and
  draining pills plus a neutral pill showing `activeCount/maxWorkers` (for example `2/3`). The
  Current Ticket cell and panel summary show `None` when empty, the first current ticket title when
  one exists, and `<first title> +N more` when N additional tickets exist; the tooltip lists all
  current ticket titles. The read-only Worker Session list remains unchanged and already groups
  every live and finished session.
- **Confirmations.** Start confirmation says the Worker will claim up to `maxWorkers` Ready
  tickets for the Home. Stop confirmation says active Worker Sessions keep running until they end
  and no new tickets are claimed.
- **Non-Git block for concurrency.** When `maxWorkers > 1`, the Home Option path must be the root
  of a Git worktree (main or linked). Otherwise the Worker entry has `blocked=true` with a reason
  stating the path is not a Git repository root, the state is stopped without unfinished sessions,
  and Start fails with new code `WORKER_HOME_NOT_GIT`. Missing/invalid path keeps the existing
  `WORKER_HOME_PATH_MISSING` block precedence. With `maxWorkers == 1`, non-Git paths continue to
  work as before.
- **Per-ticket worktrees when `maxWorkers > 1`.** On claim, after the claim transaction commits,
  the Worker creates a sibling worktree and branch from the Home Option path:
  - `<shortTicketId>` is the last 8 characters of the Ticket record id.
  - Worktree path is `<home parent>/<home base name>-worker-<shortTicketId>`.
  - Branch is `ticket-<shortTicketId>`.
  - The base is the Home Option path's current `HEAD` at claim time; no fetch, pull or branch
    switch occurs.
  - The Worker launches the opencode session and tmux window with the worktree path as working
    directory. It does not reuse the Home Option path for that session.
  - If worktree creation fails (existing path or branch, Git failure, permissions), the existing
    launch-failure policy applies: failure comment, Worker Session finished, Ticket stays Followed,
    `started=false`, no automatic retry.
  - Worker never removes the worktree or branch automatically, including after finish, ticket
    transition or Home Option deletion. Cleanup stays with the user's review flow.
  - With `maxWorkers == 1`, no worktree is created and launch behavior stays at the Home Option
    path.
- **Worker prompt contract.** With `maxWorkers == 1`, the existing Worker prompt is unchanged.
  With `maxWorkers > 1`, the prompt uses the same builtin prompt, Worker lines, Home Option extra
  prompt placement and finish lines, except the worktree path is named and the verification line
  points there. The changed lines read verbatim:
  ```
  Load the ticketbox skill and the dev-flow skill. Before you start, follow dev-flow strictly: determine which lane to follow, grill the ticket with the user, and confirm the lane and plan with the user. Do not start work until the user confirms. Read the ticket description and its comments newest first, then implement, test and verify the ticket in its ticket worktree.
  The ticket worktree is <worktree path> on branch <branch>; work in that worktree and report its directory to Ticketbox with the ticketbox skill so Branch diff can include it.
  ```
- **Session lifecycle per slot.** Finish, ticket-transition fallback, turn drain, pty-close handling,
  opencode session-loss policy and tmux close behavior apply individually to each Worker Session.
  When one session finishes, a started Worker fills the free slot if claimable tickets remain.
- **Unexpected death with multiple sessions.** When one active Worker Session loses its opencode
  session, keep the existing policy for that session (failure comment, session finished, target
  closed) and set `started=false` for the Home. Other active Worker Sessions are not killed; they
  continue under Stop semantics and drain without new claims.
- **Restart reconcile.** Process every unfinished Worker Session per Home: live sessions resume
  tracking; dead active sessions apply the dead-session policy; dead `finish_requested` sessions
  finish; stopped draining Workers stop after all sessions end; started Workers fill remaining
  slots up to `maxWorkers`.
- **Orchestration order.** The Worker domain service owns the per-Home lock: it reloads the active
  Home Option, Worker state and unfinished sessions inside the lock, processes sessions, claims up
  to capacity under the ticket lock while rechecking the fresh `maxWorkers` and unfinished counts,
  commits the ticket claim and Worker Session row atomically, then creates the worktree and
  launches the session while still holding the per-Home lock. HTTP handlers only decode/validate
  request shape and call the service. Home Option update writes under its existing write lock,
  then wakes the Worker and notifies Workers changed; there is no cache to invalidate beyond the
  Worker's change-detection map.

## Testing Decisions

Tests verify observable behavior through public seams, not private helpers or implementation
details. Use the existing test styles as prior art:

- **Worker domain/service seam** (temporary SQLite, fake tmux launcher, fake opencode status/probe,
  and real temporary Git repositories for worktree cases): concurrency cap and slot filling,
  priority/oldest claim order across multiple slots, one-unfinished-per-ticket recheck, Stop
  draining all sessions, lowering/raising `maxWorkers`, Start during drain, per-session Finish and
  ticket transitions, unexpected death stopping new claims while other sessions drain, restart
  reconcile of mixed live/dead sessions, non-Git block and `WORKER_HOME_NOT_GIT`, sibling worktree
  path/branch creation from `HEAD`, launch working directory and prompt contract for
  `maxWorkers == 1` vs greater than 1, and worktree failure using the launch-failure path. This
  catches scheduling and lifecycle errors; it does not exercise real tmux/opencode processes.
- **HTTP/API seam** (existing web handler tests): Home Option create/update/list `maxWorkers`
  defaults, validation and preservation; Worker list entry `maxWorkers`, `activeCount`,
  `currentTickets` ordering and absence of `currentTicket`; Start returning `WORKER_HOME_NOT_GIT`
  for non-Git concurrent Homes; generated API documentation synchronized. Catches contract drift;
  it misses git worktree effects covered at the Worker service seam.
- **Frontend logic and embedded DOM seam** (existing node frontend tests): Home Option dialog
  Max Workers prefill/payload/copy/unchanged check; Worker view model for multiple current tickets,
  `activeCount/maxWorkers`, waiting precedence and Start/Stop confirmation text; Workers table and
  panel rendering of the new pills and current-ticket labels; Worker panel still read-only. Browser
  verification on isolated data covers the final UI diff per the repository frontend verification
  guide. This catches view-model and DOM regressions; it misses real SSH/network behavior, which is
  unchanged.
- **Prompt contract** is asserted at the Worker service claim seam with exact strings for both
  `maxWorkers == 1` and worktree mode.

## Required Skills

- `miso` — web handlers, GORM/SQLite, domain services and generated API annotations.
- `tdd` — all implementation tickets.
- `code-review` — review before User Handover.
- `browse:browse` — browser verification of the Workers tab and Home Option dialog changes.

## Acceptance Criteria

- [ ] `home_option` stores `max_workers` integer not null default 1; existing Home Options
      migrate to 1; values outside 1..10 fail with `VALIDATION_FAILED` and `WORKER_HOME_NOT_GIT`
      is used for non-Git concurrent Home Options.
- [ ] Home Option create/update/list API accepts, preserves and returns `maxWorkers` as specified,
      and the Home Option dialog edits it with prefill, copy and unchanged-check support.
- [ ] A started Worker keeps at most `maxWorkers` unfinished Worker Sessions for its Home and fills
      free slots with claimable Ready tickets in Prioritized-then-oldest order, never exceeding one
      unfinished session per Ticket.
- [ ] Raising `maxWorkers` on a started Worker fills new slots; lowering it never ends active
      sessions and limits new claims until the unfinished count is below the new value.
- [ ] Stop prevents new claims and drains every active Worker Session before the Worker shows
      stopped; draining state stays running/waiting while any session is unfinished.
- [ ] Each active Worker Session has its own opencode session, tmux window, Agent Attachment, Agent
      Chat link and Worker Session row; Finish, transitions, pty close, session loss and restart
      reconcile act per session.
- [ ] Unexpected death of one active session adds its failure comment, finishes it, sets
      `started=false`, leaves Ticket Followed, and does not kill other active sessions; no new
      claims occur until Start.
- [ ] With `maxWorkers > 1`, a non-Git-root Home Option is blocked and Start fails with
      `WORKER_HOME_NOT_GIT`; with `maxWorkers == 1`, non-Git paths and existing launch behavior are
      unchanged.
- [ ] With `maxWorkers > 1`, each claim creates the sibling worktree and branch from the Home
      Option path's `HEAD`, launches the session in that worktree, uses the worktree prompt
      contract, and applies the launch-failure policy when creation fails; Worker never deletes
      worktrees or branches automatically.
- [ ] Worker list/panel returns and renders `maxWorkers`, `activeCount`, and ordered
      `currentTickets` (`currentTicket` removed), displays `activeCount/maxWorkers`, shows the first
      current ticket plus `+N more`, keeps waiting precedence for any waiting session, and updates
      Start/Stop confirmations.
- [ ] Worker Session list remains read-only and shows all live and finished sessions; full
      `./scripts/check.sh`, API documentation generation, frontend tests, and browser verification
      pass.
- [ ] Worker prompt is byte-for-byte unchanged for `maxWorkers == 1` and matches the quoted
      worktree contract for `maxWorkers > 1`.

## Out of Scope

- More than one unfinished Worker Session for the same Ticket, or parallel work inside one Ticket.
- A global concurrency limit or configuration outside each Home Option.
- Automatic merge, branch cleanup, worktree removal, or conflict resolution for ticket worktrees.
- Worktree automation for repositories other than the Home Option Git repository; agents still
  report other repositories through the ticketbox skill.
- Per-slot Worker rows, per-slot Start/Stop, slot pinning, or per-slot priority.
- Concurrent Workers for a non-Git Home Option.
- Changes to Finish API validation, ticket status transitions, the Worker prompt for single-worker
  Homes, or existing tmux/opencode status/attach behavior beyond removing pty-based death.
- Runtime limits, failure-attempt caps, automatic retry of dead sessions, or headless operation.

## Further Notes

- This is a change to shipped Home Worker behaviour, so it gets its own record; the shipped
  `home-workers` spec stays frozen.
- The earlier pty fix already makes Worker Session liveness independent of tmux window presence;
  a closed pty never counts as an unexpected active-session death, and opencode session loss does.
- Worker worktree creation uses the local Git CLI already required for Branch diff repository
  resolution; no new external service or credential is introduced.
- The plan was confirmed with per-Home `maxWorkers`, sibling worktree naming, refusing concurrent
  non-Git Homes, base `main`, and full spec-plus-tickets flow.
