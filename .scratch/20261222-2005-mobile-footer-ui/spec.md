# Spec: Mobile footer row and Agent Chat footer compactness

**Status:** done

## Problem Statement

On a mobile device, the View Ticket dialog footer wraps its controls onto two rows. The agent
controls and Spawn sit on the first row, while Follow-Up and Close fall onto a second row, so the
actions are split apart instead of reading as one footer.

In the Agent Chat dialog on mobile, the footer around the Close button is too tall. The whitespace
above and below Close leaves a large band at the bottom of the screen.

## Solution

Keep every View Ticket footer control on one row on narrow screens. The controls keep their current
order and grouping, and the footer fits from 320px CSS width and up. The visible Agent label text is
hidden on narrow screens while the select keeps its accessible name, and footer controls use tighter
gaps and padding with a select that can shrink.

Make the Agent Chat footer more compact on narrow screens by reducing its vertical padding from 12px
to 6px. The safe-area bottom inset stays on top of that padding. The composer spacing, Close button
size and every other dialog footer stay as they are.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user on a mobile device, I want the View Ticket footer controls to stay on one row, so that
   the primary and secondary actions read as one toolbar without a stranded Close button.
2. As a user on a mobile device, I want the Agent select to stay usable and accessible on one row,
   so that I can still choose an agent without the label text taking width.
3. As a user on a phone as narrow as 320px, I want the View Ticket footer controls to fit within the
   viewport, so that no control is clipped or pushed onto another line.
4. As a user on a mobile device with an attached agent, I want Spawn, Follow-Up and Close to fit on
   the same row, so that the footer does not grow taller than needed.
5. As a user on a mobile device viewing a ticket with Show Agent or Chat actions, I want those
   controls to share the same single-row footer, so that every action remains reachable.
6. As a user on a mobile device, I want the footer controls to keep a consistent gap, so that
   adjacent buttons do not collapse into one block.
7. As a desktop user, I want the View Ticket footer layout to remain unchanged, so that the wider
   dialog keeps its current spacing and visible Agent label.
8. As a mobile user of Agent Chat, I want the footer around the Close button to be more compact, so
   that the bottom of the dialog uses less vertical space.
9. As a mobile user of Agent Chat, I want the safe-area bottom inset to stay respected, so that
   Close remains clear of the device home indicator.
10. As a mobile user of Agent Chat, I want the message composer and Close button size to stay
    unchanged, so that the compaction only removes excess footer whitespace.
11. As a user of the Create Ticket, View Ticket and Edit Ticket dialogs on mobile, I want their
    footer padding to remain unchanged, so that the compaction applies only to Agent Chat.
12. As a desktop user of Agent Chat, I want the Agent Chat footer layout to remain unchanged, so
    that the desktop dialog keeps its current spacing.

## Implementation Decisions

- Both changes are presentation-only changes in the embedded frontend, applied at the existing narrow
  screen breakpoint `max-width: 48rem`.
- View Ticket footer on narrow screens keeps the current control order and grouping: agent select
  and Spawn on the left, Show Agent, Chat, Follow-Up and Close on the right. The footer and the
  spawn controls do not wrap. Gaps and control padding are compact on narrow screens, and the agent
  select may shrink to leave room for the button labels. Footer horizontal padding narrows from
  16px to 8px around the preserved side safe-area insets, while vertical padding stays 12px, so the
  row fits at 320px.
- The visible `Agent` label text is hidden on narrow screens. The select keeps the accessible name
  `Agent` through its accessible label, so assistive technology still identifies the control.
- The single-row View Ticket footer must fit at a 320px CSS viewport width and above. Controls stay
  visible, including the select, Spawn, Show Agent, Chat, Follow-Up and Close when their existing
  visibility rules show them.
- Agent Chat keeps its shared header, body and composer layout. On narrow screens only, its footer
  vertical padding is 6px top and bottom, with the horizontal padding and the existing safe-area
  insets preserved. The bottom padding adds the safe-area bottom inset to 6px, and the top padding
  stays 6px.
