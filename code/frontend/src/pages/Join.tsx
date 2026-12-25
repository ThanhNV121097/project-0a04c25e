import { useParams } from "react-router-dom";
import { T } from "../editable";
import { useCollection } from "../data";
import { useRecordMeta } from "../seo";
import PublicShell from "../components/PublicShell";
import ChartCard from "../components/ChartCard";
import ProgressRows, { type ProgressRow } from "../components/ProgressRows";
import JoinAnswers from "../components/JoinAnswers";
import { JoinCalendar, JoinPay } from "../components/JoinExtras";
import DrinkPicker from "../components/DrinkPicker";
import Icon from "../components/Icon";
import { useGuest } from "../lib/guest";
import { formatDate, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, type Meetup, type MenuItem, type Member, type Order, type Response, type Venue } from "../lib/meetup";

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

/** The gradient block that opens the page: who invited you, what it is, and when and where once that is locked. */
function Banner({ meetup, organizer, venue }: { meetup: Meetup; organizer: string; venue?: Venue }) {
  const w = useWords("app.join");
  const slot = meetup.chosen_slot ?? "";
  const place = venue ? ` · ${venue.name}` : "";
  return (
    <section className="rounded bg-gradient-to-b from-sidebar-top to-sidebar-bottom p-6 text-accent-ink shadow-md">
      <p className="text-fine font-bold uppercase tracking-wider">{fill(w("invited"), { name: organizer })}</p>
      <h1 className="mt-2 text-h1 font-bold">{meetup.name}</h1>
      <p className="mt-2 max-w-[48ch] text-body">{meetup.description}</p>
      <p className="mt-4 flex items-start gap-2 text-body font-semibold tabular-nums">
        <Icon name="date" size={18} className="mt-0.5" />
        {slot ? `${formatDate(slot, "long")}, ${formatTime(slot)}${place}` : fill(w("options"), { n: meetup.slots.length })}
      </p>
    </section>
  );
}

function stepRows(w: (k: string) => string, answered: boolean, ordered: boolean, locked: boolean): ProgressRow[] {
  const state = (yes: boolean, yesWord: string, noWord: string) => (yes ? yesWord : noWord);
  return [
    { key: "answer", label: w("step.answer"), value: answered ? 100 : 0, tone: "danger", text: state(answered, w("done"), w("todo")) },
    { key: "drink", label: w("step.drink"), value: ordered ? 100 : 0, tone: "accent", text: state(ordered, w("done"), w("todo")) },
    { key: "time", label: w("step.time"), value: locked ? 100 : 0, tone: "warning", text: state(locked, w("locked"), w("open")) },
  ];
}

function Drinks({ meetup, response, menu }: { meetup: Meetup; response?: Response; menu: readonly MenuItem[] }) {
  if (response && meetup.venue) return <DrinkPicker meetup={meetup} menu={menu} who={{ member: response.member, name: response.name }} stacked />;
  return <ChartCard title={<T k="app.drinks.pick" />}><p className="text-body"><T k={meetup.venue ? "app.join.drinkAfter" : "app.join.drinkWait"} /></p></ChartCard>;
}

function JoinBody({ meetup }: { meetup: Meetup }) {
  const { response, remember } = useGuest(meetup.id, meetup.invite_code);
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { where: { venue: meetup.venue ?? "-" }, pageSize: 100 });
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const w = useWords("app.join");
  const ordered = orders.some((o) => (response?.member ? o.member === response.member : o.name === response?.name));
  return (
    <div className="space-y-6">
      <Banner meetup={meetup} organizer={members.find((m) => m.id === meetup.organizer)?.name ?? ""} venue={venues.find((v) => v.id === meetup.venue)} />
      <section><ChartCard title={<T k="app.join.steps" />}><ProgressRows rows={stepRows(w, Boolean(response), ordered, Boolean(meetup.chosen_slot))} /></ChartCard></section>
      <section><JoinAnswers key={response?.id ?? "new"} meetup={meetup} response={response} onSaved={remember} /></section>
      {response?.rsvp !== "not_going" && <section><Drinks meetup={meetup} response={response} menu={menu} /></section>}
      <section><JoinCalendar key={response?.id ?? "none"} meetup={meetup} venue={venues.find((v) => v.id === meetup.venue)} response={response} /></section>
      <section><JoinPay meetup={meetup} response={response} /></section>
    </div>
  );
}
