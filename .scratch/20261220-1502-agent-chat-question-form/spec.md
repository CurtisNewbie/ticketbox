**Status:** done

## Problem Statement

In the Agent Chat, a Question Form works only while it is pending. As soon as the user submits or
dismisses it, the card disappears and nothing in the conversation records what the question asked
or which option the user chose. Reloading the chat cannot recover it. The same card also exposes
raw form metadata (`kind: question`, `tool: {"messageID":...,"id":...}`), places the field prompt
after the options, and stacks each radio/checkbox above its option text instead of beside it.

## Solution

A Question Form card is shown in two states inside its Agent Chat:

- **Pending** — the existing interactive card, now with no raw metadata block, the question prompt
  above its controls, and each radio/checkbox on the left of its option label and description.
- **Settled** — a read-only card that replaces the pending card and stays inline in the transcript
  where the question was asked: answered questions show the question title, prompt and the chosen
  answer(s); dismissed questions show the question titles/prompts and a Dismissed marker. Settled
  cards come from the opencode root session's message history, so they survive reload, reopen and
  older-page loads without ticketbox storing transcript or form data.

The two ticketbox tickets — "question mag gone after sumit" and "question tool layout" — are
covered together by this one change.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want my selected answer(s) to stay visible in Agent Chat after I submit a
   Question Form, so that the conversation shows what I answered.
2. As a ticketbox user, I want an answered Question Form to appear inline where the question was
   asked, so that the transcript reads in context.
3. As a ticketbox user, I want answered Question Forms to survive reloading or reopening the Agent
   Chat, so that I do not lose my answer history.
4. As a ticketbox user, I want a dismissed Question Form to remain visible as a read-only Dismissed
   card, so that I can see the question existed and was cancelled.
5. As a ticketbox user, I want each settled question to show its title, prompt and chosen answer
   only, so that history stays compact.
6. As a ticketbox user, I want question form cards to hide raw metadata such as `kind: question`
   and `tool: {...}`, so that technical tool ids never appear in the UI.
7. As a ticketbox user, I want each question prompt above its options, so that the card matches the
   agent's terminal question layout.
8. As a ticketbox user, I want radio buttons and checkboxes aligned to the left of their option
   labels and descriptions, so that option text is readable in one row.
9. As a ticketbox user, I want all existing question field types, conditional fields, custom
   inputs, submit and dismiss behaviour to keep working, so that the layout fix does not regress
   answering pending forms.
10. As a ticketbox user, I want a malformed or unknown question tool entry in history to be skipped
    silently, so that the rest of the chat history still loads.

## Implementation Decisions

- Settled history is derived from the opencode V2 message history of the root Agent Chat session
  only. No ticketbox SQLite table, cache or local transcript store is added; opencode remains the
  source of truth for transcript and question state.
- Extraction recognizes assistant message content parts where the tool name is `question`:
  - A completed question tool part becomes a **settled answered** form. Its questions come from the
    tool input's `questions` array (`header` → title, `question` → prompt); answers come from the
    tool state metadata's `answers` array, aligned by question index, each inner array holding the
    selected option labels or typed text.
  - A question tool part in error state with an aborted error type becomes a **settled dismissed**
    form with no answers. Other error types and running/streaming question tool parts produce no
    settled form; pending forms still come from the existing opencode form API.
  - Non-question tools are ignored. A question tool part with malformed or missing questions is
    skipped without failing the snapshot.
- A settled form is returned on the same message snapshot page as its owning assistant message.
  The assistant message that carries a settled form is kept in `messages` even when it has no text
  (empty `text`), so the settled card has an inline anchor. Settled cards render after that
  message's bubble; a message with no text renders its settled cards without an empty bubble.
- Pending forms stay in `pendingForms` and continue to render at the bottom of the chat. After a
  reply or dismiss succeeds, the frontend removes the pending card and reloads the snapshot; the
  settled card then appears from message history. No optimistic transcript storage is introduced.
- Settled card headings use the existing `Questions` default title fallback. The server returns each
  form's `statusLabel` (`Answered` or `Dismissed`) and the frontend renders that label, falling back
  to the raw `status` value for any unknown future value. Each question shows its title and prompt;
  an answered question also shows its answer text (multiple answers joined readably, e.g.
  comma-separated), and a dismissed question shows no answer.
- Pending Question Form cards never render the form metadata block. Field order is: field title,
  field description/prompt, controls/options, custom input, error. Option rows set an explicit row
  direction so the radio/checkbox sits to the left of the option label and description, top-aligned
  with the label.
- Existing pending form field support, validation, custom inputs, conditional `when` rules, reply
  and dismiss endpoints are unchanged.
- Glossary term **Question Form** is updated to cover both pending and settled states.

## Contracts

### Data

No new tables, columns, indexes or migrations. Card state stays derived from opencode on each
snapshot request.

`AgentChatMessages` snapshot gains `settledForms`, always an array (empty when none), ordered by
transcript order across the returned page (message order, then content-part order inside a
message). Each entry:

| Field | Type | Nullability | Meaning |
|---|---|---|---|
| `id` | string | required, non-empty | opencode question tool part id; unique within the session |
| `messageId` | string | required, non-empty | owning assistant message id, present in `messages` on the same page |
| `createdAt` | number | required (int64, ms) | question tool part created time; `0` if upstream omits it |
| `status` | string | required | `answered` or `dismissed` |
| `statusLabel` | string | required, non-empty | server-owned display label: `Answered` or `Dismissed` |
| `questions` | array | required, non-empty | ordered questions from the tool input |
| `questions[].title` | string | required (may be empty) | question header |
| `questions[].prompt` | string | required (may be empty) | question prompt text |
| `questions[].answers` | array of strings | required, never null | selected labels or typed text in order; empty for dismissed or unanswered |

