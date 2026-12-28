# Test cases — Invite page: guest survey answers, RSVP and reminder choice: responses

Module: `survey` · Story: `docs/survey/stories/invite-page-guest-survey-answers-rsvp-and-reminder.md` · SRS: `docs/survey/SRS.md` (SURV-001 … SURV-005, SURV-008)
Contract: `docs/architecture/services.md` §2.2–§2.6, §3.7, §3.10, §3.12, §3.13, §3.15
Risk level: **medium-high** — the page writes personal data (names, contacts), issues a private personal token and decides who may edit an answer. Every permission and failure path named in the story is covered.

## Fixtures and setup

The tester uses records that exist in the seed (`code/frontend/src/data/meetups.json`, `venues.json`) or creates the rest as named here. Names are as seeded.

| Name | Source | State |
|---|---|---|
| `tet-tea` | seed `m-15` "Pre-Tết tea" | surveying, 4 proposed slots (`2027-01-09T15:00`, `2027-01-09T19:00`, `2027-01-10T10:00`, `2027-01-10T15:00`), venue options `v-sen-tea`, `v-nha-rang`, `v-hem-xanh`, no café locked, no responses |
| `yec-1230` | seed `m-14` "Year-end catch-up" | locked at `2026-12-30T15:00`, café `v-tra-chieu` = "Trà Chiều 27" (area "District 3"), orders not locked |
| `three-slots` | `set_db_state` inserts a meetup | surveying, organizer `m-linh`, 3 slots `2027-01-09T15:00`, `2027-01-09T19:00`, `2027-01-10T10:00`, no café locked, no responses |
| `new-year-0030` | `set_db_state` inserts a meetup | locked, organizer `m-linh`, `chosen_slot` `2027-01-01T00:30`, café `v-tra-chieu`, orders not locked |
| Going trio on `yec-1230` | `set_db_state` inserts three responses with `rsvp = going` | "An" (`reminder_channel` email), "Binh" (email), "Chi" (zalo); no other Going response on `yec-1230` |
| Guest A, Guest B | `set_db_state` inserts responses with a known token each (only its SHA-256 is stored) | on `tet-tea`; A has area "District 3", budget 50000, and `reminder_channel` null; B has no reminder contact |
| Organizer | the starting organizer account (`ORGANIZER_EMAIL` / `ORGANIZER_PASSWORD`, `{{secret:…}}`) | organizes `m-14`, `m-15` and the fixtures above |
| Member | `POST /v1/accounts` with `member-{{unique}}@example.com` | a signed-in account that organises nothing |

**Rate limit.** `POST /v1/responses` without a session is limited to 20 an hour per address, in memory. The tester restarts the backend before every case that sends a sessionless `POST /v1/responses`, so the count starts at zero for that case. Restarting does not remove the seed or the fixtures.

**Vocabulary.** The venue in the SRS example, "Cà phê Muối", is not in the seed; the seeded locked café is "Trà Chiều 27". The cases use the seeded name. The reminder day is written as the SRS writes it (`29/12/2026`).

Each case ends with a `Check:` line naming the instrument. A `fetch_url` case reads a response; a `render_url` case reads the visible text after scripts run; `measure_styles` reads a computed value; `interact_page` operates the page and reads the element back.

## Coverage map

| Criterion | Cases |
|---|---|
| SC-1 | 1, 2 |
| SC-2 | 3 |
| SC-3 | 4 |
| SC-4 | 5, 6 |
| SC-5 | 7, 8 |
| SC-6 | 9 |
| SC-7 | 10 |
| SC-8 | 11 |
| SC-9 | 12, 13 |
| SC-10 | 14, 15, 16 |
| SC-11 | 17, 18 |
| SC-12 | 19 |
| SC-13 | 20 |
| SC-14 | 21 |
| SC-15 | 22 |
| SC-16 | 23 |
| SC-17 | 24, 25, 26 |
| SC-18 | 27, 28 |
| SC-19 | 29 |
| SC-20 | 30 |
| SC-21 | 31 |
| SC-22 | 32 |
| SC-23 | 33 |
| SC-24 | 34 |
| SC-25 | 35 |
| SC-26 | 36 |
| SC-27 | 37, 38 |
| SC-28 | 39 |
| SC-29 | 40 |
| SC-30 | 41 |
| SC-31 | 42 |
| SC-32 | 43 |
| SC-33 | 44 |
| SC-34 | 45 |
| SC-35 | 46, 47 |
| SC-36 | 48 |
| SC-37 | 49 |
| SC-38 | 50, 51 |
| SC-39 | 52, 53 |

Contract rules not in the SC list (endpoints in §3.10, §3.12, §3.13, §3.15): cases 54–66.

## Cases

### Page shell and banner (SURV-001)

