import { T } from "../editable";
import ChartCard from "./ChartCard";
import Avatar from "./Avatar";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { digits, type BillPerson } from "../lib/bill";
import { useWords } from "../lib/words";
import type { SplitMode } from "../lib/split";
import { TONES, BTN, BTN_OUTLINE, FIELD } from "../lib/tone";

const TH = "px-3 py-2 text-fine font-bold uppercase tracking-wider text-ink-soft";

function Share({ person, amount, editable, pending, value, onChange }: { person: BillPerson; amount: number; editable: boolean; pending: boolean; value: string; onChange: (v: string) => void }) {
  if (!editable && pending) return <span aria-busy="true" className="text-ink-soft">…</span>;
  if (!editable) return <>{formatPrice(amount)}</>;
  return <input type="number" min={0} step={1} aria-label={person.name} inputMode="numeric" value={value} onChange={(e) => onChange(e.target.value)} className={`${FIELD} w-32 text-right tabular-nums`} />;
}

function Row({ person, payer, amount, pending, paid, hasRow, canShow, mode, canEdit, custom, onCustom, onMark, onShow }: {
  person: BillPerson;
  payer: boolean;
  amount: number;
  pending: boolean;
  paid: boolean;
  hasRow: boolean;
  canShow: boolean;
  mode: SplitMode;
  canEdit: boolean;
  custom: string;
  onCustom: (v: string) => void;
  onMark: () => void;
  onShow: () => void;
}) {
  return (
    <tr data-record={`payments:${person.id}`} className="flex flex-wrap items-center gap-x-3 gap-y-2 px-5 py-3 sm:table-row sm:px-0 sm:py-0">
      <td className="min-w-0 flex-1 sm:table-cell sm:w-full sm:max-w-0 sm:px-5 sm:py-3">
        <span className="flex items-center gap-3 text-body font-semibold text-ink">
          <Avatar name={person.name} size={32} />
          <span className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
            <span className="min-w-[6.5rem] wrap-anywhere">{person.name}</span>
            {payer && <span className="whitespace-nowrap rounded-sm bg-accent/15 px-2 py-0.5 text-fine font-bold uppercase tracking-wider text-accent-text"><T k="pages.bill.who.payer" /></span>}
          </span>
        </span>
      </td>
      <td className="text-right text-body font-bold tabular-nums text-ink sm:table-cell sm:px-3 sm:py-3">
        <Share person={person} amount={amount} editable={mode === "custom" && canEdit} pending={pending} value={custom} onChange={onCustom} />
      </td>
      <td className="sm:table-cell sm:px-3 sm:py-3">
        <span className={`inline-flex items-center gap-1.5 whitespace-nowrap rounded-sm px-2 py-0.5 text-fine font-bold uppercase tracking-wider ${paid ? TONES.success.badge : TONES.warning.badge}`}>
          <Icon name={paid ? "check" : "hours"} size={12} /><T k={paid ? "pages.bill.who.paid" : "pages.bill.who.unpaid"} />
        </span>
      </td>
      <td className="w-full sm:table-cell sm:w-auto sm:px-5 sm:py-3 sm:text-right">
        <span className="inline-flex flex-wrap gap-2 sm:flex-nowrap sm:justify-end">
          <button type="button" onClick={onShow} disabled={!canShow} className={BTN_OUTLINE}><Icon name="qr" size={16} /><T k="pages.bill.who.qr" /></button>
          {canEdit && !payer && (
            <button type="button" onClick={onMark} disabled={!hasRow} data-testid={`mark-paid-${person.id}`} className={paid ? BTN_OUTLINE : BTN}>
              <Icon name="check" size={16} /><T k={paid ? "pages.bill.who.unmark" : "pages.bill.who.mark"} />
            </button>
          )}
        </span>
      </td>
    </tr>
  );
}

/** Who pays what, whether they have, and the two things the organizer can do about it: show their QR and mark them paid. */
export default function PayersTable({ people, shares, pending, payer, mode, canEdit, custom, onCustom, isPaid, hasRow, onMark, onShow, drinksTo }: {
  people: readonly BillPerson[];
  shares: Record<string, number>;
  /** The shares are being worked out for what was just typed. */
  pending: boolean;
  payer: string;
  mode: SplitMode;
  canEdit: boolean;
  custom: Record<string, string>;
  onCustom: (id: string, v: string) => void;
  isPaid: (id: string) => boolean;
  hasRow: (id: string) => boolean;
  onMark: (id: string, paid: boolean) => void;
  onShow: (id: string) => void;
  drinksTo: string;
}) {
  const w = useWords("pages.bill");
  return (
    <ChartCard title={<T k="pages.bill.who.title" />} className="xl:col-span-8" bodyClassName="overflow-x-auto p-0" menu={[{ label: w("menu.drinks"), to: drinksTo }]}>
      <table className="block w-full sm:table">
        <thead className="hidden sm:table-header-group">
          <tr className="border-b border-line text-left">
            <th className={`${TH} px-5`}>{w("who.person")}</th>
            <th className={`${TH} text-right`}>{w("who.share")}</th>
            <th className={TH}>{w("who.status")}</th>
            <th className="px-5 py-2"><span className="sr-only">{w("who.actions")}</span></th>
          </tr>
        </thead>
        <tbody className="block divide-y divide-line sm:table-row-group">
          {people.map((p) => (
            <Row key={p.id} person={p} payer={p.id === payer} amount={shares[p.id] ?? 0} pending={pending} paid={isPaid(p.id)} hasRow={hasRow(p.id)} canShow={hasRow(p.id) && p.id !== payer} mode={mode} canEdit={canEdit}
              custom={custom[p.id] ?? ""} onCustom={(v) => onCustom(p.id, String(digits(v)))} onMark={() => onMark(p.id, !isPaid(p.id))} onShow={() => onShow(p.id)} />
          ))}
        </tbody>
      </table>
      {people.length === 0 && <p className="p-5 text-body"><T k="pages.bill.who.empty" /></p>}
    </ChartCard>
  );
}
