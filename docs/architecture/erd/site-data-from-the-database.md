# ERD — Site data from the database

Story: `docs/data/stories/site-data-from-the-database.md` · Requirements: DATA-001 … DATA-006 · Extends the project ERD; restates no table.

## 1. What this story adds to the schema

**No new entity and no new column.** The project-wide design already holds every table the story needs: the eight collection tables (`banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments`) with their `id`, `position`, `source`, `created_at`, `updated_at` columns, every `CHECK (char_length(..) <= max)`, every foreign key with its `ON DELETE`, the `(updated_at DESC, id)` and `(position, id)` indexes on all eight, and `seed_runs`. This story is the one that **creates** them (project migrations 1, 2 and 4) and **loads** them. Everything below is what the project ERD left open or what this story decides on top of it.

| Item | Where it is already defined | What this story does with it |
|---|---|---|
| Eight tables, constraints, indexes | project ERD §3.0–3.9 | Writes migrations 1 and 2 exactly as specified there; adds nothing |
| `seed_runs` | project ERD §3.10 | Writes migration 4; `internal/seed` is its only reader and writer |
| `sessions` | project ERD §3.3 | **Not** created here (migration 3, owned by `auth`) |
| Search by `unaccent` | project ERD §1 "Search" | Confirmed (§3 below) |
| `orders.amount` missing from `schema.json` | project ERD §9 question 1 | Resolved (§5 below) |

## 2. The registry's view of the columns

The Go registry (`internal/collections/registry.go`) is the single description of the tables for the generic handler: one entry per collection, one field per `schema.json` field, plus the server-internal columns the handler must never read or write. A field's **kind** is the schema's type, except where the column differs. These are the only exceptions; every other field is its schema type.

