# Service contract extension — Split the bill: payments, transfer QR and mark who has paid

Story: `billing` · Requirements BILL-001 … BILL-008 · UI PR #27. Extends the project contract (`_base.md`): same error envelope (§2.3), catalog, identities (§2.2), no `/api` prefix, a failed query is `500 INTERNAL`. The routes already exist there (§3.18 `GET bill`, `split-previews`, `PUT bill`, `PATCH /v1/payments/{id}`, `GET /v1/payments/{id}/qr`; §3.10 `me.payment`; §3.7 `payments`); this file fixes what the base left open, **amends** the points listed in §9 and states the frontend swap. Where this file and the base differ, this file wins for the `billing` routes. No new route and no new error code are added.

## 1. Routes at a glance

| Need | Route | Auth | Defined |
|---|---|---|---|
| Page data: figures, people, shares, paid marks (`/bill`) | `GET /v1/meetups/{id}/bill` | Participant, payer, or payment holder (session) | base §3.18, amended §2 |
| Live shares while the organizer types | `POST /v1/meetups/{id}/split-previews` | organizer or Admin | base §3.18, amended §4 |
| "Save the split" / "Update the split" | `PUT /v1/meetups/{id}/bill` | organizer or Admin | base §3.18, amended §5 |
| "Mark paid" / "Mark unpaid" | `PATCH /v1/payments/{id}` | organizer or Admin | base §3.18, amended §6 |
| Transfer QR of one share | `GET /v1/payments/{id}/qr` | organizer, Admin, the debtor (session or `X-Guest-Token`) | base §3.18, amended §7 |
| Guest's "What you owe" | `me.payment` of `GET /v1/invites/{code}` + the QR route | code + `X-Guest-Token` | base §3.10, §7 here |
| The meetup list, the "Who paid the venue" members | `GET /v1/meetups`, `GET /v1/members` | signed in | base §3.7, unchanged |
| Admin edits in the management area | `PUT /v1/payments/{id}` | Admin | base §3.7, amended §8 |
| "Add to my calendar" | **no route** — client-side `.ics` | n/a | §9 amendment 7 |

A guest has no access to `/bill`; the guest's whole billing surface is `me.payment` and the QR route.

## 2. `GET /v1/meetups/{id}/bill` — the page's data

Shape of base §3.18, with these **additions** (all additive) and rulings:

```json
{ "meetup_id": "m-14", "stage": "split", "has_orders": true, "is_saved": true,
  "bill_total": 500000, "bill_shipping": 20000, "bill_discount": 60000, "bill_tip": 10000,
  "split_mode": "by_order", "paid_by": "m-2",
  "payer": { "member": "m-2", "name": "Linh", "has_bank": true },
  "grand_total": 470000, "paid_so_far": 100000, "still_to_collect": 370000,
  "people_paid": 1, "people_total": 5,
  "people": [ { "person_key": "member:m-3", "name": "Tuan", "member": "m-3", "ordered_amount": 90000,
    "share": 125000, "payment": "p-9", "status": "unpaid", "paid_at": null, "is_payer": false } ] }
```

| Field | Definition |
|---|---|
| `stage` | **Added.** The meetup's stage (`surveying`…`settled`), so the page needs no second read after a save or a mark |
| `has_orders` | **Added.** `true` when the meetup has at least one order line. When `false` the page shows "Nobody has ordered yet, so there is nothing to split." (BILL-002 AC-7) and "Save the split" is disabled |
| `is_saved` | `paid_by IS NOT NULL` (ERD ext. §1) |
| `paid_by`, `payer` | Before a save `paid_by` is `null` and `payer` names the organizer (BILL-001.2); `payer.member` is the member id (**added**: the page needs it to know the viewer *is* the payer and to show the bank form) |
| `grand_total` | `max(0, bill_total + bill_shipping − bill_discount + bill_tip)` of the **stored** bill |
| `paid_so_far` | Σ `share` of rows with `status = paid`, **the payer's own row included** (the page shows it as "Paid so far"/"Collected"); `0` before a save |
| `still_to_collect` | `grand_total − paid_so_far`; before a save, the grand total |
| `people_paid` / `people_total` | Count of `paid` rows / number of people. Before a save `people_paid = 0` and `people_total` = size of the computed set (it includes the payer) |
| `people` | Sorted by `name` ascending (accent- and case-insensitive), then `person_key`, so the order does not change when a split is saved or marked. Saved: `share` is the stored amount. Unsaved: the live computation from the stored bill (all `0` for the zero default). `payment`, `status`, `paid_at` are `null` for a person with no row |
| `people[].person_key` | `member:<id>` / `response:<id>` / `name:<name>` (ERD ext. §2 rule 1) |

