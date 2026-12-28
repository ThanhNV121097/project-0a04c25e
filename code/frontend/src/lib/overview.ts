import type { Stage } from "./meetup";

/**
 * The shapes of the two figure endpoints, as docs/architecture/services.md §3.19
 * writes them: GET /v1/overview (the signed-in organizer's own meetups) and
 * GET /v1/admin/overview (the whole platform, 403 for anyone but an admin).
 * Money is whole VND, a month is "2026-10", a LocalDateTime has no zone.
 */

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

/** "2026-10" → the name of that month from content.json's twelve; the text itself when it is not a month. */
export function monthName(month: string, months: readonly string[]): string {
  return months[Number(month.slice(5, 7)) - 1] ?? month;
}
