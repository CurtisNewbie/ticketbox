**Status:** done

## Problem Statement

Agents often produce a single-file HTML prototype with inline CSS and JavaScript. Today Ticketbox only
receives that prototype as a local file path or a link in an Agent Chat response or a comment, so the
user cannot open it from the Ticket box, especially from a phone over Remote access. The user also
needs the prototype attached to the Agent Chat where it was uploaded, without depending on the
assistant repeating a link.

## Solution

Support **Ticket Artifacts**: immutable, self-contained HTML files uploaded by an agent, stored by the
Ticket box and rendered in a sandboxed **Artifact Preview**. Each artifact can attach to the **Agent
Chat** it was uploaded from, and can be bound explicitly to a **Ticket**'s description or to a
**Comment** in order.

- `POST /ticket/artifact` uploads one HTML file of at most 10 MiB, optionally carrying the Agent Chat
  session id to attach it to that chat. `GET /ticket/artifact?id=` serves the bytes with headers that
  sandbox both iframe previews and raw direct navigation into an opaque origin with scripts allowed
  and all network access refused.
- Ticket View and comment cards show an artifact card with filename, an inline 16:9 sandboxed iframe
  preview and a full-screen preview dialog. Desktop inline previews are interactive; on mobile a tap
  opens the full-screen interactive preview.
- Agent Chat shows a prototype icon button in its footer when the chat has artifacts; it opens a list
  dialog of the chat's artifacts newest first, and picking one opens the full-screen preview.
- Ticket and comment binding stays explicit through `artifactIds`, modeled on Ticket Images. Agent
  Chat uploads attach to the chat only.
- The isolation decision is recorded in an ADR, the glossary gains the new terms, generated API
  documentation and the ticketbox agent skill explain the workflow, and tests cover validation,
  binding, sweep, isolation headers, deletion and rendering.

## Repos

- ticketbox — base `main`

## User Stories

1. As an agent, I want to upload a self-contained HTML prototype as a Ticket Artifact, so that the user can open it from Ticketbox instead of only receiving a local path.
2. As an agent, I want to upload an artifact with my Agent Chat session id, so that the prototype appears in that chat's prototype list without repeating a link in my response.
3. As an agent, I want to bind uploaded artifacts to a ticket's description or to a comment with `artifactIds`, so that the prototype appears where the work is described.
4. As an agent, I want clear validation errors for non-HTML files, oversized files, unknown artifact ids and artifacts already attached to another owner, so that failed uploads and binds are easy to correct.
5. As a user, I want to see artifact cards with filename and inline iframe preview inside Ticket View, so that I can inspect a prototype without leaving the ticket.
6. As a user, I want to see artifact cards on comment cards, so that a prototype attached to a comment is visible beside that comment.
7. As a user, I want to open an artifact in a full-screen preview dialog from its card, so that I can see and interact with a prototype at a useful size.
8. As a user on a phone over Remote access, I want the inline preview to not trap page scrolling, and a tap on the preview to open the full-screen interactive artifact, so that the Ticket View and comments remain usable on a small screen.
9. As a user on a phone, I want the full-screen preview to fill the viewport with safe-area aware header controls, so that the prototype is as large as possible and the close control stays reachable.
10. As a user, I want multiple artifacts on a ticket or comment shown in the order chosen by the agent, so that the presentation order matches the author's intent.
11. As an Agent Chat user, I want a prototype icon button in the chat footer with a count when the chat has artifacts, so that I know prototypes are available without scrolling the conversation.
12. As an Agent Chat user, I want to click the prototype icon and see a scrollable list of the chat's artifacts with filenames and upload times, newest first, so that I can pick the prototype I want.
13. As an Agent Chat user, I want picking a list row to open the full-screen Artifact Preview over the list and closing it to return to the list, so that I can compare several prototypes without reopening the chat list each time.
14. As an Agent Chat user, I want the prototype button and list to update when an agent uploads an artifact during the chat, so that the new prototype appears without reloading the page.
15. As a user, I want an uploaded artifact to be immutable, so that a prototype preview always matches the bytes the agent uploaded.
16. As a user, I want an artifact bound to a ticket to survive ticket delete and restore, so that restoring a ticket still shows its prototype.
17. As a user, I want deleting a comment to remove its artifacts, and deleting a ticket to keep its artifacts, so that cleanup follows Ticket Image behaviour.
18. As a user, I want unreferenced artifact uploads older than the existing retention window swept with their files, so that abandoned uploads do not accumulate on disk.
19. As a user, I want removing an Agent Chat to delete artifacts attached only to that chat and keep artifacts that are bound to a ticket or comment, so that ticket data is not lost.
20. As a user, I want previews and downloads to work through Remote access using the existing Remote Session gate, so that prototypes are viewable on a phone.
21. As a user, I want an artifact's scripts and styles to run in an opaque origin that cannot call Ticketbox APIs or use my loopback access or Remote Session cookie, and cannot load external network resources, so that an untrusted prototype cannot act as me or exfiltrate data.
22. As a user, I want direct navigation to the artifact URL to be sandboxed the same way as the iframe, so that opening the URL directly cannot bypass isolation.
23. As a developer, I want ticket and comment update payloads that omit `artifactIds` to keep existing artifacts, so that the existing UI editors that do not manage artifacts do not detach them.
24. As a developer, I want artifact metadata returned with every ticket entry, comment and Agent Chat message listing, never bytes, so that list payloads stay small.
25. As a developer, I want artifact file writes and deletes coordinated with metadata transactions under the existing media lifecycle lock, so that binding, sweep and cleanup cannot disagree with the filesystem.
26. As a developer, I want generated API registration and `doc/api.md` updated with the new endpoints and response fields, and the ticketbox skill updated with upload, chat attachment and binding instructions, so that agents and people can use the feature.
27. As a developer, I want the isolation decision recorded in an ADR and the domain terms defined in the glossary, so that future changes preserve the security boundary.

