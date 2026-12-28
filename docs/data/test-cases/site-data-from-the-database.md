# Test cases — Site data from the database

Module: `data` · Story: `docs/data/stories/site-data-from-the-database.md` (SC-1 … SC-45) · SRS: `docs/data/SRS.md` (DATA-001 … DATA-007)
Function: Site data from the database · Written before implementation (test-write-cases).

## Risk and depth

High. The module writes the owner's records (prices, names, order totals) and gates every write behind a session. Depth: every criterion has at least one case; every criterion that names a failure has a case where the failure happens; every role the SRS names (Visitor, Organizer, Admin/owner) is covered where a criterion names it.

## Conventions used in the cases

- API paths use the collection names of `code/frontend/src/data/schema.json` (`menu_items`, not `menu-items`). Records are read from `code/frontend/src/data/<name>.json`, the seed's source of truth.
- "Owner session" means an Admin/owner session accepted by the session seam. Until the `auth` story lands, no such session exists and every write answers 401; those cases are listed under `## Not checked here`.
- "Visitor" means a request with no session cookie.
- Fixed record ids are read from the JSON file named in each `Given`; the tester does not guess ids.

## Automated and manual coverage

- Automated (fetch_url, render_url, measure_styles, interact_page): every case except the one marked `manual`.
- Manual: one case (SC-45 directory listing) — no instrument reads the repository tree or the source files of a built bundle.

## A. One table per collection, seeded without loss (DATA-001)

**Scenario**: Seeded row count of every collection equals its JSON file
**Given**: A migrated, empty database, then the seed has run; `code/frontend/src/data/{banks,meetups,members,menu_items,orders,payments,responses,venues}.json` are read for their record counts
**When**: `GET /v1/<collection>?limit=100` is requested for each of the eight collections, and `total` is read
**Then**: For each collection `total` equals the number of records in its JSON file
Traces: SC-1 (DATA-001 AC-1)
Check: fetch_url

**Scenario**: Seeded menu item keeps its price and name
**Given**: The seed has run; `menu_items.json` holds a record with `price_m` 45000 (its id and name are read from that file)
**When**: `GET /v1/menu_items/<that id>` is requested
**Then**: The body has `price_m` 45000 (a whole number, no decimals) and `name` equal to the name in `menu_items.json`, character for character
Traces: SC-2 (DATA-001 AC-2)
Check: fetch_url

**Scenario**: A seeded meetup's venue is an existing venue id
**Given**: The seed has run; `meetups.json` holds a meetup whose `venue` value is read from that file
**When**: `GET /v1/meetups/<that meetup id>` is requested, then `GET /v1/venues/<the venue value>`
**Then**: The meetup body's `venue` equals the id in the venues answer, and the second request answers 200 with that venue's record
Traces: SC-3 (DATA-001 AC-3)
Check: fetch_url

**Scenario**: Venues with no sort come back in the JSON file's order
**Given**: The seed has run; `venues.json` lists its ids in an order that is not alphabetical
**When**: `GET /v1/venues?limit=100` is requested with no `sort`
**Then**: The `id` values of `items`, read in order, equal the `id` values of `venues.json` in the file's order
Traces: SC-4 (DATA-001 AC-4)
Check: fetch_url

**Scenario**: Owner's PUT of an 81-character venue name is refused and the name is unchanged
**Given**: An owner session; a seeded venue with id `<V>` read from `venues.json`, its current `name` recorded; the schema `max` for venue `name` is 80
**When**: `PUT /v1/venues/<V>` is sent with `name` set to 81 copies of the letter `a`
**Then**: The answer is 422 and its body names the field `name`; a following `GET /v1/venues/<V>` returns the recorded `name` unchanged
Traces: SC-5 (DATA-001 AC-5)
Check: fetch_url

**Scenario**: Meetup m-14 keeps invited 7 after a response is added
**Given**: The seed has run; `meetups.json` holds m-14 with `invited` 7; no session
**When**: `GET /v1/meetups/m-14` is read; then one visitor response for m-14 is added with `POST /v1/responses` carrying the fields the responses schema names; then `GET /v1/meetups/m-14` is read again
**Then**: `invited` is 7 in the first read and 7 in the second read, whatever the number of responses now stored for m-14
Traces: SC-6 (DATA-001 AC-6)
Check: fetch_url

