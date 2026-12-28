# Story — Invite page: guest survey answers, RSVP and reminder choice: responses

Module: `survey` · SRS: `docs/survey/SRS.md` (SURV-001 … SURV-005, SURV-008)

## User story

As a **Guest** (no account) opening `/join/:code`, I want to answer a short survey, say Going or Not going, choose how to be reminded and come back later to change only my own answer, so that the **Organizer** can pick a time and café that suit the group.

## In scope

- The one-column, no-sidebar page `/join/:code` (`Join.tsx`, `JoinAnswers.tsx`, reminder inputs, guest identity in `src/lib/guest.ts`): banner, "Your steps", "Your answers" form, saved panel with personal link and "Copy link", "Calendar and reminders" card, invalid-link state.
- Backend: public create of a response in the invite's meetup (rate limited, 20/hour per address), private personal token returned once on create (stored hashed, ≥128 bits), update only with that token or by the signed-in owning member (else 403), reminder contact returned only to its owner, the meetup's Organizer and Admin.
- Slot votes closed after lock; RSVP, area, budget, favourites, allergies stay editable.
- A signed-in member opening the link has the response linked to their member id.
- Placeholder cards "Pick a drink" states (SURV-005): the page mounts the drink picker slot only when answered, not going excluded and café locked; otherwise the stated sentences.
- "Reminders" card schedule display (SURV-008): 1 day / 1 hour before in Vietnam time, counts by channel, names due; nothing is sent.
- RSVP changes reflected in Going / Not going counts on the Organizer's pages.

## Out of scope

- The drink picker itself (`drinks`), the calendar button and owed card (`billing`); this story only leaves their mount points.
- Sending reminders by email or Zalo, and Google Calendar event/invites: AFTER LAUNCH, nothing connected, no key asked.
- Survey results page and the lock action (`/survey`, SURV-006/007): separate plan item.
- Creating meetups and the invite code (`meetups`), the responses table and generic collections API (`data`), sign-in (`auth`).
- Suggesting next time or place (deferred by the brief).

## UI scope

Screens: Invite page (states: default, saved panel, invalid/missing link, locked-meetup variant, Not-going variant) and the Reminders card on `/` and `/meetups/:id` (default, waiting for the locked time). Built from the approved design with tokens only; works at 320px with no horizontal scroll; `aria-pressed` on RSVP and slot toggles; times in GMT+7, money via `formatPrice`; words via `content.json`.

## Acceptance criteria

