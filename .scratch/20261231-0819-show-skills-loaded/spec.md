**Status:** done

## Problem Statement

A user watching an Agent Chat cannot tell which skills its agent has loaded. The only sign is a
collapsed tool row inside the transcript, and after many turns the loaded skills are buried in
history. The user wants the current loaded-skill list visible under the input field in the desktop
Agent Chat, and cleared after compaction because compaction resets the agent's context.

## Solution

Show a single muted line under the Agent Chat input field, desktop layout only, listing the skill
ids the primary agent has successfully loaded since the last compaction. The line reads
`Skills: <id>, <id>` in first-loaded order, hides when there are no skills, and clears when a
compaction message is present after the skill loads. No backend, API, schema or config change.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want to see the skills my agent has loaded under the Agent Chat input field, so that I know what guidance the agent is following without expanding tool rows.
2. As a desktop user, I want each skill shown by its skill id, so that the list matches the skill names I use and pass in prompts.
3. As a desktop user, I want repeated loads of the same skill collapsed to one entry in first-loaded order, so that the line stays short and predictable.
4. As a desktop user, I want only completed skill loads of the primary agent shown, so that failed attempts, in-flight attempts and subagent internals do not claim the skill is loaded.
5. As a desktop user, I want the list cleared after `/compact` (and any other compaction) is executed, so that skills whose content is no longer in the agent's context stop being shown.
6. As a desktop user, I want the line hidden when no skill is loaded, so that the area under the input stays clean.
7. As a mobile/narrow user, I want the line not shown at all, so that the compact Agent Chat layout stays uncluttered.
8. As a desktop user, I want the line to show a `Skills:` label and comma-separated ids, with long lists cut by an ellipsis and the full text available as a tooltip, so that long lists never break the layout.
9. As a user, I want the list to refresh with the chat history on open, reload, stream refresh and loading older messages, so that it matches the loaded transcript.
10. As a user, I want each Agent Chat to show its own skill list derived from that chat's history, so that switching chats never leaks another chat's skills.
11. As a user with a reverted chat, I want reverted messages hidden from the transcript not to contribute skills, so that the list matches what the chat shows.
12. As a maintainer, I want the change limited to frontend markup, styles, rendering and pure logic tests, so that the backend contract stays untouched.

## Implementation Decisions

- The skills list is derived on the frontend from the loaded Agent Chat messages; nothing is stored or persisted separately, and no backend endpoint or message field changes.
- Source of truth: scan the displayed transcript messages in chronological order. On a compaction message, clear the collected list. On an assistant message, inspect its tool parts; take tool parts whose name is `skill`, status is `completed` and input `id` is a non-empty string (trimmed). Add each id once, keeping first-loaded order.
- Only the opened chat's primary agent messages count. Subagent sessions are not fetched, and running or failed skill tool calls are ignored.
- Any compaction message clears the list, whether it came from manual `/compact` or automatic compaction. No backend reason field is added.
- The displayed transcript is the source: messages hidden by an active Revert view do not contribute skills, and queued or pending-sent messages never contribute.
- Render a single line element (`#agent-chat-skills`) inside the Agent Chat composer, directly under the input area and above the footer, hidden by default and whenever the derived list is empty.
- Text format: `Skills: <id>, <id>, ...` with the label and ids in a muted, single-line row. Long text is truncated with an ellipsis; the full text is set as the element's tooltip and accessible title.
- Desktop layout only: the line renders only when the Agent Chat is in the desktop layout (the same narrow media query that governs the desktop split and footer context usage). It is hidden in the narrow/mobile dialog layout and re-rendered on breakpoint change.
- Rendering refreshes wherever the loaded chat messages or layout refresh: chat open/load, refresh event, loading older history, chat reset/switch, and narrow↔desktop breakpoint change.
- Pure view helper computes from the message list and desktop visibility, returning either no view or the text to display; the DOM renderer applies it to the line element. No HTML is injected from skill ids (text content only).
- No API, schema, config, migration or generated API doc change.

## Testing Decisions

- Tests assert user-observable behaviour through existing seams, not internal details. A good test pins the derived text/visibility for a transcript, and pins the markup/CSS contract for the row and desktop-only rule.
- Test seams, proposed for confirmation with the user:
  1. Existing pure frontend logic seam in the embedded frontend logic module: a helper that takes the displayed messages and narrow/desktop flag and returns the line view (text or none). Cover: skill ids from completed primary-agent skill tool calls in order and deduplicated; running, failed and non-skill tool parts ignored; empty or missing input ids ignored; repeated skill deduplicated; compaction clears earlier skills and later skills show after it; compaction with no later skill hides; narrow returns no view; empty returns no view; non-skill and malformed messages ignored.
  2. Existing embedded-frontend contract test seam: markup/CSS/VM checks confirm the line element exists under the composer input, is hidden by default, has muted single-line ellipsis styling, is hidden in the narrow media query, the renderer sets text/tooltip/hidden from the pure view, and the render call sites include message rendering, chat reset and breakpoint change.
  3. Existing repository check script (`./scripts/check.sh`): build, Go tests, embedded JS syntax, embedded input attributes, status tone contrast and all frontend tests pass.
  4. Browser verification against an isolated backend at desktop width and a 390x844 narrow viewport with a fake opencode SSE service: seed a chat with completed skill tool parts, verify the line shows `Skills: ...` on desktop and stays hidden on narrow; append a compaction message via refresh and verify the line clears; load a later skill and verify it appears; check long-list ellipsis/tooltip and no horizontal overflow or console errors.
