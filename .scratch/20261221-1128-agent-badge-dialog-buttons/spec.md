**Status:** done

## Problem Statement

Two parts of the Ticket and Agent UI are awkward for the user:

- In the ticket list, the agent session status pill shows its state word (`Waiting`, `Working`,
  `Idle`, `Error`) beside the title, next to the separate blue `Agent` unread badge. The row is
  crowded, and the icon and tone already carry the state at a glance. The user wants the row status
  badge to show only its icon.
- In the View Ticket dialog, `Show Agent` and `Chat` sit inside the Agent Attachment block, away
  from the dialog actions. The user wants them moved next to `Close` in the footer. Also, once a
  Ticket moves to Done its Agent Attachment clears, so the View dialog loses the `Chat` button even
  though the associated Agent Chat still exists; the user wants the `Chat` button kept for the
  Ticket as long as its attached Agent Chat has not been removed.

## Solution

Ticket list rows, in both the wide ticket table and the narrow Status Groups list, render the agent
session status pill as an icon-only badge using the existing status icon, tone and waiting
highlight. Its full status word stays in the tooltip and accessible label. The blue `Agent` unread
badge, the plain `Agent Attached` fallback and the status pills on every other surface keep their
current text.

The View Ticket dialog footer places `Show Agent` and `Chat` on the right beside `Close`, in the
order `Show Agent`, `Chat`, `Close`; existing Spawn controls stay on the left and the Agent unread
badge stays in the Agent Attachment block.

Ticketbox persists a link from each non-deleted Ticket to its latest Agent Chat, independent of the
Agent Attachment lifecycle. The link survives Done, Ready and Closed, is replaced by a new Spawn or
a new followed-remark session, and is cleared on Delete. A Ticket with a link keeps its `Chat`
button in the View footer, including when Done. Linked non-deleted Tickets count as attached to the
Agent Chat on the Agents tab, so the chat cannot be removed while any linked Ticket exists; once
the link is cleared, the chat becomes detached and removable as before. Existing already-done
Tickets are not backfilled, and active attachments already present before the change gain links.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the wide ticket table status pill to show only its status icon, so that the row stays compact and the state is still readable by icon and tone.
2. As a ticketbox user, I want the narrow Status Groups rows to show the same icon-only status pill, so that both ticket list layouts match.
3. As a ticketbox user, I want the full status word (`Waiting`, `Working`, `Idle`, `Error`) in the icon-only badge tooltip and accessible label, so that the meaning is never lost to hover or assistive technology.
4. As a ticketbox user, I want the waiting icon-only badge to keep its warning tone, waiting highlight and `!` icon, the working badge its spinner, the idle badge its dot, and the error badge its `×` icon, so that the existing status language is unchanged.
5. As a ticketbox user, I want the blue `Agent` unread badge and the plain `Agent Attached` unknown-status fallback to stay as they are, so that only the known-status row pill changes.
6. As a ticketbox user, I want the Summary Bar, View dialog Agent Attachment Status, Agents tab rows and Agent Chat header to keep their icon-plus-label status pills, so that other screens stay explicit.
7. As a ticketbox user, I want `Show Agent` and `Chat` moved to the View Ticket footer on the right in the order `Show Agent`, `Chat`, `Close`, so that dialog actions sit together.
8. As a ticketbox user, I want the existing Spawn controls to stay on the left of the footer, so that Spawn keeps its place.
9. As a ticketbox user, I want the Agent unread badge to stay in the Agent Attachment block, so that the footer changes only the action buttons requested.
10. As a ticketbox user, I want `Show Agent` to keep its current visibility and disabled rules tied to the running Agent Attachment, so that it is not offered when the agent is not running.
11. As a ticketbox user, I want a Ticket with an Agent Chat to show `Chat` in the View footer even when Done, so that I can reopen the conversation after finishing the Ticket.
12. As a ticketbox user, I want the `Chat` button to open the Ticket's latest linked Agent Chat, so that I reach the conversation for that Ticket.
13. As a ticketbox user, I want a new Spawn to link every Ticket in the batch to its new Agent Chat and replace any previous link, so that each Ticket points at its latest agent conversation.
14. As a ticketbox user, I want a followed-remark `session=...` to link its Ticket to that Agent Chat, so that remark-attached agents also get a persistent Ticket link.
15. As a ticketbox user, I want the Ticket link to survive Done, Ready and Closed, so that returning or closing a Ticket does not hide its Agent Chat.
16. As a ticketbox user, I want deleting a Ticket to clear its Agent Chat link and restore to leave it cleared, so that deleted Tickets show no Chat button and the chat can become detached.
17. As a ticketbox user, I want the Agents tab attached ticket count and linked ticket list to include linked non-deleted Tickets even when Done, so that I can see which Tickets still use the chat.
18. As a ticketbox user, I want Agent Chat removal refused while any linked non-deleted Ticket exists, so that I cannot remove a chat still linked from a Ticket.
19. As a ticketbox user, I want a chat with no linked Tickets to remain removable, so that detached chats can still be tidied.
20. As a ticketbox user, I want link changes and chat removal to refresh ticket rows, the open View dialog and the Agents tab live, so that the Chat button and attached counts never go stale.
21. As a ticketbox user, I want the Agent Attachment still cleared on Done, Ready, Closed and Delete as before, so that attachment status, Show Agent and Spawn behavior are unchanged.
22. As a ticketbox user, I want the running and session status shown for an Agent Chat to keep coming from active Agent Attachments and the checker, so that a link to a done Ticket does not make a stopped agent look running.
23. As a ticketbox user, I want existing active attachments and followed remarks to gain links without a manual step, while already-done historical Tickets are not backfilled, so that current Tickets work after upgrade without inventing history.
24. As a ticketbox user, I want Chat to show the existing offline or unavailable dialog state when a linked Agent Chat's opencode session cannot be reached, so that failure behavior stays familiar.

