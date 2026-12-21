**Status:** done

## Problem Statement

The ticketbox frontend has three small usability problems across the ticket list and the Agents tab:

1. On narrow screens, a ticket row shows both `Created` and `Updated`, taking space that the row does not need for scanning. The user wants the Created At field hidden on mobile devices.
2. In the Agents tab, each row shows the raw opencode session id in the Session field and the raw ticket ids in the Tickets field. The user wants the row to show the Home, the session name, and the ticket names instead of the ticket ids.
3. The `Close Tmux` action lives inside the Agent Chat dialog header. The user wants it moved out of the Agent Chat dialog to somewhere else where the user can close an agent without opening its chat.

## Solution

- Narrow ticket rows (the Tickets and Deleted views under the existing narrow-screen breakpoint) omit the Created At value and keep the Updated At value. Desktop table, Ticket View dialog, and Home Options are unchanged.
- The Agents tab row gains a Home field after Session, displays the session name in the Session field, and displays attached ticket titles (comma-separated) instead of ticket ids in the Tickets field while keeping the Attached count. The session name is the opencode session title, falling back to the tmux window name, then the session id. The same fields and order appear in the desktop table and the narrow-screen stacked cards.
- The `Close Tmux` action is removed from the Agent Chat dialog header and added as an Agents tab row action. It is shown only for running rows that have attached tickets, disabled while the request is pending or when no tmux window can be closed, and uses the existing confirmation dialog with the displayed session name. A failure shows on the Agents tab error row; success refreshes the Agents list and ticket rows through the existing change events.

This change covers three ticketbox tickets together: `201MAB96D72NYNEQM28DVG49D13` (hide created_at on mobile), `201MAB94R96XFXG9WNJWX35V103` (agents tab row info), and `201MAB92PH14EVK9T3S1QKAKCK5` (move close tmux btn).

## Repos

- ticketbox — base `main`

## User Stories

1. As a mobile ticketbox user, I want narrow ticket rows to omit the Created At value, so that the row shows only the Updated At timestamp I scan for.
2. As a mobile ticketbox user, I want the Updated At value kept on narrow ticket rows, so that recent activity stays visible.
3. As a desktop ticketbox user, I want the ticket table, Ticket View dialog and Home Options unchanged, so that hiding Created At on mobile does not remove it where it is still useful.
4. As a user browsing the Deleted tab on a narrow screen, I want deleted ticket rows to hide Created At too, so that both narrow lists stay consistent.
5. As an Agents tab user, I want a Home field showing the attached tickets' Home after the Session field, so that I can tell which home the agent is working in.
6. As an Agents tab user, I want the Session field to show the opencode session title when available, so that I can identify the conversation by its name instead of a raw id.
7. As an Agents tab user, I want the Session field to fall back to the tmux window name when the opencode title is unavailable, so that a named window still identifies the session.
8. As an Agents tab user, I want the Session field to fall back to the session id when neither name is available, so that the row is never blank.
9. As an Agents tab user, I want the raw session id still available in the Session control's tooltip and accessible label, so that I can identify the exact session when needed.
10. As an Agents tab user, I want the Tickets field to show comma-separated ticket titles instead of ticket ids, so that I can read which tickets the agent works on.
11. As an Agents tab user, I want the Attached count kept beside the ticket names, so that the agent summary count and row count stay consistent.
12. As an Agents tab user, I want a long ticket-name list cut with a tooltip on desktop and wrapped on narrow cards, so that long text does not break the row layout and the full value remains reachable.
13. As an Agents tab user, I want multiple distinct homes among attached tickets joined comma-separated in the Home field, and an empty Home field when no ticket is attached, so that the row stays truthful without inventing a home.
14. As an Agents tab user, I want the Agents tab to keep working when the opencode service is unavailable, so that listing agents degrades to the tmux window name or session id instead of failing.
15. As a user on a narrow screen, I want Agents tab cards to show the same fields and order as the desktop table, so that the information does not differ by viewport.
16. As an Agents tab user, I want Close Tmux shown on a running row only when at least one ticket is attached, so that detached rows keep only their Remove action.
17. As an Agents tab user, I want Close Tmux disabled while the close request is pending or when the row reports no closable tmux window, so that I cannot submit duplicate or impossible closes.
18. As an Agents tab user, I want a Close Tmux confirmation dialog titled `Close Tmux Window` that names the displayed session name, so that I can cancel an accidental close.
19. As an Agents tab user, I want a successful Close Tmux to refresh the Agents list and ticket rows through the existing change events without opening or closing an Agent Chat dialog, so that the row returns to Not Running.
20. As an Agents tab user, I want a failed Close Tmux to keep the Agents list open, re-enable the action, and show the error in the Agents tab error row, so that I can retry.
21. As an Agent Chat user, I want the Close Tmux button gone from the Agent Chat dialog header on desktop and narrow screens, so that closing an agent lives only in the Agents list.
22. As an Agents tab user, I want the Agents table Actions column and minimum width adjusted for the new row action while keeping uniform row height, so that buttons do not clip at wide or minimum viewports.
23. As an existing ticketbox user, I want opening Agent Chats, chat messaging, question forms, Remove Agent Chat, Spawn, ticket filters and ticket row actions to keep working, so that this change introduces no regressions.

