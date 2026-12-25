**Status:** done

## Problem Statement

When the user sends a message in **Agent Chat** while the opencode agent is working, opencode accepts the message into the session inbox and the send succeeds, but the message does not appear in the chat history until the agent delivers it. The user sees nothing in the transcript after sending, cannot tell whether the message was sent at all, and finds the gap in history confusing. The user wants a **Queued Message** to feel like it does in the opencode TUI.

## Solution

**Agent Chat** shows queued user messages in the transcript as normal user bubbles, marked with a bold `QUEUED` badge in place of the timestamp. Queued messages appear after the current message history and any live assistant text, in send order. When opencode delivers a queued message, it appears as a normal history message with its timestamp; if it is cancelled, it disappears on refresh.

A normal prompt send shows an optimistic pending queued bubble immediately on send, before the send request resolves, so the transcript never drops the just-sent message while server state catches up. The pending bubble is reconciled by client message id against message history and the inbox queued list and removed on send failure.

The transcript reads the opencode session inbox read-only and shows only inbox user items. Only the Agent Chat dialog history changes; Agent Chat list rows, unread counts and session status keep their current behaviour.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want a message I send while the agent is working to appear immediately in the chat history, so that I know it was sent.
2. As an Agent Chat user, I want a queued user message to look like the TUI's queued message, so that queued state feels familiar.
3. As an Agent Chat user, I want the queued message to show a bold uppercase `QUEUED` badge in place of its timestamp, so that I can tell it has not been delivered yet.
4. As an Agent Chat user, I want the queued message to use the same right-aligned user bubble as normal user messages, so that the transcript stays consistent.
5. As an Agent Chat user, I want several queued messages to appear in the order I sent them, oldest first, so that the expected delivery order is clear.
6. As an Agent Chat user, I want queued messages to appear after any live streaming assistant text, so that the transcript follows the TUI's reading order.
7. As an Agent Chat user, I want a queued message to become a normal user message with its timestamp after opencode delivers it, so that history reads normally once the agent has received it.
8. As an Agent Chat user, I want a cancelled queued message to disappear on refresh, so that the transcript reflects what opencode will deliver.
9. As an Agent Chat user, I want a queued text message to show exactly the text I sent, including any image placeholders, so that I can recognise it.
10. As an Agent Chat user, I want a queued image-only message with no text to show `Images sent`, matching message history, so that image sends are not blank.
11. As an Agent Chat user, I want a queued message to stay visible after closing and reopening the chat or reloading the page while it is still queued, so that the state does not depend on one browser view.
12. As an Agent Chat user, I want loading older history pages to keep the queued list intact and add no duplicate queued message, so that scrolling back does not corrupt the transcript.
13. As an Agent Chat user, I want a message that has already moved into message history not to appear twice, so that delivery is not shown as both queued and delivered.
14. As an Agent Chat user, I want queued display to update promptly when opencode enqueues, delivers, cancels or changes delivery of an inbox item, so that the badge does not linger.
15. As an Agent Chat user, I want opencode inbox items that are not user messages — synthetic, compaction and move items — to stay out of the transcript, so that only my messages appear as queued bubbles.
16. As an Agent Chat user, I want chat history to keep loading when the inbox read fails, with no queued messages shown, so that one unavailable inbox route does not break the transcript.
17. As an Agent Chat user, I want the composer to remain hidden while a pending **Question Form** exists, as before, so that pending-question behaviour does not regress.
18. As an Agent Chat user, I want sending while the agent is working to keep working with the existing prompt behaviour, so that no send behaviour changes.
19. As an Agent Chat user, I want Agent Chat list rows, unread counts and status to stay unchanged, so that only the chat transcript is affected.
20. As an Agent Chat user, I want existing history paging, compaction cards, settled forms and image history to keep working unchanged, so that the new queued section does not disturb them.

## Implementation Decisions

