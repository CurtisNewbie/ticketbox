**Status:** done

## Problem Statement

In the Agent Chat, a pending **Question Form** with more than one question stacks every question
vertically. To answer a multi-question form the user must scroll down through the whole card, and
on a tall or narrow screen the later questions sit below the fold. Coding tools such as the
opencode TUI present one question at a time instead: the user switches between questions with
small left and right arrows, answers one, and moves on to the next without scrolling.

## Solution

A pending **Question Form** card with more than one active question shows one question at a time.
The card header keeps its title and description and gains a small pager on the right — a previous
arrow, a `current / total` indicator, and a next arrow. Arrows move between questions; they are
disabled at the first and last question and never wrap. Submit and Dismiss remain in the footer on
every question.

A form with one active question keeps today's layout with no pager. Settled read-only Question Form
cards in the transcript stay stacked as before.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user answering a question form with several questions, I want to see one
   question at a time, so that I can answer it without scrolling down the card.
2. As an Agent Chat user, I want small previous and next arrow buttons beside a `1 / 3` indicator in
   the card header, so that I can switch questions left and right like in the opencode TUI.
3. As an Agent Chat user, I want to know which question I am on and how many there are, so that I
   can tell how much of the form is left.
4. As an Agent Chat user, I want the previous arrow disabled on the first question and the next
   arrow disabled on the last question, so that the boundaries are obvious and I do not wrap around
   by accident.
5. As an Agent Chat user, I want selecting an answer to keep me on the current question, so that I
   can check my choice or change it before moving on.
6. As an Agent Chat user, I want to move forward or backward at any time, even while a required
   question is still unanswered, so that I can see all questions and answer them in any order.
7. As an Agent Chat user, I want Submit and Dismiss available on every question, so that I can
   submit or dismiss from anywhere in the form.
8. As an Agent Chat user who presses Submit with an invalid answer on a later question, I want the
   card to jump to the first invalid question and show its error, so that I can find and fix it
   without hunting through questions.
9. As an Agent Chat user answering a single-question form, I want the layout to stay exactly as it
   is today, so that nothing changes for the common case.
10. As an Agent Chat user, I want a conditional question that appears or disappears as my answers
    change to update the pager count and keep a valid question visible, so that I never land on a
    blank or missing question.
11. As an Agent Chat user, I want my chosen question within the form to survive the card
    re-rendering and pending-form refreshes in the same chat session, so that answering a question
    or a background refresh does not jump me back to the first question.
12. As an Agent Chat user reading the transcript, I want settled Question Form cards to stay
    stacked as read-only records, so that history stays as it is today.
13. As an Agent Chat user with more than one pending form in the chat, I want each card to keep its
    own pager, so that switching in one card does not affect another.
14. As a keyboard or screen-reader user, I want the arrow buttons to have accessible names for
    previous and next question, so that I can tell what they do.
15. As an Agent Chat user on a narrow or mobile layout, I want the pager and the question controls
    to fit without horizontal overflow, so that paging works on the same screens I use today.
16. As an Agent Chat user, I want switching questions to leave the chat transcript at its current
    scroll position, so that the card does not jump around while I page through it.

## Implementation Decisions

- **Scope of paging**: paging applies to every pending Question Form card whose active question
  list has more than one entry. Active questions are exactly the fields the card renders today, in
  field order: not hidden, when-condition currently satisfied by the current values, including
  external fields. Single-question forms (one active question) render exactly as today, with no
  pager and no counter. Settled read-only cards are unchanged and stay stacked.
- **Pager state ownership**: the pager state (the current question index) is per pending form id
  and lives in the Agent Chat page state alongside the existing form values and errors. A newly
  seen form starts at the first question. Re-rendering the card (for example after an option
  change) and refreshing the pending-form data for the same form in the same chat session keep the
  index. Closing or reopening the chat may start over at the first question. No backend change and
  no persistence across page reload is required.
- **Clamping**: after the active list changes (conditional field shown or hidden), the current
  index is kept when the question at that index is still active; otherwise it is clamped into the
  active list (beyond the end becomes the last question, below the start becomes the first). It
  never resets to the first question merely because the form data refreshed.
- **Header controls**: when the active question list has more than one entry, the card header shows
  the existing title on the left and a pager on the right: a previous arrow button, the position
  indicator written `current / total` with 1-based numbers, and a next arrow button. The previous
  arrow is disabled on the first question; the next arrow is disabled on the last; there is no
  wrap-around. The arrow buttons carry accessible names for previous question and next question.
  The form description (when present) stays under the header as today.
- **Question step content**: the card body renders only the current active question: its label,
  its description (when present), its control (single-select options, multiselect, boolean,
  text/number/integer, or external node) and its inline field error — the same rendering the field
  has today. Form title and description are not repeated per question.
- **Footer actions**: Submit and Dismiss stay in the card footer on every question, unchanged in
  text and behavior. There is no Next or Submit swap; the header arrows alone move between
  questions. Pending, error, and busy labels/disabled states follow today's behavior.
