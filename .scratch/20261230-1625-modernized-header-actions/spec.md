**Status:** done

## Problem Statement

The top-header action buttons (Refresh, theme toggle, Discover Sessions, Sign Out) still render as
bordered 30px square buttons with a surface fill. Next to the shipped text-only underline tab rail
they look boxed and dated.

## Solution

Restyle the four header action icon buttons as the selected prototype Variant A — Ghost Fill,
with a tighter gap between them:

- Borderless, transparent icon buttons: 32px square hit target, 8px radius, muted 16px icon.
- Hover applies a soft `surface-alt` wash and brings the icon to normal text colour; pressed uses a
  slightly stronger tint; keyboard focus shows a 2px accent ring.
- `.main-actions` gap tightens from 8px to 4px on normal layout and 2px on narrow screens.
- Order, ids, visibility, aria/title labels, icon SVGs and click behaviour stay unchanged; no
  other buttons change.

Validated prototype: variant A (Ghost Fill) with the tightened 4px gap on branch
`prototype-modernized-header-actions` (commit `e33835d`), uploaded as Ticket Artifact
`201MB30RXRWC37AWB6H1K8SFK4J`.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the header action icons to be quiet borderless buttons, so that the
   header matches the modern underline tab rail.
2. As a desktop user, I want a soft hover wash and pressed tint on the icon buttons, so that they
   still read as clickable without a permanent border.
3. As a phone user, I want the icon buttons to stay 32px square targets on one row with a 2px gap,
   so that they are easy to tap and give the tab rail more room.
4. As a keyboard user, I want a visible accent focus ring on the icon buttons, so that keyboard
   navigation stays usable.
5. As a dark-theme user, I want the hover, pressed and focus states to use theme variables, so that
   both light and dark themes look right.
6. As a Ticketbox user, I want the four actions to keep their order, ids, visibility and behaviour,
   so that the visual refresh breaks no existing action.

## Implementation Decisions

- Adopt prototype Variant A: `.main-actions` buttons are borderless and transparent with a 32×32
  hit target, 8px radius, 16px SVG, muted icon colour, `surface-alt` hover background and text
  colour, a pressed tint, and `2px solid var(--accent)` focus-visible ring with `outline-offset:
  2px`. No permanent border or surface fill.
- Narrow screens (`max-width: 48rem`): `.main-actions` gap tightens to 2px; buttons stay 32×32,
  one row, right of the scrolling tab rail, no page horizontal overflow.
- Add the `--act-press` theme variable used by the prototype: `#e9edf2` light, `#2a313a` dark.
- The existing shared selector rule for `#refresh, #theme-toggle, #agents-discover,
  #remote-sign-out` carries the button sizing/style; hidden default for Discover and Sign Out stays.
- No markup, JS, backend, API, schema, config or `misoapi` change. Only CSS, theme variables and
  affected frontend test assertions.
- Update the existing frontend tests that pin the old per-button padding/sizing rule to assert the
  new ghost-button contract (borderless, 32px, radius, hover/pressed/focus states, 4px/2px gap) and
  keep existing header order, visibility and icon-only assertions.

## Contracts

### Data

N/A — presentation-only.

### Interfaces

N/A — no API change.

### Config

N/A — no configuration knob; theme variables only.

## Invariants

- Action buttons stay one row in the order Refresh, theme toggle, Discover Sessions, Sign Out and
  keep their ids, hidden defaults, labels and click behaviour.
- The buttons are borderless and transparent at rest; hover, pressed and focus states stay visible.
- Tab strip layout, tab behaviour and narrow fade cue stay unchanged; no page horizontal overflow.
- Light and dark themes use existing variables plus `--act-press`.

## States and failure

- Rest, hover, pressed and keyboard focus states for the icon buttons in light and dark themes.
- No failure path introduced: visibility and handlers are unchanged.

## Boundaries

N/A — frontend CSS-only change with no external writes, cache or lock.

## Testing Decisions

- Test at the existing frontend style/DOM harness seams in `scripts/frontend-test.js`: static CSS
  assertions for the ghost-button rules and gaps, plus existing header markup/order/visibility
  tests kept intact.
- Browser verification on isolated data at desktop and 390px narrow, light and dark: confirm
  borderless 32px buttons, hover/focus states, 4px/2px gaps, single row, no page horizontal overflow.

## Required Skills

- `miso` — required by AGENTS.md at task start; no backend change expected.
- `tdd` and `code-review` — required by dev-flow for implementation and review.

## Acceptance Criteria

- [x] Header action buttons render as borderless transparent ghost icon buttons (32×32, 8px
      radius, muted 16px icon) with soft hover/pressed fills and a 2px accent focus ring.
- [x] `.main-actions` gap is 4px on normal layout and 2px on narrow screens; buttons stay one row
      with no page horizontal overflow.
- [x] Light and dark themes look correct using theme variables (including `--act-press`).
- [x] Button order, ids, labels, hidden defaults and click behaviour are unchanged.
- [x] Frontend style/behaviour tests are updated and pass; full `./scripts/check.sh` passes;
      desktop and 390px narrow browser verification passes in light and dark.

## Out of Scope

- Changing tab rail design, tab behaviour or narrow fade cue.
- Touching other buttons elsewhere in the app.
- Any backend, API, database, config or `misoapi` change.
- Header action button reordering, resizing beyond the agreed 32px target or new actions.

## Further Notes

- Prototype source: branch `prototype-modernized-header-actions` (file
  `internal/static/static/prototype-modernized-header-actions.htm`), artifact
  `201MB30RXRWC37AWB6H1K8SFK4J` on ticket `201MB09693GMKY19T0G1GEB973P`.
- Chosen variant: A (Ghost Fill), gap tightened 8px → 4px after review.
