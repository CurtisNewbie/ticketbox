**Status:** done

## Problem Statement

Agent Chat supports Commands — a message whose leading token starts with `/` invokes `/compact`
Compaction or an OpenCode command — but the composer gives no hint of which Commands exist. The
user must remember command names from the OpenCode TUI or type them blind, and a typo or unknown
name only fails after sending with `AGENT_COMMAND_NOT_FOUND`. The OpenCode TUI offers slash-command
autocomplete, and Agent Chat should offer the same kind of help without leaving the chat.

## Solution

Show a slash-command suggestion menu in the Agent Chat composer. While the trimmed composer is a
leading `/` command token with no whitespace, an overlay above the composer lists executable
Commands filtered by case-insensitive prefix on the command name; whitespace starts arguments and
closes the menu. Suggestions show `/name` only, and selecting one replaces the typed command token
with `/name ` without sending, leaving the user to add arguments and press Enter.

The list comes from a new ticketbox endpoint that reads OpenCode's registered commands for the
Agent Chat session's location and merges ticketbox's local `/compact` Command, so only Commands
Agent Chat can execute are offered. The frontend fetches that list once when an Agent Chat opens,
keeps it for that open, and ignores stale responses from another session. Loading failures, an
empty list, or no prefix matches keep the menu hidden without explanatory copy.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user in an Agent Chat, I want typing `/` in the composer to show the Commands
   available in that Chat, so that I can discover and choose a Command without remembering its
   name.
2. As a ticketbox user, I want to keep typing after `/` and have the list narrow by case-insensitive
   name prefix, so that I can reach a Command in a few keystrokes.
3. As a ticketbox user, I want the suggestion list to offer only Commands Agent Chat can execute —
   ticketbox's `/compact` plus the OpenCode Commands registered for my session's location — so that
   I am not offered a TUI-only Command that would fail on send.
4. As a ticketbox user, I want `/compact` suggested even though OpenCode's command list does not
   contain it, so that the Compaction Command is as discoverable as any other Command.
5. As a ticketbox user, I want suggestions from different locations not to mix, so that seeing my
   project's Commands matches what my Agent Chat session can actually run.
6. As a ticketbox user, I want each suggestion row to show only `/name`, so that the menu stays
   compact and scannable.
7. As a ticketbox user, I want a suggestion list to open above the composer without moving the
   composer or messages, so that choosing a Command does not shift the chat layout.
8. As a ticketbox user, I want to move the highlight with Up and Down and wrap around the list, so
   that keyboard selection works from either end.
9. As a ticketbox user, I want Enter or Tab to accept the highlighted Command while the menu is
   open, so that I can complete the Command from the keyboard.
10. As a ticketbox user, I want selecting a Command to insert `/name ` into the composer and keep
    focus there, so that I can add arguments and only send when I press Enter again.
11. As a ticketbox user, I want selecting a Command never to send the message by itself, so that
    `/compact` or an argument-taking Command does not run accidentally.
12. As a ticketbox user, I want Enter to keep sending the message when the menu is closed, so that
    ordinary chat behavior is unchanged.
13. As a ticketbox user, I want Shift+Enter to keep inserting a newline and IME composition not to
    be interrupted, so that existing composer editing behavior is preserved.
14. As a ticketbox user, I want typing a space after the Command name to close the menu so that the
    arguments area stays clear, and I want the menu to reopen when I edit back into the command
    token.
15. As a ticketbox user, I want Escape to close the menu without changing my text, so that I can
    dismiss suggestions and keep typing.
16. As a ticketbox user, I want clicking or tapping a suggestion to accept it as it does with the
    keyboard, so that the menu works with a mouse and on a phone.
17. As a mobile browser user, I want the suggestion overlay to fit the full-screen Agent Chat dialog
    above the composer and stay scrollable with many Commands, so that the menu is usable on a
    small screen.
18. As a macOS Ticketbox app user, I want the same autocomplete behavior in the embedded frontend,
    so that Agent Chat behaves the same in the app and the browser.
19. As a ticketbox user, I want the menu to appear when the trimmed composer starts with `/` and no
    whitespace follows the command token, so that leading spaces do not hide it and text after a
    space does not trigger it.
20. As a ticketbox user, I want the menu to stay hidden when loading fails, the list is empty, or no
    Command matches my prefix, so that the composer shows no noise or dead controls.
21. As a ticketbox user, I want the command list fetched once when an Agent Chat opens rather than on
    every keystroke or menu open, so that typing feels immediate and does not spam requests.
22. As a ticketbox user, I want switching to another Agent Chat, closing the Chat, or a send in
    flight to clear the menu and ignore a late response from the previous session, so that another
    session's Commands never appear in the current Chat.
