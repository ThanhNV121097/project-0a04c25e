import { T } from "../editable";
import ChartCard from "./ChartCard";
import BarChart from "./BarChart";
import RingChart from "./RingChart";
import ProgressRows from "./ProgressRows";
import Avatar from "./Avatar";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import type { Point } from "../lib/stats";
import type { PayerRow } from "../lib/habits";
import type { Tone } from "../lib/meetup";

const TONES: Tone[] = ["accent", "success", "info", "warning", "danger", "secondary"];

/** When the group is free, and which venues it keeps going back to. */
export function WhenWhere({ hours, venues }: { hours: readonly Point[]; venues: readonly Point[] }) {
  const w = useWords("pages.habits");
  return (
    <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
      <ChartCard title={<T k="pages.habits.hours.title" />} className="xl:col-span-8">
        <p className="mb-4 max-w-[60ch] text-body"><T k="pages.habits.hours.line" /></p>
        <BarChart points={hours} label={w("hours.aria")} />
      </ChartCard>
      <ChartCard title={<T k="pages.habits.venues.title" />} className="xl:col-span-4">
        <RingChart label={w("venues.aria")} slices={venues.map((v, i) => ({ key: v.label, label: v.label, value: v.value, tone: TONES[i % TONES.length] }))} />
      </ChartCard>
    </section>
  );
}

/** The drinks ordered most, and who usually pays or still owes. */
export function DrinksAndPayers({ drinks, payers }: { drinks: readonly Point[]; payers: readonly PayerRow[] }) {
  const top = Math.max(1, ...drinks.map((d) => d.value));
  return (
    <section className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-12">
      <ChartCard title={<T k="pages.habits.drinks.title" />} className="lg:col-span-5">
        <ProgressRows rows={drinks.map((d, i) => ({ key: d.label, label: d.label, value: Math.round((100 * d.value) / top), text: String(d.value), tone: TONES[i % TONES.length] }))} />
      </ChartCard>
      <ChartCard title={<T k="pages.habits.payers.title" />} className="lg:col-span-7" bodyClassName="p-0">
        <table className="w-full">
          <thead><tr className="border-b border-line text-left text-fine font-bold uppercase tracking-wider text-ink-soft">
            <th scope="col" className="px-5 py-2"><T k="pages.habits.payers.person" /></th>
            <th scope="col" className="px-3 py-2 text-right"><T k="pages.habits.payers.paid" /></th>
            <th scope="col" className="px-5 py-2 text-right"><T k="pages.habits.payers.owes" /></th>
          </tr></thead>
          <tbody className="divide-y divide-line">
            {payers.map((p) => (
              <tr key={p.key}>
                <td className="px-5 py-3"><span className="flex items-center gap-3 text-body font-semibold text-ink"><Avatar name={p.name} size={32} />{p.name}</span></td>
                <td className="px-3 py-3 text-right text-body tabular-nums">{p.timesPaid}</td>
                <td className={`px-5 py-3 text-right text-body font-semibold tabular-nums ${p.stillOwes > 0 ? "text-danger-text" : "text-ink-soft"}`}>{formatPrice(p.stillOwes)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </ChartCard>
    </section>
  );
}
