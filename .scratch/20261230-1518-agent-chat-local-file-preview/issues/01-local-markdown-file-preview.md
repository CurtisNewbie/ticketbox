# 01: Agent Chat local markdown file link previews

**What to build:** When an Agent Chat assistant message links a local markdown file inside the opencode session workspace, the link stays visible and clicking it opens the shared full-screen preview overlay showing sanitized rendered markdown. The spawn domain extracts accepted local markdown links into message `localFiles` metadata, the local-access-only file endpoint serves fresh markdown bytes keyed by session/message/index, remote clients keep ordinary links, and existing response images and artifacts stay unchanged.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Assistant messages with accepted workspace `.md`/`.markdown` links keep visible markdown links; clicking opens the shared preview overlay with filename header, sanitized rendered markdown, close/Escape/backdrop/focus behavior, and allowed markdown images.
- [x] Path rules match response images: relative, absolute-inside-workspace and `file:` destinations resolve against the opencode session workspace; outside paths, `..`, symlink escapes, directories, missing/unreadable/empty/oversized files, invalid UTF-8/NUL markdown and other types stay ordinary markdown.
- [x] Accepted links are ordered by assistant content part then markdown source order, capped at 20 per message, and never duplicate accepted response image links; message history returns `localFiles` with `id`, `filename`, `contentType`, `size`, relative `url`, `href`, preserved through reload, pagination and live merge.
- [x] `GET /ticket/agent-chats/file` re-reads and re-extracts the message, serves markdown bytes with the defined headers, maps failures to standard envelopes including `AGENT_CHAT_FILE_NOT_FOUND`, and is Local access only (`403 LOCAL_ONLY` for non-loopback even with a Remote Session cookie; remote message listings carry empty `localFiles`).
- [x] No storage, table, cache or configuration is added; user messages, comments, ticket descriptions, compaction cards, response images and artifact previews stay unchanged; generated API registration, `doc/api.md` and the shared test suite pass.
