**Status:** done

## Problem Statement

In the Agent Chat dialog, two pieces of context are missing or wrong:

- When a **Question Form** is waiting, the message composer stays visible but disabled, so the user
  sees an input they cannot use and a disabled **Add Images** control that cannot act. The question
  card already takes the interaction focus; the dead composer only takes space and invites typing
  into a field that ignores it.
- The Agent Chat header shows the dialog title, the session name and the agent status, but not the
  **Home** the session belongs to. The user has to look at the Agent Chat list or the attached
  ticket to recall which repository the session works in, while the ticket rows already show each
  ticket's **Home**.

## Solution

- While at least one pending **Question Form** exists in the open Agent Chat, hide the message
  composer area and the **Add Images** control. The footer's **Close** action and context usage
  stay. The composer returns when no pending Question Form remains. Other disabled composer states
  (charging/unavailable/deleted/no history) keep today's disabled field.
- Show the session's **Home** in the Agent Chat header, right after the "Agent Chat" title, styled
  as the chip used for the **Home** in narrow ticket rows. The value is the unique **Home** values
  of the session's attached tickets joined with `, `, and the chip is hidden when there is no
  **Home**. It is display-only.

## Repos

- ticketbox — base `main`

## User Stories

1. As an Agent Chat user with a pending Question Form, I want the message composer hidden, so that I
   am not shown a disabled input I cannot type into.
2. As an Agent Chat user with a pending Question Form, I want the disabled Add Images control
   hidden, so that I do not see an action that cannot run.
3. As an Agent Chat user with a pending Question Form, I still want the Close action and context
   usage in the footer, so that I can leave the chat or read usage as before.
4. As an Agent Chat user, I want the composer to reappear after the pending Question Form is
   submitted or dismissed and no pending form remains, so that I can send messages again.
5. As an Agent Chat user with text typed or images staged before a Question Form arrives, I want
   that draft and those staged images kept while the composer is hidden, so that the question does
   not erase my unfinished message.
6. As an Agent Chat user in any other disabled composer state (sending, unavailable, deleted, no
   history), I want the existing disabled composer UI unchanged, so that this change only affects
   the pending-question case.
7. As an Agent Chat user, I want the session's Home shown in the chat header right after the
   "Agent Chat" title, so that I can tell which repository the session belongs to without leaving
   the chat.
8. As an Agent Chat user on a narrow or mobile layout, I want the Home shown on the title line in
   the same chip style as narrow ticket rows, so that it matches the list I came from.
9. As an Agent Chat user, I want the Home chip to truncate long values with a tooltip carrying the
   full value, so that a long Home never breaks the header.
10. As an Agent Chat user whose session is attached to tickets in several Homes, I want the unique
    Homes shown joined with `, `, so that I see every Home the session works across.
11. As an Agent Chat user whose session has no attached-ticket Home, I want no Home chip shown, so
    that there is no empty or made-up label.
12. As an Agent Chat user, I want the Home chip to be display-only, so that it does not trigger
    filters or navigation unexpectedly.
13. As an Agent Chat user, I want the session name and agent status to keep their existing
    positions beside the Home chip, so that nothing else in the header moves or disappears.
14. As a user opening a chat whose agent chat entry is still loading, I want the Home chip to
    appear when the entry arrives, and to cause no layout break before then.

## Implementation Decisions

- **Composer hiding trigger**: hide only while the open Agent Chat has at least one pending
  **Question Form**, using the same pending-form state that drives the existing composer disabled
  logic. Do not hide for other disabled reasons: sending, conversation unavailable, deleted session
  or unavailable history keep the existing disabled composer.
- **Composer hiding scope**: hide the message composer area as one unit — the text input (and its
  command menu), the staged Agent Chat Images strip — and hide the footer's **Add Images**
  control. The footer's **Close** button and context usage indicator remain visible. The bound
  handlers and disabled logic stay intact, so the input becomes usable again when the form settles.
- **Draft preservation**: hiding does not clear the text input value or staged images; both remain
  in memory and show again when the composer returns.
- **Home value**: the session Home comes from the existing Agent Chat entry view, which collects
  the unique **Home** values of the session's attached tickets in order and joins them with `, `.
  When the entry is absent, still loading, or has no attached-ticket Home, the chip is hidden.
- **Home style**: reuse the narrow ticket-row Home chip presentation — muted text, monospace 11px,
  1px soft border, 4px radius, alternate surface background, single line with ellipsis and a
  `title` tooltip carrying the full value.
- **Home placement**: render the chip directly after the "Agent Chat" heading in the dialog header,
  on both desktop and narrow layouts. Keep the session name and status in their existing header
  positions; the chip shrinks before the title or status do.
- **Home interaction**: display only; no click, link, filter or keyboard action is added. The chip
  needs no focus target.
- **No backend, API, storage or opencode boundary change**: this is presentation and local UI
  state only. Existing question form, composer and header flows are extended in place.
