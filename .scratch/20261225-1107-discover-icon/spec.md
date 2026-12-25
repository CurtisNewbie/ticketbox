# Spec: Compact Discover button and dialog rows

**Status:** done

## Problem Statement

The Agents page Discover button sits in its own toolbar row above the Home filter row and uses a wide
text label, taking an extra row of vertical space for one action. The Discover Sessions dialog then
renders each unknown session as a tall stacked card — title, session id, directory, status pill and
Attach button on separate lines — so only a few sessions fit and the list feels slow to scan.

## Solution

Remove the separate Agents toolbar row and move Discover into the Agents filter row, right-aligned,
as an icon-only radar button with the accessible name and tooltip `Discover Sessions`. On narrow
screens where the Agents filter row is hidden today, the row stays visible with only the Discover
icon shown.

Rebuild each Discover Sessions row as a compact two-line row: the first line holds the truncated
opencode title and the status pill; the second line holds the session id and the truncated directory
with tooltips; the Attach button sits right-aligned and vertically centred across the row. Dialog
content, behavior, endpoints and Attach flow stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agents page user, I want Discover in the Agents filter row instead of its own row, so that
   the Agents list starts higher and uses less vertical space.
2. As an Agents page user, I want Discover rendered as an icon-only radar button, so that it is
   compact and matches the adjacent icon controls.
3. As an Agents page user, I want the Discover icon button to have the accessible name and tooltip
   `Discover Sessions`, so that its purpose is clear without visible text.
4. As an Agents page user, I want the existing Discover Sessions dialog to open from the icon button
   with the same behavior, so that discovery and attaching are unchanged.
5. As an Agents page user, I want the Discover icon right-aligned in the Agents filter row with the
   Home filter and reset beside it, so that the row reads as the Agents controls with consistent
   spacing.
6. As a narrow-screen Agents page user, I want the Discover icon to remain visible when the Home
   filter and reset are hidden, so that I can still open the Discover Sessions dialog.
7. As a Discover dialog user, I want each session shown as a compact two-line row, so that many
   more unknown sessions fit in the dialog and scanning title, status, id and directory is quick.
8. As a Discover dialog user, I want the title and directory truncated with tooltips when they do not
   fit, so that long values do not break the row height or hide the rest.
9. As a Discover dialog user, I want the Attach button right-aligned and vertically centred on each
   row, so that it is easy to hit without consuming its own line.
10. As a Developer, I want structural tests covering the icon button placement and the two-line row
    markup, so that both layout changes stay pinned.

## Implementation Decisions

- The separate Agents toolbar container and its CSS rule are removed; nothing else moves into that
  space.
- The Discover button moves into the existing Agents filter row after the Home reset button and is
  right-aligned in the row, using the same auto-margin pattern as other filter-row trailing action
  buttons.
- The button keeps `id="agents-discover"`, `type="button"`, and an inline radar SVG icon (concentric
  circles with a sweep line, `aria-hidden="true"`, `focusable="false"`, stroke `currentColor`, 14px
  size matching the adjacent filter reset icon). It has no visible text content. Its accessible name
  and tooltip are `Discover Sessions`, set as `aria-label` and `title`.
- The button uses the existing filter icon-button styling (the same icon-button treatment as the
  Home reset icon button, with existing hover and focus-visible states and normal button visuals).
- The dialog trigger listener stays bound to `agents-discover`; no frontend logic, fetch, endpoint or
  dialog markup changes beyond the row list.
- At the existing narrow-screen breakpoint where the Agents filter row is hidden, the row is shown
  with the Home filter select and reset hidden and the Discover icon visible, right-aligned. This
  keeps the narrow Home filter behavior unchanged while making Discover reachable.
- Each Discover row is a horizontal flex card with `align-items: center`: a flexible left block and
  a non-shrinking right-aligned Attach button. The left block holds two lines:
  - Line 1: the opencode title (or session id fallback) in bold, single-line with ellipsis and a
    `title` tooltip holding the full title, followed by the existing status pill when a status label
    is present.
  - Line 2: the session id in muted monospace kept whole on one line with its full-value `title`
    tooltip, then the directory in muted text that takes the remaining width, single-line with
    ellipsis and a `title` tooltip holding the full directory.
- Row padding and gaps are compact (about 8px vertical padding, 10-12px horizontal, 12px between the
  left block and Attach) so a row is roughly two text lines plus the Attach button height rather
  than the previous five stacked lines. The dialog width stays `min(48rem, 94vw)`.
- Long title, session id and directory stay readable at narrow widths: the left block has
  `min-width: 0`, the title and directory truncate with ellipses and keep their tooltips, and the
  Attach button never wraps below the text.
