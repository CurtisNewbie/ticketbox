# 02: Attach a discovered session

**What to build:** Each row in the Discover dialog has an `Attach` button. Attaching creates one
Agent Chat for the session through `POST /ticket/agent-chats/unknown/attach`: it binds the live tmux
window already hosting the session, creates a chat-only Agent Chat when the session is active in
opencode or already runs outside tmux, or spawns one tmux window in the most recently active tmux
session at the session directory when the session is idle. Home resolves from an exact active Home
Option path match, else the directory basename; the spawned window is named `<Home>-<short session
id>` with the prompt-less command for the existing session id. The dialog closes and the Agents
list refreshes on success, showing the new Agent Chat; a duplicate is rejected with
`AGENT_CHAT_EXISTS`, and any failure shows the error, refreshes the row list and leaves no stray
window or row.

**Blocked by:** 01 — Discover unknown opencode sessions

**Repo:** ticketbox

**Status:** done

- [x] `POST /ticket/agent-chats/unknown/attach` implements Bind, Chat-only and Spawn mode selection
      and the Home resolution from the spec, creates one Agent Chat row with the resolved Home and
      appropriate tmux target, and returns `{sessionId}`.
- [x] Duplicate attach (including concurrent) is rejected with `AGENT_CHAT_EXISTS`; missing/non-root
      session, opencode unavailability, directory, tool and persistence failures return the spec's
      failure codes; a window created before a persistence failure is killed.
- [x] Attach creates no ticket link, Agent Attachment, Agent Spawn record or ticket change; bound and
      spawned chats show Running with opencode status on the refreshed Agents list, and chat-only
      chats stay listed and removable.
- [x] All dialog row `Attach` buttons disable while an attach request is pending; success closes the
      dialog and refreshes the Agents list; failure shows the error and reloads the unknown list.
- [x] Spawn domain and web tests cover bind, chat-only, spawn, Home resolution, duplicate rejection,
      failure codes and rollback; frontend logic tests cover pending/error/success state;
      embedded-page structural checks pass.
