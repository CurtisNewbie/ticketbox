# 01: Agent Chat image send and history placeholder

**What to build:** The Agent Chat send API accepts ordered `imageIds` of uploaded unbound Ticket Images and sends them to the opencode agent with the message, allowing text-only, text-plus-images, and image-only messages. A message with images is always sent as a normal prompt even when its text starts with `/`; text-only slash commands keep their existing Command behavior. Staged unbound image rows are deleted after a successful prompt and left for the existing sweep after a failure. Message history reports the server `maxImages` cap and shows `Images sent` for an empty-text user message that carried files, without exposing image data. API documentation and the glossary describe the behavior.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] `POST /ticket/agent-chats/messages` accepts optional ordered `imageIds` (max 20) and allows empty trimmed `text` when images exist; empty text with no images is rejected with `VALIDATION_FAILED`.
- [x] Blank/duplicate/over-cap image ids and images already attached to a ticket description or comment return `VALIDATION_FAILED`; unknown image ids return `TICKET_IMAGE_NOT_FOUND`; none of these send to opencode.
- [x] Text-only sends keep the exact existing opencode prompt payload and Command/Compaction routing; sends with images send a normal prompt with `delivery: "steer"`, `resume: true`, `text` possibly empty, and ordered `files` entries `{uri: "data:<contentType>;base64,<base64>", name: filename}`.
- [x] Successful prompts delete the staged image rows when still unbound under the Ticket Image lifecycle lock and transaction; failed prompts leave them unbound for the existing sweep; attached images are never deleted.
- [x] `GET /ticket/agent-chats/messages` returns `maxImages` (20), maps an empty-text user message with files to `Images sent`, keeps text-plus-files as text only, and never returns files/image data.
- [x] Domain, HTTP, and message-history tests cover these behaviors, and generated API documentation plus the glossary describe Agent Chat Images, `imageIds`, `maxImages`, and `Images sent`.
