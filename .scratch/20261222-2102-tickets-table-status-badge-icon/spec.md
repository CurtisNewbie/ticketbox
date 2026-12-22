# Spec: Tickets table status badge icon circle

**Status:** done

## Problem Statement

The Tickets table's icon-only Agent session status badge (waiting `!`, idle `✓`, error `×`) is
currently rendered as a bare tone-coloured glyph with no background, after the tickets table badge
chrome was removed. The owner wants the icon badge changed back to its earlier circled form: a
filled tone-coloured circle with the glyph cut out in the surface colour, matching the earlier
look. The working spinner and the ticket status text pills should stay as they are.

## Solution

Restore the circular filled icon for the icon-only Agent session status badges in the Tickets
table for the waiting, idle (tick) and error states, while keeping the tickets table ticket status
pills and the outer badge wrapper transparent and keeping the working spinner unchanged. Other
surfaces keep their existing appearance.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the waiting `!` Agent session badge in the Tickets table to show a
   filled tone-coloured circle with the `!` glyph, so that its state is easy to spot at a glance.
2. As a Ticketbox user, I want the idle `✓` (tick) Agent session badge in the Tickets table to
   show the same circled treatment, so that the tick matches the other status icons.
3. As a Ticketbox user, I want the error `×` Agent session badge in the Tickets table to show the
   same circled treatment, so that all icon-only session states are visually consistent.
4. As a Ticketbox user, I want the working spinner in the Tickets table to stay unchanged, so that
   the in-progress indicator keeps its current behaviour.
5. As a Ticketbox user, I want the ticket status text pills in the Tickets table to remain
   transparent text-only badges, so that the earlier status badge change stays in place.
6. As a Ticketbox user, I want the icon's outer pill wrapper in the Tickets table to stay
   transparent with no border or padding, so that only the circular glyph icon gains a fill.
7. As a Ticketbox user, I want the circled icon to use the existing session tone colours for each
   state (waiting, idle, error), so that the circle matches the tone system in light and dark
   themes.
8. As a Ticketbox user, I want the circled icon to keep the same size and glyph as before, so that
   the ticket row layout does not shift.
9. As a Ticketbox user, I want icon-only session badges outside the Tickets table (dialogs,
   filters, Agents table, narrow ticket list) to stay unchanged, so that this change stays
   focused.
10. As a Ticketbox user, I want the shared session icon styling to stay intact for other surfaces,
    so that restoring the Tickets table circle does not alter other badges.
11. As a Ticketbox user, I want the unread comment count badge in the Tickets table to stay
    unchanged, so that unread visibility is preserved.
12. As a Ticketbox user, I want dark and light themes to keep readable contrast on the circled
    icons, so that the glyph remains visible in both themes.

## Implementation Decisions

- In the Tickets table, the icon-only Agent session status badge uses the shared circular session
  icon treatment again: a 50% rounded filled circle in the session tone text colour with the
  glyph in the session background colour, 13px square box and existing glyph sizing.
- Remove the Tickets table override that strips the session icon's circle, background, border and
  tone glyph colour. Keep the Tickets table overrides that make the ticket status pills and the
  session pill wrapper transparent with no border or padding.
- Apply the circle to all icon-only session icon states that use the session icon element:
  waiting `!`, idle `✓` and error `×`.
- The working state keeps its spinner element and animation untouched.
- Badge appearance outside the Tickets table is unchanged.
- No changes to ticket status colours, server status metadata, API payloads, or the unread count
  badge.
- No backend, database, config or embedded API documentation changes.

## Testing Decisions

- Tests verify the embedded frontend source contract for the Tickets table badge styles rather
  than visual pixel output.
- Seam: the existing static frontend test assertions over the embedded frontend markup and CSS.
  Pin that the Tickets table keeps its transparent ticket status pill and transparent session pill
  wrapper rules, that no Tickets table session-icon override removes the circle, and that the
  shared session icon rule retains its circular filled tone treatment. Update the prior badge test
  that asserted the bare icon override.
- Prior art: existing frontend tests assert the Tickets table badge CSS rules and shared badge
  rules.
- Run the frontend test suite and the repository check script.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Acceptance Criteria

- [x] Tickets table icon-only Agent session badges for waiting, idle and error render as filled
      tone-coloured circles with the glyph in the surface background colour; working spinner stays
      unchanged.
- [x] Tickets table ticket status pills and the icon-only session badge wrapper keep transparent
      background, no border and no padding; unread comment count badge and non-Tickets-table
      badges stay unchanged.
- [x] Frontend test suite and the repository check script pass.

## Out of Scope

- Changing ticket status pill styling or the earlier text-only status badge change.
- Changing the working spinner appearance or animation.
- Changing badge appearance outside the Tickets table.
- Changing backend, database, config or API documentation.

## Further Notes

- Prototype/reference images on the ticket show the current bare yellow `!` and the desired filled
  yellow circle with a dark `!`.
- The Tickets table and Deleted tab share the same table element; the badge rule applies to both.

## Contracts

### Data

N/A — not settled.

### Interfaces

N/A — not settled.

### Config

N/A — not settled.

## Invariants

- Ticket status pills in the Tickets table stay transparent, borderless and padded at zero with
  tone-coloured text.
- The icon-only session pill wrapper in the Tickets table stays transparent, borderless and padded
  at zero.
- The session icon base style remains a circular filled badge using session tone colours.
- The working session state uses the spinner, not the circular session icon.
- Non-Tickets-table badges keep their existing backgrounds and borders.

## States and failure

N/A — not settled.

## Boundaries

N/A — not settled.

Data cardinality pinned decision: N/A — not settled (no data touched).
Orchestration pinned decision: N/A — not settled (presentation-only CSS change, no lock, read,
write or cache involved).
