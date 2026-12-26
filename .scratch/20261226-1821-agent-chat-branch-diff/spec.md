**Status:** done

## Problem Statement

An Agent Chat's agent often creates Git worktrees or changes other Git repositories outside the
session's active directory. The Diff page currently shows only OpenCode's built-in session diff,
which snapshots files inside the session's active directory and worktree. Changes in sibling
worktrees or other repositories therefore do not appear even though the session made them.

Users need a second diff mode that can compare committed changes between two branches of every
Git repository associated with the Agent Chat, including repositories the agent reports while
working.

## Solution

Add a Branch Diff mode to the Diff page alongside the existing normal diff mode. Branch Diff lets
the user select a repository associated with the Agent Chat (the Home repository plus repositories
reported by the agent), then explicitly select a Base branch and a Target branch for that
repository. The diff shows committed changes between the two selected local branches using a
merge-base comparison.

Add an additive reporting API so an agent can report worktree or repository directories for its
Agent Chat. The ticketbox skill teaches the agent when and how to report them, and Spawn and New
Chat prepend a builtin Ticketbox prompt telling the agent to follow the skill and report other
repositories.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want a Normal diff / Branch diff mode switch on the Diff page, so that I
   can keep the existing OpenCode session diff and also inspect branch differences.
2. As an Agent Chat user, I want Normal diff to behave exactly as before, so that adding Branch diff
   does not change my existing workflow.
3. As an Agent Chat user, I want Branch diff to show a repository dropdown containing the Home
   repository and repositories reported for this Agent Chat, so that I can choose which repository
   to inspect.
4. As an Agent Chat user, I want multiple reported worktrees of the same Git repository to appear as
   one repository entry, so that the dropdown is not duplicated.
5. As an Agent Chat user, I want Base and Target branch dropdowns for the selected repository, so
   that I can explicitly choose which two local branches to compare.
6. As an Agent Chat user, I want both branch dropdowns to start empty with a hint, so that a diff is
   only shown after I explicitly select both branches.
7. As an Agent Chat user, I want my Base and Target selections remembered per repository while the
   Diff page stays open, so that switching repositories and back does not lose my choices.
8. As an Agent Chat user, I want Branch diff to compare Target against the merge-base of Base and
   Target (`base...target`) using committed branch contents only, so that branch-only changes are
   shown without unrelated Base changes or uncommitted working-tree edits.
9. As an Agent Chat user, I want branch dropdowns to list local branches only, so that remote-tracking
   refs do not clutter the selection.
10. As an Agent Chat user, I want Branch diff results rendered with the existing changed-file tree,
    diff table workbench, file path/status/counts, and empty-patch note, so that both diff modes look
    and behave consistently.
11. As a mobile Agent Chat user, I want Branch diff to use the existing changed-file tree → focused
    file diff flow, so that branch comparisons remain usable on narrow screens.
12. As an Agent Chat user, I want Branch diff to show loading, empty-diff, no-repository, incomplete
    branch pair, and error states with retry/Refresh, so that I know what the page is doing.
13. As an Agent Chat user, I want stale responses from earlier repository/branch selections ignored,
    so that rapidly changing selections never show another selection's diff.
14. As an Agent Chat user, I want Refresh in Branch diff to reload repositories, branches, and the
    selected branch diff when available, so that new repository reports and branches appear without
    reopening the page.
15. As an Agent Chat user, I want the Diff page Back button to keep returning to the Agent Chat and
    reopening it, in both modes, so that navigation stays consistent.
16. As an agent working in an Agent Chat, I want an API to report worktree and other repository
    directories for my root Agent Chat session, so that Ticketbox can associate those repositories
    with the chat.
17. As an agent, I want reporting directories to resolve linked worktrees to their Git repository and
    deduplicate repeated reports, so that repeated reporting is safe and idempotent.
18. As an agent, I want invalid directory reports to fail without storing partial repository entries,
    so that the repository list stays trustworthy.
19. As a Ticketbox skill user, I want the ticketbox skill to explain when to report worktrees or
    other repositories and show the API call, so that I report them without guessing.
20. As a Spawn user, I want the Spawn prompt to start with the builtin Ticketbox prompt, so that
    spawned agents follow the ticketbox skill and report repositories they touch.
21. As a New Chat user, I want the first New Chat message to start with the builtin Ticketbox prompt
    before my text, including when my first message starts with a slash command, so that every new
    Home Agent Chat starts with the same instructions.
22. As a Ticketbox user, I want agent-reported repositories stored per Agent Chat and removed when
    the Agent Chat is removed, so that repository associations do not leak across chats.
