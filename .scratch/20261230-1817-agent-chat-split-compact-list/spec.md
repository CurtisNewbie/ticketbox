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

The left session list in the desktop Agents split has two states and no intermediate widths:
the fixed 36px icon rail or the compact two-line list from 112px (7rem, the red-line compact
minimum) up to the maximum clamp. Nothing renders between 37px and 111px. A stored width below
112px snaps to the rail (36px), including a stored 36px when reopened and stored 100 or 111px;
a stored 112px opens compact at 112px. `AGENT_SPLIT_RAIL_WIDTH_PX` is 36 and
`AGENT_SPLIT_MIN_LEFT_PX` is 112; `agentSplitWidthBounds` returns the compact bounds
`{min: 112, max: max(112, total - 12 - 320)}`. `agentSplitClampWidth` maps invalid or
non-positive values to the 352px default, values below 112px to 36px, and values from 112px
onward into the compact bounds. `agentSplitIsRail(width)` is true for numeric values greater
than 0 and less than 112px.

Keyboard arrows snap straight between the two states. ArrowLeft steps compact width down by
16px and snaps to the rail 36px when the result falls below 112px (128px steps to 112px
compact; 112px steps to the rail 36px); ArrowLeft from the rail stays at 36px; ArrowRight from
the rail snaps straight to the compact minimum 112px clamped; ArrowRight from compact steps
+16px within the compact clamp. During pointer drag from compact, a raw width below 112px
snaps immediately to 36px and rebases the drag start so further dragging behaves from the rail.
During pointer drag from the rail, left or small right movement stays at 36px; right movement
beyond the `AGENT_SPLIT_RAIL_RELEASE_PX` 6px dead zone snaps straight to the compact minimum
112px and rebases the drag start so continued right drag widens the compact list smoothly. The
snapped width is persisted on pointerup. While a split drag is active, pointerdown clears any
existing selection and adds the `agents-split-dragging` class to `document.body`; pointerup or
pointercancel removes it, including no-move drags and repeated drags. Global CSS on
`body.agents-split-dragging` and its descendants sets `user-select: none` and
`-webkit-user-select: none`, and the body uses `cursor: col-resize`, so text cannot be selected
in either pane while dragging with no visual change at rest. `applyAgentSplitWidth` toggles the
`agents-split-rail`
class on `#agents-split` for rail widths and the `agents-split-narrow-compact` class when
compact and width is below 256px (112..255px, never in rail), sets the CSS left-width variable,
and sets handle aria attributes: `aria-valuemin` is 36, `aria-valuemax` is the compact maximum
and `aria-valuenow` is the current width. A stored 36px reopens the rail; double-click reset
returns to 352px compact and removes both classes. Resize and all width helpers use the same
clamp and class projection.

