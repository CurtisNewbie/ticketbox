# 02: Home-attached Agent Chat lifecycle and Agents tab integration

**What to build:** A ticketless Agent Chat counts as attached to its Home while its tmux window exists. The Agents tab shows `Home` in the Attached column, includes a running home-attached chat in `Agents Attached`, matches its Home snapshot in the Home filter, and shows unread activity. Close Tmux or a successful tmux listing missing the window clears the recorded target and detaches the chat; tmux being unavailable preserves attachment. Remove is refused while attached to a Home or ticket, and succeeds once detached, deleting only the ticketbox row and command messages. Home Option rename/delete leaves existing chat Home snapshots unchanged.

**Blocked by:** 01: New Chat from Homes table launches and records ticketless Agent Chat

**Repo:** ticketbox

**Status:** done

- [x] `homeAttached` is true only while the chat has a non-empty Home snapshot and its recorded tmux window exists; Close Tmux success clears the target, a successful tmux window listing missing the target clears it, and a failed tmux listing keeps the target and attachment unchanged; detached rows stay listed with their Home snapshot.
- [x] Agents tab Attached column shows `Home` for a home-attached chat (and combines with ticket count when both attachments exist); Tickets column stays empty for a ticketless chat; Remove is hidden while attached and visible once detached.
- [x] The Agents Home filter matches a ticketless chat's Home snapshot case-insensitively; `GET /ticket/agent-summary` counts a running home-attached chat in the attached summary; unread activity works for a ticketless chat through the existing Chat APIs.
- [x] Remove returns `AGENT_CHAT_ATTACHED` while attached to a Home or ticket, succeeds after detach deleting only the row and command messages, and never touches the opencode session.
- [x] Renaming or deleting a Home Option leaves existing chats' Home snapshots unchanged; only a new launch requires an active matching Home Option with a valid path; existing ticket Spawn and ticket-attached Agent Chat behavior stays unchanged.
- [x] Domain, HTTP and frontend logic tests cover the attachment lifecycle, tmux-unavailable retention, Attached/Remove display, Home filter, summary count and Remove rules.
