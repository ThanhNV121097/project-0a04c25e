# Design System — Chốt Dashboard

> Source of truth: the approved design in `code/frontend/src` (SB Admin 2 template, Nunito, signed-in dashboard).
> Values live in `src/theme.css` (tokens) and `src/content.json` (words). The owner may change words and the four palette colours (`--accent`, `--accent-ink`, `--ground`, `--ink`) in the Studio before approval, so name a colour by token and treat any hex below as what it reads today. Never edit `theme.css` or `index.css` in a story.

Last updated: 2026-12-25

## 1. Foundations

### 1.1 Color

Tailwind names each token through `@theme inline` in `src/index.css`: `bg-ground`, `bg-surface`, `text-ink`, `text-ink-soft`, `bg-accent`, `text-accent-ink`, `border-line`, `border-field`, `bg-accent-soft`, `bg-wash`, and so on. No raw hex, no arbitrary-value class, no palette colour from outside the theme.

| Token | Value today | Used for |
|---|---|---|
| `--ground` | `#F8F9FC` | Page background, card header strip, input fill in the top bar |
| `--surface` | `#FFFFFF` | Cards, top bar, menus |
| `--ink` | `#5A5C69` | Body text, figures |
| `--ink-soft` | `#6E707E` | Secondary text, captions, icon buttons |
| `--accent` | `#4A6DDA` | Primary button fill, focus ring, selected-state fills |
| `--accent-ink` | `#FFFFFF` | Text on accent and on the sidebar gradient |
| `--accent-soft` | `#EAECF4` | Progress tracks, best-fit row, selected drink row |
| `--accent-text` | `#3356C0` | Accent-coloured words (card titles, badges) |
| `--success` / `--success-text` | `#1CC88A` / `#0B6B4A` | Paid, settled: fills and edges / words |
| `--info` / `--info-text` | `#36B9CC` / `#136573` | Informational status: fills / words |
| `--warning` / `--warning-text` | `#F6C23E` / `#7A5806` | Pending status: fills / words |
| `--secondary` | `#858796` | Neutral status fill and edge |
| `--danger` / `--danger-text` / `--danger-ink` | `#E74A3B` / `#B02E22` / `#FFFFFF` | Surveying stage, destructive hover, unpaid count badge |
| `--status-ink` | `#2D2F3A` | Text on green, teal and yellow fills |
| `--sidebar-top` / `--sidebar-bottom` | `#4A6BD6` / `#2951C3` | Sidebar and auth-page gradient (the one gradient) |
| `--line` | `#E3E6F0` | Dividers, card borders (default border colour) |
| `--field-line` | `#858796` | Input and outline-button edge, dashed empty frames |
| `--wash` | 6% ink over surface | Subtle fill |

Management area (`/admin/data/*`): `[data-dashboard]` re-declares `--ground #F8FAFC`, `--ink #0F172A`, `--ink-soft #64748B`, `--accent #2563EB`, `--line #E2E8F0`, `--field-line #CBD5E1`, `--danger #DC2626`, `--wash #F1F5F9` and lighter shadows. It is a scope reached only by signing in as an admin, not a second mode. Other tokens fall through.

#### Contrast audit

Ratios computed from the WCAG formula on today's values (≈ marks a rounded figure).

| Foreground | Background | Ratio | Passes |
|---|---|---|---|
| `--ink` | `--ground` | ≈6.3:1 | AA |
| `--ink` | `--surface` | ≈6.6:1 | AA |
| `--ink-soft` | `--surface` | ≈4.9:1 | AA |
| `--ink-soft` | `--ground` | ≈4.7:1 | AA |
| `--accent-ink` | `--accent` | 4.7:1 (per theme.css) | AA |
| `--accent-text` | `--surface` | ≈6.3:1 | AA |
| `--success-text` / `--info-text` / `--warning-text` / `--danger-text` | `--surface` | ≈6.3–6.6:1 | AA |
| `--status-ink` | `--success` | ≈6.2:1 | AA |
| `--field-line` | `--ground` | 3.4:1 (per theme.css) | AA for UI edges |

### 1.2 Spacing

Base unit 4px. Tailwind's spacing scale is this scale (`p-4` = `--space-4`).

| Token | Value |
|---|---|
| `--space-1` | 4px |
| `--space-2` | 8px |
| `--space-3` | 12px |
| `--space-4` | 16px |
| `--space-6` | 24px |
| `--space-8` | 32px |
| `--space-12` | 48px |
| `--space-16` | 64px |

