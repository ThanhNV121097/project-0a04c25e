# Services — Overview dashboard and admin platform figures

Story: `docs/overview/stories/overview-dashboard-and-admin-platform-figures.md` · Requirements: OVER-001, OVER-002, OVER-003 · **Extends** `services.md` §3.19; the cross-cutting rules (§2: errors, auth, shapes) apply unchanged and are not restated.

Two endpoints, both read-only, both already named in §3.19. This file **amends** their shapes (three additions, listed in §3) and fixes everything §3.19 left open. Where this file and §3.19 differ, this file wins.

Paths are written as the backend mounts them: `/v1/...`, no `/api` prefix.

## 1. Common to both endpoints

| Aspect | Decision |
|---|---|
| Method | `GET` only. Any other method → `405` from the mux (no body contract). |
| Query string | **None accepted.** Any query name (`?member=m-2`, `?pagee=1`) → `422 VALIDATION_FAILED`, `details[0] = {field, code: "UNKNOWN_FIELD"}`, per §2.4. No endpoint takes a member id: the scope is always the session's (SC-9). |
| Body | None. |
| Caching | `Cache-Control: no-store`. A figure changed in the database shows on the next request (SC-11); no ETag, no server cache. |
| Clock | "Today" and every month come from `internal/bizclock` (Vietnam), never `time.Now()` in UTC and never a browser zone (SC-10). |
| Consistency | Each request reads in one `REPEATABLE READ READ ONLY` transaction (ERD §3), so figures of one response agree. |
| Pagination | None: both answers are bounded (≤ 12 months, ≤ 5 rows, ≤ 10 names, five stages). The §2.4 envelope does not apply; the body is the object itself. |
| Latency | p95 ≤ 1 s at 1,000 meetups on a local database (SC-37). |
| Logging | The §7 line (request id, route pattern, status, duration, member id). A failed query logs its cause at error level with the request id; the body carries only `INTERNAL` (SC-36). |

## 2. `GET /v1/overview` — the organizer's figures

**Traces to** OVER-001, OVER-002, SITE-001.3. **Auth** Member session (cookie). Scope = meetups the caller **organises** (`meetups.organizer = session member`). An Admin calling it gets their own meetups, not the platform's (story: "Admin's `/` shows only their own"). A request with only an `X-Guest-Token` is a Guest, not a Member → `401`.

### Response `200`

```json
{
  "upcoming": { "count": 2, "next": { "id": "m-14", "name": "Friday coffee", "date": "2026-12-30" } },
  "answers": { "answered": 6, "invited_n": 8, "percent": 75 },
  "total_to_split": 770000,
  "still_to_collect": 200000,
  "not_paid": { "count": 2, "names": ["Chi", "Nam"] },
  "spending": [ { "month": "2026-10", "amount": 400000 }, { "month": "2026-11", "amount": 800000 } ],
  "next_meetup": {
    "id": "m-14", "name": "Friday coffee", "invite_code": "K3F9X2M8QAZB",
    "date": "2026-12-30", "time": "15:00", "chosen_slot": null, "venue_name": null,
    "going": 3, "not_going": 1, "no_answer": 1, "invited_n": 5
  },
  "in_progress": [ { "id": "m-14", "name": "Friday coffee", "status": "surveying" } ],
  "stage_counts": { "surveying": 1, "locked": 0, "ordering": 0, "split": 0, "settled": 3 }
}
```

### Fields

