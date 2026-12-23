**Status:** done

## Problem Statement

When the user sends `/compact` in an Agent Chat, the composer clears and nothing appears in the
transcript. OpenCode records a Compaction summary only after the compaction completes, and failed
compactions are never shown, so before completion — and after a failed attempt — the user cannot
tell that the Command was sent. The user may send `/compact` again while the first compaction is
still running.

## Solution

An accepted `/compact` Command appears immediately in its Agent Chat as a normal user message with
the exact text `/compact`. It survives reload, reopen and paging, and multiple attempts each show
their own `/compact` message. The message sits after the OpenCode message that was newest when the
Command was sent, so it appears before the resulting Compaction summary or any later reply. A
rejected `/compact` send behaves like any other failed send: no message is stored, the composer
keeps the text and shows the error.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want an accepted `/compact` Command to appear immediately as a `/compact`
   user message, so that I know my command was sent even before compaction finishes.
2. As an Agent Chat user, I want `/compact` to stay in the transcript after reloading or reopening the
   Agent Chat, so that I can confirm later what I did.
3. As an Agent Chat user, I want repeated `/compact` Commands to each appear in the order I sent
   them, so that I don't wonder whether an earlier compaction is already running.
4. As an Agent Chat user, I want `/compact` to appear before the Compaction summary it produces, so
   that the transcript reads as command then result.
5. As an Agent Chat user, I want `/compact` on a session with no messages yet to appear before any
   later messages, so that an early command is not lost or misplaced.
6. As an Agent Chat user, I want an accepted `/compact` to find its place using the OpenCode message
   that came before it, even across paged history, so that scrolling older pages shows it once in the
   right place.
7. As an Agent Chat user, when `/compact` is rejected by OpenCode, I want no `/compact` message
   stored and my composer text restored with the error, so that the transcript only shows accepted
   Commands.
8. As an Agent Chat user, I want failed or still-running compaction records not to add extra bubbles,
   only the `/compact` Command message I sent.
9. As an Agent Chat user, I want removing an Agent Chat to remove its stored `/compact` messages, so
   that re-observing the same OpenCode session starts clean.
10. As an Agent Chat user, I want other Commands such as `/review` to behave exactly as before, so
    that this change is limited to `/compact`.
11. As an Agent Chat user, I want a `/compact` send to behave like a normal message when OpenCode is
    unavailable or returns an error, so that error handling and composer behavior stay consistent.
12. As an Agent Chat user, I want `/compact` sent with Agent Chat Images to remain a plain prompt
    send, so that image-bearing messages keep their existing behavior.

## Implementation Decisions

- Ticketbox owns local storage and merge of `/compact` Command messages. OpenCode remains the source
  of agent, user-prompt, Compaction and form messages.
- Only text-only Commands that take the existing local `/compact` route (name `compact`, no
  arguments, no Agent Chat Images) are recorded. Other OpenCode Commands keep their existing routing
  and display; ticketbox does not add raw `/name args` messages for them.
- On a send routed to `/compact`, before calling OpenCode's compact endpoint, ticketbox reads the
  newest raw OpenCode message for the session and uses its id as the local record's
  `after_message_id`. If the session has no messages, the anchor is empty. If this read fails, the
  compact request still proceeds and the record falls back to its local creation time for placement.
- The local `created_at` is captured before calling OpenCode's compact endpoint. The local record is
  written only after OpenCode accepts the compact request. If the compact request fails, no local
  record is written.
- The send response shape and failure codes do not change. If writing the local record fails after
  OpenCode accepted the compact request, the send still succeeds; the failure is logged, matching
  existing best-effort cleanup behavior.
- Message history assigns every local Command record to exactly one page of the session's OpenCode
  page chain before merging it with the fetched page. A record whose anchor message id exists on a
  page is inserted immediately after that anchor message, before later OpenCode messages; several
  local records with the same anchor appear in local creation order. When the anchor is empty,
  unavailable, or no longer exists upstream, local creation time assigns the record across page
  boundaries: records newer than the newest message appear at the end of the newest page; records
  older than the last page's oldest message appear at the start of the last page; timestamps in a
  gap between pages belong to the older page. Each local record appears exactly once across a full
  cursor traversal. When a session has local Command records, the read walks the OpenCode page chain
  from newest to oldest to make this assignment; sessions without local records keep the single-page
  read.
- Local records are returned as existing message entries with role `user`, text equal to the trimmed
  Command sent (`/compact`), a stable local message id distinct from OpenCode message ids, and
  `createdAt` equal to local creation time in Unix milliseconds. No new response fields are added.
- Removing an Agent Chat deletes its local Command records together with the Agent Chat row under
  the existing removal flow.
- No frontend change is required: the existing send flow reloads message history after an accepted
  send and renders role `user` messages. No cache is involved on either side.
- Orchestration order is owned by the ticketbox domain/service layer for Agent Chat sends and reads:
  read anchor → POST compact → insert local record on success; on read: fetch OpenCode page → load
  local records for session → assign records when local records exist → merge and return. Removal
  deletes the Agent Chat row and its local records in the same removal operation. No new
  cross-session lock or cache is introduced.

## Testing Decisions

- Test observable behavior at the existing web HTTP seam: `POST /ticket/agent-chats/messages`,
  `GET /ticket/agent-chats/messages`, and `POST /ticket/agent-chats/remove` through the miso router
  with temporary SQLite and the fake OpenCode service installed through `HOME`'s `service.json`.
  Tests assert the HTTP messages returned, not storage internals.
