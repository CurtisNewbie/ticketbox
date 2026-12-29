**Status:** done

## Problem Statement

A ticket that is Ready, or Followed, cannot go back to Draft. When the user decides the approach
still needs work or the ticket should leave the queue, the only routes back to Draft are closing it
first, which loses the meaning of a Ready ticket, or being stuck with an agent-followed ticket. The
user wants to move a Ready or Followed ticket back to Draft directly.

## Solution

Allow two new status transitions: `ready → draft` and `followed → draft`. Every existing transition
stays as it is. Entering Draft clears any Agent Attachment on the ticket, rejects a remark, keeps
the followed remark, and leaves the ticket editable as a Draft. The ticket dialog already builds its
status choices from the ticket's `nextStatuses`, so Draft appears for Ready and Followed tickets
without a new control.

## Repos

- ticketbox — base `main`

## User Stories

1. As the ticket box owner, I want to move a Ready ticket back to Draft, so that I can rework an
   approach that is no longer settled or take it out of the ready queue.
2. As the ticket box owner, I want to move a Followed ticket back to Draft, so that a ticket taken by
   an agent can return to drafting instead of only returning to Ready or closing.
3. As the ticket box owner, I want the ticket dialog's status select to offer Draft on Ready and
   Followed tickets, so that the new move is reachable through the existing UI.
4. As the ticket box owner, I want choosing Draft to confirm without a Remark box, so that a move to
   Draft behaves like the other targets that take no remark.
5. As the ticket box owner, I want a Draft ticket to be editable after the move, so that I can change
   its title, home or description as a draft.
6. As the ticket box owner, I want a Followed ticket to stay field-frozen until the move completes,
   so that the existing freeze rule is unchanged.
7. As the ticket box owner, I want all existing transitions to stay legal, so that the lifecycle's
   forward path and the closed-reopen path do not regress.
8. As the ticket box owner, I want `ready → done` and every other previously illegal pair to stay
   rejected, so that the new moves do not open unrelated transitions.
9. As the ticket box owner, I want a non-empty remark sent with a move to Draft to be rejected as
   `VALIDATION_FAILED`, so that remarks stay limited to moves into Followed and Done.
10. As the ticket box owner, I want the followed remark kept when a Followed ticket moves to Draft,
    so that the note about the earlier agent work is not lost.
11. As the ticket box owner, I want a Ready ticket's Agent Attachment cleared when it moves to Draft,
    so that an agent is not left attached to a ticket that is no longer ready or followed.
12. As the ticket box owner, I want a Followed ticket's Agent Attachment cleared when it moves to
    Draft, so that entering Draft has the same detachment behaviour as entering Ready, Done or
    Closed.
13. As the ticket box owner, I want the orphaned Agent Spawn row removed when the attachment clears,
    so that the attachment cleanup matches its existing behaviour.
14. As the ticket box owner, I want the Agent Chat link to survive the move to Draft, so that chat
    history remains reachable the way existing link rules keep it across Done, Ready and Closed.
15. As the ticket box owner, I want the updated ticket entry returned by the status endpoint to say
    `draft` with Draft's next statuses, so that clients refresh the changed row immediately.
16. As an API client, I want `nextStatuses` on a Ready ticket to be `[followed, draft, closed]`, so
    that the UI and clients see the new legal target.
17. As an API client, I want `nextStatuses` on a Followed ticket to be
    `[done, ready, draft, closed]`, so that forward, back and quit moves stay in their established
    order.
18. As an API client, I want Draft, Done and Closed `nextStatuses` unchanged, so that no other
    status gains or loses a target.
19. As the ticket box owner, I want a Followed ticket whose worker session is active to end that
    worker session on the next cycle after moving to Draft, so that the worker lifecycle's existing
    non-followed handling applies.
20. As the ticket box owner, I want the ticket list ordering unchanged, so that Draft tickets still
    appear after Ready and Followed and before Done and Closed.
21. As the ticket box owner, I want the status definitions and their labels, creatable and remark
    flags unchanged, so that creating tickets and choosing statuses behave as before.
22. As the ticket box owner, I want the ticketbox agent skill and glossary to describe the two new
    moves, so that agents and readers see the current lifecycle.
23. As the ticket box owner, I want the shipped specs left untouched, so that reviewed history stays
    as it was.

## Implementation Decisions

