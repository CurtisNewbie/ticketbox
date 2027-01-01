# Code review rules: ticketbox

Mistakes this repo keeps making, each one a tell that shows up in a diff. Written by reviews;
empty until one finds a mistake here.

- **Async action double-submit**: a save/submit handler awaits a request without an in-flight guard or
  leaves its action controls enabled, so repeated clicks send duplicate requests; set a pending flag
  and disable the triggering controls until the request settles.
- **Mode-dependent overlay width**: a state/mode class that resizes a dialog or panel leaves a
  fixed-position sibling positioned against the old width, so it overlaps the wider content; position
  the sibling from the active dialog width or move it inline for that mode.
- **Dead control**: a toggle or action is shown while its precondition is false (no changes → Show
  Diff), or its dependent pane stays open when the precondition disappears; hide the action when it
  cannot act and close its pane when the precondition becomes false.
- **SQLite ASCII-only case folding**: SQLite `lower()` and `LIKE` fold ASCII only, so a
  case-insensitive uniqueness check or search over user-entered text accepts duplicates or misses
  non-ASCII variants; store a Go-folded key at write time and compare/search that column.
- **Async action captures insertion point at start**: an action that inserts into a text field after
  async work reads the caret/selection when it completes, or allows edits that rewrite the text and
  invalidate pending offsets while it is in flight, so the insert lands in the wrong place; capture
  the selection when the action starts and block invalidating mutations until pending work settles.
- **Row action without table width update**: a fixed-layout table gains or loses a row action
  without resizing its Actions column and table minimum width, so action buttons clip or paint
  outside the cell; update the column width and minimum width with the action change, and check the
  rendered layout at a wide and a minimum viewport.
- **Cross-page local message merge**: a local-message overlay is tested only on single-page or
  anchor-present cases, so fallback records vanish in the gap between page boundaries or duplicate
  when the anchor sits on another page; add a full cursor-traversal test covering missing or deleted
  anchors, anchors on older pages, empty anchors, and gap timestamps, asserting each local message
  appears once in order.
- **Ticket row update without updated_at**: a `TableTicket` `Set` update omits `updated_at`, so the
  ticket's freshness stays stale; set `updated_at` in the same update.
- **Stopped attachment fixture with missing window**: a test models a stopped Ready Agent Attachment
  with an empty tmux window listing, so the auto-clear deletes the attachment; model a stopped
  attachment with a listed dead-pane window (`Dead: true`).