**Status:** done

## Problem Statement

An Agent Chat whose OpenCode session still exists can lose its working directory, for example after
the integration worktree it ran in is removed. OpenCode still serves the session and its history,
and the Agent Chat shows an Idle session, but sending a message fails with `OpenCode session <id>
not found`. Ticketbox turns every OpenCode 404 into `AGENT_SESSION_NOT_FOUND`, so the user is told
the session is gone when OpenCode actually reports the session's location is missing.

## Solution

Ticketbox tells OpenCode's missing-session and missing-location 404 responses apart. When OpenCode
reports `LocationNotFoundError`, Agent Chat operations return a distinct
`AGENT_SESSION_LOCATION_NOT_FOUND` failure with the missing directory in the message, and the
frontend shows that as a session working-directory error instead of `OpenCode session ... not
found`. A genuinely missing session keeps `AGENT_SESSION_NOT_FOUND`. Existing Agent Chat reads
that OpenCode still serves, such as message history and diff, keep working. Question-form listing
keeps treating a missing location as no pending forms.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user whose session's working directory was removed, I want the error to name
   the missing location instead of claiming the session no longer exists, so that I know the chat
   history is still there and only its directory is gone.
2. As an Agent Chat user, I want a send failure caused by a missing location to show one clear
   error in the chat dialog, so that I am not misled by an internal "session not found" message.
3. As an Agent Chat user whose session really was removed upstream, I want the session-unavailable
   error to stay `AGENT_SESSION_NOT_FOUND`, so that the existing error meaning is preserved.
4. As an Agent Chat user, I want the same location-not-found mapping for every Agent Chat operation
   that talks to OpenCode, so that sending, compacting, running commands, canceling, loading
   commands, reading messages, reading images, and reading diff agree on the failure.
5. As an Agent Chat user, I want message history and diff reads that OpenCode still answers to keep
   working, so that a missing directory does not hide readable history.
6. As an Agent Chat user, I want question-form listing to keep returning no pending forms when the
   session location is missing, so that existing form degradation is unchanged.
7. As an Agent Chat user, I want the composer and error row to stay otherwise unchanged, so that
   this fix changes only the wording and code of the failure, not dialog behavior.
8. As a ticketbox maintainer, I want the OpenCode 404 error tag and location directory read from the
   upstream response once at the client boundary, so that every operation maps the same way.
9. As a ticketbox maintainer, I want `AGENT_SESSION_LOCATION_NOT_FOUND` documented in the Agent
   Chat failure codes and covered by backend and frontend tests, so that later changes cannot merge
   the two 404 meanings again.

## Implementation Decisions

- **OpenCode 404 classification.** On an OpenCode 404 response, ticketbox decodes the JSON body's
  `_tag`. `LocationNotFoundError` maps to `AGENT_SESSION_LOCATION_NOT_FOUND`; `SessionNotFoundError`
  and absent or unknown tags keep the existing session-not-found mapping. The location directory is
  read from `location.directory` when present. The upstream message is not passed through as-is.
- **New failure code.** `AGENT_SESSION_LOCATION_NOT_FOUND` is a new Agent Chat failure code. Its
  message names the missing directory when known, for example
  `OpenCode session location /path/to/dir not found`; without a directory it says the OpenCode
  session location is not found.
- **Where it applies.** Every Agent Chat OpenCode call that maps 404 to a session failure uses the
  classifier: message send, compact, command send, command list, message snapshot pages, inbox
  delete, Agent Chat Image reads through message/inbox pages, and diff. OpenCode's form-list 404
  already treats a missing location as no pending forms and stays unchanged.
- **Existing mappings kept.** Authentication, connection, and service-file failures stay
  `AGENT_SERVICE_UNAVAILABLE`; command-not-found 404 stays `AGENT_COMMAND_NOT_FOUND`; form reply and
  dismiss 404 codes stay as shipped; other non-200 responses keep their existing codes.
- **Frontend error view.** The Agent Chat error view maps `AGENT_SESSION_LOCATION_NOT_FOUND` to a
  visible error with retry in the dialog error row, using the upstream-safe location message when it
  is non-empty (or a fallback that the session's working directory is no longer available). The
  send-error path uses the same mapping for known Agent Chat error codes instead of printing the raw
  backend message. Unknown errors keep their existing raw-message behavior.
- **No data or behavior changes elsewhere.** No database, schema, endpoint path, payload field,
  status pill, running state, or Agent Chat row lifecycle changes. Reads OpenCode still answers
  succeed as before.

## Testing Decisions

- A good test checks the public failure code and user-facing message at the boundary, not internal
  helper structure. Backend tests use the existing fake OpenCode service seam; frontend tests use
  the existing pure logic and embedded-script DOM harness seams.
- **Backend seam.** Spawn domain tests with a fake OpenCode server returning 404
  `LocationNotFoundError` verify the new code and directory-bearing message for prompt, compact,
  command send, command list, message page, inbox delete, and diff; returning 404
  `SessionNotFoundError` and unknown 404 bodies still yields `AGENT_SESSION_NOT_FOUND` (or existing
  command-not-found behavior). Existing form-list missing-location test stays green.
- **Frontend seam.** Frontend logic tests verify `agentChatErrorView` maps
  `AGENT_SESSION_LOCATION_NOT_FOUND` to the location message and send-error mapping uses the mapped
  message for known codes; DOM harness tests verify a send failure with that code shows the mapped
  error in the dialog error row.

## Required Skills

- `miso` — backend error-code and handler conventions.

## Acceptance Criteria

- [x] OpenCode 404 `LocationNotFoundError` maps to `AGENT_SESSION_LOCATION_NOT_FOUND` with the missing directory named when present across Agent Chat OpenCode calls.
- [x] OpenCode 404 `SessionNotFoundError` and unknown 404 bodies keep the existing session-not-found mapping.
- [x] Frontend Agent Chat error view and send-error handling display the location failure clearly.
- [x] Question-form missing-location handling and all existing Agent Chat behavior stay unchanged.
- [x] Backend and frontend tests cover both 404 meanings and pass.

## Out of Scope

- Restoring, moving, or recreating a deleted OpenCode session location automatically.
- Changing Agent Chat status, running state, tmux, or row lifecycle.
- Changing OpenCode's own behavior or error format.
