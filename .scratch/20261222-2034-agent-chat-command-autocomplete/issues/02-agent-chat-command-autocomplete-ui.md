# 02: Agent Chat command autocomplete UI

**What to build:** Slash-command autocomplete in the Agent Chat composer on all embedded frontend
surfaces. Opening a valid Agent Chat fetches the command list once for that session (refetching on
the next open) and discards stale responses. While the trimmed composer is a leading `/` command
token with no whitespace, an opaque scrollable listbox above the composer shows `/name` rows
filtered by case-insensitive name prefix. Whitespace begins arguments and closes the menu; Escape,
blur, send/disabled state, selection and session switch/close also close it. Arrow keys wrap the
highlight, and the first match is highlighted when the menu opens or query changes; Enter or Tab
accepts the highlighted Command and never sends while the menu is visible, click or touch tap
accepts, and selection replaces the leading token with `/name `, keeps focus and never sends. With the menu closed,
existing Enter send, Shift+Enter newline and IME behavior stay unchanged. Loading failure, an empty
list and no prefix match keep the menu hidden with no loading row, hint or error text. The composer
and list expose combobox/listbox ARIA with active descendant tracking, and the layout does not move
the composer or messages on desktop, mobile-width layouts or the macOS app.

**Blocked by:** 01: Agent Chat command list endpoint

**Repo:** ticketbox

**Status:** done

- [x] Opening an Agent Chat fetches `GET /ticket/agent-chats/commands` once for that session, keeps
  the successful list for the open, refetches on the next open, ignores a late response from an
  earlier session or closed chat, and clears the list/menu on session switch, close, send and
  disabled state.
- [x] The overlay opens above the composer only while the trimmed composer starts with `/` and the
  text from that `/` onward has no whitespace; exact `/` shows all loaded commands; whitespace
  (including a trailing space), slash deletion, Escape, blur, selection, send, disabled state and
  session switch close it; editing back to an eligible token reopens it.
- [x] Rows show `/name` only, filter by case-insensitive name prefix with empty query matching all
  and preserving server order, and render nothing (no rows, loading row, hint or error text) when
  loading fails, the list is empty or no command matches.
- [x] Up/Down move the highlight with wrap-around; the first match is active when the menu opens or
  the query changes; Enter or Tab accepts the highlighted suggestion and never sends while the
  menu is visible; Escape closes without changing text; click or touch tap accepts; IME
  composition is ignored; with the menu closed or hidden existing Enter send, Shift+Enter newline
  and modifier/IME behavior are unchanged.
- [x] Selecting a suggestion replaces the leading command token with `/name ` (dropping ignored
  leading whitespace), closes the menu, keeps focus in the composer and never sends a message.
- [x] The listbox has opaque surface, border/shadow, scrolls, caps around 10 visible rows, sits
  above the composer without shifting messages/composer, and exposes combobox/listbox/option ARIA
  (`aria-autocomplete`, `aria-expanded`, `aria-controls`, `aria-activedescendant`, `aria-selected`)
  on desktop, mobile-width and app layouts.
- [x] Node logic tests and embedded-script VM/fake-DOM tests pin trigger rules, filtering, key
  actions, selection, fetch-on-open/stale guards, hidden states, ARIA and CSS/markup structure;
  they fail red before implementation and if the behavior is reverted, and all existing frontend and
  repository checks pass.
