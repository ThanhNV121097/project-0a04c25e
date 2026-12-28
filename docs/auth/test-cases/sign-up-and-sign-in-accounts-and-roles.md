# Test cases — Sign up and sign-in: accounts and roles

Module: `auth` · Story: `docs/auth/stories/sign-up-and-sign-in-accounts-and-roles.md` · SRS: `docs/auth/SRS.md` (AUTH-001 … AUTH-007)
Contract: `docs/architecture/services.md` §2.2, §2.3, §3.3–§3.7 (only endpoints the contract already defines)

Risk level: **high**. The story creates accounts, issues sessions, decides who may read bank details and who may open `/admin`. A wrong answer here is an authorization or privacy bug, so the denial and failure paths carry as much weight as the happy paths.

Conventions used below
- Seeded members (AUTH-003.4, `code/frontend/src/data/members.json`): Linh Nguyen = `linh.nguyen@example.com` (member `m-linh`, Organizer); An Pham = `an.pham@example.com` (member `m-an`, Organizer); Minh Tran = `admin@example.com` (member `m-minh`, Admin). Their password is the value of `SEED_DEMO_PASSWORD`, set by the tester in the run's environment to a value of at least 8 characters; it is written in the cases as `{{secret:SEED_DEMO_PASSWORD}}`.
- A new account uses `{{unique}}` in its email, e.g. `signup-{{unique}}@example.com`.
- The owner's Admin account for the start-up cases (AUTH-002 AC-2, SC-9) is `ops-admin@example.com` with password `{{secret:ADMIN_PASSWORD}}`, set in the environment before start-up.
- "Signed in as X" means the browser session was created through `/sign-in` in the same case, not by copying a cookie.
- Message texts the contract fixes are quoted exactly. Where the design's copy is not given in the SRS, the case asserts the part the requirement names (for example "taken", or the limit).

## Coverage map

| Criterion | Cases |
|---|---|
| SC-1 | AUTH-001-01 |
| SC-2 | AUTH-001-02, AUTH-001-03 |
| SC-3 | AUTH-001-04 |
| SC-4 | AUTH-001-05 |
| SC-5 | AUTH-001-06, AUTH-001-07 |
| SC-6 | AUTH-001-08, AUTH-001-09 |
| SC-7 | AUTH-001-10, AUTH-001-11 |
| SC-8 | AUTH-002-01, AUTH-002-02 |
| SC-9 | AUTH-002-03 |
| SC-10 | AUTH-002-04 |
| SC-11 | AUTH-002-05 |
| SC-12 | AUTH-002-06 |
| SC-13 | AUTH-002-07, AUTH-002-08 |
| SC-14 | AUTH-002-09 |
| SC-15 | AUTH-002-10 |
| SC-16 | AUTH-002-11, AUTH-002-12, AUTH-002-13 |
| SC-17 | AUTH-003-01 |
| SC-18 | AUTH-003-02 |
| SC-19 | AUTH-003-03 |
| SC-20 | AUTH-003-04 |
| SC-21 | AUTH-003-05, AUTH-003-06 |
| SC-22 | AUTH-003-07 |
| SC-23 | AUTH-003-08 |
| SC-24 | AUTH-003-09 |
| SC-25 | AUTH-003-10 |
| SC-26 | AUTH-003-11, AUTH-003-12 |
| SC-27 | AUTH-004-01 |
| SC-28 | AUTH-004-02 |
| SC-29 | AUTH-004-03 |
| SC-30 | AUTH-004-04, AUTH-004-05 |
| SC-31 | AUTH-005-01 |
| SC-32 | AUTH-005-02 |
| SC-33 | AUTH-006-01 |
| SC-34 | AUTH-006-02 |
| SC-35 | AUTH-006-03 |
| SC-36 | AUTH-006-04 |
| SC-37 | AUTH-007-01 |
| SC-38 | AUTH-007-02 |
| SC-39 | AUTH-007-03 |
| SC-40 | AUTH-007-04 |

Contract cases (no SC number; the contract is a source of criteria): CONTRACT-01 … CONTRACT-08.

## Sign-up (AUTH-001)

**Scenario**: AUTH-001-01 — Sign-up page shows its title, fields, hint, button and sign-in link
**Given**: A visitor is signed out and `/sign-up` is open.
**When**: The page renders.
**Then**: The visible text of the page contains "Create your account", "Your name", "Email", "Password", "At least 8 characters.", "Create account", and "Already have an account?" followed by a link "Sign in" whose target is `/sign-in`.
Traces: SC-1 (AUTH-001 AC-1)
Check: render_url

**Scenario**: AUTH-001-02 — Valid sign-up signs the person in as Organizer and opens `/`
**Given**: A visitor is signed out, on `/sign-up`; the email `signup-{{unique}}@example.com` has no account.
**When**: The visitor types "Test {{unique}}" into "Your name", the email into "Email", "password123" into "Password", and presses "Create account".
**Then**: The browser lands on `/`; the top bar shows "Test {{unique}}" and "Organizer".
Traces: SC-2 (AUTH-001 AC-2)
Check: interact_page

