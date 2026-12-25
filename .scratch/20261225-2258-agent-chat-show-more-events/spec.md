**Status:** done

## Problem Statement

When an Agent Chat is working, the ticketbox UI shows only user and assistant text, compaction summaries and question forms. OpenCode already reports tool calls in its session message parts and on its event stream, but ticketbox drops them. A user watching an Agent Chat cannot tell which commands, file reads or other tools the agent is running, whether a tool is still running or failed, or what it produced, unless they switch to the tmux terminal.

## Solution

Show OpenCode tool calls as collapsible rows inside the Agent Chat, interleaved in their original order with assistant text. Each row is collapsed by default and shows the tool name, a short summary of its key input and its status. Expanding a row shows the full input and the tool output or error. Rows appear live when a tool starts, change from running to completed or failed, and are also reconstructed when the chat history or an older page loads. The question tool keeps its existing settled form card and does not get a duplicate row. Only the chat's own OpenCode session contributes rows; events from subagent sessions are not shown.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want to see every OpenCode tool call made by the chat's session as a row in the chat, so that I can follow what the agent is doing without opening the tmux terminal.
2. As an Agent Chat user, I want tool rows shown inline in the original part order between assistant text blocks, so that the timeline reads in the order the agent produced it.
3. As an Agent Chat user, I want tool rows collapsed by default, so that a long agent run does not bury the assistant conversation in tool details.
4. As an Agent Chat user, I want each collapsed row to show the tool name, a short summary of its key input and its status, so that I can scan what ran without expanding every row.
5. As an Agent Chat user, I want expanding a row to show the full tool input and the tool output or error, so that I can inspect a command, a path, a pattern, an error or the result when I need it.
6. As an Agent Chat user, I want a running tool to appear as soon as it starts and then change to completed or failed with its result, so that live chat shows current activity.
7. As an Agent Chat user, I want expanded rows to stay expanded across live refreshes and older-page loads while I am looking at the chat, so that tool updates do not collapse what I am reading.
8. As an Agent Chat user, I want opening or revisiting a chat to reconstruct its historical tool rows from OpenCode's messages, so that tool activity is not lost after a browser reload or when scrolling to older messages.
9. As an Agent Chat user, I want failed tools to show a failed status and their error text when expanded, so that I can see where the agent hit a problem.
10. As an Agent Chat user, I want a tool output that OpenCode marks truncated to carry a compact truncated note, so that I know the output is incomplete without ticketbox adding its own truncation.
11. As an Agent Chat user, I want the question tool to keep its existing answered/dismissed form card and not also appear as a tool row, so that questions are not duplicated.
12. As an Agent Chat user, I want only the chat's own OpenCode session's tool calls shown, not the internal activity of its subagent sessions, so that the chat stays focused on its own timeline.
13. As an Agent Chat user, I want a `subagent` tool call made by the chat itself to appear as its own row, so that I can see that the agent delegated work and how it turned out.
14. As an Agent Chat user, I want assistant messages that contain only tool calls (no text) to still appear, so that tool-only steps are not invisible.
15. As an Agent Chat user, I want tool activity not to change the Agent Chat unread indicator, so that unread behavior stays governed by completed assistant text and created forms.
16. As an Agent Chat user, I want all existing Agent Chat behavior preserved - text streaming, markdown and images, compaction cards, question forms, queued and cancelled messages, suggestions, scrolling, paging and mobile layout - so that adding tool rows does not regress the chat.
17. As a ticketbox developer, I want the message API to stay backward compatible by keeping the existing assistant text field while adding ordered parts, so that existing consumers and tests keep working.
18. As a ticketbox developer, I want live tool updates to reuse the existing refresh event and snapshot load instead of introducing a second live state machine, so that history and live views converge on the same OpenCode snapshot.
19. As a ticketbox developer, I want tool parts and tool events normalized at the backend boundary with tests over fake OpenCode servers, so that frontend code handles one stable shape.
20. As a ticketbox frontend developer, I want pure formatting and state helpers exported from the shared frontend logic with Node tests, so that summary rules and toggle merging are verified without a browser.

