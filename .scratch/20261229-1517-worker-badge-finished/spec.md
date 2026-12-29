**Status:** done

## Problem Statement

An Agent Chat created by a Worker keeps showing the bright purple Worker badge after its Worker
Session is marked finished. The finished state already carries the gray tone class, but the badge's
purple colour is hardcoded, so the badge ignores the tone and still looks active.

## Solution

The Worker badge follows the Worker Session state tone, like other session pills: Active shows the
blue working tone, Finishing shows the amber waiting tone, and Finished shows the gray tone. This
applies wherever the Worker badge appears — the Agents list row and the Agent Chat header. The
label stays "Worker" and the tooltip keeps naming the state.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticket box owner, I want a finished Worker Agent Chat's Worker badge to turn gray, so that I
   can tell finished worker chats apart from active ones at a glance.
2. As a ticket box owner, I want an active Worker Agent Chat's badge to use the working tone, so that
   it matches the other session state pills.
3. As a ticket box owner, I want a finishing Worker Agent Chat's badge to use the waiting tone, so
   that the badge reflects the Worker Session state consistently.
4. As a ticket box owner, I want the badge styling to be the same in the Agents list and the Agent
   Chat header, so that the state reads the same in both places.
5. As a ticket box owner, I want the badge label and tooltip unchanged, so that the marker still
   says "Worker" and names the state on hover.

## Implementation Decisions

- The Worker marker view already assigns a tone from the Worker Session state: active → working,
  finish_requested → waiting, finished → gray, unknown → gray. No change to that mapping or to the
  label/tooltip words.
- The Worker badge takes its background, text colour and border from the session tone CSS
  variables rather than the hardcoded purple tokens, so the existing tone class on the badge
  controls its colour. No new CSS variables or tones are added.
- Both the Agents list marker and the Agent Chat header marker use the same badge class and tone
  class, so both surfaces change together.
- No backend, API, Worker Session state or persistence change.

## Testing Decisions

- Tests check observable output: the badge CSS rule reads session tone variables instead of purple
  tokens, and rendered Worker badges for active, finish_requested, finished and unknown states carry
  the matching tone classes with the label and tooltip unchanged.
- Existing embedded frontend tests in `scripts/frontend-test.js` are the seam; the badge CSS and
  Worker marker assertions there are extended/updated. Red evidence is quoted before the fix, then
  the same suite passes.

## Required Skills

- `miso` — per repo AGENTS.md
- `tdd`, `code-review` — build loop

## Contracts

### Data

N/A — not settled (no data shape change).

### Interfaces

N/A — not settled (no API change).

### Config

N/A — not settled (no config change).

## Invariants

- Every Worker badge keeps the label `Worker` and a tooltip of `Worker · <state label>` (or
  `Worker` when the state is empty).
- A finished or unknown Worker Session state always renders in the gray tone; never purple, blue or
  amber.

## States and failure

Worker Session states are active, finish_requested and finished, mapped to working, waiting and
gray tones respectively; an unknown or empty state falls back to gray. No failure path changes; the
badge is presentation only.

## Boundaries

N/A — not settled (frontend-only presentation change, no external system touched).

## Acceptance Criteria

- [x] The Worker badge background, text colour and border come from the session tone variables, not hardcoded purple.
- [x] Active worker chats render the badge with the working tone; finish_requested with the waiting tone; finished with the gray tone.
- [x] The Agents list row and the Agent Chat header show the same badge tone for the same Worker Session state.
- [x] Badge label and tooltip remain unchanged.
- [x] `scripts/frontend-test.js` covers the badge CSS tokens and all Worker Session state tones and passes; `./scripts/check.sh` passes.

## Out of Scope

- Worker Session state machine, finish API and backend derivation of workerState.
- Other badges (subagent, status pills) and their styling.
- Changing the Worker label or tooltip wording.

## Further Notes

Ticket 201MB09QC54HE499MZRQCTS3D7F. Changes shipped Agent Chat Worker marker behaviour from the
home-workers feature; the shipped spec stays untouched.
