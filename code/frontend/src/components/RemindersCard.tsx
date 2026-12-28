import { T } from "../editable";
import ChartCard from "./ChartCard";
import Icon from "./Icon";
import { formatDate, formatTime } from "../lib/format";
import { useReminders } from "../lib/reminders";
import { useSession } from "../lib/session";
import { useWords } from "../lib/words";
import { fill, type Meetup } from "../lib/meetup";

const LABEL = { day_before: "day", hour_before: "hour" } as const;

/** SRS SURV-008 writes a reminder as 29/12/2026 15:00: numeric date, no comma, hour padded (00:30, not 0:30). */
const stamp = (at: string) => `${formatDate(at)} ${formatTime(at).padStart(5, "0")}`;

/**
 * The two reminders of a meetup — one day and one hour before — and who is due
 * each, by email or by Zalo. It shows the schedule; nothing here claims a
 * reminder has been sent. The figures are the organizer's, so anyone else sees nothing.
 */
<<<<<<< refs/heads/feature/overview-dashboard-and-admin-platform-figures-ui
export default function RemindersCard({ meetup, name }: { meetup: Pick<Meetup, "id" | "chosen_slot">; name?: string }) {
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
=======
export default function RemindersCard({ meetup }: { meetup: Meetup }) {
  const session = useSession();
  const mine = Boolean(session && (session.role === "admin" || session.id === meetup.organizer));
  const schedule = useReminders(meetup.id, mine);
>>>>>>> refs/heads/main
  const w = useWords("app.reminders");
  if (!schedule) return null;
  const waiting = schedule.state === "waiting";
  return (
    <ChartCard title={<T k="app.reminders.title" />}>
<<<<<<< refs/heads/feature/overview-dashboard-and-admin-platform-figures-ui
      {name && <p className="mb-3 text-body font-semibold text-ink">{fill(w("for"), { name })}</p>}
      {plan.length === 0 ? (
=======
      <div data-testid="reminders">
      {waiting ? (
>>>>>>> refs/heads/main
        <p className="max-w-[60ch] text-body"><T k="app.reminders.waiting" /></p>
      ) : (
        <ul className="space-y-4">
          {schedule.entries.map((r) => (
            <li key={r.key} className="flex gap-3">
              <Icon name="notify" size={18} className="mt-0.5 text-accent-text" />
              <div className="min-w-0">
                <p className="text-body font-semibold text-ink">{w(LABEL[r.key])} <span className="font-normal text-ink-soft">· <span className="tabular-nums">{stamp(r.at)}</span></span></p>
                <p className="text-body text-ink-soft">{fill(w("line"), { email: r.by_email, zalo: r.by_zalo })}</p>
              </div>
            </li>
          ))}
        </ul>
      )}
      {!waiting && <p className="mt-4 text-caption text-ink-soft">{fill(w("due"), { names: schedule.due.join(", ") || "—" })}</p>}
      <p className="mt-4 text-caption text-ink-soft" data-testid="reminders-not-sent"><T k="app.reminders.notSent" /></p>
      </div>
    </ChartCard>
  );
}
