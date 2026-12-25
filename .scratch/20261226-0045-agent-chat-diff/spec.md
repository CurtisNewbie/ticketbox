**Status:** done

## Problem Statement

OpenCode records a structured diff of the files an Agent Chat session changed, and its TUI can show that diff. Ticketbox does not expose it. A ticketbox user watching or reviewing an Agent Chat cannot see what the agent changed without leaving ticketbox and running OpenCode or Git separately.

## Solution

Add a dedicated, view-only Diff page to ticketbox that shows OpenCode's built-in session diff for an Agent Chat. A Diff button in the Agent Chat opens the page with that chat selected; the page also lists Agent Chats so another chat's diff can be selected lazily. The diff covers the whole session from the first user message since the last location switch to the newest user message, requests bounded hunks with `context=12`, and renders stacked per-file cards using the existing diff table styling and a unified-patch parser. It fetches on open/select and on a manual Refresh button, with no background polling. Service-unavailable, missing-session, and empty-diff outcomes are distinct, and binary or empty patches show a per-file note instead of a patch.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want a Diff button in Agent Chat so that I can open the diff for the chat I am viewing.
2. As an Agent Chat user, I want the Diff page to open with that chat already selected so that I do not have to pick it again.
3. As an Agent Chat user, I want to select another Agent Chat on the Diff page so that I can view another session's diff without leaving the page.
4. As an Agent Chat user, I want the selected chat's diff fetched lazily so that opening the page does not request every Agent Chat's diff.
5. As an Agent Chat user, I want the diff to cover the whole session since the last location move so that I see all changes made in the session's current location, not just the newest turn.
6. As an Agent Chat user, I want the session's first user message since the last location switch and its newest user message used as the diff range so that the range matches the session's current location and does not hit OpenCode's location-change range error.
7. As an Agent Chat user, I want bounded hunks with `context=12` so that larger sessions stay readable and payloads stay smaller.
8. As an Agent Chat user, I want a Refresh button so that I can request an updated diff after the agent changes more files.
9. As an Agent Chat user, I want no background polling so that the page does not repeatedly call OpenCode while I am reading.
10. As an Agent Chat user, I want stacked per-file cards showing the file path, status, addition count and deletion count so that I can scan the change set.
11. As an Agent Chat user, I want each card's patch rendered with the existing diff table styling so that the page looks consistent with ticketbox's other diff view.
12. As an Agent Chat user, I want added, deleted, modified, hunk and context lines distinguishable so that I can read the patch.
13. As an Agent Chat user, I want a clear per-file note when a binary or otherwise empty patch is returned so that I know why the card has no patch text.
14. As an Agent Chat user, I want a neutral empty state when OpenCode returns no files so that I am not told there are no changes when the session may be outside Git or have snapshots disabled.
15. As an Agent Chat user, I want a distinct service-unavailable error when OpenCode's service file is missing or unreachable, or authentication fails, so that I know to check the OpenCode service.
16. As an Agent Chat user, I want a distinct session-not-found error when OpenCode reports the session missing, so that I can tell a stale chat link from a service outage.
17. As an Agent Chat user, I want a generic failure state for other OpenCode failures, so that the page degrades cleanly without hiding the cause.
18. As an Agent Chat user, I want the Diff button hidden or disabled when the chat has no OpenCode session yet, so that there is no dead control for a draft Agent Chat.
19. As a ticketbox user, I want a Back control on the Diff page so that I can return to the tab I came from.
20. As a remote ticketbox user, I want the Diff page available to remote sessions when Remote access is enabled, per the existing remote access decision, so that remote review works like the rest of the app.
21. As a ticketbox developer, I want the OpenCode diff endpoint called from the backend with existing service discovery and Basic auth, so that the OpenCode password never reaches the browser.
22. As a ticketbox developer, I want OpenCode message scanning and diff requests to reuse existing Agent Chat ownership checks, error codes and OpenCode client patterns, so that behavior matches other Agent Chat endpoints.
23. As a ticketbox developer, I want the patch parser and diff view helpers as pure frontend logic with Node tests, so that parsing and rendering decisions are verified without a browser.
24. As a ticketbox developer, I want backend tests over a fake OpenCode HTTP server for message-range selection, request parameters and failure mapping, so that OpenCode integration stays stable.
25. As a ticketbox developer, I want the repo check script to remain the final gate, covering Go tests, generated API drift, embedded frontend syntax and Node tests.

## Implementation Decisions

