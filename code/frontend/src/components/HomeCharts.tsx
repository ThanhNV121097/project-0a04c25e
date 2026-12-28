import { T, useContent } from "../editable";
import ChartCard from "./ChartCard";
import LineChart from "./LineChart";
import RingChart from "./RingChart";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { monthName, type OverviewFigures } from "../lib/overview";

/** What the group spent each month, beside who is coming to the next meetup. */
export default function HomeCharts({ data }: { data: OverviewFigures }) {
  const months = useContent<string[]>("app.months");
  const w = useWords("pages.home");
  const a = useWords("app");
  const next = data.next_meetup;
  const slices = [
    { key: "going", label: a("rsvp.going"), value: next?.going ?? 0, tone: "success" as const },
    { key: "not", label: a("rsvp.not_going"), value: next?.not_going ?? 0, tone: "danger" as const },
    { key: "wait", label: a("rsvp.pending"), value: next?.no_answer ?? 0, tone: "secondary" as const },
  ];
  return (
    <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
      <ChartCard title={<T k="pages.home.spend.title" />} className="xl:col-span-8" menu={[{ label: w("menu.meetups"), to: "/meetups" }, { label: w("menu.habits"), to: "/habits" }]}>
        <LineChart points={data.spending.map((s) => ({ label: monthName(s.month, months), value: s.amount }))} format={(n) => formatPrice(n)} label={w("spend.aria")} />
      </ChartCard>
      <ChartCard title={<T k="pages.home.ring.title" />} className="xl:col-span-4" menu={next ? [{ label: w("menu.open"), to: `/meetups/${next.id}` }] : []}>
        {next && <p className="mb-4 text-body font-semibold text-ink">{next.name}</p>}
        <RingChart slices={slices} label={w("ring.aria")} />
      </ChartCard>
    </section>
  );
}
