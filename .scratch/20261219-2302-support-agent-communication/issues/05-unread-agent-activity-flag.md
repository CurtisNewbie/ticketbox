# 05: Unread agent activity flag

**What to build:** Each Agent Chat has one persisted unread flag. Any assistant activity for the session — execution start, assistant text/reasoning/tool events, question form creation/reply-cancel form activity, permission request, and checker-observed transition to working or waiting — sets it true while the chat is not being viewed, and notifications fire only on false-to-true and true-to-false transitions. The chat marks itself read when opened, when activity arrives while selected and the document is visible, and when the document becomes visible. Unread appears as a separate agent-activity badge on Agents tab entries, linked ticket rows and the ticket View attachment block, distinct from the existing unread Comments badge.

**Blocked by:** 04

**Repo:** ticketbox

**Status:** done

- [x] Assistant activity and checker working/waiting transitions set `agent_chat.unread` true once; repeated activity while already unread does not emit duplicate change notifications.
- [x] `POST /ticket/agent-chats/read` clears unread for an existing Agent Chat, returns `{sessionId, unread: false}`, persists across reloads, and notifies only on true-to-false change.
- [x] Unread state changes emit `agent-chats-changed` for the session and `agent-attachments-changed` for its attached tickets so Agents tab, ticket rows and ticket View refresh live.
- [x] Agents tab shows a single unread indicator per unread Agent Chat; linked ticket rows and ticket View attachment block show a separate agent unread badge distinct from unread Comments.
- [x] The frontend marks the selected Agent Chat read on open, on activity while selected and document visible, and when the document becomes visible with the chat selected; unread is not set for activity the visible chat has acknowledged.
- [x] Attached/detached unread behavior follows the spec: detached Agent Chats can still receive activity and unread, and removing a detached row clears its unread state with the row.
- [x] Backend domain/web/event tests and frontend logic tests cover transitions, notification rules, badges and visibility/read behavior; `./scripts/check.sh` passes.
