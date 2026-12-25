# SRS — Invite page, survey results and locking

Module: `survey`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

A guest opens one link with no account, answers a short survey, says Going or Not going and chooses how to be reminded. The Organizer reads the answers per time slot and locks the final time and café. Without it the group cannot agree when and where to meet.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Guest | Opens `/join/:code`, no account | Answer once, return by personal link to change only their own answer, see the locked time and place |
| Member | Signed-in account opening the link | Same as a Guest; the answer is linked to their member record |
| Organizer | Organises the meetup | See every answer and the aggregates; lock the time and café |
| Admin | Operator | Read and edit all responses in the management area |

## 3. Scope

**In scope**

- Invite page: guest survey answers, RSVP and reminder choice: responses
- Survey results by time slot and lock final time and venue

**Out of scope**

- Drink picker on the invite page — `drinks` (the page mounts it). The calendar button and the amount-owed card on the invite page — `billing`.
- Actually sending reminders by email or Zalo — not built now: it needs an email service and a Zalo account the owner must give (offered after launch). Only the preference and the schedule are stored and shown.
- Creating a Google Calendar event and inviting by email — AFTER LAUNCH.
- Suggesting a time or place for the next meetup — deferred by the brief.

## 4. Functional requirements

### 4.1 Invite page: guest survey answers, RSVP and reminder choice

**Requirement SURV-001 — Open the invite link**

*As a* Guest, *I want* the link to show who invited me and what it is, *so that* I know what I am answering.

Behaviour:

1. `/join/:code` opens with no sign-in in the public shell, 640px wide, one column.
2. A gradient banner shows "<organizer name> invited you", the meetup name as the page heading, its description, and a date line: "Times to vote on: n" while no time is locked, or the locked day, time and "· <café name>" once locked.
3. A card "Your steps" shows three progress rows, "Your answers" (To do / Done), "Your drink" (To do / Done) and "Time and café" (Open / Locked).
4. An unknown or malformed code shows a card "This invite link is not valid" with "Ask whoever invited you to send the link again." and no form.
5. A signed-in member opening the link has their answer linked to their member record.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A valid code, no session | `/join/yec-1230` opens | The banner, "Your steps" and the answers form are shown and no sidebar |
| AC-2 | A meetup with 3 proposed slots, none locked | The page opens | The banner reads "Times to vote on: 3" |
| AC-3 | A locked slot 2026-12-30T15:00 at "Cà phê Muối" | The page opens | The banner shows 30 December 2026, 15:00 and "· Cà phê Muối" |
| AC-4 | A guest who has not answered | The page opens | "Your answers" shows To do and "Your drink" shows To do |
| AC-5 | A code that does not exist | The page opens | "This invite link is not valid" and the help line are shown and no form is present |
| AC-6 | A signed-in member who has not answered | They submit | The response's member is their member id |

**Requirement SURV-002 — Answer the survey and RSVP**

*As a* Guest, *I want* to answer a few questions, *so that* the organizer can choose well.

Behaviour:

1. The card "Your answers" has: "Your name" (required, ≤ 80); "Are you coming?" with two toggle buttons "Going" and "Not going" (`aria-pressed`); and, only when Going: "When are you free?" (one toggle per proposed slot, shown as date and time; replaced by "The time is locked in, so there is nothing to vote on." once a time is locked), "Which area suits you?" (≤ 60, placeholder "For example District 3"), "Budget for a drink" (a choice of 40.000 ₫, 50.000 ₫, 60.000 ₫, default 50.000 ₫), "Favourite drinks" (≤ 120), "Allergies or things you avoid" (≤ 120).
2. The button reads "Send my answers" for a new answer and "Update my answers" for an existing one. Until Going or Not going is chosen the line "Choose Going or Not going to send your answers." shows and submitting is refused. A name that is empty is refused by the browser.
3. On success a panel "Your answers are saved" shows with the sentence "Keep this link to change your answers later. Only you can edit them.", the personal link and a "Copy link" button. The footer line "You can change only your own answers and your own drink." is always shown.
4. Choosing Not going stores no free slots.
5. The server creates the response in the invite's meetup, returns a private personal token carried in the personal link (`/join/<code>?me=<token>`); the public add is rate limited.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A new guest | The page opens | Only the name and the two RSVP buttons show, with the "Choose Going or Not going" line |
| AC-2 | The guest presses "Going" | The form updates | The free-slot toggles, area, budget, favourites and allergies appear |
| AC-3 | Name "Tuan", Going, "submit" | "Send my answers" is pressed | "Your answers are saved" and the personal link appear |
| AC-4 | Name "Tuan", no RSVP | "Send my answers" is pressed | Nothing is saved |
| AC-5 | RSVP Not going after having picked slots | It is submitted | The stored free slots are empty |
| AC-6 | The saved panel | "Copy link" is pressed | The personal link is copied |
| AC-7 | A locked meetup | A new guest presses Going | The sentence about the locked time replaces the slot toggles |
| AC-8 | Any state | The form renders | The line "You can change only your own answers and your own drink." is present |
| AC-9 | A saved answer | The record is read | A budget in {40000, 50000, 60000} and the chosen area text are stored |
| AC-10 | A caller with no session | 21 answers are posted in an hour | The 21st gets 429 |