23. As a ticketbox user, I want the composer disabled or unavailable states to keep the menu closed,
    so that suggestions cannot be selected when the composer cannot send.
24. As a ticketbox user, I want Command autocomplete to change nothing about how `/compact` and
    OpenCode commands are sent, so that existing slash command routing and errors stay as they are.
25. As a ticketbox user using a screen reader, I want the composer and suggestion list exposed as a
    combobox and listbox with active descendant tracking, so that the overlaid list is announced
    and navigable.
26. As a ticketbox user, I want the menu to close when the composer loses focus, so that a stale
    list never floats over another dialog or control.
27. As a ticketbox user, I want an Agent Chat whose OpenCode session cannot be read to fail its
    command-list call cleanly and show no menu, so that the composer still works for normal
    messages.
28. As a ticketbox maintainer, I want the new endpoint documented and covered by Go tests through
    the HTTP handler with a fake OpenCode service, so that the contract and location-scoped query
    are pinned.
29. As a ticketbox maintainer, I want the frontend trigger, filtering, navigation and selection
    pinned by logic and embedded-script tests, so that a later composer change cannot regress
    autocomplete.
30. As a ticketbox maintainer, I want no schema, configuration or persisted state change, so that
    the feature remains a read-only view of OpenCode commands plus the local `/compact` Command.

## Implementation Decisions

- A **Command** is a leading `/` message in Agent Chat, optionally followed by arguments; `/compact`
  is the ticketbox local Compaction Command and other names are OpenCode Commands. The glossary
  gains a **Command** term (recorded during the grill, without implementation detail).
- A new read-only ticketbox endpoint `GET /ticket/agent-chats/commands` takes a `sessionId` query
  parameter. The backend validates the session the way Agent Chat history does (trimmed non-blank id,
  then existing Agent Chat observation semantics), resolves the OpenCode session's location, reads
  OpenCode's registered commands for that location, merges ticketbox's local `compact` Command,
  deduplicates by name, and sorts by name (case-insensitive, deterministic tie-break) before
  responding.
- OpenCode command discovery uses OpenCode v2's session read to obtain the session location
  directory and its command-list route scoped by `location[directory]` when the directory is
  non-empty; when the directory is empty the command-list query carries no location parameter. Both
  calls use the existing OpenCode service endpoint/password discovery, existing Basic Auth, and the
  existing OpenCode request timeout. No new configuration key or service-discovery mechanism is
  added.
- The merged command list always contains `compact` exactly once, even when OpenCode does not list
  it; an OpenCode entry with the same name does not duplicate it and ticketbox's local `compact`
  definition wins for that name. Commands with blank names from OpenCode are ignored. `description`
  is carried through when OpenCode supplies it, may be absent or empty, and is not rendered by the
  frontend.
- The endpoint fails as a whole when the session is unknown, the OpenCode service is unavailable or
  rejects authentication, the OpenCode session is not found, or either OpenCode read fails or
  returns malformed/missing data. There is no partial response showing only `/compact` on upstream
  failure.
- The embedded frontend adds an Agent Chat command autocomplete overlay above the composer, modeled
  on the existing Home autocomplete interaction and accessibility patterns but anchored upward
  because the composer is the bottom row of the dialog (and the dialog is full-screen on narrow
  screens). It is opaque, scrollable, capped to about 10 visible rows, and does not move the
  composer or messages.
- Trigger rule: compute the composer value with leading whitespace ignored; the menu is eligible
  when the remaining text starts with `/` and the text from that `/` to the end of the value
  contains no whitespace (including trailing whitespace). Exactly `/` has an empty query and shows
  all commands. Any whitespace after `/` — including a trailing space — closes the menu. Deleting
  back to an eligible command token reopens it. The rule is value-based, not cursor-based.
- Filtering: match the query against command names with case-insensitive prefix semantics; an empty
  query matches every command. Rows show only `/name` (leading slash plus command name), in the
  order returned by the server. Hidden when no commands loaded, loading failed, or no command
  matches.
- Loading: when a valid Agent Chat opens, the frontend makes one command-list request for that
  session, stores the successful command list for that dialog open, and refetches on the next open.
  While loading or on failure the menu stays hidden (no loading row and no error note). Responses
  carry a session/open identity guard so a late response from an earlier session or a closed chat
  is discarded; switching sessions or closing the dialog clears the stored list and closes the menu.
- Selection: choosing a suggestion replaces the leading command token with `/name ` (dropping
  ignored leading whitespace), closes the menu, keeps focus in the composer, and never sends. The
  text can then be edited or sent with a normal Enter once the menu is closed.
