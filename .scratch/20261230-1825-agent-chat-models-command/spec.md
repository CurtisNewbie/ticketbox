**Status:** done

## Problem Statement

Agent Chat has no way to switch the opencode model for a session from the ticketbox UI. The user has
to leave the chat for the opencode TUI, where `/models` opens a searchable model list and switches
the session's model. Changing model from inside Agent Chat is not possible today: `/models` is not a
known command, and the chat neither lists models nor updates the session model.

## Solution

In an opened Agent Chat, sending the text-only `/models` Command opens an in-chat **Model Picker**
card above the composer. The card lists the available opencode models grouped by provider, with a
search field that starts with the command's arguments and marks the session's current model. The
user filters the list, chooses a model, and the picker switches the opencode session's model for
later turns and closes. Cancelling closes the picker without changing the model. The composer is
hidden while the picker is open and returns focused when it closes. `/models` is offered by the
composer's Command autocomplete.

The Model Picker works only in an existing Agent Chat. `/models` with attachments stays a plain
prompt, and `/models` before a ticketless New Chat's first message stays ordinary first-message
text.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user in an Agent Chat, I want to send `/models` and see the available models, so
   that I can change the model without leaving for the opencode TUI.
2. As a ticketbox user, I want the model list grouped by provider, so that I can find a model under
   its provider quickly.
3. As a ticketbox user, I want `/models <text>` to open the picker already filtered by `<text>`, so
   that I can jump straight to a model I already know.
4. As a ticketbox user, I want to search models by model name, model id, provider name or provider
   id, so that any recognisable part of the model is enough to narrow the list.
5. As a ticketbox user, I want the session's current model marked in the list, so that I can see
   which model the chat uses now.
6. As a ticketbox user, I want choosing a model to switch this chat's opencode session model and
   close the picker, so that my later turns use the chosen model.
7. As a ticketbox user, I want cancelling with the Cancel button or Escape to close the picker
   without changing the model or the transcript, so that opening the list is safe.
8. As a ticketbox user, I want no model message or card left in the transcript, so that changing
   model does not add conversation noise.
9. As a ticketbox user, I want the composer hidden while the picker is open and focused again when
   it closes, so that there is only one active input.
10. As a ticketbox user, I want keyboard navigation in the picker (Arrow Up/Down, Enter, Escape), so
    that I can switch models from the keyboard.
11. As a ticketbox user, I want clicking or tapping a model row to switch to it, so that the picker
    works with a mouse and on a phone.
12. As a ticketbox user, I want a switch failure to keep the picker open with an error and its
    controls usable again, so that I can retry or cancel without losing the list.
13. As a ticketbox user, I want `/models` in the Command autocomplete, so that the command is
    discoverable like `/compact` and opencode commands.
14. As a ticketbox user, I want `/models` carrying Agent Chat Images to remain a plain prompt, so
    that the existing attachment rule stays consistent.
15. As a ticketbox user, I want `/models` before a ticketless New Chat's first message to remain
    ordinary first-message text, so that New Chat behavior is unchanged.
16. As a ticketbox user, I want deprecated models and opencode `-nano` models left out of the list,
    matching the opencode TUI's usable model set, so that I do not pick an unusable model.
17. As a ticketbox user, I want an empty model catalog to show "No models available." and a search
    with no matches to show "No matching models.", so that an empty picker explains itself.
18. As a ticketbox user with an active revert, I want `/models` and a model switch not to commit the
    revert, so that changing model leaves revert state untouched.
19. As a remote-access ticketbox user, I want the same `/models` flow in Agent Chat from the remote
    client, so that model switching is not desktop-only.
20. As a ticketbox maintainer, I want the new endpoints and behavior covered through the existing Go
    HTTP and OpenCode fake seams, so that the contract and failure mapping stay pinned.
21. As a ticketbox maintainer, I want the picker logic and embedded frontend wiring covered by the
    Node frontend test seam, so that filtering, selection, cancellation and stale-session guards
    cannot regress.
22. As a ticketbox maintainer, I want no database, schema, configuration or persisted preference
    change, so that opencode remains the only owner of session model state.
23. As a ticketbox maintainer, I want route registration and API documentation regenerated, so that
    the generated API drift check stays green.

## Implementation Decisions

