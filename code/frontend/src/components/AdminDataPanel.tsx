import { useCallback, useEffect, useState } from "react";
import { useWords } from "../lib/words";
import { fill } from "../lib/meetup";
import { BTN_OUTLINE, FIELD, FOCUS, LABEL, TONES } from "../lib/tone";
import { adminData, clearTotal, CONFIRM_WORD, demoTotal, type DataStatus } from "../lib/admin-data";

const BTN_DANGER = `inline-flex min-h-9 items-center justify-center gap-2 whitespace-nowrap rounded-sm ${TONES.danger.bg} px-3.5 py-1.5 text-body font-semibold ${TONES.danger.ink} shadow-sm transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS}`;

/**
 * Made-up records and the way to remove them. The demo set is what every screen
 * shows before real use — each record belongs to an account that exists — and
 * Clear all data takes out everything but master data (banks, venues, menus and
 * the accounts that sign in). Clearing is typed, never one press.
 */
export default function AdminDataPanel({ onChanged }: { onChanged: () => void }) {
  const w = useWords("pages.admin.demo");
  const [status, setStatus] = useState<DataStatus | null>(null);
  const [busy, setBusy] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [typed, setTyped] = useState("");
  const [note, setNote] = useState<{ tone: "ok" | "error"; text: string } | null>(null);

  const refresh = useCallback(() => {
    adminData.status().then(setStatus, () => setStatus(null));
  }, []);
  useEffect(refresh, [refresh]);

  const run = async (act: () => Promise<unknown>, done: string) => {
    setBusy(true);
    setNote(null);
    try {
      await act();
      setNote({ tone: "ok", text: done });
      setConfirming(false);
      setTyped("");
      refresh();
      onChanged();
    } catch (err) {
      setNote({ tone: "error", text: err instanceof Error ? err.message : w("failed") });
    } finally {
      setBusy(false);
    }
  };

  const c = status?.collections;
  const made = demoTotal(status);
  const removing = clearTotal(status);
  return (
    <section className="mt-6 rounded-md border border-field bg-surface p-5" aria-labelledby="admin-demo-title">
      <h2 id="admin-demo-title" className="text-h3 font-semibold text-ink">{w("title")}</h2>
      <p className="mt-1 max-w-prose text-body text-ink-soft">{w("line")}</p>
      {c && (
        <dl className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4" aria-label={w("counts")}>
          {["meetups", "responses", "orders", "payments"].map((k) => (
            <div key={k}>
              <dt className={LABEL}>{w(`names.${k}`)}</dt>
              <dd className="text-body font-semibold text-ink">{c[k]?.total ?? 0}</dd>
            </div>
          ))}
        </dl>
      )}
      <p className="mt-3 text-fine text-ink-soft">{fill(w("made"), { n: String(made) })}</p>
      <div className="mt-4 flex flex-wrap items-center gap-3">
        <button type="button" className={BTN_OUTLINE} disabled={busy} onClick={() => void run(adminData.load, w("loaded"))}>{w("load")}</button>
        {!confirming && (
          <button type="button" className={BTN_OUTLINE} disabled={busy || !status} onClick={() => setConfirming(true)}>{w("clear")}</button>
        )}
      </div>
      {confirming && (
        <div className="mt-4 max-w-prose rounded-sm border border-field bg-ground p-4" role="alertdialog" aria-labelledby="admin-demo-confirm">
          <p id="admin-demo-confirm" className="text-body font-semibold text-ink">{fill(w("confirm.title"), { n: String(removing) })}</p>
          <p className="mt-1 text-body text-ink-soft">{w("confirm.keeps")}</p>
          <label className="mt-3 block">
            <span className={LABEL}>{fill(w("confirm.type"), { word: CONFIRM_WORD })}</span>
            <input className={FIELD} value={typed} autoComplete="off" onChange={(e) => setTyped(e.target.value)} />
          </label>
          <div className="mt-3 flex flex-wrap gap-3">
            <button type="button" className={BTN_DANGER} disabled={busy || typed !== CONFIRM_WORD} onClick={() => void run(adminData.clear, w("cleared"))}>{w("confirm.go")}</button>
            <button type="button" className={BTN_OUTLINE} disabled={busy} onClick={() => { setConfirming(false); setTyped(""); }}>{w("confirm.cancel")}</button>
          </div>
        </div>
      )}
      {note && <p role="status" className={`mt-3 text-body ${note.tone === "error" ? TONES.danger.text : TONES.success.text}`}>{note.text}</p>}
    </section>
  );
}