Layout constants: `--header-h` 70px, `--sidebar-w` 225px, `--page` 1440px (`max-w-page`), `--gutter` `clamp(16px, 2vw, 24px)`, `--dock-space` 88px plus safe-area inset.

### 1.3 Typography

- Body and headings: Nunito (`--font-body`, `--font-display`), fallback `system-ui, sans-serif`. Page text is 0.9375rem with line-height 1.5.
- Mono: none.

| Token (utility) | Size | Weight | Used for |
|---|---|---|---|
| `--size-h1` (`text-h1`) | 1.75rem | 700 | Page title, auth headline |
| `--size-h2` (`text-h2`) | 1.125rem | 700 | Section heading |
| `--size-h3` (`text-h3`) | 0.9375rem | 700 | Card title (in `--accent-text`) |
| `--size-body` (`text-body`) | 0.9375rem | 400 / 600 | Body, buttons, nav links |
| `--size-caption` (`text-caption`) | 0.8125rem | 400 | Helper and sub text |
| `--size-small` (`text-fine`) | 0.6875rem | 700, uppercase, wide tracking | Labels, badges, group labels |
| `--size-figure` (`text-figure`) | 1.25rem | 700 | Figure on a stat card, totals |

| Token | Value | Used for |
|---|---|---|
| `--weight-display` | 700 | h1–h3 (preflight makes headings inherit, so this token is what makes them bold) |
| `--tracking-display` | 0 | Headings |
| `--leading-display` | 1.4 | Headings |

Small labels use `tracking-wider` and `uppercase`. Heading levels are used in order. Numbers use `tabular-nums`.

### 1.4 Radius, border, shadow, motion

| Token | Value | Used for |
|---|---|---|
| `--radius` (`rounded`) | 6px | Cards, lists, QR frame |
| `--radius-sm` (`rounded-sm`) | 5px | Buttons, inputs, badges |
| `--radius-pill` (`rounded-pill`) | 999px | Avatars, count bubbles, progress bars, icon buttons |
| Border | 1px, `--line` | Dividers, card edges; stat card uses a 4px left edge in a status colour |
| `--shadow-sm` | `0 1px 3px rgba(58,59,69,.1)` | Buttons |
| `--shadow-md` | `0 2px 10px rgba(58,59,69,.12)` | Cards, top bar, menus |
| `--duration-fast` | 120ms | Hover and focus |
| `--duration-base` | 220ms | Panel changes |
| `--ease-out` | `cubic-bezier(0.2, 0.7, 0.2, 1)` | Chart entrances |

Motion level is `lively` (`<html data-motion>`): charts draw themselves once seen (draw, grow, rise, fade, spin; bars stagger by `--i`), stat figures count up, stat cards tilt, and a record's picture zooms on hover. A visitor who asks for reduced motion gets none of it; state changes remain.

### 1.5 Layout and breakpoints

Tailwind defaults apply. The one structural break is `lg` (1024px).

| Name | Min width | Behaviour |
|---|---|---|
| base | 0 | Sidebar hidden; hamburger opens a full-screen gradient menu; single column; `px-4` |
| `sm` | 640px | User name and role shown in top bar |
| `lg` | 1024px | Fixed 225px gradient sidebar; content `pl-[var(--sidebar-w)]`, `px-6`; the floating contact dock stops reserving space |
| `xl` | 1280px | Two-panel rows split 7/5 columns (drink picker) |

The invite page and policies use `PublicShell`: white bar, no sidebar, one column (`max-w-3xl` by default). Sign-in and sign-up use `AuthFrame`: gradient ground, one white `max-w-4xl` card, brand panel left, form right at `lg`.

Z-index scale in use:

| Layer | Value |
|---|---|
| Base | auto |
| Sticky top bar | `z-30` |
| Card menu | `z-20` |
| Sidebar | `z-40` |

## 2. Components

Every component is built from tokens only. Shared class strings live in `src/lib/tone.ts` (`BTN`, `BTN_OUTLINE`, `BTN_SUCCESS`, `FIELD`, `LABEL`, `FOCUS`, `TONES`); use them rather than writing a second button. Icons come from `Icon` only (lucide, stroke 1.75, decorative unless given a `label`).

### 2.1 AppShell and SideNav

**Purpose** — the frame of every signed-in screen. Not for the invite page, policies or auth pages.

**Anatomy** — fixed gradient sidebar [logo, grouped nav links with icons, invite-link card] · sticky white top bar [menu toggle below `lg`, search field and button, bell with unpaid count, name/role, avatar, sign-out icon] · `main` on `--ground` with the footer. Nav groups and labels come from `app.nav.groups`; a group with a `role` shows only to that role (admin vs organizer). Unsigned visitors are redirected to `/sign-in`.

