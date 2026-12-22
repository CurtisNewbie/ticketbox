**Status:** done

## Problem Statement

On the Agents tab, an Agent Chat with unread activity shows an `Unread` pill in its own `Unread` column on the wide table, which becomes its own labelled row on a mobile card. The extra column and row make the Agents list wider and taller than it needs to be, especially on a phone, and the pill takes attention away from the chat title.

On the Tickets tab, a ticket row whose attached Agent Chat has unread activity also shows a separate `Agent` unread badge beside the ticket title, next to the unread Comment count badge. The ticket list should only carry unread Comment badges; agent unread activity belongs on the Agents tab.

## Solution

Show unread Agent Chat activity only on the Agents tab, as a small red dot badge beside the Agent Chat title — in the wide table's Session cell and in the mobile card's Session row. Remove the `Unread` column and its mobile card row entirely, so the Agents table is one column narrower and mobile cards are one row shorter. The dot keeps the meaning available to screen readers and hover as `Unread agent activity`. Read behaviour is unchanged: opening the Agent Chat or viewing its activity clears the dot through the existing unread logic.

On the Tickets tab, remove the agent unread badge from ticket row titles (wide table and narrow list) and from the View dialog's Agent unread indicator, so Tickets tab rows show only the unread Comment badge for unread comments. Agent session status pills on ticket rows are not unread indicators and stay as they are.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want unread Agent Chat activity shown as a small red dot beside the chat title, so that I can spot an unread chat without scanning a separate column.
2. As a ticketbox user, I want the `Unread` column removed from the Agents table, so that the table is more compact and its columns get more room.
3. As a ticketbox user, I want the `Unread` row removed from Agent Chat mobile cards, so that each card is shorter and the list fits more chats on screen.
4. As a ticketbox user, I want the red dot shown in both the wide table and the mobile card layout, so that the indicator is consistent at every viewport width.
5. As a ticketbox user, I want the red dot to appear next to the title and not push or wrap the title awkwardly, so that long titles stay readable on narrow screens.
6. As a screen-reader user, I want the red dot to carry the accessible label `Unread agent activity`, so that the unread state is readable without sight of the colour.
7. As a mouse user, I want hovering the red dot to show `Unread agent activity`, so that the meaning is clear without colour alone.
8. As a ticketbox user, I want a read Agent Chat to show no dot, so that the Agents list stays quiet when nothing is unread.
9. As a ticketbox user, I want opening an unread Agent Chat to clear its dot as it does today, so that existing unread read behaviour is preserved.
10. As a ticketbox user, I want the Close Tmux and Remove actions, status pill, attached count, tickets, and paging on the Agents tab to keep working unchanged, so that the compact layout change introduces no regressions.
11. As a ticketbox user, I want the Agents table's empty-state row to span its remaining columns, so that the table stays well-formed after the column removal.
12. As a ticketbox user, I want the red dot to work in both light and dark themes, so that unread state remains visible in either theme.
13. As a ticketbox user, I want the Tickets tab rows to show only the unread Comment badge beside a ticket title, not an agent unread badge, so that the ticket list carries one unread idea: unread comments.
14. As a ticketbox user, I want the View dialog's Agent unread indicator removed, so that agent unread activity has no ticket-surface badge outside the Agents tab.
15. As a ticketbox user, I want agent session status pills on ticket rows to keep working, so that removing the agent unread badge does not hide session state.

## Implementation Decisions

- Unread stays a boolean per Agent Chat, derived on the frontend from the existing `unread` field returned for each chat. No backend, API payload, database or config change is made.
- The Agents tab no longer renders an `Unread` column, header or mobile card row. The Session title cell becomes the single place the Agent Chat unread indicator appears: a small solid red dot badge sits beside the Session title button text (in both the wide table and the mobile card, since both use the same Session cell).
- The dot is a solid red circle using the existing danger colour token, small enough to sit inline with the title (about 8px), with `flex: none` so it does not shrink. It is placed immediately after the Session title text within the title row, with a small gap; the title remains clickable to open the Agent Chat.
- The dot is not a separate control. It carries `aria-label="Unread agent activity"` and `title="Unread agent activity"`; it does not change the Session button's accessible name or click behaviour.
- The Agents table drops from seven columns to six; the column width rules, table minimum width, and the empty-state cell column span are updated to match the remaining columns so the wide table and mobile card layout stay aligned. The table minimum width may shrink proportionally now that the Unread column is gone.
- On the Tickets tab, ticket rows (wide table title cell and narrow title line) show only the unread Comment count badge; the agent unread badge (`Agent` pill) is removed from both. An agent attachment with unread activity and no session status no longer makes a status indicator appear on a ticket row; agent session status rendering itself is unchanged.
- On the Tickets tab, the View dialog no longer shows the agent unread badge in its Agent Attachment Status row; the rest of the Agent Attachment rows (running state, session status, tmux, etc.) stay as they are.
- When a chat is read (`unread` is not true), no dot element is rendered. The existing read-clearing path is unchanged.
- The unread indicator uses the existing danger colour tokens so it stays visible in light and dark themes; no new colour variables are added.
- The existing `Unread agent activity` accessible label and its read/unread truth source are reused; the old unread text view label is replaced by the boolean-driven dot.

