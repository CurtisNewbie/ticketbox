**Status:** done

## Problem Statement

On the Homes tab, each Home Option entry's New Chat button uses the default button padding and
font size, so it looks too large beside the compact top-right Home Option Actions icon button and
crowds the row or narrow card.

## Solution

Give the Home Option New Chat button the repository's existing compact action-button sizing —
padding `2px 8px` and `font-size: 12px` — on both desktop table rows and narrow stacked cards.
The label, surface/border styling, states and behaviour stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a desktop user viewing the Homes tab, I want the New Chat button smaller, so it matches the
   compact Home Option action controls and crowds the Actions cell less.
2. As a narrow-screen user, I want the New Chat button smaller on stacked Home Option cards, so it
   takes less vertical and horizontal space.
3. As a user, I want the smaller size matching existing compact comment action buttons, so the UI
   stays visually consistent.
4. As a user, I want the button label to remain `New Chat`, so I still know what it does.
5. As a user, I want the same border, surface colour, hover and focus-visible styling retained, so
   the button remains recognisable and accessible.
6. As a user, I want New Chat hidden when the Home Option has no absolute path, exactly as before,
   so availability rules do not change.
7. As a user, I want New Chat disabled only while its own row or a Home Option action is pending,
   exactly as before, so pending behaviour does not change.
8. As a user, I want clicking New Chat to launch the existing ticketless Agent Chat flow exactly as
   before, so the action is unaffected.
9. As a user, I want the top-right Home Option Actions trigger/menu and the Edit dialog untouched,
   so only the New Chat visual size changes.
10. As a user, I want no backend API, schema or configuration changes, so this stays a pure styling
    change.

## Implementation Decisions

- Scope: only the Home Option `New Chat` button on the Homes tab, in both the desktop table row
  and the narrow stacked-card layout.
- Sizing: apply the same compact sizing as the repository's existing comment action buttons:
  `padding: 2px 8px` and `font-size: 12px`. Scope the rule to the Home Option New Chat button so
  no other buttons change.
- Keep the current class/identity of the button and its label `New Chat`.
- Unchanged: surface background, border, radius, hover/focus-visible outline, pending disabled
  opacity, visibility rule (`absolutePath` non-empty), click behaviour/launch flow, and layout
  alignment inside the row actions.
- Unchanged: Home Option Actions trigger/menu lifecycle, Edit dialog, other Homes controls, other
  tabs.
- No backend API, schema or configuration changes.

## Testing Decisions

- A good test verifies the user-observable sizing contract and unchanged button identity through
  the existing static frontend seam; no behavioural logic changes need new VM tests.
- Modules covered: embedded Homes tab CSS/markup contract for the Home Option New Chat button and
  the existing rendered Home Option entry test that pins its class and presence.
- Seam: the existing static CSS/markup contract seam in the frontend tests verifies the Home Option
  New Chat rule sets `padding: 2px 8px` and `font-size: 12px`, scoped to Home Option entries, while
  the existing rendered-entry test confirms the button keeps its class and label. Catches missing
  or over-broad CSS and accidental markup/class drift; misses actual rendered pixel geometry.
- Prior art: existing frontend tests asserting compact comment action button sizing and Home
  Option entry rendering.
- A real browser check is not the default; ask the user before opening one if rendered sizing
  cannot be settled otherwise. Run the relevant Node frontend tests and static checks during
  implementation, with the full repository gate run in the integration worktree before merge.
- This seam is proposed for confirmation before implementation starts.

## Required Skills

None — AGENTS.md already covers the repository's required skills.

## Acceptance Criteria

- [x] The Homes tab Home Option New Chat button uses `padding: 2px 8px` and `font-size: 12px` on
      desktop rows and narrow stacked cards.
- [x] The sizing rule is scoped to the Home Option New Chat button and does not affect other
      buttons.
- [x] The `New Chat` label, class, surface/border/hover/focus-visible styling, pending disabled
      state, visibility rule and launch flow remain unchanged.
- [x] Home Option Actions trigger/menu, Edit dialog, other Homes controls and other tabs remain
      unchanged.
- [x] No backend API, schema or configuration changes.
- [x] Relevant frontend tests and repo checks pass.

## Out of Scope

- Changing New Chat behaviour, visibility rule, pending handling or launch flow.
- Restyling New Chat colours, border, radius, icon, or making it primary/accent.
- Changing any other buttons or tabs.
- Backend API, schema or configuration changes.

## Further Notes

- Follow-up to the shipped `homes-page-actions` and `homes-delete-in-edit` changes on `main`;
  ticketless spec with no implementation tickets and no ticketbox ticket.
- No data shapes, interfaces, configuration or external boundaries change, so the technical half
  of the spec template is not applicable.
- No new glossary term or ADR is required.
