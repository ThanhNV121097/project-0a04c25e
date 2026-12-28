import { useEffect, useState } from "react";
import { FIRST_DATA_MAX_MS, track } from "./first-data";
import type { Stage } from "./meetup";

/**
 * The two figure endpoints, as docs/architecture/services.md §3.19 writes them:
 * GET /v1/overview (the signed-in organizer's own meetups) and
 * GET /v1/admin/overview (the whole platform, 403 for anyone but an admin).
 * Money is whole VND, a month is "2026-10", a LocalDateTime has no zone.
 */

const apiBase = import.meta.env.VITE_API_URL ?? "/api";

export interface NextMeetup {
  id: string;
  name: string;
  /** LocalDate */
  date: string;
  /** "HH:mm": the locked slot's, else the first proposed one. */
  time: string;
  /** LocalDateTime of the locked slot, null while the time is still being voted on. */
  chosen_slot: string | null;
  venue_name: string | null;
  going: number;
  not_going: number;
  no_answer: number;
  invited_n: number;
}

export interface OverviewFigures {
  upcoming: { count: number; next: { id: string; name: string; date: string } | null };
  answers: { answered: number; invited_n: number; percent: number };
  total_to_split: number;
  still_to_collect: number;
  not_paid: { count: number; names: string[] };
  spending: { month: string; amount: number }[];
  next_meetup: NextMeetup | null;
  in_progress: { id: string; name: string; status: Stage }[];
  stage_counts: Record<Stage, number>;
}

export interface AdminFigures {
  meetups: number;
  members: number;
  money_split: number;
  collected_percent: number;
  outstanding: number;
  meetups_per_month: { month: string; count: number }[];
  meetups_by_stage: Record<Stage, number>;
  busiest_organizers: { member: string; name: string; meetups: number }[];
}

const NO_STAGES: Record<Stage, number> = { surveying: 0, locked: 0, ordering: 0, split: 0, settled: 0 };

/** What the page reads until the figures come, and when they cannot: zeros, never a failure screen. */
export const ZERO_OVERVIEW: OverviewFigures = {
  upcoming: { count: 0, next: null },
  answers: { answered: 0, invited_n: 0, percent: 0 },
  total_to_split: 0,
  still_to_collect: 0,
  not_paid: { count: 0, names: [] },
  spending: [],
  next_meetup: null,
  in_progress: [],
  stage_counts: NO_STAGES,
};

export const ZERO_ADMIN: AdminFigures = {
  meetups: 0,
  members: 0,
  money_split: 0,
  collected_percent: 0,
  outstanding: 0,
  meetups_per_month: [],
  meetups_by_stage: NO_STAGES,
  busiest_organizers: [],
};

async function read<T>(path: string): Promise<T> {
  const res = await fetch(`${apiBase}/v1${path}`, { credentials: "include", headers: { Accept: "application/json" } });
  if (!res.ok) throw new Error(`GET ${path} answered ${res.status}`);
  return (await res.json()) as T;
}

/** The request goes through track(), so the first load is held until it ends; a failed one is logged and the zeros stay. */
/**
 * `ready` is false until the figures arrive, a failure ends the wait, or FIRST_DATA_MAX_MS passes:
 * these pages are mounted after the session answers, when the page-wide hold has already lifted,
 * so the page hides its own figures meanwhile instead of drawing zeros that then change.
 */
function useFigures<T>(path: string, zero: T): { data: T; ready: boolean } {
  const [data, setData] = useState<T>(zero);
  const [ready, setReady] = useState(false);
  useEffect(() => {
    let live = true;
    const timer = window.setTimeout(() => { if (live) setReady(true); }, FIRST_DATA_MAX_MS);
    track(read<T>(path)).then(
      (figures) => { if (live) { setData(figures); setReady(true); } },
      (err: unknown) => { console.error("The figures could not be read", err); if (live) setReady(true); },
    );
    return () => { live = false; window.clearTimeout(timer); };
  }, [path]);
  return { data, ready };
}

/** GET /v1/overview. Call it from inside the signed-in shell: the endpoint answers 401 without a session. */
export function useOverviewFigures() {
  return useFigures<OverviewFigures>("/overview", ZERO_OVERVIEW);
}

/** GET /v1/admin/overview. Call it only for an admin: the server answers 403 to anyone else. */
export function useAdminFigures() {
  return useFigures<AdminFigures>("/admin/overview", ZERO_ADMIN);
}

/** "2026-10" → the name of that month from content.json's twelve; the text itself when it is not a month. */
export function monthName(month: string, months: readonly string[]): string {
  return months[Number(month.slice(5, 7)) - 1] ?? month;
}