- The status table remains the single place each status's label, creatable/editable/remark/default
  flags and legal targets are stated. Ready's legal targets become `[followed, draft, closed]`;
  Followed's become `[done, ready, draft, closed]`. Draft, Done and Closed targets stay unchanged.
  The order is forward target, back targets, quit target, matching the existing convention.
- Status option flags are unchanged: Draft is creatable and not remark-taking; Ready is creatable,
  default and not remark-taking; Followed and Done are remark-taking; Done has no targets; Closed
  only reopens to Draft.
- Generalize the existing Agent Attachment clearing mechanism that today triggers when a status move
  targets Done, Ready or Closed so it also triggers when the target is Draft. It clears the ticket's
  stored agent spawn reference, deletes an orphaned spawn row, and emits the existing attachment and
  chat change notifications. The linked Agent Chat link survives per the existing link rules.
- Extend the existing cleared-attachment linked Agent Chat grouping (the set the Agent Chat
  session-status tracker reads) so it includes Draft alongside Done, Ready and Closed, matching the
  clearing targets. No spawn or worker lifecycle code changes.
- Remark rules are unchanged: only targets flagged as remark-taking accept a non-empty remark, and a
  non-empty remark on `ready → draft` or `followed → draft` is `VALIDATION_FAILED` before the ticket
  lookup. Only moves into Followed and Done write remark columns, so `followed_remark` survives
  `followed → draft` and `ready → draft`.
- No schema change, no new endpoint, no request or response field change, and no handler annotation
  or generated API documentation change. Existing tables, models and migrations stay as they are.
- No frontend source change is planned. The ticket dialog builds the status select from the current
  status plus `nextStatuses` and decides whether to show the remark box from the status definitions;
  adding Draft to `nextStatuses` makes Draft appear for Ready and Followed and opens the confirmation
  without a remark box. No quick Draft button is added.
- Ticket listing, ranking and filtering are unchanged; a ticket in Draft is ordered by the existing
  Draft rank. Worker lifecycle code is unchanged: a worker seeing its ticket in a status other than
  Followed or Done already closes and finishes the session.
- Documentation updates outside the record: the ticketbox agent skill's lifecycle bullets now state
  that Ready may return to Draft and Followed may return to Ready or Draft; `GLOSSARY.md`'s Followed
  definition adds Draft among the states it may return to. Shipped specs under `.scratch/` are not
  edited.
- Orchestration ownership: the ticket domain's transition function owns target/remark validation,
  the per-ticket lock, the load, the changeable and legal-target checks, the transactional status and
  attachment update, and the post-commit notifications, in the existing order. The HTTP handler
  stays thin and decodes, calls the domain, and returns the entry. There is no cache layer.

## Contracts

### Data

No schema change. A Ticket row is addressed by its unique record id (one row per id). Its `status`
holds one of the five status values. `agent_spawn_id` is nullable and names at most one Agent Spawn
row for that ticket, while one Agent Spawn row may be referenced by many tickets and is deleted when
no ticket references it. `followed_remark` and `done_remark` are non-null strings defaulting empty;
each ticket holds at most one of each.

### Interfaces

- Ticket list and status responses: `nextStatuses` is Ready `[followed, draft, closed]`, Followed
  `[done, ready, draft, closed]`, Draft `[ready, closed]`, Done `[]`, Closed `[draft]`. `editable`
  stays true for Draft and Ready, false for Followed, Done and Closed (and deleted).
- Status options: unchanged value, label, creatable, remark and default flags for all five statuses.
- `POST /ticket/status` with `{id, status, remark}`: target `draft` is now legal from `ready` and
  `followed`. Success returns the updated entry with status `draft`, Draft's `nextStatuses`, and an
  advanced `updatedAt`. Failure codes are unchanged: `VALIDATION_FAILED` for an unknown status or a
  non-empty remark whose target does not take one; `TICKET_NOT_FOUND` for an unknown id;
  `TICKET_READ_ONLY` for a Done, Closed (except reopen to Draft) or deleted ticket;
  `INVALID_TRANSITION` for a known target the current status may not move to.

### Config

N/A — no configuration key changes.

## Invariants

- The status table is the only statement of labels, flags, remark capability and legal targets.
- Transition validation order is preserved: unknown status and remark-target validation run before
  the lookup; then the per-ticket lock is taken; then the ticket loads, is checked changeable, and is
  checked against its legal targets; the status and clear-attachment update then runs in one
  transaction, followed by the existing change notifications after commit.
- Any status move whose target is Done, Ready, Closed or Draft clears the ticket's Agent Attachment
  through the existing clearing mechanism; the linked Agent Chat link survives as before and the
  cleared-attachment linked Agent Chat grouping includes Draft.