**Scenario**: Records come back with the JSON's field names, list fields as arrays, and image paths unchanged
**Given**: The seed has run; a venue `<V>` from `venues.json` and a menu item from `menu_items.json` whose JSON value for a list field is an array
**When**: `GET /v1/venues/<V>` and `GET /v1/menu_items/<M>` are requested
**Then**: The key set of each body equals the key set of its JSON record (the `_source` key is returned under the name the JSON uses); the list field is a JSON array with the same items as the file; every image or url value equals the value in the file, including any `/images/...` path
Traces: SC-7 (DATA-001 AC-2)
Check: fetch_url

**Scenario**: A record added later takes the largest position plus one
**Given**: An owner session; the venues table holds the 8 seeded venues (positions 0 to 7)
**When**: `POST /v1/venues` adds a valid venue; then `GET /v1/venues?limit=100` is requested with no sort
**Then**: The POST answers 201; the new venue is the last item of the no-sort list (position 8), after the 8 seeded venues in their file order
Traces: SC-8 (DATA-001 AC-1)
Check: fetch_url

**Scenario**: Records seeded with the same updated_at come back in position order, not id order
**Given**: The seed has run; a collection whose JSON file lists its ids in an order that is not sorted by id (e.g. `menu_items.json`) and whose records share one `updated_at`
**When**: `GET /v1/<that collection>?limit=100` is requested with no sort
**Then**: The `id` values of `items`, read in order, equal the file's order and are not sorted by id
Traces: SC-17 (DATA-002 AC-9)
Check: fetch_url

## B. Paged list, filters, search and sort (DATA-002)

**Scenario**: Paging returns three of eight venues with the envelope fields
**Given**: The seed has run; `venues.json` holds 8 records
**When**: `GET /v1/venues?page=1&limit=3` is requested
**Then**: `items` has 3 entries; `total` is 8; `page` is 1; `limit` is 3
Traces: SC-9 (DATA-002 AC-1), contract (GET /v1/<collection>)
Check: fetch_url

**Scenario**: A limit above 100 is capped at 100
**Given**: The seed has run
**When**: `GET /v1/menu_items?limit=1000` and `GET /v1/venues?limit=1000` are requested
**Then**: Each answer has `limit` 100 and `items` with the lower of 100 and its `total` entries (8 for venues)
Traces: SC-10 (DATA-002 AC-2)
Check: fetch_url

**Scenario**: Status filter returns only locked meetups and counts only them
**Given**: The seed has run; `meetups.json` holds locked and non-locked meetups; the number of locked ones is read from the file
**When**: `GET /v1/meetups?status=locked&limit=100` is requested
**Then**: Every item has `status` "locked"; `total` equals the number of locked meetups in `meetups.json`
Traces: SC-11 (DATA-002 AC-3)
Check: fetch_url

**Scenario**: Repeated status filter returns meetups in either status
**Given**: The seed has run; `meetups.json` holds locked and settled meetups; the counts of each are read from the file
**When**: `GET /v1/meetups?status=locked&status=settled&limit=100` is requested
**Then**: Every item's `status` is "locked" or "settled"; `total` equals the sum of the two counts read from the file
Traces: SC-12 (DATA-002 AC-4)
Check: fetch_url

**Scenario**: Date range is inclusive at both bounds
**Given**: The seed has run; `meetups.json` holds meetups dated 2026-12-01 and 2026-12-31 and at least one dated outside December 2026 (dates read from the file)
**When**: `GET /v1/meetups?date_from=2026-12-01&date_to=2026-12-31&limit=100` is requested
**Then**: Every item's `date` is between 2026-12-01 and 2026-12-31 inclusive; the meetups dated exactly 2026-12-01 and 2026-12-31 are present; no item dated outside that range is present
Traces: SC-13 (DATA-002 AC-5)
Check: fetch_url

