# Test cases — Create and manage meetups: meetups and invite link

Module: `meetups` · Story: `docs/meetups/stories/create-and-manage-meetups-meetups-and-invite-link.md` · SRS: `docs/meetups/SRS.md` (MEET-001 … MEET-004)

Risk level: **high** — the flow writes data (meetups, venues), derives the invite code that gates the guest page, and enforces who may change a meetup. Every SC-n in the story plan has at least one case below; failure paths named in the SRS have their own case.

## Conventions used in every case

- **Organizer A** is a signed-in demo Organizer account (password from the `SEED_DEMO_PASSWORD` secret, entered through the sign-in page). **Organizer B** is a second signed-in demo Organizer account.
- **Business clock**: where a case depends on "today", the `Given` names the moment. Default for this round: the business's clock reads `2026-12-28T10:00:00+07:00`.
- Times are Vietnam time (GMT+7); dates are `dd/mm/yyyy` on the page and `YYYY-MM-DDTHH:mm` in the stored slot.
- Names and descriptions in the `Given` are fresh per run: `{{unique}}` is a token new on every follow.
- Error envelopes follow the backend's rule: unknown request field → 400 `MALFORMED_REQUEST`; field out of its rule → 422 `VALIDATION_FAILED`; not permitted → 403 `PERMISSION_DENIED`; not visible or unknown id → 404 `NOT_FOUND`; refused database connection → 503 `UNAVAILABLE`; any other failed query → 500 `INTERNAL`.
- Where a case's `Check` is `interact_page`, the case is about what a visitor does; where it is `render_url`, it reads what is shown; `fetch_url` reads a response; `measure_styles` reads a computed value of a named element.

## Create a meetup (MEET-001)

**Scenario**: The new-meetup form shows every element the design draws
**Given**: Organizer A is signed in; the business's clock reads `2026-12-28T10:00:00+07:00`
**When**: Organizer A opens `/meetups/new`
**Then**: The page shows the heading "New meetup"; a card titled "The basics"; "What is it called?"; "What is it for?"; one time row; the button "Add a time" with the hint "Times are Vietnam time (GMT+7). Friends tick the ones they are free for."; the label "Cafés in the running" with café toggle buttons each showing a name and area; the text "A café that is not listed"; the buttons "Create meetup" and "Cancel"; the card "What happens next" with four lines; and the card "The journey of a meetup" with five stages.
Traces: SC-1 (MEET-001 AC-1)
Check: render_url

**Scenario**: A meetup with a name and one slot is created and the Organizer lands on its page with the invite link
**Given**: Organizer A is signed in and on `/meetups/new`; the form holds the name "Friday coffee {{unique}}" and one complete slot, 30/12/2026 at 15:00
**When**: Organizer A presses "Create meetup"
**Then**: The browser is on `/meetups/<id>` for the new meetup; the page shows the invite link text `/join/<code>` where `<code>` is the stored invite code.
Traces: SC-2 (MEET-001 AC-2)
Check: interact_page

**Scenario**: The stored record of a new meetup has the server-set values
**Given**: Organizer A has created the meetup of the previous case with one slot, 30/12/2026 at 15:00
**When**: The meetup record is read through the meetups collection
**Then**: `status` is `surveying`; `organizer` is Organizer A's member id (the signed-in member); `orders_locked` is false; `bill_total`, `bill_shipping`, `bill_discount` and `bill_tip` are 0; `invited` is 0; `date` is `2026-12-30`; `invite_code` is present.
Traces: SC-3 (MEET-001 AC-3)
Check: fetch_url

**Scenario**: Two created meetups get different invite codes, each at least 8 characters, not derived from the name
**Given**: Organizer A has created meetup 1 named "Same name {{unique}}" and then meetup 2 with the same name, each with one slot
**When**: Both meetup records are read through the meetups collection
**Then**: The two `invite_code` values differ; each has a length of at least 8 characters; neither code contains the text of the name.
Traces: SC-4 (MEET-001 AC-4)
Check: fetch_url