## Implementation Decisions

- Add glossary terms **Ticket Artifact** and **Artifact Preview**, and an ADR titled "HTML artifacts render in a sandboxed opaque origin with no network access". The glossary and ADR are written during the grill and committed separately from implementation.
- Artifact upload accepts one multipart `file` part, sniffs the content with `http.DetectContentType`, and accepts only `text/html; charset=utf-8`. Other content types, empty data and data over 10 MiB fail validation. The filename is sanitized like a Ticket Image filename (control characters and path separators removed, trimmed, at most 255 runes, fallback `artifact.html` if blank).
- An optional multipart `sessionId` field names the Agent Chat session to attach the artifact to. If the trimmed value is non-blank and resolves to (or can observe/create) an Agent Chat, the artifact stores that session id and the upload notifies that Agent Chat to refresh. If the session is unknown or has no Agent Chat, the upload still succeeds with no chat attachment and the artifact remains unbound. Upload never binds an artifact to a ticket or comment.
- Artifacts are immutable after upload: bytes, filename, content type and size never change. Only ticket/comment ownership, position and Agent Chat attachment can change. At most 20 artifacts may be bound to one ticket's description and at most 20 to one comment, matching Ticket Images. Agent Chat attachment has no cap.
- Artifact bytes are stored on disk under the ticketbox data directory in an `artifacts` directory, one file per artifact named from its record id. Metadata lives in a new SQLite table applied by `AutoMigrate`. No new configuration key is added; the directory is derived beside the SQLite database and created during startup.
- Binding uses `artifactIds` on ticket create/update and comment create/update, with the same shapes and semantics as `imageIds`:
  - Ticket create and comment create accept an ordered optional list; positions follow list order.
  - Ticket update and comment update treat omitted or null `artifactIds` as keep existing, and a list as replace (including `[]` to clear).
  - Validation rejects more than 20 ids, blank ids, duplicate ids, unknown ids (`TICKET_ARTIFACT_NOT_FOUND`) and ids already owned by a different ticket or comment (validation error "Ticket Artifact <id> is already attached").
  - Ticket ownership and comment ownership are mutually exclusive and exclusive to one owner. An artifact that is chat-attached may still be bound to a ticket or comment; a ticket-bound or comment-bound artifact cannot be claimed by another owner.
  - Ticket update detaches removed artifacts by deleting their rows and files, matching how removed Ticket Images are deleted. Comment update detaches removed artifacts by clearing the comment owner and position and leaving the row and file unbound for the sweep, matching how removed comment Ticket Images are detached. Comment deletion deletes its artifact rows and files. Ticket deletion and restore keep artifact rows and files.
