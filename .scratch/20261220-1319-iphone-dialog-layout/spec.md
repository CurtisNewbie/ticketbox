**Status:** done

## Problem Statement

On an iPhone 12 Pro (390×844 CSS viewport) the Ticket box UI is a bit off and dialogs misbehave: the
tab row overflows horizontally and clips the Remote tab, focusing a dialog field auto-zooms the page
because the controls use 14px text, and scrolling inside a dialog with a long description looks like
the dialog tears apart — the description area breaks and the dialog shifts while scrolling on iOS
Safari.

## Solution

Make the UI fit a phone width cleanly and keep dialogs inside the visible viewport with one stable
scroll container: tabs fit or wrap without horizontal page overflow, dialog controls use 16px text on
narrow screens so iOS does not auto-zoom, dialogs cap at the small viewport height and scroll only
inside the dialog body with scroll chaining contained, iOS scroll lock suppresses overscroll, the
description auto-grow stops reacting to height-only viewport changes, and mobile drop the blurred
dialog backdrop that composites badly while scrolling on iOS.

## Repos

- ticketbox — base `main`

## User Stories

1. As an iPhone user, I want the tab row to fit the viewport without horizontal page overflow, so that no tab is clipped and the page does not shift sideways.
2. As an iPhone user, I want a narrow screen to tighten tab spacing so all tabs fit one row where width allows, and wrap cleanly if they do not.
3. As an iPhone user, I want dialog inputs, selects and textareas to use 16px text on narrow screens, so that focusing a field does not auto-zoom the page.
4. As an iPhone user, I want every dialog capped at the small viewport height, so that browser toolbars appearing or disappearing do not clip or resize the dialog mid-scroll.
5. As an iPhone user, I want only the dialog body to scroll, so that the dialog header and footer stay fixed and the dialog itself never scrolls as a second container.
6. As an iPhone user, I want overscroll inside the dialog body contained, so that reaching an end does not scroll the page behind the dialog.
7. As an iPhone user, I want the page behind a dialog locked against overscroll while a dialog is open, so that scrolling inside the dialog never drags the background page.
8. As an iPhone user, I want description auto-grow to recalculate only when the viewport width changes, so that iOS toolbar show/hide height changes during scrolling do not reset the tall textarea and jump the dialog.
9. As an iPhone user, I want the blurred dialog backdrop turned off on narrow screens, so that iOS Safari does not show compositing tears while scrolling content behind the dialog.
10. As a desktop user, I want the desktop layout, blurred backdrop, dialog sizing and 14px controls unchanged, so that the mobile fix does not regress desktop use.
11. As a user, I want the dialog header and footer to stay visible and the description area to scroll smoothly with the dialog body, so that long descriptions remain readable and editable on the phone.
12. As a user, I want the existing dialog auto-grow at open, input and width change to keep working, so that descriptions still grow to show their text.

## Implementation Decisions

- Narrow-screen breakpoint is the existing 48rem media query (max-width: 48rem).
- Tabs: allow the tab row to wrap as a fallback and tighten tab button horizontal padding on narrow
  screens (8px each side) so the five tabs fit one row at 390px width without page horizontal
  overflow.
- Narrow screens set input, select and textarea font-size to 16px; desktop keeps the existing size.
- Dialogs: hide dialog-level overflow so the dialog element cannot scroll; cap max-height with 90vh
  fallback and 90svh (small viewport height) as the effective value; keep the dialog body as the
  only scroll container with overflow-y auto.
- Dialog body gets overscroll-behavior: contain; the scroll-locked html/body state also gets
  overscroll-behavior: none alongside overflow: hidden.
- The window resize handler for open description auto-grow recalculates only when the viewport width
  changed since the last auto-grow pass; height-only resizes (iOS toolbar, keyboard) do nothing.
  Auto-grow still runs on dialog open, description input and width changes.
- Under 48rem, dialog::backdrop removes the backdrop-filter blur (both standard and -webkit
  properties set to none); wider viewports keep the blur.
- The three shipped behaviours adjusted here — dialog scroll lock, description auto-grow and dialog
  backdrop blur — keep their normal behaviour outside the narrow-screen case.

## Contracts

### Data

N/A — no stored data, schema or payload changes.

### Interfaces

N/A — no API, message or endpoint changes. Presentation CSS and one frontend resize guard only.

### Config

No config key. The narrow breakpoint is the existing 48rem threshold; dialog height uses the
existing 90vh convention capped by 90svh.

## Invariants

- At 390px width the document has no horizontal overflow; no tab is clipped off-screen.
- On narrow screens, form controls are at least 16px text so focus does not trigger iOS auto-zoom.
- One dialog scroll container: the dialog element does not scroll; only the dialog body scrolls.
- Dialog height never exceeds the small viewport height (with a 90vh fallback browser).
- Wrapping or scrolling inside a dialog never chains to the page behind it.
- Height-only viewport changes do not reset description textarea height.
- Desktop layout and backdrop blur stay as before.

## States and failure

N/A — no new state transitions or failure paths; existing dialog open/close scroll lock scope is
unchanged.

## Boundaries

Browser-only presentation and layout. No external system, no server change.

## Testing Decisions

- Add behavior assertions in the existing frontend test seam (node tests checking exported ticket
  logic and embedded index.htm wiring/styles) that pin: narrow tab spacing/wrapping, 16px narrow
  control font-size, dialog overflow hidden plus 90svh cap, dialog-body overscroll containment,
  scroll-lock overscroll, backdrop blur removed under 48rem, and the width-change-only auto-grow
  guard. Reverting any of these must fail a test.
- Verify in the browser with iPhone 12 Pro viewport (390×844, mobile, touch): document scrollWidth
  equals clientWidth, tabs fit, computed narrow input/textarea font-size is 16px, dialog max-height
  stays within visible viewport, dialog body scrolls with header/footer fixed, overscroll behavior
  computed, backdrop-filter none on narrow and still blur on wide desktop.
- Keep existing full suite green, including embedded script syntax and input attribute checks.

## Required Skills

None — `AGENTS.md` requires `miso` for this repo.

## Acceptance Criteria

- [x] At 390px viewport, tabs fit without horizontal page overflow and no tab is clipped.
- [x] Narrow-screen dialog inputs, selects and textareas use 16px font-size; desktop keeps 14px.
- [x] Dialog element does not scroll; dialog body is the only scroll container and uses 90svh cap with 90vh fallback.
- [x] Dialog body and scroll-locked page contain overscroll; background does not scroll behind the dialog.
- [x] Description auto-grow recalculates only on viewport width change, not height-only resizes.
- [x] Dialog backdrop blur is disabled under 48rem and kept on desktop.
- [x] Browser check on iPhone 12 Pro viewport confirms layout and dialog scroll behavior; desktop unchanged.

## Out of Scope

- Desktop layout, typography and backdrop changes.
- A JavaScript position-fixed body scroll lock rewrite.
- Rewriting description auto-grow on desktop or capping description textarea height.
- Remote access flow, agent chat internals, ticket image dialogs beyond shared dialog CSS.
- Backend, API or schema changes.

## Further Notes

Diagnosis came from browse emulation at 390×844 (document scrollWidth 397 vs 390 from `.tabs`
scrollWidth 385; 14px control font) plus code inspection of dialog sizing, nested scrolling,
scroll lock, resize-driven auto-grow and backdrop-filter. iOS-Safari-only compositing behaviour
cannot be fully reproduced in Chromium; the mobile browser check verifies the layout/layout rules
that address it.
