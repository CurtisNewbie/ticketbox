# OpenCode built-in diff finding

## Recommendation

OpenCode V2 already exposes its built-in session diff over HTTP as `GET /api/session/{sessionID}/diff` (`session.diff`). It returns structured per-file unified patches for a session turn, or a range of turns selected by user message IDs. Ticketbox should consume this endpoint from its backend, using the same `service.json` endpoint discovery and Basic auth it already uses for Agent Chat. The Diff page should be a viewer for the returned `FileDiff.Info[]` list, with an explicit empty state because OpenCode returns `[]` for no changes, no snapshots, a non-Git location, disabled snapshots, or a turn with no recorded snapshots.

This endpoint is turn based, not a full-history or repository diff. The default call returns only the turn containing the newest user message. Callers can pass `from` and `to` user message IDs to span turns, but a range that crosses a location change is rejected. A separate location-scoped endpoint, `GET /api/vcs/diff`, covers working copy, branch, and committed repository diffs; the TUI uses both behind one `/diff` viewer.

## Surfaces and endpoints

- TUI `/diff` viewer. `diffs.source` selects `branch`, `committed`, `working`, or `turn`. Inside a session, `turn` is labeled **Last turn** and refreshes when the session finishes a turn. Source files are `packages/tui/src/feature-plugins/system/diff-viewer.tsx` and `packages/tui/src/feature-plugins/system/diff-viewer-file-tree.tsx`. Docs: https://opencode.ai/docs/cli/config/#diffs and https://opencode.ai/docs/cli/keybinds/#diff-viewer
- TUI session diff call. The viewer calls `client.session.diff({ sessionID, context: 12 })` for `turn` mode; it calls `client.vcs.diff` for the other modes. Source: https://github.com/anomalyco/opencode/blob/dev/packages/tui/src/feature-plugins/system/diff-viewer.tsx#L147-L171
- Server HTTP API. Operation `session.diff` is defined at `packages/protocol/src/groups/session.ts:682-706` and handled in `packages/server/src/handlers/session.ts:612-628`. OpenAPI operation: `GET /api/session/{sessionID}/diff` with query parameters `from`, `to`, and `context`. Docs reference: https://opencode.ai/docs/build/api and https://opencode.ai/docs/openapi.json
- SDK and client. `@opencode/client` is generated from the same contract as the API reference. The TUI's plugin context exposes `client.session.diff` and `client.vcs.diff`. Docs: https://opencode.ai/docs/build/client/
- Session data model. `Session.Info` carries `id` (pattern `^ses`), optional `parentID`, `projectID`, `location.directory` as an absolute path, optional `subpath`, timestamps, and optional `revert`. Assistant messages can carry `snapshot.start`, `snapshot.end`, and `snapshot.files`. Source: `packages/schema/src/session.ts`, `packages/schema/src/location.ts`, `packages/schema/src/session-message.ts`
- Desktop and web UI. The server serves a password-protected web UI. The desktop code contains native diff and session turn diff modules, including `packages/desktop/crates/opencode-code-view/src/diff/` and `packages/desktop/apps/desktop/src/session/meta/turn_diffs.rs`. Shared count rendering is in `packages/ui/src/data-display/diff-changes/diff-changes.tsx`. Web access and auth: https://opencode.ai/docs/cli/web/#authentication

## Request and response shape

Request

```http
GET /api/session/{sessionID}/diff?from={userMessageID}&to={userMessageID}&context=12
```

Parameters

- `sessionID` is required and is a session ID such as `ses_...`.
- `from` is an optional user message ID (`msg_...`). It selects the turn to diff. When omitted, it defaults to the turn of the newest user message.
- `to` is an optional later user message ID. It extends the range through that user's turn. When omitted, the range is the turn of `from` alone.
- `context` is an optional non-negative integer sent as a string. It sets unchanged lines around each hunk. Omitting it produces full-file patches. The TUI sends `context=12`. The core default is `PATCH_CONTEXT_LINES = 1_000_000`, effectively full-file context. Source: `packages/core/src/session/diff.ts`, `packages/core/src/vcs/patch.ts`

Success response

```json
{
  "data": [
    {
      "file": "packages/app/src/app.tsx",
      "patch": "diff --git a/packages/app/src/app.tsx b/packages/app/src/app.tsx\n...",
      "additions": 12,
      "deletions": 3,
      "status": "modified"
    }
  ]
}
```