## Implementation Decisions

- **Message timeline shape.** Assistant messages returned by the Agent Chat messages API carry an ordered `parts` array in OpenCode content order. `parts` contains text parts and normalized tool parts; reasoning, system and other non-tool parts are omitted. The existing assistant `text`, `images`, `createdAt` and role fields stay unchanged, with `text` still the non-blank text parts joined by two newlines.
- **Assistant message inclusion.** An assistant message is included when it has at least one non-blank text part, at least one settled question form, or at least one tool part other than the question tool. An assistant message with only reasoning stays omitted.
- **Question tool.** The `question` tool part is not emitted in `parts`; it continues to produce the existing settled form card. If a message has a question part and no other content, it is included through the settled form path as today.
- **Tool part normalization.** Each non-question tool part becomes a tool part with: its OpenCode part id, tool name, normalized status, status label, input object, output string, error string, truncated flag and creation time. Status mapping: `pending` and `running` become `running`; `completed` becomes `completed`; `error` becomes `failed`; any other or absent status becomes `running`. The normalized status maps to a display label: `running` becomes `Running`, `completed` becomes `Completed` and `failed` becomes `Failed`. Input defaults to an empty object when absent or not a JSON object. Output is the text content entries from the tool state joined with two newlines; non-text content entries are ignored. Error text comes from the tool state's error message, falling back to empty. Truncated comes from the tool state's metadata truncated flag, defaulting to false. A tool part with a blank id or blank name is ignored, and a duplicate tool part id within one message is skipped so the first tool part wins. A malformed state never fails the whole messages request; the part degrades to safe defaults.
- **Tool row summary rules.** The frontend derives the collapsed summary from the tool name and input: `shell` uses the first line of `command`; `read`, `write` and `edit` use `path`; `glob` and `grep` use `pattern` (with `path` when present), falling back to `path` when `pattern` is absent; `webfetch` uses `url`; `subagent` uses `description` when present, otherwise `agent`; `skill` uses `id`; any other tool uses the first non-empty string value in the input object when present, otherwise no summary. Long summaries are shortened for display with the full summary in the tooltip and the full input still visible on expand.
- **Live tool updates.** The OpenCode event subscriber already receives each tool lifecycle event with the OpenCode session id. Tool events that change displayed existence or status - `session.tool.called`, `session.tool.success`, `session.tool.failed` and `session.tool.durable` - trigger the existing Agent Chat refresh notification for the root chat after the existing observe/root check. Events from child or subagent sessions are ignored because they do not observe as a root Agent Chat. No new ticketbox SSE event type is added; the existing `refresh` event causes the frontend to reload and merge the OpenCode snapshot. `session.tool.progress` and input-delta events continue to only observe the chat and do not refresh.
- **Refresh while tools run.** Because the refresh snapshot is authoritative, a running tool part appears from the snapshot after `session.tool.called`, and the completed or failed part replaces it after `success` or `failed`. Reconnect refresh behavior is unchanged.
- **Frontend rendering.** For assistant messages with `parts`, render text parts and tool rows in order inside the existing assistant message. Each tool row is a button header with `aria-expanded` and a rotating chevron plus an expandable detail region: input is pretty-printed JSON in a preformatted block, output is preformatted text, error is preformatted text, and a truncated note is shown when flagged. Each tool row header shows the tool name, the full summary as its `title` tooltip, and the status label from `statusLabel` when present, falling back to the raw `status` value, while `data-status` keeps the normalized status for styling. Text parts keep the existing sanitized markdown rendering. Tool data is rendered as text, not raw HTML. When `parts` is absent or empty, fall back to the existing `text` rendering.
- **Expanded state.** The frontend remembers which tool rows the user expanded in page state, keyed by Agent Chat session id, message id and tool part id. Toggle state survives snapshot refreshes, live updates, older-page merges and list re-renders while the page is open; it resets on a full browser reload. Rows start collapsed.
- **Interleaving with existing structures.** Settled form cards, pending forms, queued messages, pending sends, images and compaction cards keep their existing order and rendering. Tool rows are only inside assistant messages. Message anchors and older-page/scroll restoration continue to key by message id; tool row controls do not introduce separate message anchors.
- **Unread and suggestions.** Tool events do not mark a chat unread. Suggestions and text-delta reconciliation continue to use the assistant `text` field; tool rows never contribute to suggestion matching.
- **Orchestration ownership.** The messages read path owns snapshot mapping from OpenCode to the Agent Chat message contract; it is stateless, takes no lock and writes no database rows. The OpenCode event subscriber owns deciding which tool events refresh a root chat; it writes only the existing observe/refresh path. The frontend owns display, summary formatting, expansion state and merge/render order. No new database table or cache is introduced.

