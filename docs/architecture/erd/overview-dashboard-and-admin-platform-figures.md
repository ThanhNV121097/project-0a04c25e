# ERD — Overview dashboard and admin platform figures

Story: `docs/overview/stories/overview-dashboard-and-admin-platform-figures.md` · Requirements: OVER-001, OVER-002, OVER-003 · Extends the project ERD; restates no table.

## 1. Verdict: no schema change

**No new entity, column, constraint or index.** Every figure on `/` and `/admin` is a read over `meetups`, `responses`, `orders`, `payments` and `members`, computed at request time and never stored (project ERD §1: "computed by queries, never stored"). A stored figure would have to be rewritten by every guest answer, order, payment mark and Admin edit in the management area, and would drift from the records the data tables show (OVER-001 AC-9: a figure changed in the database must change on reload).

| Figure | Source columns | Existing object that serves it |
|---|---|---|
| Upcoming meetups, next meetup, in progress, stage counts | `meetups.organizer`, `date`, `status`, `chosen_slot`, `slots[1]`, `name` | `idx_meetups_organizer_date (organizer, date DESC, id)` |
| Answers in (answered, invited_n) | `meetups.invited`, count of `responses` per meetup | `idx_responses_meetup (meetup, position, id)` |
| Who is coming (going, not going, no answer) | `responses.rsvp` of the next meetup | `idx_responses_meetup` |
| Total to split, spending per month | `meetups.bill_total/bill_shipping/bill_discount/bill_tip`, `paid_by IS NOT NULL`, `date` | `idx_meetups_organizer_date` |
| Still to collect, Not paid yet | `payments.amount`, `payments.name`, `status = 'unpaid'` | `idx_payments_unpaid_meetup (meetup) WHERE status = 'unpaid'` |
| Venue name of the next meetup | `venues.name` | primary key |
| Platform totals: meetups, members, responses, orders | `count(*)` of each table | none needed (full count) |
| Active organizers, busiest organizers | `meetups.organizer` grouped, `members.name` | `idx_meetups_organizer_date` / full aggregate |
| Money split, collected %, outstanding | `meetups` bill columns, `payments.amount/status` | full aggregate |
| Meetups per month, per stage | `left(meetups.date, 7)`, `meetups.status` | full aggregate |

## 2. Definitions the queries fix (no schema effect)

| # | Definition | Why it is stated here |
|---|---|---|
| 1 | **Grand total** of a meetup = `GREATEST(0, bill_total + bill_shipping - bill_discount + bill_tip)`, the same expression as `services.md` §3.18, written once in a Go constant and reused by overview, admin and habits. | Three endpoints must agree to the dong. |
| 2 | **A saved split** = `meetups.paid_by IS NOT NULL`. A meetup in stage `split` or `settled` always has it (the bill save sets both); `bill_total` alone, typed by an Admin in the data tables, does not make a split. | The mock used `status IN ('split','settled') AND paid_by`; stage is implied by `paid_by`, and `paid_by` is the column `HAB` and `BILL` already test. |
| 3 | **Today** = the Vietnam day from `internal/bizclock`, passed to the query as `$2 text` (`YYYY-MM-DD`). `date >= $2` compares fixed-width text, which sorts as dates (project ERD §1). | A server in UTC would call 30/12 00:30 Vietnam time "29/12" (SC-10). |
| 4 | **Month** of a meetup = `left(date, 7)` (`2026-10`): the meetup's `date`, not `paid_at`, not `created_at` (SC-14). | `date` is Vietnam local text, so no zone can shift a meetup across a month end. |
| 5 | **invited_n** per meetup = `GREATEST(invited, count(responses))`, as `meetups` ERD §2 #6. | Same N as the meetups list. |
| 6 | **Time of the next meetup** = `chosen_slot[12:16]` when locked, else `slots[1]` (arrays are 1-based, stored ascending), else `"00:00"` when a meetup edited in the management area has no slot at all. | `slots` may be `{}` (project ERD §1 `NOT NULL DEFAULT '{}'`). See decision 4. |
| 7 | **Orders total** on `/admin` = `count(*)` of `orders` rows (order lines), not `sum(qty)`. | It equals the number of rows in the "Drink orders" data table the Admin opens from the same page. Cups are `habits`' figure. |
| 8 | **Active organizers** = `count(DISTINCT meetups.organizer)`: members who organise at least one meetup, an Admin included when they do. | The contract named the figure without a definition. |
| 9 | Ties: next meetup and in-progress order by `date`, then `COALESCE(chosen_slot, slots[1], '')`, then `id`. Busiest organizers by meetups desc, then `lower(members.name)`, then `members.id`. | Stable output, so a reload never reorders equal rows. |

## 3. Queries this story runs (all read-only)

Each endpoint runs its queries in **one** `BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY` transaction, so the four figures and the charts of one response describe the same instant (a payment marked between two statements cannot make "Not paid yet" disagree with "Total to split"). `$1` is the session's member id, never a request value.

### 3.1 Organizer overview (`GET /v1/overview`)

