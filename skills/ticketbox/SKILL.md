---
name: ticketbox
description: Read and move tickets in the local ticketbox over HTTPS — list the ready ones, take one into followed, finish it into done, hand a bad one back to ready, create draft tickets when the user asks you to record them, or append comments at key stages. Use this whenever the user mentions ticketbox or the ticket box, talks about ready/draft/followed/done tickets, asks what is ready to pick up, asks you to start, take, follow or finish a ticket, asks you to record or create a ticket, asks you to comment on a ticket, or gives a ticket record id, even when they never name the API. Not for remote trackers such as Jira or GitHub issues.
---

# Ticket box

ticketbox is a local ticket box. One ticket records an idea together with the approach already decided for
working on it: `title`, `home` (the repo it belongs to), `description` (the approach) and `status`.
Agents read tickets here, move them along and append comments; the user creates them, and may ask the
agent to create draft tickets.

Base URL is `https://127.0.0.1:7788` unless `conf.yml` sets another port. The server uses a generated
self-signed certificate; pass `-k` to curl or `--cacert ~/.ticketbox/remote-cert.pem` to accept it.
There is no auth. Every response is `{errorCode, msg, error, data}`, and `error: true` means the call
failed. A refused connection means the box is not running — ask the user to start it (`go run .` in
the ticketbox repo) instead of starting a server yourself.

Lifecycle:

- `draft → ready → followed → done` is the forward path. Work passes through `followed`: a move
  straight from `ready` to `done` is refused.
- `ready` may return to `draft`.
- from `followed` a ticket may also go back to `ready` or `draft`.
- `closed` can be entered from draft, ready or followed, and only reopens to `draft`.
- `done` is terminal and read-only.

## 1. See what is ready

```sh
curl -sk 'https://127.0.0.1:7788/ticket/list?status=ready&page=1&size=50' \
  | jq '.data.tickets[] | {id, home, title}'
```

`size` defaults to 15; a request above 200 is rejected rather than trimmed, so 200 is the ceiling.
`page` starts at 1 and `page=0` means the first page. `status` is optional — leave it out and you get
every status, drafts included — so always pass `status=ready` for this queue.

## 2. Narrow to one repo

`home` is a case-insensitive substring filter over the home column only, so it also finds a home
stored as `curtisnewbie/miso`:

```sh
curl -sk 'https://127.0.0.1:7788/ticket/list?status=ready&home=miso&page=1&size=50' \
  | jq '.data.tickets[] | {id, title, description}'
```

`q` is the other filter. On its own it searches title, home and description together; next to a
`home` filter it searches title and description only, because the repo is already fixed and a home
match would just re-match whatever the filter caught. Use `home` when the user names a repo, `q`
when they name a word.

## 3. Take a ticket into followed

The `id` in the response is the record id. There is no get-by-id call, so when the user hands you an
id, find it through `/ticket/list`: fetch without `status` and page until the entry with that id
shows up. List entries exclude comments. Before you write code, read the ticket's `description` — it
holds the approach already chosen — and read its comments newest first with
`GET /ticket/comments?id=<recordId>` (step 6), because they may carry clarifications and
constraints. Then move the ticket to `followed`:

```sh
curl -sk -X POST 'https://127.0.0.1:7788/ticket/status' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","status":"followed","remark":"session=ses_2fQ9xRk1"}'
```

The remark is required by this workflow even though the API accepts it empty. It holds only your
agent session id — `$OPENCODE_SESSION_ID` under opencode — in the form `session=<id>`. When no
session id exists, put the agent and model name there instead; keep the key. Nothing else belongs in
the remark.

While a ticket is `followed`, its title, home and description are frozen — `/ticket/update` answers
`TICKET_READ_ONLY`. The text is the user's, so do not rewrite it even where it is editable: say what
needs correcting and hand the ticket back to ready (step 5).

Every entry also carries `status`, `nextStatuses` and `editable`. Read them instead of guessing which
move is legal.

## 4. Finish it into done

```sh
curl -sk -X POST 'https://127.0.0.1:7788/ticket/status' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","status":"done","remark":"Dialog closes after save and list refreshes"}'
```

