# ERD extension — Split the bill: payments, transfer QR and mark who has paid

Story: `billing` · Requirements BILL-001 … BILL-008 · UI PR #27. Extends the project ERD (`_base.md`); restates no table.

## 1. What this story adds to the schema

`meetups` (bill columns, `split_mode`, `paid_by`, `status`) and `payments` (`amount`, `status`, `paid_at`, the `member`/`response` owners, the two partial unique keys, the `paid_at` ⇔ `status` check) already carry everything the story stores (project ERD §3.6, §3.9). The only change is **one index**:

| Name | Table | Columns | Type | Query it serves |
|---|---|---|---|---|
| `idx_payments_meetup` | `payments` | `(meetup, position, id)` | btree | Every billing read and write starts with "all payment rows of this meetup": `GET /v1/meetups/{id}/bill`, the save's `SELECT … FOR UPDATE`, the paid/total recount after "Mark paid", and the `ON DELETE CASCADE` of `fk_payments_meetup`. |

**Why it is needed (a gap in project ERD §3.9).** §3.9 says `uq_payments_meetup_member` serves "BILL-004 table by meetup (the leading column)". It cannot: both unique keys are *partial* (`WHERE member IS NOT NULL`, `WHERE response IS NOT NULL`), and PostgreSQL uses a partial index only when the query's predicate implies the index's. `WHERE meetup = $1` implies neither, and it must also return guest rows and name-only rows. `idx_payments_unpaid_meetup` is partial too (`status = 'unpaid'`). `payments.meetup` is the only foreign key of its table with no usable index — `responses` and `orders` both have `idx_*_meetup`. Without it every bill read is a sequential scan of all payments.

| Need | Where it already lives |
|---|---|
| The bill's four figures, mode, payer | `meetups.bill_total/_shipping/_discount/_tip`, `split_mode`, `paid_by` (`ck_meetups_bill_nonneg`, `ck_meetups_split_mode`, `fk_meetups_paid_by`) |
| "Is a split saved" | `meetups.paid_by IS NOT NULL` (the same definition the overview story fixed; no extra flag) |
| One share per person, the guest's share by token | `payments.member` / `payments.response`, `uq_payments_meetup_member`, `uq_payments_meetup_response` |
| Paid mark and time | `payments.status`, `payments.paid_at`, `ck_payments_paid_at_matches_status` |
| Who is the payer's own row | derived: `payments.member = meetups.paid_by` — no `is_payer` column (it would have to change in the same transaction as `paid_by`, with nothing to stop it drifting) |
| Payer's bank | `members.bank_bin → banks.id`, `banks.bin`, `members.account_no`, `members.account_name` (project ERD §3.1–3.2) |

**Rejected alternatives**

- *A `payments.is_payer` column or a `payer_payment` column on `meetups`*: derivable from `paid_by`; a stored copy can disagree with it.
- *A unique index `(meetup, name) WHERE member IS NULL AND response IS NULL`* for name-only rows: it would make the migration fail on boot if any dirty demo data holds two such rows, for rows that only imported or seeded data can create (every row written by the app has a member or a response). Name-only rows are matched in the save transaction under the meetup lock instead (§3).
- *A `shares` table or a JSON column of the draft split*: the draft is never stored (the preview computes it, nothing is written), and the saved split is the `payments` rows.
- *A column for the stored QR or its payload*: the QR is built on request from the payer's bank and the stored share (project ERD §1); a stored copy would hold the payer's account number in a second place.
- *Storing the grand total*: it is `GREATEST(0, bill_total + bill_shipping − bill_discount + bill_tip)` everywhere (overview ERD ext. §2 rule 1); the billing package owns the one Go constant.

## 2. Rules the application adds (no schema effect)

