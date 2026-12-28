# Test cases — Split the bill: payments, transfer QR and mark who has paid

Module: `billing` · Story: `docs/billing/stories/split-the-bill-payments-transfer-qr-and-mark-who-h.md` (SC-1 … SC-44) · SRS: `docs/billing/SRS.md` (BILL-001 … BILL-008) · Contract: `docs/architecture/services.md` §2.3, §3.10, §3.11, §3.18.

**Risk level: high.** The feature writes money amounts, stores who owes whom, and exposes a payer's bank account through a QR. Every share rule, every permission denial and every failed save has a case. The payer's bank number must never appear as text.

## Fixtures

The tester creates these with `set_db_state` (or the API where the contract defines the route), and puts back what it removed.

- **F-EMPTY**: no meetups, no orders, no payments. Organizer signed in.
- **F-SPLIT**: meetup "Friday coffee", status `ordering`, locked at `2026-12-30T15:00` (Vietnam time) at venue "Cà phê Muối", area "District 1". Organizer Linh (`organizer` role, bank: Vietcombank, account holder "Nguyen Thi Linh"). Members Tuan, An, Hoa, Minh, each a participant with an answer. Orders are set per case in its `Given`.
- **F-GUEST**: the same meetup with a Guest "Mai" who answered with a personal token (sent as `X-Guest-Token`, or read from `?me=` on `/join/<code>`). Mai owes a share.
- **F-NOBANK**: as F-SPLIT, but the payer Linh has no `account_no` (bank details absent).

Unless a case says otherwise, amounts are whole VND and "the organizer" means Linh.

## Cases

### Bill page: empty state, figures and the bill inputs

**Scenario**: Split the bill with no meetups shows the empty card
**Given**: F-EMPTY; the organizer is signed in
**When**: `/bill` is opened
**Then**: The page shows the heading "Nothing to split yet" and the line "Once a meetup has orders, its bill appears here."
Traces: SC-1 (BILL-001 AC-1)
Check: render_url

**Scenario**: Typed bill figures give the grand total
**Given**: F-SPLIT with orders in place; the organizer is on `/bill`; the four money inputs are empty
**When**: The organizer types 500000 into "Bill total", 20000 into "Shipping", 60000 into "Discount" and 10000 into "Tip"
**Then**: The "Total to split" figure reads `470.000 ₫`
Traces: SC-2 (BILL-001 AC-2)
Check: interact_page

**Scenario**: A discount larger than everything gives a zero grand total
**Given**: F-SPLIT; the organizer is on `/bill`
**When**: The organizer types 500000 into "Bill total" and 600000 into "Discount"
**Then**: The "Total to split" figure reads `0 ₫`, and the figure is never negative
Traces: SC-2 (BILL-001 AC-3)
Check: interact_page

**Scenario**: The organizer sees the four money inputs and the payer choice as editable
**Given**: F-SPLIT; the organizer is on `/bill`
**When**: The page has rendered
**Then**: The "Bill total" input (test id `bill-total`), "Shipping", "Discount" and "Tip" are not disabled; the "Who paid the venue" choice is enabled and shows "Linh" (the organizer) as its default
Traces: SC-3 (BILL-001 AC-4)
Check: interact_page

**Scenario**: A non-organizer sees the read-only notice and cannot edit the bill
**Given**: F-SPLIT; Tuan, a Member and not the organizer, is signed in and is a participant
**When**: `/bill?m=<Friday coffee id>` is opened
**Then**: The text "Only the organizer can change the bill." is shown; "Bill total", "Shipping", "Discount" and "Tip" are disabled, and the "Who paid the venue" choice is disabled
Traces: SC-4 (BILL-001 AC-5)
Check: interact_page

**Scenario**: The people-paid figure counts paid people
**Given**: F-SPLIT with a saved split of five people (Linh, Tuan, An, Hoa, Minh), three of them marked paid
**When**: `/bill` is opened
**Then**: The element with test id `paid-count` reads "3 of 5 paid"
Traces: SC-5 (BILL-001 AC-6)
Check: render_url

**Scenario**: The four figures and the transfer sentence are shown
**Given**: F-SPLIT; the organizer is on `/bill`
**When**: The page has rendered
**Then**: The texts "Total to split", "Paid so far", "Still to collect" and "People paid" are each present, and the sentence "Everyone pays the person who paid the venue, by bank transfer. Nothing is paid inside this app." is present, word for word
Traces: SC-6 (BILL-001 AC-7, AC-8)
Check: render_url

**Scenario**: The meetup named in the query is selected
**Given**: F-SPLIT and a second meetup "Sunday tea" that also has orders; the organizer is signed in
**When**: `/bill?m=<Sunday tea id>` is opened
**Then**: The "Choose a meetup" selector shows "Sunday tea" and the figures are those of "Sunday tea"
Traces: SC-7 (BILL-001 behaviour 1)
Check: render_url

