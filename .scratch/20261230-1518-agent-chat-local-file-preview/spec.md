**Status:** done

## Problem Statement

An opencode agent in an **Agent Chat** can upload a **Ticket Artifact**, but it often writes a local
markdown or HTML file in its workspace and mentions the file with an ordinary markdown link in its
assistant answer. The rendered link points at a relative path on the Ticketbox origin and opens a
missing page, so the user cannot read the file from the chat, especially the local markdown document
shown in the ticket screenshot. The user wants those assistant links previewed, strictly limited to
local files inside the agent workspace, and secured so a model-written link cannot expose files
outside the workspace or let local HTML act as Ticketbox.

## Solution

Support **Agent Chat Local File Preview**. While mapping an **Agent Chat** assistant message, the
Ticketbox extracts markdown links and autolinks to local markdown or HTML files that resolve inside
the opencode session workspace, keeps the markdown link visible, and returns preview metadata with
the message. Clicking an accepted link opens the shared full-screen preview overlay instead of
navigating: markdown renders through the existing sanitized markdown renderer, and HTML renders in
the same opaque-origin sandbox as **Ticket Artifacts**. The Ticketbox serves the file bytes through a
local-access-only endpoint keyed by session, assistant message and accepted link index, re-reads the
file fresh, and stores no copy. Remote clients keep ordinary markdown links. Existing **Agent Chat
Response Image** thumbnails and image previews keep their behaviour.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user reading an Agent Chat, I want to click a markdown link to a local markdown file in the assistant answer and read the rendered document in a preview overlay instead of getting a 404.
2. As a user reading an Agent Chat, I want to click a markdown link to a local HTML file in the assistant answer and see it in a sandboxed preview overlay.
3. As a user, I want the assistant's link text to stay visible and readable in the message, so the answer is not rewritten and I can still see what the agent referenced.
4. As a user, I want the preview overlay to show the filename, close on the close button, Escape or backdrop, return focus to the link, and sit above any open dialog, matching the existing Artifact Preview experience.
5. As a user, I want only assistant output in Agent Chat to turn local file links into previews; user messages, queued messages, comments, ticket descriptions and compaction cards stay unchanged.
6. As a user, I want relative paths, absolute paths inside the workspace and `file:` URIs to resolve against the opencode session workspace, matching existing Agent Chat Response Image link handling.
7. As a user, I want links to files outside the session workspace, paths with `..`, symlink escapes, directories, missing or unreadable files, empty files, non-markdown/HTML files and oversized files left as ordinary markdown, so the feature never exposes arbitrary files.
8. As a user, I want a markdown file with invalid UTF-8 or NUL bytes left as an ordinary link, and an HTML file that does not sniff as HTML left as an ordinary link, so broken or unsafe content is not previewed.
9. As a user, I want at most 20 accepted local file links per assistant message, with links beyond the cap left ordinary, so one response cannot grow preview metadata or server work without limit.
10. As a user, I want each previewable local file to be at most 10 MiB, matching the artifact and image size cap.
11. As a user, I want local file previews to work only through Local access; on Remote access the assistant message shows ordinary markdown links, and the file endpoint rejects non-loopback peers even when a Remote Session cookie is present.
12. As a user, I want a local preview to read the file fresh when I click, with no stored Ticketbox copy, so local edits appear and a file that disappeared fails only that preview.
13. As a user, I want local HTML previews to allow inline scripts and styles but no network access, no Ticketbox API calls, no cookies and no same-origin access, and direct navigation to the file URL to carry the same isolation, so a local HTML file cannot act as me.
14. As a user, I want markdown previews rendered through DOMPurify with raw HTML stripped/sanitized, and images inside markdown allowed like existing Agent Chat markdown.
15. As a user, I want preview metadata to survive history reload, pagination and live assistant updates, and to appear after the response or tool completes via the existing refresh.
16. As a user, I want existing Agent Chat Response Images from markdown links and tool results to stay thumbnail rows with the existing image preview, unchanged by local file previews.
17. As a user, I want existing Ticket Artifact cards, Agent Chat Prototypes list, comments, ticket descriptions and user-message rendering to stay unchanged.
18. As an agent, I want to keep linking local markdown or HTML files in my Agent Chat answer and have them previewable locally without uploading an artifact, while I can still upload a Ticket Artifact when remote/phone access is needed.
19. As a developer, I want assistant message history responses to carry local file preview metadata and relative URLs only, never file bytes.
20. As a developer, I want the preview endpoint to re-fetch the opencode message and re-run the same extraction order when serving a file, so an indexed URL always resolves to the accepted link that the message metadata named.
21. As a developer, I want path checks to reject traversal and symlink escapes after resolving the real workspace root and file path, so a model-written link cannot read outside the workspace.
22. As a developer, I want the preview endpoint to return the standard JSON error envelope for invalid input, unknown chat, missing/unaccepted file and opencode failures, while rejected links never fail message history.
23. As a developer, I want no new table, column, disk storage, cache or configuration key for this feature, and generated API registration and `doc/api.md` updated with the message field and endpoint.
24. As a developer, I want the glossary and ADR updated with the new term and security decision, and the full repository check script green with new tests and existing regressions.