- A **Model Picker** is opened by the local `/models` Command through the existing send-message
  endpoint. The send response gains an optional `modelPicker` object; no transcript message, command
  message row or prompt is created, and no agent turn is started.
- `/models` arguments are trimmed and become the picker's initial search query. The command name is
  matched as an exact local command token like the existing `compact`, `undo` and `redo` commands;
  any text after the first whitespace is the query.
- A message carrying any Agent Chat Image follows the existing rule and is sent as a plain prompt
  even when its leading token is `/`; `/models` then does not open the picker. Ticketless New Chat
  first messages keep their existing prompt path and never open the picker.
- `/models` is handled before active-revert commit logic: opening the picker and switching a model
  do not commit, stage, clear or otherwise change an active revert. They do not change tmux
  windows, session status, unread state or message history. Sending `/models` follows the existing
  Command send completion and consumes the composer text and its draft like `/compact`, `/undo`
  and `/redo`; cancelling or choosing in the picker changes no draft.
- The Model Picker payload comes from opencode reads scoped to the Agent Chat session's location
  directory, using the existing service discovery, Basic Auth and request timeout: read the session
  for its location directory and current model, read the available model catalog, and read the
  active provider list for provider display names. When the location directory is blank the location
  query parameter is omitted, as for the existing command list read.
- The catalog uses only the models opencode returns from its model-list route. Models with status
  `deprecated` are excluded. Models whose provider id is `opencode` and whose model id contains
  `-nano` are excluded, mirroring the opencode TUI's unusable selection. No additional filtering by
  cost, capabilities, favorites or recents is done.
- Display order is deterministic and TUI-like: providers with at least one remaining model are
  ordered with `opencode` first, then by provider display name case-insensitively with provider id as
  tie-break; within a provider, models keep the model-list route's order. Provider display name is
  the provider's name when present and non-blank, otherwise its provider id. A model display name
  falls back to its model id when blank.
- The current model marker uses the model ref reported by the opencode session read (`providerId`
  and `modelId`); when the session reports no model, no current marker is sent and no row is marked.
  Model variants are not sent, shown, marked or selected.
- Searching in the picker is client-local over the returned list; no request fires per keystroke. It
  matches case-insensitively as a substring of model name, model id, provider display name or
  provider id, preserves server display order, and a blank query (empty or whitespace-only)
  matches all models.
- The picker is an in-chat card rendered above the Agent Chat composer, inside the Agent Chat dialog.
  Its fixed copy is: title `Change model`; search placeholder `Search models`; current row marker
  `Current`; Cancel button `Cancel`; empty catalog message `No models available.`; no-filter-match
  message `No matching models.`. Provider headings show the provider display name. Model rows show
  the model display name.
- Opening the picker hides the composer, focuses the search input with the initial query applied,
  and highlights the first matching row as the active row when one exists. Arrow Down/Up move the
  active row with wrap-around; Enter chooses the active row; Escape cancels; typing changes the
  filter and resets the active row to the first match; click or tap on a row chooses it; click on
  Cancel cancels. Selecting a row disables the picker controls until the switch request settles.
- Choosing a model sends the selected `providerId` and `modelId` to the new model-switch endpoint.
  On success the picker closes, the composer is shown again and focused, and nothing is appended to
  the transcript. On failure the picker stays open, shows the error inside the card, re-enables its
  controls and keeps the current marker and list as they were.
- Cancelling closes the picker, shows and focuses the composer again, sends no switch request and
  changes nothing in the transcript or model.
- Picker state is per open Agent Chat: switching to another chat, closing the Agent Chat or losing
  the chat identity clears the picker and ignores a late response or switch result from the previous
  chat. A snapshot reload while the picker is open keeps the picker open with its loaded list.
- The model-switch endpoint validates trimmed non-blank session id, provider id and model id, then
  finds the known Agent Chat and calls opencode's session model-switch route with a model ref holding
  the provider id and model id and no variant. Opencode applies the model to subsequent provider
  turns; ticketbox stores nothing. Opencode's no-op for an identical model is left to opencode.
- The local Command list gains `models` and continues to merge ticketbox local commands with
  opencode commands using the existing local-wins deduplication and case-insensitive sort. Local
  commands keep no description. The existing command-list endpoint documentation is updated to name
  all four local commands.
