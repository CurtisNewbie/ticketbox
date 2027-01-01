# 01: Coalesce Agent Chat refresh notifications per session

**What to build:** While an agent turn runs, bursts of OpenCode tool, step and lifecycle events for one **Agent Chat** produce at most one immediate refresh event and one trailing refresh event per 200 ms window on the server's Agent Chat event stream. Refresh notifications for different chats coalesce independently. Streaming text deltas, unread marking and reconnect behavior stay immediate and unchanged. The refresh event payload keeps its existing shape.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] A burst of OpenCode tool, step and lifecycle events for one **Agent Chat** produces at most one immediate and one trailing refresh per 200 ms window, with no per-event refresh.
- [x] Refresh notifications for different sessions coalesce independently.
- [x] Streaming assistant text deltas, unread marking and reconnect behavior stay immediate and unchanged.
- [x] The refresh SSE payload keeps its existing fields; no event or endpoint contract changes.
- [x] Server tests cover the coalescing at the subscriber event seam, including missing trailing refresh and cross-session independence.
