# 01: Agent Chat command list endpoint

**What to build:** A ticketbox HTTP endpoint `GET /ticket/agent-chats/commands?sessionId=...` that
returns the Commands a valid Agent Chat can execute: ticketbox's local `/compact` merged with
OpenCode's registered commands for that session's location, unique and sorted by name. It validates
the session the way Agent Chat history does, resolves the OpenCode session location, queries the
OpenCode command list for that location, and maps missing service, bad auth, session 404, upstream
failure and malformed data to the existing coded errors. The new route's generated registration and
API documentation are refreshed and pass the drift check. No schema, config or stored command data
is added.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/agent-chats/commands` returns `{sessionId, commands}` for a valid Agent Chat:
  `/compact` is always present once, OpenCode commands for the session's `location[directory]` are
  merged, duplicate names collapse, blank names are ignored, names are unique and sorted
  case-insensitively with a deterministic tie-break, and optional descriptions pass through when
  supplied (including a present empty string).
- [x] Upstream reads use the OpenCode service file credentials and Basic Auth; the command-list
  query carries `location[directory]` when the session location directory is non-empty and omits it
  when empty; each request uses the existing OpenCode timeout with no retry.
- [x] Failure codes match the spec contract for blank session id (`VALIDATION_FAILED`), unknown
  Agent Chat (`AGENT_CHAT_NOT_FOUND`), unavailable/unauthorized OpenCode
  (`AGENT_SERVICE_UNAVAILABLE`), OpenCode session 404 (`AGENT_SESSION_NOT_FOUND`) and other
  non-200/malformed/missing-data responses (`AGENT_CHAT_FAILED`); an upstream failure never returns a
  partial `/compact`-only success.
- [x] Handler tests through the miso gin router with a temporary SQLite database and a fake
  OpenCode server installed through the HOME service discovery file cover success, dedup/sort/merge,
  location scoping, auth and all failure codes, and fail red before implementation and if the
  behavior is reverted.
- [x] Generated route registration and API documentation include the new endpoint and pass the
  existing API drift check; existing Go tests and repository checks pass.
