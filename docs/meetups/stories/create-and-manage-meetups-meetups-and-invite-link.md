# Story — Create and manage meetups: meetups and invite link

Module: `meetups` · SRS: `docs/meetups/SRS.md` (MEET-001 … MEET-004)

## User story

As an **Organizer**, I want to create a meetup with proposed times and cafés, get one invite link, find my meetups in a filterable list and follow each one on its own page, so that my group can answer and I can see where the plan stands.

## In scope

- `/meetups/new` (MeetupNew): form, inline "A café that is not listed", "What happens next", "The journey of a meetup".
- `/meetups` (Meetups): stage legend, search, stage filter, server paging and sorting, empty state, card menu "Habits".
- `/meetups/:id` (MeetupDetail): next-step button, "Add to my calendar" (.ics download), facts row, "Where it stands", "Details", "Invite link" (InviteCard/CopyButton), "Who is coming" with the viewer's own Going / Not going buttons, Calendar card (Google button inside `<AfterLaunch>`), Reminders card (display of the schedule), "Meetup not found" state.
- Backend: organizer-scoped create/read/update of meetups; create of venues from the form; session-based organizer; invite code generation; visibility and edit rules; the viewer's own RSVP change on their own response.

## Out of scope

- Invite page `/join/:code` and guest answers; locking time and venue (`survey`). The invite link only has to open the page without sign-in; the page itself belongs to `survey`.
- Reminder content and choices (`survey` SURV-008): only displayed here.
- Drinks, bill, habits pages: only linked to with `?m=<id>`.
- Google Calendar event and email invites: AFTER LAUNCH, drawn "Coming soon" and inert; no key requested.
- Deleting a meetup, editing `invited`, changing or deleting venues: Admin only, management area.
- A meetup edit form: the design has none; "edit" here is the server rule (MEET-004) only.
- Sign-in, sessions and the collections API: `auth` and `data` stories (dependencies).

## UI scope

Screens New meetup (default), Meetups (default, loading, empty), Meetup (default, not found), as in the approved design. Tokens only, copy through `content.json`, times in GMT+7 `dd/mm/yyyy` 24-hour. Tablet/mobile: single column below `lg`, sidebar via hamburger.

## Decisions taken (assumptions)

- Invite code: 12 characters from a 32-letter-and-digit alphabet using crypto randomness (60 bits), unique-checked.
- Half-filled slot rows are dropped; at least one complete slot is required (a form with no complete slot is refused with a message near the button).
- Meetups of a member are those they organise or hold a response in; Admin sees all.
- "Answered" and "waiting" use N = max(`invited`, responses).
- A meetup moves Locked → Ordering when its first drink is added or its orders are locked; the status is derived/updated by the drinks flow, this story only reads it.
- The `.ics` is built in the browser from the meetup record (no key needed), event time in Asia/Ho_Chi_Minh.

## Acceptance criteria

**Create (MEET-001)**

- SC-1 [MEET-001 AC-1]: `/meetups/new` shows the title "New meetup", the basics card, one time row, "Add a time" with its hint, café toggles (name and area), "A café that is not listed", "Create meetup", "Cancel", "What happens next" (four lines) and "The journey of a meetup" (five stages).
- SC-2 [MEET-001 AC-2]: Pressing "Create meetup" with name "Friday coffee" and one slot lands on `/meetups/<id>`, which shows the invite link `/join/<code>`.
- SC-3 [MEET-001 AC-3]: The created record has status `surveying`, organizer = signed-in member, `orders_locked` false, bill fields 0, `date` = first slot's day.
- SC-4 [MEET-001 AC-4]: Two created meetups have different codes, each at least 8 characters, not derived from the name.
- SC-5 [MEET-001 AC-5]: A slot 30/12/2026 15:00 is stored as `2026-12-30T15:00` and shown as 15:00 on 30/12/2026.
- SC-6 [MEET-001 AC-6]: An empty name is blocked by the browser and the name field is focused.
- SC-7 [MEET-001 AC-7]: With two slot rows, removing one leaves one row with no remove button.
- SC-8 [MEET-001 AC-8]: Café "Highlands Nguyễn Huệ" / "District 1" + "Add café" creates a venue (kind coffee) and its toggle appears ticked.
- SC-9 [MEET-001 AC-9]: An empty café name creates nothing.
- SC-10 [MEET-001 AC-10]: "Cancel" opens `/meetups` and creates nothing.
- SC-11 [MEET-001 AC-11]: A create request carrying another member as `organizer` is stored with the session's member.
- SC-12 [MEET-001 Behaviour 5]: The first slot defaults to three days from today at 15:00 Vietnam time.
- SC-13 [MEET-001 Failure]: A half-filled slot row is left out of the saved slots.
- SC-14 [MEET-001 Boundary]: Name of 80 and description of 600 characters are accepted; 81 and 601 are refused naming the field.
- SC-15 [MEET-001 Upstream failure]: When create fails, an error message shows near the button, nothing is half-saved and the form keeps its values.

