# Test cases — Overview dashboard and admin platform figures

Module: `overview` · Story: `docs/overview/stories/overview-dashboard-and-admin-platform-figures.md` (SC-1 … SC-37) · SRS: OVER-001, OVER-002, OVER-003

## Conventions

- **Organizer A** and **Organizer B** are members with role `organizer`, created with `set_db_state` using `organizer-a-{{unique}}@example.com` and `organizer-b-{{unique}}@example.com`. The password for both is `{{secret:SEED_DEMO_PASSWORD}}`. A session is taken with `POST /v1/sessions`, which sets the `chot_session` cookie.
- **Admin** is a member with role `admin`, created with `set_db_state` as `admin-{{unique}}@example.com`, signed in the same way.
- Unless a case says otherwise, the business's clock reads `2026-12-28T09:00:00+07:00`, so "today" is 28/12/2026 (Vietnam).
- Every case that creates records names them with `{{unique}}` in their titles so that an `expect` can find them. Records created by a case are removed again with `set_db_state` after the case, so the next case starts from the state its `Given` names.
- Money is checked as printed by `formatPrice` (`770.000 ₫`). Dates are checked as `dd/mm/yyyy`.
- The meetup, payment and member fixtures are created by the case itself. No seeded name is relied on.

## Risk level

High. The figures are the only money totals the organizer sees before paying out, and the admin endpoint is a permission boundary. Each figure has its own case, each denial has a case, and each failure named in the story has a case where it happens.

## Automated and manual coverage

Every case below has an instrument from the list (`fetch_url`, `render_url`, `measure_styles`, `interact_page`). No case is `manual`. Cases whose `When` is someone doing something (a click, a reload, a menu choice) are `interact_page`. The two reading-only facts in SC-35 and SC-36 are split so that the part no instrument can observe is listed under `## Not checked here`.

---

## Overview page `/` — figures (OVER-001)

**Scenario**: Overview title and New meetup button
**Given**: Organizer A is signed in and has no meetups.
**When**: Organizer A opens `/`, then presses the "New meetup" button.
**Then**: The element `[data-testid="overview-title"]` reads exactly `Overview`. After the press the path is `/meetups/new`.
Traces: SC-12 (OVER-001 behaviour 1)
Check: interact_page

**Scenario**: Upcoming meetups counts two and names the next one
**Given**: Organizer A has two meetups that are not settled: "Friday coffee" on 30/12/2026 (stage Planning) and "Monday lunch {{unique}}" on 04/01/2027. The business clock reads `2026-12-28T09:00:00+07:00`.
**When**: Organizer A opens `/`.
**Then**: The "Upcoming meetups" figure reads `2` and its sub-line reads exactly `Next: Friday coffee, 30/12/2026`.
Traces: SC-1 (OVER-001 AC-1)
Check: render_url

**Scenario**: Upcoming meetups with nothing planned reads zero
**Given**: Organizer A has no meetups that are upcoming (no meetup dated today or later that is not settled). The business clock reads `2026-12-28T09:00:00+07:00`.
**When**: Organizer A opens `/`.
**Then**: The "Upcoming meetups" figure reads `0` and its sub-line reads exactly `Nothing planned yet`.
Traces: SC-2 (OVER-001 AC-2)
Check: render_url

**Scenario**: Answers in shows 75 percent with 8 invited and 6 responses
**Given**: Organizer A has one meetup that is not settled, with stored `invited` 8 and 6 responses.
**When**: Organizer A opens `/`.
**Then**: The "Answers in" figure reads `75%` and its sub-line reads exactly `6 of 8 invited have answered`. The progress bar carries the text value `75%`.
Traces: SC-3 (OVER-001 AC-3)
Check: render_url

**Scenario**: Answers in uses the responses when they exceed the invited number
**Given**: Organizer A has one meetup that is not settled, with stored `invited` 0 and 2 responses, so N is max(0, 2) = 2.
**When**: Organizer A opens `/`.
**Then**: The "Answers in" figure reads `100%` and its sub-line reads exactly `2 of 2 invited have answered`.
Traces: SC-4 (OVER-001 AC-3a)
Check: render_url

