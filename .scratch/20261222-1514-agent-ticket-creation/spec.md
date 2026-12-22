**Status:** done

## Problem Statement

The ticketbox agent skill teaches an agent to read tickets, take one into followed, finish it into
done, hand a bad one back to ready and append comments. It also says the user creates tickets and
that `/ticket/create` belongs to the user's side of the box. When the user discusses an idea with
the agent that is too big for one run — something to split into several tickets, each referencing
source docs to read — or an idea the user has not yet decided when to do, the agent cannot record
it. The user has to leave the agent, create each ticket by hand, and copy the context back.

## Solution

The ticketbox agent skill gains a dedicated section for creating draft tickets on the user's
explicit request. It is outside the numbered pick-up workflow. On request, the agent calls
`POST /ticket/create` immediately for each ticket with `title`, `home`, `description` and
`status` set to `draft`, using text only and no images. When unsure about `home`, the agent lists
the active Home Option names with `GET /home-option/list` and asks the user which one to use. The
agent reports the created ticket id or ids. The user reviews the draft tickets in ticketbox,
confirms them, edits them if needed, and moves them from draft to ready. Existing statements in
the skill that contradict agent creation are revised so the skill reads consistently.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want to ask the agent to record an undecided idea as a draft ticket, so
   that the idea is not lost while I decide when to work on it.
2. As a ticketbox user with a large idea to split, I want the agent to create one draft ticket
   per part, so that each ticket can later be picked up on its own.
3. As a ticketbox user splitting an idea, I want each created ticket's description to reference
   the source docs or specs to read, so that the next agent has the context it needs.
4. As a ticketbox user, I want agent-created tickets to start in draft, so that they do not enter
   the ready queue until I confirm them.
5. As a ticketbox user, I want to review, edit and move an agent-created draft to ready inside
   ticketbox, so that the final wording and timing stay mine.
6. As a ticketbox user, I want the agent to create tickets only when I explicitly ask, so that it
   never fills the box with tickets during normal pick-up or implementation work.
7. As a ticketbox user, I want the agent to show me the existing Home Option names and ask when
   it is unsure which home to use, so that created tickets land under a consistent home.
8. As a ticketbox user, I want agent-created tickets to be text only, with no image handling, so
   that the workflow stays simple and matches the request.
9. As a ticketbox user, I want each created ticket's id reported back to me, so that I can find
   and review the drafts immediately.
10. As a ticketbox user, I want the skill to stay silent about changing, deleting or restoring
    tickets by the agent, so that those actions remain mine.
11. As an agent reading the skill, I want the create endpoint, its request fields, required
    fields and constraints stated plainly, so that a create call succeeds on the first attempt.
12. As an agent reading the skill, I want the failure behavior and response id documented, so I
    can report errors accurately and tell the user which drafts were created.
13. As an agent reading the skill, I want the existing rules to agree with ticket creation, so
    that creating a draft on explicit request does not conflict with the rule against touching
    drafts.
14. As a maintainer, I want the skill to mention the create and Home Option list endpoints in its
    endpoint reference, so that the document stays a reliable index of the API the agent may use.

## Implementation Decisions

- Only the ticketbox agent skill document changes. No Go, frontend, database, API or config
  behavior changes.
- Add a dedicated section outside the numbered pick-up workflow (steps 1–6), placed before the
  Core endpoints reference, instructing the agent to create draft tickets for the user when
  explicitly asked.
- Trigger: only an explicit user request to record or create ticket(s). Examples are splitting a
  discussed idea into several tickets and recording an undecided idea for later. The agent does not
  create tickets proactively while picking up, following or finishing tickets.
- On an explicit request, the agent creates the draft ticket(s) immediately without first
  confirming the wording in chat. It calls `POST /ticket/create` once per ticket, in the order the
  user asked for, and reports the created ticket id or ids.
- The ticket is always created with `status` set to `draft`. The user confirms the content and
  moves the ticket from draft to ready in ticketbox; the agent does not make that transition as
  part of creation.
- Request fields the skill documents for agent creation, and only these:
  - `title`: required, non-empty after trimming, at most 512 characters.
  - `home`: required, non-empty after trimming, at most 512 characters, free text naming the repo
    or place the work belongs to.
  - `description`: optional, may be empty, no length cap; carries the approach already decided and
    references to source docs or specs to read (for example, the docs each split ticket should
    read).
  - `status`: required by the API; the agent always sends `draft`. The API accepts only `draft`
    or `ready` at creation.
- The skill tells the agent to omit `imageIds` and `followUpOf`. Agent creation is text only; no
  Ticket Image is uploaded or attached and no Previous Ticket link is set.
- Home guidance: `home` remains free text and a Home Option does not constrain or rewrite it. When
  unsure which home to use, the agent calls `GET /home-option/list`, shows the active Home Option
  names to the user, and asks which home to use instead of guessing.
- Revise conflicting text so the skill reads consistently:
  - the opening description no longer says only the user creates tickets;
  - the endpoint note that says `/ticket/create` belongs to the user's side is changed so create
    is allowed on explicit user request, while `/ticket/update`, `/ticket/delete` and
    `/ticket/restore` remain the user's side and are reached only for that specific request;
  - the rule "Do not touch drafts" is clarified: creating a draft ticket on the user's explicit
    request is allowed; picking up, editing or advancing a draft without the user's request is
    not;
  - the skill frontmatter description mentions creating draft tickets when the user asks;
  - the Core endpoints table gains rows for `POST /ticket/create` and `GET /home-option/list`;
  - the Failures section adds `/ticket/create` to the `VALIDATION_FAILED` cases.
- Existing pick-up workflow, one-ticket-at-a-time rule, draft exclusion from the ready queue, and
  ticket-image workflow stay unchanged.
