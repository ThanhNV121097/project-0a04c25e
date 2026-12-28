import { collections, deleteRecord, saveRecord } from "../../data";
import type { Meetup, MenuItem, Order, Response, Size } from "../meetup";

/**
 * Mock of the orders API: the rules the server will enforce, so the screens meet
 * its refusals now. Deleted by the backend step, which brings src/lib/drink-orders.ts.
 */
export type OrderFailure = "locked" | "not_going" | "invalid" | "forbidden";

export class OrderError extends Error {
  readonly code: OrderFailure;
  constructor(code: OrderFailure) {
    super(code);
    this.code = code;
  }
}

export interface Who { member?: string; name: string }
export interface OrderDraft { item: string; size: Size; sugar: string; ice: string; note: string; qty: number }

const SUGAR = ["0", "30", "50", "70", "100"];
const ICE = ["none", "less", "regular"];

function rows<T>(name: string): T[] {
  return (collections()[name] ?? []) as unknown as T[];
}

const owns = (o: Order, who: Who) => (who.member ? o.member === who.member : o.name === who.name);

function liveMeetup(id: string): Meetup {
  const m = rows<Meetup>("meetups").find((r) => r.id === id);
  if (!m) throw new OrderError("invalid");
  return m;
}

function check(meetup: Meetup, d: OrderDraft) {
  const dish = rows<MenuItem>("menu_items").find((m) => m.id === d.item && m.venue === meetup.venue);
  const ok = dish && Number.isInteger(d.qty) && d.qty >= 1 && d.qty <= 9 && (d.size === "M" || d.size === "L")
    && SUGAR.includes(d.sugar) && ICE.includes(d.ice) && d.note.length <= 120;
  if (!ok) throw new OrderError("invalid");
}

/** Adds a line for this person. The first drink on a Locked meetup moves it to Ordering. */
export async function addOrder(meetupId: string, who: Who, draft: OrderDraft): Promise<void> {
  const meetup = liveMeetup(meetupId);
  if (meetup.orders_locked) throw new OrderError("locked");
  const away = rows<Response>("responses").some((r) => r.meetup === meetupId && r.rsvp === "not_going" && (who.member ? r.member === who.member : r.name === who.name));
  if (away) throw new OrderError("not_going");
  check(meetup, draft);
  await saveRecord("orders", { id: "", meetup: meetupId, member: who.member, name: who.name, ...draft, _source: "owner" });
  if (meetup.status === "locked") await saveRecord("meetups", { ...meetup, status: "ordering" });
}

/** Removes one of this person's own lines; someone else's is refused. */
export async function removeOrder(order: Order, who: Who): Promise<void> {
  if (liveMeetup(order.meetup).orders_locked) throw new OrderError("locked");
  if (!owns(order, who)) throw new OrderError("forbidden");
  await deleteRecord("orders", order.id);
}

/** The organizer's "Lock orders": final, and it needs a café. */
export async function lockOrders(meetupId: string, memberId: string): Promise<void> {
  const meetup = liveMeetup(meetupId);
  if (meetup.organizer !== memberId) throw new OrderError("forbidden");
  if (!meetup.venue) throw new OrderError("invalid");
  await saveRecord("meetups", { ...meetup, orders_locked: true, status: meetup.status === "locked" ? "ordering" : meetup.status });
}

/** The organizer adds a drink to the café's menu. A name with no M price adds nothing. */
export async function addMenuItem(meetupId: string, memberId: string, dish: { name: string; priceM: number; priceL?: number }): Promise<void> {
  const meetup = liveMeetup(meetupId);
  if (meetup.organizer !== memberId || !meetup.venue) throw new OrderError("forbidden");
  if (!dish.name.trim() || !(dish.priceM > 0)) throw new OrderError("invalid");
  await saveRecord("menu_items", { id: "", venue: meetup.venue, name: dish.name.trim(), kind: "other", price_m: dish.priceM, price_l: dish.priceL || undefined, _source: "owner" });
}