**Scenario**: A slot entered as 30/12/2026 at 15:00 is stored and shown as Vietnam time
**Given**: Organizer A is on `/meetups/new` with the name "Slot check {{unique}}" and the slot day 30/12/2026, time 15:00
**When**: Organizer A presses "Create meetup"
**Then**: The stored slot is `2026-12-30T15:00`; the meetup page shows "15:00" and "30/12/2026" for that slot and states the time zone as Vietnam time (GMT+7).
Traces: SC-5 (MEET-001 AC-5)
Check: interact_page

**Scenario**: An empty name is blocked by the browser and the name field takes focus
**Given**: Organizer A is on `/meetups/new`; the name field is empty and one complete slot is entered
**When**: Organizer A presses "Create meetup"
**Then**: No request is sent; the page stays on `/meetups/new`; the name field is the focused element.
Traces: SC-6 (MEET-001 AC-6)
Check: interact_page

**Scenario**: Removing one of two slot rows leaves one row with no remove button
**Given**: Organizer A is on `/meetups/new` with two slot rows, each with a remove button "Remove this time"
**When**: Organizer A presses "Remove this time" on the first row
**Then**: One time row remains; the remaining row has no "Remove this time" button.
Traces: SC-7 (MEET-001 AC-7)
Check: interact_page

**Scenario**: A café added inline is created as a coffee venue and ticked at once
**Given**: Organizer A is on `/meetups/new`; the field "A café that is not listed" is open with the name "Highlands Nguyễn Huệ {{unique}}" and the area "District 1"
**When**: Organizer A presses "Add café"
**Then**: The venue appears as a café toggle showing its name and area; that toggle has `aria-pressed="true"`; the venue is stored with kind `coffee` in the venues list.
Traces: SC-8 (MEET-001 AC-8)
Check: interact_page

**Scenario**: An empty café name creates nothing when "Add café" is pressed
**Given**: Organizer A is on `/meetups/new`; the café name is empty and the area is "District 1"
**When**: Organizer A presses "Add café"
**Then**: No café toggle is added to "Cafés in the running"; the venues list gains no record.
Traces: SC-9 (MEET-001 AC-9)
Check: interact_page

**Scenario**: "Cancel" returns to the list and creates nothing
**Given**: Organizer A is on `/meetups/new` with the name "Cancelled {{unique}}" typed and one slot entered
**When**: Organizer A presses "Cancel"
**Then**: The browser is on `/meetups`; the meetups list contains no meetup named "Cancelled {{unique}}".
Traces: SC-10 (MEET-001 AC-10)
Check: interact_page

**Scenario**: A create request naming another member as organizer is refused, and no meetup is stored for that member
**Given**: Organizer A is signed in; the request body names the name "Spoof {{unique}}", one complete slot, and `organizer` set to Organizer B's member id
**When**: The request is sent to the meetups create route with Organizer A's session
**Then**: The response is 400 with code `MALFORMED_REQUEST` (the body carries a field the API does not take); no meetup named "Spoof {{unique}}" exists; no meetup has Organizer B as organizer.
Traces: SC-11 (MEET-001 AC-11)
Check: fetch_url

**Scenario**: The first slot defaults to three days from today at 15:00 Vietnam time
**Given**: The business's clock reads `2026-12-28T10:00:00+07:00`; Organizer A opens `/meetups/new` without changing the slot
**When**: The page renders
**Then**: The first slot's day field reads 31/12/2026 and its time field reads 15:00.
Traces: SC-12 (MEET-001 Behaviour 5)
Check: render_url

**Scenario**: A half-filled slot row is left out of the saved slots
**Given**: Organizer A is on `/meetups/new` with the name "Half slot {{unique}}"; the first row is complete (30/12/2026, 15:00); the second row has a day and no time
**When**: Organizer A presses "Create meetup"
**Then**: The meetup is created; its stored `slots` list holds exactly one entry, `2026-12-30T15:00`.
Traces: SC-13 (MEET-001 Failure: invalid input)
Check: interact_page

