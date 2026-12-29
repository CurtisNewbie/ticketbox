**Status:** done

## Problem Statement

When the user scrolls up in an Agent Chat to read earlier messages, new messages can arrive below the
visible area without any indication. The user has to scroll all the way back to the bottom by hand to
see the latest activity, and has no way to tell how much new content arrived while reading history.

## Solution

When the Agent Chat message list is away from the bottom, show a compact floating pill above the
composer reading `Jump to latest`. Once new messages arrive while the user is scrolled away, the pill
shows how many arrived as a count: `Jump to latest (N)`. Tapping or clicking the pill scrolls the
message list to the bottom, resumes automatic follow of new content, and hides the pill. The list is
never force-scrolled while the user reads history. Existing pending Question Form opening scroll,
restored-scroll anchoring, older-page loading and follow-bottom behaviour keep working.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want to read earlier messages without the list pulling me back down when
   new content arrives, so that I can finish reading history.
2. As an Agent Chat user scrolled away from the bottom, I want a compact floating pill above the
   composer, so that I can return to the latest message with one click or tap.
3. As an Agent Chat user scrolled away with no new messages yet, I want the pill to read
   `Jump to latest`, so that the control is discoverable before any new content arrives.
4. As an Agent Chat user scrolled away when new messages arrive, I want the pill to show how many
   messages arrived, as `Jump to latest (N)`, so that I can judge whether to return.
5. As an Agent Chat user scrolled away when a live-streaming assistant message starts and updates, I
   want it counted once as one new message, so that streaming text does not inflate the count.
6. As an Agent Chat user scrolled away when an already-rendered message is replaced or its text is
   extended by a live delta, I want the count not to increase, so that the count reflects new message
   rows rather than updates to existing ones.
7. As an Agent Chat user scrolled away when queued messages appear in the list, I want them counted
   as new rows, so that the count matches visible new messages.
8. As an Agent Chat user who scrolls back to the bottom by hand, I want the pill to hide and the count
   to reset, so that returning to the bottom resumes normal auto-follow.
9. As an Agent Chat user who taps or clicks the pill, I want the list to jump to the bottom, hide the
   pill, reset the count and resume auto-follow, so that subsequent new messages appear automatically.
10. As an Agent Chat user, I want the pill scroll to be instant, so that the result matches existing
    jump-to-bottom behaviour and does not race with layout updates.
11. As an Agent Chat user opening a chat whose last content is a pending Question Form, I want the
    existing scroll-to-question-start behaviour to stay, and the pill to appear because the list is
    away from the bottom, so that the rule is simply "away from bottom".
12. As an Agent Chat user loading older messages at the top, I want the scroll anchor restored and no
    pill shown if the list still rests at the bottom, so that older-page loading stays undisturbed.
13. As a desktop split-panel Agent Chat user, I want the pill overlaid inside the chat panel just
    above the composer, so that the layout does not shift when it appears.
14. As a mobile full-screen Agent Chat user, I want the pill to respect safe areas and the open
    keyboard, staying above the composer, so that it is never hidden under the keyboard or notch.
15. As a mobile Agent Chat user, I want tapping the pill to work as a touch target without forcing
    scroll while I read, so that the reading position stays mine until I choose to jump.
16. As a ticketbox maintainer, I want the pill state, label and new-message counting to live in pure
    frontend logic and the wiring covered by the embedded fake-DOM harness, so that later chat changes
    cannot regress them.

## Implementation Decisions

- **Frontend-only change.** All behaviour lives in the embedded Agent Chat frontend; no backend
  endpoint, payload, database schema, config key or generated API doc changes.
- **Pill visibility.** The pill is shown whenever the message list is not at/near the bottom, using
  the existing at-bottom check (within 1 px of the scroll bottom). It is hidden when at bottom, when
  the chat is closed/reset, or when the list is empty/absent. It is a pure function of scroll state
  plus the current count; no special-casing for the Question Form open scroll.
- **Pill label.** Single button text: `Jump to latest` when the count is 0, `Jump to latest (N)` when
  the count is N > 0. The accessible name matches the visible text; the button is a real `button`
  element with `type="button"`.
- **Pill placement.** Absolutely positioned overlay inside the Agent Chat dialog body, bottom-aligned
  just above the composer, horizontally centred, overlaying the bottom of the message list so content
  does not shift when it appears. Works in both the desktop split panel and the mobile full-screen
  dialog; respects safe areas and the open keyboard by sitting above the composer within the dialog
  body rather than the viewport.
- **New-message counting.** Count distinct message rows that newly appear in the rendered message
  list while the user is scrolled away. A live-streaming assistant message counts once when it first
  appears; later trailing-text deltas to that same message id do not increase the count. Replacing or
  extending an existing message row does not count. Queued display messages count like other message
  rows when they appear. Non-message content (Question Form cards, permission cards, compaction cards,
  interruption markers) does not count.
- **Count lifecycle.** The count resets to 0 when the list is at/near the bottom (manually scrolled
  there or via a jump), on chat open/reset, and on chat close. While at bottom, newly appearing
  messages do not accumulate; scrolling away starts from count 0.
- **Baseline for new rows.** The set/tracking of seen message identities updates on every render while
  at bottom; when the user leaves the bottom, new identities seen on subsequent renders increment the
  count once each. Older-page loads prepend older rows and must not count them as new.
- **Jump action.** Clicking/tapping the pill scrolls instantly to the bottom (existing synchronous
  bottom scroll), sets follow-bottom true, resets the count, and hides the pill. Follow-bottom then
  auto-scrolls on subsequent new content as today.
