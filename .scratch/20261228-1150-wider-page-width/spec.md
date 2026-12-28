**Status:** done

## Problem Statement

On wide windows the centered page container leaves large empty side gutters. The user sees this on
the Agents tab, in Agent Chat and on the Diff view: content stops at a 1600px cap while the window
has room for more, so both left and right margins waste space the user wants the center content to
use.

## Solution

Raise the page container's maximum width from 1600px to 1920px. The container stays centered with
the existing 24px side padding. Every view shares the single page container, so Tickets, Agents,
Agent Chat, Diff, Homes, Remote and Deleted all widen together. On windows narrower than the cap
the layout is unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user on a wide window, I want the page content to use more horizontal space, so
   that less of the window is wasted on empty side gutters.
2. As a ticketbox user on the Agents tab, I want the agents list and Agent Chat to span the wider
   container, so that the chat and list have more room.
3. As a ticketbox user on the Diff view, I want the diff to use the wider container, so that code
   lines fit without so much unused space beside them.
4. As a ticketbox user on a narrow or medium window, I want the layout to keep filling the available
   width with 24px padding as before, so that smaller windows do not change.
5. As a ticketbox user on an ultra-wide window, I want the content still centered once it reaches
   the new cap, so that long lines stay readable instead of stretching unbounded.

## Implementation Decisions

- The page container keeps one rule for all views: centered, 24px padding, maximum width 1920px.
- The width change applies through the shared page container, not per-view overrides; no view gets
  its own width cap.
- Mobile and narrow media-query behaviour is untouched.

## Testing Decisions

- The change is a single static CSS value in the embedded frontend, with no logic change.
- Seam: the existing embedded-frontend style assertions in the frontend test suite (CSS rule checks
  run by `node --test`). The new assertion checks the page container rule carries a 1920px maximum
  width and keeps 24px padding; it fails against the current 1600px rule.
- Prior art: the frontend suite already asserts specific CSS rules against the embedded frontend
  markup for layout fixes.
- Verification: the frontend test suite and the repo's check script. A browser check is not required
  to settle a numeric width-cap change; if the user wants a visual confirmation, it is done in the
  running desktop app rather than an automation stack.

## Required Skills

None — AGENTS.md already covers the repo.

## Contracts

### Data

N/A — not settled (no data shape changes).

### Interfaces

N/A — not settled (no API or message changes).

### Config

N/A — not settled (no configuration keys change).

## Invariants

- The page container is centered and caps content width at 1920px, including its padding.

## States and failure

N/A — not settled (no state or failure path changes).

## Boundaries

N/A — not settled (no external system involved).

## Acceptance Criteria

- [x] The page container maximum width is 1920px, centered, with 24px padding.
- [x] All views (Tickets, Agents, Agent Chat, Diff, Homes, Remote, Deleted) use the widened container.
- [x] Viewports narrower than 1920px keep the existing full-width-with-padding layout.
- [x] A frontend test asserts the new maximum width and padding, and the frontend test suite passes.

## Out of Scope

- Changing per-view or dialog width caps.
- Changing side padding, mobile media queries or the desktop window default size.
- Changing any behaviour covered by the shipped 1600px page-width decision beyond the numeric cap.

## Further Notes

Follows the shipped page-width decision that widened the container from 960px to 1600px; that
shipped spec stays unchanged.
