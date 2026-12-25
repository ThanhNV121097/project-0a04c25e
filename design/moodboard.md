# Chốt Dashboard — moodboard

The owner chose **SB Admin 2** (design/template.jpg) by looking at it. There is no direction to find: this file says how a coffee-and-drinks meetup planner sits inside that look, what was moved, and what each page nobody drew holds.

## What moved from the template, and why

| Token | Template | Here | Why |
|---|---|---|---|
| ground / surface / ink / accent / line | #F8F9FC / #FFFFFF / #5A5C69 / #4E73DF / #E3E6F0 | unchanged | The owner picked this blue by looking at it. A work tool read every day does not need a second opinion on its hue. |
| ink-soft | #858796 | #6E707E | The template's grey is 3.5:1 on white; small grey captions need 4.5:1. The grey #858796 stays as the grey status colour (`--secondary`) and the field edge. |
| accent-soft | #EAECF4 | unchanged | The one tinted band (progress tracks, the survey best-fit row). |
| status colours | green #1CC88A, teal #36B9CC, yellow #F6C23E, red #E74A3B, grey #858796 | unchanged as fills, edges and bars | They carry the meetup stage: surveying red, locked yellow, ordering blue, splitting teal, settled green. |
| text variants (`--accent-text`, `--success-text`, `--info-text`, `--warning-text`, `--danger-text`) | — (the template prints coloured labels in the fill colours) | darker steps of the same hues | The fill colours fail 4.5:1 as small text on white. Edges, bars and swatches keep the exact template colours; only *words* use the deeper step. |
| swatch ink on green/teal/yellow | white | dark ink | White on #F6C23E is 1.6:1. The blue, red and grey swatches keep white. |
| face | Nunito 700 / 400 | Nunito 700 / 400 (Google Fonts, OFL) | Same face. Weights loaded: 400, 600, 700. |
| scale at 1440 | h1 28, h2 18, h3 15, body 15, small 11, display leading 1.4, tracking 0 | same, h1 scales to 22px on a phone | |
| radius / shadow | 6px / 5px, `0 2px 10px rgba(58,59,69,.12)` | same | Cards carry the shadow; no pills except the avatar circle and the progress bar. |
| page measure | 1440px | 1440px | |

`--field-line` is #858796 so an input edge is 3.4:1 against the ground (the template's #D1D3E2 is 1.5:1).

## How this business sits in the template

| Device | Carried by | Component |
|---|---|---|
| GRADIENT SIDEBAR | Meetups, Survey, Drinks, Split the bill, Habits, Account — grouped under PLAN / ORDER & PAY / YOU — with the invite-link card where the template has its "Upgrade" card | `AppShell`, `InviteCard` |
| FIGURE CARD WITH COLOURED EDGE | Upcoming meetups · Answers in (with its bar, where the template shows TASKS 50%) · Total to split · Not paid yet. Reused as the four-figure row on Meetup, Survey, Drinks, Habits and Admin | `FigureCard` |
| CHART CARD | Every panel: spending line, who-is-coming ring, survey slots, order totals, split table, history | `ChartCard` (pale header strip, bold accent title, three-dot menu) |
| PROGRESS ROWS | Meetups in progress (each stage its own colour, "Complete!" for settled); also drinks people order most and venues visited | `ProgressRows` |
| COLOUR SWATCH CARDS | The six meetup stages as a legend that is also the filter into the meetup list | `SwatchCards` |

**What the template cannot make** — its illustration card (an unDraw scene) becomes a "Next up" text card with the locked time, venue and the Google Calendar line (wrapped in `AfterLaunch`); the "Development approach" card becomes "House rules" (own answers only, orders lock, VND, Vietnam time). The Pro "rocket" card becomes the invite link. The only photograph is the 32px round user picture in the top bar; participants are initials, never strangers' faces.

**Public side.** The template is the signed-in look. The pages outside it are the invite page (one column, no sidebar, a gradient banner that repeats the sidebar's block of blue), sign-in / sign-up (the sidebar's gradient as the ground, a white card on it) and four policy pages (words only).

**Gaps the brief left, and what is in their place**
- *Returning guest:* a personal link (`/join/:code?me=…`) shown after answers are saved and kept in the browser; an account is optional. → `/join/:code`.
- *VietQR bank details:* entered once on Account, shown only to people who owe that payer. Empty until the person types them — the QR box says so and draws a real VietQR the moment they do. → `/account`, `/bill`.
- *Venue menus:* four starter venues with menus ship (assumed); the organiser edits a venue's menu on Drinks. → `/drinks`.
- *Reminders:* the schedule and who is due is built (1 day and 1 hour before, email or Zalo per person); nothing pretends to be sent. → `/meetups/:id`.
- *Payments:* nobody takes money online. People pay the payer by bank transfer; the organiser marks who paid. → `/bill`.

