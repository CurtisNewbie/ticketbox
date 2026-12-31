**Status:** done

## Problem Statement

The shipped loaded-skills line derives skills from the Agent Chat messages currently loaded in the
browser. The newest message page can omit earlier skill tool calls: the current worker chat's newest
page holds 41 messages with no skill parts and a non-null older cursor, while an older page holds a
completed `browse:browse` skill call. Closing the chat, reloading, restarting the app, detaching or
re-attaching a home/tmux attachment, or an unattached-then-attached session also leaves detection
dependent on which transcript pages the browser loaded. Skills must be detected by tailing the
opencode message history server-side and persisting progress so later loads resume from the saved
watermark.

## Solution

Persist a per-Agent-Chat loaded-skills state and message watermark on the `agent_chat` row. A
server-side tail scans opencode message pages newer than the watermark (or rebuilds from the latest
compaction when there is no usable watermark, when the revert boundary changes, or when history no
longer contains the watermark), applies completed primary-agent skill calls and compaction clearing,
and stores the updated ordered skill ids. Existing opencode SSE refresh events trigger the tail,
a periodic safety sweep runs about every 30 seconds, and opening/attaching a chat catches up before
returning its entry. The frontend renders the persisted `loadedSkills` from the Agent Chat entry
instead of scanning displayed messages.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want the loaded-skills line to show skills whose tool calls are older than the newest transcript page, so that a long chat does not hide skills.
2. As a desktop user, I want loaded skills to stay correct after closing the chat, exiting or restarting the app, and reopening it, so that I do not lose visibility.
3. As a desktop user, I want detached and later re-attached home/tmux attached chats to keep their loaded skills, so that detach does not reset what I see.
4. As a desktop user, I want a session that was unattached and already loaded a skill to show that skill after attaching it, so that pre-attach skill loads are recovered from opencode history up to the latest compaction.
5. As a desktop user, I want a compaction that happened while the chat was closed or unattached to clear earlier skills when the chat next catches up, so that the line matches current agent context.
6. As a desktop user, I want skills loaded after a compaction to appear in first-loaded order without duplicates, so that the line stays predictable.
7. As a desktop user, I want reverted messages to stop contributing skills and restored revert messages to contribute again, so that the line matches the visible transcript.
8. As a desktop user, I want background updates while the chat is closed to be picked up without constantly polling opencode, so that updates stay timely and the app stays light.
9. As a desktop user, I want a failed opencode read to keep the last persisted skill list, so that a transient outage does not blank the line.
10. As a desktop user, I want the line hidden when the persisted list is empty or in the narrow layout, with the existing muted single-line ellipsis and full-text tooltip on desktop.
11. As a user removing an Agent Chat, I want its persisted skill state removed with the row; if the same opencode session is attached again, its skills rebuild from history.
12. As a maintainer, I want one server-side reducer and one persisted state per Agent Chat, with no workspace-derived skill scanning left in the frontend, so that UI loading never decides detection.

## Implementation Decisions

- Add three persisted columns to `agent_chat` through the GORM model and AutoMigrate:
  - `loaded_skills` JSON string array, not null, default `'[]'`: ordered unique skill ids loaded since the last compaction, after revert filtering.
  - `skills_watermark` text not null default `''`: id of the newest opencode message reflected in `loaded_skills`.
  - `skills_revert_boundary` text not null default `''`: active revert boundary message id used to compute `loaded_skills`, empty when no revert is active.