**Scenario**: Answers in is 0 percent with no division error when N is zero
**Given**: Two variants, one case: (a) Organizer A has no meetup that is not settled; (b) Organizer A has one meetup that is not settled with stored `invited` 0 and no responses. The business clock reads `2026-12-28T09:00:00+07:00`.
**When**: Organizer A opens `/` in each variant.
**Then**: In both variants "Answers in" reads `0%`, its sub-line reads exactly `0 of 0 invited have answered`, and the page shows no error text and no `NaN` or `Infinity` anywhere on the page.
Traces: SC-5 (OVER-001 AC-3b)
Check: render_url

**Scenario**: Total to split sums grand totals and shows the amount still to collect
**Given**: Organizer A has two meetups whose grand totals are 470.000 ₫ and 300.000 ₫, and 200.000 ₫ of the amounts is still unpaid.
**When**: Organizer A opens `/`.
**Then**: The "Total to split" figure reads exactly `770.000 ₫` and its sub-line reads exactly `200.000 ₫ still to collect`.
Traces: SC-6 (OVER-001 AC-4)
Check: render_url

**Scenario**: Not paid yet lists the names of the people who have not paid
**Given**: Organizer A's meetup has two unpaid payments, for members whose display names are exactly `Chi` and `Nam` (created with `set_db_state`), and no other unpaid payment.
**When**: Organizer A opens `/`.
**Then**: The "Not paid yet" figure reads `2` and its sub-line reads exactly `Chi, Nam`.
Traces: SC-7 (OVER-001 AC-5)
Check: render_url

**Scenario**: Not paid yet reads everyone has paid when no payment is open
**Given**: Organizer A's meetup has payments and every one of them is marked paid.
**When**: Organizer A opens `/`.
**Then**: The "Not paid yet" figure reads `0` and its sub-line reads exactly `Everyone has paid`.
Traces: SC-8 (OVER-001 AC-6)
Check: render_url

**Scenario**: Figures exclude another organizer's meetups
**Given**: Organizer A has one upcoming meetup. Organizer B has three upcoming meetups, one unpaid payment and a grand total of 900.000 ₫. Both are signed in through `POST /v1/sessions`.
**When**: Organizer A calls the organizer figures endpoint (`GET` on the overview figures path set by the technical design) with Organizer A's `chot_session` cookie. Then Organizer A opens `/`.
**Then**: The endpoint answers `200`, and its upcoming count is `1`, its total to split does not include 900.000, and its unpaid list does not name Organizer B's payer. The page shows "Upcoming meetups" `1`, and "Total to split" does not contain 900.000.
Traces: SC-9 (OVER-001 AC-7)
Check: fetch_url

**Scenario**: Figures on the page exclude another organizer's meetups
**Given**: The same data as the case above: Organizer A has one upcoming meetup; Organizer B has three upcoming meetups, one unpaid payment and a grand total of 900.000 ₫.
**When**: Organizer A signs in through the page and opens `/`.
**Then**: The "Upcoming meetups" figure reads exactly `1`, the "Total to split" figure does not read `900.000 ₫` or any value that includes it, and the "Not paid yet" list does not name Organizer B's payer.
Traces: SC-9 (OVER-001 AC-7)
Check: interact_page

**Scenario**: A meetup dated today counts as upcoming in the Vietnam day
**Given**: The business clock reads `2026-12-30T08:00:00+07:00`. Organizer A has one meetup dated 30/12/2026 that is not settled.
**When**: Organizer A opens `/`.
**Then**: "Upcoming meetups" reads `1` and its sub-line reads exactly `Next: <meetup name>, 30/12/2026`.
Traces: SC-10 (OVER-001 AC-8)
Check: render_url

**Scenario**: A figure changed in the database shows after a reload
**Given**: Organizer A's meetup has one unpaid payment, so "Not paid yet" reads `1`. Organizer A has `/` open.
**When**: The payment is marked paid with `set_db_state` while the page stays open, then Organizer A reloads `/`.
**Then**: After the reload "Not paid yet" reads `0` and its sub-line reads exactly `Everyone has paid`.
Traces: SC-11 (OVER-001 AC-9)
Check: interact_page

---

## Overview page `/` — charts and lists (OVER-002)

