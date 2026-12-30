**Status:** done

# Spec: Keep Agent Chat title from stale opencode session list

## Problem Statement

An Agent Chat tile and the Agent Chat header show the opencode session title when available. After
a while, detached Agent Chats (chats that are not running in tmux) start showing their raw opencode
session id instead of their title, even though opencode still has the title. The opencode session
list used for titles only returns the 100 most recently updated sessions; older Agent Chats fall
off that list, and detached chats have no fallback title left, so the UI shows the session id.
Opening or refreshing the chat does not repair the title.

## Solution

Persist each Agent Chat's opencode session title on its Agent Chat row. Whenever Agent Chats are
listed or one entry is loaded, fetch the latest titles from opencode's session list and, for the
Agent Chats not present in that list (or present with a blank title), fetch each session's title
individually, concurrently and without a cache. A freshly fetched non-empty title updates the
stored title when it changed. Title resolution prefers the fresh opencode title, then the stored
opencode title, then the existing tmux window and fallback chain, then the session id. Old
detached chats get their titles back on the next fetch, and a stored title survives opencode being
unavailable. No API payload, failure code, config key or UI rendering changes.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a detached Agent Chat to keep showing its opencode session title
   even after it falls out of opencode's recent session list, so that the Agents tab and Agent Chat
   header remain readable.
2. As a ticketbox user, I want the title to be resolved by fetching the opencode session
   individually when it is missing from the opencode session list, so that existing old Agent Chats
   recover without manual action.
3. As a ticketbox user, I want a fetched title to be stored on the Agent Chat, so that the title
   stays visible when opencode is unavailable or the session cannot be fetched.
4. As a ticketbox user, I want a newer opencode title to replace the stored title on the next
   list or entry fetch, so that a session rename shows up in the tile.
5. As a ticketbox user, I want an opencode session with a blank title to be fetched individually,
   so that a title that arrives later is picked up.
6. As a ticketbox user, I want a failed individual session fetch to fall back to the stored title
   or the existing fallback chain instead of failing the list or entry request, so that Agent Chats
   stay usable when opencode is unavailable.
7. As a ticketbox user, I want the Agent Chat list and entry endpoints to keep their JSON shape
   and `sessionName` contract, so that the frontend needs no change.
8. As a ticketbox user, I want the existing resolution order between opencode titles, tmux window
   names, followed remarks and session ids to keep working, with the stored opencode title placed
   above the tmux/fallback chain, so that titles remain meaningful.
9. As a ticketbox user, I want the missing-title fetches to run concurrently, so that listing
   Agent Chats does not slow down linearly with the number of old chats.
10. As a ticketbox user, I want Run, status, unread, Attach, Close Tmux, Remove and Worker behavior
    unchanged, so that this change only fixes title resolution and storage.

## Implementation Decisions

- **Stored title.** The Agent Chat row stores the last known opencode session title in a new
  non-null text column defaulting to empty. It is internal persistence; the Agent Chat entry JSON
  keeps its existing `sessionName` field and shape.
- **Fresh fetch.** Title enrichment for the Agent Chat list and single entry still fetches the
  opencode session list once per enrichment call, then fetches each enriched Agent Chat whose
  session is absent from the list or has a blank/whitespace title individually with the existing
  opencode single-session endpoint, authentication and request timeout. Fetches run concurrently
  with a small bounded worker pool (around 8), never sequentially, and results are not cached.
- **Persist on fetch.** A freshly fetched non-empty trimmed title that differs from the stored
  title is written back to that Agent Chat row during enrichment, before the response is built. A
  failed or empty individual fetch writes nothing. Enrichment never creates a new Agent Chat row.
- **Resolution order.** The resolved `sessionName` prefers: fresh opencode title; stored opencode
  title; the existing running/tmux window name and followed-remark fallbacks; any existing entry
  fallback; finally the session id.
- **Orchestration.** The spawn domain's Agent Chat enrichment owns the fetch, persistence and
  resolution order. The persistence update is keyed by the unique session id and is idempotent; no
  cross-request lock or cache is added, matching existing Agent Chat metadata writes.
- **Attach flow.** No separate title fetch is added to the tmux Attach action; the Attach action's
  existing change notification refreshes Agent Chats through the same enrichment.
- **No public contract change.** No new endpoint, request/response field, failure code, config
  key or frontend logic change.

## Contracts

### Data

