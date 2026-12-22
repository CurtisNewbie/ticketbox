**Status:** done

## Problem Statement

Two parts of the ticketbox page look unfinished:

- The green Idle agent status badge on ticket rows shows a solid dot inside a green pill. The blue
  Working spinner pill reads well; the green one does not. The user wants the Idle badge to use a
  filled green circle with a checkmark, like a familiar completed-status icon.
- On a phone the top of the page takes two rows: a header row with a text `Light Mode` button and
  `Sign Out`, followed by a row of tabs. The header row wastes vertical space, and the text theme
  button is unnecessarily wide.

## Solution

Change the Idle agent status icon from a solid dot to a filled green circle carrying a checkmark,
on every surface that shows the Idle state. Keep the green pill shell for the icon-only ticket
row badge, with the check icon sized like the existing filled-circle status icons.

Collapse the top of the page into a single row: the tab buttons on the left and the theme toggle
and Sign Out buttons on the right. The theme toggle becomes an icon-only button showing the target
mode (a sun when dark mode is active, a moon when light mode is active), and Sign Out becomes an
icon-only button at every width. Tabs do not wrap; when they do not fit, the tab strip scrolls
horizontally while the action icons stay pinned on the right.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the Idle agent status badge to show a filled green circle with a
   checkmark, so that the Idle state reads clearly at a glance like the Working spinner does.
2. As a ticketbox user, I want the Idle ticket row badge to keep its green pill shape, border and
   background, so that row badges stay consistent with the other session states.
3. As a ticketbox user, I want the same Idle check icon everywhere Idle status appears — ticket
   rows (wide and narrow layouts), Summary Bar, View Ticket dialog, Agents tab and Agent Chat
   header — so that one state always looks the same.
4. As a ticketbox user, I want the Waiting, Working and Error status icons to stay unchanged, so
   that existing status recognition is not disturbed.
5. As a screen-reader user, I want Idle status tooltips and accessible labels unchanged, so that
   the state remains readable without relying on the icon.
6. As a mobile user, I want the top of the page to be one row instead of two, so that more content
   fits above the fold.
7. As a user on any screen size, I want the tab buttons on the left and the theme and Sign Out
   buttons on the right in the same row, so that navigation and page actions share one bar.
8. As a user, I want the theme toggle to be an icon showing the mode it switches to — sun in dark
   mode, moon in light mode — so that the button takes little space and its action is clear.
9. As a user, I want the theme toggle to keep an accessible label and tooltip naming the target
   mode (`Light Mode` or `Dark Mode`), so that the icon-only button is understandable.
10. As a remote-access user, I want Sign Out to be an icon-only button at every width with an
    accessible label and tooltip `Sign Out`, so that the header stays compact.
11. As a user, I want the Sign Out button to stay hidden when remote access is not active, so that
    no empty control space appears in the top bar.
12. As a user, I want tabs to scroll horizontally inside the top bar when they do not fit, rather
    than wrapping to a second row, so that the bar always stays one row; the action icons stay
    pinned on the right.
13. As a user with all tabs visible including Remote, I want every tab reachable, so that the
    scrollable tab strip does not hide navigation.
14. As a user, I want the page to keep its current light and dark visual conventions and not
    overflow horizontally, so that the compact top bar works on phones and desktops.
15. As a user, I want existing theme persistence and switching behaviour to stay unchanged, so
    that the compact toggle is only a visual change.

## Implementation Decisions

- All changes are frontend-only in the embedded page's static HTML/CSS and its pure frontend logic
  module. No backend, API, persistence, schema, config or endpoint changes.
- Idle status presentation maps to a new `check` icon instead of `dot`. Its visual treatment is a
  filled circle in the state tone's text colour carrying a checkmark in the tone's background
  colour, matching the existing filled-circle treatment used by the Waiting `!` and Error `×`
  icons.
- The check icon replaces the dot on every surface that renders an Idle session status, including
  icon-only ticket row badges in both wide table and narrow layout, the Summary Bar, the View
  Ticket dialog Agent Attachment Status row, Agents tab rows and the Agent Chat header. Labels,
  tooltips, accessible labels, tones and highlight rules are unchanged.
- The icon-only ticket row badge keeps its existing pill border, background and padding; the check
  icon uses the same filled-circle size as the Waiting and Error icons, so the pill height matches
  those badges. Waiting, Working and Error row badges are unchanged.
- The separate header row is removed. A single top bar row holds the tab strip on the left and the
  page action buttons on the right. The tab strip keeps the tab roles and order, does not wrap,
  and scrolls horizontally when its contents exceed its width. The action buttons do not shrink
  and stay pinned to the right.
- The theme toggle is an icon-only button. Its icon shows the target mode: a sun when the current
  theme is dark (clicking switches to light), a moon when the current theme is light (clicking
  switches to dark). Its accessible label and tooltip keep using the existing theme action label
  (`Light Mode` in dark mode, `Dark Mode` in light mode). Theme storage keys, toggling behaviour
  and theme resolution are unchanged. The target-mode icon choice is exposed by the pure frontend
  logic so it can be tested without the DOM.
