# Story — Survey results by time slot and lock final time and venue

Module: `survey` · Requirements: SURV-006, SURV-007 (SRS §4.2) · Priority: P1

## User story

As an Organizer, I want to read the group's answers summarised per proposed time slot and then lock the final time and café, so that everyone knows when and where we meet.

## In scope

- `/survey` page: title, "Choose a meetup" selector (`?m=`), the empty states, the figure row, "Who is free, by time slot" with "Best fit", "Where is easy", "Budget for a drink", "Favourites and things to avoid".
- The "Lock in" card on `/survey`: slot and café choice, "Lock in time and venue", locked banner, non-organizer line.
- Backend: an aggregate endpoint over a meetup's responses (that meetup's Organizer and Admin only) and a lock endpoint that validates slot and café.
- Effect on the invite page: once locked, the banner shows day, time and "· café" (the banner itself is built by the invite-page story; this story proves the lock writes what it reads).
- Vietnam time (GMT+7) for every slot shown, no browser zone shift.

## Out of scope

- The invite page, answering, RSVP, reminder choice and the "Reminders" card (SURV-001…005, SURV-008): the Invite page story.
- Creating meetups and the invite link; the meetup list and `/meetups/:id` (`meetups`). This story only reads a meetup's slots, cafés, `invited` count and stage.
- "Lock orders" and the drink order screens (`drinks`). This story only needs to know whether orders are locked, to refuse a re-lock.
- "Add to my calendar" `.ics` and the owed card (`billing`). Google Calendar event and email invites: AFTER LAUNCH, not built.
- Suggesting a time or place for the next meetup (deferred by the brief).
- Any history of earlier locks (see assumptions).

## UI scope

Screen `/survey` inside the signed-in AppShell, from the approved design: `Survey.tsx`, `SurveyFigures`, `SlotsCard`, `LockCard`, plus the preferences section. States: default, no answers, no meetup, locked, non-organizer view. The UI is built first against mock data, then the API replaces it. Tokens and shared button/field classes only; amounts through `formatPrice`.

## Acceptance criteria