**Privacy (BILL-006).** The organizer and Admin get every row. Any other caller gets only their **own** row in `people` (the row whose `member` is the caller) but **all the aggregate figures** — so a debtor still reads "3 of 5 paid" and "Total to split" (SC-5). `payer` carries `has_bank` only; neither the account number, the bank nor the holder is in this response.

Errors: `401 UNAUTHENTICATED` no session (a guest token alone is not enough: `401`); `404 NOT_FOUND` an unknown meetup or one the caller has no part in. A Participant is defined in base §2.2 (organizer, a `responses` row of the caller, a payment of the caller, or the payer; Admin is a participant of every meetup). No `403` exists on this route.

## 3. How the shares are computed (the one place)

`internal/billing` has one pure function `Split(bill, mode, payer, people, typed) → shares`. It is the only implementation: the frontend's `splitBill` is deleted (§10). All arithmetic is integer, with `math/big` for the products (a `pool × weight` can pass 2⁶³).

Let `n` = number of people, `wᵢ` = ordered amount of person `i`, `W = Σ wᵢ`, `pool = max(0, bill_total − bill_discount + bill_tip)`, `grand = max(0, bill_total + bill_shipping − bill_discount + bill_tip)`.

| Mode | Raw share of person `i` (an exact fraction) |
|---|---|
| `by_order` | `pool × wᵢ ÷ W + bill_shipping ÷ n`. Needs `W > 0`: otherwise `422 split_mode NOT_ALLOWED_VALUE` |
| `equal` | `grand ÷ n` |
| `custom` | the typed amount; no rounding |

For `by_order` and `equal`:

1. Every **non-payer** share is `raw` rounded to the nearest 1 000, ties **up**, exactly: `1000 × ⌊(2·num + 1000·den) ÷ (2000·den)⌋` for `raw = num/den`.
2. Let `S` = Σ non-payer shares. **If `S > grand`** (rounding up many halves can overshoot: grand 2 000 over 4 people gives three others 1 000 each), repeat until `S ≤ grand`: among non-payers whose share is ≥ 1 000 pick the one with the largest `share − raw` (exact fraction comparison; a tie goes to the smaller `person_key`) and subtract 1 000. *This amends base §3.18 and the shipped `split.ts`, which clamped the payer at 0 and left the shares summing to more than the grand total.*
3. The payer's share = `grand − S` (≥ 0 by step 2, and **not** necessarily a multiple of 1 000).

Hence Σ shares = `grand` exactly in every mode (BILL-002 AC-9; SC-17). `custom` must sum to `grand` exactly or the save is `422 SHARES_MISMATCH`.

Required table-driven tests (they replace `test/split.test.ts` and `test/bill.test.ts`): SC-9 to SC-12, SC-17, SC-18 (payer ordered nothing, By order and Equal), the overshoot case above, `by_order` with all weights 0, a property test that Σ = grand over random bills for 1–30 people in each mode, and rounding ties (raw 500 → 1 000, raw 1 499 → 1 000, raw 1 500 → 2 000).

## 4. `POST /v1/meetups/{id}/split-previews` — live figures

Auth organizer or Admin (`401`, `404` not a Participant, `403` a Participant who is not the organizer). Body is the body of §5 **without** `confirm_paid_changes`. Nothing is written and no lock is taken.

```json
{ "grand_total": 470000, "assigned": 470000, "unassigned": 0,
  "payer": { "member": "m-2", "name": "Linh", "has_bank": true },
  "people": [ { "person_key": "member:m-3", "name": "Tuan", "member": "m-3", "ordered_amount": 90000,
    "share": 125000, "payment": "p-9", "status": "unpaid", "paid_at": null, "is_payer": false } ] }
```

Rulings against base §3.18:

- `payer` is returned (**added**): a draft payer other than the stored one changes which person is the payer row and the `has_bank` that governs the QR frame; the page must not guess it.
- The people are those of §3 for the **draft** payer, with `payment`/`status`/`paid_at` from storage; a draft payer with no row yet appears with `payment: null`.
- **`custom` with a sum different from the grand total is not an error here** (`unassigned` is exactly that difference, the page's "n left to give out"). A `shares` omitted entirely, or omitting a person, counts that person as `0`. A stranger in `shares` is `422 SHARES_MISMATCH`, a person twice `422 DUPLICATE`. In `by_order`/`equal` a sent `shares` is accepted and discarded (§2.5 of the base).
- `by_order` with `W = 0` answers `422 split_mode NOT_ALLOWED_VALUE`, as the save does. The page keeps its last good figures and shows nothing new; it does not call the preview while `has_orders` is `false`.
- A grand total of `0` is **not** refused (the save refuses it; the page needs the figures to show `0 ₫`).

Latency: the page calls the preview at most once per 250 ms of typing (debounced) and keeps showing the previous shares while a call is in flight, so the table never blanks. Two sums the page does itself, because they are arithmetic on what is typed and must not wait on the network: the grand total (`grandTotal` in `lib/split.ts`, kept) and, in `custom`, `grand − Σ typed` for "n left to give out".

## 5. `PUT /v1/meetups/{id}/bill` — save or update the split

Body, rulings and the transaction are base §3.18 with these changes.

| Field | Constraint (changed ones in bold) |
|---|---|
| `bill_total`, `bill_shipping`, `bill_discount`, `bill_tip` | integer, whole VND, `0 … 1 000 000 000 000` (**10¹² each**, ERD ext. §2 rule 8; a larger value is `422 OUT_OF_RANGE`, a float or a string `400 INVALID_TYPE`) |
| `split_mode`, `paid_by`, `shares`, `confirm_paid_changes` | as the base |

Order of checks (base §2.2): authenticate → decode → load meetup and authorise → validate → state → write.

**State rules (`409 STAGE_NOT_ALLOWED`)** — the base refused only `surveying`. Here a save needs `status ∈ {ordering, split, settled}`: a `surveying` or `locked` meetup has no orders yet. It also needs `has_orders` **or** at least one existing payment row; a meetup with neither answers `409 STAGE_NOT_ALLOWED` (message "Nobody has ordered yet, so there is nothing to split."). Saving does **not** require "Lock orders": the stored shares are a snapshot of the lines at the moment of the save, and the organizer presses "Update the split" to pick up a later change. (Reading the lines and the save take the meetup row lock, ERD ext. §3, so a save never sees half an order.)

**What "paid shares would change" means.** `PAID_SHARES_WOULD_CHANGE` (`409`) is returned, with `details[]` = one `{ "field": "<person_key>", "code": "PAID_SHARES_WOULD_CHANGE" }` per affected person and nothing stored, when `confirm_paid_changes` is not `true` and any of these is true: a row that is `paid` and is **not** the new payer's would get a different `amount`; the **previous** payer's row (paid at once) would become unpaid because `paid_by` changed. The payer's own share changing because others changed is never a reason — their row is paid by definition. With `confirm_paid_changes = true` the amounts are applied, paid marks and `paid_at` stay (rule 6 of the ERD ext.).

Transaction, after the checks (ERD ext. §3): lock the meetup `FOR UPDATE` → read the order weights → read the existing rows `FOR UPDATE` → compute (§3) → `meetups.SaveBill(tx, …)` (bill columns, mode, payer) → insert/update the rows → recount → `meetups.SetStage(tx, split|settled)` → check Σ shares = grand → commit.

Success `200` → the `GET bill` body (§2) of the stored state, `is_saved: true`, `stage` as just set. The page replaces its bill with it, so there is no second read.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session. A **guest token alone** is `403` (§11 rule 1) |
| `NOT_FOUND` / `PERMISSION_DENIED` | 404 / 403 | Not a Participant / a Participant who is not the organizer or Admin (BILL-003 AC-6; SC-23) |
| `VALIDATION_FAILED` | 422 | Money field `REQUIRED` / `OUT_OF_RANGE` / `INVALID_TYPE`; `split_mode` `NOT_ALLOWED_VALUE`; `paid_by` `REF_NOT_FOUND`; grand total `0` → `bill_total` `OUT_OF_RANGE` (SC-22); `by_order` with `W = 0` → `split_mode` `NOT_ALLOWED_VALUE`; `custom`: `shares` missing, a stranger, a missing person (`SHARES_MISMATCH`), a duplicate (`DUPLICATE`), more than 100 (`TOO_MANY`), a negative or fractional amount (`OUT_OF_RANGE`), a sum different from the grand total (`SHARES_MISMATCH`) |
| `CONFLICT` | 409 | `STAGE_NOT_ALLOWED` (above); `PAID_SHARES_WOULD_CHANGE` (above) |
| `INTERNAL` | 500 | Any failed statement or a failed sum check; the whole transaction is rolled back, nothing is half-saved (SC-24) |

Idempotent: the same body twice stores the same rows and the same paid marks.

## 6. `PATCH /v1/payments/{id}` — mark paid / unpaid

Auth organizer of the payment's meetup or Admin. Body `{ "status": "paid" | "unpaid" }`, required, nothing else (`400 UNKNOWN_FIELD`). Success `200` → `Payment` (base §2.7: `id`, `meetup`, `member`, `name`, `amount`, `status`, `paid_at`, `created_at`, `updated_at`).

Transaction (ERD ext. §3): lock the meetup `FOR UPDATE`, re-read the payment `FOR UPDATE`, set the row — `paid`: `status = 'paid'`, `paid_at = now()` **unless it is already paid** (repeating keeps the first time, SC-29); `unpaid`: `status = 'unpaid'`, `paid_at = NULL` — then recount and `meetups.SetStage`: every row paid → `settled`; a row unpaid while the stage is `settled` → `split` (SC-25, SC-26). The stage moves only when the meetup is in `split` or `settled`. Amount is never changed here.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session |
| `NOT_FOUND` | 404 | Unknown payment, or its meetup is not visible to the caller |
| `PERMISSION_DENIED` | 403 | A Participant who is not the organizer or Admin — including the debtor of that very row (SC-28) |
| `VALIDATION_FAILED` | 422 | `status` missing or not `paid`/`unpaid` (`REQUIRED`, `NOT_ALLOWED_VALUE`) |
| `CONFLICT` | 409 | `IS_PAYER` — the row is the payer's (`payments.member = meetups.paid_by`); it has no mark button (SC-27) |

**What the page does after it.** The answer is the one row; the page then reads `GET bill` again (one read, because `stage`, `people_paid`, `paid_so_far` and `still_to_collect` all move) and invalidates its cached `meetups` and `payments` collections so the meetup list, the journey bar and the sidebar bell follow.

## 7. `GET /v1/payments/{id}/qr` and the guest's share

Auth, request and the picture are base §3.18; rulings:

- **Who may read** — checked in this order: no identity → `401`; the payment's meetup is not visible to the caller → `404`; the caller is the organizer, Admin, or the debtor (`payments.member` = session member, or `payments.response` = the token's response) → allowed; any other participant → `403 PERMISSION_DENIED` (BILL-006 AC-1). A guest's token for another meetup is `403`.
- `409 IS_PAYER` for the payer's own row. The page therefore disables "Show QR" on that row (§10).
- The QR needs the stored share, so it exists only for a person with a payment row. The page disables "Show QR" on a row whose `payment` is `null` (before the first save) and after an edit it shows the QR of the **saved** amount, which is exactly BILL-005.2 and SC-35: a code that differs from what the debtor sees on their own page would be a wrong transfer.
- Payload: EMV/VietQR (NAPAS 247) as the shipped `lib/vietqr.ts` builds it — tag 00 `01`, tag 01 `12` when the amount is > 0 else `11` (a share of 0 gives a code with no amount), tag 38 → `A000000727` + `QRIBFTTA` with BIN `banks.bin` and account `members.account_no`, tag 53 `704`, tag 54 the amount, tag 58 `VN`, tag 62/08 the memo, CRC-16/CCITT-FALSE. Go port with the existing `vietqr.test.ts` vectors as its tests.
- Memo: `"<meetup name> <person name>"`, accents folded (`đ → d`), only letters, digits and spaces, **≤ 50 characters**: the person's name is kept whole and the meetup name is cut first (base §3.18). The shipped client cut at 25; the server rule replaces it so the person's name survives a long meetup name (SC-32).
- Image: `data:image/png;base64,…`, ≥ 400 px square with the 4-module quiet zone, error correction M. Suggested library `github.com/skip2/go-qrcode` (pure Go, MIT); any pure-Go encoder is acceptable. The payload is built in memory and **never** in a response field, a log line or an error message: the account number reaches a debtor only as pixels (BILL-006.2, SC-37).
- `caption` = `"<holder>, <bank name>"`. `has_bank` is false (and `image`, `caption` null) unless the payer has a bank, an account number and a holder (SC-33).
- The route is a read: no rate limit for a session or a guest token (base §2.6); the response is `Cache-Control: no-store`.

