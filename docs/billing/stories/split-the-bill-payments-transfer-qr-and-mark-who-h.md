# Story — Split the bill: payments, transfer QR and mark who has paid

Module: `billing` · SRS: `docs/billing/SRS.md` (BILL-001 … BILL-008)

## User story

As an Organizer, I want to enter the bill, choose how to split it, show each person a transfer QR and mark who has paid, so that everyone knows what they owe and I know who still owes. As a Guest, I want to see my own share with a QR and add the meetup to my calendar from the invite page, so that I can pay and not miss it.

## In scope

- `/bill` (Bill.tsx, BillForm, BillSummary, BillFigures, PayersTable, QrPanel): meetup selector, bill inputs, payer choice, split mode, who-pays-what table, transfer QR.
- `src/lib/split.ts` (share computation), `src/lib/vietqr.ts` (payload from banks collection BIN).
- Save the split: stores bill, mode and payer on the meetup, moves it to Splitting, stores one payment per person in whole VND; payer always has a row, marked paid at once.
- Mark paid / unpaid with `paid_at`; Settled when all paid, back to Splitting when one is unmarked.
- Server recomputes shares from the stored bill and orders; client amounts accepted only in Custom mode.
- Read rules: organizer, Admin, and the person concerned (guest by personal token, member by session); payer bank number only inside the QR, never as text.
- Invite page `JoinExtras.tsx`: `JoinPay` ("What you owe") and `JoinCalendar` "Add to my calendar" (.ics from locked slot and venue, Vietnam time); same button on the organizer's meetup page.
- Backend API and frontend API client `src/lib/split-the-bill.ts` replacing the mock.

## Out of scope

- Online payment, gateway, holding money (the page says everyone pays by bank transfer).
- Bank details form itself (auth AUTH-006); this story only shows it to the payer.
- Google Calendar event creation and email invites (AFTER LAUNCH, drawn in `<AfterLaunch>`).
- Sending reminders; the reminder choice belongs to the survey module.
- Habits statistics, overview figures, admin data tables.
- Locking orders and the order totals themselves (drinks story; this story only reads orders).

## UI scope

Screens: Split the bill (default, nothing to split, no QR because bank missing, non-organizer read-only, Custom mode with editable shares), "Calendar and reminders" card (default, time not locked), "What you owe" card (default, paid, bank missing). Confirmation dialog when updating a split after payments were marked. Money via `formatPrice`; QR labelled "Transfer QR code for this share"; status as word plus icon.

## Acceptance criteria

