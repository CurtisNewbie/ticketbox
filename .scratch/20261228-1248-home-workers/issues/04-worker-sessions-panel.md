# 04: Worker session panel and Agents marker UI

**What to build:** The selected Worker panel shows its Worker Sessions grouped by ticket, live or
current sessions first, then finished sessions with ticket title, ticket status, started/finished
time and a finished indicator. The list is read-only: no Agent Chat view is embedded in the Workers
tab and selecting a session does not open chat. Agent Chats are viewed in the Agents tab, where
worker-created Agent Chats show a Worker marker in the list/header with no new filter control, and
retain existing presentation, unread, read and remove behaviour.

**Blocked by:** 02 (Workers tab list and controls), 03 (Worker session history API and Agent Chat
marker).

**Repo:** ticketbox

**Status:** done

- [x] Selecting a Worker loads its Worker Sessions grouped by ticket with the live/current session
      first and finished sessions showing ticket title, status, time and finished indicator.
- [x] Worker Sessions stay a read-only list grouped by ticket; no Agent Chat is embedded in the
      Workers tab and selecting a session does not open chat. The Worker panel has a close button
      at the bottom right.
- [x] Worker-created Agent Chats show a Worker marker in the Agents list/header without adding a
      filter control; existing unread, read, diff, branch diff, images, forms, permissions,
      commands, tmux and remove behaviors remain intact.
- [x] Pure logic and embedded markup/VM tests cover session grouping, selection, marker rendering,
      reopened Agent Chat behavior and responsive layout.