- **Orchestration ownership**: the Agent Chat page owns the derived hide state (from pending forms)
  and the derived Home display (from the opened agent chat entry/page data); no lock, cache or
  backend write is involved, and the render order follows the existing form/header render passes.

## Contracts

### Data

N/A — no stored data shape changes. Pending Question Forms and attached-ticket Home come from the
existing Agent Chat page responses; the page holds presentation state only. Each Agent Chat entry
has at most one attached-ticket Home list (derived per entry); no new key is addressed.

### Interfaces

N/A — no HTTP API, payload, or handler changes.

### Config

N/A — no configuration change.

## Invariants

- The composer disappears only because a pending Question Form exists; it never disappears in a
  state where the form is not pending.
- The Home chip shows the same Home value the Agent Chat view derives from attached tickets; it
  never invents a placeholder.
- No message, image upload, question form submission, or close action changes behaviour beyond
  visibility of the hidden controls.

## States and failure

- Pending forms present → composer area and Add Images hidden; Close and context usage visible.
- Pending forms absent → composer area and Add Images follow today's visibility and disabled rules.
- Question form settles (submit/dismiss) or chat reloads with no pending forms → composer returns
  with draft and staged images intact.
- Agent chat entry unavailable or without a Home → header shows no Home chip.
- Entry arrives after the header first renders → Home chip appears on the next header render.
- No new failure code or error path.

## Boundaries

N/A — no external system write; the UI reads the existing Agent Chat entry and pending-form data
through its existing page flow. No idempotency key, ordering guarantee or backend change applies.

## Testing Decisions

A good test checks observable UI and pure behaviour at the agreed seams and fails when the
behaviour reverts; it does not assert private helper names or incidental DOM structure beyond the
visible contract.

- **Frontend logic seam**: extend the existing node `node:test` frontend logic suite. Pure
  behaviour to cover: Agent Chat view Home derivation (unique homes joined with `, `, empty when
  none/absent) and any header Home view helper; pending-question detection that drives hiding.
  Matches existing Agent Chat view and Question Form logic tests. Catches derivation and
  pending-state regressions; misses DOM wiring.
- **Embedded page DOM seam**: extend the existing inline-script vm-sandbox DOM harness for the
  embedded page to assert: with a pending Question Form the composer block and Add Images are
  hidden while Close and context usage remain; after the form settles or pending forms become
  empty they return; typed text and staged images survive the hidden period; another disabled
  state (such as sending/unavailable) leaves the composer visible and disabled; the header renders
  the Home chip after "Agent Chat" with full-value tooltip and ellipsis-ready text, hides it when
  the entry has no Home, and updates when the entry loads. Catches wiring and state-reset
  regressions.
- **Browser verification**: only if real layout or narrow-width mobile fit cannot be settled from
  the harness and CSS; per frontend-verification, ask the user before opening a browser and use
  isolated data and a separate port.
- **Prior art**: existing Agent Chat composer and header DOM harness tests, existing Question Form
  logic tests and the existing frontend logic suite.

## Required Skills

None beyond the repo's `AGENTS.md` (`miso`).

## Acceptance Criteria

- [x] With a pending Question Form in the open Agent Chat, the message composer area and the footer
      Add Images control are hidden; Close and context usage remain visible.
- [x] After the pending Question Form settles and no pending form remains, the composer and Add
      Images reappear, with typed draft text and staged images preserved.
- [x] Other disabled composer states (sending, unavailable, deleted, no history) keep the existing
      visible disabled composer.
- [x] The Agent Chat header shows the session Home as a chip directly after the "Agent Chat" title,
      matching the narrow ticket-row Home chip style, with ellipsis and full-value tooltip.
- [x] A session attached to tickets in multiple Homes shows unique Homes joined with `, `; a session
      with no attached-ticket Home shows no chip.
- [x] The Home chip is display-only and does not change session name or status positions.
- [x] Automated frontend logic and embedded page DOM-harness tests cover the agreed seams and pass.

## Out of Scope

- Changes to the Question Form card, question paging, or question submission/dismissal logic.
- Hiding the composer for disabled reasons other than pending Question Forms.
- Backend, API, storage, opencode boundary, or config changes.
- Making the header Home chip clickable, filtering tickets, or adding new navigation.
- Changes to ticket table row Home rendering or Agent Chat list Home display.
- Restyling the Agent Chat header beyond the Home chip.

## Further Notes

- This change modifies shipped behaviour covered by frozen Agent Chat and Question Form specs; it
  gets its own record directory and leaves those specs untouched.
- Ticketbox tickets: `201MAJY2AC1KXBBTXCERCW6SEPX` (agent chat question tool UI) and
  `201MAJXS110245K4SVN9H36EF0J` (agent chat display home), merged into this one record.
- Integration base recorded as `main`, cut at commit `9486755`.
