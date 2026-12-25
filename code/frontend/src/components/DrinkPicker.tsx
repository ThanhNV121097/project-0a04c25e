import { useState } from "react";
import { T } from "../editable";
import { deleteRecord, saveRecord, useCollection } from "../data";
import ChartCard from "./ChartCard";
import VariantPicker from "./VariantPicker";
import QuantityStepper from "./QuantityStepper";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { indexById, lineTotal, unitPrice, type Meetup, type MenuItem, type Order, type Size } from "../lib/meetup";
import { BTN, FIELD, FOCUS, LABEL } from "../lib/tone";

const SUGAR = ["0", "30", "50", "70", "100"];
const ICE = ["none", "less", "regular"];

/**
 * Choose a drink from the venue's menu — size, sugar, ice, a note and how many —
 * and see your own order with its total. Only the person's own lines are here:
 * nobody edits another's order, and nobody edits any once orders are locked.
 */
export default function DrinkPicker({ meetup, menu, who, stacked = false }: {
  meetup: Meetup;
  menu: readonly MenuItem[];
  who: { member?: string; name: string };
  stacked?: boolean;
}) {
  const { items: all } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const w = useWords("app.drinks");
  const [itemId, setItemId] = useState("");
  const [size, setSize] = useState<Size>("M");
  const [sugar, setSugar] = useState("50");
  const [ice, setIce] = useState("regular");
  const [note, setNote] = useState("");
  const [qty, setQty] = useState(1);
  const item = menu.find((m) => m.id === itemId) ?? menu[0];
  const menuBy = indexById(menu);
  const mine = all.filter((o) => (who.member ? o.member === who.member : o.name === who.name));
  const total = mine.reduce((s, o) => s + lineTotal(o, menuBy[o.item]), 0);
  const locked = meetup.orders_locked;

  const add = async () => {
    if (!item) return;
    await saveRecord("orders", { id: "", meetup: meetup.id, member: who.member, name: who.name, item: item.id, size, sugar, ice, note: note.trim(), qty, _source: "owner" });
    setNote("");
    setQty(1);
  };
  const grid = stacked ? "space-y-6" : "grid gap-6 xl:grid-cols-12";
  const tag = (v: string, k: string) => (k === "sugar" ? `${v}%` : w(`ice.${v}`));

  return (
    <div className={grid}>
      <ChartCard title={<T k="app.drinks.pick" />} className={stacked ? "" : "xl:col-span-7"} bodyClassName="space-y-5 p-5">
        {menu.length === 0 ? (
          <p className="text-body"><T k="app.drinks.noMenu" /></p>
        ) : (
          <>
            <ul role="radiogroup" aria-label={w("pick")} className="divide-y divide-line rounded border border-line">
              {menu.map((m) => (
                <li key={m.id} data-record={`menu_items:${m.id}`}>
                  <button type="button" role="radio" aria-checked={item?.id === m.id} onClick={() => setItemId(m.id)} disabled={locked}
                    className={`flex w-full items-center gap-3 px-4 py-3 text-left text-body ${FOCUS} ${item?.id === m.id ? "bg-accent-soft font-bold text-ink" : "text-ink hover:bg-ground"}`}>
                    <Icon name={item?.id === m.id ? "check" : "coffee"} size={16} className="text-accent-text" />
                    <span className="min-w-0 flex-1 break-words">{m.name}</span>
                    <span className="shrink-0 tabular-nums text-ink-soft">{formatPrice(m.price_m)}</span>
                  </button>
                </li>
              ))}
            </ul>
            {item && (
              <div className="space-y-4">
                <VariantPicker label={<T k="app.drinks.size" />} value={size} onChange={(v) => setSize(v as Size)}
                  options={(["M", "L"] as const).map((s) => ({ value: s, label: `${s} · ${formatPrice(unitPrice(item, s))}`, unavailable: locked }))} />
                <VariantPicker label={<T k="app.drinks.sugar" />} value={sugar} onChange={setSugar} options={SUGAR.map((v) => ({ value: v, label: `${v}%`, unavailable: locked }))} />
                <VariantPicker label={<T k="app.drinks.ice" />} value={ice} onChange={setIce} options={ICE.map((v) => ({ value: v, label: w(`ice.${v}`), unavailable: locked }))} />
                <div>
                  <label htmlFor="drink-note" className={LABEL}><T k="app.drinks.note" /></label>
                  <input id="drink-note" value={note} onChange={(e) => setNote(e.target.value)} maxLength={120} disabled={locked} className={FIELD} />
                </div>
                <div className="flex flex-wrap items-center gap-3">
                  <QuantityStepper value={qty} onChange={setQty} max={9} />
                  <button type="button" onClick={add} disabled={locked} data-testid="add-drink" className={BTN}><Icon name="plus" size={16} /><T k="app.drinks.add" /></button>
                </div>
              </div>
            )}
          </>
        )}
      </ChartCard>

      <ChartCard title={<T k="app.drinks.cart" />} className={stacked ? "" : "xl:col-span-5"} bodyClassName="p-5">
        {locked && (
          <p data-testid="orders-locked-note" className="mb-4 flex gap-2 rounded border border-line bg-ground p-3 text-body text-ink"><Icon name="lock" size={16} className="mt-1" /><T k="app.drinks.lockedNote" /></p>
        )}
        {mine.length === 0 ? (
          <div className="rounded border border-dashed border-field p-6 text-center">
            <Icon name="coffee" size={28} className="mx-auto text-ink-soft" />
            <p className="mt-2 text-body"><T k="app.drinks.empty" /></p>
          </div>
        ) : (
          <ul className="divide-y divide-line">
            {mine.map((o) => (
              <li key={o.id} data-record={`orders:${o.id}`} className="flex items-start gap-3 py-3">
                <span className="min-w-0 flex-1">
                  <span className="block break-words text-body font-semibold text-ink">{o.qty > 1 ? `${o.qty} × ` : ""}{menuBy[o.item]?.name}</span>
                  <span className="block text-fine text-ink-soft">{o.size} · {tag(o.sugar, "sugar")} · {tag(o.ice, "ice")}{o.note ? ` · ${o.note}` : ""}</span>
                </span>
                <span className="shrink-0 text-body font-semibold tabular-nums text-ink">{formatPrice(lineTotal(o, menuBy[o.item]))}</span>
                {!locked && (
                  <button type="button" aria-label={w("remove")} onClick={() => deleteRecord("orders", o.id)} className={`inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-ink-soft hover:bg-ground hover:text-danger-text ${FOCUS}`}><Icon name="remove" size={16} /></button>
                )}
              </li>
            ))}
          </ul>
        )}
        <p className="mt-4 flex items-baseline justify-between border-t border-line pt-4 text-body font-bold text-ink">
          <T k="app.drinks.total" />
          <span data-testid="my-total" className="text-figure tabular-nums">{formatPrice(total)}</span>
        </p>
      </ChartCard>
    </div>
  );
}
