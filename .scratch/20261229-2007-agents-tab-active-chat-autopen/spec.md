**Status:** done

## Problem Statement

Opening the Agents tab starts on the standalone Agent Chat list, even when an Agent Chat is already
waiting or working. The user has to scan the list and click the active chat before they can see its
progress. On the first desktop visit to the Agents tab the active chat should be the one shown.

## Solution

On the first desktop visit to the Agents tab in a page load, when no Agent Chat or draft is selected,
the frontend opens the top active Agent Chat from the Agents list. An active Agent Chat is one whose
session status is `waiting` or `working`, attached or detached. The top active chat follows the
server's existing list order: `waiting` before `working`, then Agent Chat `createdAt` descending,
then session id ascending.

The check runs once per page load on desktop. A narrow or mobile visit does not consume it: widening
to desktop while the Agents tab is active performs the first desktop check. A first desktop check
with no active chat does nothing and still consumes the check. After a chat is auto-opened or a
check has run, closing the chat and returning to the Agents tab stays on the standalone list. Only a
user click on the Agents tab, or the narrow-to-desktop transition while it is active, triggers a
check; programmatic switches to the Agents tab keep their own target or selection.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticket box owner, I want the first desktop visit to the Agents tab to open the active Agent
   Chat automatically, so that I see work in progress without clicking the list.
2. As a ticket box owner, I want a `waiting` Agent Chat to open before a `working` one, so that a
   chat needing my answer is shown first.
3. As a ticket box owner, I want active chats picked in the server's stable list order, so that the
   chosen chat matches the top active row in the Agents list.
4. As a ticket box owner, I want an active detached Agent Chat to qualify, so that an active chat is
   shown regardless of whether it is attached to a Ticket or Home.
5. As a ticket box owner, I want the auto-open to happen only once per page load, so that closing
   the chat and returning to the Agents tab leaves me on the standalone list.
6. As a ticket box owner, I want the first check to consume the auto-open even when no active chat
   exists, so that a chat becoming active later does not open unexpectedly.
7. As a ticket box owner, I want a narrow or mobile Agents tab visit to stay on the list and not
   consume the auto-open, so that widening to desktop later performs the first desktop check.
8. As a ticket box owner, I want a narrow-to-desktop resize while the Agents tab is active to perform
   the first desktop check, so that resizing behaves like a first desktop visit.
9. As a ticket box owner, I want programmatic switches to the Agents tab to keep their own target,
   so that closing Ticket View, opening a ticket's chat, attaching a session, or starting a Home chat
   never gets overridden by an auto-opened chat.
10. As a ticket box owner, I want an already selected chat or draft to stay selected when the first
    desktop check runs, so that an explicit selection is never replaced.
11. As a ticket box owner, I want the standalone list to stay visible when the list has no active
    chat or its request fails, so that the Agents tab still opens normally.
12. As a ticket box owner, I want the narrow/mobile Agents tab unchanged, so that it still shows the
    card list and opens a chat only on tap.
13. As a ticket box owner, I want the auto-opened chat to behave like a clicked chat, so that
    desktop split layout, status, unread handling and message loading all work the same.
14. As a ticketbox maintainer, I want no backend, API or persistence change, so that the Agents list
    contract and stored data stay as they are.

## Implementation Decisions

- Scope is the embedded frontend only. The existing desktop split layout opens the chosen chat the
  same way a row click does; narrow/mobile stays on its card list and dialog behaviour.
- Active means the Agent Chat view's session status is `waiting` or `working`. Idle, error, running
  with unknown status and not running chats are not active. Attachment state does not filter the
  candidates.
- Selection helper decision: given the server-ordered Agent Chat list, pick the first entry whose
  status is `waiting` or `working`; return nothing when none matches. The server order is used as
  received; the frontend does not re-sort.
- The auto-open-once state is in-memory only, starting fresh on every page load. No localStorage,
  sessionStorage or backend field is added.
- The first desktop check runs on a user click on the Agents tab, and on the breakpoint transition
  to desktop while the Agents tab is active. A narrow/mobile tab click does not run or consume the
  check. Programmatic tab switches (closing a Ticket, opening a linked ticket chat, attaching an
  unknown session, starting a Home chat, returning from Diff or a view dialog) do not trigger or
  consume the check.
- A desktop check is consumed as soon as it runs when no Agent Chat or draft is selected, whether or
  not an active chat was found and whether or not the list request succeeded. When a chat or draft is
  already selected at check time, it is kept and the check is consumed.
- The check uses the standalone Agents list request that the tab already makes before a chat is
  selected; because the server orders `waiting` and `working` first, the first page of that unfiltered
  list contains any active chat that can auto-open.
- Opening the chosen chat uses the existing chat open path, which marks it read, loads its entry and
  messages, and switches the layout to the desktop split view.