`FileDiff.Info` fields are required `file`, `patch`, `additions`, `deletions`, and `status`, with `status` limited to `added`, `deleted`, or `modified`. The schema also allows optional `more: true`; this marker is produced by `vcs.diff` folder listings when an untracked-folder listing stops early, not by `session.diff`. Source: https://github.com/anomalyco/opencode/blob/dev/packages/schema/src/file-diff.ts

Errors follow the standard tagged JSON error shapes.

- `400 InvalidRequestError` for an invalid range. Examples are a non-user message in `from` or `to`, `to` preceding `from`, or a range spanning a location change (`Session.TurnRangeError`).
- `401 UnauthorizedError`.
- `404 MessageNotFoundError`, `SessionNotFoundError`, or `LocationNotFoundError`.
- `500 UnknownError`; snapshot failures are mapped through `Snapshot.Error` to a server error.

## Patch content and limits

- `patch` is git-format unified diff text, with `a/` and `b/` headers and `@@` hunks. Diffs use `--no-renames`; renames and copies are reported as a deleted file plus an added file rather than a single renamed status.
- `file` is relative to the Git worktree root of the session's location. It is not an absolute path. This is why the snapshot docs show `packages/app/src/app.tsx` for a session opened in `packages/app`.
- Binary files are detected from `git diff --numstat` output. The entry has `additions: 0`, `deletions: 0`, and `patch: ""`. Source: `packages/core/src/git.ts:1036-1059`
- Patch output is capped by `MAX_PATCH_BYTES = 10_000_000` and `MAX_TOTAL_PATCH_BYTES = 10_000_000` bytes. For session diffs, `Git.tree.diff` uses the total 10 MB budget. When output is truncated, a trailing partial chunk is dropped and files without a surviving chunk fall back to `VcsPatch.emptyPatch(file)`. `session.diff` exposes no explicit truncation flag. Source: `packages/core/src/vcs/patch.ts`, `packages/core/src/git.ts:970-1063`
- Snapshots track files only inside the session's active directory inside its Git worktree. Files outside that directory are not captured. Git-ignored files are excluded from snapshots and from returned diffs. Untracked files larger than 2 MiB are skipped. Tracked files in the active directory are captured. Source: https://opencode.ai/docs/snapshots/ and `packages/core/src/snapshot.ts:164-178`
- Snapshots require a Git repository and are enabled by default. Setting `snapshots: false` disables capture. Locations that are the filesystem root, the user's home folder, or a folder containing OpenCode's own data skip snapshot capture. Capture failures are best effort and logged. In all of these cases the session diff endpoint returns an empty array or omits the affected files rather than failing the request. Source: `packages/core/src/snapshot.ts`, https://opencode.ai/docs/snapshots/

## Session mapping and scope

A session belongs to one location. `Location.Ref` holds an absolute `directory`, resolved into a project with `projectID`, worktree `directory`, and canonical directory. Directories in the same Git repository, including linked worktrees, share one project. A session can be moved with `POST /api/session/{sessionID}/move`; the history then contains a `location-switched` message, and the session's current `location.directory` changes. Source: `packages/core/src/session/move.ts`, `packages/core/src/project.ts`, https://opencode.ai/docs/cli/tui/#projects-and-directories

Turn selection is defined from session history.

- A turn runs from the first prompt after the session was last idle until its next idle marker. Prompt steers sent while the session is busy belong to the same turn.
- In sessions without any idle marker, a prompt's turn spans until the next user message.
- `from` defaults to the turn of the newest user message. `to` extends the range through a later turn. The range's first recorded start snapshot is compared with its last recorded end snapshot.
- If the final step is still running in the active session, the comparison target is the current working copy rather than a recorded end snapshot.
- A range whose steps contain a location switch is rejected with `400`. Message IDs are scoped to their own session, and messages from another session produce `404`.
- Reverting later messages removes them and their markers from the diff input. A forked session keeps the copied turns.

Source: `packages/core/src/session/diff.ts`, `packages/core/tests/session-diff.test.ts`, `packages/server/test/session-diff.test.ts`. The docs describe snapshots as capturing each model step before and after the model call and as scoped to the session's active directory: https://opencode.ai/docs/snapshots/

