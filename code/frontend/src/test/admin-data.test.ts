import { describe, expect, it } from "vitest";
import { clearTotal, CONFIRM_WORD, demoTotal, type DataStatus } from "../lib/admin-data";

const status: DataStatus = {
  master: ["banks", "venues", "menu_items", "members"],
  collections: {
    meetups: { total: 6, demo: 5 }, responses: { total: 30, demo: 30 }, orders: { total: 20, demo: 20 }, payments: { total: 9, demo: 9 },
    members: { total: 8, demo: 5 }, venues: { total: 4, demo: 4 }, menu_items: { total: 24, demo: 24 }, banks: { total: 10, demo: 0 },
  },
};

describe("the admin's Data panel", () => {
  it("counts what is made up, and what Clear would take out", () => {
    expect(demoTotal(status)).toBe(5 + 30 + 20 + 9 + 5 + 4 + 24);
    // every meetup (a real one too), what hangs off them, and the made-up members; never venues or menus
    expect(clearTotal(status)).toBe(6 + 30 + 20 + 9 + 5);
  });
  it("says nothing before the site has answered", () => {
    expect(demoTotal(null)).toBe(0);
    expect(clearTotal(null)).toBe(0);
  });
  it("asks for the same word the server does", () => {
    expect(CONFIRM_WORD).toBe("CLEAR");
  });
});