- Sign Out is an icon-only button at every width, keeping its existing hidden state and click
  behaviour. It carries the accessible label and tooltip `Sign Out`.
- The existing narrow-screen breakpoint and tab button horizontal padding are reused.
- Nothing else on the page changes: tab contents, filters, tables, dialogs and other header
  actions keep their current layout.

## Testing Decisions

- A good test verifies observable frontend behaviour and rendered structure, not implementation
  details such as specific CSS class names or SVG path data.
- Seam 1 — pure frontend logic (existing node test runner): Idle status presentation returns the
  check icon; the pure theme-icon mapping returns sun for dark mode and moon for light mode;
  existing theme label behaviour stays unchanged. Existing assertions that expect the old Idle
  `dot` icon are updated to the check icon.
- Seam 2 — embedded page structure assertions (existing node test runner): the page carries one
  top bar row containing the tab list and the action buttons, the tab strip is non-wrapping with
  horizontal overflow scrolling, the theme toggle and Sign Out are icon-only buttons with
  accessible labels, the Idle status renders the check icon and the row pill keeps its shell.
  Existing assertions that require wrapped tabs are updated to the single-row scrolling tab strip.
- Seam 3 — browser verification against the embedded frontend and an isolated backend at phone
  and desktop widths, in light and dark themes: top bar is one row, tabs scroll when they do not
  fit without wrapping, theme icon shows sun/moon per theme and switches theme, Sign Out is
  icon-only when remote access shows it and hidden otherwise, Idle check badge appears on the
  ticket list, Summary Bar, View dialog, Agents tab and Agent Chat header, other status icons are
  unchanged, and the page has no horizontal overflow. The user confirmed a browser check.
- The full repository check script stays green on the integration worktree.

## Required Skills

None — `AGENTS.md` covers the repo.

## Contracts

### Data

N/A — no data shapes, tables or stored fields change. Session status values (`waiting`, `working`,
`idle`, `error`), their labels and the Agent Attachment JSON fields stay as they are.

### Interfaces

N/A — no API or message changes. Browser-visible contracts kept: theme toggle accessible label and
tooltip name the target mode (`Light Mode` / `Dark Mode`); Sign Out accessible label and tooltip
are `Sign Out`; Idle status tooltip and accessible label keep their existing text.

### Config

N/A — no configuration changes.

## Invariants

- Every Idle status surface shows the filled-circle check icon; Waiting, Working and Error icons
  and tones stay unchanged.
- The icon-only ticket row status badge keeps its pill border, background and padding in both wide
  and narrow layouts, with the check icon at the shared filled-circle status-icon size.
- The top bar is a single row at every viewport width; tabs never wrap and the action buttons stay
  pinned on the right.
- Every tab stays reachable through horizontal scrolling of the tab strip.
- Theme persistence, toggling and theme resolution do not change; only the theme button's visual
  form changes.
- Sign Out stays hidden unless remote access is active, and keeps its existing behaviour.
- The page has no horizontal overflow at phone or desktop widths in light or dark themes.

## States and failure

No state or failure handling changes. The four session statuses, unknown/not-running degradation
and theme resolution keep their current behaviour. The tab strip's only new state is horizontal
overflow: unreachable tabs remain reachable by scrolling the strip, and the action buttons never
scroll away.

## Boundaries

N/A — no external system is read or written; the change is presentational within the embedded
frontend. No data owner, cache, lock or ordering concern changes; the page remains the sole owner
of its theme preference in local storage through the existing mechanism.

## Acceptance Criteria

- [x] Idle agent status renders a filled circle with a checkmark instead of a dot, and the icon
      appears on every surface that shows Idle status.
- [x] The Idle ticket row badge keeps its green pill border, background and padding, with the check
      icon sized like the other filled-circle status icons.
- [x] Waiting, Working and Error status icons and labels are unchanged.
- [x] The top of the page renders as one row with tabs on the left and the theme toggle and Sign
      Out buttons on the right, at phone and desktop widths.
- [x] The theme toggle is icon-only and shows a sun in dark mode and a moon in light mode while
      keeping its `Light Mode` / `Dark Mode` accessible label and tooltip.
- [x] Sign Out is icon-only at every width with the accessible label and tooltip `Sign Out`, and
      stays hidden when remote access is not active.
- [x] The tab strip does not wrap; when tabs do not fit it scrolls horizontally and every tab
      remains reachable while action buttons stay pinned right.
- [x] The page has no horizontal overflow at phone and desktop widths in light and dark themes.
- [x] `./scripts/check.sh` passes on the integration worktree.

## Out of Scope

- Changing any other status icon, tone or label.
- Changing tab names, tab order, tab contents or toolbar layouts.
- Changing theme resolution, theme storage, or the theme's light/dark colours.
- Changing Sign Out or remote access behaviour.
- Backend, API, database, schema or configuration changes.

## Further Notes

Covers ticketbox tickets `201MADWM8FE5DJTZM29BE0N672N` (ticket agent status badge) and
`201MADW8JPZAAAN475F1KP1ZXV5` (top menu bar layout).
