# 01: New Chat from Homes table launches and records ticketless Agent Chat

**What to build:** Each eligible Home Option row in the Homes tab gains a New Chat action that pre-creates the opencode session for the generated id at the option's absolute path when the OpenCode service endpoint is available, starts a live opencode session in a new tmux window at that path with no initial prompt, records a ticketless Agent Chat carrying the Home name snapshot and tmux target, and opens the existing Agent Chat dialog ready for the user's first message so the empty dialog loads immediately without a prompt. The new endpoint validates the Home and path through the existing Spawn rules, records the row in the same launch flow with compensation if the row write fails, and exposes the chat's `home` and `homeAttached` fields so the Agents tab shows its Home snapshot and fallback name. Existing ticket-driven Agent Chats and tickets are unchanged.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] `POST /ticket/agent-chats/new` accepts `{home}`, resolves the active Home Option by case-insensitive name, validates its absolute directory path, resolves tmux/opencode, pre-creates the opencode session for the generated id at the Home path with `POST /api/session` when the OpenCode service endpoint is available (skipping it without error when not configured), verifies the response id, creates a new tmux window at the path with no initial prompt and no extra prompt, and returns `{sessionId, agent, home, tmuxSession, windowName}` with window name `<Home>-<last 8 characters of sessionId>`.
- [x] Blank Home, missing Home Option, bad path, missing tmux/opencode, no tmux session, OpenCode session create failure, window creation failure and row-write failure return the spec failure codes, create no row on failure, kill the created window when the row write fails, and best-effort delete a pre-created OpenCode session when window creation or the row write fails.
- [x] A successful launch records one `agent_chat` row with the Home snapshot and the three tmux target fields under the per-session lock; existing ticket Agent Chat rows keep those fields empty; multiple ticketless chats for one Home are allowed.
- [x] Agent Chat list and entry responses include `home` and `homeAttached`; the Agents tab shows the chat's Home snapshot and `<Home>-<last 8 characters of sessionId>` fallback session name until opencode sets a title.
- [x] Homes tab Home Option rows show New Chat only when their trimmed absolute path is non-empty; clicking disables the triggering action until settle, opens the returned session's Agent Chat dialog, refreshes the Agents list, and shows server errors on failure.
- [x] Domain and HTTP tests cover path validation, OpenCode session pre-create, its failure mapping and cleanup, no-prompt launch, window naming, row recording, compensation and entry fields; frontend logic tests cover New Chat visibility/pending state.
