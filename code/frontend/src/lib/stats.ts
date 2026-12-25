import { grandTotal } from "./split";
import type { Meetup, MenuItem, Member, Order, Payment, Response, Venue } from "./meetup";

const sum = (xs: readonly number[]) => xs.reduce((s, x) => s + x, 0);
const OPEN: readonly string[] = ["surveying", "locked", "ordering"];

export interface Overview {
  upcoming: Meetup[];
  answered: number;
  invited: number;
  toSplit: number;
  owed: number;
  unpaid: Payment[];
}

/** The four figures at the head of the overview, worked out from the records. */
export function overview(meetups: readonly Meetup[], responses: readonly Response[], payments: readonly Payment[], today: string): Overview {
  const upcoming = meetups.filter((m) => OPEN.includes(m.status) && m.date >= today).sort((a, b) => a.date.localeCompare(b.date));
  const ids = new Set(upcoming.map((m) => m.id));
  const splitting = new Set(meetups.filter((m) => m.status === "split").map((m) => m.id));
  const open = payments.filter((p) => splitting.has(p.meetup));
  const unpaid = open.filter((p) => p.status === "unpaid");
  return {
    upcoming,
    answered: responses.filter((r) => ids.has(r.meetup)).length,
    invited: sum(upcoming.map((m) => m.invited || 0)),
    toSplit: sum(open.map((p) => p.amount)),
    owed: sum(unpaid.map((p) => p.amount)),
    unpaid,
  };
}

export interface Point {
  label: string;
  value: number;
}

/** What the group spent each month, from the bills, oldest first. `months` are the twelve month names. */
export function monthlySpend(meetups: readonly Meetup[], months: readonly string[]): Point[] {
  const byMonth = new Map<string, number>();
  for (const m of meetups) {
    if (!(m.bill_total > 0) || !m.date) continue;
    const key = m.date.slice(0, 7);
    byMonth.set(key, (byMonth.get(key) ?? 0) + grandTotal({ total: m.bill_total, shipping: m.bill_shipping || 0, discount: m.bill_discount || 0, tip: m.bill_tip || 0 }));
  }
  return [...byMonth.keys()].sort().map((key) => ({ label: months[Number(key.slice(5, 7)) - 1] ?? key, value: byMonth.get(key) ?? 0 }));
}

/** Meetups started per month, for the admin line. */
export function monthlyCount(meetups: readonly Meetup[], months: readonly string[]): Point[] {
  const byMonth = new Map<string, number>();
  for (const m of meetups) {
    if (!m.date) continue;
    const key = m.date.slice(0, 7);
    byMonth.set(key, (byMonth.get(key) ?? 0) + 1);
  }
  return [...byMonth.keys()].sort().map((key) => ({ label: months[Number(key.slice(5, 7)) - 1] ?? key, value: byMonth.get(key) ?? 0 }));
}

function count<T>(items: readonly T[], keyOf: (t: T) => string | undefined): Point[] {
  const out = new Map<string, number>();
  for (const t of items) {
    const k = keyOf(t);
    if (k) out.set(k, (out.get(k) ?? 0) + 1);
  }
  return [...out.entries()].map(([label, value]) => ({ label, value })).sort((a, b) => b.value - a.value || a.label.localeCompare(b.label));
}

const hourOf = (slot: string) => `${slot.slice(11, 13)}:00`;

/** The hours people say they are free, plus the hours past meetups actually started. */
export function freeHours(responses: readonly Response[], meetups: readonly Meetup[]): Point[] {
  const slots = [
    ...responses.flatMap((r) => r.free_slots ?? []),
    ...meetups.filter((m) => m.status === "settled" || m.status === "split").map((m) => m.chosen_slot ?? ""),
  ].filter(Boolean);
  return count(slots, hourOf).sort((a, b) => a.label.localeCompare(b.label));
}

/** The hour most meetups started at. */
export function usualStart(meetups: readonly Meetup[]): string {
  return count(meetups.filter((m) => m.chosen_slot), (m) => hourOf(m.chosen_slot ?? ""))[0]?.label ?? "";
}

export function topDrinks(orders: readonly Order[], menu: Record<string, MenuItem>, max = 5): Point[] {
  return count(orders, (o) => menu[o.item]?.name).slice(0, max);
}

/** How often the group has been to each venue, among meetups that happened. */
export function venueVisits(meetups: readonly Meetup[], venues: Record<string, Venue>): Point[] {
  return count(meetups.filter((m) => (m.status === "settled" || m.status === "split") && m.venue), (m) => venues[m.venue ?? ""]?.name);
}

export interface PayerRow {
  member: Member;
  paid: number;
  owes: number;
}

/** Who usually picks up the bill, and who still owes. */
export function payerRows(meetups: readonly Meetup[], payments: readonly Payment[], members: readonly Member[]): PayerRow[] {
  const happened = meetups.filter((m) => m.status === "settled" || m.status === "split");
  return members
    .map((member) => ({
      member,
      paid: happened.filter((m) => m.paid_by === member.id).length,
      owes: sum(payments.filter((p) => p.member === member.id && p.status === "unpaid").map((p) => p.amount)),
    }))
    .filter((r) => r.paid > 0 || r.owes > 0)
    .sort((a, b) => b.paid - a.paid || b.owes - a.owes);
}