SC-1 [SURV-001 AC-1]: With a valid code and no session, `/join/<code>` shows the banner, "Your steps" and the answers form, and no sidebar.
SC-2 [SURV-001 AC-2]: A meetup with 3 proposed slots and none locked shows "Times to vote on: 3".
SC-3 [SURV-001 AC-3]: A meetup locked at 2026-12-30T15:00 at "Cà phê Muối" shows 30 December 2026, 15:00 and "· Cà phê Muối" in the banner.
SC-4 [SURV-001 AC-4]: A guest who has not answered sees "Your answers" and "Your drink" both as To do; after answering, "Your answers" reads Done.
SC-5 [SURV-001 AC-5]: An unknown or malformed code shows "This invite link is not valid" with "Ask whoever invited you to send the link again." and no form.
SC-6 [SURV-001 AC-6]: A signed-in member's submitted response stores their member id.
SC-7 [SURV-002 AC-1]: A new guest sees only the name field, the Going / Not going buttons and the line "Choose Going or Not going to send your answers."
SC-8 [SURV-002 AC-2]: Pressing "Going" reveals free-slot toggles, area, budget (40.000/50.000/60.000 ₫, default 50.000 ₫), favourites and allergies.
SC-9 [SURV-002 AC-3]: Name "Tuan" + Going + "Send my answers" shows "Your answers are saved", the sentence "Keep this link to change your answers later. Only you can edit them." and the personal link `/join/<code>?me=<token>`.
SC-10 [SURV-002 AC-4]: Submitting with a name but no RSVP saves nothing; an empty name is refused before saving with the first invalid field focused.
SC-11 [SURV-002 AC-5]: Choosing Not going after picking slots stores empty free slots.
SC-12 [SURV-002 AC-6]: "Copy link" in the saved panel copies the personal link.
SC-13 [SURV-002 AC-7]: On a locked meetup, pressing Going shows "The time is locked in, so there is nothing to vote on." instead of slot toggles.
SC-14 [SURV-002 AC-8]: The line "You can change only your own answers and your own drink." is always present.
SC-15 [SURV-002 AC-9]: A saved response stores a budget in {40000, 50000, 60000} and the area text.
SC-16 [SURV-002 AC-10]: The 21st anonymous answer from one address within an hour gets 429.
SC-17 [SURV-002 boundary]: Name 80 / area 60 / favourites 120 / allergies 120 characters are accepted; one more is refused naming the field.
SC-18 [SURV-003 AC-1]: Opening the personal link fills the form (area "District 3" shown) and the button reads "Update my answers"; the same browser also restores it from the remembered token.
SC-19 [SURV-003 AC-2]: An update using another response's token answers 403 and leaves the response unchanged.
SC-20 [SURV-003 AC-3]: An update with no token and no session answers 403.
SC-21 [SURV-003 AC-4]: On a locked meetup, changing only RSVP to Not going is saved.
SC-22 [SURV-003 AC-5]: On a locked meetup, a request changing free slots leaves the stored slots unchanged.
SC-23 [SURV-003 AC-6]: Changing Going to Not going lowers Going and raises "not going" by one on `/meetups/<id>`.
SC-24 [SURV-003 AC-7]: A different browser with no token opens the invite link with an empty form.
SC-25 [SURV-004 AC-1]: With no answer yet the reminder card shows "Send your answers first." and "Save reminder" is disabled.
SC-26 [SURV-004 AC-2]: With channel Zalo the contact label reads "Your Zalo number"; with Email "Your email address".
SC-27 [SURV-004 AC-3]: Email + "tuan@example.com" + "Save reminder" shows "Reminder saved." and the response stores both values.
SC-28 [SURV-004 AC-4]: Another guest reading the response does not receive `reminder_contact`.
SC-29 [SURV-004 AC-5]: The meetup's Organizer reading the response receives `reminder_contact`; non-organizers do not.
SC-30 [SURV-004 AC-6]: The card shows "Reminders are scheduled one day and one hour before."
SC-31 [SURV-005 AC-1]: A guest without an answer on a café-locked meetup sees "Send your answers first, then pick a drink."
SC-32 [SURV-005 AC-2]: An answered guest on a meetup with no café locked sees "The café is not chosen yet. You can order once the organizer locks it."
SC-33 [SURV-005 AC-3]: A guest with RSVP Not going sees no drink card.
SC-34 [SURV-008 AC-1]: For locked 2026-12-30T15:00 the Reminders card shows "1 day before" at 29/12/2026 15:00 and "1 hour before" at 30/12/2026 14:00.
SC-35 [SURV-008 AC-2]: With 3 Going (2 email, 1 Zalo) each entry reads "2 by email · 1 by Zalo" and "Due:" lists the Going names; a person's channel is the response's, else the account's, else email.
SC-36 [SURV-008 AC-3]: With no locked time the card shows "Reminders are scheduled once the time is locked in: one a day before and one an hour before." and no times.
SC-37 [SURV-008 AC-4]: Locked 1 Jan 00:30 gives a 1-day-before time of 31 Dec 00:30, with no zone shift.
SC-38 [SURV-008 AC-5]: "Nothing has been sent yet: sending reminders is not switched on." is shown in both states.
SC-39 [SURV-002 failure]: When saving fails the error message shows and the form keeps its values; two guests answering at once are both stored.

## Dependencies

- Depends on 'Create and manage meetups: meetups and invite link' (meetup, code, slots, venues) and 'Site data from the database' (responses table and API) and 'Sign up and sign-in: accounts and roles' (member session).
- Mount points for 'Drink orders: pick drinks, own-order edit, totals and lock orders' and 'Split the bill' cards.
- No external account or key: reminder sending and Google Calendar are AFTER LAUNCH.

## Assumptions decided

- Public add limit is 20/hour per address (architecture convention); SRS AC-10 test uses the 21st.
- Personal token stored hashed; shown only once in the create response.
- Contact visibility: owner (token/session), meetup Organizer, Admin.
