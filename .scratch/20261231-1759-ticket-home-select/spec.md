**Status:** done

## Problem Statement

A Ticketbox user can type any value into a Ticket's Home field. A Ticket whose Home does not match
an active Home Option cannot be worked: Workers and Spawn match a Ticket's Home against active Home
Options, so an arbitrary Home leaves the Ticket stranded and lets Ticket Homes drift from the Home
Option list.

## Solution

A Ticket's Home is chosen from active Home Options instead of typed as free text. The New Ticket
and Edit Ticket dialogs use a searchable combo whose value is set only by picking an active Home
Option suggestion, and the server rejects any create or Home change whose Home is not an exact
active Home Option name. Historical Tickets are not migrated: an old Ticket keeps its stale Home
and remains editable unchanged. With zero active Home Options, the New Ticket dialog opens with an
empty Home combo, a message telling the user to add a Home Option, and Create disabled.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the New Ticket Home field to list active Home Options, so that I pick a Home that Workers and Spawn can resolve.
2. As a Ticketbox user, I want to type a keyword in the New Ticket Home combo to filter active Home Options, so that I can find a Home quickly when the list is long.
3. As a Ticketbox user, I want typing arbitrary text in the Home combo to leave Home invalid and block Create with a field message, so that I cannot create a Ticket with an unlisted Home.
4. As a Ticketbox user, I want typing the exact text of an active Home Option without picking its suggestion to stay invalid, so that Home is always chosen from the offered options.
5. As a Ticketbox user, I want clicking or keyboard-selecting a Home suggestion to set the Home value to the exact Home Option name, so that the saved Ticket matches the Home Option.
6. As a Ticketbox user, I want the Edit Ticket Home field to use the same searchable strict-pick combo, so that editing a Ticket cannot set an arbitrary Home either.
7. As a Ticketbox user, I want an editable Ticket whose Home is still active to open with that Home already selected, so that editing its Title or Description does not require re-picking Home.
8. As a Ticketbox user, I want an old Ticket whose Home is no longer an active Home Option to show its current Home as a selectable option in Edit, so that the Ticket stays editable and Save keeps its old Home unchanged.
9. As a Ticketbox user, I want changing an old Ticket's stale Home to require picking an active Home Option, so that only an unchanged historical Home escapes selection.
10. As a Ticketbox user, I want selecting a Home suggestion in Edit to replace the ticket's Home with that active Home Option's exact name, so that the saved value is canonical.
11. As a Ticketbox user, I want typing again after picking a suggestion to clear the picked value until another suggestion is picked, so that stale picked state never survives edited text.
12. As a Ticketbox user, I want clearing the Home input to leave Home unset and block submit, so that the required Home cannot be blank.
13. As a Ticketbox user, I want server `POST /ticket/create` to reject any Home that is not an active Home Option's exact name with `VALIDATION_FAILED`, so that API clients and agents cannot bypass the UI.
14. As a Ticketbox user, I want server `POST /ticket/update` to reject a changed Home that is not an active Home Option's exact name with `VALIDATION_FAILED`, so that API edits cannot bypass the UI.
15. As a Ticketbox user, I want server `POST /ticket/update` to allow an unchanged existing Home even when that Home is not active, so that historical Tickets remain editable.
16. As a Ticketbox user, I want a Home whose case differs from the active Home Option's name to be rejected, so that stored Ticket Homes match Home Option names exactly.
17. As a Ticketbox user, I want a deleted Home Option's name to be rejected for new Tickets and Home changes, so that deleted Homes cannot be chosen again.
18. As a Ticketbox user, I want no historical Ticket Home rewritten or migrated, so that old records keep their stored value.
19. As a Ticketbox user, I want a follow-up Ticket to prefill Home only when the followed Ticket's Home is an active Home Option, so that a stale follow-up Home leaves Home unset for picking.
20. As a Ticketbox user, I want the Home Option "New Ticket" action to prefill Home when that Home Option is active, so that creating a Ticket from a Home Option keeps its current shortcut.
21. As a Ticketbox user, I want the New Ticket dialog to open with an empty Home combo, the message "Add a Home Option first." and Create disabled when zero active Home Options exist, so that I know where to add one.
22. As a Ticketbox user, I want the Home Option list failing to load to show the existing load-error note and leave Home unset unless already validly prefilled, so that selection never silently succeeds on missing data.
23. As a keyboard user, I want the Home combo to keep its existing focus, arrow, Enter, Escape and blur behavior, with the listbox and option roles, so that picking a Home works without a mouse.
24. As a Ticketbox user, I want the New Ticket combo to show top active Home Options on focus and the Edit combo to search after typing, as today, so that the existing interaction pattern stays familiar.
25. As an agent creating draft Tickets through the API, I want `POST /ticket/create` to require an active Home Option's exact name, so that Tickets I create are workable.
26. As an agent reading the Ticketbox usage instructions, I want them to state that Home must be an exact active Home Option name, so that I do not keep treating Home as free text.
27. As a Ticketbox user, I want Spawn, the Home filter and Home Option list counts and ordering to keep their current behavior, so that this change only affects Ticket Home entry and server validation.
28. As a Ticketbox user, I want the server's Home validation message shown in the dialog form error when a create or update is rejected, so that I see why the save failed.

