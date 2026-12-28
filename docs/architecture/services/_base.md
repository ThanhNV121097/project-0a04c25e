# Service & Interface Design — Chốt Dashboard

Last updated: 2026-12-28
Source: `docs/{site,data,auth,meetups,survey,drinks,billing,habits,overview}/SRS.md`, `docs/architecture/erd.md`, `docs/architecture/overview.md`

Frontend and backend both build against this file. Every path is written as the backend mounts it: `/v1/...`, **no `/api` prefix** (the browser calls `/api/v1/...`, the edge proxy strips `/api`). `GET /healthz` is the only route outside `/v1`.

## 1. Service map

```mermaid
flowchart LR
    Browser[Vite + React frontend] -->|HTTPS / JSON, cookie or X-Guest-Token| Edge[Edge proxy: strips /api]
    Edge --> API[Go API service: cmd/api]
    API -->|SQL, pgx pool| DB[(PostgreSQL 16)]
    API -->|files| Disk[(UPLOAD_DIR)]
```

| Service | Responsibility | Owns (tables) | Depends on | Deploy unit |
|---|---|---|---|---|
| `api` (Go, one binary) | Accounts and sessions, the generic collection API, meetups and invites, survey aggregates, drink orders, bill split and transfer QR, habits and overview figures, uploads | `banks`, `members`, `sessions`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments`, `seed_runs` | PostgreSQL, `UPLOAD_DIR` | one container, built from `code/backend/Dockerfile` |
| Frontend (static) | The pages; nginx serves `dist/` | none | `api` through the edge | one container |

**Why these boundaries** — single backend service: no boundary is justified yet. Every entity is written by one deploy cadence and one team, and the meetup aggregate (`meetups` → `responses`, `orders`, `payments`) is updated in single transactions (order lock vs order write, bill save), which a service split would turn into distributed state. Inside `api` the code is split by package (`internal/members`, `meetups`, `responses`, `orders`, `billing`, `stats`, `collections`); a package never reaches into another package's tables, it calls its exported functions. The owner of each table is the package that writes it: `members` → `members`, `sessions`, `banks`; `meetups` → `meetups`, `venues`; `responses` → `responses`; `orders` → `orders`, `menu_items`; `billing` → `payments`; `collections` (generic Admin writes) may write any collection but only through the registry and only for an Admin.

There is no external integration in this release (§5): Google Calendar, email and Zalo sending are AFTER LAUNCH and are not built.

## 2. Cross-cutting contract

### 2.1 Base

- Base URL: `{scheme}://{host}/v1` (browser: `/api/v1`). Content type `application/json; charset=utf-8`; every body-taking route requires `Content-Type: application/json` (else 400 `MALFORMED_REQUEST`) — together with `SameSite=Lax` this is the CSRF defence: no CORS is enabled and none is needed (same origin through the edge).
- Versioning: URL major version. All of this document is `v1`.
- Trace header: `X-Request-Id` accepted when it is a short plain token, generated otherwise, echoed on every response, present in every log line and every error body (`apikit.RequestID`).
- `apikit.PathGuard` answers 404 `NOT_FOUND` to a path that climbs (`..`, encoded slash, empty segment) before routing.
- JSON fields are `snake_case`, as the schema's. **Ids are strings** (`text`, server-made UUID text; seeded ids such as `m-14` are kept).
- Value shapes used everywhere:

| Shape | Wire form | Note |
|---|---|---|
| Money | JSON integer, whole VND ≥ 0 | `470000` — the frontend formats `470.000 ₫`. No floats anywhere. |
| LocalDateTime | `"2026-12-30T15:00"` | Vietnam wall-clock text, **no zone, no offset**. Never converted by the server except through `internal/bizclock`. |
| LocalDate | `"2026-12-30"` | Vietnam calendar day |
| Instant | `"2026-12-30T15:04:05+07:00"` | `created_at`, `updated_at`, `paid_at`; stored UTC, written with `+07:00` (deviation from "UTC" in the conventions, forced by SITE-008 / `erd.md` §1) |
| Enum | `lower_snake` strings as stored (`by_order`, `not_going`) | Deviation from `UPPER_SNAKE`: the design's records and the registry carry these values (DATA-001.6). Enums are **closed**; adding a value is breaking (§8). Error codes stay `UPPER_SNAKE`. |

New boolean fields this document invents carry `is_`/`has_`; stored ones keep the design's name (`orders_locked`).

### 2.2 Authentication and authorization

| Aspect | Decision |
|---|---|
| Identities | **Member** (signed in, cookie), **Guest** (no account, personal token), **Anonymous**. A Guest is a `responses` row with a `token_hash`. |
| Member mechanism | Server-side session row (`sessions`); cookie `chot_session` = 32 random bytes, base64url, `HttpOnly`, `SameSite=Lax`, `Path=/`, `Secure` only when the request came over https (`X-Forwarded-Proto: https` or TLS) so a local http run signs in. Only SHA-256 of the value is stored. |
| Member token lifetime | 30 days from sign-in, fixed (no sliding refresh); expired rows purged at sign-in |
| Guest mechanism | Header `X-Guest-Token: <token>` (the frontend reads it from `?me=<token>` or its own storage for that invite code). ≥ 128 random bits, returned once by `POST /v1/responses`; only its SHA-256 is stored; compared by hash lookup. |
| Precedence | `X-Guest-Token` present → Guest identity (no match: the call is treated as Anonymous on reads of `GET /v1/invites/{code}`, and refused 403 on writes). Else cookie → Member. Else Anonymous. |
| Roles | `organizer`, `admin` (`members.role`). Sign-up always writes `organizer`; no endpoint writes `admin` — it comes from the seed or `ADMIN_EMAIL`/`ADMIN_PASSWORD`. A client-sent role, member id or organizer never decides authorization: it is taken from the session. |
| Enforcement | Per handler, per row (identity is a session *or* a token, so no route-level middleware can decide). Order of checks on every route: authenticate → decode body → load the resource and authorize (404 hides what the caller may not read, 403 for what they can read but not change) → validate values → state rules (409). A write route checks the session **before** reading the body. |
| Participant | The predicate used throughout: a Member **organises** the meetup, or has a `responses` row there (`member` = them), or (billing only) owns a payment of it or paid the venue. Admin counts as a participant of every meetup. |
| Starting accounts | At start-up the backend creates or updates, from the environment and with that role, one account per role that signs in: `ADMIN_EMAIL`/`ADMIN_PASSWORD` (role `admin`) and `ORGANIZER_EMAIL`/`ORGANIZER_PASSWORD` (role `organizer`). A pair with either value empty is skipped; the password is hashed with `internal/password`, never logged. The seed (`SEED_DEMO_PASSWORD`) is separate (AUTH-003.4). |
| Session signing key | **None needed**: a session is a database row and the cookie is a random lookup key, not a signed value, so there is no signing secret to generate, fall back, or fail closed on. |

### 2.3 Error contract

Every non-2xx answer from every endpoint is written by `apikit.Fail`/`apikit.Write`:

```json
{ "error": { "code": "VALIDATION_FAILED", "message": "Some values are not valid.",
  "details": [ { "field": "name", "code": "TOO_LONG", "message": "At most 80 characters." } ],
  "request_id": "9f2c1a…" } }
```

Consumers branch on `error.code` and, for a refinement, on `details[].code`. `message` is display text, may be reworded, and is not contract — except that the two sentences the SRS prints (the locked-orders sentence and the neutral sign-in error) are shown to the user as the server sends them.

**Error catalog** — the closed set (`apikit.Code*`).

| Code | HTTP | Meaning | Retryable |
|---|---|---|---|
| `MALFORMED_REQUEST` | 400 | Not valid JSON, empty or > 1 MiB body, a wrong type (`INVALID_TYPE`), wrong `Content-Type`, or a field the contract does not define (`UNKNOWN_FIELD`) | no |
| `VALIDATION_FAILED` | 422 | Well-formed request whose values break a rule | no |
| `UNAUTHENTICATED` | 401 | No session, ended session, or (sign-in) wrong credentials | no |
| `PERMISSION_DENIED` | 403 | Identified but not allowed: not the organizer, not your own line or answer, not an Admin, wrong or missing guest token on a write | no |
| `NOT_FOUND` | 404 | Does not exist **or is not visible to this caller** (a meetup you do not take part in) | no |
| `CONFLICT` | 409 | Breaks a uniqueness or state rule; the reason is `details[0].code` | no |
| `RATE_LIMITED` | 429 | Too many requests; honour `Retry-After` (seconds) | yes |
| `INTERNAL` | 500 | Unexpected failure including a failed query; detail is logged, never returned | yes |
| `UNAVAILABLE` | 503 | The database refused the connection, or the process is draining | yes |