- Read the opencode session inbox through its read-only inbox endpoint and map only `type: user` inbox items to queued user messages. Ignore `synthetic`, `compaction` and `move` items, and ignore the inbox `delivery` value (`steer` or `queue`) for display.
- Map a queued user item's `id`, `time.created`, `payload.text` and `payload.files` the same way user history messages are mapped: `id` and `createdAt` pass through; text is the payload text; when text is empty and files are non-empty, text is `Images sent`.
- Fetch the session inbox before fetching message history. If the inbox request fails (transport error, non-200 status, malformed response), log a warning and return an empty queued list; message history, pending forms and the rest of the response still load. A successful history page with an unavailable inbox is not an error.
- Add a `queuedMessages` array to the Agent Chat messages response. Each entry uses the existing message shape with role `user`. Entries are oldest first. Only a latest-page request (no `cursor`) populates it; a request with a `cursor` returns an empty `queuedMessages` array.
- Exclude any inbox user item whose `id` already appears in the message history returned for the response, so a message delivered during the fetch is not shown both as queued and as delivered.
- Keep the transcript render order: message history (with settled forms), then live assistant deltas, then queued user messages, then pending Question Form cards. Queued messages therefore sit below a streaming assistant response and above pending forms.
- The frontend normalisation keeps the queued list separately from the message list. A latest-page load or refresh replaces the queued list with the response's `queuedMessages`; an older-page load keeps the remaining queued list and removes any queued id present in that older page's messages, so a delivered message is not duplicated. Pending sends are pruned against `messages` and `queuedMessages` the same way.
- Render a queued user message with the existing user bubble node, and render a bold uppercase `QUEUED` badge in the timestamp position of the role line, with no timestamp for that message. The `User` role label stays in its existing position. Normal user messages keep their timestamp unchanged.
- Insert an optimistic pending queued bubble on send for normal prompt sends (any send with images, or text not starting with `/`). Generate a client message id (`msg_...`) and send it as `messageId`; render the pending bubble immediately before the send request resolves. Reconcile it by id: drop the pending entry when the id appears in `messages` or `queuedMessages`; keep it while server state catches up. Remove the pending entry on send failure. Slash Command and local compact sends create no pending bubble and do not send `messageId`.
- `POST /ticket/agent-chats/messages` accepts optional `messageId` starting with `msg_`; normal prompt sends forward it as the opencode prompt `id`. Invalid non-empty ids fail validation with `VALIDATION_FAILED`.
- Extend the opencode event subscriber to handle `session.inbox.enqueued`, `session.inbox.delivered`, `session.inbox.cancelled` and `session.inbox.delivery.changed`: observe the event's session and refresh its Agent Chat, matching the existing refresh notification path. These events are a prompt refresh, not a new unread signal.
- No database schema, configuration key or write API changes. The inbox is read-only from ticketbox: ticketbox never enqueues, cancels, reorders or changes delivery of inbox items.

## Contracts

### Data

No database tables or columns change.

The Agent Chat messages response carries one new field:

| Field | Type | Presence | Cardinality and ordering | Notes |
|---|---|---|---|---|
| `queuedMessages` | array of message objects | always an array, `[]` when empty | 0..N; oldest first by `time.created` | Populated only on a latest-page request (no `cursor`); empty on cursor requests and when the inbox read degrades |

Each `queuedMessages` entry has the existing message fields:

| Field | Type | Notes |
|---|---|---|
| `id` | string | OpenCode inbox item id; equals the delivered message id once delivered; unique within the queued list and excluded when present in `messages` |
| `role` | string | Always `user` |
| `text` | string | Inbox payload text; `Images sent` when text is empty and files are non-empty |
| `createdAt` | number | OpenCode inbox `time.created` in milliseconds; 0 when absent |

OpenCode inbox fields read by ticketbox:

| Field | Type | Notes |
|---|---|---|
| `id` | string | Inbox item id |
| `sessionID` | string | Session the item belongs to |
| `type` | string | Only `user` is mapped; `synthetic`, `compaction` and `move` are ignored |
| `delivery` | string | `steer` or `queue`; read past, not displayed |
| `time.created` | number | Creation time in milliseconds |
| `payload.text` | string | User message text |
| `payload.files` | array | Non-empty presence decides the `Images sent` fallback for empty text |