**Scenario**: Invite page opens with banner, steps and the answers form, no sidebar (SC-1)
**Given**: no session; the browser has no stored token; fixture `tet-tea` is surveying
**When**: the visitor opens `/join/tet-tea`
**Then**: the page shows the banner with "invited you", the heading "Pre-Tết tea", the card "Your steps" and the card "Your answers" with the name field "Your name" and the buttons "Going" and "Not going"
Traces: SC-1 (SURV-001 AC-1)
Check: render_url

**Scenario**: Invite page has no sidebar at 1440 px (SC-1)
**Given**: as in the previous case
**When**: `/join/tet-tea` renders at 1440×790
**Then**: no element matches `aside` on the page, and the body's first child is the public shell's main container (no `nav` with the sidebar links "Cuộc hẹn", "Khảo sát" is present)
Traces: SC-1 (SURV-001 AC-1)
Check: measure_styles

**Scenario**: Banner reads "Times to vote on: 3" for a meetup with three slots and none locked (SC-2)
**Given**: fixture `three-slots`, surveying, no café locked
**When**: the visitor opens `/join/three-slots`
**Then**: the banner reads "Times to vote on: 3"
Traces: SC-2 (SURV-001 AC-2)
Check: render_url

**Scenario**: Banner shows the locked day, time and café (SC-3)
**Given**: fixture `yec-1230`, locked at `2026-12-30T15:00`, café "Trà Chiều 27"
**When**: the visitor opens `/join/yec-1230`
**Then**: the banner shows "30 December 2026", "15:00" and "· Trà Chiều 27", and does not show "Times to vote on"
Traces: SC-3 (SURV-001 AC-3)
Check: render_url

**Scenario**: Steps read To do for a guest who has not answered (SC-4)
**Given**: fixture `tet-tea`; the visitor has no stored token
**When**: the visitor opens `/join/tet-tea`
**Then**: the "Your steps" card reads "Your answers" with "To do" and "Your drink" with "To do", and "Time and café" with "Open"
Traces: SC-4 (SURV-001 AC-4)
Check: render_url

**Scenario**: "Your answers" reads Done after the guest answers (SC-4)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor presses "Going", types "Tuan" in "Your name", presses "Send my answers"
**Then**: the "Your steps" card's "Your answers" row reads "Done" and "Your drink" still reads "To do"
Traces: SC-4 (SURV-001 AC-4)
Check: interact_page

**Scenario**: Unknown invite code shows the invalid-link state (SC-5)
**Given**: no meetup has the code `no-such-code`
**When**: the visitor opens `/join/no-such-code`
**Then**: the page shows "This invite link is not valid" and "Ask whoever invited you to send the link again.", and does not show "Your name" or "Send my answers"
Traces: SC-5 (SURV-001 AC-5)
Check: render_url

**Scenario**: Unknown and malformed codes answer 404 from the API (SC-5)
**Given**: no meetup has the code `no-such-code`; the encoded slash `yec%2F1230` is a malformed code
**When**: `GET /v1/invites/no-such-code`, then `GET /v1/invites/yec%2F1230`
**Then**: both answer `404` with `error.code` = `NOT_FOUND`
Traces: SC-5 (SURV-001 AC-5), contract (GET /v1/invites/{code})
Check: fetch_url

### Member identity (SURV-001)

**Scenario**: A signed-in member's answer is stored with their member id (SC-6)
**Given**: the member account signed in (cookie `chot_session` from `POST /v1/sessions`); the member organises no meetup; fixture `tet-tea`
**When**: `POST /v1/responses` with the session cookie, body `{"invite_code":"tet-tea","name":"Member One","rsvp":"going"}`
**Then**: `201`, the body's `member` equals the signed-in member's id, the body has no `personal_token`
Traces: SC-6 (SURV-001 AC-5, AC-6)
Check: fetch_url

### Survey form, RSVP and validation (SURV-002)

**Scenario**: A new guest sees only the name field, the two RSVP buttons and the choice line (SC-7)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor opens `/join/tet-tea`
**Then**: the page shows "Your name", "Going", "Not going" and "Choose Going or Not going to send your answers.", and does not show "Which area suits you?", "Budget for a drink" or "Favourite drinks"
Traces: SC-7 (SURV-002 AC-1)
Check: render_url

**Scenario**: Pressing "Going" reveals the survey fields (SC-8)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor presses "Going"
**Then**: the page shows "When are you free?" with one toggle per proposed slot (4), "Which area suits you?" with placeholder "For example District 3", "Budget for a drink" as a choice of 40.000 ₫, 50.000 ₫, 60.000 ₫ with 50.000 ₫ selected, "Favourite drinks" and "Allergies or things you avoid"; the "Going" button reads `aria-pressed="true"`
Traces: SC-8 (SURV-002 AC-2)
Check: interact_page

**Scenario**: Name, Going and "Send my answers" show the saved panel with the personal link (SC-9)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor types "Tuan" in "Your name", presses "Going", presses "Send my answers"
**Then**: the page shows "Your answers are saved", "Keep this link to change your answers later. Only you can edit them.", a personal link beginning `/join/tet-tea?me=`, and the button "Copy link"
Traces: SC-9 (SURV-002 AC-3)
Check: interact_page

