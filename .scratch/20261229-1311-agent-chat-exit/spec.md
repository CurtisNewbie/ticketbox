**Status:** done

## Problem Statement

On desktop, closing the selected Agent Chat with the X button or typing `exit` clears the selection
and returns the Agents tab to its full-width table. When other Agent Chats are available, the user is
pulled out of the conversation view instead of being moved to the next chat.

## Solution

On desktop split view, X and Exit switch to the first other Agent Chat in the current Agents list
instead of clearing the selection. When no other Agent Chat is available, they behave as today and
return to the full-width Agents table.

Exit still closes the chat's closable tmux window first. Escape and narrow-screen full-screen dialog
behaviour stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user, I want the X button to switch to the first other listed Agent Chat, so that I
   can keep working in the split view without returning to the table.
2. As a desktop user, I want typing `exit` to close the tmux window and then switch to the first
   other listed Agent Chat, so that I keep reviewing chats after exiting one.
3. As a desktop user, I want X or `exit` to return to the full-width Agents table when no other
   Agent Chat is listed, so that the table remains reachable.
4. As a desktop user opening a draft with listed chats, I want X to switch to the first listed Agent
   Chat, so that a draft closes into an available chat when one exists.
5. As a desktop user, I want Escape to keep its current behaviour, so that this change affects only
   X and Exit.
6. As a narrow user, I want the full-screen Agent Chat dialog unchanged, so that closing it still
   returns to the stacked Agents list.

## Implementation Decisions

- "Available" means a valid chat on the currently loaded Agents list, excluding the chat being left.
  The first such entry in list order is selected.
- X and Exit route through one leave action: on desktop split, open the first other listed chat when
  one exists, otherwise close the Agent Chat; outside desktop split, close the Agent Chat as before.
- Exit keeps its existing tmux close call and error handling before the leave action. Exit with no
  closable tmux window, including in a draft, keeps its existing no-op behavior; X still switches in
  a draft.
- The choice is a pure frontend helper over the loaded list and current session id; DOM wiring opens
  the chosen session or closes the chat.
- Escape, Diff navigation, and other direct close callers keep closing the chat directly.

## Testing Decisions

- Pure helper tests cover choosing the first other listed chat, draft selection, single-chat, empty
  and missing-list cases.
- Embedded frontend harness tests cover X and Exit switching versus closing on desktop split, and
  unchanged narrow dialog close.
- Prior art: existing pure `ticket-logic.js` tests and the embedded Agent Chat split harness in
  `scripts/frontend-test.js`.

## Required Skills

None — AGENTS.md already requires `miso`.

## Acceptance Criteria

- [x] Desktop split X switches to the first other listed Agent Chat when one exists.
- [x] Desktop split X closes to the full-width Agents table when no other chat exists.
- [x] Desktop split Exit closes the tmux window then switches to the first other listed chat, or
      closes when no other chat exists.
- [x] Draft chat X follows the same switch-or-close rule; Exit with no closable tmux window stays a
      no-op.
- [x] Escape and narrow-screen dialog close behaviour stay unchanged.
- [x] Frontend tests and `./scripts/check.sh` pass.

## Out of Scope

- Switching behavior for Escape, narrow-screen dialogs, Diff navigation or other direct close paths.
- Selecting chats outside the currently loaded Agents list page or filter.
- Backend, API, config or schema changes.
