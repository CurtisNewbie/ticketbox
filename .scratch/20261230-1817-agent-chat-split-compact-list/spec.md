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

The left session list in the desktop Agents split has two density modes, chosen from the
rendered left panel width (the clamped `--agents-split-left-width` value):

- **full** at 20rem (320px) and above: current cards, unchanged.
- **compact** below 20rem, down to the 16rem minimum: rows lose their card border and
  background (transparent, `4px 6px` padding, hover background, selected keeps the accent row
  highlight). Each row is two lines: line one shows a tinted initial avatar drawn by a CSS
  `::before` from the session title's `data-initial` (first letter of the session name,
  uppercased) and its session tone class, the ellipsised title (tooltip carries the full session
  name) and the unread dot; line two shows the chat's Home value under the title, aligned with
  it, as a 9px house icon plus 10px muted text (ellipsised, tooltip carries the full Home). The
  status cell, worker badge, Tickets row and field labels are hidden. Section badge text becomes
  small plain uppercase text without the pill background; the section pager stays usable in a
  compact form. This is prototype variant C (`prototype-agents-split-compact-home`).

The earlier prototype's "dense" tier (status dots, bordered single-line cards, pill badges) was
removed: its look differed from the approved minimal rows, and one compact look now holds from
20rem down to 16rem.

Both modes apply only inside the desktop split layout (`@media (min-width: 48.0625rem)` under
`main.agents-split`). The narrow/mobile layout and the full-width Agents table are unchanged.
The split drag, keyboard arrows, double-click reset and persisted preferred width behave as
before; density follows the rendered (clamped) width while dragging.

The threshold is a px constant in `ticket-logic.js` next to the existing `AGENT_SPLIT_*`
constants: `AGENT_SPLIT_COMPACT_WIDTH_PX = 320`. A pure helper `agentSplitListMode(widthPx)`
returns `'full'` or `'compact'`; a missing, non-finite or non-positive width returns `'full'`
(hidden split is never marked compact).

## Acceptance Criteria

- [x] A pure `agentSplitListMode(widthPx)` helper maps >=320px to `full`, <320px to `compact`,
      and non-finite, <=0 or missing width to `full`, with the named threshold constant exported
      from the logic module.
- [x] `applyAgentSplitWidth` toggles `agents-split-compact` on `#agents-split` for the rendered
      clamped width, and clears it in full mode and when the split has zero width.
- [x] The session title button tooltip carries the session name; the session title carries
      `data-initial` (first character of the session name, uppercased) and a session tone class.
- [x] Compact mode CSS: transparent borderless two-line rows, tinted initial avatar via
      `::before`, Home value line under the title with house icon and ellipsis, hidden status
      cell, worker badge, Tickets row and field labels, plain uppercase section badge, compact
      section pager.
- [x] All new CSS is scoped under the desktop split layout; narrow layout and full-width Agents
      table are unchanged.
- [x] Frontend tests cover the pure helper, the class toggling in the DOM harness (full, compact,
      restored to full when dragged back / double-click reset), and CSS contract assertions for
      compact mode.
- [x] `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh` passes.

## Out of Scope

- Narrow/mobile layout changes.
- Collapse-to-rail and header-picker variants (prototype only).
- Changes to stored width defaults, clamping or keyboard step.

## Validation

- `node --test scripts/frontend-test.js`
- `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh`
- No browser verification required; CSS contract tests pin the selectors.
