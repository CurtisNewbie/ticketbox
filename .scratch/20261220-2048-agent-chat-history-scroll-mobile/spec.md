**Status:** done

## Problem Statement

Two Agent Chat display bugs break reading a conversation:

1. When loading older messages, the chat loses the user's place: the transcript re-renders
   scrolled to the top, showing the earliest loaded messages instead of keeping the latest messages
   in view where the user was reading.
2. On a phone over Remote access, the Agent Chat dialog is broken: its layout overflows the visible
   viewport, the header and footer are clipped or missing, and the composer is not reachable, so the
   chat cannot be read or used on mobile.

## Solution

Loading older messages prepends the older page while preserving the visible transcript anchor: the
messages the user could see stay in place, and a transcript at the bottom stays at the bottom.

The Agent Chat dialog fits inside the visible phone viewport with fixed chrome: the header,
composer, and footer stay visible, and only the message list scrolls internally.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want loading older messages to keep the messages I was reading in place,
   so that I do not lose my place in the conversation.
2. As a Ticketbox user, I want loading older messages to prepend the older page without dropping the
   messages already shown, so that the transcript stays complete.
3. As a Ticketbox user who is at the bottom of the chat, I want loading older messages to keep the
   latest messages at the bottom in view, so that I still see the newest messages after loading
   history.
4. As a Ticketbox user, I want loading older messages to keep the page's existing live updates and
   forms working, so that the history fix does not regress the chat.
5. As a Ticketbox user on a phone, I want the Agent Chat dialog to fit inside the visible viewport,
   so that nothing is clipped and the page does not scroll behind it.
6. As a Ticketbox user on a phone, I want the Agent Chat header and footer to stay visible, so that
   I can see the session status and close the chat.
7. As a Ticketbox user on a phone, I want the message composer to stay visible, so that I can send
   messages from the phone.
8. As a Ticketbox user on a phone, I want only the message list to scroll inside the dialog, so that
   the header, composer, and footer do not move away while I read the conversation.
9. As a Ticketbox user on a phone, I want long messages and code blocks in the message list to wrap
   and scroll without widening the dialog, so that the chat stays usable on a narrow screen.
10. As a desktop user, I want the Agent Chat dialog, older-message loading, and scrolling behavior to
    stay unchanged, so that the fixes do not regress desktop use.

## Implementation Decisions

- Older-message loading keeps the current transcript messages and prepends the older page in
  chronological order using the existing merge path; no message is dropped or reordered.
- Before re-rendering the transcript for a older-page load, capture the visible anchor: the scroll
  offset from the top of the message list and the current scroll height, or the message at the top
  of the viewport and its offset. After the re-render, restore the anchor so the same content stays
  in place. The previously visible first message and its offset is the strongest anchor; a
  scroll-height delta adjustment is sufficient when the anchor message is still present.
- A transcript that was at the bottom before loading older messages remains at the bottom after the
  re-render. Loading older messages never resets the message list scroll position to the top.
- Initial open still scrolls to the bottom to show the latest messages; sending a message, live
  assistant deltas, and snapshot refresh events keep their existing scroll-to-bottom behavior.
- The mobile Agent Chat dialog follows the existing narrow-screen dialog sizing convention: it fits
  within the small visible viewport height with the existing height fallback, and does not overflow
  the phone viewport.
- On narrow screens the Agent Chat dialog lays out its three regions with fixed chrome: header fixed
  at the top, footer fixed at the bottom, and the dialog body filling the remaining space. The
  composer sits fixed below the message list; the message list is the only scrolling region for the
  transcript.
- The narrow-screen Agent Chat message list no longer caps itself with a viewport-height maximum that
  competes with the dialog height; it fills the space left inside the dialog body and scrolls
  internally with `min-height: 0` so long transcripts do not push the composer and footer out.
- The existing transcript behavior for pending and settled forms, compaction cards, live deltas,
  and markdown rendering is unchanged; these elements live inside the same message scroll region.
- Desktop dialog sizing and the desktop chat layout stay as they are; the narrow-screen behavior
  applies under the existing narrow breakpoint.
- No backend, API, data, or configuration changes. The frontend owns capture and restore of the
  scroll anchor around the older-page re-render; there is no lock or cache in this change, and
  opencode remains read-only for both fixes.

## Testing Decisions

