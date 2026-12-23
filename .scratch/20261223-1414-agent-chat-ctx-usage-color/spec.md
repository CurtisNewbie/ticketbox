**Status:** done

## Problem Statement

The Agent Chat footer shows context usage in one muted text color regardless of how much of the
model's context window has been consumed. The user cannot tell at a glance that usage has crossed a
high or critical threshold before sending more messages.

## Solution

Color the Agent Chat context usage text by its absolute used-token count: above 200,000 tokens the
text turns yellow using the existing warning theme color, and above 300,000 tokens it turns red
using the existing danger theme color. Usage at or below 200,000 keeps the current muted color, and
values from 200,001 to 300,000 inclusive are yellow. Everything else about the indicator — its
compact `used / limit` text, tooltip and accessible label, placement, visibility and refresh
behavior — stays unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user viewing an Agent Chat, I want the context usage text to turn yellow once
   usage exceeds 200,000 tokens, so that I can see the session is getting large without hovering.
2. As a ticketbox user viewing an Agent Chat, I want the context usage text to turn red once usage
   exceeds 300,000 tokens, so that I can recognize the session is near its limit at a glance.
3. As a ticketbox user viewing an Agent Chat below the warning threshold, I want the context usage
   text to keep its current muted appearance, so that normal usage does not add visual noise.
4. As a ticketbox user, I want the threshold check to use the absolute used-token count rather than
   a percentage of the model limit, so that the colors stay predictable across models with
   different context windows.
5. As a ticketbox user watching live usage updates, I want the color to change when a refresh
   crosses a threshold and revert when usage drops or resets, so that the indicator stays accurate
   as the session runs.
6. As a ticketbox user in a light or dark theme, I want the yellow and red to use the existing
   theme warning and danger colors, so that contrast and visual consistency match the rest of the
   app.
7. As a ticketbox user, I want only the text color to change, with no background badge, border or
   layout change, so that the footer remains compact and the buttons stay grouped on the right.
8. As a ticketbox user, I want the compact text, tooltip and accessible label to remain unchanged,
   so that existing context reading behavior is preserved.
9. As a mobile Agent Chat user, I want the same color thresholds and footer layout on narrow
   screens, so that the change behaves the same on every surface.
10. As a ticketbox user on a session with transient opencode failures, I want the retained last
    value to keep its correct color, and a definitively unavailable session to hide the indicator
    as before, so that failure handling is unchanged.
11. As a ticketbox maintainer, I want the threshold classification pinned by frontend logic and
    embedded-contract tests, so that a later usage display change cannot regress the colors.
12. As a ticketbox maintainer, I want no backend, API, database or configuration changes, so that
    this remains a presentation-only change.

## Implementation Decisions

- Apply color classification in the embedded frontend only, derived from the same normalized
  context usage that already produces the compact text and tooltip. No backend, API payload,
  database, schema or configuration change is involved.
- Thresholds are strict `>` comparisons on absolute used tokens: `usedTokens > 300000` is danger
  (red); otherwise `usedTokens > 200000` is warning (yellow); every other value, including exactly
  200,000 and 300,000, uses the default muted text color. Red takes precedence above 300,000.
- The context usage view exposes the tone classification alongside the existing text and tooltip,
  and the render path applies a tone class to the existing indicator element. Tone classes map to
  the existing theme tokens `--danger-text` for red and `--warn-text` for yellow, with the default
  indicator style retaining `--text-muted`.
- Only the text color changes. The indicator keeps its existing compact text, tooltip,
  accessible label, hidden-until-positive rule, left-side footer placement, size and overflow
  behavior.
- Live entry refreshes, transient-error retention, definitive clearing and dialog open/close reset
  continue through the existing context usage state and rendering path, so the color follows the
  displayed value automatically.
- Threshold constants live in the frontend context usage logic rather than being duplicated in
  CSS or markup; theme colors stay in the existing theme CSS variables.

## Testing Decisions

- Good tests pin observable behavior at existing seams, not private helper internals.
- Seam 1 — shared frontend logic tests in the existing Node frontend test suite: classify boundary
  values around 200,000 and 300,000 (default at 200,000, warning at 200,001 and 300,000, danger at
  300,001) and verify existing formatted text and tooltip remain unchanged.
- Seam 2 — embedded frontend contract/VM tests in the existing Node frontend test suite: verify the
  rendered indicator receives the expected tone class from the view, updates when entry loads
  cross thresholds, retains its class on transient failures, clears on definitive unavailability,
  and resets on open/close; assert the CSS maps warning to the theme warning text token and danger
  to the theme danger text token.
- Tests start red before implementation and fail if the threshold behavior or CSS mapping is
  reverted.
- Prior art: existing context usage logic and embedded Agent Chat footer tests in the frontend
  test suite.
- Runs: the focused Node frontend test suite during implementation; `./scripts/check.sh` at the
  final gate. No browser automation is required.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Acceptance Criteria

- [x] Context usage text uses the default muted color at and below 200,000 used tokens.
- [x] Context usage text uses the warning yellow theme color for used tokens above 200,000 through
      300,000 inclusive.
- [x] Context usage text uses the danger red theme color for used tokens above 300,000.
- [x] The color updates with live usage refreshes, retained values, clears and dialog resets while
      compact text, tooltip, accessible label, placement and visibility behavior stay unchanged.
- [x] Only text color changes; no background, border or layout change is introduced.
- [x] Frontend logic and embedded contract tests cover the thresholds and CSS mapping, fail before
      the change and pass after it; existing checks stay green.
- [x] Light and dark themes use the existing warning and danger text theme tokens.

## Out of Scope

- Changing the context usage threshold values, source, formatting, tooltip, accessible label or
  visibility rules.
- Changing context usage on the Agents list, Agent Chat header or ticket views.
- Adding a progress bar, background badge, icon or new theme colors.
- Backend, API, database, schema or configuration changes.
- Browser or visual automation beyond the agreed automated seams.

## Further Notes

This follow-up changes shipped context usage presentation from `.scratch/20261223-0957-agent-chat-ctx-usage/spec.md`.
That shipped spec stays untouched; this change owns its own record.
