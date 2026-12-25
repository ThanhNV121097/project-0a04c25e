# SRS — Site shell and static pages

Module: `site`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

The frame every screen of Chốt Dashboard sits in: the signed-in application shell (gradient sidebar, top bar, footer), the one-column public shell used by the invite page and policies, the sign-in/sign-up frame, the four policy pages, the not-found page, the "Coming soon" wrapper and the call/Zalo dock. Without it nothing else in the product has a place to live or a consistent look, in VND and Vietnam time.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Not signed in, no account | Open the public shell pages (invite page, policies, not-found), sign-in and sign-up |
| Organizer | Signed-in account holder | Use the application shell: navigate, search meetups, see the unpaid bell, sign out |
| Admin (Quản trị viên) | Signed-in operator | Everything an Organizer may, plus the "Admin" navigation group |

## 3. Scope

**In scope** — the function specified below, by its plan title:

- The site as designed

**Out of scope**

- What each page shows and does (meetups, survey, drinks, bill, habits, account, overview, admin) — belongs to its own module's SRS; this module only specifies the frame and the shared pages.
- Real sign-in, sessions and role checks — belong to the `auth` module. Until it lands the shell reads the design's mock session.
- Reading records from the database — belongs to the `data` module; the shell's unpaid count and search read through it.
- Connecting Google Calendar — AFTER LAUNCH. The design draws it inside "Coming soon"; no key is asked and nothing is connected.
- Sending reminders by email or Zalo — not built now; see `survey` §7.
- The contact message form and the business phone, Zalo number and address — the brief gives none (`contact.*` in `content.json` is empty), so the dock shows nothing until the owner types a number in the Studio.

## 4. Functional requirements

### 4.1 The site as designed

**Requirement SITE-001 — Application shell for signed-in screens**

*As an* Organizer or Admin, *I want* the same frame on every working screen, *so that* I can move between steps of a meetup without relearning the page.

Behaviour:

1. At 1024px and wider a fixed 225px gradient sidebar sits at the left (`--sidebar-top` to `--sidebar-bottom`), with the logo and the navigation groups from `app.nav.groups`: Overview (no group label); **Plan**: Meetups, Survey; **Order & pay**: Drinks, Split the bill; **You**: Habits, Account. The current page's link carries `aria-current="page"`.
2. A fifth group labelled **Admin** (Platform overview, Manage data) is shown only to an Admin and never to an Organizer.
3. The sidebar ends with the invite-link card labelled "Invite link, next meetup" with a "Copy link" button that reads "Copied" after it is pressed.
4. A sticky white top bar (70px) holds: a menu toggle (below 1024px only), a search field (placeholder "Search for…", accessible name "Search meetups") with a submit button, a notification bell, the signed-in person's name and role (from 640px up) with their avatar linking to `/account`, and a sign-out icon button.
5. Submitting the search with text goes to `/meetups?q=<text>`; submitting it empty goes to `/meetups`.
6. The bell links to `/bill` and its accessible name is "Notifications, people who have not paid" followed by the count; a red count bubble shows the number of unpaid payments when it is above 0 and is absent at 0. The count covers only payments of the signed-in person's own meetups (the ones they organise or paid the venue for), never another organizer's, the same scope as `overview` OVER-001.3.
7. Below 1024px the sidebar is hidden and the menu toggle opens a full-screen gradient menu with the same links; following a link closes it. The toggle's label reads "Open menu" / "Close menu".
8. The main area is on `--ground`, at most 1440px wide, followed by the footer (SITE-002).
9. A visitor who is not signed in and opens any page marked `auth` in `design/pages.json` is sent to `/sign-in`.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An Organizer is signed in at 1280px | The page loads | The sidebar lists Overview, Meetups, Survey, Drinks, Split the bill, Habits, Account under the group labels Plan, Order & pay and You, and no Admin group |
| AC-2 | An Admin is signed in | The page loads | The sidebar also shows the group "Admin" with "Platform overview" and "Manage data" |
| AC-3 | The visitor is on `/habits` | The sidebar renders | The Habits link has `aria-current="page"` and no other link does |
| AC-4 | A signed-in person at 1280px | They look at the sidebar foot | A card labelled "Invite link, next meetup" with a "Copy link" button is shown |
| AC-5 | Signed in | They type "coffee" in the search field and submit | The address becomes `/meetups?q=coffee` |
| AC-6 | Signed in | They submit the search field empty | The address becomes `/meetups` |
| AC-7 | 3 payments are unpaid | The top bar renders | The bell shows the bubble "3" and its label ends with ": 3" |
| AC-8 | No payment is unpaid | The top bar renders | No count bubble is drawn |
| AC-8a | Organizer A's meetups have 2 unpaid payments and Organizer B's have 4 | A is signed in | The bell shows "2", and for B signed in it shows "4" |
| AC-9 | Signed in at 390px | They press "Open menu" and then a link | The full-screen menu opens with all links, then closes on navigation |
| AC-10 | Not signed in | They open `/meetups` | They are redirected to `/sign-in` |
| AC-11 | Signed in at 1280px | They view the top bar | Their name and role and avatar are shown, and the avatar link goes to `/account` |

