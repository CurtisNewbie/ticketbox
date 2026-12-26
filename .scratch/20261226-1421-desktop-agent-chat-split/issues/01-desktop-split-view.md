# 01: Desktop Agents split view

**What to build:** On desktop widths above 48rem, the Agents tab shows the existing full-width table when no session is selected. Selecting a session turns the tab into a split view: a fixed ~22rem left panel shows the sessions in the current narrow/mobile card layout with the Home filter, reset and pager above them and the selected card marked, and the right panel shows the existing Agent Chat content as a non-modal panel. The split fills the height under the tab strip; the left list scrolls internally and the right message list scrolls internally with header, composer and footer fixed. Close or Escape deselects and returns to the table. Selection survives tab switches in memory and clears on reload. Mark-read requires the selected chat to be visible on the active Agents tab and document visible. Crossing the 48rem breakpoint keeps the session in the matching layout, and narrow screens keep the stacked cards and full-screen dialog unchanged.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Above 48rem, no selected session shows the full-width Agents table.
- [x] Selecting a session shows the left narrow-style session cards with Home filter/reset and pager, selected card marked, and the Agent Chat content in the right panel.
- [x] The split fills the height under the tab strip; left list and right messages scroll internally; header, composer and footer stay fixed.
- [x] Selecting another card swaps the session; Close and Escape deselect to the table; selection survives tab switches and clears on reload.
- [x] Existing Agent Chat controls and content work in the right panel, and mark-read fires only while the selected chat is visible on the active Agents tab.
- [x] Resizing across 48rem preserves the selected session in the narrow dialog or desktop split; narrow behaviour is unchanged.
- [x] New tests fail before the change and pass after it; `./scripts/check.sh` passes.