**Scenario**: A name of exactly 80 characters and a description of exactly 600 characters are accepted
**Given**: Organizer A has a name of 80 characters and a description of 600 characters, and one complete slot
**When**: The create request is sent to the meetups create route with those values
**Then**: The response is 201 and the stored name has 80 characters and the stored description has 600 characters.
Traces: SC-14 (MEET-001 Boundary: 80 / 600 accepted)
Check: fetch_url

**Scenario**: A name of 81 characters is refused naming the field
**Given**: Organizer A has a name of 81 characters and one complete slot
**When**: The create request is sent to the meetups create route
**Then**: The response is 422 with code `VALIDATION_FAILED` whose details name the field `name`; no meetup with that name is stored.
Traces: SC-14 (MEET-001 Boundary: 81 refused)
Check: fetch_url

**Scenario**: A description of 601 characters is refused naming the field
**Given**: Organizer A has a name "Long text {{unique}}", a description of 601 characters, and one complete slot
**When**: The create request is sent to the meetups create route
**Then**: The response is 422 with code `VALIDATION_FAILED` whose details name the field `description`; no meetup with that name is stored.
Traces: SC-14 (MEET-001 Boundary: 601 refused)
Check: fetch_url

**Scenario**: The name field stops at 80 characters on the page
**Given**: Organizer A is on `/meetups/new`
**When**: The page renders and the name field is inspected
**Then**: The "What is it called?" input has a `maxlength` attribute of 80; the "What is it for?" textarea has a `maxlength` attribute of 600.
Traces: SC-14 (MEET-001 Boundary: field limits on the page)
Check: interact_page

**Scenario**: A failed create shows an error near the button, stores nothing and keeps the form's values
**Given**: Organizer A is on `/meetups/new` with the name "Failing create {{unique}}", the description "Keep me", and one complete slot 30/12/2026 at 15:00; the database refuses connections (`set_db_available` off)
**When**: Organizer A presses "Create meetup"
**Then**: An error message appears next to the "Create meetup" button; the page stays on `/meetups/new`; the name field still reads "Failing create {{unique}}", the description still reads "Keep me" and the slot still reads 30/12/2026 at 15:00; after the database is restored, the meetups list contains no meetup named "Failing create {{unique}}".
Traces: SC-15 (MEET-001 Failure: upstream failure)
Check: interact_page

## Meetups list (MEET-002)

**Scenario**: The list shows 10 rows of 12 meetups, a pager of 12 in total, newest day first
**Given**: Organizer A organises 12 meetups with different days, the newest on 31/12/2026; the business's clock reads `2026-12-28T10:00:00+07:00`
**When**: Organizer A opens `/meetups`
**Then**: The title "Meetups" is shown; the table captioned "Meetups" holds exactly 10 rows; the pager shows 12 in total; the first row's When is the newest day; the rows are in descending day order.
Traces: SC-16 (MEET-002 AC-1)
Check: render_url

**Scenario**: The page size choice of 10, 20 and 50 is applied by the server
**Given**: Organizer A organises 12 meetups; the list is open on `/meetups`
**When**: Organizer A chooses page size 20 and then page size 50 from the pager control
**Then**: With 20 chosen the table shows 12 rows; with 50 chosen the table still shows 12 rows and the pager reads 12 in total; each change sends a request to the server carrying the chosen page size.
Traces: SC-16 (MEET-002 AC-1, Behaviour 3)
Check: interact_page

**Scenario**: Choosing the stage "Locked in" sends `status=locked` and shows only locked meetups
**Given**: Organizer A organises meetups in several stages, including at least one locked and one surveying; `/meetups` is open
**When**: Organizer A opens the stage filter and chooses "Locked in"
**Then**: A request with `status=locked` is sent; every row in the table is a locked meetup; no surveying meetup is shown.
Traces: SC-17 (MEET-002 AC-2)
Check: interact_page

