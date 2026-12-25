import { T } from "../editable";
import FigureCard from "./FigureCard";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill } from "../lib/meetup";

/** The four figures over the bill: what is to be split, what is back, what is out, who has paid. */
export default function BillFigures({ grand, collected, paid, people }: { grand: number; collected: number; paid: number; people: number }) {
  const w = useWords("pages.bill");
  return (
    <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
      <FigureCard label={<T k="pages.bill.fig.grand" />} tone="accent" icon="wallet"><span data-testid="grand-total">{formatPrice(grand)}</span></FigureCard>
      <FigureCard label={<T k="pages.bill.fig.collected" />} tone="success" icon="done" bar={grand ? (100 * collected) / grand : 0}>{formatPrice(collected)}</FigureCard>
      <FigureCard label={<T k="pages.bill.fig.owed" />} tone="info" icon="alert">{formatPrice(Math.max(0, grand - collected))}</FigureCard>
      <FigureCard label={<T k="pages.bill.fig.paid" />} tone="warning" icon="people"><span data-testid="paid-count">{fill(w("fig.paidOf"), { n: paid, total: people })}</span></FigureCard>
    </section>
  );
}
