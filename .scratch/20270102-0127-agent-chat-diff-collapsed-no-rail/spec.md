**Status:** done

## Problem Statement

When the Agent Chat Diff view's Changed Files sidebar is collapsed, it still shows a 36px rail
strip with a file-count badge and a vertical "Files" label. The strip takes width and attention
for no useful content once the file list is hidden, so the collapsed diff is neither clean nor
fully wide.

## Solution

When the sidebar is collapsed, collapse it completely to zero width and show no rail strip or
file count at all. The diff pane then uses the full workbench width except for the 12px slide bar
column, which stays docked at the workbench's left edge with its grip and right chevron so the
sidebar can be expanded again. Everything else about the split behaves as today: drag resize,
8rem expanded minimum, drag-to-minimum release collapse, click or keyboard to expand restoring
the last real width, drag right to expand from the 8rem minimum, double-click rules, keyboard
arrows, persistence and narrow layout.

## Repos

- ticketbox — base `main`

Branch recorded from the current checkout `main`; there is no separate integration branch for
this ticket.

## User Stories

1. As a desktop user, I want the collapsed Changed Files sidebar to take no width and show no rail
   strip, so that the diff pane looks clean and gets the full width.
2. As a desktop user, I want the slide bar still visible at the left edge of the diff pane when
   collapsed, with a right chevron, so that I can tell how to bring the file list back.
3. As a desktop user, I want clicking the collapsed slide bar to expand the sidebar and restore
   my last real width, so that I do not lose the split I set.
4. As a desktop user, I want dragging the collapsed slide bar right to expand and resize from the
   8rem minimum as today, so that resizing still feels the same.
5. As a desktop user, I want collapse and expand to keep their smooth 160ms transition with no
   animation during drag or on page load, so that the change stays clear and responsive.
6. As a desktop user, I want the width and collapsed state remembered across reloads and restarts
   exactly as today, so that my layout survives.
7. As a keyboard user, I want the collapsed slide bar focusable with separator semantics and
   Enter/Space/ArrowRight expanding it as today, so that I can resize without a pointer.
8. As a desktop user, I want double-clicking the slide bar to keep its current rules (reset when
   expanded, expand when collapsed without resetting), so that nothing about recovery changes.
9. As a desktop user, I want the collapsed file list to stay inert and hidden, so that its rows
   cannot be focused or clicked while the sidebar takes no width.
10. As a desktop user, I want the collapsed diff pane to fill the workbench beside the slide bar
    with no horizontal overflow, so that long diff lines use the freed space.
11. As a narrow or mobile user, I want the stacked layout with no slide bar unchanged, so that
    mobile Diff view behaves as today.
12. As a desktop user, I want the toolbar, branch controls and header refresh untouched, so that
    only the collapsed sidebar presentation changes.

## Implementation Decisions

- Scope is the desktop Agent Chat Diff view above the existing 48.0625rem breakpoint. Narrow and
  mobile layout stay stacked with no workbench and no slide bar.
- Collapsed layout: sidebar column 0 width, 12px slide bar column, diff pane taking the rest
  (`0 12px minmax(0, 1fr)`). The workbench keeps its collapsed modifier class and its 160ms
  grid-template-columns transition; the existing drag-time and initial-mount no-transition guards
  stay and cover the remaining picker transition.
- Remove the collapsed rail strip entirely: no count badge, no vertical "Files" label, no strip
  border or background. Its markup, styles and transitions are deleted rather than hidden.
- The collapsed sidebar's file picker stays in the DOM with its current hidden and inert
  behaviour (no focus, no pointer interaction, opacity 0).
- Collapsed slide bar: the same 12px separator column at the workbench's left edge, showing the
  grip pill and right-pointing chevron, `e-resize` cursor, hover/focus/drag accent, focusable,
  label and title "Expand Changed Files Split", `aria-valuetext` "Collapsed". The 36px rail width
  is replaced by collapsed width 0 for `aria-valuemin` and `aria-valuenow`; `aria-valuemax` stays
  the current maximum.