- **Existing behavior preserved.** Pending Question Form open-time scroll-to-question-start stays as
  shipped; it sets the list away from bottom, so the pill appears. Restored-scroll anchoring on
  refreshes/form updates, older-page anchor restoration, live delta rendering, auto-follow for
  sending/live activity, and the pending-question composer block stay unchanged.
- **Orchestration.** The embedded Agent Chat frontend owns all ordering locally: scroll events update
  follow-bottom and pill state; renders reconcile message rows and count new identities; the pill
  click scrolls and resets. There is no server boundary, lock, or cache in this flow.

## Testing Decisions

- Good tests assert observable behavior at existing public seams: scroll position, pill
  visibility/label/count, follow-bottom state, and rendered message rows. They do not assert
  implementation-only structure beyond existing markup checks.
- **Pure logic seam.** Extend the exported frontend logic module with pure helpers covering:
  deriving pill visibility and label from at-bottom state and count (`Jump to latest`,
  `Jump to latest (N)`, hidden at bottom), and reconciling message identities across renders to count
  distinct newly appearing rows while away from bottom (count once per live message, ignore updates to
  existing ids, reset on bottom, ignore prepended older rows). Cover malformed inputs.
- **Embedded fake-DOM harness seam.** Extend the existing embedded Agent Chat harness to verify:
  scrolling away shows `Jump to latest`; a new live message increments to `Jump to latest (1)` and
  subsequent delta does not increment; another new message increments to 2; scrolling to bottom hides
  the pill and resets; clicking the pill scrolls to bottom, hides the pill and resumes follow-bottom
  for the next new message; queued messages count; older-page load while scrolled up restores anchor
  and does not count prepended rows; pending-question open scroll shows the pill.
- **Static checks.** Existing embedded script syntax and frontend checks in the repo check script.
- **No new Go seam.** No backend contract changes; existing Go tests stay unchanged.
- Prior art: pure frontend logic tests and embedded Agent Chat scroll/composer fake-DOM tests in the
  frontend test suite.

## Required Skills

None — `AGENTS.md` already covers the repo (`miso`).

## Contracts

### Data

N/A — no persisted data, table, column or payload shape changes.

### Interfaces

| Interface | Contract |
|---|---|
| Jump pill visibility | Visible when the message list is not at/near bottom; hidden at bottom, on empty/absent list, and on chat close/reset. |
| Jump pill label | `Jump to latest` for count 0; `Jump to latest (N)` for count N > 0. |
| Jump pill action | Instant scroll to bottom; follow-bottom becomes true; count resets to 0; pill hides. |
| New-message count | Distinct new message rows appearing while away from bottom; live message counted once; existing-row updates and prepended older rows not counted; reset at bottom/open/close. |

### Config

N/A — no configuration key is added or changed.

## Invariants

- The message list is never force-scrolled while the user is away from the bottom, except on the
  explicit pill action.
- Pill visibility and label are pure functions of at-bottom state and current count.
- A live-streaming assistant message increments the count at most once.
- Older-page loads never increment the new-message count.
- Existing question-open scrolling, restored scroll anchoring, follow-bottom and composer blocking
  stay unchanged.
- No backend, API, storage, schema or configuration contract changes.

## States and failure

The pill has two visible states driven by scroll state and count: hidden at bottom; visible away from
bottom with count 0 or count N. The count is reset at bottom, on open and on close. The jump action
transitions the list to the bottom. Existing loading/unavailable/error states stay as shipped; when
the list cannot scroll (no overflow) it is treated as at bottom and the pill does not show.

## Boundaries

- **Browser DOM**: the only boundary is the message list scroll geometry, the dialog body layout for
  the overlay, and safe-area/keyboard viewport behavior. Missing geometry APIs degrade to at-bottom
  (pill hidden), never to an error.
- **Backend**: no boundary change. Existing Agent Chat message, form and event endpoints keep their
  payloads, responses and failure behavior; the frontend makes no new request.

## Acceptance Criteria

- [x] Scrolled away from the bottom, the pill is visible above the composer reading `Jump to latest`.
- [x] New distinct message rows arriving while scrolled away update the label to `Jump to latest (N)`;
      streaming deltas to an existing message and older-page prepends do not increment it.
- [x] Scrolling back to the bottom hides the pill and resets the count, resuming auto-follow.
- [x] Clicking/tapping the pill scrolls to the bottom instantly, hides the pill, resets the count and
      resumes follow-bottom.
- [x] Opening a chat with a pending Question Form still lands at the question card start and shows
      the pill.
- [x] Desktop split panel and mobile layout place the pill above the composer without shifting
      content, respecting safe areas and the open keyboard.
- [x] Frontend logic tests and embedded fake-DOM harness tests cover pill state/label, counting,
      reset, jump and interaction with question-open and older-page load; existing checks pass.

## Out of Scope

- Backend API, database, schema, config or generated documentation changes.
- Changing message rendering, markdown, images, tool rows, question/permission cards, compaction or
  interruption markers.
- Changing existing question-open scroll, older-page loading, scroll anchoring or composer blocking.
- Changing Agent Chat list, unread badges, status, attachments or layout.
- Real-device browser automation (an optional browser check follows the repo's frontend verification
  doc if requested).

## Further Notes

Ticket `201MATTJJ2M8B239K953ZR8HNJP` ("Agent Chat jump to latest"). This is a change to shipped Agent
Chat behaviour and takes its own record directory; shipped Agent Chat specs stay untouched. No
glossary term or ADR is added.
