**Status:** done

## Problem Statement

Branch Diff lists repositories associated with an Agent Chat: the Agent Chat's Home repository and
repositories reported by its agent. Ticket-linked Agent Chats have an empty Agent Chat Home snapshot
even though their attached tickets name a Home, and chats whose Home does not resolve to a Git
repository have no automatic repository at all. In both cases the repository dropdown is empty or
missing the repository the user is actually working in until something reports it.

## Solution

Resolve an automatic **Current Repository** for Branch Diff without any report: try the Agent Chat's
Home repository (its Home snapshot, then attached tickets' Homes), and when no Home resolves to a Git
repository, fall back to the OpenCode session's current location directory. Canonicalize it like a
reported directory, show it first in the repository dropdown, and accept it for branch comparison.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want Branch Diff to include my chat's current repository automatically
   without any agent report, so that I can compare branches immediately.
2. As a user of a ticket-linked Agent Chat whose Home snapshot is empty, I want the attached ticket's
   Home repository included automatically, so that the repository list matches the Home shown for
   the chat.
3. As a Home-backed Agent Chat user, I want the active Home Option's current absolute path resolved
   to its canonical Git repository and listed first, so that Home repository changes are reflected
   without a report.
4. As a user with no resolvable Home repository, I want the OpenCode session's current location
   directory used as the fallback Current Repository when it is inside a Git worktree, so that the
   repository I am currently in still appears.
5. As a user whose Home or session location points at a linked worktree or subdirectory, I want it
   canonicalized to the repository root and deduplicated, so that the dropdown has one entry per
   repository.
6. As a user, I want the Current Repository accepted by the branch diff request without reporting
   it, so that selecting Base and Target branches works for the automatic entry.
7. As a user, I want Branch Diff to keep working when OpenCode is unavailable, when the session
   location is missing or not Git, or when a Home Option is inactive or invalid: the fallback is
   omitted and reported repositories still list.
8. As a user, I want Normal diff and all existing Branch Diff behavior, contracts, and errors to stay
   unchanged.

## Implementation Decisions

- **Current Repository resolution.** Extend Branch Diff repository association with a Current
  Repository resolved in this order:
  1. Home candidates in order: the Agent Chat Home snapshot when non-empty, then each attached
     ticket's Home in the order the Agent Chat exposes its attached tickets. Trim and skip
     blank/duplicate candidates. For each candidate, resolve the active Home Option by name and its
     current absolute path; the first candidate that resolves to a Git repository (canonicalized)
     wins and is the Current Repository.
  2. When no Home candidate resolves to a Git repository, read the OpenCode endpoint and fetch the
     session summary's `location.directory`; when it lies inside a Git worktree, canonicalize it and
     use it as the Current Repository.
- **Canonicalization and dedupe.** Reuse the existing reported-repository canonicalization: linked
  worktrees and subdirectories resolve to the repository's main worktree root, deduplicated by
  repository. The Current Repository is listed first; reported repositories remain ordered by first
  report time then directory and deduplicated against the Current Repository.
- **OpenCode fallback behavior.** The OpenCode session lookup runs only when no Home candidate
  resolves to a Git repository. When OpenCode is unavailable, rejects the request, returns no
  session, or yields a blank, relative, missing, non-directory, or non-Git location, omit the
  fallback with a warning and continue listing reported repositories without failing the request.
  Unexpected Git execution failures during canonicalization map to `AGENT_CHAT_FAILED` like other
  Git failures.
- **Branch diff association.** The branch diff endpoint uses the same associated-directory
  resolution, so the Current Repository directory is accepted without reporting. When fallback
  resolution is omitted, reported repositories still validate as before; an unassociated directory
  still returns `VALIDATION_FAILED`.
- **Contracts and scope.** Endpoint paths, request/response shapes, non-null arrays, ordering rules
  (apart from the automatic first entry), existing error codes, Remote access gate, read-only Git
  execution, and Normal diff behavior are unchanged. No database schema change is needed. The
  existing Diff page already renders whatever repositories the listing returns, so no frontend
  change is expected. Update generated API descriptions when handler descriptions change.
- **Mechanism reuse.** Extend Branch Diff's existing Home repository resolution instead of
  duplicating it, following the existing Home fallback pattern used for Agent Chat location recovery
  (Home snapshot then attached ticket Homes) and existing OpenCode session fetch helpers.

## Contracts

### Data

N/A — no table, column, or stored shape changes.

### Interfaces

`GET /ticket/agent-chats/diff/repositories?sessionId=...`

- Response `{repositories}` shape unchanged: non-null array of
  `{directory, name, branches}` with canonical directories and sorted local branches.
- `repositories[0]` is the Current Repository (from Home or OpenCode session location fallback) when
  present; reported repositories follow in existing order.
- Errors unchanged: `VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_CHAT_FAILED`. OpenCode
  fallback failures degrade to omission and do not add new error codes.

`GET /ticket/agent-chats/diff/branch?sessionId=...&directory=...&base=...&target=...`

- Accepts a `directory` equal to the Current Repository's canonical directory in addition to
  stored reported repositories.
- Request/response shape, Local branch validation, merge-base diff behavior, and error codes
  unchanged.

Existing `GET /ticket/agent-chats/diff` contract and behavior unchanged.

### Config

N/A — no new configuration keys.

## Invariants

- Normal diff behavior, response shape, fetching, and rendering remain unchanged.
- The Current Repository is automatically resolved with no report: Home snapshot, then attached
  ticket Homes, then OpenCode session location as fallback.
- OpenCode is called only for the fallback when no Home candidate resolves to a Git repository, and
  only to read the session location; Git comparisons remain read-only and never mutate Git state.
- Reported repositories remain additive, idempotent, deduplicated by repository, and all-or-nothing.
- Repository ordering is deterministic: Current Repository first, then reported repositories by
  first report time then canonical directory; local branches sorted ascending.
- Existing error codes and Remote access gating stay unchanged.

## States and failure

Home candidates that are missing, inactive, invalid, or not Git are skipped. If no Home candidate
resolves, OpenCode is queried for the session location; unavailable service, failed request, missing
session, or invalid/non-Git location omits the fallback with a warning without failing repository
listing. Git execution failures still map to `AGENT_CHAT_FAILED`; blank session id maps to
`VALIDATION_FAILED`; unknown Agent Chat maps to `AGENT_CHAT_NOT_FOUND`. A previously stored reported
directory that no longer resolves to Git is still omitted.

## Boundaries

- Ticketbox owns Current Repository resolution, path canonicalization, dedupe, ordering, and branch
  diff authorization.
- OpenCode is read via the existing session summary endpoint for the location fallback only; Normal
  diff remains OpenCode's diff endpoint. No OpenCode call happens when a Home repository resolves.
- Ticketbox runs read-only Git commands for canonicalization and branch comparison; no cross-system
  writes.

## Testing Decisions

Good tests assert external behavior through existing seams with temporary SQLite, real temporary Git
repositories and linked worktrees, Home Options, and the existing fake OpenCode HTTP seam.

Confirmed seams (existing seams, no new test seam):

- Domain branch diff service tests (`internal/spawn`): Home snapshot resolution stays first; ticket
  attached chat with empty Home snapshot gets attached ticket Home repo; Home candidates skip
  inactive/invalid/non-Git entries and fall back to next candidate or OpenCode session location;
  OpenCode session location resolves to canonical repo when no Home resolves; OpenCode unavailable,
  error, missing session, blank/non-Git location omits fallback and still lists reported repos;
  dedupe/order and branch diff acceptance of the Current Repository directory.
- Web handler tests (`internal/web`): listing and branch diff endpoints return the Current
  Repository first and accept it, remote access gate unchanged, Normal diff unchanged, generated API
  docs in sync.

## Required Skills

- `miso` — covered by `AGENTS.md`.

## Acceptance Criteria

- [x] Branch repository listing includes a Current Repository resolved from the Agent Chat Home
      snapshot or attached ticket Home without any report, canonicalized and listed first.
- [x] When no Home resolves to a Git repository, repository listing falls back to the OpenCode
      session location directory when it is Git, canonicalized and listed first.
- [x] OpenCode unavailable/error/missing session or non-Git session location omits the fallback
      without failing listing; reported repositories still list.
- [x] Branch diff endpoint accepts the Current Repository directory without reporting and keeps
      existing validation, ordering, dedupe, and error behavior.
- [x] Normal diff unchanged; full test/check suite passes; generated API docs match handler
      descriptions.

## Out of Scope

- A manual arbitrary directory picker in the Diff page.
- Persisting or tracking session location changes across chats beyond the live fallback read.
- Resolving subagent sessions to parent Agent Chats or reporting changes.
- Changes to the report API, ticketbox skill, Spawn/New Chat prompts, or database schema.
- Remote branches, tags, working-tree changes, or Git mutations.

## Further Notes

The Diff page repository dropdown and branch controls already use the listing response, so the
change is backend-only. Existing chats need no migration; the fallback repository appears on the
next repository listing request.