- **Diff page entry.** A `Diff` button appears in the Agent Chat footer actions when the chat has an OpenCode session id; it is hidden for a draft chat with no session. Clicking it closes the Agent Chat dialog and opens the dedicated Diff page with that Agent Chat selected. The page has a Back control returning to the previously active tab.
- **Dedicated Diff page.** The page is a new top-level view (not a header tab) with its own Back control, an Agent Chat selector, an empty/loading/error area, a Refresh button, and the stacked file cards. The selector is populated from the existing Agent Chats list, labelled with each chat's Home and session identity, and the chat opened from Agent Chat is preselected.
- **Lazy fetch and refresh.** Selecting a chat requests only that chat's diff. Opening the page with a preselected chat requests that chat's diff once. Refresh refetches the currently selected chat. Stale responses from an earlier selection are ignored. No polling or SSE-driven automatic refetch is added.
- **OpenCode source.** The backend calls OpenCode's V2 session diff endpoint (`GET /api/session/{sessionID}/diff`) using the existing local service discovery (`service.json`) and Basic auth username `opencode`. The OpenCode password stays in backend configuration and is never returned to the browser.
- **Whole-session range.** The backend reads the OpenCode session message list to find user messages and location switches. It selects `from` as the first user message at or after the newest location-switch marker, or the first user message when the session never moved, and `to` as the newest user message. If the session has no user message at or after the newest location-switch marker, the endpoint returns an empty file list without calling the diff endpoint. When `from` and `to` are the same user message, only `from` is sent; otherwise both are sent. `context=12` is always sent.
- **Request timeout.** The session diff request uses a dedicated 30-second HTTP timeout rather than the existing short OpenCode request timeout, and respects request cancellation. Session message paging keeps existing OpenCode message-fetch behavior.
- **Response normalization.** The backend decodes OpenCode's `{data: FileDiff.Info[]}` response and returns a non-null `files` array with each entry's `file`, `patch`, `additions`, `deletions`, and `status` preserved, plus a server-owned `statusLabel` display label (`Added`, `Deleted`, `Modified`). A malformed or undecodable diff response or unexpected status becomes the generic Agent Chat failure; HTTP 401, connection failure, or missing service file becomes service unavailable; HTTP 404 becomes session not found; an invalid range (400) or a diff request timeout/cancellation becomes the generic Agent Chat failure.
- **Agent Chat ownership.** The handler validates a non-blank session id, checks the session is a known/observed Agent Chat using the existing Agent Chat observation check, and returns the existing Agent Chat not-found code for an unknown chat before calling OpenCode. Blank session id returns validation failed. Unknown Agent Chat returns Agent Chat not found.
- **Rendering.** Parse each file's `patch` as a git unified patch: skip file header lines (`diff --git`, `---`, `+++`), start hunks at `@@ -old,start +new,start @@`, track old and new line numbers across context, deletion and addition lines, and render rows into the existing diff table structure (line-number columns, sign column, code column, hunk/insert/delete row classes). Use the existing diff CSS variables and classes; no syntax highlighting, split view, image previews, or client-side truncation/virtualization are added.
- **File cards.** Each file is a card with a header showing the path, a status label (`Added`, `Deleted`, or `Modified`), and `+additions` / `−deletions` counts. The patch table follows the header. When `patch` is empty (for example a binary file), show `No patch available for this file.` instead of an empty table.
- **Page states.** Loading shows a loading state for the selected chat. An empty `files` array shows the neutral text `No diff available`. Service unavailable, Agent Chat not found, OpenCode session not found, and generic failure use distinct error messages mapped by the existing Agent Chat error-code handling; the error state offers retry/Refresh.
- **No persistence or caching.** No database table, column, migration, server cache, or stored diff snapshot is added. The diff is read from OpenCode on each request. The backend read path owns validation, Agent Chat observation, message-range selection, OpenCode calls and response normalization; it is stateless and writes no rows. The frontend owns page state, selection, refresh ordering and rendering.
- **Remote access.** The diff endpoint is a normal ticketbox API route and follows ADR 0002: loopback is unauthenticated and remote sessions with Remote access enabled can call it. No local-only exclusion is added.
- **Vocabulary.** User-facing and spec terminology uses the glossary terms **Ticket**, **Agent Chat**, **Home**, **Remote access**, and **Session** only as part of Agent Chat/session identity; OpenCode terms such as session diff and location switch stay in the OpenCode boundary sections.

## Testing Decisions

