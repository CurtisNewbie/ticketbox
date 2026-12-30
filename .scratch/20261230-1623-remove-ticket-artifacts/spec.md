**Status:** done

## Problem Statement

Ticketbox still ships a separate **Ticket Artifact** feature: agents upload markdown, HTML or image
prototypes through an HTTP API, attach them to tickets, comments and Agent Chats, and the UI shows
artifact cards and an Agent Chat Prototypes dialog. **Agent Chat Local File Preview** now lets an
assistant link a local markdown or HTML file in its own workspace and open it in the shared preview
overlay, so the parallel artifact API, storage and UI are redundant maintenance and security surface.
The user wants the artifact API removed; the agent can simply give the user a markdown link to the
file instead.

## Solution

Remove the Ticket Artifact feature completely. The artifact upload, download and chat-removal
endpoints disappear, ticket/comment payloads and Agent Chat message responses stop exposing
artifacts, the ticket and comment artifact cards and the Agent Chat Prototypes UI disappear, and the
ticketbox skill tells agents to link a workspace markdown or HTML file in their assistant reply
instead of uploading an artifact. The shared file preview overlay and the sandboxed HTML policy
stay, owned by **Agent Chat Local File Preview** with its own size limit and HTML content type.
Existing stored artifacts are deleted: after the database backup taken before rollout, startup
cleanup drops the legacy artifact table and removes the artifact files directory, idempotently.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the artifact upload and download API gone, so that Ticketbox has one
   preview path instead of two.
2. As a Ticketbox user, I want existing ticket, comment and Agent Chat JSON responses to stop carrying
   artifact fields, so that clients do not depend on a removed feature.
3. As a Ticketbox user, I want no artifact cards or Prototypes button in tickets, comments or Agent
   Chats, so that the UI shows only features that still work.
4. As a Ticketbox user, I want Agent Chat local markdown and HTML links to keep opening the shared
   preview overlay with the same sandbox and local-only rules, so that removing artifacts does not
   regress the feature that replaced them.
5. As a Ticketbox user, I want stored artifact rows and files deleted after a database backup, so that
   removed artifact data does not remain on disk.
6. As an opencode agent, I want the ticketbox skill to tell me to link a workspace markdown or HTML
   file in my assistant reply instead of uploading an artifact, so that I use the supported preview
   path.
7. As a maintainer, I want artifact tests, generated API docs and domain docs removed or rewritten,
   so that no stale contract or prose points at a feature that no longer exists.

## Implementation Decisions

- Delete the Ticket Artifact domain: artifact upload/download/list/attach/remove queries, artifact
  models, storage helpers, error codes, content type and size constants, and their tests.
- Delete the artifact HTTP handlers and route registrations: artifact upload, artifact download and
  Agent Chat artifact removal. Regenerate the API registration and API documentation in the same
  change so the drift check passes.
- Remove artifact fields and flows from ticket create/update, comment create/update, ticket
  get/list/delete/restore, Agent Chat message responses and Agent Chat deletion cleanup. Ticket and
  comment API requests and responses no longer carry artifact identifiers, artifact lists or the
  artifact cap.
- Remove artifact sweeping from the unsaved-edit cleanup; image sweeping stays.
- Preserve **Agent Chat Local File Preview** by giving it its own 10 MiB file limit, HTML content
  type and sandbox CSP header, and a local-file download writer. Its endpoint path, request fields,
  response metadata, workspace checks, loopback-only gate and shared overlay behavior do not change.
- Startup migration deletes legacy artifact data idempotently: drop the `ticket_artifact` table if it
  exists and remove the artifact files directory beside the SQLite database. No artifact data remains
  after the first start of the new build; an operator backup must exist before that start.
- Frontend: remove artifact card rendering in tickets and comments, the Agent Chat Prototypes button,
  dialog, state, list and removal actions, artifact URL/normalization helpers and prototype labels.
  Keep the shared full-screen preview overlay, markdown and sandboxed HTML rendering, and local-file
  link binding used by **Agent Chat Local File Preview**, refitted so it no longer depends on
  Ticket Artifact types or requests.
- Rewrite the HTML sandbox decision record to cover sandboxed local HTML file previews instead of
  artifacts; remove Ticket Artifact and Artifact Preview glossary terms and update local file preview
  references. Keep ADR-0004's local-only and workspace decisions and update its sandbox reference.
- The ticketbox skill replaces the artifact upload/attachment/download guidance with guidance to
  write a workspace markdown or HTML file and link it from the assistant reply; Assistant links open
  the shared preview locally, and remote clients keep ordinary markdown links.

## Contracts

### Data

- Legacy table `ticket_artifact` (all columns and indexes) is dropped on startup if present. No new
  table, column or index is added.
