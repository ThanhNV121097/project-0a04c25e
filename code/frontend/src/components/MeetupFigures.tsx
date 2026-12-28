import { T } from "../editable";
import { useCollection } from "../data";
import FigureCard from "./FigureCard";
import { formatDate, formatPrice, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { invitedCount } from "../lib/invited";
import { fill, indexById, orderTotal, type Meetup, type MenuItem, type Order, type Response } from "../lib/meetup";

const pct = (n: number, d: number) => (d > 0 ? Math.min(100, Math.round((100 * n) / d)) : 0);

/** When, answered, going, drinks: the four facts of one meetup. */
export default function MeetupFigures({ meetup, venueName }: { meetup: Meetup; venueName: string }) {
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const w = useWords("pages.meetup");
  const slot = meetup.chosen_slot ?? "";
  const going = responses.filter((r) => r.rsvp === "going").length;
  const notGoing = responses.filter((r) => r.rsvp === "not_going").length;
  const invited = invitedCount(meetup.invited, responses.length);
  const answered = pct(responses.length, invited);
  return (
    <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
      <FigureCard label={<T k="pages.meetup.fig.when" />} tone="accent" icon="date" sub={slot ? `${formatTime(slot)} · ${venueName}` : fill(w("fig.slots"), { n: meetup.slots.length })}>{slot ? formatDate(slot, "medium") : w("fig.voting")}</FigureCard>
      <FigureCard label={<T k="pages.meetup.fig.answered" />} tone="success" icon="people" bar={answered} sub={fill(w("fig.answeredSub"), { n: responses.length, total: invited })}>{answered}%</FigureCard>
      <FigureCard label={<T k="pages.meetup.fig.going" />} tone="info" icon="check" count sub={fill(w("fig.goingSub"), { n: notGoing })}>{going}</FigureCard>
      <FigureCard label={<T k="pages.meetup.fig.drinks" />} tone="warning" icon="coffee" count sub={formatPrice(orderTotal(orders, indexById(menu)))}>{orders.reduce((s, o) => s + (o.qty || 1), 0)}</FigureCard>
    </section>
  );
}
