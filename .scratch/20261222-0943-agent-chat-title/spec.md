**Status:** done

## Problem Statement

In an Agent Chat dialog, the header shows the raw opencode session id (for example
`ses_dni7jvhwk5hhqfeaoaaooplw45e`) next to the "Agent Chat" heading. The session id tells the user
nothing about the work; the Agents tab already shows the chat's title for the same session, but the
dialog does not use it. On a phone the header is especially cramped and the id crowds out any useful
label.

## Solution

Show the Agents-tab title in the Agent Chat dialog header instead of the session id. The title uses
the same selection logic as the Agents tab row: the opencode session title when available, with the
same fallbacks the Agents tab uses, and finally the session id when no title can be resolved. The
title is displayed at every viewport width, updates live when the Agents list or the opened chat's
entry loads or refreshes, and replaces the session id entirely — no session id text remains in the
header. Everything else in the dialog and the Agents tab stays as it is.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the Agent Chat dialog header to show the chat's title instead of its
   session id, so that I can recognise which work the chat belongs to.
2. As a ticketbox user, I want the title chosen by the same logic the Agents tab uses, so that the
   dialog header and the Agents tab row never disagree for the same chat.
3. As a ticketbox user, I want the title shown at every viewport width, desktop and mobile, so that
   the improvement is not limited to one screen size.
4. As a ticketbox user, I want the session id not to appear in the header, so that the header stays
   clean and readable on narrow screens.
5. As a ticketbox user, I want the header to fall back to the session id when the chat has no
   resolved title, so that a detached or unavailable chat still shows a usable identifier.
6. As a ticketbox user, I want the header title to update when the Agents list refreshes, so that a
   title that arrives later replaces the earlier fallback without reopening the chat.
7. As a ticketbox user, I want the header title to update when the opened chat's entry loads or is
   refreshed by a change event, so that the open dialog reflects the latest resolved title.
8. As a ticketbox user, I want the Agents tab row title to keep working unchanged, so that existing
   navigation and row display are not affected.
9. As a ticketbox user, I want the Agent Chat dialog heading, status pill, messages and composer to
   stay unchanged, so that only the header identifier text changes.

## Implementation Decisions

- The Agent Chat dialog header renders the same resolved title (session name) that the Agents tab
  displays for that session. The resolution order stays in the existing resolver: opencode session
  title when present, then the existing Agents-tab fallbacks, then the session id. No new title
  resolution rule is introduced in the frontend or backend.
- The header identifier element displays the title only. The session id is dropped from the header,
  including from title/aria text; the dialog heading stays "Agent Chat".
- The title source for an open dialog is the same source the dialog status already uses: the current
  Agents list entry for the session when present, otherwise the opened chat entry fetched for a
  session not on the current Agents page. The resolved title is recomputed whenever the Agents list
  loads/refreshes or the opened chat entry loads/refreshes (including event-driven refreshes), and
  when the chat is first opened.
- Fallback when the session has no usable title is the session id, matching the Agents tab. A failed
  or unavailable entry fetch leaves the currently available title or session id in place.
- Existing Agents tab rendering, row title selection, status rendering, message rendering and
  composer behaviour are unchanged.
- Title resolution and display are boundary-free: no backend, API payload, database or config
  change. The dialog header reads existing session name data already returned to the frontend.

## Contracts

### Data

N/A — no store, payload or data-shape change. The existing `sessionName` string on Agent Chat list
and entry data is displayed. One Agent Chat exists per session id; the title is one string per chat.

### Interfaces

N/A — no API, message or failure-code change.

### Config

N/A — no knob is added or changed.

## Invariants

- For the same loaded data, the Agent Chat dialog header title equals the Agents tab row title for
  that session.
- The header never displays the raw session id when a resolved title is available; it displays the
  raw session id only as the same fallback the Agents tab uses.
- No backend title resolution change is required or allowed by this change.

## States and failure

The header has no new state machine. It shows the latest resolved title (or session id fallback) for
the opened chat. When the entry fetch fails or the chat is unavailable, the header keeps the last
available resolved title, falling back to the session id, and the existing status/error handling is
unchanged.

## Boundaries

N/A — the change is local to the embedded frontend and reads existing API data.

## Testing Decisions

- Test external behaviour at the agreed seams, not implementation details:
  1. A pure frontend logic helper that resolves the Agent Chat header title from the same session
     and entry sources the Agents tab uses, including the session-id fallback and the "prefer
     current list entry over opened entry" precedence.
  2. The embedded dialog harness that runs the real open-chat function against fake DOM elements
     and asserts the rendered header text on open, when the entry loads, and when stale session data
     must not overwrite the current dialog.
- Prior art: existing pure frontend logic tests for Agent Chat views and status sources, and the
  embedded-function DOM harness tests for opening the Agent Chat dialog and its composer reset.
- Run the repository check script, which covers embedded frontend syntax, logic tests and related
  checks. Also verify the header in a browser at desktop and mobile widths against isolated data
  as required for a frontend diff.

## Required Skills

None — `AGENTS.md` already requires `miso` for this repository.

## Acceptance Criteria

- [x] The Agent Chat dialog header shows the resolved Agents-tab title instead of the session id at
  desktop and mobile widths.
- [x] The header shows no session id text when a title is resolved.
- [x] The header updates when the Agents list refreshes and when the opened chat entry loads or
  refreshes.
- [x] When no title is resolved, the header falls back to the session id, matching the Agents tab.
- [x] The Agents tab row title, status pill, messages, composer and dialog heading are unchanged.
- [x] Tests at both agreed seams cover the header title and fallback, and the repository check
  script passes.

## Out of Scope

- Changing how the backend resolves an opencode session title or Agents-tab fallbacks.
- Changing the Agents tab layout, row titles or status display.
- Redesigning the Agent Chat dialog header styling beyond replacing the identifier text.
- Showing the session id elsewhere in the dialog (for example as a tooltip).

## Further Notes

Ticketbox ticket: `201MACNH37JG6DW30Q2SSMV71R1` (agent chat show title on mobile). This is a
change to shipped behaviour covered by the mobile Agent Chat header spec; it takes its own record in
a new directory as a ticketless spec.
