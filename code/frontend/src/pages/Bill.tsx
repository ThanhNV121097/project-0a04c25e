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
import StatusBadge from "../components/StatusBadge";
import { Skeleton } from "../components/ui/skeleton";
import { useFocusMeetup, useViewer } from "../lib/app";
import { digits, personOf } from "../lib/bill";
import { grandTotal, type SplitMode } from "../lib/split";
import { changed } from "../lib/site-store";
import { ApiError, bodyOf, markPayment, previewSplit, saveSplit, useBill, useQr, type BillData, type BillRow, type BillStatus, type Preview, type SplitBody } from "../lib/split-the-bill";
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
  const { bill, status, refresh, set } = useBill(meetup.id);
  if (!bill) return <BillWait status={status} />;
  return <BillView meetup={meetup} bill={bill} refresh={refresh} set={set} />;
}

/** The bill is read from the server: a skeleton while it comes, a plain sentence if it cannot. */
function BillWait({ status }: { status: BillStatus }) {
  if (status === "loading") return <div aria-busy="true" className="space-y-6"><Skeleton className="h-28 w-full" /><Skeleton className="h-96 w-full" /></div>;
  return <section><ChartCard title={<T k="pages.bill.empty.title" />}><p role="alert" className="text-body"><T k="pages.bill.error" /></p></ChartCard></section>;
}

const moneyText = (n: number) => (n ? String(n) : "");

const fieldsOf = (m: Meetup): BillFields => ({ total: moneyText(m.bill_total), shipping: moneyText(m.bill_shipping), discount: moneyText(m.bill_discount), tip: moneyText(m.bill_tip) });

/** The rows on screen — the server's preview of what is typed, else what is saved — and each row's share (typed ones in custom mode). */
function derive(bill: BillData, preview: Preview | null, custom: Record<string, string>, typedShares: boolean) {
  const rows = (preview ?? bill).people;
  const people = rows.map(personOf);
  const shares: Record<string, number> = {};
  rows.forEach((r, i) => {
    const id = people[i]!.id;
    shares[id] = typedShares && custom[id] !== undefined ? digits(custom[id]) : r.share;
  });
  return { rows, people, shares };
}

// The page never re-implements the split: once the typing pauses it asks the
// server, and keeps the last figures on screen meanwhile.
interface Answer {
  key: string;
  preview: Preview | null;
}

/** `stamp` asks again for the same figures after a save or a mark; the answer carries the key it was asked for. */
function usePreviewOf(enabled: boolean, meetupId: string, draftKey: string, stamp: number, show: (a: Answer) => void) {
  useEffect(() => {
    if (!enabled) return undefined;
    let live = true;
    const key = `${stamp}:${draftKey}`;
    const timer = window.setTimeout(() => {
      previewSplit(meetupId, JSON.parse(draftKey) as SplitBody).then((p) => { if (live) show({ key, preview: p }); }).catch(() => { if (live) show({ key, preview: null }); });
    }, 250);
    return () => {
      live = false;
      window.clearTimeout(timer);
    };
  }, [enabled, meetupId, draftKey, stamp, show]);
}

/** Whether the shares on screen were worked out for the typed figures: the answer's own key, else the saved bill's. */
function previewState(answer: Answer | null, stamp: number, draftKey: string, savedKey: string, active: boolean) {
  const current = Boolean(answer) && answer?.key === `${stamp}:${draftKey}`;
  const pending = active && (answer ? !current || !answer.preview : savedKey !== draftKey);
  return { pending, failed: current && !answer?.preview };
}

const storedShareOf = (b: BillData, id?: string) => b.people.find((r) => (r.member ?? r.person_key) === id)?.share ?? 0;

const emptyOf = (b: BillData, rows: BillRow[]) => !b.has_orders && !rows.some((r) => r.payment);

const qrShareOf = (pending: boolean, stored: number, shares: Record<string, number>, id = "") => (pending ? stored : shares[id] ?? 0);

const canSaveOf = (grand: number, empty: boolean, pending: boolean, mode: SplitMode, left: number) => grand > 0 && !empty && !pending && (mode !== "custom" || left === 0);

const savedKeyOf = (b: BillData) => JSON.stringify(bodyOf({ total: b.bill_total, shipping: b.bill_shipping, discount: b.bill_discount, tip: b.bill_tip }, b.split_mode, b.payer.member));

/** Save and mark: one call each, and a failure leaves the page as it was. */
function useSplitActions(meetupId: string, draftKey: string, set: (b: BillData) => void, refresh: () => Promise<void>, stored: () => void) {
  const [ask, setAsk] = useState(false);
  const [failed, setFailed] = useState(false);
  const persist = async (confirm: boolean) => {
    setAsk(false);
    setFailed(false);
    try {
      set(await saveSplit(meetupId, JSON.parse(draftKey) as SplitBody, confirm));
      stored();
    } catch (e) {
      if (e instanceof ApiError && e.code === "PAID_SHARES_WOULD_CHANGE" && !confirm) setAsk(true);
      else setFailed(true);
    }
  };
  const mark = async (payment: string | undefined, paid: boolean) => {
    if (!payment) return;
    setFailed(false);
    try {
      await markPayment(payment, paid ? "paid" : "unpaid");
      await refresh();
      stored();
    } catch {
      setFailed(true);
    }
  };
  return { ask, setAsk, failed, persist, mark };
}