The remark is a short summary of what was done and verified. Do not include the repo or session
id. A remark is written only by the move that enters
followed or done, and there is no way to edit it afterwards — `done` is terminal — so say the true
thing the first time.

A Ticketbox Worker Session follows its Worker prompt instead of finishing immediately: after its
handover comment it keeps the ticket Followed and waits for the user's review. It must not move the
ticket to done or call the Worker finish API until the code is merged and the user explicitly
agrees that the task is done; a completed ticket is never moved back to ready.

## 5. Hand it back to ready

A ticket that is wrong, unclear, already solved, not worth doing, or blocked does not belong in
followed. Confirm with the user first — one sentence on why, since they wrote the ticket — and only
then move it back:

```sh
curl -sk -X POST 'https://127.0.0.1:7788/ticket/status' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","status":"ready","remark":""}'
```

The remark must be empty for any target other than followed or done, or the call fails with
`VALIDATION_FAILED`. The followed remark is kept as history and is replaced if the ticket is taken
again.

## 6. Append and read comments

Comments are notes an agent attaches to a ticket beyond the status remark; the agent workflow is
append-only. They give the user two things: a short view of where work stands without reading the
terminal, and durable context from the user that the ticket should remember.

Append a stage comment at each key point so the ticket alone shows the work's progress:

- **Plan confirmed** — the plan, spec, or tickets are written and confirmed with the user (for example,
  `Plan confirmed: .scratch/20261217-1200-ticketbox-comments/spec.md`).
- **Implementation done** — the code changes are complete (for example,
  `Implementation done: branch ticketbox-comments`).
- **Review started** — review of the change begins (for example,
  `Review started: branch ticketbox-comments`).
- **Handover ready** — the change is ready for user review (for example,
  `Handover ready: branch ticketbox-comments, worktree ../ticketbox-ticketbox-comments`).
- **Merged** — the change lands (for example, `Merged: ticketbox-comments into main`).

Write the stage and the most useful reference — a spec or plan path, branch, worktree, or merge
target — in one short factual line. Leave running detail and reasoning in the terminal; the comment
is a signpost, not a log.

Use comments also for durable context the user gives you while working on the ticket — a
clarification, new constraint, scope change, or user decision that the ticket should remember beyond
the original description. Add one when that happens, in the user's terms, and keep it short and
factual.

Append one in any status except deleted — draft, ready, followed, done and closed all accept it:

```sh
curl -sk -X POST 'https://127.0.0.1:7788/ticket/comment' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","content":"User clarified: the home filter must stay case-insensitive."}'
```

The response data is the created comment `{id, content, time, source, sourceLabel, images, artifacts}`.
`source` is optional and defaults to `agent`, the value for comments appended through the API; the
UI appends comments with `source` `user`. The server derives `sourceLabel` from `source`
(`agent` → `Agent`, `user` → `User`, unknown source returns the raw source value) and the UI renders
it with a fallback to `source`. Content is trimmed; it
may be empty only when `imageIds` or `artifactIds` is non-empty. There is no length cap. Optional
`imageIds` is an ordered array of up to 20 image ids uploaded first through `POST /ticket/image`; each id must name
an unbound Ticket Image (an image already attached to a ticket description or another comment is
rejected). Optional `artifactIds` is an ordered array of up to 20 artifact ids uploaded first
through `POST /ticket/artifact`; each id must name an unbound Ticket Artifact (an artifact already
attached to a ticket description or another comment is rejected). Appending leaves the ticket's
`updatedAt` and other description fields unchanged.
Comments are not included in ticket entries. A user append from the UI advances total and last-read
counts together, so it does not raise the unread count; agent appends raise unread as before. Failed
image or artifact validation leaves the comment and image/artifact ownership unchanged; abandoned
unbound uploads are removed by the existing unbound-image and unbound-artifact sweeps.

Agents append only. The user edits and deletes comments in the UI through the UI-facing endpoints
below; an agent normally does not call them, but reads any comment's `editedAt` and sees deleted
comments disappear.

