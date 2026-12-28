import { useState } from "react";
import { T } from "../editable";
import ChartCard from "./ChartCard";
import VariantPicker from "./VariantPicker";
import QuantityStepper from "./QuantityStepper";
import Avatar from "./Avatar";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import { indexById, lineTotal, unitPrice, type Meetup, type MenuItem, type Order, type Size } from "../lib/meetup";
import { BTN, FIELD, FOCUS, LABEL } from "../lib/tone";
import { addOrder, guestToken, OrderError, removeOrder, useOrders } from "../lib/drink-orders";

const SUGAR = ["0", "30", "50", "70", "100"];
const ICE = ["none", "less", "regular"];

type Who = { member?: string; name: string };
const isMine = (o: Order, who: Who) => (who.member ? o.member === who.member : o.name === who.name);

/** What the rest of the group ordered: read-only, because each person edits only their own lines. */
function Others({ orders, menuBy, who }: { orders: readonly Order[]; menuBy: Record<string, MenuItem>; who: Who }) {
  const w = useWords("app.drinks");
  const rest = orders.filter((o) => !isMine(o, who));
  if (rest.length === 0) return null;
  return (
    <div className="mt-6 border-t border-line pt-4">
      <p className="mb-2 text-fine font-bold uppercase tracking-wider text-ink-soft"><T k="app.drinks.others" /></p>
      <ul className="divide-y divide-line">
        {rest.map((o) => (
          <li key={o.id} data-record={`orders:${o.id}`} className="flex items-center gap-3 py-2 text-body">
            <Avatar name={o.name} size={24} />
            <span className="min-w-0 flex-1 break-words"><span className="font-semibold text-ink">{o.name}</span> <span className="text-ink-soft">{menuBy[o.item]?.name} · {o.size}</span></span>
            <Icon name="lock" size={14} className="text-ink-soft" label={w("othersLocked")} />
          </li>
        ))}
      </ul>
    </div>
  );
}

/**
 * Choose a drink from the venue's menu — size, sugar, ice, a note and how many —
 * and see your own order with its total. Only the person's own lines can be
 * changed, and none once orders are locked.
 */
export default function DrinkPicker({ meetup, menu, who, stacked = false }: {
  meetup: Meetup;
  menu: readonly MenuItem[];
  who: Who;
  stacked?: boolean;
}) {
  // On the invite page the person is a guest: the server knows them by their personal token.
  const token = stacked ? guestToken(meetup.invite_code) : "";
  const { orders: all } = useOrders(meetup.id, token);
  const w = useWords("app.drinks");
  const [itemId, setItemId] = useState("");
  const [size, setSize] = useState<Size>("M");
  const [sugar, setSugar] = useState("50");
  const [ice, setIce] = useState("regular");
  const [note, setNote] = useState("");
  const [qty, setQty] = useState(1);
  const [error, setError] = useState("");
  const item = menu.find((m) => m.id === itemId) ?? menu[0];
  // A drink with no L price is offered in M only: the server refuses L for it.
  const hasL = item?.price_l != null;
  const sizeNow: Size = size === "L" && !hasL ? "M" : size;
  const menuBy = indexById(menu);
  const mine = all.filter((o) => isMine(o, who));
  const priced = (o: Order) => o.amount ?? lineTotal(o, menuBy[o.item]);
  const total = mine.reduce((s, o) => s + priced(o), 0);
  const locked = meetup.orders_locked;

  const fail = (e: unknown) => setError(e instanceof OrderError && e.code === "locked" ? w("lockedNote") : w("error"));
  const add = async () => {
    if (!item) return;
    try {
      await addOrder(meetup.id, { item: item.id, size: sizeNow, sugar, ice, note: note.trim(), qty }, token);
      setError("");
      setNote("");
      setQty(1);
    } catch (e) {
      fail(e);
    }
  };
  const remove = async (o: Order) => {
    try {
      await removeOrder(o, token);
      setError("");
    } catch (e) {
      fail(e);
    }
  };
  const tag = (v: string, k: string) => (k === "sugar" ? `${v}%` : w(`ice.${v}`));

  return (
    <div className={stacked ? "space-y-6" : "grid grid-cols-1 gap-6 xl:grid-cols-12"}>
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
                    <span className="shrink-0 tabular-nums text-ink">{formatPrice(m.price_m)}</span>
                  </button>
                </li>
              ))}
            </ul>
            {item && (
              <div className="space-y-4">
                <div className="flex flex-wrap gap-x-8 gap-y-4">
                  <VariantPicker label={<T k="app.drinks.size" />} value={sizeNow} onChange={(v) => setSize(v as Size)}
                    options={(["M", "L"] as const).map((s) => (s === "L" && !hasL
                      ? { value: s, label: s, unavailable: true }
                      : { value: s, label: `${s} · ${formatPrice(unitPrice(item, s))}`, unavailable: locked }))} />
                  <VariantPicker label={<T k="app.drinks.sugar" />} value={sugar} onChange={setSugar} options={SUGAR.map((v) => ({ value: v, label: `${v}%`, unavailable: locked }))} />
                  <VariantPicker label={<T k="app.drinks.iceLabel" />} value={ice} onChange={setIce} options={ICE.map((v) => ({ value: v, label: w(`ice.${v}`), unavailable: locked }))} />
                </div>
                <div>
                  <label htmlFor="drink-note" className={LABEL}><T k="app.drinks.note" /></label>
                  <input id="drink-note" value={note} onChange={(e) => setNote(e.target.value)} maxLength={120} disabled={locked} className={FIELD} />
                </div>
                <div className="flex flex-wrap items-center gap-3">
                  <fieldset disabled={locked} className="m-0 min-w-0 border-0 p-0 disabled:opacity-50"><QuantityStepper value={qty} onChange={setQty} max={9} /></fieldset>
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
        {error && <p role="alert" data-testid="order-error" className="mb-4 text-body font-semibold text-danger-text">{error}</p>}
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
                  <span className="block break-words text-caption text-ink-soft">{o.size} · {tag(o.sugar, "sugar")} · {tag(o.ice, "ice")}{o.note ? ` · ${o.note}` : ""}</span>
                </span>
                <span className="shrink-0 text-body font-semibold tabular-nums text-ink">{formatPrice(priced(o))}</span>
                {!locked && (
                  <button type="button" aria-label={w("remove")} onClick={() => remove(o)} className={`inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-ink-soft hover:bg-ground hover:text-danger-text ${FOCUS}`}><Icon name="remove" size={16} /></button>
                )}
              </li>
            ))}
          </ul>
        )}
        <p className="mt-4 flex items-baseline justify-between border-t border-line pt-4 text-body font-bold text-ink">
          <T k="app.drinks.total" />
          <span data-testid="my-total" className="text-figure tabular-nums">{formatPrice(total)}</span>
        </p>
        {!stacked && <Others orders={all} menuBy={menuBy} who={who} />}
      </ChartCard>
    </div>
  );
}
