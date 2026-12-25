# 02: Frontend Diff page

**What to build:** Agent Chat gains a `Diff` button in its footer actions, hidden for a draft chat with no OpenCode session. Clicking closes the Agent Chat dialog and opens a dedicated, view-only Diff page with that Agent Chat selected and a Back control returning to the previous tab. The page has an Agent Chat selector populated from the existing Agent Chats list, fetches only the selected chat's diff lazily via the backend diff endpoint, refetches on manual Refresh, ignores stale responses from earlier selections, and adds no polling or SSE auto-refresh. Loading, neutral empty (`No diff available`), service-unavailable, Agent Chat not found, OpenCode session not found and generic failure states are distinct and offer retry. Each file renders as a stacked card with path, status label (`Added`, `Deleted`, `Modified`), `+additions` / `−deletions` counts and a patch table parsed from git unified patches into hunk/context/add/delete rows with old/new line numbers using the existing diff table styling; empty patches (e.g. binary) show `No patch available for this file.` No syntax highlighting, split view, image previews or truncation/virtualization. Pure parser/view helpers are exported with Node tests; DOM harness tests cover navigation, picker, lazy fetch, refresh, stale guard, states and cards.

**Blocked by:** 01 Backend Agent Chat diff endpoint

**Repo:** ticketbox

**Status:** done

- [x] Agent Chat has a Diff button (hidden for a draft chat) that opens the dedicated Diff page with that chat selected; Back returns to the previous tab.
- [x] The page lists Agent Chats, changes selection lazily, keeps the preselected chat, refetches on Refresh and ignores stale responses; no polling or SSE auto-refresh is added.
- [x] Loading, `No diff available`, service-unavailable, Agent Chat not found, OpenCode session not found and generic failure states are distinct and offer retry.
- [x] Stacked file cards show path, status label, counts and parsed patch rows using existing diff styling; empty/binary patches show `No patch available for this file.`
- [x] Pure patch parser/view logic tests and DOM harness tests cover the above; existing ticket-field diff behavior stays unchanged and Node tests pass.
