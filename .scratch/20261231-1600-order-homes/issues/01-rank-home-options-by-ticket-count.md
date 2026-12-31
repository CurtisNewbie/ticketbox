# 01: Rank Home Options by ticket count

**What to build:** The Home Option list endpoint and Home Option domain list operation return active Home Options ordered by non-deleted Ticket count descending, then Home Option Updated At descending, then record id descending. Keyword search filters before ranking and paging, total stays the active matching count, and the response fields, paging validation and Home Option write behaviour stay unchanged. The Homes table, Home filter dropdown and keyword autocomplete inherit the ranked order.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** ready-for-agent

- [ ] Active Home Options are ranked by non-deleted Ticket count descending, then Home Option Updated At descending, then record id descending.
- [ ] Tickets count toward a Home Option when the Ticket Home matches the Home Option name ignoring case and surrounding whitespace; all Ticket statuses count; deleted Tickets are excluded; deleted Home Options are excluded.
- [ ] Active Home Options with zero matching Tickets rank after counted ones, ordered by Updated At descending then record id descending.
- [ ] Keyword search filters active Home Options by the existing case-insensitive substring rule before ranking, offset and limit; total remains the count of active matching Home Options.
- [ ] List response fields, paging defaults and limits, validation failures, and Home Option create/update/delete rules are unchanged; no new response field or schema migration is added.
- [ ] Renaming or editing a Home Option does not rewrite Tickets; the next list read reflects Tickets matching the current name and the new Updated At.
- [ ] Home Option domain tests against temporary SQLite and Home Option list endpoint tests cover the ranking, matching, tie-break, search, paging and unchanged contracts.
- [ ] The Homes table shows the ranked order with its existing Name, Created At, Updated At and Actions columns, and Home filter dropdown and keyword autocomplete show the same ranking.
