**Status:** done

## Problem Statement

Agent Chat header shows only a count of running Subagents. The user cannot tell which Subagents are
running or what they are working on, and an active root agent with several helpers looks the same as
one with many.

## Solution

The Agent Chat entry and list responses carry the trimmed titles of running Subagents alongside
`runningSubagentCount`. The existing session status snapshot derives both in the same session-tree
pass and still treats a count or title change as an Agent Chat change. The open Agent Chat header
badge lists those Subagent names (capped with `+N more`), keeps the count display when titles are
unavailable or incomplete, and truncates long names with the full tooltip. No nested chat or log view
is added.

## Repos

- ticketbox — base `main`

## Implementation Decisions

- `AgentChatEntry` gains optional `runningSubagentNames` (`[]string`) after `runningSubagentCount`.
  Names are emitted only for a running Agent Chat and only as non-empty trimmed OpenCode child
  session titles, one per counted running Subagent, in session-tree order. Missing or blank titles
  are skipped while the count still includes that Subagent.
- The session status snapshot stores `subagentNames` per root session next to `subagentCounts`.
  `evaluateSessionSubtree` collects the trimmed title of each active descendant that is neither the
  root nor waiting, matching the count rule. A change in the names list with an unchanged count or
  status marks that session changed, so the existing refresh notification path fires.
- The frontend badge view takes the count and optional names. When positive count and names of the
  same length are available, it caps the visible list at 3 names, joins them with `, `, appends
  `+N more` when capped, and uses that list for badge text, tooltip and accessible label. Otherwise
  it falls back to the existing count badge text and `1 subagent running` / `<N> subagents running`
  wording.
- The header badge keeps its pinned markup, neutral styling, desktop single-row layout and narrow
  row-1 placement, adding a maximum width and clipped overflow with the tooltip carrying the full
  capped list. Existing Agent Chat entry and status refresh paths re-render it with no new timer or
  event type.
- `doc/api.md` and generated `misoapi` registration are refreshed.

## Testing Decisions

- Backend seam: existing fake OpenCode session status fixture and Agent Chat entry/list enrichment,
  covering child filtering (root, waiting, idle, failed, finished excluded), trimmed titles, nested
  active descendants, missing-title omission, unchanged-status name-change notification, and
  unavailable opencode clearing both count and names.
- Frontend seams: pure `agentChatSubagentBadgeView` / `agentChatView` logic tests for names, cap and
  overflow, trimming, missing-title fallback and count fallback; existing fake-DOM header harness for
  names rendering and refresh; CSS contract assertion for maximum width and clipped overflow.
- Final gate: focused Go and frontend tests, then `./scripts/check.sh` in the integration worktree.

## Required Skills

- `miso` — backend snapshot, enrichment and OpenCode client conventions (required by `AGENTS.md`).

## Acceptance Criteria

- [x] Running Subagent titles are derived in the session status snapshot with the count and exposed
      on Agent Chat entry and list entries as optional `runningSubagentNames`.
- [x] Only counted running Subagents contribute names; titles are trimmed and missing titles are
      omitted without changing the count.
- [x] A name change with unchanged count/status triggers the existing Agent Chat change notification.
- [x] Header badge shows Subagent names with a capped list and `+N more`, long names stay bounded,
      and missing/incomplete titles fall back to the existing count badge.
- [x] `doc/api.md` is updated, focused tests pass and `./scripts/check.sh` passes.

## Out of Scope

- Subagent transcript, nested chat, log view or click-through drill-down.
- New OpenCode endpoints, polling intervals, event types or persistence.
- Changing the Subagent count definition, status priority or narrow header two-row contract.
