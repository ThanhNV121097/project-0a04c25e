# Service design extension — Survey results by time slot and lock final time and venue

Story: `survey` · Requirements SURV-006, SURV-007 · UI PR #23. **Extends** the project contract (`_base.md`, §3.9 and §3.14 stand). Everything not restated here is as in the project file: the error envelope (§2.3), the error catalog, identities (§2.2), value shapes (§2.1). Paths carry no `/api` prefix.

## 1. What this story adds to the project contract

| # | Change | Why |
|---|---|---|
| 1 | `budget.median` is added to the §3.14 response: `integer \| null`, next to `min` and `max` | The "Middle budget" figure the approved UI shows is the median; the contract only had min and max. The mock added it; this is the decision that ratifies it. Additive, so no merged consumer breaks |
| 2 | Aggregation rules, the 403 / 404 split and the page's reaction to each are settled (§3, §5) | SC-16 and SC-26 pull in different directions; resolved in §5 |
| 3 | `POST /v1/meetups/{id}/lock` gains `409 STAGE_NOT_ALLOWED` for `split` / `settled` and a stated order of checks | §3.9 listed `ORDERS_LOCKED` only; once a bill is saved the stage is past locking even if the flag were somehow false |
| 4 | Lock is idempotent for the same values and is explicit about the transaction (`FOR UPDATE`) | Pairs with the invite story's `FOR SHARE` and the drinks story's `order-lock` |

No new endpoint, no new error code, no new `details[].code`, no new pagination scheme (neither endpoint is a list).

## 2. `GET /v1/meetups/{id}/survey-results`

**Purpose** — the Organizer's aggregate for `/survey`. **Traces to** — SURV-006 (AC-1…AC-11), SC-2…SC-18. **Auth** — a signed-in Member who is the meetup's organizer, or an Admin. A guest token is not an identity here.

**Order of checks** (project §2.2): authenticate (`401`) → load the meetup and check the caller may read it (`404`) → check they organise it (`403`).

Path: `{id}` the meetup id (text). No query string, no body. A query parameter is `422 VALIDATION_FAILED` with `details[0].code = UNKNOWN_FIELD`.

**Success `200`** (`Cache-Control: no-store`; the figures change with every answer):

```json
{
  "meetup_id": "m-14",
  "invited_n": 7,
  "responses": 4,
  "going": 3,
  "not_going": 1,
  "easiest_area": { "area": "District 3", "count": 2 },
  "budget": {
    "min": 40000, "max": 60000, "median": 50000,
    "bands": [
      { "band": "under_45000", "count": 1 },
      { "band": "from_45000_to_55000", "count": 1 },
      { "band": "from_55000", "count": 1 }
    ]
  },
  "slots": [
    { "slot": "2026-12-30T15:00", "free": 3, "people": 3, "names": ["An", "Binh", "Chi"], "is_best_fit": true },
    { "slot": "2026-12-31T09:00", "free": 0, "people": 3, "names": [], "is_best_fit": false }
  ],
  "areas": [ { "area": "District 3", "count": 2 }, { "area": "Binh Thanh", "count": 1 } ],
  "preferences": [
    { "response": "r-1", "name": "An", "favourites": "Cà phê muối", "allergies": "peanuts" }
  ]
}
```

| Field | Type | Null / empty | Meaning |
|---|---|---|---|
| `meetup_id` | string | never | |
| `invited_n` | integer ≥ 0 | never | `max(invited, responses)` |
| `responses`, `going`, `not_going` | integer ≥ 0 | never | counts as ERD ext. §2; `pending` is in none of going / not going |
| `easiest_area` | `{area, count}` | `null` when no response named an area | most named area |
| `budget.min`, `max`, `median` | Money | `null` when no response stated a budget | whole VND |
| `budget.bands` | 3 objects | always 3, fixed order, `count` 0 allowed | the SRS thresholds |
| `slots` | list | `[]` only if the meetup has no slots | the meetup's slots in stored order; `free` = 0 and `names` = `[]` for a slot nobody chose (UI shows "Nobody yet") |
| `slots[].people` | integer | | answers that are not Not going; the denominator |
| `slots[].is_best_fit` | boolean | | highest `free`, earliest on a tie; false on every slot when all `free` are 0 |
| `areas` | list | `[]` when none | by `count` desc, then name; empty areas excluded |
| `preferences` | list | `[]` when no response | one per response including Not going; `favourites` and `allergies` are strings, `""` when empty (never null) |

Slot values are the stored Vietnam wall-clock text (`YYYY-MM-DDTHH:mm`), written byte for byte: no zone, no offset, no conversion (SC-29). Money is an integer. `reminder_contact`, `token_hash`, emails and member ids are **never** part of this response, so the Organizer's aggregate leaks nothing the invite contract hides.

