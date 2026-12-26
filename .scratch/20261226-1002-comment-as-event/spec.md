**Status:** done

## Problem Statement

When a **Ticket** has a current **Agent Attachment**, the user can add a **Comment** to that ticket
from the UI, but the attached **Agent Chat** does not learn about it. The user has to switch to the
Agent Chat and retype the comment as a message, so an agent working on the ticket never sees the
comment the user just wrote.

## Solution

Adding a user **Comment** to a **Ticket** with a current **Agent Attachment** also sends a
**Comment Event** to that attachment's **Agent Chat** as a user message. The message names the
ticket record id and carries the comment content, plus references to the comment's **Ticket
Images** when present. The comment is saved and returned as before; the event delivery is
best-effort and runs in the background.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a comment I add to a ticket with a current Agent Attachment to be
   sent to its Agent Chat as a user message, so that the agent working on the ticket sees what I
   wrote without me retyping it.
2. As a ticketbox user, I want the event message to carry the ticket record id and the comment
   content in a fixed format, so that the agent can tell the event apart from ordinary chat
   messages and identify the ticket it refers to.
3. As a ticketbox user, I want comment images referenced in the event message by filename and
   download URL, so that the agent can fetch the images the comment carries.
4. As a ticketbox user, I want a comment with images but no text to still trigger the event, so
   that image-only feedback reaches the agent too.
5. As a ticketbox user, I want a comment added to a ticket with no current Agent Attachment to
   trigger nothing, so that unrelated tickets stay quiet.
6. As a ticketbox user, I want agent comments not to trigger an event, so that agents cannot
   create loops by commenting on a ticket.
7. As a ticketbox user, I want editing or deleting a comment not to trigger an event, so that only
   newly appended user comments reach the agent.
8. As a ticketbox user, I want my comment request to succeed and return the same response even
   when the agent cannot be reached, so that comment saving never depends on the agent service.
9. As a ticketbox user, I want the event to use the same Agent Chat send behavior as a manual user
   message, so that it queues as a user message and resumes the session consistently.
10. As a ticketbox user, I want the event delivery to use a local absolute image URL built from
    the configured server port, so that the local agent can download the comment images.
11. As a ticketbox user, I want the event to target only the ticket's own current Agent Attachment,
    so that a shared agent session used by another ticket is not mistaken for this ticket's
    attachment.
12. As a ticketbox user, I want delivery failures to be logged and not retried, so that a failed
    event does not block or duplicate comment handling.

## Implementation Decisions

- Only a successful comment append through the existing comment endpoint with **Comment Source**
  `user` triggers a **Comment Event**. Comments with source `agent`, comment edits and comment
  deletes trigger nothing.
- The trigger target is the **Ticket**'s own current **Agent Attachment**: a stored Agent Spawn
  session or, when the ticket has no spawn and is followed, the **Followed** remark session. The
  Agent Chat link alone, after the attachment clears, does not trigger an event. A ticket with no
  current Agent Attachment is a no-op.
- The event message text is exactly:

  `Event: [User added comment to ticket <ticket_id>: <comment_content>]`

  With images, the message text is exactly:

  `Event: [User added comment to ticket <ticket_id>: <comment_content> :: images: <filename> <url>, <filename2> <url2>]`

  `<ticket_id>` is the ticket record id; `<comment_content>` is the stored, trimmed comment
  content; `<filename>` is each comment **Ticket Image** filename in the comment's image order;
  `<url>` is `https://127.0.0.1:<port>/ticket/image?id=<imageId>`. An image-only comment leaves
  `<comment_content>` empty in that template.
- Delivery reuses the existing Agent Chat send path unchanged: one user message per event, with
  the server generating a unique message id prefixed `msg_`, and the existing steer-delivery and
  resume behavior. Ticket Images are referenced only through the message text; they are not
  attached as Agent Chat Images.
- The comment HTTP handler invokes the comment-event dispatcher after the append domain function
  returns the created `user` comment. The dispatcher resolves the current Agent Attachment and
  builds the event message synchronously, then starts the delivery in a goroutine. Comment
  append owns the ticket keyed lock and its database transaction, which are released before
  dispatch; no lock is held during the OpenCode prompt request.
- Dispatch is best-effort and asynchronous: the comment HTTP response is the unchanged comment
  response, is not delayed by OpenCode, and succeeds even when dispatch fails. Delivery failures
  are logged and never retried or returned to the comment caller.
- The image URL port uses the server's actual bound port when one is recorded, falling back to the
  configured server port, and then the default port `7788`. No new configuration key is
  introduced.
- A **Comment Event** term is added to the project glossary.

## Contracts

### Data

No table, column, JSON payload, index or uniqueness rule changes. Comments remain stored in the
ticket's existing comments payload with one comment row per append. A **Ticket** holds at most one
current **Agent Attachment** (its stored Agent Spawn reference or its followed remark session), and
a **Comment Event** targets that single attachment's Agent Chat session. No event row is stored,
so each successful user comment with a current attachment has exactly one send attempt and no
deduplication record exists.

