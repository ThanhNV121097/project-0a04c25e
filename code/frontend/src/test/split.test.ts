import { describe, expect, it } from "vitest";
import { grandTotal, splitBill, type Person } from "../lib/split";

const bill = { total: 312000, shipping: 0, discount: 30000, tip: 0 };
const people: Person[] = [
  { id: "linh", weight: 42000 },
  { id: "an", weight: 52000 },
  { id: "bao", weight: 35000 },
  { id: "chi", weight: 52000 },
  { id: "duy", weight: 45000 },
  { id: "hana", weight: 42000 },
];

describe("grandTotal", () => {
  it("adds shipping and tip and takes off the discount", () => {
    expect(grandTotal({ total: 100000, shipping: 15000, discount: 20000, tip: 5000 })).toBe(100000);
  });
  it("never goes below zero", () => {
    expect(grandTotal({ total: 10000, shipping: 0, discount: 50000, tip: 0 })).toBe(0);
  });
});

describe("splitBill", () => {
  it("shares by what each person ordered, rounded to 1.000, the payer taking the rounding", () => {
    const s = splitBill(bill, people, "by_order", "linh");
    expect(s.grand).toBe(282000);
    expect(s.shares).toEqual({ linh: 44000, an: 55000, bao: 37000, chi: 55000, duy: 47000, hana: 44000 });
    expect(s.left).toBe(0);
  });

  it("shares equally, and the payer absorbs what does not divide", () => {
    const three: Person[] = [{ id: "a", weight: 0 }, { id: "b", weight: 0 }, { id: "c", weight: 0 }];
    const s = splitBill({ total: 100000, shipping: 0, discount: 0, tip: 0 }, three, "equal", "c");
    expect(s.shares).toEqual({ a: 33000, b: 33000, c: 34000 });
    expect(s.assigned).toBe(100000);
  });

  it("splits shipping equally and the tip by order", () => {
    const two: Person[] = [{ id: "a", weight: 30000 }, { id: "b", weight: 10000 }];
    const s = splitBill({ total: 40000, shipping: 10000, discount: 0, tip: 4000 }, two, "by_order", "b");
    expect(s.grand).toBe(54000);
    expect(s.shares.a).toBe(38000);
    expect(s.shares.b).toBe(16000);
  });

  it("falls back to equal when nobody ordered anything", () => {
    const s = splitBill({ total: 60000, shipping: 0, discount: 0, tip: 0 }, [{ id: "a", weight: 0 }, { id: "b", weight: 0 }], "by_order", "a");
    expect(s.shares).toEqual({ a: 30000, b: 30000 });
  });

  it("takes custom amounts as typed and says what is left", () => {
    const s = splitBill({ total: 100000, shipping: 0, discount: 0, tip: 0 }, [{ id: "a", weight: 0, custom: 60000 }, { id: "b", weight: 0, custom: 30000 }], "custom");
    expect(s.assigned).toBe(90000);
    expect(s.left).toBe(10000);
  });

  it("returns nothing to share for nobody", () => {
    expect(splitBill(bill, [], "equal").shares).toEqual({});
  });
});
