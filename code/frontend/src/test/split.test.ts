import { describe, expect, it } from "vitest";
import { grandTotal } from "../lib/split";

describe("grandTotal", () => {
  it("adds shipping and tip and takes off the discount", () => {
    expect(grandTotal({ total: 100000, shipping: 15000, discount: 20000, tip: 5000 })).toBe(100000);
  });
  it("never goes below zero", () => {
    expect(grandTotal({ total: 10000, shipping: 0, discount: 50000, tip: 0 })).toBe(0);
  });
});