**Requirement SURV-003 — Come back and edit your own answer**

*As a* Guest, *I want* to reopen my answer, *so that* I can change my mind.

Behaviour:

1. Opening the personal link, or the same browser (which remembers the token for that code), fills the form with the stored answer and the button reads "Update my answers".
2. An update is accepted only with the answer's own token, or from the member signed in who owns it. Any other attempt is refused with 403 and changes nothing.
3. After the time is locked the free-slot votes can no longer change; the RSVP, area, budget, favourites and allergies still can.
4. Changing the RSVP updates the Going / Not going counts on the Organizer's pages.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A saved answer with area "District 3" | The personal link opens | The area field holds "District 3" and the button reads "Update my answers" |
| AC-2 | A response A | A request with the token of response B changes it | 403 and A is unchanged |
| AC-3 | A response with no token and no session | A change is sent | 403 |
| AC-4 | A locked meetup | The guest changes only RSVP to Not going | It is saved |
| AC-5 | A locked meetup | A request changes `free_slots` | The stored free slots are unchanged |
| AC-6 | A guest changes Going to Not going | The Organizer opens `/meetups/<id>` | Going is one lower and "not going" one higher |
| AC-7 | Another browser with no token | The invite link opens | The form is empty |

**Requirement SURV-004 — Reminder choice**

*As a* Guest, *I want* to say how to be reminded, *so that* I do not forget.

Behaviour:

