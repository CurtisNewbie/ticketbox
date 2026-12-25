**Status:** done

## Problem Statement

The compact-buttons change made every standard button in the app use compact `2px 8px` padding and
`12px` font sizing. The user finds those buttons too small and regrets the app-wide sizing change.
The Homes tab one-row toolbar layout from the same change is still wanted.

## Solution

Restore the previous standard-button sizing and variant sizes across the app, while keeping the
Home Option `New Chat` and comment action buttons compact and keeping the Homes tab one-row
toolbar layout unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want standard buttons back at their previous comfortable size, so toolbars
   and rows do not feel too cramped.
2. As a user, I want primary, danger and default buttons back to the old default padding and font
   size, so main actions are easy to read and click.
3. As a user, I want dialog footer buttons back to the old default size, so dialog actions feel
   normal again.
4. As a user, I want tab buttons back to the old default size, so tab bars are readable.
5. As a user, I want context-menu items and status dropdown options back to their previous sizes,
   so menus are comfortable.
6. As a user, I want row-action variants back to their previous sizes (remote session row actions,
   diff toggle, narrow row actions, narrow ticket filter buttons, narrow View dialog footer
   buttons), so dense layouts still fit comfortably.
7. As a Homes tab user, I want the Home Option `New Chat` button to stay compact at `2px 8px`
   padding and `12px` font size, so the previously approved size is not lost.
8. As a comment user, I want comment action buttons to stay compact at `2px 8px` padding and
   `12px` font size, so the previously approved comment controls are not lost.
9. As a user, I want icon-only and structural full-width controls to keep their previous geometry
   without compact-only font workarounds, so their appearance stays as before compact-buttons.
10. As a Homes tab user, I want Search Home Options, Reset and Add Home to stay on one row with the
    search field filling the row, so the one-row toolbar improvement is kept.
11. As a user, I want labels, icons, colours, visibility, pending/disabled states and click
    behaviour unchanged, so only button sizing is restored.
12. As a user, I want no backend API, schema or configuration changes, so this stays a pure
    frontend styling change.

## Implementation Decisions

- Restore base standard button sizing to the previous default: padding `6px 12px` with font inherited
  from the page (14px); no base `font-size: 12px` override.
- Restore previous standard-button variant sizes: remote session row actions padding `4px 10px`;
  diff toggle padding `4px 10px` and `font-size: 12px`; narrow row actions padding `3px 9px`,
  `font-size: 12px`, `line-height: 18px`; status dropdown options padding `4px 6px`; narrow ticket
  filter buttons padding `6px 10px`; narrow View dialog footer buttons padding `4px 6px`; tabs keep
  their existing narrow horizontal padding; primary, danger, default, context-menu and dialog
  buttons inherit the restored base size.
- Restore explicit scoped compact sizing for the Home Option `New Chat` button and comment action
  buttons: padding `2px 8px`, font-size `12px`.
- Remove the compact-only `font: inherit` compensations added to icon-only and structural
  full-width controls, returning those rules to their pre-compact-buttons state.
- Keep the Homes toolbar one-row layout: remove the `20rem` search cap; keep the base flex filter
  row; narrow search keeps its `8rem` flex basis/min-width; Add Home and Reset stay at natural
  width without label wrapping; Reset remains inline between search and Add Home; Add Home remains
  right-aligned when the row wraps only at genuinely narrow widths.
- Unchanged: labels, icon glyphs, surface/border/hover/focus-visible colours, pending/disabled
  states, visibility rules, click behaviour, other tabs' filter rows, backend API, schema and
  configuration.

## Testing Decisions

- A good test verifies the user-observable sizing/layout contract through the existing static
  frontend test seam; no new VM behavioural tests are needed.
- Modules covered: embedded frontend CSS/markup contract and existing rendered Home
  Option/comment/Agents/Discover frontend tests that pin labels, classes and behaviour.
- Seam: static CSS/markup contract tests in the existing frontend tests verify the restored base
  button rule (`padding: 6px 12px`, no base font-size override), restored variant sizes, restored
  explicit compact rules for New Chat and comment action buttons, unchanged icon/structural
  control rules, and the kept Homes one-row toolbar layout (search fill, inline Reset, narrow
  wrap-safe contract). Existing per-site tests that previously pinned old sizing are updated back
  to the restored expectations and the temporary compact-buttons consolidated assertions are
  replaced/removed. Catches missing or conflicting CSS and accidental markup drift; misses actual
  rendered pixel geometry.
- Prior art: existing frontend tests asserting Home Option New Chat, comment action button and
  Homes toolbar markup/CSS.
- A real browser check is not the default; ask the user before opening one if rendered sizing or
  layout cannot be settled otherwise. Run the relevant Node frontend tests and static checks
  during implementation, with the full repository gate run in the integration worktree before
  merge.
- This seam is proposed for confirmation before implementation starts.

## Required Skills

None — AGENTS.md already covers the repository's required skills.

## Acceptance Criteria

- [x] Standard buttons app-wide restore previous default sizing: padding `6px 12px`, inherited
      14px font; primary, danger, default, tabs, context menus and dialog footers match.
- [x] Previous variant sizes are restored: remote row actions `4px 10px`, diff toggle `4px 10px` /
      `12px`, narrow actions `3px 9px` / `12px` / `line-height: 18px`, status dropdown options
      `4px 6px`, narrow ticket filter buttons `6px 10px`, narrow View dialog footer buttons
      `4px 6px`.
- [x] Home Option `New Chat` and comment action buttons keep compact sizing: padding `2px 8px`,
      font-size `12px`, via explicit scoped rules.
- [x] Icon-only/fixed-size and structural full-width controls return to their pre-compact-buttons
      rules without compact-only font compensations.
- [x] Homes toolbar keeps Search Home Options, Reset and Add Home on one row at all widths, with
      search filling the available row width, Reset inline, Add Home right-aligned, and wrap-safe
      narrow behavior.
- [x] Button labels, icons, colours, visibility, pending/disabled states, click behaviour, other
      tabs' filter rows and layout outside these controls remain unchanged.
- [x] No backend API, schema or configuration changes.
- [x] Relevant frontend tests and repo checks pass.

## Out of Scope

- Reverting the Homes toolbar one-row layout.
- Changing the compact size of New Chat or comment action buttons.
- Changing colours, borders, radius, hover/focus-visible styling or adding icons.
- Changing button labels, visibility rules, pending/disabled behaviour or click flows.
- Backend API, schema or configuration changes.

## Further Notes

- Follow-up to the shipped `compact-buttons` change; ticketless spec with no implementation tickets
  and no ticketbox ticket.
- Restore by editing the frontend source and tests directly; do not use Git rollback/checkout
  commands for code changes.
- No data shapes, interfaces, configuration or external boundaries change, so the technical half
  of the spec template is not applicable.
- No new glossary term or ADR is required.