`details[].code` is also a closed set. Field-level (422/400): `REQUIRED`, `INVALID_TYPE`, `INVALID_FORMAT`, `TOO_LONG`, `TOO_SHORT`, `OUT_OF_RANGE`, `NOT_ALLOWED_VALUE`, `UNKNOWN_FIELD`, `TOO_MANY`, `DUPLICATE`, `REF_NOT_FOUND`, `NOT_IN_SET` (a slot or café that was not proposed), `SHARES_MISMATCH`, `NOT_GOING`. State reasons (409): `EMAIL_TAKEN`, `ALREADY_ANSWERED`, `ORDERS_LOCKED`, `SLOTS_CLOSED`, `TIME_NOT_LOCKED`, `VENUE_NOT_LOCKED`, `STAGE_NOT_ALLOWED`, `PAID_SHARES_WOULD_CHANGE`, `IS_PAYER`, `IN_USE`.

Database violations that reach the handler are mapped by `apikit.Classify`: unique → 409 `CONFLICT`, check → 422, refused connection → 503, anything else → 500.

**Baseline errors** — every endpoint can answer `500 INTERNAL` and `503 UNAVAILABLE`; every endpoint with a body can answer `400 MALFORMED_REQUEST`; every endpoint that needs an identity can answer `401 UNAUTHENTICATED`; every list can answer `422 VALIDATION_FAILED` for a bad query. The per-endpoint tables below list these only when the endpoint is the first to use them or when the trigger is specific; read them as always present.

### 2.4 Pagination, filtering, sorting

One scheme for every list in the project: **offset pages**, because the lists are small, admin- and table-shaped, and the frontend's `useCollection`/table components were designed against it (`overview.md` §4, DATA-002). Cursor pagination was rejected: no list here grows without bound per caller, and tables need "page n of N" and a total.

```
GET /v1/venues?page=1&limit=12&sort=-updated_at&status=a&status=b&date_from=…&q=ca phe
```

```json
{ "items": [ … ], "total": 8, "page": 1, "limit": 12 }
```

| Aspect | Decision |
|---|---|
| Style | Offset: `page` (1-based), `limit`; the answer echoes both and the real `total` of the filtered set |
| Default limit | 12 |
| Max limit | 100. **Deviation:** a larger `limit` is clamped to 100 and `limit` in the answer is 100 (DATA-002.2 / AC-2 say so), not rejected. `limit=0`, negative or non-integer, and `page` < 1 or non-integer are 422. |
| Page past the end | `200` with empty `items` and the real `total` |
| Default sort | `position, id` for collections; each feature list states its own and always ends with `id` as tiebreaker, so pages never drift |
| `sort=<field>` / `sort=-<field>` | One field; any schema field (not `private` ones for a non-Admin), plus `updated_at` (then `id`). A name that is not a sortable field → 422 `UNKNOWN_FIELD` naming it. |
| Filters | `<field>=<v>`; repeated `<field>=a&<field>=b` matches any; `<field>_from`/`<field>_to` bound a range inclusively (dates, prices, `updated_at`); an empty value filters nothing. Only schema fields, never `list` fields or fields the caller may not read; any other query name — including a misspelt `pagee` — is 422 `UNKNOWN_FIELD`, never ignored. |
| Search | `q=<words>` ignores case and accents (`unaccent(lower(col)) LIKE …`), over the fields in `search=<f,f>` or, absent, every `text`/`longtext` field the caller may read. Column and sort names come only from the Go registry; values are only `$n` parameters. |
| Response key | `items`, not `data`: deviation from the conventions, fixed by DATA-002 and the existing frontend contract. |

### 2.5 Validation boundary

Input is validated at the **handler edge**: `apikit.Decode` (shape, types, unknown fields, 1 MiB) followed by the package's own validator (lengths, ranges, closed sets, references, state). The registry's `max`, `required` and `options` are the rules for the generic handler; feature handlers state theirs below. Code downstream of the handler — stores, SQL — trusts what it is given and does not re-validate; the database `CHECK`s are the last line and surface as 422/409 through `apikit.Classify`.