1. A card "Calendar and reminders" has the line "Reminders are scheduled one day and one hour before." (the design's "We remind you…" is reworded because nothing is sent in this release), a choice "Remind me by" (Email, Zalo), a contact field labelled "Your email address" or "Your Zalo number" by the choice (≤ 120), and "Save reminder"; saving shows "Reminder saved." The button is disabled until an answer exists and the contact is not empty; until then "Send your answers first." shows.
2. The channel and contact are stored on the response. The contact is returned only to its owner (token or session) and to the meetup's Organizer and Admin.
3. Reminders are scheduled (SURV-008) but nothing is sent by this release.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No answer yet | The card renders | "Send your answers first." shows and "Save reminder" is disabled |
| AC-2 | An answer, channel Zalo | The card renders | The label reads "Your Zalo number" |
| AC-3 | Channel Email and "tuan@example.com" | "Save reminder" is pressed | "Reminder saved." shows and the response stores both values |
| AC-4 | A stored contact | Another guest reads the response | `reminder_contact` is absent |
| AC-5 | The same | The Organizer reads it | `reminder_contact` is present |
| AC-6 | The calendar card | It renders | The line "Reminders are scheduled one day and one hour before." is shown |

**Requirement SURV-005 — Invite page lower sections**

*As a* Guest, *I want* the drink step and the calendar and pay cards in order, *so that* I follow the steps.

Behaviour:

1. Below the answers: the drink picker (`drinks`) when the guest has answered and a café is locked; otherwise a card "Pick a drink" with "Send your answers first, then pick a drink." or, when no café is locked, "The café is not chosen yet. You can order once the organizer locks it."
2. A guest who answered Not going sees no drink card.
3. The calendar card (with "Add to my calendar") and the owed card come from `billing` (BILL-007, BILL-008).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A guest without an answer, café locked | The page opens | "Send your answers first, then pick a drink." shows |
| AC-2 | An answered guest, café not locked | The page opens | "The café is not chosen yet. You can order once the organizer locks it." shows |
| AC-3 | RSVP Not going | The page opens | No drink card is present |

**Requirement SURV-008 — Reminder schedule display**

*As an* Organizer, *I want* to see when reminders fall, *so that* I trust the plan.

Behaviour:

1. The "Reminders" card shows, once a time is locked, two entries: "1 day before" and "1 hour before" with their Vietnam times (the locked time minus 24 h and minus 1 h) and "n by email · n by Zalo" counted over the people who are Going; and "Due: <names of those Going>".
2. Before a time is locked it shows "Reminders are scheduled once the time is locked in: one a day before and one an hour before." With a locked time the card also shows the line "Nothing has been sent yet: sending reminders is not switched on." (exact wording, shown in both states).
3. A person's channel is their response's channel, else their account's, else email.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Locked slot 2026-12-30T15:00 | The card renders | "1 day before" at 29/12/2026 15:00 and "1 hour before" at 30/12/2026 14:00 |
| AC-2 | 3 Going, 2 by email, 1 by Zalo | The card renders | Each entry reads "2 by email · 1 by Zalo" |
| AC-3 | No locked time | The card renders | The "scheduled once the time is locked in" line shows and no times |
| AC-4 | Locked time on 1 Jan 00:30 | The card renders | The 1-day-before time is 31 Dec 00:30 (Vietnam time, no zone shift) |
| AC-5 | Any state | The card renders | "Nothing has been sent yet: sending reminders is not switched on." is shown |

### 4.2 Survey results by time slot and lock final time and venue

**Requirement SURV-006 — Survey results**

*As an* Organizer, *I want* answers summarised by time slot, *so that* I pick the best time.

Behaviour:

1. `/survey` has the title "Survey", a "Choose a meetup" selector (the meetup in `?m=`, else the first surveying or locked one, else the newest) and, with no meetup, the card "No answers yet" with "There is no meetup to read yet. Start one and send the invite link."
2. With a meetup but no answers the card "No answers yet" shows "Nobody has answered yet. Send the invite link to your group." and a "Copy link" button.
3. With answers, a figure row shows "Answers in" ("of N invited", N = max(`invited`, responses), `meetups` §7), "Going" ("n not going"), "Easiest area" ("Named by n") and "Middle budget" (from–to).
4. "Who is free, by time slot": per proposed slot a radio, the long date and time, a bar, "free / people going or undecided" and the names, or "Nobody yet". The slot with most people free is marked "Best fit" (earliest slot on a tie). The line "Each bar is the people who said they are free. Choose the slot to lock." introduces it. The card menu links "Open the meetup".
5. "Where is easy" (areas by count), "Budget for a drink" (under 45.000 ₫, 45.000 ₫ to 55.000 ₫, 55.000 ₫ or more, with counts) and "Favourites and things to avoid" (each person's favourite drinks and allergies highlighted) complete the page.
6. The aggregates come from the server, only for the meetup's Organizer (and Admin). Figures equal the responses; times are Vietnam time.
7. `/survey?m=<id>` for a meetup the person cannot read at all (not the organizer and no response of theirs; the server answers 404, `meetups` MEET-004.2) behaves as if `?m=` were absent: the default meetup is shown, or the "No answers yet" no-meetup card when they have none. A meetup the person can read but does not organise (they answered as a member) is listed in the selector, and its aggregate answers 403, so the page shows "No answers yet" with the no-meetup line and no figures.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No meetups | `/survey` opens | The "No answers yet" card with the no-meetup line |
| AC-2 | A meetup without responses | `/survey?m=<id>` opens | The invite-link line and "Copy link" show |
| AC-3 | 4 responses, 3 Going | The page opens | "Answers in" counts 4 and "Going" counts 3 |
| AC-4 | Slot A free for 3 people, slot B for 2 | The card renders | A is marked "Best fit" and its bar is longer |
| AC-5 | Equal counts | The card renders | The earlier slot carries "Best fit" |
| AC-6 | A slot nobody chose | The card renders | It reads "Nobody yet" |
| AC-7 | Budgets 40.000, 50.000, 60.000 ₫ | The card renders | Each band counts 1 |
| AC-8 | A response with allergies "peanuts" | The page renders | The allergies appear beside that person |
| AC-9 | Organizer B (not organiser) | Requests the aggregate | 403 |
| AC-10 | Three areas named | The page renders | "Where is easy" lists each with its count |
| AC-11 | The page | A different meetup is chosen in the selector | The address gets `?m=<id>` and the figures change |

**Requirement SURV-007 — Lock final time and venue**

*As an* Organizer, *I want* to lock the time and café, *so that* everyone knows when and where.

Behaviour:

1. The card "Lock in" shows "Time" (the selected slot, "—" when none) and "Café" (a choice among the proposed cafés, showing "name · area"; every venue when none was proposed) and the button "Lock in time and venue", plus the line "After locking, everyone can add it to their calendar and you can open drink orders."
2. Pressing it sets the meetup's chosen time, venue and day and moves a surveying meetup to Locked; a green banner "Locked: <date, time> at <café>." appears and the button reads "Locked in", disabled; the slot choice and café choice are disabled.
3. A non-organizer sees "Only the organizer can lock in the time and café." instead of the button.
4. The server accepts only a slot among the proposed slots and a café among the proposed cafés (else 422). A second lock before orders are locked is accepted by the API and simply replaces the chosen time, café and day; nothing about the earlier values is recorded or shown, and the design offers no control for it. After "Lock orders" it is refused.
5. The invite pages then show the locked time and café, and the guest's slot voting is closed (SURV-003).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A surveying meetup, best slot selected | "Lock in time and venue" is pressed | The banner containing "Locked:" shows, the stage is Locked in, the button reads "Locked in" and is disabled |
| AC-2 | The locked meetup | `/join/<code>` opens | The banner shows the locked day, time and café |
| AC-3 | A lock request with a time not among the slots | It is sent | 422 and nothing changes |
| AC-4 | A lock request with a café not proposed | It is sent | 422 |
| AC-5 | Organizer B | Presses lock or calls the endpoint | The button is absent with the line "Only the organizer can lock in the time and café."; the endpoint answers 403 |
| AC-6 | Orders are locked | A re-lock is sent | Refused with a message |
| AC-7 | A locked meetup, orders not locked | A re-lock with another slot is sent | Accepted, and the meetup's chosen time is the new slot |
| AC-8 | The card | It renders | The "After locking" line shows |
| AC-9 | No slot selected | The card renders | The button is disabled |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Empty name, no RSVP | Refused before saving; the first invalid field is focused |
| Boundary | Name/area/favourites/allergies at max and one past | Accepted at the limit; refused past it naming the field |
| Not found | Unknown invite code | "This invite link is not valid" |
| Not permitted | Edit another's answer; read aggregates or lock as non-organizer | 403 |
| Conflict | Two guests answer at once | Both are stored; one person's answer is never overwritten by another's |
| Upstream failure | Save fails | The error message is shown and the form keeps its values |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| meetup | ref | yes | From the invite code |
| member | ref | no | Signed-in members only |
| name | text | yes | ≤ 80 |
| rsvp | going / not_going / pending | yes | |
| free_slots | list | no | Subset of the meetup's slots; closed after lock |
| area, favourites, allergies | text | no | ≤ 60, 120, 120 |
| budget | price | no | VND whole |
| reminder_channel, reminder_contact | email/zalo, text | no | ≤ 8, ≤ 120; contact private |
| personal token | secret | yes | Unguessable; returned only on create |
| chosen_slot, venue, date | on meetup | on lock | Slot ∈ slots, venue ∈ venue_options |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Invite page | `/join/:code`: banner, steps, answers, drink, calendar, owed | SURV-001 … SURV-005 | default, saved (the "saved" panel), missing (invalid link) |
| Survey | `/survey`: figures, slots, lock, preferences | SURV-006, SURV-007 | default, no answers, no meetup |
| Reminders card | on `/` and `/meetups/:id` | SURV-008 | default, waiting for the locked time |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Privacy | The personal token is unguessable (≥ 128 bits); reminder contact visible only to its owner, the Organizer and Admin |
| Localisation | Slots and reminder times in GMT+7 with no browser zone shift |
| Accessibility | RSVP and slot toggles use `aria-pressed`; the slot list is a radio group in a fieldset with a legend |
| Responsive | The invite page works at 320px with no horizontal scroll |
| Performance | The aggregate answers within 500 ms at p95 for 200 responses |

## 7. Dependencies and assumptions

- **Depends on:** `meetups` (meetup, code), `data` (responses API), `drinks` (picker), `billing` (calendar and owed cards).
- **Assumption:** the design's mock stores the response id in the personal link; the build replaces it with a private token and never exposes other responses' ids as edit rights.

| Open question | Proposed default | Who decides |
|---|---|---|
| The plan lets an organizer re-lock until orders are locked; the design disables the lock after the first press | Follow the design in the UI; API permits a re-lock (replacing the values, no history) until orders are locked | Stakeholder |
| Reminders by email or Zalo need an email service and a Zalo account | Preference and schedule stored and shown; sending offered after launch | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Invite page: guest survey answers, RSVP and reminder choice: responses | SURV-001 … SURV-005, SURV-008 | `test-cases/invite-page-guest-survey.md` |
| Survey results by time slot and lock final time and venue | SURV-006, SURV-007 | `test-cases/survey-results-and-lock.md` |