**Scenario**: Price range is inclusive at both bounds
**Given**: The seed has run; `menu_items.json` holds items whose `price_m` values include exactly 40000 and exactly 50000 (read from the file, or set by an owner-session `PUT` to those values beforehand)
**When**: `GET /v1/menu_items?price_m_from=40000&price_m_to=50000&limit=100` is requested
**Then**: Every item's `price_m` is between 40000 and 50000 inclusive; the items priced exactly 40000 and exactly 50000 are present
Traces: SC-13 (DATA-002 AC-5)
Check: fetch_url

**Scenario**: Search ignores accents and returns the venue Cà phê Muối
**Given**: The seed has run; `venues.json` holds a venue named "Cà phê Muối" (its id read from the file)
**When**: `GET /v1/venues?q=ca phe muoi&limit=100` is requested
**Then**: `items` contains the record with that id
Traces: SC-14 (DATA-002 AC-6)
Check: fetch_url

**Scenario**: Search ignores case and accents in uppercase input
**Given**: The seed has run; the venue "Cà phê Muối" is in `venues.json`
**When**: `GET /v1/venues?q=CÀ PHÊ&limit=100` is requested
**Then**: `items` contains the same venue id as in the lowercase search, and every item's name contains "Cà phê" ignoring case and accents
Traces: SC-15 (DATA-002 AC-7)
Check: fetch_url

**Scenario**: Search limited to one field matches only that field
**Given**: The seed has run; the venue "Cà phê Muối" has an `address` that does not contain the word "muối" (read from `venues.json`)
**When**: `GET /v1/venues?q=muối&search=address&limit=100` is requested, then `GET /v1/venues?q=muối&search=name&limit=100`
**Then**: The first answer's `items` does not contain that venue; the second answer's `items` contains it
Traces: SC-15 (DATA-002 AC-7)
Check: fetch_url

**Scenario**: A match on page 3 of the unfiltered list is on page 1 of the filtered answer
**Given**: The seed has run; a collection of at least 25 records in which record `<R>` sits on page 3 of `limit=12` with no filter (its name is read from the file; its page found by request)
**When**: `GET /v1/<collection>?q=<name of R>&page=1&limit=12` is requested
**Then**: `items` contains record `<R>` on page 1, and `total` is at least 1
Traces: SC-16 (DATA-002 AC-8)
Check: fetch_url

**Scenario**: An edited record is first when sorted by newest update
**Given**: An owner session; a seeded venue `<V>`
**When**: `PUT /v1/venues/<V>` changes `name` to "Quán test {{unique}}"; then `GET /v1/venues?sort=-updated_at&limit=100` is requested
**Then**: The first item's `id` is `<V>`
Traces: SC-18 (DATA-002 AC-10)
Check: fetch_url

**Scenario**: Unknown sort field is refused and named
**Given**: The seed has run
**When**: `GET /v1/venues?sort=nonsense` is requested
**Then**: The answer is 422 and its body names `nonsense`
Traces: SC-19 (DATA-002 AC-11), contract (GET /v1/<collection>)
Check: fetch_url

**Scenario**: Unknown filter name is refused and named
**Given**: The seed has run
**When**: `GET /v1/venues?colour=red` is requested (`colour` is not a field of venues)
**Then**: The answer is 422 and its body names `colour`
Traces: SC-19 (DATA-002 AC-11)
Check: fetch_url

**Scenario**: An empty filter value filters nothing
**Given**: The seed has run; `venues.json` holds 8 records
**When**: `GET /v1/venues?status=&limit=100` is requested, and `GET /v1/venues?limit=100` is requested
**Then**: Both answers have `total` 8 and the same `items` in the same order
Traces: SC-20 (DATA-002 AC-12)
Check: fetch_url

**Scenario**: A page beyond the last returns no items and the real total
**Given**: The seed has run; `venues.json` holds 8 records
**When**: `GET /v1/venues?page=5&limit=3` is requested
**Then**: `items` is an empty list; `total` is 8; `page` is 5; `limit` is 3
Traces: SC-21 (DATA-002 failure table, boundary)
Check: fetch_url

## C. Read one record (DATA-003)

