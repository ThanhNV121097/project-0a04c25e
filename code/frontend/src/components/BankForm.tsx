import { useState, type FormEvent } from "react";
import { T } from "../editable";
import { saveRecord, useCollection } from "../data";
import Select from "./Select";
import Icon from "./Icon";
import { MAX_LENGTH } from "../lib/forms";
import { useWords } from "../lib/words";
import type { Bank, Member } from "../lib/meetup";
import { BTN, FIELD, LABEL } from "../lib/tone";

/**
 * The bank details a payer gives once, so friends can pay them by QR. Typed by
 * the person, kept on their own record, shown only to people who owe them.
 */
export default function BankForm({ member, onSaved }: { member: Member; onSaved?: () => void }) {
  const { items: banks } = useCollection<Bank>("banks", { pageSize: 50, sort: "name" });
  const w = useWords("app.bank");
  const [bank, setBank] = useState(member.bank_bin ?? "");
  const [account, setAccount] = useState(member.account_no ?? "");
  const [holder, setHolder] = useState(member.account_name ?? member.name);
  const [saved, setSaved] = useState(false);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    await saveRecord("members", { ...member, bank_bin: bank, account_no: account.trim(), account_name: holder.trim() });
    setSaved(true);
    onSaved?.();
  };
  return (
    <form onSubmit={submit} className="space-y-4" aria-label={w("title")}>
      <div>
        <span className={LABEL}><T k="app.bank.bank" /></span>
        <Select value={bank} onChange={setBank} aria-label={w("bank")} placeholder={w("choose")} options={banks.map((b) => ({ value: b.id, label: b.name }))} />
      </div>
      <div>
        <label htmlFor="account-no" className={LABEL}><T k="app.bank.number" /></label>
        <input id="account-no" inputMode="numeric" required value={account} onChange={(e) => setAccount(e.target.value.replace(/\D/g, ""))} maxLength={19} className={FIELD} />
      </div>
      <div>
        <label htmlFor="account-name" className={LABEL}><T k="app.bank.holder" /></label>
        <input id="account-name" required value={holder} onChange={(e) => setHolder(e.target.value)} maxLength={MAX_LENGTH.name} className={FIELD} />
      </div>
      <button type="submit" disabled={!bank || !account} data-testid="save-bank" className={BTN}><Icon name="save" size={16} /><T k="app.bank.save" /></button>
      {saved && <p role="status" className="text-body font-semibold text-success-text"><T k="app.bank.saved" /></p>}
      <T k="app.bank.privacy" as="p" className="text-caption text-ink-soft" />
    </form>
  );
}