23. As a remote Ticketbox user, I want the new report and Branch diff endpoints to follow the same
    Remote access gate as existing Ticketbox endpoints, so that remote access rules stay consistent.
24. As an agent, I want subagents not to report repositories, and only the root Agent Chat session
    to own reported repositories, so that subagent worktree sessions do not create child-session
    repository records.
25. As an Agent Chat user, I want reported repository and branch entries that disappear or become
    invalid to be omitted or reset on refresh rather than breaking the whole list, so that Branch
    diff degrades gracefully.

## Implementation Decisions

- **Two diff modes.** The Diff page toolbar gains a Normal / Branch mode switch. Normal diff keeps
  the existing whole-session OpenCode diff endpoint, response shape, loading/error/empty states, and
  behavior unchanged. Branch diff is a separate client state flow on the same Diff page.
- **Branch diff controls.** In Branch diff mode, show a repository dropdown, a Base branch dropdown,
  and a Target branch dropdown. The repository dropdown contains the Agent Chat's Home repository
  (when it resolves to a Git repository) followed by reported repositories, deduplicated by
  repository and sorted by first report time then directory. Branch options are local branches only,
  sorted lexicographically. Base and Target both start empty; a hint is shown until both are
  selected. Selections are remembered per repository for the open Diff page session and reset when
  the Diff page is reopened for a chat.
- **Branch comparison.** Branch diff compares the selected Target branch against the merge-base of
  Base and Target using a merge-base (three-dot) diff. It includes committed branch contents only:
  no working-tree changes, no untracked files, no remote-tracking refs, and no tags. It uses
  `--no-renames` and the same 12 context lines as normal diff. If Base equals Target, the result is
  an empty file list. Binary entries have an empty patch and zero additions/deletions.
- **Shared rendering.** Branch diff responses use the same file shape as normal diff and reuse the
  existing changed-file tree, desktop workbench, mobile tree/file flow, file status/counts, and
  no-patch note. Branch diff does not change the normal diff DOM harness contracts except where the
  toolbar gains the mode switch.
- **Repository identity and storage.** Validate reported directories in the backend: each trimmed
  directory must be an absolute existing directory inside a Git worktree. Resolve a linked worktree
  or subdirectory to its repository's canonical repository root (the repository's main worktree
  root) and deduplicate by absolute Git common directory. Store one row per Agent Chat session and
  canonical repository directory. Reporting is additive; repeated reports are idempotent. All
  directories in one report request are validated before any row is written; a failure writes
  nothing. Home repository resolution uses the Agent Chat's Home Option current absolute path when
  it resolves to Git; if the Home Option is missing, inactive, invalid, or not Git, omit the Home
  repository without failing the repository list. Repositories reported for an Agent Chat are
  deleted when that Agent Chat is removed.
- **Reported repository API.** Add `POST /ticket/agent-chats/repositories` accepting
  `{sessionId, directories}`. It requires a known root Agent Chat session and a non-empty array of
  absolute directory paths. Unknown sessions return `AGENT_CHAT_NOT_FOUND`; blank input, relative,
  missing, non-directory, non-Git paths, empty directory lists, and invalid parameters return
  `VALIDATION_FAILED`; git execution failures return `AGENT_CHAT_FAILED`. The response returns
  `{sessionId, repositories}` with each canonical repository's `directory` and `name`. Subagent
  session ids are not resolved to a parent; only the root Agent Chat session id is accepted.
- **Branch diff APIs.** Add `GET /ticket/agent-chats/diff/repositories?sessionId=...` returning
  `{repositories}`, where each entry has `directory`, `name`, and local `branches`. Add
  `GET /ticket/agent-chats/diff/branch?sessionId=...&directory=...&base=...&target=...` returning
  `{files}` with the normal file fields `file`, `patch`, `additions`, `deletions`, `status`, and
  `statusLabel`. The branch endpoint validates that `directory` is one of the session's associated
  repositories and that both branch names resolve to local branches before running git. Invalid
  parameters, unassociated directories, and missing/invalid local branches return
  `VALIDATION_FAILED`; unknown Agent Chat returns `AGENT_CHAT_NOT_FOUND`; git failures return
  `AGENT_CHAT_FAILED`. Both endpoints follow the existing remote access gate. Neither requires the
  OpenCode service.
- **Branch diff UI states.** Entering Branch diff loads repositories and their branches. While
  loading, show loading state; with no repositories, show a neutral hint; with incomplete branch
  selection, show a hint and do not fetch diff; with both branches, fetch and render the diff. Show
  neutral empty diff, distinct error with Retry, and ignore stale responses by request sequence.
  Refresh reloads repositories and branches and refetches the selected branch diff when both
  branches remain selected; selections that disappeared are cleared. No background polling or SSE
  refresh is added. Back continues to return to the Agent Chat and reopen it.