- Existing Go tests remain the backend contract check; no backend change, so no new Go behaviour tests.

## Required Skills

- `miso` — required by repo `AGENTS.md`; this change is embedded static frontend only.
- `tdd` and `code-review` — the build loop, per the workflow.

## Acceptance Criteria

- [x] A desktop Agent Chat shows a muted single line under the input field reading `Skills: <id>, <id>` for the skills successfully loaded by its primary agent, deduplicated in first-loaded order.
- [x] Running, failed and non-skill tool calls, subagent loads, empty skill ids and malformed messages never appear in the list.
- [x] A compaction message clears the skills loaded before it; later completed skill loads appear after it; with no skills the line is hidden.
- [x] The line is hidden in the narrow/mobile layout, renders on open/refresh/load-older/reset and re-renders on breakpoint change, and long lists truncate with an ellipsis and full-text tooltip.
- [x] Reverted or hidden messages and queued/pending messages do not contribute skills.
- [x] No backend API, schema, config or generated API doc change; `./scripts/check.sh` passes and browser verification at desktop and 390x844 passes.
- [x] Pure-logic tests and embedded-frontend contract tests cover the behaviour above; the spec is closed out.

## Out of Scope

- Showing skills in the narrow/mobile layout, in the transcript cards, or anywhere outside the desktop Agent Chat composer.
- Collecting skills from subagent sessions or adding a backend-derived skills field.
- Forwarding opencode compaction reasons or changing how compaction cards render.
- Persisting the skill list separately, storing it on the server, or showing skills in the chat list.
- Backend API, schema, config, or chat send/command behaviour changes.

## Further Notes

- Ticket 201MB18HE4R8J3JR934HK7DEE7P with screenshot: red outline marks the empty strip under the Message input, above the footer stats row.
- User decisions from the grill: primary agent completed calls only; any compaction clears; desktop layout only (wide/split, hidden in narrow mobile layout, shown in desktop browser); label plus comma-separated ids.

## Contracts

### Data

No database table, column, index, payload field or config change. The skill list is ephemeral client
state derived from the existing Agent Chat message history: each message has a role (`user`,
`assistant`, `compaction`) and assistant messages carry tool parts with `name`, `status` and `input`.
No uniqueness rule is stored; deduplication happens in memory per transcript scan. There can be any
number of skill tool calls; the derived list holds each skill id once.

### Interfaces

No HTTP API or SSE message change. The frontend consumes the existing message history shape:
assistant tool parts with `name` `skill`, `status` `completed`, and `input.id` as the skill id, and
compaction messages whose role is `compaction`. The new DOM row is an observable UI interface: a
single line element hidden when empty or narrow, with text `Skills: <id>, <id>`, and a tooltip/title
carrying the full text.

### Config

No new configuration keys. Fixed presentation values: label `Skills:`, separator `, `, muted
single-line styling, ellipsis truncation with tooltip, and desktop layout only (same narrow
breakpoint as the existing Agent Chat layout).

## Invariants

- The list is derived only from the opened chat's displayed message history; switching chats never leaks another chat's skills.
- Only completed `skill` tool calls from the primary agent count; failed, running, non-skill and subagent calls never count.
- Skill ids are deduplicated; order is first-loaded order since the last compaction.
- Any compaction message clears all previously collected skills; skills loaded after it start a new list.
- The row is hidden when empty and hidden in the narrow/mobile layout; it never injects HTML from skill ids.
- No backend contract, schema or config change.

## States and failure

The row has two states: hidden (no skills, narrow layout, or chat not open) and visible with the
derived text. There is no loading state of its own: it follows the existing chat message loading,
error and refresh states. A failed history load leaves the existing chat error handling in charge
and does not invent skills. Compaction resets the collected list; later completed skill calls
rebuild it. Reverting hides messages at and after the boundary, so hidden messages stop contributing.

## Boundaries

- opencode Agent Chat message history is read-only input: the frontend reads existing mapped
  messages, never writes to opencode, and the backend mapping is unchanged. Ordering follows the
  message history order (oldest to newest) for the opened chat, with paging merging older messages
  before newer ones.
- No lock, cache or server orchestration: the pure frontend helper computes the view from the
  current message array on each render, and the DOM renderer applies it synchronously.
