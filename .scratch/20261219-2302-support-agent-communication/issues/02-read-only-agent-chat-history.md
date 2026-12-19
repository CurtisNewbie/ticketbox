# 02: Read-only Agent Chat history and ticket Chat entry point

**What to build:** Selecting an Agent Chat in the Agents tab, or clicking Chat in the ticket View dialog's Agent Attachment block beside Show Agent, opens the chat panel with the session's full text conversation fetched from the opencode V2 HTTP API through the discovered service endpoint. User messages show as plain text and assistant text parts show as sanitized Markdown rendered by a vendored browser renderer and sanitizer; reasoning and tool internals are hidden. Older pages load through the opaque cursor, and opencode service/session failures show a clear offline or unavailable state with retry.

**Blocked by:** 01

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/agent-chats/messages` returns chronological text messages (user prompt text; assistant text parts joined between reasoning/tool parts omitted), `nextCursor` for older pages, and maps missing chat, service unavailability, missing session and unexpected upstream failures to their spec error codes.
- [x] Opencode chat access discovers `service.json` per operation, applies Basic auth, and handles cursor pagination and empty text messages according to the spec contracts.
- [x] Agents tab entries are selectable and open the chat panel; ticket View shows a Chat action beside Show Agent that opens the same session's chat.
- [x] Assistant Markdown renders through a vendored static Markdown renderer plus HTML sanitizer, user text stays plain, and rendered markup cannot execute active content.
- [x] Chat panel loads older messages when `nextCursor` is present, shows offline/session-unavailable state with retry, and disables chat input until history is available.
- [x] Chat panel and Agents tab layout work on desktop and narrow layouts without breaking existing dialogs, tabs or Remote access behavior.
- [x] Backend API tests with fake opencode server, frontend logic/check tests and `./scripts/check.sh` pass.