- **Builtin prompt.** Add this exact prompt text to both Spawn and New Chat:
  `This session is initiated by Ticketbox. Follow the ticketbox skill to manage the session conversation. When you create or use a worktree, or modify another repository, report its directory to Ticketbox with the ticketbox skill so Branch diff can include it.`
  Spawn prepends it to its existing ticket prompt lines. New Chat prepends it followed by a blank
  line to the first user message text, always, including when the first message starts with `/` or
  when the first message is image-only (the prompt text still precedes the user text/empty text).
  Follow-up messages, attached unknown sessions, and resumed chats do not receive the builtin
  prompt again.
- **Ticketbox skill.** Extend the ticketbox skill with a repository-reporting section: the root
  Agent Chat agent reports worktree and other repository directories via
  `POST /ticket/agent-chats/repositories` using `$OPENCODE_SESSION_ID` and a `directories` array
  when it creates or uses a worktree or modifies another repository; duplicate reports are safe;
  subagents must not report. Include a curl example.
- **Orchestration and locking.** The report API resolves and validates all directories before
  writing; it then takes the existing per-session Agent Chat lock, verifies the Agent Chat exists,
  inserts missing repository rows idempotently, and releases the lock. Branch repository listing and
  branch diff perform read-only lookups plus read-only git commands; they take no lock and write no
  rows. There are no caches to invalidate.

## Contracts

### Data

Table `agent_chat_repo`:

| Column | Type | Null | Default | Notes |
|---|---|---|---|---|
| `session_id` | text | no | — | Root Agent Chat session id; part of unique key |
| `directory` | text | no | — | Canonical repository root path; part of unique key |
| `created_at` | datetime | no | — | First report time |

Uniqueness rule: one row per (`session_id`, `directory`), enforced by database unique constraint
and idempotent insert; one Agent Chat has many repository rows; one repository directory belongs to
many Agent Chats. Reported repositories are additive per session and are deleted with the Agent
Chat row.

### Interfaces

`POST /ticket/agent-chats/repositories`

| Field | Type | Required | Notes |
|---|---|---|---|
| `sessionId` | string | yes | Root Agent Chat session id; trimmed |
| `directories` | string[] | yes | Non-empty absolute directory paths inside Git worktrees; trimmed; each validated before writes |

Response fields: `sessionId` string; `repositories` array of `{directory: string, name: string}`
non-null; repository order is deterministic (canonical directory ascending in the report response).
Errors: `VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_CHAT_FAILED`.

`GET /ticket/agent-chats/diff/repositories?sessionId=...`

Response fields: `repositories` non-null array of `{directory: string, name: string, branches:
string[]}`. Home repository first when present; remaining repositories ordered by first report time
then directory; `branches` is local branches sorted ascending. Errors: `VALIDATION_FAILED`,
`AGENT_CHAT_NOT_FOUND`, `AGENT_CHAT_FAILED`.

`GET /ticket/agent-chats/diff/branch?sessionId=...&directory=...&base=...&target=...`

Response fields: `files` non-null array of `{file: string, patch: string, additions: int,
deletions: int, status: string, statusLabel: string}` with existing status labels
Added/Deleted/Modified and worktree-root-relative paths. All parameters are required. Errors:
`VALIDATION_FAILED`, `AGENT_CHAT_NOT_FOUND`, `AGENT_CHAT_FAILED`.

Existing `GET /ticket/agent-chats/diff` contract and response are unchanged.

### Config

N/A — no new configuration keys or defaults.

## Invariants

- Normal diff behavior, response shape, fetching, and rendering remain unchanged.
- Branch diff never modifies Git state: no checkout, reset, fetch, commit, branch creation, or index
  change; all git commands are read-only.
- Branch diff compares committed branch contents only; working tree and untracked files never
  appear.
- Branch diff accepts only repositories associated with the Agent Chat (Home repository or reported
  repository) and only local branch names that resolve to existing `refs/heads` entries.
- Reporting is additive, all-or-nothing per request, idempotent on duplicates, and never accepts
  subagent sessions as the owning Agent Chat.
- Reported repositories are deduplicated by Git repository, not by worktree path.
- No background polling or SSE auto-refresh is added to the Diff page.

## States and failure

Report states: no repository rows, or one or more reported rows per Agent Chat. Reporting either
writes all valid canonical repositories or writes nothing on validation failure. Unknown Agent Chat
does not create rows. Missing/invalid Home Option or non-Git Home directory causes the Home
repository to be omitted from repository listing, not an error. A previously reported repository
whose directory no longer resolves to Git is omitted from repository listing; selecting it cannot
fetch a diff.