SC-1 [SURV-006 AC-1]: A signed-in organizer with no meetups opens `/survey` and sees the card "No answers yet" with "There is no meetup to read yet. Start one and send the invite link." and no figures.
SC-2 [SURV-006 AC-2]: For a meetup with no responses, `/survey?m=<id>` shows "Nobody has answered yet. Send the invite link to your group." and a "Copy link" button that copies the invite link.
SC-3 [SURV-006 AC-3]: With 4 responses, 3 Going, "Answers in" shows 4 (with "of N invited", N = max(invited, responses)) and "Going" shows 3 with "1 not going".
SC-4 [SURV-006 AC-3]: "Easiest area" shows the most named area with "Named by n", and "Middle budget" shows the from–to range, in VND format.
SC-5 [SURV-006 AC-4]: In "Who is free, by time slot" each proposed slot has a radio, the long date and time in Vietnam time, a bar, "free / people going or undecided", and the names of those free.
SC-6 [SURV-006 AC-4]: Slot A free for 3 people and slot B for 2: A carries "Best fit" and its bar is longer than B's.
SC-7 [SURV-006 AC-5]: When two slots tie for most people free, the earlier slot carries "Best fit".
SC-8 [SURV-006 AC-6]: A slot nobody chose reads "Nobody yet".
SC-9 [SURV-006 AC-4]: The line "Each bar is the people who said they are free. Choose the slot to lock." is shown, and the card menu has "Open the meetup" linking to `/meetups/<id>`.
SC-10 [SURV-006 AC-10]: With three areas named, "Where is easy" lists each area with its count, highest first.
SC-11 [SURV-006 AC-7]: With budgets 40.000, 50.000 and 60.000 ₫, the bands "under 45.000 ₫", "45.000 ₫ to 55.000 ₫" and "55.000 ₫ or more" each count 1.
SC-12 [SURV-006 AC-8]: A response with allergies "peanuts" shows "peanuts" highlighted beside that person's name, together with their favourite drinks.
SC-13 [SURV-006 AC-11]: Choosing another meetup in the selector sets `?m=<id>` in the address and the figures change to that meetup's.
SC-14 [SURV-006 behaviour 1]: With no `?m=`, the page shows the first surveying or locked meetup, else the newest.
SC-15 [SURV-006 behaviour 7]: `?m=<id>` for a meetup the person cannot read at all (server 404) behaves as if `?m=` were absent: the default meetup, or the no-meetup card if none.
SC-16 [SURV-006 behaviour 7]: A meetup the person can read but does not organise is listed in the selector; its aggregate answers 403 and the page shows "No answers yet" with the no-meetup line and no figures.
SC-17 [SURV-006 AC-9]: Organizer B (not that meetup's organizer) requesting its aggregate gets 403; an unauthenticated request gets 401; an Admin gets 200.
SC-18 [SURV-006 behaviour 6]: The aggregate's counts, names, areas, budgets and per-slot free lists equal what the stored responses contain (checked against known seed data), and answers in under 500 ms at p95 for 200 responses.
SC-19 [SURV-007 AC-8]: The "Lock in" card shows "Time" (selected slot, "—" when none), "Café" (choice of the proposed cafés as "name · area"; every venue when none was proposed) and the line "After locking, everyone can add it to their calendar and you can open drink orders."
SC-20 [SURV-007 AC-9]: With no slot selected the "Lock in time and venue" button is disabled.
SC-21 [SURV-007 AC-1]: Selecting the best slot and pressing "Lock in time and venue" shows the green banner "Locked: <date, time> at <café>.", the meetup's stage becomes Locked, the button reads "Locked in" and is disabled, and the slot and café choices are disabled.
SC-22 [SURV-007 behaviour 2]: The lock stores the meetup's chosen time, venue and day, and a surveying meetup moves to locked; reloading `/survey` shows the same locked state.
SC-23 [SURV-007 AC-2]: After locking, `/join/<code>` shows the locked day, time and "· café name" in its banner, and guest slot voting is closed.
SC-24 [SURV-007 AC-3]: A lock request with a time not among the meetup's proposed slots gets 422 and nothing changes.
SC-25 [SURV-007 AC-4]: A lock request with a café not among the proposed cafés gets 422 and nothing changes.
SC-26 [SURV-007 AC-5]: Organizer B sees "Only the organizer can lock in the time and café." instead of the button; the lock endpoint answers 403 for them and 401 with no session.
SC-27 [SURV-007 AC-7]: On a locked meetup whose orders are not locked, a lock request with another slot is accepted via the API and the meetup's chosen time becomes the new slot; nothing earlier is recorded or shown.
SC-28 [SURV-007 AC-6]: Once orders are locked, a lock request is refused with an error message and nothing changes.
SC-29 [Localisation NFR]: Slot times, the locked banner and the day stored on lock are Vietnam time as written (e.g. `2026-12-30T15:00` shows 30 December 2026, 15:00), whatever the browser's zone.
SC-30 [SURV-006 / SURV-007 failure]: If loading the aggregate or locking fails, an error message is shown and the page keeps its selection.

## Assumptions decided here

- The plan item says a re-lock "is recorded"; the SRS says nothing is recorded and the design has no control for it. Following the SRS: the API allows a re-lock until orders are locked, replaces the values, keeps no history. The UI offers no re-lock.
- "Budget bands" use the SRS thresholds; "Middle budget" is the range between the lowest and highest budget among responses.
- "People going or undecided" is the denominator; those Not going are excluded from the slot counts.

## Dependencies

- `meetups` story (meetup, slots, venue options, invite code, stage, organizer ownership, `invited`).
- Site data story (responses and meetups tables) and the sign-up/sign-in story (session, roles).
- Invite page story (creates the responses this page reads and shows the locked banner).
- `drinks` story supplies the "orders locked" flag used by SC-28; until it lands the flag is false.
- No external accounts or keys.
