# Spec: Discover icon in the header icon cluster

**Status:** done

## Problem Statement

The Discover radar icon sits at the right end of the Agents filter row, which places it on a second
line under the header icon cluster and makes it look detached from Refresh and Theme. It is also
styled as a smaller filter icon button (14px icon, compact padding), so the three right-side icon
buttons do not look consistent.

## Solution

Move Discover into the top header icon cluster beside Refresh and Theme, shown only while the Agents
tab is active. Give all three header icon buttons the same 16px icon size and 6px padding, so they
read as one consistent group on one line. Keep the radar icon, its `Discover Sessions` accessible
name/tooltip, the `agents-discover` id and the unchanged Discover Sessions dialog. The Agents filter
row returns to the Home filter and reset only, hidden on narrow screens as before.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agents page user, I want Discover beside Refresh and Theme in the header icon cluster, so
   that all icon actions sit together on one line instead of Discover taking a second line below
   the header.
2. As an Agents page user, I want Discover to look the same size and style as Refresh and Theme, so
   that the three header icons are consistent.
3. As an Agents page user, I want Discover to show only while the Agents tab is active, so that the
   header stays uncluttered on other tabs.
4. As an Agents page user, I want the Discover icon to keep the accessible name and tooltip
   `Discover Sessions` and id `agents-discover`, so that discovery behavior is unchanged.
5. As a narrow-screen Agents page user, I want Discover still reachable in the header, so that
   discovery remains available where the Agents filter row is hidden.
6. As an Agents page user, I want the Discover Sessions dialog and its compact rows unchanged, so
   that this change only moves and restyles the trigger button.
7. As a Developer, I want structural tests pinning the header placement, visibility toggle and shared
   icon-button styling, so that the layout stays consistent.

## Implementation Decisions

- The Discover button moves out of the Agents filter row into the header action cluster, placed after
  the Theme toggle and before the Sign Out button: Refresh, Theme, Discover.
- The button uses the same header icon-button treatment as Refresh and Theme: inline-flex centered,
  6px padding, 16px stroke `currentColor` radar SVG with `aria-hidden="true"` and
  `focusable="false"`. It no longer uses the smaller filter icon-button class or its muted color.
- The button keeps `id="agents-discover"`, `type="button"`, `aria-label="Discover Sessions"`,
  `title="Discover Sessions"`, and no visible text.
- The button starts `hidden` in the markup and tab rendering sets its `hidden` flag to whether the
  active tab is Agents, so it is visible on the Agents tab only and hidden on every other tab. The
  existing click binding to open the Discover Sessions dialog stays unchanged.
- The Agents filter row returns to the Home filter select and reset only. The Discover-only narrow
  override is removed, so the Agents filter row is hidden on narrow screens as it was before, while
  the header Discover icon stays visible on the Agents tab. The right-align auto-margin rule for
  Discover in the filter row is removed.
- The Discover Sessions dialog, its compact two-line rows and Attach behavior stay unchanged.
- Frontend structural tests are updated: Discover lives in the header action cluster between Theme
  and Sign Out; it shares the header icon size/padding rule; it is not in the Agents filter row; the
  narrow rule hides the Agents filter row without a Discover override; tab rendering toggles the
  Discover button hidden flag so it shows only on the Agents tab.

## Contracts

### Data

N/A — no data shape changes.

### Interfaces

| Interface | Contract |
|---|---|
| Header action cluster | Refresh, Theme, Discover (Agents tab only), Sign Out; Discover keeps `id="agents-discover"`, `type="button"`, no visible text, `aria-label`/`title` `Discover Sessions`, 16px radar SVG and 6px padding matching Refresh and Theme |
| Agents filter row | Home filter select and reset only; hidden on narrow screens as before |
| Discover Sessions dialog | Unchanged: title, loading/empty/error-with-Retry/list states, compact rows, Close, Attach |
| HTTP API | Unchanged; no endpoint or payload change |

### Config

N/A — no configuration key changes.

## Invariants

- Discover is visible only while the Agents tab is active and sits in the header icon cluster with
  Refresh and Theme on the same line, with the same 16px icon size and 6px padding.
- The Discover button keeps `id="agents-discover"`, opens the same Discover Sessions dialog and
  keeps the accessible name/tooltip `Discover Sessions`.
- The Discover Sessions dialog, compact rows, Attach flow and backend endpoints stay unchanged.
- The Agents filter row holds only the Home filter and reset and stays hidden on narrow screens as
  before.
- No backend, generated API documentation, glossary or ADR change is needed.

## States and failure

The Discover icon has no pending or failure state; it is either visible (Agents tab) or hidden
(other tabs), including when the dialog opens and closes. The Discover Sessions dialog keeps its
existing loading, empty, error-with-Retry and list states. No new failure path is introduced.

## Boundaries

- No external system boundary changes.
- Only the embedded frontend page is changed; the desktop app shows the updated page after the usual
  build and install.

## Testing Decisions

- Frontend structural seam in the existing frontend test script: asserts Discover is in the header
  action cluster after Theme and before Sign Out, shares the header icon button style rule, has no
  visible text and keeps the radar SVG/accessible name, is absent from the Agents filter row, the
  narrow rule hides the filter row as before, and tab rendering toggles its hidden flag for the
  Agents tab.
- Existing frontend logic tests for the Discover dialog and Attach flow stay green unchanged.
- Browser check with `browse` against an isolated ticketbox instance on the embedded page: Agents
  tab shows Refresh, Theme and Discover as three consistent icons on one header row; Discover is
  hidden on other tabs; dialog still opens with compact rows.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] Discover is in the header icon cluster after Theme and before Sign Out, shown only on the
      Agents tab.
- [x] Refresh, Theme and Discover share the same 16px icon size and 6px padding and render on one
      consistent header line.
- [x] Discover keeps `id="agents-discover"`, no visible text, and `aria-label`/`title`
      `Discover Sessions`; clicking it opens the unchanged Discover Sessions dialog.
- [x] Agents filter row holds only Home filter and reset and is hidden on narrow screens as before.
- [x] Frontend structural tests, the browse check and the full check pass.

## Out of Scope

- Changing the Discover Sessions dialog, compact rows, unknown-session listing, Attach behavior or
  backend endpoints.
- Changing Refresh, Theme, Sign Out, Home filter, reset or Agents list behavior.
- Adding new icons or external assets.

## Further Notes

No glossary term or ADR change is needed.
