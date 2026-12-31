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

The left session list in the desktop Agents split always uses the compact two-line layout at
every left panel width, from the 16rem minimum up to the maximum clamp. There is no full-card
mode and no width threshold.

Rows lose their card border and background (transparent, `4px 6px` padding, hover background,
selected keeps the accent row highlight). Each row is two lines: line one shows a tinted
initial avatar drawn by a CSS `::before` from the session title's `data-initial` (first letter
of the session name, uppercased) and its session tone class, the ellipsised title (tooltip
carries the full session name) and the unread dot; line two shows the chat's Home value under
the title, aligned with it, as a 9px house icon plus 10px muted text (ellipsised, tooltip
carries the full Home). The status cell, worker badge, Tickets row and field labels are
hidden. Section badge text becomes small plain uppercase text without the pill background; the
section pager stays usable in a compact form. This is prototype variant C
(`prototype-agents-split-compact-home`).

The styling applies only inside the desktop split layout (`@media (min-width: 48.0625rem)`
under `main.agents-split`). The narrow/mobile layout and the full-width Agents table are
unchanged. The split drag, keyboard arrows, double-click reset and persisted preferred width
behave as before.

## Acceptance Criteria

- [x] The desktop split left session list uses the compact two-line row layout at every width,
      with no full-card mode, no width threshold constant and no list-mode helper in the logic
      module.
- [x] `applyAgentSplitWidth` sets only the clamped left width and the handle aria bounds, with
      no list-mode class toggling.
- [x] The session title button tooltip carries the session name; the session title carries
      `data-initial` (first character of the session name, uppercased) and a session tone class.
- [x] Compact CSS: transparent borderless two-line rows, tinted initial avatar via `::before`,
      Home value line under the title with house icon and ellipsis, hidden status cell, worker
      badge, Tickets row and field labels, plain uppercase section badge, compact section pager.
- [x] All compact CSS is scoped under the desktop split layout; narrow layout and full-width
      Agents table are unchanged.
- [x] Frontend tests cover the compact CSS contract scoped to the desktop split, the absence of
      the removed class and helper, and the split handle drag, keyboard, double-click reset and
      resize width behavior.
- [x] `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh` passes.

## Out of Scope

- Narrow/mobile layout changes.
- Collapse-to-rail and header-picker variants (prototype only).
- Changes to stored width defaults, clamping or keyboard step.

## Validation

- `node --test scripts/frontend-test.js`
- `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh`
- No browser verification required; CSS contract tests pin the selectors.
