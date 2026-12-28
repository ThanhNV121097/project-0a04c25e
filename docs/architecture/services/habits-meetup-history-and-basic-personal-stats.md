# Services — Habits: meetup history and basic personal stats

Story: `docs/habits/stories/habits-meetup-history-and-basic-personal-stats.md` · Requirements: HAB-001 … HAB-004 · UI PR #30 · **Extends** `_base.md` §3.19 (`GET /v1/habits/stats`, `GET /v1/habits/history`); the cross-cutting rules (§2: errors, auth, shapes, pagination) apply unchanged and are not restated. Where this file and §3.19 differ, this file wins.

Two endpoints, both read-only, both already named in §3.19. **No new route, no new error code, no new table.** This file fixes what §3.19 left open (§2–§5), lists the departures from the UI's mock (§6) and states the frontend swap (§7).

Paths are written as the backend mounts them: `/v1/...`, no `/api` prefix (the browser calls `/api/v1/habits/...`); a failed query is `500 INTERNAL`, not `UNAVAILABLE`.

## 1. Common to both endpoints

| Aspect | Decision |
|---|---|
| Method | `GET` only. Any other method → `405` from the mux. |
| Auth | **Member** session cookie, identified exactly as `GET /v1/overview` identifies it. No session, an ended session, or a request carrying only `X-Guest-Token` (a Guest is not a Member) → `401 UNAUTHENTICATED`. Admin and Organizer are treated alike; there is no `403` and no `404`: the resource is the caller's own aggregate. |
| Scope | The caller's meetups: those they **organise** or have a `responses` row in (`member` = them) — ERD file §2 #1. **An Admin gets their own scope too**, not "every meetup" (ERD file §2 #2). The scope comes from the session only: **no endpoint takes a member id, an organizer or a meetup id**. |
| Query string | `stats`: none accepted. `history`: only `page`, `limit`, `sort`. Any other name (`?member=m-2`, `?organizer=…`, `?id=…`, a misspelt `pagee`) → `422 VALIDATION_FAILED`, `details[0] = {field: <name>, code: "UNKNOWN_FIELD"}`, and nothing is read. This is how "Organizer A requesting B's meetups by id gets none of them" (SC-25) holds even for a hand-made call. |
| Body | None. |
| Order of checks | authenticate (`401`) → query-string check (`422`) → compute (`500` on a failed statement). |
| Caching | `Cache-Control: no-store`. A payment marked in another tab shows on the next request; no ETag, no server cache. |
| Clock | No "today" is involved. Every hour is read from the stored Vietnam wall-clock text (ERD file §2 #5), never from the server's UTC clock and never through a zone. |
| Consistency | One `REPEATABLE READ READ ONLY` transaction per request. The two endpoints are separate requests and may disagree for the instant between them; the page does not depend on them agreeing. |
| Latency | p95 ≤ 1 s for `stats` at 500 meetups (HAB §6), on a local database. |
| Logging | The §7 line of the project (request id, route pattern, status, duration, member id). A failed statement logs its cause at error level with the request id; the body carries only `INTERNAL`. Names of people and amounts are not logged. |

## 2. `GET /v1/habits/stats`

**Traces to** HAB-001, HAB-002, HAB-003.

### Response `200`

```json
{
  "meetups_together": 3,
  "usual_start_hour": 15,
  "favourite_venue": { "venue": "v-3", "name": "Cà phê Muối", "visits": 3 },
  "most_ordered": { "item": "mi-1", "name": "Cà phê muối", "orders": 7 },
  "free_hours": [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,4,0,0,0,1,0,0,0,0],
  "venues": [ { "venue": "v-3", "name": "Cà phê Muối", "meetups": 3 } ],
  "top_drinks": [ { "item": "mi-1", "name": "Cà phê muối", "orders": 7 } ],
  "payers": [ { "name": "An", "member": "m-5", "times_paid": 2, "still_owes": 70000 } ]
}
```

### Fields

| Field | Type | Nullable | Rule |
|---|---|---|---|
| `meetups_together` | integer ≥ 0 | no | Scope meetups with `status` `split` or `settled` (SC-1). `0` with none; the page then draws "—" (the mock's `viewOf` already maps `0` to "—"). |
| `usual_start_hour` | integer 0–23 | yes | The commonest hour of `chosen_slot` over the scope's meetups that have one; a tie goes to the **earlier** hour (SC-2). `null` with none. Hour = characters 12–13 of the stored text; the page writes it `HH:00`. |
| `favourite_venue` | `{venue, name, visits}` | yes | The café with the most scope meetups (`visits`, SC-3); ties by lower-cased name, then name, then id. `null` when no scope meetup has a venue. |
| `most_ordered` | `{item, name, orders}` | yes | The drink (menu item) with the most cups, `orders` = `Σ qty` (SC-4); ties as above. `null` with no order line. |
| `free_hours` | integer[24] | no | Index = hour of day in Vietnam time; value = ticked free slots in that hour over the scope's responses **plus** the scope's meetups whose `chosen_slot` is in that hour (ERD file §2 #5, #6; SC-8, SC-9, SC-10). Always exactly 24 entries; zeros for empty hours. |
| `venues[]` | `{venue, name, meetups}` | no | Café → number of scope meetups, descending, ties as above, **at most 10**. `[]` with none. The ring's segment sizes (SC-11). |
| `top_drinks[]` | `{item, name, orders}` | no | Drink → cups, descending, ties as above, **at most 10** (SC-13). `[]` with none. |
| `payers[]` | `{name, member, times_paid, still_owes}` | no | One row per person (ERD file §2 #9, #10) who either paid the venue in a scope meetup (`times_paid` ≥ 1) or has unpaid shares worth more than 0 ₫ in meetups the caller organised or paid for (`still_owes` > 0). Sorted by `still_owes` descending, then `times_paid` descending, then lower-cased name, then name; **at most 20**. `[]` with none. |
| `payers[].member` | string | **yes** | The member id, **`null` for a person known only by name** (a guest, or a deleted member's share). *Departure from §3.19, which showed a string; see §6 #1.* |
| `payers[].times_paid` | integer ≥ 0 | no | Scope meetups whose `paid_by` is that member; `0` for a name-only person (SC-14). |
| `payers[].still_owes` | Money | no | Σ unpaid `payments.amount` of that person in meetups the caller **organised or paid for**; a debt in any other meetup is excluded (SC-15, SC-16). `0` for a person who only paid the venue (SC-17). The payer's own row is paid at once, so a payer does not owe themself. |

A caller with no history gets `meetups_together: 0`, `usual_start_hour: null`, `favourite_venue: null`, `most_ordered: null`, 24 zeros and three empty arrays (SC-5). All five `Money` and count values are JSON integers, never floats.

The 10/10/20 caps bound the answer; the **first** row of each list is always the true leader, so the four figures never depend on a cap.

### Errors

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session, ended session, or a Guest token only (SC-28). The shell then sends the visitor to `/sign-in` |
| `VALIDATION_FAILED` | 422 | Any query parameter (`UNKNOWN_FIELD`) |
| `INTERNAL` | 500 | A failed statement; the frontend draws figures "—" and the history with no rows (SC-29) |
| `UNAVAILABLE` | 503 | The database refused the connection, or the process is draining |

## 3. `GET /v1/habits/history`

**Traces to** HAB-004. The list envelope is the project's (§2.4): `{items, total, page, limit}`.

### Query

| Name | Default | Rule |
|---|---|---|
| `page` | `1` | Integer ≥ 1. `0`, negative → `422` `page` `OUT_OF_RANGE`; not an integer (`abc`, `1.5`, empty-but-present is treated as absent) → `422` `page` `INVALID_TYPE`; larger than 1 000 000 → `422` `page` `OUT_OF_RANGE` (keeps `OFFSET` far from overflow). |
| `limit` | `8` | Integer ≥ 1. `0`, negative → `422` `limit` `OUT_OF_RANGE`; non-integer → `422` `limit` `INVALID_TYPE`; **above 100 is clamped to 100 and the answer's `limit` says 100** (§2.4). The page sends `8` explicitly (HAB-004.1). |
| `sort` | `-date` | One of `date`, `name`, `total`, optionally `-`-prefixed for descending. Anything else (`venue`, `-status`, `date,name`, `;drop`) → `422` `sort` `UNKNOWN_FIELD`; `sort` given twice → `422` `sort` `TOO_MANY`. Names are matched against a Go registry; a request value never reaches the `ORDER BY` text. The tiebreaker is always `id` ascending. |

### Response `200`

```json
{ "items": [
    { "id": "m-14", "date": "2026-12-30", "name": "Friday coffee", "venue_name": "Cà phê Muối",
      "paid_by_name": "Linh Nguyen", "total": 470000, "status": "settled" },
    { "id": "m-15", "date": "2026-12-27", "name": "Sunday drinks", "venue_name": null,
      "paid_by_name": null, "total": null, "status": "surveying" } ],
  "total": 11, "page": 1, "limit": 8 }
```

| Field | Type | Nullable | Rule |
|---|---|---|---|
| `items[].id` | string | no | The meetup id; the page links the name to `/meetups/{id}` (SC-23). The caller is a participant of every row, so the meetup page opens. |
| `items[].date` | LocalDate | no | `meetups.date`, Vietnam calendar day. |
| `items[].name` | string | no | `meetups.name`. |
| `items[].venue_name` | string | yes | The locked café's name; `null` until the venue is locked (drawn empty). |
| `items[].paid_by_name` | string | yes | The payer's name; `null` until a split is saved. |
| `items[].total` | Money | yes | **The grand total** (`max(0, bill_total + bill_shipping − bill_discount + bill_tip)`) **when a split is saved** (`paid_by` set); otherwise `null`, drawn "—" (SC-19, SC-20; ERD file §2 #3, #4). |
| `items[].status` | enum | no | `surveying`, `locked`, `ordering`, `split`, `settled`. |
| `total` | integer ≥ 0 | no | The real number of the caller's meetups, independent of `page` and `limit`. |
| `page`, `limit` | integer | no | Echoed; `limit` after clamping. |

- **Default order**: `-date` — newest day first, then `id` ascending (SC-18). With 11 meetups, `page=1` returns 8 items and `page=2` returns 3 (SC-18).
- **Sorting is the server's** (SC-22): `total` and `name` order the whole set, not the page. NULL totals sort as the lowest value (ERD file §2 #13).
- **A page past the last** → `200`, `items: []`, the real `total`, the requested `page` echoed (SC-26). The page's own effect steps back onto the last page.
- **No history** → `200`, `items: []`, `total: 0` (SC-21): the page draws the empty state.
- **Only the caller's meetups** are ever listed (SC-25, SC-7).

### Errors

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | As §2 (SC-28) |
| `VALIDATION_FAILED` | 422 | `page` / `limit` (`OUT_OF_RANGE`, `INVALID_TYPE`), `sort` (`UNKNOWN_FIELD`, `TOO_MANY`), any other query name (`UNKNOWN_FIELD`) |
| `INTERNAL` | 500 | A failed statement (SC-29) |
| `UNAVAILABLE` | 503 | Refused connection / draining |

## 4. Differences from §3.19

| # | §3.19 said | This file | Why |
|---|---|---|---|
| 1 | `payers[].member`: `"m-5"` | `string \| null` (null for a name-only person) | A guest's or a deleted member's share has no member id; an empty string would be a magic value the page must remember to test. |
| 2 | `payers` uncapped, ties by name | Capped at 20; ties `still_owes`, `times_paid`, name | One organiser over years meets hundreds of people; the card is a table without paging. |
| 3 | `venues`/`top_drinks` ties "by name" | Ties by lower-cased name, then name, then id, resolved in Go | Stable under any database collation (the story's tie assumption). |
| 4 | "Scope = meetups the caller organises or has a response in" | Same; **an Admin's scope is their own**, not "every meetup" | Base §2.2's "Admin is a participant of every meetup" would make an Admin's habits the platform's. |
| 5 | `422 UNKNOWN_FIELD` for a bad `sort` only | Every unknown query name is `422 UNKNOWN_FIELD`; `page`/`limit`/`sort` have the detail codes of §3 | One rule for a misspelt or hostile parameter (SC-25). |
| 6 | History sorting of NULL totals unstated | NULL is the lowest value | The mock does the same; the order is then total and explicit. |
| 7 | `meetups_together` "meetups in `split` or `settled`" | Unchanged | — |

## 5. Rulings on points the story left open

| Question | Ruling |
|---|---|
| "What you order most": the caller's own orders or the group's? | The **group's**: every order line of the caller's meetups (the SRS open question's default, and the one the chart titles — "your group" — assume). Cups (`Σ qty`), not lines. |
| Does a not-yet-held meetup count as a "visit"? | Yes, once its café is locked: §3.19 counts "meetups with that `venue`" and SC-3/SC-11 state no stage condition. "Meetups together" is the one figure that needs a stage (`split`/`settled`). |
| A person who paid the venue in a meetup the caller only answered | Counted in `times_paid` (scope = organised or answered) but their debts there are not (SC-14 vs SC-16). |
| Two same-named people with no account | One row (grouped by lower-cased name): the page cannot tell them apart and neither can the payments. |
| A malformed slot stored by an Admin edit | Skipped, never an error (ERD file §2 #5). |

## 6. Departures from the mock, and what changes in the frontend

The mock (`lib/mock/habits-meetup-history-and-basic-personal-stats.ts`) and `lib/habits.ts` were read and judged, not assumed. They match §3.19 almost everywhere; the differences:

| # | Difference | Decision | Frontend change |
|---|---|---|---|
| 1 | Mock `payers[].member` is always a string; real answers can be `null` | `string \| null` (§4 #1) | In `HabitStats` change `member: string` to `member: string \| null`. `viewOf` already writes `key: p.member \|\| p.name`, so nothing else moves. |
| 2 | Mock returns history only for two e-mail addresses and an empty page for everyone else | The server scopes by session; nothing in the request names the person | The `email` argument disappears from the two calls; `useViewer()?.email` stays only as the dependency that re-fetches when another person signs in. |
| 3 | Mock history is never past the end and never fails | Past the end → `200` empty with the real total; a failure → `401`/`422`/`500` | None: `Habits.tsx` already steps back from an empty page and the hooks already draw "—" / no rows on any rejection (SC-29). |
| 4 | Mock `limit` is echoed unclamped | Clamped at 100 | None: the page asks for 8. |
| 5 | Mock hands `venues`, `top_drinks` uncapped | Capped at 10 | None: `ProgressRows` and `RingChart` take any length. |
| 6 | Mock's 5 payers | Up to 20 | None. |

Everything else in `lib/habits.ts` (field names, nesting, `HistoryRow`, `HistoryPage`, `viewOf`) is unchanged: **the swap is the two exported fetch calls plus one type line.**

## 7. Frontend swap (Dev, backend step)

| File | Change |
|---|---|
| `src/lib/habits.ts` | Remove the import of the mock. `fetchStats` becomes `GET /api/v1/habits/stats`; `fetchHistory` becomes `GET /api/v1/habits/history?page=&limit=&sort=` (`encodeURIComponent` on each value), both through the shared API client with `credentials: "include"`. A non-2xx answer rejects, so the existing `.catch` draws figures "—" and a history with no rows. A `401` also reaches the session guard, which sends the visitor to `/sign-in` (SC-28; the guard is the auth story's, nothing new is built here). Keep `track()` around both calls. Change `member: string` to `member: string \| null` in `HabitStats.payers`. |
| `src/lib/mock/habits-meetup-history-and-basic-personal-stats.ts` | **Deleted.** |
| Components, `Habits.tsx`, `content.json`, `theme.css`, `index.css`, `App.tsx` | Untouched. |

`lib/stats.ts` helpers that `Habits` no longer uses stay: the overview story reads that file.

## 8. Non-functional

| Aspect | Target and how it is met |
|---|---|
| p95 ≤ 1 s for `stats` at 500 meetups | Four statements over one person's rows, all reached through the scope's existing indexes (ERD file §3.1); the fold is in memory over ≤ 500 narrow rows. Verified by a Go test that seeds 500 meetups with ~6 responses, ~8 orders and ~6 payments each in the test database and asserts a generous 1 s wall time (not a tuned figure). |
| Money | Whole VND `int64`; no floats anywhere. |
| Security | The scope is the session's member id and nothing else; no query value, header or body reaches SQL except as a `$n` value, and `sort` only through the registry; unknown parameters are refused; Guest tokens are not accepted; nothing private (email, bank detail, reminder contact) is selected, so none can be returned. Names that appear are those the caller can already read in their own meetups. |

## 9. Test mapping (for TestLead and Dev)

| SC | Level | What proves it |
|---|---|---|
| SC-1 … SC-6, SC-8 … SC-11, SC-13 … SC-17, SC-19, SC-20 | Go unit, table-driven over `fold(...)` and the history row builder | No database: the rows are the Given of each SC (`2026-12-30T00:30` → hour 0 for SC-10; debts of 50.000 and 20.000 → `70000` for SC-15; a debt outside organised/paid-for meetups is not in the `debts` input of the fold's test but is proved by the integration test below) |
| SC-7, SC-16, SC-18, SC-22, SC-25, SC-26, SC-28 (API half) | Go integration against `TEST_DATABASE_URL` | Two organizers' meetups, 11 meetups for one caller (8 + 3 rows, newest first), a sort per key, `?member=` → 422, a page past the end, no cookie / guest token only → 401, a debt of B in a meetup A neither organised nor paid for is absent |
| SC-5 | Go integration + unit | A member with no meetups: nulls, 24 zeros, empty arrays; history `items: []`, `total: 0` |
| SC-12, SC-21, SC-23, SC-24, SC-27, SC-28 (UI half), SC-29 | Frontend tests and the running story | Already written against the data layer's shape; SC-29 mocks a rejected `fetch` and expects "—" figures and a history with no rows |
| Performance (HAB §6) | Go test | The 500-meetup seed and a 1 s bound |
