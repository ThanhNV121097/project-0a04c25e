# ERD — Invite page: guest survey answers, RSVP and reminder choice: responses

Story: `docs/survey/stories/invite-page-guest-survey-answers-rsvp-and-reminder.md` · Requirements: SURV-001 … SURV-005, SURV-008 · Extends the project ERD; restates no table.

## 1. What this story adds to the schema

**No new entity, no new column, no new constraint, no new index.** `responses` (§3.7) already holds every field the invite page writes — `name`, `rsvp`, `free_slots`, `area`, `budget`, `favourites`, `allergies`, `reminder_channel`, `reminder_contact`, `member`, `token_hash` — and every query below is served by an index the project ERD already names. This story is the first writer of `responses.token_hash` and the first reader of `responses.reminder_*`; it writes to `responses` only and reads `meetups`, `venues`, `menu_items`, `members`, `orders` and `payments` (the last three only for the invite page's `me` block, owned by `drinks` and `billing`).

| Need in the story | Existing object that serves it | Query it serves |
|---|---|---|
| Open `/join/:code`; unknown code is "not valid" | `meetups.invite_code`, `uq_meetups_invite_code` | `SELECT … FROM meetups WHERE invite_code = $1` |
| The caller's own answer by personal token | `responses.token_hash`, `uq_responses_token_hash` (partial unique) | `WHERE token_hash = $1` on every guest read of the invite and every guest write |
| The caller's own answer by session | `uq_responses_meetup_member (meetup, member) WHERE member IS NOT NULL` | `WHERE meetup = $1 AND member = $2` |
| One answer per signed-in person | the same unique index | `INSERT … ON CONFLICT (meetup, member) WHERE member IS NOT NULL DO NOTHING RETURNING …`: no row back → `409 ALREADY_ANSWERED` |
| Two guests answering at once are both stored | no uniqueness on a guest row (the token is unique per row, the name is not) | two plain inserts |
| Votes ⊆ the meetup's slots; closed after the lock | `meetups.slots`, `meetups.chosen_slot` | read in the same transaction as the write (§3) |
| Not going stores no slots | `ck_responses_not_going_no_slots` | last line; the handler empties the list first |
| Reminder choice stored on the answer | `responses.reminder_channel`, `reminder_contact`, `ck_responses_reminder_channel`, `ck_responses_reminder_contact_length` | `UPDATE responses SET … WHERE id = $1` |
| Reminder schedule counts by channel | `idx_responses_meetup (meetup, position, id)` + `members.id` (PK) | the query in §4 |
| Going / Not going counts follow an RSVP change | `idx_responses_meetup` | `meetups`' count aggregate (their ERD §3) — computed on every read, nothing cached, so a changed RSVP is visible to the next read |

## 2. Rules the application adds (no schema change)

| # | Rule | Where it is enforced | Why not a constraint |
|---|---|---|---|
| 1 | **Personal token**: 24 bytes from `crypto/rand` (192 bits, SRS floor 128), base64url without padding = 32 characters. Only `hex(sha256(token))` is stored in `token_hash`. Returned once in the `201` of a guest's `POST`, never read back. A `23505` on `uq_responses_token_hash` is not retried (a 192-bit collision is not a real event): it is `500 INTERNAL`. | `internal/responses` | High-entropy secret: no salt or slow hash is needed (project ERD §7). A guest-only token; member-linked rows keep `token_hash = NULL` and are edited through the session. |
| 2 | **Who owns a row**: a row is *owned* by the token whose hash equals its `token_hash`, or by the session member equal to its `member`. Nobody else — not the meetup's Organizer, not another member — may write it; Admin writes through the generic registry. | Handler (`PUT`) | Identity is a header or a session, not data in the row. |
| 3 | `free_slots` ⊆ `meetups.slots` of the row's meetup, no duplicates, ≤ 20, stored **sorted ascending** (fixed-width text sorts as time). | Handler | An Admin may legitimately store any slot text in the management area (project ERD §7). |
| 4 | **Votes close at the lock.** Once `meetups.chosen_slot IS NOT NULL` a write may not change `free_slots` (rule 5 states exactly what "change" means). | Handler, same transaction as the write (§3) | Depends on another table's row. |
| 5 | **"Change" is compared with the value the row will have after this write**: the stored list, or `[]` when the resulting `rsvp` is `not_going`. After the lock a body `free_slots` equal to that value is accepted, anything else is `409 SLOTS_CLOSED` and nothing is stored. A body that omits `free_slots` leaves it unchanged — except that the resulting `not_going` empties it (the `CHECK` would refuse anything else). A later `going` after the lock does not restore the votes. | Handler | — |
| 6 | **A reminder choice is a pair**: a non-null `reminder_channel` needs a non-empty (after trimming) `reminder_contact` in the same body or already stored; `reminder_channel = null` clears the contact too (`null`/`null`); a `reminder_contact` with no channel is refused. Contact is stored trimmed. Its format is **not** validated (≤ 120): sending is AFTER LAUNCH, and the sender will validate an address when it exists. | Handler | See decision 2 (no `CHECK`). |
| 7 | `rsvp` accepted from a client is `going` or `not_going`. `pending` is stored only for a row that was never answered (a seed or an Admin row); no route of this story writes it. | Handler | The column default and `ck_responses_rsvp` stay as the project ERD has them. |
| 8 | `name`, `area`, `favourites`, `allergies`, `reminder_contact` are trimmed and counted in Unicode code points before the length check (80 / 60 / 120 / 120 / 120). `budget` is a whole VND ≥ 0 or absent/`null` (the form offers 40.000 / 50.000 / 60.000 but the API stores any whole VND, SURV-002 AC-9). | Handler | `ck_responses_*_length` counts characters too; the handler answers a clean 422 first. |
| 9 | `member` is **never** read from a body. It is the session member's id when the caller has a session, else `NULL`. An Admin session posting with `invite_code` is a member like any other. | Handler | — |
| 10 | No stage rule on a new answer or an edit apart from rule 4: a guest may still answer a meetup in `ordering`, `split` or `settled`. The SRS states none; refusing would have no screen to explain it. | — | — |

## 3. Transactions and concurrency

- **Create** (`POST`): one statement. `INSERT INTO responses (…, position) SELECT …, COALESCE(max(position), -1) + 1 FROM responses RETURNING …` for a guest; for a member `… ON CONFLICT (meetup, member) WHERE member IS NOT NULL DO NOTHING RETURNING …` (no row back → `ALREADY_ANSWERED`). The meetup is read first in the same transaction (`SELECT id, slots, chosen_slot FROM meetups WHERE invite_code = $1 FOR SHARE`). Two guests answering at once are two inserts: both stored, neither changes the other (SC-39).
- **Edit** (`PUT`): one transaction. (1) `SELECT … FROM responses WHERE id = $1 FOR UPDATE` — the row, to merge omitted fields onto what is stored; (2) `SELECT slots, chosen_slot FROM meetups WHERE id = $row.meetup FOR SHARE`; (3) rules 3–6; (4) `UPDATE responses SET … , updated_at = now() WHERE id = $1`. Two edits of one row serialise on the row lock; last write wins, as the project ERD says. **`FOR SHARE` on the meetup is the protocol the lock route must pair with**: `POST /v1/meetups/{id}/lock` (project §3.9, `survey` results story) takes `SELECT … FROM meetups WHERE id = $1 FOR UPDATE`, so a vote that commits before the lock is kept and one after is refused with `SLOTS_CLOSED`, never half of each. Recorded here because the lock story reads this file.
- The anonymous-create rate limiter is in memory (`internal/limits.PublicWrite()`), not a table.

## 4. Queries this story introduces

**The invite page's own answer** (project §3.10 `me.response`), one of:

```sql
-- guest: token header present
SELECT … FROM responses WHERE token_hash = $1 AND meetup = $2;          -- uq_responses_token_hash
-- member: session, no matching token
SELECT … FROM responses WHERE meetup = $1 AND member = $2;               -- uq_responses_meetup_member
```

A token that matches no row, or a row of another meetup, yields `me.response = null`, not an error. When both a token and a session are present the token wins (project §2.2 precedence).

**Reminder schedule** (`GET /v1/meetups/{id}/reminders`), one query:

```sql
SELECT count(*) FILTER (WHERE ch = 'email') AS by_email,
       count(*) FILTER (WHERE ch = 'zalo')  AS by_zalo,
       array_agg(name ORDER BY position, id) AS due
FROM (
  SELECT r.name, r.position, r.id,
         COALESCE(r.reminder_channel, m.reminder_channel, 'email') AS ch
  FROM responses r LEFT JOIN members m ON m.id = r.member
  WHERE r.meetup = $1 AND r.rsvp = 'going'
) g;
```

A range scan on `idx_responses_meetup` plus primary-key lookups into `members`; no N+1, no contact column read (contacts never leave the database through this route). The two instants are computed in Go from `meetups.chosen_slot` with `internal/bizclock` on the wall-clock text (parse as a zone-less time, subtract 24 h and 1 h, format `2006-01-02T15:04`): no `time.Local`, no `AT TIME ZONE`, so `2027-01-01T00:30` gives `2026-12-31T00:30` (SURV-008 AC-4).

## 5. Privacy of `reminder_contact`

The project ERD (§7) and the `data` story (§3) put the column behind the registry's private-field rule. This story makes the viewer predicate concrete; it is code in the registry's `responses` entry, no schema:

| Caller | Sees `reminder_contact` of |
|---|---|
| Guest with `X-Guest-Token` | only the row whose hash matches (on the invite page `me.response` and in the answer of their own `POST`/`PUT`) |
| Member | their own row (`member` = them) |
| Organizer of the row's meetup | every row of that meetup |
| Admin | every row |
| Anyone else, including another guest and a member who only answered in that meetup | **the key is absent**, not `null` |

`responses.reminder_contact` is also **not sortable, filterable or searchable** for anyone but an Admin (`sort=reminder_contact`, `reminder_contact=…`, `search=reminder_contact` → `422 UNKNOWN_FIELD`), and the default `q` fields of `responses` leave it out, so no list query can reveal it by side channel. An Organizer reads it in the output only.

## 6. Migration plan

| Item | Forward | Backward | Safe on a populated table |
|---|---|---|---|
| Schema | **None.** Every table, column, constraint and index above is created by the `data` story's migration `20261228000200_create_site_tables`. | Not applicable | Yes: nothing runs |
| Behaviour switch | The `responses` registry entry's `Read` policy changes from `open` (the `data` story's interim) to project §3.7: the organizer of a meetup reads every row of it, a member reads only their own, an Admin reads all (`scope=all`), anonymous `401`; its private set gains the owner / Organizer / Admin predicate (§5); its `Write` policy for non-Admins becomes the two typed routes `POST` and `PUT /v1/responses` (the `data` story's interim anonymous generic `POST` is replaced by the typed one at the same path). Code only, shipped in the backend PR. | Revert the policy entries: the `data` story's open read and its generic anonymous `POST` return. No data is touched either way. | Yes. No row is rewritten. Effect on existing data: seeded `responses` rows (no `token_hash`) can be edited only by the member they belong to and by an Admin; a seeded guest-style row (`member` NULL) is read-only to everyone but an Admin, which is the intended meaning of "nobody edits another person's answer". |

No backfill, no `CREATE INDEX`, no lock on any table.

## 7. Decisions

| # | Decision | Rejected alternative | Cost |
|---|---|---|---|
| 1 | No new column or index. | A `reminder_sent_at` or a `reminders` table: nothing is sent in this release (AFTER LAUNCH), so a table would store nothing and invite a half-built sender. | Added later with the sender, as its own migration. |
| 2 | The channel↔contact pairing (rule 6) lives in the handler, not in a `CHECK ((reminder_channel IS NULL) = (reminder_contact IS NULL))`. | The `CHECK`: the Admin's management form sends `""` for every unfilled field and may fill only one of the two, which would be a bare 422 on a form that cannot say why; and it would be a migration on a table the `data` story just created. | An Admin edit can leave a channel with no contact; the schedule only counts channels, never contacts, so nothing breaks, and a future sender skips a row with no contact. |
| 3 | `token_hash` is the guest's only credential; no `guest_id` or device table. | A device row per browser: a second identity to expire and clean up, for a feature (come back and edit) that one secret already serves. | A guest who loses their link and their browser storage cannot edit again; the Organizer cannot restore it either (SURV-003.2). By design. |
| 4 | The token is 192 bits. | 128 bits (the floor): saves 8 characters in a link. | A 32-character `?me=` value. |
| 5 | Counts are not cached or stored on `meetups`. | Maintained `going`/`not_going` columns: drift on every guest write, Admin edit and cascade (project ERD §1). | One aggregate per page read, already budgeted by the `meetups` story. |
