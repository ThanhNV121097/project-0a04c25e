import { useState } from "react";
import { T } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import FigureCard from "../components/FigureCard";
import ChartCard from "../components/ChartCard";
import DrinkPicker from "../components/DrinkPicker";
import OrderTotals from "../components/OrderTotals";
import Select from "../components/Select";
import Icon from "../components/Icon";
import StatusBadge from "../components/StatusBadge";
import { useFocusMeetup, useViewer } from "../lib/app";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { fill, type Meetup, type MenuItem } from "../lib/meetup";
import { BTN } from "../lib/tone";
import { lockOrders, useOrderSummary, type OrderSummary } from "../lib/drink-orders";

/** Drinks: pick yours, see what everyone ordered by person and by item, and lock the orders. */
export default function Drinks() {
  usePageMeta("pages.drinks.title", "pages.drinks.description");
  const { meetup, meetups, choose } = useFocusMeetup(["ordering", "locked"]);
  const viewer = useViewer();
  const w = useWords("pages.drinks");
  const canLock = Boolean(meetup && meetup.venue && !meetup.orders_locked && meetup.organizer === viewer?.memberId);
  const [failed, setFailed] = useState(false);
  const lock = async () => {
    if (!meetup || !viewer) return;
    try {
      await lockOrders(meetup.id);
      setFailed(false);
    } catch {
      setFailed(true);
    }
  };
  return (
    <AppShell>
      <PageTitle k="pages.drinks.title" testid="drinks-title">
        {meetup && <Select value={meetup.id} onChange={choose} aria-label={w("pick")} className="w-64 max-w-full" options={meetups.map((m) => ({ value: m.id, label: m.name }))} />}
        {meetup && <span data-testid="drinks-stage"><StatusBadge stage={meetup.status} /></span>}
        {canLock && <button type="button" onClick={lock} data-testid="lock-orders" data-magnetic className={BTN}><Icon name="lock" size={16} /><T k="pages.drinks.lock" /></button>}
      </PageTitle>
      {failed && <p role="alert" className="mb-6 text-body font-semibold text-danger-text"><T k="app.drinks.error" /></p>}
      {meetup ? <DrinksBody key={meetup.id} meetup={meetup} /> : <section><ChartCard title={<T k="pages.drinks.empty.title" />}><p className="text-body"><T k="pages.drinks.empty.line" /></p></ChartCard></section>}
    </AppShell>
  );
}

function LockedLine() {
  return (
    <p data-testid="orders-locked" className="mb-6 inline-flex items-center gap-2 rounded border border-line bg-surface px-3 py-2 text-body font-semibold text-ink shadow-sm">
      <Icon name="lock" size={16} /><T k="pages.drinks.locked" />
    </p>
  );
}

/** The four figures. The server counts who is Going and who has ordered: a Member cannot read other people's answers. */
function Figures({ summary }: { summary?: OrderSummary }) {
  const w = useWords("pages.drinks");
  const waiting = summary?.still_to_order ?? [];
  const going = summary?.going ?? 0;
  const done = summary?.people_ordered ?? 0;
  return (
    <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
      <FigureCard label={<T k="pages.drinks.fig.count" />} tone="accent" icon="coffee" count>{summary?.drinks_ordered ?? 0}</FigureCard>
      <FigureCard label={<T k="pages.drinks.fig.total" />} tone="success" icon="wallet">{formatPrice(summary?.order_total ?? 0)}</FigureCard>
      <FigureCard label={<T k="pages.drinks.fig.people" />} tone="info" icon="people" bar={going ? (100 * done) / going : 0}>{done} / {going}</FigureCard>
      <FigureCard label={<T k="pages.drinks.fig.waiting" />} tone="warning" icon="hours" sub={waiting.length ? waiting.map((r) => r.name).join(", ") : w("fig.nobody")} count>{waiting.length}</FigureCard>
    </section>
  );
}

function DrinksBody({ meetup }: { meetup: Meetup }) {
  const viewer = useViewer();
  const w = useWords("pages.drinks");
  const { items: menu } = useCollection<MenuItem>("menu_items", { where: { venue: meetup.venue ?? "-" }, pageSize: 100 });
  const { summary } = useOrderSummary(meetup.id);

  if (!meetup.venue) {
    return <section><ChartCard title={<T k="pages.drinks.noVenue.title" />}><p className="max-w-[60ch] text-body"><T k="pages.drinks.noVenue.line" /></p></ChartCard></section>;
  }
  return (
    <>
      {meetup.orders_locked && <LockedLine />}
      {!meetup.orders_locked && meetup.organizer === viewer?.memberId && <T k="pages.drinks.lockHint" as="p" className="mb-6 max-w-[60ch] text-caption text-ink-soft" />}
      <Figures summary={summary} />
      <section className="mt-6">
        {viewer && <DrinkPicker meetup={meetup} menu={menu} who={{ member: viewer.memberId, name: viewer.name }} />}
      </section>
      <section className="mt-6">
        <OrderTotals meetup={meetup} menu={menu} summary={summary} isOrganizer={meetup.organizer === viewer?.memberId} />
        <p className="mt-3 text-caption text-ink-soft">{fill(w("rule"), { n: summary?.lines ?? 0 })}</p>
      </section>
    </>
  );
}
