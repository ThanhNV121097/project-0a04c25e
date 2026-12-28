/** The words of a split as the page types them. The shares themselves are worked out by the server. */
export type SplitMode = "by_order" | "equal" | "custom";

export interface Bill {
  total: number;
  shipping: number;
  discount: number;
  tip: number;
}

/** What is split: total + shipping - discount + tip, never below 0. Worked out here because it is what the organizer sees while typing. */
export function grandTotal(b: Bill): number {
  return Math.max(0, Math.round(b.total + b.shipping - b.discount + b.tip));
}
