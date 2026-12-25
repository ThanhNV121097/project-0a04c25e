# SRS — Split the bill

Module: `billing`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

After the meetup the Organizer enters the bill, picks how to split it, and the app gives each person the amount owed and a VietQR transfer code to whoever paid the venue; the Organizer marks who has paid. Guests see their own share and an "Add to my calendar" button on the invite page. The app never holds money.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Organizer | Organises the meetup | Enter and save the bill, choose mode and payer, mark paid or unpaid, see every share and QR |
| Member | Signed-in person with a share | See their own share and QR |
| Guest | Personal link | See their own share and QR on the invite page |
| Admin | Operator | Edit payments in the management area |

## 3. Scope

**In scope**

- Split the bill: payments, transfer QR and mark who has paid

**Out of scope**

- Online payment: nothing is paid inside the app. The bill page states "Everyone pays the person who paid the venue, by bank transfer. Nothing is paid inside this app."
- Payment gateway (card, MoMo, VNPay) — not requested, not built.
- Bank details form — `auth` AUTH-006 (also shown to the payer here).
- Creating the Google Calendar event — AFTER LAUNCH.

## 4. Functional requirements

### 4.1 Split the bill: payments, transfer QR and mark who has paid

**Requirement BILL-001 — Enter the bill**

*As an* Organizer, *I want* to enter the receipt, *so that* the app can split it.

Behaviour:

1. `/bill` has the title "Split the bill", a "Choose a meetup" selector (`?m=` first, else the first split or ordering meetup, else the newest) and, with none, the card "Nothing to split yet": "Once a meetup has orders, its bill appears here."
2. The card "The bill" has money inputs "Bill total" (test id `bill-total`), "Shipping", "Discount", "Tip", shown as VND digits with ₫, and the choice "Who paid the venue" (any member; default the organizer).
3. Only the Organizer can edit; anyone else sees "Only the organizer can change the bill." and the inputs are not editable.
4. The card "The total" shows "Total to split", "Collected", and the sentence "Everyone pays the person who paid the venue, by bank transfer. Nothing is paid inside this app."
5. The grand total is bill total + shipping − discount + tip, never below 0, in whole VND. Four figures show: "Total to split", "Paid so far", "Still to collect", "People paid" ("n of total paid", test id `paid-count`).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No meetups | `/bill` opens | "Nothing to split yet" and its line show |
| AC-2 | Bill 500.000, shipping 20.000, discount 60.000, tip 10.000 | The values are typed | "Total to split" and the grand total read `470.000 ₫` |
| AC-3 | Discount larger than everything | The values are typed | The grand total is `0 ₫` |
| AC-4 | The Organizer | The page opens | The four money inputs and the payer choice are editable |
| AC-5 | A non-organizer | The page opens | "Only the organizer can change the bill." shows and the inputs are not editable |
| AC-6 | Three of five have paid | The page opens | "People paid" reads "3 of 5 paid" |
| AC-7 | The figures | They render | "Total to split", "Paid so far", "Still to collect" and "People paid" are present |
| AC-8 | The card | It renders | The sentence "Everyone pays the person who paid the venue, by bank transfer. Nothing is paid inside this app." is present |

**Requirement BILL-002 — Choose how to split**

*As an* Organizer, *I want* three ways to split, *so that* it is fair.

Behaviour:

1. "How to split" offers: "By what each ordered" (hint "Discount and tip follow each order; shipping is equal."), "Equal" ("Everyone pays the same.") and "Custom" ("Type each person's amount."). The default is "By what each ordered".
2. By order: each share is (bill total − discount + tip) × the person's ordered amount ÷ everyone's ordered amount, plus shipping ÷ the number of people. Equal: grand total ÷ people. Each share is rounded to the nearest 1.000 ₫; the person who paid the venue takes the rounding: the payer's share is the grand total minus the other people's rounded shares, and is never below 0 ₫, so the shares add up to the grand total. The payer is always one of the people (behaviour 4), so this holds even when the payer ordered nothing.
3. Custom: the Organizer types each person's amount; the line "n left to give out" shows the grand total minus what is assigned, and saving needs it to be 0.
4. The people split are those who ordered, plus anyone already holding a payment row, plus the person who paid the venue: the payer always has a row, even when they ordered nothing (their share is then 0 ₫ before rounding and they are marked paid). The payer is therefore always among the people and always takes the rounding. With nobody ordered the table shows "Nobody has ordered yet, so there is nothing to split."
5. The server recomputes every share from the stored bill and orders and ignores amounts sent by the client except in Custom mode.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 3 people, grand total 300.000 ₫, mode Equal | The mode is chosen | Each share is `100.000 ₫` |
| AC-2 | 3 people, grand total 100.000 ₫, Equal, payer is one | The mode is chosen | The two others pay `33.000 ₫` each, the payer `34.000 ₫`; the sum is the grand total |
| AC-3 | A ordered 100.000 ₫ and B 50.000 ₫, bill 150.000, no extras | "By what each ordered" | A `100.000 ₫`, B `50.000 ₫` |
| AC-4 | Shipping 20.000 with 2 people and no other extras | By order | Each share includes 10.000 ₫ of shipping |
| AC-5 | Custom, amounts typed adding to less than the total | The page renders | "n left to give out" shows the difference and "Save the split" is disabled |
| AC-6 | Custom, amounts equal the total | The page renders | "0 left to give out" and saving is enabled |
| AC-7 | Nobody ordered | The table renders | "Nobody has ordered yet, so there is nothing to split." |
| AC-8 | A save with a client share for By order | The server stores it | The stored share is the server's computation |
| AC-9 | Any mode | Shares are stored | They sum exactly to the grand total |
| AC-10 | The organizer paid the venue and ordered nothing; A and B ordered 100.000 ₫ each; grand total 200.000 ₫ plus 1.000 ₫ rounding drift in By order | The split is shown and saved | The payer has a row with the rounding as their share (0 ₫ when there is no drift), is marked Paid, and all three shares sum exactly to the grand total |
| AC-11 | Equal mode, grand total 100.000 ₫, payer did not order, A and B did | The mode is chosen | The people are the payer, A and B: the others pay `33.000 ₫` each and the payer `34.000 ₫` |

