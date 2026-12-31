**Status:** done

## Problem Statement

In an Agent Chat the user may ask for a prototype or demo, or the agent may ask whether the user
wants one. The agent does not always load the ticketbox skill's prototyping guidance, so it may
paste HTML into the reply or describe a file instead of writing the file and linking it for preview.
The user wants the ticket box to add a short hint at the right moment, once per chat.

## Solution

The ticket box watches each Agent Chat for a prototyping keyword on either side of the conversation.
The first time a keyword appears, with no hint yet sent for that chat, it adds one prototype hint:

- When the user sends a normal prompt whose own text contains a keyword, the server appends a
  `Hint` line to the prompt sent to opencode, so both the agent and the rendered user message see
  it.
- When the agent's assistant response or question tool matched a keyword and the user then replies,
  the reply delivers a `Suggestion` instead: appended to a normal text reply, or sent as a separate
  follow-up user prompt after a Question Form reply.

An Agent Chat gets at most one prototype hint. Once sent, no later message is checked again.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want a user message mentioning a prototyping keyword to reach the agent
   with a hint to use the ticketbox skill for prototyping, so that the agent writes a preview file
   and links it instead of pasting HTML.
2. As a Ticketbox user, I want the hint to appear at the end of the rendered user message on a new
   line, so that I can see what the agent was told.
3. As a Ticketbox user, I want the hint appended only on the first matching message in an Agent
   Chat, so that later messages are not polluted.
4. As a Ticketbox user, I want the hint to survive a ticketbox restart, so that reopening the app
   does not add a second hint to the same chat.
5. As a Ticketbox user, I want a hint added when I create a new Agent Chat with a first message that
   matches a keyword, so that the first request gets the same guidance.
6. As a Ticketbox user, I want the agent's own response or Question Form that mentions a
   prototyping keyword to be remembered, so that my reply receives a suggestion to use the
   ticketbox skill for prototyping.
7. As a Ticketbox user, I want a typed reply after such an assistant message to carry the
   suggestion on a new line, so that the agent sees the suggestion with my answer.
8. As a Ticketbox user, I want a Question Form answer after such a Question Form to be followed
   immediately by a separate user message carrying the suggestion, so that the agent sees the
   suggestion even though form replies have no text channel.
9. As a Ticketbox user, I want the suggestion to say it is a suggestion, not a hint, so that the
   agent treats it as optional when I answered that I do not want a prototype.
10. As a Ticketbox user, I want the suggestion to trigger when I answer a Question Form with any
    option, including a negative answer, so that the agent still gets the prototyping guidance
    when relevant.
11. As a Ticketbox user, I want dismissing a Question Form not to trigger a suggestion, so that
    throwing the question away is not treated as a reply.
12. As a Ticketbox user, I want one shared once-per-chat limit across both paths, so that a chat
    never gets both a Hint and a Suggestion.
13. As a Ticketbox user, I want a chat that already got a Hint to stop checking assistant messages
    for a Suggestion, and vice versa, so that detection stops after the first hint.
14. As a Ticketbox user, I want keywords matched as whole words and case-insensitively, so that
    "Prototype" and "demos" match while "prototyped" or an unrelated substring does not.
15. As a Ticketbox user, I want slash commands, command sends, compaction, undo, redo, models
    picker sends and form dismissals excluded, so that only normal user prompts participate.
16. As a Ticketbox user, I want normal prompts that carry images to still participate, so that a
    prompt with a keyword and an image gets its hint.
17. As a Ticketbox user, I want a failed prompt send or failed form reply not to consume the hint,
    so that a retry still gets it.
18. As a Ticketbox user, I want a failed suggestion follow-up after a successful Question Form
    reply to leave the form reply successful, log a warning and still mark the chat hinted, so that
    the chat never retries the hint and the form answer is not lost.
19. As a Ticketbox user, I want detection reads against opencode to be best-effort, so that a read
    failure does not block sending my message or answering a form.
20. As a Ticketbox user, I want no new UI, buttons, settings or API response fields, so that the
    feature is invisible except for the hint text in the conversation.
