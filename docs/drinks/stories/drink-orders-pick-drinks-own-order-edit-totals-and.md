# Story — Drink orders: pick drinks, own-order edit, totals and lock orders

Module: `drinks` · SRS: `docs/drinks/SRS.md` (DRNK-001 … DRNK-005)

## User story

As a Guest or Member who is Going, I want to pick drinks from the locked café's menu with size, sugar, ice, quantity and a note and change only my own lines, and as the Organizer I want totals by person and by drink, a way to add a missing drink, and a "Lock orders" button, so that the right cups are made and the bill can be split by what each person ordered.

## In scope

- `/drinks` page: title, "Choose a meetup" selector, "Lock orders" button and hint (organizer, orders open), empty states ("No meetup to order for", "No café yet"), four figures, locked line, caption.
- `DrinkPicker` component (menu radio rows, Size/Sugar/Ice/Note/quantity, "Add to my order", "Your order" card with remove and `my-total`), exported so the invite page story mounts it in a stacked layout.
- "What the group ordered" read-only list with lock icons.
- `OrderTotals` card with tabs "By person", "By drink", "Menu"; organizer's "Add to menu" form.
- Backend: order create/change/delete limited to the line's owner (guest personal token or signed-in member), server-side pricing from `menu_items`, Not-going refusal, lock endpoint, totals, organizer add-to-menu for a venue they added.
- Replace the story's mock with the API client `src/lib/drink-orders.ts`.

## Out of scope

- Choosing the café (survey module) and the invite page file itself (invite-page story; this story only exposes `DrinkPicker`).
- Splitting money and QR (billing); online payment or delivery of drinks.
- A separate cart drawer; the "Your order" card is the cart.
- Unlock control: none (an Admin edits `orders_locked` in the management area).
- Admin editing screens (scaffold management area).
- Order-based stats (habits module).

## UI scope

Screens: Drinks (`/drinks`) in states default, no meetup, no café, orders locked; DrinkPicker on the invite page (stacked, default and locked). Built from existing design tokens and components (`FigureCard`, `ChartCard`, `QuantityStepper`, `Avatar`, `Icon`); money through `formatPrice`; words via `content.json`.

## Acceptance criteria

