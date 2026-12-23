# Spec: Compact Agent Chat header status placement

**Status:** done

## Problem Statement

On a narrow screen, the Agent Chat dialog header stacks into three rows: the "Agent Chat" heading,
the session title, and the status pill (for example `Waiting`) alone at the bottom right. The status
pill is a warning the user needs at a glance, but it sits below the title and costs a whole row of
vertical space in a dialog that is already tight on a phone.

## Solution

On narrow screens, place the Agent Chat status pill on the top header row, opposite the "Agent Chat"
heading, and keep the session title on a second row below it. The header becomes two rows instead of
three, and the status pill keeps its current icon, label, tone and size.

The session title on the second row stays one line and is cut with an ellipsis when it does not fit;
the full resolved title is exposed through the title attribute. Desktop Agent Chat keeps its current
single-row header layout.

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile Agent Chat user, I want the status pill on the same row as the "Agent Chat" heading,
   so that the status is at the real top of the dialog.
2. As a mobile Agent Chat user, I want the header to take two rows instead of three, so that the
   chat gets more vertical space.
3. As a mobile Agent Chat user, I want the status pill to keep its existing icon and label, so that
   I still recognise the status at a glance.
4. As a mobile Agent Chat user, I want the session title on its own row below the heading, so that
   the heading and status do not collide with the title.
5. As a mobile Agent Chat user, I want a long session title cut with an ellipsis on one line, so that
   the header stays compact.
6. As a mobile Agent Chat user, I want the full session title available through the title attribute,
   so that a cut title is still reachable.
7. As a mobile Agent Chat user, I want the header to stay usable at 320px and 375px widths, so that
   the heading and status pill both fit without wrapping to a third row.
8. As a mobile Agent Chat user, I want the compact header to work for every status tone, so that
   Working, Waiting and other statuses share the same layout.
9. As a desktop Agent Chat user, I want the header unchanged, so that the existing single-row
   heading, session title and right-aligned status pill remain as they are.
10. As an Agent Chat user, I want the session title and status updates to keep working live, so that
    the header reflects title and status changes without reopening the dialog.
11. As a developer, I want the narrow header layout pinned by frontend contract tests, so that a
    regression fails the check.

## Implementation Decisions

- The change applies only inside the existing narrow breakpoint (`max-width: 48rem`) of the Agent
  Chat dialog header. Desktop header layout, spacing and alignment stay unchanged.
- On narrow screens, the header lays out in two rows: the "Agent Chat" heading and the status pill
  share the first row, with the pill aligned to the right edge; the session title occupies the
  second row across the header width.
- The status pill keeps its existing markup, icon, label, tone classes, font size and padding. The
  pill is no longer given its own row.
- The narrow session title is a single line with overflow hidden and an ellipsis. Its existing
  wrapping behaviour on desktop stays unchanged.
- The header's title element carries the full resolved session title as its native title attribute,
  updated whenever the resolved title is rendered (including fallback to the session id and live
  Agents-list or opened-chat entry refreshes). The attribute is not a new visible control.
- No frontend logic, API, status resolution or tone mapping changes; the existing title and status
  render paths stay the source of both values.
- Web layer owns this presentation rule and applies it at render time. No persisted state, cache,
  lock, backend request or cross-layer ordering is involved.

## Testing Decisions

- Good tests verify observable layout contracts at the existing embedded frontend seam, not private
  implementation details.
- Seam 1: existing embedded frontend markup and CSS contract tests in the frontend test suite. New
  narrow Agent Chat header assertions pin the two-row narrow layout (heading and status pill on the
  first row, session title on the second row), the single-line ellipsis behaviour for the narrow
  session title, and that desktop header rules stay unchanged. The existing narrow header test is
  updated to match the new contract instead of asserting the old wrapping rule.
- Seam 2: a browser check on an isolated ticketbox instance at 320px and 375px phone widths verifies
  the rendered header is two rows with the status pill beside the heading, a long session title
  truncates with an ellipsis and the title attribute carries the full title, and the desktop header
  is unchanged. The browser check is used because rendered layout and truncation cannot be proven
  from CSS text alone. The browser is opened only after the user confirms.
- Tests start red: the new narrow header assertion fails against the current frontend before the
  change.
- Prior art: existing narrow Agent Chat header contract tests in the frontend test suite, and the
  ticketless specs for the mobile Agent Chat footer gap and header title changes.
- Run `node --test scripts/frontend-test.js` and `./scripts/check.sh`.

## Required Skills

- `miso` — per `AGENTS.md`.
- `tdd` — implementation loop.
- `code-review` — review loop.

## Contracts

### Data

N/A — not settled: no persisted data, schema or API payload changes.

### Interfaces

N/A — not settled: no HTTP endpoints, payloads or control ids change.

### Config

N/A — not settled: no new config keys.

## Invariants

- On narrow screens, the Agent Chat dialog header places the heading and status pill on the first
  row and the session title on the second row.
- The narrow session title is one line with an ellipsis; its full resolved text is present in the
  title element's title attribute.
- The status pill keeps its existing icon, label, tone and sizing.
- Desktop Agent Chat header layout and all other dialogs keep their current layout.
- Title and status updates continue to render live through the existing paths.

## States and failure

N/A — not settled: no state transitions, persistence or failure paths change.

## Boundaries

N/A — not settled: no external system is read or written; the change stays inside the embedded
frontend layout and title attribute.

## Acceptance Criteria

- [x] On narrow screens, the status pill shares the first header row with the "Agent Chat" heading,
      aligned to the right, and the session title sits on a second row.
- [x] On narrow screens at 320px and 375px widths, the heading and status pill fit on one row and
      the header takes two rows instead of three.
- [x] The status pill's icon, label, tone and sizing remain unchanged.
- [x] On narrow screens, a long session title is cut with an ellipsis on one line, and the title
      element's title attribute carries the full resolved title; it updates with the displayed title.
- [x] Desktop Agent Chat header layout and all other dialogs remain unchanged.
- [x] New or updated frontend contract test fails before the change and passes after it.
- [x] `node --test scripts/frontend-test.js` and `./scripts/check.sh` pass.
- [x] Browser check at 320px and 375px and desktop verifies the rendered header layout, truncation
      and title attribute.

## Out of Scope

- Changes to the Agent Chat status pill's icon, label, tone, font size or padding.
- Changes to the Agents tab session row status cells.
- Changes to the Agent Chat messages, composer, footer or scrolling behaviour.
- Changes to the desktop Agent Chat header layout or other dialogs.
- Backend, API, database or config changes.

## Further Notes

Follow-up to `.scratch/20261222-0943-agent-chat-title/spec.md`, which set the Agent Chat header title
and left the heading and status pill unchanged. That shipped spec stays untouched.
