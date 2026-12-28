# Test cases — Drink orders: pick drinks, own-order edit, totals and lock orders

Module: `drinks` · Story: `docs/drinks/stories/drink-orders-pick-drinks-own-order-edit-totals-and.md` · SRS: `docs/drinks/SRS.md` (DRNK-001 … DRNK-005)
Risk: **high** — the cases write money-bearing order lines, enforce the own-lines-only permission and the lock. Every story criterion (SC-1 … SC-40) has at least one case; the failure rows of the SRS (invalid input, boundary, not found, not permitted, conflict, upstream failure) have their own cases.

## Fixtures

Seeded records (`code/frontend/src/data/*.json`, loaded at start-up) that the cases name:

- Meetup `m-14` "Year-end catch-up", status `ordering`, organizer `m-linh` (Linh Nguyen), venue `v-tra-chieu` ("Trà Chiều 27"), `orders_locked` false. Its `invite_code` is in `meetups.json`; the cases call it `<m-14 invite code>`.
- Answers on `m-14`: Going — `r-14-linh` (Linh Nguyen, `m-linh`), `r-14-an` (An Pham, `m-an`), `r-14-bao` (Bao Le, `m-bao`), `r-14-chi` (Chi Vo, `m-chi`), `r-14-hana` (Hana Dang, `m-hana`); Not going — `r-14-duy` (Duy Hoang, `m-duy`).
- Orders on `m-14` (5 lines, 5 drinks, total 236.000 ₫): `o-14-linh` (mi-tc-1 "Trà sen vàng", L, 52.000 ₫), `o-14-an` (mi-tc-2 "Trà oolong sữa", M, 42.000 ₫), `o-14-bao` (mi-tc-4 "Hồng trà sữa trân châu", L, 46.000 ₫), `o-14-chi` (mi-tc-5 "Cà phê cốt dừa", M, 49.000 ₫), `o-14-hana` (mi-tc-3 "Trà vải hoa hồng", M, 47.000 ₫).
- Menu of `v-tra-chieu`: mi-tc-1 M 45.000 / L 52.000; mi-tc-2 M 42.000 / L 49.000; mi-tc-3 M 47.000 / L 54.000; mi-tc-4 M 39.000 / L 46.000; mi-tc-5 M 49.000 / L 56.000.
- Venue `v-hem-xanh` ("Hẽm Xanh Coffee") was not created by `m-linh`.
- Accounts: the organizer account signs in as Linh Nguyen (`m-linh`); Chi Vo (`m-chi`) is a Member and a Going participant of `m-14`, not its organizer.
- "A Going guest" = a guest who answered Going on `m-14` through `POST /v1/responses` and holds the `personal_token` it returned (`{{guest_token}}`). Guest tokens are not seeded.

`set_db_state` arrangements are restored at the end of the case that changed them, unless the case says otherwise.

## Scenarios

### Drinks page (DRNK-001)

**Scenario**: Drinks page with no meetup shows the empty card
**Given**: a newly signed-up organizer account that organises no meetup
**When**: `/drinks` is opened
**Then**: the page shows "No meetup to order for" and "Start a meetup, lock the café, and the menu appears here."; no picker and no figure cards show
Traces: SC-1 (DRNK-001 AC-1)
Check: render_url

**Scenario**: Meetup without a café shows "No café yet" and no picker
**Given**: set_db_state sets `m-14` to status `surveying` with `venue` null
**When**: `/drinks?m=m-14` is opened by Linh Nguyen
**Then**: the page shows "No café yet" and "Drinks come from the café's menu. Lock the time and café on the Survey page first."; no "Pick a drink" card and no radio row show
Traces: SC-2 (DRNK-001 AC-2)
Check: render_url

**Scenario**: Figures show 3 of 5 Going people ordered and name the two still to order
**Given**: set_db_state removes `o-14-chi` and `o-14-hana` from `m-14`, so Linh, An and Bao have ordered and Chi and Hana have not; the five Going answers stay
**When**: `/drinks?m=m-14` is opened by Linh Nguyen
**Then**: "People who ordered" reads "3 / 5" with a progress bar; "Still to order" reads 2 with the names "Chi Vo" and "Hana Dang"; "Everyone has ordered" does not show
Traces: SC-3 (DRNK-001 AC-3)
Check: render_url

