# Test cases — Habits: meetup history and basic personal stats

Module: `habits` · Story: `docs/habits/stories/habits-meetup-history-and-basic-personal-stats.md` · Requirements: HAB-001 … HAB-004 · Plan item 9

## Scope and risk

- Risk level: medium. The page is read only and writes no data, but its figures are computed from money (unpaid shares, bill totals) and from the caller's private history, so both the numbers and the visibility of other people's data are checked.
- Every acceptance criterion `SC-1` … `SC-29` has at least one case. Each case names the criterion it traces to.
- Roles: Organizer (signed-in member) and Admin (same scope for their own participation), plus an unsigned visitor. The permission cases cover a signed-in member requesting another member's meetups and an unsigned visitor.
- Setup conventions: "Member A" and "Member B" are two signed-in accounts created by the tester (`set_db_state`) with `{{unique}}` emails. The meetups, responses, orders and payments are arranged with `set_db_state` or with the meetups, survey, drinks and billing endpoints once they exist. Hours are given in Vietnam time (GMT+7) and stored as Vietnam-local text.
- The browser clock is not used for any figure; the business clock is set where a case depends on "today".
- Checks: visible text and layout are read with `render_url` or `interact_page`; computed colours and sizes with `measure_styles`; HTTP responses with `fetch_url`. No interaction is marked `manual`.

## Cases

**Scenario**: Meetups together counts only Splitting or Settled meetups
Traces: SC-1 (HAB-001 AC-1)
**Given**: Member A is signed in and has 4 meetups: 3 at stage Splitting or Settled and 1 at stage Survey.
**When**: Member A opens `/habits`.
**Then**: The figure card labelled "Meetups together" reads `3` and its sub-line reads "that already happened".
Check: render_url

**Scenario**: Usual start shows the hour most meetups began in Vietnam time
Traces: SC-2 (HAB-001 AC-2)
**Given**: Member A is signed in and has 3 meetups starting at `2026-12-20T15:00:00+07:00`, `2026-12-21T15:00:00+07:00` and `2026-12-22T19:00:00+07:00`.
**When**: Member A opens `/habits`.
**Then**: The card "Usual start" reads `15:00` and its sub-line reads "the hour most meetups began".
Check: render_url

**Scenario**: Favourite café shows the most visited café with its visit count
Traces: SC-3 (HAB-001 AC-3)
**Given**: Member A is signed in and has 3 meetups at the café "Cà phê Muối" and 1 meetup at "Trà Sữa Hẻm".
**When**: Member A opens `/habits`.
**Then**: The card "Favourite café" reads `Cà phê Muối` and its sub-line reads `Visits: 3`.
Check: render_url

**Scenario**: Most ordered shows the drink with the most orders and its count
Traces: SC-4 (HAB-001 AC-4)
**Given**: Member A is signed in; the drink "Bạc xỉu" has 7 orders by Member A in Member A's meetups and no other drink has more.
**When**: Member A opens `/habits`.
**Then**: The card "Most ordered" reads `Bạc xỉu` and its sub-line reads `Orders: 7`.
Check: render_url

**Scenario**: Figures read a dash when the caller has no history
Traces: SC-5 (HAB-001 AC-5; Failure: Empty)
**Given**: Member C is signed in and has no meetups, responses, orders or payments.
**When**: Member C opens `/habits`.
**Then**: The cards "Meetups together", "Usual start", "Favourite café" and "Most ordered" each read `—`.
Check: render_url

**Scenario**: The four figure labels and their sub-lines are present under the row "Habit figures"
Traces: SC-6 (HAB-001 AC-6)
**Given**: Member A is signed in and has at least one meetup.
**When**: Member A opens `/habits`.
**Then**: The row headed "Habit figures" contains, in order, the labels "Meetups together", "Usual start", "Favourite café" and "Most ordered", with sub-lines "that already happened", "the hour most meetups began", "Visits: n" and "Orders: n".
Check: render_url

