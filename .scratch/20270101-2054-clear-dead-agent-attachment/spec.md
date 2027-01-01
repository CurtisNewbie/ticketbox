**Status:** done

## Problem Statement

A Ready Ticket can keep its Agent Attachment after the attached tmux window is gone, for example
when the spawned agent exits right after launch. The Ticket then hides its Spawn control, because
the Ticket already has an Agent Attachment, and a running Worker skips it, because it still carries
an Agent Attachment. The Ticket is stuck until the user moves it through another status.

## Solution

A Ready Ticket loses its Agent Attachment automatically when its tmux window no longer exists.
The Spawn control returns and the Ticket becomes claimable by a running Worker. The Ticket keeps
its Agent Chat link and conversation history.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user, I want a Ready Ticket whose spawned tmux window disappeared to lose its stale Agent
   Attachment, so that the Spawn control returns without cycling the Ticket's status.
2. As a user, I want a Ready Ticket whose spawned tmux window disappeared to become claimable by a
   running Worker, so that Work on the Ticket does not stall.
3. As a user, I want the Ticket to keep its Agent Chat link after the stale Agent Attachment clears,
   so that the previous conversation remains viewable.
4. As a user, I want a Ready Ticket with a live tmux window to keep its Agent Attachment, so that
   an active Spawn is not detached.
5. As a user, I want the Agent Attachment preserved when tmux cannot be listed, so that a tmux
   outage does not detach live agents.
6. As a user, I want a Followed Ticket's Agent Attachment untouched by this cleanup, so that Worker
   Session lifecycle rules stay in charge of Worker-attached Tickets.

## Implementation Decisions

- Extend the existing Agent Attachment liveness check instead of adding a new trigger. It already
  samples tmux windows at startup, on Agent Attachment changes, and on its periodic tick.
- A Ready Ticket's Agent Attachment clears when a successful tmux window listing does not contain
  its recorded tmux session and window id.
- Clearing an Agent Attachment uses the same effect as the existing clear on status change: clear
  the Ticket's agent spawn reference, delete the agent spawn record when no Ticket references it
  any more, and keep the Agent Chat link.
- Only Ready Tickets clear on missing windows. Agent Attachments on Followed, Draft, Closed and Done
  Tickets stay untouched by this liveness cleanup.
- When tmux listing fails or never ran, no attachment clears.
- A batch Spawn can attach several Tickets to one agent spawn record. Clearing one Ready Ticket
  keeps the shared agent spawn record when another Ticket still references it.
- After clearing, the Ticket change and Agent Attachment change are announced so the open UI
  refreshes, and the Worker wakes to consider the newly claimable Ticket.
- No HTTP payload, status transition, column or config shape changes.

## Testing Decisions

- Seam: the Agent Attachment checker's liveness check, driven with a test database and a fake tmux
  launcher. It catches: stale Ready attachments clearing, live-window retention, tmux listing
  failure retention, Followed Ticket retention, shared spawn record retention, and the kept Agent
  Chat link. It misses: real tmux processes and UI rendering.
- Tests assert observable state through existing ticket queries: Ticket entry attachment presence,
  ticket lookup and Agent Chat link.
- Prior art: existing Agent Attachment and home-chat liveness tests drive the same checker with a
  fake launcher and inspect persisted state.

## Required Skills

None — the repository's required skills already cover the change.

## Acceptance Criteria

- [x] A Ready Ticket whose Agent Attachment tmux window is missing loses its Agent Attachment on a
      successful liveness check.
- [x] The same Ticket shows no Agent Attachment, can be spawned again, and is claimable by a Worker.
- [x] The Ticket keeps its Agent Chat link after the clear.
- [x] The orphan agent spawn record is deleted when no Ticket references it; a shared record stays
      while another Ticket references it.
- [x] A Ready Ticket with a live tmux window keeps its Agent Attachment.
- [x] No attachment clears when tmux listing fails.
- [x] Followed Tickets keep their Agent Attachment when the window is missing.
- [x] Tests at the agreed seam pass; the full suite passes.
- [x] `GLOSSARY.md` states the automatic clear.

## Out of Scope

- Clearing an Agent Attachment while its tmux window still exists, including an opencode session
  that reports error or sits idle.
- Clearing Agent Attachments on Followed Tickets or Worker Session death; the Worker lifecycle owns
  those.
- Automatic retry of a failed Spawn, or recovery of the dead opencode session.
- Frontend changes; the existing Spawn control reacts to the cleared attachment.
- Changing Agent Chat link retention rules.

## Further Notes

Observed on a Ready Ticket created by a recurring Ticket: its Spawn window died right after launch,
the Agent Attachment stayed with no running window, the Spawn control stayed hidden, and a started
Worker did not claim the Ticket.

## Contracts

### Data

| Store | Field | Shape | Cardinality |
|---|---|---|---|
| Ticket | agent_spawn_id | nullable reference to one agent spawn record | zero or one per Ticket |
| Agent Spawn | record_id | primary key | one row per Spawn |
| Agent Spawn reference | Ticket.agent_spawn_id | many Tickets may reference one agent spawn record | zero or many Tickets per record |
| Agent Chat ticket link | ticket_id | primary key per Ticket | zero or one per Ticket |

No column, index or constraint changes. Clearing sets `agent_spawn_id` to null and deletes the
agent spawn row only when no Ticket references it.

### Interfaces

No HTTP request or response shape changes. Observable effects:

| Surface | Before | After clear |
|---|---|---|
| Ticket entry `agentAttachment` | object | null |
| Ticket list entry `agentChatSessionId` | session id | unchanged |
| Spawn API on the Ticket | `SPAWN_AGENT_ATTACHED` | accepted |
| Worker claim eligibility | skipped | claimable |

### Config

N/A — no new or changed configuration.

## Invariants

- A Ticket has at most one Agent Attachment.
- An Agent Attachment never clears while its recorded tmux window is live.
- An Agent Attachment never clears from a tmux listing failure.
- A Ticket keeps its latest Agent Chat link across Agent Attachment clearing.
- Only Ready Tickets lose an Agent Attachment from this liveness cleanup.

## States and failure

The Agent Attachment checker holds the check lock while it loads attached agents, samples tmux
windows, clears stale Ready attachments, and replaces its tracked running state. Clearing runs in
a transaction that nulls the Ticket reference and deletes the orphan agent spawn row; notifications
fire after commit.

- Missing window on a successful listing: clear the Ready Ticket's attachment.
- Live window: keep the attachment and report running.
- tmux unavailable or listing error: preserve all attachments; existing state stays.
- Clear transaction failure: log/return the checker error; the attachment remains for the next pass.

## Boundaries

tmux is an external process read through the existing launcher; the checker only lists windows and
never writes tmux state. Ticket state is owned by the ticket domain, which performs the atomic
clear and orphan cleanup. Agent Chat storage is read-only from this change: its ticket link stays
as is. No idempotency key is needed because clearing an already-clear Ticket is a no-op.