**Requirement SITE-002 — Footer line**

*As any* signed-in or public visitor, *I want* the policies and the time/money convention in view, *so that* I know the units used.

Behaviour:

1. Every shell ends with a footer labelled "Policies" holding four links: "Cancellations and refunds" (`/policies/returns`), "Delivery" (`/policies/delivery`), "Privacy" (`/policies/privacy`), "Terms" (`/policies/terms`), and the line "Times are Vietnam time (GMT+7). Amounts are in VND."
2. The brand line "Chốt Dashboard" appears in the footer content.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Any shell page | The footer renders | The four policy links are present with their labels and addresses |
| AC-2 | Any shell page | The footer renders | The text "Times are Vietnam time (GMT+7). Amounts are in VND." is visible |

**Requirement SITE-003 — Public shell and auth frame**

*As a* Visitor, *I want* a plain page without the sidebar, *so that* I can join a meetup or sign in without distraction.

Behaviour:

1. The public shell (invite page, policy pages) is a white 70px bar with the logo and an outline "Sign in" button linking to `/sign-in`, over one column of content, 640px wide on the invite page and `max-w-3xl` on policies. It has no sidebar and no navigation groups.
2. The sign-in and sign-up pages sit in an auth frame: gradient ground, one white card, a brand panel at left from 1024px with a headline, a lede and three promise rows ("Send one invite link. Friends join without an account.", "See which time suits most people, then lock it in.", "Split the bill and give each person a transfer QR."), and the form at right. Below 1024px only the form shows.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A Visitor opens `/join/yec-1230` | The page renders | There is no sidebar and a "Sign in" button is in the top bar |
| AC-2 | A Visitor opens `/sign-in` at 1280px | The page renders | The three promise rows are shown beside the form |
| AC-3 | A Visitor opens `/sign-up` at 390px | The page renders | Only the form column is shown, with no horizontal page scroll |

**Requirement SITE-004 — Policy pages**

*As a* Visitor, *I want* to read the cancellation, delivery, privacy and terms pages, *so that* I know the rules.

Behaviour:

1. `/policies/returns`, `/policies/delivery`, `/policies/privacy`, `/policies/terms` each show a title, a one-line description, their sections (heading and body) and "Last updated 25 December 2026".
2. The delivery page states that Chốt Dashboard delivers nothing, that the organizer enters venue delivery fees as Shipping on the bill, and that reminders are scheduled one day and one hour before the meetup. The privacy page states what is kept (name, survey answers, drink orders, bank details if added) and that a guest is recognised by a personal link, not an account.
3. The policy text is invented by the team (`_invented: policies`, `legal.name`). The owner must confirm or edit it in the Studio before launch (§7).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Any visitor | They open each of the four policy addresses | Each shows its title, sections and "Last updated 25 December 2026" |
| AC-2 | Any visitor | They open `/policies/delivery` | The page states that Chốt Dashboard does not deliver anything |
| AC-3 | Any visitor | They open `/policies/privacy` | The page lists what is kept and how a guest is recognised |

**Requirement SITE-005 — Not found page**

*As a* Visitor, *I want* a clear page for an unknown address, *so that* I can get back.

Behaviour:

1. Any address not in the route list shows the title "This page is not here", the line "The address may be mistyped, or the page has moved. Everything else is where it was." and a link "Back to the home page" to `/`.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Any visitor | They open `/no-such-page` | The title, line and the link to `/` are shown |

**Requirement SITE-006 — "Coming soon" wrapper**

*As an* Organizer, *I want* features that are not connected yet to be visible but unusable, *so that* I am never told something worked when it did not.

Behaviour:

1. "Create the Google Calendar event" on the overview's "Next up" card and on the meetup page's "Calendar" card is drawn inside the AfterLaunch wrapper: dimmed to 55%, greyscale, labelled "Coming soon" at its top right, and inert (cannot be focused or activated).
2. Pressing it does nothing and calls no service.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A meetup exists | The Organizer opens its page | "Create the Google Calendar event" is shown labelled "Coming soon" |
| AC-2 | The same page | The Organizer clicks or tabs to the button | It cannot be focused or activated and no request is sent |

**Requirement SITE-007 — Call and Zalo dock**

*As a* Visitor on a phone, *I want* call and Zalo buttons within reach, *so that* I can contact the owner.

Behaviour:

1. Below 1024px two round buttons are fixed at the lower right: Zalo (to `https://zalo.me/<digits>`) and call (`tel:<number>`); each shows only when its number is set in `contact.zalo` / `contact.phone`. With neither set, nothing is drawn. At 1024px and wider the dock is hidden.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `contact.phone` is "0901234567" and `contact.zalo` is empty at 390px | The page renders | Only the call button is shown, linking to `tel:0901234567` |
| AC-2 | Both numbers are empty | The page renders | No dock is drawn |
| AC-3 | Both numbers set at 1280px | The page renders | No dock is drawn |

**Requirement SITE-008 — Words, colours and formats**

*As the* owner, *I want* every word and the four palette colours editable and VND and Vietnam time used everywhere, *so that* the site speaks my language.

Behaviour:

1. Every visible word comes from `content.json` by key and can be edited in the Studio; colours come only from the tokens in `theme.css`.
2. Money is written like `282.000 ₫` through the shared formatter; times are 24-hour Vietnam time (GMT+7); dates are `dd/mm/yyyy`.
3. Motion is "lively" (charts draw, figures count up) and is switched off for a visitor who asks for reduced motion; state changes remain.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `content.json` key `pages.home.title` is changed to "Home" | The overview loads | The page title reads "Home" |
| AC-2 | A share of 282000 | It is shown anywhere | It reads `282.000 ₫` |
| AC-3 | A slot `2026-12-30T15:00` | It is shown anywhere | It reads 15:00 on 30/12/2026, not shifted by the browser's time zone |
| AC-4 | The browser asks for reduced motion | The overview loads | No chart animation or count-up plays and the figures are shown at once |

**Failure, boundary and permission behaviour (whole function)**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | A visitor without a session opens a page marked `auth` | Redirected to `/sign-in` (SITE-001 AC-10) |
| Not permitted | An Organizer opens the Admin group's pages | The pages' own denial state applies; see `overview` |
| Not found | Unknown address | The not-found page (SITE-005) |
| Invalid input / conflict / upstream failure | — | Not applicable: the shell and static pages have no input, concurrent editing or backend call of their own |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| Unpaid payment count | number | yes | Count of payments whose status is unpaid, read for the bell |
| contact.phone, contact.zalo | text | no | Digits with an optional leading + |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Application shell (sidebar, top bar, footer) | `AppShell`, `SideNav`, `MobileMenu`, `AppFooter` | SITE-001, SITE-002 | default |
| Public shell | `PublicShell` | SITE-003 | default |
| Auth frame | `AuthFrame` | SITE-003 | default |
| Policies | `/policies/*` | SITE-004 | default |
| Not found | `/*` | SITE-005 | default |
| Coming-soon wrapper | `AfterLaunch` | SITE-006 | default |
| Contact dock | `ContactDock` | SITE-007 | default (hidden when no number is set) |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Responsive | Works from 320px up with no horizontal page scroll; the sidebar becomes the full-screen menu below 1024px |
| Accessibility | Keyboard reachable with a visible 2px focus ring (inset white on the gradient); the bell, search, menu toggle and icon buttons have accessible names; text contrast ≥ 4.5:1 |
| Localisation | Copy in English; money in VND with "." thousands and ₫; times in GMT+7 |
| Performance | The first-load script excludes the management area (lazy loaded) |

## 7. Dependencies and assumptions

- **Depends on:** `auth` for the real session behind the redirect; `data` for the unpaid count.
- **Assumption:** the invite card in the sidebar points to the invite link of the organizer's next upcoming meetup, and shows nothing actionable when there is none.

| Open question | Proposed default | Who decides |
|---|---|---|
| The policy pages and the business name were written by the team | Keep them; the owner edits them in the Studio before launch | Stakeholder |
| The brief has no phone, Zalo number or message form | Dock hidden until numbers are entered; no form built | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| The site as designed | SITE-001 … SITE-008 | `test-cases/the-site-as-designed.md` |