**Scenario**: Reading one meetup returns the record with the JSON's field names
**Given**: The seed has run; `meetups.json` holds a meetup with id `<M>` (read from the file)
**When**: `GET /v1/meetups/<M>` is requested
**Then**: The answer is 200; the key set of the body equals the key set of that meetup's JSON record; the `id` is `<M>`
Traces: SC-22 (DATA-003 AC-1)
Check: fetch_url

**Scenario**: Unknown meetup id answers 404
**Given**: The seed has run; no meetup with id `nope` exists
**When**: `GET /v1/meetups/nope` is requested
**Then**: The answer is 404
Traces: SC-23 (DATA-003 AC-2), contract (GET /v1/<collection>/<id>)
Check: fetch_url

**Scenario**: A visitor reading a member does not receive private fields
**Given**: The seed has run; `members.json` holds a member `<P>` with an `account_no`, `account_name`, `bank_bin` and `email` (read from the file); no session
**When**: `GET /v1/members/<P>` is requested with no session cookie
**Then**: The answer is 200; the body has none of the keys `account_no`, `account_name`, `bank_bin` or `email`; the other fields such as the member's name are present
Traces: SC-24 (DATA-003 AC-3)
Check: fetch_url

**Scenario**: A visitor listing members does not receive private fields
**Given**: The seed has run; `members.json` holds members with bank and email fields; no session
**When**: `GET /v1/members?limit=100` is requested with no session cookie
**Then**: The answer is 200; no item in `items` has the keys `account_no`, `account_name`, `bank_bin` or `email`
Traces: SC-24 (DATA-003 AC-3)
Check: fetch_url

**Scenario**: A visitor reading a response does not receive its reminder contact
**Given**: The seed has run; `responses.json` holds a response `<X>` with a value in the field `schema.json` marks private (its reminder contact); no session
**When**: `GET /v1/responses/<X>` and `GET /v1/responses?limit=100` are requested with no session cookie
**Then**: Neither body contains the private reminder-contact field; the other response fields are present
Traces: SC-24 (DATA-003 AC-3)
Check: fetch_url

**Scenario**: A list read returns the contract's envelope and the JSON field names
**Given**: The seed has run; no session
**When**: `GET /v1/banks?limit=12` is requested
**Then**: The body is an object with exactly the keys `items`, `total`, `page`, `limit`; `items` is an array of records whose keys equal the JSON keys of `banks.json`
Traces: contract (GET /v1/<collection>)
Check: fetch_url

## D. Writes (DATA-004)

**Scenario**: Owner adds a venue and gets a server-made id and timestamps
**Given**: An owner session
**When**: `POST /v1/venues` is sent with a valid body `{"name": "Quán thử {{unique}}"}` plus the other required venue fields named in `schema.json`
**Then**: The answer is 201; the body has an `id` the server made (not one sent by the client), and `created_at` and `updated_at` are set to timestamps
Traces: SC-25 (DATA-004 AC-1), contract (POST /v1/<collection>)
Check: fetch_url

**Scenario**: Owner's change to a venue name is stored and updates updated_at
**Given**: An owner session; a seeded venue `<V>` with its `updated_at` value recorded
**When**: `PUT /v1/venues/<V>` changes `name` to "Quán đổi {{unique}}"; then `GET /v1/venues/<V>` is requested
**Then**: The PUT answers 200; the GET shows the new `name`; `updated_at` is later than the recorded value
Traces: SC-26 (DATA-004 AC-2)
Check: fetch_url

**Scenario**: Two writes to one record: the later write wins
**Given**: An owner session; a seeded venue `<V>`
**When**: `PUT /v1/venues/<V>` sets `name` to "First {{unique}}", then a second `PUT /v1/venues/<V>` sets `name` to "Second {{unique}}"; then `GET /v1/venues/<V>` is requested
**Then**: The `name` is "Second {{unique}}"; its `updated_at` is the later of the two writes' timestamps
Traces: SC-26 (DATA-004 AC-2), (Failure table: conflict)
Check: fetch_url

**Scenario**: Owner's delete answers 204 and the record is gone
**Given**: An owner session; a venue `<D>` created by a `POST` in the same test
**When**: `DELETE /v1/venues/<D>` is sent; then `GET /v1/venues/<D>` is requested
**Then**: The DELETE answers 204; the GET answers 404
Traces: SC-27 (DATA-004 AC-3)
Check: fetch_url

