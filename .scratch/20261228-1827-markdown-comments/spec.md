**Status:** done

## Problem Statement

Comments in Ticket View render as plain text (`textContent` with `white-space: pre-wrap`), while
ticket descriptions and Agent Chat render markdown through the vendored marked and DOMPurify scripts.
Agent progress notes and user comments with lists, code blocks, tables and links are hard to read.
Comments should render as markdown so structured notes display readably.

## Solution

Render existing comment content in Ticket View through the same marked + DOMPurify path used by
Agent Chat, styled consistently with Agent Chat markdown. Editing keeps the plain textarea with raw
markdown and unchanged save, cancel and dirty behavior. Comment images and artifacts stay separate
from markdown and keep their existing order under the content. Links open in a new tab with
`noopener noreferrer`, raw HTML stays sanitized by DOMPurify, and empty comment content renders as
before. No API, storage or comment source changes.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want comment content rendered as markdown so lists, code blocks, tables and
   links are readable.
2. As an agent, I want to write structured progress notes in comments and have them render cleanly.
3. As a user editing a comment, I want the plain textarea with raw markdown and the existing
   save/cancel/dirty behavior unchanged.
4. As a user, I want comment images and artifacts to stay in their existing order below the markdown
   content.
5. As a user, I want links in comments to open in a new tab safely and raw HTML sanitized so
   comments cannot inject scripts.
6. As a mobile user, I want long URLs and wide tables in comments to stay within the dialog width
   with horizontal scrolling for code blocks and tables.

## Implementation Decisions

- Frontend-only change in the embedded static frontend; no backend, API, storage or schema changes.
- Extract the shared marked + DOMPurify renderer from the Agent Chat-specific name into a neutral
  helper used by both Agent Chat and comment rendering; it keeps the existing fallback escaping when
  a library is missing.
- Comment content renders into a `div.comment-content` with `innerHTML` set from the shared helper
  using `window.marked` and `window.DOMPurify`; the existing DOMPurify hook adds
  `target="_blank"` and `rel="noopener noreferrer"` to links.
- Comment markdown styling shares the Agent Chat markdown rules for overflow wrapping, first/last
  child margins, inline code, pre blocks, images and tables, plus a mobile rule limiting pre blocks
  and tables to the dialog width with horizontal scroll.
- The `white-space: pre-wrap` plain-text treatment is removed from `.comment-content`.
- Comment editing continues to use the existing textarea and raw markdown content; no image or
  artifact changes.

## Testing Decisions

- Frontend tests cover the shared markdown helper and the comment rendering path through the
  embedded render function with fake marked and DOMPurify objects, asserting rendered innerHTML,
  empty content, and preserved image/artifact placement.
- Static contract tests assert the shared comment/Agent Chat markdown CSS rules and mobile overflow
  rules are present.

## Required Skills

None — `AGENTS.md` already requires `miso` for every task in this repo; the lane adds `tdd` and
`code-review`.

## Acceptance Criteria

- [x] Comment content renders through the shared marked + DOMPurify path.
- [x] Comment markdown styles code, pre, tables, images and wrapping consistently with Agent Chat,
      with mobile overflow handling for pre blocks and tables.
- [x] Links in rendered comments carry `target="_blank"` and `rel="noopener noreferrer"` and raw
      HTML stays sanitized.
- [x] Editing keeps a plain textarea with raw markdown and unchanged save/cancel/dirty behavior.
- [x] Comment images and artifacts stay below the content in their existing order; empty content
      still renders an empty content element.
- [x] The repository check script passes.

## Out of Scope

- Backend, API, storage, schema or comment source changes.
- `[imageN]` placeholders or interleaving comment images/artifacts into markdown.
- Changing edit composer behavior or markdown rendering in ticket descriptions.
