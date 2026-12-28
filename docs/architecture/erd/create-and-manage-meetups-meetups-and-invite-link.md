# ERD — Create and manage meetups: meetups and invite link

Story: `docs/meetups/stories/create-and-manage-meetups-meetups-and-invite-link.md` · Requirements: MEET-001 … MEET-004 · Extends the project ERD; restates no table.

## 1. What this story adds to the schema

**No new entity, no new column, no new constraint, no new index.** `meetups` (§3.6), `venues` (§3.4) and `responses` (§3.7) already hold every field the three screens render, and every query this story runs is served by an index the project ERD already names. This story writes to `meetups` and `venues`, reads `responses`, and reads `orders` for one aggregate. The sections below record **which existing objects it relies on and the rules the application adds on top of them**, so the backend author does not have to reconstruct them from the SRS.

| Need in the story | Existing object that serves it | Query it serves |
|---|---|---|
| A meetup has an unguessable code, unique | `meetups.invite_code`, `uq_meetups_invite_code`, `ck_meetups_invite_code_length` (1..24) | Insert (a collision is a `23505` on this constraint, retried); `/join/:code` lookup |
| Organizer is the session's member | `meetups.organizer` (`fk_meetups_organizer`, `RESTRICT`) | Insert; scope predicate |
| Slots as Vietnam local text, `date` = first slot's day | `meetups.slots text[]`, `meetups.date text`, `ck_meetups_date_format` | Insert / update; the list's When column and its sort |
| Proposed cafés | `meetups.venue_options text[]` (no FK; validated by the application) | Insert / update |
| A café added from the form | `venues` (`kind` default `'coffee'`, `area` default `''`, `created_by` → `members`, `ON DELETE SET NULL`) | Insert from the form; "may this caller change this venue" is `created_by` read, and the answer for an Organizer is always 403 (MEET-004 AC-4) |
| List scope "organised or answered" | `idx_meetups_organizer_date (organizer, date DESC, id)` and `idx_responses_member (member) WHERE member IS NOT NULL` | `WHERE organizer = $me OR id IN (SELECT meetup FROM responses WHERE member = $me)` |
| List sort "newest day first", paging | `idx_meetups_organizer_date` | `ORDER BY date DESC, id` for the organizer's own rows |
| Counts on each row and on the page (answered, going, not going, drinks) | `idx_responses_meetup (meetup, position, id)`, `idx_orders_meetup (meetup, position, id)` | One aggregate per page of ≤ 100 meetup ids, see §3 |
| The viewer's own RSVP | `responses.rsvp`, `uq_responses_meetup_member (meetup, member) WHERE member IS NOT NULL` | `survey`'s `POST`/`PUT /v1/responses`; this story only calls them |

## 2. Rules the application adds (no schema change)

| # | Rule | Where it is enforced | Why not a constraint |
|---|---|---|---|
| 1 | `invite_code` is **12 characters** from `ABCDEFGHJKLMNPQRSTUVWXYZ23456789` (32 symbols, 60 bits) for every meetup the app creates. Seed codes (`past-01` …) stay as they are. | `internal/meetups`, `crypto/rand`, rejection-free (`byte & 31`) | `ck_meetups_invite_code_length` stays `1..24` because seeded codes are shorter than the app's; a `CHECK` of ≥ 12 would reject them. |
| 2 | `slots` are stored **sorted ascending and unique**; `date` = `slots[0][0:10]`. Each element is a real calendar time (`2026-02-30T15:00` is refused), at most 20. | Handler | `ck_meetups_date_format` only checks the shape; an Admin may legitimately store an unsorted list in the management area, so sorting is not a `CHECK`. |
| 3 | `venue_options` ids exist in `venues` (one `SELECT id … WHERE id = ANY($1)`), unique, ≤ 20. | Handler | Array column, no FK (project ERD §7). |
| 4 | Server-set on create: `status = 'surveying'`, `organizer` = session member, `invited = 0`, `guests = 0`, `orders_locked = false`, bill columns `0`, `split_mode = 'by_order'`, `venue`, `chosen_slot`, `paid_by` = `NULL`. Every one is a column default or an explicit `INSERT` value; the client's value is never read. | Handler | — |
| 5 | A venue added by an Organizer: `kind = 'coffee'`, `notes = ''`, `created_by` = session member. Two venues with the same name are allowed (no uniqueness): the platform list is curated by the Admin and an Organizer must not be blocked by someone else's spelling. | Handler | A unique `(lower(name), area)` would turn one Organizer's typo or another's identical café into a 409 on a form that has no way to explain it. |
| 6 | **The displayed number of invited people** `invited_n = GREATEST(invited, count(responses))` is computed in the list/read query, never stored (project ERD §1). `waiting = invited_n − responses`; `no_answer = GREATEST(0, invited_n − going − not_going)`. | Query | Derived value. |
| 7 | The stage `locked → ordering` on the first drink is written by the `drinks` story in the **same transaction** as the order insert: `UPDATE meetups SET status = 'ordering', updated_at = now() WHERE id = $1 AND status = 'locked'`. This story only reads `status`. | `drinks` | — (recorded so the two stories agree; the project service contract §3.9 already moves `locked → ordering` on order-lock) |

