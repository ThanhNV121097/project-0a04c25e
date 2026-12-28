import { useParams } from "react-router-dom";
import { T } from "../editable";
import { useRecordMeta } from "../seo";
import PublicShell from "../components/PublicShell";
import ChartCard from "../components/ChartCard";
import ProgressRows, { type ProgressRow } from "../components/ProgressRows";
import JoinAnswers from "../components/JoinAnswers";
import { JoinCalendar, JoinPay } from "../components/JoinExtras";
import DrinkPicker from "../components/DrinkPicker";
import Icon from "../components/Icon";
import { meetupOf, rememberToken, useInvite, type Invite } from "../lib/guest";
import { formatDate, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, type Meetup, type MenuItem, type Response, type Venue } from "../lib/meetup";

/** The invite page: one column, no sidebar, no account. A friend answers, picks a drink and finds their way back with a personal link. */
export default function Join() {
  const { code = "" } = useParams();
  const { status, invite, reload } = useInvite(code);
  useRecordMeta(invite ? { name: invite.meetup.name, description: invite.meetup.description } : null);
  return (
    <PublicShell width="max-w-[640px]">
      {status === "ready" && invite && <JoinBody invite={invite} code={code} reload={reload} />}
      {status === "missing" && <ChartCard title={<T k="app.join.missing" />}><p className="text-body"><T k="app.join.missingLine" /></p></ChartCard>}
      {status === "error" && <ChartCard title={<T k="app.join.loadError" />}><p className="text-body"><T k="app.join.loadErrorLine" /></p></ChartCard>}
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

function JoinBody({ invite, code, reload }: { invite: Invite; code: string; reload: () => void }) {
  const w = useWords("app.join");
  const meetup = meetupOf(invite, code);
  const response = invite.me.response;
  const venue: Venue | undefined = invite.venue ? { ...invite.venue, kind: "", notes: "" } : undefined;
  const saved = (token: string | undefined) => {
    if (token) rememberToken(code, token);
    reload();
  };
  return (
    <div className="space-y-6">
<<<<<<< refs/heads/feature/split-the-bill-payments-transfer-qr-and-mark-who-h-ui
      <Banner meetup={meetup} organizer={members.find((m) => m.id === meetup.organizer)?.name ?? ""} venue={venues.find((v) => v.id === meetup.venue)} />
      <section><ChartCard title={<T k="app.join.steps" />}><ProgressRows rows={stepRows(w, Boolean(response), ordered, Boolean(meetup.chosen_slot))} /></ChartCard></section>
      <section><JoinAnswers meetup={meetup} response={response} onSaved={remember} /></section>
      {response?.rsvp !== "not_going" && <section><Drinks meetup={meetup} response={response} menu={menu} /></section>}
      <section><JoinCalendar key={response?.id ?? "none"} meetup={meetup} venue={venues.find((v) => v.id === meetup.venue)} response={response} /></section>
      <section><JoinPay meetup={meetup} /></section>
=======
      <Banner meetup={meetup} organizer={invite.meetup.organizer_name} venue={venue} />
      <section><ChartCard title={<T k="app.join.steps" />}><ProgressRows rows={stepRows(w, Boolean(response), invite.me.orders.length > 0, Boolean(meetup.chosen_slot))} /></ChartCard></section>
      <section><JoinAnswers meetup={meetup} response={response} onSaved={saved} /></section>
      {response?.rsvp !== "not_going" && <section><Drinks meetup={meetup} response={response} menu={invite.menu} /></section>}
      <section><JoinCalendar key={response?.id ?? "none"} meetup={meetup} venue={venue} response={response} /></section>
      <section><JoinPay meetup={meetup} response={response} /></section>
>>>>>>> refs/heads/main
    </div>
  );
}
