**Status:** done

## Problem Statement

In the Agents card lists, the Worker badge does not sit in a consistent position. On a card with a
short session title the badge sits immediately after the title, while on a card whose title wraps to
a second line the badge jumps to the far right edge of the Session row and is vertically centred
across the whole wrapped title. Scanning the list, Worker markers move from one card to the next
depending only on title length.

## Solution

In the Agents card lists the Worker badge is always pinned at the top-right of the Session row,
aligned with the first line of the session title. The title keeps wrapping in its own column to the
left of the badge, so short and wrapped titles place the badge identically. The desktop Agents
table and the Agent Chat header stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticket box owner, I want the Worker badge in every Agents card to sit at the same top-right
   spot, so that I can scan Worker markers in one place across the list.
2. As a ticket box owner, I want a card with a wrapped session title to keep the badge aligned with
   the first title line, so that the badge does not drift down the card.
3. As a ticket box owner, I want wrapped title text to stay in its own column to the left of the
   badge, so that the title remains fully readable and does not run under the badge.
4. As a ticket box owner, I want short-title cards to place the badge in the same right-aligned spot
   as wrapped-title cards, so that title length does not change the marker position.
5. As a ticket box owner, I want the badge label, tooltip and session-state tone unchanged, so that
   the marker still reads the same as today.
6. As a ticket box owner, I want the desktop Agents table and the Agent Chat header unchanged, so
   that only the inconsistent card layout changes.

## Implementation Decisions

- The change applies only to Agents card layouts: the main Agents list when card layout is active
  (split and narrow/mobile) and the Attached/Detached section tables. These card tables share the
  card layout rules.
- In card layouts, the Session row keeps the title button on the left and the Worker badge on the
  right: the title button takes the remaining width and keeps wrapping its title across lines; the
  badge keeps its intrinsic width, never shrinks and is pinned to the right edge of the Session row.
- The badge is aligned with the first line of the title (its text baseline matches the first title
  line's baseline), not centred against a multi-line title block.
- The title stays fully visible through wrapping; it is not truncated or forced to one line.
- Badge label `Worker`, tooltip wording and session-tone classes are unchanged; no DOM order or
  markup change is needed beyond CSS rules.
- The desktop Agents table (non-card wide table) and the Agent Chat dialog header keep their
  current Worker badge layout.

## Testing Decisions

- Tests assert observable layout contract at the existing embedded frontend seam: the CSS rules
  parsed from the embedded page in `scripts/frontend-test.js`, following the existing Agents card
  layout rule tests. They check that the shared card table rules let the session title button fill
  the row and pin the Worker badge to the right with first-line alignment.
- Existing Worker marker rendering tests (label, tooltip, tone classes) remain the check that
  badge content is unchanged.
- TDD: add the failing CSS rule assertion first, quote the failure, then make the CSS change and
  rerun the frontend suite.
- After the suite passes, a browser check against isolated data confirms the rendered result on a
  card with a short title and a card with a wrapping title at card width; the user confirms before
  a browser is opened.

## Required Skills

- `miso` — per repo AGENTS.md
- `tdd`, `code-review` — build loop

## Contracts

### Data

N/A — not settled (no data shape change).

### Interfaces

N/A — not settled (no API change).

### Config

N/A — not settled (no config change).

## Invariants

- Every Worker badge keeps the label `Worker` and a tooltip of `Worker · <state label>` (or `Worker`
  when the state is empty).
- A Worker badge in an Agents card always sits at the right edge of the Session row and aligns with
  the first line of the session title, whether the title is one line or wraps.
- Wrapped title lines stay left of the badge column and the full title stays visible.
- Desktop Agents table and Agent Chat header Worker badges keep their existing layout.

## States and failure

Worker Session states are active, finish_requested and finished, mapped to working, waiting and
gray tones respectively; an unknown or empty state falls back to gray. No failure path changes; this
is a presentation-only layout change.

## Boundaries

N/A — not settled (frontend presentation only, no external system touched).

## Acceptance Criteria

- [x] In Agents card lists (split/narrow main list and Attached/Detached section tables), the
  Worker badge sits at the right edge of the Session row aligned with the first title line.
- [x] A short title and a wrapping title place the Worker badge in the same top-right position.
- [x] Wrapped title lines stay left of the badge column, and the title is not truncated.
- [x] Badge label, tooltip and tone classes are unchanged.
- [x] Desktop Agents table and Agent Chat header layout are unchanged.
- [x] `scripts/frontend-test.js` covers the card Worker badge layout rules and passes;
  `./scripts/check.sh` passes.
- [x] Browser check confirms short and wrapping title cards align the Worker badge identically.

## Out of Scope

- Desktop Agents wide table layout and Agent Chat dialog header layout.
- Worker badge colours, state tones, label and tooltip wording.
- Title wrapping/truncation policy and unread-dot behaviour.
- Backend, API, Worker Session state and persistence.

## Further Notes

Ticket 201MB03RJVEZ2WAMWA02HGEN1R3. Work happens in the ticket worktree on branch
`ticket-2HGEN1R3`, cut from `main`.
