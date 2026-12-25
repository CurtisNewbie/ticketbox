# 03: Frontend collapsible tool rows in Agent Chat

**What to build:** Agent Chat renders assistant `parts` in original order: text blocks as today and tool calls as collapsed inline rows. A collapsed row shows the tool name, a key-input summary and status; expanding shows full input, output or error and a truncated note when flagged. Rows appear live as running and update to completed or failed in place through refresh, and reconstruct from history and older pages. Expanded toggles are remembered per session/message/part while the page is open and survive refreshes and re-renders. Existing text, markdown, images, forms, compaction, queued messages, suggestions, paging, scrolling and mobile behavior stay intact.

**Blocked by:** 01 Backend tool parts in Agent Chat messages, 02 Live tool refresh from OpenCode events

**Repo:** ticketbox

**Status:** done

- [x] Assistant messages render text and tool rows interleaved in part order; messages without parts fall back to existing text rendering.
- [x] Tool rows start collapsed, show tool name, key-input summary and status, and expand to show full input, output or error with a truncated note when flagged; rows are keyboard accessible with `aria-expanded`.
- [x] Live tool rows appear as running and update to completed or failed in place; history and older pages reconstruct the same rows.
- [x] Expanded toggles survive refreshes, live updates, older-page merges and re-renders while the chat is open.
- [x] Existing Agent Chat behavior stays intact, including suggestions, streaming text, images, forms, compaction, queued messages, scrolling, paging and mobile layout.
- [x] Frontend logic and DOM tests cover normalization, summary formatting, ordering, expansion state, toggling and fallback rendering.
