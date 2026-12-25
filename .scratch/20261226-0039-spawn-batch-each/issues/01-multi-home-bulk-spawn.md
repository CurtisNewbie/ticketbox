# 01: Multi-home bulk Spawn Batch and Spawn Each

**What to build:** Bulk selection works across Homes with no Home lock or auto Home-filter switch.
The bulk bar shows the opencode-only Agent dropdown and two buttons: `Spawn Batch (N)` and
`Spawn Each (N)` for two or more selected tickets, and only `Spawn Each (1)` when one ticket is
selected (bar hidden at zero). Spawn Batch groups selected tickets by trimmed case-insensitive
Home in first-seen order, keeps ticket table order inside each group, and sends the existing
spawn request once per Home group sequentially. Spawn Each sends one request per selected ticket
in table order sequentially. Controls are disabled while pending. Mid-way failure stops remaining
requests, keeps spawned sessions, shows the error, refreshes the table and prunes selection
(attached drop, unattempted eligible stay, Home filter unchanged). Success clears selection,
resets the Home filter to All homes and refreshes the table. View Ticket dialog single Spawn stays
unchanged.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Spawnable Ready rows show enabled checkboxes regardless of Home; checking does not change
      the Home filter; selection is pruned to eligible loaded-table order.
- [x] Bulk bar shows `Spawn Batch (N)` + `Spawn Each (N)` at 2+, only `Spawn Each (1)` at 1, and
      is hidden at 0; Agent dropdown remains opencode only.
- [x] Spawn Batch sends one existing spawn request per Home group, groups in first-seen Home order
      and tickets in table order, sequentially.
- [x] Spawn Each sends one existing spawn request per ticket in table order sequentially.
- [x] Agent select and visible buttons are disabled while pending and prevent duplicate submits.
- [x] Mid-way failure stops remaining requests, keeps spawned sessions, shows the error, refreshes
      the table, drops attached rows from selection, keeps unattempted eligible rows selected, and
      leaves the Home filter unchanged.
- [x] Success clears selection, resets the Home filter to All homes, and refreshes the table.
- [x] View Ticket dialog single Spawn is unchanged.
- [x] Frontend logic and markup tests cover selection, labels, grouping/order, sequential
      stop-on-error runner, and wiring; `./scripts/check.sh` passes.
