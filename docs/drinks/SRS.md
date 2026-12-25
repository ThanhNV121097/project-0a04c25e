# SRS — Drink orders

Module: `drinks`
Design: [View the approved design](http://localhost:9403)
Design system: `design/design-system.md`

## 1. Purpose

Each person picks drinks from the locked café's menu with size, sugar, ice, quantity and a note; the Organizer sees totals by person and by drink and locks the orders. Without it the bill cannot be split by what each person ordered.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Guest | Answered Going via the invite link | Add, change and remove only their own drinks until orders are locked |
| Member | Signed-in account | Same, on `/drinks` and on the invite page |
| Organizer | Organises the meetup | Everything a Member may, plus see all orders and totals, add drinks to the venue's menu, press "Lock orders" |
| Admin | Operator | Edit any order or menu item in the management area |

## 3. Scope

**In scope**

- Drink orders: pick drinks, own-order edit, totals and lock orders

**Out of scope**

- Which café is chosen — `survey`.
- Splitting the money and the QR — `billing`.
- Paying for drinks online or delivery of drinks — the venue handles it; the policy page says Chốt Dashboard delivers nothing.
- A separate shopping-cart drawer: the design's "Your order" card is the cart.

## 4. Functional requirements

### 4.1 Drink orders: pick drinks, own-order edit, totals and lock orders

**Requirement DRNK-001 — Drinks page**

*As an* Organizer or Member, *I want* a page for one meetup's drinks, *so that* I can order and watch the group.

Behaviour:

1. `/drinks` has the title "Drinks", a "Choose a meetup" selector (`?m=` first, else the first ordering or locked meetup, else the newest), and, for the organizer while orders are open, a "Lock orders" button with the hint "After you lock, nobody can add, change or remove a drink."
2. With no meetup the card "No meetup to order for" says "Start a meetup, lock the café, and the menu appears here."
3. A meetup with no café shows the card "No café yet": "Drinks come from the café's menu. Lock the time and café on the Survey page first."
4. Otherwise four figures show: "Drinks ordered" (sum of quantities), "Order total" (VND), "People who ordered" ("done / going") with a progress bar, and "Still to order" (the count of people Going who have not ordered, with their names, or "Everyone has ordered").
5. When orders are locked the line "Orders are locked" with a lock icon shows above the figures.
6. A caption under the totals reads "Lines ordered: n. Each person edits only their own lines."

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No meetups | `/drinks` opens | "No meetup to order for" and its line show |
| AC-2 | A meetup with no café | `/drinks?m=<id>` opens | "No café yet" and its line show and no picker |
| AC-3 | 5 Going, 3 have ordered | The page opens | "People who ordered" reads "3 / 5" and "Still to order" reads 2 with both names |
| AC-4 | All Going have ordered | The page opens | "Still to order" reads 0 and "Everyone has ordered" |
| AC-5 | Orders of 2 × 45.000 ₫ and 1 × 50.000 ₫ | The page opens | "Drinks ordered" is 3 and "Order total" is `140.000 ₫` |
| AC-6 | The viewer is the organizer, orders open | The title row renders | "Lock orders" and the hint show |
| AC-7 | The viewer is not the organizer | The title row renders | No "Lock orders" button |
| AC-8 | Six orders | The page renders | The caption reads "Lines ordered: 6. Each person edits only their own lines." |

**Requirement DRNK-002 — Pick a drink**

*As a* Guest or Member who is Going, *I want* to choose a drink and how I like it, *so that* the right cup is made.

Behaviour:

1. The card "Pick a drink" lists the café's menu as radio rows (name and the size-M price); the first is selected by default.
2. For the selected drink the controls are: "Size" M or L, each shown with its price (`M · 45.000 ₫`); "Sugar" 0%, 30%, 50%, 70%, 100% (default 50%); "Ice" No ice, Less ice, Regular ice (default Regular ice); "Note for the barista" (≤ 120); a quantity stepper from 1 to 9; and "Add to my order".
3. A café with no menu shows "This café has no menu yet. The organizer can add drinks under Order totals."
4. The server prices every line from the menu item's price for the chosen size times the quantity; a price sent by the client is ignored.
5. The card "Your order" lists the person's lines (quantity × name, "size · sugar% · ice · note", line price) with a remove button "Remove this drink", the empty state "Nothing yet. Pick a drink on the left.", and "Your total" in VND (test id `my-total`).
6. The same picker is used on the invite page in a stacked layout (with no "What the group ordered" list).
7. A person who answered Not going cannot order: the invite page shows no picker and the server refuses with 403.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A café with 4 menu items | The picker renders | 4 radio rows show with M prices and the first is selected |
| AC-2 | The first drink at M 45.000 ₫, L 52.000 ₫ | "L" is chosen | The size button reads `L · 52.000 ₫` |
| AC-3 | Drink, size M, sugar 50, ice regular, qty 2 | "Add to my order" is pressed | "Your order" shows "2 × <drink>" and "M · 50% · Regular ice" and the line `90.000 ₫`, "Your total" `90.000 ₫` |
| AC-4 | A request that sends a price of 1 | It is posted | The stored line's amount is the menu price × quantity |
| AC-5 | A note of 121 characters | It is posted | Refused naming `note` |
| AC-6 | Quantity stepper at 9 | The plus is pressed | It stays at 9 |
| AC-7 | Empty menu | The picker renders | "This café has no menu yet. The organizer can add drinks under Order totals." |
| AC-8 | No lines | "Your order" renders | The dashed "Nothing yet. Pick a drink on the left." shows |
| AC-9 | A line | "Remove this drink" is pressed | The line disappears and the total drops |
| AC-10 | RSVP Not going | A drink is posted | 403 |
| AC-11 | The invite page | The picker renders | The picker and "Your order" are stacked with no list of others |

**Requirement DRNK-003 — Only your own order, and the lock**

*As a* person ordering, *I want* nobody else to change my drinks, *so that* the bill is fair.

Behaviour:

1. A Guest (personal token) or Member creates, changes and deletes only lines that are their own; the server answers 403 for another person's line. The Organizer and Admin can read all lines.
2. On `/drinks` the card "Your order" has beside it "What the group ordered": other people's lines, read-only, each with a lock icon "Only this person can change their order".
3. When the Organizer presses "Lock orders" the meetup's orders become locked (and a Locked meetup becomes Ordering; a Locked meetup also becomes Ordering as soon as its first drink is added, so a meetup can be Ordering with orders still open). From then every create, change and delete is refused with the message "Orders are locked. Ask the organizer if something has to change."; in the UI the menu rows, option pickers, note, stepper and "Add to my order" are disabled, the remove buttons are hidden and the card shows that sentence with a lock icon.
4. Locking is final in the design: no unlock control is drawn.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A line of person A | Person B tries to change or delete it | 403 and it is unchanged |
| AC-2 | `/drinks` for a meetup with 3 people's orders | The page opens | "What the group ordered" shows the others' lines with lock icons |
| AC-3 | The Organizer | "Lock orders" is pressed | "Orders are locked" shows, the stage is Ordering, and the button disappears |
| AC-4 | Orders are locked | A guest posts a drink | Refused with a message naming that orders are locked |
| AC-5 | Orders are locked | The picker renders | All controls are disabled, remove buttons are absent and the lock sentence shows |
| AC-6 | A meetup with no café | "Lock orders" is requested | Refused |
| AC-7 | A non-organizer | The lock is requested directly | 403 |

**Requirement DRNK-004 — Order totals**

*As an* Organizer, *I want* totals by person and by drink, *so that* I can place the order and split the bill.

Behaviour:

1. The card "Order totals" has tabs "By person", "By drink" and "Menu".
2. "By person": a row per person with their avatar, drinks count and amount; "By drink": a row per drink with its M count, L count, quantity and amount; each table ends with "Everything ordered" and the grand total in VND. With no orders: "Nobody has ordered yet."
3. The grand total equals the sum of all lines, each priced from the menu at its size.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Linh 2 drinks 90.000 ₫, Tuan 1 drink 52.000 ₫ | "By person" opens | Two rows with those counts and amounts and the grand total `142.000 ₫` |
| AC-2 | Three lines of one drink: M×1, M×2, L×1 | "By drink" opens | M 3, L 1, quantity 4 |
| AC-3 | No orders | The tab opens | "Nobody has ordered yet." |
| AC-4 | Any orders | Both tabs are compared | The grand totals are equal |
| AC-5 | The tabs | The page renders | "By person", "By drink" and "Menu" are present |

**Requirement DRNK-005 — Add a drink to the menu**

*As an* Organizer, *I want* to add a missing drink, *so that* people can order it.

Behaviour:

1. On the "Menu" tab the venue's drinks are listed with "M <price> · L <price>". The Organizer of that meetup, when the café is set, sees fields "Drink" (≤ 80), "Size M" and "Size L" (digits only, ≤ 7) and the button "Add to menu"; a name or an M price of 0 adds nothing. Anyone else sees "The organizer keeps this menu up to date."
2. Only the organizer of a meetup using the venue may add to its menu, and only for a venue they added themselves; other venues' menus are changed by an Admin.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The Organizer, the venue added by them | "Matcha latte", M 55000, L 65000 are added | The drink appears in the menu list and in the picker |
| AC-2 | A name but M price empty | "Add to menu" is pressed | Nothing is added |
| AC-3 | A non-organizer | The Menu tab opens | "The organizer keeps this menu up to date." shows and no form |
| AC-4 | A venue not added by this Organizer | The add is posted | 403 |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Quantity outside 1–9; size not M or L; sugar or ice outside the lists | Refused with 422 naming the field |
| Boundary | Note at 120 and 121 characters | Accepted, then refused |
| Not found | A menu item or meetup that does not exist | Refused with 404 |
| Not permitted | Another person's line; Not going; non-organizer lock | 403 with a message |
| Conflict | An order is submitted at the moment orders lock | The server decides: accepted if before the lock, else refused with the locked message |
| Upstream failure | Save fails | The error message is shown and the cart is unchanged |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| meetup | ref | yes | The invite's meetup |
| member / name | ref / text | yes | Owner of the line; name ≤ 80 |
| item | ref menu item | yes | From the locked café's menu |
| size | M or L | yes | Priced from `price_m` or `price_l` |
| sugar | 0, 30, 50, 70, 100 | yes | |
| ice | none, less, regular | yes | |
| note | text | no | ≤ 120 |
| qty | number | yes | 1–9 |
| orders_locked | bool on meetup | yes | Set by "Lock orders" |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Drinks | `/drinks`: figures, picker, order totals | DRNK-001 … DRNK-005 | default, no meetup, no café, orders locked |
| Drink picker on the invite page | `DrinkPicker` stacked | DRNK-002, DRNK-003 | default, locked |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Localisation | Money `45.000 ₫`; sizes and options as listed |
| Accessibility | Menu is a radio group; option groups labelled; disabled state visible |
| Performance | Adding a line is reflected in "Your total" within 1 s on a local server |

## 7. Dependencies and assumptions

- **Depends on:** `survey` (locked café), `data` (orders and menu_items), `auth`.
- **Assumption:** the design's "Lock orders" also moves a Locked meetup to Ordering.

| Open question | Proposed default | Who decides |
|---|---|---|
| Can the Organizer unlock orders by mistake? The design has no control | No unlock; an Admin can edit `orders_locked` in the management area | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Drink orders: pick drinks, own-order edit, totals and lock orders | DRNK-001 … DRNK-005 | `test-cases/drink-orders.md` |
