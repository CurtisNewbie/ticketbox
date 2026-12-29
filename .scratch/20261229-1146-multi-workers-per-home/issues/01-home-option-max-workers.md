# 01: Home Option Max Workers setting

**What to build:** A Ticketbox user can configure how many Workers a Home Option may run through a
new `maxWorkers` setting. It persists per Home Option, defaults to 1 for existing and new Homes,
accepts integers 1 through 10, and is exposed by the Home Option API and the Add/Edit Home dialog.
Changing it does not yet change Worker scheduling.

**Blocked by:** None (can start immediately).

**Repo:** ticketbox

**Status:** ready-for-agent

- [ ] Home Option storage has `maxWorkers` (integer, not null, default 1); existing Home Options
      migrate to 1.
- [ ] Home Option create accepts optional `maxWorkers` (omitted defaults to 1; present must be
      1..10), update accepts optional `maxWorkers` (omitted preserves current; present must be
      1..10), responses always include it, and invalid values fail with `VALIDATION_FAILED`
      without changing stored data.
- [ ] The Add/Edit Home dialog has a `Max Workers` number field with min 1, max 10 and default 1;
      edit prefill, copy prefill, unchanged-form detection and submit payload include it.
- [ ] API docs and tests cover defaults, validation, preservation, prefill, copy and payload.
