**Status:** done

## Problem Statement

In the expanded Agent Chat layout (desktop split view with the session list beside the open Agent
Chat), attached and detached Agent Chats are mixed in one list. Attached chats — those linked to a
Ticket or currently attached to their Home — are the ones that stay relevant, while detached chats
are removable leftovers. With many chats the user has to scan past detached rows to find attached
ones, and the shared pager does not let the user work through either group on its own.

## Solution

Split the Agent Chat list vertically in the expanded Agent Chat layout only: Attached chats on top,
Detached chats below. Each section has a coloured badge group title with its total count
(`Attached (N)` in accent blue, `Detached (N)` in neutral gray) and its own compact chevron pager
(`‹ 1 / 3 ›`). A section with zero chats is hidden. The Home filter and Reset apply to both sections.
The standalone Agents view (desktop table and narrow card list when no chat is open) keeps its
current single list, paging and Attached column.

Validated prototype: variant A (Stacked Sections) with the coloured group-title badges and compact
section pagers, uploaded as a Ticket Artifact on the ticket; the standalone Agents view stayed
untouched.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agents page user with an Agent Chat open in the desktop split layout, I want attached chats
   grouped above detached chats in the left list, so that I find the chats tied to Tickets or Homes
   without scanning leftover chats.
2. As an Agents page user, I want each group to show a coloured title badge and its total count, so
   that I can see at a glance which group is attached and how many chats it holds.
3. As an Agents page user, I want each group to page independently with a compact pager, so that I
   can move through attached or detached chats without affecting the other group's page.
4. As an Agents page user, I want a group with zero matching chats to be hidden, so that the panel
   only shows sections that have content.
5. As an Agents page user, I want the Home filter and its Reset to narrow both groups together, so
   that I can focus the split list on one Home or attached tickets' Home.
6. As an Agents page user, I want a chat linked to a Ticket to count as Attached even when its tmux
   window is not running, so that ticket history stays in the Attached group.
7. As an Agents page user, I want a ticketless chat attached to its Home while its tmux window
   exists to count as Attached, so that active Home chats stay above detached leftovers.
8. As an Agents page user, I want a chat with neither an attached Ticket nor an attached Home to
   count as Detached, so that removable chats are separated.
9. As an Agents page user, I want opening, selecting and closing chats from either group to keep
   working, so that the split list behaves like the current list.
10. As an Agents page user, I want the standalone Agents view (no chat open, desktop table or narrow
    list) to stay exactly as it is today, so that the change only affects the expanded layout.
11. As an Agents page user, I want the open Agent Chat header status, unread state and exit-switch
    target to stay accurate when the open chat lives in either group, so that split paging does not
    break the open chat.
12. As an Agents page user, I want the group totals and pages to come from the server rather than
    slicing one loaded page, so that counts stay correct with many chats.

## Implementation Decisions

- Scope is the expanded Agent Chat split layout only (desktop split view: an Agent Chat is open on
  the Agents tab with the 22rem left list panel). The standalone Agents view stays unchanged: desktop
  table keeps the `Attached` column, single list and pager; narrow list stays one list; standalone
  fetches stay unfiltered.
- Attached means the enriched Agent Chat entry has at least one attached non-deleted Ticket
  (`attachedTicketIds` non-empty) or is attached to its Home (`homeAttached` true). Detached means
  neither. This matches the frontend's existing `attachedLabel`/removal eligibility rules.
- The Agent Chat list API gains an optional `attached` filter: `true` returns attached chats, `false`
  returns detached chats, omitted or empty returns all chats as today. Filtering happens after the
  existing Home filter and before sorting/paging so each section's `total` and page slice are
  correct. The response shape is unchanged.
- In the expanded split layout the frontend fetches two independent paged lists (attached and
  detached) with the same Home filter and existing list page size, keeping a separate page number
  per section. Each section renders its own rows, heading and pager; changing a section's page
  refetches that section only. Home filter changes and Reset refetch both sections from page 1.
- Section headings use Title Case names `Attached` and `Detached` with the section total count; the
  names are coloured badge pills using the theme's accent tone for Attached and neutral tone for
  Detached, readable in light and dark themes. Counts appear next to the badge (`Attached (N)` /
  `Detached (N)`).
- Each section pager is compact: chevron-only Previous/Next buttons with accessible labels/tooltips
  plus a `1 / 3` page indicator; buttons disable at the page bounds. The pager sits in the section
  heading row (right-aligned). Page size remains the existing Agents list default (10).
- A section whose total is zero is hidden (heading and pager omitted). When both sections are empty
  the existing empty list state shows.
- Section responses are merged into the existing Agent Chat lookup data used by the open chat header,
  status refresh, unread state, row selection and exit-switch target, so an open chat from either
  section keeps working. Closing the open chat returns to the standalone single unfiltered list.
- The prototype code (HTML, CSS, JS, artifact) stays on its throwaway `prototype-attached-detached-chats`
  branch and is not merged; only the validated design is implemented.

## Contracts

### Data

| Field | Type | Notes |
|---|---|---|
| `attached` query parameter | optional string | Accepted values `true`, `false`; omitted/empty means all. Any other value fails validation. |
| Attached classification | derived boolean per Agent Chat | True when `len(attachedTicketIds) > 0` or `homeAttached` is true; false otherwise. Not stored; derived from existing Agent Chat, Ticket link/attachment and Home attachment state. |

