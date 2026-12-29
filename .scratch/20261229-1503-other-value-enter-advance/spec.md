**Status:** done

## Problem Statement

In a pending **Question Form**, picking a single-select radio option advances the card to the next
active question, but typing an answer in the "Other value" input and pressing Enter does not move the
form forward. The user must reach for the header next arrow after committing a custom answer.

## Solution

Pressing plain Enter in the single-select "Other value" input of a pending **Question Form**, when
the input holds a non-whitespace value, stores the value and advances the card to the next active
question when one exists. Empty or whitespace-only input, modified Enter, IME composition, and other
inputs leave the pager where it is. On the last active question, or a single-question form, Enter
stores the value and stays on the question without submitting or dismissing.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user who typed a custom answer in "Other value", I want pressing Enter to store
   the answer and move to the next question, so that I do not need an extra click on the header
   arrow.
2. As an Agent Chat user on the last active question, I want pressing Enter in "Other value" to stay
   on that question, so that I can review the answer and press Submit.
3. As an Agent Chat user on a single-question form, I want pressing Enter in "Other value" to stay
   with Submit and Dismiss, so that the form does not move or submit unexpectedly.
4. As an Agent Chat user who pressed Enter with an empty or whitespace-only "Other value" input, I
   want the form not to advance, so that an accidental empty Enter does not skip the question.
5. As an Agent Chat user typing with an IME or with modifier keys held, I want Enter not to advance,
   so that text composition and shortcuts are not interrupted.
6. As an Agent Chat user on a multi-question form, I want Enter to advance by one active question
   only and compute conditional visibility from the stored custom value, so that hidden questions
   are skipped and the pager stays accurate.
7. As an Agent Chat user who went back and entered another custom value, I want Enter to advance
   again when a next active question exists, so that the corrected answer moves forward.
8. As an Agent Chat user with several pending forms, I want each card to advance independently, so
   that Enter in one form does not move another.
9. As an Agent Chat user, I want Enter in "Other value" never to submit or dismiss a form, so that
   Submit and Dismiss remain explicit actions.
10. As a keyboard or screen-reader user, I want the counter, arrow states, values and footer actions
    to follow the same pager rules after Enter advances, so that navigation state stays accurate.
11. As an Agent Chat user answering a multiselect, boolean, number or plain text question, I want
    those inputs unchanged, so that only the single-select "Other value" input changes behavior.
12. As an Agent Chat user typing or blurring "Other value" without pressing Enter, I want the input
    to keep its current store and re-render behavior without advancing, so that editing is not
    interrupted.

## Implementation Decisions

- **Scope**: only the "Other value" custom text input of a single-select string question with
  options in a pending **Question Form** gains Enter handling. Multiselect checkboxes and their
  custom comma-separated input, boolean checkboxes, number/integer inputs, plain text/email/url/date
  inputs and external nodes keep their current behavior.
- **Trigger**: the keydown of the single-select "Other value" input. Input and change events keep
  their current store and re-render behavior and do not advance.
- **Key rule**: mirror the Agent Chat composer rule. Ignore non-Enter keys, modified Enter
  (Shift/Ctrl/Meta/Alt) and IME composition (`isComposing` or `keyCode` 229). A plain Enter with a
  non-whitespace value (trimmed non-empty) is handled; prevent default only when handled.
- **Order of operations**: on handled Enter, store the input's current value first (clearing its
  field error), recompute the active question list from the updated values through the existing
  advance rule, move one active question forward when a next one exists, clamp to the current
  question on the last active question or single-question form, and render through the existing form
  render path.
- **Non-advancing Enter**: plain Enter with an empty or whitespace-only value, modified Enter and IME
  composition do nothing and do not prevent default.
- **No submit or dismiss**: handled Enter never submits or dismisses the form and never changes
  validation rules or footer visibility.
- **Per-form independence**: only the form whose input received Enter changes its pager index.
- **No backend, API, storage or opencode boundary change**: local UI interaction only.

## Testing Decisions

A good test checks observable behavior at an agreed seam and fails when the behavior reverts.

