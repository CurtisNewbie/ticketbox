# 04: Question forms in Agent Chat

**What to build:** Agent Chat snapshots include pending opencode question forms for the session and its descendant sessions in its location, and the chat shows each pending form inline as a card. The card renders every form field type — string options or custom free text, number, integer, boolean, multiselect, external links, hidden handling and conditional `when` rules — validates required fields, submits the typed answer map to opencode's form reply endpoint, and dismisses the form by cancelling it. Form creation, reply and cancellation events refresh the open chat live through the descendant-to-root session mapping. Opencode permission prompts remain out of scope.

**Blocked by:** 03

**Repo:** ticketbox

**Status:** done

- [x] `GET /ticket/agent-chats/messages` also returns `pendingForms` for the root session and descendant sessions using the location form API, preserving form metadata and field definitions and filtering to pending forms.
- [x] `POST /ticket/agent-chats/forms/reply` and `POST /ticket/agent-chats/forms/dismiss` proxy the form owner session and form id to opencode, return echo data, and map validation, service, invalid answer, not found, settled and upstream failures to the spec codes.
- [x] The event subscriber maps child/descendant form events to the owning Agent Chat and emits snapshot refresh signals so open chats update live.
- [x] Inline question cards support all field types and conditional AND `when` semantics (unanswered references false, multiselect eq/neq), exclude inactive/hidden inputs from required checks and answers, render external fields as links without answer values, and validate required inputs before submit.
- [x] Submitting posts the answer map and removes the card after success; Dismiss cancels and removes the card; errors show clearly and leave the card usable for retry.
- [x] Backend form API/event mapping tests with fake opencode server, frontend logic tests for answer building/conditional rules and `./scripts/check.sh` pass.
