**Status:** done

## Problem Statement

On desktop, the Agents tab split view keeps the full session cards in the left panel at every
width down to the 16rem minimum. Below about 20rem the cards wrap: the session title fights the
status pill, the Home and Tickets rows stack under the title, and little room is left for
content.

Prototype `prototype-agents-split-compact-status` variant B ("compact status pill pinned right
on line two") is the chosen approach: Home stays left on line two and the status pill sits
right-aligned on line two. Detached rows do not show non-pill attached text because they are
already detached; detached rows with a real status pill still show that pill.

## Design

The left session list in the desktop Agents split always uses the compact two-line layout at
every left panel width, from the 16rem minimum up to the maximum clamp. There is no full-card
mode and no width threshold.

Rows lose their card border and background (transparent, `4px 6px` padding, hover background,
selected keeps the accent row highlight). Each row is two lines: line one shows a kind tile
drawn by a CSS `::before` from the session title's `data-kind`, carrying a single kind letter:
`W` when the chat is a Worker session, else `T` when it is attached to at least one ticket, else
`C` for a plain chat. Worker wins over Ticket, so there is no dual `WT` badge. The 18px tile
colour is fixed per kind and does not follow session status: `W` is purple (`--status-purple-*`),
`T` is blue (`--accent-bg`, `--status-blue-border`, `--accent-text`) and `C` is neutral
(`--surface`, `--border`, `--text-muted`), through `--kind-bg`, `--kind-border` and `--kind-text`
mapped under the desktop split rule. Status is shown only by the line-two status pill or muted
state text, which keep their session tone colours. Line one also shows the ellipsised title
(tooltip carries the full session name) and the unread dot; line two shows the chat's Home value on the
left under the title as a 9px house icon plus 10px muted text (flexible, ellipsised, tooltip
carries the full Home), and the status cell right-aligned on line two. The compact status pill
mirrors prototype variant B: 15px height, `0 5px` padding, 3px gap, 10px text, 13px line
height, 999px radius; waiting pills use a 1.5px border and 600 weight; pill icons are 10px and
spinners 8px with a 1.5px border; pill labels ellipsise. Attached rows without a pill show the
muted state text right-aligned at 10px with ellipsis. Detached section rows hide the status
cell when the view has no status pill (for example Not Running); detached rows with a real
status pill (Idle, Working, Waiting, Error) still show it. The worker badge, Tickets row and
field labels are hidden. Section badge text becomes small plain uppercase text without the
pill background; the section pager stays usable in a compact form.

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
      `data-kind` with a single kind letter (`W` Worker, `T` attached ticket, `C` plain chat,
      priority W > T > C, no `WT` dual badge) and a session tone class.
- [x] Compact CSS: transparent borderless two-line rows, kind tile via `::before` with fixed
      per-kind colours (W purple, T blue, C neutral, independent of session status tone; the
      tile does not use `--session-bg`, `--session-text` or `--session-border`), Home value on
      line two with house icon, flexible width and ellipsis, compact status pill right-aligned
      on line two (prototype variant B sizes and waiting style) owning status colour, muted
      attached state text, hidden worker badge, Tickets row and field labels, plain uppercase
      section badge, compact section pager.
- [x] Detached split section rows hide the status cell when the view has no status pill; detached
      rows with a real status pill (Idle/Working/Waiting/Error) keep showing it. Attached rows
      keep showing a pill or muted state text.
- [x] All compact CSS is scoped under the desktop split layout; narrow layout and full-width
      Agents table are unchanged, including their status cells.
- [x] Frontend tests cover `agentSplitKindLetter` (W/T/C, Worker priority over Ticket, attached
      counts, missing or malformed views, removed `agentSplitInitial`), the `data-kind` compact
      split session title in rendered split rows, the compact CSS contract scoped to the desktop
      split including fixed per-kind tile colours and no status tone variables on the tile,
      status pill rendering and detached non-pill suppression in split rows, unchanged narrow
      and full-width status cells, the absence of the removed class and helper, and the split
      handle drag, keyboard, double-click reset and resize width behavior.
- [x] `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh` passes.

## Out of Scope

- Narrow/mobile layout changes.
- Status pill changes outside the desktop split compact list.
- Changes to stored width defaults, clamping or keyboard step.

## Validation

- `node --test scripts/frontend-test.js`
- `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh`
- No browser verification required; CSS contract tests pin the selectors.
