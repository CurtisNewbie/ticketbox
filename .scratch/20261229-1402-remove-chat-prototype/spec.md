**Status:** done

## Problem Statement

An Agent Chat lists its prototypes (Ticket Artifacts attached to that chat) in the Prototypes dialog.
The user can preview a prototype, but cannot remove one from the chat. Old or unwanted prototypes stay
in the list, and chat-only prototypes keep their stored row and file.

## Solution

Each row in the Agent Chat Prototypes dialog gets a small red icon button to remove that prototype
from the chat. The user confirms in the existing confirmation dialog. A user-side endpoint removes
the prototype from the chat: if the artifact is also attached to a Ticket or Comment, it stays there
and keeps its file; if it is attached to nothing else, its row and file are deleted. The list, count
badge and empty state refresh after removal.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user viewing an Agent Chat, I want each chat prototype in the Prototypes dialog to carry a
   small red icon button, so that I can remove a prototype from the chat.
2. As a user, I want the prototype row to still open Artifact Preview when I click the row, so that
   preview behaviour stays the same.
3. As a user, I want a confirmation dialog that names the prototype and the consequence, so that I do
   not remove a prototype by mistake.
4. As a user, I want Cancel in the confirmation dialog to change nothing, so that a misclick is safe.
5. As a user, I want a prototype attached only to the chat to lose its row and file when removed, so
   that no orphan prototype remains.
6. As a user, I want a prototype that is also attached to a Ticket or Comment to stay on that Ticket
   or Comment with its file when removed from the chat, so that existing previews keep working.
7. As a user, I want the Prototypes dialog list, count badge, footer Prototypes button and empty
   state to refresh after removal, so that the screen shows the server state.
8. As a user, I want the Prototypes dialog to stay open after removal and show the remaining rows or
   the empty message, so that I can remove more than one prototype in a row.
9. As a user, I want the remove controls disabled while a removal is in flight, so that repeated
   clicks do not send duplicate requests.
10. As a user, I want a failed removal to show its error inside the Prototypes dialog and leave the
    list unchanged, so that I know the prototype is still present.
11. As a user, I want an Artifact Preview of the removed prototype to close, so that a stale preview
    does not stay open.
12. As a user with the same Agent Chat open elsewhere, I want the chat refresh notification to update
    that view, so that all open views show the current prototype list.
13. As an agent, I want no prototype removal workflow in the agent skill, so that removal stays on the
    user's side of the box.
14. As a narrow-screen user, I want the remove button and row to keep a 44px touch target and no
    horizontal overflow, so that removal works on mobile.
15. As a user, I want unknown or already-removed prototypes to fail with a clear error, so that stale
    screens report the truth.

## Implementation Decisions

- "Prototype" in Agent Chat means a Ticket Artifact whose Agent Chat session id matches the chat
  session. The chat prototype list stays newest first.
- The Prototypes dialog row keeps its preview click target and gains a sibling red icon remove
  button, so the two controls are not nested inside one button.
- The remove button is a small red X icon in the row's top-right corner, with no visible button
  background until hover, and with the accessible label and title "Remove Prototype". Each row's
  remove button acts on that row's artifact. On narrow screens it keeps a 44px touch target.
- Removal asks through the existing confirmation dialog, styled as danger, with title
  "Remove Prototype". The message names the prototype filename and states that the prototype is
  removed from this chat and deleted if no Ticket or Comment uses it. The confirm label is "Remove".
  The confirmation copy comes from a pure frontend helper.
- The user-side endpoint is `POST /ticket/agent-chats/artifacts/remove` with JSON
  `{sessionId, artifactId}`. It is not added to the agent workflow in the ticketbox skill.
- The domain operation removes the artifact from the named chat. When the artifact has no Ticket or
  Comment owner, it deletes the artifact row and removes its file. When a Ticket or Comment still
  owns the artifact, it clears the Agent Chat session link and keeps the row and file.