## Implementation Decisions

- The narrow ticket row omits its Created At metadata item and keeps its Updated At metadata item. This applies to the existing narrow-screen list used by the Tickets and Deleted views; the breakpoint is the existing `max-width: 48rem` narrow-screen convention. The desktop ticket table, Ticket View dialog and Home Options keep their current timestamps.
- Agents desktop table columns are Session, Home, Status, Attached, Tickets, Unread, Actions in that order. Narrow stacked cards render the same fields in that order with the existing label treatment. Existing header labels `Session`, `Status`, `Attached`, `Tickets`, `Unread`, `Actions` stay; `Home` is added.
- The Agent Chat list entry returned by the server resolves and carries the Session display name as a single server-owned value. Resolution order:
  1. the opencode session title from the opencode session list, trimmed and used when non-empty;
  2. the tmux window name from the session's Agent Spawn record (prefer a running spawn's window name, otherwise the first attached spawn with a non-empty window name), or the checker's remark state tmux window name for remark-attached sessions;
  3. the session id.
- The opencode session-title lookup is best-effort: a missing service file, unreachable service, failed request or missing title never fails the Agent Chat list; the row falls back to the tmux window name or session id. Session titles are fetched when Agent Chats are listed; no new cache is introduced.
- The Agent Chat list entry gains attached ticket details for the attached non-deleted tickets, in the same order as the existing attached ticket ids, each carrying id, title and Home. The existing attached ticket id list stays in the response unchanged for existing consumers.
- The Home field shows the distinct Home values of the attached tickets in ticket order, joined with `, `; it is empty when no tickets are attached, and the narrow card hides the empty field using the existing empty-cell rule.
- The Tickets field shows attached ticket titles joined with `, `; desktop keeps one-line ellipsis with the full value in the tooltip, and the narrow card wraps the text. The Attached count field and its singular/plural wording stay.
- The Session field renders the server-provided session name; the session id stays on the Session control as tooltip and accessible label, and the button still opens the Agent Chat by session id.
- The `Close Tmux` button is removed from the Agent Chat dialog header markup and its narrow-screen header rule. It is added to the Agents row Actions cell for rows that are running and have at least one attached ticket; it is hidden for non-running rows and for detached rows (detached rows keep only Remove). It is disabled while a close request is pending or when the row reports it cannot close a tmux window, and uses the existing destructive styling.
- The confirmation reuses the existing confirmation dialog: title `Close Tmux Window`, confirmation action label `Close Tmux`, message `Close the tmux window for Agent Chat "<sessionName>"? The agent stops.` where `<sessionName>` is the row's displayed session name.
- The row action calls the existing close Agent Chat tmux operation. Success does not open or close an Agent Chat dialog; it refreshes the Agents list, and existing server change events refresh ticket rows and an open Ticket View attachment. Failure keeps the Agents list open, re-enables the action and shows the error in the existing Agents tab error row.
- Agents table Actions column width and table minimum width are updated for the Close Tmux button while preserving the uniform Agents row height and the compact table action padding; multiple row action buttons keep the shared button gap. The rendered layout is checked at a wide and a minimum viewport.
- No schema, route, configuration, authentication or cache changes are introduced. The server's spawn domain owns session-name and attachment resolution for the Agent Chat list, the existing close-tmux orchestration stays in the spawn domain, and the frontend only renders the supplied values.

