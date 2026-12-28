# Story — Overview dashboard and admin platform figures

Module: `overview` · SRS: `docs/overview/SRS.md` (OVER-001, OVER-002, OVER-003)

## User story

As an Organizer, I want a home dashboard with key figures, charts and what is next, so that I see what needs attention each day. As an Admin (Quản trị viên), I want a platform overview with totals and the way into the data tables, so that I know how the product is used.

## In scope

- `/` (Home): title "Overview", "New meetup" button, "Key figures" row (Upcoming meetups, Answers in, Total to split, Not paid yet), "Spending overview", "Who is coming", "Meetups in progress" with stage legend, "Next up", "Reminders" (renders `RemindersCard` for the next meetup), "House rules".
- `/admin` (Admin): "Platform overview" title, "Manage data" button, "Platform figures", "Meetups per month", "Meetups by stage", "Busiest organizers", "Data tables" card with eight links.
- Backend: an organizer figures endpoint (own meetups only, computed from stored records) and an admin platform endpoint (server-side role check, 403 for non-admin; also returns active organizers, responses and orders totals).
- Loading, empty and denied states.

## Out of scope

- The data tables themselves (`data`); the Habits page contents (`habits`) — only the card-menu link to `/habits`.
- Creating the Google Calendar event: drawn "Coming soon" in `<AfterLaunch>`, no key, no endpoint.
- Sending reminders (nothing is sent); the reminder content belongs to `survey` SURV-008.
- A failure screen for the figures endpoint (none exists in the design).
- Admin's `/` showing all meetups: it shows only their own.

## UI scope

Screens `/` (default, nothing planned) and `/admin` (default, denied "Admins only" for non-admin) from the approved design; components FigureCard, ChartCard, LineChart, RingChart, ProgressRows, StageLegend, RemindersCard, AfterLaunch. Money through `formatPrice`; dates `dd/mm/yyyy`; times Vietnam time. Charts carry text labels and progress bars carry text values.

## Assumptions

- "Upcoming" = day is today or later (Vietnam day) and stage not Settled.
- Spending per month groups each meetup's bill by the month of its `date`.
- Loading: content hidden up to 1.5 s, then shown without layout shift. On endpoint failure the figures read 0 and the error is logged server/client side.

## Acceptance criteria

