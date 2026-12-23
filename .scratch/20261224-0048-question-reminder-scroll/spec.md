# Spec: Remove pending-question hint and scroll Agent Chat to the pending question start

**Status:** done

## Problem Statement

Two Agent Chat behaviours get in the user's way when an opencode question tool is waiting:

1. When a pending Question Form exists, the Agent Chat composer shows the reminder text
   `Answer or dismiss the pending question to send a message.` above the textarea. The user does
   not want this reminder.
2. When the pending question is the last message in an Agent Chat, opening that Agent Chat dialog
   scrolls the message list to the bottom. A question taller than the viewport opens with its
   beginning above the visible area, so the user must scroll up to read the question from the start.

## Solution

Remove the pending-question hint from the Agent Chat composer; the composer stays disabled while a
Question Form is pending, with no replacement text.

When an Agent Chat dialog opens and a pending Question Form is the last content in the message list,
scroll the message list to the beginning of the question card instead of the bottom. Existing
follow-bottom behaviour stays for live activity, sending, and Agent Chats without a pending
question.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the pending-question reminder text removed from the Agent Chat
   composer, so that the composer does not repeat what the disabled input and the visible question
   already show.
2. As a ticketbox user, I want no replacement hint text added in place of the reminder, so that the
   composer stays concise.
3. As a ticketbox user, I want the Agent Chat composer to remain disabled while a pending Question
   Form exists, so that I cannot send a message until I answer or dismiss the question.
4. As a ticketbox user, I want my typed draft preserved while the composer is blocked by a pending
   question, so that I do not lose text I already wrote.
5. As a ticketbox user, I want the composer to become editable again once pending Question Forms are
   answered or dismissed, so that I can continue the conversation.
6. As a ticketbox user, I want opening an Agent Chat whose last content is a pending Question Form to
   scroll to the beginning of that question, so that I can read it from the top without scrolling up.
7. As a ticketbox user, I want this scroll to happen every time I open that Agent Chat dialog, even
   when the question card fits within the viewport, so that the opening position is predictable.
8. As a ticketbox user, I want a question card shorter than the message viewport to stop at the list's
   normal bottom position, so that no artificial blank space appears below the question.
9. As a ticketbox user, I want opening an Agent Chat with no pending Question Form to keep scrolling
   to the bottom as it does today, so that latest messages remain visible.
10. As a ticketbox user, I want a pending question that arrives live while the dialog is already open
    to keep the existing follow-bottom behaviour, so that reading position only jumps to the question
    start on dialog open.
11. As a ticketbox user, I want later refreshes, form answer/dismiss updates and older-page loads while
    the dialog is open to keep their existing scroll anchoring, so that they do not jump back to the
    question start.
12. As a ticketbox user with multiple pending Question Forms rendered at the end of the chat, I want
    the opening scroll to land at the beginning of the first pending question card, so that the
    pending questions start at the top of the reading area.
13. As a mobile and desktop Agent Chat user, I want the same hint removal and question-start scroll
    behaviour on both layouts, so that neither viewport clips the beginning of a pending question on
    open.

## Implementation Decisions

- **Frontend-only change.** All behaviour lives in the embedded Agent Chat frontend; backend
  endpoints, payloads and stored data are unchanged.
- **Hint removal.** Remove the pending-question reminder element from the Agent Chat composer markup
  and remove the logic that shows or hides it. Add no replacement hint or label.
- **Pending-question composer block stays.** The Agent Chat composer remains disabled whenever any
  pending Question Form exists; existing draft preservation and re-enabling after answer/dismiss stay
  unchanged.
- **Open-time scroll intent.** Opening the Agent Chat dialog arms a one-shot scroll-to-question intent.
  After the initial message page and pending Question Forms are rendered, if pending Question Forms
  are present (they render after the messages and are therefore the last content), scroll the message
  list to the top offset of the first pending question card.
- **Always armed on open.** The intent applies on every dialog open when pending Question Forms are
  last, regardless of whether the question card fits in the viewport or is clipped.
- **Clamp to normal scroll range.** The scroll target is the first pending question card's top offset
  relative to the message list content, clamped to the list's ordinary scrollable range. No bottom
  spacer or padding is added; a short question card remains fully visible at the list bottom.
- **Only on open.** Live-arriving questions, live text deltas, refreshes while open, form
  answer/dismiss updates, and older-page loads do not arm or re-apply the question-start scroll.
- **Follow-bottom interaction.** The one-shot question-start scroll overrides the open-time
  follow-bottom scroll for that initial render. Afterwards the list's follow-bottom state reflects
  the actual scroll position; it is not forced to the bottom during or after that render.
