import { useEffect, useState } from "react";
import { T } from "../editable";
import { useCollection } from "../data";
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
import { Skeleton } from "../components/ui/skeleton";
import { useFocusMeetup, useViewer } from "../lib/app";
import { digits, personOf } from "../lib/bill";
import { grandTotal, type SplitMode } from "../lib/split";
import { changed } from "../lib/site-store";
import { ApiError, bodyOf, markPayment, previewSplit, saveSplit, useBill, useQr, type Preview, type SplitBody } from "../lib/split-the-bill";
import { useWords } from "../lib/words";
import type { Meetup, Member } from "../lib/meetup";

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
  const { bill, status, refresh, set } = useBill(meetup.id);
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const [fields, setFields] = useState<BillFields>({ total: String(meetup.bill_total || ""), shipping: String(meetup.bill_shipping || ""), discount: String(meetup.bill_discount || ""), tip: String(meetup.bill_tip || "") });
  const [mode, setMode] = useState<SplitMode>(meetup.split_mode || "by_order");
  const [payer, setPayer] = useState(meetup.paid_by || meetup.organizer);
  const [custom, setCustom] = useState<Record<string, string>>({});
  const [preview, setPreview] = useState<Preview | null>(null);
  const [shown, setShown] = useState("");
  const [revision, setRevision] = useState(0);
  const [ask, setAsk] = useState(false);
  const [failed, setFailed] = useState(false);

  const canEdit = meetup.organizer === viewer?.memberId;
  const typed = { total: digits(fields.total), shipping: digits(fields.shipping), discount: digits(fields.discount), tip: digits(fields.tip) };
  const grand = grandTotal(typed);
  // The shares on screen: the server's preview of what is typed, else what is saved.
  const view = preview ?? bill;
  const rows = view?.people ?? [];
  const people = rows.map(personOf);
  const typedShare = (id: string, share: number) => (custom[id] === undefined ? share : digits(custom[id]));
  const shares = Object.fromEntries(people.map((p, i) => [p.id, mode === "custom" && canEdit ? typedShare(p.id, rows[i]!.share) : rows[i]!.share]));
  const left = grand - Object.values(shares).reduce((s, v) => s + v, 0);
  const draftKey = JSON.stringify(bodyOf(typed, mode, payer, Object.fromEntries(people.map((p) => [p.key, shares[p.id] ?? 0]))));

  // The page never re-implements the split: it asks the server once the typing pauses, and keeps the last figures meanwhile.
  const canPreview = canEdit && Boolean(bill?.has_orders);
  useEffect(() => {
    if (!canPreview) return undefined;
    let live = true;
    const timer = window.setTimeout(() => {
      previewSplit(meetup.id, JSON.parse(draftKey) as SplitBody).then((p) => { if (live) setPreview(p); }).catch(() => undefined);
    }, 250);
    return () => {
      live = false;
      window.clearTimeout(timer);
    };
  }, [canPreview, meetup.id, draftKey]);

  const rowOf = (id: string) => rows.find((r) => (r.member ?? r.person_key) === id);
  const isPaid = (id: string) => rowOf(id)?.status === "paid";
  const person = people.find((p) => p.id === shown);
  const { qr, failed: qrFailed, loading: qrLoading } = useQr(person?.payment, undefined, revision);
  const saved = Boolean(bill?.is_saved);
  const marked = Boolean(bill?.people.some((r) => r.status === "paid" && !r.is_payer));
  const empty = Boolean(bill) && !bill!.has_orders && !rows.some((r) => r.payment);

  const stored = () => {
    setPreview(null);
    setRevision((n) => n + 1);
    changed("meetups");
    changed("payments");
  };
  const chooseMode = (m: SplitMode) => {
    setMode(m);
    if (m === "custom") setCustom(Object.fromEntries(people.map((p, i) => [p.id, String(rows[i]!.share)])));
  };
  const persist = async (confirm: boolean) => {
    setAsk(false);
    setFailed(false);
    try {
      set(await saveSplit(meetup.id, JSON.parse(draftKey) as SplitBody, confirm));
      stored();
    } catch (e) {
      if (e instanceof ApiError && e.code === "PAID_SHARES_WOULD_CHANGE" && !confirm) setAsk(true);
      else setFailed(true);
    }
  };
  const mark = async (id: string, value: boolean) => {
    const payment = people.find((p) => p.id === id)?.payment;
    if (!payment) return;
    setFailed(false);
    try {
      await markPayment(payment, value ? "paid" : "unpaid");
      await refresh();
      stored();
    } catch {
      setFailed(true);
    }
  };

  if (!bill) {
    return status === "loading"
      ? <div aria-busy="true" className="space-y-6"><Skeleton className="h-28 w-full" /><Skeleton className="h-96 w-full" /></div>
      : <section><ChartCard title={<T k="pages.bill.empty.title" />}><p role="alert" className="text-body"><T k="pages.bill.error" /></p></ChartCard></section>;
  }
  return (
    <>
      <BillFigures grand={grand} collected={bill.paid_so_far} paid={bill.people_paid} people={preview ? preview.people.length : bill.people_total} />
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <BillForm fields={fields} onField={(k, v) => setFields((f) => ({ ...f, [k]: v }))} mode={mode} onMode={chooseMode} payer={payer} onPayer={setPayer} members={members}
          canEdit={canEdit} saved={saved} onSave={() => (saved && marked ? setAsk(true) : void persist(false))} canSave={grand > 0 && !empty && (mode !== "custom" || left === 0)} left={left} failed={failed} />
        <BillSummary bill={typed} grand={grand} collected={bill.paid_so_far} />
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <PayersTable people={empty ? [] : people} shares={shares} payer={payer} mode={mode} canEdit={canEdit} custom={Object.fromEntries(people.map((p) => [p.id, String(shares[p.id] ?? 0)]))} drinksTo={`/drinks?m=${meetup.id}`}
          onCustom={(id, v) => setCustom((c) => ({ ...c, [id]: v }))} isPaid={isPaid} hasRow={(id) => Boolean(people.find((p) => p.id === id)?.payment)} onMark={mark} onShow={setShown} />
        <QrPanel person={person} share={person ? shares[person.id] ?? 0 : 0} payer={bill.payer} qr={qr} loading={qrLoading} failed={qrFailed} viewerId={viewer?.memberId}
          bankMember={members.find((m) => m.id === bill.payer.member)} onBankSaved={() => { setRevision((n) => n + 1); void refresh(); }} />
      </section>
      <ConfirmSplit open={ask} onClose={() => setAsk(false)} onConfirm={() => void persist(true)} />
    </>
  );
}
