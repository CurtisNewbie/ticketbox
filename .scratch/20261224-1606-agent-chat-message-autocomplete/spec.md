**Status:** done

## Problem Statement

When an Agent Chat is idle and its newest message asks the user to take a next step — run `/compact`,
confirm a spec, or approve a handover/merge — the user must type the reply manually. These replies
are repetitive and easy to mistype or overlook. The existing slash-command autocomplete only helps
while the user is already typing a leading `/` Command, so it does not offer a reply completion from
the agent's message.

## Solution

When the open Agent Chat is idle, its newest visible message is an assistant message that is not a
Question Form, and its text matches a curated next-step pattern, show suggestion chips above the
composer. Clicking a chip fills the composer with that completion; the user can edit and send it.
The row persists until the user sends, dismisses it, or the newest message changes. Slash-command
autocomplete keeps working: the command listbox still opens for a leading `/` token and takes
precedence over the suggestion row.

## Repos

- ticketbox — base `main`

## User Stories

1. As a user opening an idle Agent Chat whose newest assistant message asks me to run `/compact`, I
   want to see `/compact` and `impl without compact` as suggested replies, so that I can answer
   quickly without retyping the command or the phrase.
2. As a user clicking `/compact`, I want the composer filled with `/compact` without sending it, so
   that I can review or edit the message before sending.
3. As a user clicking `impl without compact`, I want the composer filled with `impl without compact`,
   so that I can tell the agent to proceed without compaction.
4. As a user whose newest assistant message asks me to confirm a spec, I want to see a `confirm spec`
   suggestion chip, so that I can acknowledge the spec without typing it.
5. As a user whose newest assistant message announces a handover or asks for merge/squash approval, I
   want to see a `merge` suggestion chip, so that approving the handover takes one click.
6. As a user reading a chat where the newest message is a user message, a Compaction card, or empty, I
   want no completion suggestions, so that suggestions never describe an older assistant message that
   the user has already answered.
7. As a user with a pending Question Form or a newest message carrying a Question Form card, I want no
   completion suggestions, so that reply suggestions do not compete with the form the agent is waiting
   for me to answer.
8. As a user viewing a working, waiting, error, or otherwise non-idle Agent Chat, I want no completion
   suggestions, so that suggestions appear only when the chat is idle and likely waiting for my reply.
9. As a user who dismisses suggestions, I want them hidden for that message until the newest message
   changes or I reopen the chat, so that a dismissed suggestion does not keep reappearing.
10. As a user who accepts a suggestion and sends the message, I want the suggestion row cleared and
    recomputed from the new newest message, so that stale suggestions do not linger after my reply.
11. As a user with staged Agent Chat Images, I want accepting a suggestion to leave my images staged, so
    that filling the composer does not discard my attachments.
12. As a user typing `/`, I want the existing Command autocomplete listbox to keep working and stay
    readable, so that accepting a suggestion does not break slash-command completion.
13. As a user with a suggestion row visible, I want the command listbox to take precedence while it is
    open and the suggestion row to return when the listbox closes, so that both completion flows are
    usable in one composer.
14. As a keyboard and screen-reader user, I want the suggestion chips and dismiss control to be
    labelled controls with visible focus, so that I can accept or dismiss suggestions without a mouse.
15. As a mobile user, I want the suggestion chips to wrap and stay clear of the composer and command
    listbox, so that narrow layouts remain usable.
16. As a user with a long matching message, I want the suggestion row to show only the curated
    completions, not a copy of the message, so that the composer stays compact.

## Implementation Decisions

- Suggestions are derived entirely in the frontend from state the Agent Chat already loads: the open
  chat's cached session status, its merged visible messages (including live streamed content),
  pending Question Forms, settled Question Forms attached to messages, and a per-open-chat dismissal
  key. No backend, API, schema, or configuration change is made.
- A newest visible message is eligible only when it is the last merged visible message, its role is
  `assistant`, it has no settled Question Form attached, the chat has no pending Question Form, the
  chat's session status is `idle`, and the composer is shown and enabled.
- Curated pattern categories, evaluated in this order, case-insensitively on the raw message text
  with optional backticks and markdown ignored:
  1. **Compact request** — the message contains the word `run` and the command token `/compact`.
     Completions in order: `/compact`, `impl without compact`.
  2. **Spec confirmation request** — the message contains the word `confirm` followed later by the
     word `spec` (`confirmed` does not satisfy `confirm`). Completion: `confirm spec`.
  3. **Handover / merge approval** — the message contains the word `handover`, or contains the word
     `approve` together with a merge or squash phrase (`squash-merge`, `squash merge`, `squash`, or
     `merge`). Completion: `merge`.
- When more than one category matches the same message, concatenate their completions in the order
  above and remove duplicates. No other patterns are recognized.
- The suggestion row is a separate labelled group above the composer input, with one button per
  completion whose label is the exact completion text, plus a dismiss button with an accessible
  label. Labels follow the repo's Title Case convention for controls.