**Scenario**: Typing "coffee" in the search box sends `q=coffee` and shows the server's answer
**Given**: Organizer A organises meetups "Friday coffee {{unique}}" and "Tea time {{unique}}"; `/meetups` is open
**When**: Organizer A types "coffee" into the box labelled "Search meetups"
**Then**: A request with `q=coffee` is sent; the table lists "Friday coffee {{unique}}" and does not list "Tea time {{unique}}"; the list shown is the server's response to that request.
Traces: SC-18 (MEET-002 AC-3)
Check: interact_page

**Scenario**: A search that matches the description also matches the meetup
**Given**: Organizer A organises a meetup named "Plan {{unique}}" whose description is "bring the laptop"
**When**: Organizer A types "laptop" into "Search meetups"
**Then**: The table lists "Plan {{unique}}".
Traces: SC-18 (MEET-002 AC-3: search matches name and description)
Check: interact_page

**Scenario**: The address `/meetups?q=tea` pre-fills the search box and filters the list
**Given**: Organizer A organises a meetup "Tea time {{unique}}" and a meetup "Friday coffee {{unique}}"
**When**: Organizer A opens `/meetups?q=tea`
**Then**: The "Search meetups" box holds the text "tea"; the table lists "Tea time {{unique}}" and does not list "Friday coffee {{unique}}".
Traces: SC-19 (MEET-002 AC-4)
Check: interact_page

**Scenario**: A meetup without a venue shows "Not locked" in its Venue cell
**Given**: Organizer A organises a surveying meetup "No venue {{unique}}" with no locked venue
**When**: Organizer A opens `/meetups`
**Then**: The row for "No venue {{unique}}" has the text "Not locked" in its Venue cell.
Traces: SC-20 (MEET-002 AC-5)
Check: render_url

**Scenario**: The When header sorts by date ascending, then descending on a second press
**Given**: Organizer A organises at least three meetups with different days; `/meetups` is open with the default newest-first order
**When**: Organizer A presses the When column header once, then again
**Then**: After the first press a request with ascending date sort is sent and the rows run oldest day first; after the second press the rows run newest day first again and the request asks for descending order.
Traces: SC-21 (MEET-002 AC-6)
Check: interact_page

**Scenario**: The Meetup, Stage and Invited headers also sort through the server
**Given**: Organizer A organises at least two meetups; `/meetups` is open
**When**: Organizer A presses the "Meetup", "Stage" and "Invited" headers in turn
**Then**: Each press sends a request carrying a sort parameter for that column, and the table order matches the server's answer.
Traces: SC-21 (MEET-002 Behaviour 2)
Check: interact_page

**Scenario**: Filters that match nothing show the empty line and the "New meetup" button
**Given**: Organizer A organises meetups; `/meetups` is open
**When**: Organizer A types "zzz-no-such-{{unique}}" into "Search meetups"
**Then**: The text "No meetup matches. Clear the filters, or start a new one and send the invite link." is shown; a button "New meetup" is shown; the table has no meetup rows.
Traces: SC-22 (MEET-002 AC-7)
Check: interact_page

**Scenario**: The clear control appears while filtering and clears the filters
**Given**: Organizer A has typed "zzz-no-such-{{unique}}" into "Search meetups" and the empty line is shown
**When**: Organizer A presses the clear control
**Then**: The search box is empty; the empty line is gone; the table lists Organizer A's meetups again.
Traces: SC-22 (MEET-002 Behaviour 1: clear control)
Check: interact_page

**Scenario**: The list holds only meetups Organizer B did not organise or answer, and Organizer A's own are not shown to B
**Given**: Organizer A organises "A-only {{unique}}"; Organizer B organises "B-only {{unique}}" and has no response in "A-only {{unique}}"
**When**: Organizer B opens `/meetups`
**Then**: The table lists "B-only {{unique}}" and does not list "A-only {{unique}}".
Traces: SC-23 (MEET-002 AC-8, MEET-004 AC-3)
Check: interact_page

**Scenario**: A meetup that Organizer B answered as a member appears in B's list
**Given**: Organizer A organises "Answered {{unique}}" and Organizer B has a response (Going) in it
**When**: Organizer B opens `/meetups`
**Then**: The table lists "Answered {{unique}}".
Traces: SC-23 (MEET-002 AC-8, MEET-004 AC-3)
Check: interact_page

