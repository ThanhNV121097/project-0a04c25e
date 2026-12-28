# Service contract extension — Drink orders: pick drinks, own-order edit, totals and lock orders

Story: `drinks` · Requirements DRNK-001 … DRNK-005 · UI PR #24. Extends the project contract (`_base.md`): same error envelope (§2.3), catalog, offset pagination (§2.4), identities (§2.2), no `/api` prefix. The routes already exist there (§3.9 `order-lock`, §3.16 `/v1/orders`, §3.17 `order-summary`, §3.7 `menu_items`, §3.10 invite `menu`/`me.orders`); this file fixes what the base left open, **amends** four points and states the frontend swap. Where this file and the base differ, this file wins for the `drinks` routes.

## 1. Routes at a glance

| Need | Route | Auth | Defined |
|---|---|---|---|
| The café's menu (`/drinks`) | `GET /v1/menu_items?venue=<id>&limit=100` | any signed-in caller (open read) | base §3.7 |
| The café's menu (invite page) | `menu` of `GET /v1/invites/{code}` | code / token | base §3.10 |
| Everyone's lines of one meetup (`/drinks`, read-only list) | `GET /v1/orders?meetup=<id>&limit=100` | Participant, Admin `scope=all` | base §3.7 |
| The caller's own lines (invite page) | `me.orders`, `me.order_total` of `GET /v1/invites/{code}` | token / session | base §3.10 |
| Add / change / remove a line | `POST /v1/orders`, `PUT /v1/orders/{id}`, `DELETE /v1/orders/{id}` | Guest token or Member | §2 here |
| Figures, "By person", "By drink" | `GET /v1/meetups/{id}/order-summary` | Participant | §4 here |
| "Lock orders" | `POST /v1/meetups/{id}/order-lock` | organizer or Admin | §3 here |
| "Add to menu" | `POST /v1/menu_items` | organizer of a meetup using the venue, for a venue they added | §5 here |

## 2. Order lines — `POST /v1/orders`, `PUT /v1/orders/{id}`, `DELETE /v1/orders/{id}`

Fields, defaults and the `amount` rule are exactly base §3.16 (`meetup`, `item`, `size` default `M`, `sugar` default `"50"`, `ice` default `regular`, `note` ≤ 120 default `""`, `qty` 1–9 default 1; `amount` accepted and discarded). `PUT` takes any of `item`, `size`, `sugar`, `ice`, `note`, `qty`; `meetup` is not in a `PUT` body (`400 UNKNOWN_FIELD`). A `PUT` re-prices the line at the **current** menu price.

**`Order` response** (unchanged from base §2.7): `id`, `meetup`, `member` (null for a guest), `name`, `item`, `size`, `sugar` (string), `ice`, `note`, `qty`, `amount`, `created_at`, `updated_at`. `response` is never returned. `POST` → `201` + `Location: /v1/orders/{id}`; `PUT` → `200`; `DELETE` → `204`, no body.

**Order of checks** (base §2.2): authenticate (before the body is read) → decode (`400`) → load meetup / line (`404`) → authorize (`403`) → validate values (`422`) → state (`409`) → write.

| Check | Rule | Result |
|---|---|---|
| Identity | `X-Guest-Token` → that guest's response; else session → Member. A bad or missing token on a write is `403`, not `401` (base §2.2 precedence) | `401` no token and no session; `403` token matches no response |
| Meetup exists | `meetup` unknown → `404`. A Member who is not a Participant of an existing meetup → `404`. A guest whose token belongs to **another** meetup → `403` | |
| Owner | `PUT`/`DELETE`: the line's `member` = session member, or its `response` = the token's response. Anything else, **including the meetup's organizer** and a Member of the same meetup, is `403 PERMISSION_DENIED` and the line is unchanged (SC-23). An unknown line id → `404` | `403` |
| Going | Create and change need `rsvp = going` on the caller's response. The organizer with no response row counts as Going. Not going or pending, or a Member with no response who is not the organizer, is `403` with `details[0].code = NOT_GOING`, message "Only people who are Going can order." (SC-20). `DELETE` does not need Going | `403` |
| Café | The meetup has no `venue` → `409 VENUE_NOT_LOCKED` | `409` |
| Item | An item id that does not exist → `404`; one of another venue → `422 REF_NOT_FOUND` on `item` | `404` / `422` |
| Values | `size` not `M`/`L` → `NOT_ALLOWED_VALUE`; `size = L` with `price_l` null → `422 NOT_ALLOWED_VALUE` on `size`; `sugar`/`ice` outside the lists → `NOT_ALLOWED_VALUE`; `note` > 120 code points → `TOO_LONG` on `note` (120 accepted, SC-15); `qty` not an integer 1–9 → `OUT_OF_RANGE` on `qty` (a JSON string `"2"` is `400 INVALID_TYPE`); the person already has 50 lines in this meetup → `TOO_MANY` on `meetup` | `422` |
| Locked | `meetups.orders_locked` → `409 ORDERS_LOCKED`, message exactly "Orders are locked. Ask the organizer if something has to change." for create, change and delete alike (SC-26). Checked after ownership, so another person's line on a locked meetup is still `403` | `409` |
| Rate | Without a session: 20 creates/hour per address → `429 RATE_LIMITED` + `Retry-After` | `429` |

