# 02: Per-ticket worktree isolation for multi-worker Homes

**What to build:** When a Home Option has `maxWorkers` greater than 1, its path must be a Git
worktree root; otherwise the Worker entry is blocked and Start fails with `WORKER_HOME_NOT_GIT`.
With `maxWorkers` greater than 1, each claim creates a sibling worktree and branch from the Home
Option path's current `HEAD`, launches the session in that worktree, and sends the worktree prompt
contract. With `maxWorkers` 1, non-Git paths, launch location and prompt stay unchanged.

**Blocked by:** 01 (Home Option Max Workers setting).

**Repo:** ticketbox

**Status:** ready-for-agent

- [ ] `maxWorkers > 1` on a non-Git-root Home Option marks the Worker blocked with a clear reason
      and makes Start return `WORKER_HOME_NOT_GIT`; missing/invalid path keeps the existing missing
      path block precedence; `maxWorkers == 1` keeps existing non-Git behavior.
- [ ] `maxWorkers > 1` claim creates sibling worktree `<home parent>/<home base>-worker-<last 8
      ticket id chars>` on branch `ticket-<last 8 ticket id chars>` from the Home Option path's
      current `HEAD` (no fetch/pull/branch switch).
- [ ] The Worker Session launches in the ticket worktree with Agent Attachment, Agent Chat link
      and tmux window unchanged, and uses the quoted worktree prompt lines from the spec;
      `maxWorkers == 1` prompt remains byte-for-byte unchanged.
- [ ] Worktree creation failure follows the existing launch-failure policy (failure comment,
      session finished, ticket stays Followed, `started=false`, no retry), and Worker never
      deletes worktrees or branches automatically.
- [ ] Worker/HTTP tests cover non-Git blocking, worktree path/branch/HEAD base, launch working
      directory, prompt contracts, launch-failure behavior and unchanged single-worker behavior.
