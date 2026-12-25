import { T } from "../editable";
import { saveRecord, useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import FigureCard from "../components/FigureCard";
import ChartCard from "../components/ChartCard";
import DrinkPicker from "../components/DrinkPicker";
import OrderTotals from "../components/OrderTotals";
import Select from "../components/Select";
import Icon from "../components/Icon";
import { useFocusMeetup, useViewer } from "../lib/app";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, indexById, orderTotal, type Meetup, type MenuItem, type Order, type Response } from "../lib/meetup";
import { BTN } from "../lib/tone";

/** Drinks: pick yours, see what everyone ordered by person and by item, and lock the orders. */
export default function Drinks() {
  usePageMeta("pages.drinks.title", "pages.drinks.description");
  const { meetup, meetups, choose } = useFocusMeetup(["ordering", "locked"]);
  const w = useWords("pages.drinks");
  return (
    <AppShell>
      <PageTitle k="pages.drinks.title" testid="drinks-title">
        {meetup && <Select value={meetup.id} onChange={choose} aria-label={w("pick")} className="w-64 max-w-full" options={meetups.map((m) => ({ value: m.id, label: m.name }))} />}
      </PageTitle>
      {meetup ? <DrinksBody key={meetup.id} meetup={meetup} /> : <section><ChartCard title={<T k="pages.drinks.empty.title" />}><p className="text-body"><T k="pages.drinks.empty.line" /></p></ChartCard></section>}
    </AppShell>
  );
}

function DrinksBody({ meetup }: { meetup: Meetup }) {
  const viewer = useViewer();
  const w = useWords("pages.drinks");
  const { items: menu } = useCollection<MenuItem>("menu_items", { where: { venue: meetup.venue ?? "-" }, pageSize: 100 });
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const isOrganizer = meetup.organizer === viewer?.memberId;
  const going = responses.filter((r) => r.rsvp === "going");
  const ordered = new Set(orders.map((o) => o.member || o.name));
  const waiting = going.filter((r) => !ordered.has(r.member || r.name));
  const lock = () => saveRecord("meetups", { ...meetup, orders_locked: true, status: meetup.status === "locked" ? "ordering" : meetup.status });

  if (!meetup.venue) {
    return <section><ChartCard title={<T k="pages.drinks.noVenue.title" />}><p className="max-w-[60ch] text-body"><T k="pages.drinks.noVenue.line" /></p></ChartCard></section>;
  }
  return (
    <>
      {isOrganizer && (
        <div className="-mt-3 mb-6 flex flex-wrap items-center gap-3">
          {meetup.orders_locked ? (
            <p data-testid="orders-locked" className="inline-flex items-center gap-2 rounded border border-line bg-surface px-3 py-2 text-body font-semibold text-ink shadow-sm"><Icon name="lock" size={16} /><T k="pages.drinks.locked" /></p>
          ) : (
            <button type="button" onClick={lock} data-testid="lock-orders" data-magnetic className={BTN}><Icon name="lock" size={16} /><T k="pages.drinks.lock" /></button>
          )}
          <T k="pages.drinks.lockHint" as="p" className="max-w-[60ch] text-fine text-ink-soft" />
        </div>
      )}
      {!isOrganizer && meetup.orders_locked && (
        <p data-testid="orders-locked" className="-mt-3 mb-6 inline-flex items-center gap-2 rounded border border-line bg-surface px-3 py-2 text-body font-semibold text-ink shadow-sm"><Icon name="lock" size={16} /><T k="pages.drinks.locked" /></p>
      )}
      <section className="grid gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
        <FigureCard label={<T k="pages.drinks.fig.count" />} tone="accent" icon="coffee" count>{orders.reduce((s, o) => s + (o.qty || 1), 0)}</FigureCard>
        <FigureCard label={<T k="pages.drinks.fig.total" />} tone="success" icon="wallet">{formatPrice(orderTotal(orders, indexById(menu)))}</FigureCard>
        <FigureCard label={<T k="pages.drinks.fig.people" />} tone="info" icon="people" bar={going.length ? (100 * (going.length - waiting.length)) / going.length : 0}>{going.length - waiting.length} / {going.length}</FigureCard>
        <FigureCard label={<T k="pages.drinks.fig.waiting" />} tone="warning" icon="hours" sub={waiting.length ? waiting.map((r) => r.name).join(", ") : w("fig.nobody")} count>{waiting.length}</FigureCard>
      </section>
      <section className="mt-6">
        {viewer && <DrinkPicker meetup={meetup} menu={menu} who={{ member: viewer.memberId, name: viewer.name }} />}
      </section>
      <section className="mt-6">
        <OrderTotals meetup={meetup} menu={menu} orders={orders} isOrganizer={isOrganizer} />
        <p className="mt-3 text-fine text-ink-soft">{fill(w("rule"), { n: orders.length })}</p>
      </section>
    </>
  );
}
