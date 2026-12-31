# 02: Top-three Home suggestions in New Ticket

**What to build:** In the New Ticket dialog, focusing the empty Home input shows the top three ranked active Home Options immediately in the attached ranked list chosen in the prototype: the list joins the bottom of the Home input, shows "Top 3" with "keep typing to filter", name-only rows and the keyboard legend "↑ ↓ move", "↵ select", "esc close". Typing keeps the existing 300ms debounced keyword search over all active Home Options in ranked order. Clearing the input while focused returns to the top three; focusing an input with a value searches that keyword. Selecting a suggestion fills the input and leaves it editable. Empty top-three results show "No Home Options yet."; empty keyword results show "No matching Home Options."; request failures show "Could not load Home Options."; stale responses are ignored. Edit Ticket keeps the empty-focus "Type to see Home Options." hint and its existing search behaviour. The overlay paints above following fields without layout shift on desktop, narrow viewports and light/dark themes.

**Blocked by:** 01 (Rank Home Options by ticket count)

**Repo:** ticketbox

**Status:** ready-for-agent

- [ ] Focusing the empty New Ticket Home input requests the first ranked page of size 3 and shows the chosen attached ranked list: joined to the input bottom, "Top 3" header with "keep typing to filter", name-only rows, keyboard legend when suggestions exist, and no layout shift.
- [ ] Typing in New Ticket keeps the existing 300ms debounced keyword request of page size 10 with the trimmed keyword and displays ranked results with the same list container and legend but without the Top 3 header.
- [ ] Clearing the New Ticket Home input while focused returns to the top three suggestions; focusing an input with a non-empty value follows keyword search for that value.
- [ ] Zero active Home Options on empty focus shows "No Home Options yet."; a keyword search with no matches shows "No matching Home Options."; a failed request shows "Could not load Home Options." while keeping the typed Home usable; responses for a superseded request are discarded.
- [ ] Click and keyboard selection fill the Home input, close the list and leave the field editable; blur and Escape close the list; Home stays free text.
- [ ] Edit Ticket keeps the "Type to see Home Options." hint on empty focus, sends no request there, and keeps its existing keyword search behaviour.
- [ ] The suggestion overlay paints above the Title and later fields without layout shift on desktop, narrow/iPhone viewports, light and dark themes.
- [ ] Frontend logic tests and embedded HTML checks cover the New Ticket top-three request and state decisions, typed search, notes, Edit Ticket unchanged path, attached list markup/legend and overlay stacking.
- [ ] Prototype reference: variant A — Attached Ranked List chosen by the user; source kept on throwaway branch `prototype-order-homes`.
