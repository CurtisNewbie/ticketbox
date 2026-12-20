**Status:** done

## Problem Statement

In the Agent Chat, sending `/compact` compacts the opencode session and opencode records a
compaction message with its summary. Ticketbox drops that message, so the chat page shows no
compaction card and loading the chat history does not show it either. The user cannot see that
compaction happened or read the summary from the Agent Chat.

## Solution

Agent Chat shows each opencode compaction as a read-only Compaction card inline in the transcript,
in chronological position, with the compaction summary rendered as markdown. The card survives chat
reload, reopen, and loading older messages from opencode root-session history. The card shows only
the summary: no sender label, bubble, or raw metadata such as reason, model, tokens, or cost.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want to see a Compaction card in Agent Chat after `/compact` finishes, so
   that I know the session was compacted.
2. As a Ticketbox user, I want the Compaction card to show the compaction summary as readable
   markdown, so that I can review what the agent kept after compaction.
3. As a Ticketbox user, I want the Compaction card to stay at the point in the transcript where
   compaction happened, so that I can follow the conversation in order.
4. As a Ticketbox user, I want the Compaction card to remain after I reopen the Agent Chat, so that
   the record does not disappear on reload.
5. As a Ticketbox user, I want the Compaction card to appear when I load older messages, so that
   compactions in older history are visible too.
6. As a Ticketbox user, I want the Compaction card to show only the summary, so that internal
   metadata does not clutter the transcript.
7. As a Ticketbox user, I want empty or failed compaction entries to stay hidden, so that the chat
   never shows a blank card.
8. As a Ticketbox user, I want existing user messages, assistant messages, and Question Forms to
   work as before, so that this change does not regress the chat.
9. As a Ticketbox user, I want `/compact` sending and other slash commands to work as before, so
   that the compact command still runs when I send it.
10. As a Ticketbox user on a narrow screen, I want the Compaction card to fit the same layout as
    other Agent Chat cards, so that the summary stays readable on mobile.

## Implementation Decisions

- OpenCode remains the source of truth. The existing Agent Chat messages endpoint reads opencode
  session history and maps opencode `compaction` messages into Agent Chat transcript messages; no
  local transcript or compaction storage is added.
- The Agent Chat message contract gains a `compaction` role. The message `text` carries the
  opencode compaction `summary` markdown, and `createdAt` carries the opencode message created time.
  This keeps compaction in the existing ordered message list instead of adding a parallel list.
- Only completed compaction messages with content-bearing summaries are included. A compaction
  message with a failed or missing status, or a missing, blank, or wrapper-only summary, is omitted.
- The frontend accepts the `compaction` role in message normalization and renders it as a read-only
  card with the title `Compaction` and the summary rendered through the existing sanitized markdown
  rendering. It renders no sender label and no chat bubble for this role.
- OpenCode can wrap the compaction summary in an outer `<template>...</template>` pair. The backend
  strips that outer template wrapper before checking the summary and sends the stripped summary body
  as the message `text`; a wrapper-only summary is omitted.
- Existing message ordering, id deduplication, page merging, live-message merging, and pruning
  apply to compaction messages unchanged.
- No synthetic user message is created for `/compact`; opencode stores no user message for it.
  Slash command routing is unchanged.
- Question Form pending and settled cards and existing user/assistant rendering stay unchanged.

## Contracts

### Data

No table or column changes. The Agent Chat message payload gains one role value:

| Field | Type | Rule |
| --- | --- | --- |
| `id` | string | opencode compaction message id; unique per message, one transcript entry per id |
| `role` | string | `compaction` in addition to existing `user` and `assistant` |
| `text` | string | opencode compaction `summary` markdown with an outer `<template>` wrapper stripped; non-empty after trimming |
| `createdAt` | number | opencode message created time in milliseconds; `0` if omitted |

A message id addresses at most one message in the opencode history; the existing merge deduplicates
by `id`. Only opencode compaction messages with status `completed` and a content-bearing summary
after outer template wrapper stripping become transcript entries.

### Interfaces

`GET /ticket/agent-chats/messages` returns compaction entries inside the existing `messages` array.
No new endpoint, request field, or response field is added. No new failure code is added; existing
`AGENT_SERVICE_UNAVAILABLE`, `AGENT_SESSION_NOT_FOUND`, `AGENT_CHAT_NOT_FOUND`, and
`AGENT_CHAT_FAILED` behaviour stays as it is.

### Config

None. No configuration keys change.

## Invariants

- Agent Chat transcript order matches opencode message order.
- The Compaction card displays only the summary and the `Compaction` title.
- Empty or blank compaction summaries never render a card.
- No local storage of compaction summaries is introduced.

## States and failure

- OpenCode is read-only for this change. Ticketbox maps each compaction message on request.
- If opencode is unavailable or a request fails, the existing Agent Chat error, retry, and
  unavailable states apply unchanged.
- A compaction message with no summary, a wrapper-only summary, a failed status, or a missing status
  is skipped. When opencode later returns a completed message with a content-bearing summary, the
  next chat load shows the card.
- A compaction card is read-only and has no actions, transitions, or cleanup.
- Ticketbox reads opencode history per request and maps messages in order; there is no lock, cache,
  or invalidation step in this change.

## Boundaries

- OpenCode owns compaction creation, summary text, and message order. Ticketbox only reads the
  existing message history and does not write compaction state.
- The existing Agent Chat send flow remains the only writer of `/compact` to opencode.
- History pagination keeps opencode's cursor ordering; compaction messages on older pages arrive
  through the same merge path as other messages.

## Testing Decisions

- Tests assert observable contracts at existing seams:
  - Go opencode boundary tests for message conversion: compaction messages map to role `compaction`
    with summary text (outer `<template>` wrapper stripped) and created time; blank, wrapper-only,
    and failed summaries are dropped; user and assistant mapping is unchanged.
  - Go snapshot handler tests for the Agent Chat messages payload: compaction entries appear in the
    returned messages in order.
  - Node frontend logic/source tests: `compaction` role normalization, message merge ordering and
    deduplication, and render source assertions for the card title, markdown summary, and no sender
    label or metadata.
- Tests follow the existing Go boundary/handler test style and the existing Node source/logic test
  style.
- TDD applies: pin the failing tests at these seams before implementation.

## Required Skills

None — `AGENTS.md` already requires `miso`.

## Acceptance Criteria

- [x] After `/compact` completes, Agent Chat shows a read-only Compaction card inline at the
  compaction's chronological position.
- [x] The card is titled `Compaction` and renders the summary as sanitized markdown, including
  summaries wrapped in opencode `<template>` tags.
- [x] The card shows no sender label, chat bubble, or metadata such as reason, model, tokens, or
  cost.
- [x] The card survives chat reload, reopen, and loading older messages from opencode root history.
- [x] Failed, blank, or wrapper-only compaction messages are omitted.
- [x] Existing user messages, assistant messages, pending and settled Question Forms, and slash
  command sending stay unchanged.
- [x] Go tests, frontend tests, and `./scripts/check.sh` pass.

## Out of Scope

- Showing `/compact` or other slash commands as user messages.
- Compaction metadata display, collapse/expand controls, or copy actions.
- Compaction in descendant sessions; root-session history only.
- Other opencode message types such as `idle` or `synthetic`.
- Editing, deleting, or triggering compaction from Ticketbox.

## Further Notes

The opencode messages API returns compaction entries with type `compaction`, a `status` of
`completed`, and a `summary` field alongside the existing user and assistant message types. The
summary may be wrapped in outer `<template>...</template>` tags.
