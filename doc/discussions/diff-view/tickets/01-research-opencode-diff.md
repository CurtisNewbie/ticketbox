# Research opencode built-in diff support

Type: research
Blocked by:
Status: closed
Owner: explorer

## Question

How does opencode support built-in diff, and how can ticketbox consume it for Agent Chat sessions?

Determine from opencode docs/source/SDK:

- What built-in diff surfaces exist (TUI/desktop, server HTTP API, SDK methods, session data model),
  including endpoints such as session diff, file changes, or patch data.
- The response shape: file list, paths, status/additions/deletions, unified diff/patch text, binary
  files, truncation or size limits.
- How an opencode session maps to a directory/repo/branch/worktree, and whether session diff is
  scoped to the session's directory and message edits.
- How a ticketbox backend can list Agent Chat sessions' diffs and call the API (server URL, auth,
  protocol, version compatibility).
- Any existing opencode UI rendering of diffs that suggests the canonical presentation.

Deliverable: a finding saved under `research/opencode-diff.md` with evidence links and captured
relevant surfaces, and a clear statement of what opencode offers and what constraints it imposes.

## Resolution

OpenCode V2 has built-in diff support. Ticketbox can consume
`GET /api/session/{sessionID}/diff` over the same local HTTP service and Basic auth it already uses
for Agent Chat. The endpoint returns per-file unified patches as `FileDiff.Info[]` under `data`,
with `file`, `patch`, `additions`, `deletions`, and `status`. Diffs are turn based: the default is
the turn of the newest user message, and `from` and `to` user message IDs can span turns. A range
cannot cross a location change. Snapshots are scoped to the session's active directory inside its
Git worktree, require Git and enabled snapshots, exclude ignored files and untracked files over
2 MiB, cap total patch output at 10 MB, and return an empty patch for binary files. The full
finding, response shapes, limits, version constraints, and canonical opencode UI presentation are
in [research/opencode-diff.md](../research/opencode-diff.md).