- **Pure frontend logic seam**: add a pure key-action helper carrying the single-select "Other value"
  key rule — plain Enter with trimmed non-empty value advances, empty/whitespace stays, modified
  Enter and IME composition ignore, non-Enter ignores — and extend the existing node `node:test`
  frontend logic suite. Catches the key/value rule itself; misses DOM wiring.
- **Embedded page DOM seam**: extend the existing inline-script fake-DOM Question Form harness tests:
  Enter with a custom value stores it, advances one active question, prevents default, and never
  submits; Enter stays on the last question and on a single-question form; empty/whitespace and
  modified/IME Enter do not advance; conditional questions land on the next active question after
  the stored custom value; multiple forms advance independently; input/change events on "Other
  value" still do not advance; multiselect, boolean and typed inputs remain unchanged. Update the
  existing test that asserts the "Other value" input never advances to reflect the new Enter
  contract.
- **Prior art**: existing Question Form logic tests and pending Question Form fake-DOM harness tests
  in the frontend test suite.
- **Browser check**: the behavior is covered by the fake-DOM harness; a real browser check is
  optional unless the user asks for one, following frontend verification.

## Contracts

### Data

N/A — no table, stored record or payload shape changes. No store key is addressed; question form
values stay the existing in-memory per-form value map.

### Interfaces

N/A — no API or message contract changes; this is local Question Form UI interaction.

### Config

N/A — no configuration knob is added or changed.

## Invariants

- A handled Enter stores the custom value exactly as the existing input path does before any pager
  movement.
- The pager index always stays within the active question list; an advance moves by exactly one
  active question and only when a next one exists.
- Enter in "Other value" never submits or dismisses a Question Form.
- Only a plain Enter with a non-whitespace value in the single-select "Other value" input changes
  the pager index; other inputs and other events never do.
- Each pending form's pager index is independent.
- The form render, validation, Submit error jump and footer visibility paths stay unchanged.

## States and failure

The pager keeps its existing per-form index state and clamped active-question list. Enter advance is
derived from the key event and the input value, not a stored flag. With no next active question
there is no failure and no movement; the value is still stored and rendered. No lock, cache or
cross-system write is involved: the UI owns the ordering — store the value, then advance and
render.

## Boundaries

N/A — no external system, cache, lock or cross-system write is involved. Local UI state only.

## Required Skills

None beyond the repo's `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] Pressing plain Enter in the single-select "Other value" input with a non-whitespace value
      stores the value and advances one active question when a next one exists.
- [x] A handled Enter prevents default and never submits or dismisses the form.
- [x] Pressing Enter on the last active question or a single-question form stores the value and
      stays on that question with Submit and Dismiss unchanged.
- [x] Pressing Enter with an empty or whitespace-only value does not advance.
- [x] Modified Enter and IME composition do not advance.
- [x] Conditional questions land on the next active question computed from the stored custom value;
      multiple pending forms advance independently.
- [x] Typing or blurring "Other value" without Enter still does not advance, and multiselect,
      boolean and other typed inputs stay unchanged.
- [x] Automated frontend logic and DOM-harness tests cover the new Enter behavior and pass; existing
      tests reflect the new contract.

## Out of Scope

- Auto-advancing from plain text, number, date, email, url, multiselect, boolean or external fields.
- Changing the multiselect custom comma-separated input or adding Enter handling there.
- Auto-submitting or auto-dismissing a form, or changing validation rules, required-field behavior
  or the first-invalid-question jump target.
- Changing the header arrows/counter, footer actions or conditional question logic.
- Backend endpoints, form payloads, storage or settled read-only Question Form cards.
- Editing the shipped spec `20261225-1528-advance-on-option-select`.

## Further Notes

Reported by the user on ticket `201MB06TVECWM7DZBMK0SCRW84N` with a screenshot of the "Other value"
input. This change modifies shipped behaviour covered by
`.scratch/20261225-1528-advance-on-option-select/spec.md`, so it gets its own record directory; the
shipped spec stays frozen.
