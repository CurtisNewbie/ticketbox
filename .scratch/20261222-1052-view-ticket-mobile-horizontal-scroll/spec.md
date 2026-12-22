**Status:** done

## Problem Statement

On a mobile device, the View Ticket dialog (including its Comments view) can pan or scroll sideways
when swiped horizontally. The dialog body scrolls vertically, but its computed horizontal overflow
allows sideways movement, and content that can be wider than a narrow viewport — long unbroken text,
the Follow-Up reference button, inputs, comment metadata/actions, image labels and footer actions —
is not consistently constrained to the dialog width. The result is a sideways-sliding dialog that
feels broken on a phone.

## Solution

On narrow screens (`max-width: 48rem`), make the View Ticket dialog's body vertical-scroll only,
with horizontal overflow locked and horizontal pan gestures disabled. Constrain and wrap every
piece of View Ticket dialog content to the dialog width so nothing extends past the viewport.

- Lock the View Ticket dialog body against horizontal scrolling and panning on narrow screens:
  horizontal overflow hidden/clipped and touch panning restricted to the vertical axis.
- Wrap or constrain long text and controls to the dialog width: long unbroken title, description,
  comment and agent-field text; the Follow-Up reference button; inputs and textareas; comment
  metadata and action rows; image thumbnails and labels; footer action buttons.
- Keep the existing vertical scrolling and sticky header/footer behaviour of the full-screen
  mobile dialog.
- Leave desktop View Ticket dialog layout and every other dialog (Create Ticket, Edit Ticket, Agent
  Chat, compact dialogs) unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user on a mobile device, I want the View Ticket dialog to move only vertically when I swipe
   inside it, so that the content does not slide sideways.
2. As a user on a mobile device viewing a ticket with a long title or description, I want the text
   wrapped within the dialog width, so that no content is cut off or drags the layout wider.
3. As a user on a mobile device viewing a ticket with long unbroken tokens (URLs, IDs), I want them
   wrapped, so that the dialog stays within the viewport.
4. As a user on a mobile device viewing comments, I want comment text, badges, timestamps and
   actions to fit the dialog width, so that comments do not push the dialog wider.
5. As a user on a mobile device viewing a ticket's images, I want thumbnails and their labels
   constrained and wrapped, so that long filenames do not overflow the dialog.
6. As a user on a mobile device viewing a follow-up ticket, I want the Follow-Up reference button to
   wrap within the dialog width, so that a long previous-ticket title does not widen the dialog.
7. As a user on a mobile device with an agent attached to the ticket, I want the agent details and
   footer actions to stay within the dialog width, so that the footer never forces horizontal
   overflow.
8. As a user on a mobile device, I want the View Ticket dialog header and footer to stay visible
   while the body scrolls vertically only.
9. As a user on a desktop browser, I want the View Ticket dialog layout to remain unchanged.
10. As a user on a mobile device using the Create Ticket, Edit Ticket or Agent Chat dialogs, I want
    their current layout to remain unchanged.

## Implementation Decisions

- Scope is the View Ticket dialog (including its Comments view) at the existing narrow-screen
  breakpoint `max-width: 48rem`.
- The dialog body becomes vertical-scroll only on narrow screens: horizontal overflow is hidden or
  clipped and horizontal touch panning is disabled, while vertical scrolling and overscroll
  containment stay as they are.
- Content is wrapped or constrained rather than clipped: long text uses anywhere wrapping, controls
  and media are capped at the dialog width, and rows that can hold several items wrap instead of
  overflowing.
- Footer action buttons may wrap onto a second row on narrow screens while keeping the existing
  button gap.
- No other dialog and no desktop layout is changed.

## Testing Decisions

- No new automated test seam is proposed: this is a static embedded HTML/CSS layout change with no
  logic layer. Existing `./scripts/check.sh` checks still guard the embedded assets.
- Layout verification at phone and desktop widths needs a browser check or manual review; a browser
  is opened only with the user's confirmation.

## Required Skills

None — `AGENTS.md` covers the repo.

## Contracts

### Data

N/A — not settled: no data shapes change.

### Interfaces

N/A — not settled: no API or message changes.

### Config

N/A — not settled: no configuration changes.

## Invariants

- On widths up to 48rem, the View Ticket dialog body never scrolls or pans horizontally.
- Every descendant of the View Ticket dialog body stays within the dialog's content box (nothing
  extends past the viewport width or clips text mid-word by overflow).
- Desktop View Ticket dialog and all other dialogs keep their current layout.

## States and failure

N/A — not settled: no state or failure transitions change.

## Boundaries

N/A — not settled: no external system is read or written; there is no lock or cache orchestration.

## Acceptance Criteria

- [x] On widths up to 48rem, the View Ticket dialog (including Comments) cannot scroll or pan
      horizontally; the body scrolls vertically only.
- [x] Long unbroken text in title, description, comments and agent fields wraps within the dialog
      width on narrow screens.
- [x] The Follow-Up reference button wraps within the dialog width on narrow screens.
- [x] Inputs, textareas, comment metadata/actions and footer action buttons stay within the dialog
      width on narrow screens.
- [x] Image thumbnails and labels are constrained and wrap within the dialog width on narrow
      screens.
- [x] Desktop View Ticket dialog layout is unchanged.
- [x] Create Ticket, Edit Ticket and Agent Chat dialogs are unchanged.
- [x] `./scripts/check.sh` passes on the integration worktree.

## Out of Scope

- Horizontal-scroll changes to Create Ticket, Edit Ticket, Agent Chat, or compact dialogs.
- Desktop layout changes.
- Backend, API, data or logic changes.

## Further Notes

Covers ticket `201MABJFB5JV4PQ4R1Q8QWYYQHR` (view ticket horizontal scroll on mobile device).
