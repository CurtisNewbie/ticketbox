# 03: Branch diff mode on the Diff page

**What to build:** The Diff page gains a Normal / Branch mode switch. Branch mode shows a repository
dropdown (Home + reported repositories), Base and Target local-branch dropdowns that start empty,
loads a branch diff only after both are selected, remembers selections per repository, and renders
results with the existing tree/workbench/mobile file flow and states.

**Blocked by:** 02 — Branch diff repository listing and branch comparison backend

**Repo:** ticketbox

**Status:** done

- [x] Diff toolbar has Normal / Branch switch; Normal mode preserves existing behavior and rendering.
- [x] Branch mode loads repositories/branches, shows repo/Base/Target dropdowns with both branches
      initially empty, and shows hint without fetching diff until both are selected.
- [x] Selecting a repo loads its local branches; selections are remembered per repo while the Diff
      page is open; stale responses from earlier selections are ignored.
- [x] Branch results reuse the changed-file tree, desktop workbench, mobile tree/file flow,
      status/counts, and empty-patch note; loading, no-repository, incomplete pair, empty diff, error,
      and Refresh states behave as specified.
- [x] Refresh reloads repositories/branches and refetches when selections remain valid; vanished
      selections clear; Back continues to reopen the Agent Chat.
- [x] No polling or SSE auto-refresh; frontend Node/DOM tests pass and full check suite passes.