At compact widths the left session list always uses the two-line layout from the 112px minimum
up to the maximum clamp. Rows lose their card border and background (transparent, `4px 6px`
padding, hover background, selected keeps the accent row highlight). Each row is two lines:
line one shows a kind tile drawn by a CSS `::before` from the session title's `data-kind`,
carrying a single kind letter: `W` when the chat is a Worker session, else `T` when it is
attached to at least one ticket, else `C` for a plain chat. Worker wins over Ticket, so there is
no dual `WT` badge. The 18px tile colour is fixed per kind and does not follow session status:
`W` is purple (`--status-purple-*`), `T` is blue (`--accent-bg`, `--status-blue-border`,
`--accent-text`) and `C` is neutral (`--surface`, `--border`, `--text-muted`), through
`--kind-bg`, `--kind-border` and `--kind-text` mapped under the desktop split rule. Status is
shown only by the line-two status pill or muted state text, which keep their session tone
colours. Line one also shows the ellipsised title (tooltip carries the full session name) and
the unread dot; line two shows the chat's Home value on the left under the title as a 9px house
icon plus 10px muted text (flexible, ellipsised, tooltip carries the full Home), and the status
cell right-aligned on line two. The compact status pill mirrors prototype variant B: 15px
height, `0 5px` padding, 3px gap, 10px text, 13px line height, 999px radius; waiting pills use a
1.5px border and 600 weight; pill icons are 10px and spinners 8px with a 1.5px border; pill
labels ellipsise. Attached rows without a pill show the muted state text right-aligned at 10px
with ellipsis. Detached section rows hide the status cell when the view has no status pill (for
example Not Running); detached rows with a real status pill (Idle, Working, Waiting, Error)
still show it. The worker badge, Tickets row and field labels are hidden. Section badge text
becomes small plain uppercase text without the pill background; the section pager stays usable
in a compact form. In the narrow compact range (112..255px, `agents-split-narrow-compact`), the
section header hides the count, shrinks its gap and padding, lets the badge/title ellipsise,
hides pager info, shrinks pager buttons to 14px and hides single-page pagers through
`is-single-page`, while multi-page prev/next controls remain usable. The Home cell drops its
23px left indent so line two fits at 112px; the status cell keeps its 60% maximum and pill or
muted state labels ellipsise cleanly, and line-one title truncation stays on the button
ellipsis.

At the 36px rail width, rows keep only the centered 18px fixed-colour W/T/C kind tile
(`::before`, `[data-kind]` colours preserved) with the status marker overlaid on the tile
bottom-right: an 11px circle on a surface background with a `0 0 0 1.5px var(--surface)` ring
at `left: calc(50% + 2px); bottom: 2px`. The status pill becomes an 11px circle using status
colour (`background: var(--session-text)`, `color: var(--session-bg)`,
`1px solid var(--session-border)`, radius 50%, 7px glyph, 9px spinner using `--session-bg`);
attached Running gray becomes a 7px muted ring; detached non-pill rows have no status cell and
no marker. In the rail the unread dot is a 6px `var(--danger)` corner dot at the tile
bottom-left with a 1px surface border (`top: auto; right: auto; left: -3px; bottom: -3px`);
the compact unread dot stays inline beside the title at 8px. The row is centered, transparent,
borderless, at least 30px high, `5px 4px`
padding, 7px radius; hover uses surface-alt with an inset border ring; selected uses the accent
row background with the inset accent marker; `tr:focus-within` shows a 2px accent outline at
-2px offset. tbody gap is 2px and list/sections padding is 2-4px. The row title, Home text,
worker badge, ticket row and labels are hidden. The session button stays focusable and
clickable but visually clipped to 1px so tile/row clicks use the existing row click handler and
keyboard Enter opens the chat; `sessionButton.title` remains the session name. In compact rows
the session title and row keep the native tooltip with session name, Home, kind label, status
label and Unread when unread; the status pill keeps its own title and aria label. Section title,
badge and count are hidden, and a thin border separates sections; section
nodes carry a `Label · N chats` title tooltip. The section pager adds `is-single-page` when both
buttons are disabled, and the rail hides that pager, centers remaining pager controls as 14px
buttons and hides pager info. Empty-state and error text is visually flattened in the rail so
nothing overflows the 36px width while errors and empty states stay functional. The rail, left
panel, sections and tables keep `min-width: 0` and no horizontal overflow.

Both compact and rail desktop split rows show a Worker live pulse dot on the W tile when
`agentSplitWorkerLive(view)` is true: `view.worker.visible === true` and the worker session
state is `active` or `finish_requested`, derived from the worker session state presentation live
flag. The dot is a 6px `var(--status-purple-text)` circle with a 1px surface ring, positioned at
the top-right corner of the 18px tile (`top: -3px; left: 15px` relative to the relative
sessionTitle, `z-index: 2`, pointer-events none) with a slight overhang, and pulses softly with
`agent-split-worker-live-pulse` at 1.4s ease-in-out (`opacity` 1 to .35, `scale` 1 to .8). Under
prefers-reduced-motion the animation is none and the dot stays visible static. Finished, paused,
unknown or missing worker state, malformed views, and T or C rows show no dot; a finished Worker
attached to a ticket keeps the W tile but shows no pulse. The dot is hidden outside the desktop
split layout (narrow/mobile and full-width table unchanged) and is appended inside `sessionTitle`
as an `aria-hidden` decoration with no layout impact.

