import { useCollection } from "../../data";
import { businessNow } from "../format";
import { grandTotal } from "../split";
import { STAGES, type Meetup, type Member, type Payment, type Response, type Stage, type Venue } from "../meetup";
import type { AdminFigures, NextMeetup, OverviewFigures } from "../overview";

/**
 * MOCK: the two figure endpoints, worked out in the browser from the design's
 * records. Deleted when GET /v1/overview and GET /v1/admin/overview land; the
 * server then scopes the first to the session's member and refuses the second
 * to anyone but an admin, which nothing here can do.
 */

const sum = (xs: readonly number[]) => xs.reduce((s, x) => s + x, 0);
const billOf = (m: Meetup) => grandTotal({ total: m.bill_total, shipping: m.bill_shipping || 0, discount: m.bill_discount || 0, tip: m.bill_tip || 0 });
const hasSplit = (m: Meetup) => (m.status === "split" || m.status === "settled") && Boolean(m.paid_by);
const slotOf = (m: Meetup) => m.chosen_slot ?? m.slots[0] ?? "";
const byDate = (a: Meetup, b: Meetup) => a.date.localeCompare(b.date) || slotOf(a).localeCompare(slotOf(b)) || a.id.localeCompare(b.id);
const percent = (n: number, of: number) => (of > 0 ? Math.round((100 * n) / of) : 0);

function stageCounts(meetups: readonly Meetup[]): Record<Stage, number> {
  const out = { surveying: 0, locked: 0, ordering: 0, split: 0, settled: 0 };
  for (const m of meetups) out[m.status] += 1;
  return out;
}

function perMonth<T>(rows: readonly T[], monthOf: (r: T) => string, valueOf: (r: T) => number): [string, number][] {
  const by = new Map<string, number>();
  for (const r of rows) by.set(monthOf(r), (by.get(monthOf(r)) ?? 0) + valueOf(r));
  return [...by.entries()].sort(([a], [b]) => a.localeCompare(b));
}

function nextMeetup(next: Meetup | undefined, responses: readonly Response[], venues: readonly Venue[]): NextMeetup | null {
  if (!next) return null;
  const there = responses.filter((r) => r.meetup === next.id);
  const going = there.filter((r) => r.rsvp === "going").length;
  const notGoing = there.filter((r) => r.rsvp === "not_going").length;
  const invited = Math.max(next.invited || 0, there.length);
  return {
    id: next.id, name: next.name, date: next.date, time: slotOf(next).slice(11, 16), chosen_slot: next.chosen_slot ?? null,
    venue_name: venues.find((v) => v.id === next.venue)?.name ?? null,
    going, not_going: notGoing, no_answer: Math.max(0, invited - going - notGoing), invited_n: invited,
  };
}

function inProgress(meetups: readonly Meetup[]): OverviewFigures["in_progress"] {
  const open = meetups.filter((m) => m.status !== "settled").sort(byDate);
  const last = meetups.filter((m) => m.status === "settled").sort((a, b) => b.date.localeCompare(a.date))[0];
  return [...open, ...(last ? [last] : [])].slice(0, 5).map((m) => ({ id: m.id, name: m.name, status: m.status }));
}

export function overviewFigures(meetups: readonly Meetup[], responses: readonly Response[], payments: readonly Payment[], venues: readonly Venue[], today: string): OverviewFigures {
  const open = meetups.filter((m) => m.status !== "settled");
  const upcoming = open.filter((m) => m.date >= today).sort(byDate);
  const openIds = new Set(open.map((m) => m.id));
  const answered = responses.filter((r) => openIds.has(r.meetup)).length;
  const invited = sum(open.map((m) => Math.max(m.invited || 0, responses.filter((r) => r.meetup === m.id).length)));
  const split = meetups.filter(hasSplit);
  const splitIds = new Set(split.map((m) => m.id));
  const unpaid = payments.filter((p) => splitIds.has(p.meetup) && p.status === "unpaid");
  const names = [...new Set(unpaid.map((p) => p.name))].sort((a, b) => a.localeCompare(b)).slice(0, 10);
  return {
    upcoming: { count: upcoming.length, next: upcoming[0] ? { id: upcoming[0].id, name: upcoming[0].name, date: upcoming[0].date } : null },
    answers: { answered, invited_n: invited, percent: percent(answered, invited) },
    total_to_split: sum(split.map(billOf)),
    still_to_collect: sum(unpaid.map((p) => p.amount)),
    not_paid: { count: unpaid.length, names },
    spending: perMonth(split, (m) => m.date.slice(0, 7), billOf).slice(-12).map(([month, amount]) => ({ month, amount })),
    next_meetup: nextMeetup(upcoming[0], responses, venues),
    in_progress: inProgress(meetups),
    stage_counts: stageCounts(meetups),
  };
}

export function adminFigures(meetups: readonly Meetup[], members: readonly Member[], payments: readonly Payment[]): AdminFigures {
  const all = sum(payments.map((p) => p.amount));
  const back = sum(payments.filter((p) => p.status === "paid").map((p) => p.amount));
  const count = new Map<string, number>();
  for (const m of meetups) count.set(m.organizer, (count.get(m.organizer) ?? 0) + 1);
  const name = (id: string) => members.find((x) => x.id === id)?.name ?? id;
  return {
    meetups: meetups.length,
    members: members.length,
    money_split: sum(meetups.filter(hasSplit).map(billOf)),
    collected_percent: percent(back, all),
    outstanding: all - back,
    meetups_per_month: perMonth(meetups, (m) => m.date.slice(0, 7), () => 1).map(([month, n]) => ({ month, count: n })),
    meetups_by_stage: stageCounts(meetups),
    busiest_organizers: [...count.entries()].map(([member, n]) => ({ member, name: name(member), meetups: n }))
      .sort((a, b) => b.meetups - a.meetups || a.name.localeCompare(b.name)).slice(0, 5),
  };
}

/** GET /v1/overview. Zero figures until the records have come: a failed or slow endpoint reads 0 and draws no failure screen. */
export function useOverviewFigures(): { data: OverviewFigures; loading: boolean } {
  const m = useCollection<Meetup>("meetups", { pageSize: 100 });
  const r = useCollection<Response>("responses", { pageSize: 200 });
  const p = useCollection<Payment>("payments", { pageSize: 300 });
  const v = useCollection<Venue>("venues", { pageSize: 50 });
  return { data: overviewFigures(m.items, r.items, p.items, v.items, businessNow().day), loading: m.loading || r.loading || p.loading || v.loading };
}

/** GET /v1/admin/overview. */
export function useAdminFigures(): { data: AdminFigures; loading: boolean } {
  const m = useCollection<Meetup>("meetups", { pageSize: 100 });
  const mem = useCollection<Member>("members", { pageSize: 100 });
  const p = useCollection<Payment>("payments", { pageSize: 300 });
  return { data: adminFigures(m.items, mem.items, p.items), loading: m.loading || mem.loading || p.loading };
}

export const STAGE_KEYS: readonly Stage[] = STAGES.map((s) => s.key);
