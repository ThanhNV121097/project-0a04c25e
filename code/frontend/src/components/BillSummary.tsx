import { T } from "../editable";
import ChartCard from "./ChartCard";
import ProgressRows from "./ProgressRows";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import type { Bill } from "../lib/split";

const LINES = [["total", 1], ["shipping", 1], ["discount", -1], ["tip", 1]] as const;

/** What the bill is made of, the grand total and how much of it is back. */
export default function BillSummary({ bill, grand, collected }: { bill: Bill; grand: number; collected: number }) {
  const w = useWords("pages.bill");
  return (
    <ChartCard title={<T k="pages.bill.summary.title" />} className="xl:col-span-5">
      <dl className="space-y-2 text-body tabular-nums">
        {LINES.map(([k, sign]) => (
          <div key={k} className="flex justify-between gap-4">
            <dt className="text-ink-soft">{w(`bill.${k}`)}</dt>
            <dd className="font-semibold text-ink">{sign < 0 && bill[k] > 0 ? "−" : ""}{formatPrice(bill[k])}</dd>
          </div>
        ))}
        <div className="flex justify-between gap-4 border-t border-line pt-3 text-h3 font-bold text-ink"><dt><T k="pages.bill.summary.grand" /></dt><dd>{formatPrice(grand)}</dd></div>
      </dl>
      <div className="mt-6">
        <ProgressRows rows={[{ key: "paid", label: w("summary.collected"), value: grand ? Math.round((100 * collected) / grand) : 0, tone: "success", text: `${formatPrice(collected)} / ${formatPrice(grand)}` }]} />
      </div>
      <T k="pages.bill.summary.payment" as="p" className="mt-4 text-caption text-ink-soft" />
    </ChartCard>
  );
}