## Consuming this from ticketbox

Ticketbox already has the needed transport. `internal/spawn/session_status.go` reads `~/.local/state/opencode/service.json`, extracts `url` and `password`, normalizes wildcard hosts to loopback, and sends HTTP Basic auth with username `opencode`. `internal/spawn/agent_chat_forms.go` already calls `/api/session/{id}` and `/api/session?...` using the `{ "data": ... }` envelope. `internal/spawn/unknown_agent_session.go` reads `session.location.directory` from the session summary.

Steps for a ticketbox backend endpoint

1. Resolve the Agent Chat session ID from ticketbox storage. `internal/ticket/agent_chat.go` stores only the opencode session ID and ticketbox metadata, not the opencode location, so the backend needs OpenCode data to describe the location.
2. Read the opencode endpoint with `readOpenCodeEndpoint`. Handle the service file missing or the service unavailable as a distinct unavailable state.
3. Call `GET {baseURL}/api/session/{url.PathEscape(sessionID)}/diff`. Pass `context` only if ticketbox wants bounded hunks; omit it for full-file patches.
4. Optionally call `GET /api/session/{sessionID}` and read `data.location.directory` for a location label or repository context. The session list call also returns `location` on each session.
5. Proxy or normalize the response in the ticketbox backend. The opencode password is local backend configuration and must not be sent to the browser.

Constraints to plan for

- One request per session. There is no batch diff endpoint. Listing diffs for all Agent Chats requires one call per chat, with bounded concurrency and a per-request timeout. The existing `openCodeRequestTimeout` is 2 seconds and is likely too short for large diffs. Use a dedicated longer timeout and request cancellation.
- Sessions with no user message return `[]`. Sessions outside Git, with snapshots disabled, or with unavailable snapshot data also return `[]`. The UI needs an empty state that does not claim "no changes" for these cases.
- The default call shows only the newest turn. Showing more history requires user message IDs from `/api/session/{sessionID}/message`, and ranges can fail on location changes. A whole-session view is possible only by choosing a valid range or by aggregating turns client side.
- The endpoint returns the complete patch text in memory. The 10 MB cap is large for a web payload. Ticketbox should consider its own response limits and progressive rendering, and must handle empty patches for binary files and truncated files.
- The file paths are worktree-root relative, not relative to the session directory. The UI should display paths as returned, or compute a prefix from the session location only if it knows the worktree root.
- The Diff page scope is per Agent Chat session. If ticketbox later wants working-copy, branch, or committed repository diffs, use `GET /api/vcs/diff?location[directory]=...&mode=working|branch|committed`, optionally with `base` and `context`. That endpoint is not session scoped and `branch` or `committed` can return `503` when no review base is resolvable. Source: `packages/server/src/handlers/vcs.ts`, `packages/core/src/plugin/vcs/git.ts`

## Version and protocol compatibility

- This is the V2 HTTP API under `/api/...`. The V1 server API is intentionally incompatible; the migration guide says integrations calling the V1 server API must move to V2. Source: https://opencode.ai/docs/migrate-v1/#server-api-and-clients
- Authentication is HTTP Basic with username always `opencode`. The password comes from `service.json` or `OPENCODE_PASSWORD` for a standalone server. Source: https://opencode.ai/docs/cli/web/#authentication
- The local opencode service is version `2.6.4`. Its `service.json` contains `id`, `version`, `url`, `pid`, and `password`; `GET /api/info` returns `version: "2.6.4"`. The installed server's `/openapi.json` includes `session.diff`. Ticketbox currently reads only `url` and `password` from `service.json`; it can also read `version` for a compatibility gate.
- The published OpenAPI document identifies the API as version `0.0.1` and describes it as an "Experimental HttpApi surface for selected instance routes". `session.diff` is a regular `/api/session` route, not an `/api/experimental` route, but the whole documented surface can still change. Pin and test ticketbox against opencode `2.x`; the generated client's service helper documents version predicates such as `version.startsWith("2.")`. Source: https://opencode.ai/docs/openapi.json and https://opencode.ai/docs/build/client/#local-background-service

## Canonical presentation in opencode UI

The TUI `/diff` viewer is the clearest reference for presentation.