**Scenario**: All Going people have ordered
**Given**: `m-14` as seeded (5 Going, 5 orders)
**When**: `/drinks?m=m-14` is opened by Linh Nguyen
**Then**: "People who ordered" reads "5 / 5"; "Still to order" reads 0; "Everyone has ordered" shows
Traces: SC-4 (DRNK-001 AC-4)
Check: render_url

**Scenario**: Drinks ordered and Order total add up the lines
**Given**: set_db_state sets the orders of `m-14` to exactly two lines: Linh Nguyen, mi-tc-1 size M quantity 2 (90.000 ₫), and Bao Le, mi-tc-3 size M quantity 1 priced 50.000 ₫ (set_db_state sets mi-tc-3 `price_m` to 50000 for this case)
**When**: `/drinks?m=m-14` is opened by Linh Nguyen
**Then**: "Drinks ordered" reads 3; "Order total" reads "140.000 ₫"
Traces: SC-5 (DRNK-001 AC-5)
Check: render_url

**Scenario**: Organizer sees "Lock orders" and its hint while orders are open
**Given**: `m-14` with `orders_locked` false, signed in as Linh Nguyen (organizer)
**When**: `/drinks?m=m-14` is opened
**Then**: a "Lock orders" button shows, and the hint "After you lock, nobody can add, change or remove a drink." shows beside it
Traces: SC-6 (DRNK-001 AC-6)
Check: render_url

**Scenario**: A Member who is not the organizer sees no "Lock orders" button
**Given**: signed in as Chi Vo (`m-chi`), a Going Member of `m-14` who is not its organizer; `m-14` orders open
**When**: `/drinks?m=m-14` is opened
**Then**: the text "Lock orders" and its hint do not appear anywhere on the page; the figure cards still show
Traces: SC-7 (DRNK-001 AC-7)
Check: render_url

**Scenario**: Caption counts six order lines
**Given**: set_db_state adds a sixth line for Linh Nguyen on `m-14` (mi-tc-5, size M, quantity 1), so `m-14` has 6 lines
**When**: `/drinks?m=m-14` is opened by Linh Nguyen
**Then**: the caption under the totals reads "Lines ordered: 6. Each person edits only their own lines."
Traces: SC-8 (DRNK-001 AC-8)
Check: render_url

**Scenario**: Meetup selector without `?m=` selects the first ordering or locked meetup
**Given**: Linh Nguyen organises `m-14` (ordering) and `m-13` (split) and the settled meetups of the seed
**When**: `/drinks` is opened with no `m` parameter
**Then**: "Choose a meetup" shows "Year-end catch-up" (`m-14`) as the selected meetup, not "Sprint wrap-up drinks"
Traces: SC-9 (DRNK-001 AC-1, selector rule)
Check: render_url

**Scenario**: `?m=` takes precedence over the default selection
**Given**: the same account and meetups as the previous case
**When**: `/drinks?m=m-13` is opened
**Then**: "Choose a meetup" shows "Sprint wrap-up drinks" as selected, and the figure cards show that meetup's orders
Traces: SC-9 (DRNK-001 AC-1, selector rule)
Check: render_url

**Scenario**: Selector falls back to the newest meetup when none is ordering or locked
**Given**: set_db_state sets every ordering or locked meetup of Linh Nguyen to `settled`, and adds a meetup "Newest test meetup" of Linh Nguyen created after all others (restored after)
**When**: `/drinks` is opened with no `m` parameter
**Then**: "Choose a meetup" shows "Newest test meetup" as selected
Traces: SC-9 (DRNK-001 AC-1, selector rule)
Check: render_url

**Scenario**: The locked line shows above the figures when orders are locked
**Given**: set_db_state sets `orders_locked` true on `m-14` (restored after), signed in as Linh Nguyen
**When**: `/drinks?m=m-14` is opened
**Then**: the line "Orders are locked" with a lock icon shows before the four figure cards in the page's reading order; the "Lock orders" button does not show
Traces: SC-10 (DRNK-001 AC-6)
Check: render_url

### Pick a drink (DRNK-002)

**Scenario**: Picker lists the café's four menu items as radio rows with M prices and selects the first
**Given**: set_db_state creates a venue "Test Café Four" with four menu items (M prices 40.000, 45.000, 50.000 and 55.000 ₫), moves `m-14` to it and removes its orders (restored after); signed in as Linh Nguyen
**When**: `/drinks?m=m-14` is opened
**Then**: the "Pick a drink" card shows four radio rows, each with its name and its "M" price; the first row is checked and the other three are not
Traces: SC-11 (DRNK-002 AC-1)
Check: interact_page

