# Brief coverage

Every line of the owner's brief under WHAT IT MUST DO, with the requirements that meet it. The brief has no WHAT THE FEATURES NEED or HOW CUSTOMERS GET IN TOUCH section and `data/owner/` holds no documents, so there is nothing to cover under those headings.

## WHAT IT MUST DO

| Brief line | Requirement ids |
|---|---|
| booking: pick a service, a time and a person or place, and book it | MEET-001, MEET-003, SURV-007 (the meetup is the booking: proposed times and cafés, then the locked time and café) |
| a cart and online ordering | DRNK-002, DRNK-003, DRNK-004 (the "Your order" card is the cart; no online payment: BILL-001 AC-8) |
| sign-up and sign-in, with each user's own account | AUTH-001, AUTH-002, AUTH-003, AUTH-004 |
| a dashboard: figures and charts at a glance | OVER-001, OVER-002, OVER-003 |
| an interactive tool or calculator that works something out for the visitor | BILL-001, BILL-002, BILL-003 (the bill splitter) |
| Invite link without sign-up (in the owner's words) | MEET-001, MEET-003, SURV-001, AUTH-003 |
| Group preference survey (in the owner's words) | SURV-002, SURV-003 |
| Survey results by time slot (in the owner's words) | SURV-006 |
| Lock in final time and venue (in the owner's words) | SURV-007 |
| Google Calendar event and invites (in the owner's words) — AFTER LAUNCH: shown in its place, not connected (see AFTER LAUNCH) | SITE-006 (drawn "Coming soon", not connected); not built |
| Add to my calendar button (in the owner's words) | BILL-007, MEET-003 |
| Reminders by email or Zalo (in the owner's words) | AUTH-005, SURV-004, SURV-008 (preference and schedule stored and shown; sending is not built, see SURV §7) |
| Going or not going RSVP (in the owner's words) | SURV-002, SURV-003, MEET-003 |
| Drink size, sugar, ice options (in the owner's words) | DRNK-002 |
| Order totals by person and item (in the owner's words) | DRNK-004, DRNK-001 |
| Lock orders button (in the owner's words) | DRNK-003, DRNK-001 |
| QR transfer code per person (in the owner's words) | BILL-005, BILL-008, AUTH-006 |
| Mark who has paid (in the owner's words) | BILL-004 |
| Meetup history (in the owner's words) | HAB-004, MEET-002 |
| Edit only own answers (in the owner's words) | SURV-003, DRNK-003, MEET-003 (own RSVP), AUTH-004 |
| Organizer role (in the owner's words) | AUTH-001, AUTH-003, MEET-004 |

## AFTER LAUNCH

| Brief line | Requirement ids |
|---|---|
| Bookings in your Google Calendar: Puts each booking into your Google Calendar, which needs an app registered in your Google Cloud. | SITE-006 (drawn in its place as "Coming soon" on the overview's "Next up" and the meetup page's "Calendar"; not connected, no key asked, no story) |

## Data and shell

| Brief line | Requirement ids |
|---|---|
| Records the design shows live in the database | DATA-001 … DATA-007 |
| The signed-in dashboard frame, the invite page frame and the policies | SITE-001 … SITE-008 |
