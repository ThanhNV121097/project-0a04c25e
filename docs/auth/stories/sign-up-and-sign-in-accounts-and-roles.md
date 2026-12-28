# Story — Sign up and sign-in: accounts and roles

Module: `auth` · SRS: `docs/auth/SRS.md` (AUTH-001 … AUTH-007)

## User story

As an Organizer (or the Admin, Quản trị viên), I want to create an account, sign in and out, and keep my profile, reminder channel and bank details on my own account, so that my meetups stay mine and my bank details stay private.

## In scope

- Pages `/sign-up` (SignUp.tsx), `/sign-in` (SignIn.tsx) in `AuthFrame`; `/account` (Account.tsx) with Profile, Reminders, Bank details, "Who can do what" and "House rules" cards.
- `RequireRole.tsx`: signed-out visitors go to `/sign-in` from every page marked `auth` in `design/pages.json`; `/join/:code` and policies stay open; `/admin` and `/admin/data/*` Admin only; an Organizer on `/admin` sees "Admins only".
- Real session replaces the mock `src/lib/session.ts`; top bar shows the signed-in name, role and avatar and has a sign-out icon.
- Backend: sign-up, sign-in, sign-out, current-session endpoints; `sessions` table (migration); httpOnly cookie, `SameSite=Lax`, `Secure` only over https; bcrypt via `internal/password`; sign-up 10/hour and sign-in 10/minute per caller via `internal/limits`.
- A members record per account; role Organizer by default; reminder channel (default email); bank BIN, account number, holder.
- Own-profile writes only; private fields (email, bank_bin, account_no, account_name) returned only to the owner and an Admin.
- Seed sign-in: every seeded member gets a role and `SEED_DEMO_PASSWORD` hashed (seed refused when unset); optional `ADMIN_EMAIL`/`ADMIN_PASSWORD` create or update the Admin at start-up; documented in `.env.example`.
- Removal of the design's "Sign in as" chooser and the "sample build" line from the sign-in page.

## Out of scope

- Guest identity on the invite page and personal-link tokens — `survey`.
- Who may see which meetup — `meetups`.
- Password reset, email verification, social sign-in — not requested; not built.
- Content of the `/admin` page and admin data tables — `overview` and `data`; this story supplies only the Admin gate and session.
- Building the transfer QR from bank details — `billing`.
- Sending reminders — only the channel preference is stored.
- Google Calendar connection — AFTER LAUNCH, not part of this story.
- Creating the members table and seed records — `data` (this story adds the `sessions` table and any password/role columns by its own migration).

## UI scope

Screens: Sign up, Sign in, Account (default state, plus inline error and saved messages), Admins only (`Denied`), top bar user block. Uses `AuthFrame`, `ChartCard`, `BTN`, `FIELD`, `LABEL` and `content.json` keys; tokens only. Errors are announced (role alert).

## Acceptance criteria

