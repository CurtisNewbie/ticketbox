# 01: Agent Chat registry and Agents tab list

**What to build:** Ticketbox keeps one Agent Chat row per unique opencode session observed from current attachments (stored Agent Attachments and followed-remark fallback), retains rows after attachment clears, and lists them through the Agents tab with running/session status, attached ticket count and linked tickets, unread indicator placeholder, and a Remove action for detached entries. Removing a detached Agent Chat deletes only the ticketbox row and never touches the opencode session; removal is rejected while tickets are attached. Existing Agent Attachment projections gain the session id and unread flag. The Agents tab and its list update live when attachments, statuses or rows change.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Unique Agent Chat rows are created lazily for sessions found in stored Agent Attachments and followed-remark fallback, preserving unread/created time on repeat observation, and remain after all attachments clear.
- [x] `GET /ticket/agent-chats` returns all attached and detached Agent Chats with unique session id, agent, unread flag, current non-deleted attached ticket ids, running, session status/label and created time, ordered attached first then newest observed first.
- [x] `POST /ticket/agent-chats/remove` removes only detached rows, returns `AGENT_CHAT_ATTACHED` while attached and `AGENT_CHAT_NOT_FOUND` when absent, and leaves the opencode session untouched.
- [x] Ticket list/attachment Agent Attachment JSON includes `sessionId` and `unread` (false when no row exists), with no change to existing attachment fields.
- [x] The Agents tab shows each Agent Chat once with running/session status, attached ticket count and linked tickets, unread indicator, and Remove only for detached entries with confirmation.
- [x] Agent Chats changes are pushed over the existing ticket event stream as `agent-chats-changed` and the Agents tab refreshes; existing ticket list behavior is unchanged.
- [x] Backend web/domain tests and frontend checks cover the registry, lifecycle, removal rules, status projection and tab rendering; `./scripts/check.sh` passes.