- Orchestration ownership: the frontend owns the one-time check and selection. The tab switch flow
  loads the standalone list, then checks the auto-open state and candidate, then calls the existing
  open-chat path; no lock or cache is involved, and the existing list/entry refresh continues to own
  later updates.

## Testing Decisions

- Tests assert observable list-to-open behaviour, not internal flag names. The pure selection helper
  is tested directly with server-ordered views covering waiting before working, idle/error/running
  unknown/not-running skipped, empty list, and detached active qualifying.
- Embedded frontend harness tests cover: first desktop Agents tab click opens the top active chat;
  closing it and returning to Agents then reopening the tab stays on the standalone list; a first
  desktop check with no active chat leaves the list visible and does not auto-open a chat that
  becomes active later; a narrow/mobile Agents tab click does not open a dialog or consume the check
  and widening to desktop then opens the active chat; programmatic switch to Agents does not
  auto-open or consume; an already selected chat or draft is kept; list failure leaves the standalone
  list.
- Prior art: the existing Agents split harness and tab-switch tests in the frontend test suite, plus
  the pure logic exports in the frontend logic module for status/selection helpers.
- Final gate: focused frontend tests, then `./scripts/check.sh` in the ticket worktree. A browser
  check against isolated data seeded with active Agent Chats confirms the first desktop Agents tab
  click opens the active chat and a narrow open does not.

## Required Skills

- `miso` — per repo `AGENTS.md`
- `tdd`, `code-review` — build loop

## Contracts

### Data

N/A — no stored data or schema change; the one-time auto-open flag is in-memory frontend state.

### Interfaces

No API change. The feature reads the existing Agent Chat list entry status and open-chat path: an
active entry has session status `waiting` or `working`; attachment state is not consulted; the list
order received from the server is preserved.

### Config

N/A — no configuration key, default or limit change.

## Invariants

- An active Agent Chat is `waiting` or `working`; attachment state never excludes it.
- Among active chats, the selected one is the first active entry in the server-ordered list.
- Auto-open runs at most once per page load on desktop.
- A narrow/mobile visit never opens a chat automatically and never consumes the desktop check.
- Programmatic Agents tab entries never override their target or consume the desktop check.
- An existing selection or draft is never replaced by auto-open.
- No backend request other than the existing Agents list, chat entry and chat message requests is
  made, and nothing is persisted.

## States and failure

- List states: loading keeps the current screen; a failed list request leaves the standalone list
  with its existing error display and does not open a chat.
- No active chat on the first desktop check: the standalone list stays as today and the check is
  consumed.
- Layout states: desktop with no selection shows the list; a successful auto-open enters the existing
  desktop split layout with the chosen chat selected. Narrow/mobile stays unchanged.
- Page reload resets the one-time check.

## Boundaries

- **OpenCode and tmux**: read indirectly through the existing Agent Chat status enrichment; this
  change does not call them or change status derivation.
- **Ticketbox server**: existing `GET /ticket/agent-chats` and Agent Chat entry/message endpoints are
  consumed as today; no writes or new fields.
- **Browser frontend**: owns the one-time check and selection in memory only; no localStorage or
  sessionStorage key is added, and existing draft storage is untouched.

## Acceptance Criteria

- [x] The first desktop user click on the Agents tab in a page load auto-opens the first `waiting`
      or `working` Agent Chat from the server-ordered list, attached or detached.
- [x] When several active chats exist, the first active in server order opens (`waiting` before
      `working`, then newest creation time, then session id ascending).
- [x] Auto-open happens at most once per page load; closing the chat and returning to the Agents tab
      stays on the standalone list, and a first check with no active chat consumes the check.
- [x] A narrow/mobile Agents tab visit does not auto-open and does not consume the check; widening to
      desktop while the Agents tab is active performs the first desktop check.
- [x] Programmatic switches to the Agents tab do not auto-open or consume the check, and an existing
      selection or draft is kept.
- [x] Narrow/mobile Agents tab behaviour is unchanged; list failure and no-active cases keep the
      standalone list.
- [x] The logic helper and embedded frontend harness tests cover the behaviour and pass;
      `./scripts/check.sh` passes in the ticket worktree.

## Out of Scope

- Auto-opening on narrow/mobile layouts.
- Auto-opening on programmatic switches to the Agents tab.
- Persisting the one-time check or selection across page reloads.
- Changing Agent Chat status derivation, sort order, Attached/Detached grouping, paging, home
  filter, backend endpoints or stored data.
- Changing what a user click on an Agent Chat row does.

## Further Notes

Ticket 201MB0GJQ71PE705NK79MGVZ63A. Work happens in the ticket worktree on branch
`ticket-9MGVZ63A`, cut from `main`.
