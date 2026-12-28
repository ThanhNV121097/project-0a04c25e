import { useCallback, useEffect, useState } from "react";
import { HttpError, call } from "./site-data";
import { changed } from "./site-store";
import type { Meetup } from "./meetup";

/**
 * The Organizer's aggregate for one meetup, in the shape of
 * GET /v1/meetups/{id}/survey-results (docs/architecture/services.md §3.14),
 * and the lock that writes the time and café (POST /v1/meetups/{id}/lock).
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

export type SurveyStatus = "loading" | "ready" | "forbidden" | "missing" | "error";

interface State {
  status: SurveyStatus;
  results: SurveyResults | null;
}

/** The aggregate of one meetup. 403 and 404 are answers the page draws, not failures. */
export function useSurveyResults(meetupId: string) {
  const [state, setState] = useState<State>({ status: "loading", results: null });
  const [round, setRound] = useState(0);

  useEffect(() => {
    let live = true;
    call("GET", `/meetups/${encodeURIComponent(meetupId)}/survey-results`)
      .then((raw) => {
        if (live) setState({ status: "ready", results: raw as SurveyResults });
      })
      .catch((e: unknown) => {
        if (!live) return;
        const code = e instanceof HttpError ? e.status : 0;
        setState({ status: code === 403 ? "forbidden" : code === 404 ? "missing" : "error", results: null });
      });
    return () => {
      live = false;
    };
  }, [meetupId, round]);

  const reload = useCallback(() => setRound((n) => n + 1), []);
  return { ...state, reload };
}

/** Locks the time and café. The meetups the pages hold are read again so the banner comes from the server's record. */
export async function lockMeetup(meetupId: string, slot: string, venue: string): Promise<Meetup> {
  const locked = (await call("POST", `/meetups/${encodeURIComponent(meetupId)}/lock`, { slot, venue })) as Meetup;
  changed("meetups");
  return locked;
}