In the rail, hovering (`pointerenter`/`mouseenter`) a row or focusing its session button
(`focusin`) shows one shared custom tooltip appended to `document.body` (`role="tooltip"`,
id `agents-split-rail-tooltip`, `hidden` at rest): fixed position right of the row +10px with
left fallback when it overflows the viewport, clamped left/top >= 8px and top <= innerHeight -
tipHeight - 8px, pointer-events none, z-index 1200, max-width 300px, using the prototype
tokens (8px 10px padding, border/radius/surface/shadow), title 12px 600, home 11px with a 10px
house SVG, meta 11px wrapping, 14px fixed-colour W/T/C tile, purple 6px live dot with surface
ring, status tone colours via `.session-tone-*` with existing icon/glyph/spinner and 7px muted
ring for non-pill status, 6px danger Unread dot, note 10px faint, light/dark tokens, and
reduced-motion spinner disable. Content comes from the exported pure model
`agentSplitRailTooltip(view, sectionKey, unread)`: title = session name; optional Home line
omitted when home is empty; meta kind letter/label/live flag; status kind/label/tone/icon/glyph
using `status.label` for pills and `stateLabel` for non-pill or null status; Unread only when
the row's unread dot condition (`agentChatUnreadDotVisible`) is true; and note: W `Created by
Worker · <state> · not finished|no pulse` with attached count when >0 and `pulse dot top-right
of tile` only when live (finished worker attached again keeps W but `finished · no pulse ·
attached to 1 ticket`), T `Attached to N ticket(s)` plus ticket titles when present, C `Plain
chat · no Worker, no ticket attached`, plus ` · detached, no status marker` when detached
without a pill status. While shown, native title attributes inside the hovered/focused row are
temporarily removed and restored on hide, `aria-describedby="agents-split-rail-tooltip"` is set
on the row and session button and removed on hide, and the tooltip hides on pointerleave/
focusout, Escape keydown, rail list scroll, window resize, rail class removal in
`applyAgentSplitWidth`, and row re-render/removal. Compact, table and mobile rows keep native
titles only.

The styling applies only inside the desktop split layout (`@media (min-width: 48.0625rem)`
under `main.agents-split`), with narrow compact rules scoped under
`main.agents-split #agents-split.agents-split-narrow-compact` and rail rules scoped under
`main.agents-split #agents-split.agents-split-rail`. The narrow/mobile layout and the full-width
Agents table are unchanged.

## Acceptance Criteria

- [x] The desktop split left session list has the two-state width model: rail at 36px or
      compact from 112px to the compact maximum, with no 37..111px intermediate widths, no
      full-card mode, no width threshold constant and no list-mode helper.
- [x] `AGENT_SPLIT_RAIL_WIDTH_PX` is 36 and `AGENT_SPLIT_RAIL_RELEASE_PX` is 6;
      `AGENT_SPLIT_MIN_LEFT_PX` is 112 and `agentSplitWidthBounds` returns compact bounds
      `{min: 112, max}`. `agentSplitClampWidth` maps invalid values to 352, values below 112 to
      36 and compact values into the compact bounds; `agentSplitIsRail` detects rail widths
      below 112px, and stored 100/111 -> 36, stored 112 opens compact at 112.
- [x] `agentSplitKeyboardWidth` steps compact by 16px per arrow, snaps compact-left below 112px
      to 36px (128 -> 112, 112 -> 36), keeps ArrowLeft at 36px, snaps ArrowRight from 36px to
      the compact minimum 112px and clamps compact rights at the maximum; unknown keys leave
      width unchanged.
