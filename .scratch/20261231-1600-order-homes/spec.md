**Status:** ready-for-agent

## Problem Statement

The Homes tab lists active Home Options newest first, so the Homes the owner uses most sink below
recently added ones. The New Ticket dialog's Home input only suggests Home Options after the owner
types a keyword, so creating a Ticket for a frequently used Home still asks the owner to remember
and type its name.

## Solution

Order active Home Options by how many non-deleted Tickets use each Home, then by the Home Option's
Updated At time, most recent first. The ranked order comes from the Home Option list API, so the
Homes tab, Home filter dropdown and keyword autocomplete all use it.

In the New Ticket dialog, focusing the empty Home input shows the top three ranked Home Option names
as suggestions, using the attached ranked list chosen in the prototype: the list joins the bottom of
the Home input, shows a "Top 3" header with "keep typing to filter", name-only rows and a keyboard
legend. Typing still filters all active Home Options by keyword after the existing debounce. Edit
Ticket keeps its existing empty-input hint and search behaviour. The Home field stays free text.

## Repos

- ticketbox — base `main`

## User Stories

1. As the owner, I want the Homes tab ordered by the number of non-deleted Tickets created for each
   Home, so that the Homes I use most appear first.
2. As the owner, I want Home Options with the same Ticket count ordered by the most recently updated
   Home Option first, so that ties are predictable.
3. As the owner, I want a Home Option whose Updated At also ties to order deterministically by its
   record id, so that paging never repeats or skips a row.
4. As the owner, I want Ticket counts to match a Home Option name ignoring case and surrounding
   whitespace, so that "ticketbox" and "Ticketbox" Tickets count under the same Home Option.
5. As the owner, I want deleted Tickets excluded from the count, so that removed Tickets do not keep
   a Home ranked high.
6. As the owner, I want active Home Options with no Tickets to rank after counted ones, ordered by
   Updated At, so that unused saved Homes stay reachable below used ones.
7. As the owner, I want deleted Home Options excluded from the ranked list, so that hidden entries
   never appear or affect paging.
8. As the owner, I want Home Option search to keep filtering by keyword before ranking and paging,
   so that searching inside the ranked list returns the expected subset and total.
9. As the owner, I want Home Option paging and validation unchanged, so that existing Homes tab
   callers keep working.
10. As the owner, I want renaming or editing a Home Option not to rewrite Tickets, while its ranked
    position reflects Tickets matching its current name and its refreshed Updated At, so that Home
    Option rules stay intact.
11. As the owner, I want the Home filter dropdown and keyword autocomplete to receive the same
    ranked order, so that every Home Option list view agrees.
12. As the owner, I want the Homes table to keep its Name, Created At, Updated At and Actions
    columns without adding a Ticket Count column, so that the table layout stays unchanged.
13. As the owner, I want focusing the empty Home input in New Ticket to immediately show the top
    three ranked Home Options, so that I can pick a frequent Home without typing.
14. As the owner, I want those suggestions to show Home names only, so that the list stays compact
    and consistent with typed search results.
15. As the owner, I want the empty-focus suggestion list joined to the bottom of the Home input with
    a "Top 3" header and "keep typing to filter" caption, so that it reads as one control and
    explains how to narrow it.
16. As the owner, I want a keyboard legend under the suggestions showing arrows move, Enter selects
    and Esc closes, so that keyboard use is discoverable.
17. As the owner, I want typing in New Ticket to keep the existing 300ms debounced keyword search
    over all active Home Options in ranked order, so that searching arbitrary saved Homes still
    works.
18. As the owner, I want keyboard navigation, click selection, Escape close and blur close to keep
    working, so that picking a suggestion is quick and predictable.
19. As the owner, I want selecting a suggestion to fill the Home input and leave it editable, so that
    I can still adjust or type a free-text Home.
20. As the owner, I want clearing the New Ticket Home input while focused to return to the top three
    suggestions, so that the dropdown stays useful after deleting text.
21. As the owner, I want an empty Home Options list on focus to show "No Home Options yet.", so that I
    know why no suggestions appear.
22. As the owner, I want an empty keyword result to keep showing "No matching Home Options.", so that
    typed search has the same empty-state wording as today.
23. As the owner, I want a suggestion request failure to show "Could not load Home Options." while
    keeping the typed Home usable, so that the form never blocks on suggestions.
24. As the owner, I want stale responses for an earlier keyword or focus to be ignored, so that a
    slow response cannot replace current suggestions.
25. As the owner, I want Edit Ticket to keep the "Type to see Home Options." hint on empty focus and
    its existing search behaviour, so that only New Ticket changes.
26. As the owner, I want the Home suggestion overlay to paint above the Title and later fields
    without shifting layout on desktop and narrow screens, so that the form stays readable.
27. As the owner, I want the suggestion list and legend to follow existing light, dark, spacing and
    type conventions, so that the dialog looks consistent.
28. As a maintainer, I want Home Option domain, HTTP and frontend checks covering the ranked order,
    empty-focus top three, notes and Edit Ticket unchanged behaviour, so that future changes cannot
    silently regress them.

## Implementation Decisions

- The ranked Home Option order is computed at read time by the Home Option domain list operation; no
  count is stored, cached or denormalized. It orders active Home Options by non-deleted matching
  Ticket count descending, then Home Option `updated_at` descending, then record id descending.
- A Ticket counts toward a Home Option when its Home matches the Home Option name ignoring case and
  surrounding whitespace, its `deleted` flag is false, and the Home Option is active. All Ticket
  statuses count. Deleting or restoring a Ticket or changing its Home changes the count on the next
  list read.