- No `GLOSSARY.md` term or ADR is added; the change reuses Ticket, Draft, Ready, Home, Home Option
  and Ticket Image as already defined.

## Contracts

### Data

No table or column change. Each successful `POST /ticket/create` creates exactly one new Ticket
row with a unique 27-character record id. There is no uniqueness constraint across tickets on
title, home or description, and no idempotency key: every successful call creates another ticket.

### Interfaces

`POST /ticket/create` request fields documented for the agent:

| Field | Type | Required | Constraint and agent use |
|---|---|---|---|
| `title` | string | yes | non-empty after trim, at most 512 characters |
| `home` | string | yes | non-empty after trim, at most 512 characters; free text |
| `description` | string | no | trimmed; may be empty; no length cap; approach plus doc references |
| `status` | string | yes | agent always sends `draft`; API accepts only `draft` or `ready` |
| `imageIds` | string array | no | omitted by the agent; text-only creation |
| `followUpOf` | string | no | omitted by the agent |

Response: the usual envelope `{errorCode, msg, error, data}`. On success, `data` is the created
Ticket entry, including its `id` and `status`; the agent reports the id to the user.

Failure codes on create:

- `VALIDATION_FAILED` — blank or over-512-character title or home; missing status or a status
  other than `draft` or `ready`; invalid, missing or deleted `followUpOf`; image id violations.
  The skill documents the title, home and status cases the agent can reach.
- `TICKET_IMAGE_NOT_FOUND` — an unknown image id; not reachable when the agent omits `imageIds`.

`GET /home-option/list`:

| Input / output | Field | Meaning |
|---|---|---|
| query | `page` | page number, default 1 |
| query | `size` | page size, default 15, ceiling 200 |
| query | `q` | optional search |
| response `data` | `homeOptions` | array of active Home Options, each with `name` (the Home value), `id`, `absolutePath`, `extraPrompt`, timestamps |

Failure: `VALIDATION_FAILED` for invalid paging.

### Config

N/A — no configuration key changes. The existing ticketbox base URL and response envelope apply.

## Invariants

- The agent creates a ticket only when the user explicitly asks it to record or create ticket(s).
- Every agent-created ticket starts with status `draft`; the agent never moves it to ready as part
  of creation.
- Agent creation is text only: `imageIds` and `followUpOf` are omitted.
- `home` is free text. Home Option names are suggestions shown to the user when the agent is
  unsure; they never constrain or rewrite `home`.
- A created ticket's `id` is reported to the user.
- Existing tickets are never rewritten; drafts the agent did not create and tickets being worked
  are still not touched without the user's request.
- The pick-up workflow remains unchanged: drafts are not taken into followed.
- `/ticket/update`, `/ticket/delete` and `/ticket/restore` remain outside the agent's normal use.
- Multiple tickets are separate `POST /ticket/create` calls, one per ticket, in the requested
  order.

## States and failure

- Creation produces a Ticket in `draft`. The user owns the draft → ready transition in ticketbox.
  Existing lifecycle transitions for ready, followed, done and closed are unchanged.
- A failed create creates nothing. The agent prints `errorCode` and `msg` as returned and does not
  guess at a cause.
- When creating several tickets, calls are independent: a later failure does not undo earlier
  drafts. The agent reports which ids were created and which call failed.
- A refused connection keeps the existing behavior: ask the user to start the box rather than
  starting a server.

## Boundaries

- External system: the local ticketbox HTTP API, unauthenticated. The agent reads Home Options
  with `GET /home-option/list` and writes new tickets with `POST /ticket/create` only. No other
  system is involved.
- Ordering: multiple tickets are created in the order the user listed them.
- Idempotency: none; retrying a successful create makes a duplicate, so the agent must not retry
  a create that succeeded.
- When the box is down, the agent reports that and asks the user to start it.

## Testing Decisions

- This is a documentation-only change with no executable behavior and no existing automated check
  over the skill document. No test seam is added; no code test can meaningfully pin prose
  instructions.
- Verification is review of the skill document against this spec plus the repository's full check
  command to confirm no unrelated breakage.
- Prior art: previous skill updates landed as documentation changes alongside, but this change has
  no API or code counterpart.

## Required Skills

None — `AGENTS.md` already covers the required skills for this repo.

## Acceptance Criteria

- [x] The skill document has a dedicated section outside the numbered pick-up workflow that tells
  the agent to create draft ticket(s) only on the user's explicit request.
- [x] The section documents `POST /ticket/create` with `title`, `home`, `description` and
  `status=draft`, including which fields are required, the 512-character limits, and that
  description carries the approach plus references to docs to read.
- [x] The section states creation is text only (omit `imageIds` and `followUpOf`), the agent
  reports the created id(s), and the user confirms and moves the draft to ready in ticketbox.
- [x] The section tells the agent to list active Home Option names via `GET /home-option/list`
  and ask the user when unsure about `home`.
- [x] Conflicting statements are revised: the opening line, the endpoint ownership note, the
  draft-touching rule, the frontmatter description, the Core endpoints table and the Failures
  section all agree with agent draft creation.
- [x] No code, config or schema changes are present and the repository check command passes.

## Out of Scope

- Agent use of `/ticket/update`, `/ticket/delete` or `/ticket/restore`.
- Ticket Images or image uploads during agent creation.
- `followUpOf` / Previous Ticket linking by the agent.
- Any change to the ticketbox API, UI, database or tests.
- Updating any other skill copy or documentation outside the ticketbox repository's agent skill.

## Further Notes

- Origin ticket: `201MAE947P2QNZ13M0NHR929MG2` in ticketbox. The ticketbox repository's agent skill
  is the only skill copy updated; the offloaded skill copy outside the repo is out of scope.
- The request to create is normally triggered by the user and is not part of the main lane.
