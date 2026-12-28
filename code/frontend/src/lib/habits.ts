import { useEffect, useState } from "react";
import { useViewer } from "./app";
import { apiBase } from "./auth";
import { track } from "./first-data";
import type { Stage } from "./meetup";
import type { Point } from "./stats";

/** GET /v1/habits/stats, as services.md §3.19 writes it. */
export interface HabitStats {
  meetups_together: number;
  usual_start_hour: number | null;
  favourite_venue: { venue: string; name: string; visits: number } | null;
  most_ordered: { item: string; name: string; orders: number } | null;
  /** 24 entries, indexed by hour in Vietnam time. */
  free_hours: number[];
  venues: { venue: string; name: string; meetups: number }[];
  top_drinks: { item: string; name: string; orders: number }[];
  /** `member` is null for a person known only by name (a guest, or a removed account). */
  payers: { name: string; member: string | null; times_paid: number; still_owes: number }[];
}

/** One line of GET /v1/habits/history. `total` is null until a bill is split. */
export interface HistoryRow {
  id: string;
  date: string;
  name: string;
  venue_name: string | null;
  paid_by_name: string | null;
  total: number | null;
  status: Stage;
}

export interface HistoryPage {
  items: HistoryRow[];
  total: number;
  page: number;
  limit: number;
}

export interface HistoryQuery {
  page: number;
  limit: number;
  /** "date", "name" or "total", with a leading "-" for descending. */
  sort: string;
}

export interface PayerRow {
  key: string;
  name: string;
  timesPaid: number;
  stillOwes: number;
}

/** What the page draws from the stats; every field is empty when the request has not answered or failed. */
export interface HabitView {
  together?: number;
  start: string;
  venue?: Point;
  drink?: Point;
  hours: Point[];
  venues: Point[];
  drinks: Point[];
  payers: PayerRow[];
}

/** The caller is named by the session cookie alone; nothing in the request says whose figures to read. A non-2xx answer rejects. */
async function read<T>(path: string): Promise<T> {
  const res = await fetch(`${apiBase}/v1/habits/${path}`, { credentials: "include", headers: { Accept: "application/json" } });
  if (!res.ok) throw new Error(`The habits request failed (${res.status}).`);
  return (await res.json()) as T;
}

const fetchStats = () => read<HabitStats>("stats");

const fetchHistory = ({ page, limit, sort }: HistoryQuery) =>
  read<HistoryPage>(`history?${new URLSearchParams({ page: String(page), limit: String(limit), sort }).toString()}`);

const hourLabel = (h: number) => `${String(h).padStart(2, "0")}:00`;

/** Hours come straight from the server's Vietnam-time counts; nothing is converted in the browser. */
export function viewOf(stats: HabitStats | null): HabitView {
  if (!stats) return { start: "", hours: [], venues: [], drinks: [], payers: [] };
  return {
    together: stats.meetups_together > 0 ? stats.meetups_together : undefined,
    start: stats.usual_start_hour === null ? "" : hourLabel(stats.usual_start_hour),
    venue: stats.favourite_venue ? { label: stats.favourite_venue.name, value: stats.favourite_venue.visits } : undefined,
    drink: stats.most_ordered ? { label: stats.most_ordered.name, value: stats.most_ordered.orders } : undefined,
    hours: stats.free_hours.flatMap((value, h) => (value > 0 ? [{ label: hourLabel(h), value }] : [])),
    venues: stats.venues.map((v) => ({ label: v.name, value: v.meetups })),
    drinks: stats.top_drinks.map((d) => ({ label: d.name, value: d.orders })),
    payers: stats.payers.map((p) => ({ key: p.member || p.name, name: p.name, timesPaid: p.times_paid, stillOwes: p.still_owes })),
  };
}

/** The signed-in person's stats. A failed request leaves `stats` null, which draws as "—". */
export function useHabitStats(): { stats: HabitStats | null; loading: boolean } {
  const email = useViewer()?.email ?? "";
  const [state, setState] = useState<{ stats: HabitStats | null; loading: boolean }>({ stats: null, loading: true });
  useEffect(() => {
    if (!email) return undefined;
    let live = true;
    track(fetchStats())
      .then((stats) => { if (live) setState({ stats, loading: false }); })
      .catch(() => { if (live) setState({ stats: null, loading: false }); });
    return () => { live = false; };
  }, [email]);
  return state;
}

export interface HistoryState {
  items: HistoryRow[];
  total: number;
  pages: number;
  loading: boolean;
}

/** One page of the caller's meetups; the server pages and sorts. While the next page loads the table shows its loading state, never the previous order. */
export function useHabitHistory({ page, limit, sort }: HistoryQuery): HistoryState {
  const email = useViewer()?.email ?? "";
  const [state, setState] = useState<{ items: HistoryRow[]; total: number; loading: boolean }>({ items: [], total: 0, loading: true });
  useEffect(() => {
    if (!email) return undefined;
    let live = true;
    // Rows of the old order must not stay under a header that already shows the new one.
    setState((s) => ({ ...s, items: [], loading: true }));
    track(fetchHistory({ page, limit, sort }))
      .then((r) => { if (live) setState({ items: r.items, total: r.total, loading: false }); })
      .catch(() => { if (live) setState({ items: [], total: 0, loading: false }); });
    return () => { live = false; };
  }, [email, page, limit, sort]);
  return { ...state, pages: Math.max(1, Math.ceil(state.total / limit)) };
}