```sql
-- Q1: one narrow row per meetup the caller organises (bounded by one person's meetups)
SELECT m.id, m.name, m.status, m.date, m.chosen_slot, m.slots[1] AS first_slot,
       m.venue, m.invite_code, m.invited, (m.paid_by IS NOT NULL) AS has_split,
       GREATEST(0, m.bill_total + m.bill_shipping - m.bill_discount + m.bill_tip) AS grand_total,
       COALESCE(r.n, 0) AS responses, COALESCE(r.going, 0) AS going, COALESCE(r.not_going, 0) AS not_going
FROM meetups m
LEFT JOIN (SELECT meetup, count(*) AS n,
                  count(*) FILTER (WHERE rsvp = 'going')     AS going,
                  count(*) FILTER (WHERE rsvp = 'not_going') AS not_going
           FROM responses
           WHERE meetup IN (SELECT id FROM meetups WHERE organizer = $1)
           GROUP BY meetup) r ON r.meetup = m.id
WHERE m.organizer = $1;

-- Q2: the unpaid shares of those meetups
SELECT p.name, p.amount
FROM payments p JOIN meetups m ON m.id = p.meetup
WHERE m.organizer = $1 AND m.paid_by IS NOT NULL AND p.status = 'unpaid';

-- Q3: the next meetup's venue name (only when it has a venue)
SELECT name FROM venues WHERE id = $1;
```

The figures are folded **in Go** from Q1/Q2 by a pure function `figures(rows, unpaid, today, venueName)`: upcoming, answers, spending, in-progress and stage counts are rules over a set the caller owns (hundreds of rows at most, 1,000 at the NFR), and as a pure function each SC in the story is a table-driven unit test with no database. Q1 uses `idx_meetups_organizer_date` and `idx_responses_meetup`; Q2 uses `idx_payments_unpaid_meetup` joined by the meetup key. No N+1, no per-row query.

### 3.2 Platform overview (`GET /v1/admin/overview`)

Platform-wide, so everything is aggregated **in SQL** (the row set is unbounded):

```sql
SELECT (SELECT count(*) FROM meetups)   AS meetups,
       (SELECT count(*) FROM members)   AS members,
       (SELECT count(*) FROM responses) AS responses,
       (SELECT count(*) FROM orders)    AS orders,
       (SELECT count(DISTINCT organizer) FROM meetups) AS active_organizers,
       (SELECT COALESCE(sum(GREATEST(0, bill_total + bill_shipping - bill_discount + bill_tip)), 0)::bigint
          FROM meetups WHERE paid_by IS NOT NULL) AS money_split,
       (SELECT COALESCE(sum(amount), 0)::bigint FROM payments) AS payments_all,
       (SELECT COALESCE(sum(amount) FILTER (WHERE status = 'paid'), 0)::bigint FROM payments) AS payments_paid;

SELECT status, count(*) FROM meetups GROUP BY status;

SELECT left(date, 7) AS month, count(*) FROM meetups GROUP BY 1 ORDER BY 1 DESC LIMIT 12;   -- reversed to ascending in Go

SELECT m.organizer, mem.name, count(*) AS meetups
FROM meetups m JOIN members mem ON mem.id = m.organizer
GROUP BY m.organizer, mem.name
ORDER BY count(*) DESC, lower(mem.name), m.organizer LIMIT 5;
```

`sum(bigint)` is `numeric` in PostgreSQL, hence the `::bigint` casts (money is whole VND, far below 2^63). `collected_percent` and `outstanding` are derived in Go: `outstanding = payments_all - payments_paid`; percent as integer arithmetic `(200*paid + all) / (2*all)` (round half up, no float), `0` when `all = 0`. These are full scans of tables of ~10^3–10^4 rows on an admin-only page; at 1,000 meetups (≈ 6,000 payments, ≈ 6,000 responses) they are a few milliseconds each, inside the 1 s p95 target. An index on `meetups(date)` or `meetups(status)` was considered for the two group-bys and rejected: the group-bys read every row anyway, so an index would only add write cost.

## 4. Lifecycle and referential behaviour

Nothing is written. No transaction mutates, no row is locked beyond the snapshot. A member deleted by the Admin disappears from the figures only after `RESTRICT` allows it (a member who organises a meetup cannot be deleted), so `busiest_organizers` always joins to an existing member.

## 5. Migration plan

| Item | Forward | Backward | Safe on a populated table |
|---|---|---|---|
| Schema | **None.** | Not applicable | Yes: nothing runs |
| Code | Two read handlers registered under `/v1/overview` and `/v1/admin/overview`; one package `internal/overview` with the pure `figures` function and the admin queries. | Unregister the routes; the frontend's data layer then has nothing to call, so revert the frontend swap together with it. | Yes. No row is read for update or rewritten. |

No `CREATE INDEX`, no backfill, no lock.

## 6. Decisions

| # | Decision | Rejected alternative | Cost |
|---|---|---|---|
| 1 | No stored figure, no new index. | A materialised `meetup_stats` table: rewritten by five other stories' writes and stale after any Admin edit (breaks OVER-001 AC-9). | Two queries per organizer page load, a handful of aggregates per admin page load. |
| 2 | Organizer figures folded in Go over one narrow row set; admin figures aggregated in SQL. | Everything in SQL for the organizer too: eight queries each re-deriving "upcoming", "unsettled" and N, which the story's SC table then has to test through a database. | The caller's rows are read into memory (≤ 1,000 narrow rows). |
| 3 | One `REPEATABLE READ READ ONLY` transaction per request. | Autocommit statements: a figure and its sub-line could disagree within one response. | One extra round trip for `BEGIN`/`COMMIT`; no locks. |
| 4 | `time` of a meetup with no slot at all is `"00:00"`. | `null`: forces a second copy line in `content.json` ("on 30/12/2026, time not set") for a state the app cannot create (every app-made meetup has ≥ 1 slot, MEET-001); only an Admin edit in the data tables can produce it. | Such a meetup reads "at 00:00". |
| 5 | `orders` on `/admin` counts lines. | `sum(qty)`: disagrees with the row count of the "Drink orders" table linked from the same page. | Cups are not on this page. |