**Scenario**: The card menu offers "Habits" linking to `/habits`
**Given**: Organizer A is on `/meetups` with at least one meetup row
**When**: Organizer A opens the card menu of the list
**Then**: The menu contains "Habits"; following it opens `/habits`.
Traces: SC-24 (MEET-002 AC-9)
Check: interact_page

**Scenario**: The stage legend lists "All meetups" and each stage with its count
**Given**: Organizer A organises 2 surveying and 1 locked meetup
**When**: Organizer A opens `/meetups`
**Then**: The legend titled "Meetup stages" lists "All meetups" with count 3, "Surveying" with count 2 and "Locked in" with count 1, and the other stages with 0.
Traces: SC-25 (MEET-002 AC-10)
Check: render_url

**Scenario**: The Invited column shows max(invited, responses)
**Given**: Organizer A organises a meetup "Invited col {{unique}}" with stored `invited` 2 and 3 responses
**When**: Organizer A opens `/meetups`
**Then**: The row for "Invited col {{unique}}" shows 3 in the Invited column.
Traces: SC-26 (MEET-002 Behaviour 2: Invited = max(invited, responses))
Check: render_url

**Scenario**: The table shows a loading state while the list is fetched
**Given**: Organizer A is signed in; the meetups API answers slowly (held for several seconds by the test harness)
**When**: Organizer A opens `/meetups`
**Then**: While the response is pending the table area shows its loading state; once the response arrives the rows replace the loading state.
Traces: SC-26 (MEET-002 Behaviour 2: loading state; story UI state "loading")
Check: interact_page

## Meetup page (MEET-003)

**Scenario**: A surveying meetup shows the Surveying badge and the "Open the survey" button linking to the survey
**Given**: Organizer A organises a surveying meetup "Survey {{unique}}" with id `<id>`
**When**: Organizer A opens `/meetups/<id>`
**Then**: The stage badge reads "Surveying"; the next-step button reads "Open the survey"; its link is `/survey?m=<id>`.
Traces: SC-27 (MEET-003 AC-1)
Check: interact_page

**Scenario**: The next-step button reads the stage's wording for each stage
**Given**: Organizer A organises four meetups, one each in the stages Locked, Ordering (orders open), Split and Settled
**When**: Organizer A opens each meetup's page
**Then**: The button reads "Order drinks" for Locked, "Lock orders" for Ordering with orders open, "Split the bill" for Split, and "View the bill" for Settled.
Traces: SC-28 (MEET-003 AC-2)
Check: render_url

**Scenario**: A Locked meetup becomes Ordering when its first drink is added and its button then reads "Lock orders"
**Given**: Organizer A organises a meetup "Drink first {{unique}}" in stage Locked; no drink exists
**When**: Organizer A adds the first drink to the meetup through the drinks page (`/drinks?m=<id>`) and then opens `/meetups/<id>`
**Then**: The stage badge reads "Ordering"; the next-step button reads "Lock orders".
Traces: SC-29 (MEET-003 AC-2a)
Check: interact_page

**Scenario**: An Ordering meetup whose orders are locked shows "Split the bill" linking to the bill page
**Given**: Organizer A organises an Ordering meetup "Locked orders {{unique}}" with `orders_locked` true
**When**: Organizer A opens `/meetups/<id>`
**Then**: The next-step button reads "Split the bill"; its link is `/bill?m=<id>`.
Traces: SC-29 (MEET-003 AC-2b)
Check: interact_page

**Scenario**: With no locked time, "Add to my calendar" is disabled and When reads "Voting open"
**Given**: Organizer A organises a surveying meetup "No time {{unique}}" with no locked slot
**When**: Organizer A opens `/meetups/<id>`
**Then**: The button "Add to my calendar" is disabled; the When fact reads "Voting open".
Traces: SC-30 (MEET-003 AC-3)
Check: interact_page

