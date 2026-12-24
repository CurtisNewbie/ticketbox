**Status:** done

## Problem Statement

The user watches an Agent Chat while the agent works, but a root session can spawn subagents and the chat gives no sign that they exist or how many are currently running. The chat status pill says Working, yet the user cannot tell whether the root agent is working alone or several subagents are working under it, so a busy session looks the same as a quiet one.

## Solution

The open Agent Chat header shows a compact count badge next to the session status pill when that running Agent Chat has one or more running Subagents. The number counts all active descendant sessions of the chat's root session at any depth, excluding the root session itself; waiting, idle, failed and finished sessions do not count. The badge is hidden when the count is zero or unavailable, carries a tooltip and accessible label that spell out the count, and refreshes with the existing status polling and Agent Chat update events while the chat stays open. Nothing changes on the Agents tab, in the chat footer, or in the transcript.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user viewing a running Agent Chat, I want to see a small count of running Subagents in the chat header, so that I know the root agent has active help before I ask it for status.
2. As a ticketbox user, I want the Subagent count hidden when no Subagent is running, so that the header stays clean for a quiet chat.
3. As a ticketbox user, I want all running descendants counted at any depth, so that a Subagent spawned by another Subagent is not mistaken for no activity.
4. As a ticketbox user, I want only active descendants counted, so that waiting, idle, failed or finished Subagents do not inflate the number.
5. As a ticketbox user, I want the root session excluded from the count, so that a working root alone still shows no Subagent badge.
6. As a ticketbox user, I want the number to update while the Agent Chat stays open, so that I see a Subagent start or finish without closing and reopening the chat.
7. As a ticketbox user, I want to hover or focus the badge to read what the number means, so that a bare number is not ambiguous.
8. As a screen-reader user, I want the badge to announce a singular or plural running-Subagent label, so that its meaning is accessible.
9. As a mobile user, I want the narrow Agent Chat header to keep the heading, status pill and count badge on the first row with the session title still truncated on the second row, so that the header stays readable on a small screen.
10. As a desktop user, I want the Agent Chat header to stay on one row, so that the verified desktop header layout does not regress.
11. As a ticketbox user, I want the badge not to look like an unread or error indicator, so that I do not confuse running Subagents with unread messages or failures.
12. As a ticketbox user, I want the badge to disappear when opencode is unavailable or its session data cannot be read, so that ticketbox never shows a guessed or stale count.
13. As a ticketbox user, I want a pending Question Form from a Subagent not to count as a running Subagent unless that session is active, so that the count matches the agreed definition.
14. As a ticketbox user, I want waiting or idle chats and detached chats not to show a count, so that the badge only describes a running Agent Chat.
15. As a ticketbox user, I want opening an Agent Chat or the Agents tab to keep working when the count is unavailable, so that a count failure never blocks the chat.
16. As a ticketbox user, I want the list and entry responses to carry the count as an optional additive field, so that older clients keep working and the opened chat can refresh from the server.
17. As a ticketbox user, I want paged Agent Chat listing to keep its current number of opencode requests, so that adding the count does not add per-row opencode calls.
18. As a ticketbox operator, I want no new configuration knob or persistent storage for the count, so that deployment and database behaviour stay unchanged.
19. As a ticketbox user, I want only the open Agent Chat header to show the count, so that the Agents tab rows, chat footer and transcript remain as reviewed.
20. As a ticketbox user, I want multiple active Subagents counted once each even when several are active together, so that the number is accurate for parallel work.

## Implementation Decisions

