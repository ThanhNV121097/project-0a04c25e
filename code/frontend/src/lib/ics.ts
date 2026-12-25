/** The length of a meetup in the calendar file, in minutes. */
export const MEETUP_MINUTES = 90;

/** Vietnam is UTC+7 all year, so a local time is a UTC time seven hours earlier. */
const VN_OFFSET_MS = 7 * 3600 * 1000;

function utc(local: string, plusMinutes = 0): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})/.exec(local);
  if (!m) return "";
  const at = Date.UTC(+m[1], +m[2] - 1, +m[3], +m[4], +m[5]) - VN_OFFSET_MS + plusMinutes * 60000;
  return new Date(at).toISOString().replace(/[-:]/g, "").replace(/\.\d{3}/, "");
}

function esc(text: string): string {
  return text.replace(/\\/g, "\\\\").replace(/\n/g, "\\n").replace(/,/g, "\\,").replace(/;/g, "\\;");
}

export interface CalendarEvent {
  uid: string;
  title: string;
  /** Local Vietnam time, 2026-12-30T15:00 */
  start: string;
  location?: string;
  description?: string;
}

/** An .ics file any calendar app opens: the "Add to my calendar" button. */
export function buildIcs(e: CalendarEvent): string {
  const lines = [
    "BEGIN:VCALENDAR",
    "VERSION:2.0",
    "PRODID:-//Chot Dashboard//Meetup//EN",
    "BEGIN:VEVENT",
    `UID:${e.uid}@chot-dashboard`,
    `DTSTAMP:${utc(e.start)}`,
    `DTSTART:${utc(e.start)}`,
    `DTEND:${utc(e.start, MEETUP_MINUTES)}`,
    `SUMMARY:${esc(e.title)}`,
  ];
  if (e.location) lines.push(`LOCATION:${esc(e.location)}`);
  if (e.description) lines.push(`DESCRIPTION:${esc(e.description)}`);
  lines.push("END:VEVENT", "END:VCALENDAR");
  return lines.join("\r\n");
}

/** Hands the file to the browser; nothing leaves the machine. */
export function downloadIcs(name: string, ics: string): void {
  const url = URL.createObjectURL(new Blob([ics], { type: "text/calendar;charset=utf-8" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = `${name.replace(/[^\w.-]+/g, "-").replace(/^-|-$/g, "") || "meetup"}.ics`;
  a.click();
  URL.revokeObjectURL(url);
}