Read a ticket's comments newest first, including for a deleted ticket:

```sh
curl -sk 'https://127.0.0.1:7788/ticket/comments?id=201M9SR9ZX1ACCWSRVHM6RW6PY0' \
  | jq '.data.comments[]'
```

Each comment carries `id`, `content`, `time` (the server time it was added, serialized like the
ticket's `createdAt`/`updatedAt`), `source` (`agent` or `user`), `sourceLabel` (`Agent` or
`User`), optional `editedAt` (the server time of the latest edit, absent when the comment was never
edited), `images` — the comment's ordered Ticket Image metadata
`{id, filename, contentType, size, url}` with `[]` when none — and `artifacts` — the comment's
ordered Ticket Artifact metadata in the same shape with `[]` when none. The response also carries
`maxImages` and `maxArtifacts`, the server-enforced per-comment image and artifact caps (20 each).
The UI uses `maxImages` for its image ownership checks instead of a hardcoded cap and falls back to
server rejection when the field is absent.
Existing comments were backfilled as `agent`, and existing comments have no images or artifacts.
Comment text carries no `[imageN]` placeholders. Comment images and artifacts are owned by that
comment, never appear in the ticket's description `images` or `artifacts` arrays, and download
through the same `GET /ticket/image?id=<imageId>` and `GET /ticket/artifact?id=<artifactId>`
endpoints as description images and artifacts. For example, download every image of a ticket's
newest comment:

```sh
tmp=$(mktemp -d)
curl -sk 'https://127.0.0.1:7788/ticket/comments?id=201M9SR9ZX1ACCWSRVHM6RW6PY0' \
  | jq -r '.data.comments[0].images[] | "\(.url)\t\(.filename)"' \
  | while IFS=$'\t' read -r url name; do
      curl -sk "https://127.0.0.1:7788${url}" -o "${tmp}/${name}"
    done
ls "${tmp}"
```

A ticket with no comments returns an empty `comments` array.

The user can edit or delete any comment from the UI; both work in every ticket status except
deleted, where comments stay visible but read-only. Editing keeps the comment's `source` and
original `time` and sets `editedAt` to server time; the UI shows an `Edited` label with that time
on hover. `POST /ticket/comment/update` takes `{id, commentId, content, imageIds?, artifactIds?}`:
omitted or null `imageIds` keeps the comment's images, `[]` clears them, and a list replaces them
in order (existing images of that comment may be kept; new ids must be unbound); omitted or null
`artifactIds` keeps the comment's artifacts, `[]` detaches them leaving their rows and files
unbound for the unbound-artifact sweep, and a list replaces them in order (existing artifacts of
that comment may be kept; new ids must be unbound). The resulting comment must have text, images
or artifacts, and at most 20 images and 20 artifacts are allowed. It returns the updated comment
with `sourceLabel`, `images` and `artifacts`. `POST /ticket/comment/delete` takes `{id, commentId}`,
permanently removes the comment and its image rows and artifact rows and files, and returns
`{id, commentCount, unreadCommentCount}`. Deleting an unread
comment lowers total and unread counts; deleting an already-read comment lowers total and the
last-read marker, keeping unread equal to total minus last-read and never negative. Comment
counts stay accurate after edits, and failed requests change nothing.

## Report worktrees and other repositories

When you create or use a Git worktree, or modify another Git repository outside the session's
active directory, report that directory to Ticketbox so Branch diff can include it. Only the root
Agent Chat session (the session started by Ticketbox Spawn or New Chat) reports directories;
subagents must not call this endpoint.

Send `POST /ticket/agent-chats/repositories` with `sessionId` set to `$OPENCODE_SESSION_ID` and a
`directories` array of absolute directory paths. A directory may be a worktree root, a linked
worktree or a subdirectory inside a worktree; Ticketbox resolves it to the repository's canonical
root and deduplicates by Git repository. Reporting is additive and idempotent, so reporting the
same directory again is safe. All directories in one request are validated before anything is
stored: a blank, relative, missing, non-directory or non-Git path fails the whole request and
writes nothing.