## Implementation Decisions

- **Ticket domain owns Home validation.** The Ticket domain create and update operations validate Home against active Home Options before writing. The web handlers stay thin and pass the request through unchanged.
- **Exact active name match.** Ticket Home validation looks up an active Home Option whose stored name exactly equals the trimmed submitted Home. This lookup is separate from the existing case-insensitive lookup used by Spawn and other Home Option matching; that behavior stays unchanged.
- **Create vs update rule.** On create, the trimmed Home must equal an active Home Option's exact name. On update, after field shape validation and the existing ticket load and editability checks, the trimmed Home must equal the ticket's current stored Home (unchanged allowed regardless of active status) or an active Home Option's exact name (changed must be active).
- **Validation precedence.** Update keeps the existing order: blank and length validation first, then ticket load and the read-only guard, then the active Home check when Home changed. This preserves existing `VALIDATION_FAILED` and `TICKET_READ_ONLY` outcomes for the fields they already cover.
- **No cross-domain write lock.** Ticket validation reads the active Home Option state without taking the Home Option write lock. A Home Option deletion or rename racing a Ticket write may leave a Ticket whose Home is no longer active; this is the same state as historical data and is allowed because Home Option changes never rewrite Tickets.
- **Package dependency direction.** The Ticket domain validates Home through the Home Option domain's active-name lookup. The Home Option list's ticket-count query is decoupled from importing the Ticket package so the dependency stays one-way from Ticket to Home Option.
- **Frontend strict-pick combo.** New Ticket and Edit Ticket keep the existing suggest request pattern and debounce: New Ticket requests top active Home Options on focus when the keyword is empty; Edit requests suggestions once the keyword is searchable. The combo keeps a committed Home value distinct from input text. Picking a suggestion sets the committed value to the suggestion's exact name and its text in the input. Any input edit clears the committed value until a suggestion is picked again. Clearing the input clears the committed value.
- **Submit uses committed value only.** Submit sends the committed Home value. When no committed value exists, submit is blocked and a field message says "Select a Home Option." The server's rejection message still appears in the existing form error area when a request fails.
- **Prefill rules.** New Ticket prefill from a follow-up Ticket or a Home Option "New Ticket" action sets the committed value only when that Home is an active Home Option's exact name; otherwise Home stays unset. Edit sets the committed value to the Ticket's current Home, active or stale.
- **Edit stale Home option.** When the edited Ticket's current Home is not an active Home Option, the combo includes that current Home as a selectable suggestion entry so the user can keep it or pick it back; active Home Options list as usual. Saving unchanged is accepted by the update rule.
- **Zero active Home Options.** New Ticket stays enabled; opening the dialog shows an empty combo, the message "Add a Home Option first." and Create disabled. Follow-up prefill is naturally unset in this state.
- **Frontend helper seam.** Strict-pick state rules (committed value, input edit clearing, prefill eligibility, edit stale-option inclusion, zero-option state) live as pure frontend logic helpers exported through the existing ticket logic module and are covered by the Node logic tests; DOM wiring in the page stays thin.
- **Agent instructions update.** The agent-facing Ticketbox usage instructions change from describing Home as free text to requiring an exact active Home Option name, pointing at the active Home Option list for candidates.
- **No schema change and no migration.** Ticket Home stays a trimmed string with its existing length limit. Historical Tickets, Home Option deletes and Home Option renames do not rewrite any Ticket Home.

