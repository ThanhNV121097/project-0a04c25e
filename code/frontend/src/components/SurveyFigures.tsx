import { T } from "../editable";
import FigureCard from "./FigureCard";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill } from "../lib/meetup";
import type { SurveyResults } from "../lib/survey-results";

const money = (n: number | null) => (n === null ? "—" : formatPrice(n));

/** Answered, going, the middle budget and the area most people named. */
export default function SurveyFigures({ results }: { results: SurveyResults }) {
  const w = useWords("pages.survey");
  const { budget, easiest_area: top } = results;
  return (
    <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
      <FigureCard label={<T k="pages.survey.fig.answered" />} tone="accent" icon="people" count sub={fill(w("fig.answeredSub"), { n: results.invited_n })}>{results.responses}</FigureCard>
      <FigureCard label={<T k="pages.survey.fig.going" />} tone="success" icon="check" count sub={fill(w("fig.goingSub"), { n: results.not_going })}>{results.going}</FigureCard>
      <FigureCard label={<T k="pages.survey.fig.budget" />} tone="info" icon="wallet" sub={fill(w("fig.budgetSub"), { from: money(budget.min), to: money(budget.max) })}>{money(budget.median)}</FigureCard>
      <FigureCard label={<T k="pages.survey.fig.area" />} tone="warning" icon="address" sub={fill(w("fig.areaSub"), { n: top?.count ?? 0 })}>{top?.area ?? "—"}</FigureCard>
    </section>
  );
}