**Scenario**: With a locked time, "Add to my calendar" downloads an .ics for the locked slot and venue
**Given**: Organizer A organises a meetup "Calendar {{unique}}" with the locked slot `2026-12-30T15:00` and the locked venue "Highlands Nguyễn Huệ" in area "District 1"
**When**: Organizer A presses "Add to my calendar" on `/meetups/<id>`
**Then**: A file with the `.ics` extension is downloaded; its start is 2026-12-30 15:00 in Asia/Ho_Chi_Minh (GMT+7); its LOCATION is "Highlands Nguyễn Huệ".
Traces: SC-31 (MEET-003 AC-4)
Check: interact_page

**Scenario**: The facts row reads "3 of 5 invited" and the waiting line reads 2 people when 5 are invited and 3 answered
**Given**: Organizer A organises a meetup "Waiting {{unique}}" with stored `invited` 5 and 3 responses (2 Going, 1 Not going)
**When**: Organizer A opens `/meetups/<id>`
**Then**: The Answered fact reads "3 of 5 invited" with the bar at 60%; the "Who is coming" card shows the line "2 invited people have not answered yet."
Traces: SC-32 (MEET-003 AC-5)
Check: render_url

**Scenario**: The waiting line reads in the singular for 1 missing answer
**Given**: Organizer A organises a meetup "One short {{unique}}" with stored `invited` 4 and 3 responses
**When**: Organizer A opens `/meetups/<id>`
**Then**: The line reads "1 invited person has not answered yet."
Traces: SC-33 (MEET-003 AC-6)
Check: render_url

**Scenario**: With invited 2 and 3 responses the page uses N = 3 and shows no waiting line
**Given**: Organizer A organises a meetup "N is max {{unique}}" with stored `invited` 2 and 3 responses
**When**: Organizer A opens `/meetups/<id>`
**Then**: Answered reads "3 of 3 invited"; no line about invited people who have not answered is shown.
Traces: SC-34 (MEET-003 AC-14)
Check: render_url

**Scenario**: With invited 0 and no responses the page reads "0 of 0 invited" with 0% and no waiting line
**Given**: Organizer A has created a meetup "Empty {{unique}}" that has stored `invited` 0 and no responses
**When**: Organizer A opens `/meetups/<id>`
**Then**: Answered reads "0 of 0 invited"; the bar reads 0%; no waiting line is shown.
Traces: SC-34 (MEET-003 AC-15)
Check: render_url

**Scenario**: A newly created meetup stores `invited` as 0
**Given**: Organizer A has just created a meetup "New invited {{unique}}"
**When**: The meetup record is read through the meetups collection
**Then**: `invited` is 0.
Traces: SC-34 (MEET-003 AC-16)
Check: fetch_url

**Scenario**: The viewer's "Not going" press changes only their own badge
**Given**: Organizer A has answered Going on the meetup "Rsvp {{unique}}"; Organizer B has answered Going and Organizer A's row and B's row are both listed in "Who is coming"
**When**: Organizer A presses "Not going" in their own row
**Then**: Organizer A's row badge reads "Not going"; Organizer B's row still reads "Going"; the number of other rows' badges is unchanged.
Traces: SC-35 (MEET-003 AC-7)
Check: interact_page

**Scenario**: Another person's row shows no answer buttons and the lock icon
**Given**: Organizer A opens a meetup where Organizer B has a row in "Who is coming"
**When**: The page renders
**Then**: B's row contains no "Going" or "Not going" buttons; B's row shows a lock icon with the label "Only this person can change their answer".
Traces: SC-36 (MEET-003 AC-8)
Check: interact_page

**Scenario**: "Copy link" copies the full invite URL and reads "Copied"
**Given**: Organizer A is on `/meetups/<id>` whose invite code is `<code>`
**When**: Organizer A presses "Copy link"
**Then**: The clipboard holds `https://<host>/join/<code>` where `<host>` is the page's own host; the button reads "Copied".
Traces: SC-37 (MEET-003 AC-9)
Check: interact_page

