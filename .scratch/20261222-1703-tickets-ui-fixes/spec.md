# Spec: Tickets table badges, comment buttons, Agent Chat scroll and Agents card field heights

**Status:** done

## Problem Statement

Four small UI issues in Ticketbox:

1. In the Tickets tab table, the status badge and the icon-only Agent session badge paint a
   coloured background behind their text or icon. The badge colour background should be removed
   for the tickets table.
2. In the View dialog's Comments panel, the Add Images button and the Comment button are on
   separate rows, wasting vertical space and splitting the composer actions.
3. In the Agent Chat dialog, ticking an option in a question form and submitting the answer
   scrolls the message list back to the very top instead of keeping the current reading
   position.
4. On the narrow/mobile Agents tab, the field rows of an Agent Chat card have inconsistent
   heights: the Status pill row is taller than the text rows.

## Solution

1. Remove the fill and border chrome from the two badge kinds inside the Tickets table rows —
   the status pill and the icon-only Agent session badge — while keeping their tone-coloured
   text and glyph. The unread comment count badge stays as it is. Only the Tickets table
   changes; badges in dialogs, filters, the narrow ticket list and the Agents table keep their
   current look.
2. Place Add Images on the left and the action button(s) on the right in one row in both the
   new-comment composer and the inline edit-comment composer.
3. Keep the Agent Chat message list anchored to the same visible message and offset when a
   question form option/field changes and when an answer is submitted; when the user is at the
   bottom, stay at the bottom.
4. Give every field row in a narrow/mobile Agents card a uniform minimum height with label and
   value vertically centred, so the Status pill row matches the other rows; long Tickets text
   may still wrap and grow its row.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the Tickets table status badge to show its status text in the
   tone colour without a coloured pill background, so that the list looks calmer and less
   noisy.
2. As a Ticketbox user, I want the icon-only Agent session badge in the Tickets table to show
   its tone-coloured glyph without a coloured background or outline, so that the title cell is
   consistent with the status column.
3. As a Ticketbox user, I want the unread comment count badge in the Tickets table to keep its
   red count badge, so that unread comments stay clearly visible.
4. As a Ticketbox user, I want badges outside the Tickets table (dialogs, filters, narrow
   ticket list, Agents table) to keep their existing look, so that only the table changes.
5. As a Ticketbox user, I want Add Images and Comment on the same row in the new comment
   composer, with Add Images on the left and Comment on the right, so that the composer takes
   less vertical space and the primary action stays easy to reach.
6. As a Ticketbox user, I want Add Images and Cancel/Save on the same row in the edit comment
   composer, with Add Images on the left and Cancel/Save on the right, so that both comment
   forms behave consistently.
7. As a Ticketbox user, I want staged comment image thumbnails to keep showing while I add
   images, so that the same-row layout does not hide or break image attachment.
8. As a Ticketbox user, I want the Agent Chat message list to keep its scroll position when I
   tick or untick a question form option, so that the chat does not jump to the top.
9. As a Ticketbox user, I want the Agent Chat message list to keep its scroll position when I
   edit other question form fields, so that re-rendering the form does not move the chat.
10. As a Ticketbox user, I want the Agent Chat message list to keep its position when I submit
    an answer, so that I stay where I was reading; if I was at the bottom, I stay at the
    bottom.
11. As a mobile Ticketbox user, I want every field row in an Agents tab card to have the same
    minimum height with the label and value vertically centred, so that the Status pill row
    does not stand out as taller than the others.
12. As a mobile Ticketbox user, I want long Tickets text to still wrap inside its row, so that
    the full attached ticket titles remain readable.

## Implementation Decisions

- **Ticket 1 badge style:** selected prototype variant B ("no chrome, tone"). Inside the
  Tickets table rows only, the status pill and the icon-only Agent session badge use a
  transparent background, no border and no pill padding chrome. The status label keeps its
  status tone text colour; the session badge shows its glyph in its session tone colour with
  no filled circular icon background (the working spinner ring keeps its tone colours). Title,
  tooltip and accessible label remain unchanged. The unread comment count badge is unchanged.
  The rule targets the Tickets table only; the narrow ticket list, Agents table, dialogs and
  status filters keep their badge backgrounds.
- **Ticket 2 layout:** both comment composer forms put Add Images at the left of a single
  action row and the action buttons at the right, using space-between layout with the existing
  8px button gap. Edit-comment Cancel and Save stay grouped on the right. Staged image
  thumbnails render above the action row (between the textarea and the action row) so they
  stay visible and do not share the row with the buttons.
- **Ticket 3 scroll preservation:** any re-render of the pending question form cards or the
  message list triggered by form interaction preserves the message list's scroll position
  using the existing visible-message anchor (`agentChatScrollAnchor`) and restoration
  (`agentChatRestoredScrollTop`) behaviour. Capturing and restoring surround the option/field
  re-render and the answer-submission re-render/refresh; if the list was at the bottom, it
  stays at the bottom. Initial Agent Chat open and live activity refresh keep their existing
  scroll-to-bottom behaviour.
