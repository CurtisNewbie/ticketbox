**Status:** done

## Problem Statement

The Worker tab still reads as the oldest screen in Ticketbox. Its wide desktop table is a bare
full-width table with default chrome, and its split/narrow view stacks plain bordered cards beside a
boxy detail pane. Both look unfinished next to the modernized underline tab rail, ghost header
actions and ticket board cards.

## Solution

Modernize both Worker tab presentations — the wide desktop table view and the split/narrow card
list with its detail pane — as the selected prototype variant A, Quiet Ledger:

- The table sits in one contained card (10px radius, hairline border, surface fill, clipped
  corners) with a muted header row and hairline row dividers. Rows are taller and quieter; hover
  tints the row, and the selected row gets a soft accent wash with a 3px accent bar inset on the
  left. The pager becomes a tinted footer strip inside the same card: page info left, Previous/Next
  right.
- The split view's list panel becomes a muted 19rem rail of labeled-row cards: home name and state
  pills on the top line, then one-line labeled rows for Current, Queued, Next and Blocked Reason.
  Selected card mirrors the selected table row (accent wash, accent border, 3px left bar).
- The detail pane becomes one contained card: a header row with Back (narrow only), the worker
  name, and the Close icon button; a quiet single-column definition list for the summary; the
  Start/Stop controls below it; and a separated Worker Sessions section with a dashed empty state.
- Narrow screens keep the stacked-card table presentation and stack the split view; only spacing,
  borders and padding tighten so nothing overflows horizontally.

Validated prototype: variant A (Quiet Ledger) on branch `prototype-modernized-worker-tab`
(commit `75c7af0`).

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop Ticketbox user, I want the wide Worker table inside a quiet contained card, so that
   it looks finished next to the modern tab rail instead of like a bare HTML table.
2. As a desktop Ticketbox user, I want taller rows, muted headers and hairline dividers, so that the
   table is easy to scan without heavy borders.
3. As a desktop Ticketbox user, I want a hover tint and an accent-washed selected row with a 3px
   accent bar, so that the current worker is obvious at a glance.
4. As a desktop Ticketbox user, I want the pager inset as a footer strip in the table card with page
   info on the left and Previous/Next on the right, so that paging belongs to the table.
5. As a Ticketbox user, I want every table column (Home, State, Current, Queued, Next, Blocked
   Reason) and every state/count/blocked pill unchanged, so that no information is lost.
6. As a split-view user, I want the left worker list as a muted rail of labeled-row cards with home
   and state pills on the top line, so that each worker reads as one compact unit.
7. As a split-view user, I want the selected worker card marked with the same accent wash, accent
   border and left accent bar as the selected table row, so that selection reads consistently in
   both views.
8. As a split-view user, I want long values cut to one line with a tooltip, so that cards stay
   uniform and no value is unreachable.
9. As a split-view user, I want the detail pane as one contained card with header, summary rows,
   Start/Stop controls and a separated Worker Sessions section, so that the pane reads as a single
   document.
10. As a split-view user, I want an empty Worker Sessions section shown as a dashed quiet box, so
    that the empty state looks intentional.
11. As a narrow-screen user, I want the stacked-card worker list, the stacked split view and the
    Back/Close controls to keep working as today, so that the refresh changes no navigation.
12. As a keyboard user, I want focus rings on Back, Start, Stop, Close and pager buttons, so that
    the new card surfaces stay keyboard-usable.
13. As a dark-theme user, I want every new border, card, hover, selected and empty-state surface to
    use existing theme variables, so that light and dark themes both look right.
14. As a Ticketbox user, I want Worker tab ids, labels, paging, selection, Start/Stop, Back/Close and
    session rendering unchanged, so that no existing test or flow breaks.

## Implementation Decisions

- Adopt prototype variant A (Quiet Ledger) across the Worker tab's CSS and the small markup moves it
  needs; no other tab, header, board or dialog changes.
- Wide desktop table view: wrap the existing worker table in a card surface (10px radius, hairline
  border, surface background, overflow hidden). Table keeps its 56rem min-width and existing column
  width percentages; header cells get 10px/12px padding, muted surface-muted fill and a hairline
  bottom border; body cells get 11px/12px padding, 13.5px text and hairline row dividers, 46px row
  height; last row has no bottom border. Hover row uses `--surface-alt`; selected row uses
  `--accent-bg` with a 3px `--accent` inset left bar, hover on selected uses `--accent-bg-soft`.
- Pager in wide table view: inside the table card as a footer strip with surface-muted background
  and top hairline; page info left, Previous/Next grouped right; 10px/12px padding; buttons 4px/10px
  padding, 12.5px text. Pager keeps its existing ids, label text and disabled logic.
- Split view: list column 19rem, 12px gap; list panel keeps its muted surface; worker cards are 8px
  radius, hairline border, surface fill, 10px/12px padding, 4px inner gap, 8px stack gap. Each card
  shows a top line (home name 13.5px weight 600 on the left, state and count pills on the right)
  then labeled one-line rows (Current, Queued, Next, Blocked Reason; label column 6rem, 12px muted;
  value 12.5px, ellipsis with title). Hover raises border to `--border`; selected uses
  `--accent-bg-soft`, accent border and a 3px accent inset left bar.
