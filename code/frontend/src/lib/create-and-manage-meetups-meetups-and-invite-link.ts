/**
 * The meetups story's API client: what a meetup's page sends the server and the
 * stage counts the legend reads. Every request goes through site-data's one `call`,
 * which owns the base (VITE_API_URL ?? "/api") and the /v1 prefix.
 */
import { useEffect, useState } from "react";
import { HttpError, call, read, rowsOf } from "./site-data";
import { changed, remember, watch } from "./site-store";
import { useSession } from "./session";
import type { Meetup, Response, Stage, Venue } from "./meetup";

/** The only fields the server takes to create a meetup; it sets the rest (organizer, stage, code, day). */
export interface MeetupInput {
  name: string;
  description: string;
  slots: string[];
  venue_options: string[];
}

export async function createMeetup(input: MeetupInput): Promise<Meetup> {
  const saved = rowsOf("meetups", [await call("POST", "/meetups", input)])[0]!;
  remember("meetups", [saved]);
  changed("meetups");
  return saved as unknown as Meetup;
}

/** A café added from the form; the server makes it a coffee venue. */
export async function createVenue(input: { name: string; area: string }): Promise<Venue> {
  const saved = rowsOf("venues", [await call("POST", "/venues", input)])[0]!;
  remember("venues", [saved]);
  changed("venues");
  return saved as unknown as Venue;
}

/**
 * The viewer's own Going / Not going. With a row, change it; without one, answer
 * from the invite code, and if the row turns out to exist (a second tab) change that.
 */
export async function answerMeetup(meetup: Meetup, viewer: { memberId: string; name: string }, mine: Response | undefined, rsvp: Response["rsvp"]): Promise<void> {
  const change = (id: string) => call("PUT", `/responses/${encodeURIComponent(id)}`, { rsvp });
  if (mine) {
    await change(mine.id);
  } else {
    try {
      await call("POST", "/responses", { invite_code: meetup.invite_code, name: viewer.name, rsvp });
    } catch (e) {
      if (!(e instanceof HttpError) || e.status !== 409) throw e;
      const found = (await call("GET", `/responses?meetup=${encodeURIComponent(meetup.id)}&member=${encodeURIComponent(viewer.memberId)}&limit=1`)) as { items?: { id: string }[] };
      const row = found.items?.[0];
      if (!row) throw e;
      await change(row.id);
    }
  }
  changed("responses");
  changed("meetups");
}

export interface StageCounts {
  total: number;
  counts: Partial<Record<Stage, number>>;
}

/** How many of the viewer's meetups are at each stage, whatever the list is filtered to. */
export function useMeetupStages(): StageCounts {
  const session = useSession();
  const signedIn = Boolean(session);
  const [state, setState] = useState<StageCounts>({ total: 0, counts: {} });
  useEffect(() => {
    if (!signedIn) return undefined;
    let live = true;
    const load = () => {
      read("/meetup-stages").then((raw) => {
        if (live) setState(raw as StageCounts);
      }).catch(() => undefined);
    };
    load();
    const stop = watch("meetups", load);
    return () => {
      live = false;
      stop();
    };
  }, [signedIn]);
  return state;
}
