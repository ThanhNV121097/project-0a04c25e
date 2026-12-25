# SRS — Overview dashboard and admin figures

Module: `overview`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

The home screen an Organizer opens every day (figures, charts, what is next and the reminder schedule) and the Admin's platform overview with totals and the way into the data tables. Without it the organizer has no single place to see what needs attention.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Organizer | Signed-in account | See `/` for their own meetups |
| Admin (Quản trị viên) | Operator | See `/` for their own meetups and `/admin` for the platform; open the data tables |

## 3. Scope

**In scope**

- Overview dashboard and admin platform figures

**Out of scope**

- The data tables themselves — `data`.
- Creating the Google Calendar event — AFTER LAUNCH (drawn "Coming soon" on "Next up").
- Sending reminders — not built (see `survey`).

## 4. Functional requirements

### 4.1 Overview dashboard and admin platform figures

**Requirement OVER-001 — Overview figures**

*As an* Organizer, *I want* four figures on top, *so that* I know what needs attention.

Behaviour:

1. `/` has the title "Overview" (test id `overview-title`) and a "New meetup" button to `/meetups/new`.
2. A row "Key figures" shows: "Upcoming meetups" (count of the organizer's meetups whose day is today or later and not settled, sub "Next: <name>, <date>" or "Nothing planned yet"); "Answers in" (responses as a percentage of N, over the organizer's meetups that are not settled; N is the sum of each such meetup's displayed invited number max(invited, responses), see `meetups` MEET-003; 0% when N is 0; with a bar and sub "n of N invited have answered"); "Total to split" (sum of grand totals, sub "<amount> still to collect"); "Not paid yet" (count of unpaid payments, sub listing their names or "Everyone has paid").
3. Figures cover only the signed-in organizer's meetups and what they are owed. "Today" is the Vietnam day.
4. Money is VND; dates `dd/mm/yyyy`.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 2 upcoming meetups, the next "Friday coffee" on 30/12/2026 | `/` opens | "Upcoming meetups" reads 2 with "Next: Friday coffee, 30/12/2026" |
| AC-2 | No upcoming meetups | `/` opens | The figure is 0 with "Nothing planned yet" |
| AC-3 | One unsettled meetup with stored `invited` 8 and 6 responses | `/` opens | "Answers in" reads 75% with "6 of 8 invited have answered" |
| AC-3a | One unsettled meetup with stored `invited` 0 and 2 responses | `/` opens | "Answers in" reads 100% with "2 of 2 invited have answered" (N = max(0, 2)) |
| AC-3b | No unsettled meetup, or `invited` 0 and no responses | `/` opens | "Answers in" reads 0% with "0 of 0 invited have answered" and no division error |
| AC-4 | Grand totals 470.000 and 300.000, 200.000 still unpaid | `/` opens | "Total to split" reads `770.000 ₫` with "200.000 ₫ still to collect" |
| AC-5 | 2 unpaid people, Chi and Nam | `/` opens | "Not paid yet" reads 2 with "Chi, Nam" |
| AC-6 | Everyone has paid | `/` opens | "Not paid yet" reads 0 with "Everyone has paid" |
| AC-7 | Organizer B's meetups exist | Organizer A opens `/` | B's meetups are not in any figure |
| AC-8 | The Vietnam date is 30/12 and a meetup is on 30/12 | `/` opens | It counts as upcoming |
| AC-9 | A figure is changed in the database | The page reloads | The figure changes with it |

**Requirement OVER-002 — Charts and lists**

*As an* Organizer, *I want* to see spending, who is coming and meetups in progress, *so that* I act on the next one.

Behaviour:

1. "Spending overview": a line chart of money the group spent each month in VND (label "Money the group spent each month, in VND") with a card menu "All meetups" and "Habits".
2. "Who is coming": the next meetup's name and a ring of Going / Not going / No answer (label "Going, not going and no answer for the next meetup"). No answer = max(0, N − Going − Not going), N as defined in `meetups` §7 (max of stored `invited` and responses).
3. "Meetups in progress": up to five progress rows (unsettled meetups by stage, plus the latest settled one marked "Complete!") each linking to its page; under it the stage legend ("All meetups", "n meetups").
4. "Next up": "<name> is on <date> at <time>, <venue>." ("venue not locked yet" when none), an "Open meetup" link and "Create the Google Calendar event" drawn "Coming soon"; with no meetup: "Nothing is planned. Start a meetup and send the invite link to your group." and "New meetup".
5. "Reminders": see `survey` SURV-008, for the next meetup.
6. "House rules" lists three rules: everyone edits only their own answers and drink order; orders lock when the organizer presses Lock orders; amounts are in VND and times are Vietnam time (GMT+7).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Spend of 400.000 in Oct and 800.000 in Nov | The chart renders | Two points with those VND values |
| AC-2 | A next meetup with 3 going, 1 not going, 5 invited | The ring renders | Going 3, Not going 1, No answer 1 |
| AC-3 | 7 unsettled meetups | The list renders | At most 5 rows are shown, each linking to `/meetups/<id>` |
| AC-4 | A settled meetup | The list renders | Its row reads "Complete!" |
| AC-5 | Next meetup 2026-12-30 15:00, no venue | "Next up" renders | "… is on 30/12/2026 at 15:00, venue not locked yet." |
| AC-6 | No meetups | "Next up" renders | The empty line and "New meetup" show |
| AC-7 | "Next up" | It renders | "Create the Google Calendar event" is "Coming soon" and inert |
| AC-8 | "House rules" | It renders | The three rules are present |
| AC-9 | The spending card menu | "Habits" is chosen | `/habits` opens |
| AC-10 | A meetup with `date` in October | The spending chart renders | Its bill counts in October |

**Requirement OVER-003 — Platform overview for Admin**

*As an* Admin, *I want* platform totals, *so that* I know how the product is used.

Behaviour:

1. `/admin` (title "Platform overview", button "Manage data" to `/admin/data/meetups`) shows "Platform figures": "Meetups" (count), "Members" (count), "Money split" (sum of grand totals) and "Collected" (percentage of payment amounts paid, with a bar and "<amount> still outstanding").
2. "Meetups per month" (line chart, label "Number of meetups held each month"), "Meetups by stage" (ring, label "Meetups in each stage"), "Busiest organizers" (top five by meetups, progress rows) and "Data tables" with the line "Every record the app shows lives in one of these tables: search, filter, add, edit and export." and links to Meetups, Members, Venues, Menu items, Survey answers, Drink orders, Payments, Banks.
3. The figures are platform-wide, computed on the server, and the endpoint answers 403 to a non-admin. A non-admin opening `/admin` sees "Admins only" (`auth` AUTH-003).
4. Active organizers, responses and orders totals are also returned by the endpoint.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 40 meetups and 25 members | An Admin opens `/admin` | "Meetups" 40 and "Members" 25 |
| AC-2 | Payments: 300.000 paid and 100.000 unpaid | The page opens | "Collected" 75% with `100.000 ₫ still outstanding` |
| AC-3 | No payments | The page opens | "Collected" 0% and `0 ₫ still outstanding` (no division by zero) |
| AC-4 | Meetups in each stage | The ring renders | Slices equal the counts per stage |
| AC-5 | Organizers with 9, 5, 2 meetups | "Busiest organizers" renders | In that order, the longest bar for 9 |
| AC-6 | The Data tables card | It renders | Eight links to `/admin/data/<table>` with their names and the card's line |
| AC-7 | An Organizer | Calls the platform endpoint | 403 |
| AC-8 | An Admin | "Manage data" is pressed | `/admin/data/meetups` opens |
| AC-9 | The Admin page | It renders | Both chart labels and the "Platform figures" label are present |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | No meetups, answers or payments | Zero figures, "Nothing planned yet", empty charts, "Nothing is planned…" on Next up |
| Not permitted | Organizer on `/admin` or its endpoint | "Admins only" page; 403 |
| Boundary | No payments (division) | Percent shows 0% |
| Loading | First fetch | The page content waits hidden up to 1.5 s (`data` DATA-007), then shows without moving |
| Upstream failure | Figures endpoint fails | The figures read 0 and no failure screen is drawn (none exists in the design); the error is logged |

**Data touched** (read only)

| Field | Type | Required | Rule |
|---|---|---|---|
| meetups, responses, payments, orders, members | records | — | Organizer: own meetups only; Admin: all |
| grand total | VND | — | bill_total + shipping − discount + tip, ≥ 0 |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Overview | `/`: figures, spending, who is coming, in progress, next up, reminders, rules | OVER-001, OVER-002 | default, nothing planned |
| Platform overview | `/admin`: figures, charts, busiest organizers, data tables | OVER-003 | default, denied (non-admin) |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | Both figure endpoints answer within 1 s at p95 for 1,000 meetups on a local database |
| Localisation | VND with ₫; dates `dd/mm/yyyy`; times GMT+7 |
| Security | The platform endpoint checks the Admin role on the server |
| Accessibility | Charts carry text labels; progress bars carry text values |

## 7. Dependencies and assumptions

- **Depends on:** `auth` (role), `data`, `meetups`, `survey`, `billing`.
- **Assumption:** "Upcoming" means the meetup's day is today or later in Vietnam time and its stage is not Settled.

| Open question | Proposed default | Who decides |
|---|---|---|
| Does an Admin's `/` show all meetups? | No: only their own; the platform view is `/admin` | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Overview dashboard and admin platform figures | OVER-001, OVER-002, OVER-003 | `test-cases/overview-and-admin-figures.md` |