| Store | Column | Type | Nullability / default | Intent |
|---|---|---|---|---|
| Agent Chat | stored opencode title (`session_title`) | text/string | not null, default empty string | Last known opencode session title for the unique `session_id`; one Agent Chat row per session id, updated when a fresh title is fetched. |

Cardinality: an Agent Chat is unique per opencode session id; the stored title belongs to that one
row. No duplicate handling is needed beyond the existing unique session id. Schema uses the
existing GORM AutoMigrate convention; no separate schema snapshot exists.

### Interfaces

| Interface | Contract |
|---|---|
| Agent Chat list and entry responses | Unchanged shape; `sessionName` resolves with the new order. |
| opencode session list read | Existing read remains unchanged (recent 100 sessions, desc). |
| opencode single-session read | Reuses the existing read-only single-session endpoint for Agent Chat sessions absent or blank in the list. |
| Failure codes | None added; individual title fetch failures degrade to stored/existing fallback without failing the request. |

### Config

N/A — no configuration key changes.

## Invariants

- A fresh non-empty opencode title always wins over a stored title; a stored title wins over tmux
  window and remark fallbacks; the session id remains the final fallback.
- Listing or loading Agent Chats never fails because of an individual title lookup or title write.
- Enrichment never creates Agent Chat rows and never changes a title to blank.
- Agent Chat entry JSON shape, other fields, statuses, Attach, Close Tmux, Remove and Worker
  behavior stay unchanged.
- The opencode session list request still happens once per enrichment, not once per chat.

## States and failure

Agent Chats have no new state. When the opencode session list is unavailable, resolution uses the
stored title and existing fallbacks as today after the per-session fetches cannot run (or fail).
When a session is missing or blank in the list, its individual fetch resolves the title; failure
keeps the stored title and existing fallbacks. A stored-title write failure is tolerated like the
other best-effort title reads; the response still uses the freshly fetched title when one was
fetched, otherwise the stored title or existing fallback. No retry beyond the next enrichment fetch.

## Boundaries

- opencode: owns Agent Chat session titles and serves both the list and single-session reads; ticketbox only
  reads titles and never renames or modifies opencode sessions. Missing titles are fetched only for
  Agent Chats being enriched, not for every opencode session.
- SQLite: the Agent Chat row is the store for the persisted title; updates are keyed by the unique
  session id and write only a changed non-empty title.
- No cache: every list/entry enrichment reads fresh titles from opencode.

## Testing Decisions

- Tests assert external behavior at existing seams, not private helpers.
- Backend seam: the spawn domain's Agent Chats list and single-entry enrichment against temporary
  SQLite and the existing fake opencode seam. Cases cover: a chat missing from the opencode list
  gets its title from the single-session fetch and shows it; a blank listed title is fetched
  individually; a stored title is updated when the fresh title changes; a fetch failure keeps the
  stored title and existing fallback; resolution priority between fresh title, stored title, tmux
  window name and session id; and no Agent Chat row is created or failed by fetch/write errors.
- Existing fake opencode fixtures gain per-session responses as needed; prior art is the Agent
  Chat row-info, paging and unavailable-opencode tests.
- Web seam: existing Agent Chat list/entry endpoint tests confirm the JSON shape is unchanged.
- Run the repository check script.

## Required Skills

None — `AGENTS.md` already requires `miso`; the lane supplies `tdd` and `code-review`.

## Acceptance Criteria

- [x] An Agent Chat whose session is absent from the opencode session list resolves its title
      from a single-session fetch instead of showing its session id.
- [x] A listed session with a blank title is also fetched individually.
- [x] A freshly fetched title is persisted on the Agent Chat row and updated when it changes.
- [x] Resolution prefers fresh title, then stored title, then existing tmux/remark/fallback chain,
      then session id.
- [x] Missing-title fetches run concurrently without caching, and individual fetch or write
      failures leave the request successful with stored/fallback titles.
- [x] Agent Chat entry JSON shape, API contracts, config and frontend stay unchanged.
- [x] Spawn/web tests cover list, entry, persistence, update and failure cases; the repository
      check script passes.

## Out of Scope

- Reading or renaming tmux window names as title source, or changing tmux window naming.
- Changing opencode's session list limit, API or session rename behavior.
- Frontend changes, new UI fields or header/tile rendering changes.
- Caching title lookups, background title refresh jobs or fetching titles for non-Agent-Chat
  opencode sessions or subagents.

## Further Notes

Ticketbox ticket: `201MB2AK7KKW2NGP844X2VX53EH` (fetch tmux title again on attach). No glossary or
ADR change needed.
