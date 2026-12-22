**Status:** done

## Problem Statement

When a Spawn starts an opencode agent on one or more Ready Tickets, the opencode session keeps its
auto-generated title, so the session and its Agent Chat do not show what the work is about. The
agent already reads the Ticket content, but it is never asked to give the session a meaningful
title.

## Solution

Ask the spawned agent, in its first message, to rename its opencode session once it has read the
ticket content. The agent decides the title and may summarize the Ticket content. The instruction
names the opencode session rename tool so the agent knows how to change the title. This covers
single-ticket and batch Spawn.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a single-ticket Spawn prompt to ask the agent to rename its opencode
   session after reading the Ticket content, so that the session title describes the work instead
   of staying auto-generated.
2. As a ticketbox user, I want the agent to choose the session title from the Ticket content, so
   that it may summarize a long title into something short and meaningful.
3. As a ticketbox user, I want a batch Spawn prompt to ask the same rename, derived from the batch's
   Tickets, so that a session covering several Tickets also gets a meaningful title.
4. As a ticketbox user, I want the prompt to name the opencode session rename tool
   (`opencode_session_rename`, or `tools.opencode.session.rename` in Code Mode), so that the agent
   uses the available tool rather than guessing a mechanism.
5. As a ticketbox user, I want the existing prompt lines — ticket ids and titles, followed
   instruction, extra prompt, batch ordering and done instruction — to stay as they are, so that
   the existing workflow keeps working.
6. As a ticketbox user, I want Spawn validation, window naming, ticket mutation and the literal
   environment-variable launch to stay unchanged, so that the rename request changes only the first
   message.
7. As a ticketbox user, I want the domain glossary's **Spawn** term to mention that the first
   message asks the agent to rename its opencode session, so that the model stays accurate.

## Implementation Decisions

- **Rename instruction placement.** The rename line goes directly after the first line of the spawn
  prompt, before the followed instruction, so the agent sees it before it starts work.
- **Single-ticket prompt text.** Quote verbatim: `Once you have read the ticket content, rename this
  opencode session to a short meaningful title that you derive from the ticket (summarize if
  helpful) using the opencode session rename tool (opencode_session_rename, or
  tools.opencode.session.rename in Code Mode).`
- **Batch prompt text.** Quote verbatim: `Once you have read the tickets' contents, rename this
  opencode session to a short meaningful title that you derive from the tickets (summarize if
  helpful) using the opencode session rename tool (opencode_session_rename, or
  tools.opencode.session.rename in Code Mode).`
- **Title ownership.** The agent decides the title and may summarize the Ticket content; ticketbox
  does not prescribe, join or derive the title from Ticket titles.
- **Mechanism.** The spawned opencode agent renames its own session through opencode's session
  rename tool. Ticketbox does not call the opencode HTTP API or CLI to rename the session.
- **Existing lines unchanged.** The first line, followed instruction, extra prompt insertion and
  done instruction keep their current text and order around the inserted rename line. Batch lines
  stay as they are apart from the inserted rename line.
- **Prompt transport.** Keep the existing literal environment-variable launch and fixed shell
  command; the new prompt line receives no shell interpolation.
- **Glossary.** Update the **Spawn** term to say that the agent's first message also asks the agent
  to rename its opencode session to a title it derives from the Ticket content.
- **Orchestration.** The Spawn domain service builds the prompt from the loaded Tickets and active
  Home Option's extra prompt, then launches the tmux window as before. No lock or cache is
  involved; Spawn writes no Ticket, Home Option, remark or comment.

## Contracts

### Data

N/A — no data shape changes.

### Interfaces

The spawn prompt is a newline-joined string passed in the `TICKETBOX_PROMPT` environment variable.
The rename line is inserted after the first line. No new API endpoint, request field or failure
code is added. The rename tool is opencode's own session tool, not a ticketbox interface.

### Config

N/A — no new config keys.

## Invariants

- Every spawn prompt contains exactly one rename instruction line, present for both single and
  batch Spawn.
- The rename instruction appears immediately after the first line and before the followed
  instruction.
- The existing prompt lines keep their text, order and extra-prompt handling.
- The prompt is passed literally through the tmux environment-variable launch with no shell
  interpolation.
- Spawn never renames the opencode session itself and never changes Ticket status.

## States and failure

The rename is performed by the spawned opencode agent, not by ticketbox. If the rename tool is
unavailable or the rename fails, the agent continues the ticket work; Spawn and the Ticket flow do
not fail, and the opencode session keeps its existing title. There is no retry at the Spawn layer.

## Boundaries

OpenCode owns the session title; the spawned agent writes it via the opencode session rename tool,
and ticketbox only reads the title when it lists Agent Chats. The rename happens after the agent
has read the Ticket content and is independent of the Ticket status update; ticketbox is never
notified of the rename.

## Testing Decisions

- **Seam:** the Spawn domain service with a fake launcher, asserting the `TICKETBOX_PROMPT`
  environment value for single and batch Spawn. Prior art: existing batch Spawn prompt tests.
- Tests verify the new rename line and its position in single-ticket and batch prompts, including
  with an extra prompt, without testing private prompt-building internals.

## Required Skills

None — AGENTS.md already requires `miso`.

## Acceptance Criteria

- [x] Single-ticket Spawn prompt contains the verbatim single-ticket rename instruction immediately
      after the first line.
- [x] Batch Spawn prompt contains the verbatim batch rename instruction immediately after the
      first line.
- [x] Existing prompt lines, extra prompt handling and order remain unchanged around the new line.
- [x] Spawn validation, window naming, ticket mutation and literal environment-variable launch are
      unchanged.
- [x] The Spawn domain service tests cover the single-ticket, batch and extra-prompt prompts.
- [x] The glossary's **Spawn** term mentions the session rename request.

## Out of Scope

- Ticketbox renaming the session itself, by HTTP API, CLI or server-side spawn logic.
- Choosing a fixed title, joining Ticket titles, or using Ticket ids in the title.
- Changing opencode's rename tool or its API.
- Changing the tmux window name, Agent Chat UI or session title display.

## Further Notes

- Verification during grilling: the opencode HTTP session update accepted a title change with
  status 204, and the opencode rename tool is documented for agents inside a session.
