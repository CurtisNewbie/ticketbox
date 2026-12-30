**Status:** done

## Problem Statement

**Agent Chat Local File Preview** is restricted to Local access: an authenticated **Remote Session**
gets an empty `localFiles` array, ordinary links, and the file endpoint returns `403 LOCAL_ONLY`.
A remote user viewing an Agent Chat cannot preview the workspace markdown or HTML files the
assistant linked, although they can use the rest of Ticketbox through Remote access. The user wants
Remote access to support the same local file previews.

## Solution

Allow an authenticated **Remote Session** to receive the same `localFiles` metadata and open the
same shared preview overlay as Local access. Non-loopback requests still require a valid Remote
Session through the existing Remote access middleware; remote access disabled or missing/expired
session returns `401`, and remote management endpoints stay local-only. The file endpoint keeps all
workspace, file-type, size, fresh-read, header and HTML sandbox checks unchanged. Runtime docs, ADR
and skill wording stop saying previews are local-only.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user on a remote device with an active Remote Session, I want assistant-linked
   workspace markdown and HTML links to open the shared preview overlay, so that I can read the
   same prototype or notes I can read locally.
2. As a Ticketbox user, I want remote previews to keep the same workspace, file-type, size and HTML
   sandbox restrictions, so that remote previews cannot expose other local files or run HTML as
   Ticketbox.
3. As a Ticketbox user, I want unauthenticated non-loopback requests and requests while Remote
   access is disabled to stay rejected with `401`, so that enabling remote previews does not open
   local files to the LAN.
4. As a Ticketbox user, I want remote access management endpoints to stay local-only, so that
   remote preview support does not widen remote administration.
5. As a Ticketbox user, I want local previews to keep working unchanged, so that loopback behavior,
   headers and overlay tests stay green.
6. As an agent or maintainer, I want the skill, glossary and ADRs to describe authenticated Remote
   Session preview access accurately, so that no documentation says previews are local-only.

## Implementation Decisions

- Message listing no longer gates local-file metadata extraction on loopback access. For every
  authenticated request reaching the handler (loopback or Remote Session), assistant messages carry
  accepted `localFiles[]` metadata; the internal message-listing API drops its local-access flag and
  always extracts accepted local files.
- The file endpoint is no longer in the Remote middleware's local-only route set and no longer has
  its own loopback check. The existing Remote middleware authenticates non-loopback requests before
  the handler: missing or expired Remote Session is `401`, disabled Remote access is `401`, and valid
  Remote Session reaches the handler.
- Keep the file contract unchanged: `GET /ticket/agent-chats/file?sessionId=&messageId=&index=`,
  assistant-linked regular markdown/HTML files only, inside the real opencode session workspace,
  non-empty and at most 10 MiB, at most 20 accepted files per message, fresh read per request, markdown
  or HTML content type, `nosniff`, `no-referrer`, HTML sandbox CSP including direct navigation.
- Remote Session management and One-time Link endpoints stay local-only; this change only removes
  the file preview route from that local-only list. An authenticated Remote Session still signs
  itself out at `/remote/session/sign-out`.
- Frontend behavior needs no new mode: remote message data now carries `localFiles[]`, so existing
  local-file normalization, link binding and shared overlay fetch work with the Remote Session
  cookie; messages with empty metadata keep ordinary markdown links.
- Update API descriptions and regenerate API docs; update ADR-0003, ADR-0004, glossary and ticketbox
  skill wording from local-only to Local access or authenticated Remote Session.

## Contracts

### Data

N/A — no table, column or payload shape changes; `localFiles[]` shape and always-present array stay
unchanged and now populate for authenticated Remote Session requests too.

### Interfaces

| Interface | Change |
|---|---|
| `GET /ticket/agent-chats/messages` | authenticated Remote Session responses now include accepted `localFiles[]` metadata like Local access |
| `GET /ticket/agent-chats/file` | accessible to loopback and authenticated Remote Session; non-loopback without session or with Remote access disabled stays `401`; validation/file errors unchanged |
| Remote management endpoints (`/remote/enabled`, `/remote/link`, `/remote/link/qr`, `/remote/sessions*`) | remain local-only; `/remote/session/sign-out` still allows an authenticated Remote Session to sign itself out |
| `spawn.GetAgentChatMessages` | drops optional local-access flag; always extracts accepted local files |

