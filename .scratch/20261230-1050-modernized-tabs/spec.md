**Status:** done

## Problem Statement

The main tab strip (Agents, Tickets, Workers, Homes, Remote, Deleted) reads as boxy top-rounded
tabs with a border around every tab and a blue outline on the active tab. It looks dated on the
normal desktop layout and cramped on the narrow phone layout, where the same tab chrome competes
with the action icons in the header row.

## Solution

Replace the boxy tab chrome with the selected Variant B — Underline Rail:

- The header keeps one row: the horizontally scrollable tab rail on the left and the existing
  action buttons on the right, with a single hairline divider under the header.
- Tabs are text-only labels: muted text with no border, fill, or radius at rest; a 2px accent
  underline, normal text colour, and stronger weight mark the active tab. The underline sits on the
  header hairline.
- On narrow screens the rail tightens its spacing and font size, stays one scrollable row with no
  wrapping and no visible scrollbar, and shows a right-edge fade cue while more tabs remain to the
  right.

Validated prototype: variant B (Underline Rail) on branch `prototype-modernized-tabs`, uploaded as
Ticket Artifact `201MB2DB52328MC79JBRT0XZGXB`, plus the agreed right-edge fade on narrow screens.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the main tabs to use a clean underline rail instead of boxy bordered
   tabs, so that the header looks modern and quieter.
2. As a Ticketbox user, I want the active tab marked by a 2px accent underline and stronger text, so
   that the current section is obvious without a filled box.
3. As a Ticketbox user, I want inactive tabs to be text-only and muted until hovered or selected, so
   that the active tab is the only prominent item.
4. As a Ticketbox user, I want a hairline divider under the header with the active underline sitting
   on it, so that the tab rail and page content separate cleanly.
5. As a desktop user, I want the tab rail to keep generous spacing and the existing header action
   buttons on the right, so that the normal layout stays comfortable to scan and use.
6. As a desktop user, I want hover on an inactive tab to bring its text to normal colour, so that
   hover feedback remains clear without adding fills.
7. As a phone user, I want the tab rail to stay one horizontally scrollable row with tighter
   spacing and smaller type, so that the header does not wrap or push the action buttons onto a new
   line.
8. As a phone user, I want the scrollbar hidden while the rail stays swipeable, so that the strip
   looks clean on touch screens.
9. As a phone user, I want a subtle right-edge fade while more tabs remain to the right, so that I
   can tell the rail continues off-screen.
10. As a phone user, I want the right-edge fade to disappear when the rail is scrolled to its end,
    when all tabs fit, or on wide layouts, so that the last tab is never dimmed unnecessarily.
11. As a phone user, I want the fade to update when I scroll, resize, change tab visibility (Remote
    shown or hidden), or switch breakpoints, so that the cue matches the current overflow state.
12. As a Ticketbox user, I want tab order, tab labels, tab ids, selected-tab semantics and
    switching behaviour unchanged, so that this visual refresh breaks no existing navigation or
    tests.
13. As a Ticketbox user, I want the Remote tab to remain hidden until Remote access is visible,
    and to appear in the same rail position when shown, so that existing visibility rules are
    preserved.
14. As a dark-theme user, I want the rail, muted text, hover text, active underline and header
    divider to use existing theme variables, so that both light and dark themes look right.
15. As a keyboard user, I want the existing button focus treatment to remain visible on tabs, so
    that keyboard navigation stays usable.
16. As a user on any tab, I want the header action buttons (Refresh, theme toggle, Discover
    Sessions, Sign Out) to stay in their existing order and behaviour, so that the tab redesign
    does not affect header actions.
17. As a user on a narrow viewport, I want the page to have no horizontal overflow, so that the
    fade cue does not introduce scrollbars for the page itself.
18. As a user in the Agents split layout, Workers split layout, or diff mode, I want the header
    tab rail to keep working inside those layouts, so that the new header divider and spacing do
    not break those modes.
19. As a user viewing the Tickets or Deleted narrow list, I want the existing narrow list mode
    behaviour and main padding to stay as shipped, so that the header change affects only the tab
    rail presentation.
20. As a maintainer, I want the tab redesign covered by the existing frontend style and markup
    tests, so that later changes do not bring back the boxy tab chrome or wrapping strip.

## Implementation Decisions

- Adopt the approved prototype's Variant B visual language for the main `.tabs` strip and header:
  text-only tabs over a hairline header divider, modal active underline, muted hoverable inactive
  text. The prototype file stays on the throwaway `prototype-modernized-tabs` branch and is not
  merged.
- Header: `.main-header` stays a single non-wrapping flex row with the tab list before the actions
  group. It gains a bottom hairline using the existing soft border token; the tab strip takes the
  remaining width (`flex: 1 1 auto`, `min-width: 0`) and scrolls horizontally on overflow.
- Tab rail: display flex, `flex-wrap: nowrap`, horizontal overflow auto, no visible scrollbar
  (standard and WebKit), gap 20px on normal layout. No enclosing pill/track container.
- Tab buttons: flex `0 0 auto`, no wrapping text, transparent background, no border/radius except a
  2px transparent bottom border; text muted, weight 500, vertical padding 8px, small horizontal
  padding (2px), pulled onto the header divider so the active underline overlays the hairline.
  Hover changes text colour to normal text without adding a fill. Active tab uses accent colour for
  the bottom border, normal text colour and weight 600; it does not keep the old soft accent fill or
  accent border box.
- Narrow screens (`max-width: 48rem`): tab rail gap tightens to 16px; tab buttons use 8px vertical
  padding, zero horizontal padding, and 13px text to fit more tabs; still one scrollable row, never
  wraps. Header action buttons keep their existing size and positions; the rail stays before them.