Data guarantees: opencode guarantees at most one inbox row per `id`, and an id moves from the inbox to message history on delivery. The response's queued list holds each id at most once and never holds an id also present in `messages`.

### Interfaces

`GET /ticket/agent-chats/messages` — existing query parameters (`sessionId`, optional `cursor`), existing response fields, plus `queuedMessages` as described above. Existing failure codes (`VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_SERVICE_UNAVAILABLE`, `AGENT_SESSION_NOT_FOUND`, `AGENT_CHAT_FAILED`) and their conditions for history and pending forms are unchanged. An inbox read failure adds no failure code and no request failure; it degrades to an empty `queuedMessages`.

`POST /ticket/agent-chats/messages` — existing `sessionId`, `text` and `imageIds` fields, plus optional `messageId` (string, must start with `msg_` when non-empty). Normal prompt sends forward `messageId` as the opencode prompt `id`; Command and Compaction sends ignore it. Non-empty ids without the `msg_` prefix fail with `VALIDATION_FAILED`.

OpenCode inbox read: `GET /api/session/{sessionID}/inbox` with basic auth user `opencode` and the existing endpoint password, returning `{ "data": [ ... ] }` oldest first. 401, 404, other non-200 statuses, malformed JSON and transport errors all degrade to an empty queued list.

OpenCode events consumed by the subscriber:

| Event | Data fields used | Effect |
|---|---|---|
| `session.inbox.enqueued` | `sessionID` | Refresh that Agent Chat |
| `session.inbox.delivered` | `sessionID` | Refresh that Agent Chat |
| `session.inbox.cancelled` | `sessionID` | Refresh that Agent Chat |
| `session.inbox.delivery.changed` | `sessionID` | Refresh that Agent Chat |

### Config

N/A — no new configuration key. The existing opencode endpoint URL and password are reused.

## Invariants

- The inbox is read-only from ticketbox; no ticketbox request mutates opencode inbox state.
- `queuedMessages` contains only user items, holds each id at most once, and never contains an id present in `messages`.
- A queued message's display text follows the same empty-text-with-files fallback as message history (`Images sent`).
- A queued message is rendered after live assistant text and before pending Question Form cards.
- A sent normal prompt shows a pending queued bubble immediately; it is never rendered twice alongside the same id in `messages` or `queuedMessages`, and is removed on send failure.
- Only a latest-page request may populate `queuedMessages`; cursor requests return `[]`.
- An inbox read failure never fails the messages request or drops history, pending forms or settled forms.
- Agent Chat list rows, unread counts, session status, composer gating for pending forms, prompt delivery mode and retries are unchanged.

## States and failure

A queued message enters from opencode's inbox when the session accepts it, remains visible as a queued user bubble while it is in the inbox, and leaves the inbox on delivery or cancellation. On refresh after delivery, it appears in `messages` as a normal user message with its timestamp; on refresh after cancellation, it disappears. There is no ticketbox-side persisted queued state.

A normal prompt send first appears as an optimistic pending queued bubble with the client message id. It stays visible while the send request or server refresh catches up, is replaced by the server queued or history entry with the same id, and is removed with the input restored when the send fails.

The inbox read is best-effort: any failure degrades to an empty queued list while the rest of the messages response follows its existing success or failure rules. Message-history and pending-form failures keep the existing error mapping and do not introduce partial success. No retry or idempotency behaviour changes on send.

## Boundaries

- **OpenCode session inbox** — opencode owns all writes, promotion and ordering; ticketbox only reads `GET /api/session/{sessionID}/inbox` and consumes inbox events. Ordering guarantee is oldest first. No idempotency key applies to the read. When the inbox route is unavailable or fails, ticketbox degrades to no queued messages.
- **OpenCode message history** — read-only as today; delivery moves a message id from inbox to history. The messages request excludes queued ids already present in history.
- **Agent Chat frontend state** — owns the queued list, the optimistic pending send list, the render order and the `QUEUED` badge. Latest-page refresh replaces the queued list; an older-page load prunes any queued id present in the older page's messages and keeps the rest. Pending sends reconcile by id against message history and the inbox queued list.