| # | Rule | Where enforced |
|---|---|---|
| 1 | **A person's key** (`person_key`) is `member:<id>` when the row has a member; else `response:<id>` — except that a response whose `member` is set resolves to `member:<that id>`, so one human is never two people; else `name:<name>`. The same function (`orders.PersonKey`) keys `order-summary.by_person`, the split's people and payment rows | `internal/orders` exports it; `internal/billing` calls it |
| 2 | **The people of a split** = every person with an order line, plus every person already holding a payment row of the meetup, plus the payer (BILL-002.4). The set never shrinks: someone whose lines were all deleted but who holds a row stays, with weight 0 | `internal/billing` |
| 3 | A person's **weight** = Σ `orders.amount` of their lines (the snapshots), never re-priced from today's menu | `internal/billing` |
| 4 | Shares are computed only on the server, by one pure function with integer (`math/big`) arithmetic; the algorithm is in services ext. §3 | `internal/billing` |
| 5 | Every saved share is a whole VND ≥ 0 (`ck_payments_amount_nonneg`); Σ shares of the meetup = grand total **exactly**, checked in the save transaction before commit (a mismatch rolls back and is a 500, because the algorithm cannot produce it) | `internal/billing` |
| 6 | The payer's row is `paid` with `paid_at = now()` when it is created or when `paid_by` changes to that person; every other new row is `unpaid`, `paid_at NULL`. An existing row keeps its status and `paid_at` on re-save, except the previous payer's row, which becomes `unpaid` (`paid_at` NULL) | `internal/billing` |
| 7 | `meetups.status` after a save or a mark: `settled` when every payment row is `paid`, else `split` — and only for a meetup already in `ordering`, `split` or `settled`. Other writers never move it into or out of these two values | `internal/billing` through `meetups.SetStage` |
| 8 | Money in the four bill columns is capped at 1 000 000 000 000 (10¹²) each, so the grand total (≤ 4·10¹²) stays an exactly representable JSON number in the browser; the table's `bigint` allows more, the handler does not | `internal/billing` validator |
| 9 | `payments.name` is copied from the person (the member's name, the response's name, or the order line's name) at the first save and **not** rewritten on later saves | `internal/billing` |
| 10 | Bank details are read by `members.BankOf(ctx, memberID)` — an exported function returning `{bin, account_no, holder, bank_name}` for the QR builder only; the billing package never selects from `members` or `banks` itself | `internal/members` (table owner) |

## 3. Transactions and concurrency

| Writer | Lock | Why |
|---|---|---|
| `PUT /v1/meetups/{id}/bill` | `SELECT … FROM meetups WHERE id = $1 FOR UPDATE`, then `SELECT … FROM payments WHERE meetup = $1 ORDER BY position, id FOR UPDATE` | The save reads the order lines and the existing rows and writes the same rows. `FOR UPDATE` conflicts with the drinks story's `FOR NO KEY UPDATE`, so an order write and a save queue and never interleave: the shares are computed from a stable set of lines. |
| `PATCH /v1/payments/{id}` | find the payment's `meetup` (no lock), `… FROM meetups WHERE id = $1 FOR UPDATE`, then re-read the payment `FOR UPDATE` | Marking recounts `paid`/`total` and may move the stage; it must not interleave with a save. Lock order is always **meetup, then its payments**, so two writers cannot deadlock. |
| Preview, `GET bill`, `GET qr` | none (a read of committed rows) | They write nothing; a preview that races a save simply shows one or the other. |

Matching rows to people in the save: existing rows are read once and indexed by `person_key` in Go; a person with a row is `UPDATE`d by `id`, one without is `INSERT`ed. There is no `ON CONFLICT`: the meetup lock already excludes a concurrent writer, and the two partial unique keys remain the backstop (a violation would be mapped to 409 `CONFLICT` by `apikit.Classify`). Two name-only rows with the same name in one meetup (possible only in imported data) collapse to one person: the first by `(position, id)` is that person's row, the others are left untouched and are not counted.

The save is one transaction: bill columns + mode + payer + stage on `meetups` (through `internal/meetups`' exported functions, which take the open `tx`), then the payment rows, then the sum check, then commit. A failure at any point rolls back everything: **no partial split is ever visible** (SC-24).

## 4. Queries this story runs

| # | Query | Index | Notes |
|---|---|---|---|
| 1 | `SELECT … FROM payments WHERE meetup = $1 ORDER BY position, id [FOR UPDATE]` | `idx_payments_meetup` (new) | `GET bill`, the save, the recount after a mark |
| 2 | Order weights: the fold of `orders` by `PersonKey` for one meetup, `SELECT member, response, name, amount FROM orders WHERE meetup = $1` plus a left join of `responses.member` for rule 1 | `idx_orders_meetup`, PK of `responses` | One result set; folded in Go (the same fold `order-summary` uses) |
| 3 | The payer's bank: `SELECT m.name, m.account_no, m.account_name, b.name, b.bin FROM members m LEFT JOIN banks b ON b.id = m.bank_bin WHERE m.id = $1` | PK of `members`, PK of `banks` | One row; `has_bank` = bin, account number and holder all non-empty |
| 4 | Payment by id with its meetup's organizer and payer: `SELECT p.*, mt.organizer, mt.paid_by, mt.name FROM payments p JOIN meetups mt ON mt.id = p.meetup WHERE p.id = $1` | PK of `payments`, PK of `meetups` | Authorisation of `PATCH` and `GET qr` |
| 5 | The caller's right to read a meetup's bill: `EXISTS` of organizer, a `responses` row with `member = $me`, a `payments` row with `member = $me`, or `paid_by = $me` | PK of `meetups`, `idx_responses_meetup`, `idx_payments_member` | One query, returns the role |
| 6 | Guest's own row for `me.payment` (invite story): `WHERE meetup = $1 AND response = $2` | `uq_payments_meetup_response` (the query repeats its predicate, so the partial index applies) | Written in the invite package, listed because the share is this story's |
| 7 | Stage recount: `SELECT count(*) FILTER (WHERE status = 'paid'), count(*) FROM payments WHERE meetup = $1` | `idx_payments_meetup` | Inside the lock, on ≤ 100 rows |

Volume: ≤ 100 rows per meetup (`shares` ≤ 100), ≤ 50 lines per person; 20 people save in well under 2 s (≈ 25 statements, no per-person query beyond the insert/update).

## 5. Migration plan

| # | Migration | Forward | Backward | Safe on a populated table? |
|---|---|---|---|---|
| 1 | `20261228000500_payments_meetup_index` | `CREATE INDEX IF NOT EXISTS idx_payments_meetup ON payments (meetup, position, id);` | `DROP INDEX IF EXISTS idx_payments_meetup;` | Yes. It only adds an index; no row or column changes. A plain `CREATE INDEX` takes a short write lock on `payments`, which is acceptable: the table holds at most a few thousand rows, and a payments write during the build waits milliseconds. `CONCURRENTLY` is not used: the table is small, and the data story's own plain `CREATE INDEX` migrations set the convention. The down loses only speed. |

The file is numbered after the data story's `…000200` (tables) and `…000400` (`seed_runs`) so it applies after the table exists on every database, including one that has not run the earlier migrations yet. Behaviour switches in the backend PR (code, no data): the `payments` registry entry stops allowing the data story's interim anonymous generic writes and routes Admin `PUT` of `status` through `billing.SetStatus` (services ext. §8); nothing is rewritten.

## 6. Data ownership and retention

- `internal/billing` writes `payments` only; `meetups`' bill columns, `paid_by`, `split_mode` and `status` are written through `meetups.SaveBill(tx, …)` and `meetups.SetStage(tx, …)` (table owner rule, same as drinks' `PromoteToOrdering`).
- Payments are kept until the Admin deletes the meetup (cascade) or the member (the row stays on its `name`, `SET NULL`). The app never deletes a payment; "Mark unpaid" clears `paid_at`.
- Bank numbers are never copied into payments, the QR is never stored, and the QR picture is not logged.

## 7. Decisions

| # | Decision | Rejected alternative | Why |
|---|---|---|---|
| 1 | Add `idx_payments_meetup`, nothing else | No migration (as drinks) | The only route from a meetup to its payments is a scan without it; the project ERD's claim that a partial unique key serves it is wrong |
| 2 | `is_saved` = `paid_by IS NOT NULL`, the payer is the row whose `member = paid_by` | Extra flag or column | Two sources of truth that a transaction would have to keep equal |
| 3 | Match name-only rows in Go under the meetup lock; no unique index on `(meetup, name)` | A third partial unique index | A migration that can fail on boot for rows the app never creates |
| 4 | Bill money fields ≤ 10¹² each | The base contract's 9 007 199 254 740 991 each | Four such fields sum past 2⁵³, and the browser would round the grand total |
| 5 | Re-save never rewrites `payments.name` | Refresh the name each save | A renamed member would silently change a settled bill's row text |
