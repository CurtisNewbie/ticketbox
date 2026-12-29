# 03: Concurrent Worker slots, API and Workers tab

**What to build:** A started Worker keeps up to `maxWorkers` unfinished Worker Sessions for its
Home, claiming Ready tickets into free slots in Prioritized-then-oldest order. Stop drains every
active session before stopping, raising `maxWorkers` fills new slots, lowering it never ends
sessions, and per-session Finish, transitions, pty close, session loss and restart reconcile work
independently. The Worker entry API exposes `maxWorkers`, `activeCount` and ordered
`currentTickets` in place of `currentTicket`, and the Workers tab shows active count against the
limit and every current ticket.

**Blocked by:** 02 (Per-ticket worktree isolation for multi-worker Homes).

**Repo:** ticketbox

**Status:** done

- [x] A started, unblocked Worker claims Ready tickets until it has `maxWorkers` unfinished
      Worker Sessions in Prioritized-then-oldest order, with at most one unfinished Worker Session
      per Ticket and per-slot isolation from ticket 02.
- [x] Raising `maxWorkers` fills free slots; lowering it leaves active sessions running and only
      limits new claims; Start fills slots and stays idempotent; Start during drain still returns
      `WORKER_DRAINING`; Stop drains all active sessions and claims none; deleting a Home Option
      stays blocked while any session is unfinished or the Worker is started.
- [x] Finish, ticket transitions, turn drain, pty close, opencode session loss and restart
      reconcile operate per Worker Session; finishing one frees a slot and fills it when started;
      dead-session policy stops new claims while other active sessions continue draining.
- [x] Worker entry replaces `currentTicket` with ordered non-null `currentTickets` (`{id,title,status}`),
      adds `maxWorkers` and `activeCount`, keeps state `waiting` when any session waits and
      `running` otherwise, and keeps `draining`, `queuedCount` and `nextTicket` behavior.
- [x] Workers table and panel show a neutral `activeCount/maxWorkers` pill, show `None`, first
      ticket title, or `<first title> +N more` with all titles in tooltip, and update Start/Stop
      confirmation wording; Worker Session list stays read-only and shows all sessions.
- [x] Worker/HTTP/frontend tests, generated API docs, full `./scripts/check.sh` and isolated
      browser verification pass.

## Comments

- 2026-12-29: Implemented on integration branch `multi-workers-per-home-integration`. Full `./scripts/check.sh` passed; isolated browser verification covered the Home dialog Max Workers field (default, edit, copy, invalid empty input), Workers table/panel `activeCount/maxWorkers` pills and current-ticket labels, Start/Stop confirmations, read-only Worker Session list, and 390px mobile width without horizontal overflow.