function BillView({ meetup, bill, refresh, set }: { meetup: Meetup; bill: BillData; refresh: () => Promise<void>; set: (b: BillData) => void }) {
  const viewer = useViewer();
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const [fields, setFields] = useState<BillFields>(() => fieldsOf(meetup));
  const [mode, setMode] = useState<SplitMode>(meetup.split_mode || "by_order");
  const [payer, setPayer] = useState(meetup.paid_by || meetup.organizer);
  const [custom, setCustom] = useState<Record<string, string>>({});
  const [answer, setAnswer] = useState<Answer | null>(null);
  const [shown, setShown] = useState("");
  const [revision, setRevision] = useState(0);

  const canEdit = meetup.organizer === viewer?.memberId;
  const typed = { total: digits(fields.total), shipping: digits(fields.shipping), discount: digits(fields.discount), tip: digits(fields.tip) };
  const grand = grandTotal(typed);
  const preview = answer?.preview ?? null;
  const { rows, people, shares } = derive(bill, preview, custom, mode === "custom" && canEdit);
  const left = grand - Object.values(shares).reduce((s, v) => s + v, 0);
  const draftKey = JSON.stringify(bodyOf(typed, mode, payer, Object.fromEntries(people.map((p) => [p.key, shares[p.id] ?? 0]))));
  const previewing = canEdit && bill.has_orders;
  usePreviewOf(previewing, meetup.id, draftKey, revision, setAnswer);
  // Shares worked out for other figures than the typed ones are not shown as shares.
  const { pending, failed: previewFailed } = previewState(answer, revision, draftKey, savedKeyOf(bill), previewing && mode !== "custom");

  const stored = () => {
    setAnswer(null);
    setRevision((n) => n + 1);
    changed("meetups");
    changed("payments");
  };
  const { ask, setAsk, failed, persist, mark } = useSplitActions(meetup.id, draftKey, set, refresh, stored);
  const person = people.find((p) => p.id === shown);
  const { qr, failed: qrFailed, loading: qrLoading } = useQr(person?.payment, undefined, revision);
  const storedShare = storedShareOf(bill, person?.id);
  const empty = emptyOf(bill, rows);
  const marked = bill.people.some((r) => r.status === "paid" && !r.is_payer);
  const chooseMode = (m: SplitMode) => {
    setMode(m);
    if (m === "custom") setCustom(Object.fromEntries(people.map((p, i) => [p.id, String(rows[i]!.share)])));
  };

  return (
    <>
      <p className="mb-4 flex items-center gap-2 text-body"><span className="text-ink-soft"><T k="pages.bill.stage" /></span><StatusBadge stage={bill.stage} /></p>
      <BillFigures grand={grand} collected={bill.paid_so_far} paid={bill.people_paid} people={preview?.people.length ?? bill.people_total} />
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <BillForm fields={fields} onField={(k, v) => setFields((f) => ({ ...f, [k]: v }))} mode={mode} onMode={chooseMode} payer={payer} onPayer={setPayer} members={members}
          canEdit={canEdit} saved={bill.is_saved} onSave={() => (bill.is_saved && marked ? setAsk(true) : void persist(false))} canSave={canSaveOf(grand, empty, pending, mode, left)} left={left} failed={failed || previewFailed} />
        <BillSummary bill={typed} grand={grand} collected={bill.paid_so_far} />
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <PayersTable people={empty ? [] : people} shares={shares} pending={pending} payer={payer} mode={mode} canEdit={canEdit} custom={Object.fromEntries(people.map((p) => [p.id, String(shares[p.id] ?? 0)]))} drinksTo={`/drinks?m=${meetup.id}`}
          onCustom={(id, v) => setCustom((c) => ({ ...c, [id]: v }))} isPaid={(id) => rows.some((r) => (r.member ?? r.person_key) === id && r.status === "paid")}
          hasRow={(id) => Boolean(people.find((p) => p.id === id)?.payment)} onMark={(id, paid) => void mark(people.find((p) => p.id === id)?.payment, paid)} onShow={setShown} />
        <QrPanel person={person} share={qrShareOf(pending, storedShare, shares, person?.id)} payer={bill.payer} qr={qr} loading={qrLoading} failed={qrFailed} viewerId={viewer?.memberId}
          bankMember={members.find((m) => m.id === bill.payer.member)} onBankSaved={() => { setRevision((n) => n + 1); void refresh(); }} />
      </section>
      <ConfirmSplit open={ask} onClose={() => setAsk(false)} onConfirm={() => void persist(true)} />
    </>
  );
}
