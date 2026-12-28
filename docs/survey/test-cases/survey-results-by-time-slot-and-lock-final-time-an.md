# Test cases — Survey results by time slot and lock final time and venue

Module: `survey` · Requirements: SURV-006, SURV-007 (SRS §4.2) · Story: `docs/survey/stories/survey-results-by-time-slot-and-lock-final-time-an.md` · Priority: P1
Contract: `docs/architecture/services.md` §3.9 (`POST /v1/meetups/{id}/lock`), §3.10 (`GET /v1/invites/{code}`), §3.13 (`PUT /v1/responses/{id}`), §3.14 (`GET /v1/meetups/{id}/survey-results`), §2.3–2.5 (error envelope, closed codes, unknown-field rule).

Risk level: **high** for the lock (it writes the meetup's time and venue that every guest sees, and it is refused after orders lock) and for the aggregate's permissions; **medium** for the page copy and the empty states.

## Fixtures and roles

Every case says what it starts from. These names are used throughout.

- **ORG** — the organizer account from `ORGANIZER_EMAIL` / `ORGANIZER_PASSWORD`, signed in with `POST /v1/sessions`. Organiser of meetup **M-VOTE**.
- **ORG-B** — a second organizer account, created with `POST /v1/accounts` (`organizer-b-{{unique}}@example.com`). Organises nothing of ORG's. Where a case says "ORG-B has a response in M-VOTE", the response is made by its session (a member answer).
- **ORG-EMPTY** — a new organizer account created with `POST /v1/accounts` that has no meetups.
- **ADMIN** — the account from `ADMIN_EMAIL` / `ADMIN_PASSWORD`.
- **M-VOTE** — created by ORG with `POST /v1/meetups`: name `Survey fixture {{unique}}`, slots `["2026-12-31T10:00","2026-12-30T15:00","2026-12-31T19:00"]` (A = `2026-12-30T15:00`, B = `2026-12-31T10:00`, C = `2026-12-31T19:00`), `venue_options` `["v-hem-xanh","v-tra-chieu"]` (seed names: Hẽm Xanh Coffee, area Bình Thạnh; Trà Chiều 27, area District 3). Then four answers created by `POST /v1/responses` with its `invite_code`:
  - **Tuan**: rsvp `going`, free_slots A and B, area `District 3`, budget `40000`, favourites `Cà phê muối`, allergies `peanuts`.
  - **An**: rsvp `going`, free_slots A, area `District 3`, budget `50000`, favourites `Trà đào`.
  - **Binh**: rsvp `going`, free_slots A, area `Bình Thạnh`, budget `60000`.
  - **Chi**: rsvp `not_going`, free_slots `[]`, no area, no budget.
  
  Then `invited` is set to `6` with `set_db_state` (the design's invited count; the meetup is otherwise created with 0). Expected aggregate for M-VOTE: `invited_n` 6, `responses` 4, `going` 3, `not_going` 1; slot A free 3 of people 3 (Tuan, An, Binh); slot B free 1 of people 3 (Tuan); slot C free 0; `easiest_area` District 3 count 2; `budget` min 40000, max 60000, bands 1 / 1 / 1; `preferences` lists Tuan (`Cà phê muối`, `peanuts`) and An (`Trà đào`).
- **M-SURVEY** — a meetup in stage `surveying`, created by ORG with the same slots and venue options as M-VOTE and **no responses**. Its `chosen_slot` is null.

Where a Given says "the database refuses connections", the tester uses `set_db_available` to take the database away while the backend keeps running, and restores it at the end of the case.

## Coverage map

| Criterion | Cases |
|---|---|
| SC-1 | C-01 |
| SC-2 | C-02, C-03 |
| SC-3 | C-04, C-05 |
| SC-4 | C-06 |
| SC-5 | C-07 |
| SC-6 | C-08 |
| SC-7 | C-09 |
| SC-8 | C-10 |
| SC-9 | C-11 |
| SC-10 | C-12 |
| SC-11 | C-13 |
| SC-12 | C-14, C-15 |
| SC-13 | C-16 |
| SC-14 | C-17, C-18 |
| SC-15 | C-19, C-20 |
| SC-16 | C-21 |
| SC-17 | C-22, C-23 |
| SC-18 | C-24 (p95 latency: see Not checked here) |
| SC-19 | C-26 |
| SC-20 | C-27 |
| SC-21 | C-28 |
| SC-22 | C-29, C-30 |
| SC-23 | C-31, C-32 |
| SC-24 | C-33 |
| SC-25 | C-34 |
| SC-26 | C-35, C-36 |
| SC-27 | C-37 |
| SC-28 | C-38 |
| SC-29 | C-39, C-40 |
| SC-30 | C-41, C-42 |
| Contract §3.9 / §2.5 (lock) | C-43, C-44, C-45, C-46 |
| Contract §3.14 (aggregate) | C-47, C-48, C-49 |

## Survey results page (`/survey`)

**Scenario**: C-01 — an organizer with no meetups sees the no-meetup card
**Given**: ORG-EMPTY is signed in and has no meetups
**When**: the organizer opens `/survey`
**Then**: the card "No answers yet" shows the sentence "There is no meetup to read yet. Start one and send the invite link." and no figure row ("Answers in", "Going", "Easiest area", "Middle budget") is on the page
Traces: SC-1 (SURV-006 AC-1)
Check: render_url

**Scenario**: C-02 — a meetup with no responses shows the invite-link line
**Given**: ORG is signed in; M-SURVEY exists with no responses
**When**: the organizer opens `/survey?m=<M-SURVEY id>`
**Then**: the page shows "Nobody has answered yet. Send the invite link to your group." and a button "Copy link"; no figure row is shown
Traces: SC-2 (SURV-006 AC-2)
Check: render_url

**Scenario**: C-03 — "Copy link" copies the meetup's invite link
**Given**: ORG is on `/survey?m=<M-SURVEY id>` as in C-02; the meetup's `invite_code` is read from `GET /v1/meetups/<M-SURVEY id>`
**When**: the organizer presses "Copy link"
**Then**: the clipboard holds the link `/join/<invite_code>` on the app's origin
Traces: SC-2 (SURV-006 AC-2)
Check: interact_page
Note: if the browser clipboard cannot be read by the tool, the clipboard part is reported UNVERIFIED with that reason; the button's presence and its click are still checked.

**Scenario**: C-04 — the figure row counts answers and Going
**Given**: ORG is signed in; M-VOTE has the four answers and `invited` 6 (Fixtures)
**When**: the organizer opens `/survey?m=<M-VOTE id>`
**Then**: the figure "Answers in" shows 4 with the text "of 6 invited"; "Going" shows 3 with "1 not going"; "Easiest area" shows "District 3" with "Named by 2"; "Middle budget" shows "40.000 ₫" and "60.000 ₫"
Traces: SC-3 (SURV-006 AC-3), SC-4 (SURV-006 AC-3)
Check: render_url

**Scenario**: C-05 — "of N invited" uses the larger of invited and responses
**Given**: ORG is signed in; M-VOTE has the four answers, and `invited` is set to 2 with `set_db_state` (restored to 6 at the end of the case)
**When**: the organizer opens `/survey?m=<M-VOTE id>`
**Then**: "Answers in" shows 4 with the text "of 4 invited" (N = max(2, 4))
Traces: SC-3 (SURV-006 AC-3)
Check: render_url

**Scenario**: C-06 — the middle budget is the lowest to highest budget in VND format
**Given**: ORG is signed in; M-VOTE has the four answers (budgets 40000, 50000, 60000; Chi has none)
**When**: the organizer opens `/survey?m=<M-VOTE id>`
**Then**: "Middle budget" reads "40.000 ₫" to "60.000 ₫" with the amounts formatted as VND with dots and the ₫ sign, and no amount is shown without the ₫ sign
Traces: SC-4 (SURV-006 AC-3)
Check: render_url

**Scenario**: C-07 — each proposed slot shows a radio, the long date and time, a bar, the free count and the names
**Given**: ORG is signed in; M-VOTE has the four answers (Fixtures)
**When**: the organizer opens `/survey?m=<M-VOTE id>` and reads "Who is free, by time slot"
**Then**: there are three rows, one per proposed slot, each with a radio input (the radios form a radio group); row A shows the date "30 December 2026" and the time "15:00"; row B shows "31 December 2026" and "10:00"; row C shows "31 December 2026" and "19:00"; row A reads "3 free / 3 people going or undecided" in the design's form and lists "Tuan", "An" and "Binh"; row B lists "Tuan" only
Traces: SC-5 (SURV-006 AC-4)
Check: interact_page

**Scenario**: C-08 — the slot with the most free people is "Best fit" and has the longer bar
**Given**: as C-07 (A free 3, B free 1)
**When**: the organizer opens `/survey?m=<M-VOTE id>`
**Then**: row A carries the text "Best fit" and row B does not; the bar element in row A (`[role=progressbar]` within the row) has a computed width greater than the bar in row B
Traces: SC-6 (SURV-006 AC-4)
Check: measure_styles
Note: the build must give each bar `role="progressbar"`; without it the bar cannot be measured and this case is UNVERIFIED.

**Scenario**: C-09 — on a tie, the earlier slot in time carries "Best fit"
**Given**: ORG is signed in; a meetup M-TIE with slots proposed in the order `["2026-12-31T10:00","2026-12-30T15:00"]` (B listed first; A, `2026-12-30T15:00`, is earlier in time) and four going answers: Tuan free for A, An free for A, Binh free for B, Dung free for B (so A and B are each free for 2)
**When**: the organizer opens `/survey?m=<M-TIE id>`
**Then**: "Best fit" is shown on row A (`30 December 2026, 15:00`), the earlier slot in time, and not on row B
Traces: SC-7 (SURV-006 AC-5)
Check: interact_page

**Scenario**: C-10 — a slot nobody chose reads "Nobody yet" and no slot is "Best fit" when no one is free
**Given**: as C-07 (row C has no free people)
**When**: the organizer opens `/survey?m=<M-VOTE id>`
**Then**: row C reads "Nobody yet" and shows no names; "Best fit" is on row A only
Traces: SC-8 (SURV-006 AC-6)
Check: render_url

**Scenario**: C-11 — the explanation line and the "Open the meetup" menu link
**Given**: ORG is signed in; M-VOTE is open at `/survey?m=<M-VOTE id>`
**When**: the organizer reads the slot card, then opens its card menu
**Then**: the line "Each bar is the people who said they are free. Choose the slot to lock." is shown above the rows; the menu contains "Open the meetup" and its link address ends with `/meetups/<M-VOTE id>`
Traces: SC-9 (SURV-006 AC-4)
Check: interact_page

**Scenario**: C-12 — "Where is easy" lists each area with its count, highest first
**Given**: ORG is signed in; M-AREAS is a meetup with four answers: three name "District 3", two name "Bình Thạnh", one names "District 1" (three areas named)
**When**: the organizer opens `/survey?m=<M-AREAS id>`
**Then**: "Where is easy" lists "District 3" with 3, then "Bình Thạnh" with 2, then "District 1" with 1, in that order
Traces: SC-10 (SURV-006 AC-10)
Check: render_url

**Scenario**: C-13 — the three budget bands count each answer once, and the band edges fall where the SRS puts them
**Given**: ORG is signed in; M-BUDGET has five answers with budgets 40000, 50000, 60000 (one each) — then a second meetup M-EDGE with four answers at budgets 44999, 45000, 54999 and 55000
**When**: the organizer opens `/survey?m=<M-BUDGET id>`, then `/survey?m=<M-EDGE id>`
**Then**: on M-BUDGET the bands read "under 45.000 ₫" 1, "45.000 ₫ to 55.000 ₫" 1 and "55.000 ₫ or more" 1; on M-EDGE they read "under 45.000 ₫" 1, "45.000 ₫ to 55.000 ₫" 2 (45000 and 54999) and "55.000 ₫ or more" 1 (55000)
Traces: SC-11 (SURV-006 AC-7)
Check: render_url

**Scenario**: C-14 — allergies are shown beside the person's name with their favourite drinks
**Given**: ORG is signed in; M-VOTE is open (Tuan: favourites `Cà phê muối`, allergies `peanuts`)
**When**: the organizer reads "Favourites and things to avoid"
**Then**: the row for Tuan shows the name "Tuan", the favourite "Cà phê muối" and the allergy "peanuts" in the same row
Traces: SC-12 (SURV-006 AC-8)
Check: render_url

**Scenario**: C-15 — the allergy is highlighted, not plain text
**Given**: as C-14
**When**: the organizer reads Tuan's row
**Then**: the element whose text is "peanuts" has a computed background colour that differs from the computed background of Tuan's name element in the same row
Traces: SC-12 (SURV-006 AC-8)
Check: measure_styles

**Scenario**: C-16 — choosing another meetup changes the address and the figures
**Given**: ORG organises two meetups: M-VOTE (with the four answers, invited 6) and M-OTHER (surveying, one answer by Hoa, going, free for slot A); the page is open at `/survey?m=<M-VOTE id>`
**When**: the organizer selects M-OTHER in "Choose a meetup"
**Then**: the address contains `?m=<M-OTHER id>`; "Answers in" now shows 1 "of N invited" for M-OTHER and no longer shows 4
Traces: SC-13 (SURV-006 AC-11)
Check: interact_page

**Scenario**: C-17 — with no `?m=`, the first surveying meetup is shown
**Given**: ORG organises M-VOTE (surveying) and an older meetup M-OLD set to status `settled` with `set_db_state`
**When**: the organizer opens `/survey` with no `m` in the address
**Then**: the selector shows M-VOTE's name and the page shows its figures (Answers in 4 …), not M-OLD's
Traces: SC-14 (SURV-006 behaviour 1)
Check: render_url

**Scenario**: C-18 — with no surveying or locked meetup, the newest by date is shown
**Given**: ORG organises two meetups, both with status `settled` by `set_db_state`: M-OLD dated `2026-06-13` and M-NEW dated `2026-12-04`
**When**: the organizer opens `/survey` with no `m`
**Then**: the selector shows M-NEW's name ("newest" is read as the later `date`; see Ambiguities)
Traces: SC-14 (SURV-006 behaviour 1)
Check: render_url

**Scenario**: C-19 — `?m=` for a meetup the person cannot read shows the default meetup
**Given**: ORG is signed in and organises M-VOTE; meetup M-FOREIGN is organised by ORG-B and ORG has no response in it
**When**: the organizer opens `/survey?m=<M-FOREIGN id>`
**Then**: the page behaves as if `m` were absent: M-VOTE's name and figures show; no error text and no "Nobody has answered" card
Traces: SC-15 (SURV-006 behaviour 7)
Check: render_url

**Scenario**: C-20 — the server answers 404 for a meetup the person cannot read
**Given**: ORG is signed in; M-FOREIGN as in C-19
**When**: ORG sends `GET /v1/meetups/<M-FOREIGN id>/survey-results`
**Then**: `404` with body `error.code` `NOT_FOUND`; the body contains no figure, slot or name
Traces: SC-15 (SURV-006 behaviour 7); contract (GET /v1/meetups/{id}/survey-results)
Check: fetch_url

**Scenario**: C-21 — a meetup the person answered but does not organise is listed and shows no figures
**Given**: ORG-B has a response in M-VOTE (a member answer, rsvp going); M-VOTE is organised by ORG
**When**: ORG-B opens `/survey` and opens "Choose a meetup"
**Then**: M-VOTE is listed in the selector; the page shows "No answers yet" with the line "There is no meetup to read yet. Start one and send the invite link." and no figure row, no slot rows and no preference rows
Traces: SC-16 (SURV-006 behaviour 7)
Check: interact_page

**Scenario**: C-22 — the aggregate is refused to an organizer who is not the organizer and has an answer there
**Given**: ORG-B has a response in M-VOTE (as in C-21)
**When**: ORG-B sends `GET /v1/meetups/<M-VOTE id>/survey-results`
**Then**: `403` with `error.code` `PERMISSION_DENIED`; the body contains no figure
Traces: SC-17 (SURV-006 AC-9); contract (GET /v1/meetups/{id}/survey-results)
Check: fetch_url

**Scenario**: C-23 — the aggregate needs a session, and an Admin reads any meetup's aggregate
**Given**: M-VOTE exists; no session
**When**: (1) an anonymous request sends `GET /v1/meetups/<M-VOTE id>/survey-results`; (2) ADMIN signs in and sends the same request
**Then**: (1) `401` with `error.code` `UNAUTHENTICATED`; (2) `200` with the aggregate body of §3.14 (`meetup_id`, `invited_n`, `responses`, `going`, `not_going`, `easiest_area`, `budget`, `slots`, `areas`, `preferences`)
Traces: SC-17 (SURV-006 AC-9); contract (GET /v1/meetups/{id}/survey-results)
Check: fetch_url

**Scenario**: C-24 — the aggregate's counts, names, areas, budgets and free lists equal the stored answers
**Given**: M-VOTE with the four answers and invited 6 (Fixtures); Chi is `not_going` and has no free slots
**When**: ORG sends `GET /v1/meetups/<M-VOTE id>/survey-results`
**Then**: `200`; `invited_n` 6, `responses` 4, `going` 3, `not_going` 1; `slots` in proposed order, each entry carrying: the slot `2026-12-30T15:00` has `free` 3, `people` 3, `names` ["Tuan","An","Binh"], `is_best_fit` true; `2026-12-31T10:00` has `free` 1, `people` 3, `names` ["Tuan"], `is_best_fit` false; `2026-12-31T19:00` has `free` 0, `is_best_fit` false; `easiest_area` {area "District 3", count 2}; `budget` min 40000, max 60000, bands counts 1, 1, 1; Chi is not counted in `people`
Traces: SC-18 (SURV-006 behaviour 6); contract (GET /v1/meetups/{id}/survey-results)
Check: fetch_url

**Scenario**: C-25 — a meetup with no answers returns zero counts and every slot at zero
**Given**: M-SURVEY (no responses)
**When**: ORG sends `GET /v1/meetups/<M-SURVEY id>/survey-results`
**Then**: `200` with `responses` 0, `going` 0, `not_going` 0, `easiest_area` null, `budget.min` and `budget.max` null; each entry of `slots` has `free` 0, `people` 0, `names` [] and `is_best_fit` false
Traces: SC-2 (SURV-006 AC-2); contract (GET /v1/meetups/{id}/survey-results)
Check: fetch_url

## Lock in card and locking (`/survey`, `POST /v1/meetups/{id}/lock`)

**Scenario**: C-26 — the lock card shows the time, the café choice and the note
**Given**: ORG is signed in; M-VOTE is `surveying` with no chosen slot, venue options Hẽm Xanh Coffee and Trà Chiều 27
**When**: the organizer opens `/survey?m=<M-VOTE id>` and reads "Lock in"
**Then**: the card shows "Time" with "—"; "Café" with a choice whose options read "Hẽm Xanh Coffee · Bình Thạnh" and "Trà Chiều 27 · District 3"; the line "After locking, everyone can add it to their calendar and you can open drink orders."; and the button "Lock in time and venue"
Traces: SC-19 (SURV-007 AC-8)
Check: interact_page

**Scenario**: C-27 — the lock button is disabled until a slot is selected
**Given**: as C-26
**When**: the organizer has not selected a slot and reads the lock card
**Then**: the button "Lock in time and venue" is disabled
Traces: SC-20 (SURV-007 AC-9)
Check: interact_page

**Scenario**: C-28 — locking the chosen slot and café shows the banner and the locked state
**Given**: as C-26, and the organizer selects slot A (`30 December 2026, 15:00`) and the café "Hẽm Xanh Coffee"
**When**: the organizer presses "Lock in time and venue"
**Then**: a green banner reads "Locked: 30 December 2026, 15:00 at Hẽm Xanh Coffee."; the stage reads Locked; the button reads "Locked in" and is disabled; the slot radios and the café choice are disabled
Traces: SC-21 (SURV-007 AC-1)
Check: interact_page

**Scenario**: C-29 — the locked state survives a reload of `/survey`
**Given**: M-VOTE is locked on slot A at Hẽm Xanh Coffee as in C-28
**When**: the organizer reloads `/survey?m=<M-VOTE id>`
**Then**: the green banner "Locked: 30 December 2026, 15:00 at Hẽm Xanh Coffee." is shown again; the button reads "Locked in" and is disabled
Traces: SC-22 (SURV-007 behaviour 2)
Check: interact_page

**Scenario**: C-30 — the lock writes the chosen time, venue, day and status
**Given**: M-VOTE is `surveying` with `chosen_slot` null (as C-26)
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`, then `GET /v1/meetups/<M-VOTE id>`
**Then**: the lock answers `200` with a `Meetup` whose `status` is `locked`, `chosen_slot` `2026-12-30T15:00`, `venue` `v-hem-xanh`, `date` `2026-12-30`; the `GET` returns the same four values
Traces: SC-22 (SURV-007 behaviour 2); contract (POST /v1/meetups/{id}/lock)
Check: fetch_url

**Scenario**: C-31 — after locking, the guest's invite data shows the locked time and café
**Given**: M-VOTE is locked on `2026-12-30T15:00` at `v-hem-xanh` (as C-30); its invite code is known
**When**: a request sends `GET /v1/invites/<invite_code>` with no token
**Then**: `200`; the `meetup` object has `status` `locked` and `chosen_slot` `2026-12-30T15:00`; `venue` is `{id "v-hem-xanh", name "Hẽm Xanh Coffee", area "Bình Thạnh"}`
Traces: SC-23 (SURV-007 AC-2); contract (GET /v1/invites/{code})
Check: fetch_url
Note: the banner's rendering on `/join/<code>` belongs to the invite-page story and is listed under Not checked here.

**Scenario**: C-32 — after locking, a guest's slot vote is refused
**Given**: M-VOTE is locked on `2026-12-30T15:00`; a guest created before the lock has the personal token T from `POST /v1/responses` (rsvp `going`, free_slots `[]`)
**When**: the guest sends `PUT /v1/responses/<response id>` with header `X-Guest-Token: T` and body `{"free_slots":["2026-12-31T10:00"]}`
**Then**: `409` with `error.code` `CONFLICT` and `details[0].code` `SLOTS_CLOSED`; the stored free slots are unchanged (still `[]`)
Traces: SC-23 (SURV-007 behaviour 5, SURV-003 behaviour 3); contract (PUT /v1/responses/{id})
Check: fetch_url

**Scenario**: C-33 — a lock with a time that was not proposed is refused and changes nothing (API only: the lock card offers only proposed slots, so a visitor cannot send this; the page-side guard is C-28)
**Given**: M-VOTE is `surveying`, `chosen_slot` null
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2026-12-31T21:00","venue":"v-hem-xanh"}`, then `GET /v1/meetups/<M-VOTE id>`
**Then**: the lock answers `422` with `error.code` `VALIDATION_FAILED` and `details[0]` = `{field "slot", code "NOT_IN_SET"}`; the `GET` shows `status` `surveying`, `chosen_slot` null, `venue` null
Traces: SC-24 (SURV-007 AC-3); contract (POST /v1/meetups/{id}/lock)
Check: fetch_url

**Scenario**: C-34 — a lock with a café that was not proposed is refused and changes nothing
**Given**: M-VOTE is `surveying` with venue options `v-hem-xanh` and `v-tra-chieu`, `chosen_slot` null
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2026-12-30T15:00","venue":"v-nha-rang"}` (a seeded café that is not among the proposed ones), then `GET /v1/meetups/<M-VOTE id>`
**Then**: the lock answers `422` with `details[0]` = `{field "venue", code "NOT_IN_SET"}`; the `GET` shows `status` `surveying`, `chosen_slot` null, `venue` null
Traces: SC-25 (SURV-007 AC-4); contract (POST /v1/meetups/{id}/lock)
Check: fetch_url

**Scenario**: C-35 — a non-organizer participant sees the non-organizer line instead of the button
**Given**: ORG-B has a response in M-VOTE (as in C-21)
**When**: ORG-B opens `/survey?m=<M-VOTE id>` and reads the lock area
**Then**: the text "Only the organizer can lock in the time and café." is shown; no "Lock in time and venue" button is on the page
Traces: SC-26 (SURV-007 AC-5)
Check: interact_page
Note: whether the lock card renders at all for a non-organiser participant is an open question (Ambiguities 2); the case follows SC-26.

**Scenario**: C-36 — the lock endpoint refuses a non-organizer participant (403) and an anonymous caller (401)
**Given**: ORG-B has a response in M-VOTE; M-VOTE is `surveying`, `chosen_slot` null
**When**: (1) ORG-B sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh"}`; (2) an anonymous request sends the same body
**Then**: (1) `403` with `error.code` `PERMISSION_DENIED`; (2) `401` with `error.code` `UNAUTHENTICATED`; in both the `GET` of M-VOTE still shows `chosen_slot` null
Traces: SC-26 (SURV-007 AC-5); contract (POST /v1/meetups/{id}/lock)
Check: fetch_url

**Scenario**: C-37 — a second lock before orders are locked replaces the values and keeps no history
**Given**: M-VOTE is locked on `2026-12-30T15:00` at `v-hem-xanh`, `orders_locked` false
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2026-12-31T10:00","venue":"v-tra-chieu"}`, then `GET /v1/meetups/<M-VOTE id>`
**Then**: the lock answers `200`; the `GET` shows `chosen_slot` `2026-12-31T10:00`, `venue` `v-tra-chieu`, `date` `2026-12-31`, `status` `locked`; the meetup body has no field that keeps the earlier values (no history key)
Traces: SC-27 (SURV-007 AC-7); contract (POST /v1/meetups/{id}/lock)
Check: fetch_url

**Scenario**: C-38 — a lock is refused once orders are locked, and nothing changes
**Given**: M-VOTE is locked on `2026-12-30T15:00` at `v-hem-xanh`; the orders-locked flag is set with `set_db_state` (`orders_locked` true, status `ordering`)
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2026-12-31T10:00","venue":"v-tra-chieu"}`, then `GET /v1/meetups/<M-VOTE id>`
**Then**: the lock answers `409` with `error.code` `CONFLICT`, `details[0].code` `ORDERS_LOCKED` and a non-empty `error.message`; the `GET` still shows `chosen_slot` `2026-12-30T15:00` and `venue` `v-hem-xanh`
Traces: SC-28 (SURV-007 AC-6); contract (POST /v1/meetups/{id}/lock)
Check: fetch_url
Note: the drinks story owns the real order-lock; the case sets the flag directly so it does not depend on that story being merged.

**Scenario**: C-39 — a stored lock reads back as Vietnam time with no zone shift (boundary: after midnight)
**Given**: M-VOTE is `surveying`; a slot `2027-01-01T00:30` is added with `set_db_state` to the proposed slots (restored at the end)
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2027-01-01T00:30","venue":"v-hem-xanh"}`
**Then**: `200`; `chosen_slot` is `2027-01-01T00:30` and `date` is `2027-01-01`, exactly as sent, with no shift to the previous day
Traces: SC-29 (SURV-007 behaviour 2, NFR Localisation)
Check: fetch_url

**Scenario**: C-40 — the locked time shows as Vietnam time on the page and in the banner
**Given**: M-VOTE is `surveying` with the slot `2027-01-01T00:30` added (as C-39, before C-39's lock is sent), and the page is opened from a browser whose clock zone is not Vietnam's
**When**: ORG locks slot `2027-01-01T00:30` at `v-hem-xanh` from `/survey?m=<M-VOTE id>`
**Then**: the banner reads "Locked: 1 January 2027, 00:30 at Hẽm Xanh Coffee." and the slot row reads "1 January 2027" and "00:30"
Traces: SC-29 (NFR Localisation)
Check: render_url
Note: the browser zone is the tester's environment; if it cannot be set, the case still checks the page shows the stored wall-clock time.

**Scenario**: C-41 — a failed lock keeps the selection and shows an error
**Given**: ORG is on `/survey?m=<M-VOTE id>` with slot B selected and café "Trà Chiều 27" selected, M-VOTE `surveying`; the database is then made to refuse connections with `set_db_available` (off)
**When**: the organizer presses "Lock in time and venue"
**Then**: an error message is shown (the request is answered `503` `UNAVAILABLE`); the banner "Locked:" is not shown; slot B's radio is still checked; the café is still "Trà Chiều 27"; the button reads "Lock in time and venue" and is enabled again. The database is restored with `set_db_available` (on) at the end
Traces: SC-30 (SURV-006 / SURV-007 failure)
Check: interact_page
Note: the error copy is not fixed by the design; the case checks that a message is shown, not its wording.

**Scenario**: C-42 — the survey page shows an error in place of the figures when the aggregate cannot load
**Given**: M-VOTE with its answers; the database is made to refuse connections with `set_db_available` (off) before the page loads; ORG is signed in
**When**: the organizer opens `/survey?m=<M-VOTE id>`
**Then**: an error message is shown on the page and no figure row, slot rows or lock card show stale numbers; the page does not show a blank screen. The database is restored with `set_db_available` (on) at the end
Traces: SC-30 (SURV-006 failure)
Check: render_url

## Contract rules for the lock and aggregate endpoints

**Scenario**: C-43 — an unknown body field is refused with 400 and nothing changes
**Given**: M-VOTE is `surveying`, `chosen_slot` null
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":"2026-12-30T15:00","venue":"v-hem-xanh","note":"x"}`, then `GET /v1/meetups/<M-VOTE id>`
**Then**: `400` with `error.code` `MALFORMED_REQUEST` and `details[0]` = `{field "note", code "UNKNOWN_FIELD"}`; the `GET` shows `chosen_slot` null
Traces: contract (POST /v1/meetups/{id}/lock; §2.5 unknown-field rule)
Check: fetch_url

**Scenario**: C-44 — a missing slot or venue is refused with 422
**Given**: M-VOTE is `surveying`
**When**: ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"venue":"v-hem-xanh"}` (no slot); then the same with `{"slot":"2026-12-30T15:00"}` (no venue)
**Then**: each answers `422` with `error.code` `VALIDATION_FAILED` and `details` naming `slot` (code `REQUIRED`) for the first and `venue` (code `REQUIRED`) for the second; `chosen_slot` stays null
Traces: contract (POST /v1/meetups/{id}/lock)
Check: fetch_url

**Scenario**: C-45 — a wrong type, or a missing JSON content type, is refused with 400
**Given**: M-VOTE is `surveying`
**When**: (1) ORG sends `POST /v1/meetups/<M-VOTE id>/lock` with `{"slot":20261230,"venue":"v-hem-xanh"}` (`slot` as a number); (2) ORG sends the valid body with `Content-Type: text/plain`
**Then**: (1) `400` with `error.code` `MALFORMED_REQUEST` and `details[0].code` `INVALID_TYPE` naming `slot`; (2) `400` with `error.code` `MALFORMED_REQUEST`; `chosen_slot` stays null in both
Traces: contract (POST /v1/meetups/{id}/lock; §2.1 content type)
Check: fetch_url

**Scenario**: C-46 — the session is checked before the body is read
**Given**: M-VOTE is `surveying`; no session
**When**: an anonymous request sends `POST /v1/meetups/<M-VOTE id>/lock` with the unknown field `note` in the body
**Then**: `401` with `error.code` `UNAUTHENTICATED` (not 400); nothing changes
Traces: contract (POST /v1/meetups/{id}/lock; §2.2 enforcement order)
Check: fetch_url

**Scenario**: C-47 — the aggregate with no database connection answers 503
**Given**: M-VOTE exists; the database is made to refuse connections with `set_db_available` (off); ORG is signed in
**When**: ORG sends `GET /v1/meetups/<M-VOTE id>/survey-results`
**Then**: `503` with `error.code` `UNAVAILABLE`; the body contains no figure. The database is restored with `set_db_available` (on) at the end
Traces: contract (GET /v1/meetups/{id}/survey-results; §2.3 baseline 503)
Check: fetch_url

**Scenario**: C-48 — the aggregate of a meetup with no organizer session answers 401, and a malformed meetup id answers 404
**Given**: M-VOTE exists
**When**: (1) an anonymous request sends `GET /v1/meetups/<M-VOTE id>/survey-results`; (2) ORG sends `GET /v1/meetups/does-not-exist/survey-results`
**Then**: (1) `401` with `error.code` `UNAUTHENTICATED`; (2) `404` with `error.code` `NOT_FOUND`
Traces: contract (GET /v1/meetups/{id}/survey-results)
Check: fetch_url

**Scenario**: C-49 — a non-organizer participant reading the aggregate of M-VOTE is refused, and a non-participant gets 404
**Given**: ORG-B has a response in M-VOTE (as C-21); ORG-B also has no response in M-FOREIGN (organised by ORG-EMPTY)
**When**: ORG-B sends `GET /v1/meetups/<M-VOTE id>/survey-results`, then `GET /v1/meetups/<M-FOREIGN id>/survey-results`
**Then**: the first answers `403` `PERMISSION_DENIED` (C-22); the second answers `404` `NOT_FOUND`, because the meetup is not visible to ORG-B (SURV-006 behaviour 7)
Traces: contract (GET /v1/meetups/{id}/survey-results; SURV-006 behaviour 7)
Check: fetch_url
Note: this is the case the Ambiguities section is about; the SC-17 and SC-26 wording says 403 for a non-participant too.

## Not checked here

- **SC-18, p95 under 500 ms at 200 responses** — no instrument in this pipeline sends 200 answers and times the p95 of the aggregate; the correctness of the figures is C-24. Reason: a load instrument is needed.
- **The invite page's banner on `/join/<code>` (SC-23 rendering)** — built by the invite-page story; this story checks the data it reads (C-31).
- **Copy of the aggregate's "Answers in" wording beyond the figures** — covered by C-04 and C-05.
- **The guest's "Add to my calendar" and the owed card** — `billing` story.
- **Google Calendar event and email invites** — AFTER LAUNCH, not built.
- **Drink order lock screens and the real order-lock route** — `drinks` story; C-38 sets the flag directly.

## Ambiguities found in the requirements

1. **Non-participant organizer answers 404, not 403.** SC-17 and SC-26 say an Organizer who is not the organizer gets 403. The contract (§3.9, §3.14) and SURV-006 behaviour 7 say a meetup the caller cannot read at all is 404 `NOT_FOUND`, and 403 is only for a participant who does not organise. Cases follow the contract (C-23, C-36, C-49): 403 for a participant with an answer, 404 for a stranger. The stakeholder or TL should confirm.
2. **Lock card for a non-organiser participant.** SURV-006 behaviour 7 says the page for such a person shows "No answers yet" with no figures. SC-26 and SURV-007 AC-5 say the lock area shows "Only the organizer can lock in the time and café." C-35 follows SC-26. TL should say whether the lock area renders in that view.
3. **"Earliest" on a tie.** SURV-006 says the earlier slot; the contract says "the earliest on a tie". C-09 treats it as the earlier time, not the earlier position in the proposed list.
4. **"Newest" meetup.** SC-14 does not define newest. C-18 uses the later `date`; creation time would give the same answer only if dates and creation order agree.
5. **Budget band edge.** SRS names "under 45.000 ₫", "45.000 ₫ to 55.000 ₫" and "55.000 ₫ or more" without saying which band holds 45000 and 55000. C-13 assumes 45000 is in the middle band and 55000 is in the top band.
6. **Venue options empty.** The contract accepts any venue when `venue_options` is empty; a venue id that does not exist is not covered by any case, because the contract does not say how it is refused.
7. **Lock by Admin.** The contract allows the Admin to lock; the SRS does not name it. Not covered.
8. **Bars for measurement.** C-08 needs each bar to carry `role="progressbar"`; this is a build requirement for Dev, not a design fact.

## Read-back against the criteria

Every SC-n in the story plan has at least one case (see the coverage map): SC-1 C-01; SC-2 C-02, C-03, C-25; SC-3 C-04, C-05; SC-4 C-04, C-06; SC-5 C-07; SC-6 C-08; SC-7 C-09; SC-8 C-10; SC-9 C-11; SC-10 C-12; SC-11 C-13; SC-12 C-14, C-15; SC-13 C-16; SC-14 C-17, C-18; SC-15 C-19, C-20; SC-16 C-21; SC-17 C-22, C-23, C-49; SC-18 C-24; SC-19 C-26; SC-20 C-27; SC-21 C-28; SC-22 C-29, C-30; SC-23 C-31, C-32; SC-24 C-33; SC-25 C-34; SC-26 C-35, C-36; SC-27 C-37; SC-28 C-38; SC-29 C-39, C-40; SC-30 C-41, C-42. Failure criteria have their own failing case (C-32 for a refused vote, C-33/C-34 for refused locks, C-38 for a refused re-lock, C-41/C-42/C-47 for a refused database). Every case ends with a `Check:` line naming an instrument. No interaction is marked manual; the one case that depends on a browser zone (C-40) says what is checked if the zone cannot be set.
