# ERD — Sign up and sign-in: accounts and roles

Story: `docs/auth/stories/sign-up-and-sign-in-accounts-and-roles.md` · Requirements: AUTH-001 … AUTH-007 · Extends the project ERD; restates no table.

## 1. What this story adds to the schema

**One new table (`sessions`), one added `CHECK`, no new column anywhere else.** `members` already carries every column the story reads or writes — `name`, `email`, `password_hash`, `role`, `avatar`, `reminder_channel`, `bank_bin`, `account_no`, `account_name`, `joined`, `position` — with their constraints and `uq_members_email` on `lower(email)` (project ERD §3.2, created by the `data` story's migration 2). The story's text allows "any password/role columns by its own migration"; none is needed, because the `data` story already created both. Nothing here alters `members`.

| Item | Where it is already defined | What this story does with it |
|---|---|---|
| `members` columns, `uq_members_email`, `ck_members_role`, `ck_members_reminder_channel`, `ck_members_account_no_format`, `idx_members_role` | project ERD §3.2 | Reads and writes them; adds nothing |
| `sessions` | project ERD §3.3 (migration 3, "owned by `auth`") | **Creates** it (§3 below), exactly as specified, plus one `CHECK` (§2) |
| `banks` | project ERD §3.1 | Reads it to validate `members.bank_bin` on an own-profile write |
| Seeded members' `password_hash` / `role` | `data` ERD extension §4 | Fills the `NULL` hashes the `data` seed left (§5), and turns the seed's password check on (§6) |

## 2. Decisions made here

| # | Decision | Alternative rejected | Cost of the choice |
|---|---|---|---|
| 1 | **`sessions.id` must look like a SHA-256 hex digest**: `ck_sessions_id_sha256` (`id ~ '^[0-9a-f]{64}$'`). Added to the table the project ERD defines. | No check: a bug that stored the raw cookie value (43 base64url characters) would pass and leave live session secrets readable from the table. | One regex per insert on a table written once per sign-in. The table does not exist yet, so nothing is rewritten. |
| 2 | **A session carries no role.** The role is read from `members.role` by a join on every request. | Copying the role into `sessions`: an Admin demotion (or the start-up upsert promoting someone) would not apply until the session expired 30 days later. | One indexed primary-key join per authenticated request (`sessions.id` → `members.id`), both primary keys. |
| 3 | **`members.bank_bin` holds a `banks.id`, not a BIN**, exactly as the project ERD says (`fk_members_bank_bin` references `banks(id)`) and as the UI sends it (`BankForm` posts the picked bank's `id`). Restated because the column name invites the opposite reading. | — | The QR builder (`billing`) joins `banks` to read the real `bin`. |
| 4 | **A sign-up row takes `position = COALESCE(max(position), -1) + 1` in its own `INSERT`**, like every other collection row (`data` ERD extension §3 decision 3). A member made by sign-up or by the start-up upsert has `source = NULL`. | Leaving `position` out: it has no default, so the insert would fail. | Two concurrent sign-ups may share a position; the list order is `position, id`, as already accepted. |
| 5 | **The session table is written by exactly three statements**: insert at sign-up/sign-in, delete at sign-out (or when a newer sign-in replaces the caller's own session), and a bounded purge of expired rows. There is no `UPDATE`. A 30-day lifetime is fixed, never extended. | A sliding expiry: an `UPDATE` on every request for a convenience nobody asked for. | A person is signed out 30 days after sign-in even if active; they sign in again. |

## 3. Entity — `sessions` (as the project ERD §3.3 defines it)

**Purpose** — a signed-in browser. **Traces to** — AUTH-002 (cookie session, sign-out, current session), AUTH-003 (role gating).

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | none | PK | SHA-256 **hex** (64 characters) of the 32 random bytes in the cookie; the cookie value itself is never stored |
| `member` | `text` | no | none | | FK to `members.id` |
| `created_at` | `timestamptz` | no | `now()` | | |
| `expires_at` | `timestamptz` | no | none | | `now() + 30 days`, set by the server at insert |

**Nullable columns** — none. No `updated_at`: the row is written once and deleted (decision 5), a deviation from "every table gets `updated_at`" already recorded in the project ERD.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `member` | `members(id)` | CASCADE | NO ACTION | A session has no meaning without its member; deleting a member (Admin only) signs them out everywhere (`fk_sessions_member`) |

**Constraints** — `ck_sessions_expiry_after_creation` (`expires_at > created_at`); `ck_sessions_id_sha256` (`id ~ '^[0-9a-f]{64}$'`, decision 1).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| (primary key) | `id` | btree | The per-request lookup `… FROM sessions s JOIN members m ON m.id = s.member WHERE s.id = $1 AND s.expires_at > now()` |
| `idx_sessions_member` | `member` | btree | The FK cascade; `DELETE FROM sessions WHERE member = $1` when the start-up upsert changes a password or role |
| `idx_sessions_expires_at` | `expires_at` | btree | The bounded purge `DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at < now() LIMIT 500)` run at each sign-in |

**Lifecycle** — hard delete: sign-out, replacement by a newer sign-in from the same browser, the purge, and the cascade. Rows past `expires_at` are never accepted by the lookup whether or not the purge has run.

## 4. Queries this story runs on existing tables (each served by an existing index)

| Query | Index |
|---|---|
| Sign-in and sign-up duplicate check: `SELECT id, name, email, password_hash, role, avatar, reminder_channel FROM members WHERE lower(email) = lower($1)` | `uq_members_email` |
| Sign-up: `INSERT INTO members (id, name, email, password_hash, role, reminder_channel, joined, position, …) SELECT …, COALESCE(max(position), -1) + 1 FROM members` — a unique violation of `uq_members_email` is the `EMAIL_TAKEN` answer, **not** a prior `SELECT` (two sign-ups racing on one address both pass a check; the constraint is the arbiter) | `uq_members_email` |
| Own-profile write: `UPDATE members SET … , updated_at = now() WHERE id = $1`; bank check `SELECT 1 FROM banks WHERE id = $1` | primary keys |
| Start-up upsert by `ADMIN_EMAIL` / `ORGANIZER_EMAIL`: `SELECT … FROM members WHERE lower(email) = lower($1) FOR UPDATE` | `uq_members_email` |
| Seed password backfill: `UPDATE members SET password_hash = $1 WHERE id = ANY($2) AND password_hash IS NULL` | primary key |

## 5. Private fields and the seed's `NULL` hashes

- **No new privacy column.** `email`, `bank_bin`, `account_no`, `account_name` stay the registry's private set (`data` services extension §3). This story supplies the identity that lets that rule see an owner and an Admin (`collections.Sessions`, §4 of the services extension). `members.password_hash` and `members.role` are internal columns: never in a response, never writable through the API.
- **Seeded members' `password_hash`.** The `data` seed leaves `password_hash` `NULL` when `SEED_DEMO_PASSWORD` is unset (it runs with `RequirePassword: false`). Such a member cannot sign in (fails closed). When the variable is set on a later boot, a start-up step writes the hash for exactly the seeded ids whose hash is still `NULL` (query in §4); it never overwrites a hash someone set and never touches `role`.

## 6. Migration plan

One file, in `code/backend/migrations/`, applied on boot by `internal/migrate` (one transaction, advisory-locked, tracked in `schema_migrations`). The name is the one in the project ERD §8.

| # | File | Forward | Backward (`.down.sql`) | Safe on a populated table |
|---|---|---|---|---|
| 3 | `20261228000300_create_sessions` | `CREATE TABLE sessions (id text PRIMARY KEY, member text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), expires_at timestamptz NOT NULL, CONSTRAINT fk_sessions_member FOREIGN KEY (member) REFERENCES members (id) ON DELETE CASCADE, CONSTRAINT ck_sessions_expiry_after_creation CHECK (expires_at > created_at), CONSTRAINT ck_sessions_id_sha256 CHECK (id ~ '^[0-9a-f]{64}$'));` then `CREATE INDEX idx_sessions_member ON sessions (member);` and `CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);` | `DROP TABLE sessions;` (signs everybody out; nothing else depends on it) | Yes: creates a new, empty table. Plain `CREATE INDEX` is correct (empty table, so no `CONCURRENTLY` needed) |

- **Ordering.** The migration needs `members` (migration 2 of the `data` story). The version `…000300` sorts between the `data` story's 2 and 4, and `migrate.Up` applies every migration not yet recorded, so it applies correctly whether or not 4 (`seed_runs`) has run. If this story's pull request is merged before the `data` story's migration 2 exists, boot fails on the foreign key: **do not merge it first**.
- **The down is for a development database.** Dropping `sessions` loses only sign-ins, which people recreate by signing in; no other table references it.
- **No data migration.** Existing members keep their rows; sign-ups, sign-ins and the start-up steps in §5 (and the services extension §6) change data at run time, never in a migration.
- **Nothing else is altered**, so there is no backfill, no `NOT NULL` three-step and no `CONCURRENTLY` file in this story.
