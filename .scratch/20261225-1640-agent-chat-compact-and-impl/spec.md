**Status:** done

## Problem Statement

When an Agent Chat's newest idle assistant message asks the user to run `/compact`, the Suggested
Replies row offers `/compact` and `impl without compact`, but not the common next step of
compacting and then immediately telling the agent to implement. The user must send `/compact`, wait,
then type and send `impl` separately. In addition, clicking a suggestion currently puts the
suggestion text in the composer while the send is in flight, and the `/compact` suggestion still
sends any staged Agent Chat Images, which makes `/compact` arrive as a plain prompt instead of a
Compaction command.

## Solution

Add a `compact and impl` suggestion chip beside `/compact` and `impl without compact`. Clicking it
sends `/compact` as a text-only Compaction command, then sends `impl` as a text-only normal prompt
so opencode queues it and delivers it after the Compaction completes. Suggestion clicks send
immediately without requiring Enter, and no suggestion click puts its text in the composer while it
is in flight. The existing `/compact` chip also ignores staged Agent Chat Images so it always
triggers a Compaction. Failed chip sends put the failed step's text back in the composer so it can
be retried.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user whose newest idle assistant message asks me to run `/compact`, I want a
   `compact and impl` suggestion chip beside `/compact` and `impl without compact`, so that I can
   compact and request implementation in one click.
2. As an Agent Chat user clicking `compact and impl`, I want the chat to send `/compact` first and
   then send `impl` after `/compact` is accepted, so that the Compaction command is admitted before
   the follow-up implementation prompt.
3. As an Agent Chat user clicking `compact and impl`, I want the `impl` message sent as a normal
   prompt so opencode queues it as a Queued Message while compaction runs and delivers it after
   compaction, so that I do not need to wait and send it manually.
4. As an Agent Chat user clicking `compact and impl`, I want the `impl` prompt to use the normal
   prompt send semantics, including an optimistic Queued Message bubble and client message id, so
   that the queued follow-up is visible immediately and reconciles normally.
5. As an Agent Chat user clicking `compact and impl`, I want it to work even when Agent Chat Images
   are staged, so that compaction still triggers and the staged images remain in the composer
   untouched.
6. As an Agent Chat user clicking the existing `/compact` chip, I want it to send `/compact` without
   any staged Agent Chat Images, so that it always triggers a Compaction instead of a plain prompt.
7. As an Agent Chat user clicking the existing `/compact` chip with staged images, I want the staged
   images cleared only when the send succeeds, so that a failed send does not discard my attachments.
8. As an Agent Chat user clicking any suggestion chip, I want the send to start immediately without
   pressing Enter and without the chip text appearing in the composer while in flight, so that the
   composer stays visually empty and the click feels like a one-step action.
9. As an Agent Chat user whose suggestion send fails, I want the failed suggestion text restored to
   the composer and the existing error row to show the error, so that I can retry it.
10. As an Agent Chat user clicking `compact and impl`, I want a failed `/compact` to stop the action
    and restore `/compact` to the composer without sending `impl`, so that the two-step action never
    queues implementation when compaction was not accepted.
11. As an Agent Chat user clicking `compact and impl`, I want a successful `/compact` followed by a
    failed `impl` to show the error and restore `impl` to the composer while leaving the sent
    `/compact` in place, so that only the failed step is retried.
12. As an Agent Chat user clicking any suggestion chip, I want repeated clicks and typing to stay
    blocked while any suggestion send is in flight, so that no duplicate or interleaved requests are
    sent.
13. As an Agent Chat user with attached or detached idle chats, I want the same suggestion gating as
    other completions, so that `compact and impl` appears only when suggestions appear today.
14. As an Agent Chat user, I want all other suggestion categories (`confirm spec`, `merge`,
    `impl without compact`) and their order and click behavior preserved, so that the new option and
    composer behavior do not regress existing suggestions.
15. As an Agent Chat user, I want the `/compact` slash command and Command autocomplete unchanged,
    so that manually typing `/compact` keeps working as before.
16. As a ticketbox developer, I want this to remain a frontend-only change using existing endpoints,
    so that no backend API, database schema or configuration changes are needed.
17. As an Agent Chat user whose assistant message asks me to approve merging or squashing using an
    inflected word such as `merging`, I want the `merge` suggestion chip, so that phrasing variants
    of a handover approval still offer the reply.

## Implementation Decisions

- The compact-request completion category now produces exactly these completions in order:
  `/compact`, `compact and impl`, `impl without compact`. Other categories, other matching rules,
  deduplication and category order are unchanged; the merge/squash wording exception is recorded
  below.