SC-1 [AUTH-001 AC-1]: `/sign-up` shows the title "Create your account", labelled "Your name", "Email", "Password" fields, the hint "At least 8 characters.", the "Create account" button and an "Already have an account?" line with a "Sign in" link.
SC-2 [AUTH-001 AC-2]: Submitting a valid name, new email and 8-character password signs the person in as Organizer and opens `/`.
SC-3 [AUTH-001 AC-3]: After sign-up a members record with that name and email exists, with reminder channel email, and the stored password is a hash, not clear text.
SC-4 [AUTH-001 AC-4]: Pressing "Sign in" on `/sign-up` opens `/sign-in`.
SC-5 [AUTH-001 failure]: Signing up with an email that already has an account is refused with a message that the email is taken, and no second account exists.
SC-6 [AUTH-001 failure]: A malformed email, empty name or password under 8 characters is blocked by the browser, focusing the first invalid field; nothing is created.
SC-7 [AUTH-001 boundary]: A name of 80 characters and an email of 120 are accepted; one character more is refused with a message naming the limit.
SC-8 [AUTH-002 AC-1]: Correct Organizer credentials set an httpOnly cookie (`Secure` only over https, so a local http run still signs in) and `/` opens with the "Overview" title.
SC-9 [AUTH-002 AC-2]: Correct Admin credentials open `/admin`.
SC-10 [AUTH-002 AC-3]: A registered email with a wrong password shows one error that names neither field, and no session exists.
SC-11 [AUTH-002 AC-4]: An unknown email shows exactly the same error text as SC-10.
SC-12 [AUTH-002 AC-5]: The 11th wrong sign-in attempt from one caller within a minute answers 429 with a message to wait.
SC-13 [AUTH-002 AC-6]: Pressing sign out (top bar icon or Account button) clears the cookie, opens `/sign-in`, and the current-session endpoint then answers 401.
SC-14 [AUTH-002 AC-7]: `/sign-in` shows "No account yet?" with a "Sign up" link and the line "Joining a friend's meetup? Open the invite link you were sent. You do not need an account." and no "Sign in as" chooser or "sample build" line.
SC-15 [AUTH-002 behaviour 6]: The current-session endpoint answers name, email, role and member id when signed in, and 401 otherwise.
SC-16 [AUTH-002 failure]: When the database is unavailable during sign-in or sign-up a generic error is shown, nobody is signed in and no partial account exists.
SC-17 [AUTH-003 AC-1]: Signed out, opening `/meetups`, `/survey`, `/drinks`, `/bill`, `/habits`, `/account` or `/admin` redirects to `/sign-in`.
SC-18 [AUTH-003 AC-2]: Signed out, `/join/yec-1230` loads the invite page.
SC-19 [AUTH-003 AC-3]: An Organizer opening `/admin` sees the title "Admins only" and the line "This area is for admins. Sign in with an admin account to see the platform figures." with no figures and no link into the tables.
SC-20 [AUTH-003 AC-4]: An Organizer calling an admin endpoint gets 403.
SC-21 [AUTH-003 AC-5]: A new sign-up's role is Organizer; sign-up cannot create an Admin even if a role is sent in the body.
SC-22 [AUTH-003 AC-6]: Signed in as Linh Nguyen (Organizer), the top bar shows her name, "Organizer" and avatar.
SC-23 [AUTH-003 AC-7]: With the seed run and `SEED_DEMO_PASSWORD` set, Linh Nguyen's seeded email and that password sign her in as Organizer.
SC-24 [AUTH-003 AC-8]: The Admin Minh Tran's seeded email and `SEED_DEMO_PASSWORD` sign him in and `/admin` opens.
SC-25 [AUTH-003 AC-9]: With `SEED_DEMO_PASSWORD` unset the seed stops with an error and no member is left without a password.
SC-26 [AUTH-003 behaviour 4]: With `ADMIN_EMAIL` and `ADMIN_PASSWORD` set, start-up creates or updates that Admin, who can sign in with them.
SC-27 [AUTH-004 AC-1]: `/account` shows the title "Account", a "Sign out" button, and a Profile card with avatar, email, role, a required "Name" field and "Save profile".
SC-28 [AUTH-004 AC-2]: Changing the name to "Linh N." and pressing "Save profile" shows "Profile saved." and the top bar shows "Linh N.".
SC-29 [AUTH-004 AC-3]: An emptied name is blocked by the browser; nothing is saved.
SC-30 [AUTH-004 AC-4]: Organizer A sending a write to Organizer B's member record gets 403 and B's record is unchanged.
SC-31 [AUTH-005 AC-1]: A new account's `/account` shows "Email" checked in the Reminders card, with the line "Reminders are scheduled one day and one hour before each meetup you are going to. Choose where."
SC-32 [AUTH-005 AC-2]: Pressing "Zalo" saves at once, and after a reload "Zalo" is checked (`aria-checked`).
SC-33 [AUTH-006 AC-1]: With no bank chosen, "Save bank details" is disabled; the card shows the title "Bank details for transfers" and the "Add them once…" line.
SC-34 [AUTH-006 AC-2]: Choosing a bank and saving number "0123456789" shows "Saved. The transfer QR now points at this account."; "Account holder" defaults to the name.
SC-35 [AUTH-006 AC-3]: Typing "12a34" in "Account number" leaves "1234"; more than 19 digits cannot be entered.
SC-36 [AUTH-006 AC-4]: The note "Only people who owe you money for a meetup you paid for can see these." is shown.
SC-37 [AUTH-007 AC-1]: Organizer B reading Organizer A's member gets no `account_no`, `account_name`, `bank_bin` or `email`.
SC-38 [AUTH-007 AC-2]: Organizer A reading her own member gets all fields.
SC-39 [AUTH-007 AC-3]: An Admin reading A's member gets all fields.
SC-40 [AUTH-007 AC-4]: `/account` shows the "Who can do what" card (Guest "No account needed", Organizer "Has an account") and "House rules" with three rules.

## Assumptions

- The Admin gate on `/admin/data/*` and its write endpoints uses this same session; the data story's management writes depend on it.
- Sessions last 30 days; sign-out deletes the session row.
- Email is compared case-insensitively and trimmed.
- Where the SRS and the design differ (chooser, sample line), the SRS wins: they are removed.

## Dependencies

- Depends on 'Site data from the database' (members and banks tables, seed, generic collections handler).
- Items that need a session (meetups, drinks, billing, habits, overview) depend on this story.
- `SEED_DEMO_PASSWORD` is supplied as a secret by the project; no third-party account is needed.

## Notes

- The count is 40 criteria, within the limit; no split.
