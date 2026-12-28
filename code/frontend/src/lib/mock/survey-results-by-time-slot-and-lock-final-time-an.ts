import { saveRecord, useCollection } from "../../data";
import type { Meetup, Response } from "../meetup";
import type { BandKey, SurveyResults } from "../survey-results";

const BANDS: { band: BandKey; lo: number; hi: number }[] = [
  { band: "under_45000", lo: 0, hi: 45000 },
  { band: "from_45000_to_55000", lo: 45000, hi: 55000 },
  { band: "from_55000", lo: 55000, hi: Infinity },
];

function median(xs: number[]): number | null {
  if (xs.length === 0) return null;
  const s = [...xs].sort((a, b) => a - b);
  return s.length % 2 ? s[(s.length - 1) / 2] : Math.round((s[s.length / 2 - 1] + s[s.length / 2]) / 2);
}

function aggregate(meetup: Meetup, rows: readonly Response[]): SurveyResults {
  const people = rows.filter((r) => r.rsvp !== "not_going");
  const slots = meetup.slots.map((slot) => {
    const who = people.filter((r) => (r.free_slots ?? []).includes(slot));
    return { slot, free: who.length, people: people.length, names: who.map((r) => r.name), is_best_fit: false };
  });
  const best = [...slots].sort((a, b) => b.free - a.free || a.slot.localeCompare(b.slot))[0];
  if (best && best.free > 0) best.is_best_fit = true;
  const counts = new Map<string, number>();
  rows.forEach((r) => r.area && counts.set(r.area, (counts.get(r.area) ?? 0) + 1));
  const areas = [...counts.entries()].map(([area, count]) => ({ area, count })).sort((a, b) => b.count - a.count || a.area.localeCompare(b.area));
  const budgets = rows.map((r) => r.budget).filter((b) => b > 0);
  return {
    meetup_id: meetup.id,
    invited_n: Math.max(meetup.invited, rows.length),
    responses: rows.length,
    going: rows.filter((r) => r.rsvp === "going").length,
    not_going: rows.filter((r) => r.rsvp === "not_going").length,
    easiest_area: areas[0] ?? null,
    budget: {
      min: budgets.length ? Math.min(...budgets) : null,
      max: budgets.length ? Math.max(...budgets) : null,
      median: median(budgets),
      bands: BANDS.map((b) => ({ band: b.band, count: budgets.filter((x) => x >= b.lo && x < b.hi).length })),
    },
    slots,
    areas,
    preferences: rows.map((r) => ({ response: r.id, name: r.name, favourites: r.favourites, allergies: r.allergies })),
  };
}

/** The aggregate of one meetup's answers; the API's GET /v1/meetups/{id}/survey-results replaces this. */
export function useSurveyResults(meetup: Meetup): SurveyResults {
  const { items } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  return aggregate(meetup, items);
}

/** Locks the time and café; the API's POST /v1/meetups/{id}/lock replaces this. */
export async function lockMeetup(meetup: Meetup, slot: string, venue: string): Promise<void> {
  await saveRecord("meetups", {
    ...meetup,
    chosen_slot: slot,
    venue,
    date: slot.slice(0, 10),
    status: meetup.status === "surveying" ? "locked" : meetup.status,
  });
}