**Scenario**: Choosing size L shows the L price on the size button
**Given**: `m-14` on `v-tra-chieu`, with "Trà sen vàng" (mi-tc-1, M 45.000 ₫, L 52.000 ₫) selected, signed in as Linh Nguyen
**When**: the "L" size option is pressed
**Then**: the size option reads "L · 52.000 ₫" and is the pressed option; the "M" option is not pressed
Traces: SC-12 (DRNK-002 AC-2)
Check: interact_page

**Scenario**: Add to my order stores the line and shows it in Your order with the total
**Given**: set_db_state removes `o-14-linh` so Linh Nguyen has no lines on `m-14` (restored after); "Trà sen vàng" selected
**When**: size M, sugar 50%, ice "Regular ice" and quantity 2 are chosen, then "Add to my order" is pressed
**Then**: "Your order" shows "2 × Trà sen vàng", the options line "M · 50% · Regular ice" and the line amount "90.000 ₫"; "Your total" reads "90.000 ₫"
Traces: SC-13 (DRNK-002 AC-3)
Check: interact_page

**Scenario**: A client-sent amount is ignored and the stored amount is menu price times quantity
**Given**: a Going guest holds `{{guest_token}}` for `m-14`
**When**: `POST /v1/orders` is sent with header `X-Guest-Token: {{guest_token}}` and body `{"meetup":"m-14","item":"mi-tc-1","size":"M","sugar":"50","ice":"regular","note":"","qty":2,"amount":1}`
**Then**: the response is `201`; the body's `amount` is `90000` and `qty` is `2`; the stored line has the same amount
Traces: SC-14 (DRNK-002 AC-4; contract `POST /v1/orders`, `amount` accepted and discarded)
Check: fetch_url

**Scenario**: A note of 120 characters is accepted and 121 is refused naming `note`
**Given**: a Going guest holds `{{guest_token}}` for `m-14` and has no line yet
**When**: `POST /v1/orders` is sent with a valid body and `note` of 120 characters; then again with `note` of 121 characters
**Then**: the first answers `201`; the second answers `422` `VALIDATION_FAILED` with `details[0]` = `{"field":"note","code":"TOO_LONG"}`; the second line is not stored
Traces: SC-15 (DRNK-002 AC-5)
Check: fetch_url

**Scenario**: The quantity stepper stays at 9 when plus is pressed
**Given**: the picker on `m-14` for Linh Nguyen with the quantity stepper at 9
**When**: the stepper's plus control is pressed
**Then**: the quantity still reads 9 and never shows 10
Traces: SC-16 (DRNK-002 AC-6)
Check: interact_page

**Scenario**: Out-of-range or unlisted order values are refused with 422 naming the field
**Given**: a Going guest holds `{{guest_token}}` for `m-14`
**When**: four `POST /v1/orders` requests are sent, each otherwise valid: (a) `qty` 10; (b) `size` "XL"; (c) `sugar` "40"; (d) `ice` "extra"
**Then**: (a) `422` with `details[0]` = `{"field":"qty","code":"OUT_OF_RANGE"}`; (b) `422` with field `size` and code `NOT_ALLOWED_VALUE`; (c) `422` with field `sugar` and code `NOT_ALLOWED_VALUE`; (d) `422` with field `ice` and code `NOT_ALLOWED_VALUE`; none of the four lines is stored
Traces: SC-16 (DRNK-002 AC-6; SRS failure row "Invalid input"; contract `POST /v1/orders` 422 triggers)
Check: fetch_url

**Scenario**: A café with an empty menu shows the no-menu line
**Given**: set_db_state moves `m-14` to a venue with zero menu items (restored after); signed in as Linh Nguyen
**When**: `/drinks?m=m-14` is opened
**Then**: the page shows "This café has no menu yet. The organizer can add drinks under Order totals."; no radio row shows
Traces: SC-17 (DRNK-002 AC-7)
Check: render_url