## Motion — lively (owner's choice)
Load: the page title's words rise (`SplitHeading`), figure cards arrive one after another. Figures count up (`data-count`), figure cards tilt under the pointer (`data-tilt`), the title-row button leans to the pointer (`data-magnetic`). The one thing nothing else on the site does: **the spending line draws itself left to right, the ring turns in and the progress bars grow** when they enter view (CSS keyframes, `html[data-motion]` gated). Reduced motion and calm: every chart is drawn whole and still.

## THE PAGES NOBODY DREW

`/meetups`
- WHO ARRIVES: the organizer looking for one meetup among many, or the stage they are all in.
- THE FIRST SCREEN: title and the "New meetup" button, the six-stage swatch legend, then one card holding the table with search, a stage filter and page numbers.
- THE LOOK: CHART CARD holds the table; COLOUR SWATCH CARDS are the stage filter (each links to `?status=`); stage shown as a status-colour edge on each row.
- FROM WHAT YOU LOOKED AT: https://baymard.com/mcommerce-usability/benchmark/mobile-page-types/product-list (opened; its text came back gated, only the page-type framing — list, filters, count — was readable); https://dribbble.com/search/empty-state (an empty list says what fills it and offers the one action, so the empty table has a line and the New meetup button).

`/meetups/new`
- WHO ARRIVES: an organizer starting a meetup: name, why, which times, which cafés.
- THE FIRST SCREEN: the form card (name, description, time slots, candidate venues) beside a "What happens next" card in four steps.
- THE LOOK: CHART CARD for the form and the steps; PROGRESS ROWS show the meetup's journey (survey → lock → orders → split) as the preview of what the new meetup will become.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/checkout-page (form left, a summary of what you are about to commit on the right — here the journey); https://dribbble.com/search/empty-state (one primary action, one line).

`/meetups/:id`
- WHO ARRIVES: the organizer (or a member) checking where one meetup stands and what to do next.
- THE FIRST SCREEN: the meetup name and its stage badge, four figure cards (when, answered, going, drinks), then the journey checklist beside the invite link.
- THE LOOK: FIGURE CARD WITH COLOURED EDGE for the facts a person compares; CHART CARD for the journey, RSVP list, calendar and reminders; PROGRESS ROWS for the journey's six steps.
- FROM WHAT YOU LOOKED AT: https://baymard.com/mcommerce-usability/benchmark/mobile-page-types/product-page (opened; text gated — took the page-type order it names: facts first, the one action, then the details behind it); https://dribbble.com/search/checkout-page (a summary column beside the working column).

`/survey`
- WHO ARRIVES: the organizer deciding which slot and café to lock.
- THE FIRST SCREEN: four figures (answered, going, middle budget, top area), then the slot results as bars with who is free, beside the lock-in card.
- THE LOOK: PROGRESS ROWS are the slots (bar = people free, the best fit marked); CHART CARD for each panel; FIGURE CARD row on top.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/checkout-page (the decision card — total and confirm — sits beside the thing it decides); https://dribbble.com/search/empty-state (no answers yet: a line and the invite link).

`/drinks`
- WHO ARRIVES: anyone choosing their drink before the meetup; the organizer reading totals and locking.
- THE FIRST SCREEN: four figures, then the menu with size, sugar, ice and note beside "Your order" (a cart: lines, remove, total).
- THE LOOK: CHART CARD for the picker, the cart and the totals tabs (by person, by item, menu); FIGURE CARDS for count and money; locked state shown as a lock line, not a disabled mystery.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/checkout-page (cart lines with a running total in a side card); https://baymard.com/mcommerce-usability/benchmark/mobile-page-types/product-list (opened; gated — a menu is a list with the price on every row); https://dribbble.com/search/empty-state (an empty cart says what to add).

`/bill`
- WHO ARRIVES: the organizer after the meetup with the receipt in hand.
- THE FIRST SCREEN: the bill form (total, shipping, discount, tip, how to split), the grand total beside it, then who pays what.
- THE LOOK: CHART CARD for inputs, summary and the table; PROGRESS ROWS show money collected; FIGURE CARDS for total and still owed; the QR box sits in the row's card.
- FROM WHAT YOU LOOKED AT: https://baymard.com/checkout-usability/benchmark/step-type/payment (opened; text gated — took only that money is its own step with the total always in view); https://dribbble.com/search/checkout-page (inputs left, itemised total right, one primary action).

