**Status:** ready-for-agent

## Problem Statement

Starting a ticketless **Agent Chat** from a Home Option's **New Chat** draft shows the user's raw
typed text as the first **Agent Chat** bubble for a moment, then replaces it with the modified first
message that the Ticket box actually sends to opencode: the builtin Ticketbox prompt, the trimmed
Home Option extra prompt and the user's text. The transcript appears to rewrite the user's message
right after sending, which is confusing.

The Ticket box modifies this first message before sending it, so the transcript should never show
the unmodified text in the first place: modify first, then render the modified message on screen.

## Solution

The server returns the exact modified first-message text with the `POST /ticket/agent-chats/new`
response. The New Chat draft no longer shows an optimistic bubble with the raw typed text while the
launch request is in flight. Once the launch succeeds, opening the new **Agent Chat** seeds the
pending user bubble with the server-returned `messageText` and `messageId`, so the modified text is
what renders immediately, and the opencode history entry with the same id settles it without a text
change or duplicate.

Existing **Agent Chat** follow-up sends, **Spawn** and **Worker** prompts, and the prompt
composition itself are unchanged: follow-ups are not modified by the server, so their optimistic
pending bubble keeps showing the typed text.

## Repos

- ticketbox — base `main`

## User Stories

1. As a New Chat user, I want the first message bubble to show the modified message the agent
   actually receives (builtin Ticketbox prompt, Home Option extra prompt and my text) from its first
   render, so that the transcript never rewrites my message.
2. As a New Chat user, I want the modified first message to render as soon as the chat opens, so
   that I see my sent message without waiting for the history request.
3. As a New Chat user, I want the seeded first bubble to settle into the opencode history message
   with the same id without a duplicate or text swap, so that the transcript stays stable.
4. As a New Chat user, I want a first message without a Home Option extra prompt to render with only
   the builtin Ticketbox prompt and my text, matching what is sent.
5. As a New Chat user with an image-only first message, I want the rendered first bubble to match
   the message opencode holds, so that the transcript stays consistent.
6. As a New Chat user whose first message starts with `/`, I want the rendered first bubble to match
   the prefixed message sent to opencode, so that the transcript never shows the raw slash text.
7. As a New Chat user, I want a failed launch to keep showing the draft with my typed text, staged
   images and error, with no seeded bubble, so that failure handling stays as before.
8. As a New Chat user, I want a delivery failure after launch to open the chat with my text, images
   and error and no seeded bubble, so that no unsent message appears in the transcript.
9. As an Agent Chat user, I want a follow-up message in an existing chat to keep its immediate
   pending queued bubble with my typed text, so that existing send behaviour is unchanged.
10. As a Spawn or Worker user, I want ticket and worker prompts to stay unchanged, so that this
    display fix does not alter agent instructions.
11. As an API user, I want the New Chat response to carry the exact modified first-message text, so
    that clients can display what was sent without duplicating prompt composition.

## Implementation Decisions

- The first-message composition stays server-owned and unchanged: the builtin Ticketbox prompt, a
  blank line, the trimmed Home Option extra prompt and another blank line when the extra prompt is
  non-empty, then the trimmed user text (empty for an image-only first message). This applies to
  every ticketless New Chat first message, including slash-command and image-only first messages.
- `POST /ticket/agent-chats/new` adds a `messageText` string field to its success response holding
  the exact text sent to opencode as the first prompt. It is populated once the chat has launched,
  including when delivery after launch fails; it is absent/empty only where no launch response is
  returned.
- The New Chat draft send creates no optimistic pending bubble while the `POST /ticket/agent-chats/new`
  request is in flight. The existing-chat send path keeps creating its optimistic pending bubble
  immediately.
- On a successful New Chat response with no delivery error and non-empty `messageId` and
  `messageText`, opening the new Agent Chat seeds one pending user bubble carrying that
  `messageId`, `messageText` and the current time. The initial history load must preserve this
  seeded pending bubble, and the existing pending-send reconciliation removes it when the opencode
  history or queued list contains the same id.
- The pending seed is skipped when the response has a delivery error or lacks `messageId` or
  `messageText`, leaving the existing failure path (open the chat with restored text, images and
  error) unchanged.
- The seeded pending bubble reuses the existing pending-send display shape, so it renders as a user
  bubble and settles like other server-accepted queued messages.
- Slash-command first messages are prefixed by the server before sending (they are delivered as a
  normal prompt), so they also seed a pending bubble from the response `messageText`/`messageId`.
- The frontend does not duplicate the builtin prompt or Home Option extra-prompt composition.
- No database schema, configuration key, prompt wording, or opencode call changes.

## Contracts

### Data

No database table or column changes.

New first-message data is not persisted by the Ticket box; it is derived from the launch inputs and
returned in the New Chat response. Opencode stores exactly one message per message id, so the
seeded pending bubble id matches at most one history or queued entry.

`POST /ticket/agent-chats/new` response field:

| Field | Type | Presence | Notes |
|---|---|---|---|
| `messageText` | string | always present on a launch response | Exact first prompt text sent to opencode: builtin prompt, optional trimmed Home Option extra prompt with blank lines, then trimmed user text; trailing blank line for an image-only first message as composed today |