**Requirement BILL-003 — Save the split**

*As an* Organizer, *I want* to save the split, *so that* everyone can see what they owe.

Behaviour:

1. "Save the split" (reads "Update the split" once saved) stores the bill, the mode and the payer on the meetup, moves it to Splitting, and stores one payment per person with the share in whole VND. The payer always has a payment row, even when they ordered nothing (share 0 ₫ plus any rounding), and it is marked paid at once; the others are unpaid.
2. Saving again after payments were marked asks for confirmation and keeps the paid marks and their times; shares of paid people change only with that confirmation.
3. Only the Organizer can save; others get 403.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A valid bill | "Save the split" is pressed | The stage becomes Splitting and each person has a payment row |
| AC-2 | The payer is one of the people | The split is saved | The payer's row is Paid and the others Not paid |
| AC-2a | The payer ordered nothing | The split is saved | The payer still has a payment row, marked Paid, and "People paid" counts them |
| AC-3 | Two people have been marked paid | The bill changes and "Update the split" is pressed | A confirmation is asked; on confirm the paid marks remain |
| AC-4 | The same | The confirmation is declined | Nothing changes |
| AC-5 | A grand total of 0 | The page renders | "Save the split" is disabled |
| AC-6 | A non-organizer | A save is posted | 403 |

**Requirement BILL-004 — Who pays what and mark paid**

*As an* Organizer, *I want* to mark who has paid, *so that* I know who still owes.

Behaviour:

1. "Who pays what" is a table: Person (avatar, name, a "Paid the venue" tag on the payer), Share, Status ("Paid" / "Not paid"), and actions "Show QR" and, for the Organizer on non-payers, "Mark paid" / "Mark unpaid" (test id `mark-paid-<person id>`), disabled until the split is saved. The card menu offers "Open drinks".
2. In Custom mode the Organizer's share cells are editable number inputs.
3. Marking records the time. When every person is paid the meetup becomes Settled; marking someone unpaid returns it to Splitting.
4. Only the Organizer (and Admin) can change a payment's status or amount.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A saved split with 5 people, 4 paid | "Mark paid" is pressed for the fifth | "People paid" reads 5 and the stage becomes Settled |
| AC-2 | A settled meetup | "Mark unpaid" is pressed | The stage becomes Splitting |
| AC-3 | The split is not saved | The table renders | "Mark paid" is disabled |
| AC-4 | The payer's row | It renders | It carries "Paid the venue" and has no mark button |
| AC-5 | A non-organizer | A status change is posted | 403 |
| AC-6 | A person | "Mark paid" is pressed | `paid_at` is set to now |

**Requirement BILL-005 — Transfer QR**

*As a* person who owes, *I want* a QR code to transfer the exact amount, *so that* paying is one scan.

Behaviour:

1. "Transfer QR" shows, for the chosen person ("Choose a person to see their QR." until chosen), the sentence "<name> pays <payer> <amount>", a VietQR for the payer's bank (BIN from the banks list) and account number, the person's share as the amount and the memo "<meetup name> <person name>", and "<holder>, <bank>" below.
2. The QR amount equals the share saved.
3. If the payer has no bank details no code is drawn: a dashed frame with "<payer> has not added bank details yet." and, for the payer, the bank form; for anyone else, a link "Add bank details on your account".
4. Money is shown as VND.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Share 125.000 ₫, payer with bank details | "Show QR" is pressed | The sentence names the person, payer and `125.000 ₫` and the QR payload amount is 125000 |
| AC-2 | The memo | The QR is read | It contains the meetup name and the person's name |
| AC-3 | The payer has no account number | "Show QR" is pressed | No code is drawn and "<payer> has not added bank details yet." shows |
| AC-4 | The viewer is that payer | The same | The bank form shows |
| AC-5 | No person chosen | The panel renders | "Choose a person to see their QR." |
| AC-6 | The share is changed and saved | The QR is shown again | Its amount is the new share |