## 3. The count aggregate (read-only, one query per page)

The list and `GET /v1/meetups/{id}` return `counts` (project `services.md` §2.7). The page's ids are fetched first (page ≤ 100), then:

```sql
SELECT r.meetup,
       count(*)                                  AS responses,
       count(*) FILTER (WHERE r.rsvp = 'going')     AS going,
       count(*) FILTER (WHERE r.rsvp = 'not_going') AS not_going
FROM responses r WHERE r.meetup = ANY($1) GROUP BY r.meetup;

SELECT o.meetup, COALESCE(sum(o.qty), 0) AS drinks_ordered
FROM orders o WHERE o.meetup = ANY($1) GROUP BY o.meetup;
```

Both are range scans on `idx_responses_meetup` / `idx_orders_meetup`; there is no N+1 and no per-row subquery. **The list's `sort=invited_n` and the `invited_n` figure need the response count before paging**, so that sort alone joins the first aggregate inside the paging query (`LEFT JOIN (SELECT meetup, count(*) c FROM responses GROUP BY meetup) …`, scoped to the caller's meetup set by the `WHERE`). It is the only sort that does; every other sort pages first and aggregates afterwards. At 1,000 meetups of one caller this is a few thousand index entries, inside the 500 ms p95 target (MEET NFR).

`counts` must be taken from the **whole** `responses` set of the meetup, not from the rows the caller may read: a non-organizer participant reads only their own response row (project `services.md` §3.7) but the "Answered 3 of 5" figure is the meetup's.

## 4. Lifecycle and referential behaviour used here

- Creating a meetup inserts one `meetups` row and nothing else; no response, order or payment row is created with it.
- Creating a venue inserts one `venues` row. If the following meetup `POST` then fails, the venue stays: it is a platform record, valid on its own, and the form re-ticks it from the venues list. This is the "nothing is half-saved" rule applied correctly: the **meetup** is atomic (one `INSERT`), the venue is a separate, complete, harmless record the Organizer already saw created.
- Nothing in this story deletes. `meetups` and `venues` deletion stays Admin-only (`RESTRICT`/`SET NULL` as in the project ERD).

## 5. Migration plan

| Item | Forward | Backward | Safe on a populated table |
|---|---|---|---|
| Schema | **None.** Every table, column, constraint and index above is created by the `data` story's migrations (20261228000200 `create_site_tables`) and `auth`'s `sessions` migration. | Not applicable | Yes: nothing runs |
| Behaviour switch | The `meetups` registry entry's `Read` policy changes from `open` (the `data` story's interim) to the project §3.7 scope (`mine` default, `scope=all` Admin only), and its `Write` policy for an Organizer gains `POST`/`PUT` through `internal/meetups`; `venues` gains Organizer `POST` (`name`, `area`). Code only, shipped in the backend PR. | Revert the policy entries; the `data` story's open read returns. No data is touched either way. | Yes. Rows are not rewritten. Effect on existing data: a seeded meetup becomes visible only to its organizer and to members who hold a response in it (the seed's `responses` carry `member` ids, so the seeded Organizer sees `m-14`, `m-15`, `m-16` exactly as the design showed); an Organizer with no seeded meetups sees an empty list until they create one. |

No data backfill, no `CREATE INDEX`, no lock on any table.

## 6. Decisions

| # | Decision | Rejected alternative | Cost |
|---|---|---|---|
| 1 | No new column or index for this story. | A stored `invited_n` or `answered` column: it would have to be rewritten on every response insert and delete (guest answers, cascades, Admin edits) and could drift; the project ERD already ruled "never stored". | An aggregate per page. |
| 2 | 12-character code, no new `CHECK`. | `CHECK (length(invite_code) >= 12)`: rejects the seed's `past-01`-style codes. | The 12-character rule lives in one Go function, covered by a unit test. |
| 3 | `venues` has no uniqueness on name. | `UNIQUE (lower(name), area)`. | Duplicate cafés can exist; the Admin merges them in the management area. |