- A new spawn-domain tail module owns the scan, pure skill reducer, persistence and single-flight per-session coordination. It reuses existing opencode message-page fetching and Agent Chat message mapping so compaction role, assistant tool parts, `name`, `status` and `input.id` follow the displayed transcript contract.
- Skill rule: on a mapped compaction message, clear the collected list; on an assistant message, take tool parts with name `skill`, status `completed` and trimmed non-empty `input.id`, adding each id once in first-loaded order. Running, failed, non-skill, malformed and subagent-session calls never count. Queued and pending messages never count.
- Revert rule: messages hidden by the active revert boundary never contribute; messages at and after the boundary are skipped. If the active revert boundary differs from `skills_revert_boundary`, rebuild from history under the new boundary. While a revert hides newer messages, do not advance the watermark across them, so clearing or moving the revert can reprocess them.
- Incremental tail: walk newest pages older until reaching `skills_watermark` or a compaction. Messages newer than the watermark are processed chronologically after the persisted list; a compaction in that range clears the list and only later skill calls remain. Stop when a full rebuild finds the newest compaction because older messages cannot contribute.
- Rebuild/fallback: when the row has no watermark, the watermark message is no longer found, or the revert boundary changed, rebuild from the newest pages back to the newest compaction (or oldest history when there is no compaction). Existing rows with empty columns therefore rebuild on first tail. Page traversal carries the existing loop guard and stops on repeated cursors.
- Atomic persistence: update `loaded_skills`, `skills_watermark` and `skills_revert_boundary` together for a session. Concurrent entry catch-up, SSE-triggered tail and periodic sweep for the same session serialize through one single-flight/coalescing guard; a later trigger reruns after the current scan if history moved.
- Triggers:
  - `GetAgentChatEntry` catches up that chat before returning, best-effort. A tail failure retains the persisted state and does not fail the entry.
  - Existing opencode SSE refresh handling tails the resolved root Agent Chat before emitting its existing refresh notification, for events already mapped to a root chat. Failure still emits the existing refresh.
  - A periodic safety sweep runs about every 30 seconds from the existing checker lifecycle, with an immediate startup pass, over listed Agent Chat rows. It tails each row, and emits the existing Agent Chat refresh event when the displayed skill list changes. Safe against opencode unavailable.
  - Attaching a new session creates its `agent_chat` row with defaults; catch-up on attach/open rebuilds from history through the latest compaction. Never-attached opencode sessions are not background-scanned.
- Removing an Agent Chat deletes its row and therefore its skill state; nothing extra is stored separately by session id.
- API/UI contract: add `loadedSkills` (string array, always non-null, empty when none) to `AgentChatEntry`. The embedded frontend reads `openedAgentChatEntry.loadedSkills`, formats the same `Skills: id, id` line through a pure view helper, and refreshes it when the opened entry loads/clears, on chat reset/close and on breakpoint change. The old frontend message-history skill scanner is removed. Narrow layout still hides the row through the existing CSS and renderer rule; long text still truncates with ellipsis and full-text title/aria-label.
- Update `GLOSSARY.md` **Loaded Skills** to say the list is server-derived and persisted per Agent Chat with a message watermark, so it survives chat close, restart, detach/attach and later attach catch-up.
- Regenerate misoapi output and `doc/api.md` if the `AgentChatEntry` field changes generated docs.
- No config keys or new endpoints; no separate storage table.

## Testing Decisions

- Tests assert user-observable behavior through existing Go and frontend seams, not private helpers. A good test fails if tailing is removed, if the watermark is ignored, or if the frontend starts scanning displayed messages again.
- Proposed seams for confirmation:
  1. Existing spawn-domain seam with fake opencode HTTP server and temporary SQLite: pure reducer rules; incremental tail stops at watermark and persists new skills; skill on an older page appears without loading transcript; compaction after watermark clears; compaction while closed clears; no watermark/missing watermark rebuilds; revert boundary change rebuilds and hidden messages do not count; clearing revert restores hidden skill calls; failed opencode read retains persisted state; concurrent triggers serialize.
  2. Existing SSE subscriber/checker seam: opencode tool/execution refresh event tails the root chat before refresh notification; checker startup/periodic sweep tails listed Agent Chats and notifies only when skills change; unattached sessions are ignored.
  3. Existing web handler seam: `GET /ticket/agent-chats/entry` returns persisted `loadedSkills` (always non-null) after catch-up; misoapi drift check passes.
  4. Existing pure frontend logic and embedded-frontend contract seams: `agentChatSkillsView` formats server-supplied ids, ignores malformed values, hides on empty/narrow and truncates long text via CSS; renderer reads `openedAgentChatEntry.loadedSkills`, clears on reset/close, and refreshes on entry load and breakpoint change; markup/CSS still place the row under the composer input.
  5. Existing repository check script (`./scripts/check.sh`) and isolated browser verification with a fake opencode history where the skill call sits on an older message page: line shows immediately on open, compaction clears, later load appears, app/backend restart retains state, attach of an already-skilled session shows the skill, narrow hides, no overflow or console errors.
- Existing Go tests stay the contract for unaffected Agent Chat paging, revert, footer and status behavior.

## Required Skills

- `miso` — required by repo `AGENTS.md`; GORM model/AutoMigrate columns, dbquery conventions, web DTO/misoapi generation and tests.
- `tdd` and `code-review` — implementation loop and two-axis review before handover.

## Acceptance Criteria