## Testing Decisions

Tests verify observable behaviour at public seams, not internal helpers or implementation details. Prior art is the existing Agent Chat HTTP tests with a fake opencode server, the opencode event subscriber tests, and the embedded frontend logic/DOM harness tests.

Seams:

- **Agent Chat messages HTTP endpoint** with the fake opencode server: queued user items map to `queuedMessages` in oldest-first order; only user items are included; files-only fallback is `Images sent`; ids present in history are excluded; cursor requests return an empty queued list; an inbox endpoint failure still returns history, pending forms and an empty queued list; existing message, paging, compaction and form behaviour is unchanged.
- **OpenCode event subscriber** with the fake event stream: each inbox event triggers an Agent Chat refresh; unrelated events and unknown sessions behave as before.
- **Frontend Agent Chat logic and render harness**: `queuedMessages` is normalised and kept separate from messages; latest-page load replaces it, and older-page load prunes delivered ids from it while preserving the rest; queued user messages render after live assistant deltas and before pending forms; a queued bubble shows the uppercase `QUEUED` badge with no timestamp; a normal user bubble keeps its timestamp; queued files-only text shows `Images sent`; a sent prompt shows a pending queued bubble immediately before the send and page requests resolve, reconciles to one server bubble by id, removes on failure and restores input, and slash-command sends create no pending bubble.

No browser check is required unless implementation finds a rendering or layout behaviour the DOM harness cannot verify.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repository.

## Acceptance Criteria

- [x] Sending a normal prompt shows a queued user bubble in the Agent Chat transcript immediately, before the server response catches up, with no duplicate once the message appears in history or the inbox queued list.
- [x] The queued bubble shows a bold uppercase `QUEUED` badge in place of its timestamp and keeps the right-aligned user bubble styling.
- [x] Multiple queued messages render oldest first after live assistant text and before pending Question Forms.
- [x] After delivery and refresh, the message appears as a normal user message with its timestamp and no `QUEUED` badge.
- [x] After cancellation and refresh, the queued bubble disappears.
- [x] Only opencode inbox user items appear; synthetic, compaction and move items are ignored, and files-only empty text shows `Images sent`.
- [x] A delivered message that is already in history is not duplicated in the queued list.
- [x] Reopening or reloading the chat while a message is queued still shows it; loading older history pages keeps the queued list intact with no duplicates.
- [x] An inbox read failure still returns chat history and pending forms with an empty queued list.
- [x] Inbox events refresh the Agent Chat display promptly.
- [x] Agent Chat list rows, unread counts, status, pending-form composer gating, send behaviour and existing history features are unchanged.
- [x] Backend, event subscriber and frontend tests for the above pass, along with the repository checks.

## Out of Scope

- Showing opencode inbox synthetic, compaction or move items.
- Writing, cancelling, promoting or changing delivery of inbox items, or changing prompt delivery or retry behaviour.
- Agent Chat list row previews, unread counts or session status.
- Changing the pending Question Form composer gating.
- Rendering queued image thumbnails or images.
- Database schema, configuration or new HTTP write endpoints.
- Visual changes beyond the queued badge and its placement.

## Further Notes

- The shipped composer-fixes spec explicitly placed showing queued opencode inbox messages out of scope and left the composer blocked for pending Question Forms. This spec is the record for that behaviour change; the shipped spec stays as reviewed.
- OpenCode v2.6.4 exposes `GET /api/session/{sessionID}/inbox` and the `session.inbox.*` events. Earlier opencode versions without the inbox route degrade to no queued display without failing chat history.
- No ticketbox-side transcript cache is introduced; opencode remains the source of truth for queued and delivered messages.
