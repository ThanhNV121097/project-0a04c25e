# ERD extension — Drink orders: pick drinks, own-order edit, totals and lock orders

Story: `drinks` · Requirements DRNK-001 … DRNK-005 · UI PR #24. Extends the project ERD (`_base.md`); restates no table.

## 1. Verdict: no schema change

`orders`, `menu_items`, `venues.created_by`, `meetups.orders_locked` and `meetups.status` already carry every column, constraint and index this story needs (project ERD §3.4, §3.5, §3.6, §3.8). Nothing is added, altered or dropped, so there is **no migration file**.

| Need | Where it already lives |
|---|---|
| A line's owner | `orders.member` (signed-in) or `orders.response` (guest, by personal token); `ck`-free by design (§3.8) |
| Server-priced amount | `orders.amount bigint` (snapshot, `ck_orders_amount_nonneg`) |
| Option lists, qty, note | `ck_orders_size`, `ck_orders_sugar`, `ck_orders_ice`, `ck_orders_qty_range`, `ck_orders_note_length` |
| Orders locked | `meetups.orders_locked boolean NOT NULL DEFAULT false` |
| Stage `locked → ordering` | `meetups.status` (`ck_meetups_status`) |
| "Is this venue mine" | `venues.created_by` + `idx_venues_created_by` |
| Menu of a venue | `menu_items` + `idx_menu_items_venue_position` |

**Rejected alternatives**

- *A cached `order_totals` table or columns on `meetups`*: the totals must equal the stored lines at read time (SC-34) and a meetup holds tens of lines; a cache can only go stale.
- *`UNIQUE (meetup, member, item, size, sugar, ice, note)` to merge identical lines*: the design lists each add as its own line with its own remove button (SC-13, SC-19); merging would change what the person sees.
- *A `CHECK` that a Not-going person has no new line*: it depends on another table's row and on time; enforced in the handler under the meetup row lock (§3).
- *An unlock column or `order_locked_by/at`*: DRNK-003.4 says locking is final and the SRS keeps who/when out of scope.

## 2. Rules the application adds (no schema effect)

| # | Rule | Where enforced |
|---|---|---|
| 1 | `orders.amount` = price of `size` from the item's row × `qty`, read **inside the order transaction**; the client's `amount` is discarded. `L` needs `menu_items.price_l IS NOT NULL` (otherwise 422), so a null `price_l` never silently prices at M | `internal/orders` |
| 2 | The item must belong to `meetups.venue` of the line's meetup: unknown item id → 404; an item of another venue → 422 `REF_NOT_FOUND` | `internal/orders` |
| 3 | Owner of a new line: a Member → `member` = session member (and `response` stays NULL); a Guest → `response` = the token's response (and `member` NULL). `name` is copied from the response, or from the member for the organizer without a response | `internal/orders` |
| 4 | Who may create or change a line: the caller's response in that meetup has `rsvp = 'going'`. **Decision (conflict with the base contract's "no response → 403")**: the meetup's **organizer with no response row** is treated as Going, because creating a meetup writes no response (meetups ERD ext. §2) and the organizer must be able to order for the bill to include them; the mock already allowed this. A Member who is neither organizer nor responder is not a Participant at all (404) | `internal/orders` |
| 5 | Delete is allowed to the owner whatever the RSVP is (a person who flipped to Not going must still be able to clear their lines); create and change need Going | `internal/orders` |
| 6 | At most **50 lines per person per meetup** (`422 TOO_MANY`, field `meetup`). Members are not rate limited, so this is the bound that keeps `GET /v1/orders?meetup=` and the summary finite | `internal/orders`; counted by `idx_orders_member` / `idx_orders_response` |
| 7 | `menu_items` add by an Organizer: `price_m` integer 1 … 9 999 999, `price_l` null or 1 … 9 999 999, `name` 1 … 80 trimmed, `kind` omitted → `other`. A `0` is refused (DRNK-005.1 "adds nothing"); only an Admin may store a 0 (`ck_menu_items_price_m_nonneg` allows it) | `internal/orders` (owner of `menu_items`) |
| 8 | The grand total, every row of `by_person` and `by_drink` are `SUM(orders.amount)`; **no figure is recomputed from current menu prices**, so a later price edit never moves an old bill (project ERD §3.5 lifecycle) | `internal/orders` |

## 3. Transactions and concurrency

Every order write (create, change, delete) and the lock run in one transaction on the meetup row.

| Writer | Lock taken | Why |
|---|---|---|
| `POST/PUT/DELETE /v1/orders` | `SELECT … FROM meetups WHERE id = $1 FOR NO KEY UPDATE` | **Amends** the base contract's `FOR SHARE`. The first line of a `locked` meetup runs `UPDATE meetups SET status = 'ordering' … WHERE id = $1 AND status = 'locked'` in the same transaction. With `FOR SHARE`, two people placing their first line at once would both hold a share lock and both try to upgrade it: a deadlock (`40P01`) that aborts one order. `FOR NO KEY UPDATE` is exclusive against itself, so such orders queue instead (a few milliseconds, one row), and it is still exclusive against `FOR SHARE` and `FOR UPDATE`, so the pairing below holds. It does not block foreign-key checks (`FOR KEY SHARE`) of concurrent `responses` inserts |
| `POST /v1/meetups/{id}/order-lock` | `… FOR UPDATE` | As in the base contract |
| `POST /v1/meetups/{id}/lock` (survey story) | `… FOR UPDATE` | As in the survey ERD extension |
| `PUT /v1/responses/{id}` (invite story) | `… FOR SHARE` | Unchanged; it now also waits for an order transaction on the same meetup, never deadlocks with it (one lock each) |