- The Agent Chat dialog body bottom padding, composer padding, message input sizing and Close button
  sizing stay unchanged. Every other dialog keeps its current 12px vertical footer padding.
- Desktop layouts for View Ticket and Agent Chat stay unchanged, including the visible `Agent` label
  and the current footer padding.
- The frontend owns these layout rules and applies them at render time. No backend request,
  persisted state, cache or cross-layer ordering is involved, and no lock or cache orchestration is
  added.

## Testing Decisions

- Good tests verify observable layout contracts at the existing embedded frontend test seam, not
  private implementation details.
- Seam 1: the existing embedded frontend markup and CSS contract tests in the frontend test suite.
  New assertions cover the narrow View Ticket footer nowrap rules, compact gap and padding, hidden
  visible Agent label with accessible select name, and the narrow Agent Chat footer 6px vertical
  padding with preserved safe-area inset. Existing assertions that other dialogs keep their footer
  padding remain green.
- Seam 2: a real browser check on an isolated ticketbox instance at phone width (320px and 375px)
  verifies the rendered View Ticket footer stays on one row and the Agent Chat footer is visibly
  more compact with the safe-area inset intact. The browser check is used because computed control
  widths and wrapping cannot be proven from CSS text alone.
- Tests start red: the new narrow footer contract assertions fail against the current frontend
  before the implementation changes.
- Prior art: existing frontend tests cover narrow full-screen dialog geometry, safe-area footer
  padding, Agent Chat narrow layout and View Ticket footer control order.
- Run `node --test scripts/frontend-test.js` and `./scripts/check.sh`.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Contracts

### Data

N/A — not settled: no persisted data, schema or API payload changes.

### Interfaces

N/A — not settled: no HTTP endpoints or payloads change; existing dialog control ids, visibility
rules and accessible meanings are preserved.

### Config

N/A — not settled: no new config keys.

## Invariants

- On narrow screens, all visible View Ticket footer controls share one row with no wrapping at 320px
  CSS width and above.
- On narrow screens, the View Ticket agent select has accessible name `Agent` while the visible
  label text is hidden.
- Footer controls keep a consistent gap on narrow screens.
- Desktop View Ticket and Agent Chat layouts are unchanged.
- On narrow screens, the Agent Chat footer vertical padding is 6px, adding the safe-area bottom
  inset to the bottom padding while preserving left and right insets.
- Other mobile dialog footers keep 12px vertical padding.

## States and failure

N/A — not settled: no state transitions, persistence or failure paths change.

## Boundaries

N/A — not settled: no external system is read or written; the change stays inside the embedded
frontend layout.

## Acceptance Criteria

- [x] On narrow screens, the View Ticket footer shows visible controls in one row at 320px and above,
      keeping the current order and grouping and a consistent gap.
- [x] On narrow screens, the visible `Agent` label is hidden while the select keeps accessible name
      `Agent`.
- [x] Desktop View Ticket footer layout and Agent label remain unchanged.
- [x] On narrow screens, the Agent Chat footer vertical padding is 6px and the safe-area bottom inset
      is preserved.
- [x] Agent Chat composer spacing, Close button size and other dialog footers remain unchanged.
- [x] Desktop Agent Chat layout remains unchanged.
- [x] New frontend contract tests fail before the change and pass after it.
- [x] `node --test scripts/frontend-test.js` and `./scripts/check.sh` pass.
- [x] A browser check at 320px and 375px phone widths confirms the one-row View Ticket footer and
      compact Agent Chat footer.

## Out of Scope

- Desktop layout changes.
- Changes to Create Ticket, View Ticket body, Edit Ticket or compact dialog footers.
- Agent Chat composer, message list, message width or Close button sizing changes.
- Backend, API, database or config changes.

## Further Notes

Covers ticketbox tickets `201MAESF4XZDHBWS0HAJ9EHZKXC` (ticket view issue on mobile) and
`201MAEMA1MKKSHANTJ10YWW2NHY` (agent chat bottom compact). The View Ticket footer wrapping currently
allowed by the shipped mobile horizontal scroll spec is replaced by the single-row requirement here.
