import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import FigureCard from "../components/FigureCard";
import ChartCard from "../components/ChartCard";
import LineChart from "../components/LineChart";
import RingChart from "../components/RingChart";
import ProgressRows from "../components/ProgressRows";
import SwatchCards from "../components/SwatchCards";
import AfterLaunch from "../components/AfterLaunch";
import Icon, { type IconName } from "../components/Icon";
import { formatDate, formatPrice, formatTime, businessNow } from "../lib/format";
import { overview, monthlySpend } from "../lib/stats";
import { useWords } from "../lib/words";
import { STAGES, fill, stageOf, type Meetup, type Payment, type Response, type Venue } from "../lib/meetup";
import { BTN, BTN_OUTLINE } from "../lib/tone";

const RULE_ICONS: IconName[] = ["lock", "check", "hours"];

/** The overview: four figures, the spending line beside who is coming, meetups in progress beside what is next. */
export default function Home() {
  const { items: meetups } = useCollection<Meetup>("meetups", { pageSize: 100, sort: "date" });
  const { items: responses } = useCollection<Response>("responses", { pageSize: 200 });
  const { items: payments } = useCollection<Payment>("payments", { pageSize: 200 });
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const months = useContent<string[]>("app.months");
  const w = useWords("pages.home");
  const a = useWords("app");
  const o = overview(meetups, responses, payments, businessNow().day);
  const next = o.upcoming[0];
  const venueOf = (m?: Meetup) => venues.find((v) => v.id === m?.venue)?.name ?? "";
  const pct = o.invited ? Math.round((100 * o.answered) / o.invited) : 0;

  const there = responses.filter((r) => r.meetup === next?.id);
  const going = there.filter((r) => r.rsvp === "going").length;
  const notGoing = there.filter((r) => r.rsvp === "not_going").length;
  const slices = [
    { key: "going", label: a("rsvp.going"), value: going, tone: "success" as const },
    { key: "not", label: a("rsvp.not_going"), value: notGoing, tone: "danger" as const },
    { key: "wait", label: a("rsvp.pending"), value: Math.max(0, (next?.invited ?? 0) - going - notGoing), tone: "secondary" as const },
  ];

  const open = meetups.filter((m) => m.status !== "settled").sort((x, y) => stageOf(x.status).pct - stageOf(y.status).pct || x.date.localeCompare(y.date));
  const lastDone = [...meetups].filter((m) => m.status === "settled").sort((x, y) => y.date.localeCompare(x.date))[0];
  const rows = [...open, ...(lastDone ? [lastDone] : [])].slice(0, 5).map((m) => {
    const s = stageOf(m.status);
    return { key: m.id, label: m.name, value: s.pct, text: s.pct === 100 ? w("progress.complete") : undefined, tone: s.tone, to: `/meetups/${m.id}` };
  });
  const count = (n: number) => fill(n === 1 ? w("legend.count_one") : w("legend.count"), { n });
  const swatches = [
    ...STAGES.map((s) => ({ key: s.key, name: a(`stage.${s.key}`), code: count(meetups.filter((m) => m.status === s.key).length), tone: s.tone, to: `/meetups?status=${s.key}` })),
    { key: "all", name: w("legend.all"), code: count(meetups.length), tone: "secondary" as const, to: "/meetups" },
  ];
  const when = next?.chosen_slot ?? next?.slots[0] ?? "";

  return (
    <AppShell>
      <PageTitle k="pages.home.title" testid="overview-title">
        <Link to="/meetups/new" data-magnetic className={BTN} data-testid="new-meetup">
          <Icon name="plus" size={16} /><T k="pages.home.newMeetup" />
        </Link>
      </PageTitle>

      <section className="grid gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("fig.label")}>
        <FigureCard label={<T k="pages.home.fig.upcoming" />} tone="accent" icon="date" count
          sub={next ? fill(w("fig.upcomingSub"), { name: next.name, date: formatDate(when, "medium") }) : w("fig.upcomingNone")}>{o.upcoming.length}</FigureCard>
        <FigureCard label={<T k="pages.home.fig.answers" />} tone="success" icon="people" bar={pct} sub={fill(w("fig.answersSub"), { n: o.answered, total: o.invited })}>{pct}%</FigureCard>
        <FigureCard label={<T k="pages.home.fig.split" />} tone="info" icon="wallet" sub={fill(w("fig.splitSub"), { owed: formatPrice(o.owed) })}>{formatPrice(o.toSplit)}</FigureCard>
        <FigureCard label={<T k="pages.home.fig.unpaid" />} tone="warning" icon="alert" count
          sub={o.unpaid.length ? o.unpaid.map((p) => p.name).join(", ") : w("fig.unpaidNone")}>{o.unpaid.length}</FigureCard>
      </section>

      <section className="mt-6 grid gap-6 xl:grid-cols-12">
        <ChartCard title={<T k="pages.home.spend.title" />} className="xl:col-span-8" menu={[{ label: w("menu.meetups"), to: "/meetups" }, { label: w("menu.habits"), to: "/habits" }]}>
          <LineChart points={monthlySpend(meetups, months)} format={(n) => formatPrice(n)} label={w("spend.aria")} />
        </ChartCard>
        <ChartCard title={<T k="pages.home.ring.title" />} className="xl:col-span-4" menu={next ? [{ label: w("menu.open"), to: `/meetups/${next.id}` }] : []}>
          {next && <p className="mb-4 text-body font-semibold text-ink">{next.name}</p>}
          <RingChart slices={slices} label={w("ring.aria")} />
        </ChartCard>
      </section>

      <section className="mt-6 grid gap-6 lg:grid-cols-2">
        <div className="min-w-0 space-y-6">
          <ChartCard title={<T k="pages.home.progress.title" />} menu={[{ label: w("menu.meetups"), to: "/meetups" }]}>
            <ProgressRows rows={rows} />
          </ChartCard>
          <SwatchCards items={swatches} />
        </div>
        <div className="min-w-0 space-y-6">
          <ChartCard title={<T k="pages.home.next.title" />} menu={next ? [{ label: w("menu.open"), to: `/meetups/${next.id}` }] : []}>
            {next ? (
              <>
                <p className="max-w-[60ch] text-body">{fill(w("next.line"), { name: next.name, date: formatDate(when, "long"), time: formatTime(when), venue: venueOf(next) || w("next.noVenue") })}</p>
                <Link to={`/meetups/${next.id}`} className="mt-3 inline-flex items-center gap-1.5 text-body font-semibold text-accent-text hover:underline">
                  <T k="pages.home.next.open" /><Icon name="arrow" size={16} />
                </Link>
                <AfterLaunch className="mt-4">
                  <button type="button" className={BTN_OUTLINE}><Icon name="date" size={16} /><T k="pages.home.next.google" /></button>
                </AfterLaunch>
              </>
            ) : (
              <>
                <p className="max-w-[60ch] text-body"><T k="pages.home.next.empty" /></p>
                <Link to="/meetups/new" className={`${BTN} mt-3`}><Icon name="plus" size={16} /><T k="pages.home.newMeetup" /></Link>
              </>
            )}
          </ChartCard>
          <ChartCard title={<T k="pages.home.rules.title" />}>
            <ul className="space-y-3 text-body">
              {RULE_ICONS.map((name, i) => (
                <li key={name} className="flex gap-3"><Icon name={name} size={16} className="mt-1 text-accent-text" /><T k={`pages.home.rules.items.${i}`} /></li>
              ))}
            </ul>
          </ChartCard>
        </div>
      </section>
    </AppShell>
  );
}
