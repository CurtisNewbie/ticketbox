**Status:** done

## Problem Statement

On a mobile layout, Agent Chat content overflows its panel horizontally. Long unbroken text in
question forms and compaction cards extends outside the message panel, and the message list can be
scrolled left and right so that the conversation becomes shifted and clipped. In the same mobile
layout, double-tapping the screen zooms the page instead of leaving the layout in place.

## Solution

Keep all Agent Chat text inside its panel on mobile: the message list must not scroll horizontally,
and long unbroken text in question forms, settled forms, and compaction cards must wrap within the
dialog. Preformatted code blocks and tables remain internally scrollable because their content is
not prose and wrapping would make it unreadable.

Disable double-tap zoom across the whole mobile layout while keeping pan and pinch-zoom. Leave the
viewport meta unchanged and leave desktop layout unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile user reading Agent Chat, I want long unbroken text to wrap inside the message panel, so that the conversation stays readable without scrolling sideways.
2. As a mobile user reading Agent Chat, I want the message list to stop at the dialog edge, so that swiping horizontally does not shift the conversation out of view.
3. As a mobile user answering a question form, I want long paths, tokens, titles, and descriptions in the form to wrap inside their card, so that the question and its options remain visible.
4. As a mobile user viewing a settled question or a compaction card, I want long text inside those cards to wrap, so that the history does not widen the message list.
5. As a mobile user reading a code block or table in Agent Chat, I want that block to scroll inside itself, so that code stays formatted and other messages keep their normal width.
6. As a mobile user browsing any screen, I want a double tap not to zoom the page, so that taps on buttons, links, and messages do not change the layout scale.
7. As a mobile user, I want the new zoom rule to keep pinch zoom and pan available, so that I can still inspect the screen at my chosen scale.
8. As a desktop user, I want Agent Chat and the rest of the app to keep their existing layout and zoom behavior, so that the mobile fix does not change desktop use.

## Implementation Decisions

- Apply the overflow fix in Agent Chat's dialog body and message list on mobile: wrap long unbroken text anywhere within the dialog, and clip horizontal overflow on the message list while preserving vertical scrolling. The dialog body's existing overflow shorthand clips both axes; do not duplicate horizontal overflow declarations.
- Question form and settled form text (titles, descriptions, field labels, option labels/descriptions, headers, answers, errors, actions, and role labels) and compaction card text must wrap within their cards. Card and flex children must be able to shrink within the dialog width. Prose wrapping inherits from the dialog body; the guard selectors set only the non-inherited shrink and max-width constraints.
- Preformatted code blocks and tables keep their own internal horizontal scrolling. Do not wrap or clip their content.
- Follow the existing View dialog mobile overflow-guard pattern for the Agent Chat dialog: include the dialog body's direct children as selectors alongside the specific card, field, and text selectors, rather than a separate guard mechanism. Keep the guard list complete for Agent Chat's form and chat elements.
- Keep Agent Chat's existing ordinary message bubble wrapping; the fix extends wrapping to the uncovered card text and contains any remaining overflow at the list boundary.
- Apply `touch-action: manipulation` to the document root and body inside the existing narrow/mobile media rule. This suppresses double-tap zoom across the mobile layout wherever no pre-existing component touch-action override applies; pre-existing component overrides (such as the View dialog) stay unchanged. The new rule leaves pinch zoom enabled.
- Leave the viewport meta unchanged; do not use `maximum-scale` or `user-scalable`. Do not disable pinch zoom.
- No JavaScript, handler, API, database, or markup changes. Desktop rules stay unchanged.

## Testing Decisions

- Good tests pin observable layout contracts, not implementation internals: narrow-layout CSS rules must keep Agent Chat's dialog body wrapping and horizontal clipping, message-list horizontal clipping with vertical scrolling, card/field shrink constraints inherited from the dialog body, and pre/table internal scrolling intact.
- The mobile zoom contract pins `touch-action: manipulation` on the narrow-layout root/body, while asserting that the viewport meta stays as-is and single.
- Test through the existing frontend contract test suite that parses the embedded narrow and desktop CSS rules, alongside its existing Agent Chat layout and viewport-meta checks. Extend those tests; do not add a browser automation stack.
- Run the focused frontend contract test during implementation, then the repo's standard check gate before handover.
- Browser verification is not part of this spec; the agreed seam is contract tests only.

## Required Skills

- `miso` — repo-required skill for all ticketbox work; the change is in the embedded frontend served by the miso backend.

## Acceptance Criteria

- [x] On a narrow mobile layout, Agent Chat's message list does not scroll horizontally; long unbroken text in messages and question/settled/compaction cards wraps inside the dialog.
- [x] Preformatted code blocks and tables in Agent Chat still scroll horizontally inside themselves without widening the message list.
- [x] On a mobile layout, double-tapping anywhere does not zoom the page; the new rule keeps pan and pinch-zoom available, and pre-existing component overrides stay unchanged.
- [x] The viewport meta is unchanged and desktop layout rules are unchanged.
- [x] Frontend contract tests cover the overflow and double-tap rules and pass; existing Agent Chat layout and viewport tests stay green.

## Out of Scope

- Changing the viewport meta, using `user-scalable=no`, or disabling pinch-zoom.
- Changing pre-existing per-component touch-action overrides (such as the View dialog).
- Desktop layout changes.
- JavaScript, backend, API, database, or markup changes.
- Agent Chat history, markdown rendering, image handling, or list behavior changes.
- Browser-based or gesture-automation tests.

## Further Notes

- Reproduced from mobile Agent Chat screenshots showing horizontal message shift and text outside the panel. Root causes identified in reconnaissance: the message list had vertical overflow only (computing to horizontal auto-scroll), question/form and compaction card text lacked wrapping, and no mobile touch-action rule existed.
- The existing narrow breakpoint is the layout's mobile media rule; no new breakpoint is introduced.

## Contracts

### Data

N/A — no stored data or payload changes.

### Interfaces

N/A — no API, message, or UI markup contract changes.

### Config

N/A — no config keys.

## Invariants

- On mobile layout, Agent Chat's message list never scrolls horizontally.
- Prose and form/card text wraps within the dialog by inheritance from the dialog body; preformatted blocks and tables scroll internally instead.
- Mobile double-tap zoom is suppressed by the root/body rule; pinch-zoom remains enabled by the new rule, and pre-existing component overrides stay unchanged.
- Desktop presentation and the viewport meta stay unchanged.

## States and Failure

N/A — presentation-only CSS; no state machine, failure code, or retry boundary.

## Boundaries

N/A — no external system writes, reads, or cache ordering. No lock or cache is involved; the browser's existing stylesheet and media-query evaluation own the behavior.
