# ticketbox

A local ticket box: it keeps ideas that already have a decided way of being worked on, so they are
not forgotten.

## Language

**Ticket**:
An idea together with the approach already decided for working on it.
_Avoid_: Note, card, task, issue

**Comment**:
A note attached to a **Ticket** through the API or the UI, carrying its time, content, **Comment
Source** and optional **Ticket Images**. Comments appear newest first. The user can edit or delete
any comment from the UI; an edited comment keeps its original time and records its edit time.
_Avoid_: Remark, Note, Log entry

**Comment Source**:
Who created a **Comment**: `agent` for comments added through the API, `user` for comments added in
the UI. Editing a comment keeps its source.
_Avoid_: Author, Poster

**Comment Event**:
A user message delivered to a **Ticket**'s current **Agent Attachment** when the user appends a
**Comment**, carrying the ticket's record id, the comment content and references to the comment's
**Ticket Images**.
_Avoid_: Comment notification, comment trigger, event hook

**Ticket box**:
The collection of all non-deleted **Tickets**, browsed through the list or the deleted view.
_Avoid_: Backlog, board, tracker

**Status**:
The lifecycle state of a **Ticket**: draft, ready, followed, done, or closed.
_Avoid_: State, phase, stage

**Draft**:
A **Ticket** whose approach is still being worked out and whose work has not started.
_Avoid_: New, open, pending

**Ready**:
A **Ticket** whose approach is decided and whose work may start.
_Avoid_: Planned, approved

**Followed**:
A **Ticket** an agent has taken up, or a **Recurring Ticket** whose **Recurrence** is active. Its
fields are frozen while it is followed; an ordinary ticket may finish to done, return to ready or
draft, or close; a **Recurring Ticket** returns to draft or closes.
_Avoid_: In progress, claimed, taken

**Recurring Ticket**:
A **Ticket** that acts as a template for a **Recurrence**. Its **Status** is draft (being configured,
no schedule runs), followed (the **Recurrence** is active and spawns **Ready** tickets) or closed
(stopped); a deleted one is stopped too. Restoring one returns it to draft. Each spawned ticket
copies its title, home, description and **Ticket Images** and starts with no **Recurrence** and no
**Previous Ticket**.
_Avoid_: Recurring task, template ticket, cron ticket

**Recurrence**:
The schedule of a **Recurring Ticket**: a preset (daily, weekly or monthly), the repeat day the
preset needs (weekday for weekly, day of month for monthly) and the time-of-day
**Recurrence Window**.
_Avoid_: Schedule, rule, cron

**Recurrence Window**:
The start and end time of day (`HH:MM`–`HH:MM`) in which a **Recurrence** spawns its next
**Ready** ticket, on the repeat day the preset selects. A **Recurrence** spawns at most one ticket
per window; a window that ends without spawning is skipped and the window advances by the preset
period until it reaches the current time or a future time.
_Avoid_: Slot, period, due time

**Follow-Up Ticket**:
A **Ticket** created from another **Ticket**'s View dialog, referencing that earlier ticket as its
**Previous Ticket**. A ticket may have many **Follow-Up Tickets**; a **Follow-Up Ticket** may itself
have **Follow-Up Tickets**.
_Avoid_: Child ticket, Sub-ticket, Linked ticket

**Previous Ticket**:
The **Ticket** a **Follow-Up Ticket** references. Only its record id is stored on the **Follow-Up
Ticket**; its details are not copied into the follow-up ticket.
_Avoid_: Parent ticket, Original ticket, Source ticket

**Done**:
A **Ticket** whose work is finished. Terminal: no **Status** leaves it.
_Avoid_: Complete, closed, resolved

**Closed**:
A **Ticket** deliberately not done. Not terminal: it may reopen to draft.
_Avoid_: Cancelled, rejected, archived, deleted

**Home**:
The place where work on a **Ticket** starts, written as free text — usually the repository or
repositories to begin with.
_Avoid_: Project, repo, location, target

**Home Option**:
A curated, selectable **Home** value saved to speed **Ticket** entry, optionally carrying the
absolute path where work starts and an extra prompt used by **Spawn** and the first message of a
ticketless **Agent Chat**. Starting a ticketless **Agent Chat** needs the Home Option's absolute
path, and its first message includes the trimmed extra prompt between the builtin Ticketbox prompt
and the user's text. **Home** stays
free text; a Home Option never constrains or rewrites **Tickets**. Deleting a Home Option hides it
permanently and is not the reversible **Delete** used for **Tickets**.
_Avoid_: Saved home, frequent home, repo option