- Glossary entries for **Command** and **Model Picker** are updated; no ADR is needed because the
  approach follows the existing Agent Chat local-command and OpenCode boundary patterns.

## Contracts

### Data

No database table, column, index, migration or persisted preference is added or changed. The picker
payload is an ephemeral per-response snapshot derived from opencode; ticketbox stores no model list,
model choice, favorite, recent model or current-model field. Cardinality: one picker payload per
`/models` send response, zero or one `current` ref in it, zero or many model options ordered as
specified; each option is a distinct `(providerId, modelId)` pair as returned by the opencode catalog.

Payload shapes:

`modelPicker` on the send-message response (omitted on every other send):

| Field | Type | Nullability | Meaning |
|---|---|---|---|
| `query` | string | required, may be empty | trimmed command arguments used as the initial search |
| `current` | object | optional (omitted when opencode reports no model) | `{providerId: string, modelId: string}`, both non-empty |
| `models` | array | required, never null, may be empty | model options in display order |

Each `models[]` entry:

| Field | Type | Nullability | Meaning |
|---|---|---|---|
| `providerId` | string | required, non-empty | provider id from opencode |
| `providerName` | string | required, non-empty | provider display name, falling back to `providerId` |
| `modelId` | string | required, non-empty | model id from opencode |
| `name` | string | required, non-empty | model display name, falling back to `modelId` |

### Interfaces

- `POST /ticket/agent-chats/messages` keeps its request and response shape and adds optional
  `modelPicker` to the response data for a text-only `/models` send. Existing `/undo`, `/redo`,
  `/compact`, OpenCode command, prompt and image-send responses are unchanged and omit
  `modelPicker`.

- `POST /ticket/agent-chats/model` switches one Agent Chat session's model.

| Request field | Type | Rule |
|---|---|---|
| `sessionId` | string | trimmed, non-blank |
| `providerId` | string | trimmed, non-blank |
| `modelId` | string | trimmed, non-blank |

| Response field | Type | Meaning |
|---|---|---|
| `sessionId` | string | trimmed session id |
| `providerId` | string | trimmed provider id |
| `modelId` | string | trimmed model id |

- `GET /ticket/agent-chats/commands` returns `models` among the local commands in addition to
  `compact`, `redo` and `undo`, with the existing response shape and ordering.

Failure codes:

| Operation | Failure | Code |
|---|---|---|
| `/models` send | blank session id or invalid message text | `VALIDATION_FAILED` |
| `/models` send | Agent Chat not observed | `AGENT_CHAT_NOT_FOUND` |
| `/models` send | service file missing, unreachable or auth rejected | `AGENT_SERVICE_UNAVAILABLE` |
| `/models` send | opencode session not found | `AGENT_SESSION_NOT_FOUND` |
| `/models` send | location not found | existing location-not-found code and recovery flow |
| `/models` send | model list or provider list non-200, malformed or missing data | `AGENT_SEND_FAILED` |
| model switch | blank trimmed field | `VALIDATION_FAILED` |
| model switch | Agent Chat not observed | `AGENT_CHAT_NOT_FOUND` |
| model switch | service file missing, unreachable or auth rejected | `AGENT_SERVICE_UNAVAILABLE` |
| model switch | opencode session not found | `AGENT_SESSION_NOT_FOUND` |
| model switch | non-204 or malformed switch response | `AGENT_CHAT_FAILED` |

### Config

N/A — no new configuration key, limit, feature flag or default is introduced. Existing OpenCode
endpoint discovery, credentials and request timeout apply unchanged.

## Invariants

- `/models` opens the Model Picker only for an existing Agent Chat and a text-only message with the
  exact local command token `models`. Messages with images remain plain prompts, and New Chat first
  messages remain first-message text.
- Sending `/models` or switching a model never appends a transcript message or command message,
  never prompts the agent, never changes tmux, status, unread state or an active revert; the send
  consumes the composer text and draft like other Command sends, and choosing or cancelling in the
  picker changes no draft.
- The picker never stores model state in ticketbox; opencode owns the session's model and the
  catalog. The current marker reflects only the opencode session read at picker-open time.
- The catalog excludes deprecated models and opencode `-nano` models, orders providers with
  `opencode` first then by display name, preserves model-list order within a provider, and always
  returns arrays (never null) and non-empty provider/model names and ids.