- [x] A skill tool call on an older message page shows in the desktop Agent Chat skills line without loading older transcript pages.
- [x] Persisted `loaded_skills`, watermark and revert boundary live on the `agent_chat` row and survive chat close, app restart, and home/tmux detach/reattach.
- [x] First attach of an already-skilled opencode session rebuilds its skills from history back to the latest compaction; unattached sessions are not background-scanned.
- [x] Compaction in new messages or during catch-up clears earlier skills; later completed skill loads appear in first-loaded order without duplicates.
- [x] Revert-hidden messages do not contribute skills; changing or clearing revert rebuilds or reprocesses so restored messages contribute again.
- [x] Opencode SSE refresh events tail the root chat, a ~30s checker safety sweep updates listed chats and notifies on skill changes, and opencode failures retain persisted state.
- [x] `GET /ticket/agent-chats/entry` returns `loadedSkills` always as an array; frontend renders from it and no longer scans message history for skills.
- [x] Removing an Agent Chat deletes its skill state; re-attaching rebuilds from history.
- [x] Existing desktop/narrow layout, ellipsis/tooltip, hide-when-empty and no-overflow behavior stay intact; `GLOSSARY.md` updated; `./scripts/check.sh` and browser verification pass.
- [x] Pure and seam tests cover the above; the spec is closed out.

## Out of Scope

- Background scanning of never-attached opencode sessions or session-keyed state surviving Agent Chat removal.
- Persisting skills in a separate table, remote sync, or sharing skills across chats.
- Changing how compaction cards, revert cards, tool rows or transcript paging render.
- Forwarding opencode compaction reasons or adding new opencode endpoints.
- Showing skills in the Agents list, narrow layout, transcript cards or ticket views.

## Further Notes

- Gap observed on worker session `ses_eejbqgngxtgkug7rqb6youf5x4`: newest page 41 messages, no skill parts, `nextCursor` set; older page holds completed `browse:browse`.
- User decisions: attached Agent Chat rows only with catch-up on attach/open; events plus ~30s safety sweep; state columns on `agent_chat`; removal clears state and reattach rebuilds.

## Contracts

### Data

`agent_chat` gains `loaded_skills` (JSON array of skill id strings, not null, default `'[]'`), `skills_watermark` (text not null default `''`) and `skills_revert_boundary` (text not null default `''`). The array order is first-loaded order since the last compaction; it contains no duplicates. No index or uniqueness rule beyond the existing session id unique index. State is updated together for one row and deleted with the row.

### Interfaces

No new HTTP endpoint or config key. `AgentChatEntry` JSON adds `loadedSkills` as a string array, always present and `[]` when empty; existing fields are unchanged. `GET /ticket/agent-chats/entry` returns the caught-up persisted list best-effort. Existing `GET /ticket/events` Agent Chat refresh events are reused. The internal tail reads existing opencode message pages and session tree revert data; it does not write to opencode.

### Config

No new configuration keys. Fixed values: checkpoint interval about 30 seconds in the existing checker lifecycle; immediate startup sweep; existing 33-ish desktop/narrow breakpoint and existing skills label `Skills:` with `, ` separator.

## Invariants

- Skill state is derived only from the opened chat's primary-agent opencode history after the last compaction and active revert boundary; subagent, queued, pending, running, failed and malformed calls never count.
- The persisted `loaded_skills`, `skills_watermark` and `skills_revert_boundary` always describe one state; a new scan either advances all consistently or leaves the previous state intact.
- A compaction clears all earlier skills; only completed skill calls after it contribute.
- A missing watermark, a changed revert boundary, or a stale/missing watermark rebuilds from history rather than skipping messages.
- Unavailable opencode or a failed tail never clears persisted skills and never fails Agent Chat entry rendering.
- The frontend never derives skills from loaded transcript messages; it renders only server-supplied `loadedSkills`, hidden when empty or narrow, with text-only DOM.

## States and failure

The persisted row state is empty-list with empty watermark before first tail, then populated. Tail outcomes are: advanced (new skills/watermark), unchanged (same state, no write), rebuilt (reset watermark and recomputed from latest compaction or history), or failed (persisted state untouched, retried on the next trigger). A chat with empty list hides the line; narrow hides it; top-level opencode failure retains last state. Removing the row removes state; re-attaching starts from empty state and rebuilds. Concurrent triggers coalesce and rerun after the current scan if messages changed.

## Boundaries

- Opencode message history and session tree are read-only external input through existing HTTP helpers; Ticketbox never mutates opencode.
- Existing Agent Chat entry/message/SSE contracts and existing paging are reused; no new external service, queue, timer config or background process outside the checker lifecycle.
- State is local to the single Ticketbox SQLite database; no sync across instances, no cache outside SQLite plus the existing in-memory single-flight.
