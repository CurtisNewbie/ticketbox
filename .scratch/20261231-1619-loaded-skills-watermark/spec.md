**Status:** done

## Problem Statement

After the loaded-skills tail change, an Agent Chat can stop showing skills that its agent loaded. A `skill` tool call completes inside the newest assistant message while that message is still streaming. The tail records the message as the watermark while the call is still running, so the completed call is never counted. Later tails scan only messages after the watermark and the skill stays missing for the under-composer `Skills:` row even though opencode reports the call as completed. Loading skills immediately after opening an attached Agent Chat therefore looks broken.

## Solution

Keep the existing persisted Loaded Skills model, but let each incremental tail re-read the watermark message itself as well as newer messages. A skill tool call that completes after the watermark first landed on its message appears on the next tail. Deduplication keeps repeated scans harmless, preserving first-loaded order. A completed skill is visible while its assistant message is still streaming, without waiting for the message to finish.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user watching an Agent Chat, I want a loaded skill to appear under the composer as soon as its skill tool call completes, so that I can see the agent loaded it without waiting for the message to finish.
2. As a Ticketbox user reopening an attached Agent Chat, I want previously completed skill calls on the current watermark message to count, so that the `Skills:` row does not stay empty after the bug's first scan.
3. As a Ticketbox user whose agent loads several skills in one message, I want them listed once in first-loaded order, so that re-reading the same message does not duplicate or reorder entries.
4. As a Ticketbox user who runs `/compact`, I want compaction to keep clearing earlier skills, so that the fix does not resurrect skills from before the summary.
5. As a Ticketbox user who reverts messages, I want revert-hidden messages still excluded and a revert boundary change still rebuilding the list, so that the fix keeps the revert rules intact.
6. As a Ticketbox user with several Agent Chats, I want each chat's skill tail isolated to its own session and watermark, so that rescanning one chat does not alter another.
7. As a Ticketbox user whose opencode service fails during a tail, I want the previously persisted skills retained, so that the fix does not regress failure handling.
8. As a Ticketbox developer, I want a regression test at the Agent Chat skills tail seam, so that a running-to-completed skill call inside a watermarked message cannot silently disappear again.

## Implementation Decisions

- Persisted `loaded_skills`, `skills_watermark`, and `skills_revert_boundary` stay unchanged; no schema, API, or config shape changes.
- Incremental scanning starts from the watermark message itself, not the next message. The reducer deduplicates skill ids already in the persisted list, so re-applying the watermark message is idempotent and preserves first-loaded order.
- The watermark continues to point at the newest visible, non-pending message. A message stays rescanable while it is the watermark; once a newer message becomes the watermark, the old message is behind it as before.
- A completed skill tool call on the watermark message is applied immediately even when the assistant message is still streaming. Running, failed, blank, and non-skill tool parts remain ignored.
- Compaction resets and active revert boundary handling keep the existing behaviour. Revert-hidden messages remain excluded; a changed active boundary still rebuilds from history.
- Tail triggers stay unchanged: Agent Chat entry reads, matching opencode SSE events, and the periodic checker sweep. The existing per-session tail coordination and refresh notification stay in place.
- Agent Chat entry responses keep returning `loadedSkills` as an always-present string array; the frontend keeps rendering server state only.

## Testing Decisions

- A good test drives the tail's public behaviour against a fake opencode message-page server and temporary SQLite, not private reducer helpers. It asserts persisted Loaded Skills and the Agent Chat entry response.
- Regression seam: the Agent Chat skills tail seam. First tail sees the newest assistant message with a completed and a running skill tool call; the persisted list contains only the completed skill and the watermark is that message. A second tail sees the same message with the running skill now completed; the persisted list includes both skills once in first-loaded order and the entry response carries both.
- Cover idempotent repeat scanning of the watermark message, deduplication and first-loaded order, compaction reset, and existing revert/boundary cases at the same seam. Prior art: the existing Agent Chat skills tail tests using fake opencode pages and temporary SQLite.
- Run focused spawn tests during implementation and the repository's full check as the final gate.

## Required Skills

None — the repository's AGENTS.md already requires `miso` for every task. Workflow skills `tdd` and `code-review` are owned by the dev-flow lane.

## Acceptance Criteria

- [x] A skill tool call that completes inside the current watermark message is present in `loadedSkills` after the next tail.
- [x] A skill tool call completed while its assistant message is still streaming appears without waiting for the message to finish.
- [x] Repeated tails over the same watermark message do not duplicate skills and keep first-loaded order.
- [x] Compaction clearing, revert-hidden exclusion, revert-boundary rebuild, failure retention, and per-session isolation stay as before.
- [x] The Agent Chat entry response returns the updated `loadedSkills` array.
- [x] The regression test fails on the current code and passes after the fix; focused spawn tests and the repository's final check pass.

## Out of Scope

- Frontend layout, row placement, ellipsis, tooltip, or narrow-layout visibility changes.
- New endpoints, schema changes, config keys, or sweep interval changes.
- Counting skill tool calls on user messages, failed or running tool calls, or non-skill tools.
- Changes to opencode's message-page API or session revert API.

## Further Notes

The shipped `loaded-skills-tail` spec stays frozen; this change lives in its own record. The regression was introduced when the persisted tail replaced the old frontend transcript scanner.

## Contracts

### Data

| Column | Type | Nullability / default | Meaning |
|---|---|---|---|
| `agent_chat.loaded_skills` | JSON string | not null, default `'[]'` | Ordered unique skill ids persisted for one Agent Chat; always serialized as a JSON array. |
| `agent_chat.skills_watermark` | string | empty string default | Id of the newest visible non-pending message included in the last successful scan. |
| `agent_chat.skills_revert_boundary` | string | empty string default | Active revert message id at the last successful scan; empty when no revert is active. |

Cardinality: one persisted skill state per Agent Chat row. `session_id` identifies that row; the message reads and updates one row. Skill ids inside `loaded_skills` are unique and ordered by first completed load since the latest compaction.

### Interfaces

No new or changed public interface. `GET /ticket/agent-chats/entry` keeps returning `loadedSkills` as a string array, always present and `[]` when empty. OpenCode message pages remain read-only input; the tail does not write to opencode.

### Config

N/A — no new or changed configuration.

## Invariants

- Loaded Skills contains only skill ids from completed `skill` tool calls on visible assistant messages since the latest visible compaction.
- Repeated scans of the same or overlapping message window never duplicate a skill id or reorder first-loaded entries.
- Pending, running, failed, blank, and non-skill tool calls never contribute.
- A failed scan or failed opencode read leaves the previously persisted state unchanged.
- Revert-hidden messages never contribute; changing the active revert boundary rebuilds from visible history.

## States and failure

The tail is coordinated per session by the existing in-process flight; no database lock or cache is added. Order: read the Agent Chat state, read opencode session and message pages, compute the next state, update the Agent Chat row, then notify refresh when skills changed. On opencode unavailability, page errors, invalid revert boundary, or page-loop detection, the previous state is retained and no refresh change is recorded. The watermark advances only to the newest visible non-pending message; re-reading the watermark message covers in-place tool completion.

## Boundaries

- Opencode: ticketbox reads session revert state and message pages; opencode is the source of truth for message content and tool status. No idempotency key is needed because reads are only used to derive local state; ordering of message pages is preserved. When opencode is down, the last persisted Loaded Skills remain.
- Ticketbox database: the Agent Chat skills tail is the sole writer of the three skill-state columns; readers are the Agent Chat entry and list enrichment paths.
