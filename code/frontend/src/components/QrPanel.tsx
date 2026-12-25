import { Link } from "react-router-dom";
import { T } from "../editable";
import ChartCard from "./ChartCard";
import QrBox from "./QrBox";
import BankForm from "./BankForm";
import { formatPrice } from "../lib/format";
import type { BillPerson } from "../lib/bill";
import { vietQrPayload } from "../lib/vietqr";
import { useWords } from "../lib/words";
import { fill, type Bank, type Member } from "../lib/meetup";

/** The code only exists once the payer has typed a bank and an account number. */
function payloadFor(person: BillPerson | undefined, payer: Member | undefined, bank: Bank | undefined, amount: number, memo: string): string | undefined {
  if (!person || !bank || !payer?.account_no) return undefined;
  return vietQrPayload({ bin: bank.bin, account: payer.account_no, amount, memo });
}

/** Under the QR: the payer fills in their bank details here; anybody else is pointed at where the payer does. */
function PayerNote({ ready, payer, viewerId }: { ready: boolean; payer?: Member; viewerId?: string }) {
  if (ready || !payer) return null;
  if (payer.id === viewerId) return <BankForm member={payer} />;
  return <Link to="/account" className="text-body font-semibold text-accent-text hover:underline"><T k="pages.bill.qr.account" /></Link>;
}

/**
 * The transfer QR for the person chosen in the table: their share, to the
 * payer's account. Until the payer has typed bank details there is no code.
 */
export default function QrPanel({ person, amount, payer, bank, viewerId, memo }: { person?: BillPerson; amount: number; payer?: Member; bank?: Bank; viewerId?: string; memo: string }) {
  const w = useWords("pages.bill");
  const payload = payloadFor(person, payer, bank, amount, memo);
  const payerName = payer?.name ?? "";
  return (
    <ChartCard title={<T k="pages.bill.qr.title" />} className="xl:col-span-4" bodyClassName="space-y-4 p-5">
      <p className="text-body font-semibold text-ink">{person ? fill(w("qr.for"), { name: person.name, payer: payerName, amount: formatPrice(amount) }) : w("qr.pick")}</p>
      <QrBox label={w("qr.aria")} missing={fill(w("qr.missing"), { payer: payerName })} payload={payload} />
      {payload && payer?.account_name && <p className="text-caption text-ink-soft">{fill(w("qr.holder"), { holder: payer.account_name, bank: bank?.name ?? "" })}</p>}
      <PayerNote ready={Boolean(bank && payer?.account_no)} payer={payer} viewerId={viewerId} />
    </ChartCard>
  );
}