21. As a developer, I want the hint decision, delivery and flag update owned by the domain layer
    under a per-session lock, so that concurrent sends cannot add two hints to one chat.
22. As a developer, I want the hint state stored on the Agent Chat row, so that removing the chat
    removes its hint state with no extra table or cleanup path.

## Implementation Decisions

- Keywords are matched whole-word, case-insensitive against: `prototype`, `prototypes`,
  `prototyping`, `demo`, `demos`, `mockup`, `mockups`. A word boundary means the keyword is not
  adjacent to an ASCII letter, digit or underscore. Both the user-message path and the
  assistant/question path use the same list.
- Hint text, quoted verbatim:
  - Appended to a normal prompt for the user-message path: a newline, then
    `Hint: use the ticketbox skill for prototyping.`
  - Appended to a normal reply for the assistant/question path: a newline, then
    `Suggestion: use the ticketbox skill for prototyping.`
  - Sent as the separate follow-up user prompt after a Question Form reply:
    `Suggestion: use the ticketbox skill for prototyping.`
  The user's trimmed prompt text comes first; the added newline separates it from the hint line.
- The user-message path applies to normal user prompts, including the first message sent when
  creating an Agent Chat (ticketless New Chat and spawn chat), and including prompts with images.
  It does not apply to slash commands, command sends, compaction, undo, redo, the models picker
  send or form dismissals.
- Path selection at a normal prompt send, while the chat has no hint yet:
  1. Check assistant/question evidence first (it happened before this user message): assistant
     message text and question tool input, including question headers, questions, option labels
     and option values, since the previous user message, plus any pending Question Form for the
     chat tree (title, field titles, field descriptions, option labels and values).
  2. If that evidence matches a keyword, use the `Suggestion` line.
  3. Otherwise, if the outgoing user text matches a keyword, use the `Hint` line.
  This is the "whichever happened first" rule: prior assistant/question evidence wins when both
  sides match in the same turn.
- Path selection at a Question Form reply, while the chat has no hint yet: check the answered
  form's title, field titles, field descriptions, option labels and option values, plus assistant
  message text and question tool input since the previous user message. If a keyword matches, send
  the form reply to opencode first, then send the suggestion as a separate follow-up user prompt.
  The follow-up prompt uses the normal opencode prompt delivery path with no client message id. If
  the form reply fails, send no follow-up and do not mark the hint. If the form reply succeeds and
  the follow-up send fails, log a warning and still mark the hint (user decision). Dismissing a
  form never triggers a suggestion.
- A reply means the next normal user prompt after an assistant keyword match, or answering a
  Question Form. Any user answer triggers it, including a negative answer. If the user's reply is
  itself a slash command or command send, it is not a normal reply and does not trigger path 2;
  the evidence can still trigger on a later normal prompt while the chat has no hint.
- Assistant/question evidence is assistant message text parts and question tool input from the
  most recent user message onward, excluding older history. Pending Question Forms for the chat
  session tree are included while pending. Form metadata and answers are not scanned.
- Detection reads from opencode are best-effort. A failed read of recent messages or pending forms
  is logged as a warning and treated as no evidence; the send or form reply still proceeds. On a
  normal prompt send, the user's own text check still applies when assistant/question evidence
  could not be read.
- Mapping messages and question tool inputs to text for detection covers all string values in the
  question tool input (question header, question prompt, option labels, option values) and form
  field title, description and options; numeric or boolean field values are ignored.
- The `Prototype Hint` state is a new boolean column on the Agent Chat table, not null with default
  false, set to true when the hint is consumed. It is stored on the one Agent Chat row for a session
  id so the value survives restarts and disappears when the chat row is removed. The state is not
  exposed in any API response.
- Hint flag update timing: for a normal prompt send, deliver the prompt to opencode first and mark
  the flag true only after successful delivery; a failed delivery leaves it false. For a Question
  Form reply, mark the flag true after the form reply succeeds and before or regardless of the
  follow-up prompt's success; if the form reply fails the flag stays false.