**Scenario**: Your order with no lines shows the dashed empty state
**Given**: set_db_state removes `o-14-linh`, so Linh Nguyen has no lines on `m-14` (restored after)
**When**: `/drinks?m=m-14` is opened
**Then**: "Your order" shows "Nothing yet. Pick a drink on the left."
Traces: SC-18 (DRNK-002 AC-8)
Check: render_url

**Scenario**: Remove this drink removes the line and lowers Your total
**Given**: set_db_state gives Linh Nguyen two lines on `m-14`: `o-14-linh` (Trà sen vàng, L, 52.000 ₫) and a line mi-tc-5 size M quantity 1 (49.000 ₫); "Your total" reads "101.000 ₫" (restored after)
**When**: "Remove this drink" is pressed on the "Trà sen vàng" line
**Then**: the "Trà sen vàng" line is gone; "Your total" reads "49.000 ₫"
Traces: SC-19 (DRNK-002 AC-9)
Check: interact_page

**Scenario**: A Not-going guest is refused when posting a drink
**Given**: a guest answered Not going on `m-14` through `POST /v1/responses` (`rsvp` `not_going`) and holds `{{not_going_token}}`
**When**: `POST /v1/orders` is sent with `X-Guest-Token: {{not_going_token}}` and a valid body for `mi-tc-1`
**Then**: the response is `403` `PERMISSION_DENIED` with `details[0]` = `{"code":"NOT_GOING"}`; no line is stored
Traces: SC-20 (DRNK-002 AC-10; contract `POST /v1/orders`)
Check: fetch_url

**Scenario**: The invite page shows no drink picker to a Not-going guest
**Given**: the Not-going guest's token `{{not_going_token}}` for `m-14`
**When**: `/join/<m-14 invite code>?me={{not_going_token}}` is opened
**Then**: the page shows no "Pick a drink" card, no radio row and no "Add to my order" button
Traces: SC-20 (DRNK-002 AC-10)
Check: render_url

**Scenario**: On the invite page the picker and Your order are stacked
**Given**: a Going guest holds `{{guest_token}}` for `m-14`
**When**: `/join/<m-14 invite code>?me={{guest_token}}` is opened at 1440×790
**Then**: the "Pick a drink" card's bottom edge is above the top edge of the "Your order" card, and both cards start at the same left edge (one column, no side-by-side columns)
Traces: SC-21 (DRNK-002 AC-11)
Check: measure_styles

**Scenario**: The invite page's picker view has no list of other people's lines
**Given**: the Going guest `{{guest_token}}` for `m-14`, while `m-14` has five other people's lines
**When**: `/join/<m-14 invite code>?me={{guest_token}}` is opened
**Then**: the page's text does not contain "What the group ordered" and does not contain "Only this person can change their order"
Traces: SC-21 (DRNK-002 AC-11)
Check: render_url

**Scenario**: A failed save keeps the cart unchanged and shows an error
**Given**: set_db_state gives Linh Nguyen one line on `m-14`: "Trà sen vàng" M, 50%, Regular ice, quantity 1, so "Your total" reads "45.000 ₫"; the next `POST /v1/orders` is answered `500` by a held response
**When**: "Trà oolong sữa" (M) is chosen and "Add to my order" is pressed
**Then**: an error message shows in an alert region (`role=alert`) with non-empty text; "Your order" still lists only the "Trà sen vàng" line; "Your total" still reads "45.000 ₫"; the chosen drink and options stay selected in the picker
Traces: SC-22 (DRNK-002 AC-3; SRS failure row "Upstream failure")
Check: interact_page

**Scenario**: A save refused because the database is unreachable answers 503 and stores nothing
**Given**: a Going guest holds `{{guest_token}}` for `m-14`; set_db_available takes the database away while the backend keeps running (restored after the case)
**When**: `POST /v1/orders` is sent with `X-Guest-Token: {{guest_token}}` and a valid body
**Then**: the response is `503` `UNAVAILABLE`; after the database is restored, `GET /v1/orders?meetup=m-14` shows no new line for this guest
Traces: SC-22 (DRNK-002 AC-3; SRS failure row "Upstream failure"; contract §2.3 503)
Check: fetch_url

### Own-order edit and the lock (DRNK-003)