**Scenario**: A write with no session to an existing venue is refused and changes nothing
**Given**: A seeded venue `<V>` with its `name` recorded; no session cookie
**When**: `PUT /v1/venues/<V>` is sent with `name` "Hack {{unique}}"; then `GET /v1/venues/<V>` is requested
**Then**: The PUT answers 401; the GET shows the recorded `name`, not "Hack {{unique}}"
Traces: SC-28 (DATA-004 AC-4)
Check: fetch_url

**Scenario**: A delete with no session is refused and the record remains
**Given**: A seeded venue `<V>`; no session cookie
**When**: `DELETE /v1/venues/<V>` is sent; then `GET /v1/venues/<V>` is requested
**Then**: The DELETE answers 401; the GET answers 200 with the venue's record
Traces: SC-29 (DATA-004 AC-5)
Check: fetch_url

**Scenario**: An 81-character name on a new venue is refused and the field is named
**Given**: An owner session; the schema `max` for venue `name` is 80
**When**: `POST /v1/venues` is sent with `name` of 81 copies of the letter `a` and a valid body otherwise
**Then**: The answer is 422 and its body names the field `name`; no venue with that name is stored
Traces: SC-30 (DATA-004 AC-6)
Check: fetch_url

**Scenario**: A field the schema does not name is refused and the field is named
**Given**: An owner session
**When**: `POST /v1/venues` is sent with a valid body and a field `colour` set to "red"
**Then**: The answer is 422 and its body names the field `colour`; no venue is stored by the request
Traces: SC-31 (DATA-004 AC-7)
Check: fetch_url

## E. Public add with a rate limit (DATA-005)

**Scenario**: The 21st sessionless response in an hour is refused with 429
**Given**: No session cookie; the caller has made no other response POST in the last hour
**When**: `POST /v1/responses` is sent 21 times in succession with a valid body (the fields the responses schema names)
**Then**: Requests 1 to 20 answer 201; request 21 answers 429
Traces: SC-32 (DATA-005 AC-1)
Check: fetch_url

**Scenario**: An owner's 25 adds in an hour are never refused for rate
**Given**: An owner session
**When**: `POST /v1/venues` is sent 25 times in succession with a valid body each time
**Then**: None of the 25 answers is 429; each answers 201
Traces: SC-33 (DATA-005 AC-2)
Check: fetch_url

**Scenario**: A sessionless order's price comes from the menu item, not the body
**Given**: No session cookie; the menu item `<M>` from `menu_items.json` with `price_m` 45000
**When**: `POST /v1/orders` is sent with a valid order body that names `<M>` and sets a client-sent `price` of 1 and a client-sent `status` of "paid"
**Then**: The answer is 201; the stored order's price equals 45000 (the menu item's price, not 1); its `status` is the server's initial status, not "paid"; its `created_at` and `updated_at` are set by the server
Traces: SC-34 (DATA-005 AC-3)
Check: fetch_url

**Scenario**: A sessionless add to meetups answers 401
**Given**: No session cookie
**When**: `POST /v1/meetups` is sent with a valid body
**Then**: The answer is 401 and no meetup is stored by the request
Traces: SC-35 (DATA-005 AC-4)
Check: fetch_url

**Scenario**: A sessionless change or removal of responses and orders answers 401
**Given**: No session cookie; a seeded response `<X>` and a seeded order `<O>` (ids read from their JSON files)
**When**: `PUT /v1/responses/<X>`, `DELETE /v1/responses/<X>`, `PUT /v1/orders/<O>` and `DELETE /v1/orders/<O>` are each sent
**Then**: Each of the four answers 401; a following `GET` of `<X>` and `<O>` still shows their seeded values
Traces: SC-35 (DATA-005 AC-4)
Check: fetch_url

## F. Picture upload (DATA-006)