## Testing Decisions

- Good tests assert observable behavior at existing seams: OpenCode message/event input in, Agent Chat API or SSE notification out; rendered DOM and pure frontend logic output from message data. They do not assert private helper structure.
- Backend message mapping tests extend the existing fake OpenCode HTTP tests for the messages endpoint: interleaved text/tool order, text-only compatibility, tool-only inclusion, reasoning-only omission, question exclusion, statuses (pending/running/completed/error/unknown), output joining, error mapping, truncated metadata, missing/malformed input/state and ignored malformed tool parts.
- Backend event tests extend the existing fake OpenCode SSE tests: tool lifecycle events deliver `refresh` for the root session, child/subagent-session tool events do not notify, progress/input-delta events do not refresh, and unread state is unchanged.
- Web handler tests extend the existing Agent Chat messages response tests to assert the JSON contract for `parts` and preserved existing fields.
- Frontend tests extend the shared Node frontend test file for pure logic: message normalization preserves ordered parts, summary formatting per tool name and fallback, expanded toggle state persistence across merge/re-render, and fallback text rendering. DOM harness tests cover collapsible rows, header/status/summary, expanded input/output/error/truncated, click toggle, interleaved order and preserved toggles across refresh.
- Run the repo's existing check script as the final gate; it covers Go tests, frontend Node tests, embedded frontend syntax, input attributes and status tone contrast.

## Required Skills

None — `AGENTS.md` already requires `miso` at the start of every ticketbox task; the lane adds `tdd` and `code-review`.

## Acceptance Criteria

- [x] The Agent Chat messages API returns assistant `parts` in original order with text and normalized non-question tool parts, keeps existing text/images/forms fields, includes tool-only assistant messages and still omits reasoning-only messages.
- [x] Tool parts carry id, name, status (`running`, `completed`, `failed`), input object, output text, error text, truncated flag and creation time with the mapping and defaults above; question parts remain settled forms only.
- [x] OpenCode tool lifecycle events for a root Agent Chat trigger a refresh notification, child/subagent events are ignored, progress/input-delta events do not refresh, and unread behavior is unchanged.
- [x] Assistant messages render text and tool rows in part order; each row is collapsed by default with a tool name, input summary and status, and expands to show full input, output or error and a truncated note when flagged.
- [x] A tool row appears as running when called and updates to completed or failed in place; history and older pages reconstruct the same rows; expanded toggles survive refreshes and re-renders while the chat is open.
- [x] Existing Agent Chat behavior stays intact: text streaming, markdown/images, compaction, question forms, queued/cancelled messages, suggestions, scrolling/paging and mobile layout.
- [x] Backend and frontend tests cover the new behavior at existing seams, and the repo check script passes.

## Out of Scope

