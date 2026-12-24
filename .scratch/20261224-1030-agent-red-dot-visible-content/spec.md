# Spec: Agent red dot reflects visible content

**Status:** done

## Problem Statement

The Agents tab shows a red dot beside an Agent Chat title whenever the Chat is marked unread. The
dot currently appears for session activity that never produces a visible chat message — an execution
starting, reasoning and tool events, permission requests, or a session status transition to working
or waiting. A user sees the dot, opens the Agent Chat, finds no new message or form, and concludes
that the unread counter is wrong or counting messages that are not rendered.

## Solution

The red dot means unread visible Agent Chat content. A Chat becomes unread only when a completed
non-empty assistant text message arrives or when a pending Question Form is created, and viewing the
Chat clears it as before. Activity that produces no visible chat content no longer sets the dot.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the Agents tab red dot to appear only when an Agent Chat has a new visible assistant message or pending question form, so that the dot never sends me looking for a message that is not there.
2. As a ticketbox user, I want an Agent Chat that is only executing, reasoning, calling tools or changing status to show no red dot, so that the Agents list stays quiet until something is visible in the chat.
3. As a ticketbox user, I want the dot to appear when a streaming assistant response finishes, so that I am not prompted while the message is still being written.
4. As a ticketbox user, I want a newly created pending question form to mark its Agent Chat unread, so that an agent waiting for my answer is not missed.
5. As a ticketbox user, I want answering or dismissing a question form not to mark the chat unread again, so that my own action does not create a false unread signal.
6. As a ticketbox user, I want a permission request that the chat does not display not to mark the chat unread, so that the dot stays aligned with what the chat renders.
7. As a ticketbox user, I want opening, viewing and closing an Agent Chat to clear the dot as before, so that reading a chat clears its unread state.
8. As a ticketbox user, I want the open, visible Agent Chat to keep hiding its dot as before, so that the chat I am looking at never claims unread content.
9. As a ticketbox user, I want activity arriving while the chat is closed or the page is hidden to still count once it produces visible content, so that I can see where new output arrived.
10. As a ticketbox user, I want existing unread dots to stay until I view the chats, so that a real unread message is not cleared by the upgrade.
11. As a ticketbox user, I want the dot to keep its `Unread agent activity` accessible label and hover tooltip, so that existing screen-reader and hover behaviour does not change.
12. As a ticketbox user, I want the Agents tab dot, read clearing, status pills and ticket surfaces to keep working unchanged, so that this fix touches only what marks a chat unread.

## Implementation Decisions

- Unread stays a single boolean per Agent Chat, not a count. No data shape, API payload, schema or config change is made.
- An Agent Chat becomes unread only on visible content:
  - a completed non-empty assistant text message for the root Agent Chat (descendant session text is not rendered in the root chat), which also triggers the existing snapshot refresh; assistant text start and streaming deltas relay or wait without marking unread;
  - creation of a pending Question Form for the root Agent Chat or a descendant session mapped to it, which also triggers the existing snapshot refresh.
- These events no longer mark an Agent Chat unread: execution start, assistant text start, assistant text deltas, reasoning events, tool events, permission requests, question form reply or cancel, session step, usage and execution completion events, and checker-observed session status transitions (including working and waiting). Checker status derivation, status labels and their change notifications stay as they are.
- Question form reply and cancel still refresh the root Agent Chat snapshot, but do not mark it unread.
- Existing stored unread flags are left as they are. No migration or backfill runs on upgrade; viewing a chat clears its flag through the existing read flow.
- The frontend dot logic, open-visible suppression, read triggers and the `Unread agent activity` accessible label and tooltip stay unchanged.
- Orchestration stays in the Agent Chat domain: the opencode event subscriber calls the existing unread mark for the root Agent Chat, resolving a descendant session to its root for question form creation, and the existing per-session lock serializes unread marks and reads. The checker no longer calls the unread mark. No new cache, lock or queue is introduced.

## Contracts

### Data

Agent Chat table:

| Column | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `unread` | boolean | no | `false` | single unread visible-content flag |
| `session_id` | string | no | none | unique index; one Agent Chat row per opencode session id |

Cardinality: at most one Agent Chat row per session id. The store keeps existing `unread` values on upgrade.