## Contracts

### Data

| Entity | Field | Type | Nullability / default | Rule |
|---|---|---|---|---|
| Ticket | `home` | string | not null, no default | stored trimmed; max 512 runes; new value must equal an active Home Option name exactly |
| Home Option | `name` | string | not null | stored trimmed; active options unique case-insensitively via folded name; exact-case validation matches the stored `name` |

- Card one-to-many: one Home Option name may be referenced by many Tickets; each Ticket holds exactly one Home string.
- Active Home Option means a Home Option row with `deleted=false`; at most one active row matches any folded name, therefore at most one active row matches any exact name.
- No foreign key or stored link between Ticket Home and Home Option; Ticket Home is a string snapshot.

### Interfaces

| Interface | Change |
|---|---|
| `POST /ticket/create` | Existing request and response shape. `home` is trimmed, required, max 512 runes, and must exactly equal the `name` of an active Home Option; otherwise `VALIDATION_FAILED`. Success stores the submitted exact trimmed name. |
| `POST /ticket/update` | Existing request and response shape. `home` is trimmed and required. If it equals the Ticket's current stored `home`, the active Home check is skipped; otherwise it must exactly equal the name of an active Home Option; otherwise `VALIDATION_FAILED`. Existing blank/length, not-found and read-only failures keep their precedence. |
| `GET /home-option/list` | Unchanged response shape, paging, search, ordering and active-only filtering. Frontend combos reuse it. |
| New Ticket and Edit Ticket dialogs | Existing request payload shapes unchanged; Home control becomes searchable strict-pick combo with committed value; client blocks submit with "Select a Home Option." when no committed value; zero active Home Options shows "Add a Home Option first." and disables Create. |

### Config

N/A — no new or changed configuration keys; existing paging, debounce and Home Option list settings apply.

## Invariants

- Every Ticket created through the server has a Home equal to an active Home Option's exact name at creation time.
- A Ticket's Home can change to a new value only when that value is an active Home Option's exact name.
- An unchanged Ticket Home is always accepted on update, including a historical Home that is not active.
- Ticket Home and Home Option changes never rewrite each other; no migration runs.
- Spawn's case-insensitive Home matching, the Home filter, Ticket search and Home Option list counts and ordering keep their current contracts.
- Ticket Home is trimmed and limited to the existing maximum length.

## States and failure

- **Frontend combo:** unset (no committed Home) → invalid typed (no committed Home, input has text) or picked (committed Home equals a suggestion name). Picking from unset or invalid enters picked. Editing input leaves picked; clearing input leaves unset. Prefill sets picked only for active New Ticket sources or the edited Ticket's current Home.
- **Zero active Home Options:** New Ticket dialog opens in unset state with the add-first message and Create disabled; Edit of a stale Ticket still includes its current Home entry so it can save unchanged.
- **Server failures:** invalid Home on create or changed Home on update returns `VALIDATION_FAILED` and writes nothing. Update on an unchanged stale Home succeeds. Existing `TICKET_READ_ONLY` and ticket-not-found behavior is unchanged.
- **Home Option list load failure:** the combo shows the existing load-error note, leaves selection unset unless already validly prefilled, and submit stays blocked without a committed Home.
- **Retry boundary:** none; a failed submit may be retried after the user picks a valid suggestion or corrects the server error.

## Boundaries