**Scenario**: The create answer returns the personal token once, and the stored record keeps only its hash (SC-9)
**Given**: fixture `tet-tea`
**When**: `POST /v1/responses` with `{"invite_code":"tet-tea","name":"Tuan","rsvp":"going"}`
**Then**: `201`, header `Location: /v1/responses/<id>`, body has `personal_token` (≥ 128 bits, non-empty), `rsvp` = `going`; the body has no `token_hash` key
Traces: SC-9 (SURV-002 AC-3), contract (POST /v1/responses)
Check: fetch_url

**Scenario**: Name with no RSVP saves nothing and shows the choice line (SC-10)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor types "Tuan" in "Your name" and presses "Send my answers" without choosing Going or Not going
**Then**: the page shows "Choose Going or Not going to send your answers.", "Your answers are saved" is not shown, and no `POST /v1/responses` request is sent
Traces: SC-10 (SURV-002 AC-4)
Check: interact_page

**Scenario**: Empty name is refused by the browser and the name field takes focus (SC-10)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor presses "Going" and then "Send my answers" with the name field empty
**Then**: the browser refuses the submit, no `POST /v1/responses` is sent, and the focused element is the input labelled "Your name"
Traces: SC-10 (SURV-002 AC-4, failure: invalid input)
Check: interact_page

**Scenario**: The API refuses a missing or pending RSVP and an empty name (SC-10)
**Given**: fixture `tet-tea`
**When**: `POST /v1/responses` three times: (a) `{"invite_code":"tet-tea","name":"Tuan"}` without `rsvp`; (b) the same with `"rsvp":"pending"`; (c) `{"invite_code":"tet-tea","name":"","rsvp":"going"}`
**Then**: (a) `422` `VALIDATION_FAILED` with `details` containing `{field:"rsvp", code:"REQUIRED"}`; (b) `422` `VALIDATION_FAILED` with `{field:"rsvp", code:"NOT_ALLOWED_VALUE"}`; (c) `422` `VALIDATION_FAILED` with `{field:"name", code:"REQUIRED"}`; nothing is stored in any of the three
Traces: SC-10 (SURV-002 AC-4), contract (POST /v1/responses)
Check: fetch_url

**Scenario**: Choosing Not going after picking slots sends no free slots (SC-11)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor types "Tuan", presses "Going", presses the first slot toggle, presses "Not going", presses "Send my answers"
**Then**: the `POST /v1/responses` body has `"rsvp":"not_going"` and `"free_slots":[]`; the "Your answers are saved" panel shows
Traces: SC-11 (SURV-002 AC-5)
Check: interact_page

**Scenario**: The API refuses free slots sent with Not going (SC-11)
**Given**: fixture `tet-tea`
**When**: `POST /v1/responses` with `{"invite_code":"tet-tea","name":"Tuan","rsvp":"not_going","free_slots":["2027-01-09T15:00"]}`
**Then**: `422` `VALIDATION_FAILED` with `details` naming `free_slots`; nothing is stored
Traces: SC-11 (SURV-002 AC-5), contract (POST /v1/responses)
Check: fetch_url

**Scenario**: "Copy link" copies the personal link (SC-12)
**Given**: the visitor has just saved an answer on `tet-tea` (case "Name, Going and Send my answers")
**When**: the visitor presses "Copy link"
**Then**: the clipboard holds the personal link `/join/tet-tea?me=<token>` shown in the saved panel, identical to the link text. If the instrument cannot read the clipboard, the case is UNVERIFIED with that reason.
Traces: SC-12 (SURV-002 AC-6)
Check: interact_page

**Scenario**: Going on a locked meetup replaces the slot toggles with the locked sentence (SC-13)
**Given**: fixture `yec-1230`, locked
**When**: the visitor presses "Going"
**Then**: the page shows "The time is locked in, so there is nothing to vote on." and does not show "When are you free?" or any slot toggle
Traces: SC-13 (SURV-002 AC-7)
Check: interact_page

**Scenario**: The "You can change only your own answers and your own drink." line is shown in the default state (SC-14)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor opens `/join/tet-tea`
**Then**: the page shows "You can change only your own answers and your own drink."
Traces: SC-14 (SURV-002 AC-8)
Check: render_url

**Scenario**: A saved answer stores the budget and the area text (SC-15)
**Given**: fixture `tet-tea`
**When**: `POST /v1/responses` with `{"invite_code":"tet-tea","name":"Tuan","rsvp":"going","area":"District 3","budget":50000}` and then `GET /v1/invites/tet-tea` with the returned `X-Guest-Token`
**Then**: the POST answers `201`; the GET's `me.response.budget` is `50000` and `me.response.area` is `"District 3"`
Traces: SC-15 (SURV-002 AC-9), contract (GET /v1/invites/{code})
Check: fetch_url

