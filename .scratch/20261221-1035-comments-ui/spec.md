**Status:** done

## Problem Statement

The ticket box shows comments on a ticket, but only agents can add them through the API. The user
cannot reply or leave a note from the UI, cannot attach screenshots or images the way a ticket
description carries images, and cannot see which comments came from an agent and which came from
the user. Comments also cannot be corrected or removed from the UI after they are posted.

## Solution

The comments panel on every non-deleted ticket carries a composer at the top, so the user can add a
comment in any ticket status. Each comment is labelled `Agent` or `User` and can carry attached
images, which agents receive with the comment list. The user can edit or delete any comment from the
UI, including changing its text and images; an edited comment keeps its original time and shows an
`Edited` label. Deleted tickets keep their comments visible but read-only.

## Repos

- ticketbox — base `main`

## User Stories

1. As the user, I want to add a text comment to any ticket in draft, ready, followed, done, or
   closed status from the UI, so that I can reply without using the API.
2. As the user, I want the comments panel and composer to be visible even when a ticket has no
   comments yet, so that I can add the first comment.
3. As the user, I want to see an `Agent` or `User` label on every comment, so that I can tell where
   each comment came from.
4. As the user, I want every comment that existed before this change to be labelled `Agent`, so
   that old history stays accurate.
5. As the user, I want to attach images to a comment with the same picker, paste, drag-and-drop,
   preview, and removal flow as a ticket description, so that adding a screenshot feels familiar.
6. As the user, I want to post a comment with text only, images only, or both, so that a screenshot
   does not need filler text.
7. As the user, I want to see attached images beneath their comment and open them in the image
   preview, so that I can verify what I posted.
8. As an agent, I want the comment list to include each comment's source and attached images with
   download URLs, so that I can read user replies and see the images they reference.
9. As the user, I want my UI-added comment not to create an unread badge for myself, while agent
   comments keep their current unread behavior, so that the list only flags agent activity.
10. As the user, I want to edit any comment's text and images from the UI, keeping its source and
    original time and showing an `Edited` label with the edit time, so that corrections stay honest.
11. As the user, I want to cancel an edit without changing the comment, so that a mis-click is
    harmless.
12. As the user, I want to delete any comment after confirming, with its images removed and comment
    counts kept accurate, so that unwanted content disappears.
13. As the user, I want a deleted ticket's comments visible but without a composer or edit/delete
    actions, so that deleted history stays readable and immutable.
14. As the user, I want clear errors for empty comments, too many images, missing comments, or
    changed tickets, so that I know what to fix.
15. As the user, I want abandoned staged image uploads to be cleaned up by the box's existing sweep,
    so that unused uploads do not accumulate.

## Implementation Decisions

- A comment carries a **Comment Source** of `agent` or `user`. Comments already stored are
  backfilled as `agent`. The HTTP append request accepts an optional `source` defaulting to `agent`;
  the UI sends `user`. The UI renders a per-comment `Agent` or `User` badge; comments stay in
  newest-first order and remain plain text.
- Adding a comment through the UI does not increment the unread count: total comment count and
  the last-read marker both advance. Agent-appended comments keep the existing unread behavior.
- Every comment has an opaque stable id. Comment entries persist the id, content, time, source, and
  optional edit time in the ticket's inline comment list.
- Comment images are attached as an ordered list on the comment, with no `[imageN]` placeholders in
  comment text. They reuse the existing image upload endpoint, image types, 10 MiB per-file cap,
  and preview dialog. A comment can hold at most 20 images. Comment images are stored as Ticket
  Images owned by one comment; they never appear in the ticket's description images.
- Attaching comment images reuses the existing upload-first flow: selected/pasted/dropped images
  upload as unbound Ticket Images, are shown as removable staged thumbnails, and are bound to the
  comment when it is appended or updated. Images abandoned before submission remain unbound and are
  removed by the existing unbound-image sweep.
- Append and update validation trims content and rejects a comment only when both content and
  images are empty. Invalid source, unknown image ids, images already attached to another owner,
  and more than 20 images are rejected without changing the ticket.
- The UI edits any comment (agent or user) inline in place, changing text and images with the same
  composer controls and validation. Editing keeps the source and original time and sets the edit
  time to the current server time. The UI shows the `Edited` label when an edit time exists, with
  the edit time available on hover.
- Deleting a comment is permanent: the comment is removed from the list and its image rows are
  deleted. The UI asks for confirmation before deleting and refreshes the comment list from the
  server after any append, edit, or delete.
- Comment mutations are allowed in all five ticket statuses but rejected on a deleted ticket. The
  agent workflow remains append-only; the update and delete HTTP operations serve the UI.
- Deleting a comment keeps the unread count accurate: deleting an unread comment lowers total and
  unread counts, while deleting an already-read comment lowers total and the last-read marker.