- Prefer the existing frontend test seam: Node tests against the exported frontend logic module and
  embedded HTML/CSS source, matching the existing Agent Chat tests in `scripts/frontend-test.js`.
- Test the scroll-anchor behavior through logic helpers that compute the restored scroll position
  from the pre-render position/height and post-render height, including the at-bottom case, plus a
  source assertion that the older-message load path captures and restores the anchor around the
  re-render instead of leaving the list at the top.
- Test that older-message loading still merges older messages ahead of current messages by id
  without loss, using the existing merge test seam.
- Test narrow-screen Agent Chat CSS at the source seam: the dialog fits the small viewport height,
  the message list is the constrained scroll container with no competing viewport-height maximum,
  and the dialog layout reserves space for fixed header/footer/composer.
- Verify in the browser against isolated Ticketbox data at a phone viewport (390x844, mobile):
  open a chat with paginated history, scroll to the bottom, load older messages and confirm the
  latest messages remain in view without jumping to the earliest ones; confirm header, composer,
  and footer are visible, only the message list scrolls, and no page horizontal overflow appears.
- Reverting either fix must fail a frontend test. Existing Go, frontend, and `./scripts/check.sh`
  checks stay green.

## Required Skills

None — `AGENTS.md` already requires `miso`; this change is frontend-only.

## Acceptance Criteria

- [x] Loading older messages keeps previously visible messages in place and does not reset the
      transcript to the earliest loaded message.
- [x] Loading older messages prepends the older page without losing the messages already shown; a
      transcript at the bottom stays at the bottom.
- [x] Initial open, sending, live deltas, and refresh events keep their existing scroll-to-bottom
      behavior.
- [x] On a narrow phone viewport, the Agent Chat dialog fits the visible viewport with its header and
      footer visible and the composer reachable.
- [x] On a narrow phone viewport, only the message list scrolls; the header, composer, and footer stay
      fixed.
- [x] Long messages and code blocks wrap and scroll inside the message list without widening the
      dialog or causing page horizontal overflow.
- [x] Desktop Agent Chat layout and scrolling behavior are unchanged.
- [x] Node frontend tests and `./scripts/check.sh` pass.

## Out of Scope

- Backend, opencode API, message pagination, or data changes.
- Changing how messages are fetched or ordered across pages.
- Redesigning the Agent Chat UI or changing desktop dialog sizing.
- Auto-loading older messages without the user clicking the button.
- Changes to other dialogs on mobile beyond shared behavior already covered by the narrow dialog
  layout.

## Further Notes

The source tickets are Ticketbox tickets `201MA98FAYWTBRH5JA2H1WB55M7` (scrolled up when loaded
history messages) and `201MA94E8B1KKZDE0292V3X930R` (chat on mobile broken), worked in that order in
one merged record.

## Contracts

### Data

N/A — no stored data, payload, or persistence changes. Message order and ids are unchanged; the
existing transcript merge guarantees at most one rendered message per id.

### Interfaces

N/A — no API, endpoint, request, or response changes. The frontend continues to use the existing
Agent Chat messages endpoint and its cursor contract.

### Config

N/A — no configuration keys change.

## Invariants

- A load-older operation never drops a message already in the transcript.
- A load-older operation never leaves the message list scrolled to the top after the re-render;
  the previously visible content remains in the viewport, and being at the bottom stays at the
  bottom.
- The transcript order remains oldest to newest, with older pages ahead of newer pages.
- On narrow screens, the dialog header and footer stay inside the visible viewport and the composer
  remains usable; only the message list scrolls the transcript.
- Desktop layout and existing scroll-to-bottom triggers are unchanged.

## States and failure

- Loading older has no new state machine; the existing loading flag controls the button and prevents
  duplicate loads. On a failed older-page request, the existing error handling applies and the
  transcript stays as it was.
- The scroll anchor is captured only for a successful merge and restored after the transcript and
  forms are rendered; if the transcript is empty or the container is absent, rendering stays a
  no-op.
- Chrome visibility on mobile is a layout state, not a stored state; no new failure state is added.

## Boundaries

- OpenCode remains the source of truth for messages and cursors; Ticketbox reads pages and merges
  them client-side. No local transcript storage is introduced.
- Ticketbox frontend owns scroll-anchor capture/restore and narrow-screen layout; no server work is
  involved.