- An artifact row may hold one or more of: ticket owner, comment owner, Agent Chat session id. Removing an Agent Chat deletes the rows and files of artifacts whose only attachment is that chat; for artifacts still bound to a ticket or comment it clears the chat session id and keeps the row and file.
- Extend the existing hourly and startup abandoned-media sweep to delete unbound artifacts whose `created_at` is older than the existing unsaved-edit retention cutoff (7 days). Unbound means no ticket owner, no comment owner and no Agent Chat session id. Ticket/comment artifacts are not swept. Each swept row's file is removed.
- `GET /ticket/artifact?id=` serves the exact uploaded bytes as `text/html; charset=utf-8` with `Content-Length`, an inline `Content-Disposition` carrying the sanitized filename, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, and the isolation `Content-Security-Policy`:
  `sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'`.
  Every artifact response, including direct navigation, carries this policy; no route serves artifact bytes without it. The existing Remote access gate covers the route, so remote clients use the same Remote Session cookie; the opaque origin created by the sandbox cannot read that cookie or call same-origin APIs.
- All preview iframes use `sandbox="allow-scripts"` with no `allow-same-origin`, `src` pointing at the artifact download URL, and no credentials/network escape. Artifact cards and the full-screen preview share one frontend card and overlay implementation.
- Ticket View gains an artifact card list after the description and images, ordered by artifact position. Each card has a filename header with an expand icon button and a 16:9 inline iframe preview. Comment cards gain artifact cards under the comment content and images in the same order. Multiple artifacts stack vertically. The artifact preview overlay opens from any card or list row, sits above the topmost dialog with background siblings inert, and closes on its close button, Escape or backdrop; desktop uses a near-full centered card (about 96vw by 92vh) with a filename header and close button, while mobile uses an edge-to-edge fixed overlay (100vw by 100dvh) with safe-area-aware header padding and a 44px close target, and the iframe fills the remaining body.
- Under the existing mobile breakpoint (48rem), inline artifact iframes do not receive pointer events; tapping the preview area or the expand button opens the full-screen preview. On desktop the inline iframe is interactive and the expand button opens the full-screen preview. This keeps page scrolling in the Ticket View and comment panels from being trapped by an iframe on a phone over Remote access.
- The existing UI editors do not gain artifact upload controls. Ticket edit and comment edit payloads omit `artifactIds`, so existing artifacts are preserved by the keep-on-omitted rule. Artifact metadata is added as an `artifacts` array to ticket entries and comments, and the comments response adds `maxArtifacts`. Each metadata entry is `{id, filename, contentType, size, url}` with relative `url` `/ticket/artifact?id=<id>` (Agent Chat messages listing entries also carry optional `createdAt` in milliseconds); tickets, comments and message listings return an empty array, never null.
- Agent Chat artifact listing is chat-level, not message-level. The messages response gains a top-level `artifacts` array containing the chat's artifacts newest first (created time descending, record id descending as tie-break). Assistant response text is not parsed for artifact references and no cards are added inline to messages; any URL the agent writes remains ordinary text. `loadAgentChat` replaces the chat's artifact state from each messages response, and the existing SSE refresh after upload updates the button and list.
- Agent Chat footer gains a prototype icon button next to Diff, hidden when the chat has no artifacts, displaying a count badge and an accessible label/title `Prototypes (<N>)`. Clicking opens a centered scrollable list dialog (width at most 34rem, 92vw on mobile) with the heading `Prototypes`, rows styled like the existing picker rows: filename truncated with tooltip on the left and uploaded time on the right, 44px minimum touch target on mobile, newest first. Picking a row opens the shared Artifact Preview overlay above the list dialog; closing the preview returns to the list; closing the list returns to the chat.
- The domain layer owns orchestration for artifact lifecycle operations. Upload writes the file first under the new record id, then inserts the metadata row; if the insert fails the file is removed. Binding, update detachment and deletion run inside the caller's existing SQLite transaction under the existing Ticket Image lifecycle lock, collecting row/file paths to delete; after the transaction commits, files to delete are removed best-effort (a failed unlink is logged, not rolled back). Comment deletion follows the same order. Sweep holds the same lock and transaction, deletes rows, then removes their files after commit. Removal of an Agent Chat follows the same pattern. Download reads metadata and then the file with no cache and no lock. There is no in-memory cache of artifact metadata or bytes.
- `doc/api.md` and generated API registration are updated in the same change as the new handlers and response fields. The ticketbox skill documents uploading an HTML artifact, attaching it to an Agent Chat with `sessionId=$OPENCODE_SESSION_ID`, binding with `artifactIds`, the limits, download URL and failure codes.