```sh
curl -sk -X POST 'https://127.0.0.1:7788/ticket/agent-chats/repositories' \
  -H 'Content-Type: application/json' \
  -d "{\"sessionId\":\"$OPENCODE_SESSION_ID\",\"directories\":[\"/abs/path/to/worktree\",\"/abs/path/to/other-repo\"]}"
```

The response `data` is `{sessionId, repositories}` where each repository is `{directory, name}`
with the canonical repository directory and its base name; `repositories` is never null and is
ordered by canonical directory ascending. Report a worktree after creating it and report another
repository before or after modifying it, so branch comparisons see every repository the session
touches.

## Create draft tickets for the user

Creating a ticket is not part of the pick-up workflow. Do it only when the user explicitly asks you
to record or create one or more tickets — for example, when the user splits a large idea into
several tickets, or wants an undecided idea recorded for later. Do not create tickets on your own
while picking up, following or finishing a ticket.

On that request, create the draft ticket or tickets immediately; the user reviews, confirms and
edits them in ticketbox. Do not confirm the wording in chat first. Create one ticket per
`POST /ticket/create` call, in the order the user asked, and report each created ticket's `id` back
to the user. Do not retry a create that succeeded; a retry would make a duplicate. A failed create
creates nothing.

The request fields are:

- `title` — required; non-empty after trimming, at most 512 characters.
- `home` — required; non-empty after trimming, at most 512 characters. It is the repo or place the
  work belongs to. When unsure which home to use, call `GET /home-option/list`, show the active
  Home Option names to the user, and ask which one to use; do not guess. Home stays free text.
- `description` — optional; trimmed, may be empty, and has no length cap. It is the approach
  already decided. Include references to the source docs or specs to read, for example when each
  split ticket should read different docs.
- `status` — required by the API; always send `"draft"`. The user confirms the ticket and moves it
  from draft to ready in ticketbox; creation never moves it past draft.

Create text-only tickets: omit `imageIds` and `followUpOf`.

When creating several tickets, calls are independent: a later failure does not undo earlier drafts,
so report which ids were created and which call failed.

```sh
# when unsure which home to use
curl -sk 'https://127.0.0.1:7788/home-option/list?page=1&size=50' \
  | jq '.data.homeOptions[].name'

curl -sk -X POST 'https://127.0.0.1:7788/ticket/create' \
  -H 'Content-Type: application/json' \
  -d '{"title":"Split idea into tickets","home":"ticketbox","description":"See .scratch/20261217-1200-example/spec.md for the approach.","status":"draft"}'
```

`data.id` in the response is the created ticket's record id. The created ticket starts in draft.

## Core endpoints

| Call | Purpose |
|---|---|
| `GET /ticket/list?status=ready&home=<repo>&q=<word>&page=1&size=50` | list tickets, filtered and paged |
| `POST /ticket/create` `{title, home, description, status}` | create a draft ticket for the user (text only; send `status` `draft`) |
| `GET /home-option/list?page=1&size=50&q=<word>` | list active Home Options; `homeOptions[].name` gives candidate Home names |
| `POST /ticket/status` `{id, status, remark}` | move one ticket along |
| `POST /ticket/comment` `{id, content, source?, imageIds?, artifactIds?}` | append a comment; `source` defaults to `agent`, `imageIds` and `artifactIds` bind ordered unbound Ticket Images and Ticket Artifacts (max 20 each) |
| `GET /ticket/comments?id=<recordId>` | read a ticket's comments newest first, including each comment's `sourceLabel`, `editedAt`, `images` and `artifacts` metadata, plus `maxImages` and `maxArtifacts` |
| `POST /ticket/comment/update` `{id, commentId, content, imageIds?, artifactIds?}` | UI-facing comment edit; keeps source and original time, sets `editedAt`; omitted/null `imageIds`/`artifactIds` keep, `[]` clears or detaches, a list replaces |
| `POST /ticket/comment/delete` `{id, commentId}` | UI-facing permanent comment and comment-image removal; returns `{id, commentCount, unreadCommentCount}` |
| `POST /ticket/image` (multipart `file`) | upload an unbound Ticket Image (PNG, JPEG, GIF, WebP up to 10 MiB) |
| `GET /ticket/image?id=<imageId>` | download a Ticket Image's raw bytes, including comment images |
| `POST /ticket/artifact` (multipart `file`, optional `sessionId`) | upload an immutable HTML or image Ticket Artifact (HTML or PNG/JPEG/GIF/WebP up to 10 MiB); `sessionId` attaches it to that Agent Chat |
| `GET /ticket/artifact?id=<artifactId>` | download a Ticket Artifact's exact bytes with its stored Content-Type; HTML carries sandbox isolation headers |
| `POST /ticket/agent-chats/repositories` `{sessionId, directories}` | report worktree or repository directories for the root Agent Chat so Branch diff includes them; duplicates are safe and subagents do not report |

