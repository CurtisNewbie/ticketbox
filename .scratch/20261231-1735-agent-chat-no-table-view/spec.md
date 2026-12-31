**Status:** ready-for-agent

## Problem Statement

On the desktop layout, the Agents tab has two styles: an expanded Agent Chat focused layout when a
chat is open, and a full-width Agent Chats table view when no chat is open. The table view is not
wanted anymore. When no Agent Chat is open (for example after closing the open chat, or when
auto-open finds no active chat), the Agents tab falls back to the table view instead of staying in
the expanded focused layout with an empty right panel.

## Solution

Remove the desktop table view for Agent Chat completely. The desktop Agents tab always uses the
expanded, Agent Chat focused split layout: the grouped compact session list on the left, the
resizable separator, and the Agent Chat panel on the right. When no chat is open, the right panel
stays present as an empty bordered panel, with no conversation, header, transcript or composer.

Existing Agent Chat auto-open stays: on desktop, the first waiting or working chat is still
auto-opened once per page load on ticketbox startup and on the first Agents tab visit. When no
candidate exists, or after the user closes the open chat, no chat is selected and the right panel
is empty.

The narrow/mobile layout is unchanged: it keeps the grouped card list, and opening a chat shows the
full-screen Agent Chat dialog.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want the Agents tab to always show the expanded Agent Chat focused layout,
   so that I never see the full-width Agent Chats table view.
2. As a desktop user with no Agent Chat open, I want the right panel to stay empty, so that the
   screen reads as no conversation happening.
3. As a desktop user with no Agent Chat open, I want the grouped compact session list to remain
   visible on the left, so that I can pick a chat to open.
4. As a desktop user, I want the separator to remain between the left session list and the empty
   right panel, so that the split keeps its resize behaviour in every desktop state.
5. As a desktop user, I want opening a chat or a New Chat draft to show it in the right panel as
   today, so that the focused layout and chat behaviour stay unchanged.
6. As a desktop user, I want closing the open chat to clear the selection and leave the right panel
   empty, so that the table view never returns.
7. As a desktop user, I want auto-open to keep working once per page load on startup and first
   Agents tab visit, so that an active waiting or working chat still opens for me.
8. As a desktop user, I want auto-open with no active chat to leave the right panel empty rather
   than show a table, so that the empty focused layout is the only no-selection state.
9. As a desktop user, I want the selected session row to stay highlighted while its chat is open, so
   that selection feedback stays as today.
10. As a desktop user, I want the split width persistence, rail and compact list states to work in
    the no-selection state too, so that resizing and narrow split width behaviour do not regress.
11. As a narrow/mobile user, I want the grouped card list and full-screen Agent Chat dialog to stay
    as they are, so that removing the desktop table view does not change my layout.
12. As a narrow/mobile user, I want closing the dialog to return to the grouped list, so that my
    close behaviour stays the same.
13. As a desktop user, I want the Agents list to keep showing session title, Home, status, unread
    and Worker markers, so that the remaining compact list keeps its current information.
14. As a desktop user, I want Attached and Tickets columns to be gone from desktop compact rows
    with the table view, so that the retired table does not linger in the layout; narrow cards keep
    Tickets unchanged.
15. As a Workers or Tickets user, I want other tabs and their splits to stay unchanged, so that
    this change stays limited to the Agents tab.
16. As a developer, I want the retired table presentation and its table-only rendering removed, so
    that the Agents tab has one desktop presentation path and no dead table mode.

## Implementation Decisions

- Scope is the Agents tab frontend only. Backend, API, database, configuration and storage formats
  stay unchanged.
- The table view presentation mode is removed completely, not hidden. The Agents tab no longer has
  a table-view state, and the full-width Agent Chats table markup, table-only styles and table-only
  rendering path are deleted. No control or state transition returns the desktop Agents tab to a
  table view.
- On desktop, the expanded focused layout is the only Agents presentation, with or without a
  selected chat or New Chat draft. The left panel always shows the existing grouped compact session
  list with its per-section pagers and current row content. The full-width table footer pager goes
  away with the table view.
- With no selected chat and no New Chat draft, the right Agent Chat panel stays laid out as the
  empty bordered panel, with no Agent Chat dialog contents shown. Opening a chat or draft moves the
  existing Agent Chat dialog into the panel as today; closing clears the selection and leaves the
  empty panel.
- The split separator, stored split width, keyboard resize, double-click reset, compact list and
  icon rail behaviour apply in the no-selection desktop state as well as with a chat open.
- Existing Agent Chat auto-open behaviour stays exactly as shipped: on desktop it auto-opens the
  first waiting or working chat once per page load, at ticketbox startup and on the first Agents
  tab visit; it does not run on narrow/mobile or on programmatic tab switches; an existing
  selection or draft is never replaced; a visit with no active chat consumes the check. With no
  candidate, no chat is selected and the right panel is empty. The auto-open candidate rule is
  waiting before working, then newest `createdAt`, then session id ascending, applied across the
  merged Attached/Detached split sections so the auto-open target stays as shipped.
- Closing the open chat by Close or Escape clears the selection and returns to the empty right
  panel, not to a table. The once-per-page-load auto-open guard still prevents reopening.
- Narrow/mobile behaviour is unchanged: the grouped card list stays, a selected chat or draft opens
  in the full-screen Agent Chat dialog, and closing the dialog returns to the grouped list. No
  table view exists on narrow/mobile either.
