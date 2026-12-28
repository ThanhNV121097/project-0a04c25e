import type { Row } from "../data";
import type { SplitMode } from "./split";

export type Stage = "surveying" | "locked" | "ordering" | "split" | "settled";
export type Size = "M" | "L";

/** What the server counts over ALL of a meetup's responses; N (invited_n) is max(invited, responses). */
export interface MeetupCounts {
  invited_n: number;
  responses: number;
  going: number;
  not_going: number;
  no_answer: number;
  waiting: number;
  drinks_ordered: number;
}

const NO_COUNTS: MeetupCounts = { invited_n: 0, responses: 0, going: 0, not_going: 0, no_answer: 0, waiting: 0, drinks_ordered: 0 };

/** A meetup's counts; a record that did not come with them reads as zero. */
export function countsOf(m: { counts?: MeetupCounts }): MeetupCounts {
  return m.counts ?? NO_COUNTS;
}

export interface Meetup extends Row {
  name: string;
  description: string;
  status: Stage;
  organizer: string;
  venue?: string;
  venue_options?: string[];
  slots: string[];
  chosen_slot?: string;
  date: string;
  invite_code: string;
  invited: number;
  guests: number;
  orders_locked: boolean;
  bill_total: number;
  bill_shipping: number;
  bill_discount: number;
  bill_tip: number;
  split_mode: SplitMode;
  paid_by: string;
  organizer_name?: string;
  venue_name?: string;
  venue_area?: string;
  counts?: MeetupCounts;
}

export interface Member extends Row {
  name: string;
  email?: string;
  avatar?: string;
  reminder_channel?: "email" | "zalo";
  bank_bin?: string;
  account_no?: string;
  account_name?: string;
}

export interface Venue extends Row {
  name: string;
  area: string;
  kind: string;
  notes: string;
}

export interface MenuItem extends Row {
  venue: string;
  name: string;
  kind: string;
  price_m: number;
  price_l?: number;
}

export interface Response extends Row {
  meetup: string;
  member?: string;
  name: string;
  rsvp: "going" | "not_going" | "pending";
  free_slots: string[];
  area: string;
  budget: number;
  favourites: string;
  allergies: string;
  /** Present only for the answer's owner, the meetup's Organizer and an Admin. */
  reminder_contact?: string;
}

export interface Order extends Row {
  meetup: string;
  member?: string;
  name: string;
  item: string;
  size: Size;
  sugar: string;
  ice: string;
  note: string;
  qty: number;
  /** What the server priced the line at, from the menu at the time. */
  amount?: number;
}

export interface Payment extends Row {
  meetup: string;
  member?: string;
  name: string;
  amount: number;
  status: "unpaid" | "paid";
  paid_at?: string;
}

export interface Bank extends Row {
  name: string;
  bin: string;
}

export type Tone = "accent" | "success" | "info" | "warning" | "danger" | "secondary";

/** The stages of a meetup, each in its own status colour and how far along it is. */
export const STAGES: readonly { key: Stage; pct: number; tone: Tone }[] = [
  { key: "surveying", pct: 20, tone: "danger" },
  { key: "locked", pct: 40, tone: "warning" },
  { key: "ordering", pct: 60, tone: "accent" },
  { key: "split", pct: 80, tone: "info" },
  { key: "settled", pct: 100, tone: "success" },
];

export function stageOf(key: string) {
  return STAGES.find((s) => s.key === key) ?? STAGES[0];
}

export interface SlotTally {
  slot: string;
  free: number;
  names: string[];
  pct: number;
}

/** For each proposed slot, who said they are free. Someone who is not going does not count. */
export function tallySlots(slots: readonly string[], responses: readonly Response[]): SlotTally[] {
  const people = responses.filter((r) => r.rsvp !== "not_going");
  const base = Math.max(1, people.length);
  return slots.map((slot) => {
    const who = people.filter((r) => (r.free_slots ?? []).includes(slot));
    return { slot, free: who.length, names: who.map((r) => r.name), pct: Math.round((100 * who.length) / base) };
  });
}

/** The slot most people are free at; a tie goes to the earlier one. */
export function bestSlot(tally: readonly SlotTally[]): SlotTally | undefined {
  return [...tally].sort((a, b) => b.free - a.free || a.slot.localeCompare(b.slot))[0];
}

export function unitPrice(item: MenuItem | undefined, size: Size): number {
  if (!item) return 0;
  return size === "L" ? item.price_l ?? item.price_m : item.price_m;
}

export function lineTotal(o: Order, item: MenuItem | undefined): number {
  return unitPrice(item, o.size) * (o.qty || 1);
}

export function indexById<T extends { id: string }>(rows: readonly T[]): Record<string, T> {
  return Object.fromEntries(rows.map((r) => [r.id, r]));
}

export interface PersonTotal {
  key: string;
  name: string;
  count: number;
  total: number;
}

export function totalsByPerson(orders: readonly Order[], menu: Record<string, MenuItem>): PersonTotal[] {
  const out = new Map<string, PersonTotal>();
  for (const o of orders) {
    const key = o.member || o.name;
    const row = out.get(key) ?? { key, name: o.name, count: 0, total: 0 };
    row.count += o.qty || 1;
    row.total += lineTotal(o, menu[o.item]);
    out.set(key, row);
  }
  return [...out.values()].sort((a, b) => b.total - a.total || a.name.localeCompare(b.name));
}

export interface ItemTotal {
  item: MenuItem;
  sizeM: number;
  sizeL: number;
  qty: number;
  total: number;
}

export function totalsByItem(orders: readonly Order[], menu: Record<string, MenuItem>): ItemTotal[] {
  const out = new Map<string, ItemTotal>();
  for (const o of orders) {
    const item = menu[o.item];
    if (!item) continue;
    const row = out.get(item.id) ?? { item, sizeM: 0, sizeL: 0, qty: 0, total: 0 };
    const n = o.qty || 1;
    if (o.size === "L") row.sizeL += n;
    else row.sizeM += n;
    row.qty += n;
    row.total += lineTotal(o, item);
    out.set(item.id, row);
  }
  return [...out.values()].sort((a, b) => b.qty - a.qty || a.item.name.localeCompare(b.item.name));
}

export function orderTotal(orders: readonly Order[], menu: Record<string, MenuItem>): number {
  return orders.reduce((s, o) => s + lineTotal(o, menu[o.item]), 0);
}

/** Replaces {name}-style holes in a sentence that lives in content.json. */
export function fill(template: string, vars: Record<string, string | number>): string {
  return template.replace(/\{(\w+)\}/g, (whole, key: string) => (key in vars ? String(vars[key]) : whole));
}