## Contracts

### Data

N/A — no store, payload or data-shape change. `unread` remains one boolean per Agent Chat session id; one Agent Chat exists per session id. The existing `unread` field on Agent Chat list entries is displayed as a dot.

### Interfaces

N/A — no API, message or failure-code change.

### Config

N/A — no knob is added or changed.

## Invariants

- An Agent Chat with `unread: true` shows exactly one red dot beside its Session title in the Agents tab, in both wide table and mobile card layouts.
- An Agent Chat with unread false or missing shows no dot at all.
- The Agents tab renders no `Unread` column header, no `Unread` cell and no `Unread` mobile card row.
- Ticket rows on the Tickets tab render no Agent unread badge; only the unread Comment count badge may appear beside a ticket title.
- The View dialog renders no Agent unread badge.
- Agent session status pills on ticket rows are unaffected by the removal of the agent unread badge.
- The dot never changes the Session title button's click target or its accessible name.
- No backend unread state, read-clearing behaviour or API payload changes.

## States and failure

No new state machine. The dot mirrors the existing `unread` boolean of each Agent Chat: shown when unread, absent when read. Opening the chat or viewing its activity continues to mark it read through the existing event/read path, after which the refreshed list renders no dot. Ticket rows keep their existing unread Comment count rendering. If the Agents list cannot be fetched, the existing error row and empty state remain as today.

## Boundaries

N/A — the change is local to the embedded frontend and reads existing API data.

## Testing Decisions

- Seams confirmed with the user:
  1. The pure frontend logic view for an Agent Chat: exposes whether the unread dot is visible from the chat's `unread` field, with no text label and no unread text content.
  2. The pure frontend logic for a ticket row's title cell: shows the unread Comment count badge and no agent unread badge even when the attachment is unread.
  3. The embedded Agents tab rendering harness: renders the Agents table with one unread and one read chat and asserts the red dot appears only beside the unread chat's Session title (with the accessible label and title), and that no Unread column header/cell/row is rendered; also asserts the table stays well-formed (empty-state span and column count).
- Prior art: existing pure frontend logic tests for Agent Chat views and unread fields, ticket table row cells, and the embedded frontend tests that inspect/render the Agents tab and Tickets tab markup.
- Run the repository check script, which covers embedded frontend syntax, logic tests and related checks. Also verify the Agents tab and Tickets tab in a browser at desktop and mobile widths against isolated data as required for a frontend diff, in light and dark themes.

## Required Skills

None — `AGENTS.md` already requires `miso` for this repository.

## Acceptance Criteria

- [x] An unread Agent Chat shows a small solid red dot beside its Session title in the Agents tab on desktop and mobile widths.
- [x] A read Agent Chat shows no unread dot.
- [x] The Agents table has no `Unread` column header or cell, and mobile cards have no `Unread` row.
- [x] The dot carries `aria-label` and `title` of `Unread agent activity` and does not change the Session title button's accessible name or click behaviour.
- [x] The table column widths, minimum width, empty-state column span and mobile layout stay consistent after removing the column.
- [x] Opening an unread Agent Chat still clears its unread state and removes the dot.
- [x] The dot uses existing theme tokens and is visible in light and dark themes.
- [x] Tickets tab rows (wide and narrow) show only the unread Comment count badge, never an agent unread badge, while agent session status pills still render.
- [x] The View dialog shows no agent unread badge.
- [x] Tests at the agreed seams cover the unread dot, the removed Agents column and the removed ticket-surface agent unread badge, and the repository check script passes.

## Out of Scope

- Any backend, API, database or config change to unread state or read clearing.
- Changing how an Agent Chat becomes unread or how reading it is detected.
- Changing ticket-row unread Comment count badges or agent session status pills.
- Removing agent unread state itself; it still exists and drives the Agents tab dot.
- Redesigning the Agents tab layout beyond replacing the Unread column/row with the title dot.
- Showing an unread count or text label anywhere on the Agents tab.

## Further Notes

Ticketbox ticket: `201MAE310JRDVR5PVA470PPW71R` (agent chat unread). This changes shipped Agents-tab behaviour (the Unread column added with Agent Chat unread comments) and the Tickets-tab agent unread badge, so it takes its own new record directory as a ticketless spec; the shipped specs stay untouched.
