/**
 * The Organizer's aggregate for one meetup, in the shape of
 * GET /v1/meetups/{id}/survey-results (docs/architecture/services.md §3.14).
 * `budget.median` is not in that contract yet: the "Middle budget" figure needs it.
 */
export type BandKey = "under_45000" | "from_45000_to_55000" | "from_55000";

export interface SlotResult {
  slot: string;
  free: number;
  people: number;
  names: string[];
  is_best_fit: boolean;
}

export interface AreaCount {
  area: string;
  count: number;
}

export interface Preference {
  response: string;
  name: string;
  favourites: string;
  allergies: string;
}

export interface SurveyResults {
  meetup_id: string;
  invited_n: number;
  responses: number;
  going: number;
  not_going: number;
  easiest_area: AreaCount | null;
  budget: { min: number | null; max: number | null; median: number | null; bands: { band: BandKey; count: number }[] };
  slots: SlotResult[];
  areas: AreaCount[];
  preferences: Preference[];
}