**Requirement BILL-006 — Who may read payments and bank details**

*As a* person, *I want* my share and my bank details seen only by those who need them, *so that* money matters stay private.

Behaviour:

1. Payments are readable by the meetup's Organizer, by Admin and by the person concerned (Guest by personal token, Member by session). One person cannot read another's payment.
2. A payer's bank number appears to a debtor only inside the QR for their own share; never as text.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A payment of person A | Person B reads it | 403 or not returned |
| AC-2 | The same | The Organizer reads it | The payment is returned |
| AC-3 | A guest's own token | The guest reads their payment | It is returned |
| AC-4 | A debtor's read of the payer's member | The response | Has no `account_no` |

**Requirement BILL-007 — Add to my calendar (invite page)**

*As a* Guest, *I want* to add the meetup to my calendar, *so that* I do not miss it.

Behaviour:

1. The invite page's "Calendar and reminders" card has "Add to my calendar", disabled with "The time is not locked in yet." while no time is locked. When locked, pressing it downloads an .ics file with the meetup name, the locked time in Vietnam time, the café's name and area as location and the description. The same button appears on the meetup page for the Organizer.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No locked time | The card renders | The button is disabled and "The time is not locked in yet." shows |
| AC-2 | Locked 2026-12-30T15:00 at "Cà phê Muối, District 1" | The button is pressed | An .ics downloads with start 15:00 on 30 Dec 2026 GMT+7 and that location |
| AC-3 | The Organizer's meetup page | "Add to my calendar" is pressed | The same file is downloaded |

**Requirement BILL-008 — Your share on the invite page**

*As a* Guest, *I want* to see what I owe, *so that* I can transfer.

Behaviour:

1. Once a payment exists for the guest, a card "What you owe" shows the amount in VND (test id `join-owed`) and "Transfer this to <payer>, then tell them." with the QR; when paid it shows "Paid. Thank you." and no QR. With no payment the card is absent. Without payer bank details the QR frame says "<payer> has not added bank details yet. Ask them to."

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A guest owing 70.000 ₫ | The invite page opens | `70.000 ₫`, "Transfer this to <payer>, then tell them." and a QR show |
| AC-2 | The guest is marked paid | The page opens | "Paid. Thank you." shows and no QR |
| AC-3 | No payment yet | The page opens | No "What you owe" card |
| AC-4 | The payer has no bank | The page opens | "<payer> has not added bank details yet. Ask them to." shows |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Money field with letters | Only digits are kept; amounts are whole VND |
| Boundary | Grand total 0; share rounding | Save disabled at 0; shares always sum to the grand total |
| Not found | Unknown meetup | "Nothing to split yet" for an empty list; an unknown `?m=` falls back to the default meetup |
| Not permitted | Non-organizer edit | "Only the organizer can change the bill."; server 403 |
| Conflict | Bill changed after payments | Confirmation required; paid marks kept |
| Upstream failure | Save fails | Error shown; no partial split is displayed as saved |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| bill_total, bill_shipping, bill_discount, bill_tip | VND | yes | Whole VND ≥ 0 |
| split_mode | by_order / equal / custom | yes | Default by_order |
| paid_by | member | yes | Default the organizer |
| payment.amount | VND | yes | Server computed, whole VND |
| payment.status | paid / unpaid | yes | Payer's own share paid at once |
| payment.paid_at | timestamp | no | Set on marking |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Split the bill | `/bill`: figures, The bill, The total, Who pays what, Transfer QR | BILL-001 … BILL-006 | default, nothing to split, no QR (bank missing) |
| Calendar and reminders (invite page) | `JoinCalendar` | BILL-007 (reminder choice: `survey`) | default, time not locked |
| What you owe (invite page) | `JoinPay` | BILL-008 | default, paid, bank missing |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Localisation | VND with ₫; times GMT+7 |
| Privacy | Bank details never sent to anyone except owner/Admin; the QR payload holds only what a transfer needs |
| Performance | Saving a split for 20 people completes within 2 s on a local server |
| Accessibility | The QR has the label "Transfer QR code for this share"; status is word plus icon, not colour alone |

## 7. Dependencies and assumptions

- **Depends on:** `drinks` (orders), `auth` (bank details), `data` (payments, banks), `survey` (locked slot and café).
- **Assumption:** the design's status "Splitting" begins when a split is saved and "Settled" when all are paid.

| Open question | Proposed default | Who decides |
|---|---|---|
| Does the payer who is not an order-taker appear in the split? | Yes: the payer always gets a payment row (share may be 0 ₫, marked paid) and takes the rounding, so shares always sum to the grand total | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Split the bill: payments, transfer QR and mark who has paid | BILL-001 … BILL-008 | `test-cases/split-the-bill.md` |