An empty meetup answers `200` with `responses: 0`, `going: 0`, `not_going: 0`, `invited_n = invited`, `easiest_area: null`, `budget` with `null` min/max/median and three zero bands, every slot with `free: 0`, and empty `areas` / `preferences` (SC-2). The UI shows its "Nobody has answered yet" card from `responses === 0`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session or an ended session (SC-17) |
| `NOT_FOUND` | 404 | The meetup does not exist, or the caller cannot read it at all: not its organizer, has no `responses` row with `member` = them, and is not Admin (SC-15). The id of a meetup and of a response are not interchangeable (§2.5) |
| `PERMISSION_DENIED` | 403 | The caller may read the meetup (answered it as a member) but does not organise it and is not Admin (SC-16, SC-17) |
| `VALIDATION_FAILED` | 422 | A query parameter was sent (`UNKNOWN_FIELD`) |
| `INTERNAL` | 500 | A failed query |

Performance: two indexed reads and an in-memory pass (ERD ext. §2); ≤ 500 ms p95 at 200 responses.

## 3. `POST /v1/meetups/{id}/lock` (project §3.9, refined)

**Purpose** — lock the final time and café. **Traces to** — SURV-007, SC-19…SC-28. **Auth** — the meetup's organizer, or an Admin.

Request (exact; `Content-Type: application/json`):

```json
{ "slot": "2026-12-30T15:00", "venue": "v-3" }
```

| Field | Type | Required | Rule |
|---|---|---|---|
| `slot` | LocalDateTime text | yes | Must equal one of the meetup's `slots` exactly (string compare of the stored text) |
| `venue` | string (venue id) | yes | Must be in `venue_options`; when `venue_options` is empty, must be the id of an existing venue |