- Prior art: existing Agent Chat send, message-history and removal endpoint tests.
- Cases to cover: accepted `/compact` visible before a later Compaction summary; multiple `/compact`
  sends with the same anchor kept in order; empty-session anchor; anchor hidden/missing and cursor
  paging (each local record once); rejected compact stores nothing and returns existing error code;
  Agent Chat removal clears local records; non-compact Command unchanged; image-bearing `/compact`
  remains a plain prompt send.

## Required Skills

None — `AGENTS.md` already requires `miso` for every task in this repo.

## Acceptance Criteria

- [x] An accepted text-only `/compact` with no Agent Chat Images returns success and appears in the
      session's message history as a `user` message with text `/compact`.
- [x] The `/compact` message appears immediately on reload after send, before the Compaction summary
      created by that command and before later replies.
- [x] Repeated `/compact` sends each produce a separate `/compact` message in send order, including
      when sent against the same anchor.
- [x] A `/compact` sent in an empty session appears before all later messages.
- [x] Across cursor-paged message history, every stored `/compact` message appears exactly once in
      the correct position, including when its anchor message is absent from the fetched page.
- [x] A rejected `/compact` returns the existing send error, stores no `/compact` message, and the
      transcript is unchanged.
- [x] Removing the Agent Chat removes its stored `/compact` messages; re-observing the same session
      shows none of the removed messages.
- [x] Registered Commands, image-bearing sends, and `/compact` failure handling behave as before.
- [x] Failed or running OpenCode compaction records still add no chat bubble; only completed
      Compaction summaries and `/compact` Command messages appear.

## Out of Scope

- Echoing raw `/name args` messages for registered OpenCode Commands or suppressing their expanded
  prompt messages.
- Displaying failed or running OpenCode compaction states in Agent Chat.
- Changing OpenCode's own message persistence or its HTTP API.
- Editing or deleting stored `/compact` messages from the UI.
- Any frontend UI styling change beyond the existing user message rendering.

## Further Notes

- The domain term is **Command**; `/compact` is the **Compaction** command. The problem report used
  "slash command" informally.
- OpenCode's compact route returns no user message; its transcript contains only the Compaction
  summary (on success). That is why ticketbox stores the `/compact` Command message locally.

## Contracts

### Data

New local table for Agent Chat Command messages:

| Column | Type | Nullability / default | Key / index | Notes |
|---|---|---|---|---|
| `record_id` | string (27) | not null | primary key | Stable local message id, generated ULID-style; distinct from OpenCode message ids |
| `session_id` | string | not null | index | Agent Chat session id |
| `text` | string | not null | — | Exact trimmed Command text (`/compact`) |
| `after_message_id` | string | not null, default `''` | — | OpenCode message id anchor; empty means none/lookup unavailable |
| `created_at` | timestamp (Unix ms in API) | not null | — | Captured before the compact request |

Cardinality guarantee: one row is one accepted `/compact` Command; a session holds many rows, and an
`after_message_id` anchor may be shared by many rows. Uniqueness is only on `record_id`; no
uniqueness rule applies to `(session_id, after_message_id, text)`.

### Interfaces

`POST /ticket/agent-chats/messages` — request and response shapes unchanged. For a text-only
`/compact` Command (no images, no arguments): on OpenCode acceptance, one local record is inserted
and the existing success response is returned; on OpenCode failure, no record is inserted and the
existing error code is returned. If local insertion fails after upstream acceptance, success is
still returned and a warning is logged.

`GET /ticket/agent-chats/messages` — response shape unchanged. Existing message entries may now
include local `/compact` messages: `id` stable local message id, `role` `user`, `text` exact trimmed
Command text, `createdAt` local creation time in Unix milliseconds. Existing failure codes and
`nextCursor` shape are unchanged.

`POST /ticket/agent-chats/remove` — response shape and failure codes unchanged; also deletes local
Command records for that session.

No new API endpoints, request fields or response fields.

### Config

N/A — not settled; no new configuration knob is introduced.

## Invariants

- A local Command message exists only for a `/compact` Command that OpenCode accepted.
- Local Command messages never alter, replace or suppress OpenCode messages; they are inserted into
  the fetched transcript only.
- Each local Command message appears at most once in any single message-history response and exactly
  once across a full cursor traversal.
- Local Command messages are scoped to one Agent Chat session and do not survive removal of that
  Agent Chat.
- Message ordering follows the anchor OpenCode message id when present; local creation time is the
  fallback, with local records ordered by creation time then record id.

## States and failure

Local Command records have no state machine; they are created on accepted `/compact` send and deleted
with their Agent Chat. Compact send failures (validation, unknown session, upstream unavailable,
upstream 4xx/5xx) leave storage unchanged. A local write failure after OpenCode acceptance degrades
to no visible echo for that send while returning success. No retry boundary is added for upstream
commands; re-sending `/compact` creates another local record.

## Boundaries

- OpenCode owns session messages (user prompt text, assistant messages, Compaction summaries, forms)
  and the compact operation. Ticketbox reads OpenCode's message list and compact endpoint; OpenCode
  never reads ticketbox's local Command records.
- Ticketbox owns the local `/compact` Command record. Ordering guarantee across systems: the local
  record's anchor is the newest raw OpenCode message id read before the compact request; if that read
  is unavailable or empty, ticketbox uses its local creation time. When OpenCode is down, the compact
  send fails and no record is written.
- Idempotency: each accepted `/compact` send creates a new local record; there is no deduplication
  key or retry id. Repeated identical sends are intentionally distinct messages.
