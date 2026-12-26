**Status:** done

## Problem Statement

Agent Chat shows image previews only for images the user sent. When the opencode agent presents an
image in its response — for example after reading an image file with a tool, or by linking an image
file from its answer — the ticket box drops it. The assistant text reaches the browser, but the image
itself does not.

The only current workaround is for the agent to write a base64 `data:` image in markdown. That puts
the complete image bytes into the streamed assistant text: the markdown renderer repeatedly prints
the growing base64 text while the response streams, the mobile browser re-renders it on every
update, and the conversation carries a large payload for one image. A short file link plus a ticket
box image preview avoids all of that.

## Solution

Support Agent Chat Response Images. The opencode agent presents an image with a short local file
link in its markdown answer, or with a tool result that carries a file attachment. While mapping the
open code message, the ticket box resolves the file inside the opencode session workspace, confirms
it is a supported image, removes the raw file link from the displayed assistant text, and adds image
metadata to the assistant message. The frontend shows a thumbnail row below the assistant response,
using the existing image preview dialog. The ticket box proxies the image bytes through the existing
Agent Chat Image endpoint and stores no copy.

Only files inside the opencode session workspace are accepted. A missing, unreadable, non-image,
unsupported or out-of-workspace file leaves the agent text unchanged and produces no preview.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user reading an Agent Chat, I want to see a thumbnail of an image the agent presents in its response, so that I can see the image without leaving the chat.
2. As a user, I want to click a response thumbnail and see the full image in the existing image preview dialog, so that I can inspect it without losing my place.
3. As a user, I want the agent's answer to stay short, so that a mobile browser does not have to render large base64 text while the answer streams.
4. As a user, I want images returned by agent tools, such as reading an image file, shown below the response, so that a tool-produced image is visible without the agent embedding its bytes in text.
5. As a user, I want an agent file link to an image inside the session workspace converted into a preview below the response, so that the agent can present a file by name instead of pasting base64.
6. As a user, I want the raw file link removed from the displayed answer once it becomes a preview, so that the answer does not show a broken or duplicate image link.
7. As a user, I want links to files outside the session workspace, missing files, directories, non-image files, and unsupported image types left as ordinary markdown, so that the feature never exposes arbitrary files or makes an answer fail.
8. As a user, I want an agent response containing only an image link to still appear with its preview, so that an image-only answer is visible.
9. As a user, I want multiple response images shown in the order they appear in the answer and tool results, so that their order matches the response.
10. As a user, I want at most 20 response images per message, matching the existing Agent Chat Image cap, so that one response cannot grow the message list without limit.
11. As a user, I want existing user-message image thumbnails, queued-message thumbnails, attachment upload, send, and preview behaviour to stay unchanged, so that the current experience is not disturbed.
12. As a user reading on a phone through Remote access, I want response images to load through the same ticket box origin, so that they use my existing Remote Session and need no opencode credentials.
13. As a user, I want response image previews to survive paging, history reload, and live assistant text updates, so that a streaming response does not drop images that already appeared.
14. As a user, I want a preview to appear after the assistant response or tool completes, so that I do not wait for a partial file link to become an image.
15. As a developer, I want message history responses to carry image metadata and relative URLs only, never image bytes, so that history payloads stay small.
16. As a developer, I want the image endpoint to serve assistant response images by the same `(sessionId, messageId, index)` identity as user images, so that the frontend treats every Agent Chat Image URL as opaque and the existing preview path is reused.
17. As a developer, I want the ticket box to keep no durable copy of response images, so that the existing no-storage boundary for Agent Chat Images stays intact.
18. As a developer, I want workspace path checks to reject `..` traversal and symlink escapes, so that a model-written link cannot read files outside the session workspace.
19. As a developer, I want markdown file links parsed with a CommonMark-compliant parser rather than ad hoc text splitting, so that markdown edge cases do not turn into security or correctness bugs.
20. As a developer, I want the same extraction order used when listing messages and when serving an image, so that an image URL index always resolves to the image the message metadata named.
21. As a developer, I want unsupported or unreadable agent image data ignored quietly, so that one bad tool attachment does not fail the whole message history response.
22. As a developer, I want tool-result file attachments accepted in the existing opencode attachment shapes, so that images from different opencode versions and clients work without format-specific frontend logic.