**Scenario**: AUTH-001-03 — Sign-up answers 201 with the Organizer's own record and a session cookie
**Given**: The email `api-signup-{{unique}}@example.com` has no account.
**When**: `POST /v1/accounts` is sent with `{"name":"Api {{unique}}","email":"api-signup-{{unique}}@example.com","password":"password123"}` and `Content-Type: application/json`.
**Then**: The status is 201; the body is the `Self` shape with `name` "Api {{unique}}", `role` "organizer", `reminder_channel` "email", and an `id`; the response has a `Set-Cookie` for `chot_session`; `Location` is `/v1/members/{id}`.
Traces: SC-2 (AUTH-001 AC-2), contract (POST /v1/accounts §3.3)
Check: fetch_url

**Scenario**: AUTH-001-04 — Sign-up creates a members record with email as reminder channel and stores a hash, not the password
**Given**: AUTH-001-03 has run and created the account "Api {{unique}}"; the test signs in as an Admin (`ops-admin@example.com`) to read the record.
**When**: `GET /v1/members?q=api-signup-{{unique}}` is sent with the Admin session, then `POST /v1/sessions` is sent for `api-signup-{{unique}}@example.com` with `password123`.
**Then**: The list `total` is 1 and its one item has `name` "Api {{unique}}", `email` "api-signup-{{unique}}@example.com" (private field visible to the Admin), `reminder_channel` "email"; the sign-in answers 200, which only a stored hash of "password123" can satisfy; no response body contains the string "password123" or a field named `password` or `password_hash`.
Traces: SC-3 (AUTH-001 AC-3)
Check: fetch_url

**Scenario**: AUTH-001-05 — "Sign in" on `/sign-up` opens `/sign-in`
**Given**: A visitor is signed out and `/sign-up` is open.
**When**: The visitor presses the link "Sign in".
**Then**: The browser is on `/sign-in`; the page shows the title "Sign in".
Traces: SC-4 (AUTH-001 AC-4)
Check: interact_page

**Scenario**: AUTH-001-06 — Sign-up with a registered email is refused with a "taken" message and no second account is made
**Given**: The seeded account `linh.nguyen@example.com` exists; the visitor is on `/sign-up`.
**When**: The visitor types "Someone Else" into "Your name", "linh.nguyen@example.com" into "Email", "password123" into "Password", and presses "Create account".
**Then**: The page stays on `/sign-up`; an alert shows a message containing the word "taken"; the top bar does not show a signed-in name; the Admin's member list (`GET /v1/members?q=linh.nguyen`) still has `total` 1.
Traces: SC-5 (AUTH-001 failure)
Check: interact_page

**Scenario**: AUTH-001-07 — Sign-up API answers 409 EMAIL_TAKEN for a registered email
**Given**: The seeded account `linh.nguyen@example.com` exists.
**When**: `POST /v1/accounts` is sent with `{"name":"Someone Else","email":"LINH.NGUYEN@example.com","password":"password123"}`.
**Then**: The status is 409; `error.code` is `CONFLICT`; `error.details[0].code` is `EMAIL_TAKEN` (the comparison is case-insensitive); no `Set-Cookie` is returned.
Traces: SC-5 (AUTH-001 failure), contract (POST /v1/accounts §3.3, 409)
Check: fetch_url

**Scenario**: AUTH-001-08 — Browser blocks a malformed email, an empty name and a short password, focusing the first invalid field
**Given**: The visitor is on `/sign-up`.
**When**: (a) The visitor types "not-an-email" into "Email", the name and a 8-character password "password" are filled, and presses "Create account"; (b) the same with the name left empty and a valid email; (c) the same with "Password" set to "short7x" (7 characters) and valid other values.
**Then**: In each of (a), (b), (c) the page stays on `/sign-up` with no request accepted and no account created (the members list `total` is unchanged); the focused element is the first field that is invalid (the Email field in (a), "Your name" in (b), "Password" in (c)).
Traces: SC-6 (AUTH-001 failure)
Check: interact_page

**Scenario**: AUTH-001-09 — Sign-up API rejects a malformed email, an empty name and a 7-character password with 422 and names each field
**Given**: No account exists for the emails used.
**When**: `POST /v1/accounts` is sent three times with, in turn: `{"name":"A","email":"not-an-email","password":"password123"}`; `{"name":"","email":"ok-{{unique}}@example.com","password":"password123"}`; `{"name":"A","email":"ok2-{{unique}}@example.com","password":"short7x"}`.
**Then**: Each answers 422 `VALIDATION_FAILED`; `details` names `email` with `INVALID_FORMAT`, then `name` with `REQUIRED`, then `password` with `TOO_SHORT`; no member is created by any of the three.
Traces: SC-6 (AUTH-001 failure), contract (POST /v1/accounts §3.3, 422)
Check: fetch_url