- Showing model reasoning/thinking text.
- Showing step, execution, usage, inbox or other lifecycle events as rows.
- Showing internal tool events or messages from subagent sessions; only the root chat's tool parts appear.
- Duplicate tool rows for the question tool.
- Changing unread counts, unread indicators or notification behavior.
- Persisting expanded row state across full browser reloads or on the server.
- Database schema changes or storing tool history in ticketbox; history stays read on demand from OpenCode.
- Adding a new ticketbox SSE event type or streaming tool input deltas into the browser.
- Client-side or server-side truncation of tool input/output beyond OpenCode's own metadata flag.

## Further Notes

The OpenCode events consumed for this feature were verified against the live local OpenCode service: `session.tool.called`, `session.tool.success`, `session.tool.failed` carry the OpenCode session id, assistant message id and tool id; `success` carries content text, `failed` carries an error message, and tool message parts carry state with status, input, content, metadata and error. Tool rows are read from OpenCode's message snapshot on load and refreshed on tool state changes, so a missed live event is recovered by the next snapshot load or reconnect refresh.

## Contracts

### Data

No SQLite table, column or migration changes. The contract is the JSON message payload returned by the Agent Chat messages API.

Agent Chat message (existing fields unchanged):

| Field | Type | Presence | Rule |
|---|---|---|---|
| `id` | string | all messages | OpenCode message id; one message per id in a page |
| `role` | string | all messages | `user`, `assistant` or `compaction` |
| `text` | string | all messages | Assistant text is non-blank text parts joined by `\n\n` |
| `createdAt` | int64 | all messages | OpenCode message creation time in milliseconds |
| `images` | array | all messages | Existing image metadata array; never null in JSON |
| `parts` | array | assistant messages | Ordered timeline parts; omitted or empty for non-assistant messages. Text and tool entries as below |

Assistant `parts` union:

| Part | Field | Type | Presence | Rule |
|---|---|---|---|---|
| text | `type` | string | always | `text` |
| text | `text` | string | always | Non-blank OpenCode text part content |
| tool | `type` | string | always | `tool` |
| tool | `id` | string | always | OpenCode content part id; non-blank. One part per id within a message |
| tool | `name` | string | always | OpenCode tool name; non-blank |
| tool | `status` | string | always | `running`, `completed` or `failed` |
| tool | `statusLabel` | string | always | Display label for the normalized status: `Running`, `Completed` or `Failed` |
| tool | `input` | object | always | OpenCode tool input; `{}` when absent, null or not a JSON object |
| tool | `output` | string | always | Text content entries joined by `\n\n`; `""` when none |
| tool | `error` | string | always | Error message text for failed tools; `""` when none |
| tool | `truncated` | boolean | always | OpenCode metadata truncation flag; `false` when absent or malformed |
| tool | `createdAt` | int64 | always | OpenCode part creation time in milliseconds; `0` when absent |

Cardinality: an OpenCode session can have many message pages, and a page carries each OpenCode message once. Each OpenCode message has one row; each assistant message has many ordered parts; each tool part id appears at most once per assistant message. The frontend key includes session, message and part id because the same tool id is not assumed unique across messages. A chat session has one root OpenCode session; subagent sessions are many but contribute nothing.

### Interfaces

`GET /ticket/agent-chats/messages` keeps its request parameters (`sessionId`, `cursor`) and existing response envelope and failure codes. Response data adds `parts` to assistant messages in `messages` as specified under Data. `queuedMessages`, `pendingForms`, `settledForms`, `nextCursor`, `maxImages` are unchanged.

Existing failure codes and degradation stay unchanged:
- `VALIDATION_FAILED` for a blank session id.
- `AGENT_CHAT_NOT_FOUND` for an unknown Agent Chat.
- `AGENT_SERVICE_UNAVAILABLE` when the OpenCode service is unavailable or rejects authentication.
- `AGENT_SESSION_NOT_FOUND` when OpenCode reports the session missing.
- `AGENT_CHAT_FAILED` for an OpenCode message request/decode failure or broken cursor page chain.

