# SRS — Meetups and invite link

Module: `meetups`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

Lets an Organizer create a meetup (name, description, proposed times, proposed cafés), get one invite link to send to the group, find their meetups in a filterable list and follow one meetup through its stages. Without it there is nothing for friends to answer.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Organizer | Signed-in account | Create meetups; list and open meetups they organise or answered as a member; edit only their own meetups; add a café |
| Admin | Operator | Read and edit any meetup through the management area |
| Guest | Opens an invite link | Only the invite page (`survey` module); no access here |

## 3. Scope

**In scope**

- Create and manage meetups: meetups and invite link

**Out of scope**

- The invite page and guest answers — `survey`.
- Locking the final time and venue — `survey`.
- Drinks, bill, habits — `drinks`, `billing`, `habits`.
- Creating the event in Google Calendar and inviting by email — AFTER LAUNCH (drawn "Coming soon" on the meetup page).
- Deleting a meetup from the app — not in the design; the Admin can do it in the management area.

## 4. Functional requirements

### 4.1 Create and manage meetups: meetups and invite link

**Requirement MEET-001 — Create a meetup**

*As an* Organizer, *I want* to propose times and cafés and get an invite link, *so that* my group can answer.

Behaviour:

1. `/meetups/new` has the title "New meetup" and a card "The basics" with: "What is it called?" (required, ≤ 80 characters), "What is it for?" (≤ 600), "Times to choose from" — rows of a day and a time (each with a remove button "Remove this time" when more than one row exists) and an "Add a time" button, with the hint "Times are Vietnam time (GMT+7). Friends tick the ones they are free for." — and "Cafés in the running": the venues as toggle buttons showing name and area.
2. A new café can be added inline: "A café that is not listed" (name ≤ 80), "Area", and "Add café"; it is created as a venue (kind coffee) and ticked at once. An empty name adds nothing.
3. "Create meetup" and "Cancel" (back to `/meetups`) end the form. On a valid submit the server creates the meetup with the organizer taken from the session, status `surveying`, the slots stored as Vietnam local `YYYY-MM-DDTHH:mm`, `date` the first slot's day, orders not locked and the bill fields 0, and a unique, unguessable invite code. The Organizer lands on `/meetups/<id>`.
4. A side card "What happens next" lists four steps, and a card "The journey of a meetup" shows the five stages.
5. The first slot defaults to three days from today at 15:00 Vietnam time.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/meetups/new` | It opens | The title, the basics card, the time row, the "Add a time" button and its hint, the café toggles, "A café that is not listed", "Create meetup", "Cancel", "What happens next" with four lines and "The journey of a meetup" are shown |
| AC-2 | A name "Friday coffee" and one slot | "Create meetup" is pressed | The Organizer is on `/meetups/<id>` and the page shows the invite link `/join/<code>` |
| AC-3 | The created record | It is read | status is `surveying`, organizer is the signed-in member, `orders_locked` is false |
| AC-4 | Two meetups are created | Their codes are compared | They differ and each is at least 8 characters |
| AC-5 | A slot 2026-12-30 at 15:00 entered | The meetup is read | The slot is stored as `2026-12-30T15:00`, shown as 15:00 on 30/12/2026 |
| AC-6 | An empty name | "Create meetup" is pressed | The browser blocks the submit and focuses the name |
| AC-7 | Two slot rows | The remove button on one is pressed | One row remains, with no remove button |
| AC-8 | Café name "Highlands Nguyễn Huệ" and area "District 1" | "Add café" is pressed | The venue is created and its toggle appears ticked |
| AC-9 | An empty café name | "Add café" is pressed | Nothing is created |
| AC-10 | The form | "Cancel" is pressed | `/meetups` opens and nothing is created |
| AC-11 | A request that sends `organizer` of another member | It is submitted | The stored organizer is still the session's member |

**Requirement MEET-002 — Meetups list**

*As an* Organizer, *I want* to find a meetup by name or stage, *so that* I can open it quickly.

Behaviour:

1. `/meetups` has the title "Meetups", a "New meetup" button, a stage legend ("Meetup stages", "All meetups" and one entry per stage with its count), and a card "All meetups" holding a search box ("Search for…" labelled "Search meetups"), a stage filter ("Any stage"), a clear control when filtering, and a table captioned "Meetups".
2. Columns: Meetup (a link to the detail page), When (date, plus the locked time), Venue ("Not locked" when none), Organizer, Stage (badge), Invited (shows N = max(`invited`, responses), §7). Meetup, When, Stage and Invited sort; the default order is newest day first.
3. Paging (10, 20 or 50 per page) and sorting are done by the server; search matches name and description; the stage filter asks the server. `?q=` in the address pre-fills the search.
4. The list holds only meetups the person organises or answered as a member. The empty list shows "No meetup matches. Clear the filters, or start a new one and send the invite link." with a "New meetup" button.
5. The card menu offers "Habits".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Organizer with 12 meetups | `/meetups` opens | 10 rows, a pager showing 12 in total, sorted newest day first |
| AC-2 | The same | Stage "Locked in" is chosen | A request with `status=locked` is sent and only locked meetups show |
| AC-3 | The same | "coffee" is typed | A request with `q=coffee` is sent and the list is the server's answer |
| AC-4 | `/meetups?q=tea` | It opens | The search box holds "tea" and the list is filtered |
| AC-5 | A meetup without a venue | The list renders | Its Venue cell reads "Not locked" |
| AC-6 | The When header | It is pressed | The server sorts by date ascending, then descending on a second press |
| AC-7 | Filters that match nothing | The list renders | The empty line and "New meetup" button are shown |
| AC-8 | Organizer A | The list loads | None of Organizer B's meetups is present |
| AC-9 | The card | Its menu is opened | "Habits" links to `/habits` |
| AC-10 | The page | It renders | The legend lists each stage with its count |

**Requirement MEET-003 — Meetup page**

*As an* Organizer, *I want* one page for a meetup, *so that* I see its facts, progress, people and invite link.

Behaviour:

1. `/meetups/:id` shows the meetup name with its stage badge; a primary button for the next step (surveying "Open the survey", locked "Order drinks", ordering "Lock orders" while orders are open and "Split the bill" once orders are locked, split "Split the bill", settled "View the bill"; a meetup moves from Locked to Ordering when its first drink is added or its orders are locked, whichever comes first) linking to the matching page with `?m=<id>`; and "Add to my calendar", disabled until a time is locked, which downloads an .ics file for the locked slot and venue.
2. A facts row shows: When (locked time, or "Voting open"), Venue ("Venue not locked yet" when none), "Times proposed: n", Going (with "n not going"), Answered ("n of N invited", N = max(`invited`, responses) as defined in §7; the bar is n ÷ N, 0% when N is 0), Drinks ordered.
3. "Where it stands" lists the journey: Answers in, Time and venue locked, Drink orders, Bill split, Money back, each "Done", "Locked" or "Waiting".
4. "Details" shows Organizer, Venue, "Times proposed", venues proposed and "Time zone: Vietnam time (GMT+7)".
5. "Invite link" shows the sentence "Send this link to your group. Friends open it, answer and order without an account.", the link `/join/<code>`, a "Copy link" button (reads "Copied" after) and "Open the invite page".
6. "Who is coming" lists each person with an Going / Not going / No answer badge; the viewer's own row has "Going" and "Not going" buttons; other rows show a lock icon "Only this person can change their answer"; a line "n invited people have not answered yet." (singular "1 invited person has not answered yet.") shows when some are missing. The viewer's two buttons change only their own response.
7. A "Calendar" card explains the add-to-calendar button and draws "Create the Google Calendar event" inside "Coming soon". A "Reminders" card shows the schedule (see `survey` SURV-008).
8. An unknown or inaccessible id shows "Meetup not found", the card "No such meetup", the line "The address may be mistyped, or the meetup was deleted." and a link "All meetups".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A surveying meetup | Its page opens | The badge reads Surveying, the next-step button reads "Open the survey" and links to `/survey?m=<id>` |
| AC-2 | A meetup in each stage | Its page opens | The button reads Order drinks / Lock orders / Split the bill / View the bill as listed |
| AC-2a | A Locked meetup | Its first drink is added | The stage becomes Ordering and the button reads "Lock orders" |
| AC-2b | An Ordering meetup whose orders are locked | Its page opens | The button reads "Split the bill" and links to `/bill?m=<id>` |
| AC-3 | No locked time | The page opens | "Add to my calendar" is disabled and the When fact reads "Voting open" |
| AC-4 | A locked time | "Add to my calendar" is pressed | An .ics file is downloaded whose start is the locked slot in Vietnam time and whose location is the venue |
| AC-5 | A meetup with 5 invited and 3 responses | The page opens | Answered reads "3 of 5 invited" and the people card says "2 invited people have not answered yet." |
| AC-6 | 4 invited and 3 responses | The page opens | The line reads "1 invited person has not answered yet." |
| AC-7 | The viewer has answered Going | They press "Not going" | Their row's badge becomes Not going and others' rows are unchanged |
| AC-8 | Another person's row | It renders | It shows no answer buttons and shows the lock icon |
| AC-9 | The invite card | "Copy link" is pressed | The full `https://<host>/join/<code>` is copied and the button reads "Copied" |
| AC-10 | The invite card | "Open the invite page" is pressed | `/join/<code>` opens without sign-in |
| AC-11 | `/meetups/nope` | It opens | "Meetup not found", "No such meetup", the line and the "All meetups" link are shown |
| AC-12 | The page | It renders | The Calendar card's Google button is "Coming soon" and inert |
| AC-13 | Slots stored `2026-12-30T15:00` | The page renders | They show 15:00, 30/12/2026, Vietnam time |
| AC-14 | Stored `invited` 2 and 3 responses | The page opens | Answered reads "3 of 3 invited" (N = max(2, 3)) and no waiting line shows |
| AC-15 | Stored `invited` 0 and no responses | The page opens | Answered reads "0 of 0 invited" with 0% and no waiting line |
| AC-16 | A newly created meetup | It is read | `invited` is 0 |