**Scenario**: Another person's line cannot be changed or deleted
**Given**: Linh Nguyen's line `o-14-linh` on `m-14`; signed in as Chi Vo (`m-chi`)
**When**: `PUT /v1/orders/o-14-linh` is sent with `{"qty":3}`; then `DELETE /v1/orders/o-14-linh` is sent
**Then**: both answer `403` `PERMISSION_DENIED`; `GET /v1/orders/o-14-linh` still shows `qty` 1 and `amount` 52000
Traces: SC-23 (DRNK-003 AC-1)
Check: fetch_url

**Scenario**: What the group ordered lists the others' lines read-only with lock icons
**Given**: `m-14` with the five seeded lines by five people; signed in as Chi Vo (`m-chi`)
**When**: `/drinks?m=m-14` is opened
**Then**: the heading "What the group ordered" shows the other people's lines, for example "Linh Nguyen" with "Trà sen vàng"; each of those lines carries a lock icon labelled "Only this person can change their order"; Chi Vo's own lines appear under "Your order" only
Traces: SC-24 (DRNK-003 AC-2)
Check: render_url

**Scenario**: The orders list returns every line of a meetup to a Participant
**Given**: `m-14` as seeded; signed in as Chi Vo (`m-chi`), a Participant
**When**: `GET /v1/orders?meetup=m-14` is sent
**Then**: the response is `200`; `items` holds all five lines, including `o-14-linh` with `member` "m-linh"; no item carries a `response` key
Traces: SC-24 (DRNK-003 AC-2; contract `GET /v1/orders` visibility)
Check: fetch_url

**Scenario**: The organizer presses Lock orders and the page shows the locked line
**Given**: `m-14` status `ordering` with orders open, signed in as Linh Nguyen; `orders_locked` is set back to false after the case
**When**: "Lock orders" is pressed on `/drinks?m=m-14`
**Then**: the line "Orders are locked" with a lock icon shows; the "Lock orders" button is gone; the stage label reads "Ordering"
Traces: SC-25 (DRNK-003 AC-3)
Check: interact_page

**Scenario**: Locking a Locked meetup moves it to Ordering (API)
**Given**: set_db_state sets `m-14` status `locked` with no orders and `orders_locked` false (restored after); signed in as Linh Nguyen
**When**: `POST /v1/meetups/m-14/order-lock` is sent
**Then**: the response is `200`; `GET /v1/meetups/m-14` shows status `ordering` and `orders_locked` true
Traces: SC-25 (DRNK-003 AC-3; contract `POST /v1/meetups/{id}/order-lock`)
Check: fetch_url

**Scenario**: Locked orders refuse create, change and delete with the locked message
**Given**: `m-14` with `orders_locked` true (set_db_state); a Going guest holds `{{guest_token}}` and owns a line `{{guest_line}}` on `m-14` created before the lock
**When**: `POST /v1/orders` with a valid body; `PUT /v1/orders/{{guest_line}}` with `{"qty":2}`; `DELETE /v1/orders/{{guest_line}}`, each with the guest token
**Then**: each answers `409` `CONFLICT` with `details[0].code` `ORDERS_LOCKED` and `message` "Orders are locked. Ask the organizer if something has to change."; `{{guest_line}}` keeps its quantity and is not deleted
Traces: SC-26 (DRNK-003 AC-4)
Check: fetch_url

**Scenario**: A locked picker is disabled and shows the locked sentence
**Given**: `m-14` with `orders_locked` true (set_db_state); Linh Nguyen has line `o-14-linh`
**When**: `/drinks?m=m-14` is opened
**Then**: the menu radio rows, the size, sugar and ice options, the note field, the quantity stepper and "Add to my order" are disabled; no "Remove this drink" button shows; the card shows "Orders are locked. Ask the organizer if something has to change." with a lock icon
Traces: SC-27 (DRNK-003 AC-5)
Check: interact_page

**Scenario**: Lock orders on a meetup with no café is refused
**Given**: set_db_state sets `m-14` to status `surveying` with `venue` null and `orders_locked` false (restored after); signed in as Linh Nguyen
**When**: `POST /v1/meetups/m-14/order-lock` is sent
**Then**: the response is `409` `CONFLICT` with `details[0].code` `VENUE_NOT_LOCKED`; `GET /v1/meetups/m-14` still shows `orders_locked` false
Traces: SC-28 (DRNK-003 AC-6)
Check: fetch_url

