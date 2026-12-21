**Status:** done

## Problem Statement

In an Agent Chat, Assistant and User messages both span the full chat width and align to the left.
The reader cannot tell the two speakers apart by position, and the conversation reads as one column
of similarly placed blocks.

## Solution

Assistant messages stay on the left and User messages move to the right. Each role keeps its
User or Assistant label above its bubble, aligned with the bubble edge: the User label and bubble
sit at the right, the Assistant label and bubble at the left.

Both bubbles are capped at 85% of the chat area width, so the left/right placement is visible and
long messages wrap within their bubble. The placement applies at every viewport width, including
narrow and mobile screens. Compaction cards and question forms stay as they are.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want User messages on the right and Assistant messages on the left, so
   that I can tell who said what by position.
2. As a ticketbox user, I want the User label above its bubble at the right edge and the Assistant
   label above its bubble at the left edge, so that each label belongs to its message block.
3. As a ticketbox user, I want both message bubbles capped at 85% of the chat area width, so that
   the left/right placement stays visible and long messages wrap inside their bubble.
4. As a ticketbox user, I want the same left/right layout on desktop and narrow/mobile screens, so
   that Agent Chat reads the same at every viewport width.
5. As a ticketbox user, I want compaction cards and question forms to keep their current layout, so
   that the alignment change does not disturb them.
6. As a ticketbox user, I want existing message wrapping, markdown rendering and scrolling to stay
   unchanged, so that long content remains readable.
7. As a ticketbox user, I want live-streamed and older-history messages to use the same left/right
   layout as loaded messages, so that the layout does not shift as the chat updates.

## Implementation Decisions

- Agent Chat message blocks keep their existing role classes for User and Assistant. The User
  message block aligns its children to the right edge; the Assistant block keeps its children at
  the left edge.
- Both role labels stay visible. Each label aligns with its bubble edge (User right, Assistant
  left) without adding or changing label text.
- Both message bubbles take at most 85% of the chat area width. Assistant bubbles anchor left and
  User bubbles anchor right; text wrapping and overflow behaviour stay as they are.
- The alignment applies at all viewport widths. No narrow-screen override reverses or removes it.
- Compaction cards and pending or settled question forms keep their current layout and styles.
- No data, database schema, API, config, lock or cache changes. There is no orchestration
  boundary in this change: the browser applies the role classes at render time.

## Contracts

### Data

N/A — layout-only change; no table, payload or key changes.

### Interfaces

N/A — no API or message field changes; existing User and Assistant role values drive the layout.

### Config

N/A — no configuration changes.

## Invariants

- A User message block is right-aligned in the Agent Chat message list; an Assistant message block
  is left-aligned.
- The User and Assistant labels remain visible and align with their bubble's edge.
- No message bubble exceeds 85% of the chat area width; long content wraps or scrolls inside it.
- Compaction cards and question forms are not re-aligned by this change.

## States and failure

N/A — no state transitions, persistence or failure paths change.

## Boundaries

N/A — no external system boundary; the change stays inside the embedded frontend layout.

## Testing Decisions

- Tests assert the observable layout contract at the existing frontend test seam, not implementation
  details.
- Existing frontend CSS/logic test seam in `scripts/frontend-test.js`: add tests asserting User
  message right alignment, Assistant left alignment, role label edge alignment, the 85% maximum
  bubble width, and that no narrow-screen rule overrides the alignment.
- Existing Agent Chat message rendering tests cover the role label text and bubble rendering; extend
  them only where the new contract needs it.
- TDD starts red: the new frontend layout assertions fail before the change and pass after it.
- No browser check is planned; the CSS contract and existing rendering tests settle the change.
  If a rendered visual check is wanted, confirm before opening a browser.

## Required Skills

None — AGENTS.md already covers the repo's required skills.

## Acceptance Criteria

- [x] User message blocks align to the right, with the User label and bubble at the right edge.
- [x] Assistant message blocks align to the left, with the Assistant label and bubble at the left
      edge.
- [x] Both User and Assistant bubbles are capped at 85% of the chat area width.
- [x] The same left/right layout applies on desktop and narrow/mobile viewports.
- [x] Compaction cards and question forms keep their existing layout.
- [x] Existing message wrapping, markdown rendering, scrolling and live/history rendering still
      work.
- [x] New frontend tests and `./scripts/check.sh` pass.

## Out of Scope

- Changing message content, labels, markdown rendering or question form behaviour.
- Changing Agent Chat dialog dimensions, scrolling or mobile sheet layout.
- Backend, API, database, remote access or authentication changes.

## Further Notes

The ticket's screenshot shows the current left-aligned full-width User and Assistant blocks. This
change is a layout-only update to shipped Agent Chat behaviour.
