**Status:** done

## Problem Statement

The user can send text to an opencode agent from an Agent Chat, but cannot send screenshots or
images the way they can in a ticket description or a comment. When an agent asks for a screenshot
or a visual detail, the user must leave ticketbox and open the opencode terminal to attach it.

## Solution

The Agent Chat composer accepts images by paste, file picker, or drag and drop, using the same
upload limits and staged-thumbnail flow as Ticket Images. The user can send text with images or
images alone. Ticketbox sends the images to the opencode agent with the message and does not store
or display them in chat history; a message consisting only of images shows an `Images sent`
placeholder in history so the conversation still reads in order.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want to paste an image into an Agent Chat message, so that I can send a
   screenshot without leaving ticketbox.
2. As a ticketbox user, I want to pick one or more images with an Add Images button, so that I can
   attach images from disk.
3. As a ticketbox user, I want to drag and drop images onto the Agent Chat composer, so that adding
   an image feels the same as in ticket descriptions and comments.
4. As a ticketbox user, I want to see staged image thumbnails, preview them, and remove one before
   sending, so that I can check what will be sent.
5. As a ticketbox user, I want to send text only, text with images, or images only, so that a
   screenshot does not need filler text.
6. As a ticketbox user, I want images to use the same accepted types, 10 MiB per-file cap, and
   20-image-per-message cap as Ticket Images, so that the limits stay consistent.
7. As a ticketbox user, I want an upload or validation failure to show its error and add nothing,
   so that I know what to fix.
8. As a ticketbox user, I want sending to wait for staged uploads to finish, so that a message
   never sends without an image the user selected.
9. As a ticketbox user, I want a failed send to keep my text and clear the staged images, so that I
   can retry the text without resending images.
10. As a ticketbox user, I want a successful send, closing the chat, or switching chats to clear
    staged images, so that old images never leak into another message or Agent Chat.
11. As a ticketbox user, I want a message with images and text to show only the text in history, so
    that images stay out of the ticketbox chat transcript.
12. As a ticketbox user, I want an image-only message to show `Images sent` in history, so that the
    conversation shows where the agent's reply belongs.
13. As a ticketbox user, I want a message whose text starts with `/` to be sent as a normal prompt
    when it carries images, so that images are not silently ignored by a command.
14. As a ticketbox user, I want text-only slash commands such as `/compact` to keep their existing
    Command behavior, so that adding images changes nothing for text messages.
15. As a ticketbox user, I want abandoned staged uploads cleaned up by the existing unbound-image
    sweep, so that unused uploads do not accumulate.
16. As a ticketbox user, I want the Agent Chat composer disabled while the chat is unavailable or
    sending, including its image controls, so that no image action starts when the chat cannot send.
17. As an agent using the ticketbox API, I want `POST /ticket/agent-chats/messages` to accept
    ordered `imageIds`, so that images can be sent through the API as well as the UI.
18. As an agent using the ticketbox API, I want the message history response to expose the image
    cap and show the `Images sent` placeholder for image-only user messages, so that clients render
    the conversation consistently.

## Implementation Decisions

- Agent Chat images are **Agent Chat Images**: they are sent to the opencode agent with one Agent
  Chat message and are never stored or displayed by ticketbox after the send attempt. No image
  placeholders are added to the message text and no `files`/image data is returned in message
  history.
- The Agent Chat composer reuses the existing upload-first image flow: selected, pasted, or dropped
  images upload immediately as unbound Ticket Images through the existing upload endpoint, appear as
  removable staged thumbnails with the existing image preview, and are represented by their ids in
  the send request. Upload errors use the Agent Chat error area and add nothing.
- The composer gains an `Add Images` button and a hidden multiple-image file input, plus paste and
  drag-and-drop handling on the Agent Chat textarea. Staged thumbnails render with the composer.
  Image insertion reuses the existing composer image flow, including focus restoration after an
  upload completes, and never inserts text into the message.
- Accepted types, per-file size, and per-message count match Ticket Images: PNG, JPEG, GIF, and
  WebP up to 10 MiB each, at most 20 images per message. The server enforces these limits, and the
  Agent Chat message history response carries `maxImages` so the UI applies the server-owned cap
  instead of a hardcoded copy. The UI shows `At most <maxImages> images are allowed` when the cap
  is exceeded and falls back to server rejection when the cap is absent.
