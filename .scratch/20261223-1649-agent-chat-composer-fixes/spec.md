**Status:** done

## Problem Statement

Two Agent Chat composer behaviours diverge from what the user expects:

1. Inserting an image into an Agent Chat message does not behave like inserting one into a ticket
   description. The composer shows the filename under each staged thumbnail and inserts no token
   into the message text, so the user cannot see or reference an image as `[image1]`, `[image2]`,
   and so on.
2. While an opencode question tool is waiting on a Question Form, the user can type in the Agent
   Chat message box and press Enter, but the message does not appear in the chat or reach the
   agent until the Question Form is handled. Sending a message at that point makes it vanish into
   opencode's invisible inbox, and dismissing the form can drop it.

## Solution

Agent Chat image insertion matches ticket description image insertion:

- Adding an image by picker, paste, or drag and drop inserts an `[imageN]` Image Placeholder into
  the message text at the captured caret/selection and labels the staged thumbnail with the same
  placeholder instead of its filename.
- Removing a staged image removes its placeholder and renumbers later placeholders, using the same
  rules as ticket descriptions. The placeholder text is sent to opencode as part of the message.
- On a failed send, the non-image text is kept, image placeholders are stripped, and staged images
  are cleared, so no orphan `[imageN]` token remains.

While any pending Question Form exists for an Agent Chat, the composer is blocked: the message
textarea and image controls are disabled, Enter and paste/drop do nothing, and an inline hint above
the composer says `Answer or dismiss the pending question to send a message.` Any typed draft text
stays in place and the composer re-enables when the form is answered or dismissed.

The two ticketbox tickets — "agent chat missing the [Image1] label?" and "not able to send for
question tool" — are covered together by this one change.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want inserting an image into an Agent Chat message to insert `[image1]`
   at my caret, so that I can reference the image in the message like I do in a ticket description.
2. As a ticketbox user, I want several images to get `[image1]`, `[image2]`, ... labels in upload
   order, so that the message and thumbnails agree on each image's label.
3. As a ticketbox user, I want each staged Agent Chat thumbnail labelled `[image1]` instead of its
   filename, so that I can match it to its placeholder in the message.
4. As a ticketbox user, I want removing a staged Agent Chat image to remove its placeholder and
   renumber the remaining placeholders, so that the text still matches the staged images.
5. As a ticketbox user, I want pasted and dropped images to follow the same placeholder insertion
   as picked images, so that all three input paths behave the same.
6. As a ticketbox user, I want my image placeholder text sent to the opencode agent with the
   attached images, so that the agent sees the labelled text alongside the files.
7. As a ticketbox user, I want an image-only Agent Chat message to carry `[image1]` as its text and
   show `[image1]` in history, so that image-only messages stay visible in the transcript.
8. As a ticketbox user, I want an existing Agent Chat message that opencode stored with images and
   empty text to keep showing `Images sent` in history, so that older chats stay readable.
9. As a ticketbox user, I want a failed Agent Chat send to keep my non-image text without stale
   `[imageN]` tokens and clear the staged images, so that I can retry text without resending images.
10. As a ticketbox user, I want a successful send, closing the chat, or switching chats to clear
    staged images and placeholder text as before, so that old images never leak into another message.
11. As a ticketbox user, I want image upload limits, preview, upload error handling, and the
    unbound-image cleanup to keep working unchanged, so that adding placeholders does not regress
    image handling.
12. As a ticketbox user, I want the Agent Chat composer disabled while a pending Question Form
    exists, so that I cannot send a message that opencode would silently queue or lose.
13. As a ticketbox user, I want an inline hint above the composer telling me to answer or dismiss
    the pending question, so that I understand why I cannot send.
14. As a ticketbox user, I want the hint hidden when no Question Form is pending, so that the
    composer stays uncluttered during normal chat.
15. As a ticketbox user, I want my already-typed draft text preserved while the Question Form is
    pending and after it settles, so that I do not lose what I was writing.
16. As a ticketbox user, I want the Add Images control, file input, paste/drop, and staged-image
    removal disabled while the Question Form is pending, so that no image action starts during the
    blocked state.
17. As a ticketbox user, I want the composer to re-enable as soon as the pending Question Form is
    answered, dismissed, or otherwise settles, so that I can send right away.
18. As a ticketbox user, I want a pending Question Form from a descendant session to block the
    Agent Chat composer too, so that no message is accepted while any question in the chat is open.
19. As a ticketbox user, I want existing composer blocking for unavailable chats and an in-flight
    send to keep working, so that the pending-question block adds to those rules without replacing
    them.
20. As a ticketbox user, I want the Agent Chat textarea, image controls, staged-image removal, and
    Enter, Ctrl+C, paste/drop blocked while an image upload is pending, so that edits cannot
    invalidate captured placeholder offsets; the composer re-enables once uploads settle.

## Implementation Decisions

