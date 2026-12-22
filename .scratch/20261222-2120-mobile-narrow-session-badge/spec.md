# Spec: Mobile narrow ticket list session badge wrapper

**Status:** done

## Problem Statement

On the mobile narrow ticket list layout, the icon-only Agent session badge in a ticket row still
renders inside the base session pill wrapper: the row shows a tone-coloured capsule with border
and padding around the circular status icon. The desktop tickets table shows only the filled tone
circle, because its session pill wrapper overrides remove the fill, border and padding. Mobile
therefore looks different from desktop for the same ticket status icon.

## Solution

In the narrow mobile ticket list, remove the fill, border and padding from the session pill
wrapper in the ticket row metadata so the icon-only Agent session badge shows only its filled tone
circle, matching the desktop tickets table. Ticket status pills in the narrow list group headers
and all other badges stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile Ticketbox user, I want the icon-only Agent session badge in the narrow ticket list
   to show only its filled tone circle, so that it matches the desktop tickets table.
2. As a mobile Ticketbox user, I want the narrow row session badge wrapper to have transparent
   background, no border and zero padding, so that no capsule or outline surrounds the circle.
3. As a mobile Ticketbox user, I want the waiting `!`, idle `✓` and error `×` icons to keep their
   circled tone treatment in the narrow list, so that all session states stay consistent with
   desktop.
4. As a mobile Ticketbox user, I want the working spinner in the narrow list to stay unchanged, so
   that the in-progress indicator keeps its current behaviour.
5. As a mobile Ticketbox user, I want the narrow list ticket status pills in group headers to keep
   their current pill appearance, so that only the row session badge changes.
6. As a mobile Ticketbox user, I want narrow list home chips, time labels, unread badges and
   action buttons to stay unchanged, so that the row layout is unaffected.
7. As a desktop Ticketbox user, I want the desktop tickets table badges to stay unchanged, so that
   the earlier desktop circle treatment is preserved.
8. As a Ticketbox user, I want the shared session pill style to remain intact for dialogs, filters,
   the Agents table and other surfaces, so that the narrow-list fix does not alter them.
9. As a Ticketbox user, I want the fix to keep the session tone colours in light and dark themes, so
   that the circle contrast stays readable everywhere.
10. As a Ticketbox user, I want the narrow list row metadata alignment and wrapping to stay intact,
    so that removing the wrapper chrome does not shift the meta row.

## Implementation Decisions

- In the narrow ticket list row metadata, the session pill wrapper uses transparent background, no
  border, zero border-radius and zero padding, keeping tone-coloured text so the shared session
  icon remains a filled tone circle with the glyph in the surface colour.
- The existing shared session pill style and shared session icon circle stay unchanged.
- The desktop tickets table overrides stay unchanged.
- Narrow group header ticket status pills stay unchanged.
- No changes to server status metadata, API payloads, badge markup, backend, database, config or
  embedded API documentation.

## Testing Decisions

- Tests verify the embedded frontend source contract for the narrow ticket list badge styles rather
  than visual pixel output.
- Seam: existing static frontend test assertions over the embedded frontend markup and CSS. Pin a
  narrow-row-meta session pill rule that makes the wrapper transparent, borderless, zero radius and
  zero padding, and keep existing assertions proving the shared session pill and session icon
  styles remain intact.
- Prior art: the existing tickets table badge CSS assertions in the frontend test suite.
- Run the frontend test suite and the repository check script.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Acceptance Criteria

- [x] Narrow mobile ticket list row session badge wrapper renders with transparent background, no
      border, zero border-radius and zero padding, leaving only the filled tone circle icon
      visible; working spinner stays unchanged.
- [x] Narrow list ticket status pills, home chips, time labels, unread badges, desktop tickets
      table badges and non-list badges stay unchanged.
- [x] Frontend test suite and the repository check script pass.

## Out of Scope

- Changing narrow list status pills or any other narrow list element.
- Changing desktop tickets table badge styling.
- Changing shared session pill or session icon base styling.
- Changing backend, database, config or API documentation.

## Further Notes

- Earlier tickets table badge work explicitly left the narrow ticket list badges with their
  existing look; this change scopes the narrow list row session badge wrapper only.

## Contracts

### Data

N/A — not settled.

### Interfaces

N/A — not settled.

### Config

N/A — not settled.

## Invariants

- Shared session pill style remains a tinted bordered capsule for unaffected surfaces.
- Shared session icon remains a 13px filled tone circle with surface-coloured glyph.
- Desktop tickets table session pill wrapper remains transparent, borderless and zero-padded.
- Narrow list group header status pills keep their existing pill treatment.

## States and failure

N/A — not settled.

## Boundaries

N/A — not settled.

Data cardinality pinned decision: N/A — not settled (no data touched).
Orchestration pinned decision: N/A — not settled (presentation-only CSS change, no lock, read,
write or cache involved).