Message `text` may be empty for an assistant message that exists only to anchor settled forms.

`pendingForms`, `messages`, `sessionId` and `nextCursor` keep their existing shapes.

Cardinality: one settled form entry per question tool part id; a session may have many over its
history, and a message may carry zero or more. No local store can duplicate them because none is
stored locally.

### Interfaces

- `GET /ticket/agent-chats/messages?sessionId=<id>&cursor=<opaque>` returns the snapshot above,
  with `settledForms` added. Existing failure codes and degradation stay unchanged.
- `POST /ticket/agent-chats/forms/reply` and `POST /ticket/agent-chats/forms/dismiss` are
  unchanged.
- No new events; existing `agent-chat` refresh events continue to trigger snapshot reloads after
  reply, dismiss and reconnect.
- Frontend pure helpers normalize `settledForms` for the snapshot, attach each settled card to its
  owning message, and merge older pages by settled form id the same way messages are merged. The
  frontend renders the server `statusLabel` and falls back to the raw `status` value when absent,
  never mapping status values to frontend label literals.

### Config

N/A — no new configuration keys or changed defaults.

## Invariants

- Ticketbox never stores transcript text, question forms or answers locally.
- Pending Question Form cards never display raw metadata.
- An answered or dismissed question form remains visible inline in the root Agent Chat after
  reload/open; descendant-session question forms remain pending-only.
- Existing pending form reply, dismiss and snapshot contracts stay backward-compatible; new fields
  are additive.

## States and failure

Question form display states: `pending` (form API) → `answered` or `dismissed` (message history).
A pending form leaves the pending set once settled; settled state is terminal and read-only.
Malformed question tool parts are skipped per part; an opencode messages-request failure keeps the
existing error mapping and offline behaviour. No retries are added.

## Boundaries

- **opencode V2 HTTP API** — ticketbox reads root-session message pages and pending form lists;
  ticketbox writes only through the existing reply and dismiss calls. Opencode owns transcript and
  form state. Reads happen on each snapshot request with no cache; ordering is opencode's message
  page order and content-part order. When opencode is unavailable, existing offline/error behaviour
  stands.
- **Orchestration** — the Agent Chat domain layer fetches the root session message page and pending
  forms, derives settled forms from the page, and returns the snapshot; the web handler passes it
  through unchanged. No lock, transaction or cache is involved because nothing is written to
  ticketbox storage.

## Testing Decisions

- Good tests pin observable behaviour at existing boundaries: extracted settled forms and snapshot
  payloads, not internal helper shapes.
- Go opencode boundary seam (existing Agent Chat domain tests against a fake opencode HTTP server
  and temporary SQLite): answered question tool part with single/multiple/custom answers maps to a
  settled answered form; aborted question tool part maps to dismissed; non-question tools, running
  parts and malformed question parts are ignored; a tool-only assistant message is kept with empty
  text and its settled form; pagination keeps settled forms on the page with their owning message;
  pending forms and text filtering stay unchanged.
- Go web HTTP seam (existing Agent Chat handler snapshot test): `GET /ticket/agent-chats/messages`
  returns `settledForms` with the documented fields and keeps `pendingForms`.
- Frontend seam (existing Node logic/source tests): settled form normalization and page merge by
  id; render-source assertions for metadata removal, prompt-above-options order (including boolean
  fields), row-direction CSS for option inputs, settled card status label rendering and
  question/answer rendering. Go boundary tests pin the server `statusLabel` values. Existing
  embedded JS syntax, input-attribute, status-tone and logic checks stay green.
- The lightest verification is these existing Go and Node checks; no browser check unless the user
  later asks for one.

## Required Skills

`miso` — backend Agent Chat domain and web handler changes (also required by AGENTS.md).

## Acceptance Criteria

- [ ] After submitting a pending Question Form, the card becomes a read-only Answered card showing
      the question title, prompt and selected answer(s), inline in transcript order.
- [ ] After dismissing a pending Question Form, a read-only Dismissed card remains inline with the
      question title and prompt.
- [ ] Answered and dismissed cards survive chat reload, reopen and older-page loading from opencode
      root-session message history; no local transcript/form storage exists.
- [ ] Pending and settled Question Form cards show no raw metadata `kind`/`tool` entries.
- [ ] Each question prompt renders above its options, and radio/checkbox controls sit left of the
      option label and description on one row.
- [ ] Existing pending form field types, validation, custom input, submit and dismiss flows remain
      green.
- [ ] Go tests, `scripts/check.sh` and frontend tests pass.

## Out of Scope

- Showing descendant/subagent transcript messages or their settled question forms in the root
  Agent Chat (only their pending forms surface, as today).
- Adding a local transcript, form or answer table/cache in ticketbox.
- Changing pending form field types, validation rules, custom-input semantics, conditional `when`
  logic or reply/dismiss API contracts.
- Changing opencode or its question tool behaviour.
- Redesigning other Agent Chat elements (messages, composer, Agents table).

## Further Notes

The two ticketbox tickets in the local ticket box (`201MA8ZHTEP7D4CJPB0PTS027TY` and
`201MA8Z87NFJGPMPKWYMWYM76F1`) map to this one ticketless spec and are both set done once verified.
