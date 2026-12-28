# Database Design (ERD) — Chốt Dashboard

Engine: PostgreSQL 16
Last updated: 2026-12-28
Source requirements: `docs/data/SRS.md`, `docs/auth/SRS.md`, `docs/meetups/SRS.md`, `docs/survey/SRS.md`, `docs/drinks/SRS.md`, `docs/billing/SRS.md`, `docs/habits/SRS.md`, `docs/overview/SRS.md`, `docs/site/SRS.md`; stack in `docs/architecture/overview.md`.

## 1. Overview

The schema stores the design's eight collections (`banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments` — DATA-001) plus two support tables: `sessions` (AUTH-002) and `seed_runs` (DATA-001.5, so a cleared demo record is not resurrected on the next boot). The aggregate root is `meetups`; `responses`, `orders` and `payments` hang off it. Habits (HAB-*), the overview figures (OVER-*) and the survey aggregates (SURV-006) are **computed by queries, never stored**: the grand total of a bill, the displayed invited number N = max(`invited`, responses), the number going, "still owes" and the stage legend have no column.

Kept out of the database: the Google Calendar event and email invites (AFTER LAUNCH, nothing is stored for them), sent reminders (nothing is sent; only the channel choice and the contact are stored), sign-in rate-limit counters and the public-write limiter (in memory, `internal/ratelimit`), the `.ics` file (generated on request), the transfer QR (built on request from the payer's bank and the share), and pictures (files under `UPLOAD_DIR`/`STORAGE_URL`; the table stores the url).

### Decisions that shape every table

| Decision | Choice | Why |
|---|---|---|
| Primary key | `id text`, server-made (`gen_random_uuid()::text` default), seed ids kept as they are (`m-14`, `b-vcb`) | DATA-001.2: the record's id is the primary key and is text; the seeded ids are referenced by other seeded records. Overrides the `uuid` suggestion in the conventions; recorded in `overview.md` §4 (ids `text`). |
| Column names | A ref column keeps the **API field name** (`organizer`, `venue`, `meetup`, `member`, `item`, `paid_by`, `bank_bin`), not `{table}_id` | DATA-001.6 and §2: records come back with the JSON's field names and the generic handler's registry maps field → column one to one. Renaming would put a translation layer in every query. Deviation from `conventions.md` Naming; constraints are still named `fk_{table}_{column}`. |
| Money | `bigint`, whole VND, `CHECK (>= 0)` | VND has no minor unit (`overview.md` §3). |
| Instants | `timestamptz` in UTC; the API writes them with a `+07:00` offset (`updated_at`, `paid_at`, `created_at`) | Site-wide GMT+7 display. |
| Vietnam local times | The calendar values the owner types (`slots`, `free_slots`, `chosen_slot`, `date`, `joined`) are **text** in Vietnam local time: `YYYY-MM-DDTHH:mm` / `YYYY-MM-DD`, guarded by a `CHECK` on the pattern | A "15:00 on 30/12" slot is a wall-clock value, not an instant. A `timestamptz` would shift it in any client that mis-zones it (SITE-008 AC-3, HAB-002 AC-3, SURV-008 AC-4); text plus `bizclock` keeps it exact and sorts and range-filters correctly because the format is fixed-width. |
| Lists | `text[]` (`slots`, `free_slots`, `venue_options`) with `NOT NULL DEFAULT '{}'` | DATA-001.1: list → text list. Alternative, a join table for `venue_options` and `free_slots`, was rejected: the frontend contract and the registry ship these as arrays, and every read is "the whole list of one row". Cost: no foreign key on `venue_options` (see §7). |
| Enumerations | `CHECK (col IN (...))` | Only a deploy adds a stage, a size or a mode (§4). |
| Search | `unaccent` extension (trusted in PG 13+, no superuser), applied at query time as `unaccent(lower(col)) LIKE unaccent(lower($n))` | Settles the risk in `overview.md` §3 *Search*. No index: a leading-wildcard `LIKE` cannot use a btree, and no table is expected to pass ~100k rows (§6). If the runtime role is refused `CREATE EXTENSION`, migration 1 fails loudly on boot, and TL replaces it with a stored `search_text` column — nothing else in the schema changes. |
| `updated_at` | Written by the application on every write (the seed passes the record's own value); **no trigger** | A trigger would overwrite the seed's historic values (DATA-001.3) and the "last write wins" rule is already the application's. |
| Row access | Enforced in the handlers from the session's member id or the guest token, never by row-level security | Scoping (own meetups, own answers, own payments) mixes session and token identities; see §7. |

## 2. Diagram

```mermaid
erDiagram
    BANKS ||--o{ MEMBERS : "pays into (bank_bin)"
    MEMBERS ||--o{ SESSIONS : "signs in with"
    MEMBERS |o--o{ VENUES : "added (created_by)"
    VENUES ||--o{ MENU_ITEMS : "serves"
    MEMBERS ||--o{ MEETUPS : "organises (organizer)"
    MEMBERS |o--o{ MEETUPS : "paid the venue (paid_by)"
    VENUES |o--o{ MEETUPS : "locked at (venue)"
    MEETUPS ||--o{ RESPONSES : "is answered by"
    MEMBERS |o--o{ RESPONSES : "answers as (member)"
    MEETUPS ||--o{ ORDERS : "collects"
    MEMBERS |o--o{ ORDERS : "orders as (member)"
    RESPONSES |o--o{ ORDERS : "guest owns (response)"
    MENU_ITEMS ||--o{ ORDERS : "is ordered"
    MEETUPS ||--o{ PAYMENTS : "is split into"
    MEMBERS |o--o{ PAYMENTS : "owes as (member)"
    RESPONSES |o--o{ PAYMENTS : "guest owes (response)"

    BANKS {
        text id PK
        text name
        text bin UK
    }
    MEMBERS {
        text id PK
        text name
        text email UK
        text password_hash
        text role
        text reminder_channel
        text bank_bin FK
        text account_no
        text account_name
        text joined
    }
    SESSIONS {
        text id PK
        text member FK
        timestamptz expires_at
    }
    VENUES {
        text id PK
        text name
        text area
        text kind
        text created_by FK
    }
    MENU_ITEMS {
        text id PK
        text venue FK
        text name
        bigint price_m
        bigint price_l
    }
    MEETUPS {
        text id PK
        text name
        text status
        text organizer FK
        text venue FK
        text_arr slots
        text chosen_slot
        text invite_code UK
        int invited
        boolean orders_locked
        bigint bill_total
        text split_mode
        text paid_by FK
    }
    RESPONSES {
        text id PK
        text meetup FK
        text member FK
        text name
        text rsvp
        text_arr free_slots
        text token_hash UK
    }
    ORDERS {
        text id PK
        text meetup FK
        text member FK
        text response FK
        text item FK
        text size
        int qty
        bigint amount
    }
    PAYMENTS {
        text id PK
        text meetup FK
        text member FK
        text response FK
        bigint amount
        text status
        timestamptz paid_at
    }
    SEED_RUNS {
        text name PK
        timestamptz ran_at
    }
```

Cardinality notation: `||` exactly one, `o|` zero or one, `}o` zero or many, `}|` one or many. Read left to right. `text_arr` stands for `text[]`. `SEED_RUNS` has no relationship.

Cardinality notes: a venue has 0..N menu items; a meetup has 0..N responses, orders and payments (a freshly created meetup has none); an order line belongs to exactly one meetup and one menu item, and to at most one member and at most one response (a line seeded with a name only has neither). Every M..N in the SRS is a list on the owning row or is derived from a table above: *who is going* is `responses`, *who is in a split* is `payments`; neither needs a separate join table because each carries its own columns and lifecycle.

## 3. Entities

### 3.0 Columns every collection table has

Applies to `banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments`. **Traces to** DATA-001.2, DATA-001.3.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `gen_random_uuid()::text` | PK | Server-made on add; the seed keeps the JSON's id |
| `position` | `integer` | no | none (always written) | | Place in the seed file; a new record takes `COALESCE(max(position), -1) + 1` in the same `INSERT`. Not unique: two concurrent adds may share one, and the list order is `position, id` |
| `source` | `text` | yes | `NULL` | | The record's `_source`. Null: a record added in the app has no source |
| `created_at` | `timestamptz` | no | `now()` | | |
| `updated_at` | `timestamptz` | no | `now()` | | Stamped by the application on every write |

Common constraints: `ck_<table>_position_nonneg` (`position >= 0`). Common indexes, for every one of the eight tables:

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_<table>_updated_at_id` | `(updated_at DESC, id)` | btree | DATA-001.3 / DATA-002 `sort=-updated_at` (ordered by `updated_at`, then `id`), and the admin tables' "newest edited first" |
| `idx_<table>_position_id` | `(position, id)` | btree | DATA-002.5 default order and every un-sorted page of `GET /v1/<collection>` |

The "Foreign keys" and "Indexes" lists below name only what is specific to each table. All eight tables are **hard delete** unless stated (§3.x Lifecycle): the SRS has no soft-delete or restore requirement, and a soft-delete flag would put `deleted_at IS NULL` in every query and every unique constraint for nothing.

### 3.1 `banks`

**Purpose** — the banks a member may pay into; the BIN goes into the VietQR payload. **Traces to** — DATA-001, AUTH-006.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `name` | `text` | no | none | | Bank name, ≤ 60 |
| `bin` | `text` | no | none | `uq_banks_bin` | VietQR bank code, digits, ≤ 8 |

**Nullable columns** — none (apart from the common `source`).

**Foreign keys** — none.

**Constraints** — `ck_banks_name_length` (`length(name) BETWEEN 1 AND 60`); `ck_banks_bin_format` (`bin ~ '^[0-9]{1,8}$'`): a non-numeric BIN would produce a QR no bank app reads; `uq_banks_bin`: two rows with one BIN would make the bank picker ambiguous.

**Indexes** — `uq_banks_bin` (unique btree on `bin`): the unique constraint is the index; it serves the VietQR lookup "bank of this BIN" and rejects duplicates on the admin form. Plus §3.0.

**Lifecycle** — hard delete, Admin only. Deleting a bank sets every member's `bank_bin` to null (members' details are kept; they must pick a bank again).

### 3.2 `members`

**Purpose** — accounts (organizers and the Admin) and the people seeded as them. **Traces to** — AUTH-001 … AUTH-007, DATA-001, SITE-001.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `name` | `text` | no | none | | ≤ 80 |
| `email` | `text` | no | none | `uq_members_email` on `lower(email)` | ≤ 120; stored as typed, compared lower-case; private (AUTH-007) |
| `password_hash` | `text` | yes | `NULL` | | bcrypt, cost 12 (`internal/password`); never returned by any endpoint and not a schema field |
| `role` | `text` | no | `'organizer'` | | `organizer` or `admin`; sign-up never writes `admin` (AUTH-003.3) |
| `avatar` | `text` | yes | `NULL` | | Picture url or `/images/...` path |
| `reminder_channel` | `text` | no | `'email'` | | `email` or `zalo` (AUTH-005) |
| `bank_bin` | `text` | yes | `NULL` | | FK to `banks.id` (despite the name — the API field is `bank_bin`); private |
| `account_no` | `text` | yes | `NULL` | | Digits, ≤ 24 (the form limits it to 19); private |
| `account_name` | `text` | yes | `NULL` | | ≤ 80; private; the form defaults it to `name` |
| `joined` | `text` | no | `to_char(now() AT TIME ZONE 'Asia/Ho_Chi_Minh', 'YYYY-MM-DD')` | | Vietnam calendar day of sign-up |

**Nullable columns**
- `password_hash`: a member added in the management area has no password until one is set; such a member cannot sign in. The seed and sign-up always write it (AUTH-003 AC-9 is enforced by the seed, not by the column).
- `avatar`: most members have no picture; the UI draws initials.
- `bank_bin`, `account_no`, `account_name`: bank details are optional until the member pays a venue (AUTH-006); absence means "no QR can be drawn" (BILL-005.3), which is different from an empty string.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `bank_bin` | `banks(id)` | SET NULL | NO ACTION | Removing a bank must not delete accounts; the member re-picks (`fk_members_bank_bin`) |

**Constraints** — `uq_members_email` (unique index on `lower(email)`): one account per address, case-insensitively (AUTH-001 conflict case); `ck_members_role` (`role IN ('organizer','admin')`); `ck_members_reminder_channel` (`IN ('email','zalo')`); `ck_members_name_length` (`1..80`); `ck_members_email_length` (`1..120`); `ck_members_account_no_format` (`account_no IS NULL OR account_no ~ '^[0-9]{1,24}$'`); `ck_members_account_name_length` (`account_name IS NULL OR length(account_name) <= 80`); `ck_members_joined_format` (`joined ~ '^\d{4}-\d{2}-\d{2}$'`).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_members_email` | `lower(email)` | unique btree | AUTH-002 sign-in lookup by email and AUTH-001 duplicate check |
| `idx_members_bank_bin` | `bank_bin` | btree | The FK: `ON DELETE SET NULL` from `banks` finds the members to update without a scan |
| `idx_members_role` | `role` (partial `WHERE role = 'admin'`) | btree | `ADMIN_EMAIL` start-up upsert and "is there an Admin" checks; the partial index stays one row |

**Lifecycle** — hard delete, Admin only. Blocked (`RESTRICT`) while the member organises a meetup or paid a venue (see `meetups`); their sessions are deleted with them, and their responses, orders and payments are kept anonymised (`SET NULL`). Changing the email is allowed; it is not a key.

### 3.3 `sessions`

**Purpose** — a signed-in browser. **Traces to** — AUTH-002 (cookie session, sign-out, `GET` current session).

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | none | PK | SHA-256 hex of the random 32-byte value in the cookie; the cookie value itself is never stored |
| `member` | `text` | no | none | | FK to `members.id` |
| `created_at` | `timestamptz` | no | `now()` | | |
| `expires_at` | `timestamptz` | no | none | | Set by the server (30 days from sign-in); a row past it is not a session |

**Nullable columns** — none. There is no `updated_at`: a session row is written once and deleted, never edited (a deviation from "every table gets `updated_at`").

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `member` | `members(id)` | CASCADE | NO ACTION | A session has no meaning without its member; the blast radius is the member's own sign-ins (`fk_sessions_member`) |

**Constraints** — `ck_sessions_expiry_after_creation` (`expires_at > created_at`).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_sessions_member` | `member` | btree | The FK cascade, and "end every session of this member" on a password or role change |
| `idx_sessions_expires_at` | `expires_at` | btree | The purge `DELETE ... WHERE expires_at < now()` run on sign-in |

The per-request lookup is by primary key.

**Lifecycle** — hard delete: on sign-out, on expiry (purged opportunistically at sign-in), and by cascade.

### 3.4 `venues`

**Purpose** — cafés and tea shops a meetup can be held at. **Traces to** — DATA-001, MEET-001.1–2, MEET-004.3, SURV-007, HAB-001/002.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `name` | `text` | no | none | | ≤ 80 |
| `area` | `text` | no | `''` | | ≤ 60; "not set" and "empty" mean the same, so not nullable |
| `kind` | `text` | no | `'coffee'` | | `coffee` or `tea` (MEET-001.2 creates kind coffee) |
| `notes` | `text` | no | `''` | | ≤ 300 |
| `created_by` | `text` | yes | `NULL` | | FK to `members.id`; **server-internal, not a `schema.json` field** — the registry neither reads it from nor returns it to a client |

**Nullable columns** — `created_by`: seeded venues and venues added by an Admin have no creator. DRNK-005.2 / AC-4 lets an Organizer add menu items only to a venue they added themselves, which needs this column; it is set from the session on `POST` from the new-meetup form.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `created_by` | `members(id)` | SET NULL | NO ACTION | The venue outlives its creator; it then counts as platform-owned and only an Admin edits it (`fk_venues_created_by`) |

**Constraints** — `ck_venues_kind` (`IN ('coffee','tea')`); `ck_venues_name_length` (`1..80`); `ck_venues_area_length` (`<= 60`); `ck_venues_notes_length` (`<= 300`).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_venues_created_by` | `created_by` (partial `WHERE created_by IS NOT NULL`) | btree | The FK `SET NULL` scan, and DRNK-005.2 "is this venue mine" |

Venue name search (`q=`) is a scan of a table of ~10–200 rows (§5).

**Lifecycle** — hard delete, Admin only. Blocked while a meetup is held at it (`meetups.venue` is `RESTRICT`); deleting it removes its menu items only when no order references them (see `menu_items`).

### 3.5 `menu_items`

**Purpose** — a drink on a venue's menu, with its size prices. **Traces to** — DATA-001, DRNK-002, DRNK-004, DRNK-005.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `venue` | `text` | no | none | | FK to `venues.id` |
| `name` | `text` | no | none | | ≤ 80 |
| `kind` | `text` | no | `'other'` | | `coffee`, `tea`, `milk_tea`, `other` |
| `price_m` | `bigint` | no | none | | Size M, whole VND ≥ 0. A price of 0 is a stored value but the form adds nothing at 0 (DRNK-005.1) |
| `price_l` | `bigint` | yes | `NULL` | | Size L, whole VND ≥ 0 |

**Nullable columns** — `price_l`: a drink may be offered in M only; NULL means "size L is not offered", which is different from a free L. DRNK-005 lets the organizer type size L as empty. See §9, question 2.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `venue` | `venues(id)` | CASCADE | NO ACTION | A menu line has no meaning without its venue (`fk_menu_items_venue`); deleting the venue is Admin-only and `orders.item` is `RESTRICT`, so the cascade is refused when any order ever used the menu |

**Constraints** — `ck_menu_items_kind` (`IN ('coffee','tea','milk_tea','other')`); `ck_menu_items_price_m_nonneg`; `ck_menu_items_price_l_nonneg` (`price_l IS NULL OR price_l >= 0`); `ck_menu_items_name_length` (`1..80`).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_menu_items_venue_position` | `(venue, position, id)` | btree | DRNK-002.1 "the café's menu" in the file's order, and the FK |

**Lifecycle** — hard delete, by the venue's Organizer (their own venue) or the Admin. Refused while an order references it (`RESTRICT` on `orders.item`): a drink that was ordered stays on the menu so past bills still read. Price edits do **not** change old orders: an order stores its own `amount`.

### 3.6 `meetups`

**Purpose** — one get-together, from proposal to settlement; also carries the bill fields and the order lock. **Traces to** — DATA-001, MEET-001 … MEET-004, SURV-006/007, DRNK-001/003, BILL-001 … BILL-004, HAB-*, OVER-*.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `name` | `text` | no | none | | ≤ 80 |
| `description` | `text` | no | `''` | | ≤ 600 |
| `status` | `text` | no | `'surveying'` | | `surveying`, `locked`, `ordering`, `split`, `settled` (the stage) |
| `organizer` | `text` | no | none | | FK to `members.id`; taken from the session on create (MEET-001 AC-11) |
| `venue` | `text` | yes | `NULL` | | FK to `venues.id`; the locked café |
| `venue_options` | `text[]` | no | `'{}'` | | Venue ids proposed; validated by the application against `venues` |
| `slots` | `text[]` | no | `'{}'` | | Proposed times, Vietnam local `YYYY-MM-DDTHH:mm` |
| `chosen_slot` | `text` | yes | `NULL` | | The locked time, same format; an element of `slots` (checked by the application) |
| `date` | `text` | no | none | | `YYYY-MM-DD`: the first slot's day, then the locked day |
| `invite_code` | `text` | no | none | `uq_meetups_invite_code` | Unguessable, 1–24 chars (≥ 8 for codes the app makes; seed codes such as `past-01` are shorter) |
| `invited` | `integer` | no | `0` | | Stored count ≥ 0; only an Admin changes it; the displayed N is `max(invited, responses)` and is never stored |
| `guests` | `integer` | no | `0` | | People who came, ≥ 0 |
| `orders_locked` | `boolean` | no | `false` | | Set by "Lock orders"; no unlock in the app |
| `bill_total` | `bigint` | no | `0` | | Whole VND ≥ 0 |
| `bill_shipping` | `bigint` | no | `0` | | |
| `bill_discount` | `bigint` | no | `0` | | |
| `bill_tip` | `bigint` | no | `0` | | |
| `split_mode` | `text` | no | `'by_order'` | | `by_order`, `equal`, `custom` |
| `paid_by` | `text` | yes | `NULL` | | FK to `members.id`: who paid the venue |

**Nullable columns**
- `venue`: "Not locked" (MEET-002.2) is a real state until the organizer locks; it differs from any café.
- `chosen_slot`: absent until the time is locked ("Voting open").
- `paid_by`: no payer exists until a split is saved (BILL-003.1); readers show the organizer by default (BILL-001.2), and no default is written so that "nobody chose" stays distinguishable.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `organizer` | `members(id)` | RESTRICT | NO ACTION | A meetup's owner cannot disappear under it; the Admin must reassign first (`fk_meetups_organizer`) |
| `venue` | `venues(id)` | RESTRICT | NO ACTION | History and habits read the café; the Admin must reassign first (`fk_meetups_venue`) |
| `paid_by` | `members(id)` | RESTRICT | NO ACTION | The bill's payer is referenced by every share's QR (`fk_meetups_paid_by`) |

`venue_options` has no foreign key (array column); §7.

**Constraints**
- `uq_meetups_invite_code`: the invite page finds a meetup by code; two meetups with one code would show one group another's plan (MEET-001 AC-4).
- `ck_meetups_status` (`IN ('surveying','locked','ordering','split','settled')`); `ck_meetups_split_mode` (`IN ('by_order','equal','custom')`).
- `ck_meetups_name_length` (`1..80`); `ck_meetups_description_length` (`<= 600`); `ck_meetups_invite_code_length` (`1..24`).
- `ck_meetups_date_format` (`date ~ '^\d{4}-\d{2}-\d{2}$'`); `ck_meetups_chosen_slot_format` (`chosen_slot IS NULL OR chosen_slot ~ '^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$'`).
- `ck_meetups_counts_nonneg` (`invited >= 0 AND guests >= 0`); `ck_meetups_bill_nonneg` (all four bill columns `>= 0`, BILL-001 "whole VND ≥ 0").
- Not in the database: `chosen_slot ∈ slots`, `venue ∈ venue_options` (SURV-007.4, validated before the write, 422) — a `CHECK` here would reject an Admin's legitimate edit of `slots` in the management area; and "the shares sum to the grand total" (BILL-002 AC-9), which spans rows and is checked in the save transaction.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_meetups_invite_code` | `invite_code` | unique btree | `GET` invite page by `/join/:code` (SURV-001), every guest request |
| `idx_meetups_organizer_date` | `(organizer, date DESC, id)` | btree | MEET-002 the list "newest day first" for one organizer; OVER-001 upcoming (`date >= today`) and the spending line chart; HAB-004 history; also the `organizer` FK |
| `idx_meetups_venue` | `venue` | btree | HAB-001/002 "favourite café", "where you go"; the FK `RESTRICT` check on venue delete |
| `idx_meetups_paid_by` | `paid_by` (partial `WHERE paid_by IS NOT NULL`) | btree | HAB-003 "times paid", BILL "meetups I paid for" in the bell count (SITE-001.6); the FK check |

`status` is not indexed alone: every stage filter is combined with the organizer scope (MEET-002.3) and runs on the `idx_meetups_organizer_date` range; the Admin's stage ring (OVER-003) is a full aggregate on an admin-only page (§5, #14).

**Lifecycle** — hard delete, Admin only, from the management area (the meetups SRS puts deleting out of scope for the app). Deleting a meetup cascades to its responses, orders and payments. Stage moves forward by application rules (`surveying → locked → ordering → split → settled`; "Mark unpaid" moves `settled → split`).

### 3.7 `responses`

**Purpose** — one person's survey answer and RSVP for one meetup (member or guest). **Traces to** — DATA-001, DATA-005, SURV-001 … SURV-005, SURV-008, MEET-003.6, HAB-002.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `meetup` | `text` | no | none | | FK to `meetups.id`, from the invite code |
| `member` | `text` | yes | `NULL` | | FK to `members.id`; set when a signed-in member answers |
| `name` | `text` | no | none | | ≤ 80 |
| `rsvp` | `text` | no | `'pending'` | | `going`, `not_going`, `pending` |
| `free_slots` | `text[]` | no | `'{}'` | | Subset of the meetup's `slots`; empty when Not going |
| `area` | `text` | no | `''` | | ≤ 60 |
| `budget` | `bigint` | yes | `NULL` | | Whole VND ≥ 0; the form offers 40.000 / 50.000 / 60.000 |
| `favourites` | `text` | no | `''` | | ≤ 120 |
| `allergies` | `text` | no | `''` | | ≤ 120 |
| `reminder_channel` | `text` | yes | `NULL` | | `email` or `zalo` |
| `reminder_contact` | `text` | yes | `NULL` | | ≤ 120; private (SURV-004.2) |
| `token_hash` | `text` | yes | `NULL` | `uq_responses_token_hash` | SHA-256 hex of the personal-link token; **server-internal, not a `schema.json` field**; never returned |

**Nullable columns**
- `member`: a guest has no account.
- `budget`: a "pending" row (e.g. a member listed before answering) states none; absence differs from 0.
- `reminder_channel`, `reminder_contact`: not chosen yet; the channel then falls back to the member's, then to email (SURV-008.3), which `''` could not express.
- `token_hash`: only guest-created rows have a personal link; seeded rows and member-linked rows are edited through the session. The token itself is returned once on create (≥ 128 bits) and only its hash is stored, so a database read cannot be replayed as a personal link.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `meetup` | `meetups(id)` | CASCADE | NO ACTION | An answer has no meaning without its meetup; only the Admin can delete a meetup (`fk_responses_meetup`) |
| `member` | `members(id)` | SET NULL | NO ACTION | The answer survives its account as an anonymous named row, so counts stay right (`fk_responses_member`) |

**Constraints**
- `uq_responses_meetup_member` — unique `(meetup, member) WHERE member IS NOT NULL`: one answer per signed-in person per meetup (SURV-003 "come back and edit"); a guest is told apart by the token, not by a key.
- `uq_responses_token_hash` — unique `(token_hash) WHERE token_hash IS NOT NULL`.
- `ck_responses_rsvp` (`IN ('going','not_going','pending')`); `ck_responses_reminder_channel` (`reminder_channel IS NULL OR IN ('email','zalo')`); `ck_responses_budget_nonneg` (`budget IS NULL OR budget >= 0`).
- `ck_responses_name_length` (`1..80`), `ck_responses_area_length` (`<= 60`), `ck_responses_favourites_length` (`<= 120`), `ck_responses_allergies_length` (`<= 120`), `ck_responses_reminder_contact_length` (`IS NULL OR <= 120`).
- `ck_responses_not_going_no_slots` (`rsvp <> 'not_going' OR cardinality(free_slots) = 0`): SURV-002.4 and AC-5 — Not going stores no free slots. The seed's Not going rows already have `[]`.
- Not in the database: "free slots no longer change after the lock" (SURV-003.3) and "a guest edits only their own row" (SURV-003.2): both depend on the meetup's stage and on the caller's identity.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_responses_meetup` | `(meetup, position, id)` | btree | SURV-006 aggregates, MEET-003.6 "who is coming", the displayed N, DRNK-001 "people who ordered / going"; the FK |
| `idx_responses_member` | `member` (partial `WHERE member IS NOT NULL`) | btree | MEET-002.4 / MEET-004.2 "meetups I answered as a member", HAB-001..004 scope; the FK `SET NULL` scan |
| `uq_responses_meetup_member`, `uq_responses_token_hash` | as above | unique partial | SURV-003 token lookup (`WHERE token_hash = $1`) on every guest write |

**Lifecycle** — hard delete (Admin in the management area, or by cascade from the meetup). A guest cannot delete their own answer; no soft delete.

### 3.8 `orders`

**Purpose** — one drink line of one person for one meetup. **Traces to** — DATA-001, DATA-005, DRNK-001 … DRNK-005, BILL-002, HAB-001/003.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `meetup` | `text` | no | none | | FK to `meetups.id` |
| `member` | `text` | yes | `NULL` | | FK to `members.id`; the owner when signed in |
| `response` | `text` | yes | `NULL` | | FK to `responses.id`; the owner when a guest (identified by the personal token); **server-internal, not a `schema.json` field** |
| `name` | `text` | no | none | | The person's name, ≤ 80 |
| `item` | `text` | no | none | | FK to `menu_items.id` |
| `size` | `text` | no | `'M'` | | `M` or `L` |
| `sugar` | `text` | no | `'50'` | | `0`, `30`, `50`, `70`, `100` (text, as the schema's options) |
| `ice` | `text` | no | `'regular'` | | `none`, `less`, `regular` |
| `note` | `text` | no | `''` | | ≤ 120 |
| `qty` | `integer` | no | `1` | | 1–9 |
| `amount` | `bigint` | no | none | | Line total in whole VND = price of the chosen size × `qty`, **priced by the server at write time** from `menu_items` (DRNK-002.4, DATA-005 AC-3); a snapshot, so a later price edit does not rewrite a bill |

**Nullable columns**
- `member`, `response`: an owner is either a signed-in member, or a guest via a response, or — for a line seeded or typed in the management area with a name only — neither. The application writes at least one for every line created through the app; the database does not force it because the management area may add a named line (DATA-004).

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `meetup` | `meetups(id)` | CASCADE | NO ACTION | Lines have no meaning without the meetup (`fk_orders_meetup`) |
| `member` | `members(id)` | SET NULL | NO ACTION | The line survives as a named one (`fk_orders_member`) |
| `response` | `responses(id)` | SET NULL | NO ACTION | Same; the guest can no longer edit it, the Organizer still reads it (`fk_orders_response`) |
| `item` | `menu_items(id)` | RESTRICT | NO ACTION | A drink that was ordered cannot vanish from a bill (`fk_orders_item`) |

**Constraints** — `ck_orders_size` (`IN ('M','L')`); `ck_orders_sugar` (`IN ('0','30','50','70','100')`); `ck_orders_ice` (`IN ('none','less','regular')`); `ck_orders_qty_range` (`qty BETWEEN 1 AND 9`); `ck_orders_amount_nonneg`; `ck_orders_note_length` (`<= 120`); `ck_orders_name_length` (`1..80`). Not in the database: "orders are locked" (`meetups.orders_locked`) and "Not going cannot order": the server takes `SELECT ... FROM meetups WHERE id = $1 FOR SHARE` in the order transaction and "Lock orders" takes `FOR UPDATE`, so an order and a lock never interleave (DRNK failure table, "Conflict").

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_orders_meetup` | `(meetup, position, id)` | btree | DRNK-001 figures, DRNK-004 totals by person and by drink, BILL-002 shares by order; the FK |
| `idx_orders_member` | `member` (partial `WHERE member IS NOT NULL`) | btree | "Your order" for a signed-in person (DRNK-002.5); HAB-003 "what you order most"; the FK `SET NULL` scan |
| `idx_orders_response` | `response` (partial `WHERE response IS NOT NULL`) | btree | A guest's own lines by personal token (DRNK-003.1); the FK |
| `idx_orders_item` | `item` | btree | HAB-001 "most ordered" group-by; the `RESTRICT` check when a menu item is deleted |

**Lifecycle** — hard delete: a person removes their own line while orders are open (DRNK-002 AC-9); after "Lock orders" no create, change or delete is accepted; the Admin can still edit. Cascades from the meetup.

### 3.9 `payments`

**Purpose** — one person's share of one meetup's bill and whether it has been paid. **Traces to** — DATA-001, BILL-002 … BILL-006, BILL-008, HAB-003, OVER-001/003, SITE-001.6.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| (common columns, §3.0) | | | | | |
| `meetup` | `text` | no | none | | FK to `meetups.id` |
| `member` | `text` | yes | `NULL` | | FK to `members.id`; the debtor when signed in (the payer's own row included) |
| `response` | `text` | yes | `NULL` | | FK to `responses.id`; the debtor when a guest (BILL-006 / BILL-008: read by personal token); **server-internal, not a `schema.json` field** |
| `name` | `text` | no | none | | ≤ 80 |
| `amount` | `bigint` | no | none | | The share, whole VND ≥ 0, **computed by the server** (BILL-002.5); equal to the QR amount |
| `status` | `text` | no | `'unpaid'` | | `unpaid` or `paid` |
| `paid_at` | `timestamptz` | yes | `NULL` | | When it was marked paid |

**Nullable columns** — `paid_at`: absent while unpaid, set to the time of marking (BILL-004 AC-6), cleared on "Mark unpaid"; the `CHECK` below ties it to `status`. `member`/`response`: as `orders`.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `meetup` | `meetups(id)` | CASCADE | NO ACTION | A share has no meaning without its bill (`fk_payments_meetup`) |
| `member` | `members(id)` | SET NULL | NO ACTION | The debt stays on the row's `name` (`fk_payments_member`) |
| `response` | `responses(id)` | SET NULL | NO ACTION | Same (`fk_payments_response`) |

**Constraints**
- `uq_payments_meetup_member` — unique `(meetup, member) WHERE member IS NOT NULL`, and `uq_payments_meetup_response` — unique `(meetup, response) WHERE response IS NOT NULL`: one share per person per meetup, so re-saving the split (BILL-003.2) updates the row and keeps its paid mark instead of adding a second debt.
- `ck_payments_status` (`IN ('unpaid','paid')`); `ck_payments_amount_nonneg` (`amount >= 0`); `ck_payments_name_length` (`1..80`).
- `ck_payments_paid_at_matches_status` (`(status = 'paid') = (paid_at IS NOT NULL)`): a paid share always carries its time and an unpaid one never does (BILL-004.3).
- Not in the database: "the shares of a meetup sum to its grand total" (BILL-002 AC-9; spans rows — checked in the save transaction), and "the payer's own row is paid at once".

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_payments_meetup_member` | `(meetup, member)` partial | unique btree | BILL-004 table by meetup (the leading column), the re-save upsert |
| `uq_payments_meetup_response` | `(meetup, response)` partial | unique btree | Guest's "What you owe" by personal token (BILL-008) |
| `idx_payments_member` | `member` (partial `WHERE member IS NOT NULL`) | btree | "My shares" for a signed-in debtor (BILL-006.1); HAB-003 "still owes"; the FK |
| `idx_payments_unpaid_meetup` | `meetup` (partial `WHERE status = 'unpaid'`) | btree | The top-bar bell count and OVER-001 "Not paid yet" / "Total to split … still to collect": unpaid rows of the organizer's meetups, on every page load |

The `payments.response` FK `SET NULL` scan uses `uq_payments_meetup_response` only for `meetup`-led lookups; a response is deleted only by the Admin (rare), so a scan of this table is acceptable (§5, #15).

**Lifecycle** — hard delete by cascade from the meetup or by the Admin. Never deleted by the app: "Mark unpaid" clears `paid_at`. A people-split change that drops someone who already paid is refused by the application (BILL-003.2 keeps paid marks).

### 3.10 `seed_runs`

**Purpose** — remembers that a seed has been applied, so a record the owner deleted from the demo data does not come back on the next boot. **Traces to** — DATA-001.5, DATA §7 (the owner clears demo records), AUTH-003.4 AC-9.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `name` | `text` | no | none | PK | The seed's name (`site-data`) |
| `ran_at` | `timestamptz` | no | `now()` | | |

**Nullable columns** — none. No `id` surrogate and no `updated_at`: a one-row-per-seed marker keyed by its own natural, never-edited name (a deliberate exception to "surrogate key on every table").

**Foreign keys** — none. **Constraints** — the primary key. **Indexes** — the primary key (`WHERE name = 'site-data'` at start-up).

The seed runs in one transaction that inserts every record **and** this row; it is skipped when the row exists, and it writes no row and rolls back when `SEED_DEMO_PASSWORD` is unset (no member is left without a password). **Lifecycle** — never deleted by the app; deleting the row re-seeds on the next boot (an operator action).

## 4. Enumerations

| Name | Values | Mechanism | Why |
|---|---|---|---|
| `members.role` | `organizer`, `admin` | check constraint | Only a deploy adds a role (`overview.md` §3 *Roles*) |
| `reminder_channel` (members, responses) | `email`, `zalo` | check constraint | The owner adds a channel (e.g. SMS) only with a story |
| `meetups.status` | `surveying`, `locked`, `ordering`, `split`, `settled` | check constraint | The stage legend and journey are designed |
| `meetups.split_mode` | `by_order`, `equal`, `custom` | check constraint | One formula per mode in billing |
| `venues.kind` | `coffee`, `tea` | check constraint | Schema options |
| `menu_items.kind` | `coffee`, `tea`, `milk_tea`, `other` | check constraint | Schema options |
| `responses.rsvp` | `going`, `not_going`, `pending` | check constraint | |
| `orders.size` | `M`, `L` | check constraint | The design's sizes |
| `orders.sugar` | `0`, `30`, `50`, `70`, `100` | check constraint (text values) | The schema's options are text |
| `orders.ice` | `none`, `less`, `regular` | check constraint | |
| `payments.status` | `unpaid`, `paid` | check constraint | |

No lookup table: the business does not add values; no `pg enum`: removing a value needs a type rewrite.

## 5. Access patterns

| # | Pattern | Frequency | Index used |
|---|---|---|---|
| 1 | Open an invite page by code, with its meetup's responses | Every guest request | `uq_meetups_invite_code`, `idx_responses_meetup` |
| 2 | Find a response by personal token | Every guest write | `uq_responses_token_hash` |
| 3 | Session lookup, joined to its member | Every signed-in request | `sessions` PK, `members` PK |
| 4 | Sign in by email | Per sign-in | `uq_members_email` |
| 5 | An organizer's meetups, newest day first, paged, filtered by stage / `q` (name, description) | Meetups page, search, overview | `idx_meetups_organizer_date`; the `q` filter scans that organizer's few rows |
| 6 | Meetups a member answered | Meetups list, access check on `GET /v1/meetups/:id` | `idx_responses_member` |
| 7 | Responses, orders, payments of one meetup | Meetup page, survey, drinks, bill | `idx_responses_meetup`, `idx_orders_meetup`, `uq_payments_meetup_member` |
| 8 | A guest's own order lines and share | Invite page | `idx_orders_response`, `uq_payments_meetup_response` |
| 9 | Unpaid shares of the viewer's meetups (bell, overview) | Every page load | `idx_payments_unpaid_meetup` joined to `idx_meetups_organizer_date` and `idx_meetups_paid_by` |
| 10 | Menu of a venue in order | Drinks, invite page | `idx_menu_items_venue_position` |
| 11 | Habit figures: favourite café, most-ordered drink, who paid | Habits page | `idx_meetups_venue`, `idx_meetups_paid_by`, `idx_orders_item`, `idx_orders_member` |
| 12 | Free-slot hours (`unnest(free_slots)`) over the viewer's meetups | Habits page | `idx_responses_meetup` after scoping by `idx_meetups_organizer_date` / `idx_responses_member` |
| 13 | Generic list `GET /v1/<collection>`: `position, id` or `-updated_at`, paged | Admin tables, pages | `idx_<table>_position_id`, `idx_<table>_updated_at_id` |
| 14 | Platform figures: counts, sums, stage ring, busiest organizers | Admin page only | none — a full aggregate over ≤ tens of thousands of rows once per page view, admin-only; the 1 s p95 target at 1,000 meetups is met by a sequential scan |
| 15 | Filter or sort by an arbitrary schema field; accent-insensitive `q` | Admin tables | none beyond #13 — tables are small (§6); each is a sequential scan of one table. Revisit if `orders`/`responses` pass ~500k rows |

## 6. Data volume and growth

| Table | Rows at launch | Growth | Retention |
|---|---|---|---|
| `banks` | 10 | ~0 | Forever |
| `members` | 10 | ~10–100 / month | Forever; Admin deletes on request |
| `sessions` | ~0 | ~1 per sign-in, 30-day life | Purged after expiry |
| `venues` | ~8 | ~10 / month | Forever |
| `menu_items` | ~40 | ~50 / month | Forever |
| `meetups` | ~16 | ~100–1,000 / month | Forever (history is the product) |
| `responses` | ~50 | ~5 per meetup | Forever |
| `orders` | ~80 | ~8 per meetup | Forever |
| `payments` | ~10 | ~6 per split meetup | Forever |
| `seed_runs` | 1 | 0 | Forever |

No table is expected to exceed ~10M rows within a year (the largest, `orders`, is ~10k per month at 1,000 meetups); no partitioning or archival is planned.

## 7. Integrity, privacy, and security

**Enforced by the database:** primary and foreign keys with explicit `ON DELETE`; uniqueness of the invite code, email, token hash, one answer / one share per person per meetup, BIN; value sets, ranges and lengths (`CHECK`, mirroring the SRS `max`); whole non-negative VND; the `paid_at` ↔ `status` link; "Not going stores no slots". A write that breaks one is a 422 from the application first (it validates against the registry) and a 409/500 from the database as a last line — the handler maps a foreign-key or unique violation to a generic error and logs the detail.

**Enforced by the application, and why:** who may read or write which row (identity is a session *or* a guest token); the meetup stage machine and the order lock (they depend on rows of other tables, with the `FOR SHARE` / `FOR UPDATE` protocol in §3.8); `chosen_slot ∈ slots`, `venue ∈ venue_options`, `free_slots ⊆ slots` (an Admin may legitimately edit `slots` in the management area); share sums; the price of an order line; `invited` only changing in the management area. **Known gap:** `meetups.venue_options` is an array with no foreign key, so a deleted venue can stay listed as an option; the Admin cannot delete a venue that is the `venue` of a meetup, and a stale option id renders as a missing café that the form skips.

**Personal data:** `members.email`, `bank_bin`, `account_no`, `account_name` (AUTH-007: returned only to the member and an Admin; another person gets the payer's account only inside the QR on the share they owe); `responses.reminder_contact` (only its owner, the meetup's Organizer and Admin); names on responses, orders and payments. Retention: kept until the Admin deletes the member or meetup; deleting a member keeps their answers, orders and payments as named rows (`SET NULL`) and removes the email, bank details and sessions with the row.

**Secrets:** `members.password_hash` (bcrypt cost 12); `responses.token_hash` (SHA-256 of a ≥ 128-bit random token — high-entropy, so no salt or slow hash is needed); `sessions.id` (SHA-256 of the cookie value). None is a `schema.json` field, so no collection endpoint can return or accept it (DATA-004 rejects unknown fields).

**Row-level security:** not used. The application connects as one role; scoping is in the handlers (`internal/<feature>`), tested per requirement. The server-internal columns (`venues.created_by`, `responses.token_hash`, `orders.response`, `payments.response`, `members.password_hash`, `members.role`) are written only by feature handlers; the generic collection handler must not expose them.

## 8. Migrations

Files in `code/backend/migrations/`, named `YYYYMMDDHHMMSS_<verb>_<thing>.up.sql` with a matching `.down.sql` (`overview.md` §4). Each runs in one transaction (`internal/migrate`). The baseline `20260101000000_baseline` is a `SELECT 1`.

| # | Change | Owner story | Forward | Backward | Safe on non-empty table |
|---|---|---|---|---|---|
| 1 | Enable accent-insensitive search | Site data | `20261228000100_enable_unaccent.up.sql`: `CREATE EXTENSION IF NOT EXISTS unaccent;` | `.down.sql`: `DROP EXTENSION IF EXISTS unaccent;` (fails loudly if an index or view started to depend on it — none does) | Yes: no table touched |
| 2 | The eight collection tables, in dependency order: `banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments`, with every constraint and index in §3 and the server-internal columns (`venues.created_by`, `responses.token_hash`, `orders.response`/`amount`, `payments.response`, `members.password_hash`/`role`) | Site data | `20261228000200_create_site_tables.up.sql` | `.down.sql`: `DROP TABLE` in reverse order (`payments, orders, responses, meetups, menu_items, venues, members, banks`). Drops data: only valid before the seed is relied on; the down is for a dev database | Yes: creates new tables only. Needs no `CONCURRENTLY`: the tables are empty |
| 3 | `sessions` | Sign-up and sign-in | `20261228000300_create_sessions.up.sql` | `DROP TABLE sessions;` (signs everybody out) | Yes: new table |
| 4 | `seed_runs` | Site data | `20261228000400_create_seed_runs.up.sql` | `DROP TABLE seed_runs;` | Yes: new table |

Notes for Dev:
- The migration order in the folder is the timestamp order above; the Site-data story owns 1, 2 and 4, the Sign-up story owns 3 (it only needs `members`, which exists after 2). If the Sign-up story is merged first, it must wait for 2: it depends on `members`.
- **The seed is not a migration.** `internal/seed` (Go) reads `code/backend/seed/<collection>.json`, hashes `SEED_DEMO_PASSWORD` for every member, inserts every record in dependency order with its own `updated_at`, computes each seeded order's `amount` from `menu_items` price × `qty` at its size, sets `members.role` (`admin` for Minh Tran, `organizer` for the rest), `position` from the file order, and writes the `seed_runs` row — all in one transaction. A data load is kept apart from the schema migrations so a schema rollback never needs to un-seed.
- Add no column to a populated table without the three-step plan (add nullable → backfill in batches → `SET NOT NULL`). Any later index on `orders`, `responses` or `payments` is its own migration containing only `CREATE INDEX CONCURRENTLY` (`overview.md` §4).
- No rename and no destructive change is planned. The migrations here are reversible; the only irreversible effect is loss of the dropped tables' data, which is why the down files are for development databases.

## 9. Open questions

| Question | Owner | Blocking |
|---|---|---|
| 1. `schema.json` lacks `orders.amount` (the stored line price DRNK-002 AC-4 and DATA-005 AC-3 test). The ERD stores it. Proposed default: the Site-data story adds `amount` to `schema.json` as a `price`, `readonly` field ("Line total") so the registry returns it and the admin table shows it; the three internal reference columns stay out of `schema.json`. | Dev (Site data) / TL | no |
| 2. A drink with an empty size-L price (DRNK-005.1 lets the form leave it empty). Proposed default: `price_l` is NULL, size L is not offered for that drink and the picker shows M only. The picker's SRS always draws M and L. | PM | no |
| 3. Habits "who usually pays" counts `meetups.paid_by` (HAB §7), so the payer's `payments` row (BILL-003.1) is not what is counted. No schema consequence. | — | no |

Otherwise none: every SRS entity — members, sessions, banks, venues, menu items, meetups, responses (survey, RSVP, reminder choice), orders, payments (shares, QR source, paid mark) — has a table, and every table traces to a requirement above.

