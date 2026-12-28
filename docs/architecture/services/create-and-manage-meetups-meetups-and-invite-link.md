# Services — Create and manage meetups: meetups and invite link

Story: `docs/meetups/stories/create-and-manage-meetups-meetups-and-invite-link.md` · Requirements: MEET-001 … MEET-004 · Extends project `services.md` §2.4, §2.5, §3.7, §3.8 and §3.19 `meetup-stages`; adds no new endpoint. Paths are written as the backend mounts them: `/v1/...`, no `/api` prefix. Errors use the project catalog (§2.3) unchanged; a failed query is `500 INTERNAL`.

## 1. Decisions and conflicts

Each is binding on the backend and the frontend pull request.

| # | Conflict | Ruling | Rejected alternative and why |
|---|---|---|---|
| 1 | **Invite-code length.** Project §3.8 says 10 characters (50 bits); the story and the UI mock (`mockInviteCode`) say 12 (60 bits). | **12 characters** from `ABCDEFGHJKLMNPQRSTUVWXYZ23456789`, `crypto/rand`, unique (a `23505` on `uq_meetups_invite_code` retries up to 3 times, then `500 INTERNAL`). The SRS floor (≥ 40 bits, ≥ 8 characters) is met either way. This sentence of §3.8 is superseded. | Keeping 10: the story's own assumption and the approved UI say 12, and the cost of two more characters in a link is nil. |
| 2 | **403 or 404 on another Organizer's `PUT`.** Project §3.8 says a non-Participant gets 404; MEET-004 AC-1 and story SC-40 say Organizer B changing A's meetup gets **403** while B *opening* it gets 404. | `PUT /v1/meetups/{id}`: unknown id → `404`; the meetup exists and the caller is neither its organizer nor an Admin → **`403`**, whether or not they took part. `GET` of a meetup the caller may not read stays `404`. The SRS is the requirement; the project text is the one corrected. | 404 on write: contradicts MEET-004 AC-1 and the test cases. Cost of 403: it confirms to a signed-in Organizer that an id exists. Ids are unguessable UUID text for everything created in the app and the invite code, not the id, is the capability, so nothing is gained by hiding it. The lock routes (§3.9) keep their own 404/403 rule; they belong to `survey`/`drinks`. |
| 3 | **Whole records from the frontend vs exact typed bodies.** The UI's `saveRecord` sends a loaded or fully-built record; project §3.8 says any field outside the body is `400 UNKNOWN_FIELD`. | The server stays strict (project §2.5) and the **frontend sends the contract's fields only**: `{name, description, slots, venue_options}` to create a meetup, `{name, area}` to create a venue, `{rsvp}` (or `{invite_code, name, rsvp}`) for the viewer's answer. The data layer already drops `id`, `created_at`, `updated_at` and `_source` on write (`data` story §5). `organizer` on `POST /v1/meetups` stays accepted-and-discarded (project §2.5, MEET-001 AC-11). | Loosening §3.8 to ignore every unknown field: breaks SC-11's reason for existing (a client-chosen `status`, `invite_code` or `invited` must never be silently half-honoured) and the "never ignored" rule. |
| 4 | **`Read` policy.** The `data` story left `meetups` readable by anyone. | This story **replaces** it for `meetups` with project §3.7: default `scope=mine` (organised or holds a response), `GET /{id}` of anything else `404`, `scope=all` Admin only (`403` otherwise), anonymous `401`. `venues` stay readable by anyone (the invite page shows the café). | Leaving it open: any Organizer could list another's invite codes. |
| 5 | **Invited sort and stage sort.** The UI's Invited column displays `invited_n` but sorts on key `invited`; project §3.7 calls the sortable key `invited_n`. | **`sort=invited_n` is the key**; the frontend column key changes from `invited` to `invited_n` (it has its own `render`). `sort=invited` keeps meaning the stored column (the management area). `sort=status` orders by journey (`surveying, locked, ordering, split, settled`), not alphabetically. | Making `invited` mean two things by caller: the same name would sort differently on two screens. |
| 6 | **Names and counts joined in the browser.** The mock list reads `venues` (50), `members` (100) and `responses` (500) and joins client-side, which is wrong beyond those sizes and, for responses, impossible for a non-organizer participant. | Every `meetups` record carries `organizer_name`, `venue_name`, `venue_area` and `counts` (project §2.7). The frontend uses them and drops those three extra collection reads. The `members` read (`Meetups`) goes away entirely. | Keeping the joins: wrong totals past the page sizes; leaks nothing but is O(collections) per page view. |
| 7 | **Legend counts.** `StageLegend` counts from the first 100 meetups. | Uses `GET /v1/meetup-stages` (project §3.19): `{total, counts{stage}}` over the caller's whole scope, ignoring filters. "All meetups" = `total`. | Counting the page: wrong past 100 and while filtering. |
| 8 | **The viewer's own Going / Not going.** The mock saves a whole response through the generic route. | Uses project §3.13 and §3.12, no new endpoint. A row exists for the viewer: `PUT /v1/responses/{id}` with `{rsvp}`. None yet (typical for the organizer): `POST /v1/responses` with `{invite_code: meetup.invite_code, name: viewer.name, rsvp}`; the server sets `member` from the session, and `409 ALREADY_ANSWERED` (a second tab) is handled by reloading the list and repeating as a `PUT`. | A meetup-page-only endpoint: duplicates the survey's rules. |
| 9 | **Who sees whom in "Who is coming".** Project §3.7 returns the organizer every response row of their meetup and a non-organizer participant only their own. | Kept. For a non-organizer participant the list holds their own row; the figures ("Going", "Answered 3 of 5") still come from `counts`, which covers all responses (ERD extension §3). The organizer, the only actor who needs every name, sees every row. | Opening all rows to every participant: exposes other people's answers (area, budget, allergies) to people who only answered. |
| 10 | **Locked → Ordering on the first drink.** Needs a write in `drinks`' flow. | This story only reads `status`. `drinks`' `POST /v1/orders` sets `ordering` in the same transaction (ERD extension §2 rule 7). The button label is derived on the client: `ordering` with `orders_locked = true` reads "Split the bill" (`/bill?m=<id>`), as the approved UI already does. | A trigger: the lock rules live in the application, not in SQL. |

