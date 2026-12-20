**Status:** done

## Problem Statement

In the Agents tab, a Waiting for Confirmation session status badge is wider than its Status column and collides with the Attached column. Table rows are also inconsistent height: rows with an action button or unread badge are taller than rows with plain text, so the table looks uneven.

## Solution

The server-owned waiting session status label becomes `Waiting` everywhere: summary bar, ticket rows, Ticket View Agent Attachment status and the Agents tab. The Agents desktop table gives every row the same minimum height and uses a compact Remove action button that fits without growing the row, while the status badge stays inside its column. Narrow-screen Agents cards keep their content-sized height.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the waiting session status shown as `Waiting` instead of `Waiting for Confirmation`, so that the status badge fits its column without colliding with adjacent columns.
2. As a ticketbox user, I want the shorter waiting label used consistently in the summary bar, ticket rows, Ticket View attachment status and Agents tab, so that the same status does not read differently on different screens.
3. As a ticketbox user, I want the Agents tab status badge constrained to its Status column, so that longer status text cannot spill into the Attached column even if a label grows later.
4. As a ticketbox user, I want every Agents desktop table row to have the same height, so that rows with a Remove button or unread badge align with plain rows.
5. As a ticketbox user, I want the Agents row Remove button compact enough to sit inside the uniform row height, so that adding an action does not make its row taller.
6. As a ticketbox user, I want narrow-screen Agents cards to keep their natural content height, so that stacked cards do not clip or add empty space.
7. As a ticketbox user, I want existing session-status detection, unread, Remove, Chat and ticket-row behaviour to keep working, so that this layout change loses no function.

## Implementation Decisions

- The waiting session status label is owned by the backend session-status metadata: value `waiting`, label `Waiting` (previously `Waiting for Confirmation`). Frontend surfaces continue to read the server label; no per-screen hardcoded label mapping is added.
- The Agents table status cell constrains its pill to the cell width with ellipsis/overflow handling; the existing tooltip and accessible label still carry the full status label.
- Agents desktop table rows get one uniform 44px row height, enforced as a minimum by CSS table layout, with vertically centred cells. The compact row action button matches the existing compact table action style (4px 10px padding), so a row with a Remove button or unread badge adds no height.
- Under 48rem, stacked Agents cards override the desktop row height and keep content-sized height and padding.
- No schema, API field, route or config changes; only the server-supplied label text changes.

## Contracts

### Data

No schema changes. No new fields.

Cardinality unchanged: `agent_chat.session_id` is unique; one Agent Chat row per session.

### Interfaces

Existing Agent Summary, Agent Chat, Ticket list and Ticket attachment responses that carry
`sessionStatus: "waiting"` now return `sessionStatusLabel: "Waiting"` instead of
`"Waiting for Confirmation"`. Field shapes, error codes and endpoints are unchanged. Generated API
documentation needs no update unless its rendered sample responses change; verify the existing docs
drift check.

### Config

No new configuration keys.

## Invariants

- Every surface presenting the waiting session status uses the same server-provided label `Waiting`.
- An Agents desktop table row has the same height whether or not it contains an unread badge or Remove action button (for single-line cell content).
- Status badge content never overflows into the Attached column; overflow is truncated inside the Status cell with the full label available in its tooltip.
- Narrow-screen stacked Agents cards keep content-sized height, not the desktop row height.
- Session status detection semantics (which state maps to `waiting`) are unchanged.

## States and Failure

No lifecycle or state transition changes. Waiting still comes from pending forms/permission requests
and keeps its warning tone/icon treatment; only the display label shortens. No failure path is
added or changed.

## Boundaries

This is a ticketbox display change plus server-supplied label text. No external system boundary
changes: opencode status derivation, tmux, database rows and event stream payloads keep their
shapes.

## Testing Decisions

- Good tests assert observable label values and CSS/layout rules at existing seams; no implementation
  details.
- Seam 1 — Go session-status seams (spawn domain status derivation/summary and web projection):
  existing fake opencode + temporary SQLite tests updated to expect label `Waiting` for the waiting
  state across summary, ticket rows/attachment and Agent Chat entries.
- Seam 2 — pure frontend logic plus embedded source assertions in `scripts/frontend-test.js`:
  updated waiting labels in summary/pill/attachment views and assertions for the Agents table
  uniform row height, compact action button, status badge width constraint and narrow-card height
  override.
- `./scripts/check.sh` must pass.

## Required Skills

None — `AGENTS.md` already requires `miso`; implementation also loads `tdd`.

## Acceptance Criteria

- [x] Waiting session status label is `Waiting` in server status metadata and all server-projected responses, tests updated accordingly.
- [x] Agents desktop table rows share one uniform 44px row height (enforced as a minimum by CSS table layout); Remove action button is compact and does not grow its row; cells centre vertically.
- [x] Agents status badge is constrained to its column without colliding with Attached; full label stays in tooltip/accessible label.
- [x] Narrow-screen Agents cards keep content-sized height (desktop row height override reset under 48rem).
- [x] Frontend logic/source tests and Go tests cover the label and layout rules; `./scripts/check.sh` passes.

## Out of Scope

- Changing which sessions are classified as waiting or other status labels.
- Redesigning Agents table columns or adding new actions.
- Changing ticket-row badge layout or summary bar structure beyond the shorter label text.
- Editing frozen shipped specs under `.scratch/`.

## Further Notes

- User chose `Waiting` everywhere, uniform row min-height plus compact action button, and
  content-sized narrow cards.
- Two tickets are merged into this single ticketless spec: Agents chat layout issue and row height
  inconsistent.
