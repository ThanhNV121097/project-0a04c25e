# SRS — Accounts and roles

Module: `auth`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

Real accounts for organizers and for the operator: sign-up, sign-in, sign-out, an account page (profile, reminder channel, bank details for the transfer QR) and role gating. Guests join by invite link with no account. Without it anyone could edit another person's meetup or see bank details.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Not signed in | Open `/sign-up`, `/sign-in`, `/join/:code` and policies |
| Organizer | Signed-in account (default role at sign-up) | Edit own profile, reminder channel, bank details; sign out |
| Admin (Quản trị viên) | Account whose role the owner assigned | Everything an Organizer may, plus `/admin` and the management area |
| Guest | Joins by invite link | No account; see `survey` |

## 3. Scope

**In scope**

- Sign up and sign-in: accounts and roles

**Out of scope**

- Guest identity on the invite page — `survey`.
- Who may see which meetup — `meetups`.
- Password reset, email verification, social sign-in — not requested in the brief; not built.
- The admin page's content — `overview`.

## 4. Functional requirements

### 4.1 Sign up and sign-in: accounts and roles

**Requirement AUTH-001 — Sign up**

*As a* Visitor, *I want* to create an organizer account, *so that* I can start meetups.

Behaviour:

1. `/sign-up` shows the title "Create your account" with the fields "Your name", "Email", "Password" (hint "At least 8 characters."), the button "Create account", and the link "Already have an account?" → "Sign in" to `/sign-in`, in the auth frame.
2. Submitting valid values creates an account with role Organizer and a members record (name, email, joined date, reminder channel email) and signs the person in; they land on `/`.
3. The password is stored hashed.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/sign-up` is open | It renders | The title, three labelled fields, the hint "At least 8 characters.", the button and the sign-in link are shown |
| AC-2 | Valid name, new email, 8-character password | "Create account" is pressed | The person is signed in as Organizer and is on `/` |
| AC-3 | The same sign-up | The database is read | A members record with that name and email exists and the password is not stored in clear |
| AC-4 | A Visitor on `/sign-up` | They press "Sign in" | `/sign-in` opens |

**Requirement AUTH-002 — Sign in and sign out**

*As an* Organizer or Admin, *I want* to sign in and out, *so that* my account stays mine.

Behaviour:

1. `/sign-in` shows the title "Sign in", "Email", "Password", a "Sign in" button, "No account yet?" with a "Sign up" link, and the line "Joining a friend's meetup? Open the invite link you were sent. You do not need an account."
2. A correct email and password creates a session in a secure, httpOnly cookie. An Organizer lands on `/`; an Admin lands on `/admin`.
3. A wrong email or wrong password shows one error that does not say which of the two was wrong.
4. Sign-in attempts are rate limited per caller; beyond the limit the answer is 429 with a message to wait.
5. "Sign out" (top bar icon and the Account page button) ends the session and goes to `/sign-in`.
6. `GET` current session answers the signed-in person's name, email, role and member id, or 401.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A registered Organizer | Correct credentials are submitted | The cookie is set httpOnly (and `Secure` when served over https, so a local http run still signs in) and `/` opens with the "Overview" title |
| AC-2 | A registered Admin | Correct credentials | `/admin` opens |
| AC-3 | A registered email | A wrong password is submitted | An error is shown that names neither field, and no session exists |
| AC-4 | An unknown email | Any password is submitted | The same error text as AC-3 |
| AC-5 | One caller | 11 wrong attempts in a minute | The 11th answers 429 |
| AC-6 | Signed in | The sign-out button is pressed | The cookie is cleared and `/sign-in` opens; the session endpoint answers 401 |
| AC-7 | `/sign-in` | It renders | The "No account yet?" line with "Sign up" link and the invite-link line are shown |

**Requirement AUTH-003 — Role gating**

*As the* owner, *I want* pages kept to their roles, *so that* an organizer cannot see platform figures.

Behaviour:

1. Every page marked `auth` in `design/pages.json` sends a signed-out visitor to `/sign-in`; `/join/:code` and policies stay open.
2. `/admin` and `/admin/data/*` are for Admin only. An Organizer opening `/admin` sees the title "Admins only" and the line "This area is for admins. Sign in with an admin account to see the platform figures." with no figures and no link into the tables. The server answers 403 to an Organizer on admin endpoints.
3. The Admin role is assigned by the owner (seed or the members table); sign-up never creates an Admin.
4. How the seeded people sign in: the seed gives every seeded member (Linh Nguyen, the other organizers, and the Admin Minh Tran) a role and the same demo password, read from the environment variable `SEED_DEMO_PASSWORD` (at least 8 characters; the seed is refused when it is unset), stored hashed like any password. A member's seeded email is their sign-in. The Admin's email and password can instead be set with `ADMIN_EMAIL` and `ADMIN_PASSWORD`, which create or update the Admin at start-up. The demo password is documented in `.env.example` and never in the repository's data files.
4. The signed-in person's name, role ("Organizer" or "Admin") and avatar are shown in the top bar.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Signed out | `/meetups`, `/survey`, `/drinks`, `/bill`, `/habits`, `/account`, `/admin` are opened | Each redirects to `/sign-in` |
| AC-2 | Signed out | `/join/yec-1230` is opened | The invite page loads |
| AC-3 | An Organizer | `/admin` is opened | "Admins only" is shown and no figure appears |
| AC-4 | An Organizer | An admin endpoint is called | 403 |
| AC-5 | A new sign-up | The role is read | It is Organizer |
| AC-6 | Signed in as Linh Nguyen, Organizer | The top bar renders | Her name, "Organizer" and avatar are shown |
| AC-7 | The seed has run with `SEED_DEMO_PASSWORD` set | Linh Nguyen's seeded email and that password are submitted at `/sign-in` | She is signed in as Organizer |
| AC-8 | The seed has run and the Admin Minh Tran has the Admin role | His seeded email and `SEED_DEMO_PASSWORD` are submitted | He is signed in and `/admin` opens |
| AC-9 | `SEED_DEMO_PASSWORD` is unset | The seed runs | It stops with an error and no member is left without a password |

**Requirement AUTH-004 — Account page: profile**

*As an* Organizer, *I want* to see and rename myself, *so that* friends know who invited them.

Behaviour:

1. `/account` has the title "Account" and a "Sign out" button; a "Profile" card shows the avatar, the email, the role, a "Name" field (required) and "Save profile". Saving shows "Profile saved."
2. Only the person's own member record can be changed by them.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Signed in | `/account` opens | The title, "Sign out", the profile card with email and role are shown |
| AC-2 | The name is changed to "Linh N." | "Save profile" is pressed | "Profile saved." appears and the top bar shows "Linh N." |
| AC-3 | The name is emptied | "Save profile" is pressed | The browser blocks it; nothing is saved |
| AC-4 | Signed in as Organizer A | A write to Organizer B's member record is sent | 403 and B's record is unchanged |

**Requirement AUTH-005 — Reminder channel**

*As an* Organizer, *I want* to choose email or Zalo, *so that* reminders reach me where I look.

Behaviour:

1. A "Reminders" card with the line "Reminders are scheduled one day and one hour before each meetup you are going to. Choose where." offers two radio choices, "Email" and "Zalo"; the chosen one is `aria-checked`. Choosing saves at once; the default is Email.
2. Only the preference is stored; sending is not built (see `survey`).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A new account | `/account` opens | "Email" is checked |
| AC-2 | Signed in | "Zalo" is pressed and the page reloaded | "Zalo" is checked |

**Requirement AUTH-006 — Bank details for the QR**

*As an* Organizer who paid the venue, *I want* to give my bank details once, *so that* friends can pay me by QR.

Behaviour:

1. A card titled "Bank details for transfers" with the line "Add them once. When you pay the venue, friends see a transfer QR that goes to this account." holds the form "Bank details": a "Bank" choice from the banks list ("Choose a bank"), "Account number" (digits only, up to 19), "Account holder" (defaults to the name), the button "Save bank details" (disabled until a bank and a number are set), and the note "Only people who owe you money for a meetup you paid for can see these."
2. Saving shows "Saved. The transfer QR now points at this account."

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No bank chosen | `/account` opens | "Save bank details" is disabled |
| AC-2 | A bank and number "0123456789" | Saved | "Saved. The transfer QR now points at this account." appears |
| AC-3 | The number field | "12a34" is typed | Only "1234" remains |
| AC-4 | The page | It renders | The privacy note is shown |

**Requirement AUTH-007 — Bank and contact privacy**

*As an* Organizer, *I want* my bank details private, *so that* strangers cannot read them.

Behaviour:

1. Email, bank, account number and holder of a member are returned only to that member and to an Admin.
2. Another person gets a payer's bank details only as the transfer QR on the share they owe (`billing`), never as text fields.
3. The "Who can do what" card shows the Guest ("No account needed") and Organizer ("Has an account") roles with their lines, and "House rules" lists the three rules.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Organizer A has bank details | Organizer B reads A's member | No `account_no`, `account_name`, `bank_bin` or `email` |
| AC-2 | The same | A reads her own member | All fields are present |
| AC-3 | An Admin | Reads A's member | All fields are present |
| AC-4 | `/account` | It renders | The roles card and the three house rules are shown |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Email malformed, name empty, password under 8 characters | The browser blocks the submit and focuses the first invalid field; nothing is created |
| Conflict | Sign-up with an email that already has an account | Refused with a message that the email is taken; no second account |
| Not permitted | Organizer opens `/admin` | "Admins only" (AUTH-003) |
| Boundary | Name at 80 characters; email at 120 | Accepted; one more is refused with a message naming the limit |
| Wrong credentials | See AUTH-002 | One neutral error |
| Upstream failure | Database unavailable during sign-in or sign-up | A generic error is shown; nobody is signed in and no partial account exists. No external service is used by sign-in |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| name | text | yes | ≤ 80 |
| email | text | yes | ≤ 120, unique, private |
| password | secret | yes | ≥ 8 characters, stored hashed |
| role | organizer / admin | yes | Organizer by default |
| reminder_channel | email / zalo | yes | Default email |
| bank_bin, account_no, account_name | ref / text | no | Private; number is digits ≤ 19 |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Sign up | `/sign-up`, `AuthFrame` | AUTH-001 | default |
| Sign in | `/sign-in`, `AuthFrame` | AUTH-002 | default |
| Account | `/account`: Profile, Reminders, Bank details, Who can do what, House rules | AUTH-004 … AUTH-007 | default |
| Admins only | `Denied` on `/admin` | AUTH-003 | default |

The design's sign-in page also carries a "Sign in as" role chooser and the line "This is a sample build: any email works and the password is not checked." Both belong to the mock session; with real accounts the role comes from the account (see §7).

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Security | Passwords hashed with a slow salted hash; cookie httpOnly, secure, SameSite; sign-in limited to 10 attempts per minute per caller |
| Privacy | Bank and email fields private to the owner and Admin |
| Accessibility | Labelled inputs; errors announced; visible focus |
| Localisation | English copy |

## 7. Dependencies and assumptions

- **Depends on:** `data` (members and banks collections).
- **Assumption:** the first Admin is seeded or assigned by the owner in the management area; seeded members sign in with `SEED_DEMO_PASSWORD` (AUTH-003.4). The owner should change or clear the demo members before launch.

| Open question | Proposed default | Who decides |
|---|---|---|
| The design's "Sign in as" chooser and "sample build" line | Remove them: role comes from the account, and the password is checked | Stakeholder |
| Password reset and email verification are not in the brief | Not built | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Sign up and sign-in: accounts and roles | AUTH-001 … AUTH-007 | `test-cases/sign-up-and-sign-in.md` |