| Collection.field | Schema type | Column | Registry kind | Why it differs |
|---|---|---|---|---|
| `*.updated_at` | `text` (readonly) | `timestamptz NOT NULL` | `instant` | Sortable and range-filterable as a time, written by the server only; wire form `+07:00` |
| `payments.paid_at` | `text` (readonly) | `timestamptz NULL` | `instant` | Same |
| `meetups.status`, `split_mode`, `members.reminder_channel`, … | `text` + `options` | `text` + `CHECK IN (...)` | `text` with a closed set | The registry's closed set is the schema's `options`; the `CHECK` is the last line |
| `meetups.invited`, `guests`, `orders.qty` | `number` | `integer` | `int` | `qty` has the registry range 1–9, `invited`/`guests` 0–100000 |
| `responses.budget`, every `price` | `price` | `bigint` | `money` | Whole VND, 0 – 10¹² (kept inside a JSON safe integer) |
| `meetups.slots`, `venue_options`, `responses.free_slots` | `list` | `text[] NOT NULL DEFAULT '{}'` | `list` | ≤ 20 elements; `slots` and `free_slots` elements match `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$`, `venue_options` elements are ≤ 64 characters |
| `*.avatar` and every `image` | `image` | `text NULL` | `image` | Must start with `/` (not `//`), `http://` or `https://`; ≤ 2048 characters; `data:` and `javascript:` values are refused |
| `*.id` | (not a field) | `text` PK | system | Returned, never written by a client |
| `created_at`, `_source` | (not fields) | `timestamptz`, `source text NULL` | system | Returned (`_source` under the JSON's name); see the service extension §5 for what a write may send |

Internal columns the registry knows and the handler never exposes: `members.password_hash`, `members.role`, `venues.created_by`, `responses.token_hash`, `orders.response`, `payments.response`, `position`. `members.role` is written only by the seed and by `auth`.

Pattern checks the registry mirrors from the table `CHECK`s so a refusal is a 422 that names the field before the database is asked: `banks.bin` `^[0-9]{1,8}$`; `members.account_no` `^[0-9]{1,24}$`; `members.joined` and `meetups.date` `^\d{4}-\d{2}-\d{2}$`; `meetups.chosen_slot` `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$`.

**Constraint names are an interface.** The handler turns a database refusal into a field-naming answer by reading the constraint name (project ERD naming: `ck_<table>_<column>_<rule>`, `uq_<table>_<columns>`, `fk_<table>_<column>`), so migration 2 must use exactly the names the project ERD gives and may not abbreviate them. A `CHECK` that spans columns (`ck_responses_not_going_no_slots`, `ck_payments_paid_at_matches_status`, `ck_meetups_bill_nonneg`) names the first column in its name that the table has.

## 3. Decisions made here

| # | Decision | Alternative rejected | Cost of the choice |
|---|---|---|---|
| 1 | **Search: `unaccent` extension**, applied at query time as `strpos(unaccent(lower(col)), unaccent(lower($n))) > 0`. `strpos`, not `LIKE`, so a visitor's `%` or `_` needs no escaping. `unaccent` maps `đ`/`Đ` to `d`, which Vietnamese search needs. No index (tables are ≤ 10⁵ rows; the project ERD §5 #15 accepts the scan). | A stored folded column per text field: a second copy of every text value to keep in step on every write, for tables that never need an index. | Migration 1 fails on boot if the database role may not `CREATE EXTENSION` (`unaccent` is trusted from PostgreSQL 13, so it normally may). If it ever fails, the fallback is a plain `search_text text NOT NULL DEFAULT ''` per table written by the handler on every write and by the seed, and only the registry's search expression changes. Recorded so nobody discovers it in production. |
| 2 | **`created_at` of a seeded record = its own `updated_at`** from the JSON. | `now()` at seed time: every seeded record would claim to be created on the day of the first boot, after its own `updated_at`. | None; the project ERD's default `now()` still serves every record added later. |
| 3 | **A new record's `position` is `COALESCE(max(position), -1) + 1` computed inside the `INSERT`** (`INSERT … SELECT COALESCE(max(position), -1) + 1 FROM <table>`). | A sequence per table: gaps after a delete, and a seed that must reset it. | Two concurrent adds may share a position (the project ERD already accepts this; the list order is `position, id`). |
| 4 | **`updated_at` is `now()` set by the handler on every `UPDATE`**, never by a trigger and never by the client; a client-sent value is discarded. | A trigger: would overwrite the seed's historic values. | "Last write wins" is the application's rule, as the project ERD says. |
| 5 | **`payments.status` and `payments.paid_at` are kept consistent by the generic handler**: a write that makes `status` `paid` sets `paid_at = now()` unless it is already paid; `unpaid` sets it `NULL`. The project `CHECK` (`(status='paid') = (paid_at IS NOT NULL)`) would otherwise refuse the Admin's own edit. A `payments` row added by the Admin gets `amount = 0` until `billing` saves a split (the field is readonly in the schema; the Admin cannot type it). | Letting the `CHECK` refuse: the management area's "Status" dropdown would fail with a 422 the Admin cannot act on. | `billing`'s `PATCH`/save routes own marking and amounts in the product; this rule only keeps the Admin's raw edit valid. |
| 6 | **A foreign-key violation is mapped by the handler** (SQLSTATE `23503`): on `INSERT`/`UPDATE` → 422 `REF_NOT_FOUND` naming the column read from `fk_<table>_<column>`; on `DELETE` → 409 `CONFLICT` with `details[0].code = IN_USE`. `apikit.Classify` maps only `23505` and `23514`, so left alone `23503` would answer 500. | Pre-checking every ref with a `SELECT`: kept only for the 422 on write (one `SELECT id … WHERE id = ANY($1)` per request) so the common case is a clean 422; the constraint is the last line for races. | One extra query per write that carries a ref. |

## 4. The seed

> **Superseded by the `visitor-samples` gate (TL decision, fix 1).** The sample records are NOT loaded into the running database: `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders` and `payments` start **empty**; only `banks` (reference data) is seeded. The design's examples live only as test fixtures in `code/backend/internal/seed/testdata/<collection>.json` (moved from `code/backend/seed/`), loaded by tests through `seed.Options.Files`. `code/backend/seed/` keeps only `banks.json` and `embed.go`. The text below describes the loader and the fixture load path; read "every record of each file" as "of each file present in `Options.Files`".

`code/backend/seed/<collection>.json` holds a **byte-for-byte copy** of `code/frontend/src/data/<collection>.json` for the eight collections (copied in the same pull request that deletes the frontend copies), with `code/backend/seed/embed.go` (`package seeddata`, `//go:embed *.json`, exported `Files embed.FS`) beside them, the way `migrations/embed.go` sits beside the SQL. The logic is `internal/seed` (Go).

**The seed is not a SQL migration** (the story text says "a seed migration"; the project ERD §8 already decided against, and this story keeps that decision): it hashes a password, computes `orders.amount`, derives `role`, and must run once per database, none of which a migration file does cleanly; and a schema rollback must never need to un-seed.

`seed.Run(ctx, pool, opts)` runs once per boot, after `migrate.Up` and before the server listens, in **one transaction**:

1. `INSERT INTO seed_runs (name) VALUES ('site-data') ON CONFLICT DO NOTHING`; if no row was inserted the seed has run before: commit nothing, return. This is why a record the owner deletes in `/admin/data` is not resurrected on the next boot (SRS §7).
2. Insert in dependency order — `banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments` — every record of each file, with:

| Column | Value |
|---|---|
| `id`, every schema field | The JSON's value, unchanged (`price_m` stays 45000, `/images/...` paths stay as written); a key the record lacks takes the column's default or `NULL` |
| `source` | `_source` |
| `updated_at` | The record's `updated_at` (the files all carry one); `now()` when absent |
| `created_at` | The same value as `updated_at` (decision 2) |
| `position` | The record's index in its file: 0, 1, 2 … |
| `members.role` | `admin` for `m-minh` (Minh Tran), `organizer` for every other member |
| `members.password_hash` | `password.Hash(opts.DemoPassword)` when it is non-empty, else `NULL` (see below) |
| `orders.amount` | Price of the item at the chosen size (`price_l` when size is `L` and not null, else `price_m`) × `qty`, read from the `menu_items` rows inserted a moment before; the JSON has no amount |
| `payments.amount`, `paid_at` | The JSON's values |
| `meetups.invited`, `guests` | The JSON's values (m-14 stays at 7); nothing recomputes them, ever |

3. Commit. Any error rolls the whole seed back (no half-loaded data) and stops the boot with the error.

**Passwords — a conflict with the project documents, resolved.** The project ERD §3.10 and `auth` AUTH-003 AC-9 say the seed refuses to run when `SEED_DEMO_PASSWORD` is unset. This story must load the data without `auth` existing and without that secret (its own tests, CI and `run_project` have none), and must not leave the site empty because a sign-in secret is missing. So `seed.Options` carries `DemoPassword string` and `RequirePassword bool`; **this story's `main` passes the environment value and `RequirePassword: false`**: with the variable set every member gets the hash, without it `password_hash` stays `NULL` (such a member cannot sign in, which fails closed) and one warning is logged. The `auth` story flips `RequirePassword` to `true` in `main`, which makes AC-9 true (error, nothing written, `seed_runs` row not written), and owns filling `NULL` hashes of seeded members when the variable appears on a later boot. Rejected: keeping the ERD's rule now — the Verify and Run-local steps of every story before `auth` would boot to an error.

## 5. `schema.json` gains one field

Project ERD §9 question 1 proposed it and this story is named as its owner. `orders` in `code/frontend/src/data/schema.json` gains, after `qty`:

`{"key": "amount", "label": "Line total", "type": "price", "currency": "VND", "readonly": true}`

so the registry returns it, the admin orders table shows it, and the form shows it unlocked for nobody. This is the **only** edit to `schema.json`; the registry carries the same field and a Go test (`TestRegistryMatchesSchema`) fails when the two drift (it reads `code/frontend/src/data/schema.json` from the repository, so it runs in CI at the repository root).

## 6. Migration plan

Files in `code/backend/migrations/`, applied on boot by `internal/migrate` (one transaction each, advisory-locked, tracked in `schema_migrations`). The names are the ones in the project ERD §8, which this story owns for 1, 2 and 4.

| # | File | Forward | Backward (`.down.sql`) | Safe on a populated table |
|---|---|---|---|---|
| 1 | `20261228000100_enable_unaccent` | `CREATE EXTENSION IF NOT EXISTS unaccent;` | `DROP EXTENSION IF EXISTS unaccent;` (fails loudly if something came to depend on it; nothing does) | Yes: touches no table |
| 2 | `20261228000200_create_site_tables` | Creates, in this order, `banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments` with every column, `CHECK`, foreign key, unique constraint and index named in the project ERD §3.0–3.9, including the internal columns (§2 above). Constraint names exactly as the ERD gives them. Plain `CREATE INDEX` (the tables are new and empty, so no `CONCURRENTLY`). | `DROP TABLE` in reverse order: `payments, orders, responses, meetups, menu_items, venues, members, banks` | Yes to apply: creates new tables only. **The down drops all data**, so it is for a development database; nothing relies on it in production, and a production fix is a new forward migration |
| 4 | `20261228000400_create_seed_runs` | `CREATE TABLE seed_runs (name text PRIMARY KEY, ran_at timestamptz NOT NULL DEFAULT now());` | `DROP TABLE seed_runs;` (the next boot re-seeds, which duplicates nothing because the tables are then empty or the keys collide and the seed fails loudly) | Yes: new table |

The version gap at 3 is `auth`'s `sessions` migration; migration 2's `members` is the table it needs, so `auth` must not be merged ahead of this story.

Populated-table rules that apply from here on (project ERD §8 holds): a later column is added nullable, backfilled in batches, then constrained; an index on `orders`, `responses` or `payments` is its own `CREATE INDEX CONCURRENTLY` file. Nothing in this story renames or removes a column.

**Order of work for the backend PR:** migrations 1, 2, 4 → `seed/` copies and `embed.go` → `internal/seed` (called from `main` after `migrate.Up`) → `internal/collections` → routes in `handler()` → the frontend rewrite and deletion of the JSON copies in the **same** pull request, because the deployment waits until the JSON files are gone and the seed's copy must exist before they go.
