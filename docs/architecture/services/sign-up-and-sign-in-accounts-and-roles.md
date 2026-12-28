# Services — Sign up and sign-in: accounts and roles

Story: `docs/auth/stories/sign-up-and-sign-in-accounts-and-roles.md` · Requirements: AUTH-001 … AUTH-007 · Extends project `services.md` §2.2, §2.6, §3.3–3.7 and the `data` story's §4 (session seam); changes none of their shapes except where §1 says so. Paths are written as the backend mounts them: `/v1/...`, no `/api` prefix.

## 1. Decisions and conflicts

Each ruling is binding on the backend and the frontend pull requests.

| # | Conflict or gap | Ruling | Rejected alternative and why |
|---|---|---|---|
| 1 | **Sign-up answer shape.** Project §3.3 says "→ `Self`" and §3.4 says `{ "member": Self }`: two shapes for the same thing. The UI mock answers `{ok, account:{email,name,role}} \| {ok:false, error}`, which is neither. | **Both `201` (sign-up) and `200` (sign-in) answer `{ "member": Self }`**, as does `GET /v1/sessions/current`. Failures use the project error envelope (§2.3), never `{ok:false}`. The frontend adapter `src/lib/auth.ts` turns the envelope into the mock's four failure names (§7), so the two pages keep their code. | Bare `Self` from sign-up: one client function would parse two shapes for one concept. The mock's `{ok}` envelope: a second error format (red flag in the project's own rules). |
| 2 | **The member's own write sends the whole loaded record back.** Project §3.7 says `email` and `joined` are Admin-only (`403` naming the field), but the UI's `saveRecord("members", {...member, name})` (ProfileCard, BankForm, ReminderPrefs) sends `email`, `joined`, `id`, `created_at`, `updated_at` unchanged. | On `PUT /v1/members/{id}` by the member themself, **`email` and `joined` are accepted when equal to the stored value (a no-op) and refused `403 PERMISSION_DENIED` naming the field when they differ**; `id` must equal the path id; `created_at`, `updated_at` and `_source` are accepted and discarded (`data` §5). | Refusing the field outright: every save from the Account page would be a 403 and three approved components would change. Silently ignoring a changed `email`: the person thinks they changed it. |
| 3 | **Sign-up with a `role` in the body (SC-21).** Project §2.5 rejects undefined fields with `400`; SC-21 says sign-up "cannot create an Admin even if a role is sent". | `role` is not a field of `POST /v1/accounts`, so it is **`400 MALFORMED_REQUEST`, `details[0] = {field:"role", code:"UNKNOWN_FIELD"}`, nothing created**. The test for SC-21 asserts that no Admin exists afterwards and that a valid body creates an `organizer`. | Accept-and-discard `role`: a second exception to §2.5 for a field whose only purpose is an attack. |
| 4 | **The seed's password check.** The `data` story shipped the seed with `RequirePassword: false`; AUTH-003 AC-9 says it must refuse. | `main` passes `RequirePassword: true` **when this story lands** (§6). The check applies only when the seed is about to run (the `seed_runs` row did not exist): a database that was seeded earlier is not blocked by a later empty variable, because the owner is told to clear demo members before launch and a server that will not boot without a demo password would punish exactly that. | Requiring the variable on every boot: the production database, already seeded, would refuse to start once the owner unsets it. |
| 5 | **Cached private data across people.** `src/data/index.ts` keeps a module cache of rows (`data` §8); an Admin's private fields, or a previous person's own bank details, would survive in it after sign-out and show to the next person on that tab. | **Signing in and signing out end with a full page navigation** (`window.location.assign`), not a client-side route change, so the cache is discarded with the page. | A `clearCollections()` export added to `data/index.ts`: touches the data layer another story is rewriting, for a saving of one reload per sign-in. |
| 6 | **Session loading.** The mock session is synchronous (localStorage); the real one is a request, so a reload of `/account` has no answer yet and `RequireRole` would bounce a signed-in person to `/sign-in`. | `session.ts` exposes a status: `loading` until `GET /v1/sessions/current` settles, then `in` or `out`. `RequireRole` draws nothing (the shell's own empty frame) while `loading`, redirects when `out`. Pages open to everyone (`/join/:code`, policies, `/sign-in`, `/sign-up`) never wait on it. | Reading the cookie in JS: it is `HttpOnly` by requirement (SC-8). |
| 7 | **Sign-in limiter counts attempts, not failures.** The mock counted only wrong passwords; SC-12 says "the 11th wrong sign-in attempt … within a minute". | The limiter is `limits.SignIn()` in front of the handler, consulted before the body is read, so **every** attempt from one address counts, right or wrong (project §2.6: "the 11th is 429"). SC-12's tester sends 10 wrong attempts and then the 11th. | Counting failures only: the limiter would then have to sit after the credential check, so a flood of requests would reach bcrypt before being refused. |
| 8 | **Admin and Organizer start-up accounts.** The story names `ADMIN_EMAIL`/`ADMIN_PASSWORD` only; project §2.2 also defines `ORGANIZER_EMAIL`/`ORGANIZER_PASSWORD`. | Both pairs are built, as §2.2 says; the Organizer pair gives an owner or tester a non-seeded organizer. Documented in `.env.example` (§6). | Admin only: leaves §2.2 describing an account nobody can create. |
| 9 | **Bank account digits.** The column allows 24 (`ck_members_account_no_format`), the form and AUTH-006 allow 19. | A member's own write is limited to **19** digits (`TOO_LONG` beyond); an Admin's write keeps the registry's 24. | 24 for everyone: contradicts AUTH-006 AC-3's "more than 19 digits cannot be entered" at the API. |

## 2. Cross-cutting rules this story fixes

- **Cookie.** `chot_session` = 32 bytes from `crypto/rand`, base64url (43 characters, no padding); `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=2592000` (30 days), no `Domain`. `Secure` is set only when the request came over https: `r.TLS != nil`, or the **last** entry of `X-Forwarded-Proto` is `https` (the same "last entry, the edge appended it" rule as `ratelimit.ClientIP`). A local http run therefore signs in. The cleared cookie repeats the same attributes with `Max-Age=0`. The session row id is `hex(sha256(cookie value))` (64 characters).
- **Every auth answer is `Cache-Control: no-store`**, success and failure. `GET /v1/members` and `GET /v1/members/{id}` answer `Cache-Control: no-store` and `Vary: Cookie`, because the same URL returns different fields to different callers.
- **Content type.** `POST /v1/accounts` and `POST /v1/sessions` require `application/json` (else `400 MALFORMED_REQUEST`); with `SameSite=Lax` and no CORS this is the CSRF defence of project §2.1. `DELETE /v1/sessions/current` has no body.
- **Order of checks** (project §2.2): rate limit → content type → decode (unknown field → 400) → validate → database. The sign-up and sign-in limiters run first, before any body is read or any query is made.
- **Neutral failure.** One sentence for every sign-in refusal: `"The email or password is not right."` — an unknown email, a wrong password, a member with no password. The bcrypt compare always runs: against the member's hash, or against a fixed dummy hash (made once, lazily, with `password.Hash` at cost 12) when there is none, so timing does not separate the cases.
- **Email.** Trimmed; compared case-insensitively through `lower(email)`; stored as typed. Valid when `net/mail.ParseAddress` accepts it and its `.Address` equals the trimmed input (so `Name <a@b.c>` is refused). Length is counted in Unicode code points. No extra local-part or label rule is added, so a valid 120-character address is accepted (SC-7).
- **Name.** Trimmed, 1–80 code points. **Password.** Not trimmed; at least 8 characters (code points) and at most 72 **bytes** (`password.MinLength`, `password.MaxBytes`); never logged, never echoed.
- **Where code lives.** The package is `internal/members` (project §1: it owns `members`, `sessions`, `banks`). It exports `Sessions` (implements `collections.Sessions`, §4), `RegisterRoutes(mux, deps)`, `EnsureAccount` (§6) and the cookie helpers. `internal/password` and `internal/limits` are used as they are: `limits.SignUp()` and `limits.SignIn()` already exist.

## 3. Endpoints

Error codes are the project catalog (§2.3) and the detail codes of its closed set; this story adds none. Every endpoint can also answer the baseline `500 INTERNAL` (a failed query) and `503 UNAVAILABLE` (the database refused the connection); neither leaves a partial account or session behind.

### 3.1 `POST /v1/accounts` — sign up (AUTH-001)

**Auth** — Anonymous. A caller who already has a valid cookie gets the same behaviour: the new session replaces it, and the old session row is deleted in the same transaction. **Rate limit** — `limits.SignUp()`, 10 per hour per address (the 11th is `429`).

Request (exact; any other field → `400 UNKNOWN_FIELD`, `role` included):

```json
{ "name": "Linh Nguyen", "email": "linh@example.com", "password": "correct horse" }
```

| Field | Type | Required | Rule |
|---|---|---|---|
| `name` | string | yes | trimmed, 1–80 code points |
| `email` | string | yes | §2 Email; ≤ 120; unique case-insensitively |
| `password` | string | yes | §2 Password |

Success `201`, `Location: /v1/members/{id}`, `Set-Cookie: chot_session=…`:

```json
{ "member": { "id": "7d1c…", "name": "Linh Nguyen", "email": "linh@example.com", "role": "organizer",
              "avatar": null, "reminder_channel": "email" } }
```

In **one transaction**: insert the `members` row (`id` = `gen_random_uuid()::text`, `role = 'organizer'`, `reminder_channel = 'email'`, `joined` = today in Vietnam via `internal/bizclock`, `password_hash` = `password.Hash`, `position` per ERD extension §2 #4, `bank_bin`/`account_no`/`account_name`/`avatar` `NULL`), insert the `sessions` row, delete the caller's previous session if any; commit; then set the cookie. A failure at any step rolls everything back, so no account exists without a session and none exists after an error (SC-16). The role is never taken from the request.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | Not JSON, wrong content type, a field the contract does not define (`role`, `member`, …) |
| `VALIDATION_FAILED` | 422 | `details[]` for every bad field: `name` `REQUIRED` / `TOO_LONG`; `email` `REQUIRED` / `INVALID_FORMAT` / `TOO_LONG`; `password` `REQUIRED` / `TOO_SHORT` / `TOO_LONG`. Nothing is created |
| `CONFLICT` | 409 | `uq_members_email` violated: `details[0] = {field:"email", code:"EMAIL_TAKEN"}`, message `"That email already has an account."` No second account exists |
| `RATE_LIMITED` | 429 | 11th sign-up in an hour from one address; `Retry-After` set |

### 3.2 `POST /v1/sessions` — sign in (AUTH-002.1–4)

**Auth** — Anonymous. **Rate limit** — `limits.SignIn()`, 10 per minute per address, **every** attempt counted (decision 7).

Request: `{ "email": string, "password": string }` — `email` 1–120 code points, `password` 1–72 bytes, otherwise `422`. No normalisation of the password; the email is trimmed and compared case-insensitively.

Success `200`, `Set-Cookie: chot_session=…`, body `{ "member": Self }`. The frontend lands an `admin` on `/admin` and an `organizer` on `/` (SC-8, SC-9). Effects: delete the caller's previous session if any; insert the new session; opportunistically purge expired rows in a **separate statement whose failure is logged and ignored** (the purge must never fail a sign-in): `DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at < now() LIMIT 500)`.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | Not JSON, wrong content type, unknown field |
| `VALIDATION_FAILED` | 422 | A field blank or over its length (`REQUIRED` / `TOO_LONG`). The browser blocks blank fields, so only a script or an over-72-byte password reaches this |
| `UNAUTHENTICATED` | 401 | Unknown email, wrong password, or a member with no password: **identical body** — `message` `"The email or password is not right."`, no `details`, no field named — and no session row, no cookie |
| `RATE_LIMITED` | 429 | 11th attempt in a minute; `Retry-After`; `message` says to wait |

### 3.3 `GET /v1/sessions/current` (AUTH-002.6, AUTH-003 AC-6)

**Auth** — a valid cookie. `200 { "member": Self }`, read live from `members` (so a rename shows at once). `401 UNAUTHENTICATED` for no cookie, an unknown value, an expired row, or a member that no longer exists (the cascade removed the row). The role in `Self` is the member's **current** `members.role`.

### 3.4 `DELETE /v1/sessions/current` — sign out (AUTH-002.5)

**Auth** — none required. `204`, the cookie's session row deleted, the cookie cleared (`Max-Age=0`). With no cookie, or an unknown value, it still answers `204` and clears the cookie. After it, §3.3 answers `401` (SC-13). A failed delete is `500`: the person must not be told they are signed out when the row remains.

### 3.5 `Self` (unchanged from project §2.7)

`id`, `name`, `email`, `role` (`organizer` \| `admin`), `avatar` (url or `null`), `reminder_channel`. Never `password_hash`, `joined`, or any bank field: those are read from `GET /v1/members/{id}` (§5), which is where the Account page already reads them.

## 4. The session seam, filled in (`data` services §4)

`members.Sessions` implements `collections.Sessions`:

```go
func (s Sessions) Caller(r *http.Request) (collections.Caller, error)
```

- No cookie, an unknown or expired value → the zero `Caller` and a `nil` error (an anonymous request, not an error).
- Otherwise one query — `SELECT m.id, m.role FROM sessions s JOIN members m ON m.id = s.member WHERE s.id = $1 AND s.expires_at > now()` — gives `Caller{MemberID, Role}`.
- A database failure is returned as an error (the handler answers `500`/`503`); it is **never** mapped to "anonymous", because that would turn an outage into a quiet downgrade of an Admin's request.
- It reads **only the cookie**. The guest token (`X-Guest-Token`, project §2.2 precedence) is composed on top by the `survey` story's identity helper, which calls `Caller` for the cookie case.
- `main` replaces `collections.NoSessions{}` with `members.Sessions{Pool: pool}`. Nothing else in the collections handler changes.

**Admin gate.** Every Admin-only route (`POST /v1/uploads`, every generic write that is not the member's own, `scope=all`, and the `overview` story's admin figures) answers `401` with no session and `403 PERMISSION_DENIED` for `Role != "admin"` (SC-20), checked before the body is read. The browser's `RequireRole` is a courtesy; this is the defence.

## 5. `members` through the generic routes

Project §3.7 already gives the table; this section is the part this story makes real.

### 5.1 Reads (AUTH-007)

`GET /v1/members` and `GET /v1/members/{id}` stay readable by anyone, but the **private set** (`email`, `bank_bin`, `account_no`, `account_name`) is present only when `Caller.MemberID == record.id` or `Caller.Role == "admin"`; otherwise the **key is absent** (SC-37). Absent also in lists, in the `200` of a write, and in `sort`/filter/`search`/`q` (a non-viewer naming `email` gets `422 UNKNOWN_FIELD`, `data` §3). The own record carries all four (SC-38), an Admin reads all of them on every row (SC-39). `password_hash` and `role` are never fields. The answer carries `Cache-Control: no-store` and `Vary: Cookie` (§2).

The frontend therefore reads the signed-in person's record by id — `useRecord("members", session.id)` — never by filtering the list on `email` (that filter is `422` for everyone but an Admin).

### 5.2 `PUT /v1/members/{id}` by the member themself (AUTH-004, 005, 006)

**Auth** — a Member session (`401` without one, **before the body is read**). Resolve the row (`404` for an unknown id), then authorise:

| Caller | Outcome |
|---|---|
| The record's own member | Allowed, with the field rules below |
| An Admin | Allowed, every schema field (project §3.7); `email` unique and valid (`409 EMAIL_TAKEN`, `422 INVALID_FORMAT`) |
| Any other Member | `403 PERMISSION_DENIED`; the record is unchanged (SC-30) |

Writable by the member: `name`, `avatar`, `reminder_channel`, `bank_bin`, `account_no`, `account_name`. Other body keys:

| Key | Rule |
|---|---|
| `email`, `joined` | Accepted only when equal to the stored value; different → `403 PERMISSION_DENIED`, `details[0] = {field, code:"NOT_ALLOWED_VALUE"}` (decision 2) |
| `id` | Must equal the path id (`422 NOT_ALLOWED_VALUE`) |
| `created_at`, `updated_at`, `_source` | Accepted and discarded |
| `role`, `password_hash`, `position`, anything else | `422 VALIDATION_FAILED`, `details[0] = {field, code:"UNKNOWN_FIELD"}` — a member cannot make themself an Admin |

Merge semantics (project §3.7): an omitted key is unchanged; `null` or `""` clears `avatar`, `bank_bin`, `account_no`, `account_name`.

| Field | Rule | Codes |
|---|---|---|
| `name` | trimmed, 1–80, never cleared | `REQUIRED`, `TOO_LONG` |
| `reminder_channel` | `email` \| `zalo` | `NOT_ALLOWED_VALUE` |
| `bank_bin` | the `id` of an existing `banks` row (decision 3 of the ERD extension) | `REF_NOT_FOUND` |
| `account_no` | digits only, 1–19 | `INVALID_FORMAT`, `TOO_LONG` (decision 9) |
| `account_name` | trimmed, ≤ 80 | `TOO_LONG` |
| `avatar` | the registry's `image` rule | `INVALID_FORMAT` |

`200` with the stored record including the private fields (the caller is its owner), `updated_at = now()`. Errors: `400 MALFORMED_REQUEST`, `401`, `403`, `404`, `422`, `409` (Admin email), `500`, `503`. The effect on Account, ReminderPrefs and BankForm is exactly what the UI already does: they save the whole record and read back the stored one (SC-28, SC-32, SC-34). `POST /v1/members` and `DELETE` stay Admin-only: sign-up is the only way a non-Admin account is created, and it is not through this route.

## 6. Start-up: seed password, backfill, starting accounts

Order in `main`, after `migrate.Up`: `seed.Run` → `seed.BackfillPasswords` → `members.EnsureAccount` for Admin then Organizer → listen. Any error stops the boot with the error logged (never the password).

1. **Seed refusal (AUTH-003 AC-9).** `seed.Run` is called with `DemoPassword: os.Getenv("SEED_DEMO_PASSWORD")` and `RequirePassword: true`. If the `seed_runs` insert shows the seed is about to run and the password is empty, the transaction is rolled back (no member written, no `seed_runs` row) and `Run` returns `errors.New("SEED_DEMO_PASSWORD is not set")`. A password shorter than 8 characters is refused the same way through `password.Hash`'s `ErrTooShort`. If the seed already ran, the variable is not required.
2. **Backfill (decision 4, ERD extension §5).** When `SEED_DEMO_PASSWORD` is set, `seed.BackfillPasswords(ctx, pool, plain)` hashes it once and runs `UPDATE members SET password_hash = $1 WHERE id = ANY($2) AND password_hash IS NULL`, where `$2` is the member ids of the embedded `members.json` (`seed.MemberIDs()`). It leaves a password someone already set and never changes `role`. With the variable unset it logs one warning with the number of seeded members that cannot sign in.
3. **Starting accounts (AUTH-003.4, project §2.2).** `members.EnsureAccount(ctx, pool, Spec{Email, Password, Role, Name})` runs for `ADMIN_EMAIL`/`ADMIN_PASSWORD` (role `admin`, name `Admin`) and `ORGANIZER_EMAIL`/`ORGANIZER_PASSWORD` (role `organizer`, name `Organizer`). A pair with either value empty is skipped. A pair with a value that is not a valid email (§2) or a password the `password` package refuses stops the boot with a message naming the variable, never its value. In one transaction: `SELECT … WHERE lower(email) = lower($1) FOR UPDATE`;
   - **found** → set `role` to the Spec's role and `password_hash` only when needed (the stored hash does not verify the given password, or the role differs); keep `name`; stamp `updated_at`; when the hash or role changed, `DELETE FROM sessions WHERE member = $1`. An Admin whose password already verifies is not re-hashed, so a restart signs nobody out;
   - **not found** → insert as sign-up does but with the Spec's role and name, `joined` today.
   It **never demotes** another account: changing `ADMIN_EMAIL` leaves the previous Admin an Admin until the owner changes that member in the management area.
4. **`.env.example`** (the backend PR updates it): `SEED_DEMO_PASSWORD` comment keeps "the seed refuses to run without it" (now true); `ADMIN_EMAIL`/`ADMIN_PASSWORD` comment says "creates or updates the Admin at start-up; the password is at least 8 characters"; add `ORGANIZER_EMAIL`/`ORGANIZER_PASSWORD` the same way for the Organizer. No value is ever committed or logged.

The seeded sign-ins this gives (SC-23, SC-24): `linh.nguyen@example.com` (Organizer) and `admin@example.com` (Minh Tran, Admin, `m-minh`), both with `SEED_DEMO_PASSWORD`.

## 7. Frontend swap (backend PR)

**The mock module was read and judged.** `lib/mock/sign-up-and-sign-in-accounts-and-roles.ts` answers `{ok:true, account:{email,name,role}} | {ok:false, error: "taken"|"invalid"|"wait"|"generic"}`. Its four failure *names* are exactly what the pages render and are kept; its `{ok}` envelope is not a contract (decision 1) and goes with the file. Its rate limiter counted only wrong passwords (decision 7); its demo password `chotdemo1` stands for `SEED_DEMO_PASSWORD`.

| File | Change |
|---|---|
| `src/lib/auth.ts` | Real `fetch` (`credentials: "include"`, JSON, `/api/v1/accounts` and `/api/v1/sessions`). Returns the mock's `AuthResult` type with `account` widened to `Self` (`id`, `name`, `email`, `role`, `avatar`, `reminder_channel`), so the two pages' result handling is untouched. Mapping: `409` → `taken`; `401` on sign-in → `invalid`; `422` on sign-in → `invalid` (a value no real account has); `422 TOO_LONG` on `name`/`email` → `name`/`email`; `429` → `wait`; a network failure or any other status → `generic`. `AUTH_LIMITS` stays. The re-export of the mock is deleted, the mock file is deleted. |
| `src/lib/session.ts` | Same exported names where they exist: `useSession()` (the `Self` or `null`), `allowed`, `useRole`, `signOut()`; plus `useSessionStatus(): "loading" \| "in" \| "out"` (decision 6). The store is in memory, filled by one `GET /api/v1/sessions/current` on first use; nothing about the person is kept in `localStorage`. `signOut()` is `DELETE /api/v1/sessions/current` then `window.location.assign("/sign-in")` (decision 5), also when the delete fails with a network error (the person is told nothing false: the next page load asks the server). `signIn(...)` is replaced by `enterAs(self)`: `window.location.assign(self.role === "admin" ? "/admin" : "/")`. `Session` becomes `{ id, email, name, role, avatar? }`. |
| `src/pages/SignIn.tsx`, `SignUp.tsx` | Replace the `signIn(...)` + `navigate(...)` pair with `enterAs(result.account)`. |
| `src/components/RequireRole.tsx` | `loading` → render nothing; `out` → `<Navigate to="/sign-in" replace />`; wrong role → `AdminsOnly` (as built). |
| `src/lib/app.ts` (`useViewer`) | `memberId` = `session.id`; the record comes from `useRecord("members", session.id)` and its `name`/`avatar` win over the session's copy (a rename shows at once, SC-28); the `useDemo` fallback and the `email` filter are deleted. |
| `src/content.json` | One key added: `pages.signUp.errors.password` ("Your password is too long. Use a shorter one."), shown for `422 TOO_LONG` on `password` (an over-72-**byte** password can be under the input's 72-character cap). |
| `src/components/admin/SignInPage.tsx` | Deleted: it calls the removed `signIn` and nothing imports it. |
| `src/data/index.ts`, `src/canvas-mode.ts`, `src/theme.css`, `src/index.css` | **Not touched.** A `401` in the middle of use (a session that ended) shows the page's own load error; the next reload asks the server and redirects. Accepted: sessions last 30 days. |

Redirect rule after sign-in is unchanged: Organizer `/`, Admin `/admin`. `design/pages.json` marks which pages need a session; `RequireRole` wraps exactly the pages marked `"auth": true` there (`/`, `/meetups`, `/meetups/new`, `/meetups/:id`, `/survey`, `/drinks`, `/bill`, `/habits`, `/account`) and, with `roles={["admin"]}`, `/admin` and `/admin/data/*`; `/join/:code`, policies, `/sign-in`, `/sign-up` are not wrapped.

## 8. How the acceptance criteria map to the contract

| SC | Where it is decided |
|---|---|
| 2, 3, 21 | §3.1 (role fixed; `role` in body → 400; hash via `password.Hash`) |
| 5, 7, 6 | §3.1 conflict and validation rows; §2 name/email limits (80/120 accepted, 81/121 → `422 TOO_LONG` naming the field) |
| 8, 9, 13, 15 | §2 cookie, §3.2, §3.3, §3.4 |
| 10, 11 | §3.2 `401` identical body and the compare that always runs |
| 12 | §3.2 and decision 7 (`RATELIMIT_TEST_WINDOW` shortens the window for a tester, as `internal/ratelimit` already supports) |
| 16 | §3.1/§3.2: one transaction; `500`/`503` leave no row, no cookie |
| 17–19 | §7 `RequireRole` |
| 20, 30 | §4 admin gate, §5.2 `403` |
| 22, 28 | §3.3 `Self`, §5.2, §7 `useViewer` |
| 23–26 | §6 |
| 31–36 | §5.2 (`reminder_channel`, `bank_bin`, `account_no` ≤ 19, `account_name`); digit filtering and the disabled button are the UI's |
| 37–39 | §5.1 |
| 14, 27, 29, 40 | UI only; unchanged by the backend |

## 9. Backend work plan (for the BE pull request)

1. Migration `20261228000300_create_sessions.{up,down}.sql` (ERD extension §6).
2. `internal/members`: cookie helpers, `Sessions`, the three account/session handlers behind `limits.SignUp()` / `limits.SignIn()`, `EnsureAccount`; tests against `TEST_DATABASE_URL` for every row of §3 and SC-5, 10, 11, 12, 16, 21, 30, 37–39.
3. `internal/collections`: the `members` registry entry's `Write` policy (own record, §5.2) and the private-field viewer predicate (the caller is the record's member, or an Admin), `Cache-Control`/`Vary` on member reads.
4. `internal/seed`: `RequirePassword` honoured as §6.1, `BackfillPasswords`, `MemberIDs`.
5. `cmd/api/main.go`: wire `members.Sessions`, the routes (`POST /v1/accounts`, `POST /v1/sessions`, `GET`/`DELETE /v1/sessions/current` — literal paths beat the `{collection}` pattern), the start-up order of §6; `.env.example`.
6. Frontend swap of §7 in the same pull request, so the mock is deleted when its replacement lands.

Nothing in this story adds a table, an endpoint or an error code beyond those listed, and nothing it relies on is built for the first time here except `sessions` and the `members` own-write policy.