- Agent Chat messages accept text only, text plus images, or images only. The server rejects a
  message only when both the trimmed text and image list are empty with `VALIDATION_FAILED`.
  Whitespace around text is trimmed as today.
- A send carrying one or more images is always sent to opencode as a normal prompt, even when the
  trimmed text starts with `/`; `/compact` and other Commands keep their existing behavior only for
  text-only messages. Command autocomplete keeps its existing input behavior.
- When images are present, the message is sent to opencode's session prompt API with
  `delivery: "steer"`, `resume: true`, the message text (possibly empty), and a `files` array in
  image order. Each file entry carries `uri` as a `data:<contentType>;base64,<base64>` URL built
  from the uploaded Ticket Image bytes and `name` as the stored filename. Text-only prompt payloads
  stay exactly as today with no `files` field.
- The send request returns the existing `{sessionId, messageId}` response. The HTTP layer only
  decodes the request and returns the domain result. The Agent Chat domain owns send orchestration:
  it validates and loads the message images through the ticket domain under the Ticket Image
  lifecycle lock, releases that lock, makes the opencode prompt request, and after success calls
  the ticket domain to delete the rows when still unbound under the lifecycle lock and one
  transaction. No lock or transaction is held across the opencode request.
- The Agent Chat composer blocks sending while staged image uploads are pending and shows
  `Wait for image uploads to finish.` in the Agent Chat error area. While the composer is disabled
  (history unavailable, chat unavailable, or sending), the Add Images control, file input, and
  staged-image removal are disabled.
- On send failure, the UI keeps the message text and clears all staged images. On send success,
  closing the chat, or switching to another Agent Chat, the UI clears the staged images; clearing
  cancels pending uploads so late responses add nothing. Removing a staged image removes it locally
  only.
- History mapping trims nothing from existing message text. A user message with empty text and one
  or more opencode `files` maps to the placeholder text `Images sent`; a user message with text and
  files maps to its text only; the `files` payload is not exposed in the ticketbox message response.
  Assistant and Compaction messages keep their existing mapping.
- `GET /ticket/agent-chats/messages` adds `maxImages` to its response; all existing fields and
  message ordering stay unchanged. No new tables, columns, or configuration keys are added.
- The generated API documentation and ticketbox domain glossary describe Agent Chat Images, the
  message request `imageIds`, the `maxImages` response field, and the `Images sent` placeholder.

## Testing Decisions

- Good tests assert observable behavior at a public seam: HTTP request/response envelopes and
  failure codes, the payloads reached at the opencode HTTP boundary, database-visible unbound image
  cleanup, message history mapping, and pure frontend view/send state. Tests avoid private helpers,
  SQL query text and implementation-coupled mocks.
- OpenCode boundary and Agent Chat domain seam: the existing Agent Chat send tests with a fake
  opencode HTTP server and temporary SQLite cover text-only payload unchanged, image payload shape
  and order, image-only sends, slash text sent as a normal prompt when images are present, text-only
  `/compact` and other commands unchanged, validation failures, forwarded opencode failures, and
  cleanup of staged unbound images after success.
- Ticket Image domain seam: existing image domain tests cover loading and deleting unbound Ticket
  Images for a send, rejecting unknown ids and images attached to a ticket description or comment,
  count/blank/duplicate validation, and leaving attached images untouched.
- Message history seam: existing message mapping tests cover opencode user messages with text,
  text plus files, and empty text plus files, the `Images sent` placeholder, hiding files from the
  response, and `maxImages` in the list response. HTTP handler tests cover the same through the
  router, including the updated send request and failure codes.
- Frontend logic seam: the existing Node frontend test suite covers pure Agent Chat send state
  (text-only, text plus images, images only, pending uploads, max image cap, failure clears images
  while keeping text, success clears both) and embedded-page wiring tests cover the Add Images
  button, file input, paste/drop handlers, staged thumbnails and removal, payload `imageIds`, and
  clearing on close or chat switch. Prior art is the existing image flow, comment composer and
  Agent Chat command-autocomplete harnesses.