- The picker's visible order is the server order; filtering only removes rows and never reorders
  them. Empty catalog and no-match states show their fixed messages.
- While the picker is open the composer is hidden; closing by selection, Cancel or Escape restores
  and focuses the composer. Only one picker can be open per Agent Chat.
- Picker state never leaks across Agent Chat sessions; late responses from a previous chat or a
  closed chat are discarded.
- The model switch forwards exactly the selected provider id and model id with no variant; no
  client-side or server-side allow-list rechecks the model against the catalog.
- Local command autocomplete stays unique by name and sorted, and now includes `models`.
- Existing `/compact`, `/undo`, `/redo`, OpenCode command, prompt, image send, revert and form
  behavior stays unchanged.
- Generated route registration and API documentation match the handlers and pass the repository API
  drift check.

## States and failure

- **Picker closed** (initial, after selection success, after Cancel/Escape, after session switch or
  close): card hidden, composer visible, no pending switch identity.
- **Picker open** (response to `/models` has `modelPicker`): card visible above the composer,
  composer hidden, search input focused and filled with `query`, active row is the first match when
  any; controls enabled.
- **No catalog / no match**: card stays open; list shows `No models available.` when the server list
  is empty, or `No matching models.` when filtering removes every row; active row is none; Enter
  does nothing; Cancel and Escape still close.
- **Switching**: after choosing a row, controls disable, the switch request is in flight; success
  closes the picker and restores the composer, failure keeps the picker open with the error in the
  card and controls enabled.
- **Stale response**: a `/models` send result or switch result that arrives after the chat changed
  or closed is discarded.
- **OpenCode failures** map as in the failure-code table. The picker never opens when the `/models`
  send fails; the existing send error path keeps the composer text and shows the error. No retries
  are added.
- **OpenCode boundaries**: ticketbox reads the session, model catalog and provider list, and writes
  one session model switch for a chosen model; no local cache, no local storage, no background
  refresh.

## Boundaries

- **OpenCode service**: owns the available catalog, provider names, session current model and
  session model switching. Ticketbox reads session, model-list and provider-list routes with the
  existing service credentials and timeout, scoped by the session location directory, and writes
  one model-switch request per user choice. When opencode is down, rejects auth, lacks the session
  or returns malformed data, the send or switch fails with the mapped code and no partial picker is
  shown; existing chat/send behavior otherwise stays as today.
- **Ticketbox backend**: owns session validation, catalog filtering/ordering, current marker,
  command-list inclusion, picker payload projection and switch forwarding. It reads the existing
  Agent Chat observation path and writes nothing to ticketbox storage. No lock, transaction, cache or
  invalidation is involved; each `/models` send reads opencode fresh, and each selection switches
  opencode directly.
- **Embedded frontend**: owns the picker card, search/filter, keyboard and pointer interaction,
  composer hide/restore, pending/error states and stale-session guards. It sends no request per
  keystroke and never sends model catalog data back to the server; only a chosen model ref is sent
  to the switch endpoint.
- **Database / configuration**: untouched.

## Testing Decisions

- Tests pin observable behavior at existing seams, not private helper internals.
- **Go OpenCode boundary seam** (existing Agent Chat domain tests with a fake opencode HTTP server
  and temporary SQLite; prior art: Agent Chat command-list and send tests): `/models` with empty and
  non-empty arguments returns the picker payload with trimmed query, filtered and ordered models,
  provider-name fallback, current ref presence/absence and non-null empty arrays; upstream requests
  carry Basic Auth and the session location directory query; `/models` never prompts, runs a
  command, switches model or records a command message; `/models` with images remains a prompt;
  `/models` leaves an active revert untouched; a `/models` upstream failure maps to the pinned error
  code; model switch calls opencode's session model-switch route with `{model: {id, providerID}}`,
  Basic Auth and no variant, and maps validation, unknown chat, unavailable, session-not-found and
  non-204 failures.
- **Go HTTP handler seam** (existing web tests through the miso gin router with temporary SQLite and
  fake opencode service file; prior art: Agent Chat commands and revert tests): `POST
  /ticket/agent-chats/messages` returns `modelPicker` only for `/models`; `GET
  /ticket/agent-chats/commands` includes `models`; `POST /ticket/agent-chats/model` returns the
  trimmed ids on success and the pinned validation and failure codes; generated route registration
  and API documentation drift check runs in the final gate.