**Scenario**: A Participant who is not the organizer cannot lock orders
**Given**: signed in as Chi Vo (`m-chi`), a Going Participant of `m-14`; `orders_locked` false
**When**: `POST /v1/meetups/m-14/order-lock` is sent
**Then**: the response is `403` `PERMISSION_DENIED`; `GET /v1/meetups/m-14` still shows `orders_locked` false
Traces: SC-29 (DRNK-003 AC-7; contract `POST /v1/meetups/{id}/order-lock`)
Check: fetch_url

**Scenario**: A person who is not a Participant gets 404 on the lock
**Given**: a Member account that has no response on `m-14` and is not its organizer; signed in as that account
**When**: `POST /v1/meetups/m-14/order-lock` is sent
**Then**: the response is `404` `NOT_FOUND`
Traces: contract (`POST /v1/meetups/{id}/order-lock`: 404 for a non-Participant; DRNK-003 AC-7)
Check: fetch_url

**Scenario**: The first drink added to a Locked meetup moves it to Ordering with orders still open
**Given**: set_db_state sets `m-14` status `locked`, removes its orders and sets `orders_locked` false (restored after); a Going guest holds `{{guest_token}}`
**When**: `POST /v1/orders` is sent with `X-Guest-Token: {{guest_token}}` and a valid body for `mi-tc-1`
**Then**: the response is `201`; `GET /v1/meetups/m-14` shows status `ordering` and `orders_locked` false
Traces: SC-30 (DRNK-003 AC-3; SRS assumption on Locked → Ordering)
Check: fetch_url

### Order totals (DRNK-004)

**Scenario**: By person lists each person's drinks and amount with the grand total
**Given**: set_db_state sets the orders of `m-14` to Linh Nguyen mi-tc-1 size M quantity 2 (90.000 ₫) and Bao Le mi-tc-1 size L quantity 1 (52.000 ₫) (restored after); signed in as Linh Nguyen (organizer)
**When**: `/drinks?m=m-14` is opened and the "By person" tab is pressed
**Then**: two rows show: "Linh Nguyen" with 2 drinks and "90.000 ₫", and "Bao Le" with 1 drink and "52.000 ₫"; "Everything ordered" reads "142.000 ₫"
Traces: SC-31 (DRNK-004 AC-1)
Check: interact_page

**Scenario**: By drink counts M, L and quantity for one drink
**Given**: set_db_state sets the orders of `m-14` to three lines of mi-tc-1 "Trà sen vàng": Linh Nguyen size M quantity 1, Bao Le size M quantity 2, Chi Vo size L quantity 1 (restored after); signed in as Linh Nguyen
**When**: the "By drink" tab is pressed
**Then**: the "Trà sen vàng" row shows M 3, L 1, quantity 4 and amount "187.000 ₫"; "Everything ordered" reads "187.000 ₫"
Traces: SC-32 (DRNK-004 AC-2)
Check: interact_page

**Scenario**: Totals tabs show "Nobody has ordered yet." with no orders
**Given**: set_db_state removes every order of `m-14` (restored after); signed in as Linh Nguyen
**When**: the "By person" tab is pressed, then the "By drink" tab
**Then**: on each tab the text "Nobody has ordered yet." shows
Traces: SC-33 (DRNK-004 AC-3)
Check: interact_page

**Scenario**: Both totals tabs show the same grand total, equal to the sum of the lines
**Given**: `m-14` as seeded (five lines); signed in as Linh Nguyen
**When**: the "By person" tab is pressed and "Everything ordered" is read; then the "By drink" tab is pressed and "Everything ordered" is read
**Then**: both read "236.000 ₫", which equals 52.000 + 42.000 + 46.000 + 49.000 + 47.000 ₫ (each line priced from the menu at its size)
Traces: SC-34 (DRNK-004 AC-4)
Check: interact_page

**Scenario**: Order summary for the organizer matches the seeded orders (API)
**Given**: `m-14` as seeded; signed in as Linh Nguyen (organizer)
**When**: `GET /v1/meetups/m-14/order-summary` is sent
**Then**: the response is `200`; `lines` 5; `drinks_ordered` 5; `order_total` 236000; `going` 5; `still_to_order` is empty; `by_person` and `by_drink` each sum to 236000; `orders_locked` false
Traces: SC-34 (DRNK-004 AC-4; contract `GET /v1/meetups/{id}/order-summary`)
Check: fetch_url