- Agent Chat message `localFiles` items keep `{id, filename, contentType, size, url, href}` and stay
  always-present as an array, empty for non-assistant, remote or unaccepted messages.
- Ticket, comment and Agent Chat payloads no longer contain `artifacts`, `artifactIds` or
  `maxArtifacts`.
- Legacy artifact file storage lives in the `artifacts` directory beside the SQLite database file;
  startup removes that directory tree if present.

### Interfaces

| Interface | Change |
|---|---|
| `POST /ticket/artifact` | removed |
| `GET /ticket/artifact` | removed |
| `POST /ticket/agent-chats/artifacts/remove` | removed |
| `GET /ticket/agent-chats/file?sessionId=&messageId=&index=` | unchanged; serves relative workspace markdown or HTML to Local access only |
| Ticket create/update and comment create/update requests | artifact identifier fields removed |
| Ticket/comment/Agent Chat responses | artifact arrays and artifact cap removed |

- Local-file endpoint failures keep existing codes (`AGENT_CHAT_FILE_NOT_FOUND`, `LOCAL_ONLY`,
  validation failures) and the HTML response keeps the sandbox CSP header and `nosniff` /
  `no-referrer` headers.

### Config

N/A — no config key is added, changed or removed.

## Invariants

- Only one preview storage model exists: no uploaded artifact bytes are stored, and local file
  previews re-read the file on demand without storing a copy.
- Addressed rows: `ticket_artifact` is legacy and only dropped; live `localFiles` metadata is
  addressed by message, message index and ordered list position, and is derived from the message
  content on every request rather than stored.
- Orchestration: the API layer decodes requests and delegates to the domain layer; startup cleanup
  runs once in the bootstrap migration callback before the web server serves requests, with no lock
  or cache to invalidate.
- Local file preview stays local-only, workspace-confined and sandboxed; remote clients see ordinary
  links.

## States and failure

- Legacy cleanup is idempotent: a database without the artifact table and a filesystem without the
  artifact directory both succeed. Failure to remove the legacy directory logs a warning and does not
  block startup; the database drop error fails startup migration.
- Removed artifact endpoints return the web framework's normal not-found response instead of
  artifact-specific errors.
- Local file preview failures are unchanged: missing, unreadable, changed or out-of-workspace files
  fail the preview request rather than falling back to stored data.

## Boundaries

N/A — no external system boundary changes; opencode session workspaces remain read-only inputs.

## Testing Decisions

- Test observable behavior at existing seams, not private helpers.
- Domain tests cover startup cleanup dropping legacy artifact rows/table and removing the legacy
  artifact directory idempotently, and absence of artifact fields/attachments in ticket and comment
  flows.
- HTTP tests cover removed artifact routes returning not found, removed artifact fields from ticket,
  comment and Agent Chat responses, and unchanged local-file preview headers, loopback gate and
  markdown/HTML behavior.
- Frontend logic/DOM harness tests cover absence of artifact cards/Prototypes UI and unchanged local
  markdown/HTML preview overlay, link binding and remote link behavior.
- Run the repository check script, which covers Go tests, frontend tests, build/install checks,
  embedded JS syntax, input attributes, contrast and misoapi drift.

## Required Skills

- `miso` — bootstrap migration callback, web routes, generated API registration and testing
  conventions.

## Acceptance Criteria

- [x] Artifact upload, download and Agent Chat artifact-removal endpoints are gone from routes and API docs.
- [x] Ticket, comment and Agent Chat payloads no longer contain artifact fields, and artifact attachment logic is removed from ticket/comment/chat flows.
- [x] Artifact cards, ticket artifact section, Agent Chat Prototypes button/dialog/state and artifact helpers are gone from the embedded frontend.
- [x] Agent Chat local markdown and HTML link previews still open the shared overlay with sandbox CSP, local-only gate, size limit and tests passing.
- [x] Startup cleanup drops the legacy artifact table and removes the legacy artifact directory idempotently, with tests covering both.
- [x] Ticketbox skill instructs agents to link workspace markdown/HTML files in the assistant reply instead of uploading artifacts.
- [x] Glossary, ADRs and Agent Chat local-file docs describe only the supported local preview path; API docs are regenerated.
- [x] `./scripts/check.sh` passes.

## Out of Scope

- Changing the Agent Chat local file preview UX, endpoint contract, workspace confinement or limits.
- Changing response image extraction/preview or other image flows.
- Recovering or migrating old uploaded artifacts into workspace files.
- Backing up the database inside the app; the backup is an operator step taken before rollout.
- Editing frozen shipped specs under `.scratch/` that document the removed artifacts.

## Further Notes

- A database backup was taken with the SQLite online backup command before rollout at
  `~/.ticketbox/ticketbox.db.pre-artifact-removal-20261230-162308.bak`; it contains 12 legacy artifact
  rows and passed `PRAGMA integrity_check`.
