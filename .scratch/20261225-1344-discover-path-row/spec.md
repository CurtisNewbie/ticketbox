# Spec: Discover dialog absolute path on its own row

**Status:** done

## Problem Statement

Each Discover Sessions row puts the opencode session id and the absolute directory path on the same
line. A long path is cut with an ellipsis, so the user cannot read where the session lives without
hovering the tooltip.

## Solution

Give the absolute directory path its own row under the session id, making each row three lines:
title with status pill, session id, then the full absolute path. The path wraps at any character
when it is wider than the available space instead of truncating, so the whole path is always
visible. Title, session id, status, Attach button and dialog behavior stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Discover dialog user, I want the absolute directory path on its own row, so that it does not
   compete for width with the session id.
2. As a Discover dialog user, I want the full absolute path visible, wrapping at any character when
   it is long, so that I can read the session's directory without hovering a tooltip.
3. As a Discover dialog user, I want the session id to stay whole on its own line, so that it remains
   readable and copyable.
4. As a Discover dialog user, I want the title and status pill on the first line and the Attach
   button right-aligned across the row, so that scanning and attaching stay quick.
5. As a Developer, I want structural tests pinning the three-line row structure and path wrapping, so
   that the layout does not regress.

## Implementation Decisions

- Each Discover Sessions row keeps the horizontal flex card with the flexible left block and the
  right-aligned Attach button; the left block now stacks three rows:
  - Line 1: opencode title (or session id fallback), bold single-line with ellipsis and full-title
    `title` tooltip, followed by the status pill.
  - Line 2: the session id in muted monospace, kept whole on one line with its `title` tooltip.
  - Line 3: the absolute directory path in muted text, on its own block spanning the left block's
    width, with `white-space: normal` and `overflow-wrap: anywhere` so it wraps instead of
    truncating; it keeps its full-value `title` tooltip. It has no ellipsis, nowrap or hidden
    overflow clipping.
- The side-by-side session id and directory row wrapper is removed; id and directory are separate
  stacked lines inside the row's left block, in that order, before the Attach button.
- Compact row padding and gap, Attach button styling, title truncation, status pill and the dialog's
  loading/empty/error-with-Retry states stay as shipped.
- Frontend structural tests are updated: each row's left block stacks title line, id line and
  directory line; the directory is not in the same flex row as the id and has wrapping rules with
  no ellipsis/nowrap; the id stays no-shrink/nowrap; Attach remains appended to the row after the
  main block.

## Contracts

### Data

N/A — no data shape changes.

### Interfaces

| Interface | Contract |
|---|---|
| Discover Sessions dialog rows | Three-line left block: line 1 title + status pill; line 2 session id (whole, one line); line 3 full absolute path (wraps at any character, no ellipsis); Attach right-aligned |
| Discover Sessions dialog | Unchanged: title, loading/empty/error-with-Retry/list states, Close, Attach behavior |
| HTTP API | Unchanged; no endpoint or payload change |

### Config

N/A — no configuration key changes.

## Invariants

- Every Discover row shows title (id fallback), status pill, session id, full absolute path and
  Attach.
- The absolute path is on its own row and is never truncated with an ellipsis; it wraps when wider
  than the row.
- The session id stays whole on one line with its tooltip; the title truncates with its tooltip.
- The Attach button stays right-aligned and never wraps under the text.
- Dialog behavior, endpoints, request flow and Attach flow stay unchanged.
- No backend, generated API documentation, glossary or ADR change is needed.

## States and failure

No new states or failure paths: the dialog keeps its existing loading, empty, error-with-Retry and
list states, and each row keeps its existing content and Attach behavior. Only the directory's line
placement and wrapping change.

## Boundaries

- No external system boundary changes.
- Only the embedded frontend page is changed; the desktop app shows the updated page after the usual
  build and install.

## Testing Decisions

- Frontend structural seam in the existing frontend test script: asserts the row left block stacks
  title line, then id, then directory; directory sits outside the id meta flex row, has normal
  wrapping with `overflow-wrap: anywhere` and no nowrap/ellipsis/hidden clipping; id keeps whole
  nowrap/tooltip; Attach appended to the row after the main block; title tooltip retained.
- Existing frontend logic tests for the Discover dialog and Attach flow stay green unchanged.
- Browser check with `browse` against an isolated ticketbox instance: Discover Sessions rows show
  three lines with full wrapping paths and right-aligned Attach.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] Discover Sessions rows stack title+status, session id, and full absolute path on separate
      lines, with the path wrapping at any character and never truncated.
- [x] Session id stays whole on one line with tooltip; title truncates with tooltip; Attach stays
      right-aligned.
- [x] Dialog behavior and Attach flow stay unchanged.
- [x] Frontend structural tests, the browse check and the full check pass.

## Out of Scope

- Changing the Discover button, dialog title, loading/empty/error states, endpoints, unknown-session
  listing or Attach behavior.
- Changing the Agents page or other dialogs.

## Further Notes

No glossary term or ADR change is needed.