Transaction (ERD ext. §3): `SELECT … FROM meetups WHERE id = $1 FOR NO KEY UPDATE`; the checks above that depend on state run on the locked row; the insert, the price lookup and the `locked → ordering` promotion happen before commit. The first line of a `locked` meetup also moves it to `ordering` with `orders_locked` still `false` (SC-30). A `PUT`/`DELETE` never changes the stage.

Admin through the registry (base §3.7) keeps working on a locked meetup (SRS Admin row) and is priced by the same function.

## 3. Lock orders — `POST /v1/meetups/{id}/order-lock`

Exactly base §3.9: empty body `{}` (anything else `400`), organizer or Admin, `200` `Meetup` with `orders_locked = true` and `locked → ordering` (`ordering` stays `ordering`; `split`/`settled` stay). Idempotent. Not a Participant → `404`; a Participant who is not the organizer → `403 PERMISSION_DENIED` (SC-29); no café → `409 VENUE_NOT_LOCKED` (SC-28); unknown meetup → `404`. There is no unlock route.

**Amendment 1 (what the frontend sees).** The returned `Meetup` is the whole record with its computed fields, so the page can replace its cached meetup with it and the "Lock orders" button disappears without a second read.

## 4. `GET /v1/meetups/{id}/order-summary`

Base §3.17 stands. This story fixes four details the base left open.

```json
{ "meetup_id": "m-14", "orders_locked": false, "lines": 6, "drinks_ordered": 8, "order_total": 140000,
  "going": 5, "people_ordered": 3,
  "still_to_order": [ { "person_key": "response:r-9", "name": "An", "member": "m-2" } ],
  "by_person": [ { "person_key": "member:m-2", "name": "Linh", "member": "m-2", "drinks": 2, "amount": 90000 } ],
  "by_drink":  [ { "item": "mi-1", "name": "Cà phê muối", "m": 3, "l": 1, "qty": 4, "amount": 190000 } ] }
```

