**Status:** done

## Problem Statement

After answering or dismissing a Question Form in Agent Chat, the settled Question Form card does
not stay visible in the transcript. The message wrapper remains, but its settled card disappears
immediately on render, so the user cannot see what they selected.

## Solution

Settled Question Form cards stay visible inline in Agent Chat after the pending form is replaced,
showing the question title, prompt, and selected answers as before. Pending Question Form cards
still refresh independently and keep their existing behavior.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want to see the read-only Answered card after I submit a Question Form, so
   that I can confirm my selected answers.
2. As a Ticketbox user, I want the Answered card to show each question title, prompt, and answer,
   so that the settled record matches the pending form.
3. As a Ticketbox user, I want the Dismissed card to stay visible after I dismiss a Question Form,
   so that the transcript records the dismissal.
4. As a Ticketbox user, I want pending Question Forms to still render and refresh normally, so that
   answering or dismissing another form does not break the pending UI.
5. As a Ticketbox user, I want settled Question Form cards to look the same as before, so that the
   fix does not change the card layout or styling.
6. As a Ticketbox user, I want settled cards to survive chat reload, reopen, and older-page loading,
   so that the record stays available in history.
7. As a Ticketbox user, I want the fix to apply to all Question Form field types and multiple
   questions in one form, so that no settled form disappears.

## Implementation Decisions

- The settled card's class list must not share the pending card's removal class. The pending card
  keeps its removal selector; the settled card uses its own class and shares only the visual card
  styles and existing title/question/answer classes.
- `renderAgentChatForms` continues to remove and rebuild only pending form cards. It must not remove
  settled cards.
- No backend, API, schema, or storage changes. The settled forms payload and normalization stay as
  they are.
- Existing settle/reload/older-page flow stays unchanged.

## Contracts

### Data

No data changes. Existing Question Form payloads and Agent Chat message payloads stay unchanged.

### Interfaces

No API changes. Existing pending form reply/dismiss endpoints stay unchanged.

### Config

None.

## Invariants

- After Agent Chat renders, every settled form attached to a message has one visible card.
- `renderAgentChatForms` never removes a settled form card.
- Pending and settled cards share the same visual card styling.

## States and failure

- Pending form rendering stays unchanged: each render removes pending cards and re-adds one card per
  pending form.
- Settled form cards have no actions and no transitions; they are rendered from the existing settled
  forms state.
- No new failure state is added.

## Boundaries

- OpenCode remains the source of truth for Question Forms; this fix is frontend-only.
- Existing Agent Chat load, event refresh, and pagination paths stay unchanged.

## Testing Decisions

- Add a frontend source test in the existing Node frontend test suite that pins the class separation
  and selector behavior: settled card class does not include the pending removal class, the CSS
  selectors style both cards, and `renderAgentChatForms` removes only the pending removal class.
- Verify in a browser against the running app that an answered Question Form card remains visible
  after submit and after loading older messages.
- Existing Go, frontend, and `./scripts/check.sh` suites stay green.

## Required Skills

None — `AGENTS.md` already requires `miso`; this change is frontend-only.

## Acceptance Criteria

- [x] After submitting a Question Form, the read-only Answered card remains inline and shows the
  selected answers.
- [x] After dismissing a Question Form, the read-only Dismissed card remains inline.
- [x] Pending Question Forms still render and update normally.
- [x] Settled cards keep the existing card layout and styling.
- [x] Settled cards survive reload, reopen, and older-message loading.
- [x] Frontend tests and `./scripts/check.sh` pass.

## Out of Scope

- Backend Question Form extraction or API changes.
- Changing Question Form layout, field types, or answer display format.
- Compaction cards; that work stays in its own run.

## Further Notes

Root cause: the settled card shared `agent-chat-form-card` with pending cards, and
`renderAgentChatForms` removes every `.agent-chat-form-card` node before adding pending cards. The
settled card was appended and then removed in the same render.
