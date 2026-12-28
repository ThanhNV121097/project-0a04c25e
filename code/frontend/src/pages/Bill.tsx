import { useState } from "react";
import { T } from "../editable";
import { saveRecord, useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import ChartCard from "../components/ChartCard";
import Select from "../components/Select";
import BillFigures from "../components/BillFigures";
import BillForm, { type BillFields } from "../components/BillForm";
import BillSummary from "../components/BillSummary";
import PayersTable from "../components/PayersTable";
import QrPanel from "../components/QrPanel";
import ConfirmSplit from "../components/ConfirmSplit";
import { useFocusMeetup, useViewer } from "../lib/app";
import { buildPeople, digits, stageAfter } from "../lib/bill";
import { splitBill, grandTotal, type SplitMode } from "../lib/split";
import { useWords } from "../lib/words";
import { indexById, type Bank, type Meetup, type Member, type MenuItem, type Order, type Payment, type Response } from "../lib/meetup";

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
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { where: { venue: meetup.venue ?? "-" }, pageSize: 100 });
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: payments } = useCollection<Payment>("payments", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const { items: banks } = useCollection<Bank>("banks", { pageSize: 50 });
  const [fields, setFields] = useState<BillFields>({ total: String(meetup.bill_total || ""), shipping: String(meetup.bill_shipping || ""), discount: String(meetup.bill_discount || ""), tip: String(meetup.bill_tip || "") });
  const [mode, setMode] = useState<SplitMode>(meetup.split_mode || "by_order");
  const [payer, setPayer] = useState(meetup.paid_by || meetup.organizer);
  const [custom, setCustom] = useState<Record<string, string>>({});
  const [shown, setShown] = useState("");
  const [ask, setAsk] = useState(false);
  const [failed, setFailed] = useState(false);

  const payerMember = members.find((m) => m.id === payer);
  const people = buildPeople(orders, indexById(menu), payments, responses, payerMember);
  const bill = { total: digits(fields.total), shipping: digits(fields.shipping), discount: digits(fields.discount), tip: digits(fields.tip) };
  const split = splitBill(bill, people.map((p) => ({ id: p.id, weight: p.weight, custom: digits(custom[p.id] ?? "") })), mode, payer);
  const row = (id: string) => payments.find((p) => (p.member || p.name) === id);
  const isPaid = (id: string) => row(id)?.status === "paid";
  const paid = people.filter((p) => isPaid(p.id));
  const collected = paid.reduce((s, p) => s + (split.shares[p.id] ?? 0), 0);
  const person = people.find((p) => p.id === shown);
  const saved = meetup.status === "split" || meetup.status === "settled";
  const isPayer = (p: { id: string; member?: string }) => p.id === payer || p.member === payer;
  const marked = people.some((p) => !isPayer(p) && isPaid(p.id));

  const chooseMode = (m: SplitMode) => {
    setMode(m);
    if (m === "custom") setCustom(Object.fromEntries(people.map((p) => [p.id, String(split.shares[p.id] ?? 0)])));
  };
  // The meetup is written last: if a payment fails, the stage never says Splitting.
  const persist = async () => {
    setAsk(false);
    setFailed(false);
    const now = new Date().toISOString();
    try {
      for (const p of people) {
        const ex = row(p.id);
        await saveRecord("payments", { ...(ex ?? { id: "", meetup: meetup.id, member: p.member, name: p.name, _source: "owner" }), amount: split.shares[p.id] ?? 0, status: ex?.status ?? (isPayer(p) ? "paid" : "unpaid"), paid_at: ex?.paid_at ?? (isPayer(p) ? now : undefined) });
      }
      const paidNow = people.filter((p) => isPayer(p) || isPaid(p.id)).length;
      await saveRecord("meetups", { ...meetup, bill_total: bill.total, bill_shipping: bill.shipping, bill_discount: bill.discount, bill_tip: bill.tip, split_mode: mode, paid_by: payer, status: stageAfter(paidNow, people.length) });
    } catch {
      setFailed(true);
    }
  };
  const mark = async (id: string, value: boolean) => {
    const ex = row(id);
    if (!ex) return;
    setFailed(false);
    try {
      await saveRecord("payments", { ...ex, status: value ? "paid" : "unpaid", paid_at: value ? new Date().toISOString() : undefined });
      const paidAfter = people.filter((p) => (p.id === id ? value : isPaid(p.id))).length;
      await saveRecord("meetups", { ...meetup, status: stageAfter(paidAfter, people.length) });
    } catch {
      setFailed(true);
    }
  };

  return (
    <>
      <BillFigures grand={split.grand} collected={collected} paid={paid.length} people={people.length} />
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <BillForm fields={fields} onField={(k, v) => setFields((f) => ({ ...f, [k]: v }))} mode={mode} onMode={chooseMode} payer={payer} onPayer={setPayer} members={members}
          canEdit={meetup.organizer === viewer?.memberId} saved={saved} onSave={() => (saved && marked ? setAsk(true) : void persist())} canSave={split.grand > 0} left={split.left} failed={failed} />
        <BillSummary bill={bill} grand={grandTotal(bill)} collected={collected} />
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <PayersTable people={people} shares={split.shares} payer={payer} mode={mode} canEdit={meetup.organizer === viewer?.memberId} custom={custom} drinksTo={`/drinks?m=${meetup.id}`}
          onCustom={(id, v) => setCustom((c) => ({ ...c, [id]: v }))} isPaid={isPaid} hasRow={(id) => Boolean(row(id))} onMark={mark} onShow={setShown} />
        <QrPanel person={person} amount={person ? split.shares[person.id] ?? 0 : 0} payer={payerMember} bank={banks.find((b) => b.id === payerMember?.bank_bin)} viewerId={viewer?.memberId} memo={`${meetup.name} ${person?.name ?? ""}`} />
      </section>
      <ConfirmSplit open={ask} onClose={() => setAsk(false)} onConfirm={() => void persist()} />
    </>
  );
}