**Scenario**: Spending chart plots two months with VND values
**Given**: Organizer A has a meetup dated 2026-10-15 with bill total 400.000 ₫ and a meetup dated 2026-11-20 with bill total 800.000 ₫.
**When**: Organizer A opens `/`.
**Then**: The chart labelled exactly `Money the group spent each month, in VND` shows two points: October with `400.000 ₫` and November with `800.000 ₫`.
Traces: SC-13 (OVER-002 AC-1)
Check: render_url

**Scenario**: A meetup in October counts its bill in October
**Given**: Organizer A has one meetup dated 2026-10-03 with bill total 250.000 ₫ and no other meetup in October.
**When**: Organizer A opens `/`.
**Then**: The spending chart shows October with `250.000 ₫`; no other month carries a value from that meetup.
Traces: SC-14 (OVER-002 AC-10)
Check: render_url

**Scenario**: Who is coming ring shows going, not going and no answer
**Given**: The next meetup of Organizer A has 5 invited, 3 going and 1 not going, so no answer is 5 − 3 − 1 = 1.
**When**: Organizer A opens `/`.
**Then**: The ring labelled exactly `Going, not going and no answer for the next meetup` reads `Going 3`, `Not going 1` and `No answer 1`.
Traces: SC-15 (OVER-002 AC-2)
Check: render_url

**Scenario**: Meetups in progress shows at most five rows, each linking to its meetup
**Given**: Organizer A has seven meetups that are not settled.
**When**: Organizer A opens `/`, counts the rows of "Meetups in progress", then presses the first row.
**Then**: Exactly five rows are shown, the legend under them reads `All meetups` and `7 meetups`, and pressing the first row moves the path to `/meetups/<id>` where `<id>` is that meetup's id.
Traces: SC-16 (OVER-002 AC-3)
Check: interact_page

**Scenario**: A settled meetup row reads Complete and the legend counts meetups
**Given**: Organizer A has one meetup that is settled (all payments paid) and two meetups that are not settled.
**When**: Organizer A opens `/`.
**Then**: The row of the settled meetup reads exactly `Complete!`, and the stage legend reads `All meetups` and `3 meetups`.
Traces: SC-17 (OVER-002 AC-4)
Check: render_url

**Scenario**: Next up names the meetup with its date, time and missing venue, and opens the meetup
**Given**: Organizer A's next meetup is named "Friday coffee", is on 2026-12-30 at 15:00 Vietnam time, and has no venue locked.
**When**: Organizer A opens `/`, reads "Next up", then presses "Open meetup".
**Then**: "Next up" reads exactly `Friday coffee is on 30/12/2026 at 15:00, venue not locked yet.` and pressing "Open meetup" moves the path to `/meetups/<id>` of that meetup.
Traces: SC-18 (OVER-002 AC-5)
Check: interact_page

**Scenario**: Next up with no meetups shows the empty line and New meetup
**Given**: Organizer A has no meetups at all.
**When**: Organizer A opens `/`.
**Then**: "Next up" reads exactly `Nothing is planned. Start a meetup and send the invite link to your group.` and shows a "New meetup" button.
Traces: SC-19 (OVER-002 AC-6)
Check: render_url

**Scenario**: Create the Google Calendar event is coming soon and inert
**Given**: Organizer A's next meetup exists, so "Next up" renders.
**When**: Organizer A opens `/`, then presses "Create the Google Calendar event".
**Then**: The control reads `Coming soon`, it is not a link, the page does not change path, and no request is sent to any calendar service.
Traces: SC-20 (OVER-002 AC-7)
Check: interact_page

**Scenario**: House rules lists the three rules
**Given**: Organizer A is signed in.
**When**: Organizer A opens `/`.
**Then**: The "House rules" card contains, word for word: `everyone edits only their own answers and drink order`, `orders lock when the organizer presses Lock orders`, and `amounts are in VND and times are Vietnam time (GMT+7)`.
Traces: SC-21 (OVER-002 AC-8)
Check: render_url

**Scenario**: Spending card menu opens Habits
**Given**: Organizer A is signed in and has `/` open.
**When**: Organizer A opens the menu of the "Spending overview" card, reads its items, then presses "Habits".
**Then**: The menu offers exactly `All meetups` and `Habits`, and after the press the path is `/habits`.
Traces: SC-22 (OVER-002 AC-9)
Check: interact_page

