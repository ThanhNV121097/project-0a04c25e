import { describe, expect, it } from "vitest";
import { buildIcs } from "../lib/ics";

describe("buildIcs", () => {
  const ics = buildIcs({ uid: "m-14", title: "Year-end, catch-up", start: "2026-12-30T15:00", location: "Trà Chiều 27" });
  it("writes Vietnam time as UTC, seven hours earlier", () => {
    expect(ics).toContain("DTSTART:20261230T080000Z");
    expect(ics).toContain("DTEND:20261230T093000Z");
  });
  it("escapes commas in the title", () => {
    expect(ics).toContain("SUMMARY:Year-end\\, catch-up");
  });
  it("is a calendar with one event", () => {
    expect(ics.startsWith("BEGIN:VCALENDAR")).toBe(true);
    expect(ics.match(/BEGIN:VEVENT/g)).toHaveLength(1);
  });
  it("crosses midnight correctly", () => {
    expect(buildIcs({ uid: "x", title: "t", start: "2027-01-01T03:00" })).toContain("DTSTART:20261231T200000Z");
  });
});