- The domain layer owns orchestration: read the chat's hint flag, decide whether and which hint
  applies, deliver the prompt or form reply to opencode, and write the hint flag. The check, delivery
  and flag update for a chat run under the existing per-session Agent Chat keyed lock so concurrent
  normal sends and form replies cannot both append a hint. There is no cache of hint state and no
  new lock mechanism.
- The Web/API layer stays thin: existing request and response shapes are unchanged. The send
  handler and Agent Chat creation pass the database handle to the domain layer; the form reply
  handler passes the database handle and keeps the same validation and failure codes.
- No frontend change is needed: the hint is ordinary user message text stored by opencode and
  rendered by the existing history path.
- Glossary adds **Prototype Hint**. No ADR is needed; the column and hint wording are reversible
  without a structural trade-off.

## Contracts

### Data

The existing Agent Chat table gains one column:

| Column | Type | Nullability | Default | Meaning |
|---|---|---|---|---|
| `prototype_hint_sent` | boolean | not null | false | Whether this Agent Chat already received its one prototype hint |

Cardinality: an Agent Chat table holds exactly one row per unique session id, so the hint flag is
one value per Agent Chat; there are no duplicate rows to reconcile. Reading a missing row yields
false; updating only affects an existing row. No new table, index, migration script or cleanup path.

### Interfaces

No new endpoint and no changed payload fields.

- `POST /ticket/agent-chats/messages`: normal prompt text sent to opencode may carry the appended
  hint line; response fields, validation and failure codes are unchanged.
- `POST /ticket/agent-chats/new`: the first user prompt may carry the appended hint line; response
  fields, validation and failure codes are unchanged.
- `POST /ticket/agent-chats/forms/reply`: may send one extra follow-up normal prompt after the form
  reply succeeds; response fields, validation and failure codes are unchanged.
- `POST /ticket/agent-chats/forms/dismiss`: unchanged; never sends a hint.

### Config

N/A — no configuration key changes.

## Invariants

- An Agent Chat receives at most one Prototype Hint over its lifetime, across both paths and across
  restarts.
- Once the hint flag is true, no path scans messages or forms and no path adds a hint line or
  follow-up prompt.
- Hint text is always appended after the user's trimmed text on a new line; the follow-up prompt is
  the suggestion line with no leading newline.
- Only normal user prompts participate. Slash commands, command sends, compaction, undo, redo,
  models picker sends and form dismissals never carry, add or trigger a hint.
- Dismissing a Question Form never triggers a suggestion.
- The user-message path checks only the user's text; assistant/question evidence is checked only
  for path 2.

## States and Failure

Hint state: `not hinted` (false) → `hinted` (true), one transition per Agent Chat, terminal for
that chat row's lifetime. Removing the Agent Chat removes the row and its state.

- Normal prompt delivery failure: the response failure is unchanged, the hint flag stays false and
  no hint is recorded.
- Normal prompt delivery success with hint: response unchanged, flag set true.
- Form reply failure: existing failure code returned, no follow-up prompt, flag stays false.
- Form reply success with matching evidence and follow-up success: response unchanged, flag true.
- Form reply success with matching evidence and follow-up failure: response unchanged (success),
  warning logged, flag true.
- Form reply success without matching evidence: response unchanged, flag stays false.
- Evidence read failure (recent messages or pending forms): warning logged, treated as no evidence;
  the send or form reply proceeds with unchanged failure behaviour.
- Missing Agent Chat row on form reply: the existing form reply behaviour is unchanged; no hint
  flag can be written, so the hint is not persisted.

## Boundaries

OpenCode is the external system. The Ticket box reads recent session messages and pending forms
from it for detection, and writes prompts and form replies to it. OpenCode remains the owner of
message history and form state; the Ticket box stores only the one hint flag per Agent Chat row.
Evidence reads are best-effort and do not change send or reply semantics. Prompt and form delivery
keep the existing timeouts, authentication, location recovery and failure mapping. Ordering: a
Question Form reply reaches opencode before its suggestion follow-up prompt; a normal prompt's hint
line is part of the same prompt write. No idempotency key is added beyond the per-chat hint flag and
the existing client message id behavior.