SC-1 [OVER-001 AC-1]: With 2 upcoming meetups, the next "Friday coffee" on 30/12/2026, "Upcoming meetups" reads 2 with "Next: Friday coffee, 30/12/2026".
SC-2 [OVER-001 AC-2]: With no upcoming meetups the figure is 0 with "Nothing planned yet".
SC-3 [OVER-001 AC-3]: One unsettled meetup with invited 8 and 6 responses: "Answers in" reads 75% with a bar and "6 of 8 invited have answered".
SC-4 [OVER-001 AC-3a]: Invited 0 and 2 responses: 100% with "2 of 2 invited have answered".
SC-5 [OVER-001 AC-3b]: No unsettled meetup, or invited 0 and no responses: 0% with "0 of 0 invited have answered", no division error.
SC-6 [OVER-001 AC-4]: Grand totals 470.000 and 300.000 with 200.000 unpaid: "Total to split" reads `770.000 ₫` with "200.000 ₫ still to collect".
SC-7 [OVER-001 AC-5]: Two unpaid people Chi and Nam: "Not paid yet" reads 2 with "Chi, Nam".
SC-8 [OVER-001 AC-6]: Everyone paid: reads 0 with "Everyone has paid".
SC-9 [OVER-001 AC-7]: Organizer A's figures exclude Organizer B's meetups, enforced on the server by the session's member id.
SC-10 [OVER-001 AC-8]: With the Vietnam date 30/12 a meetup on 30/12 counts as upcoming.
SC-11 [OVER-001 AC-9]: After a figure is changed in the database, a page reload shows the new value.
SC-12 [OVER-001 behaviour 1]: `/` shows title "Overview" (test id `overview-title`) and a "New meetup" button to `/meetups/new`.
SC-13 [OVER-002 AC-1]: Spend of 400.000 in Oct and 800.000 in Nov renders two chart points with those VND values and the label "Money the group spent each month, in VND".
SC-14 [OVER-002 AC-10]: A meetup dated in October counts its bill in October.
SC-15 [OVER-002 AC-2]: A next meetup with 3 going, 1 not going, 5 invited: the ring reads Going 3, Not going 1, No answer 1, with label "Going, not going and no answer for the next meetup".
SC-16 [OVER-002 AC-3]: With 7 unsettled meetups at most 5 rows show, each linking to `/meetups/<id>`.
SC-17 [OVER-002 AC-4]: A settled meetup's row reads "Complete!"; the stage legend shows "All meetups" and "n meetups".
SC-18 [OVER-002 AC-5]: Next meetup 2026-12-30 15:00 with no venue: "… is on 30/12/2026 at 15:00, venue not locked yet." with an "Open meetup" link.
SC-19 [OVER-002 AC-6]: With no meetups "Next up" shows "Nothing is planned. Start a meetup and send the invite link to your group." and "New meetup".
SC-20 [OVER-002 AC-7]: "Create the Google Calendar event" is shown "Coming soon" and is inert.
SC-21 [OVER-002 AC-8]: "House rules" lists the three rules.
SC-22 [OVER-002 AC-9]: Choosing "Habits" in the spending card menu opens `/habits`; the menu offers "All meetups" and "Habits".
SC-23 [OVER-002 behaviour 5]: "Reminders" renders for the next meetup.
SC-24 [OVER-003 AC-1]: With 40 meetups and 25 members an Admin sees "Meetups" 40 and "Members" 25 under "Platform figures".
SC-25 [OVER-003 AC-2]: Payments 300.000 paid and 100.000 unpaid: "Collected" 75% with `100.000 ₫ still outstanding`; "Money split" is the sum of grand totals.
SC-26 [OVER-003 AC-3]: No payments: "Collected" 0% and `0 ₫ still outstanding`, no division by zero.
SC-27 [OVER-003 AC-4]: The "Meetups by stage" ring slices equal the counts per stage, label "Meetups in each stage"; "Meetups per month" has label "Number of meetups held each month".
SC-28 [OVER-003 AC-5]: Organizers with 9, 5, 2 meetups list in that order, longest bar for 9, at most five.
SC-29 [OVER-003 AC-6]: "Data tables" shows the line "Every record the app shows lives in one of these tables: search, filter, add, edit and export." and eight links to `/admin/data/<table>` (Meetups, Members, Venues, Menu items, Survey answers, Drink orders, Payments, Banks).
SC-30 [OVER-003 AC-7]: An Organizer calling the platform endpoint gets 403; the check is server-side.
SC-31 [OVER-003 AC-8]: "Manage data" opens `/admin/data/meetups`.
SC-32 [OVER-003 behaviour 3]: A non-admin opening `/admin` sees "Admins only"; an unsigned visitor is redirected to `/sign-in`.
SC-33 [OVER-003 behaviour 4]: The platform endpoint also returns active organizers, responses and orders totals.
SC-34 [OVER-001 failure]: With no meetups, answers or payments both pages show zero figures and empty charts without errors.
SC-35 [OVER-001 loading]: On first fetch content waits hidden up to 1.5 s, then shows without layout shift.
SC-36 [OVER-001 upstream]: If a figures endpoint fails, figures read 0 and no failure screen is drawn.
SC-37 [OVER-001 NFR]: Both endpoints answer within 1 s at p95 for 1,000 meetups on a local database.

## Dependencies

- Depends on 'Site data from the database', 'Sign up and sign-in: accounts and roles', 'Create and manage meetups: meetups and invite link', 'Invite page: guest survey answers, RSVP and reminder choice: responses', and 'Split the bill: payments, transfer QR and mark who has paid' (figures read their tables).
- No external account or key is needed.
