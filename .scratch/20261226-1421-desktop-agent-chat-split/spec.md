**Status:** done

## Problem Statement

On desktop, opening an Agent Chat covers the Agents tab with a centered modal dialog. The user
cannot see the Agent Chat list and the conversation at the same time: reading or switching sessions
requires closing and reopening the dialog, and the Agents table disappears behind a backdrop.

## Solution

On desktop widths above the app's existing narrow breakpoint (48rem), Agent Chat is no longer a
dialog. When no session is selected, the Agents tab stays as the current full-width table view.
When a session is selected, the Agents tab becomes a split view: a fixed-width left panel holds the
agent sessions in the current narrow/mobile card layout, with the Home filter, reset and pager
above it, and the right panel holds the selected Agent Chat content.

The split fills the available height under the tab strip. The left session list scrolls internally;
inside the right panel the header, message list, composer and footer stay in place and only the
message list scrolls, with the composer pinned at the bottom. Closing the chat or pressing Escape
clears the selection and returns to the full-width table. Selection stays in memory while switching
tabs and clears on reload.

All desktop Agent Chat entry points (Ticket View Chat, Home New Chat draft, Diff Back, and Discover
Attach) present the chat in the Agents tab split panel. On narrow screens at or below 48rem nothing
changes: the stacked card list and the full-screen Agent Chat dialog remain as today.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want the Agents tab to keep the tables view when no session is selected, so
   that browsing sessions is unchanged.
2. As a desktop user, I want the Agent Chat list and the selected Agent Chat visible side by side,
   so that I can read a conversation while still seeing the other sessions.
3. As a desktop user, I want the left panel to use the same card layout as the narrow Agents list,
   so that sessions are compact and readable in a narrow column.
4. As a desktop user, I want the Home filter, reset and pager to remain usable in the left panel, so
   that I can narrow and page the session list while a chat is open.
5. As a desktop user, I want the selected session marked in the left list, so that I can tell which
   card the right panel shows.
6. As a desktop user, I want to select another session from the left list and have the right panel
   switch to it, so that I can move between conversations without leaving the split view.
7. As a desktop user, I want the split view to fill the space under the tab strip with the left list
   and the chat messages scrolling independently, so that the composer stays pinned and the page does
   not scroll as I read.
8. As a desktop user, I want all existing Agent Chat controls and content to work in the right
   panel, including sending, streaming, Question Forms, Compaction cards, Queued Messages, images,
   commands, attachment, Diff and Exit, so that moving out of the dialog loses nothing.
9. As a desktop user, I want Close or Escape in the split view to clear the selection and return to
   the full-width table, so that I can get back to browsing sessions.
10. As a desktop user, I want my selected session to stay when I switch to another tab and come
    back, so that a quick visit to Tickets does not lose my place.
11. As a desktop user, I want reload to start with no selected session and the full-width table, so
    that every fresh load behaves the same.
12. As a desktop user, I want the Ticket View Chat button to switch to the Agents tab split view
    with that session selected, so that I do not get a blocking dialog.
13. As a desktop user, I want Home New Chat to open the draft chat in the right panel with no
    selected card, so that starting a ticketless Agent Chat uses the same split view.
14. As a desktop user, I want the Diff page Back control to return to the Agents tab split view with
    the session selected, so that leaving Diff puts me back in its chat.
15. As a desktop user, I want attaching an Unknown Session from Discover to show that session in the
    Agents tab split view, so that I can start talking to it immediately.
16. As a desktop user, I want the unread dot to clear only when the selected chat is actually visible
    on the Agents tab, so that switching to another tab does not silently mark messages read.
17. As a desktop user, I want resizing across the 48rem breakpoint while a chat is selected to keep
    the same session and present it in the appropriate layout, so that no conversation is lost.
18. As a narrow or mobile user, I want the stacked card list and full-screen Agent Chat dialog to
    stay as they are, so that the desktop split does not change phone usage.

## Implementation Decisions

- The split applies only above the existing narrow breakpoint (48rem). At 48rem and below, the
  Agents tab keeps the stacked card list, and selecting a session or using a chat entry point still
  opens the existing full-screen Agent Chat dialog.
- With no session selected on desktop, the Agents tab shows the existing full-width five-column
  table unchanged.
- With a session selected on desktop, the Agents tab shows a split view instead of the table. The
  left panel has fixed width around 22rem with no resize handle; the right panel takes the remaining
  width.
- The left panel reuses the narrow/mobile Agents card presentation (labeled fields, unread dot,
  status, attachment and ticket content, row context menu) inside the fixed left column. The
  existing Home filter, filter reset and pager stay above the cards in the left panel and still
  apply to the session list.
- The selected session's card is visibly marked. Selecting another card swaps the right panel to that
  session without leaving the split view.
- The right panel hosts the existing Agent Chat content and controls without modal behaviour: no
  backdrop and no page scroll lock. The split fills the available viewport height under the tab
  strip. The left list scrolls internally; the right header, footer and composer stay fixed while the
  message list scrolls internally, with the composer pinned at the bottom.
- Existing Agent Chat behaviour stays intact inside the panel: message history and older-page
  loading, live deltas, scroll anchoring, Question Forms, Compaction cards, Queued Messages, image
  flows, command autocomplete, attachment, Diff, Exit and Close Tmux.
- On desktop split, the Close control and Escape clear the selected session and restore the
  full-width table. Escape follows the existing topmost-dialog priority: another open dialog handles
  it first.
- One selected session is held in memory. Switching tabs keeps it; selecting another session replaces
  it; Close or Escape clears it; reload does not restore it.
- Marking an Agent Chat read happens only when it is the selected session, the Agents tab is the
  active tab and the document is visible. Existing read triggers keep working under that condition.
