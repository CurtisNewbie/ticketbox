**Status:** done

## Problem Statement

The Agents page lists every Agent Chat with no way to narrow it to one Home. When many Agent Chats
exist, finding the chats attached to tickets from a particular Home requires scanning the Home
column across pages. The Agents page also has a card layout on narrow screens where an extra filter
row would crowd the cards.

## Solution

Add a Home filter to the Agents page above the Agent Chats table. Its dropdown is populated from
the active Home Options, begins with an "All homes" option, and selecting a Home reloads the Agent
Chat list from page 1 using an optional `home` query parameter. The backend filters Agent Chats by
an exact case-insensitive match against any attached ticket's Home before computing the filtered
total and paging. A small icon-only Reset button clears the Home filter back to "All homes" and
reloads page 1, and is visible only while a Home filter is active. At the existing `48rem` narrow
layout, both the Home dropdown and Reset button are hidden.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agents page user, I want a Home dropdown populated from active Home Options, so that I can
   choose a Home I already configured.
2. As an Agents page user, I want "All homes" as the default option, so that the unfiltered list
   remains the initial view.
3. As an Agents page user, I want choosing a Home to reload the list at page 1 filtered to Agent
   Chats attached to tickets of that Home, so that the filtered view starts from its first page and
   the pager shows the filtered total.
4. As an Agents page user, I want a chat attached to multiple tickets to appear when any attached
   ticket belongs to the selected Home, so that multi-ticket chats are not missed or duplicated.
5. As an Agents page user, I want Home matching to be exact and case-insensitive, so that casing
   differences match while partial Home names do not.
6. As an Agents page user, I want Agent Chats with no attached tickets excluded by a non-empty Home
   filter, so that detached chats do not appear under a Home they do not belong to.
7. As an Agents page user, I want paging, manual refresh, event-driven refreshes and row actions to
   keep the active Home filter, so that the filtered view stays consistent.
8. As an Agents page user, I want Reset to be a small icon button that is visible only when a Home
   filter is active and clears it back to "All homes" on page 1, so that clearing the filter is
   compact and obvious.
9. As a narrow-screen user, I want the Home dropdown and Reset icon hidden at the existing `48rem`
   narrow layout, so that the Agent Chat card layout stays uncluttered.
10. As a ticketbox maintainer, I want the filter behavior pinned by backend, frontend logic and
    embedded contract tests, so that later Agent Chats changes cannot regress it.
11. As a ticketbox maintainer, I want the optional API query parameter and generated API docs kept
    in sync, so that `GET /ticket/agent-chats` documents and accepts `home`.

## Implementation Decisions

- `GET /ticket/agent-chats` accepts an optional `home` query parameter. Blank or whitespace-only
  `home` means no filter. A non-empty value is trimmed and compared exactly (not substring)
  case-insensitively against the Home of every ticket attached to each Agent Chat.
- Filtering happens before sorting/paging totals are computed. A chat matches when at least one
  of its attached tickets has a matching Home; matching chats appear once. Detached chats do not
  match a non-empty filter. `total` and pager page count reflect the filtered set.
- The Agents page adds a filter row with a Home `<select>` and a Reset `<button>`. The dropdown
  uses the same active Home Options source and "All homes" placeholder behavior as the Tickets
  page Home filter. If loading Home Options fails, the page still shows "All homes" and lists
  Agent Chats unfiltered.
- Changing the Home selection resets the Agent page to page 1 and reloads through the existing
  Agent Chat paged load path with the selected Home encoded in the `home` query parameter. The
  parameter is omitted when "All homes" is selected. Paging, refresh, event-driven refresh, remove
  and close flows keep the active Home filter.
