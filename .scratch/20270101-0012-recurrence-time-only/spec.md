**Status:** done

## Problem Statement

A **Recurring Ticket**'s **Recurrence Window** is edited and displayed as a full date-time range
(`2027/1/4 09:00 – 2027/1/4 11:00`), so the user picks and reads dates (yyddmm) even though the
**Recurrence** preset already owns repetition. The user wants the window to be time-only
(`HH:MM–HH:MM`), with a day selector shown only when the preset needs one (weekly / monthly), and a
separate next-date display.

## Solution

The **Recurrence Window** becomes a time-of-day range. Creating or editing a **Recurring Ticket**
shows a Recurrence preset, a day selector only when needed (weekday for weekly, day of month for
monthly), and start/end time inputs (`HH:MM`). The ticket row/card and View dialog show the time
range alone plus the next occurrence date separately (or Stopped). The stored next-occurrence
window and scheduler behaviour stay the same internally.

## Repos

- ticketbox — base `main` (recorded from the checkout branch `main`)

## User Stories

1. As a ticket author, I want to enter only start and end times (`HH:MM`) for a **Recurrence
   Window**, so that I never pick or see a date inside the time range.
2. As a ticket author, I want a weekday selector (Mon–Sun) when the preset is weekly, so that I can
   pick "every Monday" without a date picker.
3. As a ticket author, I want a day-of-month selector (1–31) when the preset is monthly, so that I
   can pick a monthly day and keep it across short months.
4. As a ticket author, I want no day selector for daily, so that the form stays minimal.
5. As a ticket author, I want the form to reject an end time not after the start time, so that an
   invalid window never saves.
6. As a ticket author, I want the next occurrence computed from the preset, day selector and time
   range when I create or change the schedule, so that the template starts at the right next slot.
7. As a ticket author, I want editing only a template's title or description to keep its stored
   next occurrence window unchanged, so that unrelated edits do not shift the schedule.
8. As a ticket author, I want the ticket row/card indicator to show the time range alone plus the
   next occurrence date separately, so that no date appears inside the time range.
9. As a ticket author, I want the View dialog to show Recurrence, repeat day (weekday or
   day-of-month), time range and next occurrence date (or Stopped), so that the schedule is clear.
10. As a ticket author, I want the Edit dialog to show and save the same time-only controls and day
    selector, so that editing matches creation.
11. As a ticket author, I want unsaved edit drafts to preserve weekday, day-of-month and times, so
    that a half-written schedule survives dialog close and reload.
12. As an API client, I want time-only schedule fields on ticket create/update and edit-draft
    payloads, while entries still expose the computed next occurrence window, so that clients do
    not construct datetime windows.
13. As an API client, I want existing recurring tickets to keep working after migration, so that
    stored windows and schedules survive the upgrade.
14. As a ticket author, I want the scheduler's spawn, skip-missed and monthly-clamp behaviour to
    stay the same under the time-only schedule, so that recurrence semantics do not change.

## Implementation Decisions

- Schedule fields on a **Recurring Ticket**: preset (`daily`, `weekly`, `monthly` or empty), weekday
  (1 = Monday … 7 = Sunday; weekly only), month day (1–31; monthly only), start time and end time
  (`HH:MM`, 00:00–23:59, end > start, same day; no overnight ranges). Empty preset clears all.
- Validation: preset one of the three or empty; weekly requires weekday 1–7 and zero month day;
  monthly requires month day 1–31 and zero weekday; daily requires both zero; times required and
  end > start when preset set. Violations fail with `VALIDATION_FAILED`.
- Storage keeps the existing internal epoch-ms next-occurrence window columns plus `recurrence`
  and monthly anchor day; new stored fields hold start/end time-of-day and weekday (month day uses
  the existing monthly anchor day). AutoMigrate adds columns and backfills existing recurring rows
  from their stored window and anchor day.
- Next occurrence computation (server): from local now, candidate is today (daily), the next date
  with the selected weekday (weekly), or the selected day-of-month clamped in the current month
  (monthly); if candidate window end < now, advance by the period until window end >= now. Window
  start/end epoch ms are computed from the candidate date plus start/end times.
- Create computes the window from now. Update keeps the stored window when schedule fields are
  unchanged (title/description/image edits do not shift it); when any schedule field changes it
  recomputes the window from now. Followed and closed templates remain frozen.
- Entry exposes `recurrence`, `recurrenceWeekday`, `recurrenceMonthDay`, `recurrenceStartTime`,
  `recurrenceEndTime`, `recurrenceWindowStart`, `recurrenceWindowEnd`; the window fields are
  read-only computed next occurrence. Create/Update and edit-draft requests carry the time-only
  schedule fields; edit drafts store them.
- Scheduler keeps using the stored epoch-ms window: daily +1 day, weekly +7 days, monthly +1 month
  clamped to month end with the stored month day as anchor; skip-ended-window loop unchanged.
- UI create/edit dialogs: Recurrence select; weekday select (Mon–Sun) only when weekly; day-of-month
  select (1–31) only when monthly; start/end `<input type="time">` only when preset set; selecting a
  preset on create forces Draft status. Edit dialog uses the same controls for draft tickets.