**Scenario**: AUTH-001-10 — A name of 80 characters and an email of 120 characters are accepted
**Given**: The email `{{unique}}` padded to exactly 120 characters, ending in "@example.com", has no account; the name is 80 characters.
**When**: `POST /v1/accounts` is sent with that name, that email and `password123`.
**Then**: The status is 201 and the returned `name` is the 80-character name, `email` the 120-character address.
Traces: SC-7 (AUTH-001 boundary)
Check: fetch_url

**Scenario**: AUTH-001-11 — A name of 81 characters or an email of 121 characters is refused with a message naming the limit
**Given**: No account exists for the emails used.
**When**: `POST /v1/accounts` is sent (a) with a name of 81 characters; (b) with an email of 121 characters ending in "@example.com".
**Then**: (a) answers 422 with `details` `{field: "name", code: "TOO_LONG"}`; (b) answers 422 with `details` `{field: "email", code: "TOO_LONG"}`; each `message` names the limit, containing "80" for the name and "120" for the email; no member is created.
Traces: SC-7 (AUTH-001 boundary), contract (POST /v1/accounts §3.3, 422)
Check: fetch_url

## Sign-in and sign-out (AUTH-002)

**Scenario**: AUTH-002-01 — Organizer sign-in sets an httpOnly, SameSite=Lax cookie and no Secure flag over plain http
**Given**: The seed has run with `SEED_DEMO_PASSWORD` set; the request is plain http (no `X-Forwarded-Proto` header).
**When**: `POST /v1/sessions` is sent with `{"email":"linh.nguyen@example.com","password":"{{secret:SEED_DEMO_PASSWORD}}"}`.
**Then**: The status is 200; the body is `{"member": Self}` with `role` "organizer" and `name` "Linh Nguyen"; the `Set-Cookie` header names `chot_session`, contains `HttpOnly`, `SameSite=Lax`, `Path=/`, and does not contain `Secure`.
Traces: SC-8 (AUTH-002 AC-1)
Check: fetch_url

**Scenario**: AUTH-002-02 — Organizer sign-in in the browser opens `/` with the "Overview" title
**Given**: The seed has run with `SEED_DEMO_PASSWORD` set; the visitor is signed out on `/sign-in`.
**When**: The visitor types "linh.nguyen@example.com" into "Email", the seed password into "Password", and presses "Sign in".
**Then**: The browser lands on `/`; the page shows the title "Overview".
Traces: SC-8 (AUTH-002 AC-1)
Check: interact_page

**Scenario**: AUTH-002-03 — Admin sign-in opens `/admin`
**Given**: The start-up of the backend ran with `ADMIN_EMAIL=ops-admin@example.com` and `ADMIN_PASSWORD={{secret:ADMIN_PASSWORD}}`; the visitor is signed out on `/sign-in`.
**When**: The visitor types "ops-admin@example.com" into "Email", the admin password into "Password", and presses "Sign in".
**Then**: The browser lands on `/admin`; the page does not show "Admins only".
Traces: SC-9 (AUTH-002 AC-2)
Check: interact_page

**Scenario**: AUTH-002-04 — Wrong password shows one neutral error and no session is created
**Given**: The seed has run; the visitor is signed out on `/sign-in`.
**When**: The visitor types "linh.nguyen@example.com" into "Email", "wrong-password-1" into "Password", and presses "Sign in".
**Then**: The page stays on `/sign-in`; exactly one error is shown with the text "The email or password is not right."; the error names neither the email nor the password field; the top bar shows no name; `GET /v1/sessions/current` afterwards answers 401.
Traces: SC-10 (AUTH-002 AC-3)
Check: interact_page

**Scenario**: AUTH-002-05 — Unknown email shows exactly the same error text as a wrong password
**Given**: No account exists for "nobody-{{unique}}@example.com"; the visitor is signed out on `/sign-in`.
**When**: The visitor types that email into "Email", "wrong-password-1" into "Password", and presses "Sign in"; then `POST /v1/sessions` is sent with the same unknown email and the same password, and with `linh.nguyen@example.com` and the same wrong password.
**Then**: The page error text is exactly "The email or password is not right."; the API answers 401 `UNAUTHENTICATED` for the unknown email and for the wrong password with the same `error.message` text; no session cookie is set in either answer.
Traces: SC-11 (AUTH-002 AC-4), contract (POST /v1/sessions §3.4, 401)
Check: interact_page

**Scenario**: AUTH-002-06 — The 11th wrong sign-in from one caller within a minute is answered 429
**Given**: The sign-in limiter is fresh (the backend was restarted); the caller uses one address for all requests.
**When**: `POST /v1/sessions` is sent 11 times in under one minute with `{"email":"linh.nguyen@example.com","password":"wrong-password-1"}`.
**Then**: Attempts 1 to 10 answer 401 `UNAUTHENTICATED`; attempt 11 answers 429 `RATE_LIMITED` with a `Retry-After` header in seconds and a message that tells the person to wait.
Traces: SC-12 (AUTH-002 AC-5), contract (POST /v1/sessions §3.4, 429)
Check: fetch_url

