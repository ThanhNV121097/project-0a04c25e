import { describe, expect, it } from "vitest";
import { shiftLocal } from "../lib/reminders";

describe("shiftLocal", () => {
  it("moves a local time back a day and an hour", () => {
    expect(shiftLocal("2026-12-30T15:00", -1440)).toBe("2026-12-29T15:00");
    expect(shiftLocal("2026-12-30T15:00", -60)).toBe("2026-12-30T14:00");
    expect(shiftLocal("2027-01-01T00:30", -60)).toBe("2026-12-31T23:30");
  });
  it("returns nothing for a malformed time", () => {
    expect(shiftLocal("soon", -60)).toBe("");
  });
});