**Worker**:
The per-Home automatic Ticket worker. One Worker exists per active **Home Option**; while started it
keeps up to the Home Option's `maxWorkers` (1 to 10, default 1) unfinished **Worker Sessions**,
claiming that Home's **Ready** **Tickets** into free slots in **Prioritized**-then-oldest order with at
most one unfinished **Worker Session** per **Ticket**. A **Worker** can be stopped to claim no new
**Tickets** and let all active **Worker Sessions** drain, and it stays stopped when they end.
Single-worker Homes keep the existing path behavior; multi-worker Homes require a Git worktree root
and launch each **Ticket** in its own **Ticket worktree**.
_Avoid_: Bot, Auto Agent, Auto Worker, dispatcher

**Prioritized**:
A binary attribute of a **Ticket** that makes its **Home**'s **Worker** claim it before non-prioritized **Ready** **Tickets**, while each group keeps oldest-first order. The user sets it while the **Ticket** is editable and it persists through **Status** changes; it does not change **Spawn** or the ticket list page order.
_Avoid_: Pinned, starred, urgent, high priority

**Worker Session**:
One opencode session and tmux window a **Worker** starts for one **Ticket**. It runs the worker prompt, ends through the session finish API or when the **Ticket** leaves **Followed**, and remains viewable as an **Agent Chat** marked as worker-created.
_Avoid_: Bot session, Worker run, Worker chat

**Ticket worktree**:
A sibling Git worktree `<home parent>/<home base>-worker-<last 8 ticket id>` on branch
`ticket-<last 8 ticket id>` created from the **Home Option** path's current `HEAD` when a **Worker**
with `maxWorkers` greater than 1 claims a **Ticket**. A **Worker** never deletes a **Ticket
worktree** or its branch automatically.
_Avoid_: Worker checkout, per-ticket checkout, concurrent worktree

**Spawn**:
Starting an agent on one or more **Ready** **Tickets** in a new window of the most recently active tmux
session — or rejecting the request when no tmux session exists — at the matching Home Option's absolute
path, with that Home Option's extra prompt and each ticket's id and title in the agent's first message.
The first message also asks the agent to rename its opencode session to a title it derives from the
ticket content. Only `opencode` is a supported agent for now. One agent session and window target one
**Home**; selected tickets span multiple Homes through **Spawn Batch** (one session per **Home**) and
**Spawn Each** (one session per **Ticket**).
Spawn does not change any ticket's **Status**; the spawned agent moves each ticket to **Followed**
and later **Done**.
_Avoid_: Launch, start agent, run ticket

**Spawn Batch**:
A **Spawn** action that groups the selected **Ready** **Tickets** by **Home** and starts one agent
session per Home, with each Home's tickets worked together in the listed order.
_Avoid_: Bulk spawn

**Spawn Each**:
A **Spawn** action that starts one agent session per selected **Ready** **Ticket**, each with the
single-ticket prompt and window name.
_Avoid_: Individual spawn, per-ticket spawn

**Spawn Selection**:
The set of **Ready** **Tickets** checked in the ticket list for **Spawn** actions. It keeps tickets
selected across pages and refreshes while the active filters and tab stay unchanged, and clears on a
filter change, tab switch, manual clear, or successful **Spawn**.
_Avoid_: Cross-page checkboxes, selection set

**Agent Attachment**:
The record of the agent, tmux session and window created for a **Ticket** by its latest **Spawn**.
A **Ticket** has at most one Agent Attachment; it is replaced by a later Spawn and cleared when the
**Ticket** moves to **Done**, returns to **Ready**, is **Closed**, is **Deleted**, or, while
**Ready**, when its tmux window no longer exists.
_Avoid_: Agent link, spawn record, agent session

**Agent Chat**:
The user-facing conversation with one opencode agent session, carrying its text messages,
**Agent Chat Images**, and pending **Question Forms**. An agent session has at most one
Agent Chat; it stays listed after its **Agent Attachment** clears until the user removes it. A
**Ticket** keeps a link to its latest **Agent Chat** across **Agent Attachment** clearing; the link
clears when the **Ticket** is **Deleted**, and a linked non-deleted **Ticket** counts as attached to
the **Agent Chat**. A ticketless Agent Chat started for a **Home Option** records that Home's name
and stays attached to its Home while its tmux window exists; closing or losing the tmux window
detaches it. A chat with an attached **Ticket** or an existing tmux window cannot be removed. A chat created by a **Worker Session** is marked as worker-created and stays listed in **Agents** after that session finishes; its **Worker Session** stays in the **Workers** tab's session history.
_Avoid_: Agent link, chat session, agent log

**Unknown Session**:
A root opencode session with no **Agent Chat** in the Ticket box and not referenced by a current
**Agent Attachment**, ticket chat link or followed remark. The Agents page's Discover dialog lists
**Unknown Sessions** so the user can attach one as an **Agent Chat**.
_Avoid_: Unattached session, external session, orphan session

