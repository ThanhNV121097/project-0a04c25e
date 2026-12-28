/** A local Vietnam time moved by some minutes, still a local time: 2026-12-30T15:00 − 1 day. */
export function shiftLocal(local: string, minutes: number): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})/.exec(local);
  if (!m) return "";
  const at = Date.UTC(+m[1], +m[2] - 1, +m[3], +m[4], +m[5]) + minutes * 60000;
  return new Date(at).toISOString().slice(0, 16);
}

/** Which channel a person is reminded on: their own answer's choice, else their account's, else email. */
export function channelOf(response?: { reminder_channel?: unknown }, member?: { reminder_channel?: unknown }): "email" | "zalo" {
  const pick = (v: unknown) => (v === "zalo" || v === "email" ? v : undefined);
  return pick(response?.reminder_channel) ?? pick(member?.reminder_channel) ?? "email";
}

export interface Reminder {
  key: "day" | "hour";
  at: string;
  email: number;
  zalo: number;
}

/** The two reminders of a meetup, one day and one hour before, and how many people each goes to by email and by Zalo. */
export function reminderPlan(slot: string, channels: readonly (string | undefined)[]): Reminder[] {
  if (!slot) return [];
  const zalo = channels.filter((c) => c === "zalo").length;
  const email = channels.length - zalo;
  return [
    { key: "day", at: shiftLocal(slot, -1440), email, zalo },
    { key: "hour", at: shiftLocal(slot, -60), email, zalo },
  ];
}
