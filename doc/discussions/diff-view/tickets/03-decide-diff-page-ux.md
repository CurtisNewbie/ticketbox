# Decide Diff page UX and access boundary

Type: grilling
Blocked by: 01
Status: closed
Owner: orchestrator

## Question

Define the dedicated Diff page UX and its access boundary, based on
[the opencode diff research](../research/opencode-diff.md):

Settled with user: opened by a button in Agent Chat with that chat selected; the page still offers
the Agent Chat picker (see ticket 02).

- Navigation/tab placement and the Agent Chat session picker.
- File list and diff rendering: reuse the existing client-side diff CSS/logic in `ticket-logic.js`
  or add new rendering for git-style patches; binary/large/truncated files.
- Loading, empty, no-diff, error, and refresh states.
- Access boundary: local-only endpoint versus Remote access per ADR 0002, given the diff endpoint
  exposes local paths and code.

## Resolution

The Diff page renders stacked per-file cards with path, status, and added/deleted counts plus the
patch body, parsing git unified patches into hunks/lines and reusing the existing diff CSS classes
and `ticket-logic.js` helpers where practical; no syntax highlighting. The backend requests opencode
session diff with `context=12` (bounded hunks like the opencode TUI). The Diff page follows ADR
0002: the endpoint is available to remote sessions once Remote access is enabled, not local-only.
Loading, unavailable-service, session-not-found, neutral empty, and error states show distinctly;
binary/empty patches show "No patch available"; Refresh refetches the selected chat. The page opens
from a button in Agent Chat with that chat selected and keeps the Agent Chat picker.
