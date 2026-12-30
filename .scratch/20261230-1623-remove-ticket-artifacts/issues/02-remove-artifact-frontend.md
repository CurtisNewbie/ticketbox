# 02: Remove artifact UI from the embedded frontend

**What to build:** The embedded frontend stops showing artifact cards in tickets and comments and
removes the Agent Chat Prototypes button, dialog, state, list and removal actions. The shared
full-screen preview overlay stays and is owned by **Agent Chat Local File Preview**, with local
markdown and sandboxed HTML previews behaving as before.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Ticket view and comment rendering contain no artifact cards or artifact section.
- [x] Agent Chat has no Prototypes button, dialog, artifact list or remove action.
- [x] Ticket, comment and Agent Chat data normalization no longer maps artifact fields; artifact URL and list helpers and prototype labels are removed.
- [x] Shared preview overlay still renders local markdown and sandboxed HTML through the existing preview flow, including close, Escape, backdrop and focus behavior.
- [x] Frontend tests drop artifact assertions and keep local markdown/HTML link preview, overlay and remote-link behavior passing.
