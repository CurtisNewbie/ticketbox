# 01: Persist unsent Agent Chat drafts

**What to build:** An unsent Agent Chat composer keeps its text and staged Agent Chat Images in
browser localStorage per opencode session, and a ticketless New Chat keeps its draft per Home
Option name. Switching chats or Homes, closing the chat, or refreshing restores the right draft
without leaking one into another. Restored images missing from the server are dropped with their
placeholder tokens removed and later tokens renumbered, while text and remaining images stay.
Successful send, the exit action, or an empty composer clears the draft; a failed send keeps it.
Existing autocomplete, question-form gating, queued sends and send/edit behavior stay unchanged.

**Blocked by:** None (can start immediately).

**Repo:** ticketbox

**Status:** done

- [x] Session drafts save composer text and ordered staged image metadata/ids under
      `ticketbox.agent-chat-draft.session.<sessionId>`, restore when that chat opens, and clear on
      successful send, exit, or empty composer; failed sends retain text and images.
- [x] Ticketless New Chat drafts save under `ticketbox.agent-chat-draft.home.<home>` per trimmed
      Home Option name, restore when that Home's New Chat opens, and clear on send; switching Homes
      never leaks a draft across Homes or sessions.
- [x] Restore validation blocks sending while in flight; only 404/`TICKET_IMAGE_NOT_FOUND` drops an
      image, removes its placeholder and renumbers later tokens, rewrites the cleaned draft, and
      keeps text and other images; network/5xx keeps the image.
- [x] Browser-local only: no server endpoint or schema, malformed storage discarded, storage errors
      ignored; existing Agent Chat composer, autocomplete, form gating, queue and send behavior
      unchanged.
- [x] Frontend logic and markup tests cover save/restore/clear, missing-image placeholder cleanup,
      failure retention, Home/session isolation, and passing embedded JS/static checks.