**Scenario**: The 21st sessionless answer within an hour is rate limited (SC-16)
**Given**: the backend was restarted immediately before this case; no other sessionless `POST /v1/responses` was sent since
**When**: 21 sessionless `POST /v1/responses` with `{"invite_code":"tet-tea","name":"Rate <n>","rsvp":"going"}`, n = 1…21, from one address
**Then**: requests 1–20 answer `201`; request 21 answers `429` with `error.code` = `RATE_LIMITED` and a `Retry-After` header in seconds
Traces: SC-16 (SURV-002 AC-10)
Check: fetch_url

**Scenario**: The field limits are accepted at the maximum (SC-17)
**Given**: the backend was restarted immediately before this case; fixture `tet-tea`
**When**: `POST /v1/responses` with `name` of 80 characters, `area` of 60, `favourites` of 120, `allergies` of 120, `rsvp` `going`
**Then**: `201`; the GET of the response's token shows the four values stored unchanged
Traces: SC-17 (SURV-002 boundary)
Check: fetch_url

**Scenario**: One character past each field limit is refused, naming the field (SC-17)
**Given**: the backend was restarted immediately before this case; fixture `tet-tea`
**When**: four sessionless `POST /v1/responses`, each with one field one past its limit (`name` 81 characters; `area` 61; `favourites` 121; `allergies` 121), the rest valid
**Then**: each answers `422` `VALIDATION_FAILED` with `details` containing exactly the one field `TOO_LONG`; none is stored
Traces: SC-17 (SURV-002 boundary, failure: invalid input)
Check: fetch_url

**Scenario**: The inputs carry the field limits as maxlength (SC-17)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor opens `/join/tet-tea` and presses "Going"
**Then**: the input labelled "Your name" has `maxlength` 80, "Which area suits you?" has 60, "Favourite drinks" has 120, "Allergies or things you avoid" has 120
Traces: SC-17 (SURV-002 boundary)
Check: interact_page

### Come back and edit your own answer (SURV-003)

**Scenario**: The personal link reopens the form filled with the stored answer (SC-18)
**Given**: Guest A's token T_A (fixture: area "District 3", budget 50000, RSVP Going) on `tet-tea`; the browser has no stored token
**When**: the visitor opens `/join/tet-tea?me=<T_A>`
**Then**: the field "Which area suits you?" holds "District 3", "Going" reads `aria-pressed="true"`, and the button reads "Update my answers"
Traces: SC-18 (SURV-003 AC-1)
Check: interact_page

**Scenario**: The same browser restores the answer from its remembered token (SC-18)
**Given**: the visitor saved an answer on `tet-tea` in this browser (area "District 3") and the browser stored the token for code `tet-tea`
**When**: the visitor opens `/join/tet-tea` without `?me=`
**Then**: the field "Which area suits you?" holds "District 3" and the button reads "Update my answers"
Traces: SC-18 (SURV-003 AC-1)
Check: interact_page

**Scenario**: An update with another response's token is refused and changes nothing (SC-19)
**Given**: Guest A's response (id R_A) and Guest B's token T_B on `tet-tea`; R_A has area "District 3"
**When**: `PUT /v1/responses/<R_A>` with `X-Guest-Token: <T_B>` and body `{"area":"District 4"}`
**Then**: `403` `PERMISSION_DENIED`; `GET /v1/invites/tet-tea` with T_A still shows `me.response.area` = "District 3"
Traces: SC-19 (SURV-003 AC-2), contract (PUT /v1/responses/{id})
Check: fetch_url

**Scenario**: An update with no token and no session is refused (SC-20)
**Given**: Guest A's response R_A on `tet-tea`
**When**: `PUT /v1/responses/<R_A>` with no `X-Guest-Token` header, no session cookie, body `{"area":"District 4"}`
**Then**: `403` `PERMISSION_DENIED`; the stored area is still "District 3"
Traces: SC-20 (SURV-003 AC-3), contract (PUT /v1/responses/{id})
Check: fetch_url

**Scenario**: On a locked meetup, changing only RSVP to Not going is saved (SC-21)
**Given**: Guest C's response R_C on `yec-1230` (locked), RSVP Going, token T_C, `free_slots` `["2026-12-30T15:00"]` stored before the lock
**When**: `PUT /v1/responses/<R_C>` with `X-Guest-Token: <T_C>` and body `{"rsvp":"not_going"}`
**Then**: `200`; the body's `rsvp` is `not_going` and `free_slots` is `[]`
Traces: SC-21 (SURV-003 AC-4), contract (PUT /v1/responses/{id})
Check: fetch_url

**Scenario**: On a locked meetup, a request changing free slots leaves them unchanged (SC-22)
**Given**: Guest C's response R_C on `yec-1230` (locked), RSVP Going, token T_C, `free_slots` `[]`
**When**: `PUT /v1/responses/<R_C>` with `X-Guest-Token: <T_C>` and body `{"free_slots":["2026-12-30T19:00"]}`
**Then**: `409` `CONFLICT` with `details[0].code` = `SLOTS_CLOSED`; the stored `free_slots` is still `[]`
Traces: SC-22 (SURV-003 AC-5), contract (PUT /v1/responses/{id})
Check: fetch_url

