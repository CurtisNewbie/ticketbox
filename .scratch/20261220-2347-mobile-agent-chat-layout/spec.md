**Status:** done

## Problem Statement

On a phone, after a user opens Agent Chat, switches to the Tickets tab, returns to the Agents tab
and opens the same Agent Chat again, the Agent Chat dialog appears broken: its header, composer and
footer are missing, and only a clipped middle section of a pending Question Form is visible inside
the message area. The dialog cannot show or accept a full question, and the user cannot reach the
composer or the Close button.

The Agent Chat header also overflows horizontally on narrow screens when the session id, status pill
and Close Tmux action do not fit in one row.

## Solution

On narrow screens the Agent Chat dialog behaves as a fixed-height sheet that fits the visible
viewport: it has a definite height capped at the small viewport height, its own box and body do not
scroll, and its header, composer and footer remain visible and fixed. Only the message list
scrolls internally.

The header's session id, status pill and actions stay inside the dialog width: the session id can
shrink and wrap, and the row wraps or shrinks instead of overflowing horizontally.

Desktop Agent Chat layout and scrolling stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a phone user, I want the Agent Chat dialog to keep its header, composer and footer visible
   when I open it after switching tabs, so that I can read the chat and use its controls.
2. As a phone user, I want to see a pending Question Form from its title through its Submit and
   Dismiss buttons inside the message area, so that I can answer it even when its content is tall.
3. As a phone user, I want the session id, status pill and Close Tmux action to stay inside the
   header on narrow screens, so that no header control is clipped or shifted off screen.
4. As a phone user, I want the dialog itself and its body not to scroll, so that scrolling the chat
   never hides the header, composer or footer.
5. As a phone user, I want only the message list to scroll, so that chat history and question forms
   move while the dialog chrome stays fixed.
6. As a phone user, I want to reach the composer textarea and the Close button at any scroll
   position in the message list, so that I can send a message or close the chat.
7. As a phone user, I want long chat messages, code blocks and question form content to stay inside
   the message list width, so that the dialog does not gain horizontal overflow or page overflow.
8. As a phone user, I want opening, closing, switching tabs and reopening Agent Chat to show the
   same complete layout every time, so that the bug does not return after navigation.
9. As a phone user, I want loading older messages to keep my transcript position and leave the
   header, composer and footer fixed, so that the history fix does not regress.
10. As a phone user, I want pending and settled Question Forms to render and behave as before inside
    the scrolling message list, so that answering and dismissing forms still works.
11. As a desktop user, I want Agent Chat to keep its current layout and scrolling behaviour, so
    that the mobile fix does not change desktop usage.
12. As a phone user, I want the fixed-height sheet to use the small viewport height with a viewport
    height fallback, so that it fits when browser toolbars are shown.

## Implementation Decisions

- On narrow screens, the Agent Chat dialog uses a definite height of 94svh with a 94vh fallback and
  keeps the matching max-height cap. Short chats on narrow screens still fill the sheet height
  instead of shrink-wrapping.
- The dialog element and the Agent Chat dialog body use non-scrollable overflow: overflow hidden
  fallback with overflow clip applied, so focus or touch cannot scroll the dialog chrome away.
- The Agent Chat body remains a flex column; the header and footer do not shrink, the composer does
  not shrink, and the message list takes the remaining space with min-height zero and its own
  vertical scrolling.
- Header items are constrained to the dialog width: the session id can shrink and wrap, the status
  pill stays within its flex slot, the action button does not overflow, and the header row can wrap
  when needed.
- Existing message wrapping, code block scrolling, table scrolling and question form styles stay in
  place.
- No data, database schema, API, config, lock or cache changes. There is no orchestration boundary
  in this change.
- Desktop styles are untouched.

## Testing Decisions

- Tests assert observable layout contract at the highest existing seams, not implementation details.
- Existing frontend CSS/logic test seam: add narrow Agent Chat CSS contract tests covering the
  definite 94svh/94vh height, non-scrollable dialog/body, fixed header/composer/footer and scrolling
  message list, plus header shrink/wrap constraints and unchanged desktop rules.
- Browser check seam: run an isolated fixture in Playwright WebKit at a narrow phone viewport and a
  desktop viewport. Open Agent Chat from the Agents tab, confirm header, session, status, Close
  Tmux, composer and footer are visible inside the viewport and the dialog/body do not scroll; close
  it, switch to the Tickets tab, return to the Agents tab, reopen Agent Chat, and confirm the same
  layout. Confirm a long session id does not overflow the dialog width, the message list scrolls to
  the question form and its Submit/Dismiss buttons, and desktop layout and scroll behaviour are
  unchanged.
- TDD starts red: the new frontend CSS assertions fail before the fix and the browser check verifies
  the computed layout after the fix.

## Required Skills

None — AGENTS.md already covers the repo's required skills.

## Acceptance Criteria

- [x] On a narrow phone viewport, opening Agent Chat, closing it, switching to the Tickets tab,
      returning to the Agents tab and reopening Agent Chat shows the complete dialog: header,
      session id, status pill, Close Tmux (when shown), message list, composer and Close footer.
- [x] A pending Question Form is clipped only by the message list scroll area, and the list can
      scroll to its Submit and Dismiss controls.
- [x] The narrow Agent Chat dialog has a definite 94svh height with 94vh fallback and matching
      max-height cap; it fills the sheet height even for short chats.
- [x] The dialog and its body do not scroll; only the message list scrolls vertically, and header,
      composer and footer stay fixed.
- [x] The header wraps or shrinks its items so a long session id, status pill and Close Tmux action
      stay inside the dialog width with no horizontal overflow.
- [x] Existing message rendering, question forms, sending, live updates and older-message scroll
      anchoring still work.
- [x] Desktop Agent Chat layout and scrolling are unchanged.
- [x] New frontend tests, Playwright WebKit narrow and desktop browser checks, and
      `./scripts/check.sh` pass.

## Out of Scope

- Full-screen mobile dialogs; that is a separate ticket.
- Other dialogs and the generic dialog layout outside Agent Chat.
- Backend, API, database, remote access or authentication changes.

## Further Notes

Observed on iPhone Safari against the current embedded frontend after switching tabs and reopening
Agent Chat: the dialog chrome was missing and a tall pending Question Form was clipped. Headless
WebKit at a phone viewport does not reproduce the iOS-specific dialog scroll, so the tests pin the
CSS layout contract and the browser check verifies the computed geometry; an iPhone check after
install confirms the real-device result.

Temporary Playwright WebKit harness result: mobile first open, close, Tickets tab, Agents tab,
reopen and desktop viewport checks passed against isolated fixtures; `./scripts/check.sh` passed.
