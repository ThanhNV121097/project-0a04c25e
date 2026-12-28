import { Link } from "react-router-dom";
import { T } from "../editable";
import ChartCard from "./ChartCard";
import QrBox from "./QrBox";
import BankForm from "./BankForm";
import { formatPrice } from "../lib/format";
import type { BillPerson } from "../lib/bill";
import type { BillPayer, QrData } from "../lib/split-the-bill";
import { useWords } from "../lib/words";
import { fill, type Member } from "../lib/meetup";

/** Under the QR: the payer fills in their bank details here; anybody else is pointed at where the payer does. */
function PayerNote({ ready, payer, bankMember, viewerId, onSaved }: { ready: boolean; payer: BillPayer; bankMember?: Member; viewerId?: string; onSaved: () => void }) {
  if (ready) return null;
  if (payer.member === viewerId) return bankMember ? <BankForm member={bankMember} onSaved={onSaved} /> : null;
  return <Link to="/account" className="text-body font-semibold text-accent-text hover:underline"><T k="pages.bill.qr.account" /></Link>;
}

/**
 * The transfer QR for the person chosen in the table: their saved share, to the
 * payer's account. Until the payer has typed bank details there is no code.
 */
export default function QrPanel({ person, share, payer, qr, loading, failed, viewerId, bankMember, onBankSaved }: {
  person?: BillPerson;
  share: number;
  payer: BillPayer;
  qr?: QrData;
  loading: boolean;
  failed: boolean;
  viewerId?: string;
  bankMember?: Member;
  onBankSaved: () => void;
}) {
  const w = useWords("pages.bill");
  const payerName = qr?.payer_name || payer.name;
  const waiting = Boolean(person) && (loading || failed);
  const note = failed ? w("qr.failed") : w("qr.loading");
  return (
    <ChartCard title={<T k="pages.bill.qr.title" />} className="xl:col-span-4" bodyClassName="space-y-4 p-5">
      <p className="text-body font-semibold text-ink">{person ? fill(w("qr.for"), { name: person.name, payer: payerName, amount: formatPrice(qr?.amount ?? share) }) : w("qr.pick")}</p>
      <QrBox label={w("qr.aria")} missing={waiting ? note : fill(w("qr.missing"), { payer: payerName })} src={qr?.image ?? undefined} />
      {qr?.image && qr.caption && <p className="text-caption text-ink-soft">{qr.caption}</p>}
      {!waiting && <PayerNote ready={person ? Boolean(qr?.has_bank) : payer.has_bank} payer={payer} bankMember={bankMember} viewerId={viewerId} onSaved={onBankSaved} />}
    </ChartCard>
  );
}