**Scenario**: "Open the invite page" opens `/join/<code>` without sign-in
**Given**: Organizer A is on `/meetups/<id>` and is signed out in a fresh browser session
**When**: The visitor presses "Open the invite page" on the invite card, after Organizer A's sign-in is established in that browser
**Then**: The browser is on `/join/<code>`; the invite page renders without asking for sign-in.
Traces: SC-37 (MEET-003 AC-10)
Check: interact_page

**Scenario**: An unknown meetup id shows the not-found page
**Given**: Organizer A is signed in; no meetup has the id "nope"
**When**: Organizer A opens `/meetups/nope`
**Then**: The page shows "Meetup not found", the card "No such meetup", the line "The address may be mistyped, or the meetup was deleted." and a link "All meetups" to `/meetups`.
Traces: SC-38 (MEET-003 AC-11)
Check: render_url

**Scenario**: The Calendar card's Google button is "Coming soon" and does nothing when pressed
**Given**: Organizer A is on `/meetups/<id>`
**When**: The Calendar card is inspected and its Google button is pressed
**Then**: The Google button is inside the "Coming soon" label; pressing it sends no request and changes the page's URL to nothing else.
Traces: SC-39 (MEET-003 AC-12)
Check: interact_page

**Scenario**: A stored slot `2026-12-30T15:00` is shown as 15:00 on 30/12/2026 in Vietnam time
**Given**: Organizer A organises a meetup "Shown {{unique}}" with the proposed slot `2026-12-30T15:00`
**When**: Organizer A opens `/meetups/<id>`
**Then**: The page shows "15:00" and "30/12/2026" for the slot; the time zone line reads "Time zone: Vietnam time (GMT+7)".
Traces: SC-39 (MEET-003 AC-13)
Check: render_url

## Who may read or change a meetup (MEET-004)

**Scenario**: Organizer B's change to Organizer A's meetup is refused with 403 and nothing changes
**Given**: Organizer A organises meetup M with name "Owned {{unique}}"; Organizer B is signed in
**When**: Organizer B sends a change request to meetup M that renames it to "Hijacked {{unique}}"
**Then**: The response is 403 with code `PERMISSION_DENIED`; the meetup record still reads "Owned {{unique}}".
Traces: SC-40 (MEET-004 AC-1)
Check: fetch_url

**Scenario**: Organizer B opening Organizer A's meetup sees "Meetup not found"
**Given**: Organizer A organises meetup M; Organizer B has no response in M
**When**: Organizer B opens `/meetups/<id of M>`
**Then**: The page shows "Meetup not found" and the card "No such meetup"; the meetup's name is not shown.
Traces: SC-40 (MEET-004 AC-2)
Check: render_url

**Scenario**: Organizer B opening Organizer A's meetup through the API gets 404
**Given**: Organizer A organises meetup M; Organizer B has no response in M
**When**: Organizer B requests the meetup M record through the meetups collection
**Then**: The response is 404 with code `NOT_FOUND`; the body does not contain the meetup's name.
Traces: SC-40 (MEET-004 AC-2)
Check: fetch_url

**Scenario**: Organizer B changing a venue created by Organizer A is refused with 403
**Given**: Organizer A created the venue "Highlands Nguyễn Huệ {{unique}}" through the form; Organizer B is signed in
**When**: Organizer B sends a change request that renames that venue
**Then**: The response is 403 with code `PERMISSION_DENIED`; the venue name is unchanged.
Traces: SC-40 (MEET-004 AC-4)
Check: fetch_url