- **Navigation and validation**: previous and next arrows are always enabled between the ends,
  regardless of whether the current question is answered. Choosing an option or editing a text
  field does not auto-advance. No keyboard arrow-key shortcut is added; only the arrow buttons
  switch questions. Submit validates the whole form as today; when validation fails, the card
  shows the card-level error as today and switches the pager to the first invalid question in
  active field order, leaving that question's inline error visible. Hidden, inactive, and external
  fields stay excluded from validation as today.
- **Conditional fields**: field visibility and validation rules continue to come from the current
  values. Changing a value that activates or deactivates fields recomputes the active question
  list and pager count; the clamping rule above keeps the view on a valid question.
- **Transcript position**: switching questions within a card keeps the chat transcript at its
  current scroll position; opening a chat with a pending question still uses the existing
  pending-question start scroll behavior.
- **Visual fit**: pager controls and the current question's controls fit the existing card width
  on desktop and mobile without horizontal scrolling; disabled arrows are visibly disabled.
- **No backend, API, storage, or opencode boundary change**: this is presentation and local UI state
  only. The existing DOM-rendered question form card and the existing form values, errors, and
  pending state flow are extended in place rather than rebuilt.

## Testing Decisions

A good test checks observable behavior at an agreed seam and fails when the behavior reverts; it
does not reach into private helpers or assert incidental DOM structure beyond the agreed contract.

- **Pure frontend logic seam**: the ticketbox frontend logic module exposes the pager behavior as
  pure functions over a form view, current values, current index, and last submit errors: active
  question list in field order, index clamp on active-list change, previous/next enabled state and
  bounds, counter numbers, and the index to show after a failed validation (first invalid active
  question, or unchanged when none). Test these through the existing node `node:test` frontend
  logic suite, matching the style of the existing Question Form logic tests. Catches paging,
  filtering, clamping, and error-jump regressions; misses DOM wiring and visual layout.
- **Embedded page DOM seam**: extend the existing inline-script test harness for the embedded page
  (vm sandbox with a minimal fake DOM, as used by current Agent Chat composer and dialog tests) to
  assert: a multi-question pending form renders one question with header previous/next buttons and
  `1 / N` indicator, disabled states at the ends don't fire navigation, single-question forms
  render no pager, Submit/Dismiss remain, a failed Submit navigates to the first invalid question
  with its error, conditional questions update the count/clamp, and the chosen question survives a
  re-render of the same form. Catches wiring regressions; misses pixel-level layout.
- **Browser verification**: because real layout, mobile width, and touch/click feel cannot be
  settled by the DOM harness, a browser check on isolated data and a separate port is done per
  frontend-verification, asking the user before opening a browser. Verify the header arrows,
  disabled states, question switching without scrolling, mobile fit, and submit-error jump.
- **Prior art**: existing Question Form logic tests, existing Agent Chat composer/scroll DOM
  harness tests, and existing frontend UI verification runs in this repo.

## Required Skills

None beyond the repo's `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] A pending Question Form card with two or more active questions shows only the current
      question's label, description, control, and inline error in its body.
- [x] The card header shows the existing title plus previous arrow, `1 / N` indicator, and next
      arrow when the active question list has more than one entry; single-question forms show no
      pager or counter.
- [x] Previous is disabled on the first question and next is disabled on the last; arrows never
      wrap; each moves to the adjacent question.
- [x] Submit and Dismiss remain present and functional on every question.
- [x] Selecting or typing an answer does not auto-advance; no keyboard arrow shortcut is added.
- [x] Previous/next work while required questions are unanswered; Submit validates the whole form
      and, on failure, shows the card-level error and switches to the first invalid active question
      with its inline error.
- [x] Conditional fields appearing or disappearing update the active count and clamp the current
      index to a valid active question without resetting to the first question on data refresh.
- [x] The current question index survives re-rendering and pending-form data refresh for the same
      form in the same chat session; a new form starts at the first question.
- [x] Settled read-only Question Form cards stay stacked and unchanged.
- [x] Multiple pending forms in one chat keep independent pager state.
- [x] Arrow buttons expose accessible names for previous question and next question.
- [x] Layout fits desktop and mobile widths without horizontal overflow; disabled arrows appear
      disabled.
- [x] Switching questions keeps the chat transcript scroll position stable.
- [x] Automated frontend logic and DOM-harness tests cover the agreed seams and pass.
- [x] Browser check on isolated data confirms paging behavior, error jump, and mobile layout.

## Out of Scope

- Changing settled read-only Question Form cards or transcript history rendering.
- Changes to the opencode question tool, form payloads, backend endpoints, storage, or validation
  rules.
- Keyboard arrow-key shortcuts, swipe gestures, or auto-advance on selection.
- Restyling the question form beyond the pager controls and one-question-at-a-time layout.
- Changing Submit/Dismiss semantics or adding new form actions.

## Further Notes

This change modifies shipped behaviour covered by the frozen Question Form spec; it gets its own
record directory and leaves that spec untouched. The ticket for this work is "question tool switch
questions" in ticketbox.