Cardinality: each Agent Chat row is keyed by a unique `sessionId` (one Agent Chat per opencode
session); a chat may link to zero or more Tickets. The `attached` filter partitions the filtered
Agent Chat set: every chat returned for the same Home matches exactly one of `attached=true` or
`attached=false`, and their totals sum to the unfiltered Home-filtered total.

### Interfaces

`GET /ticket/agent-chats`

| Field | Type | Notes |
|---|---|---|
| `page` | integer query | Existing paging validation and defaults. |
| `size` | integer query | Existing paging validation (max 200) and default. |
| `home` | string query | Existing Home filter: matches chat Home or attached ticket Home case-insensitively. |
| `attached` | string query | New optional filter: `true` = attached, `false` = detached, omitted/empty = all. |

Response fields are unchanged: `{page, size, total, chats}`, with `total` counting only the filtered,
Home-filtered set and `chats` the requested page of that set. Invalid `attached` values return
`VALIDATION_FAILED` with the existing list error response.

### Config

N/A — no config change.

## Invariants

- Standalone Agents view (desktop table with `Attached` column, narrow list, single pager, unfiltered
  request) is unchanged.
- In the expanded split layout, Attached always renders above Detached.
- Attached and detached totals for the same Home filter partition the matching chats; a chat never
  appears in both sections.
- Each section's visible rows are that section's current server page; no client-side slicing of one
  page as the source of another section's data.
- Closing the open chat returns to the standalone Agents list and its existing paging state/API.

## States and failure

- Expanded layout with chats: both sections loaded independently; zero-total sections hidden; each
  section shows loading/disabled pager state through the existing Agents page pending handling.
- Expanded layout with no chats matching the Home filter: existing empty state; both sections hidden.
- List request failure: follows the existing Agent Chat list error display; stale responses are
  discarded by the existing sequence guard so a slower old page cannot overwrite a newer filter/page.
- Open chat missing from the current section page: header/status continue to use the open chat entry
  data as today; paging does not clear the open chat.
- No new persistence or state transitions; chat removal/attach behavior is unchanged.

## Boundaries

- OpenCode and tmux are read through the existing Agent Chat enrichment/checker; the attached
  classification uses the enriched entries, and an unavailable checker/tmux follows the existing
  enrichment behavior (Home attachment reflects the stored/observed state as today).
- Frontend consumes the existing `GET /ticket/agent-chats` endpoint; no new external system is
  introduced.
- No writes or mutations are added; removal eligibility and chat lifecycle stay with existing
  endpoints.

## Testing Decisions

- Good tests exercise observable list filtering and paging behavior, not internal helper shape.
- Backend seam: `ListAgentChatsPaged` with seeded Agent Chat entries covering attached via Ticket
  link, attached via Home attachment, detached, combined with `home`, page/size slicing and totals;
  ordering within each group remains the existing status/interaction/order; invalid `attached` values
  reject through the list handler (`VALIDATION_FAILED`). Prior art: existing Agent Chat paging tests.
- Frontend seams: pure logic functions in `ticket-logic.js` for query URL/attachment filter, section
  pager labels/disabled states and merged open-chat lookups; existing DOM-stub/page harness tests for
  two-section rendering, section page changes, Home filter/reset refetching, hidden empty sections,
  badge/count text and standalone-view isolation. Prior art: `scripts/frontend-test.js` Agent Chat
  paging and split-layout tests.
- Final gate: focused Go and frontend tests, then `./scripts/check.sh` in the integration worktree.

## Required Skills

- `miso` — list handler, request DTO, validation and misoapi/doc regeneration conventions (required
  by `AGENTS.md`).

## Acceptance Criteria

- [x] `GET /ticket/agent-chats` accepts `attached=true|false`, filters before paging, reports the
      filtered total, and rejects other values with `VALIDATION_FAILED`.
- [x] In the expanded Agent Chat split layout, Attached chats render above Detached chats with
      coloured badge titles `Attached (N)` / `Detached (N)` and compact `‹ 1 / 3 ›` pagers.
- [x] Each section pages independently via server requests, hides when its total is zero, and
      refetches both sections from page 1 on Home filter/Reset.
- [x] Opening, selecting, status/unread refresh and exit switching work for chats in either section;
      closing the chat restores the standalone Agents view unchanged.
- [x] The standalone Agents desktop table (with `Attached` column) and narrow list remain unchanged.
- [x] Focused Go and frontend tests pass; `./scripts/check.sh` passes in the integration worktree;
      generated `misoapi` output and `doc/api.md` are refreshed.

## Out of Scope

- Splitting the standalone Agents view (desktop table or narrow card list).
- Changing the Attached/Detached definition or removal eligibility.
- New chat actions, sorting options, or global search.
- Merging prototype code or the prototype branch.

## Further Notes

Prototype: variant A (Stacked Sections) on branch `prototype-attached-detached-chats`, uploaded as
Ticket Artifact `201MB080G7PY9D2GTMYRZFTBV6M` (ticket comment). Page size 5 was used in the seeded
prototype only to demonstrate paging; implementation keeps the existing Agents list page size.