- **Placeholder mode for Agent Chat images.** The Agent Chat image flow uses the existing ticket
  description placeholder mode instead of the comment/filename mode: upload completion inserts an
  Image Placeholder at the captured caret/selection, staged thumbnails are labelled with Image
  Placeholders, and removal removes the placeholder and renumbers later ones. Placeholder text is
  `[image1]`, `[image2]`, ... in lowercase with the image's 1-based staged order.
- **Selection and spacing.** Insertion and renumbering reuse the existing Image Placeholder
  helpers: tokens are separated by a single space, inserted at the captured selection, and focus
  returns to the composer as today. Pasted, dropped, and picked images share this path.
- **Message content.** Agent Chat send keeps the request shape unchanged; the message text now
  contains any Image Placeholder tokens from the composer. An image-only message therefore sends
  text `[image1]` (or `[image1] [image2]`, ...) with its ordered images, and history shows that
  text rather than `Images sent`. The existing history mapping of empty text plus images to
  `Images sent` stays for older or API-sent image-only messages.
- **Failed send cleanup.** When an Agent Chat send fails, the composer keeps the message text with
  every Image Placeholder token stripped and clears all staged images, preserving the existing
  failed-send rule except that placeholder tokens do not survive. The error message behaviour stays
  unchanged.
- **Pending-question composer block.** The Agent Chat composer is disabled whenever the snapshot's
  pending Question Form list is non-empty, including forms owned by descendant sessions. The same
  state blocks Enter-to-send, Ctrl+C clearing, image picking, paste/drop, and staged-image removal.
  The existing blocking for unavailable history, unavailable chat, and an in-flight send stays.
- **Inline hint.** A muted inline hint sits above the Agent Chat message textarea inside the
  composer area. It is visible only while a pending Question Form exists and contains exactly:
  `Answer or dismiss the pending question to send a message.` It hides when the pending list
  becomes empty.
- **Draft preservation.** Typing is disabled while the pending-question block is active, but the
  textarea value is not cleared. Loading the snapshot, settling a form, or refreshing pending forms
  re-enables the controls without touching any draft text.
- **Pending-upload edit block.** While any Agent Chat image upload is pending, the message
  textarea, Add Images control, file input, and staged-image removal are disabled, and Enter,
  Ctrl+C, paste/drop, and image actions do nothing. The block reuses `imageEditingEligible` with
  the composer-disabled state and pending upload count, stays separate from the pending-question
  block, and re-enables the controls when uploads settle. Ctrl+C clearing is blocked too while an
  upload is pending so captured insertion offsets stay valid.
- **Frontend-only change.** All behaviour lives in the embedded frontend's Agent Chat state, image
  flow, and pure logic helpers. The backend, HTTP API, SQLite schema, opencode boundary, and
  configuration are unchanged.
- **Glossary.** `Agent Chat Image` and `Image Placeholder` are updated to cover Image Placeholder
  tokens in Agent Chat message text.

## Testing Decisions

- Good tests assert observable behaviour at public seams: pure frontend logic, embedded Agent Chat
  page wiring, and the existing Go HTTP/domain boundaries where unchanged. Avoid private helper
  tests and implementation-coupled regexes where a behavioural assertion fits.
- **Frontend logic seam (Node test runner).** Cover Image Placeholder insertion/labels/removal for
  Agent Chat image lists, stripping all Image Placeholder tokens on failed send while keeping other
  text, and the composer disabled decision including pending Question Forms. Prior art: existing
  image placeholder and Agent Chat send tests in the frontend test suite.
- **Embedded page wiring seam (existing harness extracting functions from the embedded page).**
  Cover that the Agent Chat image flow inserts placeholders and labels thumbnails `[imageN]`;
  failed send strips tokens; send payload carries placeholder text; a pending Question Form
  disables the textarea and image controls, blocks Enter/paste/drop/Ctrl+C, shows the exact inline
  hint, preserves draft text, and re-enables/hides the hint once the form list empties. Cover that a
  pending image upload disables the textarea and image controls, blocks Enter/Ctrl+C/paste/drop
  from mutating draft text or staged images, and re-enables the composer once uploads settle.
- **No new Go seam.** No backend contract changes; existing Agent Chat send, history mapping, and
  image tests must stay green as regression coverage.
- **Browser verification** is not the default. If the user asks for one, run the isolated app with
  a seeded Agent Chat and confirm placeholder insertion/removal, failed-send cleanup, and the
  pending-question block and hint.

## Required Skills

None — `AGENTS.md` already requires the `miso` skill for this repository.

## Acceptance Criteria

- [x] Adding an Agent Chat image inserts `[imageN]` at the composer caret/selection, and its
      staged thumbnail label is `[imageN]` instead of the filename.
- [x] Multiple images receive sequential `[image1]`, `[image2]`, ... labels; removing one removes
      its token and renumbers later tokens; pasted, dropped, and picked images all follow this.
