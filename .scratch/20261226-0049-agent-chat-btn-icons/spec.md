**Status:** done

## Problem Statement

The Agent Chat dialog footer shows wide text buttons, "Add Images" and "Close", beside a compact
composer. They take more horizontal space than their actions need and do not match the icon-only
controls used elsewhere in the Ticket box. The user wants those two buttons to be image-icon and
close-icon buttons.

## Solution

In the Agent Chat dialog footer only, replace the visible "Add Images" text with an image icon and
the visible "Close" text with an X icon. Both remain bordered icon-only buttons with the existing
button surface, hover and focus states, compact icon-button sizing, and inline SVG glyphs. Their
accessible names and tooltips stay "Add Images" and "Close". Their ids, DOM order, disabled and
hidden behavior, and click wiring stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want "Add Images" shown as an image icon button, so that the footer is
   compact and the action is recognizable.
2. As an Agent Chat user, I want "Close" shown as an X icon button, so that the footer is compact
   and the close action is recognizable.
3. As a keyboard or screen-reader user, I want the image button to keep the accessible name and
   tooltip "Add Images", so that I know what it does without visible text.
4. As a keyboard or screen-reader user, I want the close button to keep the accessible name and
   tooltip "Close", so that I know what it does without visible text.
5. As an Agent Chat user, I want the Add Images icon button disabled when image input is blocked and
   hidden while question forms are pending, exactly as before, so that unchanged gating still holds.
6. As an Agent Chat user, I want clicking the image icon button to open the image file picker when
   images can be enqueued, so that attaching images still works.
7. As an Agent Chat user, I want clicking the X icon button to close the Agent Chat dialog, so that
   closing the chat still works.
8. As an Agent Chat user, I want both icon buttons to keep the standard button border and surface,
   compact icon-button padding, footer gap, and existing hover, focus-visible and disabled styling,
   so that they match the rest of the interface.
9. As a user of other dialogs, I want their Add Images and Close text buttons unchanged, so that
   this change stays scoped to Agent Chat.
10. As a developer, I want the existing frontend markup contract tests extended for the two icon
    buttons, so that a revert to visible text or lost accessibility attributes fails the suite.

## Implementation Decisions

- The change covers only the Agent Chat dialog footer's image-pick and close buttons. The Attach
  button and every other dialog's buttons stay unchanged.
- Both buttons are icon-only with no visible text node. They keep the standard bordered button
  surface and existing hover and focus-visible treatment, using compact icon-button padding
  (4px, with centered inline-flex content and line-height 0) instead of the text-button padding.
- Each button contains one inline SVG icon, 14 by 14 rendered pixels, stroke `currentColor`, no
  fill, stroke-width 2, round caps and joins, marked `aria-hidden="true"` and `focusable="false"`.
- The Add Images glyph is a landscape picture-frame icon: a rectangular frame with a small sun or
  dot and a mountain-like line inside it. The Close glyph is an X made of two crossing diagonal
  lines, the same X glyph used by the existing reset icon button.
- Both buttons keep their existing ids, `type="button"`, footer order, and the hidden image file
  input between them. The Add Images button keeps its initial `disabled` attribute.
- Each button carries `aria-label` and `title` with the exact text `Add Images` or `Close`.
- The existing JavaScript that toggles the Add Images disabled and hidden states, opens the file
  input on click, and closes the dialog on the Close click stays unchanged.
- No data, API, configuration, schema, lock or cache changes. The frontend applies the existing
  disabled and hidden state logic to the new icon-only buttons in place; there is no new
  orchestration layer.

## Contracts

### Data

N/A — no stored data, schema or payload changes.

### Interfaces

N/A — no API changes. The button ids, click behavior and accessible names `Add Images` and
`Close` are the preserved UI contract.

### Config

N/A — no configuration keys.

## Invariants

- Only the Agent Chat dialog footer's Add Images and Close buttons become icon-only; their ids,
  order, disabled and hidden behavior, and click wiring are unchanged.
- Both buttons have no visible text and expose the exact accessible names `Add Images` and
  `Close`.
- Other dialogs and the Attach button remain unchanged.

## States and failure

Existing Add Images disabled and hidden states remain: disabled when agent chat input is blocked,
hidden while question forms are pending, and enabled otherwise. The Close button stays enabled.
No new states or failure modes are introduced.

## Boundaries

N/A — no external system, write path, or read path is touched.

## Testing Decisions

- Seam: the frontend markup contract tests in the existing frontend test seam. They read the
  embedded markup and assert public structure and attributes, not implementation internals.
- Prior art: the existing Discover icon-button and copy-icon-button markup assertions.
- Update the existing Agent Chat footer test where it expects text buttons, and add assertions that
  each of the two buttons is icon-only, contains an inline SVG with `aria-hidden`, has the exact
  `aria-label` and `title`, keeps `type="button"`, keeps the Add Images `disabled` attribute, keeps
  the id order with the file input between them, and keeps the existing click and state wiring.
- TDD: each changed behavior gets a failing assertion first, then the minimal markup and styling
  change to pass it.
- Visual check in a browser against isolated data after implementation, per the frontend
  verification reference.

## Required Skills

None — the repository's required `miso` skill and existing static frontend checks in AGENTS.md
already cover this work.

## Acceptance Criteria

- [x] The Agent Chat footer's Add Images button is a bordered icon-only button with an inline
      picture SVG, no visible text, `aria-label` and `title` `Add Images`, `type="button"`, and its
      initial disabled state preserved.
- [x] The Agent Chat footer's Close button is a bordered icon-only button with an inline X SVG, no
      visible text, `aria-label` and `title` `Close`, `type="button"`, and clicking it closes the
      dialog.
- [x] Both buttons keep their ids, footer order, hidden file input placement, compact icon-button
      sizing, footer gap, hover/focus-visible styling, and existing Add Images disabled/hidden and
      file-picker behavior.
- [x] The Attach button and every other dialog's buttons are unchanged.
- [x] The frontend markup contract tests cover both icon buttons and pass, and the repository
      checks for the embedded frontend pass.

## Out of Scope

- Converting other dialogs' Add Images or Close buttons to icons.
- Converting the Agent Chat Attach button.
- Changing button behavior, confirmation, image limits, or keyboard shortcuts.
- Redesigning the footer layout beyond the two icon buttons.
- Adding an icon library or external asset.

## Further Notes

Ticket `201MAQ1JM89S5F3Y4QYGQTADHA7` ("agent chat btn rename") includes a screenshot of the Agent
Chat footer's Add Images and Close buttons. Changing shipped UI behavior takes this ticketless-spec
record in its own `.scratch` directory.