| State | Visual change | Tokens |
|---|---|---|
| Nav link default | White text, semibold | `--accent-ink` |
| Nav link hover | `--sidebar-bottom` at 25% behind | `--sidebar-bottom` |
| Nav link current (`aria-current="page"`) | `--sidebar-bottom` at 40% behind, bold | `--sidebar-bottom` |
| Nav link focus | 2px inset white outline | `--accent-ink` |
| Top-bar icon button | Hover shows `--ground` fill and `--ink` | `--ink-soft`, `--ground` |

### 2.2 FigureCard

**Purpose** — one headline number at the head of a page (upcoming meetups, replies, total to split, who has not paid).

**Anatomy** — white card, 4px left edge in a status colour · small uppercase label in that colour's text step · bold figure (optional inline progress bar) · optional caption · large faded icon at right.

| State | Visual change | Tokens |
|---|---|---|
| Default | As above; figure counts up when seen at `lively` | `--surface`, `TONES[tone]`, `--shadow-md` |

### 2.3 ChartCard

**Purpose** — every panel of the app: a titled card for a chart, list or form.

**Anatomy** — header strip on `--ground` with bold `--accent-text` title and an optional three-dot menu · body (`p-5` by default).

| State | Visual change | Tokens |
|---|---|---|
| Default | Header strip, `--shadow-md` | `--surface`, `--ground`, `--line` |
| Menu button hover | `--surface` fill, `--ink` icon | `--ink-soft` |
| Menu button focus | 2px accent outline, 2px offset | `--accent` |
| Menu open | List (`role="menu"`) under the button; Escape or an outside press closes it | `--surface`, `--shadow-md`, `--line` |
| Menu item hover | `--ground` fill | `--ground` |

### 2.4 StatusBadge

**Purpose** — a meetup's stage as a word plus a dot, never colour alone. Stages (`app.stage.*`): surveying (danger), locked (accent), ordering, splitting, settled (success); tone per stage comes from `stageOf`.

| State | Visual change | Tokens |
|---|---|---|
| Default | Uppercase 0.6875rem bold, tone tint at 15% with the tone's `-text` colour | `TONES[tone].badge` |

### 2.5 Buttons

**Purpose** — `BTN` is the one primary action per area; `BTN_OUTLINE` for secondary; `BTN_SUCCESS` for confirming a paid state.

**Sizes** — min height 36px (`min-h-9`), `px-3.5 py-1.5`, `text-body` semibold, radius `--radius-sm`. Icon buttons are 40×40.

| State | Visual change | Tokens |
|---|---|---|
| Default | Primary: accent fill, white text, `--shadow-sm`. Outline: surface fill, `--field-line` edge, ink text | `--accent`, `--accent-ink` |
| Hover | Primary: opacity 0.9. Outline: `--ground` fill | — |
| Focus | 2px `--accent` outline, 2px offset | `--accent` |
| Disabled | Opacity 0.5, not-allowed cursor | — |

### 2.6 Form field and label

**Purpose** — text input, select, note. `FIELD`: min height 40px, `--field-line` edge, `--radius-sm`, placeholder `--ink-soft`. `LABEL`: uppercase 0.6875rem bold `--ink-soft`. Money inputs show digits in the VND format with a trailing ₫ glyph.

| State | Visual change | Tokens |
|---|---|---|
| Default | As above | `--surface`, `--field-line` |
| Focus | 2px `--accent` outline, 2px offset | `--accent` |
| Disabled | `--ground` fill, not-allowed cursor (used when orders are locked) | `--ground` |

### 2.7 DrinkPicker (menu list, option pickers, cart)

**Purpose** — a person picks a drink, size (M/L), sugar (0/30/50/70/100%), ice (none/less/regular), a note (120 chars) and quantity (1–9), and sees only their own lines with a total. Others' lines are listed read-only with a lock icon.

| State | Visual change | Tokens |
|---|---|---|
| Menu row default | Ink text, price right-aligned tabular | `--ink` |
| Menu row hover | `--ground` fill | `--ground` |
| Menu row selected (`aria-checked`) | `--accent-soft` fill, bold, check icon | `--accent-soft`, `--accent-text` |
| Menu row focus | Accent outline | `--accent` |
| Locked (orders locked) | All pickers, note and Add disabled; a note card with a lock icon explains it; remove buttons hidden | `--ground`, `--line` |
| Cart empty | Dashed frame, coffee icon, sentence from `app.drinks.empty` | `--field-line` |

