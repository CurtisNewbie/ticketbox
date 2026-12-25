# Spec: Count Linked Agent Chats in the Agents Attached Summary

**Status:** done

## Problem Statement

An Agent Chat shown on the Agents page can be Running and attached to a Done ticket through its
ticket link, for example after the user revives a Not Running chat with Attach. The Agents page
shows that chat as Running and attached to its ticket, but the Tickets tab **Agents Attached**
summary counts only current Agent Attachments and followed-remark fallbacks. The number does not
match the running attached agents the user sees on the Agents page, and the mismatch is easiest to
notice after a chat has been reattached.

## Solution

The **Agents Attached** summary on the Tickets tab counts every running Agent Chat that is attached
to a non-deleted ticket, including running chats linked to Done, Ready or Closed tickets whose
current Agent Attachment has cleared. A linked cleared chat counts only when it is Running on the
Agents page and has a known session status, under the same running rule the Agents page uses. The
summary total and its Waiting, Working, Idle and Error counts stay deduped by opencode session id
and keep counting active attachments, followed-remark fallbacks and home-attached chats as before.
The summary refreshes live on the Tickets tab when an Agent Chat's state changes, so reattaching,
closing or status changes update the number without a manual refresh. Ticket rows, the ticket View
dialog and the Agents tab stay unchanged.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want the Tickets tab **Agents Attached** number to include running Agent
   Chats linked to non-deleted Done, Ready or Closed tickets, so that the number matches the
   running attached agents I see on the Agents page.
2. As a ticketbox user, I want a chat linked to a Done ticket that I revive with Attach to appear
   in the Agents Attached summary, so that reattaching a session updates the ticket-page count.
3. As a ticketbox user, I want the summary state breakdown to include linked chats under their
   session status, so that Waiting, Working, Idle and Error totals agree with the Agents page.
4. As a ticketbox user, I want a linked chat that is Working, Waiting or Error to count while its
   opencode process is running, so that active linked chats are counted like active attachments.
5. As a ticketbox user, I want a linked chat shown as Idle to count only while its tmux window is
   live, so that the summary matches the Agents page's Running rule.
6. As a ticketbox user, I want a linked chat that is Not Running or has an unknown session status
   to stay out of the summary, so that the count never includes agents with no known state.
7. As a ticketbox user, I want chats linked to deleted tickets to stay out of the summary, so that
   the summary keeps describing the non-deleted ticket box.
8. As a ticketbox user, I want one session that is both an active attachment or followed remark and
   a linked chat to count once, so that linked chats never double-count.
9. As a ticketbox user, I want the summary total to equal the sum of its state counts, so that the
   displayed breakdown always adds up.
10. As a ticketbox user, I want active Agent Attachments, followed-remark fallbacks and
    home-attached chats to keep counting as before, so that this change only adds linked chats.
11. As a ticketbox user, I want the Tickets tab summary to refresh live when an Agent Chat changes
    state, so that Attach, Close Tmux and status updates update the number while I am on the
    Tickets tab.
12. As a ticketbox user, I want the Agents tab live-refresh behavior to stay unchanged, so that
    adding the summary refresh does not disturb the Agents list.
13. As a ticketbox user, I want ticket rows and the ticket View dialog to stay attachment-only, so
    that Done tickets do not regain an Agent Attachment indicator.
14. As a ticketbox user, I want the summary to keep its existing empty state and shape, so that no
    UI layout or wording changes are needed.
15. As a ticketbox user, I want the summary request failure to degrade to no summary bar as before,
    so that a summary outage still does not break the Tickets tab.
16. As a ticketbox user, I want an Agent Chat entry payload, the Ticket list payload and the
    Agents tab Attached column to stay unchanged, so that this change is limited to the summary.

## Implementation Decisions

