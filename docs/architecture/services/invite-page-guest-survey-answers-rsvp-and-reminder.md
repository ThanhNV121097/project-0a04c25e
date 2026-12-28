# Services — Invite page: guest survey answers, RSVP and reminder choice: responses

Story: `docs/survey/stories/invite-page-guest-survey-answers-rsvp-and-reminder.md` · Requirements: SURV-001 … SURV-005, SURV-008 · Extends project `services.md` §2.2, §2.6, §3.7, §3.10, §3.12, §3.13 and §3.15; adds no new endpoint. Paths are written as the backend mounts them: `/v1/...`, no `/api` prefix. Errors use the project catalog (§2.3) unchanged; a failed query is `500 INTERNAL`, a refused connection `503`.

The project contract already defines the five routes this page needs. What follows is the ruling where the approved UI (PR #22) and the contract disagree, the details the contract left open, and the exact frontend swap. Where this file is silent the project text stands.

## 1. Decisions and conflicts

Each is binding on the backend and the frontend pull request.

| # | Conflict | Ruling | Rejected alternative and why |
|---|---|---|---|
| 1 | **The page reads six collections anonymously.** `Join.tsx` calls `useCollection` on `meetups` (by `invite_code`), `venues`, `members`, `menu_items`, `orders`, and `useGuest` calls it on `responses`. With the merged read policies a guest gets `401` on `meetups`, `responses`, `orders`, and reading `members` for the organizer's name is a private-data leak waiting to happen. | **One read: `GET /v1/invites/{code}`** (project §3.10). It carries the public meetup facts (`organizer_name` included), the café, its menu and the caller's own `me` block. The page makes no other collection read. | Opening the collections to anonymous callers: leaks other guests' answers, allergies and contacts to anyone with a code. |
| 2 | **The personal token is the response id in the UI** (`?me=<id>`, `localStorage` holds the id, "the personal token is the response id for now"). Anyone who can list ids could edit. | The token is a **separate 192-bit secret** returned once by the create (`personal_token`, ERD extension §2 rule 1). `?me=<token>`, the remembered value for that invite code, and the `X-Guest-Token` header all carry the token. A remembered value left from the mock (an id) matches nothing: `me.response` is `null`, the form is empty, nothing breaks. | Keeping the id as the credential: contradicts SURV non-functional "unguessable" and the assumption in SRS §7. |
| 3 | **Whole records from the frontend vs exact typed bodies.** The UI's `saveRecord("responses", {...base, …})` sends `id`, `meetup`, `_source`, `member` and, on edit, the whole loaded row. Project §2.5 rejects any field outside the body with `400 UNKNOWN_FIELD`. | The server stays strict. The frontend sends **the contract's fields only**: create `{invite_code, name, rsvp, free_slots, area, budget, favourites, allergies}`; edit `{name, rsvp, free_slots?, area, budget, favourites, allergies}`; reminder `{reminder_channel, reminder_contact}`. `saveRecord` is not used for `responses` any more (it cannot send an `X-Guest-Token` header and cannot return `personal_token`); `src/lib/guest.ts` owns the three calls (§7). | Loosening §2.5 for this route: a client-chosen `member` or `rsvp = pending` must never be silently half-honoured. |
| 4 | **The member link is made in the browser.** The UI finds the account by matching the session's email against the first 100 `members` and sends `member: <id>` in the record. | `member` is **never read from a body**: the server sets it from the session (ERD extension §2 rule 9). The frontend drops the `members` read and the `member` key. A member's answer returns **no token**; they edit through the session, so their saved panel shows the plain invite link `/join/<code>` (the same sentence, the same "Copy link"), not a `?me=` link. | Minting a token for members too: a second credential on a row that already has a stronger one, and the link would let a signed-out copy of the same person edit it. |
| 5 | **Who handles `POST /v1/responses`.** Project §3.12 says an Admin session is handled by the generic registry (§3.7), whose body names `meetup`, not `invite_code`; an Admin opening an invite link and answering would get `422 UNKNOWN_FIELD`. | **The typed handler takes every body that has `invite_code`**, whatever the caller (no session, Member, Admin). The generic registry handles a body without `invite_code` and only for an Admin (`meetup` required, as §3.7). An Admin answering through the invite page is an ordinary member-linked answer. | Making the Admin use the management form: the page offers the same button to everyone. |
| 6 | **Votes after the lock: "equal" or "omitted".** Project §3.13 says after the lock `free_slots` "may be omitted or equal to the stored value; any other value is `409`", but a guest who changes to Not going must have the list emptied (`ck_responses_not_going_no_slots`), which is "not equal to the stored value". | ERD extension §2 rule 5: after the lock, a body `free_slots` is compared with **the value the row will have after this write** (the stored list, or `[]` when the resulting `rsvp` is `not_going`). The frontend **omits `free_slots` from an edit once `chosen_slot` is set**, which is always accepted; before the lock it sends the toggled list (`[]` when Not going). SC-21 (RSVP only, after the lock) is `200`; SC-22 (a body that changes the votes) is `409 SLOTS_CLOSED` and the stored list is untouched. | Silently ignoring a changed `free_slots` after the lock (`200`): the caller believes their votes were saved. SC-22 asks that the stored slots stay unchanged, which `409` also guarantees, and the failure is visible. |
| 7 | **The Reminders card joins two collections in the browser.** `RemindersCard` reads `responses` (100) and `members` (100) and counts in the browser; a non-organizer cannot read the other rows, and the page of 100 is wrong beyond that. | The card reads `GET /v1/meetups/{id}/reminders` (project §3.15). The browser no longer reads `responses` or `members` for it, and the channel rule (response's, else account's, else `email`) lives in the server query (ERD extension §4). The key names differ (`day_before` / `hour_before` on the wire, `day` / `hour` in `content.json`): the card maps them. A caller who is not the organizer or an Admin gets `403`; **the card then renders nothing** (it has no copy for "not allowed" and the figures are the organizer's). | Counting in the browser: wrong totals and a leak of other people's rows. |
| 8 | **Which meetups the Reminders card may be asked about.** The card is mounted on `/` (the "next" meetup) and `/meetups/:id`; both are readable by a participant who is not the organizer. | Frontend: mount the card only when the viewer organises the meetup (`meetup.organizer === session.id`) or is an Admin; the `403` rule above is the safety net, not the plan. | Letting every participant see counts by channel: the SRS gives the schedule to the Organizer (SURV-008 "As an Organizer"). |

## 2. `GET /v1/invites/{code}` — details the contract left open

Project §3.10 stands (shape, fields, `404`). Added:

| Aspect | Rule |
|---|---|
| Identity | `X-Guest-Token` (if any) and the session cookie (if any), project §2.2 precedence. The token is only matched when it is 20–64 URL-safe characters; any other header value is treated as absent (no error). |
| `me.response` | The caller's own answer **in this invite's meetup**: by token hash, else by `(meetup, member)` for a session. A token of a row in another meetup, an unknown token or an Admin-deleted row: `null`. Includes the caller's own `reminder_contact` (key absent when none). Never includes `token_hash`, never `personal_token`. |
| Code shape | `^[A-Za-z0-9-]{1,40}$` (seeded codes such as `yec-1230` and `past-01` are valid; the app's own are 12 upper-case characters). Anything else is `404` without a query. A code is matched exactly, case-sensitively. |
| Headers | `Cache-Control: no-store` (the body holds a person's own answer); `Vary: Cookie, X-Guest-Token`. |
| Rate limit | None: the code is the capability and a token has 192 bits; a guessing run is not worth throttling. |
| Failure | `404 NOT_FOUND` is also the answer to a code that exists in the table but whose meetup row is unreadable for no reason the caller can fix: there is none, so only the two cases above. A failed query is `500`, which the page shows as the save/connection error, **not** as "This invite link is not valid" (that sentence is for `404` only). |

`me.response` is the `Response` shape of project §2.7: `id`, `meetup`, `member` (null for a guest), `name`, `rsvp`, `free_slots`, `area`, `budget` (null or Money), `favourites`, `allergies`, `reminder_channel` (null), `reminder_contact` (own), `created_at`, `updated_at`. A **seeded or Admin-made row with `rsvp = pending`** can be returned to its member; the page then shows no RSVP chosen ("Choose Going or Not going to send your answers.").

Example (a guest who answered, time locked):

```json
{
  "meetup": { "id": "m-14", "name": "Friday coffee", "description": "", "status": "locked",
    "organizer_name": "Linh Nguyen", "slots": ["2026-12-30T15:00", "2026-12-31T09:00"],
    "chosen_slot": "2026-12-30T15:00", "orders_locked": false },
  "venue": { "id": "v-3", "name": "Cà phê Muối", "area": "District 1" },
  "menu": [],
  "me": {
    "response": { "id": "7a1c…", "meetup": "m-14", "member": null, "name": "Tuan", "rsvp": "going",
      "free_slots": ["2026-12-30T15:00"], "area": "District 3", "budget": 50000,
      "favourites": "", "allergies": "", "reminder_channel": "email", "reminder_contact": "tuan@example.com",
      "created_at": "2026-12-28T09:00:00+07:00", "updated_at": "2026-12-28T09:05:00+07:00" },
    "orders": [], "order_total": 0, "payment": null
  }
}
```

## 3. `POST /v1/responses` — answer the survey

Project §3.12 stands. Added or fixed here:

**Order of checks** (project §2.2, §2.6): identify → rate limit (only with **no session**; counts every sessionless `POST`, valid or not; checked **before** the body is read, one limiter for this route) → `Content-Type` and body (`apikit.Decode`, exact fields) → resolve the meetup by `invite_code` (`404`) → state (`ALREADY_ANSWERED`) → validate values → store.

| Aspect | Rule |
|---|---|
| Body | Exactly `invite_code`, `name`, `rsvp` required; `free_slots`, `area`, `budget`, `favourites`, `allergies` optional. Anything else (`member`, `id`, `reminder_*`, `token_hash`, `_source`) is `400 MALFORMED_REQUEST` `UNKNOWN_FIELD`. The reminder choice is saved by `PUT` once the answer exists (SURV-004: the button is disabled until then). |
| `201` | `Location: /v1/responses/{id}`, `Cache-Control: no-store`, body = `Response` plus, **for a sessionless caller only**, `"personal_token": "<32 chars>"`. Never again retrievable. |
| `rsvp` | `going` or `not_going`; `pending` or any other value → `422 NOT_ALLOWED_VALUE` on `rsvp` (SC-10 is also prevented client-side). |
| `free_slots` | Absent = `[]`. Each ∈ the meetup's `slots` (`NOT_IN_SET`), no duplicates (`DUPLICATE`), ≤ 20 (`TOO_MANY`). With `not_going` a non-empty list is `422 NOT_ALLOWED_VALUE`; once `chosen_slot` is set any non-empty list is `409 CONFLICT` `SLOTS_CLOSED`. Stored sorted. |
| Strings | Trimmed; `name` required (`REQUIRED` when empty after trimming) and ≤ 80; `area` ≤ 60; `favourites` ≤ 120; `allergies` ≤ 120 — exactly the limit is accepted, one more is `TOO_LONG` on that field (SC-17). |
| `budget` | Whole VND ≥ 0 (`INVALID_TYPE` for a non-integer, `OUT_OF_RANGE` below 0 or above 10¹²) or `null`/absent = stored `NULL`. |
| Member | With a session, `member` = the session's member id; a second answer by the same person in this meetup is `409 CONFLICT` `ALREADY_ANSWERED` (use `PUT`); no token is returned. |
| Rate limit | 20 sessionless answers per address per hour (`limits.PublicWrite()`, keyed by `ratelimit.ClientIP`); the 21st is `429 RATE_LIMITED` with `Retry-After` (SC-16). A member or Admin session, or a request carrying a valid guest token, is **not** exempt: only a **session** exempts (project §2.6). |
| Concurrency | Two guests answering at once are two rows; nothing is shared (SC-39). Two posts of the same person's form (a double click) create two rows; the frontend disables the button while the request is in flight (project §2.6). |

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | Not JSON, wrong content type, a field outside the table |
| `NOT_FOUND` | 404 | `invite_code` matches no meetup, or has the wrong shape (§2) |
| `CONFLICT` | 409 | `ALREADY_ANSWERED`; `SLOTS_CLOSED` |
| `VALIDATION_FAILED` | 422 | `invite_code` `REQUIRED`; `name` `REQUIRED`/`TOO_LONG`; `rsvp` `REQUIRED`/`NOT_ALLOWED_VALUE`; `free_slots` `NOT_IN_SET`/`DUPLICATE`/`TOO_MANY`/`NOT_ALLOWED_VALUE`; `area`/`favourites`/`allergies` `TOO_LONG`; `budget` `INVALID_TYPE`/`OUT_OF_RANGE`. `details[0].field` names the first failing field |
| `RATE_LIMITED` | 429 | The 21st sessionless answer in an hour |
| `INTERNAL` | 500 | A failed query, or a token-hash collision |

## 4. `PUT /v1/responses/{id}` — edit your own answer

Project §3.13 stands, with the rulings 3 and 6 above. **Order of checks**:

1. **Identify.** `X-Guest-Token` present and well-formed → Guest identity; else a session → Member; else none. **No identity at all → `403 PERMISSION_DENIED` before the body is read and before the id is looked up** (SC-20; no existence oracle, and 403 not 401 because the project says so for this route).
2. Body: `Content-Type` and exact fields (`apikit.Decode`); an undefined field → `400 UNKNOWN_FIELD`.
3. Load the row `FOR UPDATE` (ERD extension §3). Unknown id → `404 NOT_FOUND` — reachable only by a caller who already holds an identity.
4. **Authorize.** Guest: `sha256(token)` equals the row's `token_hash`. Member: the session member equals the row's `member`. Otherwise `403`, nothing validated, nothing stored (SC-19: the token of response B on response A). An Organizer who is not the owner is refused too. A session of an Admin that does not own the row: the request is not handled here, it is the registry's (`PUT /v1/responses/{id}` with a session and no token goes to the registry only when the session is an Admin who is not the row's member; a token always wins).
5. Validate (same rules as §3; omitted = unchanged; `null` clears `budget`, `reminder_channel`, `reminder_contact`).
6. State: after the lock `free_slots` per ruling 6, else `409 SLOTS_CLOSED`.
7. Store; `updated_at = now()`.

| Aspect | Rule |
|---|---|
| Body | Any of `name`, `rsvp`, `free_slots`, `area`, `budget`, `favourites`, `allergies`, `reminder_channel` (`email`\|`zalo`\|`null`), `reminder_contact` (≤ 120 or `null`); an empty object `{}` is `200` unchanged. `rsvp` accepts `going` and `not_going` only. |
| Reminder pair | ERD extension §2 rule 6: a non-null channel with no non-empty contact (sent or stored) is `422 REQUIRED` on `reminder_contact`; a contact with no channel (sent or stored) is `422 REQUIRED` on `reminder_channel`; channel `null` clears both. The reminder card sends both fields together. A value other than `email`/`zalo` is `422 NOT_ALLOWED_VALUE`. |
| `rsvp → not_going` | Empties `free_slots` in the same write. `not_going → going` leaves them empty until the guest toggles slots (before the lock) — the form shows them empty because that is what is stored. |
| `200` | `Response` with the caller's own `reminder_contact`, `Cache-Control: no-store`. Never `personal_token`. |
| Effect elsewhere | `counts.going`/`counts.not_going` of the meetup change on the next read of `/v1/meetups` or `/v1/meetups/{id}` (SC-23); nothing is cached, no event is sent. |

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | No token and no session; a token or a session that does not own the row (SC-19, SC-20); nothing changes |
| `MALFORMED_REQUEST` | 400 | Not JSON, wrong content type, a field outside the table |
| `NOT_FOUND` | 404 | Unknown id (for a caller with an identity) |
| `VALIDATION_FAILED` | 422 | As §3 for the fields sent; `reminder_contact`/`reminder_channel` `REQUIRED`/`TOO_LONG`/`NOT_ALLOWED_VALUE` |
| `CONFLICT` | 409 | `SLOTS_CLOSED` |

## 5. Reads of `responses` and the contact's privacy

Project §3.7's `responses` row is implemented by this story's backend PR (ERD extension §6): `GET /v1/responses` and `GET /v1/responses/{id}` return **the organizer's meetups' rows, plus the caller's own** (a member by `member`); Admin `scope=all`; anonymous `401`; a row the caller may not read is `404`. `reminder_contact` is present only for its owner, the meetup's Organizer and Admin (ERD extension §5); **the key is absent for every other caller** — including in a list, in the `201`/`200` of a write by someone else, and on the invite page, where only `me.response` ever carries a response (SC-28, SC-29). A guest, having no session, has no generic read at all.

## 6. `GET /v1/meetups/{id}/reminders` — the schedule card

Project §3.15 stands. Added:

- **Auth order**: session (`401`) → load (`404` for a meetup the caller cannot read at all, as project §3.14) → organizer or Admin (`403` otherwise). A guest token is not an identity here.
- **`state`**: `waiting` when `chosen_slot IS NULL` (then `entries: []`, `due: []`), else `scheduled`.
- **`entries`**: always the two, in the order `day_before`, `hour_before`. `at` = `chosen_slot` minus 24 h / 1 h as wall-clock text (`YYYY-MM-DDTHH:mm`), computed with `internal/bizclock`, never through a time zone: `2026-12-30T15:00` → `2026-12-29T15:00` and `2026-12-30T14:00`; `2027-01-01T00:30` → `2026-12-31T00:30`.
- **Counts**: `by_email` + `by_zalo` = the number of responses with `rsvp = going` (the same number in both entries); channel = the response's, else its member's account's, else `email` (ERD extension §4). Names in `due` are the Going names in list order; a guest who is Going but has no reminder contact is still counted and listed (nothing is sent, so a missing contact blocks nothing). Contacts are never returned.
- The fixed line "Nothing has been sent yet: sending reminders is not switched on." is frontend copy in both states (SC-38).

```json
{ "state": "scheduled",
  "entries": [ { "key": "day_before",  "at": "2026-12-29T15:00", "by_email": 2, "by_zalo": 1 },
               { "key": "hour_before", "at": "2026-12-30T14:00", "by_email": 2, "by_zalo": 1 } ],
  "due": ["An", "Binh", "Chi"] }
```

## 7. What changes in the frontend (the swap)

The UI PR (#22) is approved as a UI; these are the edits its data layer needs when the API lands. All are inside this story's files (`Join.tsx`, `JoinAnswers.tsx`, `JoinExtras.tsx` `JoinCalendar`, `RemindersCard.tsx`, `lib/guest.ts`, `lib/reminders.ts`) and their tests; none touches the scaffold or `App.tsx`.

| File | Change | Reason |
|---|---|---|
| `lib/guest.ts` | Rewritten. Exports `useInvite(code)` → `{ status: "loading" \| "missing" \| "error" \| "ready", invite, response, remember(token), reload() }`, and `createAnswer`, `updateAnswer`, `saveReminder`. It owns its `fetch` (base `import.meta.env.VITE_API_URL ?? "/api"`, `credentials: "include"`, JSON bodies, `Accept: application/json`; sends `X-Guest-Token` when it has a token) because `data/index.ts` does not export its `call` and may not change in a story. A `null` value is dropped on read, as `data/index.ts` does (`data` story §1 #5), so `budget`, `reminder_channel`, `member` arrive as absent keys exactly as the components already expect. The token is `?me=` if present, else `localStorage["chot:guest:<code>"]`; `remember` stores the **token** there and a `?me=` token that resolves to an answer is remembered too (SC-18 "the same browser also restores it"). `createAnswer` returns `{ response, token? }` and the hook sets the answer locally and then `reload()`s. | Decisions 1–4 |
| `pages/Join.tsx` | One `useInvite(code)`. `missing` (the `404`) → the existing "This invite link is not valid" card (SC-5); `error` → a card with `app.join.saveError`-style copy, not the "not valid" sentence; `loading` → nothing drawn but the shell. The `meetups`, `venues`, `members`, `menu_items` and `orders` reads go. Banner organizer = `invite.meetup.organizer_name`, café = `invite.venue`; "Your drink" is Done when `invite.me.orders.length > 0`; the drink slot mounts the picker only when `response` exists, `response.rsvp !== "not_going"` and `invite.venue` is set, with `invite.menu`, otherwise the two placeholder sentences (SC-31…SC-33, already as drawn). A `Meetup`-typed object for the child components is built once in `lib/guest.ts` (`meetupOf(invite, code)` = `invite.meetup` + `invite_code: code` + `venue: invite.venue?.id`). | Decision 1; SC-1 … SC-5, SC-31 … SC-33 |
| `components/JoinAnswers.tsx` | `saveRecord` → `createAnswer` / `updateAnswer` with the contract's fields only; the `members` read, the email match and the `member` key go (SC-6 is the server's). Before the lock the edit sends `free_slots` (`[]` when Not going); once `meetup.chosen_slot` is set it **omits** `free_slots` (ruling 6). The saved panel's link is `/join/<code>?me=<token>` when `createAnswer` returned a token, else — a member, or an edit — the link the page already has: `/join/<code>?me=<token>` for the guest's remembered token, `/join/<code>` for a member. The failed-save message (SC-39, `422`, `429`, `409 SLOTS_CLOSED` alike) keeps the form values. The submit button is disabled while the request is in flight. | Decisions 2–4, 6; SC-9, SC-12, SC-13, SC-21, SC-22, SC-39 |
| `components/JoinExtras.tsx` (`JoinCalendar`) | The reminder save calls `saveReminder(response.id, { reminder_channel, reminder_contact })` (the two fields only). `JoinPay` is `billing`'s: the invite response already carries `me.payment` for it; until that story lands it renders nothing when it has no share, as it does today. | Decision 3; SC-25 … SC-27 |
| `components/RemindersCard.tsx` | Props `{ meetup }` unchanged. Reads `GET /v1/meetups/{id}/reminders` (a small hook inside the file or `lib/reminders.ts`); the `responses` and `members` reads go; `entries` map `day_before → day`, `hour_before → hour` for `w(key)`; `by_email`/`by_zalo` feed the existing `line`; `due` feeds the existing `due` line. `403` renders nothing. `state = waiting` shows the existing waiting sentence; both states show `notSent`. | Decisions 7–8; SC-34 … SC-38 |
| `pages/Home.tsx`, `pages/MeetupDetail.tsx` | Mount `<RemindersCard>` only when the viewer organises that meetup or is an Admin (`useSession()`). | Decision 8 |
| `lib/reminders.ts`, `test/reminders.test.ts` | `reminderPlan`, `channelOf` and `Reminder` are deleted with their tests (the server decides the channel and the counts); **`shiftLocal` stays** — `MeetupNew.tsx` uses it. | One source for the rule |
| `lib/meetup.ts` | `Response` gains `reminder_contact?: string`. | Project §2.7 |

Nothing in this PR changes the invite endpoint's `Meetup` shape for `drinks` or `billing`: `DrinkPicker` receives `meetupOf(...)`, `invite.menu` and `{ member: response.member, name: response.name }` exactly as today.

## 8. Backend notes for the author and the reviewer

- **Package** `internal/responses` owns `POST /v1/responses`, `PUT /v1/responses/{id}`, the `responses` registry policy (read scope, private predicate) and the token helpers; `internal/invites` owns `GET /v1/invites/{code}` (it calls `responses` for `me.response`, and `orders`/`billing` exported functions for the rest of `me`: a package never reaches into another's tables); `GET /v1/meetups/{id}/reminders` lives with `internal/meetups` beside the survey aggregate. Explicit routes `POST /v1/responses`, `PUT /v1/responses/{id}`, `GET /v1/invites/{code}`, `GET /v1/meetups/{id}/reminders` win over `/v1/{collection}` in the mux. The `{id}` of `PUT` is looked up in `responses` only.
- **`POST` splits on `invite_code`.** The handler peeks the decoded object for the key: present → the typed path for every caller; absent → hand over to the registry, which accepts it only from an Admin (`401` no session, `403` otherwise). Do not decode the body twice from the stream; decode once into `map[string]json.RawMessage` as the registry does, then bind.
- **Token**: `crypto/rand` 24 bytes, `base64.RawURLEncoding`; hash `hex(sha256(token))`; look up by equality on the unique column. The token is never logged: the request logger records the header name, not its value, and the request path never contains it (`?me=` is a frontend URL, never sent to the API).
- **Identity helper** returns one of `{Guest(rowID), Member(id, role), None}`; the typed handlers never trust a `member`, `organizer`, `role` or `id` from a body.
- **Validation** in one function shared by `POST` and `PUT` (lengths counted with `utf8.RuneCountInString` after `strings.TrimSpace`); the first failure is `details[0]` and names the field. Database constraint names that can still fire are mapped by `apikit.Classify` (`ck_responses_*`, `uq_responses_meetup_member` → `ALREADY_ANSWERED`).
- **Slots** compared as text against `meetups.slots`; after the lock, ruling 6 and ERD extension §2 rule 5.
- **`Cache-Control: no-store`** on the invite read and on the answers of `POST`/`PUT`.
- **Reminders** one aggregate query (ERD extension §4); times through `bizclock`, which must not call `time.Local`.
- **Failure** of any query is `500 INTERNAL` with the detail logged, never returned.

### Tests the backend PR carries (what a reviewer should find)

| Case | Proves |
|---|---|
| `GET /v1/invites/<unknown>` and a malformed code (`"a b"`, 41 characters) → `404`; a seeded code (`yec-1230`) → `200` | SC-5, SC-1 |
| A meetup with 3 slots and none locked → invite `meetup.slots` has 3 and `chosen_slot` is null; locked at `2026-12-30T15:00` at "Cà phê Muối" → `chosen_slot` and `venue.name` are returned | SC-2, SC-3 |
| Guest `POST` → `201`, `personal_token` of 32 characters, `member` null, the row's `token_hash` is the SHA-256 of it, the token appears in no later response; two `POST`s → two different tokens | SC-9, token rules |
| Member session `POST` → `member` = the session's id and no token; a second → `409 ALREADY_ANSWERED`; a body with `member` or `id` → `400 UNKNOWN_FIELD` | SC-6, decisions 3–4 |
| Admin session `POST` with `invite_code` → typed path, member-linked | decision 5 |
| `rsvp` `pending` / missing → `422` on `rsvp`, nothing stored; empty name → `422 REQUIRED` on `name` | SC-10 |
| Name 80 / area 60 / favourites 120 / allergies 120 accepted; 81 / 61 / 121 / 121 → `422 TOO_LONG` on that field | SC-17 |
| `budget` 40000, 50000, 60000 stored as sent; `area` stored | SC-15 |
| `not_going` with a slot → `422`; going → Not going by `PUT` stores `[]` | SC-11 |
| Locked meetup: `POST` with `free_slots: []` → `201`; with a slot → `409 SLOTS_CLOSED`; `PUT {rsvp:"not_going"}` → `200`; `PUT {free_slots:[other]}` → `409` and the stored list is unchanged; `PUT {free_slots:<stored>}` with `rsvp` unchanged → `200` | SC-13, SC-21, SC-22 |
| 20 sessionless `POST`s → `201`; the 21st → `429` with `Retry-After`; a member session on the 21st → `201`; the limiter does not count `PUT` | SC-16 |
| `PUT` with A's token on B → `403`, B unchanged; with no token and no session → `403` for an existing **and** an unknown id (same body); a non-owner member and the Organizer → `403`; owner token → `200` | SC-19, SC-20 |
| Invite read with the guest's token → `me.response` filled, area "District 3"; with another meetup's token, an unknown token, or no token → `me.response` null | SC-18, SC-24 |
| `PUT {reminder_channel:"email", reminder_contact:"tuan@example.com"}` → `200` and stored; channel with no contact → `422 REQUIRED` on `reminder_contact`; channel `null` clears both | SC-27 |
| `reminder_contact` present for the owner (token and session), the Organizer and an Admin; absent for another member, for an Organizer of another meetup, and in a list read by the Organizer of a different meetup; `sort=reminder_contact` by an Organizer → `422 UNKNOWN_FIELD` | SC-28, SC-29 |
| Going → Not going by `PUT`, then `GET /v1/meetups/{id}`: `counts.going` −1, `counts.not_going` +1 | SC-23 |
| Two concurrent guest `POST`s (goroutines) → two rows | SC-39 |
| Reminders: locked `2026-12-30T15:00` → `2026-12-29T15:00` and `2026-12-30T14:00`; locked `2027-01-01T00:30` → `2026-12-31T00:30`; no lock → `waiting`, `entries` `[]`; 3 Going (response channels email, email, zalo) → `2/1` in both entries and `due` lists the three names; a Going row with no channel and a member whose account says `zalo` → counted as Zalo; no channel and no member → email; a Not going row is not counted; Organizer of another meetup and a participant → `403`; unknown id → `404` | SC-34 … SC-37 |
| Invite page performance: the read answers within 200 ms p95 with 200 responses in the meetup (it reads one response row, not the list) | NFR |

## 9. Error catalog in use

Only codes the project already defines are used: `MALFORMED_REQUEST` (`UNKNOWN_FIELD`), `VALIDATION_FAILED` (`REQUIRED`, `TOO_LONG`, `NOT_ALLOWED_VALUE`, `NOT_IN_SET`, `DUPLICATE`, `TOO_MANY`, `INVALID_TYPE`, `OUT_OF_RANGE`, `UNKNOWN_FIELD`), `UNAUTHENTICATED`, `PERMISSION_DENIED`, `NOT_FOUND`, `CONFLICT` (`ALREADY_ANSWERED`, `SLOTS_CLOSED`), `RATE_LIMITED`, `INTERNAL`, `UNAVAILABLE`. No new code and no new detail code.

## 10. Migration plan

**None for the schema** (ERD extension §6). Forward: ship the handlers and the registry policy change in one pull request; the invite page and the Reminders card switch to the API in the **same** pull request, because the frontend's anonymous collection reads stop working the moment the `meetups`, `responses` and `orders` read policies are tightened. Backward: revert that pull request; the data layer's open reads return and the page reads the collections again. No data is touched either way, so there is nothing to undo on a populated table. A guest's token minted before a rollback keeps working after a re-deploy, because only its hash is stored.

## 11. Traceability

| Requirement | Served by |
|---|---|
| SURV-001 (open the link, banner, steps, invalid link, member link) | §2 `GET /v1/invites/{code}`; §3 member row |
| SURV-002 (answer and RSVP, limits, rate limit, token) | §3 |
| SURV-003 (come back, own answer only, votes close, counts follow) | §2 `me.response`; §4 |
| SURV-004 (reminder choice, private contact) | §4 reminder pair; §5 |
| SURV-005 (lower sections) | §7 `Join.tsx`; the picker and the owed card are `drinks` / `billing` |
| SURV-008 (schedule display) | §6 |