**Scenario**: An unknown meetup in the query falls back to the default meetup
**Given**: F-SPLIT and a second meetup "Sunday tea" that also has orders; the organizer is signed in
**When**: `/bill?m=does-not-exist` is opened
**Then**: The selector shows the first split or ordering meetup (here "Friday coffee"), not an error page, and the page shows no error text
Traces: SC-7 (BILL-001 behaviour 1)
Check: render_url

**Scenario**: Letters typed into a money field are dropped
**Given**: F-SPLIT; the organizer is on `/bill` with "Bill total" empty
**When**: The organizer types "12a3b" into "Bill total"
**Then**: The field value is `123`; no letter remains and the figure shows whole VND
Traces: SC-8 (BILL-001 failure: invalid input)
Check: interact_page

### Choosing the split

**Scenario**: Equal split of 300000 among three people
**Given**: F-SPLIT with exactly three people (Linh, Tuan, An), bill total 300000, no shipping, discount or tip
**When**: The organizer chooses "Equal" under "How to split"
**Then**: Each of the three shares in the "Who pays what" table reads `100.000 ₫`
Traces: SC-9 (BILL-002 AC-1)
Check: interact_page

**Scenario**: Equal split of 100000 among three people with the payer in the group
**Given**: F-SPLIT with exactly three people, Linh the payer, Tuan and An the others; grand total 100000
**When**: The organizer chooses "Equal"
**Then**: Tuan and An each show `33.000 ₫`; Linh (the payer) shows `34.000 ₫`; the three shares add up to `100.000 ₫`
Traces: SC-10 (BILL-002 AC-2)
Check: interact_page

**Scenario**: By-order split of a 150000 bill with no extras
**Given**: F-SPLIT; Linh ordered 100000 and Tuan ordered 50000 (order amounts from the drinks story); bill total 150000; shipping, discount and tip 0; payer Linh
**When**: The mode "By what each ordered" is chosen (the default)
**Then**: Linh shows `100.000 ₫` and Tuan shows `50.000 ₫`
Traces: SC-11 (BILL-002 AC-3)
Check: interact_page

**Scenario**: Shipping is split equally on top of each person's order share
**Given**: F-SPLIT with two people, Linh (payer) and Tuan; each ordered 50000; bill total 100000; shipping 20000; discount and tip 0
**When**: The mode "By what each ordered" is chosen
**Then**: Tuan's share is `60.000 ₫` (50.000 from the order plus 10.000 shipping); Linh's share is `60.000 ₫`; the two shares add up to `120.000 ₫`
Traces: SC-12 (BILL-002 AC-4)
Check: interact_page

**Scenario**: Custom amounts below the total leave a difference and block saving
**Given**: F-SPLIT with two people, Linh and Tuan; grand total 150000; mode "Custom"
**When**: The organizer types 100000 for Linh and 40000 for Tuan
**Then**: The line shows the difference 10.000 with the words "left to give out"; the "Save the split" button is disabled
Traces: SC-13 (BILL-002 AC-5)
Check: interact_page

**Scenario**: Custom amounts equal to the total enable saving
**Given**: F-SPLIT with two people, Linh and Tuan; grand total 150000; mode "Custom"
**When**: The organizer types 100000 for Linh and 50000 for Tuan
**Then**: The line reads "0 left to give out" and the "Save the split" button is enabled
Traces: SC-14 (BILL-002 AC-6)
Check: interact_page

**Scenario**: Nobody has ordered, so the table says there is nothing to split
**Given**: A meetup with no order lines and no payment rows (F-SPLIT before any orders)
**When**: `/bill` is opened for that meetup
**Then**: The "Who pays what" table shows the text "Nobody has ordered yet, so there is nothing to split."
Traces: SC-15 (BILL-002 AC-7)
Check: render_url

**Scenario**: The server stores its own computed shares when the client sends different ones in By order mode
**Given**: F-SPLIT with Linh (payer) and Tuan; Linh ordered 100000, Tuan ordered 50000; bill total 150000; the organizer is signed in
**When**: `PUT /v1/meetups/{id}/bill` is sent with `split_mode` `by_order`, `paid_by` Linh's member id and the shares `[{person_key:"member:<Tuan>", amount: 1}, {person_key:"member:<Linh>", amount: 1}]`
**Then**: The response is `200`; Tuan's stored share is `50000` and Linh's is `100000`, not the sent values
Traces: SC-16 (BILL-002 AC-8; contract §2.5, §3.18)
Check: fetch_url