## Implementation Decisions

- The row status pill uses a new icon-only presentation in the wide ticket table and narrow Status Groups rows only. It keeps the existing status icon, tone, waiting highlight and pill sizing, omits the visible state word, and sets the tooltip and accessible label to the full status word plus the existing agent and tmux tooltip. The standard icon-plus-label pill remains the default for every other status surface.
- The blue `Agent` unread badge, the red numbered unread Comment badge and the plain `Agent Attached` text stay unchanged. The `Agent Attached` fallback appears when the attachment is running with unknown session status; it is not a status pill.
- `Show Agent` and `Chat` move out of the Agent Attachment block into the View Ticket dialog footer. The footer shows Spawn controls on the left and `Show Agent`, `Chat`, `Close` on the right in that order. The buttons keep their existing hide/disable logic; the Agent unread badge stays in the Agent Attachment block.
- `Chat` visibility follows the Ticket's persisted Agent Chat link, not only the current Agent Attachment: it is visible when the Ticket has a non-blank linked session id and is not deleted. `Show Agent` still follows the running Agent Attachment only. `Chat` opens the linked session through the existing Agent Chat dialog flow.
- Ticketbox adds a persisted Agent Chat Ticket link: each Ticket has at most one link to an Agent Chat session id. A session may have any number of linked Tickets (a shared Spawn or several remark Tickets). The link table is owned by the ticket domain; it stores the ticket id, session id and creation time, with the ticket id unique and the session id indexed.
- Link writes are transactional with the Ticket change that causes them:
  - Recording Agent Attachments for a Spawn sets or replaces each Ticket's link to the Spawn session id.
  - Moving a Ticket to Followed with a `session=...` followed remark sets or replaces its link to that session id; a followed transition without a session token does not replace an existing link.
  - Moving to Done, Ready or Closed leaves the link unchanged while clearing the Agent Attachment as before.
  - Deleting a Ticket deletes its link; restoring does not recreate it.
- Startup migration adds the link table and backfills links for currently active Agent Attachments and followed-remark fallback sessions. Already-done Tickets have no recoverable session id and are not backfilled.
- The Agent Chat domain reads the link table as the set of non-deleted Tickets attached to each Agent Chat, so Agents tab linked ticket ids/count, detached status and `AGENT_CHAT_ATTACHED` removal refusal all include linked Tickets in any non-deleted status, including Done. Lazy Agent Chat row observation covers linked sessions so a linked session without an Agent Chat row is still listed and chat-accessible. Removing a detached Agent Chat still deletes only the ticketbox Agent Chat row and never the opencode session.
- Agent Chat running and session status stay derived from active Agent Attachments, followed-remark fallback and the checker as before; link-only Tickets do not make an Agent Chat running or provide a tmux window. `Show Agent` remains tied to the active Agent Attachment.
- Ticket list/deleted entries and the Ticket attachment response gain a string `agentChatSessionId` field carrying the linked session id, empty when none. The existing Agent Attachment projection and its `sessionId` field keep their current meaning. The frontend uses `agentChatSessionId` together with the Ticket attachment data to drive the footer `Chat` button, including for Done Tickets whose Agent Attachment is absent.
- Link creation, replacement, clearing and chat removal reuse the existing `agent-attachments-changed` and `agent-chats-changed` signals (and Ticket change signals where the Ticket row changes) so ticket rows, the open View dialog and the Agents tab refresh live. No new SSE event type is added.
- The Agent Chat glossary entry records that a Ticket keeps a link to its latest Agent Chat across Agent Attachment clearing, cleared by Delete, and that linked Tickets count as attached.
- No configuration keys, API routes or new failure codes are added.

## Testing Decisions

