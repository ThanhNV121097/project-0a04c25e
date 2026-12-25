import { useParams } from "react-router-dom";
import { T } from "../editable";
import { useCollection } from "../data";
import { useRecordMeta } from "../seo";
import PublicShell from "../components/PublicShell";
import ChartCard from "../components/ChartCard";
import ProgressRows from "../components/ProgressRows";
import JoinAnswers from "../components/JoinAnswers";
import { JoinCalendar, JoinPay } from "../components/JoinExtras";
import DrinkPicker from "../components/DrinkPicker";
import Icon from "../components/Icon";
import { useGuest } from "../lib/guest";
import { formatDate, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, type Meetup, type MenuItem, type Member, type Order, type Venue } from "../lib/meetup";

/** The invite page: one column, no sidebar, no account. A friend answers, picks a drink and finds their way back with a personal link. */
export default function Join() {
  const { code } = useParams();
  const { items } = useCollection<Meetup>("meetups", { where: { invite_code: code ?? "-" }, pageSize: 1 });
  const meetup = items[0];
  useRecordMeta(meetup ? { name: meetup.name, description: meetup.description } : null);
  return (
    <PublicShell width="max-w-[640px]">
      {meetup ? <JoinBody meetup={meetup} /> : <ChartCard title={<T k="app.join.missing" />}><p className="text-body"><T k="app.join.missingLine" /></p></ChartCard>}
    </PublicShell>
  );
}

function JoinBody({ meetup }: { meetup: Meetup }) {
  const { response, remember } = useGuest(meetup.id, meetup.invite_code);
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { where: { venue: meetup.venue ?? "-" }, pageSize: 100 });
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const w = useWords("app.join");
  const venue = venues.find((v) => v.id === meetup.venue);
  const slot = meetup.chosen_slot ?? "";
  const organizer = members.find((m) => m.id === meetup.organizer)?.name ?? "";
  const ordered = orders.some((o) => (response?.member ? o.member === response.member : o.name === response?.name));
  const steps = [
    { key: "answer", label: w("step.answer"), value: response ? 100 : 0, tone: "danger" as const, text: response ? w("done") : w("todo") },
    { key: "drink", label: w("step.drink"), value: ordered ? 100 : 0, tone: "accent" as const, text: ordered ? w("done") : w("todo") },
    { key: "time", label: w("step.time"), value: slot ? 100 : 0, tone: "warning" as const, text: slot ? w("locked") : w("open") },
  ];
  return (
    <div className="space-y-6">
      <section className="rounded bg-gradient-to-b from-sidebar-top to-sidebar-bottom p-6 text-accent-ink shadow-md">
        <p className="text-fine font-bold uppercase tracking-wider">{fill(w("invited"), { name: organizer })}</p>
        <h1 className="mt-2 text-h1 font-bold">{meetup.name}</h1>
        {meetup.description && <p className="mt-2 max-w-[48ch] text-body">{meetup.description}</p>}
        <p className="mt-4 flex items-start gap-2 text-body font-semibold tabular-nums">
          <Icon name="date" size={18} className="mt-0.5" />
          {slot ? `${formatDate(slot, "long")}, ${formatTime(slot)}${venue ? ` · ${venue.name}` : ""}` : fill(w("options"), { n: meetup.slots.length })}
        </p>
      </section>
      <section><ChartCard title={<T k="app.join.steps" />}><ProgressRows rows={steps} /></ChartCard></section>
      <section><JoinAnswers key={response?.id ?? "new"} meetup={meetup} response={response} onSaved={remember} /></section>
      {response?.rsvp !== "not_going" && (
        <section>
          {response && meetup.venue ? <DrinkPicker meetup={meetup} menu={menu} who={{ member: response.member, name: response.name }} stacked /> : <ChartCard title={<T k="app.drinks.pick" />}><p className="text-body"><T k={meetup.venue ? "app.join.drinkAfter" : "app.join.drinkWait"} /></p></ChartCard>}
        </section>
      )}
      <section><JoinCalendar key={response?.id ?? "none"} meetup={meetup} venue={venue} response={response} /></section>
      <section><JoinPay meetup={meetup} response={response} /></section>
    </div>
  );
}
