**Status:** done

## Problem Statement

On a phone, the Agent Chat dialog and the ticket dialogs (Create Ticket, View Ticket including its
Comments mode, and Edit Ticket including its Diff and Review modes) keep their desktop-style
rounded floating layout with a visible margin around the edges. That margin wastes screen space that
the user needs for the conversation and ticket content.

In the pending Question Form card shown inside Agent Chat, question groups sit too close together:
each question title is only slightly different in weight from an option label, the gap between
questions is tiny, and options are packed together. The user finds it hard to tell where one
question ends and the next begins, and a question title can read as if it were an option itself.

This change covers two tickets together: `201MA9R2V8HQZJT08Y47DM2QTJB` (chat full screen on
mobile) and `201MA9R0PKXCRG7WDFRSEFAVTH5` (questions too close).

## Solution

On narrow screens (the existing `max-width: 48rem` breakpoint), the Agent Chat dialog and the three
ticket dialogs go full-screen: edge-to-edge width and full dynamic viewport height, no margin, no
rounded corners, no viewport-height cap. Their headers and footers stay fixed at the top and bottom
of the screen, the dialog body takes the remaining height and scrolls, and the safe-area insets pad
the dialog chrome without changing the page's viewport meta tag. Desktop dialog layout and the other
dialogs (Confirm, Add/Edit Home Option, Image Preview, New Picker) stay as they are.

In every pending Question Form card, on both desktop and narrow screens, each question group is
separated from the next by a subtle divider and a larger vertical gap, the question title is larger
and bolder than option text, the optional question description sits clearly between its title and
options, and options have more space between rows. Settled Question cards keep their compact
history styling.

## Repos

- ticketbox — base `main`

## User Stories

1. As a phone user, I want Agent Chat to open full-screen edge-to-edge, so that the transcript and
   composer use the whole phone screen instead of losing space to dialog margins.
2. As a phone user, I want the Create Ticket dialog to open full-screen, so that I have maximum
   room to write a ticket on my phone.
3. As a phone user, I want the View Ticket dialog, including its Comments mode, to open full-screen,
   so that ticket details and comments are readable with more space and no horizontal overflow.
4. As a phone user, I want the Edit Ticket dialog, including its Diff and Review modes, to open
   full-screen, so that diffs and edit fields fit the screen and footer actions remain reachable.
5. As a phone user, I want a full-screen dialog to fill the dynamic viewport height, so that it
   adapts when the browser toolbars hide or show instead of leaving a gap or covering content.
6. As a phone user with a notched or home-indicator device, I want dialog headers and footers padded
   by safe-area insets where the platform provides them, so that content never sits under the notch
   or home indicator.
7. As a phone user, I want dialog headers and footers to stay fixed while only the body scrolls, so
   that Close and primary actions remain visible while reading long content.
8. As a desktop user, I want every dialog to keep its current rounded, centered, capped layout, so
   that the mobile change does not alter desktop use.
9. As a phone user, I want the Confirm, Home Option, Image Preview and New Picker dialogs to stay
   compact, so that small prompts still read as small dialogs.
10. As a user, I want dialog open/close behaviour to keep working: modal focus, Escape, backdrop
    close, scroll lock, stacked dialogs and the unsaved-edits picker.
11. As a user answering a pending Question Form, I want each question group separated by a subtle
    divider and a larger vertical gap, so that I can tell at a glance where one question ends and the
    next begins.
12. As a user answering a pending Question Form, I want the question title styled distinctly from
    option labels with a larger, bolder font and clear spacing above its options, so that I never
    mistake a question title for an option.
13. As a user answering a pending Question Form, I want the optional question description or prompt
    to sit clearly between its title and options, so that the question reads in order.
14. As a user answering a pending Question Form, I want more space between option rows while each
    option description stays attached to its own option, so that options are easy to scan and pick.
15. As a user answering a pending Question Form with any field type — radio options, checkboxes,
    text, number, date, select, or custom "Other value" input — I want the same clearer hierarchy
    and spacing, so that every question is equally readable.