- Keyboard/pointer behavior while the menu is open with visible suggestions: the first matching
  suggestion is active as soon as the menu opens or the filter changes; ArrowDown/ArrowUp move the
  active option with wrap-around; Enter or Tab accepts the active option and never sends while the
  menu is visible; Escape closes the menu without changing text; click or touch tap accepts via the
  same selection path; blur closes the menu without selecting. IME composition events are ignored
  for navigation/acceptance and keep existing composer behavior. With the menu closed or hidden,
  the existing composer key behavior remains unchanged: plain Enter sends, Shift+Enter inserts a
  newline, Ctrl/Meta/Alt+Enter and IME composition are ignored as today.
- Selection and navigation prevent the browser's default composer action for the handled key and
  avoid the delayed-blur click race the existing Home autocomplete already solves (pointer press on
  an option keeps composer focus before click/tap selection).
- Accessibility: composer carries combobox semantics (`aria-autocomplete="list"`,
  `aria-expanded`, `aria-controls`, `aria-activedescendant`) and the menu is a listbox with option
  rows and `aria-selected`; highlight scrolls the active option into view. The existing input
  attribute checks continue to pass.
- The existing slash-command send routing is untouched: `/compact` with no arguments still uses the
  Compaction route; other `/name args` still goes to OpenCode's session command route; plain text
  still prompts. The new endpoint and UI only suggest executable Commands.
- The new endpoint is registered and its generated route registration and API documentation are
  refreshed with the repo's existing API generation flow in the same change.

## Contracts

### Data

No persisted data, database table, column, schema or stored preference is added or changed. The
command list is an ephemeral, per-request snapshot read from OpenCode and merged in code; it is
never stored. Cardinality: a response snapshot contains at most one entry per command name;
uniqueness is enforced by the merge, not by storage. Session validation follows the existing Agent
Chat observation semantics and creates no new kind of record. No data shape is addressed by
multiple rows.

### Interfaces

| Interface | Request | Response | Failure codes |
|---|---|---|---|
| `GET /ticket/agent-chats/commands` | Query `sessionId` (string; trimmed, must be non-blank) | `{sessionId: string, commands: [{name: string, description?: string}]}`; `sessionId` is the trimmed id; `commands` is always an array, sorted by name case-insensitively with a deterministic tie-break, unique by name, always includes `compact` once; `name` has no leading `/`; `description` is present only when supplied by OpenCode (including a present empty string) | `VALIDATION_FAILED` (blank session id), `AGENT_CHAT_NOT_FOUND` (session not observed/present), `AGENT_SERVICE_UNAVAILABLE` (service file missing, unreachable, or auth rejected), `AGENT_SESSION_NOT_FOUND` (OpenCode session read 404), `AGENT_CHAT_FAILED` (non-200 or malformed/missing data from OpenCode session read or command-list read) |

The endpoint's OpenCode reads use the existing credential auth as user `opencode`, timeout per
request as already defined for OpenCode reads, and no retry: one session read to resolve location,
then one command-list read scoped to that location directory (trimmed) when non-empty.

### Config

| Key | Type | Domain | Default | Owner | Effect |
|---|---|---|---|---|---|
| None | — | — | — | — | No new configuration keys, limits, feature flags or defaults are introduced. Existing OpenCode endpoint discovery, credentials and request timeout apply unchanged. |

## Invariants

- The suggestion menu is open only while the composer value, ignoring leading whitespace, starts
  with `/` and contains no whitespace from that `/` onward; any whitespace after `/` closes it.
- Only executable Commands appear: ticketbox's `/compact` plus OpenCode's registered commands for
  the current Agent Chat session's location; TUI-only client commands never appear; names are
  unique and ordered by name.
- Rows show `/name` only; filtering is case-insensitive prefix matching on the name, with an empty
  query matching all commands, preserving server order.
- Choosing a suggestion replaces the leading command token with `/name `, closes the menu, keeps
  focus in the composer, and never sends a message.
- While the menu is open with suggestions, the first match is the active highlight on open or
  filter change, Up/Down wrap the highlight, Enter/Tab accepts the active suggestion and never
  sends while the menu is visible, Escape closes without text change, click/tap accepts, and blur
  closes without selecting. With the menu closed or hidden, existing composer key behavior is
  unchanged.
- The command list is fetched once per valid Agent Chat open and kept for that open; a late response
  from another session or a closed chat never populates the current composer; the list and menu are
  cleared on session switch or close.
- Loading, failure, empty list, and no match never show a row, note, hint, or error text; the menu
  stays hidden.