**Scenario**: Reminders card renders for the next meetup
**Given**: Organizer A's next meetup named "Friday coffee" exists, with reminders not yet sent (nothing is sent by this build).
**When**: Organizer A opens `/`.
**Then**: The "Reminders" card renders and names the next meetup "Friday coffee". The card's content is the one specified by `survey` SURV-008.
Traces: SC-23 (OVER-002 behaviour 5)
Check: render_url

---

## Admin page `/admin` (OVER-003)

**Scenario**: Platform figures show meetups and members
**Given**: The database holds 40 meetups and 25 members (created with `set_db_state` with the test records). Admin is signed in.
**When**: Admin opens `/admin`.
**Then**: Under the label "Platform figures" the "Meetups" figure reads `40` and the "Members" figure reads `25`.
Traces: SC-24 (OVER-003 AC-1)
Check: render_url

**Scenario**: Collected reads 75 percent with the outstanding amount
**Given**: The payments in the database are 300.000 ₫ paid and 100.000 ₫ unpaid, so the grand total sum is 400.000 ₫. Admin is signed in.
**When**: Admin opens `/admin`.
**Then**: "Collected" reads `75%`, its line reads `100.000 ₫ still outstanding`, and "Money split" reads `400.000 ₫`.
Traces: SC-25 (OVER-003 AC-2)
Check: render_url

**Scenario**: Collected reads zero percent with no payments
**Given**: The database holds no payments. Admin is signed in.
**When**: Admin opens `/admin`.
**Then**: "Collected" reads `0%` and its line reads `0 ₫ still outstanding`, and the page shows no `NaN` or error text.
Traces: SC-26 (OVER-003 AC-3)
Check: render_url

**Scenario**: Meetups by stage ring shows counts per stage with its label
**Given**: The database holds 2 meetups in stage Planning, 1 in Survey and 3 in Settled. Admin is signed in.
**When**: Admin opens `/admin`.
**Then**: The ring labelled exactly `Meetups in each stage` shows `Planning 2`, `Survey 1` and `Settled 3`, and the line chart labelled exactly `Number of meetups held each month` is present.
Traces: SC-27 (OVER-003 AC-4)
Check: render_url

**Scenario**: Busiest organizers lists the top five in order
**Given**: Six organizers have 9, 7, 5, 3, 2 and 1 meetups respectively. Admin is signed in.
**When**: Admin opens `/admin` and reads "Busiest organizers".
**Then**: Exactly five rows are shown in the order 9, 7, 5, 3, 2, each row's text value carries its count, and the 1-meetup organizer is not listed.
Traces: SC-28 (OVER-003 AC-5)
Check: render_url

**Scenario**: Data tables card lists the eight tables
**Given**: Admin is signed in.
**When**: Admin opens `/admin`, reads "Data tables", then checks each of its links.
**Then**: The card contains exactly the line `Every record the app shows lives in one of these tables: search, filter, add, edit and export.` and eight links with the names Meetups, Members, Venues, Menu items, Survey answers, Drink orders, Payments and Banks, whose hrefs are `/admin/data/meetups`, `/admin/data/members`, `/admin/data/venues`, `/admin/data/menu_items`, `/admin/data/survey_answers`, `/admin/data/drink_orders`, `/admin/data/payments` and `/admin/data/banks`.
Traces: SC-29 (OVER-003 AC-6)
Check: interact_page

**Scenario**: Organizer calling the platform endpoint is refused
**Given**: Organizer A is signed in with `chot_session` from `POST /v1/sessions`.
**When**: Organizer A calls the platform figures endpoint (`GET` on the admin figures path set by the technical design).
**Then**: The response is `403` with the envelope code `PERMISSION_DENIED`, and the body holds no figure values.
Traces: SC-30 (OVER-003 AC-7; contract 403 PERMISSION_DENIED)
Check: fetch_url

**Scenario**: Platform endpoint without a session answers 401
**Given**: No session cookie is sent.
**When**: A visitor calls the platform figures endpoint.
**Then**: The response is `401` with the envelope code `UNAUTHENTICATED`, and the body holds no figure values.
Traces: SC-30 (contract baseline 401 UNAUTHENTICATED)
Check: fetch_url

