# SRS — Site data from the database

Module: `data`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

Moves the records the design shows (banks, meetups, members, menu items, orders, payments, responses, venues) out of JSON files into the project's database and serves them through one paged, filterable API that the frontend reads and writes. The management area (`/admin/data/*`), the pages and the database then show the same records.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Anyone, including a guest with a personal link | Read non-private fields; add a record to a collection the public pages add to (responses, orders), rate limited |
| Organizer | Signed-in account | Read and write within the scoping set by the module that owns the collection |
| Admin / owner | Signed-in Admin | Add, change, delete any record and upload pictures |

## 3. Scope

**In scope**

- Site data from the database

**Out of scope**

- Who may read or change which row (organizer scoping, guest tokens, bank privacy) — belongs to `auth`, `meetups`, `survey`, `drinks`, `billing`; this module provides the mechanism and the default of "write needs the owner's session".
- Sessions and sign-in — `auth`.
- Computed figures and stats — `overview`, `habits`.
- Any change to components: paging and lazy loading were designed against this contract.

## 4. Functional requirements

### 4.1 Site data from the database

**Requirement DATA-001 — One table per collection, seeded without loss**

*As the* owner, *I want* every record I edited in the Studio kept, *so that* nothing is lost, renamed or re-priced by the move.

Behaviour:

1. There is one table per collection in `schema.json`: banks, meetups, members, menu_items, orders, payments, responses, venues, with one column per schema field. Types: price → whole-number money in the schema's currency (VND); image and url → text; list → text list; `ref:<collection>` → a foreign key to that collection's id; bool → boolean; number → number.
2. The record's id is the primary key (text); `_source` is stored as `source`.
3. Every table has `updated_at` (set when written; the record's own value when the seed has one) with an index on (updated_at descending, id), and `position`: the record's place in its JSON file (0, 1, 2 …); a record added later takes the largest position plus one.
4. A text field whose schema entry has `max` rejects a longer value.
5. A seed inserts every record of every `src/data/<name>.json` exactly as it is. No collection starts empty (the brief names none that must). The files are deleted from `src/data/` by DATA-007 once the seed exists, so the seed's copy lives in the backend (a seed directory of the same JSON files, e.g. `code/backend/seed/<name>.json`) and is the only place the sample records are kept afterwards.
6. Records come back with the same field names the JSON used.
7. `invited` and `guests` on meetups are real stored columns, seeded as in the file (m-14 has `invited` 7). `invited` can be larger than the number of responses; the app never rewrites it from the response count. Displayed N is derived, never stored: max(`invited`, responses) (`meetups` MEET-003).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The migrations have run on an empty database | The row count of each table is compared with its JSON file | They are equal for all eight collections |
| AC-2 | A seeded menu item with `price_m` 45000 | It is read back | `price_m` is 45000 and its name is unchanged |
| AC-3 | A seeded meetup's `venue` | The row is read | It equals the id of a row in venues |
| AC-4 | The seed has run | `GET /v1/venues` with no sort is read | Items come in the JSON file's order |
| AC-5 | A record with a name of 81 characters | It is written | It is refused (see DATA-004) |
| AC-6 | The seeded meetup m-14 with `invited` 7 | It is read | `invited` is 7, whatever the number of its responses |

**Requirement DATA-002 — Paged list with filters, search and sort**

*As a* page, *I want* the database to answer paging, filter, search and sort, *so that* a page of twelve records never hides matches on other pages.

Behaviour:

1. `GET /v1/<collection>?page=1&limit=12` returns `{"items": [...], "total": n, "page": p, "limit": l}`.
2. `limit` is capped at 100: `limit=1000` returns at most 100 items.
3. `<field>=<value>` filters by any schema field; repeating it (`<field>=a&<field>=b`) matches any of them; `<field>_from=` and `<field>_to=` bound a range inclusively (dates, prices); an empty value filters nothing.
4. `q=<words>` searches ignoring accents and case, over the fields in `search=<field,field>` or, when absent, every text field.
5. `sort=<field>` or `sort=-<field>` works on any schema field including `updated_at` (ordered by updated_at, then id); with no sort the order is position, then id.
6. A name that is not a schema field in a filter or sort is refused with 422 naming it.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 8 venues | `GET /v1/venues?page=1&limit=3` | 3 items, `total` 8, `page` 1, `limit` 3 |
| AC-2 | Any collection | `limit=1000` | At most 100 items and `limit` 100 |
| AC-3 | Meetups with statuses locked and settled | `status=locked` | Only locked meetups, `total` counts only those |
| AC-4 | The same | `status=locked&status=settled` | Meetups in either status |
| AC-5 | Meetups on several dates | `date_from=2026-12-01&date_to=2026-12-31` | Only dates within, bounds included |
| AC-6 | A venue named "Cà phê Muối" | `q=ca phe muoi` | It is returned |
| AC-7 | The same data | `q=CÀ PHÊ` | The same venue is returned (case and accent ignored) |
| AC-8 | A match that is on page 3 of an unfiltered list | `q=` for it with `limit=12` | It is on page 1 of the filtered answer |
| AC-9 | Records seeded with the same `updated_at` | No sort is given | They come in `position` order, not id order |
| AC-10 | A record has just been edited | `sort=-updated_at` | It is first |
| AC-11 | Any collection | `sort=nonsense` | 422 naming `nonsense` |
| AC-12 | Any collection | `status=` (empty) | The unfiltered list |

**Requirement DATA-003 — Read one record**

*As a* page, *I want* one record by id, *so that* a detail page loads directly.

Behaviour:

1. `GET /v1/<collection>/<id>` returns the record with the JSON's field names.
2. An unknown id answers 404.
3. Fields marked `private` in `schema.json` (members' email, bank, account number and holder; responses' reminder contact) are returned only as the owning modules allow (`auth` AUTH-007, `survey` SURV-004, `billing` BILL-006); to anyone else they are omitted.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A seeded meetup | `GET /v1/meetups/<its id>` | The record with the same field names as the JSON |
| AC-2 | No such id | `GET /v1/meetups/nope` | 404 |
| AC-3 | A member with an account number | An unrelated Visitor requests the member | The response has no `account_no`, `account_name`, `bank_bin` or `email` |

**Requirement DATA-004 — Writes**

*As the* owner, *I want* to add, change and delete records from the management area, *so that* the site, the database and the admin list agree.

Behaviour:

1. `POST /v1/<collection>` adds a record; the server makes its id, `created_at` and `updated_at`.
2. `PUT /v1/<collection>/<id>` changes one; `DELETE /v1/<collection>/<id>` removes one.
3. Each answers 401 without a session unless another module names it public (DATA-005); an owner/Admin session is accepted for any record.
4. A field longer than its schema `max`, or a field the schema does not name, is refused with 422 naming the field.
5. Every write stamps `updated_at`.
6. A write with no session to an existing record is never accepted.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An Admin session | `POST /v1/venues` with a valid body | 201 with a server-made id, `updated_at` set |
| AC-2 | An Admin session | `PUT` a venue's `name` | The change is stored and `updated_at` is later than before |
| AC-3 | An Admin session | `DELETE` a venue | 204 and a following `GET` answers 404 |
| AC-4 | No session | `PUT /v1/venues/<existing id>` | 401 and the record is unchanged |
| AC-5 | No session | `DELETE /v1/venues/<existing id>` | 401 |
| AC-6 | An Admin session | `POST` a venue with a 81-character name | 422 naming `name` |
| AC-7 | An Admin session | `POST` a venue with a field `colour` | 422 naming `colour` |

**Requirement DATA-005 — Public add with a rate limit**

*As a* guest, *I want* to add my answer or drink without an account, *so that* I can take part.

Behaviour:

1. Collections the public pages add to (responses, orders) also take `POST` without a session, and only POST (never PUT or DELETE without the rules of the owning module).
2. That route alone is limited to 20 requests per hour per caller with no session; a request behind an owner/Admin or member session is never limited.
3. The server sets every field a visitor must not choose (status, prices and totals priced from the database, timestamps, ids).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A caller with no session | They `POST` 21 responses within an hour | The 21st is refused with 429 |
| AC-2 | An Admin session | 25 records are added in an hour | None is refused for rate |
| AC-3 | A caller with no session | `POST /v1/orders` with a client-sent price | The stored order's price comes from the menu item, not the body |
| AC-4 | A caller with no session | `POST /v1/meetups` | 401 |

**Requirement DATA-006 — Picture upload**

*As the* owner, *I want* to upload a picture, *so that* an image field stores its address.

Behaviour:

1. `POST /v1/uploads` (multipart, field `file`, owner session) stores the picture as WebP, resized, and answers `{"url": ...}`; an image field stores that url.
2. `/v1/files/` serves stored files when there is no storage host. Seed pictures keep their `/images/...` paths.
3. Without a session the answer is 401.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An Admin session | A PNG is posted | `{"url": ...}` and the url serves a WebP |
| AC-2 | No session | A file is posted | 401 |
| AC-3 | A seeded member avatar `/images/x.jpg` | The member is read | The path is unchanged |

**Requirement DATA-007 — Frontend data layer**

*As a* page, *I want* `useCollection`, `useRecord`, `saveRecord`, `deleteRecord` and `uploadPicture` to call the API, *so that* no component changes.

Behaviour:

1. Every export of `src/data/index.ts` keeps its name and return shape. The base is `import.meta.env.VITE_API_URL ?? "/api"`.
2. `useCollection` fetches the first page on mount and `loadMore` appends the next; it reports real loading and error states, and sends the whole Query (where, q, search, sort) as parameters — the browser never filters the loaded page.
3. `useRecord` fetches one record.
4. `saveRecord`, `deleteRecord`, `uploadPicture` send the session (`credentials: "include"`), throw an Error carrying the server's message on any non-2xx answer, and after a write every `useCollection` and `useRecord` reading that collection fetches again.
5. Every hook request goes through `track()` from `src/lib/first-data.ts`; on first load the page content waits, hidden, until those requests end (at most 1.5s).
6. `schema.json` stays; every other file in `src/data/` is deleted.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A list page with search "ca phe" | The Organizer types in the box | A request with `q=ca phe` is sent and the list is replaced by the server's answer |
| AC-2 | A collection of 30 records at pageSize 12 | The hook mounts, then `loadMore` runs twice | Items grow 12, 24, 30 |
| AC-3 | The server answers 422 with a message | `saveRecord` is called | It throws an Error whose message is the server's |
| AC-4 | A list is on screen | A record in it is saved by `saveRecord` | The list shows the new value without a reload |
| AC-5 | The API is slow | The first page loads | Content stays hidden until the requests end or 1.5s pass, then shows without moving |
| AC-6 | The API is unreachable | A list page loads | The hook reports its error state |
| AC-7 | The deployed bundle | `src/data/` is listed | Only `index.ts` and `schema.json` remain |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Unknown or over-long field | 422 naming the field |
| Boundary | `limit` above 100; `page` beyond the last | 100 items; an empty `items` with the real `total` |
| Not found | Unknown id | 404 |
| Not permitted | Write without a session | 401 |
| Rate limit | 21st public add in an hour | 429 |
| Upstream failure | API unreachable | The hook's error state; no partial write is shown as saved |
| Conflict | Two writes to one record | Last write wins; `updated_at` shows the later |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| id | text | yes | Primary key, server-made on add |
| position | integer | yes | Place in the seed; max + 1 on add |
| updated_at | timestamp | yes | Set on every write; indexed with id |
| source | text | no | The record's `_source` |
| each schema field | per schema | per schema | `max` and `required` as in `schema.json` |

## 5. Screens

No screen is built by this module; it changes only `src/data/index.ts`. The admin tables read through it.

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| `/admin/data/{meetups,members,venues,menu-items,responses,orders,payments,banks}` | Management layout | DATA-002, DATA-004, DATA-006 | default (as the design draws them) |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | A list request of 12 records over the seeded data answers within 500 ms at p95 on a local database |
| Security | Parameterised queries only; write routes check the session before reading the body |
| Localisation | Money stored as whole VND |

## 7. Dependencies and assumptions

- **Depends on:** `auth` for the owner/Admin session that the writes check.
- **Assumption:** the seeded sample members, meetups, orders and payments stay as demo records until the owner deletes them in the management area.

| Open question | Proposed default | Who decides |
|---|---|---|
| Should responses, orders and payments start empty at launch? | Seed everything as in the JSON; the owner clears them in `/admin/data` | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Site data from the database | DATA-001 … DATA-007 | `test-cases/site-data-from-the-database.md` |