Result: an order that commits before the lock stands; one that starts after sees `orders_locked = true` and answers `409 ORDERS_LOCKED`. The same transaction reads the caller's `responses` row (`rsvp`) after the meetup lock, so the RSVP seen is the one at that moment. A flip to Not going **after** a line was stored does not remove the line (rule 5); the organizer still sees it and the bill split includes it.

## 4. Queries this story runs (all on existing indexes)

| # | Query | Index | Notes |
|---|---|---|---|
| 1 | Summary lines: `SELECT o.member, o.response, o.name, o.size, o.qty, o.amount, o.item, mi.name FROM orders o JOIN menu_items mi ON mi.id = o.item WHERE o.meetup = $1 ORDER BY o.position, o.id` | `idx_orders_meetup` (+ PK on `menu_items`) | One result set; `by_person`, `by_drink`, `lines`, `drinks_ordered`, `order_total` are folded in Go from it. No N+1 |
| 2 | Going people: `SELECT id, member, name FROM responses WHERE meetup = $1 AND rsvp = 'going' ORDER BY position, id`, plus the organizer's `members.name` when the organizer has no response row in the meetup | `idx_responses_meetup` | `going` and `still_to_order` (Going people whose `person_key` has no line; a guest/member without lines is listed) |
| 3 | Own lines of a guest: `WHERE response = $1` | `idx_orders_response` | Invite page `me.orders` and the per-person cap |
| 4 | Own lines of a member: `WHERE meetup = $1 AND member = $2` | `idx_orders_member` then filter | Same, for a signed-in caller |
| 5 | Venue ownership: `SELECT created_by FROM venues WHERE id = $1` and `EXISTS (SELECT 1 FROM meetups WHERE organizer = $me AND (venue = $v OR $v = ANY(venue_options)))` | PK, `idx_meetups_organizer_date` | Menu add (DRNK-005.2). A scan of one organizer's meetups |
| 6 | Menu add: `INSERT INTO menu_items (venue, name, kind, price_m, price_l, position, …) SELECT … COALESCE(max(position), -1) + 1 FROM menu_items WHERE venue = $v` | `idx_menu_items_venue_position` | Two concurrent adds may share a `position` (documented, base §3.0); order is `position, id` |

## 5. Migration plan

| Direction | Step | Safe on a populated table? |
|---|---|---|
| Forward | None. No migration file is added by this story | n/a |
| Backward | None | n/a |

The code is the only thing that rolls back. Behaviour switches shipped in the backend PR (code, no data): the `orders` registry entry's non-Admin write policy changes from the `data` story's interim (anonymous generic `POST`) to the typed owner-checked routes; `menu_items` gains the Organizer `POST` rule above. Reverting returns the interim policies; no row is touched either way. Existing seeded `orders` have no `response`, and a `member` only when seeded with one: a seeded line with neither is editable only by an Admin, which is the intended meaning of "nobody edits another person's order".

## 6. Data ownership and retention

- `internal/orders` writes `orders` and `menu_items`; the `order-lock` route is registered under the meetup path but its `UPDATE meetups` lives in `internal/meetups` (table-owner rule), which `internal/orders` calls through an exported function. The first-line promotion (`locked → ordering`) is the one `meetups` write `internal/orders` needs inside its own transaction: it is exposed as `meetups.PromoteToOrdering(tx, id)` and takes the already-held transaction.
- Orders are kept until the Admin deletes the meetup (cascade) or the member (the line stays, anonymised, `SET NULL`). The line's price is a snapshot and is never rewritten.

## 7. Decisions

| # | Decision | Rejected alternative | Why |
|---|---|---|---|
| 1 | No schema change | A `order_locks` table or per-line lock flag | Everything is one flag on the meetup row and `orders.amount` already snapshots the price |
| 2 | Order writes lock the meetup row with `FOR NO KEY UPDATE` | `FOR SHARE` (base contract) | `FOR SHARE` + the in-transaction stage `UPDATE` deadlocks on two simultaneous first orders |
| 3 | The organizer without a response may order, and counts as Going in the summary | Refuse (base contract wording) or auto-create a response for the organizer | Refusing makes the organizer's own cup impossible after creating a meetup; a hidden response row would change the survey counts (`counts.responses`, "Answered n of N") |
| 4 | Delete of own line is allowed after Not going | Same rule as create | A stuck line would inflate the bill with no way to remove it |
| 5 | 50 lines per person per meetup | No bound | Members are not rate limited and every list here is unpaged-by-nature |
| 6 | Totals are `SUM(orders.amount)` snapshots | Re-price with today's menu | A later menu edit must not change a bill already split (and SC-34's "sum of lines" is then exact) |