**Scenario**: AUTH-002-07 — Sign-out from the top bar clears the session and opens `/sign-in`
**Given**: Linh Nguyen is signed in through `/sign-in` and the top bar is shown.
**When**: The visitor presses the sign-out icon in the top bar.
**Then**: The browser is on `/sign-in`; the page shows the title "Sign in".
Traces: SC-13 (AUTH-002 AC-6)
Check: interact_page

**Scenario**: AUTH-002-08 — Sign-out from the Account page ends the session; the session endpoint then answers 401
**Given**: Linh Nguyen is signed in and `/account` is open.
**When**: The visitor presses "Sign out" on the Account page; then `GET /v1/sessions/current` is sent with the same browser cookie.
**Then**: The browser is on `/sign-in`; the cookie `chot_session` is cleared (`Max-Age=0` on the clearing response); the `GET` answers 401 `UNAUTHENTICATED`.
Traces: SC-13 (AUTH-002 AC-6), contract (DELETE /v1/sessions/current §3.6)
Check: interact_page

**Scenario**: AUTH-002-09 — Sign-in page shows the sign-up line and the invite-link line, with no sample-build text
**Given**: A visitor is signed out and `/sign-in` is open.
**When**: The page renders.
**Then**: The visible text contains "No account yet?" with a link "Sign up" to `/sign-up`, and the line "Joining a friend's meetup? Open the invite link you were sent. You do not need an account."; the visible text does not contain "Sign in as" or "sample build".
Traces: SC-14 (AUTH-002 AC-7)
Check: render_url

**Scenario**: AUTH-002-10 — The current-session endpoint answers the signed-in person's fields and 401 otherwise
**Given**: (a) Linh Nguyen has a session from `POST /v1/sessions`; (b) no cookie is sent.
**When**: `GET /v1/sessions/current` is sent in (a) and in (b).
**Then**: (a) status 200 with `{"member": {id, name, email, role, avatar, reminder_channel}}`, `id` "m-linh", `name` "Linh Nguyen", `role` "organizer"; (b) status 401 `UNAUTHENTICATED`.
Traces: SC-15 (AUTH-002 behaviour 6), contract (GET /v1/sessions/current §3.5)
Check: fetch_url

**Scenario**: AUTH-002-11 — Sign-in while the database refuses connections shows a generic error and signs nobody in
**Given**: The backend is up; `set_db_available` takes the database away; the visitor is signed out on `/sign-in`.
**When**: The visitor types "linh.nguyen@example.com" and the seed password, and presses "Sign in".
**Then**: The page stays on `/sign-in`; a generic error is shown that contains no SQL, host name or stack text; the API answers 503 `UNAVAILABLE`; no session cookie is set. After `set_db_available` restores the database, `GET /v1/sessions/current` answers 401.
Traces: SC-16 (AUTH-002 failure)
Check: interact_page

**Scenario**: AUTH-002-12 — Sign-up while the database refuses connections shows a generic error and leaves no partial account
**Given**: The backend is up; `set_db_available` takes the database away; the visitor is on `/sign-up`.
**When**: The visitor fills "Test {{unique}}", "partial-{{unique}}@example.com" and "password123", and presses "Create account".
**Then**: The page stays on `/sign-up`; a generic error is shown without SQL or host text; the API answers 503 `UNAVAILABLE`; no cookie is set. After the database is restored, `GET /v1/members?q=partial-{{unique}}` answers `total` 0.
Traces: SC-16 (AUTH-002 failure)
Check: interact_page

**Scenario**: AUTH-002-13 — A failed query during sign-in answers 500 INTERNAL, not 503, and signs nobody in
**Given**: The `sessions` table is renamed by `set_db_state` (the database itself is reachable); the seed has run.
**When**: `POST /v1/sessions` is sent with the seeded Organizer's credentials.
**Then**: The status is 500; `error.code` is `INTERNAL`; the body carries no SQL text or table name; no `Set-Cookie` is returned. The table is renamed back by `set_db_state` afterwards.
Traces: SC-16 (AUTH-002 failure), contract (§2.3: a failed query is 500 INTERNAL)
Check: fetch_url

## Roles and gating (AUTH-003)

**Scenario**: AUTH-003-01 — Signed-out visitors opening each auth page are sent to `/sign-in`
**Given**: The visitor is signed out with no cookie.
**When**: The browser opens, in turn, `/meetups`, `/survey`, `/drinks`, `/bill`, `/habits`, `/account`, `/admin`.
**Then**: After each, the browser is on `/sign-in` and shows the title "Sign in".
Traces: SC-17 (AUTH-003 AC-1)
Check: interact_page

**Scenario**: AUTH-003-02 — The invite page opens for a signed-out visitor
**Given**: The visitor is signed out; the meetup with invite code `yec-1230` exists in the seed.
**When**: The browser opens `/join/yec-1230`.
**Then**: The URL remains `/join/yec-1230`; the page does not show the title "Sign in" and shows the invite page's own heading for that meetup.
Traces: SC-18 (AUTH-003 AC-2)
Check: render_url