## Ticket Images

Every ticket entry carries an `images` array ordered by the ticket's intended image sequence. A ticket
with no images returns `"images": []`. Each item has the shape:

```json
{
  "id": "201M...",
  "filename": "diagram.png",
  "contentType": "image/png",
  "size": 12345,
  "url": "/ticket/image?id=201M..."
}
```

`url` is relative to the box's base URL. To read a ticket's images, download each one into your own
temporary folder in array order; the server does not materialize files for you. For example, with the
ticket entry in hand:

```sh
tmp=$(mktemp -d)
curl -sk 'https://127.0.0.1:7788/ticket/list?page=1&size=50' \
  | jq -r '.data.tickets[] | select(.id=="201M9SR9ZX1ACCWSRVHM6RW6PY0") | .images[] | "\(.url)\t\(.filename)"' \
  | while IFS=$'\t' read -r url name; do
      curl -sk "https://127.0.0.1:7788${url}" -o "${tmp}/${name}"
    done
ls "${tmp}"
```

The download returns the exact uploaded bytes with the stored `Content-Type`. Images also remain
downloadable for deleted tickets returned by `/ticket/deleted`, and survive status changes, delete and
restore. The same download endpoint serves comment images listed in each comment's `images` array;
comment images are excluded from the ticket description's `images` array and are never removed by
the unbound-image sweep. Ticket Image bytes and metadata are immutable after upload; comment text
stays plain text with no `[imageN]` placeholders.

`/ticket/update`, `/ticket/delete` and `/ticket/restore` belong to the user's side of the box; reach
for them only when the user asks for that specific change. `/ticket/create` is used only as
described in "Create draft tickets for the user". `doc/api.md` in the ticketbox repo documents them
and the Ticket Image and Ticket Artifact endpoints.

## Ticket Artifacts

A Ticket Artifact is an immutable, self-contained HTML prototype or raster image (PNG, JPEG, GIF or
WebP) stored by the ticket box. HTML prototypes render in Ticket View inside a sandboxed preview;
image artifacts render as an image in the shared artifact card and open in the Artifact Preview
overlay as an image. Upload one file with a single multipart `file` part, and pass your Agent Chat
session id as a `sessionId` form field when you upload from an Agent Chat:

```sh
curl -sk -X POST 'https://127.0.0.1:7788/ticket/artifact' \
  -F 'file=@/abs/path/to/proto.html;filename=proto.html' \
  -F "sessionId=$OPENCODE_SESSION_ID"
```

The same call accepts a PNG, JPEG, GIF or WebP image file. Omit `sessionId` when there is no Agent
Chat session. When it resolves to an observed Agent Chat (including a session observed from its
ticket attachment or Home), the artifact is attached to that chat and the chat is notified to
refresh; the Agent Chat footer then shows a Prototypes icon button with a count, opening a
newest-first list of the chat's artifacts (HTML prototypes and images) with filename and uploaded
time, and picking a row opens the Artifact Preview over that list, showing HTML in the sandboxed
iframe and images as images. Closing the preview returns to the list; closing the list returns to
the chat. An unknown or unresolvable `sessionId` leaves the artifact unbound without failing the
upload. An upload never binds the artifact to a ticket or comment automatically. Removing an Agent
Chat deletes artifacts attached only to that chat and their files, while artifacts bound to a ticket
or comment keep their rows and files and lose the chat attachment.