**Scenario**: Figures count only the caller's own meetups
Traces: SC-7 (HAB-001 AC-7)
**Given**: Member A organised 2 meetups and answered 1 meetup as a member, all 3 at "Trà Sữa Hẻm". Member B organised 3 meetups at "Cà phê Muối" that Member A did not attend.
**When**: Member A opens `/habits`.
**Then**: "Meetups together" reads `3` (A's 3 meetups, none of B's), and "Favourite café" reads `Trà Sữa Hẻm` with `Visits: 3`, never "Cà phê Muối".
Check: render_url

**Scenario**: The free-time bar chart counts free slots and started hours per hour of the day
Traces: SC-8 (HAB-002 AC-1)
**Given**: Member A is signed in; free slots of respondents in A's meetups are at 15:00 (4 people) and 19:00 (1 person); no meetup has started.
**When**: Member A opens `/habits`.
**Then**: The chart labelled "How many times each hour of the day came up" has a bar for hour 15 with value 4 and a bar for hour 19 with value 1.
Check: render_url

**Scenario**: A started meetup raises its start hour by one in the free-time chart
Traces: SC-9 (HAB-002 AC-2)
**Given**: Member A is signed in; the free-slot counts are as in the previous case; one of A's meetups started at 15:00 Vietnam time.
**When**: Member A opens `/habits`.
**Then**: The bar for hour 15 reads `5` and the bar for hour 19 still reads `1`.
Check: render_url

**Scenario**: A free slot stored at 00:30 Vietnam time counts in hour 0 and not hour 17
Traces: SC-10 (HAB-002 AC-3)
**Given**: Member A is signed in; one respondent's free slot is stored as `2026-12-30T00:30` (Vietnam-local text), and no other free slot or started meetup falls in hours 0 or 17.
**When**: Member A opens `/habits`.
**Then**: The bar for hour 0 reads `1`, and hour 17 has no bar (value `0`).
Check: render_url

**Scenario**: The ring chart draws the café with two meetups twice the size of the one with a single meetup
Traces: SC-11 (HAB-002 AC-4)
**Given**: Member A is signed in; A has 2 meetups at café "Cà phê Muối" and 1 meetup at "Trà Sữa Hẻm".
**When**: Member A opens `/habits`.
**Then**: The chart labelled "Meetups held at each café" has a segment for "Cà phê Muối" whose angle is twice the segment for "Trà Sữa Hẻm" (measured as 240° against 120°).
Check: measure_styles

**Scenario**: The two chart cards show their titles, the explanatory line and both accessible labels
Traces: SC-12 (HAB-002 AC-5)
**Given**: Member A is signed in and has at least one meetup.
**When**: Member A opens `/habits`.
**Then**: The page shows the title "When your group is free" with the line "Each bar counts the hours people said they were free, plus the hours past meetups actually started.", the title "Where you go", and the charts carry the accessible labels "How many times each hour of the day came up" and "Meetups held at each café".
Check: render_url

**Scenario**: Most ordered drinks list the most ordered first with counts
Traces: SC-13 (HAB-003 AC-1)
**Given**: Member A is signed in; drink X is ordered 6 times and drink Y 3 times in A's meetups.
**When**: Member A opens `/habits`.
**Then**: Under "What you order most", the first progress row reads X with `6` and the second reads Y with `3`.
Check: render_url

**Scenario**: Times paid counts the meetups where the person paid the venue
Traces: SC-14 (HAB-003 AC-2)
**Given**: Member A is signed in and organises a meetup with Member P; P paid the venue (`paid_by` = P) in 2 of A's meetups.
**When**: Member A opens `/habits`.
**Then**: In "Who pays and who owes", the row for P shows "Times paid" as `2`.
Check: render_url

**Scenario**: Still owes sums unpaid shares of the viewer's meetups in VND and is danger-coloured
Traces: SC-15 (HAB-003 AC-3)
**Given**: Member A is signed in and organises two meetups; member B has an unpaid share of `50.000 ₫` in the first and `20.000 ₫` in the second.
**When**: Member A opens `/habits`.
**Then**: In "Who pays and who owes", the row for B shows "Still owes" as `70.000 ₫`, and that cell's text colour is the danger token (not the ink colour).
Check: measure_styles