- A request field the contract does not define is rejected with **`400 MALFORMED_REQUEST`**, `details[0] = {field, code: "UNKNOWN_FIELD"}` — never accepted and ignored. This is `apikit.Decode`, and it applies to every typed endpoint in §3.
- **Deviation, generic collection writes (DATA-004.4, AC-6/AC-7):** on `POST`/`PUT /v1/<collection>` a field the schema does not name is `422 VALIDATION_FAILED` with `details[0] = {field, code: "UNKNOWN_FIELD"}` naming it, because the SRS and its test cases say 422 for those routes.
- **Defined but server-owned fields are accepted and discarded**, the one exception to "never ignored", because the frontend sends a loaded record back whole: `updated_at`, `paid_at` and `payments.amount` (readonly in `schema.json`); `orders.amount` (DRNK-002 AC-4 and DATA-005 AC-3 post a client price and read the server's); and `organizer` on `POST /v1/meetups` (MEET-001 AC-11 posts another member's id and reads the session's). Their values never reach a column. Also `shares` on `PUT /v1/meetups/{id}/bill` outside `custom` mode (BILL-002 AC-8).
- Strings are trimmed; length is counted in Unicode code points; `max` as in `schema.json`. Arrays are capped (`slots` ≤ 20, `venue_options` ≤ 20, `free_slots` ≤ 20, `shares` ≤ 100).
- Ids of different kinds are different shapes in different places (`{id}` of a meetup is never accepted where an order id is expected: the row is looked up in its own table, so a swap is 404).

### 2.6 Idempotency and rate limits

No endpoint accepts an `Idempotency-Key`. Reads are safe; the writes are idempotent by their nature (`PUT`/`PATCH` set values; `POST …/lock`, `…/order-lock` and `DELETE` repeat as no-ops; one answer per signed-in person per meetup, one share per person per meetup — unique keys). The two non-idempotent creates — `POST /v1/orders` and a guest's `POST /v1/responses` — duplicate if sent twice; the frontend disables the button while the request is in flight. An `Idempotency-Key` would be an additive change (§8).

Rate limits (`internal/limits`, in memory, one fresh limiter per route, keyed by the caller's address as `internal/ratelimit` derives it from the edge's forwarded header): `POST /v1/accounts` 10 per hour; `POST /v1/sessions` 10 per minute (the 11th is 429); `POST /v1/responses` and `POST /v1/orders` **without a session** 20 per hour each. A route behind a Member session, an Admin session or a guest token is never limited. The limiter is per process: a restart resets it, which is acceptable at this scale.

### 2.7 Shared shapes

Field lists mirror `code/frontend/src/data/schema.json`; the registry is the single source and wins over this table if they ever differ (tell TL). Every record also carries `id`, `created_at`, `updated_at` and, when seeded, `_source`; `position` is never returned.

| Shape | Fields (wire names) | Hidden from |
|---|---|---|
| `Bank` | `name`, `bin` | — |
| `Member` | `name`, `avatar` (url or null), `reminder_channel`, `joined`; **private**: `email`, `bank_bin`, `account_no`, `account_name` | private fields are **omitted** (the key is absent) for everyone but the member and an Admin. `password_hash` and `role` are not fields of the record at all. |
| `Venue` | `name`, `area`, `kind` (`coffee`\|`tea`), `notes` | `created_by` is internal, never returned |
| `MenuItem` | `venue`, `name`, `kind` (`coffee`\|`tea`\|`milk_tea`\|`other`), `price_m`, `price_l` (null = size L not offered) | — |
| `Meetup` | `name`, `description`, `status` (`surveying`\|`locked`\|`ordering`\|`split`\|`settled`), `organizer`, `venue` (null until locked), `venue_options`, `slots`, `chosen_slot` (null until locked), `date`, `invite_code`, `invited`, `guests`, `orders_locked`, `bill_total`, `bill_shipping`, `bill_discount`, `bill_tip`, `split_mode` (`by_order`\|`equal`\|`custom`), `paid_by` (null until a split is saved) + **computed, read-only**: `organizer_name`, `venue_name` (null), `venue_area` (null), `counts` | `invite_code` only to participants and Admin |
| `Meetup.counts` | `invited_n` = max(`invited`, `responses`), `responses`, `going`, `not_going`, `no_answer` = max(0, `invited_n` − `going` − `not_going`), `waiting` = `invited_n` − `responses`, `drinks_ordered` (sum of `qty`) | — |
| `Response` | `meetup`, `member` (null for a guest), `name`, `rsvp` (`going`\|`not_going`\|`pending`), `free_slots`, `area`, `budget` (null or Money), `favourites`, `allergies`, `reminder_channel` (null), **private** `reminder_contact` (null) | `reminder_contact` omitted for everyone but its owner (token or session), the meetup's organizer and Admin; `token_hash` is never returned |
| `Order` | `meetup`, `member` (null), `name`, `item`, `size` (`M`\|`L`), `sugar` (`"0"`\|`"30"`\|`"50"`\|`"70"`\|`"100"`, a string), `ice` (`none`\|`less`\|`regular`), `note`, `qty` (1–9), `amount` (Money, server-priced; added to `schema.json` as readonly, `erd.md` §9 Q1) | `response` is internal |
| `Payment` | `meetup`, `member` (null), `name`, `amount`, `status` (`unpaid`\|`paid`), `paid_at` (Instant or null) | `response` is internal |
| `Self` (session member) | `id`, `name`, `email`, `role` (`organizer`\|`admin`), `avatar`, `reminder_channel` | — |

## 3. Endpoints

Notation: **Auth** names who may call; "Participant" is defined in §2.2. A line "Errors" lists the specific triggers; the baseline errors of §2.3 are not repeated. Request bodies are exact: any other field is `400 UNKNOWN_FIELD` unless §2.5 says otherwise. A `PATCH`/`PUT` body that omits a field leaves it unchanged; a `null` clears a nullable field.

Endpoint index (the numbers are used in §10 traceability):

| § | Endpoint | § | Endpoint |
|---|---|---|---|
| 3.1 | `GET /healthz` | 3.10 | `GET /v1/invites/{code}` |
| 3.2 | `POST /v1/uploads`, `GET /v1/files/{name}` | 3.11 | `GET /v1/invites/{code}/calendar.ics` |
| 3.3 | `POST /v1/accounts` | 3.12 | `POST /v1/responses` |
| 3.4 | `POST /v1/sessions` | 3.13 | `PUT /v1/responses/{id}` |
| 3.5 | `GET /v1/sessions/current` | 3.14 | `GET /v1/meetups/{id}/survey-results` |
| 3.6 | `DELETE /v1/sessions/current` | 3.15 | `GET /v1/meetups/{id}/reminders` |
| 3.7 | Generic collections `/v1/{collection}` | 3.16 | `POST /v1/orders`, `PUT`/`DELETE /v1/orders/{id}` |
| 3.8 | `POST /v1/meetups`, `PUT /v1/meetups/{id}` | 3.17 | `GET /v1/meetups/{id}/order-summary` |
| 3.9 | `POST /v1/meetups/{id}/lock`, `POST /v1/meetups/{id}/order-lock` | 3.18 | Billing: bill, split preview, save, mark paid, QR |
| | | 3.19 | Habits, overview, admin figures, notifications |

### 3.1 `GET /healthz`

**Purpose** — liveness and readiness. **Traces to** — `overview.md` §3 (migrations on boot). **Auth** — none.

Success `200` `{"status":"ok"}` only after migrations ran and a database ping answered within 2 s (`apikit.Health`). Errors: `503 UNAVAILABLE` when the ping fails or times out. Not under `/v1`, not behind the `/api` strip; used by compose and the runtime.

### 3.2 Pictures

**`POST /v1/uploads`** — **Purpose** DATA-006: store a picture. **Auth** Admin session (`401` without one, `403` for an Organizer). Request `multipart/form-data`, field `file` (≤ 5 MB, an image the decoder accepts). Success `201` `{"url": "/api/v1/files/<sha256>.webp"}` (the storage host's url when `STORAGE_URL` is set); the picture is resized and stored as WebP by `internal/upload`. Errors: `401`, `403`, `422 VALIDATION_FAILED` (`file` missing, > 5 MB, not an image). The multipart body is the one exception to the JSON rule in §2.1.

**`GET /v1/files/{name}`** — **Purpose** serve a stored picture when there is no storage host. **Auth** none. Success `200` the WebP, long cache. Errors: `404 NOT_FOUND` for any name `internal/upload` did not write, including `..%2Fsecret`.

### 3.3 `POST /v1/accounts` — sign up

**Purpose** — create an Organizer account and sign in. **Traces to** — AUTH-001. **Auth** — Anonymous (a signed-in caller gets the same answer; the new account replaces the cookie). Rate limited 10/hour per address.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `name` | string | yes | 1–80 |
| `email` | string | yes | ≤ 120, valid address (`net/mail`, no display name); unique case-insensitively |
| `password` | string | yes | 8–72 bytes (bcrypt's limit), stored with `password.Hash` |

Success `201` + `Set-Cookie: chot_session` + `Location: /v1/members/{id}` → `Self`. The server sets role `organizer`, `reminder_channel` `email`, `joined` = today (Vietnam). In one transaction: member row and session row; no partial account on failure.

| Code | HTTP | Trigger |
|---|---|---|
| `VALIDATION_FAILED` | 422 | `name` empty/over 80 (`REQUIRED`/`TOO_LONG`), `email` malformed or over 120 (`INVALID_FORMAT`/`TOO_LONG`), `password` under 8 or over 72 (`TOO_SHORT`/`TOO_LONG`) |
| `CONFLICT` | 409 | Email already has an account — `details[0].code = EMAIL_TAKEN` |
| `RATE_LIMITED` | 429 | 11th sign-up in an hour from one address |

### 3.4 `POST /v1/sessions` — sign in

**Purpose** — start a session. **Traces to** — AUTH-002.1–4. **Auth** — Anonymous. Rate limited 10/minute per address.

Request `{ "email": string (1–120), "password": string (1–72) }`. Success `200` + `Set-Cookie: chot_session` → `{ "member": Self }` (the frontend lands an `admin` on `/admin`, an `organizer` on `/`). The credential check runs the bcrypt compare even for an unknown email so timing does not tell the two apart.

| Code | HTTP | Trigger |
|---|---|---|
| `VALIDATION_FAILED` | 422 | A field blank or over its length |
| `UNAUTHENTICATED` | 401 | Unknown email **or** wrong password, or a member with no password — the same message ("The email or password is not right.") and no field named; no session is created |
| `RATE_LIMITED` | 429 | 11th attempt in a minute; `Retry-After` set; message says to wait |

### 3.5 `GET /v1/sessions/current`

**Purpose** — who is signed in (AUTH-002.6, SITE-001.4, AUTH-003 AC-6). **Auth** — Member. Success `200` `{ "member": Self }`. Errors: `401 UNAUTHENTICATED` (no cookie, unknown or expired session).

### 3.6 `DELETE /v1/sessions/current` — sign out

**Purpose** — end the session (AUTH-002.5). **Auth** — none required. Success `204`; the session row is deleted and the cookie cleared (`Max-Age=0`). Idempotent: with no session it still answers `204`. No error but the baseline.

### 3.7 Generic collections `/v1/{collection}`

**Purpose** — the paged, filterable record API of DATA-002…004 for the eight collections `banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments`. The path segment is the schema's collection key **verbatim** (`menu_items`, with the underscore — a deviation from kebab-case so the registry maps one to one). **Traces to** — DATA-001…005, DATA-007, AUTH-004…007, MEET-002, MEET-004, DRNK-002.1/DRNK-005, BILL-006, SURV-004.2.

| Method and path | Success | Notes |
|---|---|---|
| `GET /v1/{collection}` | `200` `{items,total,page,limit}` (§2.4) | Scoped by the table below |
| `GET /v1/{collection}/{id}` | `200` the record | `404` when absent **or not visible** |
| `POST /v1/{collection}` | `201` + `Location`, the record | server makes `id`, `created_at`, `updated_at` |
| `PUT /v1/{collection}/{id}` | `200` the record | **merge** semantics: omitted fields are unchanged, a `null` clears a nullable field (a deviation from "PUT replaces": DATA-004 names `PUT` and the frontend `saveRecord` sends loaded records, which cannot carry the internal columns) |
| `DELETE /v1/{collection}/{id}` | `204` | Admin only; no cascade beyond the ERD's `ON DELETE` |

**Scope (read) and who may write.** The registry holds both; feature routes in §3.8–3.18 own every write that is not an Admin's, and they are mounted explicitly so they win over this generic pattern.

| Collection | Read | Write by Admin | Write by others |
|---|---|---|---|
| `banks` | anyone, all fields | all (`name`, `bin`) | none (`403`/`401`) |
| `venues` | anyone | all | `POST` by an Organizer: `name`, `area` only; the server sets `kind = coffee` and `created_by` = caller (MEET-001.2). `PUT`/`DELETE`: `403` (MEET-004 AC-4). |
| `menu_items` | anyone | all | `POST` by an Organizer **only** when the venue's `created_by` is the caller **and** the caller organises a meetup whose `venue` or `venue_options` holds that venue; else `403` (DRNK-005.2, AC-4). `PUT`/`DELETE`: `403`. |
| `members` | anyone, non-private fields; the member and Admin also see private ones | all schema fields, `POST` included (no password: that member cannot sign in until one is set, §9 Q2) | `PUT /v1/members/{id}` by **the member themself**, fields `name`, `avatar`, `reminder_channel`, `bank_bin`, `account_no`, `account_name` only (AUTH-004…006; `email` and `joined` are Admin-only: `403 PERMISSION_DENIED` naming the field); another Organizer's record → `403` (AUTH-004 AC-4). `POST`/`DELETE`: `403`. |
| `meetups` | `scope=mine` (default): meetups the caller organises or has a response in; `404` on `GET /{id}` otherwise. `scope=all`: Admin only. Each record carries the computed fields of §2.7. | all schema fields | `POST` (§3.8), `PUT` (§3.8), lock routes (§3.9). `DELETE`: `403`. |
| `responses` | Participant rows of meetups the caller organises, plus the caller's own; `reminder_contact` only to its owner, the organizer, Admin. `scope=all`: Admin. | all | `POST` (§3.12), `PUT` (§3.13). `DELETE`: `403`. |
| `orders` | every line of a meetup the caller is a Participant of (DRNK-003.2 shows others' lines read-only). `scope=all`: Admin. | all; `amount` is always server-priced | `POST`/`PUT`/`DELETE` (§3.16) |
| `payments` | the organizer of the meetup sees all its rows; a Member sees only rows with `member` = themself (BILL-006); `scope=all`: Admin | all except `amount`/`paid_at` (server-set) | `PATCH` and the bill save (§3.18). `POST`/`PUT`/`DELETE`: `403`. |

A Guest has no access to the generic routes: guests use §3.10–3.16 with their token. Anonymous callers get `401` on `meetups`, `responses`, `orders`, `payments`.

`scope` (`mine` | `all`, default `mine`, accepted on `meetups`, `responses`, `orders`, `payments` lists) exists so the default never widens: omitting it can only narrow. The management area (`/admin/data/*`) sends `scope=all`; an Organizer sending it gets `403`.

**Writable fields.** Admin: every schema field of the collection except those marked readonly (`updated_at`, `paid_at`, `payments.amount`) and `orders.amount`. `PUT` of a `ref:` field must name an existing row. Not writable by anyone through this API: `members.password_hash`, `members.role`, `venues.created_by`, `responses.token_hash`, `orders.response`, `payments.response`, `position`. Deleting a row the ERD restricts (`members` organising a meetup, `venues` holding a meetup, `menu_items` with orders) → `409 CONFLICT` `IN_USE`.

**Computed fields on `meetups`** (`organizer_name`, `venue_name`, `venue_area`, `counts`) are read-only extras; they are also sortable as `invited_n` and filterable by none. Default `q` fields for `meetups` are `name` and `description`; default sort for a Member's list is `-date, id` (newest day first, MEET-002.2); a stage sorts by journey order, not alphabetically.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | A protected read, or any write without a session (checked before the body is read; a write to an existing record with no session is never accepted, DATA-004.6) |
| `PERMISSION_DENIED` | 403 | The caller may read but not write this collection/field/record per the table; `scope=all` by a non-Admin; `PUT` to another member |
| `NOT_FOUND` | 404 | Unknown id, or one the caller may not read |
| `VALIDATION_FAILED` | 422 | A value over `max`, missing `required`, outside `options`, a dangling `ref:`, an unknown/unsortable/unfilterable query name (`UNKNOWN_FIELD`), bad `page`/`limit`, **an undefined body field** (`UNKNOWN_FIELD`, §2.5 deviation) |
| `CONFLICT` | 409 | A unique rule (`email`, `bin`, `invite_code`) or `IN_USE` on delete |
| `RATE_LIMITED` | 429 | Only the public creates of `responses` and `orders` (§3.12, §3.16) |

**Notes** — every write stamps `updated_at`; two writes to one record: last write wins. A write by an Admin session is never rate limited. Search without an index is a scan of ≤ 10⁵ rows (`erd.md` §5 #15).

### 3.8 Meetups — create and edit

**`POST /v1/meetups`** — **Purpose** MEET-001: create a meetup and its invite code. **Auth** Organizer or Admin. An Admin posting `status`, `invited` and the other server-set fields is handled by the generic registry (§3.7); the body below is the Organizer's.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `name` | string | yes | 1–80 |
| `description` | string | no | ≤ 600, default `""` |
| `slots` | LocalDateTime[] | yes | 1–20, each a valid `YYYY-MM-DDTHH:mm`, unique |
| `venue_options` | string[] | no | ≤ 20 existing venue ids, unique; default `[]` |
| `organizer` | string | no | **accepted and discarded** (§2.5); the stored organizer is the session's member |

Success `201` + `Location: /v1/meetups/{id}` → `Meetup`. The server sets `status = surveying`, `organizer` = caller, `date` = first slot's day, `invited = 0`, `guests = 0`, `orders_locked = false`, bill fields `0`, `split_mode = by_order`, `venue`, `chosen_slot`, `paid_by` null, and `invite_code`: 10 characters from a 32-letter alphabet drawn from `crypto/rand` (50 bits, ≥ 8 characters, unique — a collision retries up to 3 times, then `500`). A half-filled slot row is dropped by the frontend, not sent.

Errors: `401` (no session); `422` (`name` `REQUIRED`/`TOO_LONG`, `description` `TOO_LONG`, `slots` `REQUIRED`/`TOO_MANY`/`INVALID_FORMAT`/`DUPLICATE`, `venue_options` `REF_NOT_FOUND`/`TOO_MANY`/`DUPLICATE`).

**`PUT /v1/meetups/{id}`** — **Purpose** MEET-004.1: change a meetup. **Auth** the meetup's organizer, or Admin (all schema fields via the registry). **Body (organizer)**: any of `name`, `description`, `slots`, `venue_options` (same constraints). Success `200` `Meetup`. When `slots` changes: only while `status = surveying`, no proposed slot a response has voted for may be removed (`409 STAGE_NOT_ALLOWED`), and `date` is recomputed to the first slot's day. Stage, lock fields, bill fields and `invited` are not in the body (`400 UNKNOWN_FIELD`).

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session |
| `NOT_FOUND` | 404 | Not a Participant (MEET-004.2) |
| `PERMISSION_DENIED` | 403 | A Participant who is not the organizer (MEET-004 AC-1) |
| `VALIDATION_FAILED` | 422 | As create |
| `CONFLICT` | 409 | `STAGE_NOT_ALLOWED`: `slots` changed after the stage left `surveying` or would drop a voted slot |

Reads of one meetup and the list are §3.7 (`GET /v1/meetups`, `GET /v1/meetups/{id}`), with the computed fields.

### 3.9 Meetups — lock time and café, lock orders

**`POST /v1/meetups/{id}/lock`** — **Purpose** SURV-007: lock the final time and café. **Traces to** SURV-007. **Auth** the organizer or Admin.

Request `{ "slot": LocalDateTime, "venue": string }`, both required. Success `200` `Meetup`. Rules: `slot` ∈ the meetup's `slots` and `venue` ∈ `venue_options` (every venue when `venue_options` is empty), else `422 NOT_IN_SET`; sets `chosen_slot`, `venue`, `date` = the slot's day and moves `surveying → locked`; a second lock while orders are open replaces the three values and keeps the stage (`locked` or `ordering`), recording no history. Free-slot votes close (§3.13).

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | Not a Participant |
| `PERMISSION_DENIED` | 403 | Participant who is not the organizer / Admin (SURV-007 AC-5) |
| `VALIDATION_FAILED` | 422 | `slot` or `venue` missing; `slot`/`venue` `NOT_IN_SET` (AC-3, AC-4) |
| `CONFLICT` | 409 | `ORDERS_LOCKED` — orders are already locked, a re-lock is refused (AC-6) |

**`POST /v1/meetups/{id}/order-lock`** — **Purpose** DRNK-003.3: press "Lock orders"; final, there is no unlock route. **Auth** organizer or Admin. Empty body `{}` (anything else `400`). Success `200` `Meetup` with `orders_locked = true`, and `locked → ordering`. The handler takes `SELECT … FROM meetups WHERE id = $1 FOR UPDATE` in the transaction; order writes take `FOR SHARE` on the same row (`erd.md` §3.8), so an order and the lock never interleave: an order that commits before the lock is kept, one after is refused. Idempotent: locking an already locked meetup answers `200` unchanged.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` / `PERMISSION_DENIED` | 404 / 403 | Not a Participant / not the organizer (DRNK-003 AC-7) |
| `CONFLICT` | 409 | `VENUE_NOT_LOCKED` — the meetup has no café (DRNK-003 AC-6) |

### 3.10 `GET /v1/invites/{code}` — the invite page

**Purpose** — everything `/join/:code` needs in one read, for a Guest, a Member or Anonymous. **Traces to** — SURV-001, SURV-003.1, SURV-005, DRNK-002.1/DRNK-002.5, BILL-007, BILL-008. **Auth** — none; the code is the capability. A valid `X-Guest-Token` or session adds the caller's own part (`me`).

```json
{
  "meetup": { "id": "m-14", "name": "Friday coffee", "description": "", "status": "locked",
    "organizer_name": "Linh Nguyen", "slots": ["2026-12-30T15:00"], "chosen_slot": "2026-12-30T15:00",
    "orders_locked": false },
  "venue": { "id": "v-3", "name": "Cà phê Muối", "area": "District 1" },
  "menu": [ { "id": "mi-1", "name": "Cà phê muối", "kind": "coffee", "price_m": 45000, "price_l": 52000 } ],
  "me": {
    "response": null,
    "orders": [],
    "order_total": 0,
    "payment": null
  }
}
```

| Field | Type | Nullable | Description |
|---|---|---|---|
| `meetup` | object | no | Public facts only (`id`, `name`, `description`, `status`, `organizer_name`, `slots`, `chosen_slot`, `orders_locked`): no bill figures, no `invited`, no `invite_code`, no `organizer` id |
| `venue` | `{id,name,area}` | yes | Null until a café is locked |
| `menu` | MenuItem[] | no | The locked café's menu in file order; `[]` while no café is locked or the menu is empty |
| `me.response` | `Response` | yes | The caller's own answer (a Guest by token, a Member by `member` = themself); null when none. Includes the caller's own `reminder_contact`. |
| `me.orders` / `me.order_total` | Order[] / Money | no | The caller's own lines and total |
| `me.payment` | `{id, amount, status, payer_name, has_bank}` | yes | The caller's own share once a split is saved; `has_bank` says whether a QR can be drawn (the QR itself is §3.18); null before |

Errors: `404 NOT_FOUND` for an unknown or malformed code (the page shows "This invite link is not valid"). Notes: no other person's answer, line or share is ever returned here; an unknown or non-matching `X-Guest-Token` yields `me` empty, not an error.

### 3.11 `GET /v1/invites/{code}/calendar.ics` — Add to my calendar

**Purpose** — download the locked slot as a calendar file; no Google account involved. **Traces to** — BILL-007, MEET-003.1, MEET-003 AC-4. **Auth** none (the code is the capability; the organizer uses the code from their meetup). Success `200`, `Content-Type: text/calendar; charset=utf-8`, `Content-Disposition: attachment; filename="<slug>.ics"`: one `VEVENT` with `SUMMARY` = meetup name, `DTSTART;TZID=Asia/Ho_Chi_Minh` = `chosen_slot` (a one-hour event), `LOCATION` = "<café name>, <area>", `DESCRIPTION` = description, stable `UID` = `<meetup id>@chot`. Errors: `404 NOT_FOUND` unknown code; `409 CONFLICT` `TIME_NOT_LOCKED` when no time is locked (the button is disabled before that).

### 3.12 `POST /v1/responses` — answer the survey

**Purpose** — create the caller's answer in the invite's meetup. **Traces to** — SURV-001.5, SURV-002, DATA-005. **Auth** — Anonymous (a Guest) or Member. Without a session: rate limited 20/hour per address. Sent with an Admin session the registry handles it (§3.7).

| Field | Type | Required | Constraints |
|---|---|---|---|
| `invite_code` | string | yes | An existing meetup's code |
| `name` | string | yes | 1–80 |
| `rsvp` | enum | yes | `going` or `not_going` (`pending` is refused: "Choose Going or Not going") |
| `free_slots` | LocalDateTime[] | no | ⊆ the meetup's `slots`, ≤ 20; must be `[]` when `not_going`, and `[]` once a time is locked (votes are closed) |
| `area` | string | no | ≤ 60 |
| `budget` | Money or null | no | one of `40000`, `50000`, `60000` from the form; any whole VND ≥ 0 is stored (the form restricts, the API does not) |
| `favourites`, `allergies` | string | no | ≤ 120 each |

Success `201` + `Location: /v1/responses/{id}` → `Response` plus, **for a Guest only**, `"personal_token": "<token>"` — returned this once, never again. A Member's answer has `member` = their id, no token, and is edited through the session. `rsvp = not_going` stores no free slots.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | Unknown `invite_code` |
| `VALIDATION_FAILED` | 422 | `name` `REQUIRED`/`TOO_LONG`; `rsvp` `NOT_ALLOWED_VALUE`; `free_slots` `NOT_IN_SET` or non-empty with `not_going`; `area`/`favourites`/`allergies` `TOO_LONG` |
| `CONFLICT` | 409 | `ALREADY_ANSWERED` — a signed-in Member already has an answer in this meetup (use `PUT`); `SLOTS_CLOSED` — a non-empty `free_slots` after the time is locked |
| `RATE_LIMITED` | 429 | 21st sessionless answer in an hour |

Notes — two guests answering at once both store; one never overwrites another.

### 3.13 `PUT /v1/responses/{id}` — edit your own answer

**Purpose** — change the caller's own answer, the RSVP buttons on the meetup page, and the reminder choice. **Traces to** — SURV-003, SURV-004, MEET-003.6, DATA-005. **Auth** — the answer's own token (`X-Guest-Token`) **or** the Member it belongs to; nobody else (an Organizer cannot edit a guest's answer); Admin through the registry.

Body (all optional, omitted = unchanged): `name` (1–80), `rsvp` (`going`\|`not_going`), `free_slots`, `area`, `budget`, `favourites`, `allergies` as §3.12, plus `reminder_channel` (`email`\|`zalo`\|null) and `reminder_contact` (string ≤ 120 or null). A non-null channel needs a non-empty contact in the same or the stored row (`422 REQUIRED` on `reminder_contact`). Success `200` `Response` (with the caller's own `reminder_contact`). `rsvp → not_going` empties `free_slots`. After the time is locked, `free_slots` may be omitted or equal to the stored value; any other value is `409 SLOTS_CLOSED` and nothing is stored; RSVP, area, budget, favourites, allergies and the reminder still change.

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | No token and no session, a token of another response, a session that does not own it (SURV-003 AC-2, AC-3) — nothing changes |
| `NOT_FOUND` | 404 | No such response id |
| `VALIDATION_FAILED` | 422 | As §3.12 field rules; `reminder_contact` missing for a channel |
| `CONFLICT` | 409 | `SLOTS_CLOSED` |

### 3.14 `GET /v1/meetups/{id}/survey-results`

**Purpose** — the Organizer's aggregate by time slot. **Traces to** — SURV-006. **Auth** — the organizer or Admin.

```json
{
  "meetup_id": "m-14", "invited_n": 7, "responses": 4, "going": 3, "not_going": 1,
  "easiest_area": { "area": "District 3", "count": 2 },
  "budget": { "min": 40000, "max": 60000, "bands": [
    { "band": "under_45000", "count": 1 }, { "band": "from_45000_to_55000", "count": 1 }, { "band": "from_55000", "count": 1 } ] },
  "slots": [ { "slot": "2026-12-30T15:00", "free": 3, "people": 3, "names": ["An","Binh","Chi"], "is_best_fit": true } ],
  "areas": [ { "area": "District 3", "count": 2 } ],
  "preferences": [ { "response": "r-1", "name": "An", "favourites": "Cà phê muối", "allergies": "peanuts" } ]
}
```

`slots` is in the meetup's proposed order; `people` = answers that are not `not_going`; `free` = of those, the ones who listed the slot; `is_best_fit` on the slot with the most `free`, the earliest on a tie, and on none when no one voted. `easiest_area`, `budget.min/max` are null with no data. Figures equal the stored responses; the server computes them in one query set (≤ 500 ms p95 at 200 responses).

Errors: `401`; `404` a meetup the caller cannot read at all; `403 PERMISSION_DENIED` a Participant who does not organise it (SURV-006.7, AC-9). An empty meetup answers `200` with zero counts and `slots` listed with `free: 0`.

### 3.15 `GET /v1/meetups/{id}/reminders`

**Purpose** — the reminder schedule card. **Traces to** — SURV-008. **Auth** — organizer or Admin.

Success `200`: `{ "state": "waiting" | "scheduled", "entries": [ {"key": "day_before", "at": "2026-12-29T15:00", "by_email": 2, "by_zalo": 1}, {"key": "hour_before", "at": "2026-12-30T14:00", "by_email": 2, "by_zalo": 1} ], "due": ["An","Binh"] }`. `waiting` (no locked time): `entries` `[]`, `due` `[]`. `at` is the locked slot minus 24 h / 1 h computed on the wall-clock text with `bizclock`, no zone shift (SURV-008 AC-4: `01-01T00:30` → `12-31T00:30`). The count is over responses with `rsvp = going`; channel = the response's, else the member's account, else `email`. Contacts are never returned. **Nothing is sent**: the card's fixed line "Nothing has been sent yet: sending reminders is not switched on." is frontend copy. Errors: `404`, `403` as §3.14.

### 3.16 Drink lines — `POST /v1/orders`, `PUT /v1/orders/{id}`, `DELETE /v1/orders/{id}`

**Purpose** — a person adds, changes and removes only their own lines until orders are locked. **Traces to** — DRNK-002, DRNK-003, DATA-005. **Auth** — a Guest (`X-Guest-Token`) or a Member; Admin through the registry (§3.7). The owner is the caller's `responses` row in that meetup (a Guest's token row, or the Member's own row) — a person with **no** response, or with `rsvp` other than `going`, cannot order.

**`POST /v1/orders`** — rate limited 20/hour per address when sessionless.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `meetup` | string | yes | Must be the meetup of the caller's response (a Guest's token fixes it) |
| `item` | string | yes | A `menu_items` row of the meetup's locked venue |
| `size` | enum | no, default `M` | `M` or `L`; `L` needs `price_l` not null |
| `sugar` | enum string | no, default `"50"` | `"0"`,`"30"`,`"50"`,`"70"`,`"100"` |
| `ice` | enum | no, default `regular` | `none`,`less`,`regular` |
| `note` | string | no | ≤ 120 |
| `qty` | integer | no, default 1 | 1–9 |
| `amount` | Money | no | **accepted and discarded** (§2.5): the server stores `price(size) × qty` read from `menu_items` inside the transaction, a snapshot |

Success `201` + `Location` → `Order`; `name` is the response's name; `member` is set for a Member, null for a Guest (the line is tied to the guest through the internal `response` column). In one transaction: `SELECT … FROM meetups WHERE id = $1 FOR SHARE`; refuse when `orders_locked`; the first line of a `locked` meetup moves it to `ordering`.

**`PUT /v1/orders/{id}`** — body: any of `item`, `size`, `sugar`, `ice`, `note`, `qty` (same rules); the amount is re-priced. `200` `Order`. **`DELETE /v1/orders/{id}`** — `204`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No token and no session |
| `PERMISSION_DENIED` | 403 | Another person's line (DRNK-003 AC-1); a person with no response, or whose `rsvp` is `not_going`/`pending` (`details[0].code = NOT_GOING`, DRNK-002 AC-10); a `meetup` that is not the caller's |
| `NOT_FOUND` | 404 | Unknown meetup, item or line id |
| `VALIDATION_FAILED` | 422 | `item` not on this venue's menu (`REF_NOT_FOUND`); `size` `NOT_ALLOWED_VALUE` or `L` not offered; `sugar`/`ice` not in their list; `note` over 120 (`TOO_LONG`, names `note`); `qty` outside 1–9 (`OUT_OF_RANGE`) |
| `CONFLICT` | 409 | `ORDERS_LOCKED` — message "Orders are locked. Ask the organizer if something has to change." (create, change and delete alike); `VENUE_NOT_LOCKED` — the meetup has no café yet |
| `RATE_LIMITED` | 429 | 21st sessionless create in an hour |

### 3.17 `GET /v1/meetups/{id}/order-summary`

**Purpose** — the figures and tables of the Drinks page. **Traces to** — DRNK-001, DRNK-004. **Auth** — any Participant (others' lines are already readable by Participants, §3.7; nothing here is private).

```json
{ "meetup_id": "m-14", "orders_locked": false, "lines": 6, "drinks_ordered": 8, "order_total": 140000,
  "going": 5, "people_ordered": 3, "still_to_order": [ { "name": "An", "member": "m-2" } ],
  "by_person": [ { "person_key": "member:m-2", "name": "Linh", "member": "m-2", "drinks": 2, "amount": 90000 } ],
  "by_drink": [ { "item": "mi-1", "name": "Cà phê muối", "m": 3, "l": 1, "qty": 4, "amount": 190000 } ] }
```

`lines` = number of order rows; `drinks_ordered` = Σ `qty`; `going` = responses with `rsvp = going`; `still_to_order` = Going people with no line, so empty means everyone has ordered; `by_person` and `by_drink` each sum to `order_total`. `person_key` is `member:<id>`, else `response:<id>`, else `name:<name>` — the stable identity reused by the billing routes. With no orders the arrays are `[]` and the figures `0`. Errors: `401`; `404` for a meetup the caller does not take part in.

### 3.18 Billing

Identity of a person in a split is `person_key` (§3.17): `member:<id>`, else `response:<id>`, else `name:<name>`. **The people of a split** are everyone with an order line, plus everyone already holding a payment row, plus the payer — the set never shrinks, and the payer always has a row even when they ordered nothing (BILL-002.4). The grand total is `max(0, bill_total + bill_shipping − bill_discount + bill_tip)`.

**Share formulas** (BILL-002.2; the server is the only place they are computed — the frontend takes them from the preview): *by_order* — pool = `max(0, bill_total − bill_discount + bill_tip)`; a person's share = pool × their ordered amount ÷ everyone's ordered amount + `bill_shipping` ÷ number of people. *equal* — grand total ÷ number of people. *custom* — the typed `shares`. In the first two modes every non-payer share is rounded to the nearest 1.000 ₫ (half up) and the payer's share is `grand total − Σ others`, never below 0, so the shares sum exactly to the grand total. In *custom* the shares are taken as typed and must sum exactly to the grand total (`SHARES_MISMATCH` otherwise).

**`GET /v1/meetups/{id}/bill`** — **Purpose** the Split-the-bill page's data (BILL-001, BILL-004, BILL-006). **Auth** any Participant, or the person who paid the venue, or a person holding a payment. Success `200`:

```json
{ "meetup_id": "m-14", "bill_total": 500000, "bill_shipping": 20000, "bill_discount": 60000, "bill_tip": 10000,
  "split_mode": "by_order", "paid_by": "m-2", "payer": { "member": "m-2", "name": "Linh", "has_bank": true },
  "grand_total": 470000, "is_saved": true, "paid_so_far": 100000, "still_to_collect": 370000,
  "people_paid": 1, "people_total": 5,
  "people": [ { "person_key": "member:m-3", "name": "Tuan", "member": "m-3", "ordered_amount": 90000,
    "share": 125000, "payment": "p-9", "status": "unpaid", "paid_at": null, "is_payer": false } ] }
```

`paid_by` is null until a split is saved; `payer` then names the organizer (the default of BILL-001.2). `people[].share` is the stored payment amount when `is_saved`, else the live computation from the stored bill (all `0` for an unsaved zero bill); `payment`/`status`/`paid_at` are null before saving. **Privacy (BILL-006):** the organizer and Admin get every row; any other caller gets only their own row in `people` (one person cannot read another's payment) but all the aggregate figures; `payer` never carries bank details, only `has_bank`. Errors: `401`; `404` a meetup the caller has no part in.

**`POST /v1/meetups/{id}/split-previews`** — **Purpose** compute the shares for typed figures without storing anything, so the screen never re-implements §3.18's formulas (BILL-002.5, "n left to give out"). **Auth** organizer or Admin. Body = the body of the next endpoint, without `confirm_paid_changes`. Success `200` `{ "grand_total": 470000, "assigned": 470000, "unassigned": 0, "people": [ …as above, `payment`/`status` from storage… ] }` where `unassigned = grand_total − Σ share` (non-zero only in *custom*). Nothing is written (a `POST` because the input is a body). Errors: as the save, except `409 PAID_SHARES_WOULD_CHANGE` and the `grand_total = 0` refusal never occur.

**`PUT /v1/meetups/{id}/bill`** — **Purpose** "Save the split" / "Update the split" (BILL-003). **Auth** organizer or Admin.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `bill_total`, `bill_shipping`, `bill_discount`, `bill_tip` | Money | yes | whole VND ≥ 0, ≤ 9 007 199 254 740 991 |
| `split_mode` | enum | yes | `by_order`, `equal`, `custom` |
| `paid_by` | string | yes | an existing member id |
| `shares` | `{person_key, amount: Money}[]` | **custom only**, ≤ 100 | exactly the people of the split, each once. In `by_order`/`equal` a sent `shares` is accepted and discarded: the stored share is the server's (BILL-002 AC-8). |
| `confirm_paid_changes` | boolean | no, default `false` | the confirmation of BILL-003.2 |

Success `200` → the `bill` shape above (`is_saved: true`). In one transaction (`FOR UPDATE` on the meetup): the bill fields, `split_mode`, `paid_by` are stored; one `payments` row per person is upserted by `(meetup, member)`, `(meetup, response)` or, for a name-only line, `(meetup, name)`; the payer's row is `paid` at once with `paid_at = now`, the others `unpaid`; stage becomes `split` (`settled` if every row is paid). Re-saving keeps every existing paid mark and its time; a paid person's share changes only when `confirm_paid_changes` is true — otherwise the call is refused and nothing is stored. A change of `paid_by` unmarks the previous payer's row (they now owe) and needs the same confirmation. The sum of stored shares is checked in the transaction before commit.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` / `PERMISSION_DENIED` | 404 / 403 | Not a Participant / not the organizer or Admin (BILL-003 AC-6) |
| `VALIDATION_FAILED` | 422 | A money field missing, negative or not an integer (`REQUIRED`/`OUT_OF_RANGE`/`INVALID_TYPE`); `split_mode` `NOT_ALLOWED_VALUE`; `paid_by` `REF_NOT_FOUND`; grand total 0 (`bill_total`, `OUT_OF_RANGE`; BILL-003 AC-5); `by_order` with no order lines (`split_mode`, `NOT_ALLOWED_VALUE`); *custom* `shares` missing, with a stranger, a duplicate or a missing person, or not summing to the grand total (`shares`, `SHARES_MISMATCH`) |
| `CONFLICT` | 409 | `STAGE_NOT_ALLOWED` — the meetup is still `surveying`; `PAID_SHARES_WOULD_CHANGE` — `details` list each affected `person_key` |

**`PATCH /v1/payments/{id}`** — **Purpose** mark who has paid (BILL-004). **Auth** the meetup's organizer or Admin. Body `{ "status": "paid" | "unpaid" }`, required. Success `200` `Payment`: `paid` sets `paid_at = now` (repeating keeps the first time), `unpaid` clears it; then the meetup stage is recomputed — every row paid → `settled`, a row unpaid on a `settled` meetup → `split`. A share's amount is not changed here (only by the save above).

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` / `PERMISSION_DENIED` | 404 / 403 | Payment not visible / caller is not the organizer or Admin (BILL-004 AC-5) |
| `VALIDATION_FAILED` | 422 | `status` missing or not `paid`/`unpaid` |
| `CONFLICT` | 409 | `IS_PAYER` — the payer's own row has no mark button and cannot be unmarked |

**`GET /v1/payments/{id}/qr`** — **Purpose** the transfer QR of one share (BILL-005, BILL-008, AUTH-007.2). **Auth** the meetup's organizer, Admin, or the debtor of that payment (a Member by session, a Guest by `X-Guest-Token`); nobody else.

Success `200`: `{ "payment": "p-9", "amount": 125000, "memo": "Friday coffee Tuan", "payer_name": "Linh", "caption": "Nguyen Thi Linh, Vietcombank", "has_bank": true, "image": "data:image/png;base64,…" }`. The server builds a VietQR (NAPAS 247 / EMVCo) payload from the payer's bank `bin`, `account_no`, the stored share as the amount and the memo (diacritics folded, the meetup name truncated first so the person's name survives, ≤ 50 characters), and returns **only the picture**: the account number is inside the image, never in a text field of the answer, so reading the API does not reveal it (`overview.md` §3 *Transfer QR*). `caption` is "holder, bank name". When the payer has no bank, account number or holder: `has_bank: false`, `image` and `caption` null, and the page shows "<payer> has not added bank details yet." The amount is the stored share, so after a re-save the next read has the new amount. Generated locally; no network call.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | Neither token nor session |
| `PERMISSION_DENIED` | 403 | Another person's payment (BILL-006 AC-1) |
| `NOT_FOUND` | 404 | No such payment |
| `CONFLICT` | 409 | `IS_PAYER` — the payer owes themself nothing |

### 3.19 Habits, overview, admin figures, notifications

All five are **read-only**, computed by SQL at request time (nothing is stored twice), scoped to the caller by the server — no endpoint takes a member id, so another person's figures cannot be asked for. "Today" and every hour or month come from `internal/bizclock` (Vietnam) and from the wall-clock text, never from the server's UTC clock or a browser zone.

**`GET /v1/habits/stats`** — **Traces to** HAB-001…003. **Auth** Member. Scope = meetups the caller organises or has a response in (the "caller's meetups").

```json
{ "meetups_together": 3, "usual_start_hour": 15,
  "favourite_venue": { "venue": "v-3", "name": "Cà phê Muối", "visits": 3 },
  "most_ordered": { "item": "mi-1", "name": "Cà phê muối", "orders": 7 },
  "free_hours": [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,4,0,0,0,1,0,0,0,0],
  "venues": [ { "venue": "v-3", "name": "Cà phê Muối", "meetups": 3 } ],
  "top_drinks": [ { "item": "mi-1", "name": "Cà phê muối", "orders": 7 } ],
  "payers": [ { "name": "An", "member": "m-5", "times_paid": 2, "still_owes": 70000 } ] }
```

`meetups_together` = meetups in `split` or `settled`. `usual_start_hour` = the commonest hour of `chosen_slot` (ties: the earlier hour), null with none. `favourite_venue`/`most_ordered` null with no data (the page shows "—"); `visits` counts meetups with that `venue`; `orders` is the sum of `qty` over all order lines of the caller's meetups, ties broken by name. `free_hours` has 24 entries indexed by hour: each hour a free slot names (over the caller's meetups' responses) plus each started hour (`chosen_slot`) — `2026-12-30T00:30` is hour 0. `venues` and `top_drinks` are sorted descending and capped at 10. `payers`: one row per person (by member, else name) who paid the venue or owes, sorted by `still_owes` descending then name; `times_paid` = meetups in scope with `paid_by` = that member; `still_owes` = Σ unpaid `payments.amount` of that person in meetups the **caller organised or paid for** only. Errors: `401` only. A caller with no history gets nulls, empty arrays and 24 zeros.

**`GET /v1/habits/history`** — **Traces to** HAB-004. **Auth** Member. Query `page`, `limit` (default **8**, max 100), `sort` ∈ `date`, `name`, `total`, each optionally `-`-prefixed; default `-date`; the tiebreaker is `id`. Success `200` `{items,total,page,limit}` with `items[] = { "id", "date": LocalDate, "name", "venue_name": string|null, "paid_by_name": string|null, "total": Money|null, "status" }`; `total` is the grand total once a split is saved (`paid_by` set), else null ("—"). Only the caller's meetups are ever listed. Errors: `401`; `422` for a bad `page`/`limit`/`sort` (`UNKNOWN_FIELD`).

**`GET /v1/meetup-stages`** — **Traces to** MEET-002.1, MEET-002 AC-10. **Auth** Member. `200` `{ "total": 12, "counts": { "surveying": 2, "locked": 1, "ordering": 3, "split": 4, "settled": 2 } }` over the meetups the caller organises or answered (the same set as `GET /v1/meetups?scope=mine`, ignoring filters, so the legend does not change while filtering). Errors: `401`.

**`GET /v1/overview`** — **Traces to** OVER-001, OVER-002, SITE-001.3. **Auth** Member (an Admin gets their own meetups here; the platform is `/v1/admin/overview`). Scope = meetups the caller **organises**.

```json
{ "upcoming": { "count": 2, "next": { "id": "m-14", "name": "Friday coffee", "date": "2026-12-30" } },
  "answers": { "answered": 6, "invited_n": 8, "percent": 75 },
  "total_to_split": 770000, "still_to_collect": 200000,
  "not_paid": { "count": 2, "names": ["Chi", "Nam"] },
  "spending": [ { "month": "2026-10", "amount": 400000 }, { "month": "2026-11", "amount": 800000 } ],
  "next_meetup": { "id": "m-14", "name": "Friday coffee", "invite_code": "k3f9x2m8qa", "date": "2026-12-30", "time": "15:00",
    "venue_name": null, "going": 3, "not_going": 1, "no_answer": 1, "invited_n": 5 },
  "in_progress": [ { "id": "m-14", "name": "Friday coffee", "status": "surveying" } ],
  "stage_counts": { "surveying": 1, "locked": 0, "ordering": 0, "split": 0, "settled": 3 } }
```

Definitions: *upcoming* = `date` ≥ today and `status ≠ settled`; `next` = the earliest by `date`, then by `chosen_slot` or first slot, then `id`; null with none (`count` 0). *answers* sum `responses` and `invited_n` (= max(`invited`, responses) per meetup, `meetups` §7) over the caller's **unsettled** meetups; `percent` = round(answered ÷ invited_n × 100), `0` when `invited_n` is 0 (no division). *total_to_split* = Σ grand totals of meetups with a saved split; *still_to_collect* = Σ unpaid `payments.amount` of them; *not_paid* = number of unpaid payment rows, `names` = their distinct names, alphabetical, at most 10 (the count is the real one). *spending* = grand totals of saved splits grouped by the month of the meetup's `date`, ascending, the latest 12 months that have any. *next_meetup* = `upcoming.next` in detail (`time` = the locked slot's `HH:mm`, else the first slot's; `no_answer` = max(0, `invited_n` − going − not_going)); the sidebar's "Invite link, next meetup" card uses its `invite_code`; null with none. *in_progress* = at most 5 rows: unsettled meetups by nearest `date` first, then, if there is room, the latest settled meetup (`status: "settled"`, shown "Complete!"). *stage_counts* over all the caller's organised meetups. Errors: `401`.

**`GET /v1/notifications`** — **Traces to** SITE-001.6. **Auth** Member. `200` `{ "unpaid_payments": 3 }`: unpaid `payments` rows of meetups the caller organises **or paid the venue for**, never another organizer's. Read on every signed-in page load (`erd.md` §5 #9). Errors: `401` (the shell then sends the visitor to `/sign-in`).

**`GET /v1/admin/overview`** — **Traces to** OVER-003. **Auth** Admin; checked on the server.

```json
{ "meetups": 40, "members": 25, "active_organizers": 9, "responses": 180, "orders": 310,
  "money_split": 4000000, "collected_percent": 75, "outstanding": 100000,
  "meetups_per_month": [ { "month": "2026-11", "count": 12 } ],
  "meetups_by_stage": { "surveying": 5, "locked": 3, "ordering": 4, "split": 8, "settled": 20 },
  "busiest_organizers": [ { "member": "m-2", "name": "Linh Nguyen", "meetups": 9 } ] }
```

Platform-wide. `money_split` = Σ grand totals of saved splits; `collected_percent` = round(paid ÷ all payment amounts × 100), `0` with no payments; `outstanding` = unpaid sum; `busiest_organizers` = top 5 by meetups, descending, ties by name. Errors: `401`; `403 PERMISSION_DENIED` for an Organizer (OVER-003 AC-7).

## 4. Asynchronous work

None. The design's reminders by email or Zalo and the Google Calendar event with email invites are AFTER LAUNCH and **not built**: this release stores only the reminder channel and contact on `responses`/`members` and shows the schedule (§3.15); nothing is queued, scheduled or sent, so there is no job, queue, retry or dead letter to specify. The only background activity is housekeeping inside the request that needs it: expired `sessions` rows are deleted at sign-in; the seed and the starting accounts run once at start-up (idempotent: `seed_runs`, upsert by email). When reminders are built after launch they are a new section here and an additive change.

| Name | Trigger | Payload | Retry | Backoff | Dead letter | Idempotent |
|---|---|---|---|---|---|---|
| (none) | | | | | | |

## 5. External integrations

None are called in this release. Every piece that looks like one is computed inside the service:

| System | Purpose | Protocol | Timeout | Retry | On failure | Secrets |
|---|---|---|---|---|---|---|
| PostgreSQL 16 | all state | pgx pool | statement and request context 5 s; health ping 2 s | none inside a request (a failed write is reported, never retried silently) | `UNAVAILABLE` 503 when the connection is refused or the pool is closed, `INTERNAL` 500 for a failed query; the page shows its error state and keeps the user's input | `DATABASE_URL` (injected by compose/runtime) |
| VietQR image | transfer QR | in-process encoding of the NAPAS 247 payload; **no call** to a bank or to vietqr.io | n/a | n/a | An encoding error is `INTERNAL`; a missing bank detail is not an error (`has_bank: false`) | none |
| `.ics` | Add to my calendar | in-process text | n/a | n/a | n/a | none |
| Picture files | uploads | local disk (`UPLOAD_DIR`) or the host in `STORAGE_URL` | 10 s per upload | none | `INTERNAL`; the form shows the error and keeps the old picture | none |
| Google Calendar event and invites, email and Zalo reminders | AFTER LAUNCH | **not built** | | | The design draws "Create the Google Calendar event" inside `<AfterLaunch>`: "Coming soon", inert; no key is requested | none now |

No `request_setup` step is needed: there is no webhook, redirect URI or sender address to register.

## 6. Non-functional targets

| Aspect | Target |
|---|---|
| p95 latency, list of 12 records (`GET /v1/{collection}`) | ≤ 500 ms on the seeded data (DATA §6) |
| p95, meetups list at 1 000 meetups | ≤ 500 ms (MEET §6) |
| p95, survey results at 200 responses | ≤ 500 ms (SURV §6) |
| p95, `overview`, `admin/overview` at 1 000 meetups | ≤ 1 s (OVER §6) |
| p95, `habits/stats` at 500 meetups | ≤ 1 s (HAB §6) |
| p95, save a split of 20 people | ≤ 2 s (BILL §6) |
| p95, add or change an order line | ≤ 1 s (DRNK §6) |
| Availability | single instance; `/healthz` gates traffic; restart-safe (no in-memory state but rate-limit counters) |
| Rate limits | §2.6 |
| Payload cap | JSON 1 MiB (`apikit.MaxBody`); picture 5 MB |
| Inbound timeout | 15 s per request (`http.Server` read/write timeouts), handlers observe the request context |

## 7. Observability

- One structured log line per request: `request_id`, method, route pattern (not the raw path — invite codes and tokens are in paths and headers), status, duration, identity kind (`member`/`guest`/`anonymous`) and member id.
- Metrics per route pattern: request rate, error rate by `code`, duration histogram; plus counters for 429s.
- Never logged: passwords, `chot_session`, `X-Guest-Token`, `personal_token`, invite codes, `reminder_contact`, bank numbers, full request or response bodies, and the QR payload.

## 8. Contract evolution

This is the first version; nothing is deprecated.

| Change | Additive or breaking | Migration path |
|---|---|---|
| New optional request field, new response field, new endpoint, new optional query parameter, relaxing a rule | Additive | Ship; clients ignore unknown **response fields** |
| A new value in any closed enum (`status`, `rsvp`, `split_mode`, `details[].code`, `kind`, …) | **Breaking** — the frontend switches on them | Deploy backend and frontend together; the frontend's switch has a safe default for unknown values from the release that adds it |
| Accepting an `Idempotency-Key` on `POST /v1/orders` and `POST /v1/responses` | Additive | Optional header |
| Reminders sending, Google Calendar event, an unlock-orders route | Additive (new endpoints/fields) | Each is its own story after launch |
| Replacing `{items,total,page,limit}` by cursor pages | Breaking | New major version `/v2` for the affected lists; not planned |

## 9. Open questions

| # | Question | Owner | Blocking |
|---|---|---|---|
| 1 | **Rounding surplus.** If the non-payers' shares, each rounded up to 1.000 ₫, add up to more than the grand total, the payer's share would be negative. BILL-002.2 says "never below 0" *and* "shares add up". Default written into the build: the payer takes 0 and the surplus is removed from the largest non-payer shares in 1.000 ₫ steps so the sum stays exact. | PM | no |
| 2 | A member added in the management area (`POST /v1/members` by Admin) has no password and cannot sign in; no route sets one and no password reset is in the brief (AUTH §7). Default: not built; the Admin gives a starting account through `ADMIN_*`/`ORGANIZER_*` or the seed. | PM | no |
| 3 | `most_ordered` and `top_drinks` count cups (Σ `qty`) over every line of the caller's meetups, not only the caller's own lines (HAB §4 "from the caller's meetups"). | PM | no |
| 4 | Undefined fields are 400 `UNKNOWN_FIELD` on typed routes and 422 on the generic collection writes (DATA-004 AC-6/AC-7 fix the 422). Test cases for the typed routes must expect 400. | TL (decided) | no |
| 5 | Admin tables must send `scope=all`; the data-layer story updates `src/data/index.ts` and the admin `ListPage` accordingly. | TL → Dev | no |

## 10. Traceability

Every SRS requirement that reads or writes data maps to at least one endpoint; every endpoint traces back to a requirement.

| Requirement | Endpoint(s) |
|---|---|
| AUTH-001 sign up | §3.3 |
| AUTH-002 sign in / out / current | §3.4, §3.5, §3.6 |
| AUTH-003 role gating | §2.2 enforcement; `403` on §3.7 (`scope=all`), §3.19 `admin/overview`; `/sign-in` redirect is `401` from §3.5 |
| AUTH-004 / 005 / 006 profile, reminder channel, bank details | §3.7 `PUT /v1/members/{id}` (self) and `GET /v1/banks` |
| AUTH-007 bank and contact privacy | §2.7 private fields, §3.7 `members`, §3.18 QR (image only) |
| DATA-001, 002, 003, 004 | §3.7 |
| DATA-005 public add with rate limit | §3.12, §3.16, §2.6 |
| DATA-006 picture upload | §3.2 |
| DATA-007 frontend data layer | consumes §3.2, §3.7 (client-side; no endpoint of its own) |
| MEET-001 create | §3.8 `POST /v1/meetups`; inline café = §3.7 `POST /v1/venues` |
| MEET-002 list | §3.7 `GET /v1/meetups`, §3.19 `meetup-stages` |
| MEET-003 meetup page | §3.7 `GET /v1/meetups/{id}` (counts), §3.11 (calendar), §3.13 (own RSVP buttons), §3.15, §3.17 (drinks ordered via `counts`) |
| MEET-004 who may change | §3.8 `PUT`, §3.7 `venues` |
| SURV-001, 002, 003 invite page and answers | §3.10, §3.12, §3.13 |
| SURV-004 reminder choice | §3.13 (`reminder_channel`, `reminder_contact`), §3.10 `me.response` |
| SURV-005 lower sections of the invite page | §3.10 (`menu`, `me`) |
| SURV-006 results | §3.14 |
| SURV-007 lock | §3.9 |
| SURV-008 reminder schedule | §3.15 |
| DRNK-001 drinks page | §3.17, §3.7 `GET /v1/meetups` |
| DRNK-002 pick a drink | §3.16, §3.10 `menu` |
| DRNK-003 own lines and lock | §3.16, §3.9 `order-lock` |
| DRNK-004 totals | §3.17 |
| DRNK-005 add a drink to the menu | §3.7 `POST /v1/menu_items` |
| BILL-001, 002, 003 bill, split, save | §3.18 `GET bill`, `split-previews`, `PUT bill` |
| BILL-004 mark paid | §3.18 `PATCH /v1/payments/{id}` |
| BILL-005 transfer QR | §3.18 `GET /v1/payments/{id}/qr` |
| BILL-006 who may read | §3.18 privacy rules, §3.7 `payments` |
| BILL-007 add to my calendar | §3.11 |
| BILL-008 your share on the invite page | §3.10 `me.payment`, §3.18 QR |
| HAB-001, 002, 003 | §3.19 `habits/stats` |
| HAB-004 | §3.19 `habits/history` |
| OVER-001, 002 | §3.19 `overview`, §3.15 |
| OVER-003 | §3.19 `admin/overview` |
| SITE-001 shell | §3.5 (name, role, avatar), §3.19 `notifications` (bell), `overview.next_meetup.invite_code` (sidebar card); search is a link to `/meetups?q=` |
| **Presentation only — no endpoint** | SITE-002 footer, SITE-003 public shell and auth frame, SITE-004 policy pages, SITE-005 not-found page, SITE-006 "Coming soon" wrapper, SITE-007 call and Zalo dock, SITE-008 words, colours and formats; the Google Calendar event button (AFTER LAUNCH); the "Reminders are not switched on" line; the charts' drawing and the stage legend's colours |

Every endpoint above traces to a row of this table; `GET /healthz` traces to `overview.md` §3, and `GET /v1/files/{name}` to DATA-006.2.

