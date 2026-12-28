import type { BillRow } from "./split-the-bill";

export interface BillPerson {
  /** The member's id, else the person key: what a row is named by on the page. */
  id: string;
  /** The server's identity of the person. */
  key: string;
  name: string;
  member?: string;
  /** What they ordered, in dong. */
  weight: number;
  /** The id of their payment row once a split is saved. */
  payment?: string;
}

/** Whatever is typed into a money box, as whole dong. */
export const digits = (s: string): number => Number(s.replace(/\D/g, "")) || 0;

export const personOf = (r: BillRow): BillPerson => ({
  id: r.member ?? r.person_key,
  key: r.person_key,
  name: r.name,
  member: r.member ?? undefined,
  weight: r.ordered_amount,
  payment: r.payment ?? undefined,
});