## Contracts

### Data

No tables, columns, indexes or stored configuration keys are added or changed.

Cardinality held by existing tables: one Agent Chat per opencode session id; a session may have zero or more attached non-deleted tickets through Agent Spawn records and followed remarks; a ticket has at most one Agent Attachment; multiple Agent Spawn records for one session are possible and may carry different tmux window names.

Agent Chat list entry adds:

| Field | Type | Nullability | Default | Meaning |
|---|---|---|---|---|
| `sessionName` | string | required | session id | Display name resolved by the server: opencode session title, else tmux window name, else session id |
| `attachedTickets` | array of objects | required | `[]` | Attached non-deleted tickets in the same order as `attachedTicketIds` |

Each `attachedTickets` item:

| Field | Type | Nullability | Default | Meaning |
|---|---|---|---|---|
| `id` | string | required | — | Ticket record id |
| `title` | string | required | `""` | Ticket title from the ticket store |
| `home` | string | required | `""` | Ticket Home from the ticket store |

Existing `attachedTicketIds`, `sessionId`, `agent`, `unread`, `running`, `canCloseTmux`, `sessionStatus`, `sessionStatusLabel` and `createdAt` fields keep their current shapes and meanings.

### Interfaces

**List Agent Chats** — existing `GET /ticket/agent-chats` entries gain `sessionName` and `attachedTickets` as defined above. Endpoint, request and failure codes are unchanged. OpenCode or tmux unavailability does not fail this endpoint; it only affects the resolved display name.

**Close Agent Chat Tmux** — existing close endpoint request and response are unchanged. Failure codes and success semantics are unchanged.

### Config

No new configuration keys. The existing OpenCode service discovery mechanism is reused for the best-effort session-title lookup.

## Invariants

- Narrow ticket rows never render the Created At value; they always render the Updated At value.
- An Agents row's Session field is never empty: it always shows the server-resolved session name, whose last fallback is the session id.
- The Agents row Tickets field never shows raw ticket ids; it shows titles joined comma-separated, and Home shows the distinct attached ticket homes joined comma-separated.
- The Agents screen never mixes ticket ids into visible Tickets text; session id remains only as the Session control's tooltip/accessible label.
- `Close Tmux` appears in exactly one place: the Agents row Actions cell. It is present only for running rows with at least one attached ticket, disabled while pending or when `canCloseTmux` is false, and never appears in the Agent Chat dialog.
- The Agents table and narrow Agents cards show the same fields in the same order.
- Existing ticket list, Agent Chat messaging, question forms, Remove Agent Chat, Spawn, filters and row actions keep their behaviour.

## States and Failure

The Agent Chat list keeps its existing row states (running/not running, session status labels, unread). Session-name resolution is ordered as decided; an unavailable OpenCode service degrades to the tmux window name or session id without failing the list.

Close Tmux keeps its existing states: hidden when the row is not running or detached; visible and enabled when the row is running, attached and closable; visible and disabled when the row is running and attached but no tmux window target can be resolved or a close request is pending. Failure keeps the Agents tab open, re-enables the action and shows the error in the Agents tab error row; success refreshes the Agents list and ticket rows.

No new state transitions, retries or partial-success rules are introduced.

## Boundaries

