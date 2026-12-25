**Status:** done

## Problem Statement

Most standard buttons in the app still use the default button padding and font size, so they look
larger than the now-compact Home Option `New Chat` button and feel inconsistent across tabs,
dialogs, menus and footers. In addition, on the Homes tab the `Search Home Options` input and the
`Add Home` button do not share one row in the narrow layout: the search field takes a full row and
`Add Home` drops below it.

## Solution

Give every standard button in the app the same compact sizing — padding `2px 8px` and font-size
`12px` — and normalize existing standard-button size variants to that same size, while icon-only
and structural full-width controls keep their own geometry. Put the Homes tab `Search Home
Options` input and `Add Home` button on one row at all widths, with the search field filling the
available width beside it.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want standard buttons across the app smaller, so the interface feels
   consistent with the compact Home Option `New Chat` button.
2. As a user, I want primary, danger and default action buttons to share one compact size, so main
   actions do not dominate rows and toolbars.
3. As a user, I want dialog footer buttons compact, so dialogs waste less vertical space.
4. As a user, I want tab buttons compact, so tab bars are denser and consistent with other
   controls.
5. As a user, I want context-menu and dropdown option buttons compact, so menu lists are compact
   and consistent.
6. As a user, I want row-action buttons (remote sessions, Home Options, comments, narrow actions,
   diff toggle) to use the same compact size, so rows look uniform.
7. As a user, I want previously compact buttons (`New Chat`, comment action buttons) to keep the
   same compact size without duplicated sizing rules.
8. As a user, I want icon-only and fixed-size controls to keep their current dimensions, so icons
   and hit targets do not distort.
9. As a user, I want structural full-width controls (picker rows, agent chat session rows, narrow
   group headers and ticket titles, unsaved-edit chips, image thumbnails) to keep their current
   padding, font and height, so list and row layouts remain readable.
10. As a Homes tab user, I want `Search Home Options` and `Add Home` in the same row, so the
    toolbar reads as one compact control row.
11. As a Homes tab user, I want the search field to fill the available row width beside `Add Home`,
    so there is no unnecessary gap or wasted space.
12. As a Homes tab user, I want the `Reset` button inline between the search field and `Add Home`
    when a search keyword is present, so it does not push controls onto another row.
13. As a narrow-screen user, I want `Search Home Options` and `Add Home` to remain on one row at
    narrow widths, wrapping cleanly only when genuinely too narrow.
14. As a user, I want button labels, icons, visibility, pending/disabled states and all click
    behaviour unchanged, so only sizing and Homes toolbar layout change.
15. As a user, I want other tabs' filter rows and the rest of the layout untouched, so the change
    stays scoped.
16. As a user, I want no backend API, schema or configuration changes, so this stays a pure
    frontend styling/layout change.

## Implementation Decisions

- Compact base sizing for standard buttons: padding `2px 8px` and font-size `12px` (font family
  and other visual styling stay inherited/unchanged).
- Normalize all existing standard-button size variants to exactly that compact size: remote
  session row actions, diff toggle, narrow row actions, status dropdown options, narrow dialog
  footer buttons, narrow ticket filter buttons, tabs, context/Home Option menu items, dialog
  footer buttons, and primary/danger/default buttons.
- Remove/consolidate redundant compact sizing rules for the Home Option `New Chat` button and
  comment action buttons so standard compact sizing has one source; their rendered size and
  behaviour stay the same.
- Keep current padding, font size and height for icon-only/fixed-size controls: refresh, theme
  toggle, remote sign-out, copy/actions-toggle icon buttons (including Home Option actions trigger
  and Agents filter reset/discover icons), image thumbnail open/remove controls, and agent chat
  form pager buttons.
- Keep current padding, font size and height for structural full-width controls: picker rows,
  agent chat session buttons, narrow group headers, narrow ticket title buttons, and unsaved-edit
  chip controls.
- Homes toolbar: `Search Home Options` and `Add Home` share one row at all widths, including the
  narrow layout. The search field grows to fill the available row width (no 20rem cap) with
  `Add Home` to its right; `Reset` sits inline between them when visible; controls wrap cleanly
  only when the row is genuinely too narrow, with `Add Home` right-aligned on the wrapped line.
- Leave other tabs' filter rows and generic filter-row behaviour unchanged.
- Unchanged: labels, icon glyphs, surface/border/hover/focus-visible colours, pending/disabled
  handling, visibility rules, click behaviour, backend API, schema and configuration.

## Testing Decisions

- A good test verifies the user-observable sizing/layout contract through the existing static
  frontend test seam; no new VM behavioural tests are needed.
- Modules covered: embedded frontend button sizing/layout CSS contract and existing rendered
  Home Option/Agents/Discover frontend tests that pin labels, classes and behaviour.
- Seam: static CSS/markup contract tests in the existing frontend tests verify the base standard
  button rule sets `padding: 2px 8px` and `font-size: 12px`, standard-button variants normalize
  to it, icon-only/structural exceptions keep their own sizing, redundant compact overrides are
  gone, and Homes toolbar keeps search and Add Home on one row in both desktop and narrow layouts
  with the search field able to fill the row. Existing tests that pinned old button sizing or the
  narrow stacked Homes toolbar are updated to assert the new contract. Catches missing,
  over-broad or conflicting CSS and accidental markup drift; misses actual rendered pixel
  geometry.
- Prior art: existing frontend tests asserting compact comment/New Chat button sizing and Homes
  tab filter/markup.
- A real browser check is not the default; ask the user before opening one if rendered sizing or
  layout cannot be settled otherwise. Run the relevant Node frontend tests and static checks
  during implementation, with the full repository gate run in the integration worktree before
  merge.
- This seam is proposed for confirmation before implementation starts.

## Required Skills

None — AGENTS.md already covers the repository's required skills.

## Acceptance Criteria

- [x] Standard buttons app-wide use `padding: 2px 8px` and `font-size: 12px`, including primary,
      danger, default, dialog footer, tab, menu/dropdown, row-action, narrow-action, diff-toggle
      and narrow filter buttons.
- [x] Existing compact `New Chat` and comment action buttons keep the same compact size via the
      base compact standard sizing, with redundant compact sizing rules removed.
- [x] Icon-only/fixed-size controls and structural full-width controls keep their current
      padding, font size and height.
- [x] Homes tab `Search Home Options` and `Add Home` share one row at all widths, including the
      narrow layout; the search field fills the available row width beside `Add Home`.
- [x] `Reset` stays inline between the search field and `Add Home` when visible; controls wrap
      cleanly only when genuinely too narrow.
- [x] Other tabs' filter rows, button labels, icons, visibility, pending/disabled states, click
      behaviour and layout outside these controls remain unchanged.
- [x] No backend API, schema or configuration changes.
- [x] Relevant frontend tests and repo checks pass.

## Out of Scope

- Changing button colours, borders, radius, hover/focus-visible styling or adding icons.
- Changing button labels, visibility rules, pending/disabled behaviour or click flows.
- Changing layout outside the Homes toolbar.
- Changing other tabs' filter rows.
- Backend API, schema or configuration changes.

## Further Notes

- Follow-up to the shipped `home-new-chat-compact` change; ticketless spec with no implementation
  tickets and no ticketbox ticket.
- Base `main` advanced from `0c5f462` to `fffff2a` (`discover-icon`) before the integration
  worktree was cut; the branch is cut from the current `main` tip.
- No data shapes, interfaces, configuration or external boundaries change, so the technical half
  of the spec template is not applicable.
- No new glossary term or ADR is required.
