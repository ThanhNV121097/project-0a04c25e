# Story — Habits: meetup history and basic personal stats

Module: `habits` · Requirements: HAB-001 … HAB-004 · Plan item 9

## User story

As an Organizer (a signed-in member; an Admin sees the same for their own participation), I want to see four headline figures, charts of when my group is free and where we go, my usual drinks, who pays and who owes, and a paged history of my meetups, so that I understand my group's pattern and can chase payments.

## In scope

- `/habits` page: title "Habits", `HabitFigures` row "Habit figures" (four cards), `HabitCharts` ("When your group is free" bar chart by hour; "Where you go" ring chart by café), "What you order most" progress rows, "Who pays and who owes" table, `MeetupHistory` table, closing note line.
- Backend: read-only stats endpoint(s) scoped to the session's member, computed from meetups, responses, orders and payments; a paged, sortable history endpoint (server does paging and sorting).
- Empty states, loading state of the history table, VND formatting via `formatPrice`, hours in Vietnam time (GMT+7) with no browser zone shift.
- Mock first (UI stage), replaced by the API at the backend stage.

## Out of scope

- Suggesting a time and venue for the next meetup: deferred by the brief; only the sentence "Suggestions for the next meetup, from these habits, come in a later release." is shown.
- Guest statistics (no account, no page).
- Platform-wide figures (`overview` module).
- Writing any data: this page is read only; no new tables are expected.
- A separate error screen (the design draws none).
- Weekday breakdown of free time: the SRS chart is by hour of day only.

## UI scope

Screen `/habits` inside AppShell (signed in only). States: default, empty history (figures "—", empty charts, history empty state with "Start a meetup" button to `/meetups/new`), loading (history table). Uses existing components `HabitFigures`, `BarChart`, `RingChart`, `ProgressRows`, `PayersTable`, `MeetupHistory`, `StatusBadge`, `ChartCard`. Chart accessible labels: "How many times each hour of the day came up" and "Meetups held at each café". Tokens only, content read from `content.json`.

## Acceptance criteria

Headline figures
- SC-1 [HAB-001 AC-1]: With 4 meetups of the caller, 3 of them Splitting or Settled, "Meetups together" reads 3 with sub "that already happened".
- SC-2 [HAB-001 AC-2]: With meetups starting 15:00, 15:00 and 19:00 (Vietnam time), "Usual start" reads 15:00 with sub "the hour most meetups began".
- SC-3 [HAB-001 AC-3]: With 3 visits to "Cà phê Muối" and 1 elsewhere, "Favourite café" reads "Cà phê Muối" with "Visits: 3".
- SC-4 [HAB-001 AC-4]: The drink with 7 orders shows in "Most ordered" with "Orders: 7".
- SC-5 [HAB-001 AC-5]: A caller with no history sees "—" in all four figures.
- SC-6 [HAB-001 AC-6]: The four labels and their sub-lines are present under the row "Habit figures".
- SC-7 [HAB-001 AC-7]: Organizer A's figures count only A's meetups (organised or answered), never B's.

Charts
- SC-8 [HAB-002 AC-1]: Free slots at 15:00 (4 people) and 19:00 (1 person) with no meetup started give hour 15 a bar of 4 and hour 19 a bar of 1.
- SC-9 [HAB-002 AC-2]: A meetup that started at 15:00 makes hour 15 one higher.
- SC-10 [HAB-002 AC-3]: A slot `2026-12-30T00:30` counts in hour 0 and not hour 17.
- SC-11 [HAB-002 AC-4]: 2 meetups at café A and 1 at B draw A's ring segment twice B's.
- SC-12 [HAB-002 AC-5]: The cards show the title "When your group is free", the line "Each bar counts the hours people said they were free, plus the hours past meetups actually started.", "Where you go", and both accessible labels.

Drinks and payers
- SC-13 [HAB-003 AC-1]: Drink X ordered 6 times and Y 3 times list X first with 6, Y second with 3 under "What you order most".
- SC-14 [HAB-003 AC-2]: A person who paid the venue in 2 meetups has "Times paid" 2 in "Who pays and who owes".
- SC-15 [HAB-003 AC-3]: B with unpaid shares of 50.000 ₫ and 20.000 ₫ in meetups the viewer organised reads "Still owes" `70.000 ₫`, danger-coloured.
- SC-16 [HAB-003 AC-4]: Debt of B in a meetup the viewer neither organised nor paid for is not counted.
- SC-17 [HAB-003 AC-5]: A person who owes nothing reads `0 ₫` in the soft colour.

Meetup history
- SC-18 [HAB-004 AC-1]: With 11 meetups, page 1 shows 8 rows and page 2 shows 3, newest first by default.
- SC-19 [HAB-004 AC-2]: A meetup with bill 500.000 and extras giving 470.000 shows Total `470.000 ₫`.
- SC-20 [HAB-004 AC-3]: A meetup without a bill shows Total "—".
- SC-21 [HAB-004 AC-4]: With no meetups the table shows "Your group has no history yet. The first meetup starts it." and a "Start a meetup" button to `/meetups/new`.
- SC-22 [HAB-004 AC-5]: Pressing the Total header makes the server sort by total; Date and Meetup also sort server-side.
- SC-23 [HAB-004 AC-6]: Pressing a meetup name opens that meetup's page.
- SC-24 [HAB-004 AC-7]: The line "Suggestions for the next meetup, from these habits, come in a later release." is the last element of the page.
- SC-25 [HAB-004 AC-8]: Organizer A requesting B's meetups by id gets none of them; the history contains only the caller's meetups.
- SC-26 [HAB-004 boundary]: A page beyond the last returns an empty list with the real total.
- SC-27 [HAB-004 columns]: The table is captioned "Meetup history" with columns Date, Meetup, Café, Paid by, Total and a stage badge (word plus dot).
- SC-28 [HAB-001 permission]: An unsigned visitor requesting the stats or history gets 401 and the page redirects to `/sign-in`.
- SC-29 [HAB-001 AC-2]: If the stats request fails, figures stay "—" and the history table shows its loading state then no rows.

## Dependencies

- Lands after `meetups`, `survey` (responses and free slots), `drinks` (orders), `billing` (payments, `paid_by`, extras) and `auth` (session).
- Reads existing tables; if billing adds per-share rows, they are the source of "Still owes".
- No external accounts or keys.

## Assumptions decided

- "Who usually pays" = who paid the venue (`paid_by`).
- Scope = meetups the caller organised or answered as a member.
- Ties for "Usual start", "Favourite café" and "Most ordered" resolve to the earliest hour / alphabetically first name, so results are stable.
- "Meetups together" counts only stages Splitting or Settled.
- Hours are taken from the stored Vietnam-local text; never converted through a browser zone.
