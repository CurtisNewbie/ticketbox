**Status:** done

## Problem Statement

Starting a ticketless **Agent Chat** for a **Home** from its **Home Option** ignores the Home
Option's extra prompt, while **Spawn** sends it. A user who saved instructions on a Home Option
expects those instructions in every agent conversation started for that Home, including a new
ticketless chat.

## Solution

The first message delivered by a new ticketless Agent Chat includes the selected Home Option's
trimmed extra prompt after the builtin Ticketbox prompt and before the user's text, matching
Spawn. The extra prompt is omitted when empty. Later messages in the chat do not repeat it.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want a new ticketless Agent Chat first text message to include my Home
   Option's extra prompt, so that the agent receives the same Home instructions as a spawned ticket.
2. As a ticketbox user, I want a new chat started with an image first message to include my Home
   Option's extra prompt in its prompt text, so that the extra instructions still reach the agent.
3. As a ticketbox user, I want a new chat started with slash-command-like text to keep that text
   intact below the extra prompt, so that the first message behaves as before apart from the extra
   prompt.
4. As a ticketbox user, I want an empty or whitespace-only Home Option extra prompt to leave the
   first message unchanged, so that chats without extra instructions gain no stray blank text.
5. As a ticketbox user, I want later messages in the same chat to contain only my text, so that the
   extra prompt is not repeated.
6. As a ticketbox user, I want the public API description and generated API doc to describe the
   extra prompt behaviour, so that the contract matches the server.

## Implementation Decisions

- `POST /ticket/agent-chats/new` resolves the active Home Option as today and prepends the first
  delivered message text as: builtin Ticketbox prompt, blank line, trimmed extra prompt, blank
  line, then the trimmed user text. When the trimmed extra prompt is empty, it keeps the existing
  builtin Ticketbox prompt, blank line, then user text form.
- The launched tmux window still receives no initial prompt and no extra prompt in its command or
  environment.
- Image first messages and slash-command-like first messages are sent as normal prompts and get the
  same extra prompt prefix; the user's original trimmed text remains intact below it. Image-only
  first messages carry the extra prompt in their prompt text.
- No extra prompt is added from `SendAgentChatMessage` or any later message path.
- The route description and `doc/api.md` are regenerated through `misoapi` with the new first
  message wording.
- The domain glossary Home Option entry must no longer state that the extra prompt is not sent to a
  ticketless Agent Chat.

## Testing Decisions

- Tests verify observable requests through public interfaces: the spawn domain `NewChat` against the
  fake OpenCode HTTP service, and the web `POST /ticket/agent-chats/new` handler through the test
  router.
- Existing seams in `internal/spawn/first_message_test.go` and
  `internal/web/agent_chat_new_test.go` cover text, image, slash-command-like and image-only first
  messages, as well as empty extra prompt behaviour.
- Later-message behaviour is covered by existing `SendAgentChatMessage` tests, which assert exact
  prompt text without any Home Option prefix.

## Required Skills

- `miso` — framework conventions and `misoapi` generation.
- `tdd` and `code-review` — per the dev workflow.

## Acceptance Criteria

- [x] A first text message includes the trimmed extra prompt between the builtin Ticketbox prompt
      and the user's text, with one blank line separating each part.
- [x] An image first message and a slash-command-like first message include the extra prompt in
      their prompt text before the user's text.
- [x] An image-only first message includes the extra prompt in its prompt text.
- [x] An empty or whitespace-only extra prompt leaves the first message exactly as before.
- [x] Later messages in the chat contain no extra prompt.
- [x] The route description and `doc/api.md` describe the extra prompt inclusion.
- [x] The glossary reflects that the Home Option extra prompt is sent with a ticketless Agent
      Chat's first message.

## Out of Scope

- Changing the Spawn prompt layout or Home Option CRUD.
- Changing the launched tmux window command or environment.
- Sending the extra prompt on later Agent Chat messages.

## Further Notes

The shipped first-message spec at `.scratch/20261225-1509-home-new-chat-first-message/spec.md` is
frozen and remains unchanged; this ticketless spec records the new decision.
