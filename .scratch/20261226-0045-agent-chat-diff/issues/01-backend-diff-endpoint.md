# 01: Backend Agent Chat diff endpoint

**What to build:** Ticketbox exposes `GET /ticket/agent-chats/diff?sessionId=...` returning OpenCode's whole-session diff for an Agent Chat as a non-null `files` array with `file`, `patch`, `additions`, `deletions` and `status`. The handler validates a non-blank session id, checks the session is a known/observed Agent Chat, reads the OpenCode service endpoint through the existing service discovery and Basic auth, reads the session message list to pick `from` as the first user message at or after the newest location-switch marker (or the first user message when never moved) and `to` as the newest user message, calls OpenCode session diff with `context=12` and a 30-second timeout, and normalizes the response. No user message at/after the newest location switch returns empty `files` without calling diff. `from` equal to `to` sends only `from`. Blank session id returns `VALIDATION_FAILED`; unknown Agent Chat returns `AGENT_CHAT_NOT_FOUND`; missing/unreachable service or 401 returns `AGENT_SERVICE_UNAVAILABLE`; OpenCode 404 returns `AGENT_SESSION_NOT_FOUND`; 400, other non-200, decode failure or unexpected upstream failure returns `AGENT_CHAT_FAILED`. The OpenCode password never reaches the response. The route follows ADR 0002 remote access. Tests cover the request query and range rules, error mapping and JSON contract at the existing fake OpenCode seam.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/agent-chats/diff?sessionId=...` returns `{files: [...]}` with `file`, `patch`, `additions`, `deletions`, `status` and a non-null empty array when no diff is available.
- [x] Backend picks `from`/`to` across the whole session since the newest location switch, sends `context=12`, omits `to` when equal to `from`, and skips the diff call when no user message follows the newest switch.
- [x] Validation/ownership and failure codes match the spec: `VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_SERVICE_UNAVAILABLE`, `AGENT_SESSION_NOT_FOUND`, `AGENT_CHAT_FAILED`.
- [x] OpenCode Basic auth and service discovery are reused; the OpenCode password is never present in the ticketbox response; the 30-second diff timeout and cancellation apply.
- [x] Backend domain and web handler tests cover query/range rules, error mapping, JSON contract and remote access; Go tests pass.
