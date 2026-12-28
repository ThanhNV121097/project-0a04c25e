import { describe, expect, it } from "vitest";
import { digits, personOf } from "../lib/bill";
import { bodyOf, guestToken } from "../lib/split-the-bill";
import { grandTotal } from "../lib/split";

describe("digits", () => {
  it("keeps only the digits of a money field", () => {
    expect(digits("12a.5b00")).toBe(12500);
    expect(digits("abc")).toBe(0);
  });
});

describe("grandTotal", () => {
  it("adds shipping and tip and takes off the discount", () => {
    expect(grandTotal({ total: 500000, shipping: 20000, discount: 60000, tip: 10000 })).toBe(470000);
  });
  it("never goes below zero", () => {
    expect(grandTotal({ total: 10000, shipping: 0, discount: 50000, tip: 0 })).toBe(0);
  });
});

describe("personOf", () => {
  it("names a member's row by the member, and anybody else's by their key", () => {
    const row = { person_key: "member:m-3", name: "Tuan", member: "m-3", ordered_amount: 90000, share: 1, payment: "p-9", status: "unpaid" as const, paid_at: null, is_payer: false };
    expect(personOf(row)).toEqual({ id: "m-3", key: "member:m-3", name: "Tuan", member: "m-3", weight: 90000, payment: "p-9" });
    expect(personOf({ ...row, person_key: "response:r-1", member: null, payment: null }).id).toBe("response:r-1");
  });
});

describe("bodyOf", () => {
  const bill = { total: 500000, shipping: 20000, discount: 60000, tip: 10000 };
  it("sends the figures, and shares only in custom mode", () => {
    expect(bodyOf(bill, "equal", "m-2", { "member:m-3": 5 })).toEqual({ bill_total: 500000, bill_shipping: 20000, bill_discount: 60000, bill_tip: 10000, split_mode: "equal", paid_by: "m-2" });
    expect(bodyOf(bill, "custom", "m-2", { "member:m-3": 5 }).shares).toEqual([{ person_key: "member:m-3", amount: 5 }]);
  });
});

describe("guestToken", () => {
  it("is empty when the browser knows no personal link", () => {
    expect(guestToken("nothing")).toBe("");
  });
});