- **No pending question on open.** Opening a chat without pending Question Forms keeps the existing
  follow-bottom behaviour.
- **Orchestration.** The embedded Agent Chat frontend owns the open intent and ordering: open resets
  dialog state and arms the intent, the initial load renders messages and pending question cards, then
  the frontend applies either the question-start scroll or the existing follow-bottom scroll. There is
  no server lock, write, cache or other system boundary in this flow.

## Testing Decisions

- Good tests assert observable behaviour at the existing public seams: message-list scroll position,
  presence or absence of the hint, and composer state. Tests do not assert implementation-only
  structure beyond the existing embedded-markup checks.
- **Pure logic seam.** Add a pure frontend logic helper that computes the open-time scroll position
  from the pending question card's top offset, the message list scroll height and the list client
  height. Cover top alignment when the card is taller than the viewport, clamping to the list bottom
  for a short card, clamping at zero, and malformed inputs.
- **Embedded Agent Chat scroll harness.** Extend the existing embedded scroll harness (scroll
  container with a pending question card appended after messages) to verify that opening with a
  pending question renders at the question card's top instead of the bottom, that a short card clamps
  to the bottom, and that a chat without a pending question still opens at the bottom.
- **Hint and composer tests.** Update the existing embedded Agent Chat markup and composer tests to
  assert the pending-question hint is absent from the dialog markup and its toggle logic is gone, while
  the composer still blocks sending and preserves drafts while pending Question Forms exist.
- **No new Go seam.** No backend contract changes; the existing Go test suite stays as-is.
- Prior art: pure `ticket-logic.js` tests and embedded Agent Chat scroll/composer tests in
  `scripts/frontend-test.js`.

## Required Skills

None — `AGENTS.md` already covers the repo (`miso`).

## Contracts

### Data

N/A — no persisted data or API data shape changes. The Agent Chat snapshot's single-chat
cardinality and pending-form list are unchanged.

### Interfaces

N/A — no API or message contract changes; existing Agent Chat message, form reply and dismiss
endpoints stay unchanged.

### Config

N/A — no configuration keys or defaults change.

## Invariants

- No pending-question reminder text or replacement hint is rendered in the Agent Chat composer.
- The Agent Chat composer is disabled while any pending Question Form exists and preserves the typed
  draft.
- Pending Question Forms render after the chat messages and remain the last content while pending.
- Opening an Agent Chat dialog is the only trigger for the question-start scroll.
- Live activity, refreshes, form answer/dismiss updates and older-page loads keep existing scroll
  anchoring and follow-bottom behaviour.
- Existing Agent Chat paging, question form rendering, submission and dismiss behaviour stays
  unchanged.

## States and failure

N/A — no new state set, transition or failure code. Existing Agent Chat loading, unavailable and send
error states keep their current behaviour; on an initial-load failure the existing error row shows
and no question card exists to align to.

## Boundaries

N/A — no external system, lock or cache. The browser DOM message list is the only layout surface,
and its normal scroll range clamps the target position.

## Acceptance Criteria

- [x] The Agent Chat composer contains no pending-question reminder text and no replacement hint.
- [x] The Agent Chat composer stays disabled while a pending Question Form exists, preserves drafts,
      and re-enables after answer or dismiss.
- [x] Opening an Agent Chat dialog with a pending Question Form as the last content scrolls the
      message list so the first pending question card's top is at the viewport top when the list has
      enough scroll range.
- [x] A short pending question card clamps to the list's normal bottom position with no added blank
      space.
- [x] Opening an Agent Chat without pending Question Forms still scrolls to the bottom.
- [x] Live-arriving questions and later refreshes/updates while open do not jump to the question
      start.
- [x] Mobile and desktop layouts share the same hint removal and opening scroll behaviour.
- [x] Frontend tests cover the new pure scroll logic, embedded open-scroll behaviour, hint absence
      and composer blocking; the existing Go suite stays green.

## Out of Scope

- Backend API, database or opencode integration changes.
- Changing when the Agent Chat composer is disabled or how draft text is preserved.
- Question Form rendering, validation, submission, dismissal or settled-question display.
- Changing follow-bottom behaviour for live messages, sending or older-page loading.
- Changing Agent Chat list status, attachments, unread markers or dialog layout/styling.
- Any other composer hints, labels or dialogs.

## Further Notes

From ticketbox ticket `201MAHR04CDY0HNW80QM6Y4049T` ("remove question reminder"). The ticket includes
a screenshot of the pending-question reminder on mobile and a screenshot of the question card opening
at its beginning.