### Interfaces

`POST /ticket/agent-chats/new` — existing request fields (`home`, `text`, optional `imageIds`) and
existing response fields (`sessionId`, `agent`, `home`, `tmuxSession`, `windowName`, `messageId`,
`messageErrorCode`, `messageError`), plus `messageText` as described above. Delivery failures after
launch keep returning a successful launch response with `messageErrorCode`/`messageError`, an empty
`messageId` and the composed `messageText`. Pre-launch failures and their failure codes are
unchanged.

Opencode prompt delivery contract is unchanged: the same composed text is sent with the same
`delivery` and `resume` semantics and the client `messageId` when present.

Frontend New Chat response handling: the outcome carries the server `messageId` and `messageText` as
a pending send seed; opening the chat applies the seed before rendering, and the initial history
reset keeps seeded pending sends. Existing-chat sends and all other response fields are unchanged.

### Config

N/A — no configuration key changes.

## Invariants

- A ticketless New Chat's rendered first message bubble always shows the server-composed first
  prompt text, never the raw typed text.
- The pending bubble text equals the opencode history message text for the same message id.
- A pending seed never duplicates a settled history or queued message with the same id.
- Existing-chat follow-up sends, Spawn prompts and Worker prompts keep their current rendering and
  content.
- Prompt composition, wordings, and opencode delivery parameters stay exactly as shipped.

## States and failure

A New Chat draft send goes from draft to launch request to opened chat. During the launch request
no pending bubble or raw user text is rendered in the transcript. On success with delivery, the
opened chat renders the seeded pending bubble with `messageText` until the history load settles it
by `messageId`. On launch failure the draft stays open with restored text, images and the error and
no pending bubble. On delivery failure after launch the chat opens with restored text, images and
the error and no seeded pending bubble. There is no retry or idempotency change.

## Boundaries

- **Ticket box server** owns first-message composition and returns the composed text in the New
  Chat response; it writes nothing new to storage.
- **Opencode** still receives the same composed first prompt and produces the history message with
  the same id; ticketbox reads that history as before.
- **Agent Chat frontend** only displays the server-returned first-message text as a pending bubble
  and reconciles it by id with server state.

## Testing Decisions

Tests verify observable behaviour at public seams, not internal helpers or implementation details.
Prior art is the existing New Chat HTTP tests with a fake opencode server and fake launcher, and the
embedded frontend logic and DOM harness tests.

Seams to agree before implementation:

- **New Chat HTTP endpoint** (`POST /ticket/agent-chats/new`) with the fake opencode server: the
  response `messageText` equals the exact prompt text delivered to opencode for text-only, extra
  prompt, image-only and slash-command first messages; delivery failure after launch returns the
  composed `messageText`, no `messageId` and the existing error fields; pre-launch failures are
  unchanged.
- **Frontend Agent Chat logic** (`agentChatFirstMessageOutcome` and related payload/outcome logic):
  the outcome carries the server `messageId` and `messageText` seed on success and no seed on
  delivery error or missing fields.
- **Frontend DOM harness for New Chat draft send**: while the first-message request is pending the
  transcript renders no raw typed bubble; after success the opened chat renders the pending bubble
  with the server `messageText`; a history page containing the same `messageId` settles it with no
  duplicate and the same text; follow-up sends in an existing chat still render the pending bubble
  immediately; failed launch and delivery failure render no fake first bubble.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repository.

## Acceptance Criteria

- [ ] `POST /ticket/agent-chats/new` returns `messageText` with the exact first prompt text sent to
      opencode, for text-only, extra-prompt, image-only and slash-command first messages, and on
      delivery failure after launch.
- [ ] A New Chat draft send renders no raw typed pending bubble while the launch request is in
      flight.
- [ ] On a successful New Chat launch, the opened chat renders the first message bubble with the
      server `messageText` and settles it by `messageId` with no duplicate or text swap.
- [ ] Delivery failure and pre-launch failure show the existing draft/error handling with no seeded
      first-message bubble.
- [ ] Existing-chat follow-up sends keep their immediate pending bubble with the typed text.
- [ ] Prompt composition, Spawn and Worker prompts, API failure codes and docs are unchanged apart
      from the documented `messageText` response field.
- [ ] Backend and frontend tests for the above pass, along with the repository checks.

## Out of Scope

- Changing the builtin Ticketbox prompt or Home Option extra-prompt composition or wording.
- Hiding the builtin or extra prompt from the Agent Chat transcript.
- Changing Spawn or Worker prompts or first-message display.
- Changing existing-chat follow-up send rendering.
- Database schema, configuration or new endpoints beyond the `messageText` response field.

## Further Notes

The first-message prefix was added by the shipped `.scratch/20261226-1821-agent-chat-branch-diff`
spec, the extra prompt by `.scratch/20261228-1802-home-chat-extra-prompt`, and the optimistic pending
bubble by `.scratch/20261225-0017-agent-chat-queued-message`. This spec is the record for the
resulting display change; those shipped specs stay untouched.