The content must be non-empty, at most 10 MiB, and sniff from bytes as either
`text/html; charset=utf-8` or an allowed image type (`image/png`, `image/jpeg`, `image/gif` or
`image/webp`); filename extensions and client-provided MIME types are never trusted, and SVG, PDF,
text and other types fail validation. The filename is sanitized with a type-based fallback:
`artifact.html` for HTML and `artifact.png`, `artifact.jpg`, `artifact.gif` or `artifact.webp` for
the detected image type. The response `data` is immutable metadata:

```json
{
  "id": "201M...",
  "filename": "proto.html",
  "contentType": "text/html; charset=utf-8",
  "size": 12345,
  "url": "/ticket/artifact?id=201M..."
}
```

An image artifact returns the same shape with its detected image `contentType` (for example
`image/png`). `GET /ticket/agent-chats/messages` returns the chat's artifacts in a top-level
`artifacts` array newest first, each carrying that metadata plus `createdAt` (upload time in
milliseconds), always an empty array when none and never bytes. Artifacts are chat-level: assistant
response text is not parsed for artifact references, and an artifact URL in a message stays ordinary
text.

Uploading never binds the artifact to a ticket or comment. Bind artifacts explicitly with an ordered
`artifactIds` array on `POST /ticket/create`, `POST /ticket/update`, `POST /ticket/comment` or
`POST /ticket/comment/update`, at most 20 per ticket or comment; an artifact already attached to
another ticket or a comment cannot be claimed. Each id must name an existing artifact, and blank or
duplicate ids fail validation. On `/ticket/update`, omitted or null `artifactIds` keeps the ticket's
existing artifacts, `[]` clears them and a list replaces them in order; removed artifacts are deleted
with their files. On `/ticket/comment/update`, omitted or null `artifactIds` keeps the comment's
existing artifacts, `[]` detaches them leaving their rows and files unbound for the unbound-artifact
sweep, and a list replaces them in order; deleting a comment deletes its artifacts with their files.
Every ticket entry carries an `artifacts` array in that order, with `[]` when none; every comment
carries `artifacts` the same way. Ticket Artifacts survive ticket delete and restore.

To download an artifact, resolve its relative `url` against the base URL:

```sh
curl -sk 'https://127.0.0.1:7788/ticket/artifact?id=201M...' -o proto.html
```

