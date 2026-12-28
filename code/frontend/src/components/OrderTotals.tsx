import { useState } from "react";
import { T } from "../editable";
import ChartCard from "./ChartCard";
import ProductTabs from "./ProductTabs";
import Avatar from "./Avatar";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { indexById, orderTotal, totalsByItem, totalsByPerson, type Meetup, type MenuItem, type Order } from "../lib/meetup";
import { BTN_OUTLINE, FIELD, LABEL } from "../lib/tone";
import { addMenuItem } from "../lib/mock/drink-orders-pick-drinks-own-order-edit-totals-and";

const CELL = "px-3 py-2 text-body";
const HEAD = "px-3 py-2 text-fine font-bold uppercase tracking-wider text-ink-soft";

/** What was ordered, added up by person and by item, and the venue's menu the organizer can add to. */
export default function OrderTotals({ meetup, menu, orders, isOrganizer }: { meetup: Meetup; menu: readonly MenuItem[]; orders: readonly Order[]; isOrganizer: boolean }) {
  const w = useWords("app.drinks");
  const menuBy = indexById(menu);
  const people = totalsByPerson(orders, menuBy);
  const items = totalsByItem(orders, menuBy);
  const [name, setName] = useState("");
  const [pm, setPm] = useState("");
  const [pl, setPl] = useState("");
  const [failed, setFailed] = useState(false);
  const addItem = async () => {
    if (!name.trim() || !meetup.venue || !Number(pm)) return;
    try {
      await addMenuItem(meetup.id, meetup.organizer, { name, priceM: Number(pm), priceL: Number(pl) });
      setFailed(false);
      setName("");
      setPm("");
      setPl("");
    } catch {
      setFailed(true);
    }
  };
  const none = <p className="text-body"><T k="app.drinks.totalsEmpty" /></p>;
  const grand = (
    <tfoot><tr className="border-t border-line font-bold"><td className={CELL} colSpan={2}><T k="app.drinks.grand" /></td><td className={`${CELL} text-right tabular-nums`} colSpan={3} data-testid="order-total">{formatPrice(orderTotal(orders, menuBy))}</td></tr></tfoot>
  );
  return (
    <ChartCard title={<T k="app.drinks.totals" />} bodyClassName="p-5">
      <ProductTabs tabs={[
        { label: <T k="app.drinks.byPerson" />, content: people.length === 0 ? none : (
          <table className="w-full"><thead><tr className="text-left"><th className={HEAD}>{w("person")}</th><th className={`${HEAD} text-right`}>{w("count")}</th><th className={`${HEAD} text-right`} colSpan={3}>{w("amount")}</th></tr></thead>
            <tbody className="divide-y divide-line">{people.map((p) => (
              <tr key={p.key} data-record={`orders:${p.key}`}><td className={`${CELL} font-semibold`}><span className="flex items-center gap-2"><Avatar name={p.name} size={24} />{p.name}</span></td><td className={`${CELL} text-right tabular-nums`}>{p.count}</td><td className={`${CELL} text-right tabular-nums`} colSpan={3}>{formatPrice(p.total)}</td></tr>
            ))}</tbody>{grand}</table>
        ) },
        { label: <T k="app.drinks.byItem" />, content: items.length === 0 ? none : (
          <table className="w-full"><thead><tr className="text-left"><th className={HEAD}>{w("drink")}</th><th className={`${HEAD} text-right`}>M</th><th className={`${HEAD} text-right`}>L</th><th className={`${HEAD} text-right`}>{w("count")}</th><th className={`${HEAD} text-right`}>{w("amount")}</th></tr></thead>
            <tbody className="divide-y divide-line">{items.map((r) => (
              <tr key={r.item.id}><td className={`${CELL} font-semibold`}>{r.item.name}</td><td className={`${CELL} text-right tabular-nums`}>{r.sizeM}</td><td className={`${CELL} text-right tabular-nums`}>{r.sizeL}</td><td className={`${CELL} text-right tabular-nums`}>{r.qty}</td><td className={`${CELL} text-right tabular-nums`}>{formatPrice(r.total)}</td></tr>
            ))}</tbody>{grand}</table>
        ) },
        { label: <T k="app.drinks.menu" />, content: (
          <div className="space-y-4">
            <ul className="divide-y divide-line rounded border border-line">
              {menu.map((m) => (
                <li key={m.id} className="flex items-center gap-3 px-4 py-2 text-body"><span className="min-w-0 flex-1 break-words">{m.name}</span><span className="tabular-nums text-ink-soft">M {formatPrice(m.price_m)}{m.price_l ? ` · L ${formatPrice(m.price_l)}` : ""}</span></li>
              ))}
            </ul>
            {isOrganizer && meetup.venue ? (
              <div className="flex flex-wrap items-end gap-2">
                <div className="min-w-0 flex-1"><label htmlFor="menu-name" className={LABEL}>{w("drink")}</label><input id="menu-name" value={name} onChange={(e) => setName(e.target.value)} maxLength={80} className={FIELD} /></div>
                <div className="w-28"><label htmlFor="menu-pm" className={LABEL}>{w("priceM")}</label><input id="menu-pm" inputMode="numeric" value={pm} onChange={(e) => setPm(e.target.value.replace(/\D/g, ""))} maxLength={7} className={FIELD} /></div>
                <div className="w-28"><label htmlFor="menu-pl" className={LABEL}>{w("priceL")}</label><input id="menu-pl" inputMode="numeric" value={pl} onChange={(e) => setPl(e.target.value.replace(/\D/g, ""))} maxLength={7} className={FIELD} /></div>
                <button type="button" onClick={addItem} className={BTN_OUTLINE}><Icon name="plus" size={16} /><T k="app.drinks.addToMenu" /></button>
                {failed && <p role="alert" className="w-full text-body font-semibold text-danger-text"><T k="app.drinks.error" /></p>}
              </div>
            ) : (
              <p className="text-caption text-ink-soft"><T k="app.drinks.menuNote" /></p>
            )}
          </div>
        ) },
      ]} />
    </ChartCard>
  );
}