**Scenario**: Owner uploads a PNG and receives a url that serves a WebP
**Given**: An owner session; a small PNG file
**When**: The PNG is posted as multipart with field `file` to `POST /v1/uploads`; then the returned url is requested
**Then**: The upload answers 200 or 201 with a JSON body `{"url": ...}`; the url answers 200 with `Content-Type: image/webp`
Traces: SC-36 (DATA-006 AC-1)
Check: fetch_url

**Scenario**: An upload with no session answers 401
**Given**: No session cookie; a small PNG file
**When**: The PNG is posted as multipart with field `file` to `POST /v1/uploads`
**Then**: The answer is 401 and no url is returned
Traces: SC-37 (DATA-006 AC-2)
Check: fetch_url

**Scenario**: A seeded member avatar path is returned unchanged
**Given**: The seed has run; `members.json` holds a member `<P>` whose avatar value is a `/images/...` path (read from the file)
**When**: `GET /v1/members/<P>` is requested
**Then**: The body's avatar value equals the path in `members.json` exactly
Traces: SC-38 (DATA-006 AC-3)
Check: fetch_url

## G. Frontend data layer (DATA-007)

**Scenario**: Typing in a list's search box sends q to the server and replaces the list
**Given**: The seed has run; the venues list page at `/admin/data/venues` is open with its search box (labelled "Search" in the design) and the list shows all 8 venues
**When**: The user types "ca phe" into the search box
**Then**: A request to the API carries `q=ca phe` in its query string; the list then shows only the venues the server returned for that query (the venue "Cà phê Muối" is shown), and the page did not filter the already-loaded list in the browser
Traces: SC-39 (DATA-007 AC-1)
Check: interact_page

**Scenario**: Load more appends pages of twelve until the total is reached
**Given**: The seed has run and a collection holds 30 records (the tester arranges 30 by owner-session POSTs if the seed has fewer); a list page with page size 12 is open
**When**: The page mounts; then the "load more" control is pressed twice
**Then**: The list shows 12 items after mount, 24 after the first press, and 30 after the second press; the control is no longer offered after 30
Traces: SC-40 (DATA-007 AC-2)
Check: interact_page

**Scenario**: A server 422 on save shows the server's message as the error
**Given**: An owner session; the venue editor on `/admin/data/venues` is open for a seeded venue
**When**: The user types 81 copies of the letter `a` into the name field and presses Save
**Then**: The editor shows the server's message naming `name` as its error text; the error is an Error whose message is that server message; the venue's name in the list is unchanged
Traces: SC-41 (DATA-007 AC-3)
Check: interact_page

**Scenario**: A failed delete or upload throws with the server's message
**Given**: A list page is open and the owner's session has ended (the session cookie is removed by the tester)
**When**: The user presses Delete on a venue and confirms; then the user chooses a picture to upload in the picture field of the editor
**Then**: The delete shows the server's 401 message as its error and the venue stays in the list; the upload shows the server's 401 message as its error and no url is saved into the field
Traces: SC-41 (DATA-007 AC-3)
Check: interact_page

**Scenario**: A saved record shows its new value in a mounted list without reload
**Given**: An owner session; the venues list at `/admin/data/venues` is open and shows a seeded venue `<V>` with its current name
**When**: The user edits the name of `<V>` to "Đổi {{unique}}" in the editor and presses Save
**Then**: Without reloading the page, the list shows "Đổi {{unique}}" for `<V>`; the list was fetched again after the save
Traces: SC-42 (DATA-007 AC-4)
Check: interact_page

**Scenario**: Save and delete requests carry the session credentials
**Given**: An owner session; the venues list at `/admin/data/venues` is open
**When**: The user edits and saves a venue, then deletes a test venue created for the case
**Then**: Each write request sent by the page has credentials mode "include" (the session cookie is sent with it)
Traces: SC-42 (DATA-007 AC-4)
Check: interact_page

**Scenario**: The first load hides content until the requests end, and shows it without moving
**Given**: The seed has run; the server holds the first list answer for 3 seconds (the tester arranges the held answer with interact_page); the venues list at `/admin/data/venues` is opened
**When**: The page loads; the element `main` is read at 500 ms and again after the held answer ends
**Then**: At 500 ms the list content is hidden; after the answer ends, within 1.5 seconds of the load starting, the content is visible and the content's position is unchanged from the 500 ms reading except for its own height
Traces: SC-43 (DATA-007 AC-5)
Check: interact_page