### Interfaces

The existing `POST /ticket/comment` request and response are unchanged, including its validation
and failure codes. Its only new side effect is the background **Comment Event** for source `user`.

The delivered event is a user message through the existing Agent Chat send path, addressed to the
selected session, with:

| Field | Value |
|---|---|
| text | The message template in Implementation Decisions, with images in comment order |
| message id | Server-generated unique id prefixed `msg_` |
| delivery | Existing steer delivery |
| resume | Existing resume behavior |
| imageIds | None |

### Config

No new keys. Image URLs use the existing server port configuration (`MISO_SERVER_PORT` /
`server.port`, actual bound port when available, default `7788`) and the fixed local host
`127.0.0.1`. Changing the server port changes the URLs emitted in later events. OpenCode endpoint
and credentials come from the existing local OpenCode service file.

## Invariants

- Comment append remains atomic; a **Comment Event** never alters the saved comment, ticket
  fields, comment counts, read state or ticket update time.
- Only source `user` appends trigger an event; agent comments, edits and deletes never do.
- The target session is resolved from the ticket's own current Agent Attachment at append-dispatch
  time; linked tickets sharing a session never broaden the target.
- The event text format is quoted verbatim above; image entries follow the comment's stored image
  order and use the fixed local absolute URL form.
- The comment response never fails because of event dispatch, and delivery failures never cause
  a retry.

## States and failure

- No current Agent Attachment: append succeeds, no dispatch starts.
- Current Agent Attachment present: append commits, then one background send attempt starts.
- OpenCode service unavailable, session missing, upstream error or malformed response: the failure
  is logged, the attempt ends, and the comment remains saved and successful. There is no retry,
  no persisted failure record and no user-visible error on the comment endpoint.
- Comment append validation failure (blank id, empty content with no images, invalid source,
  invalid images, deleted ticket): no comment is saved and no dispatch starts.
- Rapid user comments may dispatch concurrently; no ordering guarantee between their event
  deliveries is promised.

## Boundaries

- Ticketbox database: comment append writes under the ticket keyed lock in one transaction; the
  dispatcher reads the ticket's current Agent Attachment after that commit; no lock is held during
  network delivery.
- OpenCode service: ticketbox writes one prompt per event through the existing Agent Chat send
  path, using the server-generated message id as the idempotency key; the event is best-effort,
  with no replay on failure. When the service is down, the failure is logged and the comment
  succeeds.
- Ticket Image download endpoint: ticketbox writes no image data for events; the event carries
  absolute image URLs and the agent reads the existing download endpoint. Image ownership and
  cleanup rules are unchanged.

## Testing Decisions

- Prefer the highest seam: the existing web HTTP seam for `POST /ticket/comment` with a temporary
  SQLite database and the existing fake OpenCode service installed through `HOME`'s service file.
  One seam covers the feature; no new domain seam is needed.
- Because delivery is asynchronous, the web test helper waits on the fake OpenCode prompt arrival
  with a bounded timeout instead of asserting immediately after the comment response.
- Tests assert external behavior: the comment response is unchanged, the event text/session/delivery/
  resume/message-id shape, image URL order and port, no prompt for agent-source comments, no prompt
  without a current attachment, and comment success when OpenCode is unavailable. Prior art is the
  existing web comment tests and Agent Chat send tests with the fake OpenCode service.
- Existing comment and Agent Chat send tests stay unchanged and must continue to pass.

## Required Skills

None — `AGENTS.md` already requires `miso`.

## Acceptance Criteria

- [x] A user-source comment on a ticket with a current Agent Attachment triggers exactly one
      background user message to that attachment's Agent Chat session through the existing send
      path.
- [x] The event message matches the quoted format, including inline image refs in comment order
      with `https://127.0.0.1:<port>/ticket/image?id=<imageId>` URLs.
- [x] Agent-source comments, comment edits, comment deletes and tickets without a current Agent
      Attachment trigger no event.
- [x] The comment response is unchanged and succeeds even when event delivery fails; failures are
      logged and not retried.
- [x] The glossary includes **Comment Event**, and the full test suite passes.

## Out of Scope

- Triggering events for agent comments, comment edits or comment deletes.
- Triggering events through an Agent Chat link alone after the Agent Attachment clears, or through
  other linked tickets sharing the session.
- Persisting, retrying, ordering or surfacing failed event deliveries.
- New UI, new API endpoints, new configuration keys or schema changes.
- Changing the Comment or Agent Chat send contracts beyond the background side effect described
  here.
- Altering the frozen shipped specs for comments and Agent Chat.

## Further Notes

The comments and Agent Chat shipped specs stay frozen; this spec is the change record for that
behaviour.
