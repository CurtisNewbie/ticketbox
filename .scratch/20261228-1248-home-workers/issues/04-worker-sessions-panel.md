# 04: Worker session panel and Agents marker UI

**What to build:** The selected Worker panel shows its Worker Sessions grouped by ticket, live or
current sessions first, then finished sessions with ticket title, ticket status, started/finished
time and a finished indicator. Selecting a session opens the reused Agent Chat view in that panel
with full Agent Chat parity for live sessions; finished sessions open the same Agent Chat view
as-is with the same controls, no special read-only mode, and work on desktop and mobile using the
existing responsive Agent Chat presentation. Worker-created Agent Chats show a Worker marker in
the Agents tab list/header with no new filter control, and retain existing presentation, unread,
read and remove behaviour.

**Blocked by:** 02 (Workers tab list and controls), 03 (Worker session history API and Agent Chat
marker).

**Repo:** ticketbox

**Status:** done

- [x] Selecting a Worker loads its Worker Sessions grouped by ticket with the live/current session
      first and finished sessions showing ticket title, status, time and finished indicator.
- [x] Selecting any live or finished session opens the reused Agent Chat view in the Worker panel
      with full existing Agent Chat parity and no separate read-only mode; narrow screens use the
      existing responsive presentation.
- [x] Worker-created Agent Chats show a Worker marker in the Agents list/header without adding a
      filter control; existing unread, read, diff, branch diff, images, forms, permissions,
      commands, tmux and remove behaviors remain intact.
- [x] Pure logic and embedded markup/VM tests cover session grouping, selection, marker rendering,
      reopened Agent Chat behavior and responsive layout.