## Testing Decisions

- Tests assert observable behaviour at the existing seams; no new test framework is introduced.
- Test seams, already confirmed with the user through the plan:
  1. Ticket domain tests against a real temporary SQLite database and a temporary artifact directory: upload validation and exact-byte download, filename sanitization, ownership and ordering, max count, update keep/replace/clear semantics, detach/delete/restore retention, unbound sweep deleting rows and files, chat-only retention, and Agent Chat removal cleanup.
  2. Web endpoint tests through the existing miso gin test router with multipart requests: upload and download responses, content type and isolation headers on success and direct navigation, error envelopes, ticket/comment `artifactIds` contracts including `maxArtifacts`, Agent Chat messages `artifacts`, and Remote gate behaviour with and without a Remote Session cookie.
  3. Existing edit-draft/server sweep tests: the successful sweep removes expired unbound artifact rows and files, keeps recent or attached artifacts, and the server wiring runs the sweep at startup and hourly.
  4. Existing Agent Chat spawn/web tests with the fake opencode server: upload with a valid session id attaches and triggers refresh, an unknown session leaves the artifact unbound, message listings return artifacts newest first, and removing a chat cleans up as specified.
  5. Existing frontend Node test script and check script: artifact state normalization, footer button visibility and count, list ordering and row rendering, shared artifact card and preview overlay behaviour, mobile pointer-inert preview rule, and preserved existing image/comment/ticket behaviour. The repository check script also covers generated API drift, embedded script syntax, input attributes, status tones and the existing frontend tests.
- Tests use an isolated temporary home/artifact directory so they never read or write the user's real `~/.ticketbox/artifacts`.
- Template strings for new user-facing labels follow the repo's Title Case rule; new inputs, if any, follow the embedded input-attribute checks; no hardcoded duplicates of server limits beyond existing patterns.

## Required Skills

None — `AGENTS.md` requires `miso`, which covers the repo's Go and web conventions.

## Acceptance Criteria

- [x] `POST /ticket/artifact` accepts one HTML file up to 10 MiB, rejects non-HTML, empty and oversized data, sanitizes the filename, and returns immutable `{id, filename, contentType, size, url}` metadata.
- [x] `GET /ticket/artifact?id=` returns the exact uploaded bytes with HTML content type, length, inline filename, nosniff, no-referrer and the sandbox CSP; missing ids fail with the standard error envelope and `TICKET_ARTIFACT_NOT_FOUND`.
- [x] Ticket create/update bind `artifactIds` in order up to 20 per ticket with ownership, duplicate, blank and unknown-id validation and nil-keep/clear/replace semantics; ticket entries carry `artifacts` in order and empty arrays when none.
- [x] Ticket delete and restore preserve ticket artifacts; ticket update removal deletes artifact rows and files; comment delete deletes comment artifact rows and files.
- [x] Comment create/update bind `artifactIds` in order up to 20 per comment with the same validation and keep/clear/replace semantics; comments carry `artifacts`, the comments response carries `maxArtifacts`, and a comment may have empty content when it carries artifacts.
- [x] The hourly and startup sweep removes unbound artifacts older than the retention cutoff together with their files, keeping recent, ticket-bound, comment-bound and chat-attached artifacts.
- [x] Artifact upload with a resolvable `sessionId` attaches the artifact to that Agent Chat and notifies a refresh; an unknown session leaves the artifact unbound and the upload still succeeds.
- [x] `GET /ticket/agent-chats/messages` returns the chat's artifacts newest first; removing an Agent Chat deletes its chat-only artifacts and clears the session id on artifacts bound to a ticket or comment.
- [x] Ticket View shows artifact cards after description and images, comment cards show artifact cards under comment content and images, each with filename, expand control and inline 16:9 `sandbox="allow-scripts"` iframe in artifact order; inline previews are interactive on desktop and pointer-inert on mobile so tapping opens the full-screen preview.
- [x] The shared Artifact Preview overlay is near-full on desktop and edge-to-edge with safe-area padding on mobile, sits above the caller dialog with background inert, closes on close button/Escape/backdrop, and returns to the caller (list when opened from the Agent Chat list).
- [x] Agent Chat shows a footer prototype icon button with count only when artifacts exist; clicking opens a centered scrollable list dialog of newest-first rows with filename and uploaded time, and picking a row opens the shared Artifact Preview overlay over the list.
- [x] The artifact route works through Remote access under the existing Remote Session gate; artifact HTML and previews run without access to Ticketbox cookies, same-origin APIs or external network resources, and direct navigation carries the same isolation headers.
- [x] The ticketbox skill and generated API documentation describe uploading artifacts, chat attachment with `sessionId=$OPENCODE_SESSION_ID`, explicit ticket/comment binding, limits, download URL and failure codes; the glossary and ADR document the terms and isolation decision.
- [x] The full repository check script passes with the new tests, generated API drift check, embedded frontend checks and existing test suite.

