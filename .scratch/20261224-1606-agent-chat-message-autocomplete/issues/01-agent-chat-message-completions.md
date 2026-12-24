# 01: Show Agent Chat message completion suggestions

**What to build:** When an Agent Chat is open and idle, its newest visible assistant message matches a
curated next-step pattern, and no Question Form applies, show suggestion chips above the composer for
the matching reply completions. Clicking a chip fills the composer without sending; the user can edit
and send; dismissing hides the chips for that message; sending clears and recomputes them. Existing
slash-command autocomplete continues to work and takes precedence while its listbox is open.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Idle Agent Chat with newest assistant compact request shows `/compact` and
      `impl without compact` chips in order.
- [x] Idle Agent Chat with newest assistant spec confirmation request shows `confirm spec`.
- [x] Idle Agent Chat with newest assistant handover or merge/squash approval shows `merge`.
- [x] No chips when newest visible message is not assistant, chat is not idle, pending Question Form
      exists, newest message has a settled Question Form attached, composer is hidden/disabled, or no
      pattern matches.
- [x] Curated matching is case-insensitive, ignores markdown/backticks, respects word boundaries, and
      combines/dedupes multiple matching categories in order.
- [x] Clicking a chip replaces composer text with the exact completion, keeps staged images, clears
      the command listbox, focuses the composer at the end, and does not send.
- [x] Dismiss hides suggestions for the current newest message until the newest visible message
      changes or the chat is reopened; successful send clears and recomputes suggestions.
- [x] Slash-command autocomplete still works; its listbox stays readable, the suggestion row hides
      while it is open, and the row returns when it closes unless dismissed.
- [x] Suggestion row is accessible, uses existing theme tokens, wraps on narrow widths, and keeps
      button gaps without overlapping composer, footer, or command listbox.
- [x] Shared frontend logic tests and embedded page DOM/CSS tests pass, and the repo check script
      passes.