Branch diff page states: idle/no branch pair selected, loading repositories, repositories loaded,
no repositories, loading diff, diff loaded with files, diff loaded empty, and error. Selecting a
repository loads that repository's branch list; selecting Repo/Base/Target clears or replaces only
the affected selection and ignores stale diff responses. Refresh re-reads repositories and branches,
keeps selections that still exist, clears selections that vanished, and refetches the diff only when
both branches remain selected. Errors show a message and Retry/Refresh without losing the Diff page.

## Boundaries

- Ticketbox owns repository reporting storage, path validation, repository deduplication, branch
  listing, branch diff execution/parsing, and all UI state. OpenCode is not called by the report or
  Branch diff endpoints; OpenCode remains the only source for Normal diff.
- Ticketbox reads local Git repositories and worktree metadata and runs read-only Git diff/ref
  commands. Git failures map to `AGENT_CHAT_FAILED`; invalid user/path/branch input maps to
  `VALIDATION_FAILED`. No cross-system writes exist and reporting has no remote idempotency key
  beyond the database unique key.
- Repository listing uses Ticketbox's Agent Chat Home Option path plus stored reported repository
  rows; Home Option lookup errors degrade to omitting the Home repository.
- All new HTTP endpoints sit behind the existing HTTPS and Remote access gate (ADR 0002).

## Testing Decisions

Good tests assert external behavior through existing seams and temp repositories, not private
helpers. Use temp Git repositories and linked worktrees for backend domain tests; use the existing
fake OpenCode/router SQLite web seam for handler tests; use the existing fake launcher and fake
OpenCode prompt seam for Spawn/New Chat prompt tests; use the existing Node logic and embedded DOM
harness for Diff page behavior. Seams to confirm:

- Domain report validation resolves linked worktrees to one repository, rejects invalid/relative/
  missing/non-Git paths atomically, is idempotent, and rejects unknown/subagent session ids.
- Branch repository listing includes Home + reported repositories in order, local branches sorted,
  and omits invalid/disappeared repositories gracefully.
- Branch diff returns merge-base committed-only results with `--no-renames`, 12 context lines,
  binary empty patches/counts, status labels, and rejects unassociated repositories or invalid
  branches with `VALIDATION_FAILED`.
- Web handler tests cover report, repository listing, branch diff, existing normal diff unchanged,
  error codes, non-null arrays, and the remote access gate.
- Spawn/New Chat prompt tests assert the exact builtin prompt prefix for Spawn single/batch, New Chat
  normal text/image/slash-command first messages, and no prefix on follow-up sends/attach.
- Frontend Node/DOM tests cover Normal/Branch switch, empty branch defaults, no fetch until both
  branches selected, per-repo selection memory, branch diff requests/URLs, stale response ignoring,
  Refresh behavior, loading/empty/error states, Back behavior, and narrow-screen flow.

## Required Skills

- `miso` — backend web/domain/SQLite and generated API conventions.

## Acceptance Criteria

- [x] Diff page shows a Normal / Branch mode switch; Normal diff remains unchanged.
- [x] New report API stores validated, deduplicated canonical Git repositories for a root Agent
      Chat, is additive/idempotent, rejects invalid reports without partial writes, and deletes rows
      with the Agent Chat.
- [x] Repository listing returns Home + reported repositories with local branches sorted, deduped by
      repo, and omits invalid/disappeared entries.
- [x] Branch diff compares explicitly selected Base/Target local branches using `base...target`
      committed-only merge-base diff with `--no-renames` and 12 context lines, returning the existing
      file shape.
- [x] Branch mode UI has repo/Base/Target dropdowns, both branches initially empty, per-repo
      selection memory, shared tree/workbench rendering, mobile flow, loading/empty/error/refresh
      states, stale response protection, and Back returning to the Agent Chat.
- [x] Ticketbox skill documents the report API and reporting rules.
- [x] Spawn and New Chat prepend the exact builtin Ticketbox prompt to their first prompt, including
      New Chat slash-command first messages.
- [x] All new endpoints follow the existing Remote access gate and full tests/check suite pass.

## Out of Scope

- Heuristic derivation of touched repositories from session messages or subagent sessions.
- Subagent repository reporting or mapping child session ids to parent Agent Chats.
- Remote branches, tags, merge-base overrides, tip-to-tip comparison, working-tree/untracked changes,
  renames, or Git mutations.
- Default branch preselection, global branch pairing across repositories, or automatic background
  refresh.
- Changes to the existing Normal diff contract or OpenCode integration.

## Further Notes

Branch Diff is a view-only comparison for repositories explicitly associated with an Agent Chat. The
agent reports worktrees and other repositories; users then select which two local branches to
compare.