- After a successful removal, the frontend reloads the current Agent Chat messages so the artifact
  list, count badge, footer button visibility, open dialog rows and empty state come from the
  server. If the removed artifact is open in Artifact Preview, that preview closes.
- A removal has an in-flight guard. While the request is in flight, the remove controls are disabled
  and repeated removal clicks do nothing. On failure, the error message shows in the Prototypes
  dialog, the error clears on the next open or successful removal, and the list stays unchanged.
- The server notifies an Agent Chat refresh after a successful removal, matching upload behaviour.
- The API handler delegates to one domain operation. API documentation and generated handler
  registration are regenerated with misoapi. No database schema or configuration change.

## Contracts

### Data

No schema change. The existing Ticket Artifact table keeps one row per artifact, keyed by its unique
record id. The row carries nullable Ticket, Comment and Agent Chat session links that may coexist.

| Field | Type | Nullability | Meaning |
|---|---|---|---|
| record id | text, primary key | not null | Unique artifact identity addressed by the endpoint |
| ticket link | text | nullable | Ticket that owns or references the artifact |
| comment link | text | nullable | Comment that owns or references the artifact |
| agent chat session link | text | nullable | Single Agent Chat session that lists the artifact |

Cardinality: one artifact row has at most one Ticket link, at most one Comment link and at most one
Agent Chat session link; the chat link is one nullable column, not a join row. A chat prototype list
is the rows whose chat link equals the session id. A chat-only artifact has the chat link set and both
Ticket and Comment links null. Rejections never rely on duplicate row shapes the primary key already
forbids.

The artifact file is stored under the artifact directory by record id. Deleting the row deletes its
file after commit; keeping the row keeps its file.

### Interfaces

`POST /ticket/agent-chats/artifacts/remove`

| Request field | Type | Required | Rule |
|---|---|---|---|
| sessionId | string | yes | Trimmed; names the Agent Chat |
| artifactId | string | yes | Trimmed; names the Ticket Artifact linked to that chat |

| Response field | Type | Meaning |
|---|---|---|
| sessionId | string | Trimmed session id |
| artifactId | string | Trimmed artifact id |

| Failure code | When |
|---|---|
| VALIDATION_FAILED | Blank session id, blank artifact id, or artifact exists but is not linked to the named Agent Chat |
| AGENT_CHAT_NOT_FOUND | Session id names no known Agent Chat |
| TICKET_ARTIFACT_NOT_FOUND | Artifact id names no Ticket Artifact |

A success does not distinguish whether the artifact row was deleted or only detached from the chat.

### Config

N/A — no configuration key changes.

## Invariants

- Removing an Agent Chat prototype never changes a Ticket or Comment attachment when the artifact
  still has a Ticket or Comment link.
- After a successful removal, the prototype no longer appears in the named chat's artifact list.
- A chat-only prototype deletion leaves no row and no file for that artifact after cleanup succeeds.
- A shared prototype keeps its row and file and remains downloadable from its Ticket or Comment.
- Removing one prototype leaves every other chat artifact unchanged.
- Removal stays user-side: the agent ticketbox skill gains no prototype removal workflow.

## States and failure

- Chat-only prototype (chat link set, Ticket and Comment links null) → row deleted, file removed.
- Shared prototype (chat link set and Ticket or Comment link set) → chat link cleared, row and file
  kept.
- Validation, unknown chat or unknown artifact failures change nothing.
- The database transaction commits before file removal. File removal is best-effort and logs a
  warning on failure, matching existing Agent Chat removal; the row state is authoritative.
- The refresh notification is best-effort after commit and never fails the removal response.

## Boundaries

- Only the ticketbox backend owns artifact row and file writes; SQLite holds the row and the local
  filesystem holds the bytes. The frontend writes through the removal endpoint and reads the chat
  artifact list from the existing Agent Chat messages response.
