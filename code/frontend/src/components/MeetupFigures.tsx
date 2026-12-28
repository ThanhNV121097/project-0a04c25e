import { T } from "../editable";
import { useCollection } from "../data";
import FigureCard from "./FigureCard";
import { formatDate, formatPrice, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { countsOf, fill, indexById, orderTotal, type Meetup, type MenuItem, type Order } from "../lib/meetup";

const pct = (n: number, d: number) => (d > 0 ? Math.min(100, Math.round((100 * n) / d)) : 0);

/** When, answered, going, drinks: the four facts of one meetup. */
export default function MeetupFigures({ meetup, venueName }: { meetup: Meetup; venueName: string }) {
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const w = useWords("pages.meetup");
  const slot = meetup.chosen_slot ?? "";
  const c = countsOf(meetup);
  const answered = pct(c.responses, c.invited_n);
  return (
    <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
      <FigureCard label={<T k="pages.meetup.fig.when" />} tone="accent" icon="date" sub={slot ? `${formatTime(slot)} · ${venueName}` : fill(w("fig.slots"), { n: meetup.slots.length })}>{slot ? formatDate(slot, "medium") : w("fig.voting")}</FigureCard>
      <FigureCard label={<T k="pages.meetup.fig.answered" />} tone="success" icon="people" bar={answered} sub={fill(w("fig.answeredSub"), { n: c.responses, total: c.invited_n })}>{answered}%</FigureCard>
      <FigureCard label={<T k="pages.meetup.fig.going" />} tone="info" icon="check" count sub={fill(w("fig.goingSub"), { n: c.not_going })}>{c.going}</FigureCard>
      <FigureCard label={<T k="pages.meetup.fig.drinks" />} tone="warning" icon="coffee" count sub={formatPrice(orderTotal(orders, indexById(menu)))}>{c.drinks_ordered}</FigureCard>
    </section>
  );
}