- Good tests assert observable behavior at existing seams: persisted domain state, HTTP envelopes and fields, removed/linked status after lifecycle moves, pure frontend view logic, and embedded markup wiring. They do not reach into private helpers or assert SQL text.
- Seam 1 — ticket domain with temporary SQLite: link set on Agent Attachment recording and followed-remark transition, latest link replacement, survival across Done/Ready/Closed, clearing on Delete and non-restoration on Restore, no backfill for already-done Tickets, Agent Chat attached ids and removal refusal following links, and Agent Chat row retention. Prior art: existing ticket Agent Chat, Agent Attachment and remark-session tests.
- Seam 2 — spawn domain with temporary SQLite and fake checker/launcher: Spawn records links for the batch; Agents tab list exposes linked Done Tickets in attached ids/count while running/session status still comes from active attachments; detached removal stays available when no links remain. Prior art: existing spawn Agent Chat lazy, attachment and close tests.
- Seam 3 — web HTTP handlers through the miso router with temporary SQLite: ticket list/deleted/attachment responses carry `agentChatSessionId` across Spawn, followed remark, Done, Ready, Closed and Delete; Remove Agent Chat returns `AGENT_CHAT_ATTACHED` while a linked non-deleted Ticket exists and succeeds once the link clears; existing SSE signals refresh the affected tickets and sessions. Prior art: existing web Agent Chat and Agent Attachment tests.
- Seam 4 — pure frontend logic and embedded markup tests in the frontend Node test suite: row status presentation omits the label for ticket list rows while other surfaces keep it; the full status word remains in accessible label/tooltip; `Chat` button visibility uses the Ticket link including Done Tickets and hides when absent or deleted; footer order and placement put `Show Agent`, `Chat`, `Close` together and keep Spawn controls left and the Agent unread badge in the Agent Attachment block. Prior art: existing agent session status, Agent Attachment and Agent Chat frontend tests.
- A browser check is not the default verification for this change; the user is asked before one is opened. The full `./scripts/check.sh` suite must pass.

## Required Skills

None — `AGENTS.md` already requires `miso`; implementation also loads `tdd`.

## Acceptance Criteria

- [x] Wide ticket table and narrow Status Groups rows show the agent session status pill as icon only with the existing icon, tone and waiting highlight; full status word remains in tooltip and accessible label.
- [x] Blue `Agent` unread badge, plain `Agent Attached` fallback, Summary Bar, View dialog Status, Agents tab rows and Agent Chat header keep their existing text.
- [x] View Ticket footer shows Spawn controls left and `Show Agent`, `Chat`, `Close` right in that order; Agent unread badge stays in the Agent Attachment block; `Show Agent` rules are unchanged.
- [x] A non-deleted Ticket with a linked Agent Chat shows `Chat` in the View footer, including when Done, and opens the linked chat; a Ticket without a link and a deleted Ticket hide it.
- [x] Persisted Agent Chat links are created on Spawn and followed `session=...` remarks, replaced by a newer attachment or session, survive Done/Ready/Closed, clear on Delete and are not restored; existing active attachments are backfilled and historical Done Tickets are not.
- [x] Agents tab attached ticket ids/count include linked non-deleted Tickets; Remove Agent Chat is refused while linked and succeeds for detached chats; Agent Chat running/status still comes from active attachments and the checker.
- [x] Ticket list/deleted/attachment HTTP responses carry `agentChatSessionId`; link changes and chat removal refresh ticket rows, open View dialog and Agents tab through existing SSE signals.
- [x] Frontend logic and embedded markup tests cover icon-only row pills, footer placement and link-driven Chat visibility; backend domain/web/spawn tests cover link lifecycle and removal gating; `./scripts/check.sh` passes.
- [x] On close-out, this ticketless spec has its criteria ticked and `**Status:** done` set and committed.

## Out of Scope

- Changing the Agent Attachment lifecycle or its clearing rules.
- Changing status pills outside ticket list rows, or dropping the `Waiting`/`Working`/`Idle`/`Error` words from tooltips or accessible labels.
- Changing the blue `Agent` unread badge, unread Comments badge, Summary Bar, Agents tab layout, Agent Chat header or Agent Chat dialog content.
- Backfilling links for already-done historical Tickets or recovering session ids from old Done remarks.
- Changing opencode sessions, tmux windows, Agent Chat messages/forms, or Remove Agent Chat behavior beyond the link-based attached set.
- Moving the Spawn controls or the Agent unread badge into a different block.
- New API routes, configuration keys or SSE event types.

## Further Notes

- The user chose icon-only status pills for ticket list rows only, persisted Ticket↔Agent Chat links, linked Tickets counting as attached on the Agents tab, and footer order `Show Agent`, `Chat`, `Close`.
- This change supersedes the row status label display and the Agents tab attached-ticket definition from the shipped Agent Session Status and Agent Communication specs; those shipped specs stay frozen and untouched. This change gets its own record.
