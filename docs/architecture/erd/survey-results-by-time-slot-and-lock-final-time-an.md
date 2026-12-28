# ERD extension — Survey results by time slot and lock final time and venue

Story: `survey` · Requirements SURV-006, SURV-007 · UI PR #23. Extends the project ERD (`_base.md`); restates no table.

## 1. Verdict: no schema change

Everything this story reads or writes already has a column, a constraint and an index in the project ERD. Nothing is added, altered or dropped, so there is **no migration** for this story.

| Need | Where it already lives | Used by |
|---|---|---|
| Proposed slots, proposed cafés | `meetups.slots text[]`, `meetups.venue_options text[]` (empty = every venue) | Lock validation (`NOT_IN_SET`) |
| The lock's three values | `meetups.chosen_slot`, `meetups.venue` (FK `fk_meetups_venue`, RESTRICT), `meetups.date` (`ck_meetups_chosen_slot_format`, `ck_meetups_date_format`) | `POST /v1/meetups/{id}/lock` |
| Stage | `meetups.status` (`ck_meetups_status`) | `surveying → locked`; a re-lock keeps `locked` / `ordering` |
| Orders-locked flag | `meetups.orders_locked boolean` (written by the `drinks` story) | Refuse a re-lock with `ORDERS_LOCKED` (409). Until `drinks` lands the column is `false` for every row, so nothing is refused |
| Invited count | `meetups.invited` | `invited_n = max(invited, responses)` |
| Answers | `responses` (`rsvp`, `free_slots`, `area`, `budget`, `favourites`, `allergies`, `name`) | Aggregate |
| "Voting closed after lock" | `meetups.chosen_slot IS NOT NULL` | `SLOTS_CLOSED` in the invite story's `PUT /v1/responses/{id}`; no new flag |

**Rejected alternatives**

- *A `meetup_locks` history table* (the plan item's "re-lock is recorded"): the SRS (SURV-007.4) and the story's "Assumptions decided here" say nothing is recorded or shown, and the design has no control for it. A table nobody reads is carrying cost. If history is wanted later it is an additive table.
- *Storing the aggregate* (a `survey_results` table or cached columns): the figures must equal the stored responses at read time (SC-18), and a meetup has tens of responses, so a cache buys nothing and can go stale when a guest edits an answer.
- *A `CHECK` that `chosen_slot ∈ slots` or `venue ∈ venue_options`*: a `CHECK` cannot reference another column's array membership for `venue_options` semantics (empty means all), and an Admin may legitimately edit `slots` in the management area. The handler validates under a row lock instead (§3).

## 2. The aggregate is a read, not a table

One read of the meetup row and one of its responses; both are range scans on existing indexes.

| # | Query | Index | Notes |
|---|---|---|---|
| 1 | `SELECT id, organizer, slots, invited FROM meetups WHERE id = $1` | PK | Plus the participant check (`organizer = $me` or `EXISTS (SELECT 1 FROM responses WHERE meetup = $1 AND member = $me)`, or Admin) |
| 2 | `SELECT id, name, rsvp, free_slots, area, budget, favourites, allergies FROM responses WHERE meetup = $1 ORDER BY position, id` | `idx_responses_meetup (meetup, position, id)` | The whole list of one meetup; the counts, slot tallies, area counts, bands, min/max/median and preferences are computed in Go from this single result set. No N+1 and no per-row subquery. At 200 rows this is a few hundred microseconds of SQL and a sub-millisecond loop, inside the 500 ms p95 target (SC-18) |

No `LIMIT`: the set is bounded by the meetup's guests (the public add is rate limited, `_base.md` §2.6), and a truncated list would make "figures equal the responses" false. If a meetup ever passed ~5,000 responses this read would be revisited, not silently paged.

**Aggregation rules** (the semantics the SQL/Go must reproduce exactly):

| Figure | Rule |
|---|---|
| `responses` | number of rows |
| `going` / `not_going` | rows with `rsvp = 'going'` / `'not_going'` (`pending` is in neither) |
| `invited_n` | `max(meetups.invited, responses)` |
| `slots[i].people` | rows with `rsvp <> 'not_going'` (going or pending) |
| `slots[i].free` / `names` | of those, rows whose `free_slots` contains the slot; names in response order (`position, id`) |
| `slots` order | the meetup's `slots` array order (stored sorted ascending, `meetups` ERD ext. #2) |
| `is_best_fit` | the slot with the highest `free`, the earliest on a tie, none when every `free` is 0 |
| `areas` | rows with a non-empty trimmed `area`, grouped by `lower(trim(area))`; the label is the spelling of the earliest response in that group; sorted `count DESC`, then label ascending |
| `easiest_area` | first of `areas`, else `null` |
| budget population | rows with `budget IS NOT NULL AND budget > 0` (a 0 or missing budget is "not stated") |
| `budget.min` / `max` | min / max of that population, `null` when empty |
| `budget.median` | median of that population; for an even count the mean of the two middle values rounded half up (`(a + b + 1) / 2`, integer division); `null` when empty |
| `budget.bands` | always the three bands in this order: `under_45000` (`< 45000`), `from_45000_to_55000` (`>= 45000 AND < 55000`), `from_55000` (`>= 55000`), counts over the same population |
| `preferences` | one entry per response, in response order, including Not going |

## 3. Locking protocol for the lock write

`POST /v1/meetups/{id}/lock` runs in one transaction:

1. `SELECT id, organizer, status, slots, venue_options, orders_locked, chosen_slot, venue FROM meetups WHERE id = $1 FOR UPDATE`.
2. Authorize and validate against **the locked row** (never against values read before the transaction).
3. `UPDATE meetups SET chosen_slot = $slot, venue = $venue, date = substr($slot, 1, 10), status = CASE WHEN status = 'surveying' THEN 'locked' ELSE status END, updated_at = now() WHERE id = $1`.

`FOR UPDATE` pairs with the invite story's `FOR SHARE` on the same row (`responses` edit, ERD ext. of the invite story): a slot vote that commits before the lock is kept, one that arrives after is refused with `SLOTS_CLOSED`, never half of each. It also pairs with `order-lock`'s `FOR UPDATE` (`drinks`): the lock and the order-lock serialize, so a re-lock can never slip in after orders were locked.

Venue membership: `venue = ANY(venue_options)` when `venue_options` is non-empty, else `EXISTS (SELECT 1 FROM venues WHERE id = $venue)`. Both are inside the same transaction.

## 4. Migration plan

| Direction | Step | Safe on a populated table? |
|---|---|---|
| Forward | None. No migration file is added by this story | n/a |
| Backward | None | n/a |

The code is the only thing that rolls back: reverting the backend PR leaves a schema that the previous version also runs on. Rows written by a lock (`chosen_slot`, `venue`, `date`, `status = 'locked'`) are ordinary values of existing columns.

## 5. Data ownership and retention

- The package that writes `meetups` is `internal/meetups`. The lock handler lives there (project §1 table-owner rule). The aggregate reads `responses`; it is served by `internal/responses` (it owns that table) through an exported function that `internal/meetups` does not reach into SQL for — the HTTP route is registered once, under the meetup path, and calls the `responses` package.
- Nothing about earlier locked values is retained (SURV-007.4). Locked values are overwritten in place.
- Free-slot votes are left untouched by a lock or a re-lock: they remain readable in the aggregate after the lock (the aggregate keeps working on a locked meetup, SC-22).