**List (MEET-002)**

- SC-16 [MEET-002 AC-1]: An Organizer with 12 meetups sees 10 rows, a pager showing 12 in total, newest day first; page size 10/20/50 is done by the server.
- SC-17 [MEET-002 AC-2]: Choosing stage "Locked in" sends `status=locked` and only locked meetups show.
- SC-18 [MEET-002 AC-3]: Typing "coffee" sends `q=coffee`; the list is the server's answer (matches name and description).
- SC-19 [MEET-002 AC-4]: `/meetups?q=tea` pre-fills the search box with "tea" and filters the list.
- SC-20 [MEET-002 AC-5]: A meetup without venue shows "Not locked" in Venue.
- SC-21 [MEET-002 AC-6]: Pressing the When header sorts by date ascending on the server, descending on a second press; Meetup, Stage and Invited also sort.
- SC-22 [MEET-002 AC-7]: Filters matching nothing show "No meetup matches. Clear the filters, or start a new one and send the invite link." with a "New meetup" button; a clear control shows while filtering.
- SC-23 [MEET-002 AC-8, MEET-004 AC-3]: The list holds the Organizer's own meetups and those they answered as a member, never another Organizer's others.
- SC-24 [MEET-002 AC-9]: The card menu offers "Habits" linking to `/habits`.
- SC-25 [MEET-002 AC-10]: The legend lists "All meetups" and each stage with its count.
- SC-26 [MEET-002 Behaviour 2]: Invited column shows max(`invited`, responses); the table shows a loading state while fetching.

**Meetup page (MEET-003)**

- SC-27 [MEET-003 AC-1]: A surveying meetup shows the Surveying badge and the button "Open the survey" linking to `/survey?m=<id>`.
- SC-28 [MEET-003 AC-2]: The button reads Order drinks (locked), Lock orders (ordering, orders open), Split the bill (split), View the bill (settled).
- SC-29 [MEET-003 AC-2a, AC-2b]: A Locked meetup becomes Ordering when its first drink is added (button "Lock orders"); an Ordering meetup with locked orders shows "Split the bill" linking to `/bill?m=<id>`.
- SC-30 [MEET-003 AC-3]: With no locked time, "Add to my calendar" is disabled and When reads "Voting open".
- SC-31 [MEET-003 AC-4]: With a locked time, "Add to my calendar" downloads an .ics whose start is the locked slot in Vietnam time and whose location is the venue.
- SC-32 [MEET-003 AC-5]: 5 invited and 3 responses: Answered "3 of 5 invited" and "2 invited people have not answered yet."
- SC-33 [MEET-003 AC-6]: 4 invited and 3 responses: "1 invited person has not answered yet."
- SC-34 [MEET-003 AC-14, AC-15, AC-16]: invited 2 with 3 responses reads "3 of 3 invited" with no waiting line; invited 0 and no responses reads "0 of 0 invited", 0%; a new meetup has `invited` 0.
- SC-35 [MEET-003 AC-7]: The viewer's "Not going" press changes only their own badge; others unchanged.
- SC-36 [MEET-003 AC-8]: Other people's rows show no answer buttons and the lock icon "Only this person can change their answer".
- SC-37 [MEET-003 AC-9, AC-10]: "Copy link" copies the full `https://<host>/join/<code>` and reads "Copied"; "Open the invite page" opens `/join/<code>` without sign-in.
- SC-38 [MEET-003 AC-11]: `/meetups/nope` shows "Meetup not found", "No such meetup", "The address may be mistyped, or the meetup was deleted." and an "All meetups" link.
- SC-39 [MEET-003 AC-12, AC-13]: The Calendar card's Google button is "Coming soon" and inert; slots `2026-12-30T15:00` show 15:00, 30/12/2026, Vietnam time.

**Permissions (MEET-004)**

- SC-40 [MEET-004 AC-1, AC-2, AC-4]: Organizer B changing A's meetup gets 403 with no change; B opening it sees "Meetup not found" (404); B changing a venue created by A gets 403.

## Dependencies

- Depends on 'Sign up and sign-in: accounts and roles' (session, organizer role) and 'Site data from the database' (meetups, venues, responses tables and collections API).
- Reads responses written by 'Invite page: guest survey answers, RSVP and reminder choice: responses'; the `/join/:code` page itself ships there.
- No external account or key is needed.