- Browser verification is not the default; if the user asks for one, open the isolated app with a
  seeded Agent Chat and confirm picker, paste, drop, preview, removal and send behavior before
  claiming it.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repository.

## Acceptance Criteria

- [x] The Agent Chat composer adds images by paste, file picker (`Add Images`), and drag and drop,
      with removable staged thumbnails and the existing image preview.
- [x] Agent Chat images use the existing upload endpoint and Ticket Image limits: PNG, JPEG, GIF,
      WebP, 10 MiB each, max 20 per message; the UI enforces the server-provided `maxImages` cap
      and falls back to server errors.
- [x] A message can be sent text-only, text plus images, or image-only; whitespace text is trimmed
      and an empty text without images is rejected with `VALIDATION_FAILED`.
- [x] `POST /ticket/agent-chats/messages` accepts ordered `imageIds`; unknown image ids return
      `TICKET_IMAGE_NOT_FOUND`; attached, blank, duplicate, or over-cap images return
      `VALIDATION_FAILED` without sending to opencode.
- [x] A message carrying images is sent to opencode as a normal prompt with
      `delivery: "steer"`, `resume: true`, and ordered `files` entries containing a data URL and
      filename; text-only prompts keep the existing payload; slash text with images is not treated
      as a Command.
- [x] Staged unbound Ticket Image rows are deleted after a successful prompt; a failed prompt
      leaves them for the existing unbound-image sweep; attached images are never deleted.
- [x] The message history response includes `maxImages` and maps an empty-text user message with
      files to `Images sent`, while text-plus-files shows only text and files are never returned.
- [x] Sending is blocked while image uploads are pending and shows `Wait for image uploads to
      finish.`; a failed send keeps text and clears staged images; success, closing the chat, or
      switching chats clears staged images and cancels pending uploads.
- [x] Agent Chat image controls are disabled when the composer is disabled.
- [x] Generated API documentation and the domain glossary describe the new behavior; existing
      Agent Chat text, command, form, unread, and status behavior is unchanged and tests pass.

## Out of Scope

- Displaying image thumbnails or full images in Agent Chat history, or downloading Agent Chat
  Images from ticketbox after they are sent.
- Retaining, binding, or persisting Agent Chat Images as Ticket Images attached to tickets or
  comments.
- Non-image uploads (including PDFs and other documents), image editing or client-side resizing,
  and more than 20 images per message.
- Changing opencode's attachment handling, model input support, or service discovery.
- Adding a Send button, changing Agent Chat layout outside the composer, or changing Agent Chat
  unread, status, forms, commands, or Remote access behavior.

## Further Notes

- No schema change and no new configuration keys. Agent Chat Image rows exist only as unbound
  Ticket Image uploads until the send succeeds or the existing unbound-image sweep removes them.
- Opencode's session prompt API accepts each attachment URI up to 20 MB; a 10 MiB Ticket Image
  encodes to about 14 MB as a data URL, within that limit. Opencode may normalize images
  internally; ticketbox does not own or depend on the stored result.
- The exact placeholder copy is `Images sent`. The exact pending-upload error copy is
  `Wait for image uploads to finish.`.

## Contracts

### Data

No new tables or columns. Agent Chat Images reuse `ticket_image` unbound rows while staged:

| Field | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `record_id` | string | no | generated unique id | one row per image id; globally unique |
| `ticket_record_id` | string | yes | NULL | must stay NULL for an Agent Chat Image |
| `comment_record_id` | string | yes | NULL | must stay NULL for an Agent Chat Image |
| `filename` | string | no | sanitized upload name | sent as opencode file `name` |
| `content_type` | string | no | detected image type | must be PNG, JPEG, GIF, or WebP |
| `size` | int64 | no | uploaded byte count | at most 10 MiB |
| `data` | blob | no | uploaded bytes | encoded as base64 data URL for opencode |

Cardinality: an Agent Chat message has zero to 20 image ids in order; one `ticket_image` row has at
most one owner, and an Agent Chat Image row has no ticket or comment owner. Unbound rows are
deleted after a successful prompt when still unbound; otherwise the existing unbound-image sweep
removes abandoned uploads.

