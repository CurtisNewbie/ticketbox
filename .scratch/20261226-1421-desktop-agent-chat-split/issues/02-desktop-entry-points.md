# 02: Desktop chat entry points in split view

**What to build:** On desktop widths above 48rem, every existing Agent Chat entry point opens in the Agents tab split view instead of a modal: the Ticket View Chat button closes the Ticket View dialog, switches to the Agents tab and selects that session; Home New Chat switches to the Agents tab and shows the draft chat in the right panel with no selected card; the Diff page Back control returns to the Agents tab split with the Diff's session selected; a successful Unknown Session Attach from Discover selects the newly attached session in the split view. On narrow screens at or below 48rem each entry point keeps its current behaviour, including the full-screen dialog and Discover's close-and-refresh.

**Blocked by:** 01 Desktop Agents split view

**Repo:** ticketbox

**Status:** done

- [x] On desktop, Ticket View Chat closes the view dialog and opens the session in the Agents tab split view.
- [x] On desktop, Home New Chat opens the draft in the right panel with no selected card; clearing it returns to the full table.
- [x] On desktop, Diff Back returns to the Agents tab split view with the Diff's session selected.
- [x] On desktop, attaching an Unknown Session from Discover selects the new Agent Chat in the split view.
- [x] At 48rem and below, these entry points keep the existing full-screen dialog/close-and-refresh behaviour.
- [x] New tests fail before the change and pass after it; `./scripts/check.sh` passes.