- UI display: time range rendered `HH:MM – HH:MM` only. Row/card indicator text:
  followed `Recurring: <Preset> · Next <date> · <start> – <end>`; draft/closed
  `Recurring: <Preset> · <start> – <end> · Stopped`. View dialog rows: Recurrence; Repeat Day
  (weekday name or "Day N"); Recurrence Window (`HH:MM – HH:MM`); Next Occurrence (date only, or
  Stopped). No date inside the window range anywhere.
- API docs and generated registration regenerated; schema via GORM AutoMigrate.

## Contracts

### Data

`ticket` table adds:

| Column | Type | Nullable | Default | Notes |
|---|---|---|---|---|
| `recurrence_weekday` | integer | no | `0` | 1–7 ISO Monday–Sunday for weekly; 0 otherwise |
| `recurrence_start_time` | integer | no | `0` | minutes from local midnight 0–1439 |
| `recurrence_end_time` | integer | no | `0` | minutes from local midnight 0–1439 |

Existing columns stay: `recurrence`, `recurrence_window_start`, `recurrence_window_end`,
`recurrence_anchor_day` (month day for monthly). One row per ticket; existing recurring rows are
backfilled from stored window times, weekday, and anchor day.

### Interfaces

`Entry` adds `recurrenceWeekday`, `recurrenceMonthDay`, `recurrenceStartTime`, `recurrenceEndTime`;
keeps `recurrence`, `recurrenceWindowStart`, `recurrenceWindowEnd`.

`POST /ticket/create` and `POST /ticket/update` requests replace window epoch inputs with
`recurrenceWeekday` (int), `recurrenceMonthDay` (int), `recurrenceStartTime` (string `HH:MM`),
`recurrenceEndTime` (string `HH:MM`). Failure codes: `VALIDATION_FAILED` for invalid preset/day/time
or recurrence on non-draft create/update; `TICKET_READ_ONLY` for non-draft recurrence change.

`POST /edit-draft/new/save`, `POST /edit-draft/ticket/save` and their entries carry the same
time-only schedule fields (no window epoch inputs); validation mirrors create/update.

`POST /ticket/status` and `POST /ticket/restore` keep the existing template graph and restore-to-draft
behaviour.

### Config

None. Scheduler cadence and startup run unchanged.

## Invariants

- With a preset set: weekly has weekday 1–7 and month day 0; monthly has month day 1–31 and weekday
  0; daily has both 0; start/end times valid with end > start. Empty preset zeros week day, month
  day, times and window.
- Stored next-occurrence window start/end are epoch ms with window end > start; scheduler advances
  and skips windows using these only.
- Changing only non-schedule fields leaves the stored next-occurrence window unchanged.
- UI and API never expose a date inside the time range; date appears only as next occurrence.
- Draft, closed and deleted templates never spawn; followed non-deleted templates schedule once per
  window as before.

## States and failure

Template status graph unchanged: draft → followed/closed, followed → draft/closed, closed → draft;
ready/done refused; delete stops; restore returns draft. Validation failures change nothing.

## Boundaries

Single process and SQLite; no external system. Existing ticket-changed notification after writes
unchanged.

## Testing Decisions

Good tests assert observable behaviour through public seams: validation/failure codes, stored
schedule fields, computed window from time-only input (weekday/monthly clamp/advance), unchanged
window on non-schedule edit, UI markup/helpers/time-only formatting, edit-draft round trip.

Seams (confirm with user before implementation):

1. Ticket domain tests: validation, compute next window for daily/weekly/monthly from time-only
   schedule, unchanged window on title edit, backfill/advance behaviour, scheduler regression.
2. Web handler tests: create/update/edit-draft field contract, Entry fields, failure codes,
   `nextStatuses`, restore.
3. Frontend node tests: pure helpers for formatting time-only range, next-date separation, weekday
   name, time parsing/validation; dialog markup (no date inputs, conditional day selectors) and
   submit/save/unsaved-edit payload wiring.
4. Final gate: `scripts/check.sh`; embedded UI verified against isolated backend.

## Required Skills

`AGENTS.md` requires `miso`; implementers also load `tdd` and follow repo code review rules.

## Acceptance Criteria

- [x] Create/edit dialogs show time-only `HH:MM` inputs, weekday selector only for weekly,
      day-of-month selector only for monthly, and no date input.
- [x] End time not after start time fails validation and no change is saved.
- [x] API create/update/edit-draft use time-only schedule fields; entries expose computed window.
- [x] Next occurrence window is computed from preset/day/times; non-schedule edits keep it.
- [x] Existing recurring tickets are backfilled and keep scheduling.
- [x] Row/card and View show time range without date, with next date separate or Stopped.
- [x] Scheduler spawn/skip/monthly-clamp behaviour unchanged; `scripts/check.sh` passes; UI verified
      against isolated backend.

## Out of Scope

- Overnight windows crossing midnight.
- Custom cron expressions.
- Per-ticket timezone selection.
- Changing scheduler cadence, spawn fields, or template status graph.