| Field | Type | Nullable | Rule |
|---|---|---|---|
| `upcoming.count` | integer ≥ 0 | no | Meetups with `date >= today` (Vietnam) **and** `status <> 'settled'` (SC-1, SC-10). A meetup dated today counts. |
| `upcoming.next` | `{id, name, date}` | yes | The first upcoming meetup ordered by `date`, then `COALESCE(chosen_slot, slots[1], '')`, then `id`. `null` when `count` is 0 (SC-2). `date` is a LocalDate; the frontend writes `30/12/2026`. |
| `answers.answered` | integer ≥ 0 | no | Σ `count(responses)` over the caller's **unsettled** meetups, **including past-dated ones** (the rule is "not settled", not "upcoming"; OVER-001.2). |
| `answers.invited_n` | integer ≥ 0 | no | Σ `GREATEST(invited, count(responses))` per unsettled meetup (SC-3, SC-4). |
| `answers.percent` | integer 0–100 or above | no | `round(100 × answered ÷ invited_n)`, half up, integer arithmetic; `0` when `invited_n = 0` (SC-5). Never above 100: `invited_n ≥ answered` by construction. |
| `total_to_split` | Money | no | Σ grand total of the caller's meetups with a saved split (`paid_by IS NOT NULL`), every stage (SC-6). |
| `still_to_collect` | Money | no | Σ `payments.amount` where `status = 'unpaid'` in those meetups. The sum is over **all** unpaid rows, not the ten names. |
| `not_paid.count` | integer ≥ 0 | no | Number of unpaid `payments` rows (SC-7). A person unpaid in two meetups counts twice; their name appears once. |
| `not_paid.names` | string[] ≤ 10 | no | Distinct `payments.name` of those rows, case-insensitively alphabetical (`strings.ToLower`, then the exact string), at most 10. `[]` when everyone has paid (SC-8). |
| `spending[]` | `{month: "YYYY-MM", amount: Money}` | no | Grand totals of saved splits grouped by `left(date, 7)`, ascending, the latest 12 months that have any (SC-13, SC-14). `[]` with none. |
| `next_meetup` | object | yes | `upcoming.next` in detail; `null` when there is none (SC-19). |
| `next_meetup.invite_code` | string | no | For the sidebar's invite card (`site`). Stored code as is (12 characters for app-made meetups, shorter for seed codes). |
| `next_meetup.time` | `"HH:mm"` | no | `chosen_slot[12:16]`, else the first slot's, else `"00:00"` (ERD §2 #6). |
| `next_meetup.chosen_slot` | LocalDateTime | yes | **Added by this story.** The locked slot, `null` until the time is locked. The Reminders card needs it (SURV-008): it shows "waiting for a locked time" while `null` and the schedule once set. |
| `next_meetup.venue_name` | string | yes | The locked venue's name; `null` while none is locked (the page then reads "venue not locked yet", SC-18). |
| `next_meetup.going`, `not_going` | integer ≥ 0 | no | Counts of `responses.rsvp` for that meetup. |
| `next_meetup.no_answer` | integer ≥ 0 | no | `GREATEST(0, invited_n − going − not_going)` (SC-15). |
| `next_meetup.invited_n` | integer ≥ 0 | no | `GREATEST(invited, count(responses))` for that meetup. |
| `in_progress[]` | `{id, name, status}` ≤ 5 | no | Unsettled meetups ordered like `upcoming.next` (`date`, slot, `id`; **past-dated unsettled ones included**, they still need attention), at most 5; then, only if fewer than 5, the caller's latest settled meetup by `date` desc, then `id` (`status: "settled"`, drawn "Complete!") (SC-16, SC-17). |
| `stage_counts` | `{surveying, locked, ordering, split, settled}` integers | no | Count over **all** the caller's organised meetups; all five keys always present, `0` when empty (SC-17 legend). Meetups the caller only answered are not counted here (unlike `GET /v1/meetup-stages`). |

A caller with no meetups gets: `upcoming {0, null}`, `answers {0, 0, 0}`, money `0`, `not_paid {0, []}`, `spending []`, `next_meetup null`, `in_progress []`, all five stage counts `0` (SC-34).

### Errors

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session, ended session, or a Guest token only. The shell then sends the visitor to `/sign-in` |
| `VALIDATION_FAILED` | 422 | Any query parameter (`UNKNOWN_FIELD`) |
| `INTERNAL` | 500 | A failed query (logged with the request id; the body says only that something went wrong) |
| `UNAVAILABLE` | 503 | The database refused the connection or the process is draining |