**Scenario**: Debt in a meetup the viewer neither organised nor paid for is not counted
Traces: SC-16 (HAB-003 AC-4)
**Given**: Member A is signed in and organises meetup M1 only; Member B has an unpaid share of `50.000 ₫` in meetup M2, which A neither organised nor paid for, and no other debt.
**When**: Member A opens `/habits`.
**Then**: In "Who pays and who owes", the row for B shows "Still owes" as `0 ₫`, not `50.000 ₫`.
Check: render_url

**Scenario**: A person who owes nothing shows `0 ₫` in the soft colour
Traces: SC-17 (HAB-003 AC-5)
**Given**: Member A is signed in; member P has no unpaid shares in A's meetups.
**When**: Member A opens `/habits`.
**Then**: The "Still owes" cell for P reads `0 ₫` and its text colour is the ink-soft token.
Check: measure_styles

**Scenario**: The history shows 8 rows on page 1 and 3 on page 2, newest first
Traces: SC-18 (HAB-004 AC-1)
**Given**: Member A is signed in and has 11 meetups with distinct dates.
**When**: Member A opens `/habits` and then the second history page.
**Then**: Page 1 of the table "Meetup history" has 8 rows in descending date order; page 2 has 3 rows, and the first row of page 2 is older than the last row of page 1.
Check: interact_page

**Scenario**: A meetup with a bill of 500.000 and extras totalling 470.000 shows 470.000 ₫ as its total
Traces: SC-19 (HAB-004 AC-2)
**Given**: Member A is signed in; meetup M has a bill of `500.000 ₫` and extras (discount) that give a grand total of `470.000 ₫`.
**When**: Member A opens `/habits`.
**Then**: The "Meetup history" row for M shows Total `470.000 ₫`.
Check: render_url

**Scenario**: A meetup without a bill shows a dash as its total
Traces: SC-20 (HAB-004 AC-3)
**Given**: Member A is signed in; meetup M has no bill recorded.
**When**: Member A opens `/habits`.
**Then**: The "Meetup history" row for M shows Total `—`.
Check: render_url

**Scenario**: The empty history shows its message and a button to start a meetup
Traces: SC-21 (HAB-004 AC-4; Failure: Empty)
**Given**: Member C is signed in and has no meetups.
**When**: Member C opens `/habits`.
**Then**: The history area shows "Your group has no history yet. The first meetup starts it." and a button "Start a meetup".
Check: render_url

**Scenario**: The Start a meetup button opens the new meetup form
Traces: SC-21 (HAB-004 AC-4)
**Given**: Member C is signed in and has no meetups; `/habits` is open.
**When**: Member C presses the button "Start a meetup".
**Then**: The browser address becomes `/meetups/new`.
Check: interact_page

**Scenario**: Pressing the Total header sorts the history by total on the server
Traces: SC-22 (HAB-004 AC-5)
**Given**: Member A is signed in and has at least 3 meetups with different totals.
**When**: Member A presses the "Total" column header of "Meetup history" once.
**Then**: The table is re-requested with a sort by total and its rows are in ascending total order; the Total header reports an ascending sort state.
Check: interact_page

**Scenario**: Date and Meetup headers also sort the history on the server
Traces: SC-22 (HAB-004 AC-5)
**Given**: Member A is signed in and has at least 3 meetups.
**When**: Member A presses the "Date" header, then the "Meetup" header.
**Then**: After each press the table rows reorder and the request carries the sort field for that column; the default order before any press is newest first.
Check: interact_page

**Scenario**: Pressing a meetup name opens that meetup's page
Traces: SC-23 (HAB-004 AC-6)
**Given**: Member A is signed in and has a meetup named "Cà phê sáng thứ bảy" in the history.
**When**: Member A presses the link "Cà phê sáng thứ bảy".
**Then**: The browser address becomes that meetup's page under `/meetups/`.
Check: interact_page