- **Subagent definition.** A Subagent is any opencode session descended from an Agent Chat's root session through the session tree at any depth. The root session is never a Subagent. A running Subagent is a descendant present in opencode's active session set; a descendant that is waiting on a Question Form or permission, idle, failed or finished is not running.
- **Derivation owner and reuse.** The existing session status checker derives the running Subagent count in the same session-tree pass it already runs for Agent Chat status, reusing the fetched session list and active session set. It computes the count for each running Agent Chat's root session and stores the count in the same in-memory status snapshot that holds session statuses.
- **Count rule.** The count for a root session is the number of distinct active descendant session ids reachable from that root by parent links, excluding the root itself. All depths are included and each descendant counts once.
- **Update and notification.** The status checker replaces the snapshot on each status cycle and clears it when no running Agent Chat exists or opencode is unavailable, matching current status behaviour. A change in a root session's running Subagent count marks that session as changed even when its status string is unchanged, so the existing Agent Chat changed notification and refresh path fires. No new event type and no new frontend timer are added.
- **Entry contract.** Agent Chat entry enrichment copies the count from the checker snapshot onto every Agent Chat entry returned by the list and entry endpoints as an additive optional integer field. It is present only as a positive value when the running Agent Chat has known running Subagents; it is omitted or zero when none are running, when the chat is not running, or when opencode is unavailable. Enrichment uses the existing snapshot and adds no per-row opencode request to paged listing.
- **Header badge.** The open Agent Chat header renders a compact pill/badge showing the count number only, placed adjacent to the session status pill at the right side of the header. It uses neutral badge styling, distinct from the unread danger dot and error tones. The badge is hidden when the count is missing, zero or non-positive and reserves no space when hidden.
- **Accessible wording.** The badge's tooltip and accessible label are exactly `1 subagent running` for one and `<N> subagents running` for any count greater than one.
- **Layout contract.** On desktop the header keeps its single-row order: heading, optional narrow home chip where shown, session title, status pill and count badge. On narrow viewports row 1 holds the heading, status pill and count badge, and row 2 holds the session title truncated to one line with ellipsis. The existing status pill markup, icon, label, tone and size stay unchanged.
- **Refresh path.** The header badge re-renders from the opened Agent Chat entry whenever the existing entry fetch or Agent Chat update refresh updates that entry. The frontend reads the server field only and never derives counts from opencode directly or keeps an optimistic count.
- **Glossary.** `GLOSSARY.md` gains the **Subagent** term with this run's definition.

## Testing Decisions

- **What makes a good test.** Tests observe external behaviour at existing seams: a fake opencode service feeding the real session status cycle and Agent Chat entry/list responses, and the embedded frontend's exported logic plus its pinned markup/CSS contract checks. A test must fail if the behaviour is reverted; it must not assert internal helper layout beyond the header contracts the repo already pins.
- **Backend seam.** Exercise the existing session status checker cycle against the fake opencode fixture, then read the Agent Chat entry and paged list through their existing service seam (or HTTP handlers over the same fixture). Cover: root alone -> no count; one active direct descendant -> 1; nested active descendant -> counted; multiple active descendants -> counted once each; root active plus active descendant -> count excludes root; waiting or idle descendant -> not counted; count change with unchanged status triggers the existing changed-chat notification; opencode unavailable, missing data or request failure -> count absent/hidden and no request error; non-running chat -> no count; list and entry responses carry the same positive count; paged listing makes no extra opencode calls per entry. Prior art: existing session-tree status derivation tests and Agent Chat context-usage enrichment/degradation tests.
- **Frontend seam.** Add cases to the existing exported frontend logic seam for badge visibility and accessible wording (positive count visible, zero/missing/negative hidden, singular and plural labels). Add contract assertions alongside the existing Agent Chat header tests for header markup order, hidden state, badge styling not reusing unread/error tones, desktop single-row rule and narrow row-1 heading/status/count with row-2 truncated title rule. Prior art: existing Agent Chat header status and context-usage frontend contract tests.
- **Verification.** Run the focused Go tests and frontend tests while implementing, then the repo's full check script and the frontend verification path in the integration worktree before review. No new integration-test flag or infrastructure is needed beyond the existing fake opencode fixture and Node test runner.
- **Seams to confirm with the user.** (1) Go session status checker cycle plus Agent Chat list/entry under the fake opencode fixture; (2) exported embedded frontend logic helper plus existing header markup/CSS contract tests.

## Required Skills

None — `AGENTS.md` requires `miso`, which already covers the repo.

## Acceptance Criteria

- [x] The open Agent Chat header shows a compact count badge beside the status pill when that running Agent Chat has one or more running Subagents, and hides it when the count is zero or unavailable.
- [x] The displayed count equals the number of distinct active descendant sessions at any depth excluding the root session; waiting, idle, failed and finished sessions are excluded.
- [x] The badge tooltip and accessible label read `1 subagent running` for one and `<N> subagents running` for more than one.
- [x] The count updates while the chat stays open through the existing status poll and Agent Chat refresh path, with no new frontend timer or event type.
- [x] Agent Chat list and entry responses carry the additive optional integer field `runningSubagentCount`, positive only when a running Agent Chat has known running Subagents and omitted or zero otherwise.
- [x] Opencode service unavailability or request failure degrades to a hidden count without failing the entry, list or open chat.
- [x] Narrow header keeps heading, status pill and count badge on row 1 with the session title truncated on row 2; desktop header stays single-row; existing header contracts pass.
- [x] Agents tab rows, chat footer and transcript are unchanged; no new config knob, persistence or per-row opencode request is added.
- [x] New tests at the confirmed seams pass and the full repo checks are green in the integration worktree.

## Out of Scope