No `403`: every Member may read their own figures. No `404`: the resource is the caller's own aggregate, which always exists.

## 3. Differences from §3.19 and from the mock

The mock (`lib/mock/overview-dashboard-and-admin-platform-figures.ts`) was read and judged, not assumed. It matches §3.19 almost everywhere; the differences, and what each changes in the frontend:

| # | Difference | Decision | Frontend change |
|---|---|---|---|
| 1 | `next_meetup.chosen_slot` is in the mock and in `lib/overview.ts`, missing from §3.19 | **Added** to the contract (above) | None. `NextMeetup.chosen_slot: string \| null` is already right. |
| 2 | `next_meetup.invite_code` is in §3.19, absent from the mock's `NextMeetup` | Kept (the sidebar's card reads it) | Add `invite_code: string` to `NextMeetup` in `lib/overview.ts`; the page ignores it. Additive. |
| 3 | `GET /v1/admin/overview` returns `active_organizers`, `responses`, `orders` (OVER-003.4); the mock's `AdminFigures` omits them | Kept; defined in §4 | Add the three `number` fields to `AdminFigures`; nothing renders them (the design draws no card for them). |
| 4 | The mock's `meetups_per_month` is uncapped | Capped at the latest 12 months that have any, like `spending` | None: the mock is deleted; `LineChart` already takes any number of points. |
| 5 | The mock's `in_progress` and `upcoming` tie-break is `date`, slot, `id`; §3.19 said `date` only | The mock's rule is adopted and written down | None |
| 6 | The mock treats a split as "stage `split`/`settled` **and** `paid_by`"; §3.19 said "saved split" | `paid_by IS NOT NULL` alone (ERD §2 #2) | None |
| 7 | The mock returns zeros until its records arrive; a real fetch has a first-data wait | The hook keeps the first-data hold of up to 1.5 s (SC-35), then shows content without moving; on a failed fetch it returns the zero figures of §2 and logs the error to the console (SC-36). No failure screen. | The two hooks become `fetch('/api/v1/overview')` and `fetch('/api/v1/admin/overview')` through the shared API client; the mock file is deleted; `Home.tsx` and `Admin.tsx` keep importing hooks of the same names from `lib/overview.ts`. The admin hook still runs only inside `RequireRole`, so an organizer never calls it. |

Everything else in `lib/overview.ts` (field names, nesting, `Record<Stage, number>`) is unchanged: the swap is one file plus the two imports.

## 4. `GET /v1/admin/overview` — the platform's figures

**Traces to** OVER-003. **Auth** Admin: the session's `members.role` is read from the database on the request (never from the cookie or a client value) and must be `admin`; checked before any figure is computed (SC-30).

### Response `200`

```json
{
  "meetups": 40, "members": 25, "active_organizers": 9, "responses": 180, "orders": 310,
  "money_split": 4000000, "collected_percent": 75, "outstanding": 100000,
  "meetups_per_month": [ { "month": "2026-10", "count": 8 }, { "month": "2026-11", "count": 12 } ],
  "meetups_by_stage": { "surveying": 5, "locked": 3, "ordering": 4, "split": 8, "settled": 20 },
  "busiest_organizers": [ { "member": "m-2", "name": "Linh Nguyen", "meetups": 9 } ]
}
```

| Field | Type | Nullable | Rule |
|---|---|---|---|
| `meetups`, `members`, `responses`, `orders` | integer ≥ 0 | no | Row counts of the four tables, all rows (SC-24, SC-33). `orders` counts lines, not cups (ERD §2 #7). |
| `active_organizers` | integer ≥ 0 | no | Distinct `meetups.organizer` (ERD §2 #8). |
| `money_split` | Money | no | Σ grand totals of every meetup with a saved split (SC-25). |
| `collected_percent` | integer 0–100 | no | `round(100 × paid ÷ all)` over **all** `payments.amount`, half up, integer arithmetic; `0` when there are no payments or their sum is 0 (SC-26). The payer's own auto-paid row counts as paid. |
| `outstanding` | Money | no | Σ unpaid `payments.amount` = all − paid; `0` with no payments (SC-25, SC-26). |
| `meetups_per_month[]` | `{month, count}` | no | Meetups grouped by `left(date, 7)`, ascending, the latest 12 months that have any; `[]` with none (SC-27). |
| `meetups_by_stage` | five integers | no | All five keys, `0` when empty; the values sum to `meetups` (SC-27). |
| `busiest_organizers[]` | `{member, name, meetups}` ≤ 5 | no | By `meetups` desc, then `lower(name)`, then member id (SC-28). The page scales the bars against the first row. |

Platform-wide: `scope` does not exist here. Nothing private is returned: no email, bank detail or payment contact (names of organizers are public fields of `Member`).

### Errors

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | No session or a Guest token only. The shell redirects to `/sign-in` (SC-32) |
| `PERMISSION_DENIED` | 403 | A signed-in Organizer (SC-30). Nothing of the figures is computed or leaked: the body is the §2.3 error only |
| `VALIDATION_FAILED` | 422 | Any query parameter (`UNKNOWN_FIELD`), checked **after** the role (a non-admin gets 403 first) |
| `INTERNAL` | 500 | A failed query |
| `UNAVAILABLE` | 503 | Refused connection / draining |

Order of checks (§2.2): authenticate → authorize (role) → query-string check → compute. The page's "Admins only" state is the frontend's `RequireRole` (AUTH-003); the 403 is the server's own guard, so a hand-made call is refused too.

## 5. Non-functional

| Aspect | Target and how it is met |
|---|---|
| p95 ≤ 1 s at 1,000 meetups (SC-37) | Organizer: two indexed statements over one caller's rows plus one venue lookup. Admin: five statements, full scans of tables of 10^3–10^4 rows. Verified by a Go benchmark/test seeding 1,000 meetups, 6,000 responses and payments in the test database; the assertion is a generous 1 s wall time, not a tuned figure. |
| Money | Whole VND integers (`int64`); no floats anywhere, percentages by integer arithmetic. |
| Security | Scope from the session only; role from the database row; no request value reaches SQL (the query string is rejected, there is no body, path or header input); all values are `$n` parameters. |

## 6. Migration plan

| Item | Forward | Backward | Safe on populated data |
|---|---|---|---|
| Database | None (see the ERD file §5). | n/a | Yes |
| Backend | Add `internal/overview` (pure `figures` fold, admin queries) and mount the two routes in `main`. | Remove the two mounts. | Yes: read-only |
| Frontend | Replace the two mock hooks with the API-backed hooks in `lib/overview.ts`; delete `lib/mock/overview-dashboard-and-admin-platform-figures.ts`; add the four fields of §3 #2–#3 to the types. | Restore the mock module and the two imports (git revert of the swap PR). | Yes |

Deploy order: backend first (new routes only, nothing calls them), then the frontend swap. The two are not breaking for each other.

## 7. Test mapping (for TestLead and Dev)

| SC | Level | What proves it |
|---|---|---|
| SC-1 … SC-8, SC-10, SC-13 … SC-19, SC-34 | Go unit, table-driven over `figures(rows, unpaid, today, venueName)` | No database: the rows are the Given of each SC; "today" is a parameter, so SC-10 runs with `2026-12-30` |
| SC-9, SC-11, SC-24 … SC-28, SC-33 | Go integration against `TEST_DATABASE_URL` | Two organizers' meetups, then each endpoint; a row updated by SQL and the call repeated (SC-11) |
| SC-30, SC-32 (API half) | Go integration | Organizer cookie → 403, no cookie → 401, `?member=` → 422 for an Admin |
| SC-12, SC-20 … SC-23, SC-29, SC-31, SC-32 (UI half), SC-35, SC-36 | Frontend tests and the running story | Already written against the data layer's shape; SC-36 mocks a rejected `fetch` and expects the zero figures and no error screen |
| SC-37 | Go test | The 1,000-meetup seed and a 1 s bound |