- The ranked order applies globally to the Home Option list API. Keyword search filters active Home
  Options first, then the same ranking, offset and limit apply; `total` remains the count of active
  matching Home Options and is unaffected by ranking. The entry payload has no new fields.
- No schema, migration or configuration change. Existing Home Option create, update, delete and
  uniqueness rules stay as they are; renamed Home Options still do not rewrite Ticket Home values.
- The New Ticket Home autocomplete adds a top-three mode for an empty trimmed input: it requests
  the first ranked page of size 3 without a keyword. Typing keeps the existing request of page size
  10 with the trimmed keyword query parameter and the existing 300ms debounce. Edit Ticket is
  unchanged: empty focus still shows "Type to see Home Options." and sends no request.
- Top-three mode uses the chosen prototype variant A — Attached Ranked List (prototype branch
  `prototype-order-homes`). The suggestion overlay attaches to the bottom of the Home input so the
  input and list read as one control; it shows a slim header with "Top 3" and "keep typing to
  filter" only in top-three mode, name-only rows, and a footer legend "↑ ↓ move", "↵ select",
  "esc close" whenever suggestions are present. Typed keyword results keep the same list container
  and legend without the Top 3 header.
- Empty-focus top three, clearing the input while focused, and focusing an input that already has a
  value are distinct: empty focus shows top three; clearing while focused returns to top three;
  focusing with a non-empty value follows the keyword search path for that value. A response whose
  request sequence is no longer current is discarded. In-flight requests leave the previous list
  hidden or show the existing failure note.
- Dropdown notes keep exact wording: "No Home Options yet." when a top-three request returns zero
  Home Options; "No matching Home Options." when a keyword search returns no matches; "Could not
  load Home Options." on request failure. Edit Ticket keeps "Type to see Home Options.".
- The suggestion overlay remains an overlay that paints above the fields following the Home input,
  with no layout shift, preserving the existing stacking behaviour on narrow and iPhone viewports.
- Frontend request-building, note selection and autocomplete display state live in the existing
  shared frontend logic helpers so the New Ticket and Edit Ticket behaviours stay explicitly
  separated and testable.

## Testing Decisions

- Tests check observable behaviour at existing seams, not private implementation details.
- Home Option domain seam: tests against a real temporary SQLite database cover ranking by
  non-deleted Ticket count, case-insensitive and whitespace-insensitive Home matching, deleted
  Ticket exclusion, tie-break by Home Option Updated At then record id, zero-Ticket options sorting
  below counted ones, keyword search plus ranking and paging, unchanged `total`, and that Home
  Option create/update/delete still leave Tickets untouched.
- Home Option HTTP seam: endpoint tests cover the ranked order returned by the list endpoint, the
  unchanged response fields, keyword search, paging and existing validation failures.
- Frontend seam: the existing frontend logic tests cover the New Ticket top-three request URL and
  page size, typed keyword URL and debounce decision, note selection for empty options, no matches
  and failures, top-three-vs-typed state, and Edit Ticket keeping the hint path. Existing embedded
  HTML checks cover the attached list markup, Top 3 header and keyboard legend, and the suggestion
  overlay painting above following fields; browser verification covers the rendered New Ticket
  dialog on desktop and narrow viewports.
- Prior art: existing Home Option domain and endpoint tests, existing Home autocomplete logic tests
  and Home autocomplete mobile stacking checks, and the repo's frontend verification procedure.

## Required Skills

- `miso` — required by `AGENTS.md`; applies to the Home Option domain and endpoint work.

## Acceptance Criteria

- [ ] The Home Option list endpoint orders active Home Options by non-deleted matching Ticket count
      descending, then Home Option Updated At descending, then record id descending.
- [ ] Ticket matching ignores Home case and surrounding whitespace; deleted Tickets and deleted Home
      Options are excluded; zero-Ticket Home Options sort after counted ones by Updated At.
- [ ] Keyword search filters before ranking and paging, `total` stays the active matching count, and
      endpoint validation and payload fields are unchanged.
- [ ] The Homes table shows the ranked order with its existing four columns and no Ticket Count
      column; the Home filter dropdown and keyword autocomplete use the same ranked order.
- [ ] Focusing the empty New Ticket Home input requests the first ranked page of size 3 and shows
      the attached ranked list with "Top 3", "keep typing to filter", name-only rows and the
      keyboard legend; selecting a suggestion fills the input and leaves it editable.
- [ ] Typing in New Ticket keeps the debounced keyword search in ranked order, clearing while
      focused returns to the top three, zero options shows "No Home Options yet.", no matches shows
      "No matching Home Options.", failures show "Could not load Home Options.", and stale responses
      are ignored.
- [ ] Edit Ticket keeps the empty-focus "Type to see Home Options." hint and its existing search
      behaviour.
- [ ] The suggestion overlay paints above the following Title and later fields without layout shift
      on desktop, narrow viewports and light/dark themes.
- [ ] Domain, endpoint and frontend checks cover the new behaviour and the full repository check
      passes.

## Out of Scope

- New endpoints, a new `ticketCount` response field, a Ticket Count column, or changes to Home
  Option create/update/delete dialogs and rules.
- Top-three suggestions on Edit Ticket or any other Home input.
- Ranking by Ticket recency, prioritization, status weights or any measure other than non-deleted
  Ticket count and Home Option Updated At.
- Prototype variants B and C, schema migrations, stored counters, caching, configuration knobs, and
  auto-filling a default Home.

## Further Notes

- Shipped specs `20261215-2238-home-options` and `20261217-1150-home-table-columns` stay frozen as
  reviewed; this change has its own record.
- Prototype: variant A — Attached Ranked List chosen by the user; prototype source is kept on
  throwaway branch `prototype-order-homes` (worktree beside the repo).