**Guest's "What you owe" (BILL-008).** `me.payment` of `GET /v1/invites/{code}` (base §3.10) is `{ id, amount, status, payer_name, has_bank }`, `null` when the guest has no row. The guest's row is the one with `response` = their response; a signed-in member opening an invite sees the row with `member` = themself, or with the `response` of their own answer. `payer_name` and `has_bank` come from the meetup's `paid_by`; no bank detail is returned there. The invite card then:

| State | What the page does |
|---|---|
| `me.payment` null | No "What you owe" card (SC-43) |
| `status = unpaid`, `has_bank = true` | Shows `amount` (`join-owed`), "Transfer this to <payer>, then tell them.", and calls `GET /v1/payments/{id}/qr` with `X-Guest-Token` (SC-41) |
| `status = unpaid`, `has_bank = false` | Shows the amount and the frame "<payer> has not added bank details yet. Ask them to." without calling the QR route (SC-44) |
| `status = paid` | "Paid. Thank you." and no QR call (SC-42) |

## 8. Generic `payments` routes (base §3.7)

Reads are unchanged: the organizer sees every row of their meetups, a Member only rows with `member` = themself (`GET /v1/payments/{id}` of another's row is `404`, which BILL-006 AC-1 allows as "not returned"), Admin with `scope=all`; a guest has none. `POST` and `DELETE` stay `403`. **Amendment:** an Admin `PUT /v1/payments/{id}` may change `status` and `name`; a `status` change is executed by the same function as §6 (so `paid_at` and the meetup stage stay consistent and `ck_payments_paid_at_matches_status` can never fire), `amount`/`paid_at` in the body are discarded as the base says (§2.5), `meetup`, `member` are not writable. An Admin's unpaid → paid on the payer's own row is refused `409 IS_PAYER` like §6.

## 9. Amendments to the base, in one list

| # | Base said | This story | Why |
|---|---|---|---|
| 1 | Each bill money field ≤ 9 007 199 254 740 991 | ≤ 10¹² each | The sum of four such fields passes 2⁵³; the browser would round the grand total |
| 2 | Payer's share = grand − others, "never below 0" | An overshoot of the others is first walked back in steps of 1 000 (§3 step 2) | The base formula can leave Σ shares > grand, breaking BILL-002 AC-9 |
| 3 | `STAGE_NOT_ALLOWED` only for `surveying` | Also `locked`, and a meetup with no order line and no payment row | A `locked` meetup has no orders; "Nobody has ordered yet" is the SRS's own sentence |
| 4 | `bill` shape | Adds `stage`, `has_orders`, `payer.member`; fixes the sort of `people` | The page needs them and would otherwise do a second read or guess |
| 5 | Preview "errors as the save" | A custom sum ≠ grand is not an error; `payer` is returned | `unassigned` is that difference; the draft payer drives the QR frame |
| 6 | `PATCH` answers `Payment` | Unchanged; the page re-reads `GET bill` | Keeps the base shape; one extra read of ≤ 100 rows |
| 7 | §3.11 `GET /v1/invites/{code}/calendar.ics` | **Withdrawn: no route is mounted.** "Add to my calendar" is built in the browser by the shipped `lib/ics.ts` | Every input is public on the invite page and on the meetup page (`chosen_slot`, café name and area, description); the generator is already written and tested (`ics.test.ts`: `DTSTART` = 15:00 GMT+7 as a UTC instant); the guest button and the organizer's button then call one function, so SC-40 ("the same file") holds by construction. A server copy would be a second implementation of the same file. |
| 8 | Admin `PUT` of payments "all except `amount`/`paid_at`" | `status`/`name` only, through the §6 function | A bare `status` write would leave `paid_at` and the stage wrong |
| 9 | Memo ≤ 50 | Kept; the shipped client's 25-character cut is dropped | One rule, on the server |

No error code, header, pagination rule or auth mechanism is added.

## 10. The frontend swap and what changes

There is **no mock module** in the UI PR: `/bill` and `JoinPay` read the shipped data layer (`useCollection`, `saveRecord`) and compute in the browser. That layer is evidence of what the screens render, not a contract; read and judged here. The shapes the components receive stay (`BillPerson`, `QrBox`'s label and missing state, `PayersTable`'s props) except where listed. `src/lib/split-the-bill.ts` is the API client (`getBill`, `previewSplit`, `saveSplit`, `markPayment`, `getQr`, a `useBill(meetupId)` hook with `refresh()`), written to the pattern of `drink-orders.ts`.

| UI as built | Real | Frontend change |
|---|---|---|
| `BillBody` reads `orders`, `menu_items`, `responses`, `payments`, `banks` and `members` collections | One `GET bill`; the organizer's draft comes from `split-previews`; `members` is still read for the "Who paid the venue" list | Drop the five collection reads; `BillBody` renders `bill.people`. A Member who is only a participant cannot read other people's orders, responses or payments (base §3.7), so the page must not rebuild the set itself |
| `buildPeople`, `stageAfter` (`lib/bill.ts`) | The server's people and stage | Delete both and their tests; keep `digits`. `BillPerson` becomes `{ id, name, member?, weight }` filled from `people[]` with `id = member ?? person_key` so `mark-paid-<id>` stays `mark-paid-m-3` for a member (SC-27) and `data-record` keeps working |
| `splitBill` (`lib/split.ts`) | §3 on the server | Delete `splitBill`, `Person`, `Split` and their tests; keep `grandTotal`, `SplitMode`, `Bill` |
| Save writes each payment, then the meetup | One `PUT bill` | `persist()` becomes one call with `confirm_paid_changes`. The existing dialog condition ("saved and someone other than the payer is marked") sends `true` after the user confirms; otherwise send `false`, and if the server answers `409 PAID_SHARES_WOULD_CHANGE` (somebody was marked meanwhile) open the same dialog and retry with `true`. Any other failure shows the `role="alert"` `saveFailed`. `403` → the "Only the organizer can change the bill." line |
| `mark` writes a payment, then the meetup | `PATCH` then `GET bill` | Call `markPayment(payment id, status)`; replace the bill with the re-read; on failure the same alert |
| QR payload built in the browser from the payer's `account_no` and `banks` | `GET /v1/payments/{id}/qr` returns a picture | `QrPanel` drops `bank`, `payloadFor` and `vietqr`; `QrBox` takes `src` (an `<img>` with the same `aria-label`, `data-testid="qr"`) instead of `payload`; the sentence "<name> pays <payer> <amount>" uses the stored `share`; the caption uses `caption`; the missing frame, `BankForm` for the viewer who is the payer (`payer.member === viewer`) and the "Add bank details on your account" link stay and key on `has_bank` |
| "Show QR" on every row, from the live split | The route needs a stored row and refuses the payer's own | Disable "Show QR" when `payment` is `null` and on the payer's row. After `BankForm` saves, refetch the QR |
| `JoinPay` finds its row among `payments`, `members` and `banks` collections | `me.payment` + the QR route with `X-Guest-Token` | `JoinPay` takes `me.payment` from the invite payload (the invite page's one read) and fetches the QR only for an unpaid row with `has_bank` |
| `JoinCalendar`/`MeetupDetail` build the file from `meetup`, `venue` | Same function, data from the invite payload (`meetup.chosen_slot`, `venue.name/area`, `description`) or the meetup record | None to `lib/ics.ts` (kept, with its test). Only the source of `meetup`/`venue` changes with the invite story |
| `lib/vietqr.ts`, `lib/qr.ts` and their tests | Go port | Delete after the swap when nothing else imports them (`vietQrPayload`, `qrMatrix` are used only by `QrPanel`, `QrBox`, `JoinExtras`); the vectors move to Go |
| Money inputs unbounded | ≤ 10¹² | `maxLength={13}` on the four money inputs; the digit filter is unchanged (SC-8) |
| A non-organizer sees every person | Only their own row (BILL-006) | The empty sentence "Nobody has ordered yet…" shows when `has_orders` is `false`, never because `people` is short; the rest of the page needs no change |
| Custom mode starts from the live split | Start from `people[].share` (the stored amounts when saved, the preview otherwise) | `chooseMode("custom")` seeds `custom` from the latest `people[].share` |
| Failed save partly written (payments, then meetup) | One transaction | The `persist()` comment about write order is deleted; SC-24 holds by construction |

## 11. Notes that bind both sides

1. **Identity on billing writes.** `X-Guest-Token`, when present, wins over the cookie (base §2.2), and a guest can never be the organizer. The billing client for `/bill` therefore **never sends `X-Guest-Token`**; only the invite page's QR call does.
2. **Time.** `paid_at` is an Instant written with `+07:00` (base §2.1); `Date` display uses the shipped Vietnam-time helpers.
3. **Money.** JSON integers, never floats; `formatPrice` on screen.
4. **No online payment.** Nothing in this story contacts a bank or a gateway; the QR is a picture of a payload built locally. No credentials, no `request_secret`.
5. **After launch.** The Google Calendar event and email invites stay in `<AfterLaunch>`; this story builds none of it.

## 12. Error catalog used (no new code)

| Code | HTTP | `details[].code` | Where |
|---|---|---|---|
| `MALFORMED_REQUEST` | 400 | `INVALID_TYPE`, `UNKNOWN_FIELD` | `PUT bill`, previews, `PATCH` |
| `UNAUTHENTICATED` | 401 | | no session on `bill`, previews, `PUT`, `PATCH`; no identity on the QR |
| `PERMISSION_DENIED` | 403 | | a Participant who is not the organizer/Admin on a write; another person's QR |
| `NOT_FOUND` | 404 | | unknown or invisible meetup or payment |
| `VALIDATION_FAILED` | 422 | `REQUIRED`, `INVALID_TYPE`, `OUT_OF_RANGE`, `NOT_ALLOWED_VALUE`, `REF_NOT_FOUND`, `SHARES_MISMATCH`, `DUPLICATE`, `TOO_MANY` | bill fields, mode, payer, shares, mark status |
| `CONFLICT` | 409 | `STAGE_NOT_ALLOWED`, `PAID_SHARES_WOULD_CHANGE`, `IS_PAYER` | save, mark, QR |
| `INTERNAL` | 500 | | any failed query or a failed sum check |

## 13. Traceability

| Requirement | Routes |
|---|---|
| BILL-001 enter the bill | `GET bill` §2 (figures, `has_orders`, `stage`), `GET /v1/meetups` (selector), `GET /v1/members` (payer list) |
| BILL-002 how to split | §3, `split-previews` §4, `PUT bill` §5 |
| BILL-003 save the split | `PUT bill` §5 |
| BILL-004 who pays what, mark paid | `GET bill`, `PATCH` §6 |
| BILL-005 transfer QR | `GET qr` §7 |
| BILL-006 who may read | `bill` privacy §2, §7 read rule, generic reads §8 |
| BILL-007 add to my calendar | none: `lib/ics.ts` (amendment 7) |
| BILL-008 your share on the invite page | `me.payment` and `GET qr` §7 |

| Story criterion | Where it is decided |
|---|---|
| SC-1, SC-15 | `has_orders` §2; `STAGE_NOT_ALLOWED` message §5 |
| SC-2, SC-3 (grand total) | `grandTotal` in the browser §4; `grand_total` §2 |
| SC-4, SC-23, SC-28 | §5, §6 `403`; the page's read-only state from `meetup.organizer` |
| SC-5, SC-6, SC-25, SC-26 | `people_paid`/`people_total`/`paid_so_far`/`still_to_collect` §2; stage rule §6 |
| SC-7, SC-8, SC-30 | frontend only (selector, digit filter, custom inputs) |
| SC-9 … SC-12, SC-17, SC-18 | §3 and its required tests |
| SC-13, SC-14 | `unassigned` §4 and the page's `grand − Σ typed` |
| SC-16 | "`shares` discarded outside `custom`" §4, §5 |
| SC-19 … SC-22 | §5 (stage, rows, payer paid, confirmation, grand total 0) |
| SC-24 | one transaction §5; `INTERNAL` rolls back |
| SC-27, SC-29 | `IS_PAYER`, `paid_at` §6 |
| SC-31 … SC-35 | §7 (amount, memo, `has_bank`, saved amount) |
| SC-36, SC-37 | §2 privacy, §7 read rule, §7 no text |
| SC-38 … SC-40 | amendment 7 (`lib/ics.ts`) |
| SC-41 … SC-44 | §7 guest table |
