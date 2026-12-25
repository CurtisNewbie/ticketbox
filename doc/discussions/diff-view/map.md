Status: decided-yes

## Destination

One or more specs under `.scratch/` for a ticketbox Diff page that shows, view-only, opencode's
built-in session diff for Agent Chat sessions.

## Notes

- Repo: ticketbox (single repo).
- Skills: wayfinder, grilling, domain-modeling, research, miso, opencode.
- Settled with the user during charting:
  - Placement: dedicated Diff page, popped/opened by a button in Agent Chat for that chat session.
  - Interaction: view only (no git actions, no inline review comments).
  - Diff content: opencode built-in session diff (ticket 01 finding).
  - Session scope: Agent Chat sessions.
  - Diff source/targeting: see ticket 02 (whole session since last location move, lazy Agent Chat picker, fetch on open/select + manual refresh, distinct unavailable/session-not-found errors, neutral empty state).
- Existing ticketbox edit dialog already has a client-side text diff toggle for unsaved ticket
  field edits; that is unrelated to this effort.

## Decisions so far

- [Research opencode built-in diff support](tickets/01-research-opencode-diff.md): OpenCode V2 `GET /api/session/{sessionID}/diff` returns per-file unified patches (`FileDiff.Info[]`; newest turn default, `from`/`to` turn ranges, 10 MB cap, session-directory snapshots) over the same local Basic-auth service ticketbox already uses.
- [Decide diff source and session targeting](tickets/02-decide-diff-source.md): Backend calls opencode session diff with `from` = first user message since last location move and `to` = newest user message (whole session, one call); Diff page lists Agent Chats and lazily fetches one diff per selected chat; fetch on open/select + manual refresh; distinct unavailable/session-not-found errors, neutral empty state.
- [Decide Diff page UX and access boundary](tickets/03-decide-diff-page-ux.md): Stacked per-file cards rendered with existing diff styles + unified-patch parser, `context=12`; opened by Agent Chat button with chat picker; remote sessions allowed per ADR 0002; distinct loading/error/empty states.

## Not yet specified

- Spec scope, directory name, and ticket split once decisions settle.

## Out of scope

- Git mutations (stage/commit/discard) from ticketbox.
- Inline review comments or annotations on diff lines.
- Diff for arbitrary local repositories not tied to Agent Chat sessions.
- Remote forge (GitHub/GitLab) diff integration.
- Changes to the existing edit-dialog Show Diff for ticket fields.
