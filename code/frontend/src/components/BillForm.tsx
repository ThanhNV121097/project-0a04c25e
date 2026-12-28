import { T } from "../editable";
import ChartCard from "./ChartCard";
import Select from "./Select";
import Icon from "./Icon";
import { formatPrice } from "../lib/format";
import { digits } from "../lib/bill";
import { useWords } from "../lib/words";
import { fill, type Member } from "../lib/meetup";
import type { SplitMode } from "../lib/split";
import { BTN, FIELD, FOCUS, LABEL } from "../lib/tone";

export interface BillFields {
  total: string;
  shipping: string;
  discount: string;
  tip: string;
}

const MODES: SplitMode[] = ["by_order", "equal", "custom"];
const KEYS = ["total", "shipping", "discount", "tip"] as const;

function Money({ id, label, value, onChange, disabled }: { id: string; label: string; value: string; onChange: (v: string) => void; disabled: boolean }) {
  return (
    <div>
      <label htmlFor={id} className={LABEL}>{label}</label>
      <div className="relative">
        <input id={id} inputMode="numeric" value={value ? formatPrice(digits(value)).replace(/\s?₫/, "") : ""} onChange={(e) => onChange(e.target.value)}
          disabled={disabled} maxLength={12} className={`${FIELD} pr-8 text-right tabular-nums`} />
        <span aria-hidden="true" className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-ink-soft">₫</span>
      </div>
    </div>
  );
}

/** The receipt's numbers, how to split them, who paid, and the button that keeps the split. */
export default function BillForm({ fields, onField, mode, onMode, payer, onPayer, members, canEdit, saved, onSave, canSave, left, failed }: {
  fields: BillFields;
  onField: (k: keyof BillFields, v: string) => void;
  mode: SplitMode;
  onMode: (m: SplitMode) => void;
  payer: string;
  onPayer: (id: string) => void;
  members: readonly Member[];
  canEdit: boolean;
  saved: boolean;
  onSave: () => void;
  canSave: boolean;
  /** Dong still to give out in custom mode. */
  left: number;
  /** The last save or mark did not go through. */
  failed?: boolean;
}) {
  const w = useWords("pages.bill");
  return (
    <ChartCard title={<T k="pages.bill.bill.title" />} className="xl:col-span-7" bodyClassName="space-y-5 p-5">
      <div className="grid gap-4 sm:grid-cols-2">
        {KEYS.map((k) => (
          <div key={k} className={k === "total" || k === "tip" ? "sm:col-span-2" : ""}>
            <Money id={`bill-${k}`} label={w(`bill.${k}`)} value={fields[k]} onChange={(v) => onField(k, v)} disabled={!canEdit} />
          </div>
        ))}
      </div>
      <fieldset disabled={!canEdit}>
        <legend className={LABEL}><T k="pages.bill.mode.title" /></legend>
        <div className="grid gap-2 sm:grid-cols-3" role="radiogroup">
          {MODES.map((m) => (
            <label key={m} className={`flex cursor-pointer flex-col gap-1 rounded border p-3 text-body has-[:checked]:border-accent has-[:checked]:bg-accent-soft ${FOCUS} border-line`}>
              <span className="flex items-center gap-2 font-bold text-ink">
                <input type="radio" name="mode" value={m} checked={mode === m} onChange={() => onMode(m)} className="h-4 w-4 accent-accent" />{w(`mode.${m}`)}
              </span>
              <span className="text-caption text-ink">{w(`mode.${m}Hint`)}</span>
            </label>
          ))}
        </div>
      </fieldset>
      <fieldset disabled={!canEdit} className={`m-0 min-w-0 border-0 p-0 ${canEdit ? "" : "opacity-60"}`}>
        <legend className={LABEL}><T k="pages.bill.payer" /></legend>
        <Select value={payer} onChange={onPayer} aria-label={w("payer")} options={members.map((m) => ({ value: m.id, label: m.name }))} />
      </fieldset>
      <div className="flex flex-wrap items-center gap-3 border-t border-line pt-5">
        <button type="button" onClick={onSave} disabled={!canEdit || !canSave} data-testid="save-split" className={BTN}><Icon name="save" size={16} /><T k={saved ? "pages.bill.update" : "pages.bill.save"} /></button>
        {!canEdit && <p className="text-caption text-ink-soft"><T k="pages.bill.notYours" /></p>}
        {failed && <p role="alert" className="text-body font-semibold text-danger-text"><T k="pages.bill.saveFailed" /></p>}
        {mode === "custom" && canEdit && <p role="status" className={`text-body font-semibold ${left === 0 ? "text-ink" : "text-danger-text"}`}>{fill(w("mode.left"), { n: formatPrice(left).replace(/\s?₫/, "") })}</p>}
      </div>
    </ChartCard>
  );
}