The download returns the exact uploaded bytes with the stored `Content-Type` (`text/html;
charset=utf-8` for HTML or the detected image type), `Content-Length`, an inline
`Content-Disposition`, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`. HTML
responses also carry the sandbox `Content-Security-Policy`; direct navigation carries the same
isolation headers, and image responses omit the sandbox CSP. HTML rendering runs in an opaque origin
with scripts and inline styles allowed and all network access refused, so a prototype cannot call
Ticketbox APIs or load external resources. Image bytes are served unchanged and displayed inline in
the artifact card and Artifact Preview overlay. Abandoned unbound uploads older than the 7-day
retention window are swept with their files.

## Failures

Print `errorCode` and `msg` as they come back rather than guessing at a cause.

- `VALIDATION_FAILED` — `/ticket/list`: negative `page` or `size`, `size` above 200, a `status` that is
  not one of the five; `/home-option/list` has the same paging validation. `/ticket/create`: a blank
  or over-512-character `title` or `home`, a missing `status`, or a `status` other than `draft` or
  `ready`. `/ticket/status`: an unknown target status, or a remark on a move that takes
  none. `/ticket/comments`, `/ticket/comment`, `/ticket/comment/update` and `/ticket/comment/delete`:
  a blank ticket id. `/ticket/comment`: empty content with no images or artifacts, a `source` other than `agent`
  or `user`, more than 20 images or 20 artifacts, a blank or duplicate image or artifact id, an image
  already attached to a ticket description or another comment, or an artifact already attached to
  a ticket description or another comment. `/ticket/comment/update`: blank comment id, empty content
  with no resulting images or artifacts, more than 20 images or 20 artifacts, a blank or duplicate
  image or artifact id, an image already attached to a ticket description or another comment, or an
  artifact already attached to a ticket description or another comment. `/ticket/comment/delete`: blank comment id.
- `INVALID_TRANSITION` — the target is not in the ticket's `nextStatuses`, most often `ready → done`.
- `TICKET_READ_ONLY` — `/ticket/update` on a followed, done, closed or deleted ticket; any status move
  on a `done` or deleted ticket; on a `closed` ticket anything but reopening to draft;
  `/ticket/comment`, `/ticket/comment/update` and `/ticket/comment/delete` on a deleted ticket.
- `TICKET_NOT_FOUND` — the non-blank record id is unknown on `/ticket/comments`, `/ticket/comment`,
  `/ticket/comment/update` or `/ticket/comment/delete`; list again rather than retrying. A blank
  ticket id is `VALIDATION_FAILED` instead.
- `COMMENT_NOT_FOUND` — `/ticket/comment/update` or `/ticket/comment/delete` named a comment id that
  does not exist on that ticket.
- `TICKET_IMAGE_NOT_FOUND` — `/ticket/image` was asked for an image id that does not exist,
  `/ticket/comment` or `/ticket/comment/update` named an unknown image id. `/ticket/image` also
  returns `VALIDATION_FAILED` for a missing id.
- `TICKET_ARTIFACT_NOT_FOUND` — `/ticket/artifact` was asked for a missing, blank or unknown
  artifact id, or `/ticket/create`, `/ticket/update`, `/ticket/comment` or `/ticket/comment/update`
  named an unknown artifact id.
- `VALIDATION_FAILED` on `/ticket/artifact` means a multipart error (missing or multiple `file`
  parts), empty data, content other than HTML, PNG, JPEG, GIF or WebP, or more than 10 MiB; an
  unknown or unresolvable `sessionId` is not an error and leaves the artifact unbound. On
  `/ticket/create`, `/ticket/update`, `/ticket/comment` or `/ticket/comment/update`, more than 20
  `artifactIds`, a blank or duplicate artifact id, or an artifact already attached to another ticket
  or a comment also returns `VALIDATION_FAILED`.
- `AGENT_CHAT_NOT_FOUND` — `POST /ticket/agent-chats/repositories` named an unknown session,
  including a subagent session id; only the root Agent Chat session id is accepted.
- `AGENT_CHAT_FAILED` — `POST /ticket/agent-chats/repositories` could not run Git to resolve a
  reported directory. `VALIDATION_FAILED` on the same endpoint means a blank session id, an empty
  directory list, or a blank, relative, missing, non-directory or non-Git directory.

## Rules

- Work on one ticket at a time. An explicit batch handed to you in one first message — for example a
  multi-ticket Spawn naming several ticket ids — is worked in the same session: first move every
  listed ticket to followed, then work the tickets one at a time in the listed order, or combine
  related tickets into a single spec or change when they belong together, moving each ticket to done
  with a remark when its work is verified. When the user names several tickets without an explicit
  batch, ask which one to start with.
- Never rewrite a ticket's own text. It is the user's statement of the idea; correcting it is their
  call, not yours.
- Do not touch drafts: a draft is not ready for work, even when its title matches. Creating a draft
  ticket on the user's explicit request is the one exception; do not pick up, edit or advance a
  draft without the user asking. Close the loop with the user if a draft looks like the thing they
  meant.
- Do not move a ticket to `closed`; that is the user's judgement.
- Do not mark a ticket `done` before the work is verified. A false `done` is unrecoverable, because
  `done` is terminal. A Ticketbox Worker Session also waits for the code to be merged and the
  user's explicit agreement that the task is done before moving the ticket to `done`.
- When a verification or prototype script calls `tmux`, run it with `TMUX` and `TMUX_PANE` unset and
  `TMUX_TMPDIR` set to a private directory, in the same shell that cleans up; an opencode shell
  inside tmux inherits `TMUX` and `TMUX_PANE`, so scripts can otherwise reach the user's real sessions.
  Kill only sessions the script created; see the ticketbox repo's `doc/agents/frontend-verification.md`.
