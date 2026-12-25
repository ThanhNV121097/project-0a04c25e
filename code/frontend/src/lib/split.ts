/**
 * How a bill is shared. Money is whole dong; each friend's share is rounded to
 * `step` (1.000 ₫) and the person who paid takes the rounding, so the shares
 * always add up to what was actually spent.
 */
export type SplitMode = "by_order" | "equal" | "custom";

export interface Bill {
  total: number;
  shipping: number;
  discount: number;
  tip: number;
}

export interface Person {
  id: string;
  /** What they ordered, in dong — the weight of their share. */
  weight: number;
  /** What the organizer typed for them, in custom mode. */
  custom?: number;
}

export interface Split {
  grand: number;
  shares: Record<string, number>;
  assigned: number;
  /** Grand total minus what is assigned: 0 when the split is complete. */
  left: number;
}

export function grandTotal(b: Bill): number {
  return Math.max(0, Math.round(b.total + b.shipping - b.discount + b.tip));
}

export function splitBill(bill: Bill, people: readonly Person[], mode: SplitMode, payerId = "", step = 1000): Split {
  const grand = grandTotal(bill);
  const n = people.length;
  const shares: Record<string, number> = {};
  if (n === 0) return { grand, shares, assigned: 0, left: grand };

  if (mode === "custom") {
    for (const p of people) shares[p.id] = Math.max(0, Math.round(p.custom ?? 0));
  } else {
    const weightSum = people.reduce((s, p) => s + Math.max(0, p.weight), 0);
    const byOrder = mode === "by_order" && weightSum > 0;
    // Discount and tip follow what each person ordered; shipping is shared equally.
    const goods = Math.max(0, bill.total - bill.discount + bill.tip);
    for (const p of people) {
      const raw = byOrder ? goods * (Math.max(0, p.weight) / weightSum) + bill.shipping / n : grand / n;
      shares[p.id] = Math.round(raw / step) * step;
    }
    if (people.some((p) => p.id === payerId)) {
      const others = people.filter((p) => p.id !== payerId).reduce((s, p) => s + shares[p.id], 0);
      shares[payerId] = Math.max(0, grand - others);
    }
  }
  const assigned = Object.values(shares).reduce((s, v) => s + v, 0);
  return { grand, shares, assigned, left: grand - assigned };
}