**Scenario**: On a locked meetup, a request sending the stored free slots unchanged is accepted (SC-22)
**Given**: Guest C's response R_C on `yec-1230`, RSVP Going, `free_slots` `["2026-12-30T15:00"]` stored before the lock, token T_C
**When**: `PUT /v1/responses/<R_C>` with `X-Guest-Token: <T_C>` and body `{"free_slots":["2026-12-30T15:00"],"area":"District 1"}`
**Then**: `200`; the stored `free_slots` is `["2026-12-30T15:00"]` and `area` is "District 1"
Traces: SC-22 (SURV-003 AC-5), contract (PUT /v1/responses/{id}, free slots equal to stored)
Check: fetch_url

**Scenario**: Changing Going to Not going lowers Going and raises "not going" on the organizer's page (SC-23)
**Given**: fixture `tet-tea` with Guest B's response, RSVP Going; the Organizer signs in on `/meetups/m-15` and reads the counts
**When**: Guest B's token changes RSVP to Not going through the invite page (the guest presses "Not going" and "Update my answers"), then the Organizer reloads `/meetups/m-15`
**Then**: the Going count is one lower than before and the "not going" count is one higher than before
Traces: SC-23 (SURV-003 AC-6)
Check: interact_page

**Scenario**: Another browser with no token opens the invite link with an empty form (SC-24)
**Given**: fixture `tet-tea` with Guest A's answer; a fresh browser with no storage
**When**: the visitor opens `/join/tet-tea`
**Then**: the "Your name" field is empty, the button reads "Send my answers", and "Which area suits you?" is not shown until "Going" is pressed
Traces: SC-24 (SURV-003 AC-7)
Check: interact_page

### Reminder choice (SURV-004)

**Scenario**: With no answer the reminder card shows "Send your answers first." and a disabled "Save reminder" (SC-25)
**Given**: fixture `tet-tea`; a fresh browser with no stored token
**When**: the visitor opens `/join/tet-tea`
**Then**: the card "Calendar and reminders" shows "Send your answers first.", the button "Save reminder" is disabled
Traces: SC-25 (SURV-004 AC-1)
Check: interact_page

**Scenario**: The contact label follows the chosen channel (SC-26)
**Given**: the visitor has saved an answer on `tet-tea` in this browser
**When**: the visitor presses the "Zalo" choice under "Remind me by", then the "Email" choice
**Then**: after Zalo the contact label reads "Your Zalo number"; after Email it reads "Your email address"
Traces: SC-26 (SURV-004 AC-2)
Check: interact_page

**Scenario**: Save reminder stores the channel and contact and shows "Reminder saved." (SC-27)
**Given**: the visitor has saved an answer on `tet-tea` in this browser
**When**: the visitor chooses Email, types "tuan@example.com" in "Your email address", presses "Save reminder"
**Then**: the page shows "Reminder saved."
Traces: SC-27 (SURV-004 AC-3)
Check: interact_page

**Scenario**: The API stores the reminder channel and contact for the owner (SC-27)
**Given**: Guest A's response R_A on `tet-tea`, token T_A
**When**: `PUT /v1/responses/<R_A>` with `X-Guest-Token: <T_A>` and body `{"reminder_channel":"email","reminder_contact":"tuan@example.com"}`, then `GET /v1/invites/tet-tea` with T_A
**Then**: the PUT answers `200`; the GET's `me.response.reminder_channel` is `"email"` and `me.response.reminder_contact` is `"tuan@example.com"`
Traces: SC-27 (SURV-004 AC-3), contract (PUT /v1/responses/{id})
Check: fetch_url

**Scenario**: Another guest cannot read the response, so its reminder contact is not returned (SC-28)
**Given**: Guest A's response R_A with `reminder_contact` "tuan@example.com" on `tet-tea`; Guest B's token T_B
**When**: `GET /v1/responses/<R_A>` with `X-Guest-Token: <T_B>`
**Then**: `404` `NOT_FOUND`; the body does not contain "tuan@example.com" or the key `reminder_contact`
Traces: SC-28 (SURV-004 AC-4), contract (§2.7 Response, §2.2 visibility)
Check: fetch_url

**Scenario**: The organizer reads the reminder contact of a guest's response (SC-29)
**Given**: Guest A's response R_A with `reminder_contact` "tuan@example.com" on `tet-tea`; the Organizer's session cookie from `POST /v1/sessions`
**When**: `GET /v1/responses/<R_A>` with the session cookie
**Then**: `200`; the body's `reminder_contact` is "tuan@example.com"
Traces: SC-29 (SURV-004 AC-5), contract (§2.7 Response)
Check: fetch_url

