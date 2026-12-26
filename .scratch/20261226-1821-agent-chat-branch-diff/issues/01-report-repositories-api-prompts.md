# 01: Report repositories from agents and prompt/skill integration

**What to build:** Agents can report worktree or other repository directories for their root Agent
Chat through a new additive API; Ticketbox validates and stores deduplicated repositories per chat
and removes them when the chat is removed. Ticketbox skill documents reporting, and Spawn + New Chat
prepend the approved builtin Ticketbox prompt.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] `POST /ticket/agent-chats/repositories` accepts `{sessionId, directories}`, validates all
      directories atomically, resolves linked worktrees/subdirectories to canonical repositories,
      deduplicates by Git repository, stores additive idempotent rows, and returns
      `{sessionId, repositories}`.
- [x] Blank/unknown session, relative/missing/non-directory/non-Git paths, and empty directory
      lists return the specified error codes without writing partial rows; git failures map to
      `AGENT_CHAT_FAILED`; subagent session ids are not resolved to parent chats.
- [x] Stored reported repositories are deleted when their Agent Chat is removed.
- [x] Ticketbox skill documents when and how the root Agent Chat agent reports directories, using
      `$OPENCODE_SESSION_ID`, and states subagents do not report.
- [x] Spawn prompts (single and batch) prepend the exact builtin Ticketbox prompt approved in the
      spec before existing prompt lines.
- [x] New Chat first prompt prepends the exact builtin Ticketbox prompt and blank line before user
      text, including slash-command and image-only first messages; follow-up sends and attach do not
      gain the prefix.
- [x] Remote access gate, API docs generation, and full relevant tests pass.
