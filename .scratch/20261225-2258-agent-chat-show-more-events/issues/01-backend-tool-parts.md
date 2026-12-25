# 01: Backend tool parts in Agent Chat messages

**What to build:** The Agent Chat messages API returns assistant timeline `parts` in OpenCode content order: text parts and normalized non-question tool parts. Each tool part has id, name, normalized status, input object, output text, error text, truncated flag and creation time. Question tool parts stay settled forms only; reasoning-only messages stay omitted; tool-only assistant messages are included. Existing `text`, images, forms, pagination and error behavior stay unchanged. Tests cover the mapping at the existing fake OpenCode messages seam.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Assistant messages in `GET /ticket/agent-chats/messages` carry ordered `parts` with text and non-question tool entries in OpenCode content order.
- [x] Tool parts carry id, name, status (`running`, `completed`, `failed`), input object, output text, error text, truncated flag and creation time with the spec's mapping and safe defaults.
- [x] Tool-only assistant messages are included; reasoning-only messages stay omitted; question parts remain settled forms only; existing text, images, forms and message fields stay unchanged.
- [x] Backend tests cover interleaving, statuses, output/error/truncated mapping, malformed parts and existing behavior at the messages seam.
