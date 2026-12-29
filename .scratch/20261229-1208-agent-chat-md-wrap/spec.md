**Status:** done

## Problem Statement

Long lines inside markdown code blocks in Agent Chat responses and ticket comments do not wrap. They
scroll horizontally inside the code block, so the reader must scroll sideways to read text lines and
parts of the line stay out of view.

## Solution

Markdown code blocks in Agent Chat and comment content wrap their text at the available width instead
of scrolling horizontally. Whitespace and line breaks of the code block still show as written, and
long unbroken tokens break at any character to fit. Other markdown content keeps its current
behaviour: prose wraps as before, inline code is unchanged, and tables keep horizontal scrolling.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user, I want long lines in a response's markdown code block to wrap so that I can
   read the whole block without scrolling sideways.
2. As a ticketbox user, I want long lines in a comment's markdown code block to wrap so that comment
   code blocks stay readable within the dialog width.
3. As a mobile user, I want markdown code blocks to keep wrapping on narrow viewports while wide
   tables still scroll horizontally.
4. As a developer, I want static tests pinning the shared Agent Chat and comment markdown code block
   wrapping rules so a later CSS edit does not bring back horizontal scrolling for code blocks.

## Implementation Decisions

- Frontend-only change in the embedded static frontend; no backend, API, storage or schema changes.
- Applies to the shared markdown styling used by both Agent Chat text blocks and comment content, so
  both surfaces keep the same code block treatment.
- Markdown code blocks preserve whitespace and line breaks and wrap long lines, including breaking
  long unbroken tokens at any character. They no longer scroll horizontally.
- Tables keep their existing horizontal scroll behaviour, both in the dialog and on narrow viewports.
- Prose wrapping, inline code styling, images and first/last child margins stay unchanged.
- The narrow-viewport override preserves code block wrapping and no longer forces normal wrapping on
  code blocks; the table override stays as is.
- Agent Chat tool detail blocks are not markdown content and stay unchanged.

## Testing Decisions

- A good test checks the user-facing CSS contract of the embedded frontend rather than internal DOM
  construction: the shared markdown code block rule wraps and breaks long tokens, no longer sets
  horizontal scrolling on code blocks, and the narrow-viewport rule keeps code block wrapping while
  tables still scroll.
- Prior art: the existing static CSS contract tests in the frontend test script for shared
  comment/Agent Chat markdown styles and mobile overflow rules.
- Seam: embedded frontend CSS contract assertions in the frontend test script. It catches a CSS
  regression in the shared and narrow-viewport code block rules; it does not verify rendered pixel
  layout in a browser.

## Required Skills

None — `AGENTS.md` already requires `miso` for every task in this repo; the lane adds `tdd` and
`code-review`.

## Acceptance Criteria

- [x] Markdown code blocks in Agent Chat and comments wrap long lines and long unbroken tokens
      instead of scrolling horizontally.
- [x] Markdown code blocks preserve whitespace and line breaks when wrapping.
- [x] Tables keep horizontal scrolling and prose/inline code styling stays unchanged.
- [x] Narrow-viewport wrapping for markdown code blocks is preserved while tables still scroll.
- [x] The repository check script passes.

## Out of Scope

- Backend, API, storage, schema or markdown parsing changes.
- Rendered markdown content or sanitization changes.
- Agent Chat tool detail blocks, table wrapping, prose wrapping changes or ticket description
  rendering changes.

## Further Notes

This change alters behaviour covered by the shipped markdown-comments spec; that spec stays frozen
and this change has its own record.
