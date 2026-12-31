# 02: Recurrence scheduler spawns ready tickets

**What to build:** A followed, non-deleted **Recurring Ticket** spawns a new **Ready** ticket from
its template when the current time is inside its **Recurrence Window**. The scheduler runs once
after server bootstrap and every minute through the existing miso cron facility, under the existing
per-ticket lock and transaction, skips ended/missed windows by advancing the window, spawns at most
one ticket per window, advances the window after spawning, and clones the template's **Ticket
Images**. The spawned ticket copies title, home, description and images, starts ready, and has no
recurrence, no **Previous Ticket**, not prioritized and no comments. Monthly advancement clamps to
the last day of short months and returns to the anchor day. Follow `spec.md`
§Implementation Decisions, §Contracts, §Invariants and §States and failure.

**Blocked by:** 01: Recurring Ticket configuration and lifecycle.

**Repo:** ticketbox

**Status:** done

- [x] Scheduler cron job registers every minute and runs once after bootstrap.
- [x] Only followed, non-deleted recurring templates schedule; draft, closed and deleted never
      spawn.
- [x] A due window spawns exactly one ready ticket copy (title, home, description, cloned images),
      with empty recurrence, zero window, empty `followUpOf`, not prioritized and no comments.
- [x] The template window advances after spawning; repeated or concurrent runs do not duplicate.
- [x] Ended windows are skipped and the window advances to the first window whose end is not before
      now; monthly advancement clamps and returns to the anchor day.
- [x] `scripts/check.sh` passes.