- Right-edge fade cue: on narrow screens, while the tab rail overflows and has more content to the
  right (`scrollLeft + clientWidth < scrollWidth - 1`), the rail applies a right-edge fade mask
  (for example a short gradient mask over the rightmost 20–24px). The fade is absent when scrolled
  to the end, when the rail does not overflow, and on wide layouts. It updates on tab-rail scroll,
  window resize, breakpoint changes, tab switching and Remote tab visibility changes. No page
  horizontal overflow is introduced.
- Narrow layout applies independently of `html.narrow-list-mode`: every tab gets the narrow header
  treatment via the existing 48rem media query, matching the current main padding rule.
- Tab order, ids, labels, `role="tab"`, `aria-selected` toggling, click handlers, Remote visibility
  logic, and all existing header action buttons stay unchanged. No JavaScript tab behaviour changes
  beyond the fade-state toggle.
- Existing frontend tests that pin the old boxy tab appearance (base tab sizing/padding
  assertions, narrow 8px horizontal padding assertion, header/one-row assertions) are updated to
  assert the new underline-rail contract; unaffected header-order, navigation and interaction
  assertions stay as they are.
- No backend, API, DTO, schema, config or `misoapi` change.

## Contracts

### Data

N/A — presentation-only change; no stored data or payload shape changes.

### Interfaces

N/A — no API change.

### Config

N/A — no new configuration knob. Theme and narrow breakpoint follow existing CSS variables and the
existing 48rem media query.

## Invariants

- The tab strip is always a single row and never wraps at any viewport width.
- The tab strip scrolls horizontally when its tabs do not fit; its scrollbar stays hidden.
- The active tab always has the 2px accent underline and stronger text; inactive tabs stay
  text-only and muted.
- Tab order, ids, labels, click behaviour, `aria-selected` state and Remote visibility remain
  exactly as shipped.
- The right-edge fade appears only while more of the tab rail lies to the right, and never dims the
  rail at its end, when it does not overflow, or on wide layouts.
- The page itself never gains horizontal overflow from the tab rail or its fade mask.
- Header action buttons keep their existing order, visibility and click behaviour.

## States and failure

- Tab rail overflow states: fits (no scroll, no fade), overflows with content to the right (fade
  shown), overflows and scrolled to end (no fade), and breakpoint/visibility change recomputes the
  state.
- No failure path is introduced: fade state is computed from DOM layout metrics; if metrics are
  unavailable or zero, the fade stays off rather than hiding tabs.
- Theme state: light and dark both use existing theme variables; no new persisted state.

## Boundaries

N/A — frontend-only CSS/markup/script change with no external system writes, cache or lock. The
frontend owns the fade toggle, driven from the tab rail's own scroll metrics.

## Testing Decisions

- Tests verify observable tab-strip behaviour and styling through the existing frontend test harness
  and static CSS/markup assertions, not internal helper names.
- Style seams: assertions cover the new underline-rail rules (single-row non-wrapping scrollable
  strip, hidden scrollbar, muted/inactive and accent-underline active states, hairline header
  divider, narrow gap/padding/type tightening, right-edge fade mask rule and fade-only-when-more
  state) and keep guarding existing header order, tab order, ids, Remote hidden default, and
  action-button presence.
- Behaviour seams: the existing frontend DOM harness asserts the fade class/state toggles on
  overflow, scroll to end, resize/breakpoint change, tab switch, and Remote visibility change, and
  asserts tab switching still updates `aria-selected` as before.
- Prior art: existing style-rule tests for the tab strip and header in the frontend test script,
  plus isolated-browser verification of desktop and 390px narrow viewports (no horizontal page
  overflow, fade visible while tabs overflow and gone when scrolled to end, light/dark check).

## Required Skills

- `miso` — required by AGENTS.md at task start; no backend change expected.
- `tdd` and `code-review` — required by dev-flow for implementation and review.

## Acceptance Criteria

- [x] Main tabs render as text-only underline tabs with muted inactive labels, hover text colour,
      and a 2px accent underline plus stronger text on the active tab.
- [x] The header has one hairline divider under the tab rail and keeps the single-row layout with
      action buttons on the right.
- [x] On narrow screens the tab rail tightens spacing/type, stays a single horizontally scrollable
      row with hidden scrollbar and no wrapping, and shows a right-edge fade only while more tabs
      remain to the right.
- [x] The fade updates on scroll, resize/breakpoint, tab switch and Remote visibility changes, and
      never causes page horizontal overflow.
- [x] Light and dark themes use existing variables and look correct.
- [x] Tab order, labels, ids, click handling, `aria-selected` state, Remote visibility and header
      actions are unchanged.
- [x] Frontend style and behaviour tests are updated for the new design and pass; full
      `./scripts/check.sh` passes; desktop and 390px narrow browser verification passes in light and
      dark.

## Out of Scope

- Changes to tab labels, ordering, count badges, icons, or adding/removing tabs.
- Bottom navigation, pill tabs, segmented controls, or other prototype variants.
- Header action button redesign or reordering.
- Any backend, API, database, config or `misoapi` change.
- Behaviour changes to tabs, narrow-list mode, split layouts or dialogs.

## Further Notes

- Prototype source: branch `prototype-modernized-tabs` (file
  `internal/static/static/prototype-modernized-tabs.htm`), artifact
  `201MB2DB52328MC79JBRT0XZGXB` on ticket `201MB09693GMKY19T0G1GEB973P`.
- Chosen variant: B (Underline Rail), with a right-edge fade scroll cue on narrow screens agreed
  after reviewing the prototype.
