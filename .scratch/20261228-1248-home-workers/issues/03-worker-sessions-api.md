# 03: Worker session history API and Agent Chat marker

**What to build:** The backend read endpoints for Worker Session history and worker metadata on
Agent Chats. `GET /ticket/workers/sessions` returns a Home Option's Worker Sessions newest first
with ticket id/title/status/deleted, state, finish reason and started/finish times under the
existing paging and failure rules. Existing Agent Chat entries gain `createdByWorker` and
`workerState` fields derived from Worker Session records without adding an Agents filter UI. The
Worker never deletes Agent Chat rows or opencode session data, and finished Worker Sessions remain
listed under existing retention rules and remove rules. Generated API documentation and tests are
updated.

**Blocked by:** 01 (Worker lifecycle, finish API, and worker state endpoints).

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/workers/sessions` matches the spec fields, ordering, paging validation and
      `HOME_OPTION_NOT_FOUND` behaviour, including deleted tickets' history rows.
- [x] Agent Chat list entries include `createdByWorker` and `workerState` for active,
      finish_requested, finished and non-worker sessions without changing existing Agent Chat
      behavior or adding a UI filter control.
- [x] Finished Worker Sessions stay visible through existing Agent Chat retention/remove rules and
      the Worker never deletes Agent Chat rows or opencode session data.
- [x] New and extended API annotations trigger updated generated API documentation; HTTP/domain
      tests cover the contract.
