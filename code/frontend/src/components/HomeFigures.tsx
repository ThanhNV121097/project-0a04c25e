import { T } from "../editable";
import FigureCard from "./FigureCard";
import { formatDate, formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill } from "../lib/meetup";
import type { OverviewFigures } from "../lib/overview";

/** Upcoming meetups, answers in, total to split, who has not paid: the organizer's four figures. */
export default function HomeFigures({ data }: { data: OverviewFigures }) {
  const w = useWords("pages.home");
  const { next } = data.upcoming;
  const { answers, not_paid: unpaid } = data;
  return (
    <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("fig.label")}>
      <FigureCard label={<T k="pages.home.fig.upcoming" />} tone="accent" icon="date" count
        sub={next ? fill(w("fig.upcomingSub"), { name: next.name, date: formatDate(next.date) }) : w("fig.upcomingNone")}>{data.upcoming.count}</FigureCard>
      <FigureCard label={<T k="pages.home.fig.answers" />} tone="success" icon="people" bar={answers.percent}
        sub={fill(w("fig.answersSub"), { n: answers.answered, total: answers.invited_n })}>{answers.percent}%</FigureCard>
      <FigureCard label={<T k="pages.home.fig.split" />} tone="info" icon="wallet"
        sub={fill(w("fig.splitSub"), { owed: formatPrice(data.still_to_collect) })}>{formatPrice(data.total_to_split)}</FigureCard>
      <FigureCard label={<T k="pages.home.fig.unpaid" />} tone="warning" icon="alert" count
        sub={unpaid.count ? unpaid.names.join(", ") : w("fig.unpaidNone")}>{unpaid.count}</FigureCard>
    </section>
  );
}