**Scenario**: The calendar card shows the reminder line (SC-30)
**Given**: fixture `tet-tea`; no stored token
**When**: the visitor opens `/join/tet-tea`
**Then**: the page shows "Reminders are scheduled one day and one hour before."
Traces: SC-30 (SURV-004 AC-6)
Check: render_url

### Lower sections (SURV-005)

**Scenario**: Guest without an answer on a café-locked meetup sees the drink step prompt (SC-31)
**Given**: fixture `yec-1230` (café locked); a fresh browser with no stored token
**When**: the visitor opens `/join/yec-1230`
**Then**: the page shows "Pick a drink" and "Send your answers first, then pick a drink."
Traces: SC-31 (SURV-005 AC-1)
Check: render_url

**Scenario**: Answered guest on a meetup with no café locked sees the café prompt (SC-32)
**Given**: fixture `tet-tea` (no café locked); a fresh browser
**When**: the visitor presses "Going", types "Tuan" in "Your name", presses "Send my answers", and waits for "Your answers are saved"
**Then**: the page shows "The café is not chosen yet. You can order once the organizer locks it."
Traces: SC-32 (SURV-005 AC-2)
Check: interact_page

**Scenario**: A guest with RSVP Not going sees no drink card (SC-33)
**Given**: fixture `tet-tea` (no café locked); a fresh browser
**When**: the visitor presses "Not going", types "Tuan" in "Your name", presses "Send my answers"
**Then**: "Your answers are saved" shows, and neither "Pick a drink" nor "The café is not chosen yet. You can order once the organizer locks it." is shown
Traces: SC-33 (SURV-005 AC-3)
Check: interact_page

### Reminders card for the organizer (SURV-008)

**Scenario**: The reminder entries show 1 day and 1 hour before the locked time in Vietnam time (SC-34)
**Given**: fixture `yec-1230` locked at `2026-12-30T15:00`; the Organizer signs in through the sign-in page in the browser
**When**: the Organizer opens `/meetups/m-14`
**Then**: the "Reminders" card shows "1 day before" at "29/12/2026 15:00" and "1 hour before" at "30/12/2026 14:00"
Traces: SC-34 (SURV-008 AC-1)
Check: interact_page

**Scenario**: Each entry counts Going people by channel and lists them as due (SC-35)
**Given**: the Going trio on `yec-1230` (An email, Binh email, Chi zalo); the Organizer is signed in
**When**: the Organizer opens `/meetups/m-14`
**Then**: each entry reads "2 by email · 1 by Zalo" and the card shows "Due: An, Binh, Chi"
Traces: SC-35 (SURV-008 AC-2)
Check: interact_page

**Scenario**: A Going person with no response channel is counted on the member's channel, then on email (SC-35)
**Given**: the Going trio on `yec-1230`, plus Going response R_D with `reminder_channel` null and a member whose `reminder_channel` is "zalo"; plus Going response R_E with `reminder_channel` null and no member
**When**: `GET /v1/meetups/m-14/reminders` with the Organizer's session cookie
**Then**: `200`; each entry's `by_zalo` is 2 and `by_email` is 3 (R_D counted as zalo, R_E counted as email)
Traces: SC-35 (SURV-008 AC-2, channel precedence), contract (GET /v1/meetups/{id}/reminders)
Check: fetch_url

**Scenario**: Before a time is locked the card shows the waiting sentence and no times (SC-36)
**Given**: fixture `tet-tea` (surveying, no time locked); the Organizer is signed in
**When**: the Organizer opens `/meetups/m-15`
**Then**: the card shows "Reminders are scheduled once the time is locked in: one a day before and one an hour before.", and does not show "1 day before" or "1 hour before"
Traces: SC-36 (SURV-008 AC-3)
Check: interact_page

**Scenario**: The one-day-before time has no zone shift across New Year (SC-37)
**Given**: fixture `new-year-0030` locked at `2027-01-01T00:30`; the Organizer is signed in
**When**: the Organizer opens `/meetups/<new-year-0030 id>`
**Then**: the card shows "1 day before" at "31/12/2026 00:30"
Traces: SC-37 (SURV-008 AC-4)
Check: interact_page

**Scenario**: The "not sent" line shows in the locked state (SC-38)
**Given**: fixture `yec-1230` locked; the Organizer is signed in
**When**: the Organizer opens `/meetups/m-14`
**Then**: the card shows "Nothing has been sent yet: sending reminders is not switched on."
Traces: SC-38 (SURV-008 AC-5)
Check: interact_page

**Scenario**: The "not sent" line shows in the waiting state (SC-38)
**Given**: fixture `tet-tea` (no time locked); the Organizer is signed in
**When**: the Organizer opens `/meetups/m-15`
**Then**: the card shows "Nothing has been sent yet: sending reminders is not switched on."
Traces: SC-38 (SURV-008 AC-5)
Check: interact_page