## Implementation Decisions

- Add **Agent Chat Response Image** to the glossary: an image presented by the opencode agent in an assistant message, from a tool result file attachment or from a workspace-contained markdown file link. Existing **Agent Chat Image** keeps its meaning for images the user sends with a message.
- Extend assistant message mapping to collect Agent Chat Response Images from two sources, in assistant content part order:
  1. Any `file` entry in a tool result content list. Accept the same encoded attachment shapes already used for Agent Chat Images: a `data:<mime>;base64,<data>` URI, or an inline `data` plus `mime` pair. Use the existing content-type detection, allowed image type set, filename sanitization and image-size cap. Non-image files, unsupported image types, undecodable base64 and oversized images are ignored.
  2. Local image links and image markdown in assistant text parts, parsed with a CommonMark-compliant markdown parser library (no hand-written markdown parser or regex). Accept markdown image syntax and markdown link syntax whose destination is a local path or a `file:` URI. Relative destinations resolve against the opencode session workspace; absolute destinations are accepted only when they resolve inside the workspace. Percent-encoded destinations are decoded. `http:`, `https:`, `data:` and other non-local schemes are not file links and are left as ordinary markdown handling.
- Workspace means the opencode session's current location directory as reported by opencode. The workspace is resolved fresh when needed; if it is unavailable, tool-result file attachments still work and markdown file links are ignored. No new configuration key names workspace roots.
- A file link is accepted as a response image only when the resolved path is a regular file inside the real workspace root, the bytes detect as one of the allowed image types, and the decoded size is within the existing maximum image size. Resolve symbolic links and reject escapes after resolution. A missing file, directory, unreadable file, non-image, unsupported type or out-of-workspace target leaves the markdown unchanged.
- When a file link is accepted, remove that markdown image or link node from the displayed assistant text and add it to the message's response images. Leave all other markdown text intact. An assistant message that becomes empty after extraction but still carries response images is still returned so its previews can render.
- Response image metadata uses the existing Agent Chat Image shape and relative ticket box image URL. Order is assistant content part order; inside a text part, markdown source order; inside a tool part, content entry order. The index is the zero-based position among accepted response images in that message. At most 20 response images are accepted per message; accepted tool images beyond the cap are ignored and accepted file links beyond the cap remain ordinary markdown.
- Extend the existing Agent Chat image endpoint to serve assistant response images as well as user images. The request parameters stay the same: `sessionId`, `messageId`, `index`, optional `cursor`, optional `queued`. For an assistant message, the endpoint re-reads the matching opencode message page, extracts response images with the same rules and order used for the message list, selects the indexed image, and returns it with the existing content type, length and inline filename headers.
- The spawn domain owns message mapping, markdown link extraction, workspace path resolution, file reading and image extraction. The web handler stays thin and only decodes the request and writes the result. There is no cache and no lock: each message list request reads opencode and workspace files fresh, and each image request re-reads the opencode message page and workspace file fresh.
- Use the existing refresh notifications on tool and text completion. No new streamed event payload carries image metadata or bytes; when the response completes, the existing refresh reloads message history and the image metadata appears.
- Frontend rendering reuses the existing Agent Chat image thumbnail row and preview dialog. Assistant messages gain the same image row below their rendered response content. Message normalization and live message merging preserve assistant image metadata in the same way they preserve user images. Remove the user-role-only restriction.
- Keep image data out of message history responses. Extracted file links are removed from returned text; tool file entries are represented only as metadata. Agents should present workspace images with file links or tool results, not base64 `data:` markdown; markdown `data:` and `https:` image handling stays existing markdown renderer behaviour.
- Update generated API registration and API documentation in the same change that changes the message and image endpoint contracts.

## Testing Decisions