## 2. `POST /v1/meetups` — create

**Purpose** MEET-001. **Auth** a signed-in Organizer (an Admin's request is handled by the generic registry, project §3.7). The session is read **before** the body.

Request (`Content-Type: application/json`, ≤ 1 MiB):

| Field | Type | Required | Rules |
|---|---|---|---|
| `name` | string | yes | trimmed, 1–80 code points |
| `description` | string | no | trimmed, ≤ 600, default `""` |
| `slots` | LocalDateTime[] | yes | 1–20; each `YYYY-MM-DDTHH:mm`, a real date and time; unique; stored sorted ascending |
| `venue_options` | string[] | no | ≤ 20 existing venue ids, unique; default `[]` |
| `organizer` | string | no | accepted and discarded |

Server-set, never read from the client: `id`, `status = surveying`, `organizer` = session member, `date` = first (earliest) slot's day, `invite_code` (decision 1), `invited = 0`, `guests = 0`, `orders_locked = false`, the four bill fields `0`, `split_mode = by_order`, `venue`, `chosen_slot`, `paid_by` = null, `created_at`, `updated_at`. One `INSERT`: either the whole meetup exists or nothing does (SC-15).

Success `201`, `Location: /v1/meetups/{id}`, the `Meetup` record (project §2.7) with `counts = {invited_n: 0, responses: 0, going: 0, not_going: 0, no_answer: 0, waiting: 0, drinks_ordered: 0}`, `organizer_name`, `venue_name`/`venue_area` absent (null on the wire). The browser then opens `/meetups/{id}`.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | Not JSON, wrong content type, a field outside the table (`UNKNOWN_FIELD`: `status`, `invite_code`, `invited`, …) |
| `UNAUTHENTICATED` | 401 | No session |
| `VALIDATION_FAILED` | 422 | `name` `REQUIRED` / `TOO_LONG` (81); `description` `TOO_LONG` (601); `slots` `REQUIRED` (empty or missing), `TOO_MANY`, `INVALID_FORMAT`, `DUPLICATE`; `venue_options` `TOO_MANY`, `DUPLICATE`, `REF_NOT_FOUND` |
| `INTERNAL` | 500 | A failed query, or four collisions of the invite code |

Every 422 names the field (`details[0].field`), so the form can say which one. `name` of exactly 80 and `description` of exactly 600 are accepted (SC-14). A half-filled row never reaches the server: the frontend drops it, and refuses a form with no complete slot itself (SC-13); sent anyway, an empty `slots` is `422 REQUIRED` on `slots`.

## 3. `POST /v1/venues` — add a café from the form

**Purpose** MEET-001.2, MEET-004.3. Implements the "write by others" cell of project §3.7. **Auth** a signed-in Organizer (or Admin through the registry).

Request: `name` (required, trimmed, 1–80), `area` (optional, trimmed, ≤ 60, default `""`). Any other field `400 UNKNOWN_FIELD`. The server sets `kind = coffee`, `notes = ""`, `created_by` = session member.

Success `201`, `Location: /v1/venues/{id}`, the `Venue` record (`id, name, area, kind, notes, created_at, updated_at`; `created_by` never returned). The form ticks the returned `id` at once (SC-8); an empty name is not sent (SC-9).

Errors: `400`, `401`, `422` (`name` `REQUIRED`/`TOO_LONG`, `area` `TOO_LONG`).

`PUT /v1/venues/{id}` and `DELETE /v1/venues/{id}` by an Organizer, **including the venue's creator**, answer `403 PERMISSION_DENIED` and change nothing (SC-40 / MEET-004 AC-4); `404` for an unknown id; Admin through the registry. `401` with no session.

## 4. `GET /v1/meetups` — the list

**Purpose** MEET-002. **Auth** a signed-in member (`401` otherwise). Query rules, paging envelope `{items, total, page, limit}` and the unknown-name `422 UNKNOWN_FIELD` are the project's (§2.4) and the `data` story's §2.1; only the meetups specifics are stated here.

| Aspect | Rule |
|---|---|
| Scope | `scope=mine` (default): `organizer = caller OR id IN (responses where member = caller)`; `scope=all`: Admin, `403 PERMISSION_DENIED` for anyone else. An Admin's default is `mine` too; the management area sends `scope=all`. |
| `q` | Every word must appear in `name` or `description`, ignoring case and accents (`search=name,description` is the default and the frontend still sends it). Max 100 characters, 8 words. `q=coffee` and `q=tea` are the SC-18/SC-19 cases. |
| `status` | One or more stages, exact: `status=locked`. Repeats match any. Unknown stage `422 NOT_ALLOWED_VALUE`. |
| Other filters | `organizer`, `venue`, `date_from`, `date_to` (inclusive, `YYYY-MM-DD`), as the generic list. |
| `sort` | `date` · `name` · `status` (journey order) · `invited_n` · `updated_at`, with `-` for descending; any other schema field as the generic list. **Default `-date, id`** (newest day first). Every sort ends with `id`. `sort=date` is ascending, a second press sends `-date` (SC-21). |
| `limit` | The table offers 10, 20, 50 (default 12 elsewhere; the frontend passes `limit=10`). Max 100. |

`200`:

```json
{
  "items": [
    {
      "id": "m-14", "name": "Friday coffee", "description": "", "status": "locked",
      "organizer": "m-linh", "organizer_name": "Linh Nguyen",
      "venue": "v-hem-xanh", "venue_name": "Hẽm Xanh Coffee", "venue_area": "Bình Thạnh",
      "venue_options": ["v-hem-xanh"], "slots": ["2026-12-30T15:00"], "chosen_slot": "2026-12-30T15:00",
      "date": "2026-12-30", "invite_code": "K7QWM4XH9BTE", "invited": 7, "guests": 0,
      "orders_locked": false, "bill_total": 0, "bill_shipping": 0, "bill_discount": 0, "bill_tip": 0,
      "split_mode": "by_order", "paid_by": null,
      "counts": { "invited_n": 7, "responses": 6, "going": 5, "not_going": 1, "no_answer": 1, "waiting": 1, "drinks_ordered": 9 },
      "created_at": "2026-12-20T09:00:00+07:00", "updated_at": "2026-12-22T10:00:00+07:00"
    }
  ],
  "total": 12, "page": 1, "limit": 10
}
```

`venue`, `venue_name`, `venue_area`, `chosen_slot` and `paid_by` are `null` until locked or saved; the frontend's data layer drops null keys, so a meetup with no café reaches the table without `venue_name` and shows "Not locked" (SC-20). `counts` is computed over **all** of each meetup's responses (ERD extension §3). `invite_code` is present because every listed meetup is one the caller takes part in.

Errors: `401`, `403` (`scope=all` by a non-Admin), `422` (`UNKNOWN_FIELD`, `INVALID_FORMAT` for `page`/`limit`, `NOT_ALLOWED_VALUE` for `status`/`scope`, `TOO_LONG`/`TOO_MANY` for `q`), `500`.

**`GET /v1/meetup-stages`** is project §3.19, unchanged: `{total, counts{surveying, locked, ordering, split, settled}}` over the caller's `mine` set. The legend's "All meetups" is `total`; every stage entry is `counts[stage]`, `0` when absent.

## 5. `GET /v1/meetups/{id}` — one meetup

**Auth** a signed-in member. `200` the record above. `404 NOT_FOUND` when the id does not exist **or** the caller neither organises it nor holds a response in it (SC-40, MEET-004 AC-2): the same body in both cases, so the frontend's "Meetup not found" page (SC-38) is one state. An Admin reads any. `401` with no session.

The page's other cards read what they already read: `GET /v1/responses?meetup=<id>` (organizer: every row; others: their own, project §3.7), `GET /v1/venues` for the proposed cafés' names, and `GET /v1/meetups/{id}/reminders` (project §3.15, `survey`) for the schedule.

## 6. `PUT /v1/meetups/{id}` — change a meetup

**Purpose** MEET-004.1. There is **no edit form** in the design; this is the server rule and what the management area and later stories rely on. Contract exactly as project §3.8, with the ruling of decision 2:

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session (checked before the body) |
| `NOT_FOUND` | 404 | Unknown id |
| `PERMISSION_DENIED` | 403 | The meetup exists and the caller is not its organizer or an Admin. Nothing changes and the body is not validated (SC-40) |
| `MALFORMED_REQUEST` | 400 | A field outside `name`, `description`, `slots`, `venue_options` (`status`, `organizer`, `invited`, …) for an Organizer |
| `VALIDATION_FAILED` | 422 | As create |
| `CONFLICT` | 409 | `STAGE_NOT_ALLOWED`: `slots` changed after the stage left `surveying`, or a slot a response voted for would be removed |

Success `200` the `Meetup`. A change to `slots` re-sorts them and recomputes `date`. `invited` is never changed by an Organizer (400 `UNKNOWN_FIELD`); only an Admin through the registry changes it. `DELETE` by anyone but an Admin is `403`.

## 7. What changes in the frontend (the swap)

The UI PR (#18) is approved as a UI; these are the edits its mock needs when the API lands. All are inside this story's own files; none touches the scaffold, `App.tsx` or another story's component.

| File | Change | Reason |
|---|---|---|
| `lib/mock/create-and-manage-meetups-meetups-and-invite-link.ts` | Deleted, with its import in `MeetupNew.tsx` | The server mints the code (decision 1) |
| `pages/MeetupNew.tsx` | `saveRecord("meetups", …)` sends `{name, description, slots, venue_options}` only; venue add sends `{name, area}`; the organizer fallback `"m-linh"` and every server-set field go. The `catch` keeps the form values and shows `errorFailed`; a `422` whose `details[0].field` is `name` or `description` may show that field's message in the same place | Decision 3; SC-11, SC-14, SC-15 |
| `pages/Meetups.tsx` | Invited column key `invited` → `invited_n`, rendered from `m.counts.invited_n`; Venue from `m.venue_name`, Organizer from `m.organizer_name`; the `venues`, `members` and `responses` collection reads and the `answers` reduce are removed | Decisions 5, 6 |
| `components/StageLegend.tsx` | Reads `GET /v1/meetup-stages` instead of 100 meetups | Decision 7 |
| `components/MeetupFigures.tsx`, `MeetupJourney.tsx`, `MeetupPeople.tsx`, `lib/invited.ts` | Answered / waiting / going / not going / drinks come from `meetup.counts` (`invited_n`, `waiting`, `going`, `not_going`, `drinks_ordered`); `lib/invited.ts` is deleted; `MeetupPeople` computes `waiting` from `counts.waiting`, saves with `PUT {rsvp}` or `POST {invite_code, name, rsvp}` | Decisions 3, 8, 9 |
| `lib/meetup.ts` | `Meetup` gains `organizer_name?`, `venue_name?`, `venue_area?`, `counts?` | Project §2.7 |
| `pages/MeetupDetail.tsx` | Venue name from `venue_name`/`venue_area` when present; `.ics` stays built in the browser (story decision) | — |

`Meetup.counts` is optional in the type because a record can reach a component from a place that did not request it (a refetch race); components read `counts?.` with the same figures as zero, never a second computation.

## 8. Backend notes for the author and the reviewer

- **Package** `internal/meetups` owns create, read, update and the stage counts; `venues` writes by Organizers live beside it (project §1: `meetups` owns `venues`). It registers explicit routes `POST /v1/meetups`, `PUT /v1/meetups/{id}`, `POST /v1/venues`, `GET /v1/meetup-stages`, which win over `/v1/{collection}` in the mux; `GET /v1/meetups` and `GET /v1/meetups/{id}` keep the generic handler with the `meetups` registry entry's new scope predicate and the computed fields.
- **Order of checks** on every write: session → body → load → authorize (404/403) → validate → state (project §2.2). Create has nothing to load.
- **Invite code**: draw 12 bytes from `crypto/rand`, map each with `b & 31` over the 32-symbol alphabet (no modulo bias), `INSERT … ON CONFLICT (invite_code) DO NOTHING RETURNING id`, repeat up to 3 more times. Never derive it from the name or the id.
- **Slots**: parse each with `time.Parse("2006-01-02T15:04", s)` and require the formatted value to equal `s` (rejects `2026-02-30`, `2026-12-30T7:00`); sort and de-duplicate by the text.
- **Scope predicate** as a single parameterised `WHERE`; the Admin `scope=all` omits it. Column and sort names only from the registry; values only `$n`.
- **Counts** are two aggregate queries per page (ERD extension §3); never per row.
- **Failure of the list** is `500 INTERNAL`, a refused connection `503`.

### Tests the backend PR carries (what a reviewer should find)

| Case | Proves |
|---|---|
| Create with another member as `organizer` → stored organizer is the session's | SC-11 |
| Two creates → distinct codes, each 12 characters from the alphabet, none containing the name | SC-4 |
| `slots: ["2026-12-30T15:00"]` round-trips unchanged; `date` is `2026-12-30`; unsorted input is stored sorted | SC-5, SC-3 |
| Name 80 ok / 81 `TOO_LONG` on `name`; description 600 ok / 601 `TOO_LONG` on `description`; empty `slots` → `REQUIRED` on `slots` | SC-13, SC-14 |
| 12 meetups → page 1 has 10 rows, `total` 12, newest `date` first; `limit=20` returns 12; `sort=date`, `sort=-date`, `sort=status`, `sort=invited_n` | SC-16, SC-21 |
| `status=locked` and `q=coffee` narrow the list; `q` matches the description and ignores accents | SC-17, SC-18 |
| Organizer A's list never holds B's unanswered meetups; a response by B in A's meetup puts it in B's list | SC-23, MEET-004 AC-3 |
| B `PUT`s A's meetup → 403 and unchanged; B `GET`s it → 404 identical to an unknown id; B `PUT`s A's venue → 403 | SC-40 |
| `invited` 2 with 3 responses → `counts.invited_n` 3, `waiting` 0; `invited` 0, no responses → all zero; a new meetup has `invited` 0 | SC-32 … SC-34 |
| A non-organizer participant: `GET /v1/meetups/{id}` shows full `counts` while `GET /v1/responses?meetup=` returns only their own row | decision 9 |
| `scope=all` by an Organizer → 403; anonymous → 401 | decision 4 |
| 1,000 meetups of one caller: the default list within 500 ms at p95 | NFR |

## 9. Error catalog in use

Only codes the project already defines are used here: `MALFORMED_REQUEST`, `VALIDATION_FAILED` (`REQUIRED`, `TOO_LONG`, `TOO_MANY`, `INVALID_FORMAT`, `DUPLICATE`, `REF_NOT_FOUND`, `NOT_ALLOWED_VALUE`, `UNKNOWN_FIELD`), `UNAUTHENTICATED`, `PERMISSION_DENIED`, `NOT_FOUND`, `CONFLICT` (`STAGE_NOT_ALLOWED`, `ALREADY_ANSWERED`), `INTERNAL`, `UNAVAILABLE` (a refused connection only). No new code, no second pagination scheme, no second error shape.

## 10. Migration plan

See ERD extension §5: no schema migration. The release step is the policy switch for `meetups` reads and the new Organizer writes, shipped in code, reversible by reverting the registry entries, and it rewrites no row.

## 11. Traceability

| Story criterion | Where |
|---|---|
| SC-2 … SC-5, SC-11, SC-13 … SC-15 | §2 |
| SC-8, SC-9, SC-40 (venue) | §3 |
| SC-16 … SC-23, SC-25, SC-26 | §4, decisions 5–7 |
| SC-24 | frontend only (card menu link) |
| SC-27 … SC-29 | frontend derivation, decision 10 |
| SC-30 … SC-34, SC-39 | §4 `counts`, §5 |
| SC-35, SC-36 | decisions 8, 9 |
| SC-37, SC-38 | §5 (404 body), frontend |
| SC-40 | decision 2, §5, §6 |
