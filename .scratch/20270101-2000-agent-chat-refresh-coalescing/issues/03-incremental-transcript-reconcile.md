# 03: Reconcile the Agent Chat transcript in place

**What to build:** A transcript refresh reuses unchanged message nodes and patches the active assistant message's text and tool parts by message and part id in place, including adding, removing, reordering and changing tool status. A refresh with unchanged data does not touch the transcript DOM. Refreshes and older-page merges preserve the user's scroll anchor while scrolled up and never auto-snap; bottom-follow applies only when already at the bottom. Existing **Agent Chat** behaviors stay intact, and the mobile browser verification with an active event burst confirms prompt transcript display, bounded request count and working scroll.

**Blocked by:** 02 (client fetch coalescing)

**Repo:** ticketbox

**Status:** done

- [x] A refresh leaves unchanged message nodes and their tool parts in place; the active assistant message's text and tool parts patch by message and part id in place.
- [x] A refresh with unchanged data does not mutate the transcript DOM.
- [x] A refresh while scrolled up keeps the scroll anchor and does not snap to the bottom; follow-bottom applies only when already at the bottom.
- [x] Existing **Agent Chat** behaviors listed in Implementation Decisions remain covered by the existing tests.
- [x] The full repo check suite passes and the real-browser mobile verification confirms no multi-second empty chat, bounded request count and working scroll.

## Comments

- Verified 2027-01-01: `scripts/check.sh` exit 0. Mobile browser check (390x844, isolated backend + fake OpenCode SSE burst): opened Agent Chat during an 82-event tool/step burst; transcript rendered 449 ms after click; 2 transcript + 2 entry HTTP requests total (open pair plus one trailing refresh pair); scrollTop stayed 40 during the burst, first message node and tool row identity preserved, unchanged refresh caused 0 DOM mutations, burst-end refresh changed only the active tool row (2 mutations), no horizontal overflow, no console errors.