**Scenario**: The reminder schedule endpoint answers the waiting state for an unlocked meetup (SC-36)
**Given**: fixture `tet-tea` (no time locked); the Organizer's session cookie
**When**: `GET /v1/meetups/m-15/reminders`
**Then**: `200`; `state` is `waiting`, `entries` is `[]`, `due` is `[]`
Traces: SC-36 (SURV-008 AC-3), contract (GET /v1/meetups/{id}/reminders)
Check: fetch_url

### Failure: a save that fails keeps the guest's input (SURV-002 failure)

**Scenario**: When the save fails the error shows and the form keeps its values (SC-39)
**Given**: fixture `tet-tea`; a fresh browser; the database is made unreachable with `set_db_available` (the backend stays up)
**When**: the visitor types "Tuan" in "Your name", presses "Going", types "District 3" in "Which area suits you?", presses "Send my answers", and the database is made reachable again after the case
**Then**: an error message appears on the page, "Your answers are saved" is not shown, the "Your name" field still holds "Tuan" and "Which area suits you?" still holds "District 3"
Traces: SC-39 (SURV-002 failure: upstream failure)
Check: interact_page

**Scenario**: A failed query on the create is INTERNAL and stores nothing (SC-39)
**Given**: the table `responses` is renamed with a statement through `set_db_state` for this case only (restored after the case); fixture `tet-tea`
**When**: `POST /v1/responses` with `{"invite_code":"tet-tea","name":"Tuan","rsvp":"going"}`
**Then**: `500` with `error.code` = `INTERNAL`; the body carries no SQL text or table name; the request id is present in `error.request_id`
Traces: SC-39 (SURV-002 failure), contract (§2.3 INTERNAL)
Check: fetch_url

### Contract: the invite read (§3.10)

**Scenario**: The invite read shows the public facts only to an anonymous caller (contract)
**Given**: fixture `yec-1230` locked; no cookie, no `X-Guest-Token`
**When**: `GET /v1/invites/yec-1230`
**Then**: `200`; `meetup` has `id`, `name`, `description`, `status`, `organizer_name`, `slots`, `chosen_slot`, `orders_locked`; `meetup` has no `invited`, `invite_code` or `organizer` key; `venue` is `{id:"v-tra-chieu", name:"Trà Chiều 27", area:"District 3"}`; `me.response` is `null`
Traces: contract (GET /v1/invites/{code}), SC-3
Check: fetch_url

**Scenario**: An unknown guest token on the invite read is treated as anonymous, not an error (contract)
**Given**: fixture `tet-tea`; a token that matches no response
**When**: `GET /v1/invites/tet-tea` with `X-Guest-Token: not-a-real-token`
**Then**: `200`; `me.response` is `null` and `me.orders` is `[]`
Traces: contract (GET /v1/invites/{code}), SC-24
Check: fetch_url

### Contract: the create (§3.12)

**Scenario**: A field the contract does not define is refused with 400 (contract)
**Given**: fixture `tet-tea`
**When**: `POST /v1/responses` with `{"invite_code":"tet-tea","name":"Tuan","rsvp":"going","role":"admin"}`
**Then**: `400` `MALFORMED_REQUEST`, `details[0]` = `{field:"role", code:"UNKNOWN_FIELD"}`; nothing is stored
Traces: contract (POST /v1/responses, §2.5 UNKNOWN_FIELD)
Check: fetch_url

**Scenario**: A body without the JSON content type is refused with 400 (contract)
**Given**: fixture `tet-tea`
**When**: `POST /v1/responses` with `Content-Type: text/plain` and the same JSON body as a valid answer
**Then**: `400` `MALFORMED_REQUEST`; nothing is stored
Traces: contract (POST /v1/responses, §2.1)
Check: fetch_url

**Scenario**: An unknown invite code on the create is 404 (contract)
**Given**: no meetup has the code `no-such-code`
**When**: `POST /v1/responses` with `{"invite_code":"no-such-code","name":"Tuan","rsvp":"going"}`
**Then**: `404` `NOT_FOUND`; nothing is stored
Traces: contract (POST /v1/responses), SC-5
Check: fetch_url

**Scenario**: A free slot outside the meetup's proposed slots is refused (contract)
**Given**: fixture `tet-tea` (slots 2027-01-09T15:00, 2027-01-09T19:00, 2027-01-10T10:00, 2027-01-10T15:00)
**When**: `POST /v1/responses` with `{"invite_code":"tet-tea","name":"Tuan","rsvp":"going","free_slots":["2027-01-11T09:00"]}`
**Then**: `422` `VALIDATION_FAILED` with `details` naming `free_slots` and code `NOT_IN_SET`
Traces: contract (POST /v1/responses), SC-8
Check: fetch_url

**Scenario**: A free slot sent after the time is locked is refused with SLOTS_CLOSED (contract)
**Given**: fixture `yec-1230` locked at `2026-12-30T15:00`
**When**: `POST /v1/responses` with `{"invite_code":"yec-1230","name":"Tuan","rsvp":"going","free_slots":["2026-12-30T19:00"]}`
**Then**: `409` `CONFLICT` with `details[0].code` = `SLOTS_CLOSED`; nothing is stored
Traces: contract (POST /v1/responses), SC-13
Check: fetch_url