**Scenario**: Platform endpoint answers the admin with figures
**Given**: Admin is signed in with `chot_session`.
**When**: Admin calls the platform figures endpoint.
**Then**: The response is `200` and the body holds the figures `meetups`, `members`, `money split` and `collected`, and each is a number, not a string.
Traces: SC-24 (OVER-003 AC-1, endpoint side)
Check: fetch_url

**Scenario**: Manage data opens the meetups table
**Given**: Admin is signed in and has `/admin` open.
**When**: Admin presses "Manage data".
**Then**: The path becomes `/admin/data/meetups`.
Traces: SC-31 (OVER-003 AC-8)
Check: interact_page

**Scenario**: Organizer opening /admin sees Admins only
**Given**: Organizer A is signed in.
**When**: Organizer A opens `/admin`.
**Then**: The page reads exactly `Admins only` and shows no platform figures.
Traces: SC-32 (OVER-003 behaviour 3)
Check: render_url

**Scenario**: Unsigned visitor opening /admin is sent to sign in
**Given**: No session cookie is held.
**When**: A visitor opens `/admin`.
**Then**: The path becomes `/sign-in` and the sign-in page is shown; no platform figure is visible.
Traces: SC-32 (OVER-003 behaviour 3; story: unsigned visitor redirected to /sign-in)
Check: interact_page

**Scenario**: Platform endpoint returns active organizers, responses and orders totals
**Given**: Admin is signed in. The database holds two organizers with a meetup each in the last 30 days, five survey responses and three drink orders.
**When**: Admin calls the platform figures endpoint.
**Then**: The `200` body holds the three totals `active organizers` 2, `responses` 5 and `orders` 3 as numbers.
Traces: SC-33 (OVER-003 behaviour 4)
Check: fetch_url

---

## Empty, loading and failure states

**Scenario**: Empty database shows zero figures and empty charts with no errors
**Given**: The database holds no meetups, no responses, no payments and no orders. Organizer A and Admin are each signed in on their own browser.
**When**: Organizer A opens `/`, then Admin opens `/admin`, and the browser console is read on each page.
**Then**: On `/`: "Upcoming meetups" reads `0` with `Nothing planned yet`, "Answers in" reads `0%`, "Total to split" reads `0 ₫`, "Not paid yet" reads `0`, and "Next up" reads `Nothing is planned. Start a meetup and send the invite link to your group.`. On `/admin`: "Collected" reads `0%`, "Meetups" reads `0`. The charts render with no points, and the console holds no errors on either page.
Traces: SC-34 (OVER-001 failure, OVER-003 empty)
Check: interact_page

**Scenario**: Figures are hidden while loading and then shown
**Given**: Organizer A is signed in. The server holds the figures response for 3 seconds on `/`.
**When**: Organizer A opens `/`, reads the content element at 1.0 s, then after 2.5 s.
**Then**: At 1.0 s the figure content is hidden (not displayed), and at 2.5 s the figure "Upcoming meetups" is displayed with its value.
Traces: SC-35 (OVER-001 loading)
Check: interact_page

**Scenario**: Figures endpoint failure reads zero and draws no failure screen
**Given**: Organizer A is signed in and the table holding meetups is renamed with `set_db_state` so the figures query fails. The renamed table is restored after the case.
**When**: Organizer A opens `/`.
**Then**: "Upcoming meetups", "Answers in", "Total to split" and "Not paid yet" read `0`, the page shows no error screen or failure heading, and the page still shows the title `Overview`.
Traces: SC-36 (OVER-001 upstream failure)
Check: interact_page

**Scenario**: Figures endpoint failure answers 500 INTERNAL with no database detail
**Given**: Organizer A is signed in and the table holding meetups is renamed with `set_db_state` as in the case above.
**When**: Organizer A calls the organizer figures endpoint.
**Then**: The response is `500` with the envelope code `INTERNAL`, and the body holds neither a table name nor an SQL error text.
Traces: SC-36 (contract baseline 500 INTERNAL)
Check: fetch_url

---

## Not checked here

