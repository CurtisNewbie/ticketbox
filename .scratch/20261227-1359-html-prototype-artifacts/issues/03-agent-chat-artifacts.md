# 03: Agent Chat artifact attachments and footer list

**What to build:** Uploading an artifact with an Agent Chat `sessionId` attaches it to that chat without binding it to a ticket. The Agent Chat footer gains a prototype icon button with a count badge when the chat has artifacts; clicking opens a centered scrollable list dialog of the chat's artifacts newest first with filename and uploaded time, and picking a row opens the shared Artifact Preview overlay over the list. Upload triggers the existing Agent Chat refresh so the button and list update live; removing an Agent Chat cleans up its chat-only artifacts. Assistant response text is not parsed for artifact references and no inline artifact cards are added to messages.

**Blocked by:** 01 (Ticket artifacts upload, ticket binding and Ticket View preview)

**Repo:** ticketbox

**Status:** done

- [x] Artifact upload with a resolvable `sessionId` attaches the artifact to that Agent Chat and notifies a refresh; an unknown or unresolvable session leaves the artifact unbound and the upload still succeeds; no ticket auto-binding happens.
- [x] `GET /ticket/agent-chats/messages` returns a top-level `artifacts` array of that chat's artifacts newest first (created time descending, record id descending), never null and never bytes.
- [x] The Agent Chat footer shows a prototype icon button next to Diff with a count badge and accessible label `Prototypes (<N>)`, hidden when the chat has no artifacts.
- [x] Clicking the icon opens a centered scrollable list dialog headed `Prototypes` with newest-first rows showing filename (truncated with tooltip) and uploaded time, with 44px minimum touch targets on mobile.
- [x] Picking a list row opens the shared Artifact Preview overlay above the list dialog; closing the preview returns to the list and closing the list returns to the chat; desktop and mobile overlay sizing match ticket 01.
- [x] The chat artifact state updates from each messages response and the existing SSE refresh after upload, without changing existing message ordering, image previews or live text behaviour.
- [x] Removing an Agent Chat deletes its chat-only artifact rows and files and clears the session id on artifacts still bound to a ticket or comment, keeping those rows and files.
- [x] Assistant response text and message parsing are unchanged: artifact URLs remain ordinary text, no reference-based cards are added, and no artifact metadata is attached per message.
- [x] `doc/api.md` and generated API registration cover the messages `artifacts` field; the ticketbox skill documents uploading to an Agent Chat with `sessionId=$OPENCODE_SESSION_ID`, the footer list and explicit ticket/comment binding; the full repository check script passes.
