# 02: Document Spawn's opencode and tmux limitation in README

**What to build:** The README has a Spawn section that states clearly that Spawn supports only
`opencode` for now, is meant for users who use tmux and opencode routinely, opens a window in the
most recently active tmux session and launches opencode there, and requires tmux and opencode on
`PATH`, a running tmux session, and an active Home Option with an absolute path for every selected
ticket's Home. It also briefly describes Spawn Batch (one session per Home among selected tickets)
and Spawn Each (one session per ticket).

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] README documents that only `opencode` is supported for Spawn for now and that Spawn is for
      users who use tmux and opencode routinely.
- [x] README states the requirements: tmux and opencode on `PATH`, a running tmux session, and an
      active Home Option with an absolute path per selected ticket's Home.
- [x] README briefly covers Spawn Batch and Spawn Each behaviour accurately.