- [x] Pointer drag snaps a compact raw width below 112px to 36px with drag rebase, holds the
      rail through left and at most 6px right movement, snaps straight to 112px beyond the
      dead zone with drag rebase, continues widening smoothly and persists the snapped width
      on pointerup while keeping pointer capture guards.
- [x] Active split drags add `agents-split-dragging` to `document.body` and clear any current
      selection on valid left-button pointerdown; the class is removed on pointerup and
      pointercancel including no-move drags and multiple drags. Global CSS applies
      `user-select: none` and `-webkit-user-select: none` to `body.agents-split-dragging` and
      its descendants, with `cursor: col-resize` on the body and no change at rest.
- [x] `applyAgentSplitWidth` toggles `agents-split-rail` and `agents-split-narrow-compact`
      (compact 112..255px only) on `#agents-split`, sets only the CSS left width and handle
      aria bounds (`aria-valuemin` 36, compact `aria-valuemax`, `aria-valuenow` current width);
      stored 36px reopens the rail, stored 100px clamps to 36px, stored 112px opens compact,
      reset returns to 352px compact without either class, and resize and keyboard use the
      same clamp and class projection.
- [x] The session title carries `data-kind` with a single kind letter (`W` Worker, `T`
      attached ticket, `C` plain chat, priority W > T > C, no `WT` dual badge) and a session
      tone class; `sessionButton.title` remains the session name.
- [x] `agentSplitWorkerLive(view)` is true only when `view.worker.visible === true` and worker
      state is `active` or `finish_requested`; finished, paused, unknown/no-state, non-worker
      T/C and malformed views return false.
- [x] Desktop split rows append `<span class="agent-split-worker-live-dot" aria-hidden="true">`
      inside `sessionTitle` only for live Worker views; active and finish_requested W rows show
      one dot, while finished W (including finished Worker attached again with the W tile),
      paused W, T and C rows show none; row tooltips and `sessionButton.title` stay unchanged.
- [x] Compact CSS: transparent borderless two-line rows, kind tile via `::before` with fixed
      per-kind colours (W purple, T blue, C neutral, independent of session status tone; the
      tile does not use `--session-bg`, `--session-text` or `--session-border`), Home value on
      line two with house icon, flexible width and ellipsis, compact status pill right-aligned
      on line two (prototype variant B sizes and waiting style) owning status colour, muted
      attached state text, hidden worker badge, Tickets row and field labels, plain uppercase
      section badge, compact section pager; the first session cell keeps `overflow: visible`
      so tile overhangs (Worker live dot and rail unread dot) render unclipped while the
      session title still truncates through existing min-width/max-width and button ellipsis.
- [x] Narrow compact CSS (112..255px, scoped under the desktop split narrow compact class):
      rows stay in the compact two-line layout with no horizontal overflow at 112px; section
      header hides count, shrinks gap/padding, ellipsises badge/title, hides pager info,
      shrinks pager buttons to 14px and hides single-page pagers while multi-page controls
      remain usable; Home cell removes the 23px indent; status cell keeps max-width 60% and
      pill/state labels ellipsise; title truncates through button ellipsis.
- [x] Icon rail CSS (variant C, scoped under the desktop split rail class): centered transparent
      borderless row with 30px minimum height, 5px 4px padding, 7px radius, hover surface-alt
      with inset border ring, selected accent highlight, `tr:focus-within` accent outline,
      2px tbody gap; only the 18px fixed-colour W/T/C tile and the square-overlaid 11px status
      marker on a surface background with a `0 0 0 1.5px var(--surface)` ring at
      `left: calc(50% + 2px); bottom: 2px`; mini status circle pill with status colour and 7px
      glyph/9px spinner, 7px muted ring for attached Running, no marker for detached non-pill
      rows, and a 6px danger unread dot at the bottom-left corner with 1px surface border;
      title, Home text, worker badge, ticket row and labels hidden; session button clipped to
      1px but still focusable and clickable; compact unread stays inline at 8px.