- Empty, loading and error-with-Retry states, the Close button and the dialog title stay unchanged.
- Frontend structural tests are updated: they assert the Discover button lives inside the Agents
  filter row, the separate Agents toolbar row no longer exists, the button is icon-only with the
  radar SVG and `aria-label`/`title` `Discover Sessions`, the narrow-screen rule keeps the row and
  Discover visible while hiding the Home filter and reset, and the Discover row markup has the
  two-line title/status and id/directory structure with the Attach button as a row sibling.

## Contracts

### Data

N/A — no data shape changes.

### Interfaces

| Interface | Contract |
|---|---|
| Agents filter row | Home filter select, Home reset icon button, and right-aligned Discover icon button (`id="agents-discover"`, `type="button"`, visible text absent, `aria-label="Discover Sessions"`, `title="Discover Sessions"`) |
| Narrow-screen Agents filter row | Home filter select and reset hidden; Discover icon button visible and right-aligned |
| Discover Sessions dialog rows | Two-line compact row: line 1 title + status pill; line 2 session id + directory; Attach button right-aligned and vertically centred; truncated title/directory carry full-value `title` tooltips |
| Discover Sessions dialog | Unchanged: title `Discover Sessions`, loading/empty/error-with-Retry/list states, Close, per-row Attach behavior |
| HTTP API | Unchanged; no endpoint or payload change |

### Config

N/A — no configuration key changes.

## Invariants

- The Discover button keeps the `agents-discover` id and opens the same Discover Sessions dialog.
- The Discover Sessions dialog content, request flow, Attach behavior and error handling stay
  unchanged; only the list row layout changes.
- Every row still shows title (id fallback), session id, directory, status label and Attach.
- Long title and directory truncate with `…` and expose the full value in a `title` tooltip.
- The session id stays whole on one line without truncation (with a full-value `title` tooltip);
  the Attach button stays right-aligned and never wraps under the text.
- The Agents Home filter and reset controls keep their behavior; on narrow screens both remain
  hidden as today.
- The Agents page no longer renders a separate Discover toolbar row.
- No backend, generated API documentation, glossary or ADR change is needed.

## States and failure

The Discover icon button has no pending or failure state of its own; the Discover Sessions dialog
keeps its existing loading, empty, error-with-Retry and list states, and each row keeps the per-row
content of the shipped dialog. Clicking the icon opens the dialog exactly as the text button did. No
new failure path is introduced.

## Boundaries

- No external system boundary changes: opencode and tmux calls stay behind the existing dialog and
  endpoints.
- The frontend embedded page is the only surface changed; the desktop app shows the updated page
  after the usual build and install.

## Testing Decisions

- Frontend structural seam in the existing frontend test script: asserts the Discover button is
  inside the Agents filter row, the old toolbar row is gone, the button is icon-only with the radar
  SVG and `Discover Sessions` accessible name/tooltip, the narrow-screen CSS keeps the row and
  Discover visible while hiding the Home filter and reset, and the Discover row CSS/markup implements
  the compact two-line layout with truncated title/directory tooltips and right-aligned Attach.
- Existing frontend logic tests for the Discover dialog and Attach flow stay green unchanged.
- Browser check with `browse` against an isolated ticketbox instance on the embedded page: open the
  Agents tab, open Discover Sessions, confirm the icon button placement and compact two-line rows
  render with Attach right-aligned and no wrapping/overflow; screenshot check.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] The Agents page has no separate Discover toolbar row; the Discover button sits right-aligned in
      the Agents filter row as an icon-only radar button with `aria-label` and `title`
      `Discover Sessions`, no visible text, and id `agents-discover`.
- [x] On narrow screens the Agents filter row shows only the Discover icon while Home filter and
      reset stay hidden.
- [x] Each Discover Sessions row renders as a compact two-line row: line 1 title + status pill, line
      2 session id + directory, Attach right-aligned and vertically centred; title and directory
      truncate with full-value tooltips; session id stays whole on one line with a full-value
      tooltip.
- [x] Clicking Discover opens the unchanged Discover Sessions dialog and its existing behavior
      stays the same.
- [x] Frontend structural tests, the browse check on the isolated embedded page, and the full check
      pass.

## Out of Scope

- Changing the Discover Sessions dialog behavior, unknown-session listing, Attach behavior or backend
  endpoints.
- Moving Discover into the top header icon cluster or adding a keyboard shortcut.
- Changing the Agents Home filter, reset, list, paging or row actions.
- Adding a new icon library or external asset; the radar icon is inline SVG.

## Further Notes

No glossary term or ADR change is needed.