**Scenario**: Order summary refuses an anonymous caller and a non-Participant
**Given**: `m-14` as seeded; one request with no session and no token; one from a Member account with no response on `m-14`
**When**: `GET /v1/meetups/m-14/order-summary` is sent by each caller
**Then**: the anonymous request answers `401` `UNAUTHENTICATED`; the non-Participant's request answers `404` `NOT_FOUND`
Traces: contract (`GET /v1/meetups/{id}/order-summary`: 401 and 404)
Check: fetch_url

**Scenario**: The totals card shows three tabs
**Given**: `m-14` as seeded; signed in as Linh Nguyen
**When**: `/drinks?m=m-14` is opened
**Then**: the totals card shows the tabs "By person", "By drink" and "Menu"
Traces: SC-35 (DRNK-004 AC-5)
Check: render_url

### Add a drink to the menu (DRNK-005)

**Scenario**: Organizer adds a drink to a venue they added and it appears in the menu and the picker
**Given**: set_db_state creates venue "Linh's test café" with `created_by` `m-linh` and moves `m-14` to it with no orders (restored after); signed in as Linh Nguyen
**When**: on the "Menu" tab, "Drink" is filled with "Matcha latte", "Size M" with 55000 and "Size L" with 65000, and "Add to menu" is pressed
**Then**: the Menu list shows "Matcha latte" with "M 55.000 ₫ · L 65.000 ₫"; "Pick a drink" shows a radio row named "Matcha latte"
Traces: SC-36 (DRNK-005 AC-1)
Check: interact_page

**Scenario**: A name with an empty or zero M price adds nothing
**Given**: the venue from the previous case, signed in as Linh Nguyen, on the "Menu" tab
**When**: (a) "Drink" is "Oat latte", "Size M" empty, "Size L" 60000, "Add to menu" is pressed; (b) "Drink" is "Oat latte", "Size M" 0, "Add to menu" is pressed
**Then**: after each press "Oat latte" is not in the Menu list and not in the picker
Traces: SC-37 (DRNK-005 AC-2)
Check: interact_page

**Scenario**: A non-organizer sees the neutral line and no menu form
**Given**: signed in as Chi Vo (`m-chi`), not the organizer of `m-14`
**When**: `/drinks?m=m-14` is opened and the "Menu" tab is pressed
**Then**: the text "The organizer keeps this menu up to date." shows; no "Drink", "Size M", "Size L" field and no "Add to menu" button show
Traces: SC-38 (DRNK-005 AC-3)
Check: interact_page

**Scenario**: Adding to a venue this organizer did not add is refused with 403
**Given**: `v-hem-xanh` was not created by Linh Nguyen; signed in as Linh Nguyen
**When**: `POST /v1/menu_items` is sent with `{"venue":"v-hem-xanh","name":"Oat latte","kind":"other","price_m":55000}`
**Then**: the response is `403` `PERMISSION_DENIED`; the menu of `v-hem-xanh` is unchanged
Traces: SC-39 (DRNK-005 AC-4; contract `menu_items` write rule)
Check: fetch_url

**Scenario**: Menu adds are refused for a venue with no meetup of the organizer, and for a Member
**Given**: set_db_state creates venue "Unused test café" with `created_by` `m-linh` and no meetup using it or listing it in `venue_options` (restored after)
**When**: as Linh Nguyen, `POST /v1/menu_items` is sent for the unused venue; as Chi Vo, `POST /v1/menu_items` is sent for `v-tra-chieu`; each with a valid body
**Then**: both answer `403` `PERMISSION_DENIED`; neither menu changes
Traces: contract (`menu_items` write rule: the caller organises a meetup that uses the venue; DRNK-005.2)
Check: fetch_url

**Scenario**: An unknown meetup or menu item is refused with 404
**Given**: a Going guest holds `{{guest_token}}` for `m-14`
**When**: `GET /v1/meetups/m-99999/order-summary` is sent; and `POST /v1/orders` is sent with `X-Guest-Token: {{guest_token}}`, `meetup` "m-14" and `item` "mi-does-not-exist"
**Then**: both answer `404` `NOT_FOUND`; no line is stored
Traces: SC-40 (DRNK-001 AC-1 per the story; contract `POST /v1/orders` 404 for an unknown item)
Check: fetch_url

### Contract rules for the order endpoints

