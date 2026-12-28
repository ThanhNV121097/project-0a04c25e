import { T } from "../editable";
import FigureCard from "./FigureCard";
import { useWords } from "../lib/words";
import { fill } from "../lib/meetup";
import type { Point } from "../lib/stats";

/** Four facts about the group: how often it meets, at what hour, where, and over what. A fact with no history behind it reads "—". */
export default function HabitFigures({ together, start, venue, drink }: { together?: number; start: string; venue?: Point; drink?: Point }) {
  const w = useWords("pages.habits");
  return (
    <section aria-labelledby="habit-figures">
      <h2 id="habit-figures" className="mb-3 text-caption font-semibold uppercase tracking-wide text-ink-soft"><T k="pages.habits.figures" /></h2>
      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4">
      <FigureCard label={<T k="pages.habits.fig.together" />} tone="accent" icon="people" count={together !== undefined} sub={w("fig.togetherSub")}>{together ?? "—"}</FigureCard>
      <FigureCard label={<T k="pages.habits.fig.start" />} tone="success" icon="hours" sub={w("fig.startSub")}>{start || "—"}</FigureCard>
      <FigureCard label={<T k="pages.habits.fig.venue" />} tone="info" icon="store" sub={venue ? fill(w("fig.venueSub"), { n: venue.value }) : ""}>{venue?.label ?? "—"}</FigureCard>
      <FigureCard label={<T k="pages.habits.fig.drink" />} tone="warning" icon="coffee" sub={drink ? fill(w("fig.drinkSub"), { n: drink.value }) : ""}>{drink?.label ?? "—"}</FigureCard>
      </div>
    </section>
  );
}