- The Agents Attached summary computation includes every running Agent Chat linked to a non-deleted
  Done, Ready or Closed ticket whose current Agent Attachment has cleared (a linked cleared chat),
  alongside existing active Agent Attachments, followed-remark fallbacks and home-attached chats.
- Linked cleared chats use the same running rule as the Agents page: a linked session shown as
  Working, Waiting or Error counts while its tracked process is running; one shown as Idle counts
  only while its recorded tmux window target is live; a Not Running session never counts.
- A linked cleared chat counts only when its session status is known, matching the existing rule
  that only running agents with a known status are counted. Unknown-status running chats stay
  excluded.
- Only non-deleted tickets contribute: active attachments from deleted tickets, linked deleted
  tickets and followed-remark fallbacks from deleted tickets are all excluded. Home-attached chats
  are property of the Agent Chat row and keep their existing counting behavior.
- Counting stays deduped by opencode session id across active attachments, followed remarks, home
  chats and linked cleared chats. A session present in more than one source counts once.
- The summary payload shape (`attached`, `states` with value, label and count) and state order stay
  unchanged. The total stays equal to the sum of the state counts. All summary UI rendering,
  hidden-zero badges and empty-state behavior stay unchanged.
- The summary computation is owned by the spawn domain's existing checker summary path. It reads
  the current checker state and SQLite through existing queries; no new lock, cache or schema is
  added. The existing non-deleted filtering used by the summary continues to apply to active
  attachments while linked cleared chats are added from their non-deleted ticket links.
- On the Tickets tab, a successful `agent-chats-changed` event refreshes the summary. The refresh
  decision is exposed through the existing pure frontend logic module, following the existing
  refresh-eligibility helpers. The event does not reload the ticket list or disturb the Agents tab
  list refresh behavior.
- Ticket rows, the ticket View dialog and the Agents tab entry projection stay attachment-only and
  unchanged.

## Contracts

### Data

No table, column, index, migration, config key or API payload shape changes.

| Row | Cardinality | Summary effect |
|---|---|---|
| Agent Chat | One row per opencode session id (unique) | Read only as the chat registry and Home attachment source; no writes |
| Agent Spawn / Ticket Agent Attachment | One current Agent Attachment per ticket; a shared Spawn covers one or more tickets | Existing non-deleted running attachments count as before |
| Agent Chat ticket link | At most one link per ticket; one chat may be linked by many tickets | A non-deleted ticket in Done, Ready or Closed with a link and no current Agent Attachment makes its session a linked cleared chat candidate |

A linked cleared session is derived from its non-deleted ticket links, never stored as a new row.
Each ticket has at most one link and each session has one Agent Chat row, so a session contributes at
most one count regardless of how many linked tickets it has.

### Interfaces

| Interface | Contract |
|---|---|
| `GET /ticket/agent-summary` request | Unchanged; no request parameters |
| `GET /ticket/agent-summary` response | Unchanged shape: `attached` (int) and `states` (ordered waiting, working, idle, error entries with value, label and count). `attached` now includes counted linked cleared chats; `states` counts include their status |
| Failure codes | None added or changed; summary failures degrade to no summary bar as before |
| Frontend tickets-changed/agents-changed event handling | `agent-chats-changed` refreshes the Tickets tab summary when the Tickets tab is active; no new SSE event type |

### Config

N/A — no configuration key changes.

## Invariants

- Only running agents with a known session status are counted; unknown status, missing OpenCode
  service and stopped sessions are never counted or assigned a guessed state.
- A linked cleared chat uses the Agents page's Running rule: Working, Waiting and Error count when
  the linked process is running; Idle counts only with a live tmux window target.
- Deleted tickets never contribute to the summary, whether through an active attachment or a chat
  link.
- Each opencode session id is counted at most once; the total equals the sum of the state counts.
- Ticket rows, ticket View dialog attachment status, Agent Chat entries and the Agents tab list
  keep their existing attachment-only or running behavior.
- Existing SSE event types and payloads stay unchanged.