## Out of Scope

- Uploading artifacts from the Ticketbox UI; upload is agent/API only.
- Parsing assistant response text for artifact references or rendering inline artifact cards inside assistant messages.
- Auto-binding a chat upload to the chat's linked ticket.
- Allowing artifacts to load external network resources, CDN scripts, remote fonts or images.
- Serving artifacts from a separate origin or listener, or adding credentials to the artifact origin.
- Editing, replacing or deleting an artifact through the UI; artifact bytes and metadata are immutable; ownership changes happen through API calls.
- Previewing non-HTML artifacts such as PDFs, images or videos.
- Artifact version history, thumbnails or pagination of chat artifact lists.
- Changing existing Ticket Image, comment, Agent Chat message ordering or image preview behaviour.

## Further Notes

- The original ticket text described Agent Chat inline cards driven by assistant response references. User decisions during the grill replaced that with chat attachment at upload via `sessionId` and a chat footer icon button opening a list dialog; no assistant-text parsing or auto-binding to a ticket is done. The ticket box comment records this decision.
- Base branch recorded from the working checkout: `main`.
- Existing shipped specs for Ticket Images and image preview stay frozen; this feature adds a new record and does not change image behaviour.

## Contracts

### Data

Add one SQLite table `ticket_artifact` applied by `AutoMigrate`. Artifact bytes live on disk, not in the table.

| Column | Type | Null | Default | Rule |
|---|---|---|---|---|
| `record_id` | string(27) | no | — | Primary key; unique; generated record id; artifact file name derives from it |
| `ticket_record_id` | string(27) | yes | NULL | Owning ticket description; at most one ticket owner per artifact; indexed with position |
| `comment_record_id` | string(27) | yes | NULL | Owning comment; mutually exclusive with ticket owner; indexed with position |
| `agent_chat_session_id` | string | yes | NULL | Agent Chat session id attached at upload; independent of ticket/comment ownership; indexed with created time |
| `position` | integer | no | 0 | Zero-based order within the ticket or comment owner; 0 when unowned or chat-only |
| `filename` | string(255) | no | — | Sanitized upload filename or `artifact.html` fallback |
| `content_type` | string(64) | no | — | Always `text/html; charset=utf-8` |
| `size` | integer | no | — | Uploaded byte length |
| `created_at` | timestamp | no | — | Millisecond creation time; chat listing order newest first; sweep age |
| `updated_at` | timestamp | no | — | Last ownership/position/chat-association change |

Indexes: `(ticket_record_id, position)`, `(comment_record_id, position)`, and `(agent_chat_session_id, created_at)`. `updated_at` is maintained by the ORM.

