**Status:** done

## Problem Statement

In a pending **Question Form** with several questions, picking an option still requires a separate
click on the header next arrow to reach the next question. Users expect choosing an answer to move
the form forward on its own, as long as they can still go back to change a wrong pick.

## Solution

Choosing a single-select radio option in a pending Question Form advances the card to the next
active question automatically when one exists. The answer is stored first and the card renders the
next question. On the last active question the selection stays on that question, where the footer
actions already show. The "Other value" text input, multiselect checkboxes, boolean checkboxes and
other typed inputs do not advance. The previous arrow stays available, keeps the answers already
entered, and a changed pick on an earlier question advances again when a next question exists.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user answering a multi-question Question Form, I want selecting a radio option
   to advance to the next question, so that I do not need an extra click on the header arrow.
2. As an Agent Chat user on the last question, I want selecting a radio option to stay on that
   question, so that I can review the choice and press Submit.
3. As an Agent Chat user who typed a custom answer in "Other value", I want the input to keep
   focus without advancing, so that typing and editing a custom answer is not interrupted.
4. As an Agent Chat user answering a multiselect question, I want checking an option not to
   advance, so that I can pick several options first.
5. As an Agent Chat user answering a boolean or typed-input question, I want those controls to
   stay as they are, so that only radio options change behavior.
6. As an Agent Chat user who went back and picked a different radio option, I want it to advance
   again when a next question exists, so that the corrected answer takes me forward.
7. As an Agent Chat user on a single-question form, I want no pager movement, so that the form
   behaves exactly as today.
8. As an Agent Chat user with conditional questions, I want the advance to land on the next active
   question after the new answer is stored, so that hidden questions are not shown.
9. As an Agent Chat user with several pending forms, I want each card to advance independently, so
   that choosing an option in one form does not move another.
10. As a keyboard or screen-reader user, I want selecting a radio option by keyboard to advance the
    same way, with the counter and arrow states still accurate.
11. As an Agent Chat user, I want no form to submit on option selection, so that Submit remains an
    explicit action on the last question.

## Implementation Decisions

- **Trigger**: the `change` of a single-select radio option (a string field with options) in a
  pending Question Form triggers the advance, the same event that already stores the answer.
- **Order of operations**: store the selected value first, recompute the active question list from
  the updated values, then move from the current active index to the next index when one exists.
  Clamp to the last active index when the current question is the last one. Keep the existing render
  path so values, validation messages, conditional visibility and footer actions follow the same
  rules as today.
- **Next question only**: advance by one active question, never skip to the last one, never submit,
  and never advance past the last active question.
- **Going back**: the previous arrow and its stored per-form index stay as today. Choosing a radio
  option after going back advances again when a next active question exists; choosing a different
  option on an earlier question does not reset later answers.
- **Non-triggering controls**: the "Other value" text input, multiselect checkboxes, boolean
  checkboxes, number/integer/text/email/url/date inputs and external read-only nodes do not
  advance. The "Other value" input keeps its current focus and re-render behavior.
- **Single and empty forms**: a single-question form, a form with zero active questions, and a
  form on its clamped last question have no next question, so selection leaves the index where it
  is.
- **Unchanged navigation**: the header previous/next arrows, `current / total` counter, disabled
  states, no-wrap bounds and footer action visibility rule stay as they are.
- **Per-form independence**: the advance updates only the pager index of the form whose option was
  selected.
- **No backend, API, storage or opencode boundary change**: local UI interaction only.

## Testing Decisions

A good test checks observable behavior at an agreed seam and fails when the behavior reverts.

- **Pure frontend logic seam**: extend the existing node `node:test` frontend logic suite for the
  pager/advance helper carrying the target-index rule: next index when one exists, unchanged on the
  last index, clamped after conditional active-list changes, and a single-question or empty list.
  Catches the rule itself; misses DOM wiring.
- **Embedded page DOM seam**: extend the existing inline-script fake-DOM harness tests for pending
  Question Forms: selecting a radio option stores its value and renders the next question; the last
  question stays with Submit/Dismiss; the "Other value" input does not advance; multiselect,
  boolean and typed inputs do not advance; going back and picking another option advances again;
  conditional questions land on the next active question; multiple forms advance independently;
  selecting an option never submits the form. Existing tests that assume selection stays on the
  same question are updated to the new contract.
- **Prior art**: existing Question Form logic tests and pending Question Form DOM harness tests in
  the frontend test suite.
- **Browser check**: the change is a pager advance rule covered by the DOM harness; a real browser
  check is optional unless the user asks for one, following frontend-verification.

## Contracts

### Data

N/A — no table, stored record or payload shape changes.

### Interfaces

N/A — no API or message contract changes; this is local Question Form UI interaction.

### Config

N/A — no configuration knob is added or changed.

## Invariants

- Selecting a radio option stores its answer exactly as today before any pager movement.
- The pager index always stays within the active question list; an advance moves by exactly one
  active question and only when a next one exists.
- No option selection submits or dismisses a Question Form.
- The "Other value" input, multiselect, boolean and typed inputs never change the pager index.
- Each pending form's pager index is independent.

## States and failure

The pager keeps its existing per-form index state and clamped active-question list. Auto-advance is
derived on selection, not a stored flag. With no next question there is no failure and no movement.
The existing validation, Submit error jump and conditional-question recomputation paths are
unchanged; a validation jump behaves as today.

## Boundaries

N/A — no external system, cache, lock or cross-system write is involved. Local UI state only.

## Required Skills

None beyond the repo's `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] Selecting a single-select radio option in a multi-question pending Question Form stores the
      answer and advances to the next active question.
- [x] Selecting a radio option on the last active question stays there and shows the footer
      actions as today.
- [x] Going back to an earlier question keeps answers and selecting another radio option advances
      again when a next question exists.
- [x] Typing or committing the "Other value" custom input does not advance.
- [x] Multiselect checkboxes, boolean checkboxes and typed inputs do not advance.
- [x] Conditional questions land on the next active question after the stored answer.
- [x] Single-question and zero-active-question forms do not advance.
- [x] Multiple pending forms advance independently; selecting an option never submits the form.
- [x] The header arrows, counter, disabled states, footer visibility and validation behavior stay
      unchanged.
- [x] Automated frontend logic and DOM-harness tests cover the new auto-advance behavior and pass;
      existing tests reflect the new contract.

## Out of Scope

- Changing validation rules, required-field behavior, or the first-invalid-question jump target.
- Auto-advancing from text, number, date, email, url, multiselect, boolean or external fields.
- Auto-submitting or auto-dismissing a form.
- Changing the header arrows/counter, footer actions or conditional question logic.
- Backend endpoints, form payloads, storage or settled read-only Question Form cards.

## Further Notes

Reported by the user on ticket 201MAP1E14QFZKYY98QWYQQYDQE after the Question Form pager and Submit
gate changes merged. This change modifies shipped behaviour and gets its own record directory; the
shipped pager specs stay untouched.
