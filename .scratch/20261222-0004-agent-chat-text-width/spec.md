**Status:** done

## Problem Statement

In an Agent Chat, the Assistant's message bubbles are capped at 85% of the chat area width, so an
assistant response wraps earlier than it needs to and leaves unused space beside it. The reader
gets fewer words per line and a taller conversation than necessary.

## Solution

The Assistant message bubble is capped at 95% of the chat area width instead of 85%, so assistant
responses use almost the full chat row width. The Assistant label stays above the bubble at the
left edge, and the bubble stays anchored to the left.

User message bubbles stay right-aligned and capped at 85%. The wider Assistant width applies at
every viewport width, including narrow and mobile screens. Compaction cards and question forms
stay as they are.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want Assistant message bubbles to take up to 95% of the chat area width,
   so that assistant responses use the available width and wrap less.
2. As a ticketbox user, I want User message bubbles to stay right-aligned and capped at 85%, so
   that the two speakers stay distinguishable by position and width.
3. As a ticketbox user, I want the Assistant label above its bubble at the left edge, so that the
   role stays attached to its message block.
4. As a ticketbox user, I want the wider Assistant bubble on desktop and narrow/mobile screens
   alike, so that Agent Chat reads the same at every viewport width.
5. As a ticketbox user, I want compaction cards and question forms to keep their current layout,
   so that the width change does not disturb them.
6. As a ticketbox user, I want existing message wrapping, markdown rendering and scrolling to stay
   unchanged, so that long content remains readable.
7. As a ticketbox user, I want live-streamed and older-history messages to use the same width as
   loaded messages, so that the layout does not shift as the chat updates.

## Implementation Decisions

- Only Assistant message bubbles change width. The User role keeps its current 85% cap and right
  alignment.
- The Assistant bubble cap becomes 95% of the chat area width, replacing 85% for that role. It
  stays left-anchored with the Assistant label at its left edge.
- The width rule applies at every viewport width; no narrow-screen rule overrides it.
- Compaction cards and pending or settled question forms keep their current layout and styles.
- No data, database schema, API, config, lock or cache changes. The change is layout-only and
  belongs in the embedded frontend; no layer owns orchestration, locking or cache invalidation.

## Contracts

### Data

N/A — layout-only change; no table, payload or key changes. There is no stored data behind the
bubble width.

### Interfaces

N/A — no API or message field changes; the existing Assistant and User role values drive the
layout.

### Config

N/A — no configuration changes.

## Invariants

- Assistant message bubbles are left-anchored, take at most 95% of the chat area width, and keep
  the Assistant label above them at the left edge.
- User message bubbles remain right-anchored and take at most 85% of the chat area width, with the
  User label above them at the right edge.
- Compaction cards and question forms are not resized or re-aligned by this change.
- No viewport breaks or overrides the Assistant and User width rules.

## States and failure

N/A — no state transitions, persistence or failure paths change.

## Boundaries

N/A — no external system boundary; the change stays inside the embedded frontend layout.

## Testing Decisions

- Tests assert the observable layout contract at the existing frontend test seam, not implementation
  details.
- Proposed seam: existing frontend assertions in `scripts/frontend-test.js` that match the embedded
  frontend's CSS; add assertions covering the Assistant 95% cap, the User 85% cap, left/right
  anchoring, and that no narrow-screen rule overrides the caps.
- TDD starts red: the new assertions fail before the change and pass after it.
- No browser check is planned; the CSS contract and frontend tests settle the change. If a rendered
  visual check is wanted, confirm before opening a browser.

## Required Skills

None — AGENTS.md already covers the repo's required skills.

## Acceptance Criteria

- [x] Assistant message bubbles are capped at 95% of the chat area width.
- [x] Assistant message blocks stay left-aligned, with the Assistant label and bubble at the left
      edge.
- [x] User message bubbles stay right-aligned and capped at 85% of the chat area width.
- [x] The width rules apply on desktop and narrow/mobile viewports alike.
- [x] Compaction cards and question forms keep their existing layout.
- [x] Existing message wrapping, markdown rendering, scrolling and live/history rendering still
      work.
- [x] Updated frontend tests and `./scripts/check.sh` pass.

## Out of Scope

- Widening User message bubbles.
- Changing message content, labels, markdown rendering or question form behaviour.
- Changing Agent Chat dialog dimensions, scrolling or mobile sheet layout.
- Backend, API, database, remote access or authentication changes.

## Further Notes

Supersedes the 85% bubble cap for Assistant messages set by
`.scratch/20261221-1442-agent-chat-layout/spec.md` (shipped, frozen); the User 85% cap and all
other rules of that spec remain in force.
