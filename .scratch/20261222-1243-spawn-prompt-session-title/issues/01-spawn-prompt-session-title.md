# 01: Ask spawned agent to rename its opencode session

**What to build:** Single-ticket and batch Spawn prompts ask the spawned opencode agent to rename
its session to a short meaningful title derived from the Ticket content, using the opencode session
rename tool, right after the agent has read that content. The existing prompt lines, extra prompt
handling, validation, window naming and literal launch stay unchanged.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Single-ticket Spawn prompt contains the verbatim single-ticket rename instruction immediately after the first line.
- [x] Batch Spawn prompt contains the verbatim batch rename instruction immediately after the first line.
- [x] Existing prompt lines, extra prompt handling and order remain unchanged around the new line.
- [x] Spawn validation, window naming, ticket mutation and literal environment-variable launch are unchanged.
- [x] The Spawn domain service tests cover the single-ticket, batch and extra-prompt prompts.
- [x] The glossary's **Spawn** term mentions the session rename request.