- The ticket domain layer owns orchestration for every comment mutation. Mutations touching images
  take the Ticket Image lifecycle lock first, then the per-ticket comment lock, then run one
  transaction that loads the ticket, comments, and image rows, validates, writes the comment list
  and image rows and counts, and notifies the ticket-changed event after commit. The HTTP layer only
  decodes, calls the domain function, and returns its result.
- Existing ticket description image behavior is unchanged. The ticketbox agent skill and generated
  API documentation describe comment source, comment images, and UI edit/delete behavior.
- The comment API owns display labels and limits: each comment entry carries `sourceLabel` derived
  from a server-side source table (unknown source falls back to the raw value), and the comment
  list response carries `maxImages`, the server per-comment image cap (20). The UI renders
  `sourceLabel` and enforces `maxImages` from the API instead of hardcoding source labels or a
  limit.

## Testing Decisions

- Good tests assert observable behavior through the agreed seams, not internal query shapes:
  persisted comments backfilled with source, API payload contracts, validation errors, unread and
  count outcomes, image ownership and download behavior, and frontend view/composer state mapping.
- Domain seam: ticket domain functions against the temporary SQLite database, covering legacy
  comment backfill, append/update/delete, source rules, unread accounting, image binding and
  ownership isolation, atomic failure, and deleted-ticket rejection. Prior art is the existing
  comment, unread, image, and update domain tests.
- HTTP seam: the miso gin router handlers for comment list, append, update, delete, image upload,
  and image download, covering request/response shapes, default source, image arrays and URLs,
  status restrictions, and error codes. Prior art is the existing comment, unread, and image
  handler tests.
- Frontend logic seam: pure ticket-logic tests in the existing Node test suite covering comment
  view mapping (badge, edited label, image thumbnails), composer validation (text or images, max
  20), edit state, and unread/count display. Prior art is the existing comment panel and image
  logic tests.
- Browser verification of the real UI: open tickets with zero, agent, and user comments, post
  text/images/pasted images, preview, edit text and images, cancel an edit, delete with
  confirmation, and confirm deleted-ticket read-only behavior.
- The ticket-changed event, unbound-image sweep, and existing description image tests remain the
  regression coverage for unchanged behavior.

## Required Skills

None — the repository's `AGENTS.md` requires the `miso` skill for this work.

## Acceptance Criteria

- [x] Comments carry source `agent` or `user`; existing comments are backfilled as `agent`; the UI
      shows a per-comment `Agent`/`User` badge.
- [x] The comments panel and composer are shown for every non-deleted ticket, even with zero
      comments; the composer sits at the top and adds a comment in any of the five statuses.
- [x] A comment can be posted with text only, images only, or both at the same 10 MiB, type, and
      20-image-per-comment limits as descriptions, using the existing upload/paste/drop/preview UI.
- [x] Comment images are stored as comment-owned Ticket Images, returned in comment listings with
      metadata and download URLs, downloadable through the existing image endpoint, and excluded
      from description images and unbound-image cleanup.
- [x] User-appended comments do not increment the unread count; agent-appended comments keep the
      existing unread behavior.
- [x] Any comment can be edited inline from the UI, including text and images; editing keeps source
      and original time, records edit time, and shows an `Edited` label with edit time.
- [x] Any comment can be deleted from the UI after confirmation; the comment and its images are
      removed and total/unread counts stay accurate.
- [x] All five ticket statuses allow comment append, edit, and delete; deleted tickets show
      comments read-only with no composer or edit/delete actions.
- [x] Validation failures return documented error codes and leave comments, images, and counts
      unchanged.
- [x] The ticketbox agent skill and generated API documentation describe comment source, comment
      images, and UI edit/delete behavior; domain, HTTP, frontend logic, and browser checks pass.

## Out of Scope

- Editing comment text formatting or adding markdown rendering to comments; comments stay plain text.
- `[imageN]` placeholders in comment text.
- Changing the agent workflow to edit or delete comments through the API.
- Comment threading, reactions, mentions, or notifications beyond the existing unread badge.
- Uploading non-image files.
- Allowing comment changes on deleted tickets.

## Further Notes

The existing unread model counts total comments minus a last-read count with newest comments
forming the unread prefix; delete accounting must preserve that invariant. Ticket Image rows gain a
comment owner while keeping description ownership exclusive, so each image row has at most one
owner. No new configuration keys are introduced.

## Contracts

### Data

**Comment entry** persisted in the ticket's inline comment list, newest first:

| Field | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `id` | string | no | generated unique id | stable per comment; globally unique for image ownership |
| `content` | string | no | `""` | trimmed; may be empty only when images exist |
| `time` | int64 millis | no | server now | original creation time; unchanged by edits |
| `source` | string | no | `agent` for legacy | domain `agent` or `user` |
| `editedAt` | int64 millis | yes | absent when never edited | latest edit time |

Each ticket has many comments; each comment has zero to 20 Ticket Images. Comment ids are globally
unique across the box (cardinality: one comment per id). Legacy comments lacking `id`/`source` are
backfilled once on startup with a generated id and `source=agent`; counts and `updatedAt` are
unchanged.

