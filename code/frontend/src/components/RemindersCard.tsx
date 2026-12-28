import { T } from "../editable";
import { useCollection } from "../data";
import ChartCard from "./ChartCard";
import Icon from "./Icon";
import { formatDateTime } from "../lib/format";
import { channelOf, reminderPlan } from "../lib/reminders";
import { useWords } from "../lib/words";
import { fill, type Meetup, type Member, type Response } from "../lib/meetup";

/**
 * The two reminders of a meetup — one day and one hour before — and who is due
 * each, by email or by Zalo. It shows the schedule; nothing here claims a
 * reminder has been sent.
 */
export default function RemindersCard({ meetup }: { meetup: Meetup }) {
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const w = useWords("app.reminders");
  const going = responses.filter((r) => r.rsvp === "going");
  const channels = going.map((r) => channelOf(r, members.find((m) => m.id === r.member)));
  const plan = reminderPlan(meetup.chosen_slot ?? "", channels);
  return (
    <ChartCard title={<T k="app.reminders.title" />}>
      {plan.length === 0 ? (
        <p className="max-w-[60ch] text-body"><T k="app.reminders.waiting" /></p>
      ) : (
        <ul className="space-y-4" data-testid="reminders">
          {plan.map((r) => (
            <li key={r.key} className="flex gap-3">
              <Icon name="notify" size={18} className="mt-0.5 text-accent-text" />
              <div className="min-w-0">
                <p className="text-body font-semibold text-ink">{w(r.key)} <span className="font-normal text-ink-soft">· <span className="tabular-nums">{formatDateTime(r.at, "medium")}</span></span></p>
                <p className="text-body text-ink-soft">{fill(w("line"), { email: r.email, zalo: r.zalo })}</p>
              </div>
            </li>
          ))}
        </ul>
      )}
      {plan.length > 0 && <p className="mt-4 text-caption text-ink-soft">{fill(w("due"), { names: going.map((g) => g.name).join(", ") || "—" })}</p>}
      <p className="mt-4 text-caption text-ink-soft" data-testid="reminders-not-sent"><T k="app.reminders.notSent" /></p>
    </ChartCard>
  );
}