SC-1 [BILL-001 AC-1]: With no meetups, `/bill` shows "Nothing to split yet" and "Once a meetup has orders, its bill appears here."
SC-2 [BILL-001 AC-2, AC-3]: Bill 500.000, shipping 20.000, discount 60.000, tip 10.000 gives "Total to split" `470.000 ₫`; a discount larger than everything gives `0 ₫`.
SC-3 [BILL-001 AC-4]: The Organizer sees the four money inputs (test id `bill-total` on the total) and the "Who paid the venue" choice editable, defaulting to the organizer.
SC-4 [BILL-001 AC-5]: A non-organizer sees "Only the organizer can change the bill." and non-editable inputs.
SC-5 [BILL-001 AC-6]: With three of five paid, "People paid" (test id `paid-count`) reads "3 of 5 paid".
SC-6 [BILL-001 AC-7, AC-8]: "Total to split", "Paid so far", "Still to collect" and "People paid" are present, with the sentence "Everyone pays the person who paid the venue, by bank transfer. Nothing is paid inside this app."
SC-7 [BILL-001 behaviour 1]: `?m=` selects the meetup; an unknown `?m=` falls back to the first split or ordering meetup, else the newest.
SC-8 [BILL-001 failure]: A money field with letters keeps only digits; amounts are whole VND.
SC-9 [BILL-002 AC-1]: 3 people, grand total 300.000 ₫, Equal gives `100.000 ₫` each.
SC-10 [BILL-002 AC-2]: 3 people, grand total 100.000 ₫, Equal, payer is one: others `33.000 ₫`, payer `34.000 ₫`.
SC-11 [BILL-002 AC-3]: A ordered 100.000 and B 50.000, bill 150.000, By order: A `100.000 ₫`, B `50.000 ₫`.
SC-12 [BILL-002 AC-4]: Shipping 20.000 with 2 people, By order: each share includes 10.000 ₫ of shipping.
SC-13 [BILL-002 AC-5]: Custom with amounts below the total shows "n left to give out" with the difference and "Save the split" disabled.
SC-14 [BILL-002 AC-6]: Custom with amounts equal to the total shows "0 left to give out" and saving enabled.
SC-15 [BILL-002 AC-7]: With nobody ordered the table shows "Nobody has ordered yet, so there is nothing to split."
SC-16 [BILL-002 AC-8]: A save carrying client shares in By order or Equal stores the server's computation.
SC-17 [BILL-002 AC-9]: In every mode stored shares sum exactly to the grand total.
SC-18 [BILL-002 AC-10, AC-11]: A payer who ordered nothing still appears as a row with `0 ₫` (By order) marked Paid, or takes the rounding in Equal (`34.000 ₫` vs `33.000 ₫`).
SC-19 [BILL-003 AC-1]: "Save the split" moves the stage to Splitting and each person has a payment row; the button reads "Update the split" once saved.
SC-20 [BILL-003 AC-2, AC-2a]: The payer's row is Paid and others Not paid; a payer who ordered nothing is still Paid and counted in "People paid".
SC-21 [BILL-003 AC-3, AC-4]: With two people marked paid, changing the bill and pressing "Update the split" asks for confirmation; on confirm the paid marks and times remain; declining changes nothing.
SC-22 [BILL-003 AC-5]: A grand total of 0 disables "Save the split".
SC-23 [BILL-003 AC-6]: A non-organizer's save request gets 403.
SC-24 [BILL-003 failure]: A failed save shows an error and no partial split appears as saved.
SC-25 [BILL-004 AC-1]: Marking the last unpaid person paid sets "People paid" to all and the stage to Settled.
SC-26 [BILL-004 AC-2]: "Mark unpaid" on a settled meetup returns the stage to Splitting.
SC-27 [BILL-004 AC-3, AC-4]: Before the split is saved "Mark paid" (`mark-paid-<person id>`) is disabled; the payer's row carries "Paid the venue" and has no mark button.
SC-28 [BILL-004 AC-5]: A non-organizer's status change gets 403.
SC-29 [BILL-004 AC-6]: Marking paid sets `paid_at` to now.
SC-30 [BILL-004 behaviour 2]: In Custom mode the organizer's share cells are editable number inputs.
SC-31 [BILL-005 AC-1, AC-5]: With no person chosen the panel reads "Choose a person to see their QR."; "Show QR" for a 125.000 ₫ share shows "<name> pays <payer> 125.000 ₫" and a QR whose payload amount is 125000.
SC-32 [BILL-005 AC-2]: The QR memo contains the meetup name and the person's name.
SC-33 [BILL-005 AC-3]: A payer without an account number gets no code and "<payer> has not added bank details yet."
SC-34 [BILL-005 AC-4]: The payer viewing that state sees the bank form; others see "Add bank details on your account".
SC-35 [BILL-005 AC-6]: After a share is changed and saved, the QR amount is the new share.
SC-36 [BILL-006 AC-1, AC-2, AC-3]: Person B cannot read A's payment (403 or absent); the Organizer can; a guest's own token returns their payment.
SC-37 [BILL-006 AC-4]: A debtor's response for the payer's member contains no `account_no`.
SC-38 [BILL-007 AC-1]: With no locked time, "Add to my calendar" is disabled and "The time is not locked in yet." shows.
SC-39 [BILL-007 AC-2]: Locked 2026-12-30T15:00 at "Cà phê Muối, District 1": the downloaded .ics starts 15:00 on 30 Dec 2026 GMT+7 with that location.
SC-40 [BILL-007 AC-3]: The Organizer's meetup page "Add to my calendar" downloads the same file.
SC-41 [BILL-008 AC-1]: A guest owing 70.000 ₫ sees `70.000 ₫` (`join-owed`), "Transfer this to <payer>, then tell them." and a QR.
SC-42 [BILL-008 AC-2]: A paid guest sees "Paid. Thank you." and no QR.
SC-43 [BILL-008 AC-3]: With no payment there is no "What you owe" card.
SC-44 [BILL-008 AC-4]: Without payer bank details the card says "<payer> has not added bank details yet. Ask them to."

## Assumptions

- Rounding: each non-payer share rounds to nearest 1.000 ₫; payer takes the remainder (never below 0 ₫).
- Splitting begins on save; Settled when all are paid.
- Updating a saved split keeps `paid_at`; confirmed changes to a paid person's share apply.

## Dependencies

- Depends on stories: Site data (payments, banks collections), Sign-up and sign-in (sessions, bank details), Drink orders (orders and totals), Survey results and lock (locked slot and venue), Invite page responses (guest personal token).
- No external accounts or keys.