- **Frontend logic seam** (existing Node test file exercising exported ticket-logic helpers):
  picker payload normalization ignoring malformed shapes; filtering by model name, model id,
  provider name and provider id case-insensitively, preserving order and handling empty queries;
  switch request payload trimming; row paging/key predicate behavior for Arrow keys, Enter and
  Escape; command autocomplete data includes `models`.
- **Embedded frontend seam** (existing Node VM/DOM contract tests of the actual embedded script and
  markup/CSS assertions): `/models` send opens the picker card above the composer with prefill,
  hides and later restores/focuses the composer, renders provider headings, rows and current marker,
  filters while typing, supports click and keyboard selection, posts the switch payload, closes on
  success, keeps the card open with error on failure, cancels on Cancel/Escape, shows the empty and
  no-match messages, ignores stale session responses and clears picker state on session switch or
  close; `/models` with images and New Chat first message do not open it; markup and CSS keep the
  card above the composer and scrollable on narrow screens. Existing input-attribute and status-tone
  checks stay green.
- **Final gate**: focused Go and Node suites during implementation, then `./scripts/check.sh` at the
  settled state. No browser automation is required.

## Required Skills

- `miso` — per `AGENTS.md`, for handler annotations, route registration and OpenCode/domain
  conventions.
- `tdd` — implementation loop at the confirmed seams.
- `code-review` — review loop before handover.

## Acceptance Criteria

- [x] In an opened Agent Chat, sending text-only `/models` returns and displays the Model Picker card
      above the composer, hides the composer, focuses the search input, and appends no transcript
      message or agent prompt.
- [x] `/models <text>` opens the picker with `<text>` trimmed in the search field and the list
      filtered by it.
- [x] The picker lists only enabled non-deprecated models from opencode, excludes opencode `-nano`
      models, groups providers with `opencode` first then by provider name, preserves upstream model
      order within a provider, shows provider headings and model names, falls back to ids for blank
      names, and marks the session's current model when reported.
- [x] Typing filters case-insensitively over model name/id and provider name/id without reordering;
      empty catalog shows `No models available.` and no matches show `No matching models.`.
- [x] Choosing a model calls `POST /ticket/agent-chats/model` with trimmed `sessionId`, `providerId`
      and `modelId`, disables controls while pending, closes the picker and restores/focuses the
      composer on success, and keeps it open with the error inside the card on failure.
- [x] Cancel and Escape close the picker without a switch request or transcript change and restore/
      focus the composer.
- [x] Arrow Up/Down navigation with wrap, Enter selection, click/tap selection and search typing work
      in the picker; switching chats or closing the chat clears picker state and discards stale
      results.
- [x] `/models` appears in Command autocomplete, follows the local-command merge and sort rules, and
      existing commands stay unchanged.
- [x] `/models` with Agent Chat Images remains a plain prompt; `/models` as a New Chat first message
      remains ordinary first-message text; opening the picker or switching model leaves an active
      revert untouched.
- [x] Failure codes and upstream requests match the contracts; no data, schema, config or persisted
      preference changes are introduced; generated API files are refreshed and `./scripts/check.sh`
      passes.
- [x] Tests at the agreed Go domain, Go HTTP and Node frontend seams cover the behavior, fail before
      implementation and pass after it.

## Out of Scope

- Ticketless New Chat or other pre-session model selection, and setting models for Spawn, Worker or
  first-message session creation.
- Model variants, favorites, recents, free/paid labels, disabled rows, or provider connection and
  configuration changes.
- A persistent current-model label in the Agent Chat header/footer, a transcript record of model
  changes, or persisted last-model preferences.
- Other opencode TUI commands such as `/agents`, `/mcps` or `/variants`.
- Caching the model catalog or changing opencode service discovery/timeouts.

## Further Notes

- Opencode's model-list route is location-scoped and returns the available catalog; its provider
  list supplies display names. Its session model-switch route returns no content on success and
  applies the model to subsequent provider turns.
- The implementation follows the existing Agent Chat local-command pattern (`/undo`, `/redo`,
  `/compact`) and the existing location-recovery handling for Agent Chat opencode reads.