SC-1 [DRNK-001 AC-1]: With no meetups, `/drinks` shows "No meetup to order for" and "Start a meetup, lock the café, and the menu appears here."
SC-2 [DRNK-001 AC-2]: A meetup with no café shows "No café yet" with its line and no picker.
SC-3 [DRNK-001 AC-3]: With 5 Going and 3 ordered, "People who ordered" reads "3 / 5" with a progress bar and "Still to order" reads 2 with both names.
SC-4 [DRNK-001 AC-4]: When all Going have ordered, "Still to order" reads 0 and "Everyone has ordered".
SC-5 [DRNK-001 AC-5]: Orders of 2 × 45.000 ₫ and 1 × 50.000 ₫ give "Drinks ordered" 3 and "Order total" `140.000 ₫`.
SC-6 [DRNK-001 AC-6]: The organizer, with orders open, sees "Lock orders" and the hint "After you lock, nobody can add, change or remove a drink."
SC-7 [DRNK-001 AC-7]: A non-organizer sees no "Lock orders" button.
SC-8 [DRNK-001 AC-8]: With six orders the caption reads "Lines ordered: 6. Each person edits only their own lines."
SC-9 [DRNK-001 AC-1]: The selector uses `?m=` first, else the first ordering or locked meetup, else the newest.
SC-10 [DRNK-001 AC-6]: When orders are locked the line "Orders are locked" with a lock icon shows above the figures.
SC-11 [DRNK-002 AC-1]: A café with 4 menu items shows 4 radio rows with M prices and the first selected.
SC-12 [DRNK-002 AC-2]: Choosing "L" makes the size button read `L · 52.000 ₫` for a drink at L 52.000 ₫.
SC-13 [DRNK-002 AC-3]: Drink, size M, sugar 50, ice regular, qty 2 and "Add to my order" shows "2 × <drink>", "M · 50% · Regular ice", line `90.000 ₫` and "Your total" `90.000 ₫`.
SC-14 [DRNK-002 AC-4]: A request sending a price of 1 stores an amount of menu price × quantity.
SC-15 [DRNK-002 AC-5]: A note of 120 characters is accepted and 121 is refused with 422 naming `note`.
SC-16 [DRNK-002 AC-6]: The quantity stepper stays at 9 when plus is pressed, and a quantity outside 1–9, a size not M/L, or sugar/ice outside the lists is refused with 422 naming the field.
SC-17 [DRNK-002 AC-7]: A café with an empty menu shows "This café has no menu yet. The organizer can add drinks under Order totals."
SC-18 [DRNK-002 AC-8]: With no lines "Your order" shows the dashed "Nothing yet. Pick a drink on the left."
SC-19 [DRNK-002 AC-9]: "Remove this drink" removes the line and the total drops.
SC-20 [DRNK-002 AC-10]: A person who answered Not going gets 403 on posting a drink and sees no picker on the invite page.
SC-21 [DRNK-002 AC-11]: On the invite page the picker and "Your order" are stacked with no list of others.
SC-22 [DRNK-002 AC-3]: If saving fails, the error message shows and the cart is unchanged.
SC-23 [DRNK-003 AC-1]: Person B changing or deleting person A's line gets 403 and the line is unchanged.
SC-24 [DRNK-003 AC-2]: `/drinks` for a meetup with 3 people's orders shows "What the group ordered" with others' lines read-only and lock icons "Only this person can change their order".
SC-25 [DRNK-003 AC-3]: The organizer pressing "Lock orders" shows "Orders are locked", the stage becomes Ordering and the button disappears.
SC-26 [DRNK-003 AC-4]: When locked, a post is refused with "Orders are locked. Ask the organizer if something has to change." for create, change and delete.
SC-27 [DRNK-003 AC-5]: When locked, menu rows, pickers, note, stepper and "Add to my order" are disabled, remove buttons are absent and the lock sentence shows.
SC-28 [DRNK-003 AC-6]: "Lock orders" on a meetup with no café is refused.
SC-29 [DRNK-003 AC-7]: A non-organizer requesting the lock directly gets 403.
SC-30 [DRNK-003 AC-3]: Adding the first drink to a Locked meetup moves it to Ordering with orders still open.
SC-31 [DRNK-004 AC-1]: "By person" with Linh 2 drinks 90.000 ₫ and Tuan 1 drink 52.000 ₫ shows two rows with counts and amounts and "Everything ordered" `142.000 ₫`.
SC-32 [DRNK-004 AC-2]: "By drink" for lines M×1, M×2, L×1 shows M 3, L 1, quantity 4.
SC-33 [DRNK-004 AC-3]: With no orders the tab shows "Nobody has ordered yet."
SC-34 [DRNK-004 AC-4]: The grand totals of both tabs are equal and equal the sum of lines priced from the menu.
SC-35 [DRNK-004 AC-5]: Tabs "By person", "By drink" and "Menu" are present.
SC-36 [DRNK-005 AC-1]: The organizer, for a venue they added, adds "Matcha latte", M 55000, L 65000; it appears in the Menu list ("M 55.000 ₫ · L 65.000 ₫") and in the picker.
SC-37 [DRNK-005 AC-2]: A name with an empty or 0 M price adds nothing.
SC-38 [DRNK-005 AC-3]: A non-organizer sees "The organizer keeps this menu up to date." and no form.
SC-39 [DRNK-005 AC-4]: Posting an add to a venue not added by this organizer gets 403.
SC-40 [DRNK-001 AC-1]: A nonexistent meetup or menu item is refused with 404.

## Assumptions

- Lock is final; no unlock control. Locking requires a café.
- The server decides a race at lock time: an order accepted before the lock stands, after is refused.
- Guests with a personal token are rate limited per address as other public writes (20/hour); signed-in members are not.

## Dependencies

- Depends on "Site data from the database" (orders, menu_items, venues tables).
- Depends on "Sign up and sign-in: accounts and roles".
- Depends on "Invite page: guest survey answers, RSVP and reminder choice: responses" (personal token, RSVP).
- Depends on "Survey results by time slot and lock final time and venue" (locked café).
- No external keys or accounts.