### Interfaces

N/A — no API, message or failure-code change. The Agent Chat list entry keeps its `unread` boolean and the mark-read endpoint keeps its shape; only the set of events that set the boolean changes.

### Config

N/A — no configuration knob is added or changed.

## Invariants

- An Agent Chat with unread true shows the red dot in the Agents tab, except while its dialog is open and the page is visible.
- A Chat becomes unread only when it gains a completed non-empty assistant text message or a pending Question Form.
- Non-visible activity never changes unread state.
- Viewing the Chat continues to clear unread through the existing open, visible-page and close read path.
- The dot remains a boolean with the accessible label and tooltip `Unread agent activity`.
- Ticket rows and the ticket View dialog continue to show no agent unread indicator.
- Existing stored unread flags remain until read; no upgrade migration rewrites them.

## States and failure

No new state machine. The unread flag moves false to true only on visible content and true to false only through the existing read operation; notifications fire only on actual transitions under the existing per-session lock. If marking unread fails, the error is logged as a warning and the event stream or status check continues as before. Checker status transitions continue to update status and notify clients while leaving unread unchanged.

## Boundaries

- Opencode events are live-only and not replayed; ticketbox receives assistant text completion and form creation from the event stream. A reconnect refreshes snapshots but does not itself mark a chat unread.
- Question form creation for a descendant session is mapped to the root Agent Chat before marking unread.
- When opencode is unreachable, no new event-driven unread marks occur and existing flags remain; status derivation degrades through the existing checker behaviour.
- No idempotency key is involved; repeated marks while already unread do no write.

## Testing Decisions

- Tests assert observable behaviour at the existing seams, not private helper structure.
- Seam: the opencode event subscriber against a fake opencode HTTP/SSE server. Tests cover completed assistant text marking unread, text start and deltas not marking unread, reasoning/tool/permission/execution-start events not marking unread, form creation marking the root Agent Chat unread (including from a descendant session), and form reply/cancel refreshing without marking unread.
- Seam: the session status checker. Tests cover working and waiting transitions no longer marking a chat unread while status changes and notifications still happen.
- Existing embedded frontend logic and DOM harness tests for the Agents tab dot, open-visible suppression and read triggers stay green without change.
- Prior art: existing Agent Chat event unread, checker unread and cleared-attachment unread tests, plus existing Agents tab frontend tests.
- TDD: new tests at these seams are written first and must fail for the old marking rules before the fix.

## Required Skills

None — `AGENTS.md` already requires `miso` for this repository.

## Acceptance Criteria

- [x] A completed non-empty assistant text message marks the Agent Chat unread; text start and streaming deltas do not.
- [x] Creating a pending question form marks its root Agent Chat unread; replying or cancelling a form refreshes without marking unread.
- [x] Execution start, reasoning, tool, permission, session step/usage/completion events do not mark an Agent Chat unread.
- [x] Checker-observed transitions to working or waiting do not mark an Agent Chat unread, while status updates and notifications still work.
- [x] Viewing the Agent Chat clears unread through the existing read flow, and the open visible chat still hides its dot.
- [x] Existing stored unread flags are not migrated or cleared on upgrade.
- [x] The frontend dot, its `Unread agent activity` label, and ticket-surface behaviour stay unchanged.
- [x] New tests at the agreed backend seams fail for the old rules and pass with the fix, and `./scripts/check.sh` passes.

## Out of Scope

- Unread counts, timestamps or per-message read tracking.
- Changing the read-clearing flow or the mark-read API.
- Changing the frontend dot rendering, suppression rule or accessible label.
- Clearing or migrating existing unread flags on upgrade.
- Agent unread badges on ticket rows or the ticket View dialog.
- Answering opencode permission prompts or rendering them in chat.
- Other opencode event handling, session status derivation or Agent Chat message rendering.

## Further Notes

Ticketbox ticket: `201MAJX38CYP7VRTRRG0V6WBKGQ`. This changes shipped Agent Chat unread behaviour covered by the support-agent-communication, agent-chat-unread-badge and agent-chat-border-unread specs. It takes its own record directory as a ticketless spec, and the shipped specs stay untouched.