- Tests assert observable behaviour: the message history response's assistant image metadata, URL shape, text after link extraction, and the image endpoint's bytes and error envelope.
- Test at the existing three seams:
  1. Spawn domain tests against the existing fake opencode HTTP server and a temporary workspace: tool-result file attachments in both accepted shapes, filtering of non-images/unsupported/oversized/undecodable entries, ordering and cap; markdown image and link extraction with relative, absolute and `file:` destinations inside the workspace; rejection of traversal, symlink escape, outside-workspace paths, missing files, directories, non-images and unsupported types leaving markdown unchanged; image-only assistant message retention; unchanged user-message image mapping.
  2. Web endpoint tests against the existing fake opencode server and temporary workspace: assistant message metadata and relative URLs, image fetch for sent assistant messages across page cursors, content headers, validation/not-found/service error envelopes, and unchanged user image endpoint behaviour.
  3. Frontend tests in the existing Node test script: normalization and live merge preserve assistant images; assistant response renders the thumbnail row and opens the existing preview dialog; user and queued message rendering stays unchanged.
- Existing Agent Chat Image tests and the repository check script, including the generated API drift check and embedded frontend checks, remain the regression baseline.

## Required Skills

None — `AGENTS.md` requires `miso`, which covers the repo's Go and web conventions.

## Acceptance Criteria

- [x] Assistant messages in Agent Chat with a tool-result image or a workspace markdown file-link image show an ordered row of thumbnails below the response.
- [x] Clicking an assistant response thumbnail opens the existing image preview dialog with the full image.
- [x] Accepted markdown image and link nodes are removed from displayed assistant text; other markdown stays unchanged.
- [x] Relative, absolute-inside-workspace and `file:` URI destinations resolve against the opencode session workspace.
- [x] Out-of-workspace paths, `..` traversal, symlink escapes, missing files, directories, non-images, unsupported image types and oversized files are ignored and leave markdown unchanged.
- [x] Tool-result file attachments in both accepted shapes produce response images; invalid entries are ignored without failing message history.
- [x] Response images are ordered by assistant content part and source order, capped at 20 per message, and an image-only assistant message still appears.
- [x] Message history responses carry response image metadata and relative Ticketbox URLs only, never image bytes.
- [x] The image endpoint serves assistant response images with the correct content type, length and inline filename, including messages listed from older page cursors.
- [x] Existing user and queued message image previews, headers, URL shapes, error codes and tests stay unchanged.
- [x] Assistant response previews survive history reload, pagination and live assistant text updates; they appear after the existing completion/tool refresh.
- [x] Response images work through Remote access using the existing same-origin session cookie gate.
- [x] No ticket box table, column or disk storage is added for Agent Chat Response Images.
- [x] Generated API registration and API documentation are updated; the full check script passes.

## Out of Scope

- Storing Agent Chat Response Images in the ticket box database or on disk.
- Changing how users upload, send or preview Agent Chat Images on user and queued messages.
- Accepting images outside the opencode session workspace.
- Proxying remote `http:` or `https:` images, or fetching images from the network.
- Changing how markdown `data:` or `https:` images render in the assistant text; agents should use file links or tool results instead of base64 markdown.
- Rendering images inline at the exact markdown position; response images render as a thumbnail row below the assistant response.
- Previewing non-image files such as PDFs.
- Adding a new streamed event type or changing existing text delta streaming.
- Changing opencode's agent prompt, tools or rendering.

## Further Notes

- OpenCode's assistant content has text, reasoning and tool parts; it has no top-level image or file content part. Tool results can carry `file` content entries with data-URI images. Assistant markdown file references are plain text and opencode does not rewrite or resolve them.
- Existing shipped spec `.scratch/20261225-1508-agent-chat-image-preview/spec.md` is frozen. Its out-of-scope lines for assistant/tool images are superseded by this spec in a new record.
- Base branch recorded from the working checkout: `main`.

## Contracts

### Data

No ticket box table, column or index changes. Agent Chat Response Image metadata is derived on each message history request and never stored.

An Agent Chat Response Image is identified within a session by `(sessionId, messageId, index)`. A message id is unique within a session, `index` is the 0-based position among accepted response images in that assistant message, and one message carries zero to 20 response images. Each index addresses at most one image; the ticket box store holds zero rows for it.

Message history response (`GET /ticket/agent-chats/messages`) — each assistant message in `messages[]` gains response image metadata in its existing `images` array, always an array, empty when none:

