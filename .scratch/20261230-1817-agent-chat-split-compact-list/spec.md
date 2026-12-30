**Status:** done

## Problem Statement

On desktop, the Agents tab split view keeps the full session cards in the left panel at every
width down to the 16rem minimum. Below about 20rem the cards wrap: the session title fights the
status pill, the Home and Tickets rows stack under the title, and little room is left for
content.

Prototype `prototype-agents-split-narrow` (branch of the same name, variant C "Dense compact
list") was reviewed; variant C is the chosen approach. Variants A (collapse to rail) and B
(list hides, header picker) are rejected and stay only on the prototype branch.

## Design

The left session list in the desktop Agents split has three density modes, chosen from the
rendered left panel width (the clamped `--agents-split-left-width` value):

- **full** at 20rem (320px) and above: current cards, unchanged.
- **dense** below 20rem: single-line cards. The status pill collapses to an 8px status dot
  (coloured by its session tone) and a non-pill status collapses to an 8px grey dot, the session
  title gets the remaining width with ellipsis (its tooltip carries the full session name), the
  unread dot stays on the row; worker badge, Home row, Tickets row and field labels are hidden.
  Cards use tighter padding (`5px 8px`), `6px` radius and `4px` list gap. The Home filter stays
  as a single compact select row (reset button shown only when a filter is active). Section
  headers tighten; the section pager stays usable in a compact form.
- **minimal** below 17rem (272px): rows lose their card border and background (transparent,
  `4px 6px` padding, hover background, selected keeps the accent row highlight). Each row shows
  a tinted initial avatar drawn by a CSS `::before` from the session title's `data-initial`
  (first letter of the session name, uppercased) and its session tone class, the ellipsised
  title and the unread dot; the status cell is hidden. Section badge text becomes small plain
  uppercase text without the pill background; the Home filter row is hidden; the section pager
  stays usable in a compact form.

All three modes apply only inside the desktop split layout (`@media (min-width: 48.0625rem)`
under `main.agents-split`). The narrow/mobile layout and the full-width Agents table are
unchanged. The split drag, keyboard arrows, double-click reset and persisted preferred width
behave as before; density follows the rendered (clamped) width while dragging.

Thresholds are px constants in `ticket-logic.js` next to the existing `AGENT_SPLIT_*` constants:
`AGENT_SPLIT_DENSE_WIDTH_PX = 320`, `AGENT_SPLIT_MINIMAL_WIDTH_PX = 272`. A pure helper
`agentSplitListMode(widthPx)` returns `'full'`, `'dense'` or `'minimal'`; a missing, non-finite
or non-positive width returns `'full'` (hidden split is never marked compact).

## Acceptance Criteria

- [x] A pure `agentSplitListMode(widthPx)` helper maps >=320px to `full`, 272px..319px to
      `dense`, <272px to `minimal`, and non-finite, <=0 or missing width to `full`, with named
      threshold constants exported from the logic module.
- [x] `applyAgentSplitWidth` toggles `agents-split-dense` / `agents-split-minimal` on
      `#agents-split` for the rendered clamped width, and clears both in full mode and when the
      split has zero width.
- [x] The session title button tooltip carries the session name; the session title carries
      `data-initial` (first character of the session name, uppercased) and a session tone class.
- [x] Dense mode CSS: single-line cards, status pill and non-pill status collapsed to a dot,
      worker badge, Home and Tickets rows, field labels hidden, compact filter select, compact
      section pager.
- [x] Minimal mode CSS: borderless transparent rows, tinted initial avatar via `::before`,
      hidden status cell, plain section badge text, hidden filter row, compact section pager.
- [x] All new CSS is scoped under the desktop split layout; narrow layout and full-width Agents
      table are unchanged.
- [x] Frontend tests cover the pure helper, the class toggling in the DOM harness (full, dense,
      minimal, and restored to full when dragged back / double-click reset), and CSS contract
      assertions for both modes.
- [x] `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh` passes.

## Out of Scope

- Narrow/mobile layout changes.
- Collapse-to-rail and header-picker variants (prototype only).
- Changes to stored width defaults, clamping or keyboard step.

## Validation

- `node --test scripts/frontend-test.js`
- `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh`
- No browser verification required; CSS contract tests pin the selectors.
