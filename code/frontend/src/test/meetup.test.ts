import { describe, expect, it } from "vitest";
import { bestSlot, fill, orderTotal, tallySlots, totalsByItem, totalsByPerson, unitPrice, type MenuItem, type Meetup, type Order, type Payment, type Response } from "../lib/meetup";
import { monthlySpend, overview, payerRows, usualStart } from "../lib/stats";

const row = <T,>(o: Record<string, unknown>) => o as unknown as T;
const tea = row<MenuItem>({ id: "tea", name: "Tea", kind: "tea", venue: "v", price_m: 40000, price_l: 47000 });
const coffee = row<MenuItem>({ id: "cf", name: "Coffee", kind: "coffee", venue: "v", price_m: 35000 });
const menu = { tea, cf: coffee };
const order = (name: string, item: string, size: "M" | "L", qty = 1) => row<Order>({ id: `${name}-${item}`, meetup: "m", name, member: name, item, size, qty });

describe("slots", () => {
  const answers = [
    row<Response>({ name: "A", rsvp: "going", free_slots: ["s1", "s2"] }),
    row<Response>({ name: "B", rsvp: "going", free_slots: ["s2"] }),
    row<Response>({ name: "C", rsvp: "not_going", free_slots: ["s1", "s2"] }),
  ];
  it("counts who is free per slot and ignores people who are not going", () => {
    const t = tallySlots(["s1", "s2", "s3"], answers);
    expect(t.map((x) => x.free)).toEqual([1, 2, 0]);
    expect(t[1].pct).toBe(100);
  });
  it("picks the busiest slot, the earlier one on a tie", () => {
    expect(bestSlot(tallySlots(["s1", "s2"], answers))?.slot).toBe("s2");
    expect(bestSlot(tallySlots(["s9", "s1"], [row<Response>({ name: "A", rsvp: "going", free_slots: ["s1", "s9"] })]))?.slot).toBe("s1");
  });
  it("copes with no answers at all", () => {
    expect(tallySlots(["s1"], [])[0]).toMatchObject({ free: 0, pct: 0 });
    expect(bestSlot([])).toBeUndefined();
  });
});

describe("drink orders", () => {
  const orders = [order("A", "tea", "L"), order("A", "cf", "M", 2), order("B", "tea", "M")];
  it("prices a size, falling back to M when there is no L", () => {
    expect(unitPrice(tea, "L")).toBe(47000);
    expect(unitPrice(coffee, "L")).toBe(35000);
    expect(unitPrice(undefined, "M")).toBe(0);
  });
  it("totals by person", () => {
    expect(totalsByPerson(orders, menu)).toMatchObject([{ name: "A", count: 3, total: 117000 }, { name: "B", count: 1, total: 40000 }]);
  });
  it("totals by item with the sizes", () => {
    const t = totalsByItem(orders, menu);
    expect(t.find((x) => x.item.id === "tea")).toMatchObject({ qty: 2, sizeL: 1, sizeM: 1, total: 87000 });
    expect(t.find((x) => x.item.id === "cf")).toMatchObject({ qty: 2, sizeM: 2, total: 70000 });
    expect(orderTotal(orders, menu)).toBe(157000);
  });
  it("is zero for no orders", () => {
    expect(orderTotal([], menu)).toBe(0);
  });
});

describe("overview", () => {
  const m = (id: string, status: string, date: string, invited = 4, extra: Record<string, unknown> = {}) => row<Meetup>({ id, status, date, invited, ...extra });
  const meetups = [m("a", "surveying", "2027-01-09"), m("b", "ordering", "2026-12-30", 6), m("c", "surveying", "2026-11-01"), m("d", "split", "2026-12-18")];
  const responses = [row<Response>({ meetup: "a" }), row<Response>({ meetup: "b" }), row<Response>({ meetup: "c" })];
  const payments = [
    row<Payment>({ meetup: "d", amount: 50000, status: "paid" }),
    row<Payment>({ meetup: "d", amount: 30000, status: "unpaid", name: "X" }),
    row<Payment>({ meetup: "a", amount: 99, status: "unpaid" }),
  ];
  it("counts only meetups still ahead, and the answers to them", () => {
    const o = overview(meetups, responses, payments, "2026-12-25");
    expect(o.upcoming.map((x) => x.id)).toEqual(["b", "a"]);
    expect(o.answered).toBe(2);
    expect(o.invited).toBe(10);
  });
  it("adds up what is being split and what is still owed", () => {
    const o = overview(meetups, responses, payments, "2026-12-25");
    expect(o.toSplit).toBe(80000);
    expect(o.owed).toBe(30000);
    expect(o.unpaid).toHaveLength(1);
  });
  it("is all zero with nothing", () => {
    expect(overview([], [], [], "2026-12-25")).toMatchObject({ answered: 0, toSplit: 0, owed: 0 });
  });
  it("sums bills by month, oldest first", () => {
    const bills = [m("x", "settled", "2026-02-07", 4, { bill_total: 100000 }), m("y", "settled", "2026-01-10", 4, { bill_total: 80000 }), m("z", "settled", "2026-02-20", 4, { bill_total: 50000, bill_discount: 10000 })];
    expect(monthlySpend(bills, ["Jan", "Feb"])).toEqual([{ label: "Jan", value: 80000 }, { label: "Feb", value: 140000 }]);
  });
  it("finds the usual start hour and who pays", () => {
    const done = [m("p", "settled", "2026-01-01", 4, { chosen_slot: "2026-01-01T15:00", paid_by: "u1" }), m("q", "settled", "2026-02-01", 4, { chosen_slot: "2026-02-01T15:30", paid_by: "u1" })];
    expect(usualStart(done)).toBe("15:00");
    const rows = payerRows(done, [row<Payment>({ member: "u2", amount: 20000, status: "unpaid" })], [row({ id: "u1", name: "One" }), row({ id: "u2", name: "Two" })]);
    expect(rows.map((r) => [r.member.id, r.paid, r.owes])).toEqual([["u1", 2, 0], ["u2", 0, 20000]]);
  });
});

describe("fill", () => {
  it("replaces the holes it knows and leaves the rest", () => {
    expect(fill("{n} of {m} answered {x}", { n: 3, m: 5 })).toBe("3 of 5 answered {x}");
  });
});
