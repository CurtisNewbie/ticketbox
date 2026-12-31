# 01: Recurring Ticket configuration and lifecycle

**What to build:** A **Ticket** can be configured as a **Recurring Ticket** end to end, without any
scheduler yet. Schema fields for the recurrence preset and **Recurrence Window** (plus internal
monthly anchor day); create/update API validation; draft-only editability; the template status
graph (draft, followed, closed, deleted) with `nextStatuses`; restore to draft; edit-draft payloads;
and the UI create/edit dialogs, unsaved-edit persistence, lists/cards and View dialog showing the
recurring indicator and next window or stopped state. Generated API docs updated. Follow
`spec.md` §Implementation Decisions, §Contracts and §Invariants.

**Blocked by:** None (can start immediately).

**Repo:** ticketbox

**Status:** done

- [x] Ticket entries and API responses carry `recurrence`, `recurrenceWindowStart`,
      `recurrenceWindowEnd`; schema migrates via AutoMigrate.
- [x] Creating with a recurrence requires draft status and valid preset/window; invalid input fails
      with `VALIDATION_FAILED`.
- [x] Updating recurrence works on draft only; clearing turns it into an ordinary draft; non-draft
      recurrence change fails with `TICKET_READ_ONLY`.
- [x] Recurring template transitions enforced (draft/followed/closed plus deleted); ready/done
      refused; `nextStatuses` reflects the graph; restore returns a recurring template to draft.
- [x] Create/edit dialogs expose preset and window controls with draft-status forcing; unsaved edit
      drafts preserve recurrence fields.
- [x] Lists/cards and View dialog show recurring indicator and next window or stopped state.
- [x] `doc/api.md` and generated registration updated; `scripts/check.sh` passes.
