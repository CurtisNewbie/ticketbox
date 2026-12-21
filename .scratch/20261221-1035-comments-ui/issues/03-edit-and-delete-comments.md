# 03: Edit and delete comments in the UI

**What to build:** Every comment in the UI gets Edit and Delete actions. Editing works inline for text and images with the same composer controls; saving verifies and replaces text and the ordered image list, keeps the comment's source and original time, records the edit time, and shows an `Edited` label with the edit time on hover. Cancelling changes nothing. Deleting asks for confirmation, permanently removes the comment and its image rows, and keeps comment counts and unread state accurate. Append, edit, and delete work in all five ticket statuses and stay read-only on deleted tickets. The agent workflow remains append-only while the UI-facing update and delete endpoints implement the change.

**Blocked by:** 01, 02

**Repo:** ticketbox

**Status:** done

- [x] Update accepts a ticket id, comment id, content, and optional replacement `imageIds` (omitted keeps images, `[]` clears, list replaces in order, keeping existing comment images allowed and new ids must be unbound); resulting empty text+images is rejected.
- [x] Update edits any comment (agent or user), sets `editedAt` to server time, preserves `source` and original `time`, returns the updated comment with images, and rejects missing comment with `COMMENT_NOT_FOUND` and deleted ticket with `TICKET_READ_ONLY`.
- [x] Delete permanently removes any comment and its image rows, returns `{id, commentCount, unreadCommentCount}`, rejects missing comment with `COMMENT_NOT_FOUND`, and rejects deleted tickets with `TICKET_READ_ONLY`.
- [x] Deleting an unread comment lowers total and unread counts; deleting an already-read comment lowers total and last-read marker; unread never goes negative and remains total minus last-read.
- [x] All five ticket statuses allow append, edit, and delete; deleted tickets show comments read-only with no composer or actions.
- [x] UI shows Edit and Delete on every comment; Edit opens an inline composer with existing images and add/remove support; save refetches comments and shows `Edited` with edit-time tooltip; Cancel makes no change.
- [x] Delete opens a confirmation dialog naming the consequence; confirming removes the comment and refetches the list; errors are shown without losing the edit state.
- [x] Domain, HTTP, frontend logic, and browser verification cover edit/delete, source/time/edited rules, image replacement and deletion, unread accounting, confirm/cancel flows, and deleted-ticket read-only behavior; the ticketbox agent skill and generated API docs describe the final comment contract.