## Implementation Decisions

- Add **Agent Chat Local File Preview** to `GLOSSARY.md` and ADR-0004 recording local-access-only previews, workspace constraint, no stored copy and reuse of the ADR-0003 HTML artifact sandbox. These docs are committed separately from implementation.
- Extend assistant message mapping in the spawn domain. After existing Agent Chat Response Image extraction removes accepted image links, parse each remaining assistant text part with the existing CommonMark-compliant markdown parser (goldmark) and collect markdown link and autolink nodes whose destinations are local paths or `file:` URIs. Do not treat markdown image nodes as local file links; a markdown image link that is not an accepted response image stays ordinary markdown. Keep the markdown source text unchanged.
- Reuse the existing workspace path resolution and acceptance rules: workspace is the opencode session's current location directory resolved fresh through symlinks and required to be a directory; relative paths resolve against that root; absolute paths and `file:` URIs are accepted only when inside it; reject blank destinations, NUL bytes, `..` path segments, non-empty `file:` hosts other than localhost, symlink escapes after resolution, non-regular files, missing or unreadable files, empty files, and files larger than 10 MiB.
- Classify accepted local file links by the resolved file's extension and content: `.md` or `.markdown` is markdown when the bytes are non-empty valid UTF-8 without NUL; `.html` or `.htm` is HTML when non-empty and the bytes sniff as `text/html; charset=utf-8`. Anything else, or mismatched/undetectable content, leaves the link ordinary markdown. Sanitize the display filename from the resolved basename (falling back to `file.md` or `file.html` when blank) and keep the resolved real path only for that request; never store it.
- Collect accepted links in assistant content part order and markdown source order, capped at 20 per assistant message. Links beyond the cap remain ordinary markdown. Existing image extraction keeps its own 20-image cap and priority; accepted response image links are removed from text before local file extraction runs, so one link is never both an image and a local file preview.
- Add an always-present `localFiles` array to `AgentChatMessage` (empty on user, queued, compaction and assistant messages without accepted links). Each entry is `{id, filename, contentType, size, url, href}`: `id` is stable from message id and zero-based accepted index; `contentType` is `text/markdown; charset=utf-8` or `text/html; charset=utf-8`; `url` is the relative local file endpoint URL with `sessionId`, `messageId` and `index`; `href` is the original accepted markdown destination string so the frontend can match the rendered anchor. Message history returns metadata and relative URLs only, never bytes, and carries no local file metadata for remote requests (the web handler passes the request's loopback status to message mapping); response images remain unchanged on all requests.
- Add `GET /ticket/agent-chats/file` with query parameters `sessionId`, `messageId` and `index`. It requires Local access, validates non-blank session/message and a non-negative integer index, requires a known Agent Chat, reads the opencode message by `messageId`, re-runs the same assistant content extraction for the opencode session workspace, selects the accepted local file at that index and returns its current bytes. Missing/unaccepted message or index, failed path checks, unsupported or disappeared file return `AGENT_CHAT_FILE_NOT_FOUND`. The route is in the existing local-only route guard so a non-loopback request with a valid Remote Session cookie gets `403` with `LOCAL_ONLY`, and remote access disabled keeps the existing `401` gate; the handler also does not serve non-loopback requests.
- Markdown responses carry `Content-Type: text/markdown; charset=utf-8`, `Content-Length`, inline `Content-Disposition` with the sanitized filename, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`. HTML responses carry `Content-Type: text/html; charset=utf-8`, `Content-Length`, inline `Content-Disposition` filename, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` and the exact existing HTML artifact isolation `Content-Security-Policy` (`sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'`), on every response including direct navigation.
- Frontend assistant message rendering applies `localFiles` only to assistant markdown containers. After rendering markdown through the shared marked + DOMPurify helper, resolve each anchor destination and each metadata `href` against the document base URL; matching anchors are marked as local file preview links without changing their visible text or markdown. Plain left clicks prevent default and open the shared full-screen preview overlay; modifier/middle clicks may keep ordinary link behavior.
- Extend the shared Artifact Preview overlay with a markdown mode: the filename header uses the local file's sanitized filename; markdown mode fetches the relative preview URL as text, renders it with the existing sanitized markdown helper (images allowed like Agent Chat markdown, raw HTML sanitized), and displays it scrollably; fetch errors show a concise error message inside the overlay. HTML mode reuses the existing sandboxed iframe with `sandbox="allow-scripts"`, no `allow-same-origin`, `referrerpolicy="no-referrer"` and the endpoint URL as `src`. Existing image and HTML artifact preview behavior stays unchanged. Overlay close/Escape/backdrop, inert background siblings, topmost-dialog hosting and focus return behave as existing Artifact Preview.
- Frontend message normalization and live merge preserve `localFiles` like `images`. Streaming partial assistant markdown renders ordinary links until the existing completion/tool refresh reloads message history with metadata. User messages remain plain text, and comments, ticket descriptions and compaction cards never receive local file preview handling.
- The spawn domain owns assistant link extraction, workspace resolution, path checks, content classification, file reading and the preview endpoint's selection; the web handler stays thin and only decodes the request and writes response headers/bytes. There is no lock, cache, stored copy or new configuration key: each message listing and each file request re-reads opencode and the workspace fresh, in that order.
- Update generated API registration and `doc/api.md` in the same change with the new message field and endpoint, including the local-only failure and isolation headers. The ticketbox agent skill keeps its existing artifact upload guidance; local links work without an upload but do not replace artifacts for remote viewing.

## Testing Decisions

- Tests assert observable behaviour at existing seams, with no new framework: message metadata/text, endpoint bytes/headers/error envelopes, and frontend rendering/interaction.
- Test seams, to be confirmed with the user before implementation:
  1. Spawn domain tests against the existing fake opencode HTTP server and a temporary workspace: extraction of markdown and autolink local file links for relative, absolute-inside-workspace and `file:` destinations; path rejection for traversal, symlink escape, outside-workspace, directory, missing, unreadable, empty, oversized, unsupported extension/content, invalid UTF-8 markdown and non-HTML sniff; preserving displayed markdown; ordering across assistant content parts and source order; 20-link cap; separate priority/interaction with response images; metadata shape, `href`, filename and relative URL; remote/local access flag leaving local metadata empty; unchanged user/queued messages and tool-result images.
  2. Web endpoint tests through the existing router and fake opencode server: messages listing carries `localFiles` for local requests and empty on remote; local file endpoint returns markdown and HTML bytes with exact content type, length, inline filename, nosniff, no-referrer and HTML sandbox CSP on direct navigation; validation, unknown chat, unaccepted/missing file, stale file and opencode error envelopes; older/cursor message resolution by `messageId`; Remote access enabled with Remote Session cookie returns `403 LOCAL_ONLY`, remote disabled `401`, local loopback succeeds; generated API/doc drift check.
  3. Frontend tests in the existing Node test script: `localFiles` normalization and live merge; assistant markdown anchors marked only from matching metadata and only for assistant messages; user messages, comments, ticket descriptions and compaction unchanged; click interception opens the shared overlay in markdown mode, fetches text and renders sanitized markdown, shows fetch error; HTML mode uses the sandboxed iframe without `allow-same-origin`; overlay close/Escape/backdrop/focus behavior; existing response image preview and artifact preview regressions; static markup/CSS contract checks.
- Existing Agent Chat Response Image tests, Ticket Artifact tests and the repository check script remain the regression baseline.

## Required Skills

None — `AGENTS.md` requires `miso`, which covers this repo's Go and web conventions.

## Acceptance Criteria

- [x] Assistant messages in Agent Chat with an accepted workspace markdown file link keep the visible markdown link and clicking it opens the shared preview overlay showing sanitized rendered markdown with a filename header and close/Escape/backdrop/focus behavior.
- [x] Assistant messages with an accepted workspace HTML file link keep the visible markdown link and clicking it opens the shared preview overlay with a sandboxed `allow-scripts` iframe without `allow-same-origin`, serving the exact bytes with the artifact isolation CSP on direct navigation.
- [x] Relative paths, absolute paths inside the workspace and `file:` URIs resolve against the opencode session workspace; paths outside it, `..` traversal, symlink escapes, directories, missing/unreadable/empty/oversized files and unsupported or mismatched content stay ordinary markdown.
- [x] Local file links are accepted only from assistant messages, ordered by part and source order, capped at 20 per message; existing response image links remain thumbnails with existing preview and are not duplicated as local files.
- [x] Message history responses carry an always-present `localFiles` array with `{id, filename, contentType, size, url, href}` and relative URLs only, never bytes; metadata survives history reload, pagination and live merge and appears after completion/tool refresh.
- [x] `GET /ticket/agent-chats/file` re-reads and re-extracts the opencode message, serves markdown bytes with the defined headers and HTML bytes with the artifact sandbox CSP, and returns the standard error envelope with `VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_CHAT_FILE_NOT_FOUND`, opencode errors and `LOCAL_ONLY` as applicable.
- [x] Local file previews are Local access only: remote message listings carry no local file metadata and keep ordinary links; non-loopback requests to the file endpoint get `403 LOCAL_ONLY` even with a Remote Session cookie.
- [x] No table, column, disk storage, cache or configuration key is added for local file previews, and the ticketbox stores no copy of previewed files.
- [x] Markdown previews use the existing sanitized markdown renderer with images allowed like Agent Chat markdown; HTML previews reuse the ADR-0003 sandbox; user messages, comments, ticket descriptions, compaction cards, artifacts and existing image previews stay unchanged.
- [x] Glossary term and ADR-0004 are recorded, generated API registration and `doc/api.md` are updated, and the full repository check script passes with new tests and existing regressions.

## Out of Scope

- Previewing PDFs, videos, SVG, source code, plain text or any file type other than markdown and HTML; images keep existing Agent Chat Response Image behavior.
- Accepting files outside the opencode session workspace, accepting the Home Option path as an additional root, or following links from inside a previewed file into another preview.
- Remote access previews, downloading or editing local files, file pickers or directory listing, and a raw/rendered markdown source toggle.
- Storing local files as Ticket Artifacts, copying them, uploading them, changing artifact lifecycle, or adding a new Prototypes entry for local files.
- Serving relative resources referenced by a local HTML preview, network access for local HTML previews, or disabling scripts in the artifact sandbox.
- Parsing user message text, comments, ticket descriptions, compaction summaries or tool output for local file links.
- New streamed event types, changes to opencode prompt/tools, or changes to existing artifact/image API contracts.
- Changing the existing shipped specs for Agent Chat Response Images or Ticket Artifacts; this feature adds a new record and their text stays frozen.

## Further Notes

- The original ticket asked for markdown links in LLM output to be previewed like prototypes but not uploaded artifacts, restricted to the home directory and secured. User decisions during the grill set: markdown + HTML + images (images keep existing behaviour); link stays visible and click opens the preview overlay; allowed root is opencode session workspace only; Local access only with remote keeping ordinary links; Agent Chat assistant messages only; HTML reuses ADR-0003 sandbox with scripts allowed; markdown allows images like chat markdown and has rendered-only view; limits 10 MiB per file and 20 links per message; glossary term and ADR-0004 recorded.
- Base branch recorded from the working checkout: `main`.
- Existing shipped spec `.scratch/20261226-0954-agent-chat-response-images/spec.md` is frozen; its out-of-scope line for non-image previews is superseded by this spec in a new record.

## Contracts

### Data

No Ticketbox table, column or index changes. No disk copy is stored. Agent Chat Local File Preview metadata is derived on each message history request and re-derived on each file request.

An accepted local file link is identified within an Agent Chat by `(sessionId, messageId, index)`, where `messageId` is an assistant message unique within the session and `index` is the zero-based position among accepted local file links in that message in assistant content part order then markdown source order. One message carries zero to 20 accepted local file links; one `(sessionId, messageId, index)` addresses at most one accepted link and at most one file read; the Ticketbox store holds zero rows for it. Each accepted `href` may occur one or more times in displayed markdown; all occurrences resolve to the same index.

Message history response (`GET /ticket/agent-chats/messages`) — every message gains `localFiles`, always an array, empty when none:

| Field | Type | Rule |
|---|---|---|
| `id` | string | Stable identifier derived from message id and accepted index |
| `filename` | string | Sanitized resolved file basename; fallback `file.md` or `file.html` |
| `contentType` | string | `text/markdown; charset=utf-8` or `text/html; charset=utf-8` |
| `size` | integer | File byte length at listing time, at most 10 MiB |
| `url` | string | Relative Ticketbox URL `GET /ticket/agent-chats/file?sessionId=...&messageId=...&index=...` |
| `href` | string | Original accepted markdown destination string used to match the rendered anchor |

Remote message requests return `localFiles: []` on every message and leave assistant markdown links ordinary. Response image `images[]` metadata and behavior stay unchanged on local and remote requests. Compaction, user and queued messages carry `localFiles: []`.

### Interfaces

File endpoint (`GET /ticket/agent-chats/file`):

| Parameter | Required | Rule |
|---|---|---|
| `sessionId` | yes | Non-blank; must be an Agent Chat |
| `messageId` | yes | Non-blank opencode assistant message id |
| `index` | yes | Non-negative integer accepted local file index |

The endpoint requires Local access; non-loopback requests are rejected by the local-only route guard with HTTP 403 and `LOCAL_ONLY`, and with Remote access disabled by the existing HTTP 401 gate. Success returns raw file bytes with the content type, length, inline `Content-Disposition` filename, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`; HTML additionally returns the exact ADR-0003 isolation `Content-Security-Policy` on every response. Failure envelope codes:

| Code | When |
|---|---|
| `VALIDATION_FAILED` | Missing/blank session or message id, or missing/malformed index |
| `AGENT_CHAT_NOT_FOUND` | Session is not a known Agent Chat |
| `AGENT_CHAT_FILE_NOT_FOUND` | Message or accepted index does not exist, or the file is gone or no longer accepted |
| `AGENT_SERVICE_UNAVAILABLE` | OpenCode unreachable, unavailable or authentication rejected |
| `AGENT_SESSION_NOT_FOUND` | OpenCode reports the session missing |
| `AGENT_CHAT_FAILED` | OpenCode returns another status or an undecodable response |
| `LOCAL_ONLY` | Non-loopback request reaches the local-only guard |

Accepted local link destinations:

| Form | Rule |
|---|---|
| Relative path | Resolved against the opencode session workspace |
| Absolute path | Accepted only when inside the workspace |
| `file:` URI | Local path decoded; empty or localhost host only; accepted only when inside the workspace |
| `http:`, `https:`, `data:` or other scheme | Not a local file link; markdown handling unchanged |

Accepted file kinds:

| Kind | Condition | Content-Type |
|---|---|---|
| Markdown | `.md` or `.markdown` extension; non-empty valid UTF-8; no NUL; at most 10 MiB | `text/markdown; charset=utf-8` |
| HTML | `.html` or `.htm` extension; non-empty; sniffs as `text/html; charset=utf-8`; at most 10 MiB | `text/html; charset=utf-8` |

### Config

N/A — no new configuration keys; the existing 10 MiB media size cap and Local/Remote access guards apply.

## Invariants

- The Ticketbox never stores Agent Chat Local File Preview bytes, rows or files; every listing and file request re-reads opencode and the workspace fresh.
- Only regular markdown or HTML files inside the real opencode session workspace are accepted; `..`, symlink escapes, outside paths, directories, empty/missing/unreadable/oversized files and unsupported content are never served.
- Accepted local file links stay visible in assistant markdown; the text is never removed and rejected links are never rewritten.
- Local file preview metadata and bytes are served only to Local access; remote clients see ordinary markdown links and the endpoint rejects non-loopback peers even with a Remote Session cookie.
- HTML local file previews always run in the ADR-0003 opaque-origin sandbox with no network or Ticketbox API/cookie access; direct navigation carries the same isolation headers.
- Markdown previews always render through the shared sanitized markdown renderer; raw HTML is sanitized and previewed files cannot activate as the Ticketbox origin.
- Accepted links are capped at 20 per assistant message and 10 MiB per file; new local preview metadata never changes existing response image, artifact, image preview or comment behavior.

## States and failure

Local file previews have no Ticketbox state machine and no stored state. Each message history request extracts metadata fresh; each file request re-fetches the opencode message, re-runs extraction, and serves the current file bytes or a JSON error envelope. A missing, unreadable, invalid, out-of-workspace or unsupported link is not an error: it stays ordinary markdown and message history succeeds. A file that changes or disappears between listing and click fails only that preview with `AGENT_CHAT_FILE_NOT_FOUND`; a markdown fetch failure shows an error inside the overlay, and an HTML iframe request failure shows the endpoint error response. Streaming partial assistant text remains ordinary markdown until the existing completion/tool refresh reloads message history. When the workspace is unavailable, assistant local file metadata is empty and response image/tool behavior is unchanged. Opencode failures reuse existing message-reader mappings; there is no retry, cache or state to invalidate.

## Boundaries

OpenCode owns session messages, assistant text and the session workspace location. The Ticketbox reads them; it never writes to OpenCode. The workspace filesystem is read-only to the Ticketbox: it stats, resolves and reads regular files inside the workspace root and never writes, moves or deletes them. The browser only renders links and fetches preview bytes/text from the Ticketbox origin; it never reads the workspace directly. Local HTML documents get no network access by host policy and no same-origin access by sandbox; local markdown rendering follows existing Agent Chat markdown image behavior. Remote clients are outside the file endpoint boundary and see the same ordinary markdown links. When OpenCode is down, message history fails with existing agent service errors and individual file requests fail with the same family of errors.