- On desktop, the Ticket View Chat button closes the Ticket View dialog, switches to the Agents tab
  and selects that session in the split view.
- On desktop, Home New Chat switches to the Agents tab and opens the draft Agent Chat in the right
  panel with no selected card; clearing the draft returns to the full-width table.
- On desktop, the Diff page Back control switches to the Agents tab split view with the Diff's
  session selected, rather than returning to the tab that opened Diff.
- On desktop, a successful Unknown Session Attach from Discover switches to the Agents tab (already
  active for Discover) and selects the newly attached Agent Chat in the split view. On narrow
  screens, Discover keeps its current close-and-refresh behaviour.
- Crossing the 48rem breakpoint while a session is selected keeps the session: moving to narrow
  closes the split and shows the existing full-screen Agent Chat dialog for that session; moving back
  to desktop closes the dialog and restores the split with the same session selected.
- This is a frontend-only change. No data, database schema, API, config, lock or cache changes. There
  is no orchestration boundary: the browser owns selection and presentation state.

## Contracts

### Data

N/A — no table, payload or stored key changes.

### Interfaces

N/A — no API or message field changes. Existing Agent Chat endpoints and list responses drive the
split view.

### Config

N/A — no configuration changes.

## Invariants

- At widths above 48rem, the Agents tab shows the full-width table with no selected session and the
  split view with a selected session.
- At widths at or below 48rem, the Agents tab shows the stacked card list and Agent Chat opens in the
  full-screen dialog, unchanged.
- In desktop split, the left panel stays about 22rem wide and the right panel takes the remaining
  width.
- The split fills the height under the tab strip; the left list and the right message list scroll
  independently; the right composer is always visible at the bottom.
- The left panel keeps the Home filter, reset and pager, and they filter and page the cards.
- Close and Escape clear the selected session on desktop split and return to the full-width table.
- Selection survives tab switches and clears on reload.
- Unread mark-read requires the selected session, the active Agents tab and a visible document.
- The narrow/mobile Agents tab and Agent Chat dialog keep their current layout and behaviour.

## States and failure

- No selection: full-width Agents table on desktop; stacked cards on narrow.
- Selected session: split view on desktop; full-screen Agent Chat dialog on narrow.
- Draft Agent Chat on desktop: split view with the right panel showing the draft and no selected
  card; closing clears the draft and returns to the table.
- Loading, error and retry states inside Agent Chat stay as they are and render inside the right
  panel.
- If an Agent Chat event arrives for a non-selected session, or while the Agents tab is inactive, it
  does not mark that chat read; existing refresh and list-update behaviour continues.

## Boundaries

N/A — no external system boundary; the change stays inside the embedded frontend and its existing
Agent Chat endpoints.

## Testing Decisions

- Good tests assert observable presentation and interaction behaviour, not private helper structure
  or arbitrary CSS values beyond the agreed contract.
- Seam 1 — existing pure frontend helper tests: presentation selection (table, split, narrow dialog),
  selection memory across tabs and reload, read-target requiring the active Agents tab, and draft
  presentation. Catches state rules; misses DOM and layout.
- Seam 2 — existing embedded-page VM/fake-DOM tests: selecting and switching sessions, Close and
  Escape deselect, Tab switch and reload, breakpoint crossing, Ticket View Chat, Home New Chat draft,
  Diff Back and Discover Attach routing, and mark-read gating. Catches interactions; misses visual
  layout.
- Seam 3 — existing CSS/markup contract tests: desktop split geometry (left panel about 22rem, right
  panel flexible, split fills viewport height, internal list scrolling and pinned composer), narrow
  rules left unchanged, and selected-card marker. Catches the layout contract; misses rendered
  pixels.
- TDD starts red: each new behaviour test fails before the change and passes after it.
- No browser check is planned by default; if a rendered visual check is wanted, confirm before
  opening a browser.

## Required Skills

None — AGENTS.md already covers the repo's required skills.

## Acceptance Criteria

- [x] Above 48rem with no selected session, the Agents tab shows the existing full-width table.
- [x] Above 48rem with a selected session, the Agents tab shows the split view: fixed ~22rem left
      panel with narrow-style session cards, Home filter/reset and pager, and the Agent Chat in the
      right panel.
- [x] The selected card is marked and selecting another card swaps the right panel.
- [x] The split fills the height under the tab strip; the left list scrolls internally; the right
      message list scrolls internally with header, composer and footer fixed.
- [x] Close and Escape clear the selection and return to the full-width table; selection survives
      tab switches and clears on reload.
- [x] Ticket View Chat, Home New Chat draft, Diff Back and Discover Attach present in the desktop
      split view; the draft shows no selected card.
- [x] Mark-read occurs only when the selected chat is visible on the active Agents tab and the
      document is visible.
- [x] Resizing across 48rem with a session selected preserves the session in the matching layout.
- [x] At 48rem and below, the stacked card list and full-screen Agent Chat dialog behave as before.
- [x] Existing Agent Chat controls and content work inside the right panel; frontend tests and
      `./scripts/check.sh` pass.

## Out of Scope

- Changing the narrow/mobile Agents tab or full-screen Agent Chat dialog layout.
- Backend, API, database, schema, configuration, remote access or authentication changes.
- Resizable split divider, persisted selection, deep links or URL state.
- Redesigning the Agent Chat message content, composer or footer controls.

## Further Notes

This changes shipped Agents tab and Agent Chat dialog behaviour on desktop. The prior mobile Agent
Chat layout, Agents card layout and message alignment specs stay frozen; this spec covers the new
desktop split only. The ticket's phrase "layouted as the mobile one and move to the left" was
confirmed as the left panel using the narrow/mobile Agents card layout beside the chat content.
