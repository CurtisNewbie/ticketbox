**Status:** done

## Problem Statement

On the Homes tab, the Refresh and Add Home buttons do not stay on the right. On mobile the Search
Home Options field and Refresh share the first row while Add Home wraps onto a second row aligned to
the left. On the Agents tab the Refresh button sits on the left. On non-mobile devices, the Homes
search field stretches across almost the full width of the toolbar, which is far too long.

## Solution

Move the action buttons of the Homes, Agents and Remote sessions tab toolbars to the right side on
both mobile and non-mobile devices, and shorten the Homes search input to a reasonable fixed maximum
width on non-mobile devices.

- Homes toolbar (non-mobile): the Search Home Options input is capped at 20rem instead of
  stretching; Reset (when shown) sits beside the input; Refresh and Add Home are pinned to the far
  right of the toolbar.
- Homes toolbar (mobile, `max-width: 48rem`): the Search Home Options input takes a full row; the
  action buttons sit on the next row aligned to the right. Reset stays beside the input.
- Agents toolbar: Refresh is aligned to the right on all viewport widths.
- Remote sessions toolbar: Refresh and Revoke All are aligned to the right on all viewport widths.
- The Tickets tab toolbar keeps its current layout.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user on a desktop browser, I want the Homes search input to have a reasonable width, so that
   the toolbar does not waste the whole row on a single field.
2. As a user on a desktop browser, I want the Homes Refresh and Add Home buttons pinned to the right
   side of the toolbar, so that actions are in a predictable place.
3. As a user on a mobile device, I want the Homes search input on its own row and the Refresh and
   Add Home buttons on the row below, right-aligned, so that the buttons do not wrap to the left
   edge.
4. As a user with an active Homes filter, I want Reset to stay beside the search input, so that the
   reset control remains close to the control it clears.
5. As a user on any device, I want the Agents tab Refresh button right-aligned, so that tab actions
   share one position across tabs.
6. As a user on any device, I want the Remote sessions Refresh and Revoke All buttons right-aligned,
   so that tab actions share one position across tabs.
7. As a user on the Tickets tab, I want its existing toolbar layout to stay unchanged, so that the
   familiar ticket filtering workflow is not disturbed.
8. As a user on a mobile device, I want the new toolbar layout not to introduce horizontal overflow,
   so that the page stays within the viewport width.

## Implementation Decisions

- Reuse the existing `48rem` narrow-screen breakpoint for the Homes mobile layout.
- Reuse the existing filter toolbar flex layout and gap conventions; only the Homes search input
  gains a maximum width of 20rem on non-mobile.
- The Homes Reset button (shown only while a filter is active) is part of the left group beside the
  input, not the right-aligned button group.
- Action buttons in the Homes, Agents and Remote sessions toolbars are right-aligned: pinned to the
  far right of the toolbar on non-mobile and stacked on their own row aligned right on mobile.
- The Tickets tab toolbar is explicitly left unchanged.

## Testing Decisions

- A good test verifies observable toolbar layout behaviour, not internal CSS class names.
- No new automated test seam is proposed: this is a static embedded HTML/CSS layout change with no
  logic layer, and the existing `./scripts/check.sh` checks (embedded JS syntax, embedded input
  attributes, contrast and logic tests) still guard the embedded assets.
- Layout verification at phone and desktop widths requires a browser or an agreed manual check; no
  browser will be opened without the user's confirmation.

## Required Skills

None — `AGENTS.md` covers the repo.

## Acceptance Criteria

- [x] On non-mobile widths, the Homes Search Home Options input is capped at 20rem and does not
      stretch to fill the toolbar.
- [x] On non-mobile widths, Refresh and Add Home on the Homes tab sit at the far right of the
      toolbar.
- [x] On widths up to 48rem, the Homes Search Home Options input takes a full row and Refresh and
      Add Home sit on the next row right-aligned.
- [x] When a Homes filter is active, Reset sits beside the search input.
- [x] The Agents tab Refresh button is right-aligned at all widths.
- [x] The Remote sessions Refresh and Revoke All buttons are right-aligned at all widths.
- [x] The Tickets tab toolbar is unchanged.
- [x] `./scripts/check.sh` passes on the integration worktree.

## Out of Scope

- Changing the Tickets tab toolbar layout.
- Changing the Remote panel controls outside the Remote sessions toolbar.
- Any backend, API, data or logic changes.

## Further Notes

Covers ticket `201MABJJ2J4WHF1BJ4PX8MYX0CT` (buttons to the right).