`/habits`
- WHO ARRIVES: the organizer planning the next one from how the group behaves.
- THE FIRST SCREEN: four figures (meetups together, usual start, favourite venue, top drink), then a bar chart of free hours beside a ring of venues.
- THE LOOK: CHART CARD for every panel, PROGRESS ROWS for favourite drinks, FIGURE CARDS up top.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/empty-state (a group with no history yet gets a line and the New meetup button); the template picture's overview order itself (line + ring, progress + text).

`/account`
- WHO ARRIVES: anyone who wants reminders on Zalo, or needs to add bank details so friends can pay them.
- THE FIRST SCREEN: profile card with the round photo, reminders card and bank card, beside the roles card.
- THE LOOK: CHART CARD for each setting group; COLOUR SWATCH CARDS name the two roles; the bank card carries the QR note.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/login-page (account fields grouped in short cards; one primary save per card).

`/join/:code`
- WHO ARRIVES: a friend who got a link in a group chat, on a phone, with no account.
- THE FIRST SCREEN: a block of gradient blue with the meetup name and who invited, then "Are you coming?" with two big buttons and the name field.
- THE LOOK: the sidebar's GRADIENT as the banner; CHART CARD for every step (RSVP, free times, drink, calendar, pay); PROGRESS ROWS show the four steps done so far.
- FROM WHAT YOU LOOKED AT: https://baymard.com/checkout-usability/benchmark/step-type/receipt (opened; text gated — took that the confirmation answers first, then what was chosen); https://dribbble.com/search/login-page (a narrow single column with one decision at a time).

`/sign-in`
- WHO ARRIVES: an organizer or admin returning to work.
- THE FIRST SCREEN: the blue gradient ground with one white card: a brand panel at the left, the form at the right.
- THE LOOK: GRADIENT as the whole ground; the card keeps the template's radius and shadow.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/login-page (split card: product panel + form; social sign-in drawn but not connected).

`/sign-up`
- WHO ARRIVES: a new organizer.
- THE FIRST SCREEN: same card as sign-in with name, email and password.
- THE LOOK: GRADIENT ground; the three promises as short icon lines on the brand panel.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/login-page (same family as sign-in, longer form, link back).

`/policies/returns`, `/policies/delivery`, `/policies/privacy`, `/policies/terms`
- WHO ARRIVES: someone checking what happens to a cancelled order, to their data, or to who owes whom.
- THE FIRST SCREEN: the title in Nunito 700, the date, the sections at 70 characters, no picture.
- THE LOOK: the template's type scale and hairline rules; a CHART CARD header strip holds the title.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/login-page (a quiet white card on the pale ground carries long text).

`/admin`
- WHO ARRIVES: the platform admin reading overall figures.
- THE FIRST SCREEN: four figure cards (meetups, members, total split, collected), the monthly line beside the status ring.
- THE LOOK: FIGURE CARD, CHART CARD, PROGRESS ROWS (top organizers) exactly as on the overview; a link into the data tables.
- FROM WHAT YOU LOOKED AT: https://dribbble.com/search/empty-state (a platform with no data shows what would fill it); the template picture.

The `/admin/data/*` tables are the management area: the scaffold's `DashboardLayout` and `ListPage`, in its own neutral palette.

## COMMITMENTS

1. A 225px vertical gradient sidebar (#4D72DE at the top to #2951C3 at the foot) with the mark and name, white links with icons, hairline rules between groups, tiny capital group labels PLAN / ORDER & PAY / YOU, and the invite-link card at its foot, on every signed-in page at 1440 (below 1024px it is the solid full-screen menu).
2. The overview's first row is four white figure cards, each with a 4px left edge in blue, green, teal and yellow, a tiny capital label in that colour, a bold 20px figure and a grey icon at the right; the same row opens Meetup, Survey, Drinks, Habits and Admin.
3. Every panel is a white chart card with a pale #F8F9FC header strip, a bold accent title at the left and a three-dot menu at the right.
4. The overview carries five stacked progress rows — one per meetup stage in red, yellow, blue, teal, green — with a percentage right-aligned, and six solid colour swatch cards below them that link to the filtered meetup list.
5. The page title is 28px Nunito 700 at the left of a pale-grey screen with one small accent button at the right; body is 15px Nunito 400; all caps labels are 11px.
6. Under a white top bar: a search field with an accent search button at the left, a notification bell and the user's name with a 32px round photo at the right.
7. Lively motion: title words rise, the figure cards arrive one after another, tilt under the pointer and count up, the title button leans to the pointer; the spending line draws itself, the ring turns in and the bars grow once when seen.
8. Invite page `/join/:code` is one column, 640px wide, with no sidebar, under a gradient banner in the sidebar's blue.
9. Money is always written 282.000 ₫ and right-aligned in tables; times are Vietnam time (GMT+7) in 24-hour form.
