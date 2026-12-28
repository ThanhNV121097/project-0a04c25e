import { T } from "../editable";
import ChartCard from "./ChartCard";
import RingChart from "./RingChart";
import ProgressRows from "./ProgressRows";
import Avatar from "./Avatar";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, type Tone } from "../lib/meetup";
import type { BandKey, SurveyResults } from "../lib/survey-results";

const AREA_TONES: Tone[] = ["accent", "success", "info", "warning", "danger", "secondary"];
const BAND_TONES: Record<BandKey, Tone> = { under_45000: "info", from_45000_to_55000: "accent", from_55000: "warning" };

/** Where it is easy to meet, how much a drink should cost, and what each person likes and cannot have. */
export default function SurveyPreferences({ results }: { results: SurveyResults }) {
  const w = useWords("pages.survey");
  const a = useWords("app");
  const labels: Record<BandKey, string> = {
    under_45000: fill(w("budget.under"), { n: formatPrice(45000) }),
    from_45000_to_55000: fill(w("budget.between"), { from: formatPrice(45000), to: formatPrice(55000) }),
    from_55000: fill(w("budget.over"), { n: formatPrice(55000) }),
  };
  const budgeted = results.budget.bands.reduce((s, b) => s + b.count, 0);
  return (
    <section className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-12">
      <ChartCard title={<T k="pages.survey.areas.title" />} className="lg:col-span-4">
        <RingChart label={w("areas.aria")} slices={results.areas.map((x, i) => ({ key: x.area, label: x.area, value: x.count, tone: AREA_TONES[i % AREA_TONES.length] }))} />
      </ChartCard>
      <ChartCard title={<T k="pages.survey.budget.title" />} className="lg:col-span-4">
        <ProgressRows rows={results.budget.bands.map((b) => ({ key: b.band, label: labels[b.band], value: budgeted ? Math.round((100 * b.count) / budgeted) : 0, text: String(b.count), tone: BAND_TONES[b.band] }))} />
      </ChartCard>
      <ChartCard title={<T k="pages.survey.diet.title" />} className="lg:col-span-4" bodyClassName="p-0">
        <ul className="max-h-80 divide-y divide-line overflow-y-auto">
          {results.preferences.map((p) => (
            <li key={p.response} data-record={`responses:${p.response}`} className="flex gap-3 px-5 py-3">
              <Avatar name={p.name} size={32} />
              <span className="min-w-0 flex-1">
                <span className="block break-words text-body font-semibold text-ink">{p.name}</span>
                <span className="block break-words text-caption text-ink-soft">{p.favourites || a("rsvp.pending")}</span>
                {p.allergies && <span className="mt-1 inline-flex items-center gap-1 rounded-sm bg-danger/15 px-2 py-0.5 text-fine font-bold text-danger-text"><Icon name="alert" size={12} />{p.allergies}</span>}
              </span>
            </li>
          ))}
        </ul>
      </ChartCard>
    </section>
  );
}