- [x] The Agent Chat send payload includes the placeholder text; an image-only message sends and
      shows its placeholder text in history, while the existing `Images sent` mapping remains for
      empty-text image messages.
- [x] A failed Agent Chat send keeps non-image text with all image placeholders stripped and
      clears staged images; success, close, and chat switch clear staged images as before.
- [x] While any pending Question Form exists (root or descendant), the Agent Chat textarea and
      image controls are disabled, Enter/Ctrl+C/paste/drop cannot send or add/clear content, and
      the inline hint shows exactly `Answer or dismiss the pending question to send a message.`
- [x] The typed draft text survives the pending-question block, and the composer re-enables and
      hint hides once the pending form settles.
- [x] While an Agent Chat image upload is pending, the textarea, image controls, staged-image
      removal, and Enter/Ctrl+C/paste/drop cannot change draft text or staged images, and the
      composer re-enables once uploads settle.
- [x] Existing Agent Chat image limits, preview, upload error and pending-upload send error
      behaviour, question form, status, unread, and history behaviour stay unchanged; frontend
      tests and the full check suite pass.
- [x] `GLOSSARY.md` describes Image Placeholder tokens for Agent Chat messages and Agent Chat
      image history behaviour.

## Out of Scope

- Backend, HTTP API, schema, configuration, or opencode boundary changes.
- Using opencode's inbox API, showing queued opencode inbox messages, auto-dismissing Question
  Forms on send, or sending messages while a form is pending.
- Rendering Agent Chat image thumbnails or images in history.
- Changing Question Form layout, field handling, reply/dismiss endpoints, or settled form display.
- Adding a Send button or changing Agent Chat layout outside the inline pending-question hint.
- Removing the legacy `Images sent` history mapping for empty-text image messages.

## Further Notes

- Diagnosis for ticket 2: the ticketbox send request reaches opencode and returns 200 while a
  Question Form is pending, but opencode holds the text in its session inbox without exposing it
  in message history; a steer message can be dropped when the form is dismissed. Blocking the
  composer client-side prevents that silent loss until the form settles.
- Ticket 1 reverses the "no image placeholders are added to the message text" decision from the
  shipped Agent Chat image upload spec; this spec is the record for that behaviour change.
- No schema change and no new configuration keys.

## Contracts

### Data

No table, column, JSON payload shape, or stored record changes. An Agent Chat message continues to
carry zero to 20 Agent Chat Image ids in order; each `[imageN]` Image Placeholder token in the
message text corresponds to the Nth staged image in that same order. Placeholders are not stored
as separate records or metadata.

### Interfaces

No HTTP API or message payload change. The Agent Chat send request keeps `{sessionId, text,
imageIds}` and existing failure codes; message `text` may now contain Image Placeholder tokens.
The history response keeps its existing fields, including the `Images sent` mapping for an
empty-text user message that carried images.

### Config

N/A — no configuration keys are added, removed, or changed.

## Invariants

- Agent Chat Images are never stored or displayed by ticketbox after send; only their ids are sent
  to opencode, and their placeholder tokens appear in message text.
- Composer-inserted Image Placeholder tokens in an Agent Chat message are 1-based and match the
  current staged image order; hand-typed `[imageN]` text is plain text, not validated or rewritten.
- While a pending Question Form exists, no Agent Chat message is sent from the composer and no
  image action starts.
- Existing upload limits, image type/size checks, pending-upload send block, and unbound-image
  sweep remain unchanged.
- The Agent Chat composer remains disabled when history is unavailable, the chat is unavailable, or
  a send is in flight, independent of the pending-question block.

## States and failure

Image staging states are unchanged (uploading → staged → sending → cleared) with the added rule
that staged thumbnails and message tokens renumber together on removal. On send failure, text
survives without Image Placeholder tokens and staged images clear; upload failures leave staged
images and text unchanged and show the upload error.

Question-pending states: no pending form → composer enabled, hint hidden; pending form present →
composer and image controls disabled, hint visible, draft text preserved; form answered, dismissed,
or otherwise settled → pending list empties, composer re-enables, hint hides. If a chat snapshot
load fails, existing error and retry behaviour stands and the pending list resets on reset load.

## Boundaries

- **opencode V2 HTTP API** — ticketbox writes prompts with message text and optional ordered image
  files and reads message history and pending forms. Ticketbox does not read opencode's inbox, does
  not alter prompt delivery, and keeps existing no-retry/no-idempotency behaviour. Pending-question
  blocking is purely client-side from the existing snapshot data.
- **Ticket Images / unbound upload sweep** — unchanged: staged Agent Chat Images upload as unbound
  Ticket Images, become owned by the send request, and are cleaned up by the existing sweep or
  after a successful prompt.
- **Frontend Agent Chat state** — owns composer controls, placeholder insertion, pending-question
  blocking, and the inline hint; no lock, transaction, or cache is held across opencode requests.
