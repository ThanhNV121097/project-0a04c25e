# Story — Site data from the database

Module: `data` · SRS: `docs/data/SRS.md` (DATA-001 … DATA-007)

## User story

As the **owner / Admin** of Chốt Dashboard, I want every record the design shows (banks, meetups, members, menu_items, orders, payments, responses, venues) stored in PostgreSQL and served through one paged, filterable API that the pages and `/admin/data/*` both read and write, so that the site, the management area and the database show the same records and nothing I edited in the Studio is lost.

Secondary actors: Organizer and Visitor (guest) read lists and add a response or order through the same API.

## Decisions (assumptions written down)

- Seeded responses, orders and payments are kept as in the JSON (SRS §7 default). The brief names no collection that must start empty. The owner clears them in `/admin/data`.
- Search uses `unaccent` if the role may create it, else a stored folded column; TL records the choice in `erd.md`.
- The `auth` story is not yet built. This story provides the mechanism: a write route checks the session through a single seam (a function returning the caller's role from the session cookie). With no session table yet, every write answers 401. Admin-session acceptance is proven once `auth` lands. Tests here use a test-injected session checker.
- Seeded member passwords/sessions belong to `auth`; this story seeds members' data fields only.
- Per-collection ownership rules (organizer scoping, guest tokens, bank privacy) belong to other modules. Here: private fields are omitted for everyone except an owner/Admin session.

## In scope

- Migrations: one table per collection (eight), columns per `schema.json`, `source`, `position`, `updated_at` + index (updated_at DESC, id), `CHECK` for `max`.
- Seed: `code/backend/seed/<name>.json` copies of the JSON files; a seed migration inserting them unchanged.
- Generic handler driven by a registry mirroring `schema.json`: list (paging, filters, ranges, `q`, `search`, sort), read one, POST/PUT/DELETE, validation (422), 401 without session.
- Public POST (responses, orders) with `ratelimit.New(20, time.Hour)` for sessionless callers only; server-set fields; orders priced from `menu_items`.
- `POST /v1/uploads` through `upload.FromEnv().FromRequest`; `/v1/files/` mounted.
- Frontend: rewrite `src/data/index.ts` to call the API; hooks with paging, loading/error, `track()`, refetch after writes; delete every other file in `src/data/` except `index.ts` and `schema.json`.

## Out of scope

- Sessions, sign-in, roles (`auth`); who may read or change which row beyond "write needs the owner's session" (`meetups`, `survey`, `drinks`, `billing`).
- Guest personal-link tokens, bank privacy rules beyond omitting private fields, the transfer QR (`billing`).
- Computed figures and stats (`overview`, `habits`).
- Any component, page or route change; `theme.css`, `index.css`, `content.json`, `App.tsx` untouched.
- Google Calendar and any AFTER LAUNCH feature: nothing here connects to them.

## UI scope

No new screen. Existing pages and `/admin/data/{meetups,members,venues,menu-items,responses,orders,payments,banks}` keep their drawn default states, now showing API data. Visible states that must work: loading (content hidden up to 1.5s on first load, no layout shift), error (API unreachable), empty page, load-more. The UI stages review only `src/data/index.ts` behaviour against mocks of the contract.

## Acceptance criteria

SC-1 [DATA-001 AC-1]: After migrations and seed on an empty database, each of the eight tables has as many rows as its JSON file.
SC-2 [DATA-001 AC-2]: A seeded menu item with `price_m` 45000 reads back with `price_m` 45000 and an unchanged name; money is stored as whole VND.
SC-3 [DATA-001 AC-3]: A seeded meetup's `venue` equals the id of a row in venues (foreign key enforced; `ref:` fields are foreign keys).
SC-4 [DATA-001 AC-4]: `GET /v1/venues` with no sort returns items in the JSON file's order.
SC-5 [DATA-001 AC-5]: A write with an 81-character `name` on a collection whose schema max is 80 is refused; the database also holds a CHECK so a direct insert fails.
SC-6 [DATA-001 AC-6]: Meetup m-14 reads back with `invited` 7 whatever its response count; nothing rewrites `invited`.
SC-7 [DATA-001 AC-2]: Records come back with the same field names as the JSON; image/url fields and seeded `/images/...` paths are unchanged; list fields come back as arrays.
SC-8 [DATA-001 AC-1]: Every table has `position`, `source`, `updated_at` and the index on (updated_at DESC, id); a record added later gets max position + 1.
SC-9 [DATA-002 AC-1]: With 8 venues, `GET /v1/venues?page=1&limit=3` returns 3 items, `total` 8, `page` 1, `limit` 3.
SC-10 [DATA-002 AC-2]: `limit=1000` on any collection returns at most 100 items and `limit` 100.
SC-11 [DATA-002 AC-3]: `status=locked` returns only locked meetups and `total` counts only those.
SC-12 [DATA-002 AC-4]: `status=locked&status=settled` returns meetups in either status.
SC-13 [DATA-002 AC-5]: `date_from=2026-12-01&date_to=2026-12-31` returns only dates within, bounds included; `price_*_from/_to` work the same for prices.
SC-14 [DATA-002 AC-6]: `q=ca phe muoi` returns the venue "Cà phê Muối".
SC-15 [DATA-002 AC-7]: `q=CÀ PHÊ` returns the same venue (case and accents ignored); `search=name` limits matching to that field.
SC-16 [DATA-002 AC-8]: A match that sits on page 3 of the unfiltered list is on page 1 of the filtered answer with `limit=12`.
SC-17 [DATA-002 AC-9]: Records seeded with the same `updated_at` and no sort come in `position` order, not id order.
SC-18 [DATA-002 AC-10]: After a record is edited, `sort=-updated_at` lists it first (ties by id).
SC-19 [DATA-002 AC-11]: `sort=nonsense` or an unknown filter name answers 422 naming `nonsense`.
SC-20 [DATA-002 AC-12]: `status=` (empty) returns the unfiltered list.
SC-21 [DATA-002 failure table]: `page` beyond the last returns empty `items` with the real `total`.
SC-22 [DATA-003 AC-1]: `GET /v1/meetups/<id>` returns the record with the JSON's field names.
SC-23 [DATA-003 AC-2]: `GET /v1/meetups/nope` answers 404.
SC-24 [DATA-003 AC-3]: A request without an owner/Admin session for a member omits `account_no`, `account_name`, `bank_bin` and `email`; the same holds in list answers and in responses' reminder contact.
SC-25 [DATA-004 AC-1]: With an owner/Admin session, `POST /v1/venues` with a valid body answers 201 with a server-made id, `created_at` and `updated_at` set.
SC-26 [DATA-004 AC-2]: With an owner/Admin session, `PUT` of a venue's `name` stores it and `updated_at` is later than before; two writes: last wins.
SC-27 [DATA-004 AC-3]: With an owner/Admin session, `DELETE` answers 204 and a following `GET` answers 404.
SC-28 [DATA-004 AC-4]: `PUT /v1/venues/<existing id>` with no session answers 401 and the record is unchanged (session checked before the body is read).
SC-29 [DATA-004 AC-5]: `DELETE /v1/venues/<existing id>` with no session answers 401 and the record remains.
SC-30 [DATA-004 AC-6]: `POST` a venue with an 81-character name answers 422 naming `name`.
SC-31 [DATA-004 AC-7]: `POST` a venue with a field `colour` answers 422 naming `colour`.
SC-32 [DATA-005 AC-1]: A caller with no session who POSTs 21 responses within an hour is refused the 21st with 429.
SC-33 [DATA-005 AC-2]: With an owner/Admin session, 25 records added in an hour are none refused for rate.
SC-34 [DATA-005 AC-3]: A sessionless `POST /v1/orders` with a client-sent price stores the price from the menu item; status and timestamps are server-set.
SC-35 [DATA-005 AC-4]: A sessionless `POST /v1/meetups` answers 401; sessionless PUT/DELETE on responses and orders also answer 401.
SC-36 [DATA-006 AC-1]: With an owner/Admin session, posting a PNG to `/v1/uploads` answers `{"url": ...}` and that url serves a WebP.
SC-37 [DATA-006 AC-2]: `POST /v1/uploads` without a session answers 401.
SC-38 [DATA-006 AC-3]: A seeded member avatar `/images/x.jpg` reads back unchanged.
SC-39 [DATA-007 AC-1]: Typing "ca phe" in a list page's search box sends a request with `q=ca phe` and the list is replaced by the server's answer; no client-side filtering of the loaded page.
SC-40 [DATA-007 AC-2]: For a collection of 30 records at page size 12, mounting then `loadMore` twice gives 12, 24, 30 items.
SC-41 [DATA-007 AC-3]: When the server answers 422 with a message, `saveRecord` throws an Error with that message; `deleteRecord` and `uploadPicture` do the same on any non-2xx.
SC-42 [DATA-007 AC-4]: After `saveRecord`, every mounted `useCollection` and `useRecord` on that collection fetches again and shows the new value without reload; writes send `credentials: "include"`.
SC-43 [DATA-007 AC-5]: On first load every hook request goes through `track()`; content stays hidden until they end or 1.5s pass, then shows without moving.
SC-44 [DATA-007 AC-6]: With the API unreachable, the hook reports its error state and no unsaved write appears as saved.
SC-45 [DATA-007 AC-7]: `src/data/` contains only `index.ts` and `schema.json`; every export of `index.ts` keeps its name and return shape; the base is `import.meta.env.VITE_API_URL ?? "/api"`.

## Dependencies

- Depends on the scaffold packages `apikit`, `upload`, `ratelimit`, `migrate` and the approved design (done).
- Admin-session acceptance (SC-25 to SC-27, SC-33, SC-36) depends on the `auth` story ("Sign up and sign-in: accounts and roles"); until it lands the session check is a seam and tests inject a session. Writes without a session are 401 in all cases.
- Other stories (meetups, survey, drinks, billing, habits, overview) depend on this one's tables and read API.
- No external accounts or keys.

## Size note

45 criteria, slightly over the ~40 guideline; the criteria are tightly coupled (one generic handler, one data file), so they are kept together.
