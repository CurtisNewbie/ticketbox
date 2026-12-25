# 02: Live tool refresh from OpenCode events

**What to build:** OpenCode tool lifecycle events for a root Agent Chat trigger the existing Agent Chat refresh notification so the frontend reloads the snapshot and shows running, completed and failed tool rows. Called, success, failed and durable tool events notify; progress and input-delta events only observe; child/subagent-session events are ignored; unread behavior is unchanged. No new ticketbox SSE event type is added.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Root-session `session.tool.called`, `session.tool.success`, `session.tool.failed` and `session.tool.durable` events deliver an Agent Chat refresh notification.
- [x] Progress and input-delta tool events do not notify refresh; child/subagent-session tool events do not notify; existing text/form/execution handling is preserved.
- [x] Tool lifecycle events do not change unread state.
- [x] Tests cover root notification, child-session ignore, non-refreshing tool events and unchanged unread behavior at the existing fake OpenCode SSE seam.