**Subagent**:
An opencode session descended from an **Agent Chat**'s root session at any depth. A running
Subagent is one opencode reports as active; a waiting, idle, failed or finished Subagent is not
running.
_Avoid_: Child agent, helper agent, nested session

**Agent Chat Image**:
An image attached to an **Agent Chat** message, sent to the opencode agent with that message. The
ticket box does not store it; it shows a thumbnail of each image opencode holds on a user message
below that message, in order, for both sent and **Queued Message** user messages. A message names
zero to 20 Agent Chat Images in order through `imageIds` and may carry **Image Placeholder** tokens
in its text naming them. A user message whose text carries `[image1]` keeps showing that placeholder
text in history; an empty-text user message that carried images keeps showing `Images sent`, with
the previews below it. The message history response carries the `maxImages` cap.
_Avoid_: Attachment, Ticket Image, Photo, Screenshot

**Agent Chat Draft**:
The unsent composer text and staged **Agent Chat Images** kept in the browser for an **Agent Chat**
or a ticketless New Chat **Home**, restored when that chat or Home reopens and cleared when sent,
exited or emptied.
_Avoid_: Unsent message, Queued Message, Ticket Draft

**Stop**:
An action in **Agent Chat** that interrupts the running opencode turn of the chat's root session and
its active **Subagents**, without closing the tmux window, cancelling **Queued Messages** or
clearing the composer.
_Avoid_: Cancel, abort, kill

**Permission Request**:
An opencode agent request for approval of an action in an **Agent Chat**, shown as a pending card
with Allow once, Always and Deny until answered. A pending **Permission Request** keeps the chat
waiting and marks it unread when it arrives.
_Avoid_: Permission prompt, approval dialog, permission form

**Agent Chat Response Image**:
An image the opencode agent presents in an assistant message of an **Agent Chat**, either as a
tool-result file attachment or as a workspace markdown image or link. The ticket box does not store
it; it extracts accepted local links while mapping the message, removes accepted link markdown from
the displayed text, and shows a thumbnail row below the assistant response in order, capped at 20
per message. Only files inside the opencode session workspace are accepted; rejected or unreadable
links stay ordinary markdown.
_Avoid_: Assistant image, tool image, Agent Chat Image

**Agent Chat Local File Preview**:
A viewing of a local markdown or HTML file linked from an **Agent Chat** assistant message, accepted only when the target is a regular file of at most 10 MiB with a markdown or HTML extension inside the opencode session workspace. The markdown link stays in the message text; clicking it opens the shared full-screen preview overlay, which renders markdown with the sanitized renderer and HTML in a sandboxed opaque origin without network access. The ticket box stores no copy and re-reads the file on demand; previews are available to **Local access** and **Remote access** with a **Remote Session**.
_Avoid_: Local file attachment, workspace preview, linked prototype

**Branch Diff**:
A mode of the Diff page that compares two locally selected branches of a repository associated
with an **Agent Chat**. The other mode is the normal opencode session diff.
_Avoid_: Branch comparison, git mode

**Current Repository**:
The Git repository automatically associated with an **Agent Chat** for **Branch Diff**: the chat's
Home repository resolved from its own Home or attached tickets' Home, or the opencode session's
location directory when no Home resolves to Git. Listed first, without any report.
_Avoid_: Default repo, home repo only, active repo

**Reported Repository**:
A Git repository an **Agent Chat**'s agent reports to the Ticket box so **Branch Diff** can list it.
Reported repositories are additive and deduplicated by repository, after the **Current Repository**.
_Avoid_: Touched repo, extra repo, worktree

**Queued Message**:
A user message in **Agent Chat** that its opencode session has accepted but not yet delivered to its agent. It appears in chat history as a user message marked `QUEUED` instead of a timestamp until delivered, then becomes a normal user message in history.
_Avoid_: Pending message, inbox item, unsent message

**Question Form**:
A question from an opencode agent's question tool, shown inside its **Agent Chat**. A pending
**Question Form** waits for the user to answer or dismiss it; a settled one stays in the chat as a
read-only record of the question and its answer or dismissal.
_Avoid_: Question dialog, question prompt, form

**Prototype Hint**:
An automatic line appended by the ticket box to one user prompt in an **Agent Chat**, pointing the
agent to the ticketbox skill for prototyping. It is a `Hint` when the user's own message matches a
prototyping keyword, and a `Suggestion` when the agent's message or **Question Form** matched and
the user replied. An **Agent Chat** receives at most one **Prototype Hint** in its lifetime.
_Avoid_: Prototype prompt, prototype reminder, hint message

**Compaction**:
An opencode session summary recorded when the user runs `/compact`; shown in its **Agent Chat** as a
read-only card with the summary.
_Avoid_: Compact card, summary message, compressed chat