- Reset is a small icon-only button with an accessible name and title (for example, "Reset Home
  filter"), hidden when no Home filter is active. Clicking it clears the dropdown to "All homes",
  hides Reset and reloads page 1 without a `home` parameter.
- At the existing `@media (max-width: 48rem)` narrow layout, the Agents filter row (dropdown and
  Reset) is hidden. The existing responsive Agent Chats card/table layout, columns, sorting,
  empty-state text, row actions, pager and Agent Chat dialog are otherwise unchanged.
- The Home filter is UI state for the Agents list only. It does not change Agent Chat entry, message,
  send, status, context usage, read, remove or close endpoints, and does not add database schema,
  configuration or migration changes.
- The backend request DTO/API docs are updated with the `home` query parameter using the repo's
  `misoapi` generation workflow in the same change.

## Testing Decisions

- Good tests pin observable behavior at existing seams, not private helper internals.
- Seam 1 — backend domain tests in `internal/spawn/agent_chat_paging_test.go`: `ListAgentChatsPaged`
  filters by exact case-insensitive Home against any attached ticket Home before paging, returns
  filtered totals and slices, includes chats with multiple attached tickets once, excludes detached
  chats, treats blank/whitespace Home as unfiltered, and returns total 0 with an empty non-nil
  `chats` slice when nothing matches.
- Seam 2 — web handler tests in `internal/web/agent_chat_paging_test.go`: `GET /ticket/agent-chats`
  accepts optional `home`, binds it from the query string, applies the filtered total/paging, and
  preserves existing paging validation behavior.
- Seam 3 — shared frontend logic tests in `scripts/frontend-test.js`: Agent Chat list URL building
  includes the encoded `home` parameter only when a Home is selected and omits it for blank values,
  while existing URL behavior stays unchanged.
- Seam 4 — embedded frontend VM/contract tests in `scripts/frontend-test.js`: the Agents page
  filter is populated from active Home Options with "All homes" first; selecting a Home resets to
  page 1 and requests the filtered list; paging and refresh keep the filter; Reset is a small icon
  button hidden without an active filter, clears the dropdown and reloads unfiltered page 1; the
  embedded HTML/CSS hides both controls inside the existing `max-width: 48rem` narrow layout.
- Tests start red before implementation and fail if the backend filter, URL building, Agents wiring
  or narrow-layout hiding is reverted.
- Prior art: existing Home filter tests for Tickets, Agent Chat paging tests, Agent Chat embedded
  VM/contract tests, and existing narrow-layout contract tests in `scripts/frontend-test.js`.
- Runs: focused Go tests (`go test ./internal/spawn ./internal/web`) and `node --test
  scripts/frontend-test.js` during implementation; full `./scripts/check.sh` at the final gate with
  `misoapi` available so the generated API drift check passes. No browser automation is required.

## Required Skills

- `miso` — per `AGENTS.md`; backend request DTO/API generation conventions.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Acceptance Criteria

- [x] The Agents page shows a Home dropdown above the table populated from active Home Options with
      "All homes" as the default option.
- [x] Selecting a Home reloads the Agents list at page 1 with `home` passed to
      `GET /ticket/agent-chats`; selecting "All homes" omits `home`.
- [x] `GET /ticket/agent-chats` accepts optional `home`, trims it, treats blank as unfiltered and
      matches exactly case-insensitively against any attached ticket's Home before paging; filtered
      `total` and pages reflect only matching chats.
- [x] Chats attached to multiple tickets appear once when any attached ticket matches; detached
      chats are excluded by a non-empty Home filter; no matches returns total 0 and an empty `chats`
      array.
- [x] Paging, refresh, event-driven refresh, remove and close flows preserve the active Home
      filter; changing the filter resets to page 1.
- [x] Reset is a small icon-only button with an accessible name/title, visible only while a Home
      filter is active; clicking it clears the dropdown to "All homes" and reloads unfiltered page 1.
- [x] At the existing `48rem` narrow layout, the Agents Home dropdown and Reset button are hidden;
      other Agents page layout and behavior remain unchanged.
- [x] Backend, frontend logic and embedded contract tests cover the behavior, fail before the change
      and pass after it; existing checks stay green, including the generated API drift check with
      `misoapi` available.
- [x] No database schema, configuration or migration changes are introduced.

## Out of Scope

- Filtering Agent Chats by any field other than attached ticket Home.
- Adding a Home filter to the Agent Chat dialog, message history or other tabs.
- Changing the Tickets page Home filter behavior or its substring matching.
- Changing Agent Chat list ordering, columns, row actions, empty-state text or pager controls.
- Backend filtering on endpoints other than `GET /ticket/agent-chats`.
- Database schema, configuration, migration or browser/visual automation beyond the agreed seams.

## Further Notes

Follow-up to the existing Agents page table and Tickets page Home filter. The ticketbox clarification
comment records: "User clarified: Reset must be a small icon button, not a full-size text button."
The shipped specs for earlier Agent Chat changes stay untouched and this change owns its own record.
