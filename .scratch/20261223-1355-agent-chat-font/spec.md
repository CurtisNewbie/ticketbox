**Status:** done

## Problem Statement

On a narrow desktop window, the Agent Chat message input text is larger than the chat history text. The
user sees a different font size between the input field and the messages in the chat history.

## Solution

The 16px form-control font size that prevents iPhone focus auto-zoom applies only to narrow touch
devices. A narrow desktop window keeps the desktop 14px control font size, matching Agent Chat history
and the rest of the desktop UI, while mobile remains at 16px.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user in a narrow window, I want the Agent Chat input text to match the chat history
   text size, so that the conversation reads consistently.
2. As a desktop user in a narrow window, I want other form controls to keep the desktop font size, so
   that resizing the window does not change the form typography.
3. As an iPhone user, I want form controls on narrow screens to keep 16px text, so that focusing a
   field does not auto-zoom the page.
4. As a mobile user, I want the no-zoom protection to remain active, so that the earlier mobile fix
   keeps working.
5. As a user on wide desktop screens, I want the existing 14px typography unchanged.
6. As a maintainer, I want a regression test pinning the touch-only scope, so that the width-only
   rule cannot return.

## Implementation Decisions

- The existing narrow-screen 16px rule for input, select and textarea is narrowed to touch devices
  by combining the existing narrow width media condition with `hover: none` and `pointer: coarse`.
- Desktop pointer devices keep the base inherited 14px font size at every window width.
- Mobile touch devices within the narrow width bound keep 16px control text.
- No Agent Chat-specific override is added; the fix is at the shared control rule.
- No JavaScript or server behavior changes.

## Testing Decisions

- Tests pin observable CSS behavior at the existing frontend test seam: node tests over the embedded
  page styles. The test asserts the 16px control rule exists only under the touch-scoped narrow media
  condition and that the base control rule keeps inherited desktop typography.
- Prior art is the existing narrow-screen form-control font-size test in the frontend logic test
  suite.
- The full existing suite stays green, including embedded script syntax and input attribute checks.

## Contracts

### Data

N/A — presentation only; no stored data changes.

### Interfaces

N/A — no API or message change.

### Config

N/A — no configuration key changes.

## Invariants

- Narrow width alone never changes form-control font size on a pointer device.
- Narrow touch devices keep 16px form-control text.

## States and failure

N/A — no state machine or failure path.

## Boundaries

N/A — browser-only style change; no external system.

## Required Skills

None — `AGENTS.md` requires `miso` for this repo.

## Acceptance Criteria

- [x] On a narrow desktop window, Agent Chat input text and chat history use the same 14px size.
- [x] On a narrow desktop window, input, select and textarea controls remain 14px.
- [x] On a narrow touch device, input, select and textarea controls remain 16px.
- [x] A frontend test fails if the 16px rule applies to narrow pointer devices.
- [x] Frontend checks and the full suite stay green.

## Out of Scope

- Changing Agent Chat history typography, layout or message styling.
- Changing the base desktop typography.
- Any server, API or data change.

## Further Notes

The shipped iPhone dialog layout behaviour is preserved; only its accidental application to narrow
desktop windows is removed.
