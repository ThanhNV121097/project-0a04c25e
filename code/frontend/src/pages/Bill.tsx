import { useState } from "react";
import { Link } from "react-router-dom";
import { T } from "../editable";
import { saveRecord, useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import FigureCard from "../components/FigureCard";
import ChartCard from "../components/ChartCard";
import ProgressRows from "../components/ProgressRows";
import Select from "../components/Select";
import Avatar from "../components/Avatar";
import QrBox from "../components/QrBox";
import BankForm from "../components/BankForm";
import Icon from "../components/Icon";
import { useFocusMeetup, useViewer } from "../lib/app";
import { formatPrice } from "../lib/format";
import { splitBill, grandTotal, type SplitMode } from "../lib/split";
import { vietQrPayload } from "../lib/vietqr";
import { useWords } from "../lib/words";
import { fill, indexById, totalsByPerson, type Bank, type Meetup, type Member, type MenuItem, type Order, type Payment, type Response } from "../lib/meetup";
import { TONES, BTN, BTN_OUTLINE, FIELD, FOCUS, LABEL } from "../lib/tone";

const MODES: SplitMode[] = ["by_order", "equal", "custom"];
const num = (s: string) => Number(s.replace(/\D/g, "")) || 0;

/** Split the bill: the receipt's numbers in, each person's share and transfer QR out, and the organizer ticks who has paid. */
export default function Bill() {
  usePageMeta("pages.bill.title", "pages.bill.description");
  const { meetup, meetups, choose } = useFocusMeetup(["split", "ordering"]);
  const w = useWords("pages.bill");
  return (
    <AppShell>
      <PageTitle k="pages.bill.title" testid="bill-title">
        {meetup && <Select value={meetup.id} onChange={choose} aria-label={w("pick")} className="w-64 max-w-full" options={meetups.map((m) => ({ value: m.id, label: m.name }))} />}
      </PageTitle>
      {meetup ? <BillBody key={meetup.id} meetup={meetup} /> : <section><ChartCard title={<T k="pages.bill.empty.title" />}><p className="text-body"><T k="pages.bill.empty.line" /></p></ChartCard></section>}
    </AppShell>
  );
}

function BillBody({ meetup }: { meetup: Meetup }) {
  const viewer = useViewer();
  const w = useWords("pages.bill");
  const a = useWords("app");
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { where: { venue: meetup.venue ?? "-" }, pageSize: 100 });
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: payments } = useCollection<Payment>("payments", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const { items: banks } = useCollection<Bank>("banks", { pageSize: 50 });
  const [total, setTotal] = useState(String(meetup.bill_total || ""));
  const [shipping, setShipping] = useState(String(meetup.bill_shipping || ""));
  const [discount, setDiscount] = useState(String(meetup.bill_discount || ""));
  const [tip, setTip] = useState(String(meetup.bill_tip || ""));
  const [mode, setMode] = useState<SplitMode>(meetup.split_mode || "by_order");
  const [payer, setPayer] = useState(meetup.paid_by || meetup.organizer);
  const [custom, setCustom] = useState<Record<string, string>>({});
  const [shown, setShown] = useState("");
  const isOrganizer = meetup.organizer === viewer?.memberId;

  const weights = totalsByPerson(orders, indexById(menu));
  const people = new Map<string, { id: string; name: string; member?: string; weight: number }>();
  weights.forEach((p) => people.set(p.key, { id: p.key, name: p.name, member: orders.find((o) => (o.member || o.name) === p.key)?.member, weight: p.total }));
  payments.forEach((p) => { const id = p.member || p.name; if (!people.has(id)) people.set(id, { id, name: p.name, member: p.member, weight: 0 }); });
  responses.filter((r) => r.rsvp === "going").forEach((r) => { const id = r.member || r.name; if (!people.has(id)) people.set(id, { id, name: r.name, member: r.member, weight: 0 }); });
  const list = [...people.values()];
  const bill = { total: num(total), shipping: num(shipping), discount: num(discount), tip: num(tip) };
  const split = splitBill(bill, list.map((p) => ({ id: p.id, weight: p.weight, custom: num(custom[p.id] ?? "") })), mode, payer);
  const paidRow = (id: string) => payments.find((p) => (p.member || p.name) === id);
  const isPaid = (id: string) => paidRow(id)?.status === "paid";
  const collected = list.filter((p) => isPaid(p.id)).reduce((s, p) => s + (split.shares[p.id] ?? 0), 0);
  const paidCount = list.filter((p) => isPaid(p.id)).length;
  const saved = meetup.status === "split" || meetup.status === "settled";
  const payerMember = members.find((m) => m.id === payer);
  const bankOf = banks.find((b) => b.id === payerMember?.bank_bin);
  const canQr = Boolean(bankOf && payerMember?.account_no);

  const save = async () => {
    const now = new Date().toISOString();
    await saveRecord("meetups", { ...meetup, bill_total: bill.total, bill_shipping: bill.shipping, bill_discount: bill.discount, bill_tip: bill.tip, split_mode: mode, paid_by: payer, status: "split" });
    for (const p of list) {
      const ex = paidRow(p.id);
      const mine = p.id === payer;
      await saveRecord("payments", { ...(ex ?? { id: "", meetup: meetup.id, member: p.member, name: p.name, _source: "owner" }), amount: split.shares[p.id] ?? 0, status: ex?.status ?? (mine ? "paid" : "unpaid"), paid_at: ex?.paid_at ?? (mine ? now : undefined) });
    }
  };
  const mark = async (id: string, paid: boolean) => {
    const ex = paidRow(id);
    if (ex) await saveRecord("payments", { ...ex, status: paid ? "paid" : "unpaid", paid_at: paid ? new Date().toISOString() : undefined });
  };
  const field = (id: string, label: string, value: string, set: (v: string) => void) => (
    <div>
      <label htmlFor={id} className={LABEL}>{label}</label>
      <div className="relative">
        <input id={id} inputMode="numeric" value={value ? formatPrice(num(value)).replace(/\s?₫/, "") : ""} onChange={(e) => set(e.target.value)} disabled={!isOrganizer} maxLength={12} className={`${FIELD} pr-8 text-right tabular-nums`} />
        <span aria-hidden="true" className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-ink-soft">₫</span>
      </div>
    </div>
  );
  const selectedPerson = list.find((p) => p.id === shown);

  return (
    <>
      <section className="grid gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
        <FigureCard label={<T k="pages.bill.fig.grand" />} tone="accent" icon="wallet"><span data-testid="grand-total">{formatPrice(split.grand)}</span></FigureCard>
        <FigureCard label={<T k="pages.bill.fig.collected" />} tone="success" icon="done" bar={split.grand ? (100 * collected) / split.grand : 0}>{formatPrice(collected)}</FigureCard>
        <FigureCard label={<T k="pages.bill.fig.owed" />} tone="info" icon="alert">{formatPrice(Math.max(0, split.grand - collected))}</FigureCard>
        <FigureCard label={<T k="pages.bill.fig.paid" />} tone="warning" icon="people"><span data-testid="paid-count">{fill(w("fig.paidOf"), { n: paidCount, total: list.length })}</span></FigureCard>
      </section>

      <section className="mt-6 grid gap-6 xl:grid-cols-12">
        <ChartCard title={<T k="pages.bill.bill.title" />} className="xl:col-span-7" bodyClassName="space-y-5 p-5">
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">{field("bill-total", w("bill.total"), total, setTotal)}</div>
            {field("bill-shipping", w("bill.shipping"), shipping, setShipping)}
            {field("bill-discount", w("bill.discount"), discount, setDiscount)}
            <div className="sm:col-span-2">{field("bill-tip", w("bill.tip"), tip, setTip)}</div>
          </div>
          <fieldset disabled={!isOrganizer}>
            <legend className={LABEL}><T k="pages.bill.mode.title" /></legend>
            <div className="grid gap-2 sm:grid-cols-3" role="radiogroup">
              {MODES.map((m) => (
                <label key={m} className={`flex cursor-pointer flex-col gap-1 rounded border p-3 text-body has-[:checked]:border-accent has-[:checked]:bg-accent-soft ${FOCUS} ${mode === m ? "border-accent" : "border-line"}`}>
                  <span className="flex items-center gap-2 font-bold text-ink"><input type="radio" name="mode" value={m} checked={mode === m} onChange={() => { setMode(m); if (m === "custom") setCustom(Object.fromEntries(list.map((p) => [p.id, String(split.shares[p.id] ?? 0)]))); }} className="h-4 w-4 accent-accent" />{w(`mode.${m}`)}</span>
                  <span className="text-fine text-ink-soft">{w(`mode.${m}Hint`)}</span>
                </label>
              ))}
            </div>
          </fieldset>
          <div>
            <span className={LABEL}><T k="pages.bill.payer" /></span>
            <Select value={payer} onChange={setPayer} aria-label={w("payer")} className={isOrganizer ? "" : "pointer-events-none opacity-60"} options={members.map((m) => ({ value: m.id, label: m.name }))} />
          </div>
          <div className="flex flex-wrap items-center gap-3 border-t border-line pt-5">
            <button type="button" onClick={save} disabled={!isOrganizer || split.grand === 0} data-testid="save-split" className={BTN}><Icon name="save" size={16} /><T k={saved ? "pages.bill.update" : "pages.bill.save"} /></button>
            {!isOrganizer && <p className="text-fine text-ink-soft"><T k="pages.bill.notYours" /></p>}
            {mode === "custom" && split.left !== 0 && <p role="status" className="text-body font-semibold text-danger-text">{fill(w("mode.left"), { n: formatPrice(split.left) })}</p>}
          </div>
        </ChartCard>
        <ChartCard title={<T k="pages.bill.summary.title" />} className="xl:col-span-5">
          <dl className="space-y-2 text-body tabular-nums">
            {([["total", bill.total, 1], ["shipping", bill.shipping, 1], ["discount", bill.discount, -1], ["tip", bill.tip, 1]] as const).map(([k, v, sign]) => (
              <div key={k} className="flex justify-between gap-4"><dt className="text-ink-soft">{w(`bill.${k}`)}</dt><dd className="font-semibold text-ink">{sign < 0 && v ? "−" : ""}{formatPrice(v)}</dd></div>
            ))}
            <div className="flex justify-between gap-4 border-t border-line pt-3 text-h3 font-bold text-ink"><dt><T k="pages.bill.summary.grand" /></dt><dd>{formatPrice(grandTotal(bill))}</dd></div>
          </dl>
          <div className="mt-6"><ProgressRows rows={[{ key: "paid", label: w("summary.collected"), value: split.grand ? Math.round((100 * collected) / split.grand) : 0, tone: "success", text: `${formatPrice(collected)} / ${formatPrice(split.grand)}` }]} /></div>
          <T k="pages.bill.summary.payment" as="p" className="mt-4 text-fine text-ink-soft" />
        </ChartCard>
      </section>

      <section className="mt-6 grid gap-6 xl:grid-cols-12">
        <ChartCard title={<T k="pages.bill.who.title" />} className="xl:col-span-8" bodyClassName="overflow-x-auto p-0" menu={[{ label: w("menu.drinks"), to: `/drinks?m=${meetup.id}` }]}>
          <table className="w-full min-w-[34rem]">
            <thead><tr className="border-b border-line text-left"><th className="px-5 py-2 text-fine font-bold uppercase tracking-wider text-ink-soft">{w("who.person")}</th><th className="px-3 py-2 text-right text-fine font-bold uppercase tracking-wider text-ink-soft">{w("who.share")}</th><th className="px-3 py-2 text-fine font-bold uppercase tracking-wider text-ink-soft">{w("who.status")}</th><th className="px-5 py-2"><span className="sr-only">{w("who.actions")}</span></th></tr></thead>
            <tbody className="divide-y divide-line">
              {list.map((p) => (
                <tr key={p.id} data-record={`payments:${p.id}`}>
                  <td className="px-5 py-3"><span className="flex items-center gap-3 text-body font-semibold text-ink"><Avatar name={p.name} size={32} />{p.name}{p.id === payer && <span className="rounded-sm bg-accent/15 px-2 py-0.5 text-fine font-bold uppercase tracking-wider text-accent-text"><T k="pages.bill.who.payer" /></span>}</span></td>
                  <td className="px-3 py-3 text-right text-body font-bold tabular-nums text-ink">
                    {mode === "custom" && isOrganizer
                      ? <input aria-label={p.name} inputMode="numeric" value={custom[p.id] ?? ""} onChange={(e) => setCustom((c) => ({ ...c, [p.id]: String(num(e.target.value)) }))} className={`${FIELD} w-32 text-right tabular-nums`} />
                      : formatPrice(split.shares[p.id] ?? 0)}
                  </td>
                  <td className="px-3 py-3"><span className={`inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-fine font-bold uppercase tracking-wider ${isPaid(p.id) ? TONES.success.badge : TONES.warning.badge}`}><Icon name={isPaid(p.id) ? "check" : "hours"} size={12} /><T k={isPaid(p.id) ? "pages.bill.who.paid" : "pages.bill.who.unpaid"} /></span></td>
                  <td className="px-5 py-3 text-right"><span className="inline-flex flex-wrap justify-end gap-2">
                    <button type="button" onClick={() => setShown(p.id)} className={BTN_OUTLINE}><Icon name="qr" size={16} /><T k="pages.bill.who.qr" /></button>
                    {isOrganizer && p.id !== payer && (
                      <button type="button" onClick={() => mark(p.id, !isPaid(p.id))} disabled={!paidRow(p.id)} data-testid={`mark-paid-${p.id}`} className={isPaid(p.id) ? BTN_OUTLINE : BTN}>
                        <Icon name="check" size={16} /><T k={isPaid(p.id) ? "pages.bill.who.unmark" : "pages.bill.who.mark"} />
                      </button>
                    )}
                  </span></td>
                </tr>
              ))}
            </tbody>
          </table>
          {list.length === 0 && <p className="p-5 text-body"><T k="pages.bill.who.empty" /></p>}
        </ChartCard>

        <ChartCard title={<T k="pages.bill.qr.title" />} className="xl:col-span-4" bodyClassName="space-y-4 p-5">
          <p className="text-body font-semibold text-ink">{selectedPerson ? fill(w("qr.for"), { name: selectedPerson.name, payer: payerMember?.name ?? "", amount: formatPrice(split.shares[selectedPerson.id] ?? 0) }) : w("qr.pick")}</p>
          <QrBox label={w("qr.aria")} missing={fill(w("qr.missing"), { payer: payerMember?.name ?? "" })}
            payload={canQr && selectedPerson && bankOf && payerMember?.account_no ? vietQrPayload({ bin: bankOf.bin, account: payerMember.account_no, amount: split.shares[selectedPerson.id], memo: `${meetup.name} ${selectedPerson.name}` }) : undefined} />
          {canQr && payerMember?.account_name && <p className="text-fine text-ink-soft">{fill(w("qr.holder"), { holder: payerMember.account_name, bank: bankOf?.name ?? "" })}</p>}
          {!canQr && payerMember && payerMember.id === viewer?.memberId && <BankForm member={payerMember} />}
          {!canQr && payerMember && payerMember.id !== viewer?.memberId && <Link to="/account" className="text-body font-semibold text-accent-text hover:underline"><T k="pages.bill.qr.account" /></Link>}
        </ChartCard>
      </section>
      <p className="mt-4 text-fine text-ink-soft">{a("footer.line")}</p>
    </>
  );
}