### Interfaces

**POST `/ticket/agent-chats/messages`**

| Field | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `sessionId` | string | no | — | trimmed; must name an observed Agent Chat |
| `text` | string | no | `""` | trimmed; may be empty only when `imageIds` is non-empty |
| `imageIds` | string[] | yes | omitted/empty | ordered unbound Ticket Image ids, max 20 |

Response unchanged: `{sessionId, messageId}`.

Failure codes: existing validation for blank session id; `VALIDATION_FAILED` for empty text with no
images, more than 20 images, blank or duplicate image id, or an image already attached to a ticket
description or comment; `TICKET_IMAGE_NOT_FOUND` for an unknown image id; existing
`AGENT_CHAT_NOT_FOUND`, `AGENT_SERVICE_UNAVAILABLE`, `AGENT_SESSION_NOT_FOUND`,
`AGENT_SEND_FAILED`, and command errors for their existing cases.

Opencode prompt request when `imageIds` is non-empty:

| Field | Type | Notes |
|---|---|---|
| `text` | string | trimmed message text; may be `""` |
| `files` | array | ordered; each entry `{uri, name}` where `uri` is `data:<contentType>;base64,<base64>` and `name` is the stored filename |
| `delivery` | string | `steer` |
| `resume` | bool | `true` |

When `imageIds` is empty or omitted, the request keeps its existing shape: `{text, delivery,
resume}` with no `files` field.

**GET `/ticket/agent-chats/messages`** response adds:

| Field | Type | Notes |
|---|---|---|
| `maxImages` | int | server per-message image cap (20) |

Each message entry stays `{id, role, text, createdAt}`. A user message with empty text and one or
more opencode `files` has `text: "Images sent"`; a user message with text and files has its text
unchanged; image data is never included.

### Config

No new configuration keys. The existing upload endpoint's image types and 10 MiB size cap and the
Ticket Image count cap (20) apply; no knob changes opencode's limits.

## Invariants

- Agent Chat Images are never persisted as owned Ticket Images, never appear in ticket or comment
  images, and never carry text placeholders.
- Every image in a send is an unbound Ticket Image when validated; an image attached to a ticket
  description or comment is rejected before any opencode request.
- A send carrying images is never routed as a Command; a text-only send keeps existing Command
  routing.
- `maxImages` is the single server-owned count cap shown to the UI.
- Message history responses never contain image bytes, data URLs, or `files`.

## States and failure

Staged composer images live only in the browser while the Agent Chat dialog is open for one
session: uploading (pending), staged (removable), sending, then cleared on success, failure, chat
close, or chat switch. Upload failures leave the staged list unchanged and show the upload error.
Send validation failures and opencode failures surface their error, keep the message text, and
clear staged images; pending uploads block sending until they settle. Closing or switching cancels
pending uploads by generation so late upload responses add nothing.

The server validates inputs before making any opencode call. Unbound image rows are deleted only
after opencode accepts the prompt; deletion failure is logged and does not turn an accepted send
into an error. Failed or rejected sends leave unbound rows for the existing sweep. There is no
retry or idempotency key; retrying a failed send sends a new prompt, matching existing message
behavior.

## Boundaries

- **Opencode**: ticketbox writes prompts and reads message history; opencode owns transcripts,
  file normalization, model media support, and errors. Ticketbox reads images from its own SQLite
  store, sends inline data URLs, never stores opencode attachments, and treats opencode as
  unavailable/failing with the existing error codes. No idempotency key; ordering is caller order.
- **Ticket Images / unbound upload sweep**: the Agent Chat send domain validates and loads image
  rows under the existing Ticket Image lifecycle lock, releases the lock before the opencode HTTP
  call, and on success reacquires the lock and a transaction to delete rows that are still unbound.
  The existing unbound-image sweep owns cleanup of images left by rejected, failed, or abandoned
  sends. No lock or transaction is held across the opencode request.
- **Browser composer**: the browser owns staged ids and pending upload cancellation; the server
  owns upload validation, message validation, and sending.
