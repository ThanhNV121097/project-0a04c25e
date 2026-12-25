import { T } from "../editable";
import ChartCard from "./ChartCard";
import RingChart from "./RingChart";
import ProgressRows from "./ProgressRows";
import Avatar from "./Avatar";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, type Response, type Tone } from "../lib/meetup";

const AREA_TONES: Tone[] = ["accent", "success", "info", "warning", "danger", "secondary"];

/** Where it is easy to meet, how much a drink should cost, and what each person likes and cannot have. */
export default function SurveyPreferences({ responses }: { responses: readonly Response[] }) {
  const w = useWords("pages.survey");
  const a = useWords("app");
  const areas = new Map<string, number>();
  responses.forEach((r) => r.area && areas.set(r.area, (areas.get(r.area) ?? 0) + 1));
  const budgets = responses.map((r) => r.budget).filter((b) => b > 0);
  const band = (lo: number, hi: number) => budgets.filter((b) => b >= lo && b < hi).length;
  const bands = [
    { key: "low", label: fill(w("budget.under"), { n: formatPrice(45000) }), n: band(0, 45000), tone: "info" as const },
    { key: "mid", label: fill(w("budget.between"), { from: formatPrice(45000), to: formatPrice(55000) }), n: band(45000, 55000), tone: "accent" as const },
    { key: "high", label: fill(w("budget.over"), { n: formatPrice(55000) }), n: band(55000, Infinity), tone: "warning" as const },
  ];
  return (
    <section className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-12">
      <ChartCard title={<T k="pages.survey.areas.title" />} className="lg:col-span-4">
        <RingChart label={w("areas.aria")} slices={[...areas.entries()].sort((x, y) => y[1] - x[1]).map(([label, value], i) => ({ key: label, label, value, tone: AREA_TONES[i % AREA_TONES.length] }))} />
      </ChartCard>
      <ChartCard title={<T k="pages.survey.budget.title" />} className="lg:col-span-4">
        <ProgressRows rows={bands.map((b) => ({ key: b.key, label: b.label, value: budgets.length ? Math.round((100 * b.n) / budgets.length) : 0, text: String(b.n), tone: b.tone }))} />
      </ChartCard>
      <ChartCard title={<T k="pages.survey.diet.title" />} className="lg:col-span-4" bodyClassName="p-0">
        <ul className="max-h-80 divide-y divide-line overflow-y-auto">
          {responses.map((r) => (
            <li key={r.id} data-record={`responses:${r.id}`} className="flex gap-3 px-5 py-3">
              <Avatar name={r.name} size={32} />
              <span className="min-w-0 flex-1">
                <span className="block break-words text-body font-semibold text-ink">{r.name}</span>
                <span className="block break-words text-caption text-ink-soft">{r.favourites || a("rsvp.pending")}</span>
                {r.allergies && <span className="mt-1 inline-flex items-center gap-1 rounded-sm bg-danger/15 px-2 py-0.5 text-fine font-bold text-danger-text"><Icon name="alert" size={12} />{r.allergies}</span>}
              </span>
            </li>
          ))}
        </ul>
      </ChartCard>
    </section>
  );
}