### 2.8 QrBox

**Purpose** — the transfer QR drawn from the payer's bank details; darkest ink on white with a quiet margin.

| State | Visual change | Tokens |
|---|---|---|
| Default | Square SVG up to 240px, `--line` border, `--status-ink` modules | `--surface` |
| Missing bank details | Dashed frame with QR icon and an explanation; never a made-up code | `--field-line`, `--ink-soft` |

### 2.9 AfterLaunch

**Purpose** — draws a feature that connects later (Google Calendar event and invites) in its place, unusable. Wraps its children in a disabled, inert fieldset at 55% opacity, greyscale, with a pill label (`site.soon`, "Coming soon") top right.

| State | Visual change | Tokens |
|---|---|---|
| Default | Dimmed, non-interactive, labelled | `--ink`, `--ground` |

### 2.10 Shells for pages outside the app

- **PublicShell** — white 70px bar with logo and an outline "Sign in" button, one-column `main`. Used by the invite page `/join/:code` and policies.
- **AuthFrame** — gradient ground, split white card; three promise rows each with an accent icon tile. Default state only.

### 2.11 Other components, by family

These reuse the tokens above and add no new ones; each has one drawn state (`default`) plus the control states of 2.5/2.6 where it holds a control: `Avatar` (initials, never stranger photos), `Logo`/`LogoMark`, `Rating`, `QuantityStepper`, `VariantPicker`, `Select`, `CopyButton`, `InviteCard`, `RoleCards`, `MeetupFigures`, `SurveyFigures`, `BillFigures`, `HabitFigures`, `BarChart`, `LineChart`, `RingChart`, `ProgressRows`, `StageLegend`, `SlotsCard`, `OrderTotals`, `PayersTable`, `DataTable`, `MeetupHistory`, `MeetupJourney`, `ReminderPrefs`, `RemindersCard`, `ContactDock`. The management kit (`components/ui` shadcn files and `components/admin`) styles the `/admin/data/*` tables under the `[data-dashboard]` scope.

## 3. Content and formatting

- Voice: short, plain, working-tool English; sentence case for headings, labels and buttons; small labels are uppercased by CSS, not typed in capitals.
- Money is VND, written `282.000 ₫` and right-aligned in tables; always through `formatPrice` in `src/lib/format.ts`, never `Intl` or a hand-built string in a component.
- Times are Vietnam time (GMT+7), 24-hour, dates `16/10/2026`; the site states it in `content.json` ("Times are Vietnam time (GMT+7). Amounts are in VND.").
- Every word is read from `content.json` by key (`<T k="…">`, `useContent`), so the owner can edit it in the Studio.
- Empty states say what is missing and give the next action (for example `app.drinks.empty`).
- Unpaid money is never shown as paid; the transfer QR points at the payer's own account and the app never holds money.

## 4. Known deviations

| Where | Deviation | Why it stands | Follow-up |
|---|---|---|---|
| Sidebar and sign-in ground | A blue gradient (`--sidebar-top` to `--sidebar-bottom`), which the AI-defaults list discourages as decoration | It is the SB Admin 2 template the owner picked; it is also the navigation's identity | None unless the owner asks |
| Accent hue | A blue-indigo accent (`#4A6DDA`) | Sampled from the template and darkened for 4.7:1 under white text | None |
| Stat row | Four-stat row at the top of pages | The owner's brief asks for it | None |
| `AfterLaunch` label | `text-xs` (0.75rem) and `bg-ink`/`text-ground` names, not `--size-small` | Scaffold component, frozen for stories | None |
| Management area | Second neutral palette under `[data-dashboard]` with a different blue (`#2563EB`) and 4px small radius | Scaffold's admin scope, reached only by admins | None |
| Controls at 36px | Buttons are `min-h-9` (36px), below the 44px target; icon buttons are 40px | Dashboard density; template look | Revisit if touch testing flags it |
| Sidebar link focus | Uses an inset white outline instead of the accent ring | The accent ring is invisible on the blue gradient | None |
| Hover-only affordance | Record picture zoom and the card tilt appear on hover only | Decoration only; nothing depends on it | None |
| `--ink-soft` on `--ground` | ≈4.7:1, close to the 4.5:1 floor | Already deepened from the template's 3.5:1 | Check after any palette edit in the Studio |

## 5. Change log

| Date | Change | Design PR |
|---|---|---|
| 2026-12-25 | First version, extracted from the design awaiting approval | #1 |