**Ticket Image table** (`ticket_image`) gains nullable `comment_record_id` (string, indexed for
comment lookups). Ownership is exclusive: a description image has `ticket_record_id` set and
`comment_record_id` NULL; a comment image has `comment_record_id` set and `ticket_record_id` NULL;
an unbound upload has both NULL. `position` orders images within the owning description or
comment. Image rows deleted with their comment; ticket soft-delete/restore leaves comment image
rows intact.

### Interfaces

**GET `/ticket/comments?id=<ticketId>`** response is `{comments, maxImages}` where `maxImages` is
the server per-comment image cap (20). Each comment entry carries:

| Field | Type | Notes |
|---|---|---|
| `id` | string | stable comment id |
| `content` | string | trimmed plain text |
| `time` | int64 millis | original creation time |
| `source` | string | `agent` or `user` |
| `sourceLabel` | string | server-owned display label (`Agent` or `User`); unknown source returns the raw value |
| `editedAt` | int64 millis, optional | omitted when never edited |
| `images` | array | ordered Ticket Image metadata `{id, filename, contentType, size, url}`; `[]` when none |

Failure codes: `VALIDATION_FAILED` (blank/missing id), `TICKET_NOT_FOUND` (unknown nonblank id).
Deleted tickets remain readable.

**POST `/ticket/comment`** request: `id` string required, `content` string trimmed, `source`
optional (`agent` default, domain `agent|user`), `imageIds` optional string array (ordered, max
20). Content may be empty only when `imageIds` is non-empty. Response: created comment entry as
above. Failure codes: `VALIDATION_FAILED` (blank id/empty comment/bad source/>20 images/blank image
id), `TICKET_NOT_FOUND`, `TICKET_READ_ONLY` (deleted ticket), `TICKET_IMAGE_NOT_FOUND`
(unknown image id), `VALIDATION_FAILED` for an image already attached to another owner.

**POST `/ticket/comment/update`** request: `id` string, `commentId` string, `content` string, and
`imageIds` optional with replacement semantics: omitted/null keeps existing images; `[]` clears
them; a list replaces them in order (existing images of this comment may be kept, new ids must be
unbound). Resulting comment must have text or images. Response: updated comment entry; `editedAt`
set to server now, `time`, `source`, and `sourceLabel` unchanged. Failure codes: `VALIDATION_FAILED`,
`TICKET_NOT_FOUND`, `TICKET_READ_ONLY` (deleted ticket), `COMMENT_NOT_FOUND`, `TICKET_IMAGE_NOT_FOUND`.

**POST `/ticket/comment/delete`** request: `id` string, `commentId` string. Response:
`{id, commentCount, unreadCommentCount}`. Failure codes: `VALIDATION_FAILED`,
`TICKET_NOT_FOUND`, `TICKET_READ_ONLY` (deleted ticket), `COMMENT_NOT_FOUND`.

**POST `/ticket/image`** and **GET `/ticket/image?id=<imageId>`** remain unchanged in shape; uploads
are unbound until attached to a description or comment, and downloads serve any existing Ticket
Image including comment images.

### Config

N/A — no new configuration keys. Existing image limits and types apply to comments; the per-comment
image cap is 20.

## Invariants

- A comment's `source` is `agent` or `user`; editing never changes `source` or the original `time`;
  edits only set/update `editedAt`.
- A comment with empty content must have at least one image; a comment with images may have empty
  content. A comment has at most 20 images.
- Every Ticket Image row has at most one owner (description ticket, comment, or unbound); a
  comment image never appears in the ticket's description `images`.
- Every comment mutation on a deleted ticket fails with `TICKET_READ_ONLY`; reading comments of a
  deleted ticket still succeeds.
- Unbound-image cleanup and unsaved-edit release never delete rows bound to a comment.
- Comment images are deleted only when their comment is permanently deleted.
- Unread count never goes negative and always equals total comments minus the last-read count, with
  the newest comments forming the unread prefix.

## States and failure

Comment lifecycle: created → edited (zero or more times) → deleted (terminal). Append creates a
comment with `source` from the request (default `agent`); edits and deletes apply to any comment in
any of the five ticket statuses, unless the ticket is deleted. Failures return the documented error
codes and leave the comment list, image rows, and counts unchanged (single transaction). Failed
image attach leaves the uploaded image unbound, where the existing sweep can clean it up. Retrying
append creates a new comment; update/delete of a missing comment returns `COMMENT_NOT_FOUND`.
Upload retry creates a new unbound image.

## Boundaries

Single local process with SQLite; no external services. The agent workflow boundary is HTTP: agents
append with the default `agent` source and read comments including image URLs; the UI uses the same
API with `user` source plus the UI-facing update/delete operations. Remote-session gating applies
uniformly to all new HTTP endpoints. The existing unbound-image sweep owns cleanup of abandoned
uploads; comment-owned rows are outside its reach.
