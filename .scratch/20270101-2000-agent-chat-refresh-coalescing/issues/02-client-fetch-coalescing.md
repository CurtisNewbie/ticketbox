# 02: Coalesce client transcript and entry fetches

**What to build:** An open **Agent Chat** has at most one transcript fetch in flight; refresh events during it collapse into one trailing reload. The load started by opening the chat applies even when refresh events arrive while it loads. Only responses for the currently opened chat mutate transcript or entry state. Status, usage and loaded-skill entry data is fetched immediately on open, page reconnect and chat-list changes, and from refresh activity at most once per 1000 ms with a trailing fetch after the burst.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] At most one transcript fetch is in flight per open **Agent Chat**; a burst collapses to at most one trailing fetch.
- [x] Opening an **Agent Chat** during an active turn applies the reset load even while refresh events arrive, and a trailing reload runs when refresh activity was missed.
- [x] Refresh activity fetches entry data at most once per 1000 ms, with a trailing fetch after the burst, and immediately on open, reconnect and chat-list changes.
- [x] Responses for a closed or switched-away **Agent Chat** never mutate the transcript or entry.
- [x] Frontend tests cover the scheduling at the Agent Chat event-handler seam, including stale-response rejection and trailing reload.
