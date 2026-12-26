**Status:** done

## Problem Statement

An Agent Chat whose OpenCode session was moved into a directory that later disappears — for example
an integration worktree removed after its feature merges — keeps its history and status, but any
OpenCode call that needs the session location fails with `LocationNotFoundError`. Ticketbox reports
`AGENT_SESSION_LOCATION_NOT_FOUND`, and the user cannot send messages even though the session's Home
Option directory still exists and is the workspace the chat was created for.

## Solution

When an Agent Chat OpenCode call fails with `LocationNotFoundError`, ticketbox resolves the directory
the session should be in from the Agent Chat's Home — the Agent Chat's Home Option, else an attached
ticket's Home Option — verifies that directory exists, moves the OpenCode session there with
`POST /api/session/<id>/move` using steer delivery, and retries the original call once. A successful
recovery is silent: the original operation returns its normal result. If the Home cannot be resolved
to an existing active Home Option path, the move fails, or the retry fails, the existing
`AGENT_SESSION_LOCATION_NOT_FOUND` behavior stands.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user whose session points at a deleted directory, I want ticketbox to move the
   session back to its Home Option directory automatically so that sending a message works without
   manual OpenCode commands.
2. As an Agent Chat user, I want a recovered send to look like a normal send, so that I do not see a
   location error for a failure ticketbox already repaired.
3. As an Agent Chat user whose session is attached to a ticket, I want recovery to use the attached
   ticket's Home when the Agent Chat has no Home of its own, so that ticket-spawned chats recover too.
4. As an Agent Chat user whose session location is genuinely gone and cannot be repaired, I want the
   existing `AGENT_SESSION_LOCATION_NOT_FOUND` error to stay, so that the failure remains truthful.
5. As a ticketbox maintainer, I want recovery to trigger once per failing call, so that a bad Home or
   failing move cannot loop or mask the upstream error.
6. As a ticketbox maintainer, I want recovery limited to directories that exist and are active Home
   Option paths, so that ticketbox never moves a session to a missing or arbitrary directory.
7. As a ticketbox maintainer, I want reads that OpenCode still answers to stay untouched, so that
   recovery adds no behavior or payload changes outside the failing operation.

## Implementation Decisions

- **Trigger.** Every Agent Chat OpenCode call that maps a `LocationNotFoundError` response to
  `AGENT_SESSION_LOCATION_NOT_FOUND` attempts recovery once: message send (prompt, compact, command
  send), command list, message pages, inbox fetch and delete, diff. Only a failing call attempts
  recovery; there is no proactive check on chat open or message load. A call that succeeds is
  unchanged.
- **Target directory.** Resolve candidate Home names from the Agent Chat row's `home` first, then
  attached tickets' `home` values (ticket links, deterministic order). For each candidate, look up
  the active Home Option by name and use its `absolutePath` when that path is an existing directory.
  If no candidate resolves to an existing directory, do not move and return the existing
  `AGENT_SESSION_LOCATION_NOT_FOUND` error. No fallback to deleted-worktree or previous-location
  history.
- **Move request.** Call OpenCode `POST /api/session/<id>/move` with
  `{"directory": "<resolved path>", "delivery": "steer"}` and the existing basic auth and timeout
  conventions. A 204 response means the session moved. A move failure is logged and the original
  `AGENT_SESSION_LOCATION_NOT_FOUND` error is returned without retrying the original call.
- **Retry once.** After a successful move, retry the original OpenCode call exactly once and return
  the retry outcome. The retry does not attempt recovery again, even if it fails with
  `LocationNotFoundError`. A retry failure returns the retry's error.
- **Silent success.** A successful recovery and retry returns the original operation's normal
  result; no new field, error, chat message, or frontend notice is added. No frontend changes are
  required.
- **Unchanged behavior.** OpenCode 404 classification stays as shipped: 404
  `LocationNotFoundError` maps to `AGENT_SESSION_LOCATION_NOT_FOUND`; `SessionNotFoundError` and
  unknown 404 bodies stay `AGENT_SESSION_NOT_FOUND`; `CommandNotFoundError` stays
  `AGENT_COMMAND_NOT_FOUND`; form-list missing location stays empty pending forms. No database,
  schema, endpoint, payload, status pill, or Agent Chat row lifecycle changes.

## Testing Decisions

- A good test checks the public failure code/result and observable OpenCode calls at the boundary,
  not internal helper structure. Backend tests use the existing spawn domain fake OpenCode server
  seam and a temporary SQLite database with seeded Home Options and directories.
- **Backend seam.** Spawn domain tests with a fake OpenCode server record requests and verify:
  - A failing prompt/compact/command send, command list, message page, inbox delete, or diff that
    returns 404 `LocationNotFoundError` moves the session to the resolved Home Option directory with
    `delivery: "steer"` and retries once to success.
  - With an empty Agent Chat `home`, recovery uses an attached ticket's `home` Home Option.
  - Missing Home Option, inactive Home Option, missing/non-directory path, move failure, or retry
    failure leaves the existing `AGENT_SESSION_LOCATION_NOT_FOUND` behavior and never retries more
    than once.
  - Existing 404 mapping tests for `SessionNotFoundError`, unknown bodies, and command-not-found
    stay green without a move request.
- **Frontend seam.** None; no frontend behavior changes.

## Required Skills

- `miso` — backend domain and HTTP client conventions.

## Acceptance Criteria

- [x] A failing Agent Chat OpenCode call with `LocationNotFoundError` resolves the Home Option directory (Agent Chat home first, else attached ticket home), moves the session there with steer delivery, and retries the call once.
- [x] Successful recovery is silent and returns the original operation's normal result.
- [x] Missing or invalid target directory, move failure, or retry failure preserves `AGENT_SESSION_LOCATION_NOT_FOUND` and never loops.
- [x] Existing 404 mappings (`SessionNotFoundError`, unknown 404, command not found) and form-list missing-location behavior stay unchanged, with no move request.
- [x] Backend tests cover recovery and its failure cases; existing backend and frontend tests pass.

## Out of Scope

- Proactive recovery on chat open, message load, or background polling.
- Moving sessions to previous-location history or any directory that is not an active Home Option path.
- Frontend notices, new endpoints, payload fields, or error codes.
- Changing OpenCode's own behavior or error format.