- **Home Option domain:** owns active Home Option names and uniqueness. Ticket domain reads active Home Option by exact name; it does not write Home Option rows. Home Option delete/rename does not cascade to Tickets.
- **Ticket domain:** owns Ticket create/update persistence and Home validation. The server is the enforcement boundary for API callers; the frontend is a selection aid.
- **Frontend:** reads active Home Options from the existing list endpoint; no new endpoint or cached option copy. It degrades to the existing load-error note when the endpoint fails.
- **External systems:** none.

## Testing Decisions

- Tests cover observable behavior at domain, API and frontend-logic seams; they avoid asserting internal helper structure or DOM wiring details.
- **Ticket domain seam (real temporary SQLite):** create accepts an exact active Home Option name; create rejects an unknown Home, a deleted Home Option's name, and a differently cased name with `VALIDATION_FAILED` and writes nothing; update rejects changing Home to unknown, deleted or differently cased names; update accepts an unchanged stale Home even when no active option matches; update accepts changing Home to an exact active option name; update accepts unchanged active Home. Prior art: existing ticket domain create and update tests.
- **Home Option lookup seam (real temporary SQLite):** the exact active-name lookup finds an active exact name, ignores surrounding whitespace after trim, misses a differently cased name and misses a deleted option. Prior art: existing Home Option lookup tests.
- **Frontend logic seam (Node logic tests):** strict-pick helpers cover pick setting committed value, any input edit clearing it, submit blocked without committed value, prefill accepted only for active exact Home on New Ticket, prefill stale follow-up left unset, edit including stale current Home as selectable, edit active current Home valid, and zero active Home Options blocking state. Prior art: existing home autocomplete tests in the frontend logic test file.
- **Ticketbox API handler tests:** create and update handler paths surface `VALIDATION_FAILED` for invalid Home and preserve existing failure behavior. Prior art: existing web handler tests.
- **Frontend verification (manual against isolated data):** check New Ticket strict pick and arbitrary-text block, zero-Home-Options message and disabled Create, Edit stale Home included and unchanged save, active prefill and follow-up stale prefill. Follow the repo's frontend verification notes rather than adding a browser suite.
- **Full gate:** run the repo's full check script in the integration worktree before merge.

## Required Skills

None — `AGENTS.md` already requires `miso` for this repo.

## Acceptance Criteria

- [x] New Ticket Home control is a searchable strict-pick combo over active Home Options; arbitrary typed text invalidates Home and blocks Create with "Select a Home Option."
- [x] Edit Ticket Home control uses the same strict-pick rules; active current Home opens selected; stale current Home appears selectable and Save unchanged succeeds.
- [x] New Ticket prefill from follow-up or Home Option action applies only when the source Home is an active Home Option's exact name; stale follow-up leaves Home unset.
- [x] With zero active Home Options, New Ticket opens with empty combo, "Add a Home Option first." and Create disabled.
- [x] `POST /ticket/create` rejects unknown, deleted and wrong-case Home with `VALIDATION_FAILED`, and accepts an exact active Home Option name.
- [x] `POST /ticket/update` rejects a changed Home that is unknown, deleted or wrong-case with `VALIDATION_FAILED`, allows an unchanged stale Home, and allows an exact active Home Option name.
- [x] Historical Ticket Homes are not migrated or rewritten; Spawn, Home filter and Home Option list contracts stay unchanged.
- [x] Agent-facing Ticketbox usage instructions require an exact active Home Option name for ticket creation.
- [x] Domain, handler and frontend logic tests cover the rules and pass; the repo's full check script is green in the integration worktree.
- [x] Frontend behavior verified against isolated data per the repo's frontend verification notes.
- [x] Spec committed at its record home before implementation; ticketless close-out ticks criteria and sets status done when the work is merged.

## Out of Scope

- Migrating, normalizing or rewriting historical Tickets or their Homes.
- Cascading Home Option rename/delete to Tickets.
- Creating Home Options from the New Ticket or Edit Ticket dialogs.
- Changing the Home filter, Ticket search, Spawn matching, Home Option list counts, ordering or paging.
- Changing Ticket fields other than Home input handling.

## Further Notes

Capture the existing test suites that create Tickets directly with arbitrary Homes; they need active Home Options seeded or the create/update rule applied to their setup. The change must not weaken those tests' other assertions.