16. As a desktop user, I want the pending Question Form readability fix too, so that question
    hierarchy is consistent on every screen size.
17. As a user reading settled questions in chat history, I want settled Question cards to stay
    compact as they are today, so that history does not become visually heavy.

## Implementation Decisions

- Full-screen mode applies only under the existing narrow-screen media query (`max-width: 48rem`).
  It covers exactly these dialogs: Agent Chat, Create Ticket, View Ticket (including its Comments
  mode), and Edit Ticket (including its Diff and Review modes). All other dialogs remain unchanged.
- A full-screen narrow dialog uses edge-to-edge geometry: width `100vw` with no maximum width,
  height `100vh` fallback then `100dvh`, no maximum height cap, zero margin, zero border radius,
  and pinned to the viewport edges so the native dialog's user-agent margins and caps do not
  override it.
- In full-screen mode the dialog stays a flex column: its header and footer do not shrink, and the
  dialog body takes the remaining height (`flex: 1 1 auto`) with `min-height: 0` and vertical
  scrolling. The existing Agent Chat fixed-header/composer/footer layout rules continue to apply.
- Safe-area padding is added to dialog header, body and footer with zero fallbacks, e.g.
  `calc(<existing padding> + env(safe-area-inset-top, 0px))`. The page viewport meta tag stays
  `width=device-width, initial-scale=1`; `viewport-fit=cover` is not added, so the insets evaluate
  to zero where the browser does not expose them.
- The full-screen width override must beat the existing per-dialog width rules and mode-specific
  widths (View Comments, Edit Diff, Edit Review). Desktop dialog rules stay outside the narrow media
  query and are not modified.
- Pending Question Form readability rules are base styles (outside the narrow media query), so they
  apply on every viewport:
  - The pending question field title uses a larger, bolder size than option text (15px weight 700
    against the existing 13px option text).
  - The question field stack separates adjacent question groups with a larger gap and a subtle top
    divider (border in the existing soft-border colour plus top padding) only between groups, never
    above the first group.
  - The gap between a question title/description and its options, and between option rows, grows
    from the current 4px to a clearly larger spacing (8px for option rows, at least 8px between
    title/prompt and options).
  - Option text remains 13px with descriptions at 12px muted; each option row keeps its
    radio/checkbox on the left with the option label and description stacked beside it.
- Settled Question cards keep their current styles and compact spacing; their title/prompt classes
  are not restyled by the pending form rules.
- No data, API, schema or configuration changes. All changes are frontend CSS/markup presentation.

## Contracts

### Data

N/A — no data shapes, tables or storage change.

### Interfaces

N/A — no HTTP or message interface changes.

### Config

N/A — no configuration keys or defaults change.

## Invariants

- Desktop dialog geometry, typography and backdrop behaviour stay as before.
- Only Agent Chat, Create Ticket, View Ticket and Edit Ticket become full-screen under the 48rem
  breakpoint; Confirm, Home Option, Image Preview and New Picker never match the full-screen rules.
- Every full-screen dialog has exactly one scrolling region: its body. Headers and footers stay
  visible.
- No horizontal page or dialog overflow at any narrow viewport width.
- Pending Question Form changes apply on all viewports; settled Question cards stay compact.
- No backend, API, database schema or config change is introduced.

## States and failure

No new states or failure paths. Dialog open, close, Escape, backdrop close, focus, scroll lock,
stacked dialogs and unsaved-edits handling behave as today. Long content scrolls inside the dialog
body; header/footer stay fixed. No retries, fallbacks or degraded modes are added beyond the `100vh`
fallback before `100dvh` and zero fallbacks in `env()`.

## Boundaries

- **Frontend presentation only** — the embedded ticketbox frontend owns all layout and styling
  changed here. No server, opencode API, data store or external system is read or written
  differently. There is no lock, cache or orchestration boundary to name; none is added.

## Testing Decisions

- Tests assert observable CSS/layout contract at the existing frontend source seam, not internal
  helper details. Prior art: the existing narrow-screen CSS contract tests in the frontend Node test
  suite, which read the embedded page and match narrow versus desktop CSS rule blocks.
