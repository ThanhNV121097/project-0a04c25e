import { T } from "../editable";
import FigureCard from "./FigureCard";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, type Meetup, type Response } from "../lib/meetup";

export const median = (xs: readonly number[]): number => {
  const s = [...xs].sort((a, b) => a - b);
  if (s.length === 0) return 0;
  return s.length % 2 ? s[(s.length - 1) / 2] : Math.round((s[s.length / 2 - 1] + s[s.length / 2]) / 2);
};

export function topArea(responses: readonly Response[]): [string, number] {
  const areas = new Map<string, number>();
  responses.forEach((r) => r.area && areas.set(r.area, (areas.get(r.area) ?? 0) + 1));
  return [...areas.entries()].sort((x, y) => y[1] - x[1])[0] ?? ["—", 0];
}

/** Answered, going, the middle budget and the area most people named. */
export default function SurveyFigures({ meetup, responses }: { meetup: Meetup; responses: readonly Response[] }) {
  const w = useWords("pages.survey");
  const going = responses.filter((r) => r.rsvp === "going").length;
  const budgets = responses.map((r) => r.budget).filter((b) => b > 0);
  const [area, n] = topArea(responses);
  const range = { from: formatPrice(budgets.length ? Math.min(...budgets) : 0), to: formatPrice(budgets.length ? Math.max(...budgets) : 0) };
  return (
    <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
      <FigureCard label={<T k="pages.survey.fig.answered" />} tone="accent" icon="people" count sub={fill(w("fig.answeredSub"), { n: meetup.invited })}>{responses.length}</FigureCard>
      <FigureCard label={<T k="pages.survey.fig.going" />} tone="success" icon="check" count sub={fill(w("fig.goingSub"), { n: responses.length - going })}>{going}</FigureCard>
      <FigureCard label={<T k="pages.survey.fig.budget" />} tone="info" icon="wallet" sub={fill(w("fig.budgetSub"), range)}>{formatPrice(median(budgets))}</FigureCard>
      <FigureCard label={<T k="pages.survey.fig.area" />} tone="warning" icon="address" sub={fill(w("fig.areaSub"), { n })}>{area}</FigureCard>
    </section>
  );
}