- Accepting a chip replaces the composer text with the exact completion, with no trailing space,
  keeps staged Agent Chat Images, clears the command listbox, focuses the composer, places the caret
  at the end, and does not send the message.
- The command listbox remains anchored to the composer input. While the listbox is open, the
  suggestion row is hidden; when the listbox closes, the row returns if its message still applies and
  was not dismissed. Existing Command query, selection, key handling, and sending behavior are
  unchanged.
- Dismissing records the dismissed newest message id for the currently open Agent Chat. The row
  stays hidden until the newest visible message id changes, the chat is closed and reopened, or a
  successful send produces a new newest message. Suggestions are also hidden whenever the composer is
  hidden or disabled, without being dismissed.
- The suggestion row recomputes when the Agent Chat opens, messages load or refresh, live messages
  change, session status changes, older history merges, and the composer state changes. Closing the
  Agent Chat clears the suggestion and dismissal state.
- The row uses existing design tokens/surfaces, wraps on narrow widths, keeps the repo's button gap,
  and does not overlap the composer, footer, or command listbox.

## Testing Decisions

- Tests verify observable behavior through public seams: pure shared frontend logic and the embedded
  page markup/DOM/CSS harness used by existing Agent Chat tests. Tests must not assert private
  helper structure.
- Seam 1 — shared frontend logic: cover every curated pattern with real observed message variants,
  case-insensitivity, optional backticks, word boundaries (`confirmed` vs `confirm`), all three
  mappings and ordering, multiple-category dedupe, newest-message role/empty/malformed gating,
  non-idle statuses, pending and settled Question Form suppression, and dismissal key behavior.
- Seam 2 — embedded page DOM/CSS: cover rendering the chip row and dismiss button, hidden states for
  no suggestions/composer disabled/pending forms/command listbox open, click fills composer without
  sending, replaces existing text, preserves staged images, focuses the composer, dismiss persists
  until message change/reopen, successful send clears suggestions, slash-command selection still
  works while suggestions are present, and CSS placement/wrapping/theme contrast/no overlap.
- Prior art is the existing Agent Chat command-autocomplete logic and embedded-page tests in the
  Node frontend test harness, plus the repo's embedded input-attribute and CSS checks.
- Full verification uses the repo's check script; a browser check is opened only if a layout or
  overlap question cannot be settled by the component harness, and only after asking the user.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repo; this change is embedded frontend
work with no framework or API changes.

## Acceptance Criteria

- [x] An idle Agent Chat whose newest visible message is an assistant compact request shows `/compact`
      and `impl without compact` suggestion chips in that order.
- [x] An idle Agent Chat whose newest visible message is a spec confirmation request shows a
      `confirm spec` suggestion chip.
- [x] An idle Agent Chat whose newest visible message is a handover announcement or merge/squash
      approval shows a `merge` suggestion chip.
- [x] No suggestion chips appear when the newest visible message is not an assistant message, the
      chat is not idle, a pending Question Form exists, the newest message has a settled Question Form
      attached, the composer is hidden or disabled, or no curated pattern matches.
- [x] Curated patterns match case-insensitively, ignore optional backticks/markdown, respect word
      boundaries, and combine/dedupe multiple matches in the documented category order.
- [x] Clicking a suggestion fills the composer with the exact completion, replacing existing text,
      leaving staged images untouched, focusing the composer with caret at the end, and not sending.
- [x] The dismiss control hides suggestions for the current newest message until the newest visible
      message changes or the chat is reopened; successful sending clears and recomputes suggestions.
- [x] Slash-command autocomplete continues to work; its listbox stays readable while open, the
      suggestion row hides while the listbox is open and returns when it closes unless dismissed.
- [x] The suggestion row is accessible, uses existing design tokens, wraps on narrow widths, and does
      not overlap the composer, footer, or command listbox.
- [x] Shared frontend logic tests, embedded page DOM/CSS tests, and the repo check script pass.

## Out of Scope

- Backend endpoints, API contracts, database schema, configuration, or OpenCode API changes.
- Dynamic or model-generated completion suggestions; only the curated mappings are included.
- Auto-sending a suggestion, editing chat history, or persisting dismissal across a chat reopen.
- Changes to slash-command autocomplete behavior, Command parsing, Question Forms, or Compaction
  rendering beyond suppressing suggestions when they apply.
- Suggestions outside the Agent Chat composer.

## Further Notes

Observed idle assistant message variants that shaped the curated patterns include `Run \`/compact\`
before implementation.`, `Run \`/compact\` now, then reply for implementation go-ahead.`, `Confirm
spec and these seams?`, `**User Handover**`, and `Approve to squash-merge into \`main\`?`.
Question-form suppression uses the existing pending Question Forms and settled Question Forms
attached to messages rather than guessing from question punctuation.