**Scenario**: AUTH-003-03 — An Organizer opening `/admin` sees "Admins only" and no figures or table links
**Given**: Linh Nguyen is signed in as Organizer.
**When**: The browser opens `/admin`.
**Then**: The page shows the title "Admins only" and the line "This area is for admins. Sign in with an admin account to see the platform figures."; the page contains no figure cards and no link whose target starts with `/admin/data`.
Traces: SC-19 (AUTH-003 AC-3)
Check: interact_page

**Scenario**: AUTH-003-04 — An Organizer calling an Admin-only endpoint is refused with 403
**Given**: Linh Nguyen has an Organizer session.
**When**: `GET /v1/meetups?scope=all` is sent with her cookie; and `PUT /v1/venues/{any-existing-id}` is sent with `{"name":"x"}`.
**Then**: Both answer 403 `PERMISSION_DENIED`; the `scope=all` list returns no records.
Traces: SC-20 (AUTH-003 AC-4), contract (§3.7 scope rule, 403)
Check: fetch_url

**Scenario**: AUTH-003-05 — Sign-up with a role field in the body is refused with 400 and creates no account
**Given**: The email `role-try-{{unique}}@example.com` has no account.
**When**: `POST /v1/accounts` is sent with `{"name":"Role Try","email":"role-try-{{unique}}@example.com","password":"password123","role":"admin"}`.
**Then**: The status is 400 `MALFORMED_REQUEST`; `details[0]` is `{field: "role", code: "UNKNOWN_FIELD"}`; no member exists with that email; no session is created.
Traces: SC-21 (AUTH-003 AC-5), contract (§2.5: an undefined request field is 400)
Check: fetch_url

**Scenario**: AUTH-003-06 — A new sign-up's role is Organizer
**Given**: The email `role-org-{{unique}}@example.com` has no account.
**When**: `POST /v1/accounts` is sent with a valid name, that email and `password123`; the returned session is then used for `GET /v1/sessions/current`.
**Then**: The 201 body has `role` "organizer"; the `GET` answers `role` "organizer".
Traces: SC-21 (AUTH-003 AC-5)
Check: fetch_url

**Scenario**: AUTH-003-07 — The top bar shows Linh Nguyen's name, "Organizer" and avatar
**Given**: Linh Nguyen is signed in as Organizer; her seeded avatar is `/images/avatar-linh.webp`.
**When**: The browser opens `/`.
**Then**: The top bar shows the text "Linh Nguyen" and "Organizer"; the top bar contains an image whose `src` ends in `avatar-linh.webp` and whose loaded size is greater than 0.
Traces: SC-22 (AUTH-003 AC-6)
Check: interact_page

**Scenario**: AUTH-003-08 — Linh Nguyen's seeded email and the seed password sign her in as Organizer
**Given**: The seed has run with `SEED_DEMO_PASSWORD` set.
**When**: The visitor signs in at `/sign-in` with "linh.nguyen@example.com" and the seed password.
**Then**: The browser lands on `/`; the top bar shows "Linh Nguyen" and "Organizer".
Traces: SC-23 (AUTH-003 AC-7)
Check: interact_page

**Scenario**: AUTH-003-09 — The seeded Admin Minh Tran signs in and `/admin` opens
**Given**: The seed has run; `members.json` gives Minh Tran the email `admin@example.com` and role Admin.
**When**: The visitor signs in at `/sign-in` with "admin@example.com" and the seed password.
**Then**: The browser lands on `/admin`; the page does not show "Admins only"; the top bar shows "Minh Tran" and "Admin".
Traces: SC-24 (AUTH-003 AC-8)
Check: interact_page

**Scenario**: AUTH-003-10 — Seed without SEED_DEMO_PASSWORD leaves no member without a password
**Given**: A fresh database with no `seed_runs` row; the backend is started with `SEED_DEMO_PASSWORD` unset.
**When**: The backend starts and `GET /v1/members` is sent anonymously.
**Then**: The list answers with `total` 0 and `items` empty, so no seeded member exists without a password; the start-up does not write a `seed_runs` row (checked by a second start, which still runs the seed refusal path and answers the same `total` 0).
Traces: SC-25 (AUTH-003 AC-9)
Check: fetch_url

**Scenario**: AUTH-003-11 — Start-up with ADMIN_EMAIL and ADMIN_PASSWORD creates the Admin, who can sign in
**Given**: No account exists for `ops-admin@example.com`; `ADMIN_EMAIL=ops-admin@example.com` and `ADMIN_PASSWORD={{secret:ADMIN_PASSWORD}}` are set; the backend is started.
**When**: `POST /v1/sessions` is sent with those two values.
**Then**: The status is 200 and `member.role` is "admin"; `GET /v1/members?q=ops-admin` as that Admin lists one member.
Traces: SC-26 (AUTH-003 behaviour 4)
Check: fetch_url

