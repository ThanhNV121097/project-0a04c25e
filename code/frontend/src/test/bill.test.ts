import { describe, expect, it } from "vitest";
import { buildPeople, digits, stageAfter } from "../lib/bill";
import type { Member } from "../lib/meetup";

describe("digits", () => {
  it("keeps only the digits of a money field", () => {
    expect(digits("12a.5b00")).toBe(12500);
    expect(digits("abc")).toBe(0);
  });
});

describe("stageAfter", () => {
  it("is settled when everybody has paid and splitting otherwise", () => {
    expect(stageAfter(5, 5)).toBe("settled");
    expect(stageAfter(3, 5)).toBe("split");
    expect(stageAfter(0, 0)).toBe("split");
  });
});

describe("buildPeople", () => {
  it("gives the payer a row even when they ordered nothing", () => {
    const payer = { id: "m-linh", name: "Linh" } as Member;
    const people = buildPeople([], {}, [], [], payer);
    expect(people).toEqual([{ id: "m-linh", name: "Linh", member: "m-linh", weight: 0 }]);
  });
});
