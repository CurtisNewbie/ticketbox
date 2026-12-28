# 02: Workers tab list and controls

**What to build:** A new Workers tab after Agents that works on desktop and mobile. It lists every
active Home Option as a Worker row/card with Home name, state (running/waiting/idle/stopped),
current ticket, queued count and next ticket, Start/Stop controls, and a blocked state with reason
for a Home Option without a usable absolute path. Start is disabled for blocked or draining
Workers and Stop is disabled while draining, with the existing state tones and accessibility/input
conventions. Selecting a Worker on desktop shows the list-plus-panel layout and on narrow screens
opens the focused Worker panel. Start and Stop call the new endpoints with pending/error handling,
and the tab refreshes from the existing event stream including `workers-changed`.

**Blocked by:** 01 (Worker lifecycle, finish API, and worker state endpoints).

**Repo:** ticketbox

**Status:** done

- [x] Workers tab appears after Agents, is reachable on desktop and mobile, and renders every active
      Home Option with state, current ticket, queued count, next ticket, blocked reason and
      Start/Stop controls.
- [x] Blocked and draining controls disable correctly; Start/Stop send the right requests, handle
      failures with the existing error banner/message style, and refresh the Worker entry.
- [x] Worker state pills, ticket titles and queue summaries map from the Worker entry contract and
      pass existing contrast/input-attribute checks.
- [x] Desktop uses the list-plus-panel layout and narrow screens use the responsive list/focused
      panel pattern consistent with Agents.
- [x] Open Workers tabs refresh on worker state changes and existing ticket/agent events without
      losing the selected Worker.
- [x] Pure logic and embedded markup/VM tests cover the list mapping, controls and responsive
      behavior.