**Scenario**: Stored shares add up to the grand total in every mode
**Given**: F-SPLIT with three people, Linh (payer), Tuan and An; bill total 100000, shipping 20000, discount 5000, tip 3000 (grand total 118000)
**When**: The split is saved in each mode in turn (`by_order`, then `equal`, then `custom` with shares 40000, 39000, 39000) by `PUT /v1/meetups/{id}/bill`, and `GET /v1/meetups/{id}/bill` is read after each save
**Then**: After each save the `people[].share` values sum exactly to `grand_total` (`118000`), with no rounding difference
Traces: SC-17 (BILL-002 AC-9)
Check: fetch_url

**Scenario**: A payer who ordered nothing gets a zero row in By order mode
**Given**: F-SPLIT; Linh (payer) ordered nothing; Tuan ordered 100000 and An ordered 50000; bill total 150000, no extras; mode "By what each ordered"
**When**: The split is saved with `PUT /v1/meetups/{id}/bill`, then `GET /v1/meetups/{id}/bill` is read
**Then**: Linh has a row with `share` 0 and `status` `paid`; Tuan has `100000`; An has `50000`; the shares sum to `150000`
Traces: SC-18 (BILL-002 AC-10)
Check: fetch_url

**Scenario**: A payer who ordered nothing takes the rounding in Equal mode
**Given**: F-SPLIT; Linh (payer) did not order; Tuan and An did; grand total 100000; mode `equal`
**When**: The split is saved with `PUT /v1/meetups/{id}/bill`, then `GET /v1/meetups/{id}/bill` is read
**Then**: The people are Linh, Tuan and An; Tuan and An have `33000`; Linh has `34000` and is `paid`; the shares sum to `100000`
Traces: SC-18 (BILL-002 AC-11)
Check: fetch_url

### Saving the split

**Scenario**: Save the split moves the stage to Splitting and gives every person a row
**Given**: F-SPLIT with a valid bill (total 150000, no extras), people Linh (payer), Tuan and An with orders, mode "By what each ordered"; no split saved yet
**When**: The organizer presses "Save the split"
**Then**: The stage text reads "Splitting"; the button now reads "Update the split"; the "Who pays what" table has one row for each of Linh, Tuan and An
Traces: SC-19 (BILL-003 AC-1)
Check: interact_page

**Scenario**: After saving, the payer's row is Paid and the others are Not paid
**Given**: The state after the save in the previous case
**When**: The "Who pays what" table is read
**Then**: Linh's row status reads "Paid"; Tuan's and An's rows read "Not paid"
Traces: SC-20 (BILL-003 AC-2)
Check: interact_page

**Scenario**: A payer who ordered nothing is Paid and is counted in People paid
**Given**: F-SPLIT; Linh (payer) ordered nothing; Tuan and An ordered; mode "By what each ordered"
**When**: The organizer presses "Save the split" and the "People paid" figure is read
**Then**: Linh's row reads "Paid" with share `0 ₫`; "People paid" reads "1 of 3 paid"
Traces: SC-20 (BILL-003 AC-2a)
Check: interact_page

**Scenario**: Updating a split with paid marks asks for confirmation and keeps the marks
**Given**: A saved split of Linh (payer), Tuan and An with Tuan and An both marked paid at times T1 and T2 (`paid_at` values); the organizer changes "Bill total" to a different value
**When**: The organizer presses "Update the split" and then confirms the dialog
**Then**: A confirmation dialog is shown before saving; after confirming, Tuan's and An's rows still read "Paid" and `GET /v1/meetups/{id}/bill` still returns their `paid_at` values T1 and T2 unchanged
Traces: SC-21 (BILL-003 AC-3)
Check: interact_page

**Scenario**: Declining the confirmation changes nothing
**Given**: The state of the previous case before pressing "Update the split", with the bill total changed in the form
**When**: The organizer presses "Update the split" and then declines the dialog
**Then**: The stored bill total is unchanged (`GET /v1/meetups/{id}/bill` returns the old `bill_total`), Tuan and An still read "Paid", and the page shows no saved change
Traces: SC-21 (BILL-003 AC-4)
Check: interact_page

**Scenario**: A zero grand total disables saving
**Given**: F-SPLIT; bill total 0, shipping 0, discount 0, tip 0
**When**: `/bill` renders
**Then**: The "Save the split" button is disabled
Traces: SC-22 (BILL-003 AC-5)
Check: interact_page

