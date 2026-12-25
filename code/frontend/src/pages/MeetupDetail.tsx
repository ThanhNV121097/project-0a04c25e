import { Link, useParams } from "react-router-dom";
import { T } from "../editable";
import { useCollection, useRecord } from "../data";
import { useRecordMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import FigureCard from "../components/FigureCard";
import ChartCard from "../components/ChartCard";
import ProgressRows from "../components/ProgressRows";
import StatusBadge from "../components/StatusBadge";
import MeetupPeople from "../components/MeetupPeople";
import RemindersCard from "../components/RemindersCard";
import CopyButton from "../components/CopyButton";
import AfterLaunch from "../components/AfterLaunch";
import SpecList from "../components/SpecList";
import Icon from "../components/Icon";
import { formatDate, formatPrice, formatTime } from "../lib/format";
import { buildIcs, downloadIcs } from "../lib/ics";
import { useWords } from "../lib/words";
import { fill, indexById, orderTotal, type MenuItem, type Meetup, type Member, type Order, type Payment, type Response, type Venue } from "../lib/meetup";
import { BTN, BTN_OUTLINE } from "../lib/tone";

const NEXT_TO = { surveying: "/survey", locked: "/drinks", ordering: "/drinks", split: "/bill", settled: "/bill" } as const;

/** One meetup: its facts, how far along it is, the invite link, who is coming, the calendar and the reminders. */
export default function MeetupDetail() {
  const { id } = useParams();
  const { item: m } = useRecord<Meetup>("meetups", id);
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: id }, pageSize: 100 });
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: id }, pageSize: 200 });
  const { items: payments } = useCollection<Payment>("payments", { where: { meetup: id }, pageSize: 100 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const w = useWords("pages.meetup");
  useRecordMeta(m ? { name: m.name, description: m.description } : null);

  if (!m) {
    return (
      <AppShell>
        <PageTitle k="pages.meetup.missing" />
        <section><ChartCard title={<T k="pages.meetup.missingCard" />}><p className="mb-3 text-body"><T k="pages.meetup.missingLine" /></p><Link to="/meetups" className={BTN}><Icon name="back" size={16} /><T k="pages.meetup.all" /></Link></ChartCard></section>
      </AppShell>
    );
  }

  const venueBy = indexById(venues);
  const venue = venueBy[m.venue ?? ""];
  const going = responses.filter((r) => r.rsvp === "going");
  const notGoing = responses.filter((r) => r.rsvp === "not_going").length;
  const menuBy = indexById(menu);
  const drinks = orders.reduce((s, o) => s + (o.qty || 1), 0);
  const orderers = new Set(orders.map((o) => o.member || o.name)).size;
  const paid = payments.filter((p) => p.status === "paid").length;
  const pct = (n: number, d: number) => (d > 0 ? Math.min(100, Math.round((100 * n) / d)) : 0);
  const slot = m.chosen_slot ?? "";
  const link = `/join/${m.invite_code}`;
  const journey = [
    { key: "answers", label: w("journey.answers"), value: pct(responses.length, m.invited), tone: "danger" as const, to: `/survey?m=${m.id}`, text: `${responses.length} / ${m.invited}` },
    { key: "lock", label: w("journey.lock"), value: slot ? 100 : 0, tone: "warning" as const, to: `/survey?m=${m.id}`, text: slot ? w("journey.done") : w("journey.waiting") },
    { key: "orders", label: w("journey.orders"), value: m.orders_locked ? 100 : pct(orderers, going.length), tone: "accent" as const, to: `/drinks?m=${m.id}`, text: m.orders_locked ? w("journey.locked") : `${orderers} / ${going.length}` },
    { key: "bill", label: w("journey.bill"), value: m.status === "split" || m.status === "settled" ? 100 : 0, tone: "info" as const, to: `/bill?m=${m.id}`, text: m.status === "split" || m.status === "settled" ? w("journey.done") : w("journey.waiting") },
    { key: "paid", label: w("journey.paid"), value: m.status === "settled" ? 100 : pct(paid, payments.length), tone: "success" as const, to: `/bill?m=${m.id}`, text: payments.length ? `${paid} / ${payments.length}` : w("journey.waiting") },
  ];
  const addToCalendar = () => downloadIcs(m.name, buildIcs({ uid: m.id, title: m.name, start: slot, location: venue ? `${venue.name}, ${venue.area}` : undefined, description: m.description }));
  const proposed = (m.venue_options ?? []).map((v) => venueBy[v]?.name).filter(Boolean).join(", ");

  return (
    <AppShell>
      <PageTitle title={<span className="flex flex-wrap items-center gap-3">{m.name}<StatusBadge stage={m.status} /></span>} testid="meetup-title">
        <Link to={`${NEXT_TO[m.status]}?m=${m.id}`} data-magnetic className={BTN} data-testid="next-step"><Icon name="arrow" size={16} /><T k={`pages.meetup.next.${m.status}`} /></Link>
        <button type="button" onClick={addToCalendar} disabled={!slot} className={BTN_OUTLINE} data-testid="add-to-calendar"><Icon name="date" size={16} /><T k="pages.meetup.addToCalendar" /></button>
      </PageTitle>

      <section className="grid gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
        <FigureCard label={<T k="pages.meetup.fig.when" />} tone="accent" icon="date" sub={slot ? `${formatTime(slot)} · ${venue?.name ?? w("fig.noVenue")}` : fill(w("fig.slots"), { n: m.slots.length })}>{slot ? formatDate(slot, "medium") : w("fig.voting")}</FigureCard>
        <FigureCard label={<T k="pages.meetup.fig.answered" />} tone="success" icon="people" bar={pct(responses.length, m.invited)} sub={fill(w("fig.answeredSub"), { n: responses.length, total: m.invited })}>{pct(responses.length, m.invited)}%</FigureCard>
        <FigureCard label={<T k="pages.meetup.fig.going" />} tone="info" icon="check" count sub={fill(w("fig.goingSub"), { n: notGoing })}>{going.length}</FigureCard>
        <FigureCard label={<T k="pages.meetup.fig.drinks" />} tone="warning" icon="coffee" count sub={formatPrice(orderTotal(orders, menuBy))}>{drinks}</FigureCard>
      </section>

      <section className="mt-6 grid gap-6 xl:grid-cols-12">
        <div className="min-w-0 space-y-6 xl:col-span-7">
          <ChartCard title={<T k="pages.meetup.journey.title" />}><ProgressRows rows={journey} /></ChartCard>
          <ChartCard title={<T k="pages.meetup.details.title" />}>
            {m.description && <p className="mb-4 max-w-[60ch] text-body">{m.description}</p>}
            <SpecList items={[
              [w("details.organizer"), members.find((x) => x.id === m.organizer)?.name ?? ""],
              [w("details.venue"), venue ? `${venue.name}, ${venue.area}` : proposed || w("fig.noVenue")],
              [w("details.slots"), m.slots.map((s) => `${formatDate(s, "medium")} ${formatTime(s)}`).join(" · ")],
              [w("details.zone"), w("details.zoneValue")],
            ]} />
          </ChartCard>
        </div>
        <div className="min-w-0 space-y-6 xl:col-span-5">
          <ChartCard title={<T k="pages.meetup.invite.title" />}>
            <p className="mb-3 max-w-[48ch] text-body"><T k="pages.meetup.invite.line" /></p>
            <code data-testid="invite-link" className="block break-all rounded-sm border border-line bg-ground px-3 py-2 text-body text-ink">{link}</code>
            <div className="mt-3 flex flex-wrap gap-2">
              <CopyButton value={`${window.location.origin}${link}`} testid="copy-invite" />
              <Link to={link} className={BTN_OUTLINE}><Icon name="external" size={16} /><T k="pages.meetup.invite.open" /></Link>
            </div>
          </ChartCard>
          <MeetupPeople meetup={m} />
        </div>
      </section>

      <section className="mt-6 grid gap-6 lg:grid-cols-2">
        <ChartCard title={<T k="pages.meetup.calendar.title" />}>
          <p className="mb-4 max-w-[60ch] text-body"><T k="pages.meetup.calendar.line" /></p>
          <AfterLaunch><button type="button" className={BTN_OUTLINE}><Icon name="date" size={16} /><T k="pages.meetup.calendar.google" /></button></AfterLaunch>
        </ChartCard>
        <RemindersCard meetup={m} />
      </section>
    </AppShell>
  );
}