**Scenario**: The suggestions line is the last element of the page
Traces: SC-24 (HAB-004 AC-7)
**Given**: Member A is signed in and has at least one meetup.
**When**: Member A opens `/habits`.
**Then**: The last visible text line of the main content reads "Suggestions for the next meetup, from these habits, come in a later release."
Check: render_url

**Scenario**: Organizer A cannot see Organizer B's meetups in the history
Traces: SC-25 (HAB-004 AC-8; Permission)
**Given**: Member A is signed in and has 2 meetups; Member B has 3 meetups whose ids are known to A.
**When**: Member A opens `/habits`, and A's session requests the history with B's meetup ids as a filter.
**Then**: The "Meetup history" table lists only A's 2 meetups; no row names a meetup of B; the history request for the id filter returns no B meetup in its rows.
Check: interact_page

**Scenario**: A page beyond the last returns an empty list with the real total
Traces: SC-26 (HAB-004 boundary)
**Given**: Member A is signed in and has 11 meetups.
**When**: Member A requests page 3 of the history (8 per page, so page 3 is past the last page).
**Then**: The response carries no rows and a total of `11`; the table shows no rows.
Check: fetch_url

**Scenario**: The history table is captioned and has the five columns and a stage badge
Traces: SC-27 (HAB-004 columns)
**Given**: Member A is signed in and has at least one meetup.
**When**: Member A opens `/habits`.
**Then**: The table has the caption "Meetup history" and the column headers Date, Meetup, Café, Paid by and Total; each stage cell shows a stage word together with a coloured dot.
Check: render_url

**Scenario**: An unsigned visitor opening the habits page is sent to sign-in
Traces: SC-28 (HAB-001 permission)
**Given**: No session cookie is present in the browser.
**When**: The visitor opens `/habits`.
**Then**: The browser address becomes `/sign-in`, and the page does not show "Habit figures" or "Meetup history".
Check: interact_page

**Scenario**: An unsigned request for the history is refused with 401
Traces: SC-28 (HAB-001 permission); contract (GET /v1/sessions/current)
**Given**: No session cookie is sent with the request.
**When**: A request is sent for the caller's meetup history with no session.
**Then**: The response status is 401 with error code `UNAUTHENTICATED`.
Check: fetch_url

**Scenario**: When the statistics request fails the figures stay a dash and the history shows no rows
Traces: SC-29 (HAB-001 AC-2; Failure: upstream)
**Given**: Member A is signed in; the statistics request for `/habits` is held or answered with a 500 `INTERNAL` error (arranged by interacting with the page's network).
**When**: Member A opens `/habits`.
**Then**: The four figures read `—`, the "Meetup history" table shows its loading state and then no rows, and no error screen is shown.
Check: interact_page

**Scenario**: The rendered history of a page beyond the last shows no rows
Traces: SC-26 (HAB-004 boundary)
**Given**: Member A is signed in and has 11 meetups (8 per page, so 2 pages).
**When**: Member A opens `/habits?page=3` in the browser.
**Then**: The table "Meetup history" shows no data rows, and the page shows no meetup name of A's meetups.
Check: interact_page

## Not checked here

- Stats endpoint and history endpoint responses (shape, 400 on unknown fields, paging parameters): these endpoints are defined at this story's technical design and are not in `docs/architecture/services.md` yet. Re-check the contract and add cases at that point. Reason: no contract to trace to.
- Statistics for 500 meetups within 1 s at p95 (SRS section 6): no load instrument exists in this pipeline.
- Suggestions for the next meetup: deferred by the brief; no case, only the closing line in SC-24 is checked.
- Guest statistics and platform figures: out of scope (`overview` module).
- Ties for "Usual start", "Favourite café" and "Most ordered": resolved by the story's assumption (earliest hour, alphabetical name); no case until the stakeholder confirms the rule.
- Weekday breakdown of free time: the SRS and story say hour of day only; not written.
- The SRS open question (whether the charts are per person or per group): the story's assumption (scope = caller's meetups) is used; flagged for the stakeholder, not resolved here.