- Good tests assert external behavior at existing seams: HTTP request/response contracts for the backend, pure parsing/view logic for the frontend, and rendered DOM behavior in the existing Node harnesses. They do not assert private helper structure.
- Backend domain tests extend the existing fake OpenCode HTTP server seam: assert the message-list call used to find user messages, the diff call query (`from`, `to`, `context=12`), omission of `to` when `from` equals `to`, range selection after the newest location-switched marker, empty result when no user message follows the marker, and mapping of OpenCode 401/404/400/other/network failures to existing error codes. Include a check that the OpenCode password is never present in the ticketbox response.
- Web handler tests extend the existing ticket router and fake OpenCode service-file harness: assert the JSON response contract and `files` field shape, non-null empty list, validation failure for blank session id, unknown Agent Chat code, and remote-session access matching ADR 0002.
- Frontend pure-logic tests extend the shared Node frontend test file: parse unified patches into hunk/context/add/delete rows with correct old/new line numbers, ignore file header lines, handle empty patches and `\ No newline at end of file`, format status/count labels, and keep existing ticket-field diff helpers unchanged.
- Frontend DOM harness tests extend the existing embedded-script harnesses: Diff button presence/hiding for a draft chat, opening the dedicated page with the selected chat, Agent Chat selector changing the selected chat, one lazy fetch per selection with stale-response protection, manual Refresh refetching, loading/empty/service-unavailable/session-not-found/generic error states, stacked file cards with counts and `No patch available for this file.`, Back returning to the previous tab, and no polling.
- Run the repo's existing check script as the final gate; it covers Go tests, frontend Node tests, embedded frontend syntax, input attributes, status tone contrast and misoapi API/doc drift.

## Required Skills

None — `AGENTS.md` already requires `miso` at the start of every ticketbox task; the lane adds `tdd` and `code-review`.

## Acceptance Criteria

- [ ] Agent Chat has a Diff button that opens the dedicated Diff page with that Agent Chat selected, and the button is hidden for a draft chat with no OpenCode session.
- [ ] The Diff page lists Agent Chats, allows selecting another chat, keeps the selected chat preselected from the Agent Chat button, and has a Back control.
- [ ] The backend exposes the Agent Chat diff endpoint, validates/observes the Agent Chat, reads OpenCode session messages to pick `from`/`to` across the whole session since the last location switch, sends `context=12`, and maps failures to the existing Agent Chat error codes.
- [ ] The endpoint returns a non-null `files` array with `file`, `patch`, `additions`, `deletions` and `status`, including an empty array when no diff is available.
- [ ] The Diff page renders stacked per-file cards with path, status label, counts and patch rows using the existing diff styling, shows `No patch available for this file.` for empty/binary patches, and shows the neutral `No diff available` empty state.
- [ ] Selecting a chat fetches only that chat's diff; Refresh refetches the selected chat; stale responses are ignored; no polling or SSE auto-refresh is added.
- [ ] Loading, service-unavailable, session-not-found, unknown Agent Chat and generic failure states are distinct and offer retry.
- [ ] The OpenCode password never reaches the browser, no database schema/config change is added, and remote sessions can call the endpoint per ADR 0002.
- [ ] Backend and frontend tests cover the above at existing seams, and the repo check script passes.

## Out of Scope

- Git mutations (stage/commit/discard) from ticketbox.
- Inline review comments or annotations on diff lines.
- Diff for arbitrary local repositories or working-copy/branch/committed diffs not tied to Agent Chat sessions.
- Remote forge (GitHub/GitLab) diff integration.
- Changes to the existing edit-dialog Show Diff for ticket fields.
- Syntax highlighting, split/unified toggling, image previews, or virtualized rendering.
- Storing, caching or persisting diff history in ticketbox.
- Background polling or live SSE diff updates.
- Version-gating OpenCode beyond the V2 API responses.

## Further Notes

- Provenance: `doc/discussions/diff-view/map.md` and its topic folder hold the wayfinding decisions and OpenCode diff research; optional context, never required reading.
- Verified against local OpenCode `2.6.4`; the endpoint is OpenCode V2 (`2.x`), described by OpenCode as experimental, so integration tests should use the existing fake-server seam and a live check can confirm behavior.
- OpenCode's session diff is turn based; ticketbox derives a whole-session range from user messages because OpenCode rejects ranges that cross a location switch. Snapshots are scoped to the session's active directory inside its Git worktree, exclude ignored files and untracked files over 2 MiB, cap total patch output at 10 MB, and return an empty patch for binary files.
- File paths returned by OpenCode are relative to the Git worktree root, not the session directory; display them as returned.

## Contracts

### Data

No SQLite table, column or migration changes. The contract is the JSON response of the Agent Chat diff endpoint.

Agent Chat diff response (`data`):

| Field | Type | Presence | Rule |
|---|---|---|---|
| `files` | array | always | Non-null; OpenCode session diff entries in returned order; `[]` when no diff is available |

`files[]` entry:

| Field | Type | Presence | Rule |
|---|---|---|---|
| `file` | string | always | Worktree-root-relative path as returned by OpenCode |
| `patch` | string | always | Git unified diff text (`a/`/`b/` headers, `@@` hunks); `""` for binary or empty patch |
| `additions` | integer | always | Non-negative addition count |
| `deletions` | integer | always | Non-negative deletion count |
| `status` | string | always | `added`, `deleted`, or `modified` |
| `statusLabel` | string | always | Display label for `status`: `Added`, `Deleted`, or `Modified`; trimmed raw status for an unknown value |

Cardinality: one Agent Chat has one OpenCode root session id; one OpenCode session has many user messages and turns; one session diff response has many file entries, each keyed only by its position in the returned list (no persistence or uniqueness assumption beyond OpenCode's response). A rename appears as a deleted entry plus an added entry. Each response is a fresh read; no diff row is stored.

### Interfaces

`GET /ticket/agent-chats/diff` with query parameter `sessionId` (form/query string). Response uses the standard ticketbox envelope; `data` is the diff response above. The backend calls OpenCode `GET /api/session/{sessionID}/message` (paged as needed) and `GET /api/session/{sessionID}/diff?from=...&to=...&context=12`, with Basic auth username `opencode` and the local service password.

Failure codes:

| Code | Condition |
|---|---|
| `VALIDATION_FAILED` | Blank `sessionId` |
| `AGENT_CHAT_NOT_FOUND` | The session is not a known/observed Agent Chat |
| `AGENT_SERVICE_UNAVAILABLE` | OpenCode `service.json` is missing/invalid, connection fails, or OpenCode returns 401 |
| `AGENT_SESSION_NOT_FOUND` | OpenCode returns 404 for the session |
| `AGENT_CHAT_FAILED` | OpenCode returns 400 or another non-200 status, the response cannot be decoded, the diff request times out or is canceled, or an unexpected upstream failure occurs |

OpenCode request rules:
- `from` is the first `user` message at or after the newest `location-switched` message, or the first `user` message if none exists.
- `to` is the newest `user` message.
- If no `user` message exists at or after the newest location switch, return `{files: []}` without calling the diff endpoint.
- If `from` equals `to`, send only `from`; otherwise send both.
- Always send `context=12`.
- The diff request has a 30-second timeout and respects cancellation.

### Config

N/A — no new configuration key, default or knob. The existing OpenCode service discovery and Basic auth configuration are reused.

## Invariants

- The OpenCode password never appears in any ticketbox API response or frontend payload.
- The Diff page never mutates files, Git state or OpenCode state; it is read-only.
- No database schema, migration, cache or persisted diff snapshot is added.
- Diff file entries are returned in OpenCode's order with OpenCode's paths and counts; ticketbox does not re-sort or recompute them.
- `files` is always a non-null array; an empty list means "no diff available", not "no changes".
- `context=12` is always requested for session diffs.
- The selected whole-session range never crosses a location switch.
- Existing Agent Chat behavior, routes and error codes remain unchanged.
- The existing edit-dialog ticket-field diff behavior and helpers remain unchanged.

## States and failure

Page states for the Diff page: idle/no selection, loading, loaded with files, loaded empty (`No diff available`), and error. Selecting a chat or pressing Refresh moves to loading and replaces the result on success; a stale response from an earlier selection is discarded. Error states are distinct for service unavailable, Agent Chat not found, OpenCode session not found, and generic failure; each offers retry/Refresh.

Backend read flow: validate session id → observe/check Agent Chat → read OpenCode endpoint → read session messages → select range → call session diff → normalize file list. Any failure maps to the error codes above and writes no rows. Missing service or OpenCode 401 is service unavailable; OpenCode 404 for the session is session not found; 400 or other failures are generic failure. Empty OpenCode diff lists are success with `files: []`.

## Boundaries

- **OpenCode message and diff APIs**: ticketbox reads the session message list and session diff read-only through the local OpenCode service, using service-file discovery and Basic auth; OpenCode owns message order, user-message ids, location switches, snapshots, paths, patches, counts and limits. Ticketbox never writes to OpenCode for this feature. Reads are idempotent; order is OpenCode's order. If OpenCode is unavailable, ticketbox returns `AGENT_SERVICE_UNAVAILABLE`; if the session is missing, `AGENT_SESSION_NOT_FOUND`; if snapshots or Git are unavailable, OpenCode returns an empty list and ticketbox returns `{files: []}`.
- **Agent Chat storage**: ticketbox reads the Agent Chat's stored OpenCode session id and uses the existing Agent Chat observation check; no new write, lock or cache exists on this path.
- **Browser**: the ticketbox backend returns the normalized diff payload; the browser owns selection, refresh, page state, patch parsing and rendering. The OpenCode password and endpoint are backend-only.
- **Remote access**: the endpoint follows the existing remote gate per ADR 0002; loopback passes, remote sessions require Remote access and a valid Remote Session cookie; no new local-only rule is added.
