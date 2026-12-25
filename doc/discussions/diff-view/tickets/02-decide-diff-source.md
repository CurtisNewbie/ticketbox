# Decide diff source and session targeting

Type: grilling
Blocked by: 01
Status: closed
Owner: orchestrator

## Question

Based on [the opencode diff research](../research/opencode-diff.md), decide how ticketbox obtains
and scopes diffs:

- Which opencode API/mechanism ticketbox backend calls for an Agent Chat session's diff.
- How the Diff page selects an Agent Chat session and maps it to its opencode session id and
  directory/repo/worktree.
- What diff content is shown (session edits vs branch/working tree, if opencode distinguishes them).
- Refresh/live behavior versus snapshot, and handling of sessions with no directory, no diff, or
  multiple worktrees/repos.

## Resolution

Ticketbox backend calls opencode `GET /api/session/{sessionID}/diff` for the selected Agent Chat's
stored opencode session id, over the existing `service.json` Basic-auth transport. The page shows
the whole session: read `/api/session/{sessionID}/message`, pick the first user message after the
last location switch (or the first user message when the session never moved) as `from`, and the
newest user message as `to`. The Diff page lists Agent Chats and lazily fetches one diff per
selected chat (one request per chat, no batch). Diff freshness is fetch on open/select plus a
manual Refresh button, with no background polling. Service unavailable and session not found are
distinct error states; an empty diff list is a neutral "no diff available" state because opencode
cannot distinguish no changes from no Git/snapshots. Each opencode session belongs to one current
location; no multi-repo aggregation, and file paths stay worktree-root relative as returned.