**Scenario**: A signed-in member who already answers is refused on a second create (contract)
**Given**: the member from the member case has a response on `tet-tea`, the member's session cookie
**When**: `POST /v1/responses` with the session cookie and `{"invite_code":"tet-tea","name":"Member One","rsvp":"going"}`
**Then**: `409` `CONFLICT` with `details[0].code` = `ALREADY_ANSWERED`; the member still has one response on `tet-tea`
Traces: contract (POST /v1/responses), SC-6
Check: fetch_url

### Contract: the edit (§3.13)

**Scenario**: A reminder channel without a stored or sent contact is refused with 422 (contract)
**Given**: Guest A's response R_A on `tet-tea` with `reminder_channel` null and `reminder_contact` null; token T_A
**When**: `PUT /v1/responses/<R_A>` with `X-Guest-Token: <T_A>` and body `{"reminder_channel":"zalo"}`
**Then**: `422` `VALIDATION_FAILED` with `details` naming `reminder_contact` and code `REQUIRED`; the stored channel is still null
Traces: contract (PUT /v1/responses/{id}), SC-25
Check: fetch_url

**Scenario**: A field the edit does not define is refused with 400 (contract)
**Given**: Guest A's response R_A on `tet-tea`; token T_A
**When**: `PUT /v1/responses/<R_A>` with `X-Guest-Token: <T_A>` and body `{"email":"x@example.com"}`
**Then**: `400` `MALFORMED_REQUEST`, `details[0]` = `{field:"email", code:"UNKNOWN_FIELD"}`; nothing changes
Traces: contract (PUT /v1/responses/{id}, §2.5 UNKNOWN_FIELD), SC-19
Check: fetch_url

**Scenario**: A Member's answer is edited through the session and no other session may edit it (contract)
**Given**: the member's response R_M on `tet-tea`; a second member's session cookie
**When**: `PUT /v1/responses/<R_M>` with the second member's session cookie and body `{"area":"District 9"}`
**Then**: `403` `PERMISSION_DENIED`; R_M's area is unchanged
Traces: contract (PUT /v1/responses/{id}), SC-19
Check: fetch_url

### Contract: the reminder read (§3.15)

**Scenario**: A guest with a token cannot read the organizer's reminder schedule (contract)
**Given**: Guest A's token T_A on `yec-1230` (locked)
**When**: `GET /v1/meetups/m-14/reminders` with `X-Guest-Token: <T_A>` and no session
**Then**: `403` `PERMISSION_DENIED`; the body has no `entries` and no `due` names
Traces: contract (GET /v1/meetups/{id}/reminders), SC-29
Check: fetch_url

## Not checked here

- **Two guests answering at the same instant are both stored** (SC-39, the concurrency sentence): two simultaneous requests cannot be sent at the same instant by the instruments this pipeline has. The sequential case (two answers one after the other both stored, each with its own token) is covered by the create cases above.
- **Sending reminders by email or Zalo** (SURV-004.3, SURV-008): AFTER LAUNCH. Nothing is sent and no account is connected. The only observable is the fixed line "Nothing has been sent yet…", covered above.
- **Google Calendar event and email invites** (SURV-005/MEET): AFTER LAUNCH, not built.
- **The drink picker itself** (`drinks`) and **the calendar and owed cards** (`billing`): this story only leaves their mount points. The "Pick a drink" prompts are covered; the picker and the calendar button are their stories' cases.
- **Survey results page and the lock action** (`/survey`, SURV-006/007): a separate plan item.
- **Admin reading and editing every response** (the Admin role in the SRS actor table): the generic collection read is the `data` story's case.

## Ambiguities found in the requirements (for TL and PM)

1. **Venue name in the SRS example.** SRS SURV-001 AC-3 and the story SC-3 name the café "Cà phê Muối"; the seeded locked café is "Trà Chiều 27". The case uses the seed. PM should confirm which name the design shows.
2. **Stranger reading a response (SC-28).** The SRS says the reminder contact is omitted from a response read by someone other than the owner, the Organizer or Admin. The contract (§3.7, §2.2) hides a response from a caller who may not read it, which is 404. These cases expect 404 with no contact text in the body; the field-omission rule applies to readers who can see the row. TL to confirm.
3. **Edit after lock with the stored slots (SC-22).** SRS SURV-003 AC-5 says the stored slots are unchanged; the contract says a different value is 409 `SLOTS_CLOSED` and an equal value is accepted. The cases expect 409 for a different value, with nothing stored, and 200 for an equal one.
4. **Not going with slots.** The page clears the slots before sending; the API refuses non-empty slots with Not going (422). Both are covered, one case each.
5. **Seeded Going counts.** The reminder cases need exactly three Going responses on `yec-1230`; the fixture inserts them, so the seed's own responses on `m-14` must be empty for the counts to read as stated.