**Scenario**: A created order returns the Order record without internal columns
**Given**: a Going guest holds `{{guest_token}}` for `m-14`
**When**: `POST /v1/orders` is sent with `X-Guest-Token: {{guest_token}}` and `{"meetup":"m-14","item":"mi-tc-3","size":"M","sugar":"30","ice":"none","note":"no ice please","qty":1}`
**Then**: the response is `201` with a `Location` header under `/v1/orders/`; the body has `meetup` "m-14", `member` null, `name` equal to the guest's response name, `item` "mi-tc-3", `size` "M", `sugar` "30" as a string, `ice` "none", `note` "no ice please", `qty` 1, `amount` 47000; the body has no `response` key and no `token_hash` key
Traces: contract (`POST /v1/orders` success; §2.7 `Order`)
Check: fetch_url

**Scenario**: A field the contract does not define is refused with 400
**Given**: a Going guest holds `{{guest_token}}` for `m-14`
**When**: `POST /v1/orders` is sent with a valid body plus `"price":1`
**Then**: the response is `400` `MALFORMED_REQUEST` with `details[0]` = `{"field":"price","code":"UNKNOWN_FIELD"}`; no line is stored
Traces: contract (§2.5: an undefined request field is `400 MALFORMED_REQUEST`, never ignored)
Check: fetch_url

**Scenario**: An order request with no session and no token is refused with 401
**Given**: no session cookie and no `X-Guest-Token` header
**When**: `POST /v1/orders` is sent with a valid body for `m-14`
**Then**: the response is `401` `UNAUTHENTICATED`; no line is stored
Traces: contract (`POST /v1/orders`: 401 without an identity)
Check: fetch_url

**Scenario**: The owner edits and then deletes their own line
**Given**: a Going guest holds `{{guest_token}}` for `m-14` and has created a line `{{own_line}}` (mi-tc-1, size M, quantity 1) with that token
**When**: `PUT /v1/orders/{{own_line}}` is sent with `{"qty":3}` and the guest token; then `DELETE /v1/orders/{{own_line}}` is sent with the same token; then `GET /v1/orders/{{own_line}}` is sent
**Then**: the PUT answers `200` with `qty` 3 and `amount` 135000; the DELETE answers `204`; the GET answers `404`
Traces: contract (`PUT`/`DELETE /v1/orders/{id}`; DRNK-003.1)
Check: fetch_url

## Not checked here

- **Two orders or a lock landing in the same instant.** The race at lock time (SRS conflict row) needs two requests sent at the same moment; no instrument can make two requests land together. The rule itself (accepted before the lock, refused after) is the same as SC-26 on a settled state.
- **429 on `POST /v1/orders`.** The contract's `§3.16` lists `RATE_LIMITED` for a sessionless create, but `§2.6` says a route behind a guest token is never limited, and a guest is the only sessionless order writer. The condition cannot occur, so no case is written. Raised to TL (see Ambiguities).
- **The invite page itself** (`/join/:code` layout, RSVP, answers) belongs to the invite-page story. This file checks only the `DrinkPicker` on it (SC-20, SC-21).
- **Splitting the bill, the QR and payments** belong to `billing`; **the café choice** to `survey`; **Admin edits of `orders_locked` and of orders** happen in the scaffold management area, not in this story.
- **Google Calendar, reminders and any online payment** are AFTER LAUNCH and not built.

## Ambiguities raised to TL

1. **Undefined request fields.** SRS DRNK-002 AC-4 says a client "price" is ignored, but the contract (§2.5) rejects any undefined field with 400. SC-14 sends the contract's `amount` field (accepted and discarded); the `price` case expects 400 `UNKNOWN_FIELD`. Needs a decision on which the story follows.
2. **Order summary for a non-organizer Participant.** The contract gives only 401 and 404 for `GET /v1/meetups/{id}/order-summary`; the SRS gives totals to the Organizer. No case asserts the non-organizer Participant's answer; the expected status (403 or 200) needs a decision.
3. **Rate limit on `POST /v1/orders`.** See Not checked here.
4. **"Newest" meetup** (SC-9) is written as the latest `created_at`; the SRS does not define it.
5. **Save-failure copy.** Neither the SRS nor `content.json` gives the error sentence for a failed save; SC-22 checks for a non-empty `role=alert` message.
6. **Fixture drift.** The SRS examples name "Tuan" and a café with four items; the seed uses Bao Le and a five-item café. The cases arrange their own data (set_db_state) where the number matters.