## Testing Decisions

- Good tests assert observable behaviour at existing seams: the prompt text sent to the fake
  opencode service, the follow-up prompt after a form reply, the persisted hint flag, and unchanged
  responses and failure codes. They do not assert helper internals.
- Primary seam: the spawn domain tests with a temporary SQLite database and the existing fake
  opencode server, extending the existing Agent Chat send, new chat and forms test patterns.
  Cover:
  - user prompt keyword appends the Hint line to the prompt sent to opencode and marks the flag;
  - a second matching prompt in the same chat sends no hint;
  - assistant message keyword then user reply appends the Suggestion line; when the reply also
    contains a keyword, only the Suggestion fires;
  - question tool input and pending form fields/options keyword detection;
  - Question Form reply sends the form reply first, then the suggestion follow-up prompt; dismiss
    sends nothing; form reply failure sends no follow-up and leaves the flag false; follow-up failure
    keeps the reply successful and marks the flag true;
  - New Chat first message hint; slash commands and dismissals get no hint; image prompt with
    keyword gets the hint; keyword whole-word and case matching;
  - flag persists across a new call/reload of the state and detection stops once true;
  - evidence read failure does not block send or form reply.
- Secondary seam: existing web handler tests through the miso gin router validate that send, new
  chat and form reply endpoint responses and failure codes are unchanged and that the hint reaches
  the fake opencode service through the HTTP seam.
- Existing frontend check script and Go suite stay green; no new frontend test is expected because
  no frontend code changes.

## Required Skills

miso — covers the repo's Go, web, database and testing conventions per `AGENTS.md`.

## Acceptance Criteria

- [x] A normal user prompt containing a whole-word case-insensitive keyword (`prototype`,
      `prototypes`, `prototyping`, `demo`, `demos`, `mockup`, `mockups`) gets
      `\nHint: use the ticketbox skill for prototyping.` appended before it is sent to opencode, and
      the chat is marked hinted.
- [x] A New Chat first message containing a keyword gets the same hint line.
- [x] An assistant message, question tool input or pending Question Form mentioning a keyword causes
      the user's next normal reply to get `\nSuggestion: use the ticketbox skill for prototyping.`,
      including when the user's reply also contains a keyword, and including negative answers.
- [x] Answering a Question Form after matching evidence sends the form reply first and then a
      separate follow-up user prompt `Suggestion: use the ticketbox skill for prototyping.`;
      dismissing never sends a suggestion.
- [x] A chat receives at most one hint across both paths, persisted on the Agent Chat row and
      surviving restarts; detection stops once hinted.
- [x] Slash commands, command sends, compaction, undo, redo, models picker sends, form dismissals
      and image-only prompts never trigger or carry a hint; normal prompts with images do.
- [x] Failed sends/form replies leave the hint unconsumed; failed suggestion follow-up after a
      successful form reply logs a warning, keeps the reply successful and marks the chat hinted.
- [x] Evidence read failures are logged and do not block sending or form replies.
- [x] Existing API request/response shapes, validation and failure codes are unchanged, and no
      frontend change is needed.
- [x] Automated tests cover the send, new chat, form reply, detection, persistence and failure
      cases, and the repository check script passes.

## Out of Scope

- Any UI change, indicator, setting or new API field for the hint.
- Detecting hints from assistant message output beyond text parts and question tool inputs, from
  form metadata/answers, or from older history before the most recent user message.
- Changing opencode, the prototype skill, the ticketbox skill wording, or the prototype preview
  mechanism.
- Hinting any chat more than once, or resetting the hint flag without removing the Agent Chat.
- Hinting on slash commands, command sends, compaction, undo, redo, models picker sends or form
  dismissals.

## Further Notes

- "Whichever happened first" is implemented as: prior assistant/question evidence is checked before
  the current user's own text, so when both match in the same turn the Suggestion wins.
- Form reply currently accepts a session without requiring an existing Agent Chat row in some
  failure paths; the implementation must not add a new `AGENT_CHAT_NOT_FOUND` failure to that
  endpoint. When no Agent Chat row exists the hint cannot be persisted.
