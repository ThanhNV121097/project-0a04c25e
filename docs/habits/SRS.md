# SRS — Habits

Module: `habits`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

Keeps the history of a person's meetups and shows basic statistics worked out from stored data: the hours people are free, the drinks ordered most, the cafés visited most, and who usually pays or still owes. Suggesting a time and a café for the next meetup is deferred by the brief and is not built.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Organizer | Signed-in account | See the history and statistics of the meetups they took part in (organised or answered as a member) |
| Admin | Operator | Same for their own participation; platform figures are in `overview` |

## 3. Scope

**In scope**

- Habits: meetup history and basic personal stats

**Out of scope**

- Suggesting a time and a venue for the next meetup — deferred; the page says "Suggestions for the next meetup, from these habits, come in a later release."
- Guest statistics: a guest has no account, so no habits page.
- Platform-wide statistics — `overview`.

## 4. Functional requirements

### 4.1 Habits: meetup history and basic personal stats

**Requirement HAB-001 — Habit figures**

*As an* Organizer, *I want* four headline figures, *so that* I see my group's pattern at a glance.

Behaviour:

1. `/habits` has the title "Habits" and a row "Habit figures": "Meetups together" (sub "that already happened"; the count of the person's meetups that are Splitting or Settled), "Usual start" (the hour most of the person's meetups began, in Vietnam time, sub "the hour most meetups began"), "Favourite café" (sub "Visits: n") and "Most ordered" (sub "Orders: n").
2. Figures are computed on the server from the caller's meetups, orders and payments only.
3. A figure with no data reads "—".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 4 meetups, 3 of them Splitting or Settled | `/habits` opens | "Meetups together" reads 3 |
| AC-2 | Meetups starting 15:00, 15:00 and 19:00 | The page opens | "Usual start" reads 15:00 |
| AC-3 | 3 visits to "Cà phê Muối", 1 elsewhere | The page opens | "Favourite café" reads "Cà phê Muối" with "Visits: 3" |
| AC-4 | The most ordered drink with 7 orders | The page opens | "Most ordered" shows it with "Orders: 7" |
| AC-5 | No history | The page opens | The figures read "—" |
| AC-6 | The page | It renders | The four labels and their sub-lines are present |
| AC-7 | Organizer A, whose meetups differ from B's | A opens the page | Only A's meetups count |

**Requirement HAB-002 — When and where charts**

*As an* Organizer, *I want* to see the hours we are free and where we go, *so that* I plan better.

Behaviour:

1. "When your group is free" shows a bar chart of the hours of the day with the line "Each bar counts the hours people said they were free, plus the hours past meetups actually started." The hours are in Vietnam time (the person's free slots and the started hours of their meetups).
2. "Where you go" shows a ring chart of the person's meetups per café.
3. The charts' accessible labels are "How many times each hour of the day came up" and "Meetups held at each café".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Free slots at 15:00 (4 people) and 19:00 (1 person), no meetup started | The chart renders | Hour 15 has a bar of 4 and hour 19 a bar of 1 |
| AC-2 | A meetup started at 15:00 | The chart renders | Hour 15 is one higher |
| AC-3 | A slot `2026-12-30T00:30` | The chart renders | It counts in hour 0 and not 17 (no browser zone shift) |
| AC-4 | 2 meetups at A and 1 at B | The ring renders | A is twice the size of B |
| AC-5 | The cards | They render | The title, line and the two aria labels are present |

**Requirement HAB-003 — Drinks and payers**

*As an* Organizer, *I want* my usual drinks and who owes, *so that* I can chase payments.

Behaviour:

1. "What you order most" lists drinks as progress rows with counts, most first.
2. "Who pays and who owes" is a table: Person, "Times paid" (how many meetups they paid the venue for) and "Still owes" (VND outstanding for meetups the viewer organised or paid for), danger-coloured when above 0.
3. Amounts are VND; outstanding is the sum of unpaid payments of that person in those meetups.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Drink X ordered 6 times, Y 3 times | The card renders | X first with 6, Y second with 3 |
| AC-2 | A paid the venue in 2 meetups | The table renders | A's "Times paid" reads 2 |
| AC-3 | B has unpaid shares of 50.000 ₫ and 20.000 ₫ in meetups the viewer organised | The table renders | B's "Still owes" reads `70.000 ₫` |
| AC-4 | B owes in a meetup the viewer neither organised nor paid for | The table renders | That debt is not counted |
| AC-5 | A person who owes nothing | The table renders | `0 ₫` in the soft colour |

**Requirement HAB-004 — Meetup history**

*As an* Organizer, *I want* a paged list of past meetups, *so that* I can find what happened.

Behaviour:

1. "Meetup history" is a table captioned "Meetup history": Date, Meetup (a link to the detail page), Café, Paid by, Total (the grand total in VND or "—" when no bill), Stage badge; Date, Meetup and Total sort; newest first by default; 8 per page; paging and sorting are done by the server and the list contains only the caller's meetups.
2. With no history the table shows "Your group has no history yet. The first meetup starts it." and a "Start a meetup" button to `/meetups/new`.
3. The page ends with the line "Suggestions for the next meetup, from these habits, come in a later release."

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 11 meetups | The table renders | 8 rows on page 1, 3 on page 2, newest first |
| AC-2 | A meetup with bill 500.000 and extras giving 470.000 | The row renders | Total reads `470.000 ₫` |
| AC-3 | A meetup without a bill | The row renders | Total reads "—" |
| AC-4 | No meetups | The table renders | "Your group has no history yet. The first meetup starts it." and "Start a meetup" |
| AC-5 | The Total header | It is pressed | The server sorts by it |
| AC-6 | A meetup name | It is pressed | The meetup page opens |
| AC-7 | The page | It renders | The suggestions-later line is the last element |
| AC-8 | Organizer A | Requests B's meetups by id | They are not returned |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | A person with no history | Figures "—", empty charts, the history empty state of HAB-004 |
| Not permitted | Another person's statistics requested | Only the caller's data is ever returned |
| Boundary | Page beyond the last | Empty list with the real total |
| Upstream failure | Statistics endpoint fails | The table shows its loading state then no rows; figures stay "—" (the design draws no separate error screen) |

**Data touched** (read only)

| Field | Type | Required | Rule |
|---|---|---|---|
| meetups | records | — | Where the caller organised or answered |
| responses.free_slots | list | — | Hour in Vietnam time |
| orders | records | — | Counted per drink |
| payments | records | — | Unpaid amounts, who paid |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Habits | `/habits`: figures, charts, drinks and payers, history, note | HAB-001 … HAB-004 | default, empty history, loading (history table) |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | Statistics for 500 meetups answer within 1 s at p95 on a local database |
| Localisation | Hours in GMT+7; money in VND |
| Accessibility | Charts have text labels; the table has a caption |

## 7. Dependencies and assumptions

- **Depends on:** `meetups`, `survey`, `drinks`, `billing` for the data read.
- **Assumption:** "who usually pays" is read as who paid the venue, from `paid_by`.

| Open question | Proposed default | Who decides |
|---|---|---|
| The brief says each person sees their own habits; the design's charts read like a group's | Scope to meetups the person took part in, as above | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Habits: meetup history and basic personal stats | HAB-001 … HAB-004 | `test-cases/habits.md` |