- Showing the Subagent count on Agents tab rows, the chat footer, ticket views or the summary bar.
- Displaying Subagent transcript messages, settled Question Forms, Subagent titles or Subagent management/details in the chat.
- Changing Agent Chat status derivation, status pill wording/tones/size, Question Form surfacing, unread behaviour or sort order.
- Counting non-running, detached, idle-only or waiting Subagents; changing the definition of running beyond active session membership.
- New opencode endpoints, raising the existing session list limit, changing polling intervals, adding SSE event types or client polling timers, or taking locks/locks on unrelated status paths.
- Persisting Subagent counts or history, or adding configuration keys.
- Broader mobile header redesign beyond keeping the pinned two-row layout.

## Further Notes

- The existing status cycle already fetches the session list with the newest-100 limit and order descending; sessions outside that returned list cannot be linked to a root through parent links and therefore cannot be counted. This matches the existing session-tree limitation for status derivation.
- The count is transient in-memory state owned by the status checker, like session statuses; it is not stored in the database.

## Contracts

### Data

| Field | Type | Nullability / default | Meaning |
|---|---|---|---|
| `runningSubagentCount` | integer | Optional; omitted or `0` when none or unavailable; positive when known | Number of distinct running Subagents under this Agent Chat's root session |

- Agent Chat entry JSON gains the optional additive field above on every entry from the list and entry endpoints. One entry exists per Agent Chat session id, and one count value belongs to that entry; there is no collection of counts per entry.
- The status snapshot holds at most one running Subagent count per root session id, keyed uniquely by that session id. Zero or no entry means no running Subagents. Counts are non-negative integers and never duplicate a descendant session id.
- No database table, column, migration or index changes.

### Interfaces

| Surface | Change | Failure codes |
|---|---|---|
| Agent Chat list response entries | Each chat entry may carry `runningSubagentCount` as in Contracts / Data | Unchanged; count failure never adds an error |
| Agent Chat entry response | The entry data may carry `runningSubagentCount` as in Contracts / Data | Unchanged; count failure never adds an error |
| Agent Chat status refresh notification | Existing Agent Chat changed notification fires when a root's count changes, even if its status string is unchanged | Unchanged |

- No new endpoint, request parameter or response wrapper is added. Clients that ignore unknown fields keep working; clients treat the field as missing or zero when absent.

### Config

N/A — no configuration knob is added; the count rides the existing session status poll interval and existing opencode endpoint limits.

## Invariants

- A counted Subagent is always a descendant of the chat's root session through parent links at any depth and is always present in opencode's active session set.
- The root session itself is never counted.
- Each active descendant is counted at most once per root session.
- A missing, zero or unavailable count never produces a visible badge, never reserves header space and never fails an Agent Chat list, entry or chat request.
- The visible badge number always equals `runningSubagentCount` from the latest server entry for the opened chat.
- The status checker is the sole writer of the count snapshot; request handlers and the frontend never compute or mutate counts.
- No new frontend polling timer and no new SSE event type are introduced.

## States and failure

- Running Agent Chat with no active descendant: count omitted or `0`; badge hidden.
- Running Agent Chat with one or more active descendants: positive count; badge shown; change detected on the next status cycle and existing refresh updates the open chat.
- Subagent waiting on a Question Form or permission without active membership: not counted.
- No running Agent Chat: snapshot cleared as today; all counts absent and badges hidden.
- Opencode service file missing or invalid, unreachable, timing out, returning no data, or failing either session list or active-session request: derivation aborts as today, counts clear, entry/list requests still succeed with the count omitted or zero, and the next status cycle retries.
- Chat becomes non-running or detached: count absent and badge hidden; no stale count remains.
- No manual retry or partial result: the count is unavailable whenever the existing status derivation is unavailable.

## Boundaries

- **OpenCode service.** Ticketbox reads only: it reads the existing session list and active-session endpoints during the existing status cycle, performs no writes, and sends no new requests per entry or per page row. The count's freshness is bounded by the existing poll interval. Ordering of the upstream session list is not guaranteed beyond the existing query; only sessions present in the returned list can be linked into the tree. When opencode is down, status and count degrade together through the existing unavailable path.
- **Browser frontend.** The ticketbox backend is the sole owner of the count. The frontend never calls opencode, receives the field only on existing Agent Chat list/entry responses, and refreshes it from existing Agent Chat update notifications. It holds no independent count state beyond the last server entry.
- **Orchestration and ordering.** The session status checker owns the sequence: read opencode session list and active set, build the parent/child tree, derive statuses and per-root counts, take its existing lock to replace the snapshot and compute changed sessions (including count-only changes), then notify Agent Chat changes after releasing the lock. Agent Chat enrichment observes the snapshot under the same lock when building entries. The HTTP layer reads the enriched entry without taking a new lock, writing a cache or writing the database; there is no request-path cache to invalidate.
