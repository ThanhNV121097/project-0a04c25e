import { useEffect, useState } from "react";
import { apiBase } from "./auth";

/** A local Vietnam time moved by some minutes, still a local time: 2026-12-30T15:00 − 1 day. */
export function shiftLocal(local: string, minutes: number): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})/.exec(local);
  if (!m) return "";
  const at = Date.UTC(+m[1], +m[2] - 1, +m[3], +m[4], +m[5]) + minutes * 60000;
  return new Date(at).toISOString().slice(0, 16);
}

/** One of the two reminders of a meetup, as GET /v1/meetups/{id}/reminders answers it. */
export interface ReminderEntry {
  key: "day_before" | "hour_before";
  /** Vietnam wall-clock text, 2026-12-29T15:00. */
  at: string;
  by_email: number;
  by_zalo: number;
}

export interface ReminderSchedule {
  state: "waiting" | "scheduled";
  entries: ReminderEntry[];
  due: string[];
}

/**
 * The schedule of a meetup's reminders, worked out by the server (the channel of
 * each person is theirs, else their account's, else email). It is the
 * organizer's: any answer but 200 leaves `schedule` empty and the card draws nothing.
 */
export function useReminders(meetupId: string, enabled: boolean): ReminderSchedule | undefined {
  const [schedule, setSchedule] = useState<ReminderSchedule>();
  useEffect(() => {
    if (!enabled) return;
    let live = true;
    fetch(`${apiBase}/v1/meetups/${encodeURIComponent(meetupId)}/reminders`, { credentials: "include", headers: { Accept: "application/json" } })
      .then(async (res) => (res.ok ? ((await res.json()) as ReminderSchedule) : undefined))
      .catch(() => undefined)
      .then((s) => {
        if (live) setSchedule(s);
      });
    return () => {
      live = false;
    };
  }, [meetupId, enabled]);
  return enabled ? schedule : undefined;
}