- Suggestions are derived and rendered in the frontend as today; the new chip uses the existing
  Suggested Replies row and its gating (open idle chat, newest visible message is a non-form
  assistant message matching the compact pattern, composer shown and enabled, command listbox
  closed).
- Clicking a suggestion chip sends immediately and does not put the suggestion text in the composer
  while in flight. All suggestion chips share this behavior; the composer stays visually empty during
  every chip send.
- The `/compact` chip sends a text-only `/compact` command: the request must omit Agent Chat Images
  (`imageIds` empty) even when images are staged. On success, staged Agent Chat Images are cleared
  and the composer stays empty. On failure, staged images remain and `/compact` is restored to the
  composer.
- The `compact and impl` chip runs a two-step frontend sequence owned by the Agent Chat send flow:
  1. validate composer availability and not already sending;
  2. send a text-only `/compact` command with no `imageIds` and no client `messageId`;
  3. if that fails, show the error and restore `/compact` to the composer, stopping before step 4;
  4. after `/compact` succeeds, send `impl` as a normal prompt with no `imageIds` and the normal
     client `messageId`/optimistic queued bubble semantics;
  5. if the `impl` send fails, show the error and restore `impl` to the composer; the `/compact`
     send stays accepted;
  6. on both successes, leave the composer empty and staged images untouched.
- `compact and impl` ignores staged Agent Chat Images for both steps and leaves them staged on
  success or failure; its `/compact` step never carries images.
- Other suggestion chips keep their existing send content and staged-image behavior on success (staged
  images are cleared on success); on failure they restore their exact suggestion text and keep
  staged images staged, and they no longer prefill the composer while in flight.
- While any suggestion chip send or the two-step sequence is in flight, composer availability and
  sending guards prevent duplicate clicks and concurrent types; the chip row hides through the
  existing completion lifecycle and recomputes after the transcript refreshes.
- No backend, API, persistence, configuration or opencode contract changes are made; the frontend
  only calls the existing Agent Chat message send endpoint once for `/compact` and once for `impl`.
- The handover/merge approval category also matches inflected merge and squash words
  (`merge`, `merges`, `merged`, `merging`, `squash`, `squashes`, `squashed`, `squashing`) beside
  `approve` or `approval`, so `Reply to approve merging into main.` offers `merge`. A standalone
  merge or squash word without approval still offers no completion.

## Testing Decisions

- Good tests verify observable behavior at public seams and fail if the behavior reverts; they must
  not assert private helper structure or internal call ordering beyond the required HTTP request
  contract.
- **Seam 1 — shared frontend logic**: verify the compact-request completion list is
  [`/compact`, `compact and impl`, `impl without compact`] for the observed message variants, and
  that existing other categories, ordering, case/markdown handling and deduplication remain
  unchanged; cover merge/squash inflected approval wording (`Reply to approve merging into main.`,
  `Approve squashing into main`, `Approve the merged changes`) and standalone merge/squash without
  approval. Catches a missing, mislabeled or misordered chip; misses DOM wiring and request bodies.
  Prior art: existing `agentChatMessageCompletions` logic tests.
- **Seam 2 — embedded Agent Chat DOM/HTTP lifecycle harness**: with a fake `postJson`/page load,
  verify chip click sends immediately without filling the composer and without needing Enter;
  `compact and impl` posts `/ticket/agent-chats/messages` twice in order with `/compact` then `impl`,
  both without `imageIds`, the second with a `msg_` message id; the first request's body matches the
  text-only Compaction command; no second request and `/compact` restored in composer when the first
  fails; `impl` restored in composer when the second fails after a successful first; composer stays
  empty while in flight and repeated clicks do not double-send; staged images remain untouched for
  `compact and impl`; the `/compact` chip sends text-only and clears staged images only on success;
  existing chips keep their send bodies and restore their text on failure. Catches wiring, request
  bodies, failure handling and composer behavior; misses actual rendered layout. Prior art: existing
  Agent Chat completion lifecycle and DOM harness tests.
- No browser check is required: this changes suggestion behavior and requests, not layout or CSS;
  the existing DOM/lifecycle harness settles it. Open a browser check only if implementation finds a
  rendering issue the harness cannot show, after asking the user.

## Required Skills

- `miso` — required by the repository's `AGENTS.md`; load before working in the repo.

## Acceptance Criteria

- [x] The compact-request Suggested Replies row shows `/compact`, `compact and impl`,
      `impl without compact` in that order.
- [x] Clicking `compact and impl` sends `/compact` text-only and then, after that succeeds, sends
      `impl` as a normal text-only prompt; no images are sent with either request.
- [x] Clicking `compact and impl` works with staged Agent Chat Images and leaves them staged on
      success or failure.
- [x] Clicking `compact and impl` shows the error and restores `/compact` to the composer when the
      first send fails, without sending `impl`; it restores `impl` when only the second send fails.