**Scenario**: With the database refused, the API answers 503 UNAVAILABLE
**Given**: The seed has run; the tester takes the database away with `set_db_available` off while the backend keeps running
**When**: `GET /v1/venues?limit=12` is requested
**Then**: The answer is 503 and its error code is UNAVAILABLE; the tester restores the database afterwards
Traces: SC-44 (DATA-007 AC-6), contract (503 UNAVAILABLE for a refused dependency)
Check: fetch_url

**Scenario**: With the API unreachable, a list page shows its error state
**Given**: The tester takes the database away with `set_db_available` off while the backend keeps running; the database is restored after the case
**When**: The venues list page `/admin/data/venues` is loaded
**Then**: The page shows the list's error message (not an empty list and not a loading state), and no venue names are shown
Traces: SC-44 (DATA-007 AC-6)
Check: render_url

**Scenario**: With the API unreachable, a save is not shown as saved
**Given**: An owner session; the venues list is open with a seeded venue `<V>` named "Quán gốc"; the tester takes the database away with `set_db_available` off
**When**: The user changes the name of `<V>` to "Không lưu" and presses Save
**Then**: The editor shows an error; the list still shows "Quán gốc" for `<V>` and does not show "Không lưu" as saved; after the database is restored, `GET /v1/venues/<V>` shows "Quán gốc"
Traces: SC-44 (DATA-007 AC-6)
Check: interact_page

**Scenario**: The bundle's data layer lists only index.ts and schema.json in src/data
**Given**: The repository at the story's branch head
**When**: The contents of `code/frontend/src/data/` are listed; the exports of `index.ts` are read
**Then**: The directory holds exactly `index.ts` and `schema.json`; `index.ts` exports `useCollection`, `useRecord`, `saveRecord`, `deleteRecord`, `uploadPicture` and `schema` with the same names as before the story
Traces: SC-45 (DATA-007 AC-7)
Check: manual
Why manual: no instrument of this pipeline lists the repository tree or reads source exports of a built bundle; the deployed bundle carries no file listing. The case is also answered by the reviewer's read of the branch.

**Scenario**: The data layer calls the API under /api and never a bare path
**Given**: The venues list page `/admin/data/venues` is open and the built frontend has no `VITE_API_URL` set
**When**: The page loads and the list is read
**Then**: Every request the data layer sends has a URL starting with `/api/v1/`; none is sent to a bare `/v1/` path on the page's origin
Traces: SC-45 (DATA-007 AC-7; base `import.meta.env.VITE_API_URL ?? "/api"`)
Check: interact_page

## H. Contract rules for the endpoints this story's collections already expose

**Scenario**: A failed query answers 500 INTERNAL, not a dependency error
**Given**: The seed has run; the tester renames the `meetups` table with `set_db_state` so that a read of it fails (the tester restores the name afterwards)
**When**: `GET /v1/meetups?limit=12` is requested
**Then**: The answer is 500 and its error code is INTERNAL; the body does not contain the table name or the SQL text
Traces: contract (500 INTERNAL for a failed query)
Check: fetch_url

## Not checked here

- SC-5 database side: the CHECK constraint refusing a direct insert of an 81-character name. No instrument can insert SQL directly; the API refusal (SC-5, SC-30) is the observable form.
- SC-8 index: the index on (updated_at DESC, id) is not visible over HTTP. Only the position behaviour is checked (SC-8 case).
- SC-8 columns: presence of `position`, `source` and `updated_at` as columns is observed through the answers, not the schema.
- Owner-session cases (SC-18, SC-25, SC-26, SC-27, SC-30, SC-31, SC-33, SC-36, SC-8 POST, SC-39 to SC-42 writes, SC-41 delete/upload while signed in): these need an owner/Admin session. Until the `auth` story has merged, no session exists and every write answers 401; the story's session seam must accept the tester's owner session for these cases to be observed. They are listed in the story as depending on `auth`.
- SC-6 and SC-5 need a seeded record id from the JSON file; if the seed changed the ids, the case reads them again from the file.
- Organizer role: the SRS names an Organizer who reads and writes within the scoping of owning modules. This module defines no Organizer write right; the default is that a write needs the owner session. Organizer-scoped cases belong to `meetups`, `survey`, `drinks` and `billing`.