- A source control shows `All` (branch plus local changes), `Committed`, `Uncommitted`, and `Last turn` when opened from a session, with an optional base branch picker for branch comparisons.
- The layout has a file tree on the left and per-file patch cards on the right. Each card header shows the path, added count, and deleted count. `single` mode shows one selected file patch.
- Patch view supports `split` and `unified`, choosing unified automatically when the pane is narrower than 100 columns. Added and deleted files use unified view.
- Patch rendering uses syntax highlighting and line numbers, parses unified diff hunks, and virtualizes large patches. Long lines follow the configured wrap mode. `wrap` settings are `word` or `none`.
- Image files can show a preview when the current working copy is available; deleted or committed image revisions show an explanatory message instead. Files without a patch show "No patch available for this file."
- The TUI sends `context=12` for diff requests in both session and VCS modes. Diff preferences live in `~/.config/opencode/cli.json` under `diffs` with `source`, `wrap`, `tree`, `single`, and `view`.

Sources: `packages/tui/src/feature-plugins/system/diff-viewer.tsx`, `packages/tui/src/component/patch-diff.tsx`, `packages/tui/src/util/diff.ts`, https://opencode.ai/docs/cli/config/#diffs, https://opencode.ai/docs/cli/keybinds/#diff-viewer

## Evidence

Primary documentation

- API reference: https://opencode.ai/docs/build/api
- OpenAPI document: https://opencode.ai/docs/openapi.json
- Snapshots: https://opencode.ai/docs/snapshots/
- CLI diff settings: https://opencode.ai/docs/cli/config/#diffs
- Diff viewer keybinds: https://opencode.ai/docs/cli/keybinds/#diff-viewer
- TUI projects and directories: https://opencode.ai/docs/cli/tui/#projects-and-directories
- Web UI and authentication: https://opencode.ai/docs/cli/web/#authentication
- JavaScript client: https://opencode.ai/docs/build/client/
- V1 to V2 migration: https://opencode.ai/docs/migrate-v1/#server-api-and-clients

OpenCode source on `dev` branch

- Session diff implementation: https://github.com/anomalyco/opencode/blob/dev/packages/core/src/session/diff.ts
- Session diff route contract: https://github.com/anomalyco/opencode/blob/dev/packages/protocol/src/groups/session.ts
- Session diff handler: https://github.com/anomalyco/opencode/blob/dev/packages/server/src/handlers/session.ts
- File diff schema: https://github.com/anomalyco/opencode/blob/dev/packages/schema/src/file-diff.ts
- Snapshot service: https://github.com/anomalyco/opencode/blob/dev/packages/core/src/snapshot.ts
- Snapshot Git tree capture and diff: https://github.com/anomalyco/opencode/blob/dev/packages/core/src/git.ts
- Patch byte budgets and helpers: https://github.com/anomalyco/opencode/blob/dev/packages/core/src/vcs/patch.ts
- Git VCS adapter: https://github.com/anomalyco/opencode/blob/dev/packages/core/src/plugin/vcs/git.ts
- Session schema: https://github.com/anomalyco/opencode/blob/dev/packages/schema/src/session.ts
- Location schema: https://github.com/anomalyco/opencode/blob/dev/packages/schema/src/location.ts
- TUI diff viewer: https://github.com/anomalyco/opencode/blob/dev/packages/tui/src/feature-plugins/system/diff-viewer.tsx
- TUI patch diff: https://github.com/anomalyco/opencode/blob/dev/packages/tui/src/component/patch-diff.tsx

Ticketbox code checked

- `internal/spawn/session_status.go` for `service.json` reading, endpoint normalization, Basic auth username `opencode`, and the 2 second request timeout.
- `internal/spawn/agent_chat_forms.go` for existing `/api/session/{id}` and `/api/session` calls and `{ "data": ... }` decoding.
- `internal/spawn/unknown_agent_session.go` for reading `session.location.directory`.
- `internal/ticket/agent_chat.go` for stored Agent Chat fields.

Local verification

- `opencode --version` reports `opencode v2.6.4`.
- Local `~/.local/state/opencode/service.json` reports version `2.6.4`, URL `http://127.0.0.1:49374`, and password field present.
- `opencode api get /api/info` returns `{"version":"2.6.4","urls":["http://127.0.0.1:49374"],...}`.
- `opencode api get /openapi.json` includes `/api/session/{sessionID}/diff` with operation ID `session.diff`.