**Scenario**: The Organizer's own meetup changes are not refused by the permission rule
**Given**: Organizer A organises meetup M
**When**: Organizer A sends a change request to meetup M that renames it to "Renamed {{unique}}"
**Then**: The response is 200; the meetup record reads "Renamed {{unique}}".
Traces: SC-40 (MEET-004 AC-1, control case for the organizer's own meetup)
Check: fetch_url

**Scenario**: A create request with an unknown field is refused, not silently ignored
**Given**: Organizer A is signed in; the request body holds a valid name and slot plus a field "invited_guests" that the API does not define
**When**: The request is sent to the meetups create route
**Then**: The response is 400 with code `MALFORMED_REQUEST`; no meetup is stored from that request.
Traces: contract (malformed request rule); SC-11 (MEET-001 AC-11)
Check: fetch_url

## Not checked here

- **Admin reads and edits any meetup, and changes `invited`** (MEET-004 Behaviour 1, SRS §2): the Admin management area is not built by this story; it belongs to the admin overview story.
- **Venue change or delete by an Admin** (MEET-004 Behaviour 3): Admin-only management area, not this story.
- **The invite page `/join/:code` content and guest answers**: `survey` story; this story checks only that the link opens without sign-in (SC-37).
- **Locking time and venue, RSVP write path, reminders content**: `survey` story (SURV-008 owns the reminder schedule shown here).
- **Drinks, bill and habits pages**: `drinks`, `billing`, `habits` stories; this story checks only the links to them and the stage the drinks flow sets.
- **Google Calendar event and email invites**: AFTER LAUNCH, drawn as "Coming soon"; no key is requested and no case checks a connection.
- **Concurrent edit of one meetup**: SRS §4 states no conflict case applies.
- **Organizer role check on sign-in**: `auth` story.

## Ambiguities raised to TL

- **SC-11 versus the request-field rule**: SC-11 says a create request carrying another member as `organizer` is stored with the session's member. The backend rule says a field the contract does not define is rejected with 400. The case above expects 400 and no record for Organizer B. TL to decide whether `organizer` is a defined request field; if it is, SC-11 must be rewritten to say the value is ignored and the record holds the session member, and this case changes with it.
- **Admin `invited` edit**: the SRS says only an Admin changes `invited`, but the Admin path is not in this story's scope; the case for it is listed under Not checked here.

## Coverage check (read back against the story plan)

| SC | Cases |
|---|---|
| SC-1 | Form shows every element |
| SC-2 | Create lands on page with invite link |
| SC-3 | Stored record values |
| SC-4 | Two codes differ, ≥ 8 chars |
| SC-5 | Slot stored and shown as Vietnam time |
| SC-6 | Empty name blocked and focused |
| SC-7 | Remove leaves one row |
| SC-8 | Café added and ticked |
| SC-9 | Empty café adds nothing |
| SC-10 | Cancel creates nothing |
| SC-11 | Other member as organizer (400 per rule; see ambiguity) |
| SC-12 | Default first slot three days ahead at 15:00 |
| SC-13 | Half-filled row left out |
| SC-14 | 80/600 accepted; 81/601 refused; page maxlength |
| SC-15 | Create fails: error near button, values kept, nothing stored |
| SC-16 | 10 rows, pager 12, newest first, page size server-side |
| SC-17 | Stage filter sends status=locked |
| SC-18 | Search sends q; matches description too |
| SC-19 | `?q=tea` pre-fills and filters |
| SC-20 | "Not locked" venue cell |
| SC-21 | When / Meetup / Stage / Invited sort on server |
| SC-22 | Empty line, New meetup button, clear control |
| SC-23 | Organizer B does not see A's; sees answered meetup |
| SC-24 | Card menu "Habits" |
| SC-25 | Legend with counts |
| SC-26 | Invited = max(invited, responses); loading state |
| SC-27 | Surveying badge and "Open the survey" link |
| SC-28 | Button wording per stage |
| SC-29 | Locked → Ordering on first drink; Split link |
| SC-30 | Calendar disabled, "Voting open" |
| SC-31 | .ics start and location |
| SC-32 | "3 of 5 invited", waiting line |
| SC-33 | Singular waiting line |
| SC-34 | N = max; 0 of 0 with 0%; new meetup invited 0 |
| SC-35 | Own Not going changes only own badge |
| SC-36 | Other row: no buttons, lock icon |
| SC-37 | Copy link; open invite page without sign-in |
| SC-38 | Not-found page |
| SC-39 | Google button Coming soon and inert; Vietnam time display |
| SC-40 | 403 on change; 404 on read; 403 on venue change |
