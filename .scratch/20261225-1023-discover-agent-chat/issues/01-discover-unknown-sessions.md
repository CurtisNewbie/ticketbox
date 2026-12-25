# 01: Discover unknown opencode sessions

**What to build:** An Agents page user clicks a `Discover` button in the Agents tab toolbar and a
`Discover Sessions` dialog opens listing the Unknown Sessions: root opencode sessions with no Agent
Chat and not referenced by ticketbox, across all directories. Each row shows the opencode session
title (falling back to session id), session id, directory and the Agents page status label, served
by `GET /ticket/agent-chats/unknown` from the opencode 100-session list with best-effort status
derivation. The dialog shows loading, empty and error-with-Retry states and closes with Close
without side effects.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/agent-chats/unknown` returns `{sessions: [{sessionId, title, directory, status,
      statusLabel}]}` in opencode updated-desc order, filtering subagents and sessions already known
      to ticketbox (Agent Chat rows and current known-session sets), with status derived by the
      existing rules (empty on active-session read failure; per-directory skip on form/permission
      read failure); opencode service unavailability returns `AGENT_SERVICE_UNAVAILABLE`.
- [x] The Agents tab toolbar shows the `Discover` button and opens the native `Discover Sessions`
      dialog with loading, empty, error-with-Retry, list and Close behavior.
- [x] Each dialog row shows title, session id, directory and status label; discovery makes no
      writes.
- [x] Spawn domain and web tests cover filtering, ordering, title fallback, status derivation and
      degradation, and failure codes; frontend logic tests cover dialog/row state; embedded-page
      structural checks pass.