| Field | Definition |
|---|---|
| `lines` | Number of `orders` rows of the meetup |
| `drinks_ordered` | Σ `qty` |
| `order_total` | Σ `orders.amount` (snapshots; never recomputed from today's menu) |
| `going` | Responses with `rsvp = going`, **plus 1 for the organizer when the organizer has no response row** (ERD ext. §2 rule 4). This can exceed `counts.going` of the meetup record by that one person; the drinks page uses this one |
| `people_ordered` | Distinct people in the going set who have at least one line, so `people_ordered ≤ going` always and the "3 / 5" bar never passes 100 % (people with lines who later went Not going are in `by_person` but not here) |
| `still_to_order` | Going people with no line, in response order, the organizer-without-response last. **Amendment 2:** each entry gains `person_key` (`response:<id>` for a guest, `member:<id>` for a Member) so billing and the page key rows without guessing from the name; `member` is null for a guest. Empty means "Everyone has ordered" (SC-4); its length is the "Still to order" figure (SC-3) |
| `by_person` | One row per `person_key` with a line; `drinks` = Σ `qty`; `amount` = Σ `amount`; sorted `amount DESC, name ASC, person_key ASC`. `name` = the name on that person's earliest line |
| `by_drink` | One row per menu item that has a line; `m` / `l` = Σ `qty` at that size; `qty = m + l`; sorted `qty DESC, name ASC, item ASC`. The row's `name` is the item's current name |

`Σ by_person.amount = Σ by_drink.amount = order_total` always (SC-34). With no orders: arrays `[]`, figures `0`, `going` as defined, `still_to_order` = every Going person (SC-33).

Errors: `401`; `404` unknown meetup or one the caller does not take part in. No other error.

## 5. Add to menu — `POST /v1/menu_items` (organizer)

The generic route (base §3.7) with these rules for a non-Admin caller; an Admin keeps the registry's rules (price 0 allowed).

| Field | Type | Required | Constraints |
|---|---|---|---|
| `venue` | string | yes | An existing venue id. Frontend sends `meetup.venue` |
| `name` | string | yes | Trimmed, 1–80 code points |
| `kind` | enum | no, default `other` | `coffee`, `tea`, `milk_tea`, `other` |
| `price_m` | integer | yes | 1 … 9 999 999 whole VND (a 0 is `OUT_OF_RANGE`, SC-37) |
| `price_l` | integer or null | no, default null | null or 1 … 9 999 999; null means "size L is not offered" |

Success `201` + `Location: /v1/menu_items/{id}` → `MenuItem`. It is placed last in the venue's menu (`position`).

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session (a Guest token alone is not enough) |
| `PERMISSION_DENIED` | 403 | The venue was not added by the caller (`venues.created_by` ≠ caller, including seeded venues and venues added by an Admin), or the caller organises no meetup whose `venue` or `venue_options` holds that venue (SC-39) |
| `NOT_FOUND` | 404 | Unknown `venue` |
| `VALIDATION_FAILED` | 422 | `name` `REQUIRED`/`TOO_LONG`; `kind` `NOT_ALLOWED_VALUE`; `price_m` `REQUIRED`/`OUT_OF_RANGE`/`INVALID_TYPE`; `price_l` `OUT_OF_RANGE` |

Adding a drink is allowed while orders are locked (it affects no existing line). `PUT`/`DELETE` of a menu item stay `403` for a non-Admin.

## 6. Differences from the mock, and the frontend change each needs

The mock (`lib/mock/drink-orders-pick-drinks-own-order-edit-totals-and.ts`) is unreviewed input. It is right about the rules and the error kinds; it differs in shape in these places. `src/lib/drink-orders.ts` replaces it and keeps `OrderError` and the four failure kinds so the components' `catch` blocks stay.

| Mock | Real | Frontend change |
|---|---|---|
| `addOrder(meetupId, who, draft)`, `removeOrder(order, who)` take the viewer | The server takes the identity from the session or `X-Guest-Token`; `who` is never sent | Drop the `who` argument at the call sites. The client adds `X-Guest-Token` from the invite page's stored token (`?me=` / own storage); `credentials: "include"` for members |
| `saveRecord("orders", {…, member, name, _source})` | `POST /v1/orders` body is only `meetup, item, size, sugar, ice, note, qty` | `member`, `name`, `_source` are not sent (they would be `400 UNKNOWN_FIELD`) |
| `OrderError("locked" \| "not_going" \| "invalid" \| "forbidden")` | `409 ORDERS_LOCKED` → `locked`; `403` with `details[0].code = NOT_GOING` → `not_going`; any other `403` → `forbidden`; `422`, `404`, `409 VENUE_NOT_LOCKED` → `invalid` | The client maps the envelope to these four; `DrinkPicker`'s `fail()` is unchanged. Network and `500`/`503` surface as `app.drinks.error` |
| `lockOrders(meetupId, memberId)` | `POST /v1/meetups/{id}/order-lock`, `{}` | Drop `memberId` from the call; replace the cached meetup with the answer |
| `addMenuItem(meetupId, memberId, {name, priceM, priceL})`, `kind: "other"` | `POST /v1/menu_items` `{venue, name, price_m, price_l}` | Send `meetup.venue`, snake_case prices, `price_l` omitted or `null` when empty; drop `memberId` and `kind` |
| Size L is always selectable; `unitPrice` falls back to `price_m` when `price_l` is null | `L` without `price_l` is `422` | `DrinkPicker` disables the L button (and never shows `L · …`) when `price_l` is null; `unitPrice`'s fallback is removed |
| Totals computed in the browser by `lineTotal(o, menuBy[o.item])` at today's menu price; `totalsByPerson` keyed by `member \|\| name` | The line's own `amount`; `person_key` | `Your total`, line prices and "What the group ordered" use `order.amount`. The four figures, "By person" and "By drink" read `order-summary` and stop calling `totalsByPerson` / `totalsByItem` / `orderTotal` (the helpers are deleted when no other page uses them) |
| `going` and "still to order" counted from the `responses` collection | `order-summary.going`, `still_to_order` | A Member who is only a participant cannot read other people's responses (base §3.7), so the page must not count them itself |
| Reads from `useCollection("orders" \| "menu_items")` | `GET /v1/orders?meetup=<id>&limit=100` and `GET /v1/menu_items?venue=<id>&limit=100`; the list envelope is `{items,total,page,limit}` | The data story's hooks already speak this envelope. Both lists are bounded (≤ 50 lines per person) but `limit` clamps at 100, so the hook follows `page` until `items.length ≥ total` |
| A refused save leaves the cart unchanged by not calling `saveRecord` | Same: nothing is written on any non-2xx | None; after a success the page refetches `orders` and `order-summary` (invite page: the invite) |
| The organizer sees the "Add to menu" form for every café | `403` for a café the organizer did not add | Kept as the SRS draws it (DRNK-005.1); a refused add shows `app.drinks.error`. **Known wart:** on a seeded café the form always fails for a non-Admin. Rejected: a `can_add_menu` flag on the summary, which would hide the form against the SRS wording; to be raised with the owner if the demo shows it |

## 7. Error catalog used by this story (no new code)

| Code | HTTP | `details[].code` | Where |
|---|---|---|---|
| `MALFORMED_REQUEST` | 400 | `INVALID_TYPE`, `UNKNOWN_FIELD` | every body route |
| `UNAUTHENTICATED` | 401 | | no token and no session on orders; no session on summary, menu add |
| `PERMISSION_DENIED` | 403 | `NOT_GOING` (new use of an existing detail code) | another person's line, Not going, non-organizer lock, venue not yours |
| `NOT_FOUND` | 404 | | unknown or invisible meetup, line, venue, or item id |
| `VALIDATION_FAILED` | 422 | `REQUIRED`, `TOO_LONG`, `OUT_OF_RANGE`, `NOT_ALLOWED_VALUE`, `REF_NOT_FOUND`, `TOO_MANY` | order values, menu values |
| `CONFLICT` | 409 | `ORDERS_LOCKED`, `VENUE_NOT_LOCKED` | create/change/delete when locked; no café |
| `RATE_LIMITED` | 429 | | sessionless `POST /v1/orders` |
| `INTERNAL` | 500 | | any failed query, including a deadlock that survives one retry |

**Amendment 3 (rate limit).** Base §2.6 says a route behind "a guest token is never limited" while §3.16 and the story's assumption limit sessionless creates. Resolved: a guest-token create **is** limited, 20 per hour per address (a guest places a handful of lines), a signed-in Member and an Admin are not; `PUT` and `DELETE` are never limited.

**Amendment 4 (lock mode).** Order writes take `FOR NO KEY UPDATE` on the meetup row, not `FOR SHARE` (ERD ext. §3): the in-transaction stage promotion would otherwise deadlock two simultaneous first orders. A `40P01`/`40001` is retried once by the handler before `500 INTERNAL`.

## 8. Traceability

| Requirement | Routes |
|---|---|
| DRNK-001 drinks page | `order-summary` §4; `GET /v1/meetups` (selector, base §3.7); lock button §3 |
| DRNK-002 pick a drink | `GET /v1/menu_items`, invite `menu`, `POST /v1/orders` §2, `DELETE` §2, invite `me.orders` |
| DRNK-003 own order and lock | `PUT`/`DELETE /v1/orders/{id}` §2, `order-lock` §3, `GET /v1/orders?meetup=` |
| DRNK-004 totals | `order-summary` §4 |
| DRNK-005 add a drink | `POST /v1/menu_items` §5 |

| Story criterion | Where it is decided |
|---|---|
| SC-3, SC-4, SC-5, SC-8 | §4 (`going`, `people_ordered`, `still_to_order`, `drinks_ordered`, `order_total`, `lines`) |
| SC-14 | §2 "amount is discarded", ERD ext. §2 rule 1 |
| SC-15, SC-16 | §2 "Values" |
| SC-20, SC-23, SC-26, SC-29, SC-30, SC-39, SC-40 | §2, §3, §5 |
| SC-28 | §3 `VENUE_NOT_LOCKED` |
| SC-31 … SC-34 | §4 sorting and the equal-sum invariant |
| SC-36, SC-37 | §5 |