## Traceability — story criteria covered

| Criterion | Cases |
|---|---|
| SC-1 | Seeded row count of every collection |
| SC-2 | Seeded menu item keeps its price and name |
| SC-3 | A seeded meetup's venue is an existing venue id |
| SC-4 | Venues with no sort come back in the JSON file's order |
| SC-5 | Owner's PUT of an 81-character venue name is refused |
| SC-6 | Meetup m-14 keeps invited 7 after a response is added |
| SC-7 | Records come back with the JSON's field names |
| SC-8 | A record added later takes the largest position plus one |
| SC-9 | Paging returns three of eight venues |
| SC-10 | A limit above 100 is capped at 100 |
| SC-11 | Status filter returns only locked meetups |
| SC-12 | Repeated status filter returns either status |
| SC-13 | Date range inclusive; price range inclusive |
| SC-14 | Search ignores accents |
| SC-15 | Search ignores case and accents; search limited to one field |
| SC-16 | A match on page 3 is on page 1 |
| SC-17 | Seeded records come back in position order |
| SC-18 | An edited record is first when sorted by newest update |
| SC-19 | Unknown sort and unknown filter are refused and named |
| SC-20 | An empty filter value filters nothing |
| SC-21 | A page beyond the last returns no items and the real total |
| SC-22 | Reading one meetup returns the JSON field names |
| SC-23 | Unknown meetup id answers 404 |
| SC-24 | Visitor reads omit private fields (one read, list, responses) |
| SC-25 | Owner adds a venue and gets a server-made id and timestamps |
| SC-26 | Owner's change stored; two writes, last wins |
| SC-27 | Owner's delete answers 204 and the record is gone |
| SC-28 | Write with no session refused, record unchanged |
| SC-29 | Delete with no session refused, record remains |
| SC-30 | 81-character name refused and named |
| SC-31 | Field the schema does not name refused and named |
| SC-32 | 21st sessionless response in an hour refused with 429 |
| SC-33 | Owner's 25 adds never refused for rate |
| SC-34 | Sessionless order price comes from the menu item |
| SC-35 | Sessionless add to meetups, and change/removal of responses and orders, answer 401 |
| SC-36 | Owner uploads a PNG; url serves WebP |
| SC-37 | Upload with no session answers 401 |
| SC-38 | Seeded member avatar path unchanged |
| SC-39 | Typing in a search box sends q to the server |
| SC-40 | Load more gives 12, 24, 30 |
| SC-41 | Server message thrown on save; delete and upload throw on non-2xx |
| SC-42 | Saved value shows in a mounted list; writes send credentials |
| SC-43 | Content hidden until requests end, then shown without moving |
| SC-44 | API unreachable: 503 UNAVAILABLE, error state, unsaved write not shown as saved |
| SC-45 | src/data contents and exports (manual); requests under /api |

Every criterion SC-1 … SC-45 has at least one case. Contract cases added: GET list envelope, 404 on unknown id, 422 naming for unknown sort and filter, 500 INTERNAL for a failed query, 503 UNAVAILABLE for a refused database.

## Notes for TL review

1. **Status code conflict.** The contract rule for a request field the contract does not define is 400. DATA-004 and SC-30/SC-31 name 422 with the field's name for a field the schema does not name. This file follows the story and the SRS (422). TL to confirm which rule the contract states for body fields.
2. **`_source` naming.** DATA-001 stores `_source` as `source`; DATA-003 says records come back with the JSON's field names. The SC-7 case expects the key set to match the JSON record, so the returned name of `_source` must be decided by TL and written in `services.md`.
3. **Collection path form.** The API uses the schema's collection names (`menu_items`); the admin route uses `menu-items`. The cases use the API form.
4. **Search implementation.** `unaccent` or a folded column is left to TL's `erd.md` decision; the cases check behaviour only.
5. **Organizer write right.** The SRS names the Organizer but gives no write right at this module; left to the owning modules.
