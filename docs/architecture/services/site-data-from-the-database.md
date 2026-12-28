# Services — Site data from the database

Story: `docs/data/stories/site-data-from-the-database.md` · Requirements: DATA-001 … DATA-007 · Extends project `services.md` §2.4, §2.5, §2.6, §3.2 and §3.7; changes none of their shapes. Paths are written as the backend mounts them: `/v1/...`, no `/api` prefix.

## 1. Decisions and conflicts

Where the story, the SRS and the merged project contract disagree, this is the ruling. Each is binding on the backend and frontend pull requests.

| # | Conflict | Ruling | Rejected alternative and why |
|---|---|---|---|
| 1 | **Who may read.** Project `services.md` §3.7 scopes `meetups`, `responses`, `orders`, `payments` reads by session (anonymous gets 401). The story gives this module only a session seam, with no sessions yet, and SC-22/SC-23 read a meetup with no scoping. | **Interim open read.** Every collection's registry entry has a `Read` policy; this story sets all eight to `open`: any caller reads any row, **private fields omitted** (§3). `scope=mine\|all` is accepted and validated but changes nothing while the policy is `open`. Each owning story (`meetups`, `survey`, `drinks`, `billing`) replaces its collection's `Read` policy with the §3.7 scoping in the pull request that builds its feature, and takes over the `403` for `scope=all` by a non-Admin. | Implementing §3.7 scoping now: needs identities (`auth`) that do not exist, so the management area and every page would answer 401 for everybody until `auth` merged. Cost of the ruling: until the four owning stories land, `meetups.invite_code`, `responses` and `payments` rows are readable by anyone; nothing is published before they all land, and a merge of any of them tightens it in the same change. |
| 2 | **Anonymous add.** §3.7 says anonymous callers get 401 on `responses` and `orders`, and a guest has no generic route; the story (DATA-005) says `POST /v1/responses` and `POST /v1/orders` take no session. | **Both.** The generic `POST /v1/responses` and `POST /v1/orders` accept a caller with no session, under the public-add rules (§5), and only POST. `survey` and `drinks` later mount their typed routes (§3.12, §3.16) at the same paths — an explicit `POST /v1/orders` wins over the generic `POST /v1/{collection}` in `net/http`'s mux — and keep the same limiter and the server-set fields. | Waiting for the typed routes: SC-32…SC-35 are this story's. |
| 3 | **Seed password** (AUTH-003 AC-9 vs this story's tests). | `seed.Options.RequirePassword` is `false` here and `auth` flips it. See ERD extension §4. | — |
| 4 | **Open question 5** (project §9): the admin tables must send `scope=all`. | Done inside `src/data/index.ts` (§8), not in `ListPage`: the story forbids a component change. | Editing `ListPage`: forbidden by the story, and `scope` means nothing while reads are open. |
| 5 | **Wire nulls vs the design's records.** The project contract (§2.7) writes absent values as `null` (`venue`, `price_l`, `member`, `budget`, `paid_by`); the design's JSON omits the key, and every component was drawn against that. | The **wire carries `null`** (later stories assert it). **`src/data/index.ts` drops a key whose value is `null` on read**, so a record reaches a component exactly as the JSON gave it (§8). A clear on write is sent as `null`. | Returning missing keys: `survey`, `meetups`, `billing` tests and contracts say `null`. Auditing every component for `null`: a component change the story forbids. |
| 6 | **Test-case wording.** The test cases read `code/frontend/src/data/<name>.json` as the seed's source (deleted by this story), and SC-34's "client-sent `price`/`status`" on an order are not fields of `orders`. | The seed source after this story is `code/backend/seed/<name>.json`. On an order the client price is the schema field **`amount`**: it is accepted and discarded. A body field `price` or `status` on an order is a field the schema does not name → **422 `UNKNOWN_FIELD`** (SC-31's rule applies to every route). The tester sends `amount`. | Silently ignoring unknown fields on this one route: SC-31 forbids it. |

## 2. `GET /v1/{collection}` — the list

**Collections:** `banks`, `members`, `venues`, `menu_items`, `meetups`, `responses`, `orders`, `payments` (underscore kept). Any other name → `404 NOT_FOUND`. **Auth:** per the `Read` policy (§1 #1: open); private fields per §3.

`200`:

```json
{ "items": [ { "id": "v-hem-xanh", "name": "Hẽm Xanh Coffee", "area": "Bình Thạnh", "kind": "coffee",
               "notes": "…", "_source": "assumed", "created_at": "2026-12-20T09:00:00+07:00",
               "updated_at": "2026-12-20T09:00:00+07:00" } ],
  "total": 4, "page": 1, "limit": 12 }
```

A record carries the schema's field names, plus `id`, `created_at`, `updated_at` and, when it has one, `_source`. `position` is never returned. List fields are JSON arrays (`[]` when empty). Money and counts are JSON integers. `updated_at`, `created_at` and `paid_at` are written `+07:00` through `internal/bizclock` (project §2.1).

### 2.1 Query parameters

Every query name must be one of the rows below; **any other name is `422 VALIDATION_FAILED` with `details[0] = {field: <name>, code: "UNKNOWN_FIELD"}`**, a misspelt `pagee` included. Column and sort names come only from the registry; every value is a `$n` parameter.

| Parameter | Rule | Failure |
|---|---|---|
| `page` | Integer ≥ 1; default 1 | non-integer, < 1: 422 `INVALID_FORMAT` on `page` |
| `limit` | Integer ≥ 1; default 12; **above 100 becomes 100** and the answer says `limit: 100` | 0, negative, non-integer: 422 `INVALID_FORMAT` on `limit` |
| `sort` | `field` ascending or `-field` descending; one field; any schema field of kind text, ref, int, money, bool or instant, and `updated_at`. `ORDER BY <col> <dir> NULLS LAST, id`; `updated_at` is `updated_at <dir>, id` (served by `idx_<table>_updated_at_id`). **No `sort`: `position, id`.** | a list field, a private field (non-Admin), or any other name: 422 `UNKNOWN_FIELD` naming it (`sort=nonsense` → `nonsense`) |
| `<field>=<v>` | Filter on one schema field of kind text, ref, int, money or bool. **Repeated** (`status=locked&status=settled`) matches any. Text and ref match **exactly** (case-sensitive; the closed sets are lower-case). `bool` takes `true`/`false`; numbers are digits only | list field, instant field, private field (non-Admin) or unknown name: 422 `UNKNOWN_FIELD`; a bad number or bool: 422 `INVALID_FORMAT` naming the parameter |
| `<field>_from`, `<field>_to` | Inclusive range on a text, int, money or instant field. Text ranges compare as text, which is exact for the fixed-width dates the schema stores (`date`, `joined`, `chosen_slot`); a `_to` bound on `chosen_slot` is given as `…T23:59`. An instant takes RFC 3339 or `YYYY-MM-DD`; a date-only `_from` starts that Vietnam day and a date-only `_to` **includes** that whole Vietnam day. The exact field name wins if a field ever ends in `_from`/`_to` (none does) | as above |
| `q` | Words, whitespace-split, **every word must match** at least one searched field, ignoring case and accents: `strpos(unaccent(lower(col)), unaccent(lower($n))) > 0`. At most 100 characters and 8 words | longer: 422 `TOO_LONG` / `TOO_MANY` on `q` |
| `search` | `field,field`: the fields `q` looks in; text/longtext fields only. Absent: every text/longtext field the caller may read, except where the registry names defaults (`meetups`: `name`, `description`) | an unknown, non-text or private field: 422 `UNKNOWN_FIELD` naming it |
| `scope` | `mine` or `all`; accepted on every collection, **no effect while the `Read` policy is `open`** (§1 #1) | another value: 422 `NOT_ALLOWED_VALUE` |

**An empty value filters nothing**: `status=`, `date_from=`, `q=` and `search=` are the same as absent, and `status=a&status=` is `status=a`. A `q` on an `options` field matches the option's stored value, not its label.

`total` counts the filtered set. The count and the page are read in one `REPEATABLE READ READ ONLY` transaction so `total` and `items` agree. A `page` past the last answers `200` with empty `items` and the real `total` (the hook clamps it, §8).

Errors: `422 VALIDATION_FAILED` (above), `404 NOT_FOUND` (unknown collection), `500 INTERNAL` (a failed query), `503 UNAVAILABLE` (database refused). No `401` while reads are open.

## 3. Private fields, and `GET /v1/{collection}/{id}`

**Private fields** are the schema's `private: true` fields: `members.email`, `bank_bin`, `account_no`, `account_name`; `responses.reminder_contact`. A reader sees them only when the session (§4) is an **Admin**, or — for `members` — is that member's own record. For anyone else the **key is absent** (not `null`, not `""`), in a single record, in a list, in the `201`/`200` answer of a write, and in a response's reminder contact wherever the response is embedded. The same rule closes the side channels: a non-viewer cannot `sort` or filter by a private field, cannot name one in `search`, and the default `q` fields leave them out, so `q=gmail` can never reveal an email. `responses.reminder_contact` is further opened to its owner and the meetup's organizer by `survey`; `meetups.invite_code`'s participant-only rule is `meetups`'s. Both are added by extending the registry's `Private` set and its viewer predicate in those stories.

`GET /v1/{collection}/{id}` → `200` the record, `404 NOT_FOUND` when the id is unknown (`/v1/meetups/nope`). Same private-field rule. The id is looked up in that collection's table only.

## 4. The session seam

The generic handler never reads a cookie. It is built with an interface that `auth` implements:

```go
// internal/collections
type Caller struct {
	MemberID string // "" when there is no session
	Role     string // "", "organizer" or "admin"
}
type Sessions interface {
	// Caller returns the zero Caller (no error) for a request with no valid
	// session; an error only for an infrastructure failure (500/503).
	Caller(r *http.Request) (Caller, error)
}
```

`main` passes `collections.NoSessions{}` in this story, so every write answers 401 and every read is anonymous; `auth` replaces it with the cookie-backed implementation without touching the handler. Tests inject `collections.SessionFunc(func(*http.Request) (Caller, error))` that reads a test header, which is how SC-25…SC-27, SC-33 and SC-36 are proved before `auth` lands.

## 5. Writes

Order of checks on every write, per project §2.2: **identify** (§4) → rate limit (anonymous public add only) → **content type and body** → resolve the record (`PUT`, `DELETE`) → authorise → validate → state. **A write route resolves the session before it reads the body**, so a request with no session never causes a body to be parsed, and `PUT`/`DELETE` of an existing record with no session is `401` whether or not the id exists (no existence oracle).

| Endpoint | Success | Auth |
|---|---|---|
| `POST /v1/{collection}` | `201`, `Location: /v1/{collection}/{id}`, the stored record | Admin; **or** no session / any session, for `responses` and `orders` only (public add) |
| `PUT /v1/{collection}/{id}` | `200` the stored record | Admin |
| `DELETE /v1/{collection}/{id}` | `204`, no body | Admin |

No session → `401 UNAUTHENTICATED` (except the public add). A member session whose role is not `admin` → `403 PERMISSION_DENIED`, until an owning story names its own rule (venues `POST` by an organizer is `meetups`'s, menu items `drinks`'s, own-member `PUT` is `auth`'s): the registry's `Write` policy per collection and operation is where each adds it. A caller that fails here never has its body validated.

**Request body.** `Content-Type: application/json` (else `400 MALFORMED_REQUEST`), ≤ 1 MiB, one JSON object, read through `apikit.Decode` into a `map[string]json.RawMessage` — so the decoder cannot reject an unknown name; the **registry's** check does, with `422` (project §2.5 deviation for generic writes). Rules per body key:

| Key | Rule |
|---|---|
| A schema field | Validated by kind (below) |
| `id`, `created_at`, `updated_at`, `paid_at`, `_source` and the computed read-only extras a later story adds (`organizer_name`, `venue_name`, `venue_area`, `counts`) | **Accepted and discarded**, because `saveRecord` sends a loaded record back whole. Exceptions: `id` on `PUT` must equal the path id (else `422 NOT_ALLOWED_VALUE` on `id`); `_source` from an **Admin** is stored (`owner`, `assumed` or `web:<text>`, ≤ 120 characters, else `422 INVALID_FORMAT`) and is how the owner's records are marked `owner`; from anyone else it is discarded |
| `amount` of `orders` and `payments`, `organizer` of a `meetups` `POST` | Accepted and discarded (project §2.5): the server prices and the session decides |
| Any other name (`colour`, `price`, `status` on an order, `token_hash`, `position`, `role`, `password_hash`, …) | `422 VALIDATION_FAILED`, `details[0] = {field: <name>, code: "UNKNOWN_FIELD"}` |

**Value rules by kind** (a failure is `422` with `details[{field, code, message}]`; the top-level `message` of a single-detail 422 is `"<field>: <detail message>"`, e.g. `name: At most 80 characters.`, so `saveRecord`'s thrown `Error` names the field):

| Kind | Accepts | Codes |
|---|---|---|
| text / longtext | A string, trimmed; length in Unicode code points ≤ the schema `max` (else 80 when it has none and `kind` text, 2000 for longtext); in the closed `options` set when it has one | `TOO_LONG`, `NOT_ALLOWED_VALUE`, `INVALID_FORMAT` (a registry pattern), `INVALID_TYPE` |
| `required` text | Non-empty after trimming | `REQUIRED` |
| int, money | A JSON integer, or a string of digits; within the registry range | `INVALID_TYPE`, `OUT_OF_RANGE` |
| bool | `true` / `false` | `INVALID_TYPE` |
| list | An array of strings (≤ 20 elements, element rules per ERD extension §2) | `TOO_MANY`, `INVALID_FORMAT`, `INVALID_TYPE` |
| ref | An existing id of the target collection | `REF_NOT_FOUND` |
| image | ERD extension §2 | `INVALID_FORMAT` |
| instant | Not writable | discarded as above |

**`null` and `""` mean "no value".** The management area's add form sends `""` for every field it did not fill. On a nullable column both store `NULL`. On a `NOT NULL` column that has a default, `POST` takes the default and `PUT` leaves the column unchanged — except a plain text column, where `""` is a real value (`area`, `notes`, `description`, `note`). On a `NOT NULL` column with no default and no server rule below, "no value" is `422 REQUIRED` naming the field (`meetups.organizer`, `menu_items.venue`, `orders.item`, …), even where `schema.json` does not mark it `required`.

**Server rules.**

- `POST` makes `id` (`gen_random_uuid()::text`), `created_at`, `updated_at` (= now), `position` (max + 1, ERD ext. §3) and nothing the client chose. A client never creates a record with its own id: a `PUT` to an id that does not exist is `404`, not an upsert.
- `PUT` has merge semantics (project §3.7): an omitted key is unchanged, `null`/`""` clears a nullable field. It always sets `updated_at = now()`; two writes to one record: the later wins and its `updated_at` is later.
- `meetups` `POST`: `invite_code` absent → a random 12-character code; `date` absent and `slots` non-empty → the first slot's day, else `422 REQUIRED` on `date`. `invited` and `guests` are stored as sent and **never recomputed** (m-14 stays 7).
- `orders` (`POST`, and `PUT` when `item`, `size` or `qty` changes in the merged record): `amount` = the item's `price_m`, or `price_l` when `size` is `L`, × `qty`, read from `menu_items` in the same transaction; size `L` on an item with no `price_l` → `422 NOT_ALLOWED_VALUE` on `size`. A `PUT` that changes only `note` does not re-price: an order is a price snapshot.
- `payments`: ERD ext. §3 decision 5 (`paid_at` follows `status`; an Admin-added row has `amount` 0).
- Database refusals the validator did not foresee, mapped by constraint name (ERD ext. §2): unique → `409 CONFLICT`, `details[0] = {field, code: "DUPLICATE"}` (`uq_members_email` → code `EMAIL_TAKEN`); check → `422 VALIDATION_FAILED` naming the column; foreign key → `422 REF_NOT_FOUND` on write, `409 CONFLICT` `IN_USE` on `DELETE` (a venue with meetups or menu items that were ordered, a member who organises a meetup, a menu item with orders).
- `DELETE` removes one row; cascades are the ERD's `ON DELETE`s and nothing more.

Errors of the write endpoints: `400 MALFORMED_REQUEST`, `401`, `403`, `404`, `409`, `422`, `429` (public add), `500`, `503`.

## 6. Public add with a rate limit (DATA-005)

Applies only to `POST /v1/responses` and `POST /v1/orders`; every other collection answers a caller with no session `401`.

- **Limiter:** `limits.PublicWrite()` (= `ratelimit.New(20, time.Hour)`), **one per route** (two instances, so orders do not spend the responses allowance), keyed by `ratelimit.ClientIP`. It is consulted **only when the caller has no session**; a member or Admin session passes without being counted (SC-33). The 21st anonymous request within the window is `429 RATE_LIMITED` with `Retry-After`, written by `ratelimit.Refuse`. It counts every anonymous `POST`, valid or not, and is checked **before** the body is read.
- **Server-set fields for a sessionless caller** (accepted if sent, discarded, never stored): `id`, `created_at`, `updated_at`, `position`, `_source`, `member` (stored `NULL`; a member session stores its own `MemberID`), and `orders.amount` (priced, §5). Everything else a visitor types is validated like an Admin's.
- **`orders` also refuses** `409 CONFLICT` `ORDERS_LOCKED` when the meetup's `orders_locked` is true, so the public path is not a way round the lock; `drinks` keeps the `FOR SHARE` protocol of project §3.8 when it takes the route over.
- A visitor never changes or removes: sessionless `PUT`/`DELETE` of `responses` and `orders`, and any sessionless `POST` of the other six collections, answer `401`.
- The `201` echoes the record as stored, including the private field the visitor themselves just sent.

## 7. Pictures (DATA-006)

**`POST /v1/uploads`** — Admin session; `401` with none, `403` for another role. Checked **before** the body is read. `multipart/form-data`, field `file`, read through `upload.FromEnv().FromRequest(w, r, "file")`. `201 {"url": "/api/v1/files/<name>.webp"}` (the storage host's address when `STORAGE_URL` is set); the picture is resized and stored as WebP. Errors, written through `apikit` and not with `upload.Status`: a missing `file` → `422` `REQUIRED` on `file`; `upload.ErrTooLarge` → `422` `TOO_LONG` on `file`; `upload.ErrType` or an undecodable image → `422` `INVALID_FORMAT` on `file`; anything else `500`. No rate limit (Admin only). The `url` is what an `image` field stores (ERD ext. §2 accepts it). A literal `POST /v1/uploads` beats `POST /v1/{collection}` in the mux, and `uploads` is not a collection.

**`GET /v1/files/{name}`** is `upload.FromEnv().Files()` mounted at `/v1/files/` (already in `main.go`); `404` for any name `internal/upload` did not write. Seeded pictures keep their `/images/...` paths, which the frontend serves; the backend never touches them.

## 8. Frontend data layer — `src/data/index.ts` (DATA-007)

The pull request rewrites **only** `code/frontend/src/data/index.ts`, adds the one field to `schema.json` (ERD ext. §5), and deletes the eight JSON files. No component, page, route, token or test file other than this module's own test changes. Every export keeps its name and return shape: `Source`, `Row`, `Field`, `Collection`, `schema`, `LONG_WORD`, `stretched`, `SLOW_DATA_MS`, `setCollection`, `collections`, `newId`, `saveRecord`, `deleteRecord`, `uploadPicture`, `Filter`, `Query`, `useCollection`, `useRecord`. The base is `import.meta.env.VITE_API_URL ?? "/api"`; calls are `<base>/v1/...`.

**One function carries every request.** `call(method, path, body?)` does the `fetch` (always `credentials: "include"`, `Accept: application/json`, JSON bodies with `Content-Type: application/json`) and is the only place the base is read. A hook's read is `track(call("GET", …))` (`src/lib/first-data.ts`), which is what holds the first paint; writes call `call` directly and are not tracked (a write is a person's act, not page data). A non-2xx answer is read as the project envelope and **thrown as `new Error(error.message)`**, the server's words exactly; a body that is not the envelope, or a `fetch` that cannot connect, throws `Error("The server could not be reached.")`. Nothing is applied to the screen before the server has answered, so no write is ever shown as saved when it was not (SC-44).

**Query → parameters.** `pageSize` becomes `limit` (never more than 100: `pageSize: 200` in the admin ref picker asks for 100 and `pages` is computed from the limit actually used); `page`, `sort`, `q` pass through; `search` is joined with commas; each `where` entry that is not empty becomes: a scalar → `k=v` (booleans `true`/`false`); an array → `k=a&k=b`; `{from, to}` → `k_from`, `k_to` for each end that is set. An empty entry sends nothing. The browser **never filters, searches or sorts the rows it holds**.

**`useCollection(name, query)`** returns `{ items, total, pages, page, hasMore, loading, error, loadMore }` as before:

- **Append mode** (`query.page` omitted): fetches page 1 on mount; `loadMore()` fetches the next page and appends; `hasMore` is `items.length < total`. SC-40: 30 records at `pageSize` 12 give 12, 24, 30.
- **Page mode** (`query.page` given): `items` is that page alone. If the server answers empty `items` with `total > 0` for a page past the end, the hook asks once more for the last page (`ceil(total / limit)`) and reports it as `page`.
- `total` is the server's; `pages = max(1, ceil(total / limit))`.
- A change of the query key (`where`, `q`, `search`, `sort`, `pageSize`, `page`) starts a new request; an answer to a superseded request is discarded. Previous `items` stay on screen while the new request is out and `loading` is `true`, so a table does not flash empty (nothing moves when the records land). Changing `name` clears `items`.
- `error` is the `Error` of the last failed request, `null` otherwise; `loading` is `false` when it ends, answered or not; the previous `items` are kept.
- **After a write** (below) every mounted hook on that collection fetches again — in append mode pages 1 to the number loaded, together, replacing `items` in one step — silently (`loading` unchanged). SC-42.
- Rows are stored in a module cache, `collections()[name]` (merged by `id` from every answer), because the management area reads it synchronously (`fieldsOf`, `nameIn`). Its writers are the hooks and `setCollection` (the Studio canvas); the cache is never what a hook renders.
- **Ref warm-up:** after a list answer for a collection whose schema has `ref:<other>` fields, if `<other>` has nothing in the cache the module asks once, silently and through `track()`, for its first 100 rows, so the admin tables show `Linh Nguyen` and not `m-linh`. One request per referenced collection per page load.
- **Admin scope:** while `window.location.pathname` starts with `/admin`, requests on `meetups`, `responses`, `orders` and `payments` add `scope=all` (project §3.7, open question 5). A no-op until a collection's read policy is scoped.

**`useRecord(name, id)`** returns `{ item, loading, error }`: `GET /v1/{name}/{id}` through `track()`; `item` is `undefined` while loading, with no `id`, and on a `404` (which is not an `error`); `error` is set for any other failure. It refetches after a write to its collection.

**Reading `null`:** every record from the API passes through one function that **deletes keys whose value is `null`** (§1 #5) before it reaches a hook, the cache or a return value, so components see the design's own shape.

**Writes** (all return after the server's answer, then notify the collection's hooks):

| Function | Request | Returns / throws |
|---|---|---|
| `saveRecord(name, row)` | `row.id` set → `PUT /v1/{name}/{id}`; otherwise `POST /v1/{name}`; the body is the row as given (the server discards `id`, `created_at`, `updated_at`, `_source` unless Admin, and the extras it owns) | The stored record (nulls dropped); `Error(server message)` on any non-2xx (a 422's message is `"<field>: …"`) |
| `deleteRecord(name, id)` | `DELETE /v1/{name}/{id}` | `void`; `Error(server message)` on any non-2xx |
| `uploadPicture(file)` | `POST /v1/uploads`, `FormData` field `file` (no `Content-Type` set by hand) | The `url` string; `Error(server message)` on any non-2xx |

`newId` stays exported (the admin `store.ts` re-exports it) and returns a counter-based id for a client that needs a key before a save; the server never uses it.

**Walk modes kept.** `agentteam:long-data` still stretches rows on read (via `stretched`); `agentteam:slow-data` still holds every hook's answer for `SLOW_DATA_MS` behind `track()`. They cost nothing when the flags are absent.

**Known limits, stated so nobody finds them later.** (1) A ref picker (`pageSize: 200`) lists the first 100 rows of its collection; the launch data is under 50 per collection, and a picker with search is its own story. (2) `setCollection` still updates `collections()` for the Studio canvas but is not shown by the hooks. (3) The overview and habits pages that read `useCollection(…, {pageSize: 100})` and add up in the browser see at most 100 rows; their stories replace those reads with the computed endpoints of project §3.19.

## 9. Backend structure

| Piece | Where | Notes |
|---|---|---|
| Registry | `internal/collections/registry.go` | One entry per collection: table, fields (kind, `max`, `required`, `options`, `private`, `readonly`, pattern, range), internal columns, default search fields, `Read` and `Write` policies, public-add flag. Mirrors `schema.json`; `TestRegistryMatchesSchema` fails on drift |
| Handler | `internal/collections/{list,write,query,store}.go` | `List`, `One`, `Create`, `Update`, `Delete`; a `Deps` struct (`pool`, `Sessions`, one `*ratelimit.Limiter` per public route) built in `main`; registered as `GET/POST /v1/{collection}` and `GET/PUT/DELETE /v1/{collection}/{id}` |
| Seed | `internal/seed`, data in `code/backend/seed/` | ERD ext. §4 |
| Wiring | `cmd/api/main.go` | After `migrate.Up`: `seed.Run`, then the routes in `handler()` with `POST /v1/uploads` (Admin check via the same `Sessions`) beside the existing `GET /v1/files/`. `handler` takes the `Deps` so tests can inject a session checker and a pool |
| Errors | `apikit.Fail` / `apikit.Write` only | The handler adds the constraint-name mapping of ERD ext. §2 on top of `apikit.Classify` |
| Dependencies | none new | `pgx/v5` (already in `go.mod`), `internal/password` for the seed hash |

Limits of the generic handler: every request runs under a 5-second context (project §5); query strings over 4 KiB are `414`-free but any name beyond the grammar is already a 422.

## 10. Notes for the test cases and the backend review

- Seed source of truth after this story: `code/backend/seed/<name>.json` (§1 #6). The seeded venues are four (`v-hem-xanh`, `v-tra-chieu`, `v-nha-rang`, `v-sen-tea`), not eight, and none is named "Cà phê Muối" or has an `address`; cases that need eight venues or that name use venues the test itself adds through an injected Admin session.
- Every Admin-session case is run with the injected `Sessions`; with `NoSessions` every write is 401 (SC-28, SC-29, SC-35, SC-37 are therefore provable now and unchanged after `auth`).
- The review checks: no `fmt.Sprintf` into SQL except registry identifiers; the session resolved before `apikit.Decode`; the limiter built per route and never in front of a session; `limit` clamp; `unaccent` use via `strpos`; private keys absent in list, one, write echo, `q`, `sort`, `search`; `ck_`/`uq_`/`fk_` names used by the mapper exist in migration 2.

## 11. Traceability

| Story criteria | Section |
|---|---|
| SC-1 … SC-8 (tables, seed, order, positions) | ERD ext. §3, §4, §6 |
| SC-9 … SC-21 (paging, filters, search, sort, errors) | §2 |
| SC-22 … SC-24 (read one, private fields) | §3 |
| SC-25 … SC-31 (writes, 401, 422) | §4, §5 |
| SC-32 … SC-35 (public add, 429, pricing, 401) | §6 |
| SC-36 … SC-38 (uploads) | §7 |
| SC-39 … SC-45 (data layer) | §8 |
