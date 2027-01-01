**Status:** done

## Problem Statement

The Agent Chat Diff view fixes its layout: a Changed Files sidebar takes a fixed 1fr share against
the diff pane's 3fr, with no way to widen the diff. The diff toolbar's Back, Normal and Branch
buttons look alike and heavy, the Branch-mode Repository / Base Branch / Target Branch controls are
raw selects with oversized labels, and the toolbar repeats a Refresh button that the app header
already provides.

## Solution

On desktop the Diff view's Changed Files sidebar and diff pane become a resizable split driven by a
visible vertical slide bar between them, collapsing to a slim strip when the slide bar is dragged to
its left limit so the diff can take almost the full width. The slide bar is the only split control:
drag, keyboard and double-click on it resize, collapsed state is restored by clicking or dragging
the docked slide bar right, and the width and collapsed state persist across reloads.

The toolbar becomes quiet controls: Back as an icon-and-label ghost pill, Normal/Branch as one
outlined pill switch with icons and a sliding ink thumb. In Branch mode, Repository, Base Branch and
Target Branch become right-aligned quiet value triggers with custom dropdown menus. The per-view
Refresh button is removed; the app header Refresh (which already refreshes the diff) stays.

## Repos

- ticketbox — base `main`

Branch recorded from the current ticket worktree `ticket-VS5DZHD0`; there is no separate
integration branch for this ticket.

## User Stories

1. As a desktop user, I want a visible vertical slide bar between the Changed Files sidebar and the
   diff pane in the Agent Chat Diff view, so that I can tell the split is adjustable and where to
   grab it.
2. As a desktop user, I want to drag the slide bar to resize the sidebar live and give the diff the
   width it needs, so that I can read long diff lines without leaving the page.
3. As a desktop user, I want the sidebar to stop at a small minimum width (8rem) and stop growing
   before the diff pane gets narrower than 20rem, so that neither pane becomes unusable.
4. As a desktop user, I want dragging the slide bar all the way left and releasing to collapse the
   sidebar to a slim strip, so that the diff can take almost the full width.
5. As a desktop user, I want the slide bar to stay docked at the left edge of the diff pane when
   collapsed, with a right chevron showing it expands, so that I can bring the file list back.
6. As a desktop user, I want clicking the collapsed slide bar or dragging it right to expand the
   sidebar and restore my last real width, so that I do not lose the split I set.
7. As a desktop user, I want collapse and expand to animate smoothly (about 160ms), with no
   animation during drag or on page load, so that the transition is clear and draggable without lag.
8. As a desktop user, I want my chosen width and collapsed state remembered across reloads and app
   restarts, and a too-large stored width clamped without losing my preference, so that the layout
   stays as I left it.
9. As a keyboard user, I want the slide bar focusable with separator semantics, adjustable with Left
   and Right arrows by 16px, and toggled collapsed/expanded with Enter or Space, so that I can
   resize without a pointer.
10. As a desktop user, I want double-clicking the slide bar when expanded to reset the split to its
    default layout and clear the stored width, so that I can recover the default in one action.
11. As a user, I want the Diff toolbar Back button to read as navigation (quiet ghost pill with a
    left chevron and "Back"), not a peer mode button, so that I can tell it apart from the diff mode.
12. As a user, I want Normal/Branch to be one outlined pill switch with icons and a sliding thumb,
    so that the current diff mode is obvious at a glance.
13. As a Branch-mode user, I want Repository, Base Branch and Target Branch shown as quiet value
    triggers with the value and a chevron, and dropdown menus for options, so that the branch
    controls no longer look like raw oversized selects.
14. As a Branch-mode user, I want the branch dropdown menus to open, close with Escape or an
    outside click, and show the selected option, so that choosing a repository or branch stays
    quick.
15. As a user, I want the per-view Diff Refresh button removed while the app header Refresh still
    refreshes the diff, so that the toolbar has no duplicate refresh control.
16. As a narrow or mobile user, I want no slide bar and the existing stacked layout and wrapped
    toolbar kept, so that the mobile Diff view behaves as today.

## Implementation Decisions

- Scope is the desktop Agent Chat Diff view (Normal and Branch modes) above the existing 48.0625rem
  breakpoint. Narrow/mobile layout stays stacked with no slide bar; the toolbar keeps wrapping as
  today.
- The split layout mirrors the existing Agents tab split separator conventions (visible handle in
  the gap, pointer capture drag, clamps, keyboard 16px steps, double-click reset, local storage via
  safe storage helpers), extended with the drag-to-collapse rail behaviour decided in the
  prototype.