**Loaded Skills**:
The skill ids an **Agent Chat**'s primary agent has loaded through completed skill tool calls since
the last **Compaction**, shown as a `Skills: id, id` line under the desktop composer. The server
derives and persists the list per **Agent Chat** with a message watermark and the active revert
boundary, so it survives chat close, app restart, detach/attach and later attach catch-up; loaded
messages from older transcript pages count. Repeated loads keep first-loaded order; a **Compaction**
clears the list; revert-hidden messages do not count; it is hidden when empty or in the narrow
layout.
_Avoid_: Active skills, skill list, skills bar

**Command**:
A message in **Agent Chat** whose leading token starts with `/` and is optionally followed by
arguments; it invokes an action instead of being sent to the agent as plain prompt text. `/compact`
is the **Compaction** command; `/undo` and `/redo` are the local **Revert** commands; `/models` is
the local **Model Picker** command and `/models <text>` opens it with `<text>` as the initial search;
other commands are the opencode session's registered commands. A message carrying an **Agent Chat
Image** is sent as plain prompt text even when its leading token starts with `/`.
_Avoid_: Slash command, action

**Model Picker**:
A card inside an **Agent Chat**, opened by the `/models` **Command**, listing the available models
grouped by provider with a search field and the current model marked. Choosing a model switches the
model used by that session's later turns; cancelling leaves the model unchanged.
_Avoid_: Model dialog, model selector, model list

**Revert**:
An active opencode session revert in **Agent Chat** with a boundary at a user message. Messages at
and after the boundary stay hidden and a revert card at the boundary shows the reverted message
count and file changes. `/undo` stages a revert at the latest qualifying user message or moves an
active boundary earlier; `/redo` moves an active boundary to the next user message or clears it.
Sending later prompt or **Command** activity commits the revert.
_Avoid_: Undo state, rollback, restore point

**Exit**:
A message in **Agent Chat** whose trimmed text is `exit` (case-insensitive) and which carries no
**Agent Chat Images**. When the chat has a closable tmux window, sending it closes that window and
leaves the chat instead of sending the message to the agent; on desktop split view it switches to
the first other listed **Agent Chat** when one exists, otherwise the Agents table appears. Otherwise
nothing is sent or closed.
_Avoid_: Exit command, quit

**Delete**:
Flagging a **Ticket** so it leaves the list while its row and **Status** stay. Reversible.
_Avoid_: Remove, archive, trash

**Restore**:
Clearing a **Ticket**'s delete flag, returning it to the list with the **Status** it had.
_Avoid_: Recover, undelete, unarchive

**Unsaved edit**:
Unsaved changes to a **Ticket**, either a new ticket being composed or edits to an existing ticket,
kept in the browser and mirrored to the server.
_Avoid_: Draft, autosave, backup

**Ticket Image**:
An image attached to a **Ticket**'s description or to a **Comment**, stored in the ticket box and
returned with its owner's metadata. Description images can be added or removed while the ticket's
fields are editable; a comment's images can be changed while that comment is edited.
_Avoid_: Attachment, Photo, Screenshot, Picture

**Image Placeholder**:
A token in a **Ticket**'s description naming a **Ticket Image**, or in an **Agent Chat** message
naming an **Agent Chat Image**, by its 1-based order, written `[image1]`, `[image2]`, and so on.
_Avoid_: Image marker, image reference, image slot

**Image Preview**:
A centered overlay opened from an image thumbnail, showing the selected image and, when its
thumbnail row has several images, a counter and Previous/Next navigation through that row in order.
Navigation stops at the row's first and last image and never crosses into another row or message.
_Avoid_: Lightbox, image modal, fullscreen viewer

**Local access**:
A request to the single HTTPS listener of the Ticket box server whose TCP peer is loopback. It needs no
credentials.
_Avoid_: Localhost mode, trusted access, local login

**Remote access**:
A request to the single HTTPS listener of the Ticket box server whose TCP peer is not loopback. It
needs a **Remote Session**, except for the **One-time Link** exchange that creates one.
_Avoid_: Mobile access, external access, public access

**One-time Link**:
A single-use URL that the local Remote tab renders as a QR code and that expires after two minutes.
Opening it creates a **Remote Session** and invalidates the link.
_Avoid_: Invite link, magic link, login URL, token URL

**Remote Session**:
A 24-hour authenticated session for **Remote access**, carried by a Secure, HttpOnly cookie and revocable
from the local Remote tab or by signing out on the remote device.
_Avoid_: Login, device login, login token, remote key

**Remote access switch**:
The local-only setting that enables **Remote access**; off by default, and while off only **Local
access** is accepted, with all **Remote Sessions** revoked and the active **One-time Link**
invalidated.
_Avoid_: Remote toggle, LAN mode, bind switch
