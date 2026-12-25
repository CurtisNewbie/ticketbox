# Decide Diff page UX and access boundary

Type: grilling
Blocked by: 01
Status: open
Owner:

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
