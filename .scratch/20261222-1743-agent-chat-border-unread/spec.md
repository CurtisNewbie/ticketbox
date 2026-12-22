# Spec: Agent Chat bottom border and unread dot

**Status:** done

## Problem Statement

In the Agent Chat dialog the last message bubble can have its bottom border clipped by the message
list viewport. The clipping appears when the message list scrolls to the bottom and its height or
content changes after that scroll, for example when the older-messages control appears, when the
header status renders, or when the dialog shrinks.

The red unread dot beside an Agent Chat title in the Agents tab can stay visible after the user opens
that chat. Agent activity arriving while the chat dialog is open marks the chat unread again, and
that mark is not cleared while the chat stays open.

## Solution

Keep the Agent Chat message list pinned to the bottom through every layout change while it is
following the bottom, so the last message bubble always shows its full border. A user who scrolled
away from the bottom keeps their reading position, and the existing anchor behaviour on question
forms and loading older messages stays unchanged.

Treat the open, visible Agent Chat as read in the Agents list: its unread dot is not rendered while
its dialog is open and the page is visible. The chat is marked read when it opens, when the page
becomes visible, and when the dialog closes, so activity that arrives during the open session does
not leave an unread dot behind after the user leaves the chat. Activity that arrives while the chat
is closed or while the page is hidden still marks the chat unread.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the last Agent Chat message bubble to show its bottom border, so that
   the conversation does not look cut off.
2. As a ticketbox user, I want the Agent Chat message list to stay at the bottom when a control above
   it appears or the dialog changes height, so that the newest message stays fully visible.
3. As a ticketbox user, I want the message list to keep my reading position when I scrolled up, so
   that layout updates do not move the text I am reading.
4. As a ticketbox user, I want an open Agent Chat to show no unread dot while I am looking at it, so
   that the Agents list does not claim new activity in the chat I already have open.
5. As a ticketbox user, I want continuing agent activity during an open chat not to leave the unread
   dot behind after I close the dialog, so that opening a chat actually clears its unread state.
6. As a ticketbox user, I want agent activity while the chat is closed to show the unread dot, so
   that I can see where new agent output arrived.
7. As a ticketbox user, I want agent activity while the page is hidden to leave the chat unread until
   I return, so that switching back to the page marks the open chat read.
8. As a ticketbox user, I want the unread fix not to send a read request for every streamed agent
   event, so that streaming activity does not create needless backend writes.
9. As a ticketbox user, I want question forms and older-message loading to keep their current scroll
   anchor behaviour, so that existing Agent Chat navigation stays predictable.
10. As a developer, I want pure read-target logic and scroll behaviour covered at the existing
    frontend test seams, so that regressions in the border and unread fixes fail the check script.

## Implementation Decisions

- The Agent Chat message list tracks whether it is following the bottom. Opening a chat sets follow
  to true. Reaching the bottom keeps it true; scrolling away sets it false. A layout change that
  shrinks or grows the message list or changes its content scrolls back to the bottom only while
  follow is true.
- Scrolling to the bottom covers initial load, sent-message refresh, live delta rendering, older
  messages control visibility, header status and title updates, and message list resize.
- The existing scroll anchor restoration for question form re-renders, answer submission and older
  message loading remains the rule when the user is not following the bottom.
- The Agents list omits the unread dot for the chat whose dialog is open while the page is visible.
  The unread dot still follows the server unread flag for every other chat and for the open chat when
  the page is hidden.
- Opening the dialog, returning the page to visible, and closing the dialog all call the existing
  mark-read endpoint for the opened chat. No read request is sent in response to per-activity
  `agent-chats-changed` or `agent-chat` delta events.
- The server unread flag keeps its existing meaning for closed and hidden chats. A chat may be marked
  unread in storage during an open session, and the close or visibility read clears it without
  changing the API.
- No data shape, API contract or config changes. The existing SQLite row and mark-read endpoint stay
  as they are.
- Data cardinality: one Agent Chat row per session id, enforced by the existing unique index. No new
  data key is introduced.
- Orchestration: the frontend owns scroll restoration and unread dot visibility in the Agent Chat
  dialog and Agents list; the backend keeps the existing per-chat lock and read and unread writes
  through the existing endpoints. No cache or additional lock is introduced.

## Testing Decisions

- A good test covers observable frontend behaviour at the existing seams, not internal helper
  structure. Existing Agent Chat logic tests in the frontend test script and embedded-function VM
  harnesses are the prior art.
- Pure Agent Chat read-target logic gets a new exported helper that returns whether the unread dot is
  shown for a chat given the opened session id and document visibility. It is tested for visible and
  hidden documents, the selected chat, another chat, and empty values.
- The embedded frontend VM harness tests that the message list scrolls to the bottom after a layout
  change that shrinks its client height while following the bottom, and that a list scrolled away
  from the bottom keeps its position across the same change.
- Static wiring checks cover that the dialog close handler marks the opened chat read, the Agents list
  hides the unread dot through the new helper, and the `agent-chats-changed` handler sends no read
  request.
- A real browser check on an isolated ticketbox instance verifies the last message bubble border at
  the bottom of the Agent Chat list and the Agents list dot while the chat is open and after close.
- Seams for TDD are the exported read-target and scroll decision helpers plus the embedded-function
  VM harness in the frontend test script. The implementer writes failing tests at these seams before
  changing behaviour.

## Required Skills

- `miso` — per AGENTS.md.

## Acceptance Criteria

- [x] The last Agent Chat message bubble shows its full bottom border after the list lays out and
      scrolls to the bottom.
- [x] The message list scrolls back to the bottom when the older-messages control appears, the
      header status renders, or the list height changes while it is following the bottom.
- [x] The message list keeps the user's reading position when the user scrolled away from the bottom.
- [x] Question form re-renders, answer submission and older-message loading keep their current
      scroll anchor behaviour.
- [x] The Agents list shows no unread dot beside the open Agent Chat while the dialog is open and the
      page is visible.
- [x] The Agents list still shows the unread dot for other chats and for the open chat while the page
      is hidden.
- [x] Opening the chat, returning the page to visible, and closing the dialog mark the opened chat
      read.
- [x] No read request is sent for each agent activity event or delta while the chat is open.
- [x] Frontend logic tests and `./scripts/check.sh` pass.

## Out of Scope

- Changes to the unread badge on Tickets tab rows.
- Changes to opencode event handling or to how the backend writes the unread flag.
- Changes to the Agent Chat layout, message width or form styling.
- Changes to the Agent Chat mark-read API contract.

## Further Notes

The border defect is a layout timing issue in the dialog, not a missing border style. The unread
defect is the gap between backend unread marks arriving while the chat is open and the frontend
clearing them only on selected refresh events.