- Extend the frontend Node test suite with contract tests that fail before the change (TDD red):
  - Narrow Agent Chat, Create Ticket, View Ticket (including Comments) and Edit Ticket (including
    Diff and Review) rules use edge-to-edge full-screen geometry: full viewport width, `100dvh`
    with `100vh` fallback, no max-height cap, zero margin and zero border radius.
  - Full-screen dialog body takes remaining height and scrolls; header and footer stay fixed.
  - Dialog header/footer/body safe-area padding uses `env(safe-area-inset-*)` with zero fallbacks,
    and the viewport meta tag stays unchanged.
  - Confirm, Home Option, Image Preview and New Picker are not covered by the full-screen selector
    list.
  - Desktop rules remain intact outside the narrow media query: per-dialog widths, rounded corners,
    and the existing Agent Chat desktop sizing.
  - Pending Question Form base styles give the question title a larger/bolder size than option
    text, add a larger gap and a divider only between adjacent question groups, and widen option
    row spacing; these rules live outside the narrow media query so they apply on desktop too.
  - Settled Question card rules are unchanged by the pending form selectors.
- Update the existing narrow Agent Chat height test from the old 94svh sheet expectation to the new
  full-screen expectation; do not leave a stale assertion.
- Commands: `node --test scripts/frontend-test.js` for the focused seam; `./scripts/check.sh` as
  the final gate. No browser is opened for this verification; a manual iPhone check after install
  remains the user's visual confirmation.

## Required Skills

None — AGENTS.md already covers the repo's required skills.

## Acceptance Criteria

- [x] Under the 48rem narrow breakpoint, Agent Chat opens full-screen edge-to-edge: full viewport
      width, dynamic viewport height (`100dvh` with `100vh` fallback), zero margin, zero border
      radius, and no maximum height cap.
- [x] Create Ticket, View Ticket (including Comments mode) and Edit Ticket (including Diff and
      Review modes) also open full-screen with the same geometry on narrow screens.
- [x] Each narrow full-screen dialog keeps its header and footer visible while its body takes the
      remaining height and scrolls; long content does not overflow horizontally.
- [x] Narrow full-screen dialog header, body and footer add safe-area inset padding with zero
      fallbacks, and the viewport meta tag is unchanged.
- [x] Desktop dialogs keep their current rounded, centered, width-capped layout, and the other
      dialogs (Confirm, Home Option, Image Preview, New Picker) stay compact on narrow screens.
- [x] Dialog open/close, Escape, backdrop, scroll lock, stacked dialogs and unsaved-edits flows
      still work.
- [x] In every pending Question Form card, adjacent question groups are separated by a subtle
      divider and a larger gap, with no divider above the first group.
- [x] The question title is visibly distinct from option text (larger and bolder), with a clear gap
      from its description and options.
- [x] Option rows have more vertical spacing while each option description stays beside its own
      label; all pending question field types and the custom "Other value" input follow the same
      hierarchy and spacing.
- [x] Pending Question Form spacing applies on desktop and narrow screens; settled Question cards
      remain visually unchanged.
- [x] Updated frontend CSS contract tests pass and `./scripts/check.sh` passes.

## Out of Scope

- Full-screen treatment for Confirm, Add/Edit Home Option, Image Preview or New Picker dialogs.
- Changing desktop dialog layout, widths or backdrop blur.
- Settled Question card restyling.
- Adding `viewport-fit=cover` or changing main page chrome safe-area padding.
- Backend, API, database schema, configuration, remote access or authentication changes.
- Changes to Agent Chat transcript scrolling, message rendering, composer behaviour or the Agents
  table.

## Further Notes

The earlier shipped specs for the narrow iPhone dialog layout, mobile Agent Chat layout and the
Agent Chat Question Form are frozen; this change gets its own record and leaves those specs
untouched. The full-screen mobile dialogs item was explicitly listed as out of scope in the mobile
Agent Chat layout spec. The Question Form issue was reported from an iPhone screenshot showing the
pending form inside Agent Chat.
