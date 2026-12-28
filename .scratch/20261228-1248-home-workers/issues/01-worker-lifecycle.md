# 01: Worker lifecycle, finish API, and worker state endpoints

**What to build:** A persisted per-Home Worker backend that runs on Ticketbox startup and through
HTTP for every active Home Option. A user can list Workers, Start and Stop one idempotently, and
watch it claim the oldest claimable Ready ticket for its Home (matching the Home Option name
case-insensitively, skipping tickets with a live Agent Attachment) by atomically moving it Ready →
Followed with `session=<new session id>` and creating a fresh opencode session and tmux window at
the Home Option path in a dedicated detached per-Home `ticketbox-worker-` tmux session. The Worker
Session uses the dedicated prompt (builtin Ticketbox prompt, Worker lifecycle/finish instructions,
trimmed Home Option extra prompt), records the existing Agent Attachment and Agent Chat link, and
supports the finish API for worker sessions only (requires the ticket status Done for an active
session, returns `WORKER_TICKET_NOT_DONE` with a merge-and-user-agreement hint otherwise, is idempotent,
does not change ticket status, waits for the opencode turn to become idle with no timeout, then
closes tmux). Ticket transitions out of
Followed close tmux immediately; dead active sessions add a failure comment, leave the ticket
Followed and stop that Home's Worker; Stop drains the current session including waiting on
question/permission; restart resumes started Workers and reconciles live/dead sessions; Home
Option deletion is blocked while a Worker is started or has an unfinished session; manual Spawn
ignores Worker tmux sessions. Generated API documentation and tests are updated.

**Blocked by:** None (can start immediately).

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/workers`, `POST /ticket/workers/start`, `POST /ticket/workers/stop` and
      `POST /ticket/agent/session/finish` match the spec contracts, paging and failure codes,
      including `WORKER_HOME_PATH_MISSING`, `WORKER_DRAINING`, `AGENT_SESSION_NOT_WORKER`,
      `WORKER_SESSION_MISMATCH`, `WORKER_TICKET_NOT_DONE` and `HOME_OPTION_WORKER_ACTIVE`.
- [x] Every active Home Option has a Worker entry; missing/invalid absolute path is blocked and
      cannot start; started state persists and idempotent Start/Stop behave as specified.
- [x] Claiming rechecks under the ticket lock, claims only the oldest eligible Ready ticket for the
      Home, skips live manually attached tickets, creates the Worker Session and moves the ticket
      with the session remark atomically, and never claims Draft/Followed/Done/Closed/deleted tickets.
- [x] A claim launches a fresh opencode session and tmux window in the dedicated per-Home
      `ticketbox-worker-` tmux session at the Home Option path with the exact worker prompt contract,
      records the Worker Session and existing Agent Attachment/Agent Chat link, and treats launch
      failure as unexpected active-session death.
- [x] Manual Spawn ignores `ticketbox-worker-` tmux sessions and returns the existing no-tmux error
      when no other tmux session exists.
- [x] The finish API validates matching worker sessions, requires ticket Done for an active session
      (`WORKER_TICKET_NOT_DONE` merge-and-user-agreement hint otherwise), is idempotent, does not
      change ticket status, drains until opencode reports idle/error (or the session is lost) with
      no timeout, closes tmux, and keeps the Agent Chat link/Agent Attachment when the ticket stays
      Followed.
- [x] Ticket transitions out of Followed (or deletion) close tmux immediately and let a started
      Worker claim the next ticket; unexpected active-session death comments, finishes the session,
      leaves the ticket Followed and stops that Home's Worker without retrying.
- [x] Waiting on a Question Form or Permission Request keeps the session alive; Stop waits for the
      user answer and drains the current ticket; there is no max-runtime timeout and no failure cap.
- [x] Restart resumes started Workers, reconnects live unfinished sessions, finishes dead
      finish_requested sessions, applies the dead policy to dead active sessions, and drains stopped
      Workers without claiming.
- [x] Deleting a Home Option fails with `HOME_OPTION_WORKER_ACTIVE` while its Worker is started or
      has an unfinished session; a stopped Worker with only finished sessions allows deletion.
- [x] New endpoints carry misoapi annotations and the generated API documentation is updated; worker
      domain/service and HTTP tests cover the spec seams.
