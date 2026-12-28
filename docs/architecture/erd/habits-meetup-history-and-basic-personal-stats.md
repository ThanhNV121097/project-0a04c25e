# ERD — Habits: meetup history and basic personal stats

Story: `docs/habits/stories/habits-meetup-history-and-basic-personal-stats.md` · Requirements: HAB-001 … HAB-004 · Extends the project ERD; restates no table.

## 1. Verdict: no schema change

**No new entity, column, constraint or index, and no migration.** Every figure, chart and history row on `/habits` is a read over `meetups`, `responses`, `orders`, `payments`, `menu_items`, `venues` and `members`, computed at request time and never stored (project ERD §1: habits are "computed by queries, never stored"). A stored figure would have to be rewritten by every guest answer, order, payment mark and Admin edit made by other stories, and would drift from the records the data tables show.

| Figure | Source columns | Existing object that serves it |
|---|---|---|
| The caller's meetups ("scope") | `meetups.organizer`; `responses.member` → `responses.meetup` | `idx_meetups_organizer_date (organizer, date DESC, id)`, `idx_responses_member` |
| Meetups together | `meetups.status IN ('split','settled')` | scope rows |
| Usual start | `meetups.chosen_slot` (characters 12–13 = hour) | scope rows |
| Favourite café, "Where you go" | `meetups.venue`, `venues.name` | scope rows, `venues` PK |
| Free hours | `responses.free_slots` (`unnest`), hour = characters 12–13 of each slot, over the scope's responses | `idx_responses_meetup (meetup, position, id)` |
| Most ordered, "What you order most" | `orders.item`, `orders.qty`, `menu_items.name` | `idx_orders_meetup`, `menu_items` PK |
| Times paid | `meetups.paid_by` | `idx_meetups_paid_by` (partial) |
| Still owes | `payments.amount`, `payments.status = 'unpaid'`, `payments.member`/`name`, `meetups.organizer` or `meetups.paid_by` = caller | `idx_payments_unpaid_meetup (meetup) WHERE status = 'unpaid'`, `idx_meetups_organizer_date`, `idx_meetups_paid_by` |
| History rows | `meetups.id/date/name/status/venue/paid_by/bill_*`, `venues.name`, `members.name` | scope rows, PKs |

`code/backend/migrations/` is untouched by this story.

## 2. Definitions the queries fix (no schema effect)