- **Ticket 4 row heights:** in the narrow/mobile Agents card layout (48rem breakpoint and
  below), every labelled field row has the same minimum height sized for a single-line field
  and vertically centres its label and value. The Status session pill no longer makes its row
  taller. Multi-line Tickets text still wraps and may grow that row. The wide Agents table is
  unchanged.
- Orchestration owner: all four changes are client-side presentation/scroll behaviour in the
  embedded frontend; no backend request, persisted state or cache is involved and no
  cross-layer ordering exists.
- Prototype: three variants of Ticket 1 were shown on throwaway branch
  `prototype-ticket-badge-bg`; verdict was variant B ("no chrome, tone").

## Contracts

### Data

`N/A — not settled` — no persisted data, schema or API payload changes.

### Interfaces

`N/A — not settled` — existing HTTP endpoints and payloads are unchanged.

### Config

`N/A — not settled` — no new config keys.

## Invariants

- The Tickets table status cell shows the status label in its status tone colour without a
  pill background or border; the Tickets table icon-only session badge shows its glyph in its
  session tone colour without a background or outline.
- Unread comment count badges keep their existing red filled appearance.
- Non-Tickets-table badges and status pills keep their existing backgrounds and borders.
- Add Images and the action buttons of both comment forms share one row, with Add Images on
  the left and action buttons on the right.
- While the Agent Chat is open, ticking/unticking a form option, editing a form field or
  submitting an answer never changes the message list's visible message anchor; if the list
  was at the bottom, it remains at the bottom.
- In narrow/mobile Agents cards, every displayed field row has at least the uniform row
  min-height and centres its label and value.

## States and failure

- No new states or failure paths. Comment submission, answer submission, error display and
  retry behaviour stay as they currently are; only the scroll position and visual chrome
  change.
- Form pending/error states still re-render the question form; the scroll anchor is preserved
  on those re-renders too.
- If no message node matches the captured anchor id, scroll restoration falls back to the
  existing scrollTop/scrollHeight delta behaviour.

## Boundaries

`N/A — not settled` — no external system boundary changes.

## Testing Decisions

- Good tests verify observable frontend behaviour and markup/CSS contracts, not private
  implementation details. Follow the existing frontend test style: embedded markup/CSS
  contracts and VM-executed embedded functions with fake DOM, plus pure logic tests where a
  pure function exists.
- Seam 1 — existing embedded frontend contract tests in the frontend test suite: assert the
  Tickets table badge rules are scoped to the Tickets table and use transparent background/no
  border with tone colour preserved, while the unread badge and non-table pills keep their
  fill; assert both comment forms render Add Images in the same action row with the
  space-between/gap layout and thumbnails above; assert the narrow Agents card field rows have
  a uniform min-height and centered alignment with Tickets wrapping allowed.
- Seam 2 — existing embedded Agent Chat scroll seam (pure scroll anchor helpers plus
  source-contract/VM tests): assert pending-form option/field re-render captures and restores
  the scroll anchor around the re-render, and answer submission preserves the anchor across
  its re-render/refresh while at-bottom remains at bottom; include a red test that fails on
  the current top-jump behaviour before the fix.
- Prior art: existing frontend tests cover comment composer markup/CSS, Agents card layout
  rules and Agent Chat scroll anchoring.
- Run `node --test scripts/frontend-test.js` and `./scripts/check.sh`.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Acceptance Criteria

- [x] Tickets table status pills render with transparent background, no border and tone-coloured
      text; icon-only Agent session badges render with transparent background, no border and
      tone-coloured glyph (no filled icon circle); other pills and the unread count badge keep
      their current appearance.
- [x] The new comment form and edit comment form place Add Images on the left and their action
      buttons on the right in one row, with 8px gap and staged thumbnails still visible.
- [x] Ticking or unticking a question form option and editing form fields keep the Agent Chat
      message list at the same visible message/offset; submitting an answer keeps the same
      position or stays at the bottom when already at the bottom.
- [x] On narrow/mobile Agents cards, all field rows have a uniform minimum height with label and
      value vertically centred; long Tickets text still wraps.
- [x] Frontend test suite and `./scripts/check.sh` pass.

## Out of Scope

- Changing badge appearance anywhere outside the Tickets table.
- Changing comment backend endpoints, image upload flow or image thumbnail behaviour.
- Changing Agent Chat live-delta auto-scroll, load-older scroll anchoring or initial open
  scroll-to-bottom.
- Changing the wide Agents table row height.
- Any backend, database or config change.

## Further Notes

- The Tickets table and Deleted tab share the same table element; the badge rule applies to
  both.
- Prototype images and HTML live on throwaway branch `prototype-ticket-badge-bg`, worktree
  `../ticketbox-prototype-ticket-badge-bg`; the winning variant is B.