Success `200`: the updated `Meetup` as in `_base.md` §2.7 (`chosen_slot`, `venue`, `date` = the slot's first ten characters, `status`, `venue_name`, `venue_area`, `organizer_name`, `counts`, and `invite_code` since the caller is a participant). `Cache-Control: no-store`.

**Order of checks** (project §2.2): authenticate → `400` on shape → in one transaction, `SELECT … FROM meetups WHERE id = $1 FOR UPDATE` → `404` not a participant → `403` not the organizer or Admin → `422` values → `409` state. A session is checked before the body is read.

**Effect** (inside the same transaction, ERD ext. §3):

- `chosen_slot = slot`, `venue = venue`, `date = slot[0:10]`, `updated_at = now()`.
- `status`: `surveying → locked`. A meetup already `locked` or `ordering` keeps its stage.
- A lock on a meetup whose `chosen_slot` and `venue` already equal the request answers `200` unchanged (idempotent, project §2.6).
- A re-lock with other values while orders are open (`orders_locked = false`, stage `locked` or `ordering`) replaces the three values and records nothing earlier (SC-27). Responses are not touched: guests' `free_slots` stay as they were.
- From this commit on, the invite contract's slot votes are refused with `409 SLOTS_CLOSED` and `GET /v1/invites/{code}` reports the locked slot and café (SC-23). That is the same row the lock wrote, so the page and the lock agree by construction.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session (SC-26) |
| `MALFORMED_REQUEST` | 400 | Not JSON, wrong content type, body over 1 MiB, wrong type for a field, or a field outside `slot`, `venue` (`UNKNOWN_FIELD`) |
| `NOT_FOUND` | 404 | Unknown meetup, or not a Participant |
| `PERMISSION_DENIED` | 403 | A Participant who is not the organizer and not Admin (SC-26) |
| `VALIDATION_FAILED` | 422 | `slot` or `venue` missing or empty (`REQUIRED`); `slot` not among the meetup's slots, or `venue` not among the proposed cafés / not a venue (`NOT_IN_SET`, `details[0].field` names which). Nothing changes (SC-24, SC-25) |
| `CONFLICT` | 409 | `details[0].code = ORDERS_LOCKED`: `orders_locked` is true, a re-lock is refused, `message` is the sentence the SRS prints for locked orders (SC-28). `details[0].code = STAGE_NOT_ALLOWED`: the stage is `split` or `settled` |
| `INTERNAL` | 500 | A failed query |

`ORDERS_LOCKED` and `STAGE_NOT_ALLOWED` are checked after the values (a 422 beats a 409), so a caller learns first that their request is wrong, then that it is too late.

## 4. What the frontend changes at the swap

The UI PR (#23) is approved as a UI. These edits are all inside this story's files (`lib/survey-results.ts`, `pages/Survey.tsx`) and the deleted mock; no scaffold file, no `App.tsx`, no `theme.css`, no `index.css`.

| File | Change | Reason |
|---|---|---|
| `lib/mock/survey-results-by-time-slot-and-lock-final-time-an.ts` | **Deleted** | The API replaces it |
| `lib/survey-results.ts` | Keeps the existing types (they already match §2 exactly, including `budget.median`). Gains `useSurveyResults(meetupId)` → `{ status: "loading" \| "ready" \| "forbidden" \| "missing" \| "error", results, reload() }` and `lockMeetup(meetupId, slot, venue)` → the updated `Meetup`. It owns its `fetch` (base `import.meta.env.VITE_API_URL ?? "/api"`, `credentials: "include"`, JSON bodies, `Accept: application/json`), as `lib/guest.ts` does, because `data/index.ts` does not export its `call` and may not change in a story | Same pattern as the invite story; no new shared module |
| `pages/Survey.tsx` | `useSurveyResults(meetup)` takes the id, not the whole record. `forbidden` (403) renders the same "No answers yet" no-meetup card as no meetup (SC-16). `missing` (404) on a `?m=` id falls back as if `?m=` were absent (SC-15); that fallback is already in the page's meetup choice, the change is that it also fires on this 404. `error` shows one plain line in the page body (§5, SC-30) and keeps the current slot and café selection. After `lockMeetup` resolves, the page refreshes the meetup (the `meetups` collection the page reads) so the banner, the "Locked in" button and the disabled radios come from the server's record, then calls `reload()` | SC-15, SC-16, SC-21, SC-22, SC-30 |
| `pages/Survey.tsx` | `lockIn` no longer sends `date`; the server derives it | The server owns `date` (§3) |
| `components/LockCard.tsx`, `SlotsCard.tsx`, `SurveyFigures.tsx`, `SurveyPreferences.tsx` | **No change** | They already take the aggregate in the contract's shape. `SlotsCard`'s bar width stays computed from `free / people` (the server sends no `pct`; two numbers are enough and the previous reviewer's nit is declined to avoid a field the contract does not need) |

**Departures from the mock**, each with the frontend impact:

| Mock behaviour | Contract | Impact |
|---|---|---|
| `lockMeetup` returned `void` and sent `date` | Returns the `Meetup`; request is `{slot, venue}` only (`date` is `UNKNOWN_FIELD`) | The page stops sending `date` (above) |
| Area counts were exact-string | Grouped case- and space-insensitively, label from the earliest answer | None: the shape is unchanged; the figure and ring are only better at merging "district 3" with "District 3" |
| A budget of `0` was excluded | Same: budgets `<= 0` or null excluded from min / max / median / bands | None |
| The mock tallied `budget` from `useCollection("responses")`, which paged at 100 | The server reads every response | None |

## 5. Decisions

| # | Question | Decision | Rejected alternative |
|---|---|---|---|
| 1 | `budget.median` is absent from §3.14 (PR #23 point 1) | Add it (§1) | Compute the median in the browser from `bands`: impossible, bands lose the values |
| 2 | **SC-16 vs SC-26.** SC-16: a participant who does not organise gets `403` on the aggregate and the page shows "No answers yet". SC-26: Organizer B sees "Only the organizer can lock in the time and café." | **The server stays strict**: aggregate `403` and lock `403` for a non-organizer (SURV-006.6, SURV-006 AC-9, SURV-007 AC-5). **The page follows SC-16**: a `403` aggregate gives the "No answers yet" card, so the figure row and the lock card are not drawn for B. The `LockCard` line "Only the organizer can lock in the time and café." and `isOrganizer` stay in the component as drawn by the approved design; with the real API they are reached only when the viewer's role changes after the page has loaded, and `lockMeetup` would then answer `403`. The test for SC-26 is the endpoint `403` / `401`; the line is covered by the component's unit test with `isOrganizer = false` | Make the aggregate readable by every participant so the line is reachable: contradicts SURV-006.6 and AC-9, and would show every guest-answered member the other guests' allergies |
| 3 | An Admin counts as someone who can lock (UI change in PR #23) | Yes, matches §3.9 "the organizer or Admin" | |
| 4 | SC-30 (error line when loading or locking fails) is not in the approved design | **Built**, as a single line of text in the existing danger text token, using the page's existing words file (a new key `pages.survey.error` is added by the backend story to `content.json`, the only content change). No new component, no new visual; the page keeps its selection. It is an acceptance criterion of the approved story, so omitting it would ship a page that fails silently when the server is down | Leave unbuilt pending a stakeholder yes: the failure case has no other handling |
| 5 | Re-lock "is recorded" (plan item) vs "nothing recorded" (SRS) | The SRS wins: replaces values in place, no history (ERD ext. §1) | A `meetup_locks` table |
| 6 | `ORDERS_LOCKED` before the `drinks` story ships | The check reads `meetups.orders_locked`, which exists and is `false` for every row until `drinks` writes it; nothing in this story depends on `drinks` code | A feature flag |

## 6. Traceability

| Acceptance | Covered by |
|---|---|
| SC-1, SC-2, SC-3…SC-12, SC-19…SC-22 | §2 response; the UI as built |
| SC-13, SC-14, SC-15 | the page's meetup choice; `404` fallback (§4) |
| SC-16, SC-17 | §2 errors, §5 #2 |
| SC-18 | ERD ext. §2 aggregation rules and the single indexed read |
| SC-23 | §3 effect (same row as `GET /v1/invites/{code}`) |
| SC-24, SC-25 | §3 `422 NOT_IN_SET` |
| SC-26 | §3 `403` / `401` |
| SC-27, SC-28 | §3 effect and `409 ORDERS_LOCKED` |
| SC-29 | text `YYYY-MM-DDTHH:mm`, never converted |
| SC-30 | §4, §5 #4 |

## 7. Migration and rollout

No database migration (ERD ext. §4). Backend order: add the aggregate route and the lock route, then swap the frontend module in the same story's FE change; the mock file is deleted in that swap. A revert of the backend leaves the schema and the invite pages intact.
