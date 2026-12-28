# 03: Answer permission requests in Agent Chat

**What to build:** Pending opencode Permission Requests for an Agent Chat session tree are listed
with its messages and shown as permission cards with Allow once, Always and Deny actions. Answering
proxies opencode's permission reply and returns the updated pending list. Pending requests keep the
chat waiting and mark it unread on arrival like Question Forms; opening clears unread as usual; the
composer is hidden until requests and forms are clear. Cards show the message/action, resources,
and command/description, use the Question Form card styling and a one-card pager, preserve scroll
and existing form behavior, and surface errors like forms.

**Blocked by:** 02 (Interrupt Agent Chat response).

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/agent-chats/messages` adds non-null `pendingPermissions` from opencode's
      location-filtered permission request list, filtered to the root session and same-directory
      descendants, exposing `id`, `sessionId`, `action`, `resources`, `save`, `metadata`, `source`
      and `message`; failures behave like pending forms and location-not-found yields empty.
- [x] `POST /ticket/agent-chats/permissions/reply` takes `{sessionId, requestId, decision}` with
      `once|always|reject`, validates a known Agent Chat and pending request ownership, calls
      opencode's reply endpoint with `{"decision": decision}`, returns
      `{sessionId, requestId, pendingPermissions}`, and maps `VALIDATION_FAILED`,
      `AGENT_CHAT_NOT_FOUND`, `AGENT_PERMISSION_NOT_FOUND`, `AGENT_PERMISSION_INVALID`,
      `AGENT_PERMISSION_FAILED`, `AGENT_SERVICE_UNAVAILABLE`.
- [x] `permission.asked` marks the root Agent Chat unread and refreshes it; `permission.replied`
      refreshes it; waiting status counts pending permissions until answered; opening clears unread
      as usual.
- [x] Permission cards render adjacent to Question Forms on desktop and mobile with pager
      Previous/Next and `current / total`; header uses `message` when present else `action`; body
      shows Action, each Resource, and Command/Description when present as non-empty strings; only
      the active card shows Allow once, Always, Deny, all disabled in flight.
- [x] Reply success replaces the pending list from the response, clears card/error/pending state,
      adjusts pager, restores composer when no forms or permissions remain, and preserves scroll;
      failure shows inline card error and re-enables actions; not-found reloads messages to clear
      stale cards; Question Form behavior stays unchanged.
- [x] Backend fake-opencode tests cover list/filter/reply decisions/errors/updated list/waiting and
      unread events; frontend logic/markup tests cover card rendering, pager, actions, gating,
      error mapping and scroll; `doc/api.md` regenerated.