- [x] All suggestion chips send immediately on click without requiring Enter and keep the composer
      visually empty while in flight; on failure each restores the failed suggestion text.
- [x] The existing `/compact` chip ignores staged images so it always triggers a Compaction, clears
      staged images on success, and keeps them on failure.
- [x] Other suggestion categories and slash-command behavior are unchanged, except merge/squash
      approval wording now also matches inflected forms (`merging`, `merged`, `merges`, `squashing`,
      `squashed`, `squashes`) and standalone merge/squash words without approval still show none.
- [x] Shared logic tests, embedded lifecycle/DOM tests and the repository check script pass.
- [x] No backend API, database schema or configuration changes are made.

## Out of Scope

- Backend endpoints, API contracts, database schema, configuration or opencode API changes.
- Queuing or compacting atomically in a single backend request.
- Changing the compact-command matching pattern, gating, suggestion row styling or command
  autocomplete.
- Changing `impl without compact`, `confirm spec` or `merge` suggestion text or send semantics
  beyond the shared in-flight composer and failure-restore behavior.
- Cancelling or reordering queued messages, or changing queued-message rendering.
- Auto-sending manually typed text, or changing the existing send error mechanism.

## Further Notes

- This changes shipped behavior of the Agent Chat message-autocomplete suggestions and the
  `/compact` suggestion; the shipped specs stay as reviewed and this spec is their change record.
- `impl` is sent as a normal prompt after `/compact` is accepted; opencode accepts it into the
  session inbox while compaction runs and delivers it after compaction, matching the existing
  Queued Message behavior. Ticketbox does not wait for compaction completion before sending `impl`.
- User asked during handover to include the merge/squash approval wording fix in this branch after
  observing that `Reply to approve merging into main.` showed no suggestion.

## Contracts

### Data

N/A — no database table, column, stored record or response payload shape changes. Existing Agent
Chat message send requests reuse `sessionId`, `text`, `imageIds` and optional `messageId`.

### Interfaces

Existing `POST /ticket/agent-chats/messages` is called:

| Step | `text` | `imageIds` | `messageId` | Failure |
|---|---|---|---|---|
| `compact and impl` step 1, and `/compact` chip | `/compact` | omitted/empty even when images are staged | omitted | existing send error mapping; stop and restore `/compact` |
| `compact and impl` step 2 | `impl` | omitted/empty | normal client `msg_...` id | existing send error mapping; restore `impl` |
| Other suggestion chips | exact suggestion text | existing staged images behavior | normal prompt semantics for plain text | existing send error mapping; restore suggestion text |

No new request fields, endpoints, response fields or failure codes are introduced. Existing
failure codes and error-row display for Agent Chat sends are unchanged.

### Config

N/A — no configuration key is added or changed.

## Invariants

- The compact-request completions always appear in order `/compact`, `compact and impl`,
  `impl without compact`.
- Suggestion clicks never display the suggestion text in the composer while a send is in flight.
- A `compact and impl` action never sends `impl` unless the preceding `/compact` request succeeded.
- Both `compact and impl` requests are text-only; staged Agent Chat Images are never attached to
  them and stay staged.
- The `/compact` chip always sends `/compact` text-only and clears staged images only after success.
- No suggestion chip creates duplicate concurrent sends while in flight.
- On failure, the failed step's exact text is restored to the composer without discarding staged
  images from a failed step.

## States and failure

A suggestion action is idle, in flight, succeeded or failed. While in flight the sending guard blocks
duplicate clicks and sends, the chip row hides through the existing completion lifecycle, and the
composer remains visually empty. A successful send leaves the composer empty and follows the
existing transcript refresh path.

For `compact and impl`, the failure sequence is fixed: a `/compact` failure stops before `impl` and
restores `/compact`; an `impl` failure after `/compact` success restores `impl` and leaves the
accepted `/compact` in place. For single-step chips, a failure restores the chip text. Errors use the
existing Agent Chat send error display and retry path; there is no automatic retry. The
`/compact` chip clears staged images only on success; staged images survive failure and survive
`compact and impl` in all outcomes.

## Boundaries

- **opencode session API** — owned externally. Ticketbox sends `/compact` through the existing
  Compaction command route and sends `impl` through the existing normal prompt route; opencode owns
  inbox queuing, ordering and delivery after compaction. No new opencode call, write mode or
  idempotency key is introduced.
- **Ticketbox frontend Agent Chat** — owns completion generation, suggestion click orchestration
  (including the two-step sequence), composer presentation, error restoration and staged-image
  handling. No cache or lock is added: the existing `sending` state guards concurrent suggestion
  clicks and requests, and transcript state comes from the existing refresh path.