`GET /ticket/events` keeps the existing `agent-chat` event frames: `delta` and `refresh` only. Tool lifecycle activity sends no new event type and no new field; it triggers `refresh` for the root Agent Chat session.

OpenCode event mapping:

| OpenCode event | Action |
|---|---|
| `session.tool.called` | Observe session; if it is a root Agent Chat, notify refresh |
| `session.tool.success` | Observe session; if it is a root Agent Chat, notify refresh |
| `session.tool.failed` | Observe session; if it is a root Agent Chat, notify refresh |
| `session.tool.durable` | Observe session; if it is a root Agent Chat, notify refresh |
| `session.tool.progress`, `session.tool.input.started`, `session.tool.input.delta`, `session.tool.input.ended` | Observe session only; no refresh |

Root-session check: an event whose session id is a child/subagent session does not observe as a root Agent Chat and is ignored. A `subagent` tool call made in the root session is a tool message part of the root session and appears as a row; events carrying the child session id do not.

### Config

N/A — no new configuration key, default or knob.

## Invariants

- `text` on assistant messages remains the exact non-blank text parts joined by `\n\n`; existing suggestion matching, queued-message reconciliation and unread marking depend on it.
- Tool parts appear only in `parts`; `question` tool parts never appear in `parts` and continue to produce settled forms only.
- Reasoning, system messages and other non-tool content parts never reach the API or the UI as rows.
- Part order in `parts` is the OpenCode content order; rendering never sorts or groups parts differently.
- Tool display state is derived from the OpenCode snapshot; live tool updates use the same snapshot mapping. A refresh cannot produce a row shape that history does not.
- Expanded row state is never written to the server or database; a toggle changes only page-local UI state.
- Tool activity never marks a chat unread and never contributes to suggestions.
- Existing unread, suggestions, images, forms, compaction and message pagination contracts remain unchanged.
- A malformed tool part degrades safely and never fails the whole messages request.

## States and failure

Tool display states are `running`, `completed` and `failed`; a tool part enters the API in one of these states. `running` can become `completed` or `failed`; `completed` and `failed` are terminal for the tool part's snapshot state, though a later OpenCode snapshot or event can replace the row if the tool changes. The OpenCode snapshot is authoritative; ticketbox stores no tool state.

Failure behavior follows the existing Agent Chat mechanisms: an unreachable OpenCode service returns `AGENT_SERVICE_UNAVAILABLE` for messages; an unreachable event stream reconnects with the existing backoff and refreshes every Agent Chat on reconnect; a missed tool event is recovered by the next snapshot load or reconnect refresh. Malformed tool input/state/metadata/missing id or name degrades as specified under Implementation Decisions and never returns an error. Tool output that OpenCode marks truncated is shown as returned with a note; no additional truncation failure exists. Expanded toggle state survives successful snapshot refreshes; a failed load keeps the existing error row and retry behavior.

## Boundaries

- **OpenCode message API**: ticketbox reads session messages read-only for the selected page/cursor; OpenCode owns message and part order, ids, statuses, input/output content and metadata. Ticketbox never writes tool data to OpenCode for this feature. No idempotency key is needed for reads; page order is OpenCode's order. If OpenCode is unavailable, the existing messages request error behavior applies and the frontend shows the existing load error with retry.
- **OpenCode event stream**: ticketbox subscribes read-only to the existing shared event stream; OpenCode emits events best-effort and ticketbox does not replay them. Ticketbox maps root-session tool lifecycle events to the existing refresh notification; event ordering relative to the snapshot is resolved by reloading the snapshot after each refresh. If the stream is down, message loading and history still work; reconnect triggers the existing refresh of all chats.
- **Agent Chat browser**: ticketbox backend serves the snapshot and existing SSE frames; the browser owns rendering, summary formatting and page-local expanded state. No cross-system write, lock or cache exists.