**Requirement MEET-004 — Who may read or change a meetup**

*As an* Organizer, *I want* only my own meetups editable, *so that* nobody changes my plan.

Behaviour:

1. Only the meetup's organizer (or an Admin) can change its fields. Another Organizer's attempt is refused with 403.
2. An Organizer reads meetups they organise or have a response in; asking for any other meetup answers 404.
3. A venue added from the form belongs to the platform's venues list and any Organizer may tick it; only an Admin changes or deletes venues afterwards.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Meetup of Organizer A | Organizer B sends a change | 403 and no change |
| AC-2 | The same | Organizer B opens `/meetups/<id>` | "Meetup not found" |
| AC-3 | Organizer B answered A's meetup as a member | B opens the list | A's meetup is present |
| AC-4 | A venue created by A | Organizer B changes its name | 403 |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Empty name; slot row with no day or time | Browser blocks the name; a half-filled slot row is left out of the saved slots |
| Boundary | Name 80 chars / description 600 / 81 / 601 | Accepted at the limit; over it is refused with the field's name |
| Not found | Unknown id | "Meetup not found" page |
| Not permitted | See MEET-004 | 403 / 404 as stated |
| Upstream failure | Create fails | The error message is shown near the button, nothing is half-saved, the form keeps its values |
| Conflict | Not applicable: only one organizer can edit a meetup, and the design offers no concurrent edit |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| name | text | yes | ≤ 80 |
| description | text | no | ≤ 600 |
| slots | list of local times | yes | `YYYY-MM-DDTHH:mm`, Vietnam time |
| venue_options | list of venue ids | no | Proposed cafés |
| status | stage | yes | surveying, locked, ordering, split, settled |
| organizer | member id | yes | From the session |
| invite_code | text | yes | Unique, unguessable, ≤ 24 |
| invited | number | yes | Stored whole number ≥ 0, 0 on create. Only an Admin changes it (management area); the app never lowers it. The figure shown everywhere is N = max(invited, number of responses) |
| date | text | yes | First slot's day, then the locked day |
| venue (name, area, kind) | venue | no | Venue name ≤ 80, area ≤ 60 |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| New meetup | `/meetups/new` | MEET-001 | default |
| Meetups | `/meetups` table with stage legend | MEET-002 | default, loading (table loading), empty |
| Meetup | `/meetups/:id` | MEET-003 | default, not found |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | The list answers within 500 ms at p95 for 1,000 meetups on a local database |
| Localisation | Times in GMT+7, dates `dd/mm/yyyy`; copy in English |
| Security | The invite code carries at least 40 bits of randomness and is not derived from the name |
| Accessibility | Slot rows have labelled day and time inputs; toggles use `aria-pressed` |

## 7. Dependencies and assumptions

- **Depends on:** `auth` (organizer from the session), `data` (collections API), `survey` (responses counted here).
- **Assumption (the one definition of "invited"):** `invited` is a stored number on the meetup, 0 when created, changed only by an Admin in the management area (the design has no field for it). Everywhere the app shows a count of invited people it shows N = max(`invited`, number of responses), so N is never below the people who answered. "Waiting" = N − responses, and the waiting line is hidden when that is 0. Percentages divide by N and read 0% when N is 0. "No answer" = N − Going − Not going (never below 0).

| Open question | Proposed default | Who decides |
|---|---|---|
| Should an Organizer be able to type how many people they invited? The design has no field for it | No: the stored `invited` is Admin-only; for a new meetup N equals the responses received, so the waiting line appears only once an Admin sets a larger number | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Create and manage meetups: meetups and invite link | MEET-001 … MEET-004 | `test-cases/create-and-manage-meetups.md` |