| # | Definition | Why it is stated here |
|---|---|---|
| 1 | **Scope** = `SELECT id FROM meetups WHERE organizer = $1 UNION SELECT meetup FROM responses WHERE member = $1`, `$1` = the session's member id. It is the only way any row is chosen. No request value (id, member, organizer) ever enters it. | SC-7, SC-25: A's figures and history never contain B's meetups. `UNION` removes the duplicate when the caller organises a meetup and also answered it. |
| 2 | An **Admin** has the same scope as an Organizer (their own meetups and answers). Base `services.md` §2.2 says an Admin counts as a participant of *every* meetup; **habits is the exception**, because the story says "an Admin sees the same for their own participation" and platform figures belong to `overview`. | Without this, an Admin's "Meetups together" would be the whole platform. |
| 3 | **Grand total** of a meetup = `GREATEST(0, bill_total + bill_shipping - bill_discount + bill_tip)`, the same expression as `services.md` §3.18, reused (not re-typed) from the Go constant the billing and overview stories share. If it is not yet in `main` when this lands, add it to `internal/meetups` as an exported constant and import it from the others. | History "Total", billing and overview must agree to the dong (SC-19). |
| 4 | **A saved split** = `meetups.paid_by IS NOT NULL` (overview ERD §2 #2). The history `total` is the grand total of a saved split and NULL otherwise ("—", SC-20); a bill typed by an Admin without a payer is not a split. | One definition of "has a bill" across history, overview and admin. |
| 5 | **Hour** of a `LocalDateTime` text = `substr(value, 12, 2)::int` (`2026-12-30T00:30` → 0, SC-10). Only values matching `^\d{4}-\d{2}-\d{2}T([01]\d\|2[0-3]):\d{2}$` are counted: `responses.free_slots` has no format `CHECK` (only `chosen_slot` has one), and an Admin edit in the management area can store a malformed slot, which must be skipped and never fail the whole page. No `timestamptz` cast, no `AT TIME ZONE`, no server or browser zone is involved. | HAB-002 AC-3, "never converted through a zone". |
| 6 | **Free hours** `h` = (number of `free_slots` entries of the scope's responses in hour `h`) + (number of scope meetups whose `chosen_slot` is in hour `h`). A person who ticked two slots in the same hour on different days counts twice: the unit is a ticked slot, as the page's line says ("each bar counts the hours people said they were free"). The meetup's own chosen hour counts once per meetup (SC-8, SC-9). | The chart's explanatory line. |
| 7 | **Drink count** = `sum(orders.qty)` per `orders.item` over **every** order line of the scope's meetups (the group's lines, not only the caller's own; HAB §7 open question, default decided in the SRS). Grouped by `menu_items.id`: the same drink name at two cafés is two products with two prices and stays two rows. Cups, not lines (the admin figure counts lines, overview ERD §2 #7). | SC-4, SC-13: "7 orders" = 7 cups. |
| 8 | **Visits** to a café = number of scope meetups whose `venue` is that café (`venue IS NOT NULL`, any stage: a meetup has a venue from the lock onward). | SC-3, SC-11. |
| 9 | **Times paid** of a member = number of scope meetups with `paid_by` = that member. **Still owes** of a person = Σ `payments.amount` of their `unpaid` rows in meetups the **caller organised or paid for** (`organizer = $1 OR paid_by = $1`) — a different scope from #1 on purpose: a meetup the caller merely answered is the organizer's business, not a debt owed to the caller (SC-16). | HAB-003. |
| 10 | **Person identity** in the payers table = `payments.member` / `meetups.paid_by` when set, else the payment's `name` (lower-cased for grouping). The displayed name is `members.name` for a member, the stored `payments.name` for a name-only line. | "by member, else name" (`services.md` §3.19). A deleted member's share (`SET NULL`) keeps its name and groups by name. |
| 11 | **Ties** are broken the same way everywhere, in Go (so they do not depend on the database collation): higher count first, then `strings.ToLower(name)` ascending, then exact name, then id. For "Usual start" the earlier hour wins. | The story's stable-results assumption. |
| 12 | **Newest first** = `date DESC`, then `id ASC`. `date` is the meetup's day, not its time; two meetups on one day order by id, which is stable and is what the mock does. | SC-18. |
| 13 | **Sorting `total`**: a NULL total sorts as the lowest value (ascending: NULLs first; descending: NULLs last), explicit `NULLS FIRST` / `NULLS LAST` because PostgreSQL's defaults are the opposite. A saved split's total is always ≥ 1 (the save refuses a zero grand total), so NULL < every real total. | Matches the mock and makes "highest total first" put real bills on top. |

## 3. Queries this story runs (all read-only)

Each endpoint runs its statements in **one** `BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY` transaction, so the figures, charts and tables of one response describe one instant. `$1` is the session member's id and is the only identity input. Column and `ORDER BY` names come only from a Go registry; every value is a `$n` parameter.

### 3.1 Stats (`GET /v1/habits/stats`)

```sql
-- Q1: one narrow row per scope meetup (≤ hundreds; the NFR is 500). Folded in Go into
--     meetups_together, usual_start_hour, favourite_venue, venues[], times_paid per member.
SELECT m.id, m.status, m.venue, v.name AS venue_name, m.chosen_slot, m.paid_by
FROM meetups m
LEFT JOIN venues v ON v.id = m.venue
WHERE m.id IN (SELECT id FROM meetups WHERE organizer = $1
               UNION SELECT meetup FROM responses WHERE member = $1);

-- Q2: free hours of the scope's responses (≤ 24 rows)
SELECT substr(f.slot, 12, 2)::int AS hour, count(*) AS n
FROM responses r
CROSS JOIN LATERAL unnest(r.free_slots) AS f(slot)
WHERE r.meetup IN (SELECT id FROM meetups WHERE organizer = $1
                   UNION SELECT meetup FROM responses WHERE member = $1)
  AND f.slot ~ '^\d{4}-\d{2}-\d{2}T([01]\d|2[0-3]):\d{2}$'
GROUP BY 1;
-- The chosen_slot hours of Q1 are added to these counts in Go.

-- Q3: cups per drink (rows = distinct drinks ordered in the scope)
SELECT o.item, mi.name, sum(o.qty)::bigint AS orders
FROM orders o
JOIN menu_items mi ON mi.id = o.item
WHERE o.meetup IN (SELECT id FROM meetups WHERE organizer = $1
                   UNION SELECT meetup FROM responses WHERE member = $1)
GROUP BY o.item, mi.name;

-- Q4: unpaid shares of the meetups the caller organised or paid for, one row per person
SELECT p.member, COALESCE(mem.name, min(p.name)) AS name, min(p.name) AS line_name,
       sum(p.amount)::bigint AS owes
FROM payments p
JOIN meetups m ON m.id = p.meetup
LEFT JOIN members mem ON mem.id = p.member
WHERE p.status = 'unpaid' AND (m.organizer = $1 OR m.paid_by = $1)
GROUP BY p.member, mem.name, CASE WHEN p.member IS NULL THEN lower(p.name) END;

-- Q5: names of the members who paid a venue (Q1's paid_by values)
SELECT id, name FROM members WHERE id = ANY($2);
```

The pure function `fold(meetups, hours, drinks, debts, payers)` in `internal/habits` produces the response of `services/habits-…md` §3: every rule of §2 above is a table-driven unit test with no database. `sum(bigint)` and `sum(integer)` are `numeric`/`bigint` in PostgreSQL, hence the `::bigint` casts; money is whole VND, far below 2⁶³. Q1 uses `idx_meetups_organizer_date` and `idx_responses_member`; Q2/Q3 use `idx_responses_meetup` / `idx_orders_meetup` after the scope; Q4 uses `idx_payments_unpaid_meetup` joined to `idx_meetups_organizer_date` / `idx_meetups_paid_by`. No per-row query, no N+1.

### 3.2 History (`GET /v1/habits/history`)

```sql
-- H1: the real total of the caller's meetups (also answers a page past the end)
SELECT count(*) FROM meetups m
WHERE m.id IN (SELECT id FROM meetups WHERE organizer = $1
               UNION SELECT meetup FROM responses WHERE member = $1);

-- H2: one page. {order} is one of the three registry strings below; $2 = limit, $3 = offset
SELECT m.id, m.date, m.name, v.name AS venue_name, pm.name AS paid_by_name,
       CASE WHEN m.paid_by IS NOT NULL
            THEN GREATEST(0, m.bill_total + m.bill_shipping - m.bill_discount + m.bill_tip) END AS total,
       m.status
FROM meetups m
LEFT JOIN venues  v  ON v.id  = m.venue
LEFT JOIN members pm ON pm.id = m.paid_by
WHERE m.id IN (SELECT id FROM meetups WHERE organizer = $1
               UNION SELECT meetup FROM responses WHERE member = $1)
ORDER BY {order}
LIMIT $2 OFFSET $3;
```

| `sort` | `{order}` (dir = `ASC`/`DESC` from the leading `-`) |
|---|---|
| `date` | `m.date {dir}, m.id ASC` |
| `name` | `lower(m.name) {dir}, m.id ASC` |
| `total` | `total {dir} NULLS {FIRST if ASC, LAST if DESC}, m.id ASC` |

`OFFSET = (page − 1) × limit`, computed in Go as int64 after `page` was bounded (see the service file §4). The scope subselect is a few hundred rows at most; the sorts run in memory over that set, so no index on `date`, `name` or the total expression is added (an index on an expression of four columns would add write cost to every bill save for a page that reads one person's rows).

## 4. Lifecycle and referential behaviour

Nothing is written; no row is locked beyond the snapshot. `venue`, `paid_by` and `organizer` are `RESTRICT` foreign keys, so a history row's café and payer names always resolve (the `LEFT JOIN`s only cover the NULL "not locked yet" and "no split yet" states). A deleted member's responses, orders and payments survive as named rows (`SET NULL`): they still count in drinks, free hours and debts, grouped by name. A deleted meetup (Admin only) cascades away and drops out of every figure on the next request.

## 5. Migration plan

| Item | Forward | Backward | Safe on a populated table |
|---|---|---|---|
| Schema | **None.** | Not applicable | Yes: nothing runs |
| Code | Add `internal/habits` (pure `fold`, the two read handlers, the sort registry) and mount `GET /v1/habits/stats` and `GET /v1/habits/history` in `main`. | Unmount the two routes; the frontend must be reverted with them (its hooks would otherwise call a missing route and draw "—"). | Yes: read-only, no row is read for update or rewritten |
| Frontend | In `lib/habits.ts` replace the two mock calls with `fetch`; delete `lib/mock/habits-meetup-history-and-basic-personal-stats.ts` (details in the service file §7). | Restore the mock module and the two imports (git revert of the swap PR). | Yes |

No `CREATE INDEX`, no backfill, no lock. Deploy order: backend first (new routes nobody calls), then the frontend swap; neither breaks the other.

## 6. Decisions

| # | Decision | Rejected alternative | Cost |
|---|---|---|---|
| 1 | No stored figure, no new table, no new index. | A `member_habits` table refreshed on every write: five other stories would have to maintain it, and an Admin edit in the management area would leave it stale. | Five aggregate statements and two for the history, each over one person's rows. |
| 2 | Meetup facts (stage, café, chosen hour, payer) are read as narrow rows and folded in Go; free hours, drinks and debts are grouped in SQL. | Everything in SQL: eight near-identical `GROUP BY ... ORDER BY ... LIMIT` statements that each re-derive the scope and cannot break ties independent of the database collation. | The caller's meetup rows are held in memory (≤ 500 narrow rows at the NFR). |
| 3 | One `REPEATABLE READ READ ONLY` transaction per request. | Autocommit statements: a payment marked between two statements could make "Still owes" disagree with "Times paid". | One extra round trip for `BEGIN`/`COMMIT`; no locks. |
| 4 | Hours are `substr` of the stored Vietnam-local text, malformed values skipped. | `::timestamp`/`::timestamptz` casts with a zone: a malformed slot would fail the whole page, and a zone mistake is exactly the shift HAB-002 AC-3 forbids. | A slot that does not match the pattern is silently not counted (it can only come from an Admin edit). |
| 5 | Drinks are grouped by menu item id and counted in cups. | Grouping by name (merges two cafés' same-named drinks with different prices) or counting lines (a 3-cup line would count once). | The same name can appear twice when two cafés both serve it. |
| 6 | A NULL history total sorts as the lowest value. | NULLs last in both directions: sorting "total, highest first" would still be right, but "lowest first" would hide the bill-less meetups at the end of 11 rows. | Explicit `NULLS FIRST/LAST` in the registry. |
