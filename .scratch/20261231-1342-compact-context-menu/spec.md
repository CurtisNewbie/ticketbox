**Status:** done

## Problem Statement

The Agent Chat and Home Option context menus render buttons at the restored base button size and
stretch them to the menu minimum width, so short items such as Remove appear oversized. Right-click
outside the custom row menu also opens the browser context menu, whose Reload item can refresh the
app page by accident.

## Solution

Make context-menu items compact (`4px 8px` padding, `12px` font) and size the menu to its content
instead of a 10rem minimum. Suppress the native browser context menu on non-editable page areas so
right-click cannot reload the page; editable fields keep their native menu, and the existing Agent
Chat and Home Option custom row menus keep working.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want context-menu buttons compact, so short actions like Remove do not
   look oversized.
2. As a Ticketbox user, I want context menus sized to their labels, so short items do not stretch.
3. As a Ticketbox user, I want right-click on non-editable page areas not to open the browser menu
   with Reload, so I cannot refresh the page accidentally.
4. As a Ticketbox user, I want inputs, textareas and contenteditable fields to keep native
   right-click copy/paste, so editing still works normally.
5. As a Ticketbox user, I want Agent Chat and Home Option right-click menus unchanged in
   behavior, so Release, Close Tmux, Remove, Copy and Edit still work.
6. As a Ticketbox user, I want all other button sizing unchanged, so restored base and variant
   button sizes stay as they are.

## Implementation Decisions

- `.context-menu` drops the `10rem` minimum width and sizes to content.
- `.context-menu button` uses compact padding `4px 8px`, `font-size: 12px`, `white-space: nowrap`,
  and keeps existing colours, borders, radius, hover, focus and danger styling.
- A document-level `contextmenu` listener prevents the native menu unless the event target is an
  input, textarea or contenteditable element.
- Existing row-level custom context menu handlers remain; right-click, long-press and keyboard
  triggers unchanged.

## Testing Decisions

- Existing Node frontend CSS/markup contract tests assert compact `.context-menu` and
  `.context-menu button` sizing and the native context-menu suppressor with editable exceptions.
- Existing menu behavior tests stay green.

## Required Skills

None — `AGENTS.md` already covers the repo.

## Acceptance Criteria

- [x] Context-menu buttons use compact `4px 8px` padding and `12px` font.
- [x] Context menu sizes to content without the `10rem` minimum.
- [x] Native browser context menu is suppressed outside inputs, textareas and contenteditable
      fields.
- [x] Existing custom row menus and other button sizes remain unchanged.
- [x] Frontend tests and full `./scripts/check.sh` pass.

## Out of Scope

- Changing base, primary, danger or other app-wide button sizes.
- Changing custom menu labels, order, actions or colors.
- Disabling keyboard shortcuts such as Cmd/Ctrl+R.