**Scenario**: AUTH-003-12 — Start-up with a changed ADMIN_PASSWORD updates the Admin and the old password stops working
**Given**: AUTH-003-11 has run; the environment now sets `ADMIN_PASSWORD` to `{{secret:ADMIN_PASSWORD_2}}` (a different value of at least 8 characters); the backend is restarted.
**When**: `POST /v1/sessions` is sent with the old password, then with the new one.
**Then**: The old password answers 401 `UNAUTHENTICATED`; the new one answers 200 with `member.role` "admin"; the member count for `ops-admin@example.com` is still 1.
Traces: SC-26 (AUTH-003 behaviour 4)
Check: fetch_url

## Account page (AUTH-004 … AUTH-007)

**Scenario**: AUTH-004-01 — Account page shows its title, Sign out button, and the Profile card
**Given**: Linh Nguyen is signed in as Organizer.
**When**: The browser opens `/account`.
**Then**: The page shows the title "Account", a button "Sign out", and a card titled "Profile" that shows the email "linh.nguyen@example.com", the role "Organizer", a field labelled "Name" and a button "Save profile"; the top bar shows "Linh Nguyen".
Traces: SC-27 (AUTH-004 AC-1)
Check: render_url

**Scenario**: AUTH-004-02 — Renaming to "Linh N." saves and the top bar follows
**Given**: Linh Nguyen is signed in and `/account` is open with the name "Linh Nguyen".
**When**: The visitor replaces the "Name" field with "Linh N." and presses "Save profile".
**Then**: The page shows "Profile saved."; the top bar shows "Linh N."; `GET /v1/members/m-linh` as Linh answers `name` "Linh N.". Afterwards the visitor restores "Linh Nguyen" through the same page.
Traces: SC-28 (AUTH-004 AC-2)
Check: interact_page

**Scenario**: AUTH-004-03 — An emptied Name is blocked by the browser and nothing is saved
**Given**: Linh Nguyen is signed in and `/account` is open with the name "Linh Nguyen".
**When**: The visitor clears the "Name" field and presses "Save profile".
**Then**: The browser blocks the submit (the field reports it is invalid); the "Name" field has focus; "Profile saved." is not shown; the top bar still shows "Linh Nguyen"; `GET /v1/members/m-linh` still answers `name` "Linh Nguyen".
Traces: SC-29 (AUTH-004 AC-3)
Check: interact_page

**Scenario**: AUTH-004-04 — An Organizer writing another Organizer's member record gets 403 and the record is unchanged
**Given**: Linh Nguyen (Organizer A) is signed in; An Pham (`m-an`, Organizer B) has the name "An Pham".
**When**: `PUT /v1/members/m-an` is sent with Linh's cookie and `{"name":"Changed By Linh"}`; then `GET /v1/members/m-an` is sent anonymously.
**Then**: The `PUT` answers 403 `PERMISSION_DENIED`; the `GET` answers `name` "An Pham".
Traces: SC-30 (AUTH-004 AC-4), contract (§3.7 members write rule)
Check: fetch_url

**Scenario**: AUTH-004-05 — A member writing their own record may change name, reminder channel and bank fields but not email or role
**Given**: Linh Nguyen is signed in.
**When**: `PUT /v1/members/m-linh` is sent with `{"email":"changed@example.com"}`; then with `{"role":"admin"}`; then with `{"name":"Linh Nguyen"}`.
**Then**: The first answers 403 `PERMISSION_DENIED` and names the field `email` in its message or `details`; the second answers 422 `VALIDATION_FAILED` with `details[0]` `{field: "role", code: "UNKNOWN_FIELD"}`; the third answers 200. After the three requests `GET /v1/sessions/current` still answers `role` "organizer" and the email is unchanged.
Traces: SC-30 (AUTH-004 AC-4 and the own-profile rule), contract (§3.7 members write rule, §2.5)
Check: fetch_url

**Scenario**: AUTH-005-01 — A new account's Reminders card shows Email checked and the reminder line
**Given**: A new account `remind-{{unique}}@example.com` was created through `/sign-up` and is signed in.
**When**: The browser opens `/account`.
**Then**: The card shows the line "Reminders are scheduled one day and one hour before each meetup you are going to. Choose where."; the radio "Email" has `aria-checked="true"`; the radio "Zalo" has `aria-checked="false"`.
Traces: SC-31 (AUTH-005 AC-1)
Check: interact_page

**Scenario**: AUTH-005-02 — Choosing Zalo saves at once and stays after a reload
**Given**: Linh Nguyen is signed in and `/account` is open; her channel is "zalo" in the seed.
**When**: The visitor presses the radio "Email", then presses the radio "Zalo", then reloads the page.
**Then**: After the reload the radio "Zalo" has `aria-checked="true"` and "Email" has `aria-checked="false"`; `GET /v1/members/m-linh` answers `reminder_channel` "zalo". Afterwards the visitor leaves it as "zalo" (the seed value).
Traces: SC-32 (AUTH-005 AC-2), contract (§3.7 members write rule)
Check: interact_page