Cardinality the data guarantees: each `record_id` addresses one artifact row and one file; `ticket_record_id` is null or points to one ticket, and many artifacts (0–20 bound) may point to that ticket; `comment_record_id` is null or points to one comment, and many artifacts (0–20 bound) may point to that comment; `agent_chat_session_id` is null or points to one Agent Chat session, and any number of artifacts may attach to that session. Ticket ownership and comment ownership are mutually exclusive, enforced in the domain layer under the existing media lifecycle lock; positions are assigned contiguously per owner in list order and uniqueness per owner is enforced by that same transactional assignment. No database unique constraint enforces owner/position or max counts; the transaction and lock do.

Artifact metadata JSON (`TicketArtifact`), returned in upload responses and in `artifacts` arrays:

| Field | Type | Rule |
|---|---|---|
| `id` | string | Artifact record id |
| `filename` | string | Sanitized upload filename |
| `contentType` | string | `text/html; charset=utf-8` |
| `size` | integer | Byte length |
| `url` | string | Relative ticket box URL `/ticket/artifact?id=<id>` |
| `createdAt` | integer | Optional upload time in milliseconds; present on Agent Chat messages `artifacts` entries only, omitted from upload responses and ticket/comment `artifacts` entries |

Response shapes: ticket entries gain `artifacts: TicketArtifact[]` (always an array, empty when none, ordered by position, no `createdAt`); comments gain `artifacts: TicketArtifact[]` (always an array, empty when none, ordered by position, no `createdAt`); the comments response gains `maxArtifacts` equal to 20 alongside existing `maxImages`; Agent Chat messages response gains top-level `artifacts: TicketArtifact[]` (always an array, empty when none, newest first by `created_at` descending then `record_id` descending, each entry carrying `createdAt` for the list's uploaded time).

### Interfaces

`POST /ticket/artifact` — multipart/form-data upload:

| Field | Required | Rule |
|---|---|---|
| `file` | yes | Exactly one file part; HTML content (`text/html; charset=utf-8` sniffed), at most 10 MiB (10 * 1024 * 1024 bytes); empty content rejected |
| `sessionId` | no | Trimmed Agent Chat session id; blank or unresolvable leaves the artifact unbound; resolvable attaches to that Agent Chat and triggers chat refresh |

Other multipart fields are ignored; more than one file part fails validation; a missing file part fails validation. Success response `data` is `TicketArtifact`. Failure codes: `VALIDATION_FAILED` for multipart errors, oversize data, non-HTML content and empty data; database/filesystem errors use the standard error envelope. A failed upload creates no metadata row and leaves no file.

`GET /ticket/artifact` — query `id` required non-blank; unknown id returns `TICKET_ARTIFACT_NOT_FOUND`; metadata row whose file cannot be read returns an internal error. Success returns raw HTML bytes with the isolation headers described in Implementation Decisions; failures use the standard JSON error envelope. No caching headers are required beyond the isolation headers.

Ticket create and update payloads gain optional `artifactIds: []string`; comment create and update payloads gain optional `artifactIds: []string`; both follow the existing `imageIds` null/omitted/list rules and validation. The status remark, ticket list filters and other existing request fields are unchanged. `GET /ticket/agent-chats/messages` gains `artifacts` in its response; no new Agent Chat artifact endpoint is added, and chat artifact listing is read from SQLite on each message listing.

Failure codes: `VALIDATION_FAILED` for multipart, content type, size, count, blank/duplicate ids, already-attached artifacts and empty comment content without images/artifacts; `TICKET_ARTIFACT_NOT_FOUND` for unknown artifact ids on download and binding; existing `TICKET_NOT_FOUND`, `COMMENT_NOT_FOUND`, `TICKET_READ_ONLY` and `AGENT_CHAT_NOT_FOUND` keep their current triggers; a missing stored file is an internal error.

### Config

No new config keys. The artifact directory is `<user home>/.ticketbox/artifacts`, derived beside the SQLite database directory and created at startup. Fixed values, not configurable: maximum artifact size 10 MiB, maximum artifacts bound per ticket or comment 20, allowed content type `text/html; charset=utf-8`, unbound sweep cutoff uses the existing unsaved-edit retention (7 days), and the isolation `Content-Security-Policy` header value.

## Invariants

- Artifact bytes and metadata (`filename`, `contentType`, `size`) never change after upload; download always returns the exact uploaded bytes.
- Every artifact download response carries the sandbox isolation CSP and `X-Content-Type-Options: nosniff`; no route serves artifact bytes without them, including direct navigation.
- Every preview iframe carries `sandbox="allow-scripts"` and no `allow-same-origin`, with `src` on the ticket box artifact URL; artifact-origin code has no Ticketbox credentials, no same-origin API access, no external network access and no form or top-navigation capability.
- An artifact has at most one ticket owner or one comment owner, never both; ownership changes happen under the existing media lifecycle lock inside a transaction; positions are contiguous from zero in the requested list order; at most 20 artifacts are bound per ticket or comment.
- Omitted or null `artifactIds` on update never changes existing artifacts; only an explicit list (including `[]`) replaces them.
- Ticket delete/restore leaves ticket artifact rows and files intact; comment delete removes comment artifacts; comment update detachment leaves rows and files unbound; unbound sweep never deletes an artifact with any ticket owner, comment owner or Agent Chat session id; chat removal never deletes an artifact bound to a ticket or comment.
- Chat artifact listings contain exactly artifacts attached to that session and are ordered newest first; they never contain bytes.
- Ticketbox UI never sends artifact uploads or an `artifactIds` field it does not manage; existing ticket/comment edits preserve artifacts.

## States and failure

An artifact begins unbound after upload unless the upload carried a resolvable `sessionId`, in which case it begins chat-attached. Binding to a ticket or comment is allowed from unbound or chat-attached, and rebinding within the same owner updates position. Detaching through ticket update deletes the artifact; detaching through comment update returns it to unbound (or chat-attached if a session remains); deleting a comment deletes its artifacts; deleting a ticket keeps its artifacts; removing an Agent Chat deletes chat-only artifacts and clears the session id on ticket/comment-bound artifacts. The hourly and startup sweep deletes artifacts with no owner and no session whose creation time is before the retention cutoff.

Failure behaviour matches the existing Ticket Image mechanisms: binding validation errors are atomic and change nothing (the request transaction rolls back); upload failures create no row and remove any written file; deleted files after a committed metadata transaction are best-effort and logged; download of an unknown id returns `TICKET_ARTIFACT_NOT_FOUND`, and an unreadable stored file returns an internal error; an Agent Chat refresh notification is best-effort and a missed refresh is repaired by the next message listing or refresh. Retrying an upload creates a new artifact; retrying an identical binding is idempotent for the same owner/list. The sweep runs from the existing hourly job and startup bootstrap; a failed sweep is logged and retried on the next run.

## Boundaries

- **Filesystem (`~/.ticketbox/artifacts`)**: the ticket domain owns every write and delete; the download handler reads through the domain. Upload order is write file under the new record id, then insert the metadata row; insert failure removes the file. Deletion order is commit metadata changes, then unlink collected files best-effort. Download reads metadata then file fresh with no cache and no lock. Files are never written by any other component.
- **SQLite**: the same database as tickets, comments and Agent Chats; artifact metadata is owned and written by the ticket domain; ticket, comment and Agent Chat queries read artifact metadata to build their `artifacts` arrays and `maxArtifacts`, and delete/removal paths delete or clear artifact rows inside their existing transactions under the media lifecycle lock. The schema is applied by AutoMigrate like all other tables.
- **Agent Chat / OpenCode**: Ticketbox never writes to OpenCode. The agent supplies its session id from the opencode environment (`OPENCODE_SESSION_ID`) on upload; Ticketbox resolves or observes the Agent Chat row from existing ticket attachments/home chats. If no Agent Chat resolves, the artifact is stored unbound without error and no chat sees it. Chat artifact listing reads SQLite only; message content is unchanged.
- **Browser sandbox**: the browser enforces iframe `sandbox` and the response CSP; Ticketbox code trusts nothing inside the artifact document. Direct navigation carries the same CSP sandbox; no separate origin or listener exists.
- **Remote access**: the existing remote gate authenticates every artifact request; a remote preview iframe uses the same-origin Remote Session cookie to fetch the artifact document, but the sandboxed opaque origin cannot read that cookie or call any Ticketbox API. No new CORS, proxy or credential path is added.
