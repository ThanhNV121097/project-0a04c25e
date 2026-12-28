import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import FigureCard from "./FigureCard";
import ChartCard from "./ChartCard";
import LineChart from "./LineChart";
import RingChart from "./RingChart";
import ProgressRows from "./ProgressRows";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { STAGES, fill } from "../lib/meetup";
import { monthName, type AdminFigures } from "../lib/overview";

const TABLES = ["meetups", "members", "venues", "menu-items", "responses", "orders", "payments", "banks"] as const;
const TONES = ["accent", "success", "info", "warning", "danger"] as const;

/** Platform totals, meetups per month and per stage, the busiest organizers and the way into the data tables. */
export default function PlatformFigures({ data }: { data: AdminFigures }) {
  const months = useContent<string[]>("app.months");
  const w = useWords("pages.admin");
  const a = useWords("app");
  const most = Math.max(1, ...data.busiest_organizers.map((o) => o.meetups));
  return (
    <>
      <h2 className="sr-only">{w("figures")}</h2>
      <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
        <FigureCard label={<T k="pages.admin.fig.meetups" />} tone="accent" icon="bookings" count>{data.meetups}</FigureCard>
        <FigureCard label={<T k="pages.admin.fig.members" />} tone="success" icon="people" count>{data.members}</FigureCard>
        <FigureCard label={<T k="pages.admin.fig.split" />} tone="info" icon="wallet">{formatPrice(data.money_split)}</FigureCard>
        <FigureCard label={<T k="pages.admin.fig.rate" />} tone="warning" icon="done" bar={data.collected_percent}
          sub={fill(w("fig.rateSub"), { n: formatPrice(data.outstanding) })}>{data.collected_percent}%</FigureCard>
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <ChartCard title={<T k="pages.admin.line.title" />} className="xl:col-span-8">
          <LineChart points={data.meetups_per_month.map((p) => ({ label: monthName(p.month, months), value: p.count }))} format={(n) => String(n)} label={w("line.aria")} />
        </ChartCard>
        <ChartCard title={<T k="pages.admin.ring.title" />} className="xl:col-span-4">
          <RingChart label={w("ring.aria")} slices={STAGES.map((s) => ({ key: s.key, label: a(`stage.${s.key}`), value: data.meetups_by_stage[s.key] ?? 0, tone: s.tone }))} />
        </ChartCard>
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
        <ChartCard title={<T k="pages.admin.top.title" />}>
          <ProgressRows rows={data.busiest_organizers.map((o, i) => ({ key: o.member, label: o.name, value: Math.round((100 * o.meetups) / most), text: String(o.meetups), tone: TONES[i % TONES.length] }))} />
        </ChartCard>
        <ChartCard title={<T k="pages.admin.data.title" />}>
          <p className="mb-3 max-w-[60ch] text-body"><T k="pages.admin.data.line" /></p>
          <ul className="grid gap-x-6 gap-y-1 sm:grid-cols-2">
            {TABLES.map((t) => (
              <li key={t}><Link to={`/admin/data/${t}`} className="inline-flex items-center gap-2 py-1 text-body font-semibold text-accent-text hover:underline"><Icon name="arrow" size={14} />{w(`nav.${t === "menu-items" ? "menu" : t}`)}</Link></li>
            ))}
          </ul>
        </ChartCard>
      </section>
    </>
  );
}