- OpenCode session list — read-only, best-effort lookup of session titles for Agent Chat listing. Ticketbox does not write OpenCode state for this change. When OpenCode is unavailable or returns errors, the list degrades to tmux window name or session id.
- Tmux — existing close operation kills only the resolved agent tmux window as before; this change does not alter target resolution or kill semantics.
- Ticket store — read-only lookup of attached tickets' titles and Home for the Agents list; attached ticket selection keeps excluding deleted tickets as before.

## Testing Decisions

- Tests assert observable behaviour at the existing seams, not implementation details. TDD runs red first for each behaviour.
- Seam 1 — Go spawn domain Agent Chat listing with a fake OpenCode HTTP service and temporary SQLite: verifies `sessionName` resolution order (opencode title, then tmux window name, then session id), attached ticket titles/homes/order, empty attached tickets, and successful listing with OpenCode unavailable. Existing Close Tmux domain tests keep covering close semantics.
- Seam 2 — existing web handler test for `GET /ticket/agent-chats`: verifies the response JSON carries `sessionName` and `attachedTickets` with the expected fields and empty arrays.
- Seam 3 — frontend pure logic tests plus embedded source assertions in the existing frontend test suite: verifies Agents row view maps session name, home, attached ticket names, attached-only Close Tmux visibility/disabled rules, confirmation message naming the session name, narrow ticket row omits Created At and keeps Updated At, Agents table column width/minimum width and removal of the dialog-header Close Tmux button.
- Browser check — only if a rendered-layout check is needed to confirm the Agents table at wide and minimum viewports and the narrow ticket row; per frontend verification, ask the user before opening a browser.
- Verification gate — full `./scripts/check.sh`, `go test ./...` and the frontend test suite pass; layout assertions cover wide and minimum Agents table widths.

## Required Skills

None — AGENTS.md already covers the repo's required skills.

## Acceptance Criteria

- [x] Narrow Tickets and Deleted ticket rows omit Created At and keep Updated At; desktop table, Ticket View dialog and Home Options keep their timestamps.
- [x] Agents rows show the fields Session, Home, Status, Attached, Tickets, Unread, Actions in that order on desktop and narrow cards.
- [x] The Agents Session field displays the opencode session title, falling back to the tmux window name, then the session id; the session id stays as tooltip/accessible label.
- [x] Agent Chat listing still succeeds when the opencode service is unavailable, using the fallback name.
- [x] The Agents Tickets field displays comma-separated attached ticket titles (cut with tooltip on desktop, wrapped on narrow cards) instead of ticket ids, and the Attached count stays.
- [x] The Agents Home field displays attached tickets' distinct homes joined comma-separated after Session, and is empty when no tickets are attached.
- [x] Close Tmux is removed from the Agent Chat dialog header and appears as an Agents row action only for running rows with attached tickets, disabled while pending or when no tmux window is closable.
- [x] The Close Tmux confirmation uses title `Close Tmux Window`, action `Close Tmux`, and message naming the displayed session name.
- [x] Close Tmux success refreshes the Agents list and ticket rows through existing events without opening/closing Agent Chat; failure shows in the Agents tab error row and keeps the list open.
- [x] The Agents table Actions column width and minimum width fit the new action; the wide/minimum viewport layout and uniform row height are verified.
- [x] New Go and frontend tests pass red-first, and `./scripts/check.sh` passes.

## Out of Scope

- Hiding Created At in Ticket View or Home Options on mobile (only narrow ticket rows change).
- Changing the Agent Chat dialog header session text, chat messaging, question forms or compaction.
- Changing Agent Attachment/session status detection, unread counts, Spawn behaviour, or close tmux target resolution semantics.
- Backend schema, auth, remote access, or configuration changes.

## Further Notes

This is a single ticketless spec covering three ticketbox tickets (`201MAB96D72NYNEQM28DVG49D13`, `201MAB94R96XFXG9WNJWX35V103`, `201MAB92PH14EVK9T3S1QKAKCK5`) for shipped behaviour; no implementation tickets are written, and the spec's acceptance criteria are the close-out checklist.
