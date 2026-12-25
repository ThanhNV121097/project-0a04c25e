import { totalsByPerson, type MenuItem, type Order, type Payment, type Response } from "./meetup";

export interface BillPerson {
  id: string;
  name: string;
  member?: string;
  /** What they ordered, in dong. */
  weight: number;
}

/** Whatever is typed into a money box, as whole dong. */
export const digits = (s: string): number => Number(s.replace(/\D/g, "")) || 0;

/**
 * Who shares the bill: everybody who ordered (weighted by what they ordered),
 * then anybody already on the payment list, then anybody who said they were
 * going and ordered nothing.
 */
export function buildPeople(orders: readonly Order[], menuBy: Record<string, MenuItem>, payments: readonly Payment[], responses: readonly Response[]): BillPerson[] {
  const out = new Map<string, BillPerson>();
  for (const p of totalsByPerson(orders, menuBy)) {
    out.set(p.key, { id: p.key, name: p.name, member: orders.find((o) => (o.member || o.name) === p.key)?.member, weight: p.total });
  }
  for (const p of payments) {
    const id = p.member || p.name;
    if (!out.has(id)) out.set(id, { id, name: p.name, member: p.member, weight: 0 });
  }
  for (const r of responses) {
    const id = r.member || r.name;
    if (r.rsvp === "going" && !out.has(id)) out.set(id, { id, name: r.name, member: r.member, weight: 0 });
  }
  return [...out.values()];
}
