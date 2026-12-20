**Status:** done

## Problem Statement

A Ticket description typed as one long block of text is stored as a single long line. When the user
edits that Ticket later, the edit diff works on whole lines, so a small wording change can show as
one large changed line instead of the changed words. The user wants descriptions to contain line
breaks automatically so later edits produce readable diffs.

## Solution

When the user creates a Ticket or saves edits to an existing Ticket, the description text is wrapped
at spaces between words at 80 characters per line before it is sent to the Ticket box. Existing line
breaks and short lines stay as the user typed them. Only the saved description is wrapped: the
textarea keeps the user's raw text while typing, and Unsaved edits and diff previews keep raw text.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticket box user, I want a long description wrapped at spaces on save when I create a Ticket, so that its stored text has line breaks.
2. As a Ticket box user, I want a long description wrapped at spaces on save when I edit a Ticket, so that later edits diff cleanly.
3. As a Ticket box user, I want wrapping to break only at spaces between words, never inside a word, so that text stays readable.
4. As a Ticket box user, I want a line of 80 characters or fewer left untouched, so that my existing formatting survives.
5. As a Ticket box user, I want existing line breaks and blank lines preserved, so that my paragraphs stay as written.
6. As a Ticket box user, I want a word longer than 80 characters left intact on its own line, so that URLs and other long tokens are not split.
7. As a Ticket box user, I want wrapping to leave each line at or under 80 characters wherever spaces allow, filling each line greedily with whole words.
8. As a Ticket box user, I want the description textarea not to rewrap while I type, so that the caret and my typing position do not jump.
9. As a Ticket box user, I want my Unsaved edits to keep the raw description, so that drafts mirror what I typed.
10. As a Ticket box user, I want the Changes Preview and Review Changes to keep showing raw typed text, so that the save payload is the only thing wrapped.
11. As a Ticket box user, I want already-wrapped text unchanged when saved again or edited and saved again without new long lines, so that repeated saves do not add or move breaks.
12. As a Ticket box user, I want descriptions stored before this change left as they are, so that no existing Ticket text is rewritten without my action.
13. As a Ticket box user, I want the server and HTTP API to store the description exactly as sent, so that agents and other API callers are not silently reformatted.
14. As a Ticket box user, I want only the description wrapped, not the title or Home, so that other fields keep their exact text.
15. As a Ticket box user, I want long paragraphs written at once to arrive with line breaks on the first save, so that the very next edit already diffs by line.

## Implementation Decisions

- Wrapping is a pure text transform applied in the frontend dialogs when the user saves: on new
  Ticket creation submit and on existing Ticket edit save, before the request payload is built.
- Wrap width is 80 characters per line, including spaces, measured in characters (not bytes). It is
  a fixed constant, not user-configurable.
- Input is split into lines on `\n`; line breaks and empty lines are preserved. A line of at most
  80 characters is left exactly as typed.
- A line over 80 characters is split greedily at space characters into lines of at most 80
  characters: each output line takes as many whole words as fit within 80 characters, and the space
  at each break becomes a newline. A word longer than 80 characters stays on its own line, unbroken,
  and may exceed 80 characters.
- Wrapping is idempotent: text already wrapped by this rule is unchanged by wrapping again.
- Unsaved edits (create and edit drafts) keep the raw typed description; Changes Preview and Review
  Changes keep showing raw typed text; only the create/update save payload is wrapped.
- Only the description is wrapped. Title, Home and other fields are untouched.
- The server create and update endpoints keep storing the description as sent (apart from their
  existing trim behavior). No server-side wrapping, no schema change, no API change, no config key,
  and no migration of stored descriptions.

## Contracts

### Data

- One Ticket has exactly one description string; saving replaces it. No table, column or payload
  shape changes. Wrapping changes only the description string in the create/update request.

### Interfaces

- The existing Ticket create and update requests are unchanged: the description field carries the
  wrapped text from the frontend dialogs. No new fields, endpoints or failure codes.

### Config

- No config key. Wrap width is a fixed 80-character constant owned by the frontend description
  wrapper.

## Invariants

- No word is split; only spaces become line breaks.
- Existing line breaks, blank lines and lines within the width remain unchanged.
- Wrapping the same description again produces the same text.
- The description textarea, Unsaved edits and diff previews never rewrap text the user typed.
- The server stores the payload it receives without adding line wrapping.

## States and failure

N/A — wrapping is a synchronous pure transform during save; no states, transitions or new failure
paths.

## Boundaries

No external system. The frontend dialog owns the transform and submits the wrapped description
through the existing create/update request; the server remains the store and authority for its
existing trim behavior. No lock, cache or retry.

## Testing Decisions

- Test the wrap transform as pure behavior through the existing exported frontend logic seam
  (ticket logic module tested by the existing node frontend test script), not through internals.
- Cases: line at exactly 80 characters unchanged; line over 80 splits greedily at the last fitting
  space; multiple wraps per long line; existing newlines and blank lines preserved; word longer
  than 80 kept intact and alone on its line; repeated wrap is idempotent; trailing space at break
  not left on the previous line.
- Existing embedded-script syntax and input checks stay green. The dialog wiring is checked by the
  repo's frontend verification for the diff (create and edit dialogs wrap on save; typing and
  previews stay raw).

## Required Skills

None — `AGENTS.md` requires `miso` for this repo.

## Acceptance Criteria

- [x] Creating a Ticket with a description line over 80 characters stores it wrapped at spaces with lines at most 80 characters where spaces allow.
- [x] Editing a Ticket and saving a description line over 80 characters stores the wrapped text.
- [x] Lines of 80 characters or fewer, existing newlines and blank lines are preserved exactly.
- [x] Words longer than 80 characters are left unbroken on their own line.
- [x] Wrapping is idempotent on already-wrapped text.
- [x] The textarea text, Unsaved edits and diff previews keep raw text; only the saved payload is wrapped.
- [x] Backend, HTTP API and stored existing descriptions are unchanged.

## Out of Scope

- Server-side or API-level wrapping for agents or direct HTTP callers.
- Wrapping title, Home, comments or other fields.
- Rewriting or migrating existing stored descriptions.
- Configurable line width.
- Rewrapping Unsaved edits or diff previews.
- Changing how the Ticket detail view renders stored line breaks.

## Further Notes

The point is clean future diffs: once a long paragraph is saved wrapped, a later edit changes only
the lines actually touched.
