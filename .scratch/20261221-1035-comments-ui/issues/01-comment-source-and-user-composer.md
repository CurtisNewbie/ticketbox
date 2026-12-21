# 01: Comment source and user text composer

**What to build:** A user can open any non-deleted ticket, see the comments panel even when it has no comments, and add a text comment from a composer at the top of the panel. Comments carry a source: existing comments become `agent`, agent API appends default to `agent`, and UI appends are `user`; each comment shows an `Agent` or `User` badge. User appends do not raise the unread badge; agent appends keep the current unread behavior. Comment entries gain a stable id and source, and the comment list returns them.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Existing stored comments are backfilled once with a generated stable id and source `agent`, without changing counts or ticket `updatedAt`.
- [x] Comment append accepts optional `source` (`agent` default, domain `agent|user`), rejects invalid source with `VALIDATION_FAILED`, and keeps blank content rejection; the comment list returns `id` and `source` for each comment.
- [x] UI sends `source=user` from the comments composer; a user append advances both total comment count and last-read marker so unread stays unchanged; an agent append increments unread as today.
- [x] For every non-deleted ticket the comments panel is visible with the composer at the top even when there are zero comments; posting clears the composer and refetches comments from the server.
- [x] Each comment shows an `Agent` or `User` badge; comments remain plain text, newest first.
- [x] Deleted tickets show existing comments read-only with no composer; no edit/delete actions yet.
- [x] Domain, HTTP, and frontend logic seam tests cover source backfill/default/user-unread rules; the ticketbox agent skill and generated API docs describe comment source.