- [x] Worker live dot CSS is fixed to `var(--status-purple-text)` (not status tone), 6px, top
      -3px and left 15px relative to the relative sessionTitle in compact and rail modes, with a
      1px surface ring, `agent-split-worker-live-pulse` 1.4s ease-in-out soft scale/opacity
      pulse, and reduced-motion `animation: none` keeping the dot visible; base rule is
      `display: none` outside the desktop split.
- [x] Rail sections hide section title, badge and count, separate sections with a thin border,
      mark single-page pagers `is-single-page` and hide them, center remaining 14px pager
      buttons and hide pager info; section nodes carry `Label · N chats` title tooltips;
      compact row native tooltips combine session name, Home, kind label, status label and
      Unread; status pills keep their own title and aria label; empty-state and error text
      cannot overflow the 36px rail while staying functional; left panel, sections and tables
      keep `min-width: 0`.
- [x] `agentSplitRailTooltip(view, sectionKey, unread)` returns title, home, kind letter/label/
      live flag, status kind/label/tone/icon/glyph, unread and note; covers W active, finish
      requested, finished attached, paused, unknown/no state, T with ticket titles, C, empty
      home, pill/non-pill/null status, visible/suppressed unread, detached no-status note and
      malformed views.
- [x] Rail custom tooltip DOM shows on row pointer enter or session button focus, appends one
      shared `#agents-split-rail-tooltip[role="tooltip"]` to body, renders title/Home SVG/meta
      kind/status/live/Unread/note with textContent and fixed kind colours, positions right or
      left with viewport clamps, sets `aria-describedby` on row and button, temporarily removes
      and restores native titles inside the row, and hides on pointerleave/focusout, Escape,
      rail list scroll, resize, rail class removal and row re-render; compact/table/mobile rows
      unaffected.
- [x] Detached split section rows hide the status cell when the view has no status pill;
      detached rows with a real status pill (Idle/Working/Waiting/Error) keep showing it.
      Attached rows keep showing a pill or muted state text.
- [x] All compact and rail CSS is scoped under the desktop split layout; narrow layout and
      full-width Agents table are unchanged, including their status cells.
- [x] Frontend tests cover `agentSplitKindLetter`, the `data-kind` compact split session title
      in rendered split rows, compact and rail CSS contracts scoped to the desktop split
      (fixed kind tile colours, rail variant C overlay marker, unread dot, hidden text, pager),
      rail tooltips and single-page pager marking in rendered split rows, Worker live dot
      helper cases and rendered active/finishing/finished/paused/T/C rows, Worker live dot CSS
      pulse/reduced-motion/scoping and rail unread bottom-left placement, narrow compact CSS
      header/truncation contract and class toggling, status pill rendering and detached
      non-pill suppression, unchanged narrow and full-width status cells, the 112px compact
      width clamp, rail detection, keyboard snapping (128 -> 112 -> 36 and 36 -> 112), pointer
      compact-to-rail snap below 112px, rail dead zone, rail-to-compact snap to 112px,
      continued widening, persistence, reset, resize and stored 36/100/112 behavior, plus
      the drag body-class selection lock contract and add/remove behavior across pointerdown,
      pointerup, pointercancel, no-move and repeated drags, the rail tooltip pure model,
      prototype token CSS contract, reduced-motion spinner, DOM show/hide events, positioning
      fallback/clamp, title suppression/restore and aria-describedby.
- [x] `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh` passes.

## Out of Scope

- Narrow/mobile layout changes.
- Status pill changes outside the desktop split compact list.
- Changes to stored width defaults or compact clamping outside the rail/compact two-state model.
- Custom tooltips outside the desktop split rail; compact, table and mobile rows keep native title tooltips.

## Validation

- `node --test scripts/frontend-test.js`
- `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh`
- No browser verification required; CSS contract tests pin the selectors.