- Row content, selection highlight, context menu, long-press actions, discover flow, unread
  markers, Worker markers, live pulse, section grouping, pagers and list loading/error/empty states
  keep their current behaviour; desktop compact rows drop the retired table's Attached and Tickets
  cells, while narrow cards keep Tickets unchanged.
- Escape handling for Agent Chat stays tied to the visible Agent Chat presentation: when no chat is
  open, Escape does nothing to the empty right panel; closing an open chat keeps the existing
  selection-clearing behaviour. Other dialogs keep their existing Escape priority.
- The shipped desktop split, compact list and auto-open specs stay frozen; this change lives in its
  own record.

## Contracts

### Data

N/A — no database table, column, persisted payload or local-storage shape changes.

### Interfaces

No HTTP API or message shape changes. The frontend Agent Chat presentation decision no longer
exposes a table mode: desktop presents the focused split layout for both selected and unselected
states, while narrow/mobile presents the list alone when nothing is selected and the dialog when a
chat or draft is selected.

### Config

N/A — no configuration key changes.

## Invariants

- The desktop Agents tab has no table view; the expanded focused split layout is its only
  presentation.
- The right Agent Chat panel is visible on desktop in every Agents state; it is empty when no chat
  or draft is selected.
- The left session list, separator and split resize behaviour stay present with no chat selected.
- Auto-open runs at most once per page load on desktop and never replaces an existing selection or
  draft.
- Narrow/mobile continues to show the grouped card list and full-screen dialog on selection.
- Other tabs, the Workers split and all backend state stay unchanged.

## States and failure

The desktop Agents tab has one layout state, shown with either an empty right panel or an open chat,
a New Chat draft, or a selected session. Selecting a chat or draft opens it in the right panel;
closing it clears the selection and leaves the right panel empty. Auto-open runs once per page load
before a selection exists and leaves the empty right panel when no candidate is active. List
loading, error and empty states stay in the left list; the right panel stays empty while they occur.
No new failure path or retry is introduced.

## Boundaries

- **Ticket box backend and Agent Chat APIs** are unchanged; the frontend reads and writes the same
  Agent Chat endpoints as before.
- **Browser local storage** keeps the existing split width key and draft storage; no key changes.
- **Narrow/mobile layout** keeps its existing grouped list and dialog presentation; only the
  desktop table view is retired.

## Testing Decisions

Tests verify observable behaviour through public seams, not internal helpers or implementation
details. Prior art is the existing embedded frontend logic tests and DOM harness tests for Agent
Chat presentation, split layout, auto-open and narrow layout, plus the repository's frontend
verification procedure for an agent chat UI change.

Seams to agree before implementation:

- **Frontend Agent Chat presentation logic**: desktop returns the focused split presentation with
  and without a selected chat or draft; narrow returns the list-only state with no selection and the
  dialog state with a selection or draft; no table presentation exists. Auto-open candidate
  selection stays unchanged.
- **Frontend DOM harness for Agents layout**: desktop with no selection renders the grouped compact
  session list, separator and visible empty right panel, with no table markup or table footer;
  opening a chat or draft renders the chat in the right panel; closing clears selection to the empty
  right panel; auto-open still opens the first waiting/working chat once per page load and leaves
  the empty panel when no candidate exists; split width, keyboard resize, double-click reset, rail
  and compact states work in the no-selection state; narrow grouped list and dialog remain
  unchanged.
- **Repository frontend verification**: the embedded page is checked in a browser against isolated
  data at desktop and narrow widths to confirm the table view is gone, the empty right panel
  renders, a chat opens in the right panel, and closing returns to the empty panel.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repository. Workflow skills `tdd`
and `code-review` are owned by the dev-flow lane.

## Acceptance Criteria

- [ ] The desktop Agents tab never shows the full-width Agent Chats table view; the table mode,
      full-width table markup and table-only styles are removed.
- [ ] With no chat open on desktop (fresh open with no auto-open candidate, or after closing the
      open chat), the Agents tab shows the grouped compact session list, separator and an empty
      bordered right panel.
- [ ] Opening a chat or New Chat draft on desktop shows it in the right panel, and closing clears
      the selection back to the empty right panel.
- [ ] Auto-open keeps its existing once-per-page-load desktop behaviour; no candidate leaves the
      right panel empty.
- [ ] Split width persistence, resize, keyboard resize, double-click reset, rail and compact list
      states work with no chat selected.
- [ ] Narrow/mobile grouped card list, dialog open/close and layout stay unchanged.
- [ ] Workers tab, other tabs, backend, APIs, database and configuration stay unchanged.
- [ ] Frontend logic, DOM harness and repository checks pass, with browser verification of the
      desktop and narrow Agents layouts.

## Out of Scope

- Removing or changing Agent Chat auto-open behaviour.
- Showing Attached or Tickets columns in the compact session list.
- Changing narrow/mobile layout beyond keeping it as is.
- Changing the Workers tab or its split layout.
- Backend, API, database schema, configuration or storage key changes.
- Changing Agent Chat conversation rendering, composer, header, model picker, tickets links or
  actions.

## Further Notes

This change supersedes the table-no-selection behaviour of the shipped desktop Agent Chat split
spec. The shipped specs for the desktop split, compact list and active-chat auto-open stay frozen;
this change lives in its own record.