### Config

N/A — no new config key; Remote access enabled/disabled behavior is unchanged.

## Invariants

- Only assistant-linked markdown/HTML files inside the opencode session workspace are previewable;
  no arbitrary path, symlink escape, directory, non-regular file, non-markdown/HTML type or >10 MiB
  file is accepted.
- HTML preview bytes always carry the sandbox CSP and `nosniff`/`no-referrer`, including direct
  navigation; HTML never executes with Ticketbox origin or credentials.
- Non-loopback access requires a valid Remote Session; disabling Remote access revokes/denies remote
  requests. Remote administration remains loopback-only.
- Orchestration: Remote middleware authenticates non-loopback requests before the handler; the
  handler re-extracts the referenced file from the message and workspace on each request with no
  stored copy, lock or cache.

## States and failure

- Loopback requests keep working unchanged.
- Non-loopback request without/expired Remote Session → `401` before the handler.
- Non-loopback request while Remote access is disabled → `401` before the handler.
- Authenticated Remote Session request to the file endpoint → normal handler checks and existing
  failure codes (`VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_CHAT_FILE_NOT_FOUND`,
  `AGENT_SERVICE_UNAVAILABLE`, `AGENT_SESSION_NOT_FOUND`, `AGENT_SESSION_LOCATION_NOT_FOUND`,
  `AGENT_CHAT_FAILED`); `403 LOCAL_ONLY` no longer returned by this endpoint.
- Remote management endpoints (`/remote/enabled`, `/remote/link`, `/remote/link/qr`, `/remote/sessions*`) continue returning `403 LOCAL_ONLY` for non-loopback requests; `/remote/session/sign-out` allows an authenticated Remote Session to sign itself out.

## Boundaries

- Remote access middleware owns authentication and enabled-state gating for non-loopback requests;
  it reads Remote Session storage and rejects before controller handlers.
- opencode session workspace is a read-only boundary; previews read current bytes on request and
  never write or cache.

## Testing Decisions

- HTTP seam (existing agent-chat local-file and remote HTTP test harness): non-loopback without
  session returns `401`; disabled Remote access returns `401`; authenticated Remote Session gets
  `localFiles[]` metadata and `200` file bytes with markdown/HTML headers and CSP; loopback behavior
  stays unchanged; remote management endpoints still return `403 LOCAL_ONLY`.
- Domain seam: message listing always extracts accepted local files for assistant messages;
  rejected local files still omitted; no local-access flag remains.
- Frontend harness: existing local-file preview and empty-metadata link tests keep passing; no new
  frontend behavior required.
- Run repository check script for the final gate; targeted Go tests during implementation.

## Required Skills

- `miso` — web route/middleware behavior, handler descriptions, generated API registration and
  testing conventions.

## Acceptance Criteria

- [x] Authenticated Remote Session requests receive accepted `localFiles[]` metadata and can download preview bytes with unchanged markdown/HTML headers and sandbox CSP.
- [x] File endpoint no longer returns `403 LOCAL_ONLY` to authenticated Remote Session; non-loopback unauthenticated, expired-session and Remote-access-disabled requests stay `401`.
- [x] Remote management endpoints remain local-only with `403 LOCAL_ONLY`.
- [x] Message listing always extracts accepted local files for assistant messages; rejected links and non-assistant messages keep empty `localFiles[]`.
- [x] Existing loopback preview behavior, workspace/type/size/fresh-read checks and shared overlay behavior stay unchanged.
- [x] API descriptions, generated API docs, ADR-0003, ADR-0004, glossary and ticketbox skill describe Local access or authenticated Remote Session previews.
- [x] `./scripts/check.sh` passes.

## Out of Scope

- Removing Remote Session authentication or changing Remote access enable/revoke/session management.
- Allowing previews for non-assistant messages, arbitrary workspace paths or non-markdown/HTML types.
- Adding a separate remote-file-preview config toggle.
- Frontend redesign; existing overlay and link binding are reused.
- Editing frozen shipped specs under `.scratch/`.

## Further Notes

This change reverses the local-only part of ADR-0004 while keeping workspace confinement and the
HTML sandbox. Remote users already access tickets and Agent Chats through Remote Session; this adds
read access to workspace markdown/HTML files the assistant explicitly linked, bounded by the same
limits and HTML isolation.