**Scenario**: AUTH-006-01 — With no bank chosen, Save bank details is disabled and the card text is shown
**Given**: A new account `bank-{{unique}}@example.com` is signed in; no bank has been chosen.
**When**: The browser opens `/account`.
**Then**: The card titled "Bank details for transfers" shows the line "Add them once. When you pay the venue, friends see a transfer QR that goes to this account."; the button "Save bank details" is disabled.
Traces: SC-33 (AUTH-006 AC-1)
Check: interact_page

**Scenario**: AUTH-006-02 — Saving a bank and the number 0123456789 shows the saved message and defaults the holder to the name
**Given**: Linh Nguyen is signed in and `/account` is open.
**When**: The visitor chooses the first bank in the "Choose a bank" list, types "0123456789" into "Account number", waits for the "Account holder" field, and presses "Save bank details".
**Then**: The "Account holder" field has the value "Linh Nguyen"; the page shows "Saved. The transfer QR now points at this account."; `GET /v1/members/m-linh` as Linh answers `account_no` "0123456789" and a non-null `bank_bin`. Afterwards the visitor leaves the bank details as saved.
Traces: SC-34 (AUTH-006 AC-2)
Check: interact_page

**Scenario**: AUTH-006-03 — The account number accepts digits only and stops at 19
**Given**: `/account` is open with a bank chosen.
**When**: The visitor types "12a34" into "Account number"; then clears the field and types 20 digits "12345678901234567890".
**Then**: After the first entry the field's value is "1234"; after the second the field's value has 19 characters, "1234567890123456789".
Traces: SC-35 (AUTH-006 AC-3)
Check: interact_page

**Scenario**: AUTH-006-04 — The privacy note is shown under the bank form
**Given**: Linh Nguyen is signed in.
**When**: The browser opens `/account`.
**Then**: The visible text contains "Only people who owe you money for a meetup you paid for can see these."; the card titled "Bank details for transfers" contains the form labelled "Bank details".
Traces: SC-36 (AUTH-006 AC-4)
Check: render_url

**Scenario**: AUTH-007-01 — Another Organizer reading Linh's member record gets no private fields
**Given**: Linh Nguyen has saved bank details (AUTH-006-02); An Pham is signed in as Organizer.
**When**: `GET /v1/members/m-linh` is sent with An Pham's cookie.
**Then**: The status is 200; the body has `name` "Linh Nguyen" and no key `account_no`, `account_name`, `bank_bin` or `email`.
Traces: SC-37 (AUTH-007 AC-1)
Check: fetch_url

**Scenario**: AUTH-007-02 — Linh reading her own member record gets every field
**Given**: Linh Nguyen is signed in and has saved bank details.
**When**: `GET /v1/members/m-linh` is sent with her cookie.
**Then**: The status is 200; the body has `email` "linh.nguyen@example.com", `bank_bin`, `account_no` "0123456789" and `account_name`.
Traces: SC-38 (AUTH-007 AC-2)
Check: fetch_url

**Scenario**: AUTH-007-03 — An Admin reading Linh's member record gets every field
**Given**: Minh Tran (Admin) is signed in; Linh has saved bank details.
**When**: `GET /v1/members/m-linh` is sent with the Admin's cookie.
**Then**: The status is 200; the body has `email`, `bank_bin`, `account_no` and `account_name` with the same values Linh sees.
Traces: SC-39 (AUTH-007 AC-3)
Check: fetch_url

**Scenario**: AUTH-007-04 — The Account page shows the roles card and the three house rules
**Given**: Linh Nguyen is signed in.
**When**: The browser opens `/account`.
**Then**: The page shows a card "Who can do what" with a Guest line reading "No account needed" and an Organizer line reading "Has an account"; a card "House rules" lists exactly three rules under it.
Traces: SC-40 (AUTH-007 AC-4)
Check: interact_page

## Contract cases (the endpoints the contract already defines)

**Scenario**: CONTRACT-01 — A body-taking route without a JSON Content-Type is refused with 400
**Given**: No session.
**When**: `POST /v1/accounts` is sent with `Content-Type: text/plain` and the valid sign-up body.
**Then**: The status is 400; `error.code` is `MALFORMED_REQUEST`; no member is created.
Traces: contract (§2.1, §2.3 MALFORMED_REQUEST)
Check: fetch_url

**Scenario**: CONTRACT-02 — An undefined field on sign-in is refused with 400, not ignored
**Given**: The seed has run.
**When**: `POST /v1/sessions` is sent with `{"email":"linh.nguyen@example.com","password":"{{secret:SEED_DEMO_PASSWORD}}","remember":true}`.
**Then**: The status is 400 `MALFORMED_REQUEST`; `details[0]` is `{field: "remember", code: "UNKNOWN_FIELD"}`; no `Set-Cookie` is returned.
Traces: contract (§2.5: an undefined request field is 400)
Check: fetch_url

**Scenario**: CONTRACT-03 — Sign-out without a session still answers 204
**Given**: The visitor has no cookie.
**When**: `DELETE /v1/sessions/current` is sent.
**Then**: The status is 204 with no body; a second send answers 204 again.
Traces: contract (DELETE /v1/sessions/current §3.6, idempotent)
Check: fetch_url

