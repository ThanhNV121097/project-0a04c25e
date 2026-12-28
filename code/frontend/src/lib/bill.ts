import { totalsByPerson, type MenuItem, type Member, type Order, type Payment, type Response, type Stage } from "./meetup";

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
 * going and ordered nothing. The one who paid the venue always has a row,
 * even with nothing ordered.
 */
export function buildPeople(orders: readonly Order[], menuBy: Record<string, MenuItem>, payments: readonly Payment[], responses: readonly Response[], payer?: Member): BillPerson[] {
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
  if (payer && !out.has(payer.id)) out.set(payer.id, { id: payer.id, name: payer.name, member: payer.id, weight: 0 });
  return [...out.values()];
}

/** Everybody paid means settled; one unmarked puts it back to splitting. */
export const stageAfter = (paid: number, people: number): Stage => (people > 0 && paid >= people ? "settled" : "split");