- Menu markup and CSS keep the overlay above the composer, opaque, scrollable and capped around 10
  rows without changing composer or message layout.
- The backend endpoint returns either a complete merged list or a coded error; it never partially
  returns `/compact` after an upstream failure, and never writes command data.
- Existing `/compact` and OpenCode command send behavior and errors stay unchanged.
- The endpoint route registration and API documentation match the handler contract and pass the
  repository API drift check.

## States and Failure

- **Closed** (initial, after open before load, after load failure, after empty result, after no
  match, after Escape/blur/selection/send/session switch): menu hidden, no suggestions shown.
- **Loading** (request in flight on Agent Chat open): menu hidden; on success commands are stored and
  the next composer input evaluates eligibility; on failure no commands are stored and the menu
  stays hidden for that open; the next Agent Chat open retries.
- **Open** (eligible token, loaded commands non-empty, at least one prefix match): listbox visible
  with rows `/name`; the first matching row is active when the menu opens and is reset to the first
  match whenever the query changes; Up/Down move the active row; Enter/Tab accepts the active row
  and never sends while the menu is visible; click/tap selects that row.
- **Input changes**: moving from an eligible token to whitespace-containing text, deleting the
  leading `/`, or changing query re-evaluates immediately; no network request fires on input.
- **Send / disabled states**: when the composer is disabled (history unavailable, error, sending)
  the menu stays closed and cannot select; a successful or failed send does not open it; the send
  flow keeps the current text-on-failure and clear-on-success behavior.
- **Session switch/close**: command list, in-flight request identity, active index and menu visibility
  are cleared; stale responses are discarded.
- **Backend failures**: blank session → `VALIDATION_FAILED`; session not observed → 
  `AGENT_CHAT_NOT_FOUND`; missing/unreachable/unauthorized OpenCode → `AGENT_SERVICE_UNAVAILABLE`;
  OpenCode session 404 → `AGENT_SESSION_NOT_FOUND`; any other non-200 or malformed/missing-data
  response from either OpenCode read → `AGENT_CHAT_FAILED`. The frontend treats every failure as
  "no menu" and does not retry within the open.

## Boundaries

- **OpenCode service (read-only)**: ticketbox reads the session's location with OpenCode's session
  get route and reads commands with OpenCode's command list route scoped by the session location
  directory. Auth is the existing service file credentials; timeout is the existing OpenCode
  request timeout; no writes, no caching, no retries. When OpenCode is down, unauthorized, missing
  the session, or returns bad data, the endpoint returns a coded error and the UI shows no menu;
  normal chat send/history errors remain separate.
- **Ticketbox backend ↔ embedded frontend**: frontend issues one read request per valid Agent Chat
  open, tolerates absence/failure by hiding the menu, never sends command-list data back, and has
  no server-side command cache. The backend owns the executable set, ordering, deduplication and
  location scoping; the frontend owns trigger/filter/selection interaction.
- **Ticketbox database**: no new storage; existing Agent Chat observation/attachment validation is
  reused to decide whether the session is a known Agent Chat.
- **Agent Chat send path**: unchanged; it remains the authority for parsing `/name args` and routing
  `/compact` versus OpenCode commands, and continues to report its existing errors.

## Testing Decisions

- Tests verify observable behavior, not private implementation details: backend HTTP responses,
  upstream OpenCode requests and error codes; frontend filter/trigger/key results, executed
  autocomplete wiring with fake DOM, and structural markup/CSS assertions.
- **Backend seam (Go HTTP handler)**: exercise `GET /ticket/agent-chats/commands` through the miso
  gin router with a temporary SQLite database and a fake OpenCode server installed through the
  HOME OpenCode service discovery file (prior art: Agent Chat send endpoint tests). Pin: trimmed session handling; Basic
  Auth on both upstream reads; session location directory passed as `location[directory]` query;
  merged `/compact` plus fake registered commands deduplicated and sorted; descriptions carried
  through when present, including a supplied empty string; empty OpenCode command array still returns `/compact`; failure mapping for
  blank session, unknown Agent Chat, missing service, session 404, upstream non-200 and malformed
  JSON; generated route registration/API documentation drift check.
- **Frontend logic seam (Node test of shared logic)**: test command-token eligibility (leading
  whitespace, exact `/`, no whitespace, trailing/embedded whitespace closes, deletion reopens,
  ordinary text), case-insensitive prefix filtering (empty query, no match, preserved order,
  malformed list), key actions (first match active on open/filter change, ArrowDown/Up wrap,
  Tab/Enter accept and never send while menu visible, Escape close, IME ignored, modifiers not
  treated as accept), and selection text (`/name ` replacement).
  Prior art: Home autocomplete logic tests and existing Agent Chat composer key/text tests.