- **SC-37 — the p95 over repeated runs.** The case in the Performance section reads one sample of the browser's clock; a p95 needs repeated load runs, which no listed instrument does.
- **SC-36 — the error is logged server and client side.** The logs are not readable by any listed instrument. The page part of SC-36 is covered by the case above.
- **SC-35 — "without layout shift".** Only the hidden-then-shown part is observed. Measuring that no element moved after the figures arrived needs a before-and-after position reading that the listed instruments do not provide as one step.
- **SC-20 — the Google Calendar event itself.** AFTER LAUNCH: drawn "Coming soon" and inert; no event is created, so there is nothing to check beyond SC-20's case.
- **Sending reminders** — not built; `survey` SURV-008 owns the reminder content.
- **The data tables themselves** — `data` story. This story only checks the links.
- **The Habits page contents** — `habits` story. This story only checks the menu link to `/habits`.
- **Admin's `/` showing all meetups** — the SRS open question; default is only their own. Not a criterion of this story, so no case.

## Open points for TL

- The SRS and the story do not name the path of the two figure endpoints. The cases use "the path set by the technical design" and must be made concrete when the design lands.
- The story gives the "House rules" wording only in summary form; the cases check the three phrases from the SRS word for word. If the design words them differently, the design wins and this case is corrected.

## Coverage — criteria SC-1 to SC-37

| SC | Case(s) |
|---|---|
| SC-1 | Upcoming meetups counts two and names the next one |
| SC-2 | Upcoming meetups with nothing planned reads zero |
| SC-3 | Answers in shows 75 percent |
| SC-4 | Answers in uses the responses when they exceed the invited number |
| SC-5 | Answers in is 0 percent with no division error |
| SC-6 | Total to split sums grand totals |
| SC-7 | Not paid yet lists the names |
| SC-8 | Not paid yet reads everyone has paid |
| SC-9 | Figures exclude another organizer's meetups |
| SC-10 | A meetup dated today counts as upcoming |
| SC-11 | A figure changed in the database shows after a reload |
| SC-12 | Overview title and New meetup button |
| SC-13 | Spending chart plots two months |
| SC-14 | A meetup in October counts its bill in October |
| SC-15 | Who is coming ring shows going, not going and no answer |
| SC-16 | Meetups in progress shows at most five rows |
| SC-17 | A settled meetup row reads Complete and the legend counts meetups |
| SC-18 | Next up names the meetup and opens it |
| SC-19 | Next up with no meetups shows the empty line |
| SC-20 | Create the Google Calendar event is coming soon and inert |
| SC-21 | House rules lists the three rules |
| SC-22 | Spending card menu opens Habits |
| SC-23 | Reminders card renders for the next meetup |
| SC-24 | Platform figures show meetups and members; endpoint answers the admin |
| SC-25 | Collected reads 75 percent |
| SC-26 | Collected reads zero percent with no payments |
| SC-27 | Meetups by stage ring shows counts per stage |
| SC-28 | Busiest organizers lists the top five in order |
| SC-29 | Data tables card lists the eight tables |
| SC-30 | Organizer calling the platform endpoint is refused; no session gets 401 |
| SC-31 | Manage data opens the meetups table |
| SC-32 | Organizer opening /admin sees Admins only; unsigned visitor is sent to sign in |
| SC-33 | Platform endpoint returns active organizers, responses and orders totals |
| SC-34 | Empty database shows zero figures and empty charts |
| SC-35 | Figures are hidden while loading and then shown |
| SC-36 | Figures endpoint failure reads zero; endpoint answers 500 INTERNAL |
| SC-37 | Admin platform figures answer within one second with 1,000 meetups (one sample; p95 not checked here) |

---

## Performance (NFR)

**Scenario**: Admin platform figures answer within one second with 1,000 meetups
**Given**: The database holds 1,000 meetups (created with `set_db_state`), Admin is signed in, and the browser's clock is used to time the figures request. This reads one sample, not a p95 over repeated runs; the p95 part of the NFR is not checkable here.
**When**: Admin opens `/admin` and the time from the figures request being sent to its response arriving is read from the browser's clock.
**Then**: The figures request completes in 1000 ms or less, and "Meetups" reads `1000`.
Traces: SC-37 (OVER-001 NFR)
Check: interact_page