- Remark columns are written only by moves into Followed or Done; `followed_remark` survives every
  other move.
- Draft and Ready are editable; Followed, Done and Closed are read-only; Done is terminal; Closed
  only reopens to Draft; deleted tickets are read-only.
- Ticket list ordering and paging rules are unchanged.
- The worker service treats a ticket whose status is neither Followed nor Done as no longer its
  active work and closes/finishes the session, as it does today.

## States and failure

Status set: `draft`, `ready`, `followed`, `done`, `closed`. Legal transitions:
`draft → ready`, `draft → closed`, `ready → followed`, `ready → draft`, `ready → closed`,
`followed → done`, `followed → ready`, `followed → draft`, `followed → closed`, `closed → draft`.
`done` is terminal. All other pairs fail with `INVALID_TRANSITION` when the ticket is changeable, or
`TICKET_READ_ONLY` when it is Done, Closed (other than reopen to Draft) or deleted. Moves are atomic:
a failed validation or update changes neither status nor attachment, and attachment cleanup runs in
the same transaction as the status write. Notifications happen once after a successful commit.

## Boundaries

No external system is added or changed. SQLite stores the ticket, spawn and link rows. The worker
service reads ticket status and reacts on its existing cycle; it is not asked to do anything on the
status write. Existing attachment and chat change events remain the only outbound signals.

## Testing Decisions

Good tests cross a public seam, assert observable behaviour from the contract above and use literal
expected values. They must not reach into private state or query the database to verify behaviour
where the returned entry or endpoint response already states it.

Pre-agreed seams:

1. **Ticket domain status service** — existing high seam against a temporary SQLite database; catches
   the new legal moves, `nextStatuses` order, remark rejection and retention, attachment clearing with
   orphan spawn removal, and updated entry; misses HTTP serialization and UI rendering. Prior art:
   existing status transition, remark and agent attachment tests.
2. **Web HTTP status handlers** — `/ticket/status`, `/ticket/create` and ticket entries through the
   router test harness; catches response payload `nextStatuses`, status moves and error codes; misses
   domain-level attachment and UI rendering. Prior art: existing ticket web handler tests.

No new frontend logic seam: the frontend source does not change; the existing embedded script checks
and frontend logic tests still run.

## Required Skills

None — `AGENTS.md` already requires `miso`.

## Acceptance Criteria

- [x] `POST /ticket/status` moves a Ready ticket to Draft and a Followed ticket to Draft, returning
      the updated entry with status `draft`, Draft's next statuses and an advanced `updatedAt`.
- [x] Ready `nextStatuses` is `[followed, draft, closed]`; Followed is
      `[done, ready, draft, closed]`; Draft `[ready, closed]`; Done `[]`; Closed `[draft]`.
- [x] The ticket dialog status select offers Draft for Ready and Followed tickets, confirms without a
      remark box, and moves the ticket.
- [x] A non-empty remark on `ready → draft` or `followed → draft` returns `VALIDATION_FAILED` and
      leaves the ticket unchanged; an empty or whitespace remark is accepted.
- [x] Moving a ticket with an Agent Attachment into Draft clears the attachment and orphan spawn row,
      emits the existing change notifications, keeps the linked Agent Chat link, and includes Draft
      in the cleared-attachment linked Agent Chat grouping.
- [x] `followed_remark` is kept through `followed → draft` and `ready → draft`.
- [x] Every existing legal transition still succeeds, and previously illegal pairs remain rejected
      with the existing error codes; Done and Closed read-only rules are unchanged.
- [x] A ticket moved to Draft is editable, with title, home and description unchanged.
- [x] The ticketbox agent skill lifecycle and `GLOSSARY.md` Followed definition reflect the new moves;
      shipped specs stay untouched.
- [x] The repository checks and full test suite pass in the integration worktree.

## Out of Scope

- Any other new transition, including reversing Done, reopening Closed to Ready/Followed, or moving
  Draft to Followed.
- Remarks on moves to Draft.
- A quick Draft button in the ticket dialog.
- Schema, model, endpoint, request/response field, config or generated API documentation changes.
- Worker lifecycle changes beyond the existing non-followed handling.
- Editing shipped specs under `.scratch/`.

## Further Notes

This change targets behaviour covered by the shipped specs for the ticket lifecycle and followed
status. Those specs stay as reviewed; this change records its own ticketless spec in a new directory.