- **Frontend embedded seam (Node VM with fake DOM)**: execute the real embedded Agent Chat
  autocomplete operations and open flow (prior art: existing Agent Chat open/send harness and Home
  autocomplete structural tests). Pin: fetch occurs once on open and refetches on next open; stale
  response from an earlier session is discarded; menu opens/closes from input; rows show `/name`
  only with ARIA combobox/listbox/option attributes and active descendant; click/tap and keyboard
  selection insert `/name `, keep focus, do not send; send/disabled/session-switch/close clears
  menu; failure/empty/no-match keeps menu hidden with no text; overlay CSS/markup sits above the
  composer, is opaque, scrollable and capped around 10 rows.
- Existing frontend tests for composer sending, Shift+Enter, IME, input attributes, embedded JS
  syntax, Home autocomplete and repository checks continue to pass; no test seam is added for browser
  pixel rendering.
- Regression tests must fail red before implementation and fail again if the endpoint or trigger/
  selection behavior is reverted.

## Required Skills

None — `AGENTS.md` already requires `miso` for this repo; frontend work uses the existing embedded
frontend check/test suite.

## Acceptance Criteria

- [x] `GET /ticket/agent-chats/commands` returns the executable Command list for a valid Agent Chat:
  `/compact` plus OpenCode's commands for that session's location, unique, sorted, with trimmed
  session id, descriptions passed through when present, and correct error codes for blank session,
  unknown Agent Chat, unavailable service, session 404 and malformed/upstream failures.
- [x] The endpoint's generated route registration and API documentation are updated and pass the
  existing API drift check; no schema, configuration or persisted command data is added.
- [x] Opening an Agent Chat fetches the Command list once for that session, keeps it for the open,
  refetches on the next open, ignores stale responses, and clears it on session switch or close.
- [x] The suggestion overlay opens above the composer on all Agent Chat surfaces when the trimmed
  composer is a leading `/` command token with no whitespace, closes on whitespace/argument entry,
  slash deletion, Escape, blur, send/disabled state, selection or session switch, and shows no
  row/hint/error when loading fails, the list is empty or no prefix matches.
- [x] Rows show `/name` only, filter case-insensitively by name prefix (empty query shows all,
  preserving order), and expose combobox/listbox ARIA with active descendant tracking; the first
  match is active when the menu opens or the query changes.
- [x] Up/Down wrap the highlight, Enter/Tab accepts the highlighted suggestion while the menu is
  visible and never sends while the menu is open, Escape closes, click/tap accepts, selection
  inserts `/name ` with focus kept and no auto-send; with the menu closed or hidden existing Enter
  send, Shift+Enter newline and IME behavior are unchanged.
- [x] The overlay is opaque, scrollable, capped to about 10 rows and does not shift composer or
  messages on desktop, mobile-width layouts and the macOS app's embedded frontend.
- [x] Backend handler tests, frontend logic tests, embedded-script VM tests and all existing
  repository checks pass, with new tests failing if the behavior is reverted.

## Out of Scope

- Showing command descriptions, argument hints, placeholders, aliases, categories or source labels
  in suggestion rows.
- Fuzzy or substring matching; cursor-position-based token detection; command history or recently
  used ordering.
- TUI-only client Commands (`/new`, `/help`, `/exit`, model/session pickers) and any change to
  slash-command parsing, routing, `/compact` behavior or OpenCode command execution.
- Changes to OpenCode service discovery, credentials, timeouts, retries, caching or error codes
  beyond using the existing ones.
- Changes to Home autocomplete, other dialogs, Agent Chat message rendering, unread/status logic or
  composer reset behavior.
- Database schema, configuration keys, API payload persistence or storing command lists.
- Browser visual/focus verification beyond the agreed automated seams.

## Further Notes

- Glossary: a **Command** entry was added to the repo glossary during the grill — a leading
  `/name` message in Agent Chat optionally with arguments, invoking the ticketbox `/compact`
  Compaction command or an OpenCode registered command, avoiding "Slash command" and "action".
- Facts verified during recon: the running OpenCode v2 service exposes `GET /api/command` with
  `location[directory]` returning `{data: [{name, description?}]}`; it does not include `compact`;
  `GET /api/session/{id}` returns the session's `location.directory`; ticketbox already treats `/compact`
  specially and forwards other `/name args` to OpenCode's session command route. The shipped
  `GET /ticket/agent-chats/messages` validations and error codes are the precedent followed by the
  new endpoint.
- New tickets: 01 backend endpoint, then 02 frontend autocomplete UI (blocked by 01).