**Scenario**: CONTRACT-04 — Sign-in with a blank password is refused with 422 naming the field
**Given**: The seed has run.
**When**: `POST /v1/sessions` is sent with `{"email":"linh.nguyen@example.com","password":""}`.
**Then**: The status is 422 `VALIDATION_FAILED`; `details[0]` is `{field: "password", code: "REQUIRED"}`; no session is created.
Traces: contract (POST /v1/sessions §3.4, 422)
Check: fetch_url

**Scenario**: CONTRACT-05 — Sign-up with a password of 73 bytes is refused with 422 TOO_LONG
**Given**: No account exists for the email used.
**When**: `POST /v1/accounts` is sent with a password of 73 ASCII characters.
**Then**: The status is 422; `details[0]` is `{field: "password", code: "TOO_LONG"}`; no member is created.
Traces: contract (POST /v1/accounts §3.3, 422: password over 72)
Check: fetch_url

**Scenario**: CONTRACT-06 — Sign-up with an email that differs only by case is refused as taken
**Given**: The seeded account `linh.nguyen@example.com` exists.
**When**: `POST /v1/accounts` is sent with the email `Linh.Nguyen@EXAMPLE.com`.
**Then**: The status is 409; `details[0].code` is `EMAIL_TAKEN`.
Traces: contract (POST /v1/accounts §3.3, email unique case-insensitively), SC-5 (AUTH-001 failure)
Check: fetch_url

**Scenario**: CONTRACT-07 — The current-session endpoint ignores a forged role or member id in the cookie-less request
**Given**: The visitor has no cookie and sends the headers `X-Member-Id: m-minh` and `X-Role: admin`.
**When**: `GET /v1/sessions/current` is sent.
**Then**: The status is 401 `UNAUTHENTICATED`; the body carries no member.
Traces: contract (§2.2: a client-sent role or member id never decides authorization)
Check: fetch_url

**Scenario**: CONTRACT-08 — Sign-in is refused for an Admin-only endpoint from an Organizer's session with a forged admin cookie
**Given**: Linh Nguyen has an Organizer session cookie.
**When**: `POST /v1/uploads` is sent with that cookie and a valid image in field `file`.
**Then**: The status is 403 `PERMISSION_DENIED`; no file is stored.
Traces: contract (§3.2 uploads, Admin only; §2.2 roles)
Check: fetch_url

## Not checked here

- **The stored password value is a hash** (AUTH-001-04 covers it only through the observable result): the column `members.password_hash` is not readable over HTTP and no listed instrument runs a read-only SQL query. Covered indirectly: sign-in succeeds with the password, and no response contains it or a hash.
- **`Secure` cookie over https** (SRS AUTH-002 AC-1 "Secure when served over https"): the local run is plain http and no https endpoint exists in it. Only the plain-http half (no `Secure`) is checked in AUTH-002-01; the https half needs a TLS edge and is UNVERIFIED until one is available.
- **The seed's start-up error text** for an unset `SEED_DEMO_PASSWORD` (AUTH-003 AC-9 "stops with an error"): the message is written to the start-up log, and a log line is not an instrument in this pipeline. AUTH-003-10 checks the observable outcome: no member and no `seed_runs` row.
- **Password reset, email verification, social sign-in**: out of scope in the SRS, not built, no case.
- **The admin page content and the admin data tables**: `overview` and `data`.
- **The transfer QR built from the bank details**: `billing`.
- **Sign-up rate limit (10 per hour per address)**: the contract defines it, but no SC names it and it would take eleven sign-ups from one address in the round; not written here.

## Ambiguities found (raised for TL, not silently resolved)

1. **Undefined body field on sign-up.** The contract's typed-endpoint rule (§2.5) makes `role` in `POST /v1/accounts` a 400 `MALFORMED_REQUEST`; the generic collection rule makes an undefined field on `PUT /v1/members/{id}` a 422 `VALIDATION_FAILED` (AUTH-004-05 follows that). Both are written as the contract states; TL should confirm the member write is generic.
2. **Admin-only field on a self write.** `email` on `PUT /v1/members/{id}` by the member themself: the contract says 403 naming the field (AUTH-004-05), while the story's text lists `email` as private, not as readable-only. Case follows the contract.
3. **Seed copy.** AUTH-003 AC-7 and AC-8 name the seeded emails; the seed file gives Minh Tran `admin@example.com`. The cases use the seed file's values.
4. **Session lifetime.** The story says 30 days; the contract says 30 days from sign-in. No case, since no criterion asks for the expiry; flagged only.

## Count

- Story criteria SC-1 … SC-40: 40 of 40 covered (see the coverage map above).
- Scenarios written: 57 (48 from AUTH-001 … AUTH-007, 8 contract cases, 1 extra for AUTH-002-05 and AUTH-002-06 each); every scenario carries a `Traces:` line and a `Check:` line.
- Checks used: `fetch_url`, `render_url`, `interact_page`. No `measure_styles` case: every visual fact in the criteria is a text, a checked state or a disabled state, which `interact_page` and `render_url` read. No `manual` case.