- Expanded state is unchanged: sidebar minimum 8rem (128px), diff pane minimum 20rem (320px),
  default 1fr/12px/3fr, label and title "Resize Changed Files Split", `aria-valuemin` 128,
  `aria-valuetext` "Expanded", keyboard arrows ±16px without collapsing at the minimum.
- Interaction rules unchanged: expanded drag clamps at 8rem live and releasing with raw width at
  or below 8rem collapses; collapsed drag right beyond the existing release threshold expands
  from the 8rem minimum and resizes live; drag left while collapsed does nothing; a click on the
  collapsed handle expands to the stored width; double-click resets when expanded and expands
  without reset when collapsed; Enter and Space toggle collapse/expand.
- Persistence unchanged: `ticketbox.diff-split-width` stores only the last real extended width and
  `ticketbox.diff-split-collapsed` stores the collapsed flag; 0 is never stored as a width;
  expanding restores the stored width or the default when none is stored.
- The shared pure split logic keeps the same seams; the collapsed-width constant becomes 0 (the
  rail width constant is removed or repurposed as the collapsed width).
- No change to the toolbar, branch controls, header refresh, the diff table, or any backend, API,
  config or data.

## Testing Decisions

- Prefer behaviour-level tests at the existing seams:
  - Pure split logic tests in the shared frontend logic module suite, updated for the collapsed
    width constant (0 instead of 36).
  - DOM harness tests in the existing frontend test suite: collapsed workbench renders no rail
    strip element and no file-count label; collapsed separator exposes `aria-valuemin` 0,
    `aria-valuenow` 0 and valuetext "Collapsed"; collapsed picker stays inert; click, drag right,
    keyboard Enter/Space/ArrowRight and double-click expand behaviour still pass; stored width and
    collapsed flag behaviour unchanged.
  - CSS/markup contract checks in the same suite: collapsed grid uses a 0 sidebar column, no
    rail strip selectors remain, transition and drag/no-animation guards still cover the grid and
    picker.
  - Real-browser verification per the repo frontend verification doc (isolated backend, seeded
    diff, desktop and 390x844, light and dark): collapsed workbench shows only the slide bar at
    the left edge with no strip or count, diff pane takes the freed width, expand restores the
    last width, persistence across reload, no horizontal overflow, narrow layout unchanged.
- TDD applies: write failing tests first at the agreed seams, then implement.

## Required Skills

None — AGENTS.md already requires `miso` for every task in this repo; the dev-flow lane drives
`tdd` and `code-review`. Frontend verification follows the repo's frontend verification doc.

## Acceptance Criteria

- [x] Collapsed desktop Diff view shows no rail strip, file-count badge or vertical label; the
      sidebar column is 0 wide and the diff pane fills the workbench beside the 12px slide bar.
- [x] The collapsed slide bar stays at the workbench left edge with grip and right chevron,
      separator semantics with `aria-valuemin` 0 / `aria-valuenow` 0 / valuetext "Collapsed", and
      label and title "Expand Changed Files Split".
- [x] Clicking, ArrowRight and Enter/Space expand the sidebar and restore the last real extended
      width (or the default when none stored); dragging right expands from the 8rem minimum and
      resizes live; expanded minimum stays 8rem and the diff pane minimum stays 20rem.
- [x] Collapse/expand transition, drag/no-load animation guards, double-click rules, keyboard
      arrows, inert collapsed picker and storage keys behave as before.
- [x] Narrow layout at or below 48rem, toolbar, branch controls and header refresh are unchanged;
      no horizontal overflow at desktop or 390x844.
- [x] Frontend tests (logic, DOM harness, CSS contract) and the repo check script pass.

## Out of Scope

- The Agents tab split and its rail or separator behaviour.
- Ticket detail/review diff pane and the diff table wrapping.
- Toolbar, branch controls, header refresh and per-view refresh behaviour.
- Any backend, API, config, database or embedded asset beyond the frontend page and tests.
- Narrow/mobile split resizing.

## Further Notes

- This changes shipped behaviour from the Agent Chat diff slide bar feature recorded in
  `.scratch/20270101-2156-agent-chat-diff-slide-bar/spec.md`; that shipped spec stays as reviewed
  and its 36px collapsed strip and rail-strip presentation are superseded by this spec.
