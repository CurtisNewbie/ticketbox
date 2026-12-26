# 02: Branch diff repository listing and branch comparison backend

**What to build:** Ticketbox exposes read-only endpoints listing repositories associated with an
Agent Chat (Home repository plus reported repositories) with local branches, and comparing two
explicitly selected local branches with a committed-only merge-base diff returning the existing file
shape.

**Blocked by:** 01 — Report repositories from agents and prompt/skill integration

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/agent-chats/diff/repositories?sessionId=...` returns non-null repositories with
      Home repository first when Git-resolvable, reported repositories deduped and ordered, local
      branches sorted, and omits invalid/disappeared repositories.
- [x] `GET /ticket/agent-chats/diff/branch?sessionId=...&directory=...&base=...&target=...` validates
      known Agent Chat, associated repository, and local Base/Target branches, then returns
      merge-base committed-only `--no-renames` diff with 12 context lines and existing file fields
      and status labels.
- [x] Working-tree and untracked changes, remote branches, tags, and git mutations are never
      included; Base equal Target returns an empty file list.
- [x] Binary entries return empty patch with zero counts; invalid parameters/unassociated repo/
      missing branch return specified error codes; unknown chat returns `AGENT_CHAT_NOT_FOUND`; git
      failures return `AGENT_CHAT_FAILED`.
- [x] Existing Normal diff endpoint and behavior remain unchanged.
- [x] New endpoints follow the Remote access gate (ADR 0002); generated API docs and backend tests
      pass.
