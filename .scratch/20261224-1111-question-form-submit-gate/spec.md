**Status:** done

## Problem Statement

In a pending **Question Form** with several questions, Submit is shown on every question. A user
on the first or an early question can press Submit without ever reaching the later questions. The
validation rules still block unanswered required questions and jump to the first invalid one, but
questions that are optional, have defaults, or are otherwise valid can be submitted unseen, so the
user can miss the last few questions entirely.

## Solution

Submit is shown only on the last active question of a pending Question Form. On every earlier
question the footer shows Dismiss only, and the user reaches later questions with the header
arrows. On the last question the footer shows Submit and Dismiss as today. Single-question forms
(and forms with no active questions) are unchanged: their only step is the last step, so Submit
and Dismiss both show. Dismiss stays available on every question.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user answering a multi-question Question Form, I want Submit absent on
   non-last questions, so that I cannot finish the form before reaching the last question.
2. As an Agent Chat user on an early question, I want the footer to show only Dismiss, so that
   only the header arrows move me forward.
3. As an Agent Chat user on the last question, I want Submit and Dismiss in the footer, so that I
   can submit once I have reached the end.
4. As an Agent Chat user answering a single-question form, I want Submit and Dismiss exactly as
   today, so that the common case does not change.
5. As an Agent Chat user, I want Dismiss available on every question, so that I can dismiss the
   whole form at any time.
6. As an Agent Chat user whose Submit fails validation and jumps to an earlier invalid question,
   I want Submit hidden again until I return to the last question, so that the pager stays the
   single path through the form.
7. As an Agent Chat user whose answers add or remove conditional questions, I want Submit
   visibility to follow the active question list, so that reaching the last active question
   reveals Submit and losing that position hides it.
8. As an Agent Chat user with several pending forms, I want each card to gate Submit
   independently, so that moving in one form does not change another.
9. As an Agent Chat user on desktop or mobile, I want the footer actions to stay properly spaced
   and aligned when only Dismiss is present, so that the card does not collapse or shift.
10. As a keyboard or screen-reader user, I want Submit to appear only when it can act and remaining
    controls to stay reachable, so that there is no dead Submit button.
11. As an Agent Chat user, I want the header arrows, counter, disabled states, no-wrap navigation,
    and validation messages to stay as they are, so that this change only gates Submit.
12. As an Agent Chat user on a form with no active questions, I want Submit and Dismiss to stay
    available, so that the form does not become a dead end.

## Implementation Decisions

- **Submit visibility rule**: Submit renders only when the current question is the last active
  question (current index equals active count minus one), or when the form has no active questions
  (active count zero). For a single-question form the current question is the last question, so
  Submit stays as today. On every other step Submit is not rendered (not hidden with CSS and not
  merely disabled).
- **Footer on non-last steps**: the card footer contains Dismiss only, staying in the existing
  actions row with its existing gap and right alignment. Dismiss keeps its current text, pending
  label, and behavior on every step.
- **Header navigation unchanged**: the header previous/next arrows, `current / total` counter,
  disabled states, no-wrap bounds, and the active-question list (non-hidden, condition-satisfied,
  in field order, including external fields) are unchanged from the shipped Question Form pager.
- **Failed Submit path**: validation and the jump to the first invalid active question stay as
  today. After the jump the pager shows that question; Submit follows the visibility rule, so it
  disappears whenever the jumped-to question is not the last active question and reappears once
  the user returns to the last question.
- **Conditional changes**: field visibility continues to derive from current values; the active
  question list and clamped index recompute as today, and Submit visibility is derived from the
  resulting current index and active count on every render. It is not a stored flag.
- **Single and empty forms**: a single-question form and a form with zero active questions both
  keep Submit and Dismiss, matching today's behavior.
- **No backend, API, storage, or opencode boundary change**: presentation and local UI state only.
- **Per-form independence**: Submit gating follows each pending form's own pager state; multiple
  pending forms keep working independently.

## Testing Decisions

A good test checks observable behavior at an agreed seam and fails when the behavior reverts.

- **Pure frontend logic seam**: extend the existing node `node:test` frontend logic suite for any
  exported pager/visibility helper that carries the Submit visibility rule: multi-question non-last
  false, last true, single-question true, zero-active true, and after conditional active-list
  changes. Catches the rule itself; misses DOM wiring.
- **Embedded page DOM seam**: extend the existing inline-script fake-DOM harness tests for pending
  Question Forms: non-last steps render Dismiss without Submit; advancing to the last step renders
  Submit with Dismiss; single-question form renders both; failed Submit jumps to the first invalid
  question and removes Submit until returning to the last step; conditional change updates Submit
  visibility; Dismiss remains present on every step; multiple forms gate independently. Existing
  tests that assume Submit on every step are updated to the new contract. Catches wiring
  regressions.
- **Prior art**: existing Question Form logic tests and pending Question Form DOM harness tests in
  the frontend test suite.
- **Browser check**: the change is a footer-button presence rule covered by the DOM harness; a
  real browser check is optional unless the user asks for one, following frontend-verification.

## Required Skills

None beyond the repo's `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] On a pending Question Form with more than one active question, every non-last question shows
      Dismiss in the footer and no Submit button.
- [x] The last active question shows Submit and Dismiss in the footer.
- [x] A single-question form and a form with zero active questions show Submit and Dismiss as
      today.
- [x] Dismiss is present and functional on every question.
- [x] A failed Submit jumps to the first invalid active question and hides Submit until the user
      returns to the last active question.
- [x] Conditional questions changing the active list update Submit visibility from the resulting
      current index and count.
- [x] Header arrows, `current / total` counter, disabled arrow states, no-wrap navigation, and
      validation messages are unchanged.
- [x] Multiple pending forms in one chat gate Submit independently.
- [x] Automated frontend logic and DOM-harness tests cover the new Submit visibility behavior and
      pass; existing tests reflect the new contract.

## Out of Scope

- Changing validation rules, required-field behavior, or the first-invalid-question jump target.
- Moving Submit/Dismiss or changing the header arrows/counter behavior.
- Changing settled read-only Question Form cards, backend endpoints, form payloads, or storage.
- Adding disabled Submit buttons, hints, or keyboard shortcuts.

## Further Notes

This change modifies shipped behaviour introduced by the Question Form pager change. It gets its
own record directory and leaves the earlier pager spec untouched. Reported by the user after the
pager change merged: Submit was reachable before the last question.