- Layout values:
  - Default split: sidebar 1fr, 12px gap column holding the handle, diff pane 3fr.
  - Expanded sidebar minimum 8rem (128px); diff pane minimum 20rem (320px); sidebar maximum is the
    container width minus the 12px gap and the 20rem diff minimum.
  - Collapsed sidebar strip width 36px; gap 12px; collapsed grid is `2.25rem minmax(0, 1fr)` with a
    12px gap.
  - Keyboard step 16px.
- Interaction rules:
  - Expanded drag left clamps at 8rem while dragging; releasing with raw width at or below 8rem
    snaps collapsed to the 36px strip. Releasing above 8rem keeps the dragged width.
  - Collapsed drag right expands and sets width live from the 8rem minimum; drag left while
    collapsed does nothing. A click (pointer up without drag) on the collapsed handle expands to
    the stored width.
  - Double-click on the handle: expanded resets width to the default split and clears the stored
    width; collapsed expands to the stored width (no reset).
  - Arrow Left/Right resize by 16px within bounds while expanded; ArrowLeft at the minimum stays at
    the minimum (does not collapse); ArrowRight from collapsed expands. Enter and Space toggle
    collapse/expand.
  - Collapse/expand animates grid-template-columns over 160ms ease, with content fading; the
    transition is disabled while dragging and on initial mount so reload never animates from
    default to the stored width.
- Collapsed presentation: the sidebar becomes a non-interactive 36px strip showing a file-count
  badge and a vertical file label; the 12px handle stays visible and focusable at the left edge of
  the diff pane, rendering a grip pill plus a right-pointing chevron, accent on hover/focus/drag.
- Accessibility: the handle is a `role="separator"` element with `aria-orientation="vertical"`,
  `tabindex="0"`, `aria-valuemin` (128 expanded, 36 collapsed), `aria-valuemax` (current maximum),
  `aria-valuenow`, `aria-valuetext` ("Expanded" / "Collapsed"), and a Title Case accessible label
  that switches between "Resize Changed Files Split" and "Expand Changed Files Split"; its title
  matches. Cursor is col-resize with touch-action none and pointer capture during drag; a body
  dragging class applies col-resize everywhere and disables text selection and transitions.
- Persistence: width in local storage key `ticketbox.diff-split-width` and collapsed flag in
  `ticketbox.diff-split-collapsed` ("1" collapsed, "0" expanded). The collapsed rail width is never
  stored as the preferred width; the last real width stays so expanding restores it. Missing,
  non-numeric, non-finite or non-positive stored widths fall back to the default split. Storage
  read/write failures degrade silently with the existing storage helpers.
- Toolbar (prototype variant C, quiet switch):
  - Back is a ghost pill button (chevron-left icon plus "Back" label, muted text, transparent
    background, rounded pill hover/active/focus-visible states), keeping its existing click
    behaviour.
  - Normal/Branch is one outlined pill switch (`role="group"`, accessible label "Diff Mode") with a
    3px padded track, 999px radius, an ink thumb that slides 190ms cubic-bezier(.3, .7, .4, 1), and
    two buttons carrying inline icons (rows for Normal, git branch for Branch) plus labels. Both
    buttons keep `aria-pressed`; the active label inverts to the surface colour and is semibold
    over the thumb.
  - Desktop toolbar is a three-column grid: Back left, mode switch centred, branch controls right
    (empty in Normal mode). Narrow breakpoint keeps the existing wrapping order.
  - Remove the per-view Refresh button and its CSS, disabled-state wiring and narrow-layout ordering.
    The app header Refresh stays the only refresh control and continues to refetch the diff through
    the existing active-tab refresh path.
- Branch controls (prototype variant C, quiet value triggers):
  - Three quiet trigger buttons right-aligned: muted prefix label plus current value plus a small
    down chevron — `Repo <repository>`, `Base <branch>`, `Target <branch>` — transparent at rest,
    surface tint on hover and while expanded, 30px height, 8px radius. Each trigger has an
    accessible label naming the full field and value (for example `Repository: ticketbox`),
    `aria-haspopup="listbox"` and `aria-expanded`.
  - Each trigger opens a custom dropdown menu anchored below it, right-aligned, with a Title Case
    heading (`Repository`, `Base Branch`, `Target Branch`), a list of options (`role="option"`,
    `aria-selected`), a check mark on the selected option, accent-tinted selected row, Escape and
    outside click closing it, and selecting an option updating the trigger and invoking the same
    repository / base / target change handling as today.
  - Option sources, placeholders ("Select Branch") and visibility/disabled rules stay as today:
    triggers are shown only when branch controls are applicable and disabled/hidden while loading
    or when no repository is selected.
  - The app's existing dark/light theme variables style all new controls; no hard-coded colours
    outside the theme tokens.