| Field | Type | Rule |
|---|---|---|
| `id` | string | Stable identifier derived from message id and index |
| `filename` | string | Sanitized file basename or tool attachment name |
| `contentType` | string | One of `image/png`, `image/jpeg`, `image/gif`, `image/webp` |
| `size` | integer | Decoded byte length |
| `url` | string | Relative ticket box URL that serves the image bytes |

Queued inbox messages remain user messages only; compaction and other non-assistant messages carry no response images.

### Interfaces

Image endpoint (`GET /ticket/agent-chats/image`) keeps its query contract and accepts assistant sent messages in addition to user messages:

| Parameter | Required | Rule |
|---|---|---|
| `sessionId` | yes | Non-blank; must be an Agent Chat |
| `messageId` | yes | Non-blank opencode message id (user, assistant or inbox item id) |
| `index` | yes | Non-negative integer response image index, or Agent Chat Image index for user messages |
| `cursor` | no | Opencode message page cursor the message was listed from; omitted for the latest page |
| `queued` | no | Omit, empty or `false` for a sent message; `true` only for a queued user inbox item |

For an assistant message, the same `messageId` and `index` resolve through the same extraction order used by message history. Success returns raw image bytes with `Content-Type`, `Content-Length` and inline `Content-Disposition` filename. Failure codes remain:

| Code | When |
|---|---|
| `VALIDATION_FAILED` | Missing or malformed request parameters |
| `AGENT_CHAT_NOT_FOUND` | Session is not a known Agent Chat |
| `AGENT_CHAT_IMAGE_NOT_FOUND` | Message or indexed image does not exist or is no longer extractable |
| `AGENT_SERVICE_UNAVAILABLE` | Opencode unreachable, unavailable or authentication rejected |
| `AGENT_SESSION_NOT_FOUND` | Opencode reports the session missing |
| `AGENT_CHAT_FAILED` | Opencode returns another status or an undecodable response |

Accepted local link destinations:

| Form | Rule |
|---|---|
| Relative path | Resolved against the opencode session workspace |
| Absolute path | Accepted only when inside the workspace |
| `file:` URI | Local path decoded; accepted only when inside the workspace |
| `http:`, `https:`, `data:` or other scheme | Not a file link; leave markdown handling unchanged |

### Config

N/A — no new configuration keys. Existing image size, image count and allowed image type limits apply.

## Invariants

- The ticket box never stores Agent Chat Response Image bytes, rows or files.
- Only images inside the opencode session workspace are accepted from markdown file links; tool-result file attachments come from the opencode message.
- Accepted file-link markdown is removed from displayed assistant text; rejected or non-image markdown is never rewritten.
- Message list responses carry response image metadata and relative URLs only, never image bytes.
- Image bytes are always fetched through the ticket box; the browser never contacts opencode or reads the local workspace directly.
- Response images appear in assistant content part order, then source order, capped at 20 per message.
- Existing Agent Chat Image behaviour for user and queued messages is unchanged.

## States and failure

Agent Chat Response Images have no ticket box state machine and no stored state. Each message history request extracts metadata fresh; each image request is stateless and either returns bytes or a JSON error envelope. A missing or invalid file link is not an error: the markdown stays unchanged and message history succeeds. Missing or unreadable tool file entries and invalid base64 are ignored. An image that changes or disappears between message listing and image fetch fails with `AGENT_CHAT_IMAGE_NOT_FOUND` for that image only. Opencode failures reuse the existing mappings for message pages and the Agent Chat image endpoint. There is no retry beyond the existing opencode reader behaviour and no cache to invalidate.

## Boundaries

OpenCode owns the session messages, tool-result file content, assistant markdown text and session workspace location. The ticket box reads them; it never writes to opencode. The workspace filesystem is read-only to the ticket box: it stats and reads regular image files inside the workspace root when resolving a file link, and never writes, moves or deletes them. The browser owns only display and click-to-preview; it fetches image bytes from the ticket box image endpoint. There is no lock, no cache and no idempotency key because every read is fresh and no write happens. When opencode is down, message history fails with the existing agent service errors and individual image requests fail with the same family of errors. When the workspace is unavailable, tool-result response images still work and markdown file links are ignored.