- Orchestration lives in the domain layer. It takes the per-chat keyed lock, then the Ticket Image
  lifecycle lock, in the same order as Agent Chat removal. Inside one transaction it reads the
  artifact row, checks chat ownership, and either deletes the row or clears the chat link and
  updates the timestamp. After commit it removes deleted files, releases the locks, and notifies the
  Agent Chat refresh. There is no cache to invalidate.
- A repeated removal after success fails because the chat link (or row) is gone; the frontend
  reloads the chat list on success rather than retrying.
- The removal endpoint is user-side only. The agent skill's artifact workflow remains upload,
  preview and attachment through ticket or comment APIs.

## Testing Decisions

- Tests assert observable behaviour through existing seams, not internal implementation details.
- Seams for confirmation:
  1. Domain seam: exported removal operation tested against temporary SQLite and an artifact
     directory, matching existing Agent Chat artifact domain tests. Covers chat-only row and file
     deletion, Ticket-bound and Comment-bound detachment with row and file kept, unchanged state on
     validation or not-found failures, and the refresh event.
  2. Web seam: HTTP endpoint tested through the gin router with temporary SQLite, fake opencode and
     event stream, matching existing Agent Chat artifact handler tests. Covers request and response
     fields, failure codes, updated chat messages artifact list, and the Agent Chat refresh event.
  3. Frontend seam: pure helper and embedded frontend harness tests in the existing frontend test
     suite cover row markup with a sibling red remove button, confirmation copy, cancel with no
     request, confirm posting the right body, in-flight disable and duplicate guard, reload after
     success, empty state, error display, and closing a preview of the removed prototype. Markup,
     CSS and narrow-layout checks cover the red danger button and 44px touch targets.
  4. Browser check in an isolated process against isolated data, on desktop and narrow viewports:
     open the Prototypes dialog, remove a prototype through the confirmation, verify the list,
     count badge and empty state, and check no horizontal overflow.
- TDD uses these seams with red evidence before implementation.
- Prior art: existing Ticket Artifact domain and web tests, existing Agent Chat Prototypes frontend
  tests, and the repository's frontend verification guide.

## Required Skills

None — AGENTS.md already requires `miso`.

## Acceptance Criteria

- [x] Each Prototypes dialog row shows a small red icon button to remove that prototype; clicking
      the row still opens Artifact Preview.
- [x] Clicking remove opens the confirmation dialog with the filename and consequence; Cancel
      changes nothing.
- [x] Confirm calls the user-side removal endpoint; a chat-only prototype row and file are deleted,
      while a prototype linked to a Ticket or Comment stays there with its file and loses only its
      chat link.
- [x] Validation, unknown chat, unknown artifact and not-linked failures return the documented
      failure codes and keep the data unchanged.
- [x] After removal, the dialog rows, count badge, footer Prototypes button, empty state and any
      open preview update from the reloaded chat state.
- [x] Removal in flight disables remove controls and blocks duplicate requests; a failure shows an
      error in the Prototypes dialog and leaves the list unchanged.
- [x] The agent ticketbox skill has no prototype removal workflow.
- [x] Narrow view keeps 44px touch targets for the row and remove control, and desktop and narrow
      views keep no horizontal overflow.
- [x] API documentation and generated registration are updated with misoapi; frontend tests and
      `./scripts/check.sh` pass.

## Out of Scope

- Deleting prototypes that remain attached to a Ticket or Comment.
- Removing artifacts from Ticket or Comment editing.
- An agent-side prototype removal workflow or agent skill changes.
- Database schema or configuration changes.
- Changes to Artifact Preview rendering or sandboxing.

## Further Notes

- Confirmed with the user: remove the prototype from the Agent Chat, and delete it only when it is
  linked to nothing else. "User only" means the control and endpoint belong to the user's side of
  the box; the agent skill gains no removal capability.
- The shipped prototype artifacts specification stays frozen and is not edited; this change has its
  own record.