- Frontend-only change: no API, database schema, config, server or embedded-data changes. The
  throwaway prototype files are not part of the shipped change.

## Testing Decisions

- Prefer behaviour-level tests at existing seams:
  - Pure width/collapse logic in the shared frontend logic module (bounds, clamp, stored-width
    parsing, collapse-on-release decision, keyboard step, expand-from-collapsed width) with unit
    tests in the existing frontend test suite.
  - DOM harness tests in the existing frontend test suite for the diff view: separator element and
    ARIA attributes, pointer drag, drag-to-min release collapse, click/drag-right expand, keyboard
    Enter/Space/arrows, double-click reset, local storage writes/removals, mode switch
    `aria-pressed` and thumb state, custom branch trigger open/close/selection wiring, absence of a
    diff toolbar Refresh button, and header Refresh still calling the diff refresh path.
  - CSS/markup contract checks in the same suite for the split grid, handle and collapsed strip
    rules, 160ms transition and drag/no-animation guards, three-column toolbar grid, pill switch
    and quiet trigger/menu rules, and removal of the diff refresh rules.
- Keep tests asserting external behaviour and existing conventions rather than implementation
  details; follow prior art from the Agents split separator tests and the existing Agent Chat diff
  DOM/CSS tests.
- Agreed test seams: pure split logic in the shared frontend logic module, the existing frontend
  DOM harness and CSS contract checks, plus a real-browser verification pass (isolated backend,
  seeded diff, desktop and 390x844 narrow viewport) for drag, collapse/expand, persistence, toolbar
  look and no horizontal overflow.
- TDD applies: write failing tests first at the agreed seams, then implement.

## Required Skills

None — AGENTS.md already requires `miso` for every task in this repo; the dev-flow lane drives
`tdd` and `code-review`. Frontend verification follows the repo's frontend verification doc.

## Acceptance Criteria

- [x] Desktop Diff view shows a visible vertical slide bar between the Changed Files sidebar and the
      diff pane; drag resizes the sidebar live, clamped between 8rem and the maximum leaving 20rem
      for the diff pane.
- [x] Dragging the slide bar to its left limit and releasing collapses the sidebar to a 36px strip
      with a smooth 160ms transition; the slide bar stays docked at the diff pane's left edge with a
      chevron, and clicking or dragging it right expands and restores the last real width.
- [x] Double-click resets the expanded split to the default 1fr/3fr layout and clears the stored
      width; expanded width and collapsed state persist in `ticketbox.diff-split-width` and
      `ticketbox.diff-split-collapsed` and restore on reload without load animation; transitions are
      disabled during drag.
- [x] The handle exposes separator semantics (role, orientation, label, aria-valuemin/max/now/text),
      keyboard arrows resize by 16px without collapsing at the minimum, ArrowRight expands when
      collapsed, and Enter/Space toggle collapse/expand.
- [x] The Diff toolbar shows Back as a chevron ghost pill and Normal/Branch as one outlined pill
      switch with icons and a sliding thumb; the per-view Refresh button and its wiring/CSS are
      removed while the header Refresh still refreshes the diff.
- [x] Branch mode shows Repository, Base Branch and Target Branch as quiet value triggers with
      custom dropdown menus (heading, options, selected check, Escape/outside close, selection
      applied) and keeps the existing option sources, placeholders and show/disable rules.
- [x] Narrow/mobile layout at or below 48rem keeps the stacked layout with no slide bar and the
      existing wrapping toolbar; no horizontal overflow at desktop or 390x844.
- [x] Frontend tests (logic, DOM harness, CSS contract) and the repo check script pass.

## Out of Scope

- Ticket detail/review diff pane layout and its diff table wrapping.
- Workers tab split, Agents tab split, and any other page's toolbar or controls.
- Unwrapping diff code lines or adding horizontal scrolling to the diff table.
- Any backend, API, config, database or embedded asset beyond the frontend page and tests.
- Narrow/mobile split resizing.

## Further Notes

- This changes shipped behaviour from the desktop Agent Chat Diff and branch diff records, which
  fixed the split and used the previous toolbar/refresh controls; those shipped specs stay as
  reviewed.
- Prototype decisions, confirmed by the user: slide-bar prototype variant B (collapsible rail, slide
  bar as the only control, 8rem minimum), toolbar prototype variant C (Quiet Switch, no per-view
  refresh), branch-controls prototype variant C (Quiet Value Triggers). Prototypes are throwaway
  and are not committed to the main branch.