- No new list-panel heading or duplicate worker count is added: the tab already says Workers and the
  pager label carries the count. The pager stays in the list panel for split/narrow views.
- Detail pane: one card (10px radius, hairline border, surface fill, overflow hidden). Header 12px/16px
  padding with hairline bottom border: existing Back button (narrow only), worker name 16px weight
  600 truncated with title, and the existing Close icon button moved from the footer into the header
  as a ghost 32px icon button (same id, labels, handler; the footer block is removed). Body padding
  16px, 16px gap: the summary definition list becomes an 8rem label / flexible value grid with
  10px/16px gaps, 13.5px text, muted terms, one-line ellipsized values; then Start/Stop buttons
  (8px gap; Start carries the existing primary accent style, Stop plain; disabled logic unchanged).
  Worker Sessions is a top-hairline-separated section (14px/16px/16px padding, scrollable) headed
  "Worker Sessions" (13px weight 600), with its existing session groups unchanged and the empty
  state as a dashed-border rounded 8px muted box (18px/12px padding, centered 13px muted text).
- Narrow screens: table card drops border, radius and background (existing card-table rules stay),
  pager drops its footer strip chrome and tightens padding to 10px/2px/0 with 11.5px info and
  4px/8px 12px buttons; split view stacks in one column with 12px gap; detail header padding 12px,
  body 14px/12px, sessions 12px; summary grid narrows to 6.5rem labels with 8px/12px gaps.
- No JS logic change beyond keeping the existing render functions working with the card markup; no
  backend, API, schema, config or `misoapi` change.
- Update the existing frontend tests that pin the old Worker markup/CSS (detail footer close block,
  old card label width, old page shell) to assert the new variant-A contract while keeping all
  behaviour, id, order and visibility assertions.

## Contracts

### Data

N/A — presentation-only.

### Interfaces

N/A — no API change.

### Config

N/A — no configuration knob; existing theme variables only.

## Invariants

- Worker tab ids, labels, column order, row order, paging, selection, Start/Stop, Back/Close and
  Worker Sessions rendering keep their current behaviour.
- No inline row expansion is added; selecting a row or card still opens the side detail pane.
- Table stays one line per cell; identifiers whole, long text truncated with a tooltip.
- Light and dark themes use existing variables only; no hardcoded colours.
- No horizontal page overflow at desktop or 390px narrow.

## States and failure

- Row/card states: rest, hover, selected, selected hover; narrow stacked-card presentation.
- Detail states: hidden (no selection / list mode), visible split, narrow focus with Back shown;
  empty Worker Sessions ("No Worker Sessions yet.") and populated session groups; Start/Stop
  disabled states unchanged.
- No failure path introduced; error paragraphs keep their existing placement and text.

## Boundaries

N/A — frontend presentation change with no external writes, cache or lock.

## Testing Decisions

- Test at the existing frontend harness seam in `scripts/frontend-test.js`: static CSS/DOM
  assertions for the variant-A Worker table card, pager footer, card rail, detail pane header/close
  move, summary grid, sessions heading/empty state and narrow rules, plus existing Worker behaviour,
  id, order and toggle assertions kept intact.
- Browser verification (isolated data, HTTPS-to-HTTP proxy, browse tool) at desktop and 390px
  narrow, light and dark: wide table card, split card rail + detail card, selection, paging,
  Start/Stop disabled state, Back/Close narrow flow, no horizontal overflow.
- Full `./scripts/check.sh` as the final gate.

## Required Skills

- `miso` — required by AGENTS.md at task start; no backend change expected.
- `tdd` and `code-review` — required by dev-flow for implementation and review.

## Acceptance Criteria

- [x] Wide desktop Worker table renders inside the contained card with muted header row, hairline
      dividers, 46px rows, hover tint, accent-washed selected row with 3px left bar, and footer
      pager strip.
- [x] Split/narrow worker cards render as the labeled-row card rail (home + pills top line, Current,
      Queued, Next, Blocked Reason rows) with selected state matching the table row.
- [x] Detail pane renders as one contained card: header with Back (narrow only), title and ghost
      Close button; summary dl grid; Start/Stop controls; separated Worker Sessions section with
      heading and dashed empty state.
- [x] Narrow layout stacks the split view and tightens spacing with no horizontal overflow.
- [x] All fields, pills, controls, ids, labels and behaviour are unchanged; light and dark themes
      use existing variables.
- [x] Frontend tests updated and pass; desktop and 390px narrow light/dark browser verification
      passes; full `./scripts/check.sh` passes.

## Out of Scope

- Inline row expansion.
- Changing Worker tab behavior, API calls, data, paging or session rendering logic.
- Touching the Agents tab, ticket board, tab rail, header actions or any other screen.
- Backend, API, database, config or `misoapi` changes.

## Further Notes

- Prototype source: branch `prototype-modernized-worker-tab` (file
  `internal/static/static/prototype-worker-tab.htm`), commit `75c7af0`, ticket
  `201MB5HC3GEW05S1G78RPPKZSC7`.
- Chosen variant: A (Quiet Ledger). Prototype detail intentionally trimmed: the variant's duplicate
  "Workers · N workers" list-panel heading is omitted (tab title + pager label already carry it).
