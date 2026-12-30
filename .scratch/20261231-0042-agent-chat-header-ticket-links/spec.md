**Status:** done

## Problem Statement

In the desktop Agents split, the compact left session list hides each row's Tickets row, so the
ticket names attached to the opened chat are only visible when the left panel is wide enough for
the full session cards. The user wants to keep the left panel in the compact style all the time
without losing the attached ticket links.

## Design

Show the opened Agent Chat's attached ticket title links in the Agent Chat header, on a second
line under the header's title row, in the desktop split layout only.

- The header gets an `#agent-chat-tickets` line that renders the opened chat's attached ticket
  items as the same clickable ticket link buttons used by the list's Tickets cell (clicking opens
  the ticket through `openTicketFromAgentChat`). A muted `Tickets` label precedes the links. The
  line wraps, carries each full ticket title as a tooltip, and stays hidden when the chat has no
  attached tickets or during a draft.
- The line is rendered from the same opened-chat view as the header title and Home, and is
  refreshed wherever the header title/Home are refreshed.
- The line is hidden by default and shown only inside the desktop split layout
  (`@media (min-width: 48.0625rem)` under `main.agents-split`). The narrow/mobile layout, the
  full-width Agents table and the desktop modal dialog header are unchanged.

## Acceptance Criteria

- [x] The Agent Chat header markup includes an `#agent-chat-tickets` line in the
      `#agent-chat-dialog` header.
- [x] The header ticket line renders the opened chat's `attachedTicketItems` as clickable
      `.agent-chat-ticket-button` links (with tooltips and the `Tickets` label), reusing the
      shared ticket-link rendering with the list's Tickets cell.
- [x] The line is hidden when there are no attached tickets, for a draft chat, and when no chat is
      open.
- [x] Header ticket rendering refreshes wherever the header title and Home refresh.
- [x] CSS shows the line only in the desktop Agents split layout; narrow/mobile layout, the
      full-width Agents table and the desktop modal dialog header are unchanged.
- [x] Frontend tests cover the header ticket line markup/CSS contract, rendering and
      hide/show behaviour.
- [x] `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh` passes.

## Out of Scope

- Left session list card/compact density changes.
- Narrow/mobile layout changes.
- Backend API, schema or config changes.
- Changes to the ticket preview dialog or ticket opening behaviour.

## Validation

- `node --test scripts/frontend-test.js`
- `PATH="/Users/photon/sdk/go1.26.5/bin:$PATH" ./scripts/check.sh`
- Isolated desktop screenshot showing the header ticket links with the compact left list; confirm
  the line is hidden in narrow/mobile layout.
