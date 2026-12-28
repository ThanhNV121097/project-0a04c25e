import { describe, expect, it } from "vitest";
import { channelOf, reminderPlan, shiftLocal } from "../lib/reminders";

describe("reminders", () => {
  it("moves a local time back a day and an hour", () => {
    expect(shiftLocal("2026-12-30T15:00", -1440)).toBe("2026-12-29T15:00");
    expect(shiftLocal("2026-12-30T15:00", -60)).toBe("2026-12-30T14:00");
    expect(shiftLocal("2027-01-01T00:30", -60)).toBe("2026-12-31T23:30");
  });
  it("counts who gets each reminder by email and by Zalo", () => {
    const plan = reminderPlan("2026-12-30T15:00", ["email", "zalo", "zalo", undefined]);
    expect(plan.map((r) => [r.key, r.zalo, r.email])).toEqual([["day", 2, 2], ["hour", 2, 2]]);
  });
  it("plans nothing before a time is locked, and for nobody", () => {
    expect(reminderPlan("", ["email"])).toEqual([]);
    expect(reminderPlan("2026-12-30T15:00", [])[0]).toMatchObject({ email: 0, zalo: 0 });
  });
  it("takes the answer's channel, else the account's, else email", () => {
    expect(channelOf({ reminder_channel: "zalo" }, { reminder_channel: "email" })).toBe("zalo");
    expect(channelOf({}, { reminder_channel: "zalo" })).toBe("zalo");
    expect(channelOf(undefined, undefined)).toBe("email");
  });
  it("returns nothing for a malformed time", () => {
    expect(shiftLocal("soon", -60)).toBe("");
  });
});