## States and failure

The summary is computed on request from the current checker snapshot and SQLite rows. A linked
cleared chat is a candidate while its non-deleted ticket link exists; it is counted only while the
checker reports it running under the Agents page rule and the session status checker reports a
known status. When the opencode service is unavailable or the session is missing, the status is
unknown and the chat is excluded for that cycle; the existing checker retries on its interval. If
the summary request fails, the frontend keeps the existing degrade-to-hidden behavior. No partial
write or rollback path exists because the summary is read-only.

## Boundaries

- opencode: the existing session status checker is the only source of session status and continues
  to poll on its existing interval; this change adds no opencode calls.
- tmux: the existing checker remains the only source of tracked running state and tmux window
  targets for linked cleared chats; this change adds no tmux calls.
- SQLite: reads existing ticket, Agent Spawn, Agent Chat link and Agent Chat rows only; no writes.
- Frontend event stream: reuses the existing `agent-chats-changed` SSE event; no new event type.

## Testing Decisions

- Tests assert external behavior through public seams, not private helpers.
- Backend domain seam: the checker summary operation against temporary SQLite with the existing
  fake tmux and fake opencode fixture. Cases cover linked cleared chats counted by status, the
  Agents-page running rule (Idle requiring a live tmux window), Not Running and unknown status
  excluded, deleted linked tickets excluded, active attachment and followed-remark precedence and
  dedupe, active/home/remark counting preserved, and total equal to state sum. Prior art: existing
  session status summary and linked cleared attachment tests.
- Web seam: `GET /ticket/agent-summary` through the miso router with temporary SQLite verifying the
  response includes a running linked cleared chat while ticket list and View attachment behavior
  stay cleared. Prior art: existing web summary and linked cleared attachment tests.
- Frontend seam: the pure frontend logic module in the existing frontend test script for the
  `agent-chats-changed` summary-refresh decision on the Tickets tab versus other tabs, plus embedded
  markup checks for the event wiring; existing Agents tab refresh behavior stays covered. Prior art:
  existing Agents tab refresh helper and embedded markup tests.
- The existing test asserting linked cleared chats are excluded from the summary is updated to the
  new counted behavior.
- Frontend verification uses the existing frontend test script; a browser check is only needed if a
  live SSE refresh cannot be settled by the logic and markup tests, and is confirmed with the user
  first.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] A running Agent Chat linked to a non-deleted Done, Ready or Closed ticket with a known
      session status is counted in the Agents Attached total and its state breakdown under the same
      running rule as the Agents tab.
- [x] Working, Waiting and Error linked chats count while their linked process runs; Idle linked
      chats count only with a live tmux window target; Not Running and unknown-status chats do not
      count.
- [x] Chats linked to deleted tickets stay out of the summary.
- [x] Sessions present in active attachments, followed remarks, home chats and linked cleared chats
      count once; active attachment, remark and home counting stay as before.
- [x] The summary total equals the sum of state counts and the response shape and failure
      degradation stay unchanged.
- [x] The Tickets tab summary refreshes live on `agent-chats-changed`; Agents tab refresh behavior
      and ticket rows/View dialog remain unchanged.
- [x] Backend domain and web tests and frontend logic tests pass, and the full check script stays
      green.

## Out of Scope

- Showing an Agent Attachment indicator or Chat link change on Done/Ready/Closed ticket rows or the
  ticket View dialog.
- Changing Agent Chat entry payloads, the Agents tab Attached column, sorting, filtering, paging or
  the Agents tab list layout.
- Changing the Agents page Running rule or the session status derivation.
- Schema, migration, configuration or new SSE event type changes.
- Counting sessions linked only to deleted tickets or removed Agent Chats.

## Further Notes

The shipped spec for clearing Agent Attachments on Done stays as reviewed; this spec supersedes only
the summary counting rule for linked cleared chats. No glossary term or ADR change is needed.