**Scenario**: A non-organizer's save is refused with 403
**Given**: F-SPLIT; Tuan, a Member and not the organizer, is signed in
**When**: Tuan sends `PUT /v1/meetups/{id}/bill` with a valid body (`bill_total` 150000, `split_mode` `by_order`, `paid_by` Linh's member id)
**Then**: The response is `403` with the error code `PERMISSION_DENIED`, and the bill is unchanged
Traces: SC-23 (BILL-003 AC-6)
Check: fetch_url

**Scenario**: A failed save shows an error and no split is displayed as saved
**Given**: F-SPLIT with a valid bill and no split saved; the organizer is on `/bill`; the database is made unavailable with `set_db_available` (off)
**When**: The organizer presses "Save the split"
**Then**: An error message is shown on the page; the stage text does not change to "Splitting"; the "Who pays what" table shows no saved payment rows; the button still reads "Save the split"
Traces: SC-24 (BILL-003 failure: upstream failure)
Check: interact_page

**Scenario**: The save endpoint answers 503 when the database refuses the connection
**Given**: F-SPLIT; the database is made unavailable with `set_db_available` (off) while the API keeps running
**When**: The organizer's session sends `PUT /v1/meetups/{id}/bill` with a valid body
**Then**: The response is `503` with the error code `UNAVAILABLE`; no payment row is written (checked after `set_db_available` is turned back on: the split is still not saved)
Traces: SC-24 (contract §2.3: UNAVAILABLE for a refused dependency)
Check: fetch_url

### Who pays what and marking paid

**Scenario**: Marking the last unpaid person settles the meetup
**Given**: A saved split of five people (Linh payer, Tuan, An, Hoa, Minh); Tuan, An, Hoa are paid; Minh is not paid; the stage is "Splitting"
**When**: The organizer presses "Mark paid" in Minh's row (`mark-paid-<Minh's person id>`)
**Then**: "People paid" reads "5 of 5 paid" and the stage text reads "Settled"
Traces: SC-25 (BILL-004 AC-1)
Check: interact_page

**Scenario**: Marking a person unpaid on a settled meetup returns it to Splitting
**Given**: A settled meetup (all five paid, stage "Settled")
**When**: The organizer presses "Mark unpaid" in Tuan's row
**Then**: The stage text reads "Splitting" and Tuan's row reads "Not paid"
Traces: SC-26 (BILL-004 AC-2)
Check: interact_page

**Scenario**: Mark paid is disabled before the split is saved
**Given**: F-SPLIT with orders but no split saved; the organizer is on `/bill`
**When**: The "Who pays what" table has rendered
**Then**: The "Mark paid" button of each non-payer (`mark-paid-<person id>`) is disabled
Traces: SC-27 (BILL-004 AC-3)
Check: interact_page

**Scenario**: The payer's row carries "Paid the venue" and has no mark button
**Given**: A saved split with Linh as the payer and Tuan, An as others
**When**: The "Who pays what" table has rendered
**Then**: Linh's row shows the tag "Paid the venue"; there is no "Mark paid" or "Mark unpaid" button in Linh's row
Traces: SC-27 (BILL-004 AC-4)
Check: interact_page

**Scenario**: A non-organizer's status change is refused with 403
**Given**: A saved split; Tuan, a Member and not the organizer, is signed in; An's payment id is known
**When**: Tuan sends `PATCH /v1/payments/{An's payment id}` with body `{"status":"paid"}`
**Then**: The response is `403` with the error code `PERMISSION_DENIED`; An's status is unchanged
Traces: SC-28 (BILL-004 AC-5; contract §3.18)
Check: fetch_url

**Scenario**: The Admin may change a payment's status
**Given**: A saved split; an Admin account is signed in; An's payment is unpaid
**When**: The Admin sends `PATCH /v1/payments/{An's payment id}` with `{"status":"paid"}`
**Then**: The response is `200` and the returned payment has `status` `paid`
Traces: SC-28 (BILL-004 behaviour 4; contract §3.18)
Check: fetch_url

**Scenario**: Marking a person paid sets paid_at to the current time
**Given**: A saved split; An's payment is unpaid; the business clock reads 2026-12-28T20:00:00+07:00
**When**: The organizer sends `PATCH /v1/payments/{An's payment id}` with `{"status":"paid"}`
**Then**: The response is `200`, `status` is `paid` and `paid_at` is `2026-12-28T20:00:00+07:00`
Traces: SC-29 (BILL-004 AC-6)
Check: fetch_url

**Scenario**: In Custom mode the organizer's share cells are number inputs
**Given**: A saved split of Linh (payer), Tuan and An; the organizer is on `/bill`
**When**: The organizer chooses "Custom" under "How to split"
**Then**: The share cell of each person in the table is an editable number input (input type `number`) and is not disabled
Traces: SC-30 (BILL-004 behaviour 2)
Check: interact_page

**Scenario**: A change of the payer is refused without confirmation
**Given**: A saved split with two paid people (Tuan and An) and Linh as the payer
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` with `paid_by` set to Tuan's member id, `confirm_paid_changes` omitted
**Then**: The response is `409` with the error code `CONFLICT` and detail code `PAID_SHARES_WOULD_CHANGE`; the stored payer is still Linh
Traces: contract (PUT /v1/meetups/{id}/bill, §3.18) — BILL-003.2 confirmation rule
Check: fetch_url

**Scenario**: Changing the bill with paid marks without confirmation is refused
**Given**: A saved split with Tuan and An marked paid, and Tuan's share 50000
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` changing `bill_total` so Tuan's share changes, with `confirm_paid_changes` omitted
**Then**: The response is `409` with the error code `CONFLICT`, detail code `PAID_SHARES_WOULD_CHANGE`, and `details` lists Tuan's `person_key`; nothing is stored
Traces: contract (PUT /v1/meetups/{id}/bill, §3.18) — BILL-003.2 confirmation rule
Check: fetch_url

### Transfer QR

**Scenario**: The QR panel asks for a person before showing a code
**Given**: A saved split; the organizer is on `/bill`; no person has been chosen
**When**: The "Transfer QR" panel has rendered
**Then**: The panel reads "Choose a person to see their QR."
Traces: SC-31 (BILL-005 AC-5)
Check: render_url

**Scenario**: Show QR for a 125000 share names the people and the amount
**Given**: A saved split where Tuan's share is 125000 and the payer Linh has bank details
**When**: The organizer presses "Show QR" for Tuan
**Then**: The sentence "Tuan pays Linh 125.000 ₫" is shown; the QR image labelled "Transfer QR code for this share" is visible
Traces: SC-31 (BILL-005 AC-1)
Check: interact_page

**Scenario**: The QR response carries the share amount 125000
**Given**: The state of the previous case; Tuan's payment id is known
**When**: `GET /v1/payments/{Tuan's payment id}/qr` is requested by the organizer
**Then**: The response is `200`, `amount` is `125000`, `has_bank` is `true`, and `image` starts with `data:image/png;base64,`
Traces: SC-31 (BILL-005 AC-1; contract §3.18)
Check: fetch_url

**Scenario**: The QR memo holds the meetup name and the person's name
**Given**: The state of the previous case; Tuan's payment id is known; the meetup is "Friday coffee"
**When**: `GET /v1/payments/{Tuan's payment id}/qr` is requested by the organizer
**Then**: The response field `memo` is `Friday coffee Tuan` (it contains both "Friday coffee" and "Tuan")
Traces: SC-32 (BILL-005 AC-2; contract §3.18)
Check: fetch_url

**Scenario**: A payer without an account number gets no code and a notice
**Given**: F-NOBANK with Tuan owing a share; the organizer is on `/bill`
**When**: The organizer presses "Show QR" for Tuan
**Then**: No QR image is shown; the text "Linh has not added bank details yet." is shown
Traces: SC-33 (BILL-005 AC-3)
Check: interact_page

**Scenario**: The QR response for a payer without bank details has no image
**Given**: F-NOBANK; Tuan's payment id is known
**When**: `GET /v1/payments/{Tuan's payment id}/qr` is requested by the organizer
**Then**: The response is `200` with `has_bank` `false`, `image` null and `caption` null; the body holds no `account_no` text
Traces: SC-33 (BILL-005 AC-3; contract §3.18)
Check: fetch_url

**Scenario**: The payer who views their own missing-bank state sees the bank form
**Given**: F-NOBANK; Linh (the payer, a Member) is signed in; Tuan's share is shown
**When**: Linh presses "Show QR" for Tuan
**Then**: The bank details form is shown, with an input labelled "Account number"; the text "Add bank details on your account" is not shown to Linh
Traces: SC-34 (BILL-005 AC-4)
Check: interact_page

**Scenario**: Other people see the link to add bank details instead of the form
**Given**: F-NOBANK; Tuan (a Member, not the payer) is signed in; Tuan's own share is shown
**When**: Tuan opens the Transfer QR panel for the payer's share
**Then**: The link "Add bank details on your account" is shown; no bank form input is shown
Traces: SC-34 (BILL-005 AC-4 contrast; BILL-005 behaviour 3)
Check: interact_page

**Scenario**: The QR amount follows a changed share after save
**Given**: A saved split in which Tuan's share is 125000; Tuan's QR has been read once
**When**: The organizer saves a bill that changes Tuan's share to 100000 (`PUT /v1/meetups/{id}/bill`, with `confirm_paid_changes` true if Tuan is paid), then `GET /v1/payments/{Tuan's payment id}/qr` is requested
**Then**: The QR response `amount` is `100000`
Traces: SC-35 (BILL-005 AC-6)
Check: fetch_url

**Scenario**: A person who is not the payer or organizer cannot read another person's QR
**Given**: A saved split; Hoa, a Member who owes An's share, is signed in and An's payment id is known
**When**: Hoa sends `GET /v1/payments/{Tuan's payment id}/qr` (a payment that is not hers)
**Then**: The response is `403` with the error code `PERMISSION_DENIED`; no image is returned
Traces: SC-36 (BILL-006 AC-1; contract §3.18)
Check: fetch_url

**Scenario**: The QR is drawn for the debtor's own payment but the response has no account number text
**Given**: F-NOBANK replaced by F-SPLIT with Linh's bank details present; Tuan (debtor) is signed in
**When**: Tuan sends `GET /v1/payments/{Tuan's payment id}/qr`
**Then**: The response is `200`; the body contains no field `account_no` and no text equal to Linh's account number
Traces: SC-37 (BILL-006 behaviour 2, AC-4; contract §3.18)
Check: fetch_url

### Permissions on the bill read

**Scenario**: A person cannot read another person's payment on the bill
**Given**: A saved split; Hoa (a Member and participant) is signed in
**When**: Hoa sends `GET /v1/meetups/{id}/bill`
**Then**: The `people` array contains only Hoa's own row (`member` is Hoa's id); no row for Tuan or An is returned; the aggregate figures are returned
Traces: SC-36 (BILL-006 AC-1)
Check: fetch_url

**Scenario**: The organizer reads every payment on the bill
**Given**: A saved split of five people
**When**: The organizer sends `GET /v1/meetups/{id}/bill`
**Then**: The response is `200` and `people` holds five rows, each with `status` and `share`
Traces: SC-36 (BILL-006 AC-2)
Check: fetch_url

**Scenario**: A guest reads their own payment with a personal token
**Given**: F-GUEST; the invite code is known; Mai's personal token is known
**When**: Mai sends `GET /v1/invites/{code}` with the header `X-Guest-Token: <Mai's token>`
**Then**: The response is `200` and `me.payment` holds Mai's `amount`, `status`, `payer_name` and `has_bank`; `me.payment` is not null
Traces: SC-36 (BILL-006 AC-3; contract §3.10)
Check: fetch_url

**Scenario**: A guest's invite read holds only their own share
**Given**: F-GUEST with a second guest owing a different amount; Mai's personal token is known
**When**: Mai sends `GET /v1/invites/{code}` with `X-Guest-Token`
**Then**: The response `me.payment.amount` equals Mai's share and the body holds no other guest's payment amount
Traces: SC-36 (BILL-006 AC-1 for a guest; contract §3.10)
Check: fetch_url

**Scenario**: The debtor's read of the payer's member holds no account number
**Given**: F-SPLIT with Linh as payer and Tuan as debtor; Tuan is signed in
**When**: Tuan sends `GET /v1/meetups/{id}/bill`
**Then**: The `payer` object holds `member`, `name` and `has_bank`, and the response body contains no `account_no` key
Traces: SC-37 (BILL-006 AC-4; contract §3.18)
Check: fetch_url

### Add to my calendar

**Scenario**: The calendar button is disabled while no time is locked
**Given**: A meetup whose `chosen_slot` is not set (status `surveying`); the guest's invite page `/join/<code>` is open
**When**: The "Calendar and reminders" card has rendered
**Then**: The "Add to my calendar" button is disabled and the text "The time is not locked in yet." is shown
Traces: SC-38 (BILL-007 AC-1)
Check: interact_page

**Scenario**: The calendar file is refused while no time is locked
**Given**: The meetup of the previous case; the invite code is known
**When**: `GET /v1/invites/{code}/calendar.ics` is requested
**Then**: The response is `409` with the error code `CONFLICT` and detail code `TIME_NOT_LOCKED`
Traces: SC-38 (BILL-007 AC-1; contract §3.11)
Check: fetch_url

**Scenario**: The calendar file has the locked time, Vietnam time zone and venue
**Given**: F-SPLIT: meetup "Friday coffee" locked at `2026-12-30T15:00` at "Cà phê Muối", "District 1"
**When**: `GET /v1/invites/{code}/calendar.ics` is requested
**Then**: The response is `200`, `Content-Type` is `text/calendar; charset=utf-8`, the body contains `SUMMARY:Friday coffee`, `DTSTART;TZID=Asia/Ho_Chi_Minh:20261230T150000`, and `LOCATION:Cà phê Muối, District 1`
Traces: SC-39 (BILL-007 AC-2; contract §3.11)
Check: fetch_url

**Scenario**: Pressing "Add to my calendar" on the guest page starts the download
**Given**: The meetup of the previous case; the guest's invite page `/join/<code>` is open
**When**: The guest presses "Add to my calendar"
**Then**: The button is enabled and its link target is `/v1/invites/<code>/calendar.ics`; the page shows no error text
Traces: SC-39 (BILL-007 AC-2)
Check: interact_page

**Scenario**: The organizer's meetup page offers the same calendar file
**Given**: F-SPLIT with a locked time; the organizer is signed in and opens the meetup page
**When**: The organizer presses "Add to my calendar"
**Then**: The button is enabled and its link target is `/v1/invites/<code>/calendar.ics` — the same file as the guest's, with the same `DTSTART;TZID=Asia/Ho_Chi_Minh:20261230T150000`
Traces: SC-40 (BILL-007 AC-3)
Check: interact_page

### What you owe (invite page)

**Scenario**: A guest who owes sees the amount, the transfer line and the QR
**Given**: F-GUEST where Mai owes 70000 to Linh, who has bank details; Mai's personal token is in storage
**When**: `/join/<code>` is opened
**Then**: The element `join-owed` reads `70.000 ₫`; the text "Transfer this to Linh, then tell them." is shown; the QR image labelled "Transfer QR code for this share" is visible
Traces: SC-41 (BILL-008 AC-1)
Check: render_url

**Scenario**: A guest marked paid sees the thank-you and no QR
**Given**: F-GUEST where Mai's payment is marked paid
**When**: `/join/<code>` is opened
**Then**: The text "Paid. Thank you." is shown; no element labelled "Transfer QR code for this share" is present
Traces: SC-42 (BILL-008 AC-2)
Check: interact_page

**Scenario**: A guest with no payment has no "What you owe" card
**Given**: A meetup where Mai has answered but has no payment row (no split saved yet)
**When**: `/join/<code>` is opened with Mai's token
**Then**: The text "What you owe" is not shown
Traces: SC-43 (BILL-008 AC-3)
Check: render_url

**Scenario**: The guest sees the missing-bank notice when the payer has no bank details
**Given**: F-NOBANK; Mai owes a share to Linh, who has no account number
**When**: `/join/<code>` is opened with Mai's token
**Then**: The text "Linh has not added bank details yet. Ask them to." is shown and no QR image is shown
Traces: SC-44 (BILL-008 AC-4)
Check: render_url

### Contract rules for the billing endpoints

**Scenario**: The save rejects a field the contract does not define
**Given**: The organizer is signed in; F-SPLIT
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` with a valid body plus `"discount_percent": 5`
**Then**: The response is `400` with the error code `MALFORMED_REQUEST` and `details[0]` = `{field: "discount_percent", code: "UNKNOWN_FIELD"}`; nothing is stored
Traces: contract (PUT /v1/meetups/{id}/bill, §2.5)
Check: fetch_url

**Scenario**: A split mode outside the closed set is refused
**Given**: The organizer is signed in; F-SPLIT
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` with `split_mode` `"fifty_fifty"`
**Then**: The response is `422` with the error code `VALIDATION_FAILED` and detail `{field: "split_mode", code: "NOT_ALLOWED_VALUE"}`
Traces: contract (PUT /v1/meetups/{id}/bill, §3.18)
Check: fetch_url

**Scenario**: A negative money amount is refused
**Given**: The organizer is signed in; F-SPLIT
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` with `bill_tip` `-1`
**Then**: The response is `422` with the error code `VALIDATION_FAILED` and detail `{field: "bill_tip", code: "OUT_OF_RANGE"}`
Traces: contract (PUT /v1/meetups/{id}/bill, §3.18; BILL-003 AC-5 boundary)
Check: fetch_url

**Scenario**: A money amount that is not a whole number is refused
**Given**: The organizer is signed in; F-SPLIT
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` with `bill_total` `100.5`
**Then**: The response is `422` with the error code `VALIDATION_FAILED` and detail `{field: "bill_total", code: "INVALID_TYPE"}`
Traces: contract (PUT /v1/meetups/{id}/bill, §3.18; SRS data rule: whole VND)
Check: fetch_url

**Scenario**: A zero grand total is refused by the server
**Given**: The organizer is signed in; F-SPLIT
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` with `bill_total` 0, shipping 0, discount 0, tip 0
**Then**: The response is `422` with the error code `VALIDATION_FAILED` and detail `{field: "bill_total", code: "OUT_OF_RANGE"}`; nothing is stored
Traces: SC-22 (BILL-003 AC-5; contract §3.18)
Check: fetch_url

**Scenario**: Custom shares that do not add up to the total are refused
**Given**: The organizer is signed in; F-SPLIT with grand total 150000
**When**: The organizer sends `PUT /v1/meetups/{id}/bill` with `split_mode` `custom` and shares summing to 140000
**Then**: The response is `422` with the error code `VALIDATION_FAILED` and detail `{field: "shares", code: "SHARES_MISMATCH"}`; nothing is stored
Traces: SC-13 (BILL-002 AC-5; contract §3.18)
Check: fetch_url

**Scenario**: Marking a payment with an unknown status is refused
**Given**: A saved split; the organizer is signed in
**When**: The organizer sends `PATCH /v1/payments/{An's payment id}` with `{"status":"pending"}`
**Then**: The response is `422` with the error code `VALIDATION_FAILED`; An's status is unchanged
Traces: contract (PATCH /v1/payments/{id}, §3.18)
Check: fetch_url

**Scenario**: The payer's own row cannot be unmarked
**Given**: A saved split with Linh as the payer; the organizer is signed in
**When**: The organizer sends `PATCH /v1/payments/{Linh's payment id}` with `{"status":"unpaid"}`
**Then**: The response is `409` with the error code `CONFLICT` and detail code `IS_PAYER`; Linh's row is still `paid`
Traces: SC-27 (BILL-004 AC-4; contract §3.18)
Check: fetch_url

**Scenario**: A save with no session is refused before the body is read
**Given**: No session cookie and no guest token; F-SPLIT
**When**: A request is sent to `PUT /v1/meetups/{id}/bill` with a body that is malformed JSON
**Then**: The response is `401` with the error code `UNAUTHENTICATED`, not `400`
Traces: contract (§2.2 order of checks: authenticate before decoding the body)
Check: fetch_url

**Scenario**: The bill-field labels are reachable for assistive technology
**Given**: The organizer is on `/bill` with a saved split
**When**: The QR image for a share is present
**Then**: The image has the accessible label "Transfer QR code for this share"
Traces: SRS §6 Accessibility (QR label; not an SC criterion)
Check: interact_page

## Not checked here

- **Google Calendar event and email invites** — AFTER LAUNCH (SRS §3). Drawn in `<AfterLaunch>`; no case, no key, nothing connects.
- **Reminders by email or Zalo** — owned by the survey module (BILL-007 reminder choice); not part of this story.
- **Save performance (SRS §6: 20 people within 2 s)** — needs 20 seeded people in one meetup, which no fixture here creates; a timing case would be a new fixture for the performance story, not this one.
- **The bank details form itself** — `auth` AUTH-006. Cases here check only that the payer is shown the form and others the link.
- **Online payment, gateway, holding money** — not built (SRS §3). The sentence "Nothing is paid inside this app." is covered by the SC-6 case.
- **Habits statistics, overview figures, admin data tables** — other stories.

## Ambiguities found in the SRS (reported, not resolved)

1. **Bank form label (SC-34).** BILL-005 says "the bank form" shows to the payer but names no label. The case expects an input labelled "Account number". PM to confirm the label or the case is rewritten to the AUTH-006 form's own label.
2. **"n left to give out" format (SC-13).** BILL-002.3 and the story give the wording but not how the number is written. The case expects the amount formatted as money (`10.000`) followed by "left to give out". PM to confirm.
3. **QR memo read (SC-32).** The contract's QR response carries the memo as a `memo` JSON field, while the picture itself is the only visible payload (contract §3.18). The case reads the `memo` field; a memo that exists only inside the picture is not decodable with the tools listed here and would be UNVERIFIED.

## Self-check against the story plan

Every SC-n of the story plan has at least one case whose `Traces:` line names it:

SC-1 · SC-2 (two cases) · SC-3 · SC-4 · SC-5 · SC-6 · SC-7 (two) · SC-8 · SC-9 · SC-10 · SC-11 · SC-12 · SC-13 (two) · SC-14 · SC-15 · SC-16 · SC-17 · SC-18 (two) · SC-19 · SC-20 (two, incl. AC-2a) · SC-21 (two: confirm and decline) · SC-22 (two) · SC-23 · SC-24 (two: UI failure and 503) · SC-25 · SC-26 · SC-27 (two) · SC-28 (two: 403 and Admin) · SC-29 · SC-30 · SC-31 (three) · SC-32 · SC-33 (two) · SC-34 (two) · SC-35 · SC-36 (four) · SC-37 (two) · SC-38 (two) · SC-39 (two) · SC-40 · SC-41 · SC-42 · SC-43 · SC-44.

Contract rules covered: unknown field 400 `UNKNOWN_FIELD`; closed-set enum 422; negative and non-integer money 422; zero grand total 422; custom shares mismatch 422; unknown payment status 422; payer's own row `IS_PAYER` 409; `PAID_SHARES_WOULD_CHANGE` 409; `TIME_NOT_LOCKED` 409; auth before body decode 401; 503 for a refused database.

Permission denials covered: non-organizer save 403; non-organizer payment change 403; another person's QR 403; another person's payment in the bill read hidden; debtor's read has no `account_no`.
